# card: C1-5
# hook: PostToolUse
"""PostToolUse hook on the host's two question tools: writes the journal `ask_owner` line of a question the main session put
to the owner through the app's window, so the retro counts it though the Lead typed none (retro sweep of 30.12.2026, F9).
It never blocks: exit 0 always. A question asked in plain chat stays the Lead's to journal.

ask_line.py [--root D]   the tool call JSON arrives on the input. The note holds a slug of the question and no other text of
it: the journal is public and a question may name a sum, an address or a path, so a token of that form is dropped. The slug's
residuals: a repeat under other words is not seen; a sum in words, a person's name or a password of letters only passes.
A question still standing is shown again at the end of a later turn; each showing is a line and counts as a repeat.
A session closed by `session_end` gets no line: its journal is committed, and one line more would show it as alive;
the told word gives the hand door for a session that goes on, and after that line the hook writes again.
"""
import os
import re
import sys
import unicodedata

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from hio import io as HIO

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
WRAP, ASK = "mcp__ccd_turn__wrap_up", "AskUserQuestion"
WORDS_MAX, SLUG_MAX = 6, 80
ADDRESS = re.compile(r"[@/\\=_]|(?<!\.)\.\w|\w:\w")  # a mail or web address, a path, key=value, key:value, a file name
DOOR = "write it yourself: python -B forge/tools/journal.py --event ask_owner --session %s --by <lead or architect> --note=\"q:%s\""


def show(msg):
    from dispatch_line import show as tell  # the one writer of additionalContext; late, so the guard catches a broken file
    tell(msg)


def visible(text):
    return isinstance(text, str) and any(c.isprintable() and not c.isspace() for c in text)


def slug(question):
    """The same question gives the same slug, so retro.py counts the repeat."""
    words = []
    for token in unicodedata.normalize("NFC", question).lower().split():
        if any(c.isdigit() for c in token) or ADDRESS.search(token):
            continue  # a sum, an id, an address or a path never reaches the public journal
        word = "".join(c for c in token if c.isalpha() or c == "-").strip("-")
        if word:
            words.append(word)
    words = words[:WORDS_MAX]
    while len("-".join(words)) > SLUG_MAX:
        words.pop()
    return "-".join(words) or "question"


def questions(tool, tool_input):
    """The question texts of one call; None when AskUserQuestion's list has a form this hook does not know."""
    ti = tool_input if isinstance(tool_input, dict) else {}
    if tool == WRAP:
        return [ti["ask"]] if visible(ti.get("ask")) else []
    rows = ti.get("questions")
    if not isinstance(rows, list) or not rows:
        return None
    texts = [r.get("question") if isinstance(r, dict) else None for r in rows]
    return texts if all(map(visible, texts)) else None


def closed(root, sid):
    """The last working line of the session's own journal is `session_end` (session_start.py::neighbours reads the same).
    What cannot be judged reads as open: a line too many is the lesser harm."""
    try:
        j = HIO.tool_module("journal")
        rows = [e[4] for e in j.load(HIO.journal_root(root), sid)[0] if e[4] and not j.no_work(e[4])] if sid else []
    except Exception:
        return False
    return bool(rows) and rows[-1].get("event") == "session_end"


def write(root, sid, question, tool):
    """Write one journal line; return what to tell the Lead, written or not."""
    if closed(root, sid):
        return "ask_owner line NOT written: the session is closed (session_end); if it goes on with new work, " + DOOR % (sid, slug(question))
    s = slug(question)
    # `hook`, not a role: this runs in every session and reads none (t-11788THK); the hand door asks the session for its own
    why = HIO.journal(root, "ask_owner", "hook", sid, "q:%s written by the hook, tool %s" % (s, tool))
    if not why:
        return "ask_owner written: q:%s" % s
    who = sid if isinstance(sid, str) and sid else "<your session id>"
    return "ask_owner line NOT written: %s; %s" % (why, DOOR % (who, s))


def body(payload, note, root):
    if payload is None:
        show("ask_owner line NOT written: input not read: %s" % note)
        return 0
    tool = payload.get("tool_name")
    if tool not in (WRAP, ASK) or payload.get("agent_id"):  # agent_id marks a worker's call, as in dispatch_line.py
        return 0
    asked = questions(tool, payload.get("tool_input"))
    if asked is None:
        show("ask_owner line NOT written: form not known (tool_input.questions of %s); %s" % (tool, DOOR % ("<your session id>", "<slug>")))
    elif asked:  # one JSON object on stdout for the whole call: the host reads no second one
        show("\n".join(write(root, payload.get("session_id"), q, tool) for q in asked))
    return 0


def main(argv):
    return HIO.guard(lambda v, n: HIO.run_root("ask_line", __doc__, ROOT, argv, lambda root: body(v, n, root)),
                     "warn", "json", HIO.arg_root(ROOT, argv))


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
