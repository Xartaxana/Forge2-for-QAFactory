# card: B9
"""Light session retro: counted by code from the journal, reasoned by the Lead (card B9).

retro.py [--root D] write <session>      create or refresh logs/retro/<session>.md (counts block refreshed, reasons kept)
retro.py [--root D] check <file>         recount in the file's window line, compare the counts block byte for byte;
                                         list reasons / answers missing
retro.py [--root D] sum --since <date>   add the counters of the retro files whose window began on or after YYYY-MM-DD,
                                         each recounted in its window line; a session with no file only on missing
retro.py [--root D] missing              sessions with journal lines and no retro file

The window write records is the block's whole world: no line dated after its end, and no undated line, enters it.
Exit: 0 done, 1 check red (counts block differs from a recount, or no window line), 2 refused input (session, file, date).
The block also keeps the session's own transcript counts (session_counts_tx: a cloud session's transcript never reaches the
owner's computer); `check` judges them only for a file that holds one of their lines.
Every counter reads journal lines, through journal.load, except the store-tool refusals (L-88) and the reads of the evidence
page (a Read of its file or a Skill call `evidence`): the store tools print refusals and journal nothing, so both are read from the session's transcripts (band.py's road: $CLAUDE_CONFIG_DIR or ~/.claude,
projects/*/<session>.jsonl and its subagents/), by the transcript line's own time inside the window. A refusal is a Bash
result of worklist.py, journal.py, words.py or dispatch.py that is exactly exit code 2 ("Exit code 2" followed by a
newline or the end) or has a line starting "refus".
No transcript on this host: `write` and `check` leave those lines absent, not zero; `sum` takes them from the retro file
that holds a counts block with no NO_TX line: the store keys when its window starts on or after STORE_SINCE, the evidence
line when the file holds one (EVIDENCE_SINCE: an older file never counted it); else the session stays absent. A git hook's
refusal is read from the session's own file (L-650BVV). A line of the frozen git-hooks.jsonl inside the window is the
session's only when its `session` key says so; one with no key is printed apart as shared, never counted as own, and
`sum` leaves it out and says for how many sessions; `check` folds it back for a file written without that part. A host with no
git-hooks journal takes the file's `refuse (git hooks): k=n` pairs. A page read by a Bash command (cat, grep) is not
counted, and the rule lines dispatch.py prints on a re-prepare are a delivery by code, not a read. A counter the closed event list cannot carry is not counted.
Output is at most 40 lines: the counts block holds BLOCK_MAX lines, detail lines (named bad lines, per-task lines) are
cut first with a marker (CUT_FMT), the totals never; where `check` drops a host-local row it cuts the recount's detail lines
again to the file's room, so the file's cut and marker are judged whole (L-457WAS). The slug of ask_owner is the Lead's: a repeated question under a new slug
is not counted (residual).
"""
import argparse
import json
import os
import posixpath
import re
import statistics
import sys
from collections import Counter

from journal import ROLE_NOTE, SESSION_RE, git_refusal, load
import band  # the one transcript road (AR-13, t-9576 F7)
import dispatch  # foreign_write: the one loader of the shell reader, once per process (t-9578 R2)

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
GIT = "git-hooks.jsonl"
# journal.load's problems are judged by Bad.file and Bad.n (0 = the file unreadable), never by their wording: a reworded
# text read an unreadable file as absent (t-2135 R1, the class of N5)
WINDOW_FMT = "window: %s .. %s"  # the one carrier of the window line: both writers and the parser use it (t-2031 F8)
# " ?": a windowless file's line ends in a space an editor may trim
WINDOW = re.compile("^" + WINDOW_FMT.replace(" .. ", r" \.\. ?").replace("%s", r"(\S*)") + "$", re.M)
BEGIN, END = "<!-- retro:counts:begin -->", "<!-- retro:counts:end -->"
OUT_MAX = 40
BLOCK_MAX = OUT_MAX - 2  # write prints the path line, the block, the missing line: all inside 40
DETAIL = "  "  # a detail line's indent (render): bad lines, per-task lines and the cut marker; recut and judged_here split on it
CUT_FMT = DETAIL + "[cut: %d of %d detail lines]"  # the one carrier of the detail cut marker: render writes it, recut reads it (L-457WAS)
CUT_RE = re.compile(re.escape(CUT_FMT).replace("%d", r"(\d+)"))
ROLE = re.compile(r"role:(\S*)")
SLUG = re.compile(r"q:(\S+)")
# label, counter key (a key with a colon is a "by" breakdown: dispatch:<role>, refuse:<hook id>)
NAMES = (("dispatch", "dispatch"), ("accept", "accept"), ("reject", "reject"), ("return", "return"),
         ("retried tasks", "retried"), ("cut", "cut"), ("cap_warning", "cap_warning"), ("hook_failed", "hook_failed"),
         ("refuse", "refuse"), ("refuse (git hooks)", "git"), ("ask_owner", "ask_owner"),
         ("ask_owner repeats", "repeats"),
         ("refuse (worklist.py)", "worklist"), ("refuse (journal.py)", "journal"), ("refuse (words.py)", "words"),
         ("refuse (dispatch.py)", "dispatch.py"), ("refuse (store tools, compound)", "compound"),
         ("evidence page read", "evidence"))
STORE_KEYS = ("worklist", "journal", "words", "dispatch.py", "compound")  # printed only when non-zero: a host with no transcript shows none
STORE_SINCE = "2026-12-08"  # the day the store-tool counters landed (commit 3c9e33f): an earlier window never held them
EVIDENCE_SINCE = "2026-12-15"  # the day the evidence counter was first written: an earlier window never held it, so an old
# file's bytes do not change on a recount
TX_KEYS = STORE_KEYS + ("evidence",)  # counters read from transcripts, printed only when non-zero
NO_TX = "refuse (store tools): no transcript on this host"
# for a result holding the refusals of several tools in one command: a text one tool alone prints books that tool; a text several
# print books the compound key (t-9578 R1): worklist.py prints journal.py's session texts, dispatch.py prints journal.py's
# session and linked-worktree texts, every single-writer tool has a linked-worktree door, and journal.py's doors name dispatch.py,
# so dispatch.py has no own text here. A bare file name is no own text either: dispatch.py's header prints DUTIES (journal.py) and
# the given, owns, non-goals, edges and DoD verbatim (any file), so a tool owns only its argparse forms (Lead's word on t-9574 Q1)
SHARED = re.compile(r"session id|linked worktree", re.I)
OWN_TEXT = {t: r"usage: %s\.py|%s\.py: error" % (t, t) for t in ("worklist", "journal", "words")}
OWN_TEXT["worklist"] += "|source kind"
OWN_TEXT["journal"] += "|the run exited"
STORE_REFUSAL = re.compile(r"^refus", re.M | re.I)
STORE_REFUSAL_LINE = re.compile(r"^refus.*$", re.M | re.I)
# old session-retro prompt, step 2 (q3-q7); q1 and q2 are carried by the counters and their reasons
QUESTIONS = ("Q1 What did the session have to find out itself although it belonged in the dispatch or on the boot page?",
             "Q2 What was read at the start and never needed?",
             "Q3 Per refusing hook or gate of the counts: refused rightly | refused wrongly | noise?",
             "Q4 Which decisions did the session take itself and is not sure about?",
             "Q5 Which questions to the owner are still open (only what she alone can know or decide)?")


def clean(v):
    """One token: whitespace runs and "=" become "_" (a newline or "=" in a journaled value split a block line; t-2021 B2c)."""
    return re.sub(r"\s+", "_", str(v).strip()).replace("=", "_") or "?"


def hook_id(note):
    return clean(note.split(":", 1)[0])


def own_event(c, per_task, o, ev, note):
    if ev in ("dispatch", "cut", "cap_warning"):  # the role is the note's leading role:<role>; `by` is the writer (t-2021 B1)
        m = ROLE.match(note)
        c["%s:%s" % (ev, clean(m.group(1)) if m else "?")] += 1
    elif ev == "refuse":
        c["refuse:" + hook_id(note)] += 1
    elif ev in ("accept", "reject", "return", "hook_failed"):
        c[ev] += 1
    if ev == "reject":  # a return is the worker's stop; its accept or reject ends the attempt (t-2101 F2)
        per_task[clean(o.get("task", ""))] += 1


def window(entries, own):
    """(first ts, last ts) of the own file's valid lines, recorded by write, read back by check and sum: every line that
    can affect a block is dated no later than the recorded window end (t-2031)."""
    stamps = [e[0] for e in entries if e[1] == own and e[4] and e[0]]
    return (min(stamps), max(stamps)) if stamps else ("", "")


def place(c, per_task, own, f, o, repeat):
    """Count one valid line dated inside the window: an own event, or a git hook's refuse. A shared-file line is own by its
    session key alone; with none it goes to gitshared: (retro ca8be048: the neighbours' refusals read as the session's)."""
    ev, note = o.get("event"), str(o.get("note", ""))
    if f == own and ev == "ask_owner":
        c["ask_owner"] += 1
        c["repeats"] += 1 if repeat else 0
    elif f == own and git_refusal(o):
        c["git:" + hook_id(note)] += 1
    elif f == GIT and ev == "refuse" and o.get("session") in (None, "", own[:-len(".jsonl")]):
        c[("git:" if o.get("session") else "gitshared:") + hook_id(note)] += 1
    elif f == own:
        own_event(c, per_task, o, ev, note)


def tally(entries, session, win):
    """Return (counter, {task: n} for tasks with more than one reject). Only lines dated inside the window are
    counted, the own file's included: the session journals after write (B7's chat step, session_end; t-2031 N7)."""
    c, per_task, seen = Counter(), Counter(), set()
    for ts, f, _n, _raw, o in entries:  # ts order: a slug is a repeat when an earlier line, any file, carried it
        if not o:
            continue
        m = SLUG.match(str(o.get("note", ""))) if o.get("event") == "ask_owner" else None
        if ts and win[0] <= ts <= win[1]:
            place(c, per_task, session + ".jsonl", f, o, bool(m and m.group(1) in seen))
        if m and ts:  # an undated line never enters a block, not even as an earlier slug (t-2035 F9)
            seen.add(m.group(1))
    retried = {t: n for t, n in per_task.items() if n > 1}
    c["retried"] = len(retried)
    return c, retried


def result_text(content):
    if isinstance(content, list):
        content = "\n".join(str(b.get("text", "")) for b in content if isinstance(b, dict))
    return content if isinstance(content, str) else ""


def store_tools(command):
    """Store tool keys the command runs, in order: per segment of foreign_write.events (a quoted mention is no run), python at
    ANY word, as foreign_write.parse reads a head there (VAR= strip, .exe, case, backslash), so a `do`/`then` head or a
    `timeout 60`/`env`/`nohup` wrapper hides no run (t-9581 B2; t-9578 R3 read the head only), and its script, the first
    foreign_write.positional word before any PY_ENDS word (t-9583 D1), `[dir/]<tool>.py`; dispatch.py's one loader (t-9578 R2)."""
    fw, keys = dispatch.foreign_write(), []
    for ev in fw.events(command):
        words = ev[1] if ev[0] == "seg" else []
        script = (dispatch.python_run(fw, words) or (None,))[0]
        m = re.fullmatch(r"(worklist|journal|words|dispatch)\.py", posixpath.basename(script.replace("\\", "/"))) if script else None
        key = m and m.group(1) + (".py" if m.group(1) == "dispatch" else "")
        if key and key not in keys:
            keys.append(key)
    return keys


def refusal_count(text):
    """Refusal lines of one result, or 1 for a bare Exit code 2; 0 for none."""
    return len(STORE_REFUSAL.findall(text)) or int(bool(re.match(r"Exit code 2(\n|\Z)", text)))  # 20, 255 are no 2 (t-9583 N1)


def refusal_owner(line, tools):
    """The one tool whose own text (OWN_TEXT) the line holds; a text several tools print (SHARED), or no one tool's, books the
    compound key, never the first named (t-9576 F5, t-9578 R1)."""
    own = [t for t in tools if re.search(OWN_TEXT.get(t, r"(?!)"), line, re.I)]
    return own[0] if len(own) == 1 and not SHARED.search(line) else "compound"


def transcript_rows(path):
    """(stamp, content blocks, message) of each readable line of a transcript; a line cut mid-write is skipped."""
    try:
        fh = open(path, encoding="utf-8", errors="replace")
    except OSError:
        return
    with fh:
        for line in fh:
            try:
                o = json.loads(line)
                message = o["message"]
                blocks = message["content"]
                stamp = o["timestamp"][:19] + "Z"  # the journal's second, not the transcript's milliseconds
            except (ValueError, KeyError, TypeError):
                continue
            yield stamp, [b for b in blocks if isinstance(b, dict)] if isinstance(blocks, list) else [], message


def bash_results(path):
    """(stamp, command, result text) of each Bash tool result of a transcript, paired with its tool_use (t-9576 F8)."""
    runs = {}
    for stamp, blocks, _m in transcript_rows(path):
        for b in blocks:
            if b.get("type") == "tool_use" and b.get("name") == "Bash":
                runs[b.get("id")] = str((b.get("input") or {}).get("command", ""))
            elif b.get("type") == "tool_result" and b.get("tool_use_id") in runs:
                yield stamp, runs[b["tool_use_id"]], result_text(b.get("content"))


def store_refusals(paths, win):
    """Counter {tool key: n} of store-tool refusals in the transcript paths (found once per recount), dated inside the window
    (L-88). One tool in the command: every refusal is its; several: each refusal line goes to refusal_owner."""
    c = Counter()
    for path in paths:
        for stamp, command, text in bash_results(path):
            n = refusal_count(text) if win[0] <= stamp <= win[1] else 0
            tools = store_tools(command) if n else []  # the shell reader only for a refusal inside the window (t-9578 R2)
            if len(tools) == 1:
                c[tools[0]] += n
            elif tools:
                c.update(refusal_owner(line, tools) for line in STORE_REFUSAL_LINE.findall(text) or [text])
    return c


def evidence_hit(b):
    """True for a Read of the evidence page or a Skill call of `evidence` (a tool_use block)."""
    inp = b.get("input")
    if b.get("type") != "tool_use" or not isinstance(inp, dict):
        return False
    if b.get("name") == "Read":
        want = dispatch.EVIDENCE.lower()
        got = str(inp.get("file_path", "")).replace("\\", "/").lower()
        return got == want or got.endswith("/" + want)
    skill = str(inp.get("skill", ""))
    return b.get("name") == "Skill" and (skill == "evidence" or skill.endswith(":evidence"))


def evidence_reads(paths, win):
    """Count of evidence-page opens (Read or Skill tool_use) in the transcript paths, stamped inside the window (t-10313WAS)."""
    return sum(1 for path in paths for stamp, blocks, _m in transcript_rows(path) if win[0] <= stamp <= win[1]
               for b in blocks if evidence_hit(b))


def handle_roles(rows):
    """{agent handle: role} of the journal's dispatch lines: the handle names the agent's transcript file."""
    out = {}
    for o in rows:
        note = str(o.get("note", "")) if o and o.get("event") == "dispatch" else ""
        m, h = ROLE_NOTE.match(note), HANDLE.search(note)
        if m and h:
            out[h.group(1)] = m.group(1)
    return out


def agent_role(message, journaled):
    """The role of a subagent: the `role:` line of its first user message, its dispatch; else `journaled` (the header came
    by file, review F3)."""
    content = message["content"]
    m = ROLE_LINE.search(content if isinstance(content, str) else result_text(content))
    return m.group(1) if m else journaled


def role_messages(path, role, win, handles):
    """(role, stamped inside the window, blocks, message, line no) of each assistant line; role None = read it from the file."""
    for i, (stamp, blocks, m) in enumerate(transcript_rows(path)):
        if role is None and m.get("role") == "user":
            role = agent_role(m, handles.get(os.path.basename(path)[len("agent-"):-len(".jsonl")], "other"))
        elif m.get("role") == "assistant":
            yield role or "other", win[0] <= stamp <= win[1], blocks, m, i


def prose_count(prompt):
    """Prose lines after the last header line of a dispatch (calibration row 34), None for a prompt with no `task:` header."""
    lines = prompt.split("\n")
    heads = [i for i, l in enumerate(lines) if HEADER.match(l)]
    if not heads or not any(l.startswith("task:") for l in lines):
        return None
    return sum(1 for l in lines[heads[-1] + 1:] if l.strip() and not l.startswith("  "))


def dispatch_prose(blocks):
    """{tool_use id: prose lines, None for no header} of the Agent calls among the blocks."""
    out = {}
    for b in blocks:
        if b.get("type") == "tool_use" and b.get("name") == "Agent":
            out[b.get("id")] = prose_count(str((b.get("input") or {}).get("prompt", "")))
    return out


def session_counts_tx(paths, win, handles):
    """The session's own transcript counts (calibration rows 4, 5, 18(e), 34, K5), the one home of retro and calibration.py:
    txreq:<role>/<model> requests, txturn:<role> turns with tools, txone:<role> those with one call, txprose:<lines> dispatches,
    txbare:calls Agent calls with no header.
    paths[0] is the main transcript (band.transcripts). A request is one message id: its blocks are spread over lines."""
    c, calls, models, prose = Counter(), Counter(), {}, {}
    for k, path in enumerate(paths):
        for role, inside, blocks, m, i in role_messages(path, None if k else "coordinator", win, handles):
            if not inside:
                continue
            key = (role, m.get("id") or "%d:%d" % (k, i))
            calls[key] += sum(1 for b in blocks if b.get("type") == "tool_use")
            if isinstance(m.get("model"), str) and m["model"] != "<synthetic>":
                models[key] = clean(m["model"])
            if not k:
                prose.update(dispatch_prose(blocks))
    c.update("txreq:%s/%s" % (role, model) for (role, _id), model in models.items())
    c.update("txturn:" + role for (role, _id), n in calls.items() if n)
    c.update("txone:" + role for (role, _id), n in calls.items() if n == 1)
    c.update("txbare:calls" if n is None else "txprose:%d" % n for n in prose.values())
    return c


def by_key(c, head):
    return {k[len(head):]: v for k, v in c.items() if k.startswith(head)}


def tx_count_lines(c):
    """The lines of session_counts_tx's counter; a family with nothing counted has no line (absent, not zero)."""
    out = []
    req, turns, prose = by_key(c, "txreq:"), by_key(c, "txturn:"), by_key(c, "txprose:")
    if req:
        out.append(TX_REQ + " ".join("%s=%d" % kv for kv in sorted(req.items())))
    if turns:
        out.append(TX_ONE + " ".join("%s=%d/%d(%d%%)" % (r, c["txone:" + r], n, round(100 * c["txone:" + r] / n))
                                     for r, n in sorted(turns.items())))
    if prose:
        hist = sorted((int(k), v) for k, v in prose.items())
        flat = [k for k, v in hist for _ in range(v)]
        out.append(TX_PROSE + "%g of %d; %s" % (statistics.median(flat), len(flat), " ".join("%d=%d" % kv for kv in hist)))
    if c["txbare:calls"]:
        out.append(TX_BARE + str(c["txbare:calls"]))
    return out


def stored_counts(block):
    """The counter of session_counts_tx read back from a counts block's lines."""
    c = Counter()
    for line in block:
        if line.startswith(TX_REQ):
            c.update({"txreq:" + k: int(v) for k, v in GIT_PAIR.findall(line[len(TX_REQ):])})
        elif line.startswith(TX_ONE):
            for role, one, turns in ONE_PAIR.findall(line[len(TX_ONE):]):
                c.update({"txone:" + role: int(one), "txturn:" + role: int(turns)})
        elif line.startswith(TX_PROSE):
            c.update({"txprose:" + k: int(v) for k, v in GIT_PAIR.findall(line[len(TX_PROSE):])})
        elif line.startswith(TX_BARE):
            c["txbare:calls"] = int(line[len(TX_BARE):])
    return c


def total(c, key):
    return sum(v for k, v in c.items() if k == key or k.startswith(key + ":"))


def git_word(loaded, end=None):
    """The git-hooks line's word when it has no count: unknown for a file load could not open (unreadable is not absent,
    t-2029 F3), none journaled for no line (up to `end`), else None."""
    entries, bad, _ = loaded
    if any(b.file == GIT and not b.n for b in bad):
        return "unknown"
    present = any(e[1] == GIT and (end is None or (e[0] and e[0] <= end)) for e in entries)
    return None if present else "none journaled"


def tx_line(no_tx, of):
    """The store tools' absence line for `no_tx` sessions with no transcript out of `of`: none, NO_TX for all, else the share
    (t-9578 R4: a sum over a mix read the absent sessions as zero)."""
    if not no_tx:
        return None
    return NO_TX if no_tx == of else "refuse (store tools): no transcript for %d of %d sessions" % (no_tx, of)


TX_LINE = re.compile("(%s): (\\d+)" % "|".join(re.escape(l) for l, k in NAMES if k in TX_KEYS))
TX_KEY = {l: k for l, k in NAMES if k in TX_KEYS}
GIT_LINE = "refuse (git hooks): "
GIT_PAIR = re.compile(r"([^\s=]+)=(\d+)")
GIT_SHARED = "; shared file, not split by session: "  # the one carrier of the shared part's mark: render, check and sum read it
# the session's own transcript counts (session_counts_tx): their labels, and the header lines of a dispatch prompt
TX_REQ, TX_ONE, TX_PROSE = "requests by role and model: ", "one-call turns: ", "dispatch prose lines after the header: median "
TX_BARE = "Agent calls with no header: "
TX_LABELS = tuple(l.split(":", 1)[0] for l in (TX_REQ, TX_ONE, TX_PROSE, TX_BARE))
ONE_PAIR = re.compile(r"([^\s=]+)=(\d+)/(\d+)")
ROLE_LINE = re.compile(r"^role: (\w+)", re.M)
HANDLE = re.compile(r"\bhandle:([\w-]+)")
HEADER = re.compile(r"^(%s|retry):" % "|".join(map(re.escape, dispatch.NAMES)))


def counts_lines(text):
    """The lines between the counts markers, None when BEGIN or END is missing or END comes before BEGIN."""
    lines = text.split("\n")
    if BEGIN not in lines or END not in lines or lines.index(END) < lines.index(BEGIN):
        return None
    return lines[lines.index(BEGIN) + 1:lines.index(END)]


def stored_tx(text, start):
    """What a retro file witnesses of the transcript counters, nothing more: an empty Counter for no block or a NO_TX block
    (absent, not zero). "store" = 1 when the window starts on or after STORE_SINCE (an absent store line is zero then), with
    the store keys found; "ev_counted" = 1 and "evidence" = n when the block holds the evidence line (t-10316WAS)."""
    block, got = counts_lines(text), Counter()
    if block is None or NO_TX in block:
        return got
    got["store"] = int(start >= STORE_SINCE)
    for line in block:
        m = TX_LINE.fullmatch(line)
        key = m and TX_KEY[m.group(1)]
        if key == "evidence":
            got["ev_counted"], got[key] = 1, int(m.group(2))
        elif key and got["store"]:
            got[key] = int(m.group(2))
    counts = stored_counts(block)
    got.update(counts)
    if counts:
        got["tx_counted"] = 1
    return got


def tx_from_file(c, text, start):
    """(store taken, evidence taken) when this host has no transcript (c["no_tx"]): the store counters clear no_tx, the
    evidence count sets c["ev_counted"]; a family the file does not witness stays absent (t-10316WAS: per family)."""
    if not c["no_tx"]:
        return False, False
    got = stored_tx(text, start)
    c["no_tx"] = int(not got["store"])
    c.update({k: v for k, v in got.items() if k != "store"})
    return bool(got["store"]), bool(got["ev_counted"])


def git_from_file(c, text):
    """True when the file's `refuse (git hooks): k=n ...` line (every token a pair) was added to c as git:<k> (t-10316WAS)."""
    for line in counts_lines(text) or []:
        pairs = [GIT_PAIR.fullmatch(t) for t in line[len(GIT_LINE):].split(GIT_SHARED)[0].split(" ")] if line.startswith(GIT_LINE) else [None]
        if all(pairs):
            for key in [k for k in c if k.startswith("git:")]:  # the stored line already holds the own refusals
                del c[key]
            c.update({"git:" + m.group(1): int(m.group(2)) for m in pairs})
            return True
    return False


def sum_tail(filed, used, total_c):
    """The labelled lines after the sum's block: sessions whose evidence count is unknown, then per family the sessions read
    from their file (a session is in taken or absent of one family, never both)."""
    out = []
    if used and used > total_c["ev_counted"]:
        out.append("evidence page read: not counted for %d of %d sessions" % (used - total_c["ev_counted"], used))
    if 0 < total_c["tx_counted"] < used:
        out.append("session transcript counts: not counted for %d of %d sessions" % (used - total_c["tx_counted"], used))
    if total_c["shared_in"]:  # left out is said, never a silent zero
        out.append("refuse (git hooks): shared-file lines not split by session, left out for %d of %d sessions" % (total_c["shared_in"], used))
    if any(filed.values()):
        out.append("from the retro file: store tools %d, evidence %d, git hooks %d of %d sessions (no transcript or git-hooks journal "
                   "on this host; a file is not recounted here)" % (filed["store"], filed["evidence"], filed["git"], used))
    return out


def shared_part(c, key):
    """The shared lines' tail of the git line; "" for any other line and for none."""
    shared = sorted((k.split(":", 1)[1], v) for k, v in c.items() if key == "git" and k.startswith("gitshared:"))
    return GIT_SHARED + " ".join("%s=%d" % kv for kv in shared) if shared else ""


def render(c, retried, bad, git_none, status, no_tx=None):
    out = ["counts: " + status]
    for label, key in NAMES:
        if key in TX_KEYS and not total(c, key) and not (key == "evidence" and c["ev_counted"]):
            continue
        by = sorted((k.split(":", 1)[1], v) for k, v in c.items() if k.startswith(key + ":"))
        if key == "git" and git_none and (git_none == "unknown" or not by):
            out.append(label + ": " + git_none)
        else:
            out.append("%s: %s" % (label, " ".join("%s=%d" % kv for kv in by) if by else total(c, key)))
        out[-1] += shared_part(c, key)
    out += tx_count_lines(c)
    if no_tx:  # absent, not zero: the transcripts are the host's, not the journal's (t-9576 F6)
        out.append(no_tx)
    details = [DETAIL + b for b in bad] + [DETAIL + "task %s: %d" % kv for kv in sorted(retried.items())]
    room = BLOCK_MAX - len(out)
    if len(details) > room:
        details = details[:room - 1] + [CUT_FMT % (len(details) - room + 1, len(details))]
    return out + details


def dated_bad(entries):
    """Return (ts, file, line no) of each unparsable line, dated by the NEXT valid line of its file, "" when none.
    The journal is append-only, so that ts is no earlier than the bad line's write: a line written after a window's end
    never lands inside it. The previous line's ts (load's dating) is only a lower bound (t-2024 N1)."""
    out, nxt = [], {}
    for ts, f, n, _raw, o in sorted(entries, key=lambda e: (e[1], -e[2])):  # per file, last line first
        if o:
            nxt[f] = ts
        else:
            out.append((nxt.get(f, ""), f, n))
    return out


def problems(loaded, own, win):
    """Named problems that mark the block: a bad line dated up to the window end (an own one is never dated before the
    start; a git-hooks one counts only from the start; another file's earlier line may hold an earlier slug, t-2021 F1);
    an undated bad line never (t-2031: it would be dated past the end once the session journals on); any unreadable
    file (its lines are unknown: an earlier slug may be among them, t-2029 F1)."""
    entries, bad, _ = loaded
    mine = ["unparsable line %d in %s" % (n, f) for ts, f, n in dated_bad(entries)
            if ts and ts <= win[1] and (f != GIT or win[0] <= ts)]
    return sorted(mine + [b for b in bad if not b.n])


def counts_block(loaded, session, win=None, own_tx=True, split=True):
    """Return (block lines, labels of non-zero counters, window, counter); a function of the lines dated inside the
    window and before it (earlier slugs, earlier bad lines), never after its end.
    `win` given (check, sum: the file's window line) is used as is; else the window is the own file's (write)."""
    entries, _, found = loaded
    if not found:
        return ["counts: unknown -- no journal"], [], ("", ""), Counter()
    win = window(entries, session + ".jsonl") if win is None else win
    c, retried = tally(entries, session, win)
    if not split:  # a file written before the shared part counted those lines as its own
        c.update({"git:" + k.split(":", 1)[1]: c.pop(k) for k in [k for k in c if k.startswith("gitshared:")]})
    tx = band.transcripts(session)  # found once per recount, passed down (t-9578 R2)
    c.update(store_refusals(tx, win))
    c["ev_counted"] = int(bool(tx) and win[0][:10] >= EVIDENCE_SINCE)  # the line is the witness: absent is not zero
    c["evidence"] = evidence_reads(tx, win) if c["ev_counted"] else 0
    handles = handle_roles(e[4] for e in entries if e[0] <= win[1])  # up to the window end, as every line of the block
    own = session_counts_tx(tx, win, handles) if own_tx else Counter()
    c.update(own)
    c["tx_counted"] = int(bool(own))
    c["no_tx"] = int(not tx)  # a marker, not a count: render and sum read it; a missing window is no missing transcript (t-9578 R4)
    mine = problems(loaded, session + ".jsonl", win) + ([] if win[0] else ["no window: no own line parsable"])  # t-2031 Q2
    lines = render(c, retried, mine, git_word(loaded, win[1]), "incomplete" if mine else "ok", tx_line(c["no_tx"], 1))
    return lines, [label for label, key in NAMES if total(c, key) > 0], win, c


def sessions(entries, bad=()):
    """Stems of the session files: those with lines, and those load could not open (lines unknown, t-2029 F1)."""
    return sorted({e[1][:-6] for e in entries if e[1] != GIT} |
                  {b.file[:-6] for b in bad if not b.n and b.file != GIT})


def retro_path(root, session):
    return os.path.join(root, "logs", "retro", session + ".md")


def missing_list(root, entries, bad, before=None):
    """Sessions with no retro file; with `before`, only those whose first ts is earlier than it (the card: the earlier ones).
    A session with no date (unreadable, or no valid stamped line) is never dropped (t-2029 F1, t-2031 F5)."""
    first = {}
    only = {e[1] for e in entries} - {e[1] for e in entries if not git_refusal(e[4])}  # git refusals alone owe no retro
    for e in entries:
        if e[4] and e[0]:
            first[e[1][:-6]] = min(e[0], first.get(e[1][:-6], e[0]))
    return [s for s in sessions(entries, bad) if s + ".jsonl" not in only and not os.path.exists(retro_path(root, s)) and
            (before is None or s not in first or first[s] < before)]


def missing_line(names):
    return "missing: " + ("unknown" if names is None else ", ".join(names) or "none")


def reasons_section(text):
    lines = text.split("\n")
    a = lines.index("## REASONS") if "## REASONS" in lines else len(lines)
    b = lines.index("## QUESTIONS") if "## QUESTIONS" in lines else len(lines)
    return lines[a + 1:b], lines[b + 1:]


def answered(t):
    return bool(t.strip()) and "<why>" not in t


def gaps(text, names):
    """Return (labels with no reason, question ids with no answer) of a retro file's text."""
    reasons, qs = reasons_section(text)
    no_reason = [n for n in names if not any(l.startswith(n + ":") and answered(l[len(n) + 1:]) for l in reasons)]
    no_answer = [q.split(" ", 1)[0] for q in qs if re.match(r"Q\d ", q) and not answered(q.rpartition(" -> ")[2])]
    return no_reason, no_answer


def read(path):
    with open(path, encoding="utf-8", newline="") as fh:
        return fh.read().replace("\r\n", "\n")  # core.autocrlf checkouts return CRLF: not a hand edit


def recorded_window(text):
    """(start, end) of the header's window line, None when it is absent or unparsable (t-2029 N5)."""
    w = WINDOW.search(text.split(BEGIN, 1)[0])
    return w.groups() if w else None


def header(session, win):
    return ["# retro " + session, "session: " + session, WINDOW_FMT % win, BEGIN]


def fresh_file(session, win, block, names, miss):
    reasons = [n + ": " for n in names] or ["nothing: <why>"]
    return "\n".join(header(session, win) + block + [END, "## REASONS"] + reasons + ["## QUESTIONS"] +
                     [q + " -> " for q in QUESTIONS] + [missing_line(miss), ""])


def refreshed(old, session, win, block, names, miss):
    """The old text with the header (a deleted window line comes back, t-2031 F6), the counts block and the missing line
    replaced; the reasons and answers kept."""
    lines = old.split("\n")
    if not (BEGIN in lines and END in lines and "## REASONS" in lines):
        return None
    lines[:lines.index(END)] = header(session, win) + block
    lines = [missing_line(miss) if l.startswith("missing: ") else l for l in lines]
    reasons, _ = reasons_section("\n".join(lines))
    add = [n + ": " for n in names if not any(l.startswith(n + ":") for l in reasons)]
    at = lines.index("## REASONS") + 1
    lines[at:at] = add
    return "\n".join(lines)


def cmd_write(root, session):
    if not SESSION_RE.fullmatch(session) or session + ".jsonl" == GIT:
        print("refused: the session id must be a journal file stem, [A-Za-z0-9_-]{1,128}, not git-hooks")
        return 2
    loaded = load(root)
    unread = [b for b in loaded[1] if b.file == session + ".jsonl" and not b.n]
    if unread:  # its lines are unknown, not absent (t-2029 F2)
        print("refused: %s; nothing to count" % unread[0])
        return 2
    if loaded[2] and session not in sessions(loaded[0]):
        print("refused: no journal lines of session %s" % session)
        return 2
    block, names, win, _ = counts_block(loaded, session)
    miss = missing_list(root, loaded[0], loaded[1], before=win[0]) if win[0] else None  # no window: unknown (t-2024 N3)
    path = retro_path(root, session)
    old = read(path) if os.path.exists(path) else None
    text = fresh_file(session, win, block, names, miss) if old is None else refreshed(old, session, win, block, names, miss)
    if text is None:
        print("refused: %s lacks the counts markers or the REASONS section; not overwritten" % path)
        return 2
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "w", encoding="utf-8", newline="\n") as fh:
        fh.write(text)
    print(path)
    print("\n".join(block + [missing_line(miss)]))
    return 0


HOST_LOCAL = (("refuse (store tools)", tuple("refuse (%s)" % w for w in ("worklist.py", "journal.py", "words.py", "dispatch.py",
              "store tools, compound")) + ("evidence page read",) + TX_LABELS, "no transcript on this host", NO_TX),
              ("refuse (git hooks)", ("refuse (git hooks)",), "no git-hooks journal on this host", "refuse (git hooks): none journaled"))


def recut(block, room):
    """(block, unknown): the recount's lines with its detail lines cut as render cuts them for `room` detail lines (the file's
    room), the total read from the recount's marker. A detail line the file shows past the recount's own cut cannot be
    rebuilt on this host: it is None, and unknown counts them (L-457WAS)."""
    head = [l for l in block if not l.startswith(DETAIL)]
    shown = [l for l in block if l.startswith(DETAIL) and not CUT_RE.fullmatch(l)]
    mark = [m for m in (CUT_RE.fullmatch(l) for l in block) if m]
    total = int(mark[0].group(2)) if mark else len(shown)
    keep = total if total <= room else max(room - 1, 0)
    unknown = max(keep - len(shown), 0)
    details = shown[:keep] + [None] * unknown
    if total > room:
        details.append(CUT_FMT % (total - keep, total))
    return head + details, unknown


def judged_here(actual, block, absent=()):
    """(actual, block, notes) without the lines this host cannot recount: when the recount carries a host-absent marker (or the label is in `absent`) and the
    file's lines of that counter differ, both sides drop them and a `not judged here` note says so (t-9576 F6, exit stays 0).
    After a drop the recount's detail lines are cut again to the file's room, counted before the drop as render counts it, so
    the file's cut is judged whole, marker included; a detail line past the recount's own cut takes the file's line, and a
    note names how many (L-457WAS)."""
    notes, room = [], BLOCK_MAX - len([l for l in actual if not l.startswith(DETAIL)])
    for label, labels, why, marker in HOST_LOCAL:
        mine = lambda ls: [l for l in ls if l == marker or l.split(":", 1)[0] in labels]  # noqa: E731
        if (marker in block or label in absent) and mine(actual) != mine(block):
            actual, block = [l for l in actual if l not in mine(actual)], [l for l in block if l not in mine(block)]
            notes.append("not judged here: %s (%s)" % (label, why))
    if notes:
        block, unknown = recut(block, room)
        block = [actual[i] if l is None and i < len(actual) else l for i, l in enumerate(block)]
        if unknown:
            notes.append("not judged here: %d detail lines past the recount's cut" % unknown)
    return actual, block, notes


def cmd_check(root, file):
    if not os.path.isfile(file):
        print("refused: no file %s" % file)
        return 2
    text = read(file)
    m = re.search(r"^session: (\S+)$", text, re.M)
    actual = counts_lines(text)
    if not m or actual is None or not SESSION_RE.fullmatch(m.group(1)):
        print("refused: no session line or counts markers in %s" % file)
        return 2
    win = recorded_window(text)
    if win is None:  # the session journals on after write (B7's session_end), so the window is never recomputed
        print("check red: no window line in %s (a hand edit; write restores it)" % file)
        return 1
    own_tx = any(l.split(":", 1)[0] in TX_LABELS for l in actual)  # a file written before these lines is never red for them
    loaded = load(root)
    split = any(l.startswith(GIT_LINE) and GIT_SHARED in l for l in actual)
    block, names, _w, _c = counts_block(loaded, m.group(1), win, own_tx, split)  # the recorded window, as is (t-2029 N5)
    no_reason, no_answer = gaps(text, names)
    if no_reason:
        print("reasons missing: " + ", ".join(no_reason))
    if no_answer:
        print("answers missing: " + ", ".join(no_answer))
    absent = ("refuse (git hooks)",) if git_word(loaded, win[1]) == "none journaled" else ()
    actual, block, notes = judged_here(actual, block, absent)
    print("\n".join(notes), end="\n" if notes else "")
    if actual != block:
        print("check red: the counts block of %s differs from a recount" % file)
        return 1
    print("check ok: %s" % file)
    return 0


def named(session, items):
    if not items:
        return []
    return ["%s(%s)" % (session, ",".join(items))]


def session_counts(loaded, s, text, win, git_none):
    """(block ok, names, counter, Counter of the families taken from the file) of one session: the file's recorded window, as check does; the stored
    lines fill only what this host cannot recount (a host with a git-hooks journal never reads the git line)."""
    block, names, _w, c = counts_block(loaded, s, win)
    store, evidence = tx_from_file(c, text, win[0][:10])
    taken = Counter(store=int(store), evidence=int(evidence))
    if git_none == "none journaled":
        taken["git"] = int(git_from_file(c, text))
    c["shared_in"] = int(GIT_SHARED in "\n".join(counts_lines(text) or []) or any(k.startswith("gitshared:") for k in c))
    return block[0] == "counts: ok", names, c, taken


def cmd_sum(root, since):
    if not re.fullmatch(r"\d{4}-\d{2}-\d{2}", since):
        print("refused: --since is a date YYYY-MM-DD")
        return 2
    loaded = load(root)
    if not loaded[2]:
        print("counts: unknown -- no journal")
        return 0
    total_c, used, bad_s, no_r, no_a, filed = Counter(), [], [], [], [], Counter()
    git_none = git_word(loaded)
    for s in sessions(loaded[0], loaded[1]):  # a session with no retro file is only on the missing line (t-2031 N6)
        text = read(retro_path(root, s)) if os.path.exists(retro_path(root, s)) else None
        win = recorded_window(text) if text is not None else None
        if text is not None and not win:
            bad_s.append(s)  # no window line (an empty file included, t-2035 N8): named, never recounted
        if not win or (win[0] and win[0][:10] < since):
            continue
        ok, names, c, taken = session_counts(loaded, s, text, win, git_none)
        used.append(s)
        filed.update(taken)
        total_c.update({k: v for k, v in c.items() if not k.startswith("gitshared:")})  # else once per session
        if not ok:
            bad_s.append(s)
        r, a = gaps(text, names)
        no_r += named(s, r)
        no_a += named(s, a)
    print("sessions since %s: %d (%s)" % (since, len(used), ", ".join(used) or "none"))
    print("\n".join(render(total_c, {}, [], git_none, "sum", tx_line(total_c["no_tx"], len(used)))))
    for label, items in (("incomplete", bad_s), ("reasons missing", no_r), ("answers missing", no_a)):
        if items:
            print("%s: %s" % (label, ", ".join(items)))
    for line in sum_tail(filed, len(used), total_c):
        print(line)
    print(missing_line(missing_list(root, loaded[0], loaded[1])))
    return 0


def cmd_missing(root):
    entries, bad, found = load(root)
    if not found:
        print("missing: unknown -- no journal")
        return 0
    miss = missing_list(root, entries, bad)
    print("missing: %d" % len(miss))
    print("\n".join(miss[:OUT_MAX - 2] + (["[cut: %d of %d]" % (len(miss) - OUT_MAX + 2, len(miss))]
                                          if len(miss) > OUT_MAX - 2 else [])))
    return 0


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    sub = p.add_subparsers(dest="cmd", required=True)
    sub.add_parser("write").add_argument("session")
    sub.add_parser("check").add_argument("file")
    sub.add_parser("sum").add_argument("--since", required=True)
    sub.add_parser("missing")
    a = p.parse_args(argv)
    if a.cmd == "write":
        return cmd_write(a.root, a.session)
    if a.cmd == "check":
        return cmd_check(a.root, a.file)
    if a.cmd == "sum":
        return cmd_sum(a.root, a.since)
    return cmd_missing(a.root)


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
