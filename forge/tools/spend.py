# card: L-728SKE
"""The token spend page: reads the transcripts of the computer that changed since the last run, keeps the counts of each
conversation in `~/.forge/spend` (spend_counts.py), adds those of other computers and writes spend.html into the memory folder.

spend.py [--root D] [--memory D]
Settings, texts and rates are read from --root, journals from its main checkout. The page holds conversation titles and the
owner's spend, so it is written only where memory.py writes: never inside a git work tree. The shares by kind of content are an
estimate by the size of texts; the token counts are the transcripts' own.
Exit: 0 written, 2 refused (folder, settings, texts) with one line on stderr.
"""
import argparse
import collections
import contextlib
import copy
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
import spend_counts  # the store of the counts and the choice between copies
from hio import io as HIO
from usage_line import BAD, KINDS, SKIP, count as whole, message_use, usage_tokens  # `count` here is this computer's

SOURCE, CODEX, CLOUD = "Claude Code", "Codex", "cloud"
SIZES = (50_000, 100_000, 200_000, 300_000)  # the upper borders of the context sizes; the page names them
RUN_WAIT, SHARE_WAIT = 600, 60  # seconds: for another run's counting, for another run's fetch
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
    return group_of_folder((place(path) or [""])[0], groups)


def group_of_folder(folder, groups):
    for row in groups:
        if any(fnmatch.fnmatchcase(folder.lower(), pattern.lower()) for pattern in row["folders"]):
            return row["name"]
    return None


def rule_globs(root):
    try:
        return project.rows(root, "forge/rule-cuts.json")["files"]
    except (project.Broken, KeyError, TypeError):
        return []  # no list of rule pages: none is named


class Totals:
    """What one conversation, or the whole page, adds up, and the settings every file is read by."""

    def __init__(self, root, prices, groups):
        self.root, self.prices, self.groups, self.rules = root, prices, groups, rule_globs(root)
        self.ids, self.flat, self.roles, self.said = set(), {}, {}, set()
        self.clear()

    def clear(self):
        self.rows = collections.defaultdict(lambda: dict(band.zero(), n=0))
        self.sessions = collections.defaultdict(set)
        self.cats = collections.defaultdict(float)
        self.outs = collections.defaultdict(float)
        self.buckets = collections.defaultdict(lambda: [0, 0])
        self.misses = collections.defaultdict(lambda: [0, 0])
        self.launches = collections.Counter()
        self.facts, self.local, self.mine = {}, set(), []
        self.files = self.replies = self.damaged = 0

    def part(self):
        """Totals of one conversation: the reply ids, the rates, the roles and what was said stay one over the run."""
        one = copy.copy(self)
        one.clear()
        return one

    def note(self, ident):
        """An id written down as this conversation's; False when it is held already."""
        if ident in self.ids:
            return False
        self.ids.add(ident)
        self.mine.append(ident)
        return True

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


def sid_of(path):
    """The conversation of a transcript."""
    name = os.path.basename(path)
    sid = ""
    if name.startswith("agent-"):
        under = place(path)  # a worker's file stands at any depth under its session's folder; an old host kept it beside the session
        sid = under[1] if len(under) > 2 else session_of_file(path)
    return sid or name[:-len(".jsonl")]


class Reader:
    """One transcript: the context by kind, the tool calls by id, the fixed part, the reply being read."""

    def __init__(self, total, path):
        self.total, self.folder = total, (place(path) or [""])[0]
        self.worker = os.path.basename(path).startswith("agent-")
        self.sid = sid_of(path)
        self.file, self.nameless = "%s/%s" % (self.sid, os.path.basename(path)), collections.Counter()
        self.file_agent = agent_of_file(path) if self.worker else ""
        self.facts = total.facts.setdefault(self.sid, {"title": "", "peak": 0, "compactions": 0})
        self.context, self.tools = collections.Counter(), {}
        self.fixed = self.before = self.reply = None
        self.opening = True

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
                agent = spend_counts.agent_name(text_of(line.get("attributionAgent")) or self.file_agent or "subagent")
            self.reply = {"id": ident, "model": spend_counts.model_name(model), "usage": usage, "seen": dict(self.context), "own": collections.Counter(),
                          "at": line.get("timestamp"), "day": local_day(line.get("timestamp")), "agent": agent}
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
        think = min(whole(details.get("thinking_tokens")) if isinstance(details, dict) else 0, tokens["out"])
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
        if ident is None:  # it goes by its file, time and size: a lost one is missed, a new one is told from it, a copy is not new
            ident = "%s#%s#%d" % (self.file, reply["at"], real + tokens["out"])
            self.nameless[ident] += 1
            ident += "#%d" % self.nameless[ident]
        if ident in total.ids or not real + tokens["out"]:
            return
        if day is None:
            total.damaged += 1
            return
        total.note(ident)
        total.replies += 1
        bucket = total.bucket(reply["model"], reply["usage"].get("speed"), real)
        total.add((day, reply["model"], agent, SOURCE, bucket, self.folder), tokens, 1)
        scope = 0 if agent == "main" else 1
        for kind, part in self.shares(reply["seen"], real, agent).items():
            total.cats[day, scope, kind] += real * part
        self.output(day, scope, reply["own"], tokens["out"], think)
        size = total.buckets[day, scope, sum(real >= border for border in SIZES)]
        size[0] += real + tokens["out"]
        size[1] += 1
        self.missed(day, scope, tokens)
        if not scope:
            self.facts["peak"] = max(self.facts["peak"], real)
        if self.worker and total.note(self.file):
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

    def carry(self, own, left, think):
        """The reply's own text stays in the context of the next ones."""
        self.context["own_think"] += think
        whole = sum(value for kind, value in own.items() if kind != "thinking")
        for kind, value in own.items():
            if kind != "thinking":
                self.context[CARRIED.get(kind, "own_calls")] += left * value / whole if whole else 0.0


def codex_id(path):
    name = os.path.basename(path)
    found = re.search(r"[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}(?=\.jsonl$)", name)
    return found.group() if found else name


def read_codex(total, path):
    """One Codex file. Its replies have no ids: each goes by its time, so a file that stands in both stores counts once."""
    at = collections.Counter()
    for event in band.codex(path):
        if event is None:
            total.damaged += 1
            continue
        stamp, model, tokens = event
        day = local_day(stamp)
        if day is None:
            total.damaged += 1
            continue
        at[stamp] += 1
        if not total.note("%s#%s#%d" % (codex_id(path), stamp, at[stamp])):
            continue
        total.replies += 1
        model = spend_counts.model_name(model)
        bucket = total.bucket(model, None, tokens["in"] + tokens["cache_read"])
        total.add((day, model, CODEX, CODEX, bucket, None), tokens, 1)


def conversations(base):
    """{(host, session): its transcripts}, in the order of first appearance, a session's own file before its workers'."""
    found = {}
    for path in band.everything(base):
        found.setdefault(("claude", spend_counts.session_name(sid_of(path))), []).append(path)
    for source in memory.live_sources():
        if source["host"] == "codex":
            found.setdefault(("codex", spend_counts.session_name(codex_id(source["path"]))), []).append(source["path"])
    return found


def signature(paths):
    """[[path, size, mtime_ns]], taken before the reading: a file that grows meanwhile is read again next run."""
    got = []
    for path in paths:
        with contextlib.suppress(OSError):
            st = os.stat(memory.lp(path))
            got.append([path, st.st_size, st.st_mtime_ns])
    return sorted(got)


def record_of(key, one):
    """The counts file of one conversation from its totals, or None with no counted reply."""
    if not one.rows:
        return None
    rows = [[day, model, agent, folder, bucket] + [t[k] for k in KINDS] + [t["n"]]
            for (day, model, agent, _, bucket, folder), t in one.rows.items()]
    facts = next(iter(one.facts.values()), {})
    return {"form": spend_counts.FORM, "host": key[0], "session": key[1], "rows": sorted(rows, key=str),
            "cats": [[d, sc, kind, max(0, round(v))] for (d, sc, kind), v in sorted(one.cats.items())],
            "outs": [[d, sc, kind, max(0, round(v))] for (d, sc, kind), v in sorted(one.outs.items())],
            "buckets": [list(k) + v for k, v in sorted(one.buckets.items())],
            "misses": [list(k) + v for k, v in sorted(one.misses.items())],
            "launches": [list(k) + [n] for k, n in sorted(one.launches.items())],
            "peak": facts.get("peak", 0), "compactions": facts.get("compactions", 0)}


def current(entry, sig, record, tag):
    """Whether a conversation is kept unread: its files as they were, its counts sound and, for a run with a price module,
    priced by these rates."""
    if not entry or entry["sig"] != sig or entry["tokens"] != spend_counts.tokens(record):
        return False
    if entry["empty"]:
        return True
    return record is not None and (not tag or entry["tag"] == tag and all(row[4] is not None for row in record["rows"]))


def shut_files(paths):
    """The transcripts that cannot be opened now; no signature is kept of them, so the next run tries again."""
    shut = set()
    for path in paths:
        try:
            with open(path, "rb"):
                pass
        except OSError:
            shut.add(path)
    return shut


def one_pass(total, key, paths):
    one = total.part()
    for path in paths:
        if key[0] == "codex":
            read_codex(one, path)
        else:
            Reader(one, path).read(path)
    return one


def read_one(total, key, paths, sig, entry, old):
    """(counts or None, state entry) of one conversation. A reply stays with the conversation that counted it. When a counted
    one is not found again (its transcript is gone or cannot be opened), the old counts stay and only new replies are added."""
    known = entry["ids"] if entry and old else []
    total.ids.difference_update(known)
    shut = shut_files(paths)
    one = one_pass(total, key, paths)
    record, ids = record_of(key, one), one.mine
    title = next((facts["title"] for facts in one.facts.values()), "") or (entry["title"] if entry else "")
    if old and (set(known) - set(ids) or shut and not known and spend_counts.tokens(old) > spend_counts.tokens(record)):
        total.ids.difference_update(ids)
        total.ids.update(known)
        more = one_pass(total, key, paths) if known else None
        record, ids = spend_counts.joined(old, more and record_of(key, more)), known + (more.mine if more else [])
    shut |= shut_files(paths)  # one may be shut since
    return record, {"sig": [row for row in sig if row[0] not in shut], "ids": ids, "title": title, "damaged": one.damaged,
                    "tag": "", "empty": record is None, "tokens": spend_counts.tokens(record)}


def tallied(total, state, records, unread):
    """This computer's lines of the output, and (records, titles, unsound files with nothing in their place)."""
    total.files = sum(len(e["sig"]) for e in state.values())
    total.damaged = sum(e["damaged"] for e in state.values())
    return records, {key: e["title"] for key, e in state.items()}, unread


def write_last(path, state, was, files):
    """The state, after the counts. When it is refused, the counts go back to `was`, which the state that stands knows: counts
    ahead of their state would be added again at every run."""
    if not spend_counts.write_state(path, state):
        for (_, session), record in was.items():
            if record:
                spend_counts.save(path, session, record, files)


def read_own(total, base, path):
    """Read what changed and save it into the home folder `path`; with no path read everything and keep nothing."""
    latest = spend_counts.tomorrow()
    state = spend_counts.read_state(path) if path else {}
    files, records, unsound = spend_counts.own_files(path, latest) if path else ({}, {}, set())
    found = conversations(base)
    sigs = {key: signature(paths) for key, paths in found.items()}
    tag = spend_counts.rates_tag(total.prices.rates, total.prices.module.__file__) if total.prices.module else ""
    todo = [key for key in found if sigs[key] and not current(state.get(key), sigs[key], records.get(key), tag)]
    for key in set(state) & set(records):  # those read now too: a fork must not take their replies
        total.ids.update(state[key]["ids"])
    total.kept = len((set(state) | set(records)) - set(todo))
    if path and todo and not spend_counts.write_state(path, state):
        path = None  # counts saved without their state would be added again at the next run: this one keeps nothing
    total.read_now, unwritten, was = sum(len(sigs[key]) for key in todo), {}, dict(records)
    for key in todo:
        before = state.get(key)
        record, entry = read_one(total, key, found[key], sigs[key], before, records.get(key))
        state[key] = dict(entry, tag=tag)
        records.pop(key, None)
        if record:
            records[key] = record
        if path and spend_counts.save(path, key[1], record, files):
            unsound.discard(key[1])
        elif path:
            unwritten[key] = before  # as its file: the next run reads it again
    if path:
        write_last(path, {key: e for key, e in {**state, **unwritten}.items() if e}, {key: was.get(key) for key in todo}, files)
    return tallied(total, state, records, len(unsound))


def saved(total, base, path):
    """This computer counted and saved under run.lock; when another run holds it too long, what that run has saved."""
    held = spend_counts.lock(path, "run.lock", RUN_WAIT)
    if held is None:
        print("spend: another run is counting: its last saved counts are shown", file=sys.stderr)
        _, records, unsound = spend_counts.own_files(path, spend_counts.tomorrow())
        total.read_now, total.kept = 0, len(records)
        return tallied(total, spend_counts.read_state(path), records, len(unsound))
    try:
        return read_own(total, base, path)
    finally:
        journal.release_lock(held)


def others(path, name, mine):
    """What the other computers sent, read under share.lock: a neighbour's reset may be midway."""
    present, held = os.path.exists(os.path.join(path, "setting.json")), None
    if not present:
        return {}, {}, {}
    with contextlib.suppress(memory.Refuse):
        held = spend_counts.lock(path, "share.lock", SHARE_WAIT)
    try:
        return spend_counts.shared(path, name, mine, spend_counts.tomorrow())
    finally:
        if held is not None:
            journal.release_lock(held)


def add_record(total, key, record, device, title):
    """One chosen conversation into the page's totals."""
    host, session = key
    source, mark = (SOURCE, "cc:") if host == "claude" else (CODEX, "cx:")
    for day, model, agent, folder, bucket, *counted, n in record["rows"]:
        group = None if folder is None else group_of_folder(folder, total.groups)
        total.add((day, model, agent, source, bucket, group, device), dict(zip(KINDS, counted)), n)
        total.sessions[day].add(mark + session)
    for table in ("cats", "outs"):
        for day, scope, kind, value in record[table]:
            getattr(total, table)[day, scope, kind] += value
    for table in ("buckets", "misses"):
        for *where, first, second in record[table]:
            row = getattr(total, table)[tuple(where)]
            row[0] += first
            row[1] += second
    for day, agent, n in record["launches"]:
        total.launches[day, agent] += n
    if host == "claude":
        rows = record["rows"]
        main, sub = (sum(sum(r[5:10]) for r in rows if (r[2] == "main") == side) for side in (True, False))
        total.facts[session] = {"title": title, "first": min(r[0] for r in rows), "last": max(r[0] for r in rows), "main": main,
                                "sub": sub, "replies": sum(r[10] for r in rows), "peak": record["peak"],
                                "compactions": record["compactions"], "device": device}


def pour(total, path, records, titles, unsound):
    """One copy of every conversation of this computer and of the others into the page's totals, and the list of devices."""
    name = spend_counts.device_name(spend_counts.setting(path)[1] if path else None)
    found, unread, sent = others(path, name, records) if path else ({}, {}, {})
    for key, record in records.items():
        found.setdefault(key, []).append((record, True, None, name))
    chosen = {key: spend_counts.choose(copies) for key, copies in found.items()}
    unread[name] = unread.get(name, 0) + unsound
    names = [name] + sorted(({c[3] for c in chosen.values()} | {n for n in unread if unread[n]}) - {name})
    number = {n: i for i, n in enumerate(names)}
    for key in sorted(chosen):
        add_record(total, key, chosen[key][0], number[chosen[key][3]], titles.get(key, ""))
    total.devices = [{"name": n, "own": n == name, "at": sent[n].strftime("%Y-%m-%d %H:%M") if n != name and sent.get(n) else None,
                      "unread": unread.get(n, 0)} for n in names]
    total.counted = collections.Counter(c[3] for c in chosen.values())
    total.replies = sum(row[10] for record in records.values() for row in record["rows"])
    total.local = {session for _, session in set(found) | set(titles)}


def collect(root, base, prices, groups):
    total = Totals(root, prices, groups)
    try:
        path = spend_counts.folder(root)
        own = saved(total, base, path)
    except memory.Refuse as exc:
        print("spend: counts not kept: %s" % exc, file=sys.stderr)
        path, own = None, read_own(total, base, None)
    pour(total, path, *own)
    return total


def count(root):
    """This computer counted and saved, no page; memory.Refuse when there is no store."""
    with contextlib.redirect_stdout(sys.stderr):
        saved(Totals(root, band.prices(root), []), None, spend_counts.folder(root))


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
    group, device or None]; each is priced by its own bucket at its own day, so an unknown one hides no other's price."""
    rows, currency = [], None
    for (day, model, agent, source, bucket, group, device), t in sorted(total.rows.items(), key=lambda item: str(item[0])):
        try:
            got = {} if bucket is None else band.money({bucket: t}, prices, at=day)
            dollars, unit = price_of(got)
        except (Exception, SystemExit) as exc:  # the project's own module: its fault is said, the run of minutes is kept
            got, dollars, unit = {"no_rates": "price module: %r" % exc}, None, None
        total.unpriced(got.get("no_rates"))
        currency = currency or unit
        dollars = dollars if unit == currency else None
        rows.append([day, model, agent, source, t["in"], t["out"], t["cache_write_5m"] + t["cache_write_1h"], t["cache_read"],
                     t["n"], dollars, group, device])
    return rows, currency


def counts(row):
    """[requests, then the kinds] of one role and model of a journal line; what is absent or no count is 0."""
    return [whole(row.get(k)) if isinstance(row, dict) else 0 for k in ("requests",) + KINDS]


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
                total.add((day, model, agent, CLOUD, model, None, None), dict(zip(KINDS, grown[1:])), grown[0])


def cloud(total, main_root):
    """The sessions of this project with no transcript here, from their journals. Those whose journal holds `tokens` become
    rows of the source `cloud`; the others are only dated, never estimated."""
    found = {"sessions": [], "blank": []}
    for path in journal.files(main_root):
        sid = os.path.basename(path)[:-len(".jsonl")]
        if spend_counts.session_name(sid) in total.local:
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
    total.devices[0]["at"] = now.strftime("%Y-%m-%d %H:%M")
    return dict(tables(total, day, agent), **{
        "generated": now.strftime("%Y-%m-%d %H:%M"), "last": now.strftime("%Y-%m-%d"), "currency": currency,
        "days": days, "models": models, "agents": agents, "sources": sources, "projects": groups, "devices": total.devices,
        "rows": [[day[r[0]], model[r[1]], agent[r[2]], source[r[3]]] + r[4:10] + [group[r[10]], r[11]] for r in rows],
        "top": [[s[k] for k in ("title", "first", "last", "main", "sub", "replies", "peak", "compactions", "device")] for s in top],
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


def located(root, flag):
    """(main checkout, path of the page); memory.Refuse when the folder of the page cannot be told."""
    main_root, why = HIO.main_checkout(root)
    if main_root is None:
        raise memory.Refuse("main checkout of %s not found: %s" % (root, why))
    return main_root, os.path.join(memory.memory_dir(flag, main_root), "spend.html")


def page_file(root):
    return located(root, None)[1]


def build(root, main_root, path):
    """Write the page at path; (path or None, totals)."""
    own = project.read(root, ("spend", "chat_language", "journal_tokens"), out=lambda text: print(text, file=sys.stderr))
    lang, texts = labels(root, own["chat_language"])  # before the pass of minutes: a broken label file is told at once
    with contextlib.redirect_stdout(sys.stderr):  # a price module's print is no part of the lines this tool says
        prices = band.prices(root)
        total = collect(root, None, prices, (own["spend"] or {}).get("groups", []))
        # one road is enough: with the sending set up the counts of a cloud session come through the private repository
        sent = os.path.exists(os.path.join(spend_counts.home(), "setting.json"))
        elsewhere = dict(cloud(total, main_root), counted=own["journal_tokens"] or sent)
        rows, currency = priced(total, prices)
    data = dict(shape(total, rows, currency), posts=posts(root), cloud=elsewhere, lang=lang, texts=texts)
    return path if memory.write_atomic(path, page(root, data)) else None, total


def main(argv=None):
    ap = argparse.ArgumentParser(prog="spend.py", description="Write the token spend page into the memory folder.")
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--memory")
    a = ap.parse_args(argv)
    try:
        main_root, path = located(a.root, a.memory)  # before a transcript is opened
        path, total = build(a.root, main_root, path)
    except (memory.Refuse, project.Broken) as exc:
        print("spend: %s" % "; ".join(str(exc).splitlines()), file=sys.stderr)
        return 2
    if path is None:
        return 2
    print(path)
    print("files %d, replies %d, damaged lines %d" % (total.files, total.replies, total.damaged))
    print("read now: %d files; kept: %d conversations" % (total.read_now, total.kept))
    if len(total.devices) > 1:
        print("devices: " + ", ".join("%s %d" % (d["name"], total.counted[d["name"]]) for d in total.devices))
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(errors="backslashreplace")  # a path or a device may have a name the console cannot show
    sys.exit(main())
