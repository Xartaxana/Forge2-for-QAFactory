# card: B5, B17
# hook: PreToolUse
"""PreToolUse hook (card B5, amended by A30, B18): context size and wall time caps per forge worker launch.

budget.py [--root D]   the tool call JSON arrives on the input. The worker = the input's agent_id; its role and handoff path
are the `role:` and `handoff:` lines of the first user message of its own transcript
(<transcript_path minus .jsonl>/subagents/agent-<id>.jsonl); the rows are forge/caps.json. State: logs/budget/<key>.json.
TOKENS = input + cache creation + cache read of the NEWEST transcript line that holds usage (B18: a newest line without
usage leaves the last measured value; the scan is incremental by byte offset). SPEND = input + output + cache creation + cache
read, a message's usage counted ONCE per message id (B12's rule; a real transcript repeats it per content block), `<synthetic>`
skipped. Which line holds usage, what is damaged (skipped, silent), the TTL split and the dedup key are usage_line's, the
reading band.py shares (L-30). Spend is printed beside the use (A30), journaled only with the project's key journal_tokens
true, never a cap; `spend unmeasured` while no usage line was read. A value AT
a cap acts. Warn: once per measure, as additionalContext on stdout, journal `cap_warning`. Cut (a stop row reached, sticky: a
compaction lowers context, not wall): journal `cut` once; exit 2 on every call except SubagentHandback, a Write/Edit of
exactly the dispatch's `handoff:` path and ONE plain git command. `main` is warned at tokens_warn and every further 50000
(per measure), never cut, whatever its row says. Journal notes start `role:<role>` (card B9 reads the role there).
Edges, named: the wall cap acts only at a call boundary. No agent_id -> `main`. An agent_id with no readable `role:` or an
unknown one -> the strictest worker row, said once; role and handoff are re-read while None. An unreadable or absent transcript
-> `tokens unmeasured` once, the wall cap still applies; a readable one with no usage line says so once from the second call.
caps.json absent or malformed (a field neither null nor a non-negative integer), or holding no row for the caller (main: the
main row; a worker: its role's row; an unknown role: any worker row, for the strictest) -> `caps missing` on every call, no
cut; dispatch.py prints `caps: missing` by the same test (t-2032 N3). Fail closed on the state (t-2032 N1; the card's
invariant: no call after the cap passes except the three moves): a worker's sidecar that exists but cannot be read or is not
of the state's shape is a cut, `cut` journaled once with cause `budget state unreadable` and the sidecar rewritten as a cut
state; a worker Write/Edit whose path names logs/budget/ is refused, even as one of the three moves, and journaled as a cut
(tampering); a worker shell command naming logs/budget/ is refused for that call only (the Grep tool is the read door),
journaled once as `refuse`, never a cut (t-2036 T1, Lead ruling: a grep is no write). main is never cut: its unreadable sidecar is a line only, nothing written. The save is atomic:
a temporary file, os.replace retried up to 5 times with a short backoff, the temporary file removed on final failure.
Residuals, named: parallel calls read one snapshot, so one warn or cut may be journaled twice (readers dedup per agent); a
sidecar deleted by other means is a first call (the clock restarts); a command that builds the path (a variable, a glob) is
not seen as tampering; a read that loses all three tries to a concurrent save cuts the worker (fail closed). The hook's own
error -> the call passes and `hook_failed` is journaled; a call with no session id journals nothing (stderr only).
On a cloud host alone (a local session leaves its transcript on the computer): `session_model` once per model seen and a
`session_spend` mark at each `spend_step` of the main row passed by a transcript's spend; a cloud session started for a Lead's
track that runs on the Architect's model gets one line. Any fault in these prints one line and never skips a cap.
One-call reads: `read_chain` replies of the main row in a row that each carried a single read-only call get one line per streak; a
reply is judged when the next one begins, and what cannot be read as read-only breaks the streak (advice, never a refusal).
B17 (f), hung tool calls: main only, at most once per `hung_check_period_s` (the claim `hung_at` rides evaluate's one
save), the call lists processes once and prints, after the cap lines, `hung?:` (a call of THIS session process older than
`hung_after_s`), `orphan calls` (parent gone, once per session process) or `hung check: ? (why)` at EVERY due check when it
cannot tell; it stops nothing and never changes the exit code. A worker call never lists. Residuals, named: a call form the
host row does not match is missed (errs green); the text of a PowerShell call is not in the listing (the pid and start time
are: the Lead reads them); the Lead idle -> no check until its next call; a parallel batch may list k times in one period; an
orphan born after a session process's first due check shows at the next session process or compaction; no posix row yet.
L-142 (a): a gap between two calls of one worker longer than its row's wall_stop_s is a resume (SendMessage): t0 restarts, the wall
mark and the cut mark are dropped, one info line says so, nothing is journaled; gaps under it keep the clock (state key last_at).
L-142 (b): the handoff path matches in every printed form (backticks, absolute or repo-relative, ` (new)`, backslashes, drive case).
L-104: a call whose command line holds `forge-long-run` is a declared long run: `long run: pid <p>, <age> s: <cmd>` per check
instead of `hung?`, until its age passes 4 x hung_after_s; then `hung?` as any call.
L-631EVD: main's first shell call of a session that runs `dispatch.py new` also gets forge/COORDINATOR.md, Dispatch form.
F32: a foreground wait of main, or a foreground call it declares LONG_MS long, gets one advice line.
"""
import contextlib
import json
import os
import re
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from hio import io as HIO  # noqa: E402
from usage_line import BAD, SKIP, message_use, usage_tokens

STEP = 50000
SHELLS = ("Bash", "PowerShell")  # the shell tools: tamper door, plain-git cut move, COORDINATOR reminder
PLAIN_GIT = re.compile(r"^\s*git (add|commit|status|diff --stat)\b[^;&|<>`$\\()\r\n]*$")
SAFE = re.compile(r"[A-Za-z0-9_-]{1,128}")
CUT_TEXT = ("budget cut: %s -- hand back; the Lead relaunches fresh with the rest. Passing: SubagentHandback, a Write/Edit of "
            "the handoff path, one plain git command (add, commit, status, diff --stat)")
MAIN_WARN = "context large: keep the snapshot current and pushed, tell the owner one line 'context ~%dK, can compact'; work goes on (COORDINATOR)"
NAMES = {"tokens": ("tokens_warn", "tokens_stop"), "wall": ("wall_warn_s", "wall_stop_s")}
FIELDS = NAMES["tokens"] + NAMES["wall"]
TRIES_READ, TRIES_SAVE = 3, 6  # a save: one try and up to 5 retries (t-2032 N4: os.replace loses to a reader on Windows)
TAMPER = re.compile(r"logs[\\/]+budget\b", re.I)
LOST, TAMPERED = "budget state unreadable", "budget state tampering: a Write/Edit names logs/budget/"
SHELL_TEXT = ("budget: refused for this call: logs/budget/ holds the hook's state, not a worker's to touch; to read it use the "
              "Grep tool. The next call is judged as usual")
NONE = type(None)
SHAPE = {"t0": (int, float), "offset": int, "ctx": (int, NONE), "spend": int, "last_id": (str, NONE), "role": (str, NONE),
         "handoff": (str, NONE), "task": (str, NONE), "said": list, "level_tokens": int, "level_wall": int,
         "hung_at": (int, float, NONE), "last_at": (int, float, NONE), "model": (str, NONE), "step": int, "calls": list, "chain": int}
# B17 (f): per host, where a worker's transcript lives, how usage is read and the process forms of this OS (measured by N0 on
# Claude Code desktop, Windows 11: a Bash call is `bash.exe -c "source ... eval '<cmd>' ..."`, a PowerShell call is
# `cmd.exe /d /s /c ""chcp.com" ... powershell.exe ...`, both direct children of claude.exe).
BASH_FORM = r'^"?[^"]*bash\.exe"? -c "source .*\beval \''
CMD_FORM = r'^"?[^"]*cmd\.exe"? /d /s /c ""[^"]*chcp\.com" \d+ >nul & '
# (?s) on both: the live Bash call holds a newline after the `export FORGE_SESSION=` line, and a command may hold more (review
# t-9117 F1); the cmd form's INNER is the bare word `cmd.exe` (amendment 1, F6: its head is all `chcp.com` prefix)
NT_ROW = {"wrapper": "(?s)(?:%s)|(?:%s)" % (BASH_FORM, CMD_FORM),
          "inner": r"(?s)\beval '(.*)' < /dev/null|^\"?[^\"]*?(cmd\.exe)\"? /d /s /c \"\"[^\"]*chcp\.com\""}
# codex/nt, measured 29.12.2026 in the Codex desktop app on Windows 11 (L-63): a call is `pwsh.exe -Command "try { [Console]::OutputEncoding=...`
# (Codex's own opening lines up to a `}` at the line's start, then the command) under a launcher, `codex.exe --__codex-windows-mxc`, whose
# parent is the app's one `codex.exe ... app-server`; that process serves every chat of the app, so a line names the calls of them all.
# A program that a finished call left behind is ended by Codex: it was gone within 30 s.
CODEX_NT = {"session": r'^"?[^"]*?\\codex\.exe"?(?:\s|$)', "launcher": r'^"?[^"]*?\\codex\.exe"? --__codex-windows-mxc(?:\s|$)',
            "wrapper": r'(?s)^"?[^"]*?\\(?:pwsh|powershell)\.exe"? .*?-Command "try \{ \[Console\]::OutputEncoding=',
            "inner": r'(?s)\n\}\r?\n(.*?)"?\s*$', "of": "any chat of the app process"}
# t-9713 (c): posix shapes measured on a Linux host (ps -eo args=): the session is `/opt/claude-code/bin/claude ...`, a Bash call is
# its direct child `/bin/bash -c source <snapshot> ... eval '<cmd>' < /dev/null && pwd -P ...`; claude only (codex/posix unmeasured)
POSIX_ROW = {"session": r"^(?:\S*/)?claude(?:\s|$)", "wrapper": r"(?s)^(?:\S*/)?bash -c source .*\beval '",
             "inner": r"(?s)\beval '(.*)' < /dev/null"}
LONG_RUN = "forge-long-run"  # L-104: the word a declared long measuring run carries in its command line
DEFAULT_HOST = "claude"
HOSTS = {DEFAULT_HOST: {"worker_path": "subagents", "usage": "message", "wakes": True,
                        "process": {"nt": {"session": r'^"?[^"]*?\\claude\.exe"?(?:\s|$)', **NT_ROW}, "posix": POSIX_ROW}},
         "codex": {"worker_path": "own", "usage": "token_count",
                   "process": {"nt": CODEX_NT}}}
STDIN_WORDS = ("cat", "head", "tail", "more", "sort")
WAIT_LOOP = re.compile(r"(?i)\b(?:while|until)\b[\s\S]*\bsleep\b")  # read by shape_of and, inside WAITS, by wait_line

WAITS = re.compile(WAIT_LOOP.pattern + r"|\bsleep\s+(?:-s\w*\s+)?(?:(?:[6-9]\d|\d{3,})s?|\d+[mh])\b"
                   r"|\bgh\s[^\n|;&]*(?:\s--watch\b|\brun\s+watch\b)")
WAIT_SAID = ("foreground wait: the owner cannot talk to you until this command ends. Next time start it in the background,"
             " tell the owner in one line what runs, then do other work or end the turn: its end wakes you. Only a wait "
             "under a minute that the next step needs may hold the chat (the 3600 s cap of CLAUDE.md limits a wait's "
             "length; it does not let a coordinator hold the chat)")
# L-759EIN: 494 foreground calls declared 590,000 ms or more, 322 held the chat 60 s or longer (the count:
# forge/specs/reviews/20261230-notes-into-rules-plan-review.md)
LONG_MS = 590000
LONG_SAID = ("long foreground call: the owner cannot talk to you until it ends. Next time send such a call with"
             " run_in_background and end the turn: its end wakes you. Do not run this one again for that.")
SLEEP_HEADS = ("sleep", "timeout", "start-sleep")
DISPATCHERS = ("Agent", "Task")  # the tools that start a worker
COORD = re.compile(r"(?:^|[\\/])forge[\\/]+COORDINATOR\.md$", re.I)  # the general page alone, not the project's
REMIND = ("reminder: forge/COORDINATOR.md not read since the session's start, a compaction or a clear; read it "
          "before a dispatch, accept or reject")
# the moves the reminder speaks of, read from the command's text alone: a mention costs one line, a miss gets what it got before
ACT = re.compile(r"dispatch\.py|journal\.py|\bgit\b[^\n;&|]*\bcommit\b")
# a shell command that prints the page whole or from its first line is a read too: Codex has no Read tool; a peek, a count, a
# copy or a mention is none (this machine's transcripts replayed: 5 such prints)
PAGE_READ = re.compile(r"(?:^|[\n;&|]\s*)(?:cat|type|gc|get-content|head\s+-(?:n\s*)?\d{2,}|sed\s+-n\s+[\"']?1,\d{2,}p)\b[^\n;&|<>]*"
                       r"\bforge[\\/]+COORDINATOR\.md\b(?!\.\w)(?![^\n;&]*(?:\|\s*(?:wc|grep|select-string|measure-object)\b|(?<!2)>))", re.I)
# all 5 prints reached the model as their first 2 KB: Claude Code saves a longer output to a file (30.12.2026)
PRINT_CUT = ("reminder: a shell print of forge/COORDINATOR.md can be cut by the host (Claude Code shows about 2 KB of an output over "
             "30,000 characters); if it was cut, read the page whole with the Read tool before a dispatch, accept or reject")
NEW_RUN = re.compile(r"dispatch\.py\b[\s\S]*?\bnew\b")  # the cheap test: dispatch.py is loaded only past it
FORM_HEAD = "rule of this move -- forge/COORDINATOR.md, Dispatch form:"
ASTRAY = ("model: this cloud session was started for a Lead's track (role: lead in its brief) and runs on %s, the Architect's "
          "model: say so in your first message and go on; the starter restarts it or lets it run (forge/CLOUD.md)")
ONE_CALL = ("one-call reads: the last %d replies each carried a single read-only call, and every reply pays for the whole context "
            "again: send the next independent reads in one message")
READ_TOOLS = ("Read", "Grep", "Glob")
READ_MAX = 4000  # a longer shell command is not read: the shell reader's time grows with the square of the length
READ_HEADS = tuple("cat cd cut echo export grep head ls printf pwd sort tail tr uniq wc".split())
MISSING = "caps missing: forge/caps.json is absent, malformed or holds no row for role:%s (card B5); no cap is judged"


def load_rows(root):
    """The rows of forge/caps.json by role, or None when the file is absent or malformed."""
    try:
        with open(os.path.join(root, "forge", "caps.json"), encoding="utf-8") as fh:
            rows = {r["role"]: r for r in json.load(fh)}
    except (OSError, ValueError, KeyError, TypeError):
        return None
    ok = all(f in r and (r[f] is None or (type(r[f]) is int and r[f] >= 0)) for r in rows.values() for f in FIELDS)
    return rows if ok else None


def strictest(rows):
    """The worker row with the lowest value of each field (a null field is no cap)."""
    ws = [r for k, r in rows.items() if k != "main"]
    return {f: min([r[f] for r in ws if r.get(f) is not None] or [None]) for f in FIELDS}


def first_user_text(path):
    """The first user message in a Claude Code or Codex transcript, if readable."""
    try:
        with open(path, encoding="utf-8", errors="replace") as fh:
            for line in fh:
                msg = json.loads(line) if '"user"' in line or '"user_message"' in line else None
                if isinstance(msg, dict) and msg.get("type") == "event_msg":
                    event = msg.get("payload")
                    if isinstance(event, dict) and event.get("type") == "user_message":
                        text = event.get("message")
                        return text if isinstance(text, str) else None
                if isinstance(msg, dict) and msg.get("type") == "user":
                    c = (msg.get("message") or {}).get("content")
                    return c if isinstance(c, str) else "\n".join(b.get("text", "") for b in c if isinstance(b, dict))
    except (OSError, ValueError, TypeError, AttributeError):
        pass
    return None


def read_dispatch(st, path):
    """The role, handoff and task lines of the worker's dispatch; a value already read stays, an unreadable file changes nothing
    (t-2027 F12: re-read at later calls while role or handoff is still None)."""
    text = first_user_text(path) if path else None
    if text is None:
        return
    for name in ("role", "handoff", "task"):
        m = re.search(r"(?m)^%s:\s*(.+?)\s*$" % name, text)
        if m and st[name] is None:
            st[name] = clean_path(m.group(1)) if name == "handoff" else m.group(1).split()[0].strip("`")


def line_use(line):
    """(dedup key or None, context, spend, model, reads() of each call) of one transcript line; None, silent, for a line with nothing to count, a damaged
    one or a torn one. The parsed object is read as band.py reads it (usage_line); decoding and line length stay each reader's own."""
    if '"usage"' not in line:
        return None
    try:
        j = json.loads(line)
    except ValueError:
        return None
    use = message_use(j) if isinstance(j, dict) else BAD
    if use is BAD or use is SKIP:
        return None
    t = usage_tokens(use[2])
    context = t["in"] + t["cache_read"] + t["cache_write_5m"] + t["cache_write_1h"]
    content = j["message"].get("content")
    calls = [reads(b) for b in content if isinstance(b, dict) and b.get("type") == "tool_use"] if isinstance(content, list) else []
    return use[0], context, context + t["out"], use[1], calls


def reads(call):
    """True for a tool call that only reads. Anything unsure is False and breaks the streak; so is any fault, the import's too: an
    error out of here would let a worker past its cap. Residuals, read as reads: a command inside backticks, a write by an option or a
    second name (`sort -o`, `git diff --output`, `sed --in-place=`, sed's `w`, `uniq a b`)."""
    try:
        name = call.get("name")
        if name in READ_TOOLS:
            return True
        if name not in SHELLS:
            return False
        cmd, ps = call["input"]["command"], name == "PowerShell"
        if len(cmd) > READ_MAX:
            return False
        sys.modules.setdefault("budget", sys.modules[__name__])  # foreign_write imports budget: run as a script, no second copy
        import foreign_write as fw  # late: a shell call alone is read by the shell reader
        segs = [e for e in fw.events(cmd, ps) if e[0] == "seg"]
        cmds = [fw.parse(e[1], "", ps) for e in segs]
        return (all(to == "/dev/null" for e in segs for to in e[2]) and any(c and c.head not in ("cd", "export") for c in cmds)
                and all(c is None or reads_too(fw, c) for c in cmds))
    except Exception:
        return False


def reads_too(fw, c):
    """One parsed segment of a shell command reads only."""
    if c.head == "sed":
        return any(re.match(r"-[A-Za-z]*n", a) for a in c.args) and not fw.writes(c.head, c.args, c.ps)
    if c.head == "git":
        at = fw.git_target(c.args, c.cwd, c.env).i
        return "".join(c.args[at:at + 1]) in ("status", "log", "diff", "show")
    return c.head in READ_HEADS


def codex_use(line):
    """Return the last input size and cumulative spend from a Codex token_count event."""
    if '"token_count"' not in line:
        return None
    try:
        row = json.loads(line)
        event = row["payload"]
        if row["type"] != "event_msg" or event["type"] != "token_count":
            return None
        info = event["info"]
        context = info["last_token_usage"]["input_tokens"]
        spend = info["total_token_usage"]["total_tokens"]
    except (ValueError, TypeError, KeyError):
        return None
    if type(context) is int and type(spend) is int and 0 <= context <= spend:
        return context, spend
    return None


def scan(path, st, codex=False):
    """Advance st (offset, ctx, spend) over the complete new lines. False when the file cannot be read. A message's usage is
    counted once (t-2027 F1, B12's rule): a real transcript repeats it on one line per content block, consecutively."""
    try:
        with open(path, "rb") as fh:
            if st["offset"] > os.fstat(fh.fileno()).st_size:
                st.update(offset=0, ctx=None, spend=0, last_id=None, calls=[], chain=0)
            fh.seek(st["offset"])
            data = fh.read()
    except OSError:
        return False
    cut = data.rfind(b"\n") + 1
    for line in data[:cut].decode("utf-8", "replace").split("\n"):
        if codex:
            usage = codex_use(line)
            if usage is not None:
                st["ctx"], st["spend"] = usage
            continue
        use = line_use(line)
        if use:
            take(st, *use)
    st["offset"] += cut
    return True


def take(st, ident, context, spend, model, calls):
    """One usage line into the state; the first line of a new reply closes the one before."""
    if ident is None or ident != st["last_id"]:
        close_reply(st)
        st["spend"] += spend
    st["ctx"], st["model"], st["last_id"] = context, model, ident
    st["calls"] += calls


def close_reply(st):
    """A reply of one read-only call lengthens the streak; any other ends it, and its line may come again."""
    if st["calls"] == [True]:
        st["chain"] += 1
    else:
        st["chain"] = 0
        st["said"] = [x for x in st["said"] if x != "chain"]
    st["calls"] = []


def spend_text(st):
    """The spend as printed and journaled: `unmeasured` while no usage line was read (an unknown spend is never zero)."""
    return "unmeasured" if st["ctx"] is None else "%d" % st["spend"]


def fresh():
    return {"t0": None, "offset": 0, "ctx": None, "spend": 0, "last_id": None, "role": None, "handoff": None, "task": None,
            "said": [], "hung_at": None, "last_at": None, "model": None, "step": 0, "calls": [], "chain": 0}


def shaped(got):
    """The state when got has the state's shape (t0 a number, each field of its type, said a list of str), else None."""
    st = {**fresh(), **got} if isinstance(got, dict) else {"t0": None}
    ok = all(isinstance(st[k], t) for k, t in SHAPE.items() if k in st) and st["offset"] >= 0
    if not (ok and all(isinstance(x, str) for x in st["said"])):
        return None
    if isinstance(got, dict) and "step" not in got:  # the old shape: the transcript is read once again, the clock and marks stay
        st.update(offset=0, ctx=None, spend=0, last_id=None)
    return st


def attempt(n, fn):
    """fn() tried up to n times on OSError, a short backoff before each retry and none after the last (t-2032 N4, Q7)."""
    for i in range(n):
        try:
            return fn()
        except OSError:
            if i == n - 1:
                raise
            time.sleep(0.005 * 2 ** (i + 1))


def state_of(path):
    """The sidecar state, fresh when the file is absent; None when it EXISTS and cannot be read or is not of the state's shape
    (t-2032 N1: the caller treats a worker as cut). Tried three times: a writer's os.replace holds the file for a moment on
    Windows; a parse error is not retried (the save is atomic, so it is no torn write)."""
    def read():
        if not os.path.exists(path):
            return fresh()
        with open(path, encoding="utf-8") as fh:
            return shaped(json.load(fh))
    try:
        return attempt(TRIES_READ, read)
    except (OSError, ValueError):
        return None


def call_of(payload):
    """(tool name, tool input as a dict) of the hook input."""
    ti = payload.get("tool_input")
    return payload.get("tool_name"), ti if isinstance(ti, dict) else {}


def edit_paths(ti):
    paths = ti.get("file_paths")
    if isinstance(paths, list):
        return [p for p in paths if isinstance(p, str)]
    path = ti.get("file_path")
    return [path] if isinstance(path, str) else []


def tampers(payload):
    """`write` when a call's Write/Edit path names logs/budget/, `shell` when its shell command does, else None (t-2032 N1 (a):
    the state is the hook's alone; t-2036 T1: a shell command is refused for its call only, a write is a cut)."""
    tool, ti = call_of(payload)
    cmd = ti.get("command")
    if tool in ("Write", "Edit") and any(TAMPER.search(os.path.normpath(p)) for p in edit_paths(ti)):
        return "write"
    return "shell" if tool in SHELLS and isinstance(cmd, str) and TAMPER.search(cmd) else None


def shell_door(root, session, role, st, payload, worker):
    """The refusal text of a worker's shell command naming logs/budget/, else None: refused for this call only, journaled once
    as `refuse`, never a cut (t-2036 T1, Lead ruling)."""
    if not worker or tampers(payload) != "shell":
        return None
    if "shell_state" not in st["said"]:
        st["said"].append("shell_state")
        HIO.journal(root, "refuse", "budget", session, "role:%s a shell command names logs/budget/; refused for this call" % role,
                    st["task"] or "unknown")
    return SHELL_TEXT


def allowed(payload, handoff):
    """The three moves that pass at a cut."""
    tool, ti = call_of(payload)
    if tool == "SubagentHandback":
        return True
    if tool in ("Write", "Edit"):
        paths, cwd = edit_paths(ti), payload.get("cwd")
        return bool(handoff and paths) and all(norm(p, cwd) == norm(handoff, cwd) for p in paths)
    cmd = ti.get("command")
    return tool in SHELLS and isinstance(cmd, str) and bool(PLAIN_GIT.match(cmd))


def clean_path(p):
    """A dispatch header path without its decoration: backticks, quotes, a trailing ` (new)` (L-142 b)."""
    p = re.sub(r"\s*\(new\)\s*$", "", p.strip().strip("`'\"").strip())
    return p.strip().strip("`'\"").strip()


def norm(p, cwd):
    """One comparable form of a path: backslashes as slashes, a drive letter in lower case, a relative path under cwd (L-142 b:
    the same file printed as `C:\\r\\x.md`, `c:/r/x.md` or `x.md` is one path, on any OS the hook runs on)."""
    out = re.sub(r"^[A-Za-z]:", lambda m: m.group(0).lower(), HIO.path_form(clean_path(p), cwd if isinstance(cwd, str) else ""))
    return out.lower() if os.name == "nt" else out  # F4: the old normcase reach on the owner's Windows host; posix stays case-exact


def coordinator_line(st, payload):
    """main only (wl-21): until forge/COORDINATOR.md is read (the Read tool or a shell PAGE_READ), the reminder at every
    Agent/Task call, at every shell call whose command names ACT, and once at the first other shell call (one print alone came
    before the wrong move, retro 30.12.2026); session_start.py clears both marks on compact and clear. A print, never a refusal."""
    tool, ti = call_of(payload)
    if "coord_read" in st["said"]:
        return []
    cmd = ti.get("command")
    shell = cmd if tool in SHELLS and isinstance(cmd, str) else ""
    act = tool in DISPATCHERS or ACT.search(shell)
    printed = not act and "<<" not in shell and PAGE_READ.search(shell)
    if printed or tool == "Read" and COORD.search(str(ti.get("file_path", "")).strip()):
        st["said"].append("coord_read")
        return [PRINT_CUT] if printed else []
    if act:
        return [REMIND]
    if tool in SHELLS and "coord_told" not in st["said"]:
        st["said"].append("coord_told")
        return [REMIND]
    return []


def form_line(st, payload, root, worker=False):
    """main only (L-631EVD): the Dispatch form section, once a session (mark `form_told`), at the first shell call that runs
    `dispatch.py new`. As context, so a redirect of that command hides nothing. session_start.py clears the mark. A section not
    readable: its reason line, no mark. Any error: no line, no mark. A lost state: it repeats; no caps row: it may repeat."""
    tool, ti = call_of(payload)
    cmd = str(ti.get("command", ""))
    if worker or tool not in SHELLS or "form_told" in st["said"] or not NEW_RUN.search(cmd):
        return []
    try:
        page = HIO.tool_module("dispatch")
        if not page.runs_new(cmd):
            return []
        text, whole = page.form_text(root)
    except (Exception, SystemExit):  # a print never fails a tool call
        return []
    if not whole:
        return [text]
    st["said"].append("form_told")
    return [FORM_HEAD + "\n" + text]


def new_warn(st, measure, use, warn, is_main):
    """True when this call owes a warn: a worker once per measure; main at the warn row and each further STEP, per measure."""
    if is_main:
        key = "level_" + measure
        old, st[key] = st.get(key, 0), max((use - warn) // STEP + 1, st.get(key, 0))
        return st[key] > old
    if measure in st["said"]:
        return False
    st["said"].append(measure)
    return True


def judge(st, row, now, is_main):
    """The cap events of this call: [(kind, measure, use, cap)] in kind warn / cut. main is never cut (the card, held by code)."""
    out = []
    for measure, use in (("tokens", st["ctx"]), ("wall", int(now - st["t0"]))):
        warn, stop = (row.get(f) for f in NAMES[measure])
        if use is None:
            continue
        if stop is not None and use >= stop and not is_main:
            out.append(("cut", measure, use, stop))
        elif warn is not None and use >= warn and new_warn(st, measure, use, warn, is_main):
            out.append(("warn", measure, use, warn))
    return out


def keeps_tokens(root):
    """The key journal_tokens of the checkout the journal line goes to, asked only for a line with a spend; a fault reads as false."""
    try:
        values, faults, _ = HIO.project_keys(HIO.journal_root(root), ("journal_tokens",))
        if not faults:
            return values["journal_tokens"]
        why = faults["journal_tokens"]
    except Exception as exc:
        why = repr(exc)
    print("budget: no spend journaled, key journal_tokens not read: %s" % why, file=sys.stderr)
    return False


def journal_note(root, note):
    """A note as journaled: without its closing spend unless the project keeps token counts."""
    return note if keeps_tokens(root) else re.sub(r" spend \S+$", "", note)


def tell(root, session, role, st, events, is_main=False):
    """The lines for the agent, each journaled as cap_warning or cut; returns (warn lines, cut lines)."""
    warns, cuts = [], []
    for kind, measure, use, cap in events:
        unit = " s" if measure == "wall" else ""
        note = "role:%s %s %d of %d%s spend %s" % (role, measure, use, cap, unit, spend_text(st))
        if kind == "cut":
            cuts.append(cut_once(root, session, st, note))
        else:
            # t-9620: main's warn must not say "hand back" -- the Lead stopped work on it (COORDINATOR ~300K line)
            warns.append(note + ("; " + MAIN_WARN % (use // 1000 if measure == "tokens" else use) if is_main else "; write what is done, hand back the rest"))
            HIO.journal(root, "cap_warning", "budget", session, journal_note(root, note), st["task"] or "unknown")
    return warns, cuts


def cut_once(root, session, st, note):
    """A cut: sticky in the sidecar, journaled once; returns the note as shown, with its spend."""
    if "cut" not in st["said"]:
        st["said"].append("cut")
        HIO.journal(root, "cut", "budget", session, journal_note(root, note), st["task"] or "unknown")
    return note


def once(st, key, text, lines):
    if key not in st["said"]:
        st["said"].append(key)
        lines.append(text)


def main_key(session_id):
    return "main-%s" % session_id


def sidecar(root, key):
    """The ONE builder of a state file path (evaluate, failed_role, clear_marks; t-2124 N3)."""
    return os.path.join(root, "logs", "budget", key + ".json")


def host_row(payload):
    """The HOSTS row of the input's forge_host: absent, None, "", another type or an unknown name read as the default host's."""
    h = payload.get("forge_host")
    return HOSTS.get(h if isinstance(h, str) else DEFAULT_HOST, HOSTS[DEFAULT_HOST])


def wait_line(payload):
    """main only: one advice line beside a foreground shell call, on a host that wakes the session at the end of a background
    command: WAIT_SAID when it waits (row F32; text after `<<` is not read: it is mostly a file being written), else LONG_SAID
    when its declared timeout is LONG_MS or more. Not beside `dispatch.py new`: the form printed there fills the room. Never a
    refusal; its own fault costs this line only, never budget's other lines or the state save."""
    try:
        tool, ti = call_of(payload)
        cmd, ms = ti.get("command"), ti.get("timeout")
        if tool not in SHELLS or not isinstance(cmd, str) or ti.get("run_in_background") is True or not host_row(payload).get("wakes"):
            return []
        if NEW_RUN.search(cmd):
            return []
        if WAITS.search(cmd[:READ_MAX].split("<<", 1)[0]):
            return [WAIT_SAID]
        return [LONG_SAID] if isinstance(ms, (int, float)) and ms >= LONG_MS else []
    except Exception as exc:  # a print never fails a tool call
        print("budget: wait line not judged: %r" % exc, file=sys.stderr)
        return []


def keys(payload):
    """(worker?, state key, transcript path or None); the key is None when no safe id exists."""
    sid, aid = payload.get("session_id"), payload.get("agent_id")
    worker = isinstance(aid, str) and bool(aid)
    key = aid if worker else main_key(sid)
    if worker and host_row(payload)["worker_path"] == "own":
        path = payload.get("transcript_path")
        return worker, key, path if isinstance(path, str) and path else None
    tp = payload.get("transcript_path")
    if not (isinstance(tp, str) and tp):
        return worker, key, None
    if not worker:
        return worker, key, tp
    sub = os.path.join(tp[:-6] if tp.endswith(".jsonl") else tp, "subagents", "agent-%s.jsonl" % aid)
    return worker, key, sub


def map_role(role, rows):
    """A worker's role as notes print it: its dispatch role when caps.json holds that worker row, else unknown. The ONE mapping
    of cap notes, hook_failed notes and the dispatch caps line (t-2032 N2)."""
    return role if rows and role in rows and role != "main" else "unknown"


def row_of(rows, worker, role):
    """The row a caller's caps come from, None when it has none (t-2032 N3, the ONE usability test of the hook and dispatch.py):
    main its main row; a worker its role's row; an unknown role the strictest worker row, None with no worker row."""
    if rows is None:
        return None
    if not worker:
        return rows.get("main")
    if role != "unknown":
        return rows[role]
    return strictest(rows) if any(k != "main" for k in rows) else None


def pick_row(st, rows, worker, info):
    """(role, row or None): main, the worker's row, or the strictest worker row said once for an absent or unknown role."""
    if not worker:
        return "main", row_of(rows, False, "main")
    role = map_role(st["role"], rows)
    if role == "unknown":
        once(st, "role", "role unknown -- strictest row", info)
    return role, row_of(rows, True, role)


def verdict(payload, st, role, cuts):
    """The cut lines still standing after the allowed moves: a cut worker's three moves pass, never a tampering call."""
    if "cut" not in st["said"]:
        return cuts
    if allowed(payload, st["handoff"]) and not tampers(payload):
        return []
    return cuts or ["cut earlier; role:%s spend %s" % (role, spend_text(st))]


def caps_text(row, tokens=None, wall=0):
    """The limits line a worker sees. Two critics (27.11.2026) read `wall 2880/3600 s` as time already used and stopped at once
    (t-2110): it now says `limits`, and states the use now beside them. Dispatch time: nothing used (tokens unmeasured, 0 s)."""
    cap = tuple("none" if row[f] is None else row[f] for f in FIELDS)
    return "limits: tokens %s/%s, wall %s/%s s (used now: tokens %s, wall %d s) -- at a limit: hand back done and not done" % (
        cap + ("unmeasured" if tokens is None else tokens, wall))


MISS = "caps: missing -- forge/caps.json (B5)"


def caps_line(root, role):
    """The ONE caps line of a dispatch header (dispatch.py imports it; t-2027 F10): the role's row, the strictest worker row
    with the note `role unknown -- strictest row` for an absent or unknown role, MISS when the role has no usable row (row_of)."""
    rows = load_rows(root)
    role = map_role(role, rows)
    row = row_of(rows, True, role)
    if row is None:
        return MISS
    return caps_text(row) + ("; role unknown -- strictest row" if role == "unknown" else "")


def begin(st, worker, path):
    """Stamp t0 at the first call; read the dispatch while role or handoff is unknown (t-2027 F12). True at the first call."""
    first = st["t0"] is None
    if first:
        st["t0"] = time.time()
    if worker and (first or st["role"] is None or st["handoff"] is None):
        read_dispatch(st, path)
    return first


def resumed(st, row, now, worker, info):
    """L-142 (a): a gap between two calls longer than wall_stop_s is a resume, not a slow worker: the wall clock restarts and the
    wall mark goes, and the cut mark too unless a forced cut (cut_forced: tamper or lost state, t-2032 N1) stands; a token cut recurs by itself. Nothing is journaled. Stamps last_at for the next call."""
    gap, stop = now - st["last_at"] if st.get("last_at") else 0, row.get("wall_stop_s")
    st["last_at"] = now
    if worker and stop is not None and gap > stop:  # begin() stamped t0 before this (F6)
        st["t0"] = now
        keep = "cut_forced" in st["said"]  # F1: a resume must not lift a cut that judge() cannot re-derive
        st["said"] = [x for x in st["said"] if x != "wall" and (keep or x != "cut")]
        info.append("wall clock restarted: %d s between two calls is a resume, not a slow worker" % gap)


def measure(st, path, first, info, codex=False):
    """Scan the transcript; an unmeasured context is said once (an unknown spend is never read as zero)."""
    if not (path and scan(path, st, codex)):
        once(st, "unmeasured", "tokens unmeasured: the transcript is absent or unreadable; the wall cap still applies", info)
    elif st["ctx"] is None and not first:
        once(st, "nousage", "tokens unmeasured: the transcript holds no usage line; the wall cap still applies", info)


def cloud():
    """The one cloud test is the start hook's; any fault reads as not a cloud host."""
    try:
        import session_start  # late: asked at a new model or a passed step alone
        return bool(session_start.cloud_text(os.environ)[0])
    except Exception:
        return False


def positive(v):
    return type(v) is int and v > 0


def astray(root, model, path):
    """[ASTRAY] for a track whose brief says `role: lead` on the model agents/architect.md binds, when the settings bind the Lead
    to another; [] in any doubt."""
    try:
        with open(os.path.join(root, ".claude", "agents", "architect.md"), encoding="utf-8") as fh:
            bound = re.search(r"(?m)^model:[ \t]*(\S+)", fh.read()).group(1).strip("'\"")
        with open(os.path.join(root, ".claude", "settings.json"), encoding="utf-8") as fh:
            lead = json.load(fh)["model"]
        brief = fresh()
        read_dispatch(brief, path)
        same = lead.split("[")[0]  # an alias, a full id or one with a suffix may name the same model
        if bound and bound in model and same not in model and model not in same and brief["role"] == "lead":
            return [ASTRAY % model]
    except Exception:
        pass
    return []


def model_mark(root, role, st, path):
    """(the session_model mark owed or None, lines): once per model this state saw; the mark in `said` on any host."""
    model = st["model"]
    if not model or "model:" + model in st["said"]:
        return None, []
    st["said"].append("model:" + model)
    if not cloud():
        return None, []
    return ("session_model", "role:%s model:%s" % (role, model)), astray(root, model, path) if role == "main" else []


def spend_mark(root, role, st, step):
    """The session_spend mark owed or None: one for all the steps passed at once."""
    passed = st["spend"] // step if positive(step) else 0
    if passed <= st["step"]:
        return None
    st["step"] = passed
    return ("session_spend", "role:%s spend %d" % (role, st["spend"])) if cloud() and keeps_tokens(root) else None


def asides(root, role, st, path, rows, info):
    """The (event, note) pairs to journal after the save; the advice lines go into info. A fault here skips no cap."""
    owed = []
    try:
        row = rows.get("main") or {}
        mark, lines = model_mark(root, role, st, path)
        owed += [mark] if mark else []
        info += lines
        mark = spend_mark(root, role, st, row.get("spend_step"))
        owed += [mark] if mark else []
        if positive(row.get("read_chain")) and st["chain"] >= row["read_chain"]:
            once(st, "chain", ONE_CALL % st["chain"] + (", or give the search to a scout" if role == "main" else ""), info)
    except Exception as exc:
        print("budget: marks not judged: %r" % exc, file=sys.stderr)
    return owed


def cause_of(lost, worker, payload):
    """The cut a worker's state forces on this call, or None (t-2032 N1: a state that cannot be proved is a cut, not a pass)."""
    if lost:
        return LOST
    return TAMPERED if worker and tampers(payload) == "write" else None


def claim(st, now, period):
    """B17 (f) (a): True when this main call owes a hung check. The first call only starts the period; AT the period acts; a
    clock gone back re-arms. A due call stamps `hung_at` here, so evaluate's one save is the claim (no lock file, Q6)."""
    at = st.get("hung_at")
    if at is None:
        st["hung_at"] = now
        return False
    due = now - at >= period or now < at
    if due:
        st["hung_at"] = now
    return due


def said_edit(sp, edit):
    """The ONE re-read save of `said`: read the sidecar again, said = edit(said), save only when it changed. A vanished or
    unreadable sidecar is never recreated (t0 None would restart the clock). Never raises."""
    try:
        st = state_of(sp) if os.path.exists(sp) else None
        new = edit(list(st["said"])) if st is not None else None
        if new is not None and new != st["said"]:
            st["said"] = new
            save(sp, st)
    except Exception:  # noqa: BLE001 -- a mark must not fail a tool call
        pass


def clock_text(created):
    return time.strftime("%H:%M:%S", time.localtime(created))


def shape_of(inner, cmd, kids):
    """A hint for the Lead, never a verdict: stdin | wait-loop | sleep | -. Kids are read first, then the inner
    command (on this host the started program is not a descendant of the Bash wrapper: N0)."""
    heads = [HIO.head(k[3]).lower() for k in kids]
    word = inner.strip().lower()
    if any(re.sub(r"\.exe$", "", h) in STDIN_WORDS for h in heads) or word in STDIN_WORDS:
        return "stdin"
    if WAIT_LOOP.search(inner or cmd):
        return "wait-loop"
    if any(h.startswith(SLEEP_HEADS) for h in heads) or word.split(" ")[0] in SLEEP_HEADS[:2] or "Start-Sleep" in inner:
        return "sleep"
    return "-"


def inner_of(row, cmd):
    """The command inside a wrapper (the group of the host's `inner` that matched, over the cut command), else the head."""
    m = re.search(row["inner"], cmd)
    return m.group(m.lastindex) if m else HIO.head(cmd)


def kids_of(by, pid):
    """The descendants of pid by valid_parent, oldest first."""
    kids, todo, seen = [], [pid], {pid}
    while todo:
        up = todo.pop()
        for r in by.values():
            p = HIO.valid_parent(by, r)
            if p and p[0] == up and r[0] not in seen:
                seen.add(r[0])
                kids.append(r)
                todo.append(r[0])
    return sorted(kids, key=lambda r: (r[2], r[0]))


def call_text(r, row, by, now, rows_max):
    inner = inner_of(row, r[3])
    kids = kids_of(by, r[0])
    text = "%d@%s %s %s %s" % (r[0], clock_text(r[2]), HIO.age(now - r[2]), shape_of(inner, r[3], kids), HIO.clip(inner))
    if kids:
        text += " > " + ", ".join("%d %s" % (k[0], HIO.clip(HIO.head(k[3]))) for k in kids[:rows_max])
    return text + (" > +%d" % (len(kids) - rows_max) if len(kids) > rows_max else "")


def caller_of(by, r, row):
    """The process that asked for call r: its parent, or the parent of the host's launcher between them; None when it is gone."""
    p = HIO.valid_parent(by, r)
    return HIO.valid_parent(by, p) if p and "launcher" in row and re.search(row["launcher"], p[3]) else p


def hung_lines(rows, row, now, lim, said):
    """([lines], orphan mark or None) from one listing: this session's old calls, and the dead sessions' calls once per
    session process."""
    by = {r[0]: r for r in rows}
    chain = HIO.ancestors(by)
    sess = next((by[p] for p in chain[1:] if re.search(row["session"], by[p][3])), None)
    if sess is None:
        return ["hung check: ? (no session process among the hook's ancestors)"], None
    old = [r for r in rows if r[0] not in chain and re.search(row["wrapper"], r[3]) and now - r[2] > lim["hung_after_s"]]
    old.sort(key=lambda r: (r[2], r[0]))
    own = [r for r in old if (caller_of(by, r, row) or (None,))[0] == sess[0]]
    long = [r for r in own if LONG_RUN in r[3] and now - r[2] <= 4 * lim["hung_after_s"]]
    own = [r for r in own if r not in long]
    mark = "hung_orphans:%d@%d" % (sess[0], sess[2])
    orphans = [r for r in old if caller_of(by, r, row) is None] if mark not in said else []
    declared = ["long run: pid %d, %d s: %s" % (r[0], now - r[2], HIO.clip(inner_of(row, r[3]))) for r in long]
    return declared + own_line(own, sess, by, row, now, lim) + orphan_line(orphans, row, now, lim["rows_max"]), None if mark in said else mark


def own_line(own, sess, by, row, now, lim):
    """The `hung?` line for this session's old calls, as a list of 0 or 1 lines."""
    n = lim["rows_max"]
    items = [call_text(r, row, by, now, n) for r in own[:n]]
    more = " and %d more" % (len(own) - n) if len(own) > n else ""
    return ["hung?: %d tool calls of %s %d older than %d s: %s%s -- check pid, start and command, then stop by pid "
            "or leave it (the Lead); a run started on purpose ends its command with '# %s' and shows as long run: until %d s" % (
                len(own), row.get("of", "session"), sess[0], lim["hung_after_s"], "; ".join(items), more, LONG_RUN, 4 * lim["hung_after_s"])] if own else []


def orphan_line(orphans, row, now, n):
    """The line for the dead sessions' calls, as a list of 0 or 1 lines."""
    items = ["%d@%s %s %s" % (r[0], clock_text(r[2]), HIO.age(now - r[2]), HIO.clip(inner_of(row, r[3]))) for r in orphans[:n]]
    return ["orphan calls (parent gone, not this session): %s%s -- as an old processes row marked parent gone" % (
        "; ".join(items), " and %d more" % (len(orphans) - n) if len(orphans) > n else "")] if orphans else []


def hung_check(sp, payload, st, now, lim):
    """B17 (f): the lines of one due check. An unknown is `hung check: ? (why)`, never silence (AR-27); an own error too."""
    try:
        h = payload.get("forge_host")
        if h is not None and not isinstance(h, str):
            return ["hung check: ? (forge_host not a string: %s)" % type(h).__name__]
        name = h or DEFAULT_HOST
        row = HOSTS.get(name, {}).get("process", {}).get(os.name)
        if row is None:
            return ["hung check: ? (no process row for %s on %s)" % (HIO.clip(name), os.name)]
        rows, _, why = HIO.process_list(now, lim["process_list_timeout_s"])
        if rows is None:
            return ["hung check: ? (%s)" % why]
        rows = [(r[0], r[1], r[2], r[3][:HIO.CMD_MAX]) for r in rows]
        lines, mark = hung_lines(rows, row, now, lim, st["said"])
        if mark:
            said_edit(sp, lambda s: s if mark in s else s + [mark])
        return lines
    except Exception as exc:  # noqa: BLE001 -- budget's own lines are never lost to the check
        return ["hung check: ? (own error: %s)" % HIO.clip(repr(exc))]


def claim_due(st, worker):
    """(limits, hung_at before the claim, due): the period claim of the hung check; a worker never lists."""
    lim, claimed = HIO.limits()[0], st.get("hung_at")
    return lim, claimed, not worker and claim(st, time.time(), lim["hung_check_period_s"])


def hung_tail(sp, payload, st, claim_state, save_first):
    """The hung-check lines of a due call. With save_first (caps missing: nothing was saved before) the claim is saved first;
    t0 persists too."""
    lim, claimed, due = claim_state
    if save_first and st.get("hung_at") != claimed:
        save(sp, st)
    return hung_check(sp, payload, st, time.time(), lim) if due else []


def write_marks(root, session, task, marks):
    for event, note in marks:
        HIO.journal(root, event, "budget", session, note, task)


def evaluate(payload, root):
    """(exit code, stderr text, additionalContext lines)."""
    rows = load_rows(root)
    worker, key, path = keys(payload)
    if not isinstance(key, str) or not SAFE.fullmatch(key):
        return 0, "", ["budget not checked: no safe worker or session id"]
    sp = sidecar(root, key)
    st = state_of(sp)
    if st is None and not worker:  # main is never cut: nothing is judged, nothing is written
        return 0, "", ["%s: %s; main is never cut, no cap is judged on this call" % (LOST, sp)] + form_line(fresh(), payload, root)
    lost, info, session = st is None, [], payload.get("session_id")
    st = st or fresh()
    first = begin(st, worker, path)
    lim, claimed, due = claim_due(st, worker)  # BEFORE the one save: the claim
    role, row = pick_row(st, rows, worker, info)
    if row is None:
        return 0, "", [MISSING % role] + form_line(st, payload, root, worker) + hung_tail(sp, payload, st, (lim, claimed, due), True)
    resumed(st, row, time.time(), worker, info)
    at = len(info)
    measure(st, path, first, info, host_row(payload)["usage"] == "token_count")
    if worker and first and not lost:  # after measure: the line states the use now
        info.insert(at, caps_text(row, st["ctx"], int(time.time() - st["t0"])))
    marks = asides(root, role, st, path, rows, info)
    warns, cuts = tell(root, session, role, st, [] if lost else judge(st, row, time.time(), not worker), not worker)
    cause = cause_of(lost, worker, payload)
    forced = [cut_once(root, session, st, "role:%s %s spend %s" % (role, cause, spend_text(st)))] if cause else []
    if cause and "cut_forced" not in st["said"]:
        st["said"].append("cut_forced")
    cuts = verdict(payload, st, role, forced + cuts)
    door = None if cuts else shell_door(root, session, role, st, payload, worker)
    remind = [] if worker or lost else coordinator_line(st, payload) + form_line(st, payload, root) + wait_line(payload)
    save(sp, st)  # a lost state is rewritten here as a cut state, so the next call reads it
    write_marks(root, session, st["task"], marks)  # after the save: a hook stopped while it journals repeats no mark
    if cuts:
        return 2, "\n".join([CUT_TEXT % cuts[0]] + info), []
    if door:
        return 2, "\n".join([door] + info + warns), []  # t-2045 F1: tell() journaled the warn and marked it said; show it now
    return 0, "", info + warns + remind + hung_tail(sp, payload, st, (lim, claimed, due), False)  # after the save


def clear_marks(root, session_id, names):
    """The ONE writer of a main session's state besides `evaluate` (A22): drops `names` from `said` (an entry equal to a name or
    starting `<name>:`), so a reminder may fire once more (session_start.py after a compaction or clear, wl-21). Goes through
    said_edit (state_of and save: save's os.replace retry and temporary-file clean-up, t-2032 N4). An absent, unreadable or
    foreign-shaped file, or an unsafe id, is nothing to clear. Never raises."""
    if not isinstance(session_id, str) or not SAFE.fullmatch(session_id):
        return
    said_edit(sidecar(root, main_key(session_id)),
              lambda said: [x for x in said if not any(x == n or x.startswith(n + ":") for n in names)])


def save(sp, st):
    """Atomic: a temporary file, then os.replace retried (t-2032 N4); on final failure the temporary file is removed and the
    failure printed."""
    tmp = "%s.%d.tmp" % (sp, os.getpid())
    try:
        os.makedirs(os.path.dirname(sp), exist_ok=True)
        with open(tmp, "w", encoding="utf-8") as fh:
            json.dump(st, fh)
        attempt(TRIES_SAVE, lambda: os.replace(tmp, sp))
    except OSError as exc:
        print("budget: state not written: %s" % exc, file=sys.stderr)
        with contextlib.suppress(OSError):
            os.remove(tmp)


def failed_role(payload, root):
    """The role for a hook_failed note (t-2027 F3): main, else the worker's recorded role mapped as cap notes map it (t-2032
    N2). Never raises."""
    try:
        aid = payload.get("agent_id")
        if not (isinstance(aid, str) and aid):
            return "main"
        st = state_of(sidecar(root, aid)) or fresh()
        return map_role(st["role"], load_rows(root))
    except Exception:  # noqa: BLE001 -- a note about a failure must not fail
        return "unknown"


def body(payload, note, root):
    if payload is None:
        print("budget not checked: %s" % note, file=sys.stderr)
        return 0
    try:
        code, err, info = evaluate(payload, root)
    except Exception as exc:  # noqa: BLE001 -- the hook never refuses on its own error
        print("budget not checked: own error: %r" % exc, file=sys.stderr)
        HIO.journal(root, "hook_failed", "budget", payload.get("session_id"),
                    "role:%s budget: %r" % (failed_role(payload, root), exc))
        return 0
    if err:
        print(err, file=sys.stderr)
    if info:
        print(json.dumps({"hookSpecificOutput": {"hookEventName": "PreToolUse", "additionalContext": "\n".join(info)}}))
    return code


def run(v, n, argv):
    return HIO.run_root("budget", __doc__, os.path.dirname(os.path.dirname(HERE)), argv, lambda root: body(v, n, root))


if __name__ == "__main__":
    sys.exit(HIO.guard(lambda v, n: run(v, n, sys.argv[1:]), "warn", "json", HIO.arg_root(os.path.dirname(os.path.dirname(HERE)), sys.argv[1:])))
