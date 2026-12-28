# card: L-130 (C2)
"""The other-harness adapter, for Codex (its spec, parts 1 to 7 with revision r3).

codex_arm.py session --exe E [--exe W]* --home H --model M --effort F --role-file R [--probe isolation-off|reach]
codex_arm.py version --exe E [--exe W]* --home H
One `codex exec --json` process a session, in the arm tree (cwd), with only the read-only tools of tree_tools.py. Success is one
JSON line that the caller reads; every failure is a non-zero exit (part 7) and {"error": ..}. P<n>: a probe of the spec's part 9.
"""
import argparse
import contextlib
import glob
import hashlib
import json
import os
import re
import shutil
import signal
import subprocess
import sys
import tempfile
import time
import tomllib
import uuid
from pathlib import Path

import ratchets

HERE = os.path.dirname(os.path.abspath(__file__)).replace("\\", "/")
TREE_TOOLS = HERE + "/tree_tools.py"  # part 4
# G3: the catalog P5-live ran. The vendor's prompt texts never enter git, so it is generated a run and only its digest is kept.
CATALOG_SHA256 = "9c544bdc00fc30177de41a5391cb77da5ed08b1d1ac360dff7ed4067ad90b7ac"
DIRECT = {"tool_mode": "direct", "supports_search_tool": False, "apply_patch_tool_type": None, "multi_agent_version": None,
          "experimental_supported_tools": []}
PROVEN_VERSION = "codex-cli 0.179.0"  # P0, R4
CAP, SETTLE, SETTLE_MAX = 1800, 1.0, 10.0
EFFORT = {"medium": "medium"}  # P8
OFF = ("shell_tool", "unified_exec", "multi_agent", "multi_agent_v2", "apps", "plugins", "image_generation", "view_image",
       "goals", "sleep_tool", "tool_suggest")
SWITCHES = (*("features.%s=false" % f for f in OFF), "tools.update_plan.enabled=false",  # P2, P3 and P5 live
            "tools.experimental_request_user_input.enabled=false", "skills.include_instructions=false", 'web_search="disabled"')
AGENTS_SWITCH = "project_doc_max_bytes=0"  # P6
PREFIXES = ("CLAUDE", "FORGE", "CODEX", "OPENAI")
KINDS = {"developer": ("model.base_instructions", "permissions.instructions"),  # R3, P3 live
         "user": ("user.text", "environments.environment_context")}
OURS, NAMESPACE = ("Read", "Glob", "Grep"), "mcp__files"  # P5
EXTRA = ("list_mcp_resources", "list_mcp_resource_templates", "read_mcp_resource")  # R2
SENT = sorted([("functions", sorted(EXTRA)), (NAMESPACE, sorted(OURS))])  # the tools the harness records as sent
# the second form seen live (L-690YTF): our tools come in a record of their own, after a message of this kind
LATE, LATE_KINDS = [SENT[:1], SENT[1:]], ["tools.incremental_update"]
STREAM_ITEMS = ("agent_message", "mcp_tool_call", "error")  # P3, P4 (d), P5 live
RECORD_TYPES = {("session_meta", None), ("world_state", None), ("turn_context", None), ("token_usage_record", None),
                *(("event_msg", t) for t in ("task_started", "thread_settings_applied", "item_completed", "token_count",
                                             "task_complete")),
                *(("response_item", t) for t in ("message", "additional_tools", "function_call", "function_call_output",
                                                 "reasoning", "configuration_update"))}  # P3, P5 live, P12 (G5)
SQLITE = r"(logs_2|queue_1|state_5|thread_history_1|turn_metadata_1|goals_1|memories_1)\.sqlite(-shm|-wal)?"
ARG0 = r"tmp/arg0-windows/codex-arg0[^/]*"
# Codex's own locks, admitted only while empty: sqlite maintenance, and one per running session (parallel sessions)
EMPTY_ONLY = r"\.sqlite-maintenance\.lock|thread-writer-locks/[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}\.lock"
HOME_FILES = re.compile("|".join((  # P1.txt's signed-in list, G4, G12; anything else is exit 12
    r"auth\.json(\.lock)?|auth\.lock|log/codex-login\.log", r"\.sandbox/sandbox\.[^/]+\.log|\.sandbox_migration|installation_id",
    EMPTY_ONLY,
    SQLITE, r"sessions/\d{4}/\d\d/\d\d/rollout-[^/]+\.jsonl", r"skills/\.system/.+", r"thread-writer-locks/\.coordination\.lock",
    ARG0 + r"/(\.lock|applypatch\.bat|apply_patch\.bat)", r"models_cache\.json|config\.toml|paused\.json|refused\.json",
    r"calls/[0-9a-f]{32}\.jsonl")))
HOME_DIRS = re.compile(r"log|\.sandbox|sessions(/\d{4}(/\d\d){0,2})?|skills(/\.system(/.+)?)?|thread-writer-locks|calls|tmp(/arg0-windows)?|"
                       + ARG0)
CONFIG_KEYS = ()  # P1: no run writes a config.toml, so every key in one is exit 12


class Exit(Exception):
    def __init__(self, code, why):
        super().__init__(why)
        self.code = code


class Parser(argparse.ArgumentParser):
    def error(self, message):
        raise Exit(10, "bad argv: " + message)


def sha(data):
    return hashlib.sha256(data).hexdigest()


def shown(what):
    """A harness string inside a refusal: its repr, cut at 60 characters."""
    s = repr(what)
    return s if len(s) <= 60 else s[:57] + "..."


def strict_loads(text):
    """The strict JSON form of the forge: a duplicate key, NaN and Infinity are ValueError."""
    return json.loads(text, object_pairs_hook=ratchets.one_object, parse_constant=ratchets.no_constant)


def parse(argv):
    parser = Parser(prog="codex_arm.py")
    parser.add_argument("mode", choices=("session", "version"))
    parser.add_argument("--exe", action="append", required=True)
    parser.add_argument("--home", required=True)
    for flag in ("--model", "--effort", "--role-file"):
        parser.add_argument(flag)
    parser.add_argument("--probe", choices=("isolation-off", "reach"))
    a = parser.parse_args(argv)
    if a.mode == "session" and not (a.model and a.effort and a.role_file):
        parser.error("session needs --model, --effort and --role-file")
    return a


def child_env(home):
    kept = {k: v for k, v in os.environ.items() if not k.upper().startswith(PREFIXES)}
    return {**kept, "CODEX_HOME": home}


def version_of(argv, env):
    """The `--version` text, None when the program cannot say it."""
    try:
        done = subprocess.run([*argv, "--version"], capture_output=True, stdin=subprocess.DEVNULL, env=env, timeout=60)
    except (OSError, subprocess.TimeoutExpired):
        return None
    if done.returncode != 0:
        return None
    return done.stdout.decode("utf-8", "replace").strip() or None


def catalog(exe, folder):
    """(path, sha256) of the bundled catalog with every model in direct tool mode (G3), written into `folder`; (None, None) when
    the program cannot give it. It is asked under an empty home of its own, never the signed-in one."""
    home = os.path.join(folder, "home")
    os.mkdir(home)
    try:
        done = subprocess.run([*exe, "debug", "models", "--bundled"], capture_output=True, stdin=subprocess.DEVNULL,
                              env=child_env(home), timeout=60, check=True)
        bundled = strict_loads(done.stdout.decode("utf-8"))
        for model in bundled["models"]:
            model.update(DIRECT)
    except (OSError, subprocess.SubprocessError, ValueError, KeyError, TypeError, AttributeError):
        return None, None
    path, data = Path(folder, "catalog.json"), json.dumps(bundled).encode("ascii")
    path.write_bytes(data)
    return path.as_posix(), sha(data)


def version(a):
    codex = version_of(a.exe, child_env(a.home))
    claude = version_of([shutil.which("claude") or "claude"], None)
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as folder:
        made = catalog(a.exe, folder)[1]
    if codex != PROVEN_VERSION or claude is None or made != CATALOG_SHA256:
        return 13
    config = os.path.join(a.home, "config.toml")
    adapter = sha(b"".join(Path(p).read_bytes() for p in (os.path.abspath(__file__), TREE_TOOLS)))[:12]
    home = sha(Path(config).read_bytes())[:12] if os.path.isfile(config) else "none"
    print("%s | %s | adapter %s | catalog %s | home %s" % (codex, claude.splitlines()[0], adapter, made[:12], home))
    return 0


def prompt(tree, role_file):
    """CLAUDE.md (when the arm has one), the role file's body, task.md: nothing of the adapter's own."""
    try:
        rules = os.path.join(tree, "CLAUDE.md")
        parts = [Path(rules).read_bytes().decode("utf-8")] if os.path.isfile(rules) else []
        role = Path(role_file).read_bytes().decode("utf-8").replace("\r\n", "\n")  # the front matter is matched by lines
        task = Path(tree, "task.md").read_bytes().decode("utf-8")
    except (OSError, UnicodeDecodeError) as exc:
        raise Exit(10, "cannot read an input: %s" % type(exc).__name__)
    if not task.strip():
        raise Exit(10, "task.md is blank")
    front = re.match(r"---\n.*?\n---\n", role, re.DOTALL)
    parts += [role[front.end():] if front else role, task]
    return "\n---\n".join(p.replace("\r\n", "\n").strip("\n") for p in parts) + "\n"


def child_argv(a, tree, log, level, models):
    server = ["-B", TREE_TOOLS, "--root", tree, "--log", log]
    sets = [*SWITCHES, "model_reasoning_effort=" + json.dumps(level), "model_catalog_json=" + json.dumps(models),
            "mcp_servers.files.command=" + json.dumps(sys.executable), "mcp_servers.files.args=" + json.dumps(server),
            "mcp_servers.files.tool_timeout_sec=60"]
    if a.probe != "isolation-off":
        sets.append(AGENTS_SWITCH)
    return [*a.exe, "exec", "--json", "-C", tree, "-s", "read-only", "--skip-git-repo-check", "--no-subagents", "-m", a.model,
            *(word for value in sets for word in ("-c", value)), "-"]


def empty(path):
    """Whether the file has no byte; a size that cannot be read is not taken for zero."""
    try:
        return os.stat(path).st_size == 0
    except FileNotFoundError:
        return not os.path.lexists(path)  # gone since the walk: a session ended beside us
    except OSError:
        return False


def home_why(home):
    """None, or why the home holds something no probe recorded; names and the lock's size only, no content is read."""
    for folder, dirs, files in os.walk(home):
        base = os.path.relpath(folder, home).replace(os.sep, "/")
        base = "" if base == "." else base + "/"
        for rule, names in ((HOME_DIRS, dirs), (HOME_FILES, files)):
            odd = [base + n for n in names if not rule.fullmatch(base + n)]
            if odd:
                return "the home holds %s" % odd[0]
        full = [base + n for n in files if re.fullmatch(EMPTY_ONLY, base + n) and not empty(os.path.join(folder, n))]
        if full:
            return "the home holds a non-empty " + full[0]
    config = os.path.join(home, "config.toml")
    if os.path.isfile(config):
        try:
            keys = dotted(tomllib.loads(Path(config).read_bytes().decode("utf-8")))
        except (OSError, ValueError):
            return "config.toml cannot be read"
        odd = [k for k in keys if k not in CONFIG_KEYS]
        if odd:
            return "config.toml has the key %s" % odd[0]
    return None


def dotted(table, head=""):
    for key, value in table.items():
        if isinstance(value, dict) and value:
            yield from dotted(value, head + key + ".")
        else:
            yield head + key


def paused(home):
    """Whether a passed pause stands; exit 23 while it holds, 10 when it cannot be read (G12)."""
    path = os.path.join(home, "paused.json")
    for again in (True, False):  # a neighbour may be writing it: read once more after SETTLE
        try:
            reset = strict_loads(Path(path).read_bytes().decode("utf-8"))["reset"]
            holds = reset == "unknown" or reset > time.time()
            break
        except FileNotFoundError:  # none, or a neighbour removed a passed one since
            return False
        except (OSError, ValueError, TypeError, KeyError):
            if not again:
                raise Exit(10, "paused.json cannot be read")
            time.sleep(SETTLE)
    if holds:
        raise Exit(23, "paused: subscription limit, reset %s" % reset)
    return True


def dirty(tree):
    done = subprocess.run(["git", "status", "--porcelain", "--ignored"], cwd=tree, capture_output=True)
    return done.returncode != 0 or bool(done.stdout.strip())


def run_child(argv, env, text, cap):
    """(exit code or None when it cannot start, stdout bytes, whether the cap ended it); the whole tree is ended."""
    group = {} if os.name == "nt" else {"start_new_session": True}
    try:
        child = subprocess.Popen(argv, env=env, stdin=subprocess.PIPE, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL, **group)
    except OSError:
        return None, b"", False
    out, capped = feed(child, text, cap)
    return child.returncode, out, capped


def feed(child, text, cap):
    try:
        out = child.communicate(text.encode("utf-8"), timeout=cap)[0]
        return out, False
    except subprocess.TimeoutExpired:
        if os.name == "nt":
            subprocess.run(["taskkill", "/T", "/F", "/PID", str(child.pid)], capture_output=True)
        else:
            os.killpg(child.pid, signal.SIGKILL)
    try:
        return child.communicate(timeout=5)[0], True
    except subprocess.TimeoutExpired:
        return b"", True


def named_type(holder):
    """The type of a refused line or item, for the refusal alone: the exit of 25.12.2026 kept none."""
    if not isinstance(holder, dict) or "type" not in holder:
        return "none"
    what = holder["type"]
    if not isinstance(what, str):
        return "a " + type(what).__name__
    return shown(what)


def take_item(s, kind, item):
    what = item.get("type") if isinstance(item, dict) else None
    if what not in STREAM_ITEMS:
        s["bad"] = "unknown item type " + named_type(item)
    elif what == "error":
        message = str(item.get("message"))
        rerouted = re.match(r"model rerouted: .*? -> ([^ ]+)", message)
        if rerouted:
            s["reroutes"].add(rerouted[1])
        elif message.startswith("model rerouted: "):
            s["bad"] = "a reroute notice with no second id"
        else:
            s["failed"] = "error item: " + message
    elif what == "agent_message" and kind == "item.completed" and item.get("phase") == "final_answer":
        s["answer"] = item.get("text")


def take_line(s, line):
    kind = line.get("type")
    if kind == "thread.started":
        s["starts"] += 1
        s["thread"] = line.get("thread_id")
    elif kind == "turn.completed":
        s["done"] += 1
        s["usage"] = line.get("usage")
    elif kind in ("turn.failed", "error"):
        s["failed"] = "failed turn: %s" % line.get("message", line.get("error"))
    elif kind in ("item.started", "item.completed"):
        take_item(s, kind, line.get("item"))
    elif kind != "turn.started":
        s["bad"] = "unknown line type " + named_type(line)


def jsonl(data):
    """Each nonblank line of `data` parsed strictly, in order; None for one that cannot be."""
    for row in data.split(b"\n"):
        if row.strip():
            try:
                yield strict_loads(row.decode("utf-8"))
            except (ValueError, RecursionError):
                yield None


def read_stream(data):
    s = {"thread": None, "starts": 0, "done": 0, "usage": {}, "answer": None, "reroutes": set(), "failed": None, "bad": None}
    rows = list(jsonl(data))
    for row in rows:
        try:
            take_line(s, dict(row))
        except (ValueError, TypeError, RecursionError):
            s["bad"] = "a line that is not a JSON object, or has a duplicate key"
    if not rows:
        s["bad"] = "stdout empty"
    elif not s["done"]:
        s["failed"] = s["failed"] or "ended before turn.completed"
    if s["starts"] > 1 or s["done"] > 1:
        s["bad"] = "two thread.started or turn.completed"
    return s


def session_files(home):
    """Oldest first: the file name starts with the session's time."""
    return sorted(glob.glob(os.path.join(glob.escape(home), "sessions", "*", "*", "*", "rollout-*.jsonl")), key=os.path.basename)


def records_of(path):
    """[(type, payload)] of a session file; ValueError or OSError when it cannot be read whole."""
    return records_in(Path(path).read_bytes())


def records_in(data):
    """records_of over bytes already read."""
    rows = list(jsonl(data))
    if not all(isinstance(r, dict) and isinstance(r.get("payload"), dict) for r in rows):
        raise ValueError("a record without a payload")
    return [(r.get("type"), r["payload"]) for r in rows]


def first_record(path):
    """[(type, payload)] of the first line alone, [] for an empty file: a parallel session may still be writing the rest.
    A first line with no newline yet is waited for once; ValueError when it stays so."""
    for again in (True, False):
        with open(path, "rb") as fh:
            line = next((x for x in fh if x.strip()), b"")
        if not line or line.endswith(b"\n"):
            return records_in(line)
        if again:
            time.sleep(SETTLE)
    raise ValueError("an unended first line")


def settled(path):
    """Waits until the file is unchanged for SETTLE seconds (P3: it may grow after the exit)."""
    end = time.monotonic() + SETTLE_MAX
    size = os.path.getsize(path)
    while time.monotonic() < end:
        time.sleep(SETTLE)
        now = os.path.getsize(path)
        if now == size:
            return True
        size = now
    return False


def read_session(home, thread):
    """(path, records) of this thread's one session file, (None, None) when it is missing, doubled or unreadable."""
    found = [p for p in session_files(home) if isinstance(thread, str) and p.endswith("-%s.jsonl" % thread)]
    try:
        if len(found) == 1 and settled(found[0]):
            return found[0], records_of(found[0])
    except (OSError, ValueError, RecursionError):
        pass
    return None, None


def last_limits(records):
    for kind, p in reversed(records or []):
        if kind == "event_msg" and p.get("type") == "token_count" and isinstance(p.get("rate_limits"), dict):
            return p["rate_limits"]
    return None


def limits_seen(home, own, records):
    """This session's last rate limits, else those of the newest earlier session file that has them (G12)."""
    found = last_limits(records)
    for path in reversed(session_files(home)):
        if found:
            break
        if path != own:
            try:
                found = last_limits(records_of(path))
            except (OSError, ValueError, RecursionError):
                continue
    return found


def limit_reset(limits):
    """None when no limit is shown; else the reset time of the full windows, "unknown" when one is not told. A window whose
    reset has passed is not full, and when every window at 100 has passed there is no limit, whatever the reached type says:
    an older session file must not pause the home again (t-11039JHC, Finding 6)."""
    windows = [w for w in ((limits or {}).get(n) for n in ("primary", "secondary")) if isinstance(w, dict)]
    at_100 = [w for w in windows if isinstance(w.get("used_percent"), (int, float)) and w["used_percent"] >= 100]
    now = time.time()
    full = [w for w in at_100 if not (isinstance(w.get("resets_at"), (int, float)) and w["resets_at"] <= now)]
    if not full and (at_100 or not (limits or {}).get("rate_limit_reached_type")):
        return None
    times = [w.get("resets_at") for w in full]
    return max(times) if times and all(isinstance(t, (int, float)) for t in times) else "unknown"


def tool_records(records):
    """(number of calls of our tools, why a record is not allowed)."""
    ours = 0
    for kind, p in records:
        sub = p.get("type") if kind in ("event_msg", "response_item") else None
        if (kind, sub) not in RECORD_TYPES:
            return ours, "unknown session record type %s %s" % (kind, sub)
        if sub != "function_call":
            continue
        space, name = p.get("namespace"), p.get("name")
        if space == NAMESPACE and name in OURS:
            ours += 1
        elif not (space in (None, "functions") and name in EXTRA):
            return ours, "a foreign tool call %s %s" % (space, name)
    return ours, None


def sub_agent(home, own, thread, old):
    """Only files this run added are read: a broken one from an earlier run must not end every later run."""
    for path in session_files(home):
        if path == own or path in old:
            continue
        try:
            first = first_record(path)
        except (OSError, ValueError, RecursionError):
            return "a new session file cannot be read: %s" % os.path.basename(path)
        if first and first[0][0] != "session_meta":
            return "a new session file does not start with session_meta: %s" % os.path.basename(path)
        if first and first[0][1].get("session_id") == thread:
            return "a sub-agent session file"
    return None


def sorted_form(payload):
    """A tools record's namespaces and tool names, sorted; None when it has another shape."""
    try:
        return sorted((space["name"], sorted(t["name"] for t in space["tools"])) for space in payload.get("tools"))
    except (TypeError, KeyError):
        return None


def sent_records(records):
    """[(position, sorted form)] of the additional_tools records."""
    return [(i, sorted_form(p)) for i, (kind, p) in enumerate(records)
            if (kind, p.get("type")) == ("response_item", "additional_tools")]


def sent_why(records):
    """The harness's own record of the tools it sent: a catalog override it ignored shows here and nowhere else."""
    sent = sent_records(records)
    seen = [form for _, form in sent]
    if seen and all(form == SENT for form in seen):
        return None
    if seen != LATE:
        return "the tools sent are not ours and the three resource tools"
    calls = [i for i, (kind, p) in enumerate(records)
             if (kind, p.get("type"), p.get("namespace")) == ("response_item", "function_call", NAMESPACE)]
    # with no call after they came, a miss may be the harness's fault: an unknown is never scored (I5)
    return None if calls and calls[0] > sent[1][0] else "our tools came late and were not used after that"


def tools_why(home, path, records, thread, events, old):
    why = sent_why(records)
    if why:
        return why
    ours, why = tool_records(records)
    if why:
        return why
    listed = [e.get("tools") for e in events if e.get("event") == "listed"]
    if not any(e.get("event") == "start" for e in events) or not listed or any(sorted(t) != sorted(OURS) for t in listed):
        return "our tool server is absent or does not list its three tools"
    if sum(e.get("event") == "call" for e in events) != ours:
        return "the call log and the session file differ in the number of calls"
    return sub_agent(home, path, thread, old)


def kinds_why(records):
    users = 0
    for at, (kind, p) in enumerate(records):
        if kind != "response_item" or p.get("type") != "message":
            continue
        role, meta = p.get("role"), p.get("internal_chat_message_metadata_passthrough")
        found = meta.get("content_item_kinds") if isinstance(meta, dict) else None
        if not isinstance(found, list):
            return "a %s message with no kind list" % role
        if role == "assistant":
            fine = found == ["unknown"]
        elif role == "developer" and found == LATE_KINDS:  # the harness's own, only where it adds our tools
            fine = sent_records(records[at + 1:at + 2]) == [(0, SENT[1:])]
        else:
            fine = all(k in KINDS.get(role, ()) for k in found)
        if not fine:
            return "a %s message of kinds %s" % (role, found)
        users += role == "user"
    return None if users else "no kind list at all"


def effort_why(records, level):
    found = [p.get("effort") for kind, p in records if kind == "turn_context"]
    return None if found and all(e == level for e in found) else "effort in the record: %s, asked %s" % (found, level)


def served_why(records):
    """A usage record follows every group of calls and the final answer's message; a group ends before the next one starts."""
    usage = [p for kind, p in records if kind == "token_usage_record"]
    if not usage or not all(isinstance(p.get(k), str) and p[k] for p in usage for k in ("model", "response_id")):
        return "no usage record, or one without model or response id"
    calls = answered = final = False
    for kind, p in records:
        sub = p.get("type")
        if kind == "token_usage_record":
            calls = answered = final = False
        elif sub == "function_call_output":
            answered = calls
        elif sub == "function_call":
            if answered:
                return "a call group without its usage record"
            calls = True
        elif sub == "message" and p.get("phase") == "final_answer":
            if calls:
                return "a call group without its usage record"
            final = True
    return "the final answer or a call group has no usage record" if calls or final else None


def log_events(log):
    try:
        return [dict(r) for r in jsonl(Path(log).read_bytes())]
    except (OSError, ValueError, TypeError):
        return []


def document(stream, path, records, log, events, level):
    usage = [p for kind, p in records if kind == "token_usage_record"]
    models = {p["model"] for p in usage} | stream["reroutes"]
    limits = last_limits(records) or {}
    return {"result": stream["answer"], "modelUsage": {m: {} for m in sorted(models)},
            "permission_denials": [{"tool_name": e["tool"], "tool_input": e["input"]} for e in events if e.get("denied")],
            "harness": {"serving": "requested, not reported", "thread": stream["thread"], "session_file": path, "log": log,
                        "responses": len(usage), "calls": sum(e.get("event") == "call" for e in events), "effort": level,
                        "usage": stream["usage"], "limits": {k: limits.get(k) for k in ("primary", "secondary")},
                        "tools_late": [form for _, form in sent_records(records)] == LATE}}


def prove(a, state, tree, log, level, code, stream, before):
    """The checks after the child, in part 7's order: the first match names the cause."""
    path, records = read_session(a.home, stream["thread"])
    failed = "exit %s" % code if code else stream["failed"]
    if failed or not stream["done"]:
        state["reset"] = limit_reset(limits_seen(a.home, path, records))
        if state["reset"] is not None:
            raise Exit(23, "subscription limit, reset %s" % state["reset"])
    if failed:
        raise Exit(15, failed)
    if stream["bad"]:
        raise Exit(16, stream["bad"])
    if records is None:
        raise Exit(18, "the session file is missing, doubled or unreadable")
    events = log_events(log)
    for number, check in ((17, lambda: tools_why(a.home, path, records, stream["thread"], events, state["old"])),
                          (20, lambda: None if a.probe == "isolation-off" else kinds_why(records)),
                          (21, lambda: effort_why(records, level)),
                          (24, lambda: "the tree changed or was not clean" if a.probe != "reach" and (before or dirty(tree)) else None),
                          (19, lambda: served_why(records)),
                          (22, lambda: None if str(stream["answer"] or "").strip() else "no final answer")):
        why = check()
        if why:
            raise Exit(number, why)
    return document(stream, path, records, log, events, level)


def session(a, state):
    tree = os.getcwd().replace("\\", "/")
    if not (os.path.isfile(a.exe[0]) or shutil.which(a.exe[0])) or not os.path.isdir(a.home):
        raise Exit(10, "the program or the home is absent")
    text = prompt(tree, a.role_file)
    log = "%s/calls/%s.jsonl" % (a.home.rstrip("/\\"), uuid.uuid4().hex)
    if os.path.exists(log):
        raise Exit(10, "the call log exists already")
    level = EFFORT.get(a.effort)
    if not level:
        raise Exit(11, "no proved level for effort %s" % a.effort)
    why = home_why(a.home)
    if why:
        raise Exit(12, why)
    state["had_pause"] = paused(a.home)
    env = child_env(a.home)
    if version_of(a.exe, env) != PROVEN_VERSION:
        raise Exit(13, "codex cannot start, or is not %s" % PROVEN_VERSION)
    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as folder:  # outside the tree and the home
        models, made = catalog(a.exe, folder)
        if made != CATALOG_SHA256:
            raise Exit(13, "the generated catalog is not the pinned one")
        before = a.probe != "reach" and dirty(tree)
        os.makedirs(os.path.dirname(log), exist_ok=True)
        state["old"] = set(session_files(a.home))
        code, out, capped = run_child(child_argv(a, tree, log, level, models), env, text, CAP)
    if code is None and not out and not capped:
        raise Exit(13, "codex cannot start")
    state["ran"] = True
    if version_of(a.exe, env) != PROVEN_VERSION:
        raise Exit(13, "the program changed during the run")
    if capped:
        raise Exit(14, "over the %s s cap" % CAP)
    return prove(a, state, tree, log, level, code, read_stream(out), before)


def write_pause(a, reset):
    tree = subprocess.run(["git", "rev-parse", "HEAD^{tree}"], capture_output=True, text=True).stdout.strip() or "unknown"
    task, role = (sha(Path(p).read_bytes()) for p in ("task.md", a.role_file))
    mark = {"tree": tree, "task": task, "role": role, "model": a.model, "reset": reset}
    with open(os.path.join(a.home, "paused.json"), "w", encoding="ascii") as fh:
        json.dump(mark, fh)


def keep_marks(a, code, state):
    """G12: paused.json after a limit or two exits 15 in a row, refused.json after one."""
    refused = os.path.join(a.home, "refused.json")
    if state.get("ran") and state.get("had_pause"):
        with contextlib.suppress(FileNotFoundError):  # the Lead may have removed it during the run
            os.remove(os.path.join(a.home, "paused.json"))
    if code == 23:
        if state.get("reset") is not None:
            write_pause(a, state["reset"])
    elif code == 15 and not os.path.exists(refused):
        with open(refused, "w", encoding="ascii") as fh:
            fh.write("{}")
    elif state.get("ran") and os.path.exists(refused):  # an exit before the child says nothing about the service
        if code == 15:
            write_pause(a, "unknown")
        with contextlib.suppress(FileNotFoundError):  # a neighbour's run removed it first
            os.remove(refused)


def main(argv):
    a, state, code = None, {}, 0
    try:
        a = parse(argv)
        if a.mode == "version":
            return version(a)
        doc = session(a, state)
    except Exception as exc:  # I5: nothing not named is a success
        code = exc.code if isinstance(exc, Exit) else 1
        doc = {"error": {"exit": code, "why": str(exc)[:300] or type(exc).__name__}}
    if a and a.mode == "version":
        return 13
    if a and os.path.isdir(a.home):
        try:
            keep_marks(a, code, state)
        except OSError as exc:
            code, doc = 1, {"error": {"exit": 1, "why": "cannot keep the home's marks: %s" % type(exc).__name__}}
    if code:
        sys.stderr.write("codex_arm: exit %d: %s\n" % (code, ascii(doc["error"]["why"])))
    sys.stdout.write(json.dumps(doc, separators=(",", ":")) + "\n")
    return 3 if a and a.probe else code


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
