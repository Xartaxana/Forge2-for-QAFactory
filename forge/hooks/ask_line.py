# card: C1-5
# hook: PostToolUse
"""PostToolUse hook on the host's two question tools: writes the journal `ask_owner` line of a question the main session put
to the owner through the app's window, so the retro counts it though the Lead typed none (retro sweep of 30.12.2026, F9).
It never blocks: exit 0 always. A question asked in plain chat stays the Lead's to journal.

ask_line.py [--root D]   the tool call JSON arrives on the input. The note holds a slug of the question and no other text of
it: the journal is public and a question may name a sum. A repeat under other words is not seen (the slug's residual).
"""
import os
import sys
import unicodedata

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from dispatch_line import show  # the one writer of a PostToolUse additionalContext line
from hio import io as HIO

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
WRAP, ASK = "mcp__ccd_turn__wrap_up", "AskUserQuestion"
WORDS_MAX, SLUG_MAX = 6, 80
DOOR = "write it yourself: python -B forge/tools/journal.py --event ask_owner --session %s --by lead --note=\"q:%s\""


def visible(text):
    return isinstance(text, str) and any(c.isprintable() and not c.isspace() for c in text)


def slug(question):
    """The same question gives the same slug, so retro.py counts the repeat."""
    words = []
    for token in unicodedata.normalize("NFC", question).lower().split():
        if any(c.isdigit() for c in token):
            continue  # a sum or an id never reaches the public journal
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


def write(root, sid, question, tool):
    """Write one journal line; return what to tell the Lead, written or not."""
    s = slug(question)
    why = HIO.journal(root, "ask_owner", "lead", sid, "q:%s written by the hook, tool %s" % (s, tool))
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
