# card: C1-5
# hook: PostToolUse
"""PostToolUse hook on the Agent tool: writes the journal `dispatch` line after a launch returns, so the Lead
spends no turn on it. It writes ONLY `dispatch` (accept, reject, return stay the Lead's) and never blocks: exit 0 always.

dispatch_line.py [--root D]   the tool call JSON arrives on the input. The description (tool_input.description) is
`<role>: ... t-<n> ...`: role = the prefix (builder|critic|designer|scout), task = the first `t-<n>` token. The handle = the
agent id of the launch: the tool response's `agentId` key, else the measured async launch marker in its text (measured on a real
async launch result of this harness: toolUseResult {"isAsync":true,"status":"async_launched","agentId":"a8f0..."} and the text
"agentId: a8f0... (internal ID ...)"). Note: `role:<role> handle:<id>`, plus `node: <id>` when the description names one
(`node: <id>`), `reviewed:<sha>` for a review and `replaces:<old handle>` for a replacement. Worker launches are ignored.
A launch whose agent type is no role of ours is a tool and gets no line, unless its description opens with a role word of ours and a colon and its prompt holds a `task: t-<n>` header line
(a scout started as general-purpose for the web, retro e2b4c431). No task id, an unknown role, an unloadable role table or node grammar or no agent id -> no line, one stderr note.
No session id -> no line (journal.py's own rule), told as such with the hand-written journal.py door; journal busy -> a note with the command to run again; refusing -> a note. Every no-line case is said on stderr AND
as additionalContext on stdout (the Lead sees only the latter). An unreadable input -> the same note, once from this body.
"""
import json
import os
import re
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from hio import io as HIO  # noqa: E402


def load_tools():
    """(roles, NODE): the role table is dispatch.py's and the `node:` grammar is journal.py's NODE_RE (L-438PKP F1: one grammar for
    the writer here; journal.py holds it), through the one import helper. It raises; plan's except tells it."""
    return load_roles(), HIO.tool_module("journal").NODE_RE


def load_roles():
    """The role table is dispatch.py's (t-2109 F2: one copy), through the one import helper (t-2141 a1: a by-path load was a
    third lazy-import form). It raises; body's except tells a broken dispatch.py (G1). One hook run is one process: no stale module."""
    return tuple(HIO.tool_module("dispatch").ROLES)

# journal.py's TID text, byte for byte: the hook launches only ids the issuer counts (t-2133 N6); not imported, so a broken
# journal.py never kills the hook before its guard (G1)
TASK = re.compile(r"(?<![A-Za-z0-9-])t-(\d+)(?:[A-Z]{3})?(?![^\W_])")
HEADER = re.compile(r"^task:[ \t]*t-\d", re.M)  # the first line dispatch.py `new` prints, in the launch text itself
REVIEWED = re.compile(r"\breviewed:\s*([0-9a-fA-F]{4,40})\b")
REPLACES = re.compile(r"\breplaces:[ \t]*([A-Za-z0-9_.@:-]+)")
HEX = re.compile(r"[0-9a-fA-F]+")
# Only the measured harness launch message is a handle carrier; a worker report may quote an agentId.
ASYNC_AGENT_ID = re.compile(r"\AAsync agent launched successfully\.\s+agentId:[ \t]*([0-9a-fA-F]+)[ \t]+\(internal ID\b")


def agent_id(resp):
    """The launch's agent id from a tool response (a dict with `agentId`, a string, or content blocks of text), else None."""
    if isinstance(resp, dict):
        v = resp.get("agentId")
        if isinstance(v, str) and HEX.fullmatch(v):  # G2: the text path's alphabet; a newline or space would add journal tokens
            return v
        resp = resp.get("content")
    if isinstance(resp, str):
        m = ASYNC_AGENT_ID.match(resp)
        return m.group(1) if m else None
    if isinstance(resp, list):
        for b in resp:
            got = agent_id(b.get("text") if isinstance(b, dict) and "text" in b else b)
            if got:
                return got
    return None


def forge_roles():
    """File stems of .claude/agents/*.md under the hook's own project root, or None when the folder is absent or unreadable."""
    try:
        d = os.path.join(os.path.dirname(os.path.dirname(HERE)), ".claude", "agents")
        return {f[:-3] for f in os.listdir(d) if f.endswith(".md")}
    except OSError:
        return None


def role_word(payload):
    """The lower-case word before the colon that opens the description, else None: the one reader of the role there."""
    ti = payload.get("tool_input")
    desc = ti.get("description") if isinstance(ti, dict) else None
    m = re.match(r"\s*([A-Za-z]+):", desc) if isinstance(desc, str) else None
    return m.group(1).lower() if m else None


def not_a_worker(payload):
    """L-75: a launch of web-fetch, Explore and the like is a tool, no worker: no task, no hand-back, so no line and no warning -- unless its description
    opens with a role word of ours and its prompt holds a dispatch header (a web-fetch `scout: spot check of t-9210 claim` is still a tool).
    No subagent_type, or no readable role table of agent files -> False (today's behaviour)."""
    ti = payload.get("tool_input")
    st = ti.get("subagent_type") if isinstance(ti, dict) else None
    if not isinstance(st, str) or not st:
        return False
    roles = forge_roles()
    prompt = ti.get("prompt")
    dispatched = role_word(payload) in (roles or ()) and isinstance(prompt, str) and HEADER.search(prompt)
    return bool(roles) and st not in roles and not dispatched


def plan(payload):
    """(note, task) of the line to write, or (stderr note, None) when no line is owed."""
    ti = payload.get("tool_input")
    desc = ti.get("description") if isinstance(ti, dict) else None
    desc = desc if isinstance(desc, str) else ""
    role = role_word(payload)
    t = TASK.search(desc)
    if not t:
        return "dispatch_line: no task id in description", None
    try:
        roles, node = load_tools()  # G1: not at import; a broken dispatch.py must be said to the Lead, not kill the hook before its guard
    except (Exception, SystemExit) as exc:  # as dispatch.py::caps_line does for budget.py
        return "dispatch_line: role table or node grammar not loadable (forge/tools/dispatch.py, journal.py): %r" % exc, None
    if role not in roles:
        return "dispatch_line: role %r is not one of %s" % (role, "|".join(roles)), None
    aid = agent_id(payload.get("tool_response"))
    if not aid:
        return "dispatch_line: no agent id in the tool result", None
    note = "role:%s handle:%s" % (role, aid)
    for pat, fmt in ((node, " node: %s"), (REVIEWED, " reviewed:%s"), (REPLACES, " replaces:%s")):
        f = pat.search(desc)
        note += fmt % f.group(1) if f else ""
    return note, t.group(0)


HAND_DOOR = 'write it yourself: python -B forge/tools/journal.py --event dispatch --task <id> --by <lead or architect> --note="role:<role> ..."'  # L-463WAS


def tell(why, door=HAND_DOOR):
    """Say a missed line to the Lead: stderr is invisible to the model on exit 0, additionalContext is not (t-2109 F1, as budget.py)."""
    print(why, file=sys.stderr)
    show("dispatch line NOT written: %s; %s" % (why, door))


def show(msg):
    print(json.dumps({"hookSpecificOutput": {"hookEventName": "PostToolUse", "additionalContext": msg}}))


def body(payload, note, root):
    if payload is None:
        tell("dispatch_line not checked: %s" % note)
        return 0
    if payload.get("tool_name") not in ("Agent", "Task"):
        return 0
    if isinstance(payload.get("agent_id"), str) and payload["agent_id"]:
        return 0  # Claude identifies calls from workers with agent_id, as in budget.py.
    if not_a_worker(payload):
        return 0
    text, task = plan(payload)
    if task is None:
        tell(text)
        return 0
    sid = payload.get("session_id")
    if not isinstance(sid, str) or not sid:  # t-2133 N5: told as itself, not as an unprepared id
        tell("dispatch_line: no session id in the hook payload", "write it yourself: python -B forge/tools/journal.py --event dispatch "
             "--task %s --session <your session id> --by <lead or architect> --note=\"%s\"" % (task, text))
        return 0
    said = []  # L-634EVD: the line is written, but an earlier dispatch of the task was never closed
    # `hook`, not a role: this runs in every session and reads none (t-11788THK); the hand doors ask the session for its own
    why = HIO.journal(root, "dispatch", "hook", sid, text, task, said)  # None: written; else journal.py's own cause (t-2133 F3, L-50)
    if why and "journal busy" in why:  # a lock held too long: nothing to prepare, the same line is written again
        tell("dispatch_line: journal.py refused the line for %s: %s" % (task, why),
             "run it again: python -B forge/tools/journal.py --event dispatch --task %s --session %s --by <lead or architect> --note=\"%s\"" % (task, sid, text))
    elif why:
        # a launch names a prepared, not closed id; the refusal's own text is on stderr, which the Lead never sees (t-2133 F3)
        tell("dispatch_line: journal.py refused the line for %s: %s" % (task, why),
             "prepare it: `dispatch.py new` (no --task) issues an id, `dispatch.py new --task %s` re-prepares one after a reject; then journal.py --event dispatch --task <id> --by <lead or architect> --note=\"%s\"" % (task, text))
    elif said:
        show(said[0])
    return 0


def run(v, n, argv):
    return HIO.run_root("dispatch_line", __doc__, os.path.dirname(os.path.dirname(HERE)), argv, lambda root: body(v, n, root))


if __name__ == "__main__":
    sys.exit(HIO.guard(lambda v, n: run(v, n, sys.argv[1:]), "warn", "json", HIO.arg_root(os.path.dirname(os.path.dirname(HERE)), sys.argv[1:])))
