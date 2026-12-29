# card: L-728SKE
"""The token spend page: reads every transcript of the computer once and writes one file, spend.html, into the memory folder.

spend.py [--root D] [--memory D]
Settings, texts and rates are read from --root, journals from its main checkout. The page holds conversation titles and the
owner's spend, so it is written only where memory.py writes: never inside a git work tree. The shares by kind of content are an
estimate by the size of texts; the token counts are the transcripts' own.
Exit: 0 written, 2 refused (folder, settings, texts) with one line on stderr.
"""
import argparse
import collections
import contextlib
import datetime
import fnmatch
import json
import math
import os
import re
import sys

TOOLS = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(TOOLS))
sys.path[:0] = [TOOLS, os.path.join(os.path.dirname(TOOLS), "hooks")]
import band  # the one reader of transcripts and the one call to the price module
import journal  # the one reader of the journals
import memory  # the private folder, its writer and the Codex files
import project
from hio import io as HIO
from usage_line import BAD, KINDS, SKIP, count, message_use, usage_tokens

SOURCE, CODEX, CLOUD = "Claude Code", "Codex", "cloud"
SIZES = (50_000, 100_000, 200_000, 300_000)  # the upper borders of the context sizes; the page names them
IMG = 1500.0  # estimated tokens of one image
FIXED_MOST = 80_000.0  # more than a system prompt with tool schemas can be: a copied conversation's history
TESTS = re.compile(r"pytest|unittest|ci\.py|npm (run )?test|go test|jest|vitest|playwright|\btox\b|mutate_once")
GIT = re.compile(r"(^|[;&|]\s*|\s)(git|gh)\s")
SHELLS, EDITS = ("Bash", "PowerShell", "BashOutput"), ("Edit", "Write", "MultiEdit", "NotebookEdit")
TOOL_KINDS = dict({name: "edit_results" for name in EDITS}, Grep="search", Glob="search", LS="search", Agent="sub_reports",
                  Task="sub_reports", Workflow="sub_reports", WebFetch="web", WebSearch="web", Skill="skills", ToolSearch="skills")
PEER, BROWSER = ("session_mgmt", "ccd_session", "claude-code-remote"), ("Browser", "chrome", "computer-use")
ATT = dict({name: "hooks" for name in ("hook_additional_context", "hook_success", "hook_blocking_error", "hook_non_blocking_error")},
           **{name: "rules" for name in ("instructions", "account_memory_recall", "nested_memory", "memory")},
           **{name: "read" for name in ("edited_text_file", "compact_file_reference", "file", "new_file", "selected_lines_in_ide",
                                        "opened_file_in_ide")},
           invoked_skills="skills", task_status="notify")  # any other kind is an insert of the host: "harness"
SKIP_ATT = ("prompt_snapshot", "deferred_tools_record", "credential_org", "remote_session_change", "command_permissions")
KINDS_READ = ("user", "assistant", "attachment", "system", "custom-title")
CARRIED = {"text": "own_text", "edits": "own_edits", "briefs": "own_briefs"}


def text_of(v):
    return v if isinstance(v, str) else ""


def weight(text):
    """Estimated tokens of a text: Latin about 3.6 characters a token, other scripts about 1.7."""
    n = len(text_of(text))
    if not n:
        return 0.0
    wide = min(n, len(text.encode("utf-8", "replace")) - n)
    return (n - wide) / 3.6 + wide / 1.7


def block_weight(block):
    kind = block.get("type")
    if kind == "text":
        return weight(block.get("text"))
    if kind == "image":
        return IMG
    return 400.0 if kind == "tool_reference" else weight(json.dumps(block, ensure_ascii=False))


def body_weight(content):
    if isinstance(content, str):
        return weight(content)
    return sum((block_weight(b) for b in blocks(content)), 0.0)


def blocks(content):
    return [b for b in content if isinstance(b, dict)] if isinstance(content, list) else []


def local_day(stamp):
    """The day of a timestamp on this computer's clock, or None."""
    try:
        return datetime.datetime.fromisoformat(text_of(stamp).replace("Z", "+00:00")).astimezone().strftime("%Y-%m-%d")
    except (ValueError, OverflowError, OSError):
        return None


def origin_kind(line):
    origin = line.get("origin")
    return text_of(origin.get("kind")) if isinstance(origin, dict) else ""


def text_kind(text, line, first):
    """Whose words a user text is; first: the opening text of a worker's file."""
    kind, head = origin_kind(line), text[:60].lstrip()
    if kind == "task-notification" or head.startswith("<task-notification"):
        return "notify"
    if head.startswith("Another Claude session sent") or kind not in ("", "human", "task-notification"):
        return "peer"
    if head.startswith("Base directory for this skill"):
        return "skills" if "bundled-skills" in text[:400] or "plugins" in text[:400] else "read_rules"
    if head.startswith(("<system-reminder", "<local-command", "<command-")):
        return "harness"
    if first:
        return "brief"
    return "harness" if line.get("isMeta") else "owner"


def is_rule(path, rules):
    where = "/" + text_of(path).replace("\\", "/")
    return any(fnmatch.fnmatchcase(where, "*/" + glob) for glob in rules)


def shell_kind(command):
    low = command.lower()
    if TESTS.search(low):
        return "out_tests"
    if "forge/tools/" in low or "forge\\tools\\" in low:
        return "out_forge"
    return "out_git" if GIT.search(low) else "out_cmd"


def family_kind(name):
    if name in ("SendMessage", "CrossSessionMessage") or any(part in name for part in PEER):
        return "peer"
    if any(part in name for part in BROWSER):
        return "browser"
    if "memory" in name:
        return "memory"
    return "mcp" if name.startswith("mcp__") and not name.startswith("mcp__ccd_") else "service"


def tool_kind(name, given, rules):
    """The kind of a tool's result in the context."""
    name, given = text_of(name), given if isinstance(given, dict) else {}
    if name in SHELLS:
        return shell_kind(text_of(given.get("command")))
    if name == "Read":
        return "read_rules" if is_rule(given.get("file_path"), rules) else "read"
    return TOOL_KINDS.get(name) or family_kind(name)


def call_kind(name):
    """The kind of the output a model writes in a tool call."""
    name = text_of(name)
    if name in EDITS:
        return "edits"
    if TOOL_KINDS.get(name) == "sub_reports":
        return "briefs"
    if name in ("Bash", "PowerShell"):
        return "commands"
    return "peer" if family_kind(name) == "peer" else "calls"


def place(path):
    """The parts of a transcript's path under `projects`: the session folder, then the file or the folder of a session's workers."""
    parts = path.replace("\\", "/").split("/")
    return parts[len(parts) - parts[::-1].index("projects"):] if "projects" in parts else []


def group_of(path, groups):
    """The name of the first group whose pattern matches the transcript's folder under `projects`, or None."""
    folder = (place(path) or [""])[0].lower()
    for row in groups:
        if any(fnmatch.fnmatchcase(folder, pattern.lower()) for pattern in row["folders"]):
            return row["name"]
    return None


def rule_globs(root):
    try:
        return project.rows(root, "forge/rule-cuts.json")["files"]
    except (project.Broken, KeyError, TypeError):
        return []  # no list of rule pages: none is named


class Totals:
    """What the whole run adds up, and the settings every file is read by."""

    def __init__(self, root, prices, groups):
        self.root, self.prices, self.groups, self.rules = root, prices, groups, rule_globs(root)
        self.rows = collections.defaultdict(lambda: dict(band.zero(), n=0))  # day, model, agent, source, rate bucket, group
        self.sessions = collections.defaultdict(set)
        self.cats = collections.defaultdict(float)
        self.outs = collections.defaultdict(float)
        self.buckets = collections.defaultdict(lambda: [0, 0])
        self.misses = collections.defaultdict(lambda: [0, 0])
        self.launches = collections.Counter()
        self.facts, self.ids, self.local, self.flat, self.roles, self.said = {}, set(), set(), {}, {}, set()
        self.files = self.replies = self.damaged = 0

    def bucket(self, model, speed, prompt):
        """The rate bucket; asked of the price module at every reply only for a pair whose rate depends on the prompt's size.
        None when the module fails on it: such a reply has no price, never the base rate."""
        pair = (model, speed)
        try:
            if pair not in self.flat:
                short, long = (band.bucket_name(self.prices, model, speed, size) for size in (0, 10**12))
                self.flat[pair] = short if short == long else None
            name = self.flat[pair] or band.bucket_name(self.prices, model, speed, prompt)
            if not isinstance(name, str):
                raise TypeError("bucket gave %r" % (name,))
            return name
        except (Exception, SystemExit) as exc:
            self.unpriced("price module: %r" % exc)
            return None

    def unpriced(self, why):
        """Why there is no price, said once: a fault of the project's module or table costs the price, never the run."""
        if why and why not in self.said:
            self.said.add(why)
            print("spend: no price: %s" % why, file=sys.stderr)

    def add(self, key, tokens, replies):
        row = self.rows[key]
        band.add(row, tokens)
        row["n"] += replies

    def role_weight(self, agent):
        if agent not in self.roles:
            self.roles[agent] = 0.0
            if band.SID.fullmatch(agent):  # the name comes from a transcript: never a path
                with contextlib.suppress(OSError, UnicodeDecodeError):
                    with open(os.path.join(self.root, ".claude", "agents", agent + ".md"), encoding="utf-8") as fh:
                        self.roles[agent] = weight(fh.read())
        return self.roles[agent]


def agent_of_file(path):
    try:
        with open(path[:-len(".jsonl")] + ".meta.json", encoding="utf-8") as fh:
            return text_of(json.load(fh).get("agentType"))
    except (OSError, ValueError, AttributeError, RecursionError):
        return ""


def session_of_file(path):
    """The session that the first line of a worker's file names, or an empty text."""
    return text_of((next(band.objects(path, KINDS_READ), None) or {}).get("sessionId"))


class Reader:
    """One transcript: the context by kind, the tool calls by id, the fixed part, the reply being read."""

    def __init__(self, total, path):
        name = os.path.basename(path)
        self.total, self.group = total, group_of(path, total.groups)
        self.worker = name.startswith("agent-")
        under = place(path)  # a worker's file stands at any depth under its session's folder; an old host kept it beside the session
        self.sid = (under[1] if len(under) > 2 else session_of_file(path)) if self.worker else ""
        self.sid = self.sid or name[:-len(".jsonl")]
        self.file_agent = agent_of_file(path) if self.worker else ""
        total.local.add(self.sid)
        self.facts = total.facts.setdefault(self.sid, {"title": "", "main": 0, "sub": 0, "replies": 0, "peak": 0,
                                                       "compactions": 0, "first": None, "last": None})
        self.context, self.tools = collections.Counter(), {}
        self.fixed = self.before = self.reply = None
        self.opening, self.launched = True, False

    def read(self, path):
        for line in band.objects(path, KINDS_READ):
            if line is None:
                self.total.damaged += 1
                continue
            kind = line.get("type")
            if kind == "assistant":
                self.assistant(line)
            elif kind == "user":
                self.user(line)
            elif kind == "attachment":
                self.attachment(line)
            elif kind == "custom-title":
                self.facts["title"] = str(line.get("customTitle") or "")[:90]
        self.close()

    def user(self, line):
        self.close()
        message = line.get("message")
        content = message.get("content") if isinstance(message, dict) else None
        if line.get("isCompactSummary"):
            self.context.clear()
            self.before = None
            self.facts["compactions"] += 1
            self.context["summary"] += body_weight(content)
        elif isinstance(content, str):
            self.context[text_kind(content, line, self.worker and self.opening)] += weight(content)
        else:
            for block in blocks(content):
                self.block(block, line)
        self.opening = False

    def block(self, block, line):
        """One block of a user line."""
        kind = block.get("type")
        if kind == "text":
            text = text_of(block.get("text"))
            self.context[text_kind(text, line, self.worker and self.opening)] += weight(text)
        elif kind == "tool_result":
            self.context[self.tools.get(text_of(block.get("tool_use_id")), "service")] += body_weight(block.get("content"))
        elif kind == "image":
            self.context["images"] += IMG

    def attachment(self, line):
        item = line.get("attachment")
        item = item if isinstance(item, dict) else {}
        kind = text_of(item.get("type"))
        if kind in SKIP_ATT:
            return
        if kind == "queued_command":
            prompt = str(item.get("prompt") or "")
            told = origin_kind(item) == "task-notification"
            self.context["notify" if told else text_kind(prompt, item, False)] += weight(prompt)
            return
        body = item
        if kind in ("hook_success", "hook_additional_context"):
            body = item.get("content") or item.get("stdout") or ""
        self.context[ATT.get(kind, "harness")] += weight(body if isinstance(body, str) else json.dumps(body, ensure_ascii=False))

    def assistant(self, line):
        use = message_use(line)
        if use is BAD:
            self.total.damaged += 1
        if use is BAD or use is SKIP:
            return
        ident, model, usage = use
        if self.reply is None or ident is None or self.reply["id"] != ident:
            self.close()
            agent = "main"
            if self.worker or line.get("isSidechain"):
                agent = text_of(line.get("attributionAgent")) or self.file_agent or "subagent"
            self.reply = {"id": ident, "model": model, "usage": usage, "seen": dict(self.context), "own": collections.Counter(),
                          "day": local_day(line.get("timestamp")), "agent": agent}
        for block in blocks(line["message"].get("content")):
            self.written(block)

    def written(self, block):
        """One block of an assistant line: what the model wrote."""
        own, kind = self.reply["own"], block.get("type")
        if kind in ("text", "thinking"):
            own[kind] += weight(block.get(kind))
        elif kind == "tool_use":
            self.tools[text_of(block.get("id"))] = tool_kind(block.get("name"), block.get("input"), self.total.rules)
            own[call_kind(block.get("name"))] += weight(json.dumps(block.get("input"), ensure_ascii=False))

    def close(self):
        reply, self.reply = self.reply, None
        if reply is None:
            return
        tokens = usage_tokens(reply["usage"])
        details = reply["usage"].get("output_tokens_details")
        think = min(count(details.get("thinking_tokens")) if isinstance(details, dict) else 0, tokens["out"])
        real = tokens["in"] + tokens["cache_read"] + tokens["cache_write_5m"] + tokens["cache_write_1h"]
        if self.fixed is None and real:
            self.measure_fixed(reply, real)
        self.count(reply, tokens, real, think)
        self.before = real or self.before
        self.carry(reply["own"], tokens["out"] - think, think)

    def measure_fixed(self, reply, real):
        """The fixed part is what the first reply was sent beyond what the file shows."""
        fixed = min(float(real), max(0.0, real - sum(reply["seen"].values())))
        if fixed > FIXED_MOST:
            extra, fixed = fixed - FIXED_MOST, FIXED_MOST
            self.context["inherited"] += extra
            reply["seen"]["inherited"] = reply["seen"].get("inherited", 0.0) + extra
        self.fixed = fixed

    def count(self, reply, tokens, real, think):
        """One reply into the totals, once per id over all files."""
        total, ident, day, agent = self.total, reply["id"], reply["day"], reply["agent"]
        if ident in total.ids or not real + tokens["out"]:
            return
        if day is None:
            total.damaged += 1
            return
        if ident is not None:
            total.ids.add(ident)
        total.replies += 1
        bucket = total.bucket(reply["model"], reply["usage"].get("speed"), real)
        total.add((day, reply["model"], agent, SOURCE, bucket, self.group), tokens, 1)
        total.sessions[day].add("cc:" + self.sid)
        scope = 0 if agent == "main" else 1
        for kind, part in self.shares(reply["seen"], real, agent).items():
            total.cats[day, scope, kind] += real * part
        self.output(day, scope, reply["own"], tokens["out"], think)
        size = total.buckets[day, scope, sum(real >= border for border in SIZES)]
        size[0] += real + tokens["out"]
        size[1] += 1
        self.missed(day, scope, tokens)
        self.remember(day, scope, tokens, real)
        if self.worker and not self.launched:
            self.launched = True
            total.launches[day, agent] += 1

    def shares(self, seen, real, agent):
        """{kind: part of the input side}: the fixed part first, the rest by what lay in the context."""
        if not real:
            return {}
        fixed, shown = min(float(real), self.fixed), sum(seen.values())
        rest = (real - fixed) / real
        parts = collections.Counter(system=fixed / real)
        for kind, value in seen.items():
            parts[kind] += rest * value / shown if shown else 0.0
        if not shown:
            parts["system"] += rest
        role = min(fixed, self.total.role_weight(agent)) if agent != "main" else 0.0
        if role:
            parts["role"] += role / real
            parts["system"] -= role / real
        return parts

    def output(self, day, scope, own, out, think):
        outs = self.total.outs
        outs[day, scope, "thinking"] += think
        said = {kind: value for kind, value in own.items() if kind != "thinking"}
        whole = sum(said.values())
        for kind, value in said.items():
            outs[day, scope, kind] += (out - think) * value / whole if whole else 0.0
        if not whole:
            outs[day, scope, "text"] += out - think

    def missed(self, day, scope, tokens):
        """Cache written again: a long context that was mostly not read from the cache but written."""
        written = tokens["cache_write_5m"] + tokens["cache_write_1h"]
        before = self.before
        if before and before > 30_000 and tokens["cache_read"] < 0.5 * before and written > 0.5 * before:
            row = self.total.misses[day, scope]
            row[0] += written
            row[1] += 1

    def remember(self, day, scope, tokens, real):
        facts = self.facts
        facts["sub" if scope else "main"] += real + tokens["out"]
        facts["replies"] += 1
        if not scope:
            facts["peak"] = max(facts["peak"], real)
        facts["first"] = min(facts["first"] or day, day)
        facts["last"] = max(facts["last"] or day, day)

    def carry(self, own, left, think):
        """The reply's own text stays in the context of the next ones."""
        self.context["own_think"] += think
        whole = sum(value for kind, value in own.items() if kind != "thinking")
        for kind, value in own.items():
            if kind != "thinking":
                self.context[CARRIED.get(kind, "own_calls")] += left * value / whole if whole else 0.0


def read_codex(total, path):
    total.files += 1
    name = os.path.basename(path)
    ident = re.search(r"[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}(?=\.jsonl$)", name)
    total.local.add(ident.group() if ident else name)
    for event in band.codex(path):
        if event is None:
            total.damaged += 1
            continue
        stamp, model, tokens = event
        day = local_day(stamp)
        if day is None:
            total.damaged += 1
            continue
        total.replies += 1
        bucket = total.bucket(model, None, tokens["in"] + tokens["cache_read"])
        total.add((day, model, CODEX, CODEX, bucket, None), tokens, 1)
        total.sessions[day].add("cx:" + name)


def collect(root, base, prices, groups):
    total = Totals(root, prices, groups)
    for path in band.everything(base):
        total.files += 1
        Reader(total, path).read(path)
    for source in memory.live_sources():
        if source["host"] == "codex":
            read_codex(total, source["path"])
    return total


def price_of(got):
    """(price, currency) of what band.money gave, (None, None) for none; raises on a price that is no number or has no currency."""
    if "price" not in got:
        return None, None
    price, currency = round(float(got["price"]), 4), got["currency"]
    if not math.isfinite(price) or not text_of(currency):
        raise ValueError("no finite price, or no currency: %r" % (currency,))
    return price, currency


def priced(total, prices):
    """(rows, currency): a row is [day, model, agent, source, input, output, cache write, cache read, replies, dollars or None,
    group]; each is priced by its own bucket at its own day, so an unknown one hides no other's price."""
    rows, currency = [], None
    for (day, model, agent, source, bucket, group), t in sorted(total.rows.items(), key=lambda item: str(item[0])):
        try:
            got = {} if bucket is None else band.money({bucket: t}, prices, at=day)
            dollars, unit = price_of(got)
        except (Exception, SystemExit) as exc:  # the project's own module: its fault is said, the run of minutes is kept
            got, dollars, unit = {"no_rates": "price module: %r" % exc}, None, None
        total.unpriced(got.get("no_rates"))
        currency = currency or unit
        dollars = dollars if unit == currency else None
        rows.append([day, model, agent, source, t["in"], t["out"], t["cache_write_5m"] + t["cache_write_1h"], t["cache_read"],
                     t["n"], dollars, group])
    return rows, currency


def counts(row):
    """[requests, then the kinds] of one role and model of a journal line; what is absent or no count is 0."""
    return [count(row.get(k)) if isinstance(row, dict) else 0 for k in ("requests",) + KINDS]


def grow(total, counted):
    """A journal's `tokens` is a running total: each value is first cut to the one after it, so the sum is the last line's,
    and the growth since the line before goes to the day of the line."""
    for name in sorted({key for _, tokens in counted for key in tokens if "/" in key}):
        role, _, model = name.partition("/")
        values = [counts(tokens.get(name)) for _, tokens in counted]
        for i in range(len(values) - 2, -1, -1):
            values[i] = [min(pair) for pair in zip(values[i], values[i + 1])]
        before = counts(None)
        for (day, _), value in zip(counted, values):
            grown = [a - b for a, b in zip(value, before)]
            before = value
            if any(grown):
                agent = "main" if role == "coordinator" else role
                total.add((day, model, agent, CLOUD, model, None), dict(zip(KINDS, grown[1:])), grown[0])


def cloud(total, main_root):
    """The sessions of this project with no transcript here, from their journals. Those whose journal holds `tokens` become
    rows of the source `cloud`; the others are only dated, never estimated."""
    found = {"sessions": [], "blank": []}
    for path in journal.files(main_root):
        sid = os.path.basename(path)[:-len(".jsonl")]
        if sid in total.local:
            continue
        lines = [(local_day(obj.get("ts")), obj.get("tokens")) for *_, obj in journal.load(main_root, sid)[0] if obj]
        days = [day for day, _ in lines if day]
        if not days:
            continue
        counted = [(day, tokens) for day, tokens in lines if day and isinstance(tokens, dict)]
        found["sessions" if counted else "blank"].append([min(days), max(days)])
        grow(total, counted)
    return found


def read_json(path):
    with open(path, encoding="utf-8") as fh:
        return json.load(fh)


def posts(root):
    """[["lead", model], ["architect", model]] as the project binds them; none when the two cannot be told apart."""
    found = []
    with contextlib.suppress(OSError, ValueError, AttributeError):
        found.append(["lead", text_of(read_json(os.path.join(root, ".claude", "settings.json")).get("model"))])
    with contextlib.suppress(OSError, UnicodeDecodeError):
        with open(os.path.join(root, ".claude", "agents", "architect.md"), encoding="utf-8") as fh:
            bound = re.search(r"(?m)^model:[ \t]*(\S+)", fh.read())
        found += [["architect", bound.group(1).strip("'\"")]] if bound else []
    found = [row for row in found if row[1]]
    return [] if len(found) == 2 and found[0][1] == found[1][1] else found


def indexed(values):
    order = sorted(set(values), key=str)
    return order, {value: i for i, value in enumerate(order)}


def shape(total, rows, currency):
    """The page's data: names once, rows by their numbers."""
    days, day = indexed([r[0] for r in rows] + [key[0] for key in total.cats])
    models, model = indexed(r[1] for r in rows)
    agents, agent = indexed([r[2] for r in rows] + [key[1] for key in total.launches])
    sources, source = indexed(r[3] for r in rows)
    groups, group = indexed(r[10] for r in rows)
    top = sorted((s for s in total.facts.values() if s["replies"]), key=lambda s: -(s["main"] + s["sub"]))
    now = datetime.datetime.now().astimezone()
    return dict(tables(total, day, agent), **{
        "generated": now.strftime("%Y-%m-%d %H:%M"), "last": now.strftime("%Y-%m-%d"), "currency": currency,
        "days": days, "models": models, "agents": agents, "sources": sources, "projects": groups,
        "rows": [[day[r[0]], model[r[1]], agent[r[2]], source[r[3]]] + r[4:10] + [group[r[10]]] for r in rows],
        "top": [[s[k] for k in ("title", "first", "last", "main", "sub", "replies", "peak", "compactions")] for s in top],
    })


def tables(total, day, agent):
    """The rows of the second view, days and agents by their numbers; a session by the number it was first met with."""
    ids = {}
    return {
        "sessions": {d: sorted(ids.setdefault(s, len(ids)) for s in sorted(found)) for d, found in total.sessions.items()},
        "cats": [[day[d], sc, kind, round(v)] for (d, sc, kind), v in sorted(total.cats.items()) if round(v) > 0],
        "outs": [[day[d], sc, kind, round(v)] for (d, sc, kind), v in sorted(total.outs.items()) if round(v) > 0],
        "buckets": [[day[d], sc, size] + v for (d, sc, size), v in sorted(total.buckets.items())],
        "misses": [[day[d], sc] + v for (d, sc), v in sorted(total.misses.items())],
        "launches": [[day[d], agent[a], n] for (d, a), n in sorted(total.launches.items()) if d in day],
    }


def labels(root, language):
    """(language, texts): the set `en` with the non-empty texts of the language's set laid over it; `en` when it has no set."""
    path = os.path.join(root, "forge", "tools", "spend-texts.json")
    try:
        sets = read_json(path)
        over = {key: text for key, text in sets.get(language, {}).items() if text and isinstance(text, str)}
        return language if over else "en", dict(sets["en"], **over)
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as exc:
        raise memory.Refuse("labels %s cannot be read (%s)" % (path, type(exc).__name__))


def page(root, data):
    """The template with its data; no `<` stands in the data block, so no text of a transcript can close or comment it."""
    path = os.path.join(root, "forge", "tools", "spend.html")
    try:
        with open(path, encoding="utf-8") as fh:
            template = fh.read()
    except (OSError, UnicodeDecodeError) as exc:
        raise memory.Refuse("template %s cannot be read (%s)" % (path, type(exc).__name__))
    blob = json.dumps(data, ensure_ascii=False, separators=(",", ":"))
    return template.replace("__DATA__", blob.replace("<", chr(92) + "u003c"))


def build(root, main_root, folder):
    """Write the page into folder; (path or None, totals)."""
    own = project.read(root, ("spend", "chat_language", "journal_tokens"), out=lambda text: print(text, file=sys.stderr))
    lang, texts = labels(root, own["chat_language"])  # before the pass of minutes: a broken label file is told at once
    with contextlib.redirect_stdout(sys.stderr):  # a price module's print is no part of the two lines this tool says
        prices = band.prices(root)
        total = collect(root, None, prices, (own["spend"] or {}).get("groups", []))
        elsewhere = dict(cloud(total, main_root), journaled=own["journal_tokens"])
        rows, currency = priced(total, prices)
    data = dict(shape(total, rows, currency), posts=posts(root), cloud=elsewhere, lang=lang, texts=texts)
    path = os.path.join(folder, "spend.html")
    return path if memory.write_atomic(path, page(root, data)) else None, total


def main(argv=None):
    ap = argparse.ArgumentParser(prog="spend.py", description="Write the token spend page into the memory folder.")
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--memory")
    a = ap.parse_args(argv)
    try:
        main_root, why = HIO.main_checkout(a.root)
        if main_root is None:
            raise memory.Refuse("main checkout of %s not found: %s" % (a.root, why))
        folder = memory.memory_dir(a.memory, main_root)  # before a transcript is opened
        path, total = build(a.root, main_root, folder)
    except (memory.Refuse, project.Broken) as exc:
        print("spend: %s" % "; ".join(str(exc).splitlines()), file=sys.stderr)
        return 2
    if path is None:
        return 2
    print(path)
    print("files %d, replies %d, damaged lines %d" % (total.files, total.replies, total.damaged))
    return 0


if __name__ == "__main__":
    sys.exit(main())
