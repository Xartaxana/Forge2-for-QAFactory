# card: B11
"""The one work list: forge/worklist.yaml (schema worklist/1, JSON syntax like owner-words.yaml; no PyYAML), written only
here, whole-file, under an OS lock. Card B11 (amended by B12, B14, B15, B21). The kinds, topics and source kinds come from
forge/worklist-rows.yaml (the Lead edits it by hand).

worklist.py add --kind K --topic T --text X --source S --title-ru T [--note-ru N] [--milestones K[,K]] [--doc PATH]
    --feature F (required for a queue kind: the part of an epic) [--stage idea|specified|in_work] [--key K] [--question - (JSON on stdin, kind question)] [--goal P] [--for F]
    --priority P1|P2|P3 (required for a queue kind) [--release R] [--discovered-from L-n] [--new]
    shows the topic's open/in_work/held/dropped records first; with any shown and no --new: writes nothing, exit 4
worklist.py repeat L-n --source S
worklist.py set L-n [--state S] [--probe-action A --probe-who W | --redecide D] [--commit C] [--answer W-n|D-n] [--reason R]
    [--for F] [--priority P] [--release R] [--note N] [--take-over --reason R] [--title-ru T] [--note-ru N] [--feature F]
    [--milestones K[,K]|none] [--doc PATH|none] [--stage S] [--question -] [--resolve TEXT] [--before ID | --after ID]
    --probe-action with no --state: what an open card waits for, or a held one anew, in Russian (the owner reads it on the card);
    a wait names the record it waits for here (check --base reads this field),
    and with --probe-who lead one that is not closed; with --redecide name it in --note-ru (--note goes to history, which is not read)
worklist.py owner-set L-n [--state held|open|dropped] [--probe-action A | --redecide D] [--reason R] [--priority P1|P2|P3|none]
    [--release yes|no] [--milestones K[,K]|none] [--before ID | --after ID] (--word W-n | --by pane)
    a card in work or done takes no state here: its session does that
worklist.py list [--topic] [--kind] [--state] [--for] [--all] [--grep T] | view [--json] [--for W] [--release] | line
worklist.py show L-n (one record whole, as JSON, in any state; reads only)
worklist.py check [--base REF] | reseal --reason R | ids | unclosed (the milestones to close)
worklist.py take L-n [L-n ...] --name NAME [--back]
    takes the records for a cloud session (--back takes them back): puts them alone on top of origin/main in a branch of its
    own, pushes it, opens and merges nothing, prints what to do next; run again, it goes on where it stopped
Common: --root D (default: this checkout), --session ID (else FORGE_SESSION). Exit: 0 done, 1 check red, 2 refused or cannot
judge, 4 candidates shown. A refusal of add, set or owner-set names every form problem of the call at once (L-458WAS).
Test hook: WORKLIST_TODAY=YYYY-MM-DD fixes the date of view, line, set (check reads no clock).
A card's state is the stored one unless the facts say more (cardfacts.py): list, view, line, show and unclosed print the
computed state (read_now); set, owner-set and repeat judge the one record they write by it and store it, but for an in_work that
the call says nothing of (keep_state); check judges the stored forms.
Residuals, known: a worker running the tool itself is not detectable; the seal is a plain sha256, so a deliberate hand edit
that recomputes it errs green (the commit diff is the trace); a path or script hiding `owner-set --by pane` passes the hook.
"""
import argparse
import collections
import contextlib
import copy
import datetime
import hashlib
import io
import json
import math
import os
import re
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import journal  # noqa: E402 -- one OS lock form (take_lock), session id form, the linked-worktree rule (L-50)
import cardfacts  # the one judge of a card's state from the facts
import trim  # the one trimmer
import words  # noqa: E402 -- the one resolver of W- ids
from ci import BASE_DOOR, DEFAULT_REF, branch_base  # the one door of a base check; the one trunk ref and merge base

ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, os.path.dirname(HERE))
from board import answers as board_answers

LIST, ROWS, SCHEMA = words.WORKLIST, "forge/worklist-rows.yaml", "worklist/1"
STATES = ("open", "in_work", "held", "done", "dropped")
# owner-set --state: where she moves a card from each state, the fields each wanted state reads, and who else holds a card
OWNER_MOVES = {"open": ("held", "dropped"), "held": ("held", "open", "dropped"), "dropped": ("open",)}
OWNER_STATE_FIELDS = {"held": ("probe_action", "redecide"), "open": (), "dropped": ("reason",)}
OWNER_LOCKED = {"in_work": "{id} is in work by session {by} since {since}: tell that session",
                "done": "{id} is done: a session reopens it"}
READ_WITH = dict(dict.fromkeys(("probe_action", "probe_who", "redecide"), "--state held, or with no --state on an open or held card"),
                 commit="--state done on a card that is no question", answer="--state done on a question",
                 reason="--state dropped or --take-over; --note takes the words of any other move")
FOR, PRIO, TEXT_MAX, MAX_AHEAD = ("lead", "architect", "owner"), ("P1", "P2", "P3"), 500, 366
# N1: the id regexes are journal.py's one grammar (plain and tagged ids both valid)
DID_RE = re.compile(journal.id_form("D"))
ID_RE, WID_RE, SHA_RE = re.compile(journal.id_form("L")), re.compile(journal.id_form("W")), re.compile(r"[0-9a-f]{7,40}")
PANE_RE = re.compile(r"pane \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z")  # the form now_ts() writes
DATE_RE, WHO_RE = re.compile(r"\d{4}-\d{2}-\d{2}"), re.compile(r"lead|owner|ci:[\w.-]+|[a-z][a-z0-9-]*")
REQUIRED = ("id", "kind", "topic", "text", "source", "created", "state")
# One-tracker N1: the fields her word owns (a source dict each) and the fields a state owns (dropped together on a new state)
OWNER_FIELDS = ("priority", "release", "milestones", "number")
STATE_FIELDS = ("probe", "redecide", "commit", "answer", "reason", "by", "since", "carried")
STAGES, NOTE_MAX, NUMBER_MAX, GAP = ("idea", "specified", "in_work"), 1500, 2**31 - 1, 1024
KEY_RE = re.compile(r"[^\s,\x00-\x1f\x7f]{1,60}")
KEY_TEXT = "key %r: 1-60 characters, no space, comma or control character"
# carried names bytes now at forge/archive/20261209-board-plan.json (git mv, phase 4; import L-219HOU)
CARRIED_RE = re.compile(r"forge/board/plan\.json@[0-9a-f]{7,40}")
CLOUD, BACK = "cloud: ", "taken back from cloud: "  # the notes `take` writes; a hand `set --note` reads the same
TITLES = {CLOUD: "Take records for a cloud session", BACK: "Take back records from a cloud session"}  # of its commit and pull request
RUSSIAN_RE = re.compile("[а-яё]", re.I)  # what the owner reads on the board holds some
WHENS, OPT_STR, OPT_MAX = ("now", "later", "decision"), ("pro", "con", "recommendation", "commentPrompt"), 10
Q_KEYS = ("text", "context", "when", "related", "options", "resolved")
PRIORITY_RULE = ("a live %s card needs a priority; door: %s, by importance, never urgency or a milestone: "
                 "P1 -- without it the goal is not reached; P2 -- noticeably better, the product works without it; P3 -- desirable; "
                 "an idea the owner asked to look for is rated by what she asked it for, not by its size; "
                 "cannot judge: give your best and tell the Lead, who asks the owner")
PRIORITY_FLAG = "--priority P1|P2|P3"
HER_PRIORITY = "her value stands (%s): the Lead asks her, then worklist.py owner-set %s --priority P1|P2|P3 --word W-<n>"
BY_DOOR = "the owner presses the control in the pane, or tells the Lead, who writes it with her W-id"
SESSION_DOOR = "pass --session <id> (B2 prints it at start)"
DONE_DOOR = ("done needs --commit <7-40 hex>: the sha of the commit that holds the work (git rev-parse --short <its branch>); "
             "a ref name such as HEAD is not taken: in the main checkout it names that checkout's branch, not the work")


class Refuse(Exception):
    def __init__(self, msg, code=2, problems=None):
        super().__init__(msg)
        self.code = code
        self.problems = list(problems) if problems else [msg]  # L-458WAS: the form problems this refusal names


def refuse_all(problems):
    """One refusal naming every problem (words.refusal_text); nothing for []."""
    probs = list(dict.fromkeys(problems))
    if probs:
        raise Refuse(words.refusal_text(probs), problems=probs)


def attempt(bad, check, *args):
    """check(*args); a code-2 refusal adds its problems to `bad`, gives None; another code propagates (L-458WAS)."""
    try:
        return check(*args)
    except Refuse as e:
        if e.code != 2:
            raise
        bad.extend(e.problems)
        return None


def today():
    return os.environ.get("WORKLIST_TODAY") or datetime.datetime.now(datetime.timezone.utc).strftime("%Y-%m-%d")


def now_ts():
    return today() + datetime.datetime.now(datetime.timezone.utc).strftime("T%H:%M:%SZ")


def parse_date(s):
    if not DATE_RE.fullmatch(str(s)):
        return None
    try:
        return datetime.date.fromisoformat(s)
    except ValueError:
        return None


def seal_of(records):
    return hashlib.sha256(json.dumps(records, sort_keys=True, ensure_ascii=False, separators=(",", ":")).encode("utf-8")).hexdigest()


def render(records, reseals):
    """One record per line, so an append is one added line in a diff; the seal closes the file."""
    body = ",\n".join("  " + json.dumps(r, ensure_ascii=False) for r in records)
    return '{"schema": "%s", "records": [\n%s], "reseals": %s, "seal": "%s"}\n' % (
        SCHEMA, body + "\n" if body else "", json.dumps(reseals, ensure_ascii=False), seal_of(records))


def parse_store(raw, name):
    """Return (data, error); the error names the line. Shape: every record holds REQUIRED."""
    try:
        text = raw.decode("utf-8")
    except UnicodeDecodeError as e:
        return None, "%s:%d: not UTF-8" % (name, raw[:e.start].count(b"\n") + 1)
    for n, line in enumerate(text.splitlines(), 1):
        if re.match(r"(<<<<<<<|=======|>>>>>>>)", line):
            return None, "%s:%d: merge conflict marker" % (name, n)
    try:
        data = json.loads(text)
    except ValueError as e:
        return None, "%s:%s: broken syntax (%s)" % (name, getattr(e, "lineno", 1), e)
    recs = data.get("records") if isinstance(data, dict) else None
    if not isinstance(recs, list) or data.get("schema") != SCHEMA:
        return None, "%s:1: not a %s list" % (name, SCHEMA)
    for i, r in enumerate(recs):
        miss = [k for k in REQUIRED if not isinstance(r, dict) or k not in r]
        if miss:
            return None, "%s:%d: record missing field %s" % (name, i + 2, ", ".join(miss))
    data.setdefault("reseals", [])
    return data, None


def sealed(data):
    """The one seal predicate (AR-13): the stored seal is the records' own."""
    return data.get("seal") == seal_of(data["records"])


SEAL_ERR = "written outside worklist.py (seal mismatch)"


def sealed_store(raw, name, strict):
    """(data, error): parse_store plus, when strict, the seal test; the one list reader for a file and a git blob (N2)."""
    data, err = parse_store(raw, name)
    if not err and strict and not sealed(data):
        return None, "%s: %s" % (name, SEAL_ERR)
    return data, err


def read_store(root, strict=False):
    """(data, error): data None with no error = the list is not created yet; strict also tests the seal (sealed_store)."""
    try:
        with open(os.path.join(root, LIST), "rb") as fh:
            raw = fh.read()
    except FileNotFoundError:
        return None, None
    except OSError as e:
        return None, "%s: %s" % (LIST, e.strerror)
    return sealed_store(raw, LIST, strict)


def epics_check(epics):
    for e in epics:
        if not all(isinstance(e.get(k), str) for k in ("id", "area", "label", "title", "goal")):
            raise ValueError("epics rows need id, area, label, title, goal")
        if not isinstance(e.get("features"), list) or not all(isinstance(f, dict) and all(isinstance(f.get(k), str) for k in ("id", "title")) for f in e["features"]):
            raise ValueError("epics: features is a list of {id, title}")
    fids = feature_ids({"epics": epics})
    if len(set(fids)) != len(fids):
        raise ValueError("epics: feature ids are not unique")


def rows_bytes(root):
    try:
        with open(os.path.join(root, ROWS), "rb") as fh:
            raw = fh.read()
    except OSError as e:
        raise Refuse("rows file %s: %s" % (ROWS, e.strerror or e))
    return raw


def load_rows(root):
    return rows_of_bytes(rows_bytes(root))


def rows_of_bytes(raw):
    """The rows file's parsed and checked content from bytes already read (serve hashes the same bytes it parses, review t-10013JGZ B)."""
    try:
        rows = json.loads(raw.decode("utf-8"))
        for key, need in (("kinds", ("id", "label", "color")), ("topics", ("id", "label")), ("sources", ("id", "check"))):
            if not all(isinstance(r, dict) and all(isinstance(r.get(k), str) for k in need) for r in rows[key]):
                raise ValueError("%s rows need %s" % (key, ", ".join(need)))
        if any(s["check"] not in ("path", "registry", "stem") for s in rows["sources"]):
            raise ValueError("a source check is none of path, registry, stem")
        if any(not isinstance(k.get("queue", True), bool) for k in rows["kinds"]):
            raise ValueError("kinds: queue is true or false")
        rows.setdefault("epics", [])  # optional: test_carry.py's rows have none
        epics_check(rows["epics"])
        return rows
    except (ValueError, KeyError, TypeError, AttributeError) as e:
        raise Refuse("rows file %s: %s" % (ROWS, e))


def ids_of(rows, key):
    return [r["id"] for r in rows[key]]


def git(root, *args, timeout=30):
    try:
        r = subprocess.run(["git", "-C", root] + list(args), capture_output=True, timeout=timeout)
    except (OSError, subprocess.SubprocessError) as e:
        return None, str(e)
    if r.returncode == 0:
        return r.stdout, None
    # both streams: a refusing pre-push hook and the merge driver speak on stdout while git's own line stands on stderr
    return None, (r.stdout + r.stderr).decode("utf-8", "replace").strip() or "git failed"


def newest_tag(root):
    """(tag or None when no v* tag exists, error); the tool reads tags, never the clock."""
    out, err = git(root, "tag", "--list", "v*", "--sort=-v:refname")
    if err:
        return None, err
    lines = out.decode("utf-8", "replace").split()
    return (lines[0] if lines else None), None


def lock_path(root):
    return os.path.join(tempfile.gettempdir(), "worklist-%s.lock" % hashlib.sha1(os.path.realpath(root).lower().encode()).hexdigest()[:12])


def locked(root, fn):
    if journal.linked(root):
        raise Refuse("%s is a linked worktree; the list is written in the main checkout only: %s" % (root, journal.door(root, "worklist")))
    block = words.merge_block(root)  # no store write while a merge, cherry-pick, revert or rebase is stopped (t-9744 E1)
    if block:
        raise Refuse(block)
    fd = journal.take_lock(lock_path(root))
    if fd is None:
        raise Refuse("list busy: another worklist.py write is running")
    try:
        return fn()
    except words.Held as e:
        raise Refuse(str(e))
    finally:
        journal.release_lock(fd)


def settle(rec, fields, session=None):
    """Put the computed state on the record, with a history entry dated by the fact and no session, so that two clones' settling
    of one fact merge into one entry. An in_work nobody is at goes to `session`, the one writing: it needs no take-over."""
    if not fields:
        return
    date, note = fields["fact"]
    for k in STATE_FIELDS:
        rec.pop(k, None)
    hist(rec, date, None, rec["state"], fields["state"], note)
    rec.update({k: v for k, v in fields.items() if k in ("state",) + STATE_FIELDS})
    if fields.get("idle") and session:
        rec["by"] = session


def read_now(root, loaded=None, timeout=30, data=None):
    """(data, nows, error): read_store with the computed state on each record not closed, {id: now} beside it; loaded is a
    journal.load already made, timeout bounds each git call, data is a store already parsed, judged in place. Nothing is written."""
    data, err = (data, None) if data else read_store(root)
    if data is None:
        return None, {}, err
    live = [r for r in data["records"] if r["state"] not in words.CLOSED]
    judged = cardfacts.judge_all(root, live, data["records"], loaded, timeout)
    for r in live:
        settle(r, judged[r["id"]][0])
    return data, {i: now for i, (_, now) in judged.items()}, None


def writable(root, session=None, rid=None):
    """(rows, data) for a write: an unreadable or hand-edited store is never built upon (invariant: no unreviewed edit). The
    record `rid` being written, and no other, first takes its computed state, so that every check judges what the page shows;
    data["was"] is that record as stored (keep_state)."""
    rows = load_rows(root)
    data, err = read_store(root, True)
    if err and err.endswith(SEAL_ERR):  # the store is whole but hand-edited: its own text names reseal
        raise Refuse(SEAL_ERR + ": after the Lead reads the diff, `worklist.py reseal --reason`")
    if err:
        raise Refuse("%s; fix the named line by hand, then `worklist.py reseal --reason` (never overwritten)" % err)
    data = data or {"records": [], "reseals": []}
    for r in [r for r in data["records"] if r["id"] == rid and r["state"] not in words.CLOSED]:
        data["was"] = copy.deepcopy(r)
        settle(r, cardfacts.judge_all(root, [r], data["records"])[rid][0], session)
    return rows, data


def keep_state(data, rec):
    """A write that says nothing of the state (a note, a repeat, her priority) stores no computed in_work: it would make its writer
    the holder of a card nobody took, and two clones' notes on one card would clash over `by`. The facts say it again at each read."""
    was = data.get("was")
    if not was or rec["state"] != "in_work" or was["state"] == "in_work":
        return
    del rec["history"][len(was.get("history", []))]  # settle's entry, the first after the stored ones
    if not rec["history"]:
        del rec["history"]
    for k in STATE_FIELDS:
        rec.pop(k, None)
    rec.update({k: v for k, v in was.items() if k in ("state",) + STATE_FIELDS})


def create_empty(root):
    """A new list, sealed by its own render; None, or why nothing was written."""
    return words.create_empty(root, LIST, render([], []))


def save(root, data):
    words.replace_file(os.path.join(root, LIST), render(data["records"], data["reseals"]).encode("utf-8"))


def print_hints(root, ids):
    """After a save, outside the lock: what refs.py check will say of these records, on stderr. L-756EIN: a stored text
    reddened it and no tool road changes a text. Never a refusal; stdout (scripts read the id there) and the exit stay."""
    try:
        import refs  # late, as in text_problems: refs may be broken
        with contextlib.redirect_stdout(io.StringIO()), contextlib.redirect_stderr(io.StringIO()):
            found = refs.record_hints(root, LIST, ids)
        lines = ["hint: %s: %s" % pair for pair in found]
    except BaseException as e:  # the write is done: nothing here may change the exit
        lines = ["hint: refs not checked: %s" % " ".join((str(e) or type(e).__name__).split())]
    if sys.stderr:  # None when closed: print would then take stdout
        try:
            print("\n".join(lines), end="\n" * bool(lines), file=sys.stderr, flush=True)
        except (OSError, ValueError):  # nobody reads it: the exit stays the write's
            sys.stderr = None


def locked_hinted(root, fn):
    """locked(root, fn) for a write of one record, whose id fn returns; then its hints."""
    print_hints(root, [locked(root, fn)])
    return 0


def given_session(a):
    return getattr(a, "session", None) or os.environ.get("FORGE_SESSION")


def session_of(a):
    s = given_session(a)
    if s is not None and not journal.SESSION_RE.fullmatch(s):
        raise Refuse("the session id must match [A-Za-z0-9_-]{1,128}")
    return s


def need_session(a):
    s = session_of(a)
    if not s:
        raise Refuse("no session id: " + SESSION_DOOR)
    return s


def text_problems(text, what="text", limit=TEXT_MAX):
    """Every problem of one text, in text_check's order (L-458WAS); [] for a good one."""
    if not isinstance(text, str) or not text.strip():
        return ["%s is empty" % what]
    try:
        text.encode("utf-8")
    except UnicodeEncodeError:
        return ["%s is not UTF-8" % what]
    out = []
    if len(text) > limit:
        out.append("%s is %d characters, over %d: write the detail in the source and cite it, it is never cut" % (what, len(text), limit))
    if any(ord(c) < 32 or ord(c) == 127 for c in text):
        out.append("%s holds a newline or a control character (%d characters)" % (what, len(text)))
    # L-54: a history note 'ratchets.py:358' made refs.py red and no push could carry the store; the one judge is refs, never copied.
    # Fail closed: a judge that cannot answer lets nothing through.
    try:
        import refs
        tokens = refs.line_ref_tokens(text)
    except Exception as e:
        return out + ["%s: cannot judge line references: %s" % (what, e)]
    if tokens:
        out.append("%s cites a line reference %s: write path::symbol or a key, never a line number" % (what, tokens[0][1]))
    return out


def text_check(text, what="text", limit=TEXT_MAX):
    refuse_all(text_problems(text, what, limit))
    return text


# L-162JGZ: a refusal that names an id or a source form names its door; one cause (words.id_cause), the words door constants
SOURCE_FORM = "kind:value"
UNKNOWN_KIND_TEXT = "source kind %r unknown; write " + SOURCE_FORM + ", known kinds: %s"
NO_VALUE_TEXT = "source %r has no value; write " + SOURCE_FORM + ", known kinds: %s"


def resolve_refusal(root, rid):
    """'cannot resolve <id>: <cause> <door>' or None when rid is a live word; the door follows the cause as in ratchets.resolve."""
    cause = words.id_cause(root, rid)
    if cause is None:
        return None
    door = words.SUPERSEDED_DOOR if cause.startswith("superseded by") else words.NO_RECORD_DOOR
    return "cannot resolve %s: %s %s" % (rid, cause, words.cause_door(cause, door))


def source_problem(root, rows, src, at_add):
    kind, _, val = str(src).partition(":")
    row = next((s for s in rows["sources"] if s["id"] == kind), None)
    if row is None:
        return UNKNOWN_KIND_TEXT % (kind, ", ".join(live_ids(rows, "sources")))
    if not val.strip():
        return NO_VALUE_TEXT % (src, ", ".join(live_ids(rows, "sources")))
    if row["check"] == "path" and at_add and not os.path.exists(os.path.join(root, val)):
        return "source path %s does not exist" % val
    if row["check"] == "stem" and not journal.SESSION_RE.fullmatch(val):
        return "source %r is not a stem [A-Za-z0-9_-]{1,128}" % src
    if row["check"] == "registry":
        return resolve_refusal(root, val) if WID_RE.fullmatch(val) else "cannot resolve %s: not a word id W-<n> %s" % (val, words.NO_RECORD_DOOR)
    return None


def find(data, rid):
    r = next((r for r in data["records"] if r["id"] == rid), None)
    if r is None:
        raise Refuse("no such record %s" % rid)
    return r


def activity(r):
    return max([r["created"]] + [x.get("date", "") for x in r.get("repeats", [])] + [h.get("date", "") for h in r.get("history", [])])


def closed_milestones(records):
    """card: t-11225CWD. [(id, cards)] of the milestone records not closed whose cards are all closed (spec H3); the start line and
    `unclosed` both list by this."""
    out = []
    for m in records:
        if m["kind"] != "milestone" or m["state"] in words.CLOSED:
            continue
        states = [r["state"] for r in records if m.get("key") in (r.get("milestones") or [])]
        if states and all(s in words.CLOSED for s in states):
            out.append((m["id"], len(states)))
    return sorted(out)


def idnum(r):
    return journal.idnum(r["id"]) if ID_RE.fullmatch(str(r["id"])) else 0


def is_due(r, day):
    return r["state"] == "held" and bool(r.get("redecide")) and r["redecide"] <= day


def num_of(r):
    """The record's number when legal, else +inf (an unnumbered record sorts after its group's numbered)."""
    n = r.get("number")
    return n if field_legal("number", n) else math.inf


def in_group_key(r):
    """The one order inside a group: number, idnum, id (queue_key's tail, place_number's neighbours, give_number's top)."""
    return (num_of(r), idnum(r), str(r["id"]))


def milestone_order(records):
    """Keys of the non-closed milestone records by (number, idnum): the timeline every queue is cut by (draft s2)."""
    live = [r for r in records if r["kind"] == "milestone" and isinstance(r.get("key"), str) and r["state"] not in words.CLOSED]
    return [r["key"] for r in sorted(live, key=in_group_key)]


def earliest(rec, order):
    """The record's earliest live milestone key, or None."""
    held = rec.get("milestones")
    return min([k for k in held if k in order], key=order.index, default=None) if isinstance(held, list) else None


def moved_keys(keys, target, order):
    """s7: a card's keys after it moves to the group `target` (None = no milestone): less its earliest live key and less
    every live key earlier than target, plus target; a key not in order (done, dropped) stays. Pure; the board's one composition."""
    if target is not None and target not in order:
        raise ValueError("target %r is not a live milestone" % (target,))
    cut = len(order) if target is None else order.index(target)
    first = earliest({"milestones": keys}, order)
    kept = [k for k in keys if k not in order or (k != first and order.index(k) >= cut)]
    return list(dict.fromkeys(kept if target is None else [target] + kept))


def queue_key(rec, order):
    """The one queue order: earliest live milestone, then number, then idnum. Priority, repeats, dates and
    activity are not in it; the unsorted `ordered` it replaced let a counter or a date outrank her placing."""
    first = earliest(rec, order)
    return (order.index(first) if first is not None else len(order),) + in_group_key(rec)


def is_queued(rec, rows):
    """False for a kind whose row says `queue: false` (milestones); rows are required so every caller ranks alike."""
    off = {k["id"] for k in rows["kinds"] if k.get("queue") is False}
    return rec["kind"] not in off


def priority_gap(rec, rows, prio, door, owner=False):
    """The one priority rule: its line when rec is in the rule (is_queued, state not closed) and prio is None.
    An agent's door becomes her road when her source holds the field (E11); owner=True keeps the door."""
    if prio is not None or not is_queued(rec, rows) or rec["state"] in words.CLOSED:
        return None
    hers = rec.get("owner_source", {}).get("priority")
    return PRIORITY_RULE % (rec["kind"], HER_PRIORITY % (hers, rec["id"]) if hers and not owner else door)


def queue_rank(records, rows):
    """{id: 1-based rank} over the non-closed queue-kind records: one global rank."""
    order = milestone_order(records)
    live = [r for r in records if r["state"] not in words.CLOSED and is_queued(r, rows)]
    return {r["id"]: i for i, r in enumerate(sorted(live, key=lambda r: queue_key(r, order)), 1)}


def group_of(rec, order, rows):
    """The group a number lives in: ("kind", K) for a `queue: false` kind, else its earliest live milestone key, or None."""
    if not is_queued(rec, rows):
        return ("kind", rec["kind"])
    return earliest(rec, order)


def group_text(g):
    return "no milestone" if g is None else ("kind %s" % g[1] if isinstance(g, tuple) else "milestone %s" % g)


def column_of(rec):
    """The one place that names a card's column, for the page, the digest and the list: closed states and in_work stand whatever the
    stage (work launched on an idea is work), else the stage, else the raw state; an open card's stage in_work shows as specified."""
    raw, stage = rec.get("state") or "open", rec.get("stage")
    if raw in ("done", "dropped", "held", "in_work"):
        return raw
    if stage == "in_work":
        return "specified"
    return stage or ("specified" if raw == "specified" else "idea")


def question_of(rec):
    """The question a record shows: its object, or its Russian title and note (the owner reads it; `text` is the agents')
    for a kind-question record meant for the owner in any state (held, in_work too, as serve.py lists it today); done/dropped are
    N5's closure rule, not this reader's."""
    if isinstance(rec.get("question"), dict):
        return rec["question"]
    if rec["kind"] != "question" or rec.get("for") != "owner":
        return None
    return dict({"text": rec.get("title_ru") or rec["text"]}, **({"context": rec["note_ru"]} if rec.get("note_ru") else {}))


def place_number(group, moved, neighbour, side):
    """(number, {id: number}): `moved` placed before or after `neighbour` among `group` (records of one group). The midpoint;
    no integer gap -> the numbered members renumbered by GAP (second value). An unnumbered record is no lower bound: refused."""
    seq = sorted((r for r in group if r["id"] != moved["id"]), key=in_group_key)
    at = next(i for i, r in enumerate(seq) if r["id"] == neighbour["id"]) + (side == "after")
    prev, nxt = (seq[at - 1] if at else None), (seq[at] if at < len(seq) else None)
    if prev is not None and num_of(prev) == math.inf:
        raise Refuse("%s has no number: place against a numbered record" % prev["id"])
    lo, hi = (num_of(prev) if prev else 0), (num_of(nxt) if nxt else math.inf)
    mid = lo + GAP if hi == math.inf else (lo + hi) // 2
    if lo < mid < hi and mid <= NUMBER_MAX:
        return mid, {}
    numbered = [r for r in seq if num_of(r) != math.inf]
    fresh = {r["id"]: GAP * (i + 1) for i, r in enumerate(numbered[:at] + [moved] + numbered[at:])}
    was = {r["id"]: num_of(r) for r in numbered}
    return fresh.pop(moved["id"]), {i: n for i, n in fresh.items() if was[i] != n}


def set_number(data, rec, number, renum, ts, src, owner, root, session):
    """Writes the mover's number with its road and the renumbered others: her source goes to the mover only; a
    renumbered record keeps its own road, her one takes the mover's source (only her move reaches it)."""
    for rid in renum:
        if not owner and find(data, rid).get("owner_source", {}).get("number"):
            raise Refuse("%s: number set by the owner, a renumber would move it (door: owner-set)" % rid)
    for rid, n in renum.items():
        other = find(data, rid)
        hist(other, ts, session, other.get("number"), n, "number renumber by %s" % src, field="number")
        other["number"] = n
        if other.get("owner_source", {}).get("number"):
            other["owner_source"]["number"] = src
    change_field(rec, "number", number, ts, src, owner, root, session)


def give_number(data, rows, rec, ts, session, root):
    """add: the number is the top of the record's group plus GAP, agent_source the session."""
    order = milestone_order(data["records"])
    g = group_of(rec, order, rows)
    mates = [r for r in data["records"] if r["state"] not in words.CLOSED and group_of(r, order, rows) == g and num_of(r) != math.inf]
    last = max(mates, key=in_group_key, default=None)
    n, renum = place_number(mates, rec, last, "after") if last else (GAP, {})
    set_number(data, rec, n, renum, ts, session, False, root, session)


def place_target(a, data, rec):
    """(side, neighbour) of --before/--after: the form; place judges the queue."""
    if a.before and a.after:
        raise Refuse("pass --before or --after, not both")
    side, nid = ("before", a.before) if a.before else ("after", a.after)
    nb = find(data, nid)
    if nb["id"] == rec["id"]:
        raise Refuse("%s cannot be placed against itself" % nid)
    return side, nb


def place(data, rows, rec, a, ts, src, owner, root):
    """--before/--after, alone or after --milestones (applied first, so the group is the new one): one save, one source."""
    side, nb = place_target(a, data, rec)
    if rec["state"] in words.CLOSED or nb["state"] in words.CLOSED:
        raise Refuse("a closed record has no place in the queue")
    order = milestone_order(data["records"])
    mine, theirs = group_of(rec, order, rows), group_of(nb, order, rows)
    for x, y, gx, gy in ((rec, nb, mine, theirs), (nb, rec, theirs, mine)):
        if isinstance(gx, tuple) and gx != gy:
            raise Refuse("%s is a %s, %s is not: a %s moves among %ss" % (x["id"], gx[1], y["id"], gx[1], gx[1]))
    if mine != theirs:
        raise Refuse("%s is in %s, %s in %s: pass --milestones %s too" % (rec["id"], group_text(mine), nb["id"], group_text(theirs), theirs or "none"))
    if not owner and rec.get("owner_source", {}).get("number"):
        raise Refuse("number set by the owner (%s): her word, then `worklist.py owner-set`" % rec["owner_source"]["number"])
    mates = [r for r in data["records"] if r["state"] not in words.CLOSED and group_of(r, order, rows) == mine]
    n, renum = place_number(mates, rec, nb, side)
    set_number(data, rec, n, renum, ts, src, owner, root, session_of(a))


def passed_tag(r, tag):
    return tag if r.get("release") == "yes" and r["state"] not in words.CLOSED and tag and r.get("marked_after_tag") != tag else None


def hist(rec, ts, session, frm, to, note="", **extra):
    """session keys the entry: without it two clones' equal entries of one second merged into one (L-677NVY). None: no key."""
    entry = dict({"date": ts, "from": frm, "to": to, "note": note}, **extra)
    if session:
        entry["session"] = session
    rec.setdefault("history", []).append(entry)


def change_field(rec, f, val, ts, src, owner, root, session):
    """One change of an owner field (priority, release, milestones, number) with exactly one source (owner: W-n / pane <ts>; agent: session
    stem)."""
    old = rec.get(f)
    if val is None:
        rec.pop(f, None)
    else:
        rec[f] = val
    if f == "release":
        tag, err = newest_tag(root) if val == "yes" else (None, None)
        if err:
            raise Refuse("release: unknown -- %s" % err)
        rec.pop("marked_after_tag", None)
        if val == "yes":
            rec["marked_after_tag"] = tag or "none"
    mine, other = ("owner_source", "agent_source") if owner else ("agent_source", "owner_source")
    rec.setdefault(mine, {})[f] = src
    rec.get(other, {}).pop(f, None)
    if not rec.get(other, True):
        rec.pop(other)
    hist(rec, ts, session, old, val, "%s by %s" % (f, src), field=f)


def feature_ids(rows):
    return [f["id"] for e in rows["epics"] for f in e["features"]]


def known_milestones(data):
    """Keys of the milestone records not dropped: the only values `milestones` may name (E4)."""
    return [r["key"] for r in data["records"] if r["kind"] == "milestone" and "key" in r and r["state"] != "dropped"]


def field_value(f, raw, rec, data):
    """The checked value of one --<field> argument for `rec`; None drops the field."""
    if f == "milestones":
        if rec["kind"] == "milestone":
            raise Refuse("a milestone record carries no milestones")
        known = known_milestones(data)
        if raw == "none":
            return None
        keys = [k.strip() for k in raw.split(",")]
        if not all(KEY_RE.fullmatch(k) for k in keys):
            raise Refuse("--milestones takes keys K[,K] or none, each 1-60 characters with no space or comma")
        keys = list(dict.fromkeys(keys))
        if [k for k in keys if k not in known]:
            raise Refuse("unknown milestone %s; live: %s" % (", ".join(k for k in keys if k not in known), ", ".join(known) or "none"))
        return keys
    legal = ("P1", "P2", "P3", "none") if f == "priority" else ("yes", "no")
    if raw not in legal:
        raise Refuse("--%s takes %s" % (f, "|".join(legal)))
    return None if raw == "none" else raw


def agent_fields(rec, a, ts, session, root, data):
    for f in OWNER_FIELDS:
        raw = getattr(a, f, None)  # number has no flag yet (N2)
        if raw is None:
            continue
        val = field_value(f, raw, rec, data)
        theirs = rec.get("owner_source", {}).get(f)
        if theirs:
            raise Refuse("%s set by the owner (%s): her word, then `worklist.py owner-set`" % (f, theirs))
        if f == "release" and rec.get("release") == "yes":
            # t-2103 finding 7: unreadable tags skipped this refusal, so an agent moved a passed mark; unknown refuses too
            tag, err = newest_tag(root)
            if err:
                raise Refuse("release: unknown -- %s: a marked record is not moved on no data (door: owner-set)" % err)
            if passed_tag(rec, tag):
                raise Refuse("release passed %s: ask the owner (door: owner-set)" % tag)
        change_field(rec, f, val, ts, session, False, root, session)


def topic_candidates(data, topic):
    # the card: newest activity first (view and line read queue_key)
    return sorted([r for r in data["records"] if r["topic"] == topic and r["state"] != "done"], key=lambda r: (activity(r), idnum(r)), reverse=True)


def live_ids(row, key):
    """The ids of row[key] less the retired ones: what a refusal and the help offer."""
    return [r["id"] for r in row[key] if not r.get("retired")]


def feature_list(rows):
    """`<epic>: <feature>, ...` joined by `; `: the one text of --feature's refusals and of the help."""
    return "; ".join("%s: %s" % (e["id"], ", ".join(live_ids(e, "features"))) for e in rows["epics"] if not e.get("retired"))


def help_lists(root, cmd):
    """The lists `add --help` and `set --help` end with (spec N3, F7); a bad rows file never costs the help its exit 0."""
    try:
        rows = load_rows(root)
    except Refuse as e:
        return "lists: not read: %s" % e
    keys = ("kinds", "topics", "sources") if cmd == "add" else ()  # set takes no --kind, --topic, --source
    return "\n".join(["%s: %s" % (k, ", ".join(live_ids(rows, k))) for k in keys] + ["features: " + feature_list(rows)])


def check_kind_topic(rows, a):
    bad = []
    for what, val, key in (("kind", a.kind, "kinds"), ("topic", a.topic, "topics")):
        if val not in live_ids(rows, key):
            door = "; add a row to forge/worklist-rows.yaml in the same commit" if what == "topic" else ""
            bad.append("unknown %s %r; known: %s%s" % (what, val, ", ".join(live_ids(rows, key)), door))
    refuse_all(bad)


def feature_gap(a, rows):
    """A new card of a queue kind names its epic by one of the epic's features: its line when it names none, else None."""
    if a.feature is not None or not is_queued({"kind": a.kind}, rows):
        return None
    return "--feature is required, the part of an epic the card belongs to: " + feature_list(rows)


def add_checks(root, rows, data, a):
    """Every form problem of one add call at once (L-458WAS): (text, plain, origin, session), else one refusal."""
    bad = []
    attempt(bad, check_kind_topic, rows, a)
    text = attempt(bad, text_check, a.text)
    if a.title_ru is None:
        bad.append("title_ru is required: the plain title the board shows, in the project's chat language")
    if a.question is not None and a.kind != "question":
        bad.append("--question is for --kind question")
    source = source_problem(root, rows, a.source, True)
    if source:
        bad.append(source)
    if a.goal and (a.kind != "idea" or not os.path.exists(os.path.join(root, a.goal))):
        bad.append("--goal is for kind idea with an existing path")
    if a.for_:
        attempt(bad, for_value, a.for_)
    plain, more = plain_values(a, rows, data, None, root, a.kind == "question")
    bad += more + owner_field_problems(a, {"kind": a.kind}, data)  # no truthiness guard: `--priority ""` refused (S2, R1)
    prio = None if a.priority in (None, "none") else a.priority
    bad += [g for g in [priority_gap({"id": None, "kind": a.kind, "state": "open"}, rows, prio, PRIORITY_FLAG), feature_gap(a, rows)] if g]
    origin = attempt(bad, discovered_value, a, data)
    session = attempt(bad, need_session, a)  # N1: the id carries the session's tag; no session, no id
    refuse_all(bad)
    return text, plain, origin, session


def show_candidates(cands, topic):
    for r in cands[:20]:
        print("%s %s %s%s: %s" % (r["id"], r["state"], r["kind"], " (reason: %s)" % r["reason"] if r["state"] == "dropped" else "", r["text"][:120]))
    if len(cands) > 20:
        print("and %d more: worklist.py list --topic %s" % (len(cands) - 20, topic))
    raise Refuse("candidates shown: rerun with --new, or worklist.py repeat L-<n> --source ...", 4)


def question_problems(q, ids=None):
    """Problems of a question object (section 2 of the one-tracker draft); pure. `ids`: record ids `related` may name, None = not judged."""
    if not isinstance(q, dict) or not q:
        return ["question is not a non-empty object"]
    out = ["question key %r unknown; known: %s" % (k, ", ".join(Q_KEYS)) for k in q if k not in Q_KEYS]
    for k, limit in (("text", TEXT_MAX), ("context", NOTE_MAX), ("resolved", TEXT_MAX)):
        out += text_problems(q[k], "question " + k, limit) if k in q else []
    if "text" not in q and "resolved" not in q:
        out.append("question text is required unless resolved")
    if "when" in q and q["when"] not in WHENS:
        out.append("question when %r is none of %s" % (q["when"], "|".join(WHENS)))
    if "related" in q and (not isinstance(q["related"], str) or (ids is not None and q["related"] not in ids)):
        out.append("question related %r is not a record" % (q["related"],))
    return out + option_problems(q.get("options", []))


def option_problems(opts):
    if not isinstance(opts, list) or len(opts) > OPT_MAX:
        return ["question options is a list of at most %d" % OPT_MAX]
    out, seen = [], set()
    for o in opts:
        if not isinstance(o, dict) or not all(isinstance(o.get(k), str) and o[k] for k in ("id", "label")):
            out.append("question option needs a str id and label")
            continue
        out += ["question option %s key %r unknown; known: %s" % (o["id"], k, ", ".join(("id", "label", "defer") + OPT_STR)) for k in o if k not in ("id", "label", "defer") + OPT_STR]
        out += ["question option %s %s is not a str" % (o["id"], k) for k in OPT_STR if k in o and not isinstance(o[k], str)]
        out += ["question option %s defer is not a bool" % o["id"]] if "defer" in o and not isinstance(o["defer"], bool) else []
        out += ["question option id %s twice" % o["id"]] if o["id"] in seen else []
        seen.add(o["id"])
    return out


def read_question(raw):
    if raw != "-":
        raise Refuse("--question takes - (the JSON object on stdin)")
    try:
        q = json.loads(sys.stdin.buffer.read().decode("utf-8"))
    except UnicodeDecodeError:
        raise Refuse("--question: stdin is not UTF-8")
    except ValueError as e:
        raise Refuse("--question: stdin is not JSON (%s)" % e)
    return q


def key_value(key, data):
    if not KEY_RE.fullmatch(key):
        raise Refuse(KEY_TEXT % key)
    if any(key in (r["id"], r.get("key")) for r in data["records"]):
        raise Refuse("key %r is a record id or another record's key" % key)
    return key


def not_in_chat_language(root, text):
    """True when the owner's chat language is Russian and text holds no Russian letter; another language is not judged."""
    return not RUSSIAN_RE.search(text) and chat_language(root) == "ru"


def chat_language(root, out=print):
    import project  # late: only these answers need the data file
    try:
        return project.read(root, ("chat_language",), out=out)["chat_language"]
    except project.Broken as e:
        raise Refuse(str(e))


def says_russian(root):
    """The language of the program's own words here. A data file that does not say keeps the Russian ones: a reader is never refused for a label."""
    try:
        return chat_language(root, lambda text: None) == "ru"
    except Refuse:
        return True


def question_value(a, rec, data, root):
    """The checked question object --question or --resolve makes, or None when neither is given."""
    if a.question is not None and getattr(a, "resolve", None) is not None:
        raise Refuse("pass --question or --resolve, not both")
    q = None
    if a.question is not None:
        q = read_question(a.question)
    if getattr(a, "resolve", None) is not None:
        if rec is None or not isinstance(rec.get("question"), dict):
            raise Refuse("--resolve needs a record that holds a question")
        q = dict(rec["question"], resolved=text_check(a.resolve, "resolved"))
    bad = question_problems(q, {r["id"] for r in data["records"]}) if q is not None else []
    if not bad and a.question is not None:
        bad = ["question %s holds no Russian: the owner reads it on the board" % k for k in ("text", "context")
               if k in q and not_in_chat_language(root, q[k])]
    refuse_all(bad)
    return q


OWNER_IDS_MAX = 30


def owner_ids_value(root, raw):
    """--owner-ids: W-/D- ids comma-separated (each a live word or decision, repeats collapsed in order) or `none` (None: drop the field).
    L-219HOU: the import left words given after it unlinked and no flag could link them."""
    if raw.strip() == "none":
        return None
    ids = [x.strip() for x in raw.split(",")]
    if not all(ids):
        raise Refuse("--owner-ids takes W-/D- ids comma-separated or none; an item is empty")
    ids = list(dict.fromkeys(ids))
    if len(ids) > OWNER_IDS_MAX:
        raise Refuse("--owner-ids takes at most %d ids, got %d" % (OWNER_IDS_MAX, len(ids)))
    refuse_all(["cannot link %s: %s" % (i, c) for i in ids for c in [words.id_cause(root, i, kinds=("word", "decision"))] if c])
    return ids


def feature_value(feature, rows):
    if not any(feature in live_ids(e, "features") for e in rows["epics"] if not e.get("retired")):
        raise Refuse("feature %r is not in the epics of %s; known (<epic>: <its features>): %s" % (feature, ROWS, feature_list(rows)))
    return feature


def doc_value(doc):
    if doc == "none":  # drops the field, as --milestones none
        return None
    if doc_problem(doc):
        raise Refuse(doc_problem(doc))
    return doc


def stage_value(stage):
    if stage not in STAGES:
        raise Refuse("--stage takes %s" % "|".join(STAGES))
    return stage


def plain_values(a, rows, data, rec=None, root=None, ask=True):
    """The checked values of the fields an agent writes freely (no source): title_ru, note_ru, feature, stage, key, owner_ids, doc, question, resolve.
    owner_ids and doc None mean `none`: the caller drops the field. Returns (values, problems): a bad value is named, left out (L-458WAS); ask False: no stdin."""
    out, bad = {}, []
    for name, raw, check, args in (
            ("owner_ids", getattr(a, "owner_ids", None), owner_ids_value, (root, getattr(a, "owner_ids", None))),
            ("title_ru", a.title_ru, text_check, (a.title_ru, "title_ru")),
            ("note_ru", a.note_ru, text_check, (a.note_ru, "note_ru", NOTE_MAX)),
            ("feature", a.feature, feature_value, (a.feature, rows)),
            ("doc", getattr(a, "doc", None), doc_value, (getattr(a, "doc", None),)),
            ("stage", a.stage, stage_value, (a.stage,)),
            ("key", getattr(a, "key", None), key_value, (getattr(a, "key", None), data))):
        if raw is None:
            continue
        n = len(bad)
        val = attempt(bad, check, *args)
        if len(bad) == n:
            out[name] = val
    q = attempt(bad, question_value, a, rec, data, root) if ask else None
    return (dict(out, question=q) if q is not None else out), bad


def apply_plain(rec, plain):
    """Write the checked plain values; an owner_ids or doc of None (`none`) drops the field."""
    rec.update({k: v for k, v in plain.items() if v is not None or k not in ("owner_ids", "doc")})
    for f in ("owner_ids", "doc"):
        if f in plain and plain[f] is None:
            rec.pop(f, None)


def id_counts(records):
    return collections.Counter(r["id"] for r in records if isinstance(r["id"], str))


def discovery_problem(rec, counts=None):
    """Provenance is not question.related (an answer projection) or a dependency."""
    if "discovered_from" not in rec:
        return None
    origin = rec["discovered_from"]
    if not isinstance(origin, str) or not ID_RE.fullmatch(origin) or origin == rec["id"]:
        return "discovered_from: choose another record by its L-<n> id"
    if counts is not None and counts[origin] != 1:
        return "discovered_from: choose one existing, unique L-<n> id from worklist.py list --all"
    return None


def for_value(for_):
    """The one --for judge of add and set (I3)."""
    if for_ not in FOR:
        raise Refuse("--for takes %s" % "|".join(FOR))
    return for_


def owner_field_problems(a, rec, data):
    """Problems of the owner fields given, for rec's kind (field_value judges)."""
    bad = []
    for f in OWNER_FIELDS:
        if getattr(a, f, None) is not None:
            attempt(bad, field_value, f, getattr(a, f), rec, data)
    return bad


def discovered_value(a, data):
    """add's --discovered-from origin or None; refused twice or not one existing L- id."""
    if a.discovered_from is None:
        return None
    if len(a.discovered_from) != 1:
        raise Refuse("pass --discovered-from only once, with the original card id")
    problem = discovery_problem({"id": None, "discovered_from": a.discovered_from[0]}, id_counts(data["records"]))
    if problem:
        raise Refuse(problem)
    return a.discovered_from[0]


def new_record(data, a, text, session, origin):
    rec = {"id": journal.next_id("L", [r["id"] for r in data["records"]], session), "kind": a.kind, "topic": a.topic, "text": text, "source": a.source, "created": now_ts(), "state": "open"}
    if a.goal:
        rec["goal"] = a.goal
    if origin is not None:
        rec["discovered_from"] = origin
    rec["for"] = a.for_ or ("owner" if a.kind == "question" else "lead")
    rec["repeats"], rec["history"] = [], []
    return rec


def cmd_add(root, a):
    def run():
        rows, data = writable(root)
        text, plain, origin, session = add_checks(root, rows, data, a)
        cands = topic_candidates(data, a.topic)
        if cands and not a.new:
            show_candidates(cands, a.topic)
        rec = new_record(data, a, text, session, origin)
        apply_plain(rec, plain)
        if any(getattr(a, f, None) for f in OWNER_FIELDS):
            agent_fields(rec, a, rec["created"], session, root, data)
        give_number(data, rows, rec, rec["created"], session, root)
        data["records"].append(rec)
        save(root, data)
        print(rec["id"])
        return rec["id"]
    return locked_hinted(root, run)


def cmd_repeat(root, a):
    def run():
        rows, data = writable(root, given_session(a), a.id)
        rec = find(data, a.id)
        bad = [p for p in [source_problem(root, rows, a.source, True)] if p]
        if rec["state"] in words.CLOSED:  # reopening creates a live card: it needs a priority first (I2: before the write)
            door = "worklist.py set %s %s, then the repeat" % (rec["id"], PRIORITY_FLAG)
            bad += [g for g in [priority_gap(dict(rec, state="open"), rows, rec.get("priority"), door)] if g]
        session = attempt(bad, session_of, a)
        refuse_all(bad)
        ts = now_ts()
        rec.setdefault("repeats", []).append(dict({"date": ts, "source": a.source}, **({"session": session} if session else {})))
        if rec["state"] in words.CLOSED:
            kept = {k: rec.pop(k) for k in STATE_FIELDS if k in rec}  # one list: a repeat of an imported done card drops `carried` too (E16)
            hist(rec, ts, session, rec["state"], "open", "reopened by repeat; kept %s" % json.dumps(kept, ensure_ascii=False))
            rec["state"] = "open"
        keep_state(data, rec)
        save(root, data)
        print("%s repeated (%d)" % (rec["id"], len(rec["repeats"])))
        return rec["id"]
    return locked_hinted(root, run)


def held_date(rec, a):
    day, d = parse_date(today()), parse_date(a.redecide)
    if d is None or d <= day:
        raise Refuse("--redecide must be a date after today (a held record looks forward)")
    if (d - day).days > MAX_AHEAD:
        raise Refuse("--redecide is over %d days ahead: a probe, or drop with a reason" % MAX_AHEAD)
    rec["redecide"] = a.redecide


def condition_of(rec):
    """What the card waits for, on a live card only: its probe's words or the day to go back to it; None when it waits for nothing."""
    return None if rec["state"] in words.CLOSED else (rec.get("probe") or {}).get("action") or rec.get("redecide")


def condition_given(a):
    return any(v is not None for v in (a.probe_action, a.probe_who, a.redecide))  # an empty one is refused, never dropped


def set_condition(rec, a, session, ts, root):
    """A condition with no new state: an open card's start, or a held card's return, said anew; the next state change drops it."""
    if rec["state"] not in ("open", "held"):
        raise Refuse("a condition stands on an open or held card; %s is %s" % (rec["id"], rec["state"]))
    for k in ("probe", "redecide"):
        rec.pop(k, None)
    held_fields(rec, a, session, ts, root)


def condition_problems(a, rec, data, root):
    """[] or the one refusal of a lead's condition a `set` would write that names no card able to close: in free words nothing
    showed it met, and such cards stood wrong. A named card the facts finished is closed, as the page shows it, though the store
    does not say so yet. The write alone judges; another who, and owner-set, say when themselves."""
    if not (a.probe_who == "lead" and a.probe_action and not a.redecide and a.state in (None, "held")):
        return []
    named = [i for i in dict.fromkeys(cardfacts.ID_RE.findall(a.probe_action)) if i != rec["id"] and re.fullmatch(cardfacts.CARD, i)]
    live = [r for r in data["records"] if r["id"] in named and r["state"] not in words.CLOSED]
    if any(fields.get("state") != "done" for fields, _ in cardfacts.judge_all(root, live, data["records"]).values()):
        return []
    known = {r["id"] for r in data["records"]}
    unknown, shut = [i for i in named if i not in known], [i for i in named if i in known]
    why = (["the list holds no " + ", ".join(unknown)] if unknown else []) + (
        ["closed, so met already: " + ", ".join(shut)] if shut else [])
    return ["a lead's condition names another card that is not closed (%s); door: name the card it waits for (L-<n>), or give a date "
            "(--redecide), or give no condition (--state open takes an old one off), since the card's own work holds nothing back" % (
                "; ".join(why) or "none is named")]


def held_fields(rec, a, session, ts, root):
    if a.redecide:
        held_date(rec, a)
    elif a.probe_action and a.probe_who and WHO_RE.fullmatch(a.probe_who):
        action = text_check(a.probe_action, "probe action")
        if not_in_chat_language(root, action):
            raise Refuse("--probe-action holds no Russian: the owner reads the condition on the card")
        rec["probe"] = {"action": action, "who": a.probe_who}
    else:
        raise Refuse("held needs --probe-action and --probe-who (lead|owner|<role>|ci:<job>) or --redecide")


def newest_naming(root, rid):
    """L-625EVD: the tail of the done refusal, naming the newest commit on a local ref whose message holds rid as a whole word
    (L-62 is not L-625EVD); "" when there is none or git fails."""
    word = "(^|[^A-Za-z0-9_])%s([^A-Za-z0-9_]|$)" % rid
    out = journal.git_text(root, ["log", "--branches", "--tags", "-1", "-E", "--grep=" + word, "--no-show-signature", "--abbrev=7",
                                  "--format=%h %s"])[0]
    if not out:
        return ""
    sha, _, subject = out.strip().partition(" ")
    return "; newest commit naming %s: %s %s; if it holds the work: worklist.py set %s --state done --commit %s" % (
        rid, sha, subject, rid, sha)


def done_fields(rec, a, session, ts, root):
    if rec["kind"] == "question":
        why = a.answer and words.id_cause(root, a.answer)
        if why and words.cause_door(why, None):  # an unreadable registry: recording a decision opens nothing
            raise Refuse(resolve_refusal(root, a.answer))
        got = words.resolve_id(root, a.answer) if a.answer and (WID_RE.fullmatch(a.answer) or DID_RE.fullmatch(a.answer)) else None
        if got is None and why and why.startswith(words.both_text()):  # the id stands twice: one more record opens nothing
            raise Refuse("cannot resolve %s: %s" % (a.answer, why))
        # D-<n> is the Architect's answer (L-54: decisions could not close their questions); only a decision record counts
        if got is None or (a.answer.startswith("D-") and got[0] != "decision"):
            raise Refuse("done on a question needs --answer W-<n> or D-<n> that resolves; an answer that stands in a spec or was "
                         "decided in the work: record a decision by words.py add, then --answer D-<n>")
        if got[1]:  # the question would keep an answer that no longer holds
            raise Refuse("cannot resolve %s: superseded by %s %s" % (a.answer, got[1], words.SUPERSEDED_DOOR))
        rec["answer"] = a.answer
        return
    if not a.commit or not SHA_RE.fullmatch(a.commit):
        raise Refuse(DONE_DOOR + ("" if a.commit else newest_naming(root, rec["id"])))
    rec["commit"] = a.commit


def dropped_fields(rec, a, session, ts, root):
    rec["reason"] = text_check(a.reason or "", "reason")


def in_work_fields(rec, a, session, ts, root):
    rec["by"], rec["since"] = session, ts


STATE_RULES = {"held": held_fields, "done": done_fields, "dropped": dropped_fields, "in_work": in_work_fields}  # open: no field


def state_fields(rec, a, session, ts, root):
    """The new state's required field; the old state's fields are dropped (git keeps them, the history only the move)."""
    if a.state not in STATES:
        raise Refuse("--state takes %s" % "|".join(STATES))
    for k in STATE_FIELDS:
        rec.pop(k, None)  # the old state's fields never stand beside the new state
    if a.state in STATE_RULES:
        STATE_RULES[a.state](rec, a, session, ts, root)


def held_by_other(rec, session):
    """The one test: rec is in_work and another session holds it (hold_refused, take_over, set_checks)."""
    return rec["state"] == "in_work" and rec.get("by") != session


def hold_refused(rec, a):
    """A record another session holds in_work is refused to every write that is no take-over."""
    if held_by_other(rec, session_of(a)) and not a.take_over:
        last = (rec.get("history") or [{}])[-1].get("note", "")
        raise Refuse("%s is held in_work by %s since %s%s; door: set %s --take-over --reason \"<why>\"" % (
            a.id, rec.get("by"), rec.get("since"), " (" + last + ")" if last.startswith("take-over") else "", a.id))


def take_over(rec, a, session, ts):
    """The record alone keeps a take-over: the history entry names both sessions and the reason."""
    if not held_by_other(rec, session):
        raise Refuse("--take-over is for a record another session holds in_work")
    took = (rec["by"], text_check(a.reason or "", "reason"))
    hist(rec, ts, session, rec["state"], rec["state"], "take-over: %s (%s -> %s)" % (took[1], took[0], session))
    rec["by"], rec["since"] = session, ts
    return took


def set_state(rec, a, session, ts, root):
    old = rec["state"]
    if a.state and not (a.state == "in_work" and old == "in_work"):
        state_fields(rec, a, session, ts, root)
        hist(rec, ts, session, old, a.state, text_check(a.note) if a.note else "")
        rec["state"] = a.state
    elif not a.state and condition_given(a):
        set_condition(rec, a, session, ts, root)
        hist(rec, ts, session, old, old, "condition: %s" % condition_of(rec))
    elif a.state and a.note:  # t-9591: the holder's note on an already in_work record was printed `set` and dropped
        hist(rec, ts, session, old, old, text_check(a.note))


def set_session(a, owned):
    """Required for a take-over, in_work, an owned field or a place; else optional."""
    return need_session(a) if a.take_over or a.state == "in_work" or owned else session_of(a)


def nothing_given(a, owned, plain):
    return not (a.take_over or a.state or a.for_ or owned or a.note or plain or condition_given(a))


def set_gap(rows, rec, a, owner=False):
    """The priority rule for a set or owner-set call (E6, E9): only a write that removes a priority or reopens a closed card (I4)."""
    if a.state not in (None,) + STATES:  # an illegal state is state_fields' problem alone
        return []
    after = dict(rec, state=a.state or rec["state"])
    prio = rec.get("priority") if a.priority is None else (None if a.priority == "none" else a.priority)
    if a.priority == "none" or (rec["state"] in words.CLOSED and after["state"] not in words.CLOSED):
        return [g for g in [priority_gap(after, rows, prio, PRIORITY_FLAG, owner)] if g]
    return []


def unread_flags(a, kind):
    """A form problem per state field the call would drop in silence (measured on L-641HJZ): one that its state, or a call with no
    state, does not read; words or their judge beside a date."""
    done = "answer" if kind == "question" else "commit"
    reads = dict.fromkeys(("probe_action", "probe_who", "redecide"), ("held", None))
    reads.update(commit=("done",) if done == "commit" else (), answer=("done",) if done == "answer" else (), reason=("dropped",))
    bad = ["pass --probe-action with --probe-who, or --redecide, not both"] if a.redecide is not None and (
        a.probe_action is not None or a.probe_who is not None) else []
    if a.state not in (None,) + STATES:  # an illegal state is state_fields' problem alone
        return bad
    given = [f for f in reads if getattr(a, f) is not None and not (f == "reason" and a.take_over)]  # take_over reads it
    return bad + ["--%s is read only with %s (%s drops it)" % (f.replace("_", "-"), READ_WITH[f], "--state " + a.state if a.state else "no --state")
                  for f in given if a.state not in reads[f]]


def set_checks(root, rows, data, rec, a, ts, owned):
    """Every form problem of one set call before any write (L-458WAS): (plain, session); state rules on a copy."""
    plain, bad = plain_values(a, rows, data, rec, root)
    session = attempt(bad, set_session, a, owned)
    if a.take_over and held_by_other(rec, session):  # R2: else take_over refuses first
        attempt(bad, text_check, a.reason or "", "reason")
    if a.state and not (a.state == "in_work" and rec["state"] == "in_work"):
        attempt(bad, state_fields, dict(rec), a, session, ts, root)
    elif not a.state and condition_given(a):
        attempt(bad, set_condition, dict(rec), a, session, ts, root)
    bad += condition_problems(a, rec, data, root)
    if a.note:
        attempt(bad, text_check, a.note)
    if a.for_:
        attempt(bad, for_value, a.for_)
    bad += owner_field_problems(a, rec, data)
    bad += set_gap(rows, rec, a)
    bad += unread_flags(a, rec["kind"])
    if a.before or a.after:
        attempt(bad, place_target, a, data, rec)
    if not bad and nothing_given(a, owned, plain):
        bad.append("nothing to set")
    refuse_all(bad)
    return plain, session


def replaced_lines(was, plain):
    """Spec N3, F7: a Russian text another replaces is said whole, on one line; the record keeps no copy of it."""
    return ["replaced %s: %s" % (f, (old if isinstance(old, str) else json.dumps(old, ensure_ascii=False)).replace("\r", "\\r").replace("\n", "\\n"))
            for f, old in was.items() if old and plain.get(f, old) != old]


def cmd_set(root, a):
    def run():
        rows, data = writable(root, given_session(a), a.id)
        rec, ts = find(data, a.id), now_ts()
        moves = bool(a.before or a.after)
        owned = moves or any(getattr(a, f, None) for f in OWNER_FIELDS)  # a field her word owns, or a place: needs a session
        hold_refused(rec, a)
        was = {f: rec.get(f) for f in ("title_ru", "note_ru") + (("question",) if a.question is not None else ())}
        plain, session = set_checks(root, rows, data, rec, a, ts, owned)
        if a.take_over:
            take_over(rec, a, session, ts)
        set_state(rec, a, session, ts, root)
        if a.for_:
            rec["for"] = a.for_
        agent_fields(rec, a, ts, session, root, data)
        if moves:
            place(data, rows, rec, a, ts, session, False, root)
        apply_plain(rec, plain)
        if a.note and not a.state:
            hist(rec, ts, session, rec["state"], rec["state"], text_check(a.note))
        if not (a.state or a.take_over):
            keep_state(data, rec)
        save(root, data)
        print("\n".join(["set %s" % a.id] + replaced_lines(was, plain)))
        return rec["id"]
    return locked_hinted(root, run)


def cloud_mark(rec):
    """The newest cloud note of the record's present take, or "". History is read by date (a merge reorders entries), of one
    second the later written first; a field's entry is no move."""
    for h in reversed(sorted(rec.get("history", []), key=lambda h: h.get("date", ""))):
        if "field" in h:
            continue
        note = h.get("note") or ""
        if note.startswith("take-over") or h.get("to") != "in_work":  # a closing note that reads as the mark is no take
            break
        if note.startswith((CLOUD, BACK)):
            return note
    return ""


def take_problem(rec, want, name, session):
    """None, or why this copy of the record does not allow the mark `want`."""
    mark, mine = cloud_mark(rec), rec["state"] == "in_work"
    if not held_by_other(rec, session):
        if want.startswith(BACK):
            ok = mine and mark in (CLOUD + name, "")
        else:
            ok = rec["state"] == "open" or (mine and not mark.startswith(CLOUD))
        if ok or mark == want:
            return None
    return "state %s, by %s since %s, mark %r" % (rec["state"], rec.get("by"), rec.get("since"), mark)


def merged_one(old, far, rec):
    """The record as the merge base, origin's copy and `rec` give it together; the first two are lists of none or one."""
    got, probs = merge_records(old, far, [rec])
    if probs:
        raise Refuse("%s; door: git merge origin/main here, or undo the change here" % "; ".join(probs))
    return got[0]


def tree_problems(rec, recs, rows, tree):
    """What the CI rows `words` and `refs` would say of rec among `recs`, the list of the tree that is to be pushed."""
    import project
    import refs
    halves, err = words.read_halves(tree)
    if err:
        return [err]
    try:
        book = words.Book(words.joined(halves), set(words.by_id(halves.forge)), words.settings(tree))
    except project.Broken as e:
        return [str(e)]
    known = {r["id"] for r in recs}
    out = record_problems(rec, rows, tree, recs, id_counts(recs))
    out += words.worklist_record_findings(words.WORKLIST, recs.index(rec) + 2, rec, book)[0]
    out += ["names %s, which is not on origin/main" % i for i in refs.LIST_ID.findall(json.dumps(rec, ensure_ascii=False))
            if i not in known]
    return list(dict.fromkeys(out))


def unread_paths(rec, rows, tree):
    """The files the record points at that the tree lacks: the cloud session cannot read them."""
    kind, _, val = str(rec["source"]).partition(":")
    paths = ["forge/" + rec["doc"]] if "doc" in rec else []
    paths += [val] if any(s["id"] == kind and s["check"] == "path" for s in rows["sources"]) else []
    return [p for p in paths if not os.path.exists(os.path.join(tree, p))]


def put(records, rec):
    """rec in the place of its old copy, else appended."""
    for i, r in enumerate(records):
        if r["id"] == rec["id"]:
            records[i] = rec
            return
    records.append(rec)


def take_one(rid, here, there, was, rows, tree, want, name, session, ts):
    """(local record, landing record) of one id, from the three lists of records; raises Refuse, changes none of them."""
    rec = find({"records": here}, rid)
    old, far = ([r for r in side if r["id"] == rid] for side in (was, there))
    now = merged_one(old, far, rec)
    why = take_problem(now, want, name, session)
    if why:
        raise Refuse(why)
    if cloud_mark(now) == want:
        mine = copy.deepcopy(now)
    else:
        mine = copy.deepcopy(rec)
        set_state(mine, argparse.Namespace(state="in_work", note=want), session, ts, tree)
    landing = merged_one(old, far, mine)
    recs = list(there)
    put(recs, landing)
    refuse_all(tree_problems(landing, recs, rows, tree))
    for path in unread_paths(landing, rows, tree):
        print("note: %s: %s is not on origin/main, the cloud session cannot read it" % (rid, path))
    return mine, landing


def facts_against(fields, session):
    """None, or why the facts (cardfacts.judge) do not leave a record to a cloud session, whatever the store says: it is done, or
    a launch of another session is at it now."""
    if fields.get("state") == "done":
        return "done, %s" % fields["fact"][1]
    if fields.get("state") == "in_work" and not fields["idle"] and fields["by"] != session:
        return "in work, %s by %s" % (fields["fact"][1], fields["by"])
    return None


def take_all(root, tree, branch, ids, want, name, session):
    """The ids that could be taken, written under the one lock to the local list and to the list of the tree."""
    def run():
        local = writable(root)[1]
        rows, far = writable(tree)
        was, why = git_list(root, branch_base(DEFAULT_REF, root=root))
        main, why2 = git_list(tree, DEFAULT_REF)
        if why or why2:
            raise Refuse(why or why2)
        ts, got = now_ts(), []
        live = [r for r in local["records"] if r["id"] in ids and r["state"] not in words.CLOSED]
        judged = cardfacts.judge_all(root, live, local["records"])
        for rid in dict.fromkeys(ids):
            try:
                busy = facts_against(judged.get(rid, ({}, []))[0], session)
                if busy:
                    raise Refuse(busy)
                mine, landing = take_one(rid, local["records"], far["records"], (was or {}).get("records", []), rows, tree,
                                         want, name, session, ts)
            except Refuse as e:
                print("left out: %s: %s" % (rid, "; ".join(e.problems)))  # one line for each
                continue
            put(local["records"], mine)
            put(far["records"], landing)
            got.append(rid)
        if got:
            save(tree, far)  # first: whichever file is held, nothing is written here
            save(root, local)
        landed = (main or {}).get("records", [])
        more = [r["id"] for r in far["records"] if r["id"] not in got and r not in landed and cloud_mark(r) == CLOUD + name]
        if more:  # one freed here since cannot be merged with the branch's copy, so --back is no road for it
            print("note: the branch also holds %s, taken under this name before: add them to the brief, or, if one is not for this "
                  "session, git push origin --delete %s and run this command again" % (" ".join(more), branch))
        return got
    return locked(root, run)


def must(root, *args):
    """git's stripped output, or a refusal; the long limit is for a push, whose hooks run the checks."""
    out, why = git(root, *args, timeout=1800)
    if why:
        lines = why.splitlines()
        red = next((i for i, line in enumerate(lines) if line.startswith("FAIL ")), 0)  # ci.py says a job's findings above it
        raise Refuse("git %s: %s" % (args[0], "\n".join(
            lines[max(0, red - 8):red] + trim.trim_lines(lines[red:], last=12, keep=("^red:", "^FAIL")))))
    return out.decode("utf-8", "replace").strip()


def take_road(root, tree, branch, ids, want, name, session):
    """(taken ids, True while the branch waits to land); the tree is the temporary worktree this call makes."""
    # --prune, over these two alone: a branch deleted on origin is not built on again
    must(root, "fetch", "--prune", "origin", *("+refs/heads/%s:refs/remotes/origin/%s" % (b, b) for b in ("main", "cloud-take/*")))
    ref = "refs/remotes/origin/" + branch
    must(root, "worktree", "add", "--detach", tree, DEFAULT_REF if git(root, "rev-parse", "--verify", "-q", ref)[1] else ref)
    why = git(tree, "merge", "--no-edit", DEFAULT_REF, timeout=1800)[1] or ""
    clash = next((line for line in why.splitlines() if line.startswith("conflict: ")), "")  # the merge driver's line
    if clash:  # the driver's own door speaks of a tree that is gone by then
        raise Refuse("%s does not merge with origin/main (%s); door: close its pull request, git push origin --delete %s, run "
                     "this command again" % (branch, clash, branch))
    if why:  # no fault of the branch: it stays
        raise Refuse("git merge: %s" % why)
    got = take_all(root, tree, branch, ids, want, name, session)
    if not got:
        return got, False
    try:
        must(tree, "add", "--", LIST)  # a list origin never held is untracked there
        if must(tree, "status", "--porcelain", "--", LIST):
            must(tree, "commit", "-m", "%s: %s" % (TITLES[BACK if want.startswith(BACK) else CLOUD], " ".join(got)), "--", LIST)
        waits = bool(must(tree, "diff", "--name-only", DEFAULT_REF, "HEAD"))
        if waits:
            must(tree, "push", "origin", "HEAD:refs/heads/" + branch)
    except Refuse as e:
        raise Refuse("%s\nwritten in the list here, nothing pushed by this call: %s. Mend the cause, run this command again" % (e, " ".join(got)))
    return got, waits


def take_lines(name, got, branch, waits, back):
    """What `take` prints at its end."""
    # no --fill: gh reads the commits of a LOCAL branch of that name, and there is none
    opens = 'open it once: gh pr create --head %s --base main --title "%s" --body "%s"' % (
        branch, TITLES[BACK if back else CLOUD], " ".join(got))
    if back:
        return ["back: waits in %s" % branch, opens] if waits else ["back: on origin/main"]
    head = ["name: %s" % name, "records: %s" % " ".join(got)]
    if waits:
        return head + [opens, "start: not yet -- %s waits to land; run this command again after it has, or at once if the "
                       "pull request conflicts or shows no CI run" % branch]
    return head + ["start: ready -- now: commit %s here, then git merge origin/main (in this order: after a stopped merge, "
                   "git merge --abort drops every uncommitted record)" % LIST]


def cmd_take(root, a):
    name = text_check((a.name or "").strip(), "name", 100)
    session = need_session(a)
    want = (BACK if a.back else CLOUD) + name
    branch = "cloud-take/" + hashlib.sha1(name.encode("utf-8")).hexdigest()[:12]  # any name, always a legal ref
    with tempfile.TemporaryDirectory(prefix="forge-take-", ignore_cleanup_errors=True) as tmp:
        tree = os.path.join(tmp, "wt")
        try:
            got, waits = take_road(root, tree, branch, a.ids, want, name, session)
        finally:
            why = git(root, "worktree", "remove", "--force", tree, timeout=1800)[1]  # our own; a whole checkout is slow to remove
            if why and os.path.exists(tree):
                print("a file in the temporary worktree %s is in use: delete that folder by hand, then git worktree prune" % tree)
    print("\n".join(take_lines(name, got, branch, waits, a.back) if got else ["nothing taken"]))
    if got:
        print_hints(root, got)  # the note carries the name, a free text
    return 0 if got else 2


def owner_road(root, a, ts):
    """The source an owner-set writes: `pane <ts>` for --by pane, the W-id for --word."""
    if bool(a.word) == bool(a.by):
        raise Refuse("owner-set needs exactly one road: --word W-<n> (the Lead after her words) or --by pane (the pane's control)")
    if a.by:
        if a.by != "pane":
            raise Refuse("--by takes `pane` only")
        return "pane " + ts
    if not WID_RE.fullmatch(a.word):
        raise Refuse("%s is not a word id: her field moves only under her own recorded words (W-<n>)" % a.word)
    why = resolve_refusal(root, a.word)
    if why:
        raise Refuse(why)
    return a.word


def owner_state_problems(rec, a, session, ts, root):
    """Problems of owner-set's --state and its fields; the new state's own rules run on a copy, as set_checks does."""
    given = {f: "--" + f.replace("_", "-") for f in ("probe_action", "redecide", "reason") if getattr(a, f) is not None}
    want, was = a.state, rec["state"]
    if want is None:
        return ["%s is read only with --state" % flag for flag in given.values()]
    if want not in OWNER_STATE_FIELDS:
        return ["--state takes %s here: in_work and done are a session's" % "|".join(OWNER_STATE_FIELDS)]
    if was in OWNER_LOCKED:
        return [OWNER_LOCKED[was].format_map(rec)]
    if want not in OWNER_MOVES[was]:
        return ["%s is %s: owner-set moves it to %s" % (rec["id"], was, "|".join(OWNER_MOVES[was]))]
    bad = ["%s does not go with --state %s" % (flag, want) for f, flag in given.items() if f not in OWNER_STATE_FIELDS[want]]
    if a.probe_action is not None and a.redecide is not None:  # held_fields would take the date and drop her words
        bad.append("pass --probe-action or --redecide, not both")
    new = dict(rec)
    attempt(bad, state_fields, new, a, session, ts, root)
    if not bad and want == was and all(new.get(k) == rec.get(k) for k in ("probe", "redecide")):
        bad.append("nothing to set: %s is already %s with this condition" % (rec["id"], was))
    return bad


def owner_checks(root, rows, data, rec, a, ts):
    """Every form problem of one owner-set call at once (L-458WAS): the source it writes."""
    bad = []
    if not any(getattr(a, f, None) is not None for f in OWNER_FIELDS + ("before", "after", "state")):
        bad.append("owner-set needs one of --state, --priority, --release, --milestones, --before, --after")
    src = attempt(bad, owner_road, root, a, ts)
    session = attempt(bad, session_of, a)
    bad += owner_field_problems(a, rec, data)
    bad += set_gap(rows, rec, a, owner=True)
    bad += owner_state_problems(rec, a, session, ts, root)
    if a.before or a.after:
        attempt(bad, place_target, a, data, rec)
    refuse_all(bad)
    return src


def cmd_owner_set(root, a):
    def run():
        rows, data = writable(root, given_session(a), a.id)
        rec, ts = find(data, a.id), now_ts()
        a.probe_who = "owner" if a.state else None  # her road: she is the one asked; alone it would read as a condition
        src = owner_checks(root, rows, data, rec, a, ts)
        session = session_of(a)
        a.note = src
        set_state(rec, a, session, ts, root)
        for f in OWNER_FIELDS:
            raw = getattr(a, f, None)  # number has no flag yet (N2)
            if raw is None:
                continue
            change_field(rec, f, field_value(f, raw, rec, data), ts, src, True, root, session)
        if a.before or a.after:
            place(data, rows, rec, a, ts, src, True, root)
        keep_state(data, rec)
        save(root, data)
        print("owner-set %s (%s)" % (a.id, src))
        if a.word:
            show_word(root, a.word)
        return rec["id"]
    return locked_hinted(root, run)


def show_word(root, wid):
    """The first line of the cited words, so that a wrong id is seen at once; a record with no words shows nothing."""
    records = words.read_registry(root)[0]  # owner_road has resolved wid, so the registry reads
    for line in str(words.by_id(records)[wid].get("words") or "").strip().splitlines()[:1]:
        shown = "".join(c if c.isprintable() else " " if c.isspace() else "" for c in line)
        print("  %s says: %s" % (wid, shown[:120]))


def store_or_none(root):
    """(rows, data, line): data None and line set when the list is absent or unreadable (the readers' named outputs)."""
    try:
        rows = load_rows(root)
    except Refuse as e:
        return None, None, "unknown -- %s" % e
    data, _, err = read_now(root)
    if err:
        return rows, None, "unreadable -- %s" % err
    return rows, data, ("no records yet" if data is None else None)


def visible_records(recs, day, who, release, answered=()):  # recs: the queue-kind records (build_view filters `queue: false` kinds out)
    visible = [r for r in recs if r["state"] in ("open", "in_work") or is_due(r, day)]
    if release:
        visible = [r for r in recs if r.get("release") == "yes" and r["state"] not in words.CLOSED]
    if who:
        visible = [r for r in visible if r.get("for", "lead") == who]
    if who == "owner" and not release:  # the start line's door: every answered card, held or another's
        visible += [r for r in recs if r["id"] in answered and r["state"] not in words.CLOSED and r not in visible]
    return visible


def queue_fields(r, order, rank):
    """The queue's named fields of a card (N6): the one rank and earliest milestone every reader shows; the pane reads named fields only."""
    held = r.get("milestones")
    return {"milestones": held if isinstance(held, list) else [], "milestone": earliest(r, order), "number": r.get("number"), "rank": rank,
            "title_ru": r.get("title_ru"), "feature": r.get("feature"), "stage": r.get("stage"), "key": r.get("key")}


def card_of(r, kinds, day, tag, rank, order, counts=None):
    src = r.get("owner_source", {})
    card = {"id": r["id"], "kind": r["kind"], "kind_label": kinds.get(r["kind"], {}).get("label", r["kind"]),
            "color": kinds.get(r["kind"], {}).get("color", "#999999"), "state": r["state"], "priority": r.get("priority"),
            "release": r.get("release", "no"), "owner_source": src, "repeats": len(r.get("repeats", [])), "text": r["text"],
            "due": r.get("redecide") if is_due(r, day) else None, "release_passed": passed_tag(r, tag),
            "by": r.get("by"), "topic": r["topic"], "for": r.get("for", "lead")}
    card.update({f + "_by": "owner" if f in src else "agent" for f in OWNER_FIELDS})  # same values as the old priority_by / release_by
    card.update(queue_fields(r, order, rank))
    if "discovered_from" in r and not discovery_problem(r, counts):
        card["discovered_from"] = r["discovered_from"]
    return card


def group_key(c):
    return c["for"] if c["for"] in ("architect", "owner") else "topic:" + c["topic"]


def group_cards(rows, cards, root=None):
    """With no root the two role groups keep their keys as labels: the reader of the counts needs no data file."""
    order = ["architect", "owner"] + ["topic:" + t for t in ids_of(rows, "topics")]
    labels = {}
    if root and any(group_key(c) in ("architect", "owner") for c in cards):
        russian = says_russian(root)
        labels = {"architect": "Архитектору" if russian else "For the architect", "owner": "Владельцу" if russian else "For the owner"}
    labels.update({"topic:" + t["id"]: t["label"] for t in rows["topics"]})
    groups = [{"key": k, "label": labels.get(k, k), "records": [c for c in cards if group_key(c) == k]} for k in order]
    groups += [{"key": k, "label": k, "records": [c for c in cards if group_key(c) == k]} for k in sorted({group_key(c) for c in cards} - set(order))]
    return groups


def view_counts(recs, cards, kinds, day, tag, due_n):
    counts = {"open": sum(1 for c in cards if c["state"] == "open"), "in_work": sum(1 for c in cards if c["state"] == "in_work"),
              "total": len(cards), "held": sum(1 for r in recs if r["state"] == "held" and not is_due(r, day)), "redecide": due_n,
              "for_architect": sum(1 for c in cards if c["for"] == "architect"), "for_owner": sum(1 for c in cards if c["for"] == "owner"),
              "release_open": sum(1 for r in recs if r.get("release") == "yes" and r["state"] not in words.CLOSED),
              "release_passed": sum(1 for r in recs if passed_tag(r, tag)),
              "per_kind": {k: sum(1 for c in cards if c["kind"] == k) for k in kinds},
              "per_priority": {p: sum(1 for c in cards if c["priority"] == p) for p in PRIO}}
    counts["per_priority"]["unset"] = sum(1 for c in cards if c["priority"] not in PRIO)
    return counts


def build_view(root, rows, data, who=None, release=False, answered=(), labelled=False):
    day, (tag, terr) = today(), newest_tag(root)
    kinds = {k["id"]: k for k in rows["kinds"]}
    recs = [r for r in data["records"] if is_queued(r, rows)]
    visible = visible_records(recs, day, who, release, answered)
    due_n = sum(1 for r in visible if is_due(r, day))
    order = milestone_order(data["records"])
    flat = sorted(visible, key=lambda r: queue_key(r, order))
    if release:
        flat = sorted(flat, key=lambda r: 0 if passed_tag(r, tag) else 1)
    ranks = queue_rank(data["records"], rows)  # one global rank over the whole queue, not a rank among the visible
    counts = id_counts(data["records"])  # an origin may be closed or hidden by a filter
    cards = [card_of(r, kinds, day, tag, ranks.get(r["id"]), order, counts) for r in flat]
    groups = group_cards(rows, cards, root if labelled else None)
    return {"schema": "worklist-view/1", "counts": view_counts(recs, cards, kinds, day, tag, due_n), "top": cards[:3],
            "groups": [g for g in groups if g["records"]], "newest_tag": tag, "release_error": terr, "empty": None if cards else "0 open"}


def answers_tail(root, rows, data):
    """What the `line` adds while unclosed cards hold board answers: the count, the first ids, the door; the long form, then the short one."""
    held, error = board_answers.answered_cards(root)
    if error:
        return "; board answers unknown: %s" % error[:50], "; board answers unknown"
    ids = [r["id"] for r in data["records"] if r["id"] in held and r["state"] not in words.CLOSED and is_queued(r, rows)]
    if not ids:
        return ("",)
    said, door = "; board answers on %d card%s" % (len(ids), "" if len(ids) == 1 else "s"), ": worklist.py view --for owner"
    return said + " (%s%s)" % (", ".join(ids[:3]), ", ..." if len(ids) > 3 else "") + door, said + door


HALF_ID_RE = re.compile(r"\W*\b[A-Za-z]{1,2}-\d*[A-Z]*$")  # what a cut can leave of an id: L-6 of L-669CWD names another card


def line_of(view, tails=("",)):
    """At most 200 characters. The pieces give way whole, never half an id: the top card's text, its key but the id, the ids of the
    tail, the top card; then the end of the counts and the release notice."""
    c, pr = view["counts"], view["counts"]["per_priority"]
    head = "work list: %d open (P1 %d, P2 %d, P3 %d), %d to re-decide, architect: %d, owner: %d" % (
        c["total"], pr["P1"], pr["P2"], pr["P3"], c["redecide"], c["for_architect"], c["for_owner"])
    if view["release_error"]:
        head += ", release: unknown -- %s" % view["release_error"].splitlines()[0][:60]
    elif c["release_passed"]:
        head += ", release %s: %d marked not done -- ask the owner" % (view["newest_tag"], c["release_passed"])
    t = view["top"][0] if view["top"] else None
    lead = "; top: %s %s #%s %s " % (t["id"], t["milestone"] or "no milestone", t["rank"], t["priority"] or "-") if t else ""
    brief = "; top: %s " % t["id"] if t else ""
    forms = ((tails[0], lead), (tails[0], brief), (tails[-1], brief))
    tail, lead = next((f for f in forms if len(head + f[1].rstrip() + f[0]) <= 200), (tails[-1], ""))
    limit = 200 - len(tail)
    if not lead:
        return clipped(head, limit) + tail
    room = min(60, limit - len(head) - len(lead))  # the key can take 60 characters (I6): the text gives way, the line keeps 200
    text = t["text"] if len(t["text"]) <= room else HALF_ID_RE.sub("", t["text"][:max(0, room - 3)]) + "..."
    return ((head + lead + text) if room > 3 else (head + lead).rstrip()) + tail


def clipped(text, limit):
    return text if len(text) <= limit else text[:limit - 3] + "..."


def cmd_view(root, a):
    rows, data, note = store_or_none(root)
    if data is None:
        print(json.dumps({"schema": "worklist-view/1", "empty": note}) if a.json and note.startswith("no") else note)
        return 0 if note.startswith("no") else 2
    answered = board_answers.answered_cards(root)[0] or ()
    view = build_view(root, rows, data, a.for_, a.release, answered, labelled=True)
    board_answers.attach_to_view(view, root)
    if a.json:
        print(json.dumps(view, ensure_ascii=False))
        return 0
    board_answers.print_view(view)
    return 0


def cmd_line(root, a):
    rows, data, note = store_or_none(root)
    print("work list: " + note if data is None else line_of(build_view(root, rows, data), answers_tail(root, rows, data)))
    return 0 if data is not None or note.startswith("no") else 2


def cmd_unclosed(root, a):
    """L-438PKP F3: print the milestones closed_milestones selects (the start text's `cards to close or note` line cut to its
    count points here)."""
    data, _, err = read_now(root)
    if err or data is None:
        print("unclosed: " + (err or "no work list"))
        return 2
    for milestone in closed_milestones(data["records"]):
        print("%s (all %d cards closed)" % milestone)
    return 0


def list_header(key, milestones_by_key):
    title = milestones_by_key.get(key, {}).get("title_ru")
    return "== no milestone" if key is None else "== %s%s" % (key, " " + title if title else "")


def list_item(r, rank, key, counts=None):
    line = "%s %s %s %s %s %s %s: %s" % (rank, r["id"], r["state"], r["kind"], r["topic"], key or "-", r.get("priority", "-"), r["text"])
    if "discovered_from" in r and not discovery_problem(r, counts):
        return line + " [discovered from %s]" % r["discovered_from"]
    return line


def cmd_list(root, a):
    rows, data, note = store_or_none(root)
    if data is None:
        print(note)
        return 0 if note.startswith("no") else 2
    order = milestone_order(data["records"])
    ranks = queue_rank(data["records"], rows)
    milestones_by_key = {r["key"]: r for r in data["records"] if r["kind"] == "milestone" and isinstance(r.get("key"), str)}
    counts = id_counts(data["records"])
    shown = None  # the header last printed: the queue order already holds a group together
    for r in sorted((r for r in data["records"] if is_queued(r, rows)), key=lambda r: queue_key(r, order)):
        hay = json.dumps(r, ensure_ascii=False).lower()
        if (a.all or a.state or a.grep or r["state"] not in words.CLOSED) and all(
                (not v or r.get(k, "lead") == v) for k, v in (("topic", a.topic), ("kind", a.kind), ("state", a.state), ("for", a.for_))) \
                and (not a.grep or a.grep.lower() in hay):
            key = earliest(r, order)
            if shown is None or shown[0] != key:
                print(list_header(key, milestones_by_key))
                shown = (key,)
            print(list_item(r, ranks.get(r["id"], "-"), key, counts))
    return 0


def cmd_show(root, a):
    data, _, err = read_now(root)
    if err:
        raise Refuse("unreadable -- %s" % err)
    print(json.dumps(find(data or {"records": []}, a.id), ensure_ascii=False, indent=1))
    return 0


def ids(root):
    """(list of ids or None, why): the importable reader B13 uses; an absent list is `no work list`."""
    data, err = read_store(root)
    if err:
        return None, err
    return (None, "no work list") if data is None else ([r["id"] for r in data["records"]], None)


def cmd_ids(root, a):
    got, why = ids(root)
    print("\n".join(got) if got is not None else why)
    return 0 if got is not None else (1 if why == "no work list" else 2)


def field_legal(f, v):
    """The one legal-value test of an owner field as stored (the writers' checks are field_value's)."""
    if f == "milestones":  # stored [] and stored duplicates are red: the writers never make them
        return isinstance(v, list) and bool(v) and len(set(map(str, v))) == len(v) and all(isinstance(k, str) and KEY_RE.fullmatch(k) for k in v)
    if f == "number":
        return isinstance(v, int) and not isinstance(v, bool) and 1 <= v <= NUMBER_MAX
    return v in (PRIO if f == "priority" else ("yes", "no"))


def field_problems(rec, root):
    out = []
    for f in OWNER_FIELDS:
        own, agent = rec.get("owner_source", {}).get(f), rec.get("agent_source", {}).get(f)
        if f in rec and not field_legal(f, rec[f]):
            out.append("%s value %r unknown" % (f, rec[f]))
        if f in rec and not (own or agent):
            out.append("%s: field without a source" % f)
        if own and agent:
            out.append("%s: both owner_source and agent_source" % f)
        if own and not (PANE_RE.fullmatch(own) or (WID_RE.fullmatch(own) and (words.resolve_id(root, own) or (0,))[0] == "word")):
            out.append("%s: owner_source %r is neither a live-kind word W-<n> nor `pane <ts>`" % (f, own))
        if (own or agent) and not any(h.get("field") == f for h in rec.get("history", [])):
            out.append("%s: no history entry" % f)
    return out


def doc_problem(doc):
    if not isinstance(doc, str) or not doc or len(doc) > 200 or any(ord(c) < 32 or c == chr(92) for c in doc):
        return "doc is not a path of 1-200 characters"
    if doc.startswith(("/", "forge/")) or ".." in doc.split("/"):
        return "doc %r is not relative to forge/" % doc
    return None


def listed(rec, f, member, limit=None):
    """Problems of a stored list field: a non-empty list, `member` judging each entry (a text or None), at most `limit` long."""
    v = rec[f]
    if not isinstance(v, list) or not v or (limit and len(v) > limit):
        return ["%s is a non-empty list%s" % (f, " of at most %d" % limit if limit else "")]
    return [m for m in (member(x) for x in v) if m]


def list_field_problems(rec):
    out = []
    if "refs" in rec:
        ref = lambda x: None if isinstance(x, dict) and sorted(x) == ["id", "source", "title"] and all(isinstance(v, str) for v in x.values()) else "refs member is not {id, source, title} of str"  # noqa: E731
        out += listed(rec, "refs", ref, 60)
    if "owner_ids" in rec:
        out += listed(rec, "owner_ids", lambda x: None if isinstance(x, str) and (WID_RE.fullmatch(x) or DID_RE.fullmatch(x)) else "owner_ids member %r is no W-/D- id" % (x,))
        out += ["owner_ids repeats an id"] if isinstance(rec["owner_ids"], list) and len(set(map(str, rec["owner_ids"]))) != len(rec["owner_ids"]) else []
    return out


def xref_problems(rec, recs):
    """The checks that need every record: live milestone keys, `key` unique and never a record id, `related` a record."""
    live = known_milestones({"records": recs})
    out = ["milestone %r is not a live milestone key" % k for k in (rec["milestones"] if field_legal("milestones", rec.get("milestones")) else []) if k not in live]
    if isinstance(rec.get("key"), str):
        out += ["key %r is not unique" % rec["key"]] if sum(r.get("key") == rec["key"] for r in recs) > 1 else []
        out += ["key %r is a record id" % rec["key"]] if any(r["id"] == rec["key"] for r in recs) else []
    return out


def scalar_field_problems(rec, rows):
    out = [p for f, limit in (("title_ru", TEXT_MAX), ("note_ru", NOTE_MAX)) if f in rec for p in text_problems(rec[f], f, limit)]
    if "feature" in rec and rec["feature"] not in feature_ids(rows):
        out.append("feature %r is not in the epics of %s" % (rec["feature"], ROWS))
    if "stage" in rec and rec["stage"] not in STAGES:
        out.append("stage %r is none of %s" % (rec["stage"], "|".join(STAGES)))
    if "key" in rec and not (isinstance(rec["key"], str) and KEY_RE.fullmatch(rec["key"])):
        out.append(KEY_TEXT % (rec["key"],))
    return out + ([doc_problem(rec["doc"])] if "doc" in rec and doc_problem(rec["doc"]) else [])


def new_field_problems(rec, rows, recs, counts=None):
    """Section 2 of the one-tracker draft: the shapes of the new fields; `recs` (all records) adds the cross-record checks."""
    out = scalar_field_problems(rec, rows)
    if counts is None and recs is not None and "discovered_from" in rec:
        counts = id_counts(recs)
    problem = discovery_problem(rec, counts)
    if problem:
        out.append(problem)
    if "question" in rec:
        out += question_problems(rec["question"], {r["id"] for r in recs} if recs is not None else None)
    if "carried" in rec and not (isinstance(rec["carried"], str) and CARRIED_RE.fullmatch(rec["carried"]) and rec["state"] in ("done", "held")):
        out.append("carried %r: forge/board/plan.json@<sha> on a done or held record only" % (rec["carried"],))
    if "milestones" in rec and rec["kind"] == "milestone":
        out.append("a milestone record carries no milestones")
    return out + list_field_problems(rec) + (xref_problems(rec, recs) if recs is not None else [])


def record_problems(rec, rows, root, recs=None, counts=None):
    out = ["%s holds the mark of two merge bases that disagree: set the field to its value" % f for f, v in rec.items() if v == MARK]
    if not ID_RE.fullmatch(str(rec["id"])):
        out.append("id %r is not L-<n>" % rec["id"])
    if rec["kind"] not in ids_of(rows, "kinds"):
        out.append("kind %r not in kinds" % rec["kind"])
    if rec["topic"] not in ids_of(rows, "topics"):
        out.append("topic %r not in topics" % rec["topic"])
    bad = source_problem(root, rows, rec["source"], False)
    out += [bad] if bad else []
    s = rec["state"]
    need = {"held": rec.get("redecide") or rec.get("carried") or (isinstance(rec.get("probe"), dict) and rec["probe"].get("action") and rec["probe"].get("who")),
            "done": rec.get("answer") if rec["kind"] == "question" else (rec.get("commit") or rec.get("carried")), "dropped": rec.get("reason"),
            "in_work": rec.get("by")}
    if s not in STATES:
        out.append("state %r unknown" % s)
    elif s in need and not need[s]:
        out.append("state %s lacks its required field" % s)
    if rec.get("redecide") is not None and parse_date(rec["redecide"]) is None:
        out.append("redecide %r is not a date" % rec["redecide"])
    if "goal" in rec and rec["kind"] != "idea":
        out.append("goal on a record that is not kind idea")
    if rec.get("for", "lead") not in FOR:
        out.append("for %r unknown" % rec.get("for"))
    return out + field_problems(rec, root) + new_field_problems(rec, rows, recs, counts)


def base_problems(head, base):
    out, now = [], {r["id"]: r for r in head["records"]}
    for b in base["records"]:
        r = now.get(b["id"])
        if r is None:
            out.append("%s: id present at the base is gone" % b["id"])
            continue
        if not contained(b.get("history", []), r.get("history", [])):  # unordered, with counts (a landing reorders)
            out.append("%s: history lost an entry of the base's" % b["id"])
        for f, was in b.get("owner_source", {}).items():
            mine = r.get("owner_source", {}).get(f)
            if mine is None or (mine == was and r.get(f) != b.get(f)):
                out.append("%s: the owner's value changed without her (%s %s -> %s)" % (b["id"], f, b.get(f), r.get(f)))
    return out


LOOK_FIELDS = ("text", "title_ru", "note_ru", "question", "probe", "redecide", "state")
LEFT_DOOR = ('door: python -B forge/tools/worklist.py set <card> --note "<what you checked>" (or its new state), '
             "commit the store, run again; the tag that ends the W- id is its writer's session: not yours -> that session "
             "settles it; yours -> look at the card, whatever its own tag")


def flat(value):
    """The value as one JSON string, its escaped line breaks spaced out: an id that opens a line would else read as `nL-7`."""
    return re.sub(r"\\[nrt]", " ", json.dumps(value, ensure_ascii=False))


def whole_id(rid, text):
    """Whole on both sides, an underscore and a slash guard too: L-70 is not in L-701, t-L-70, L-70_x or a/L-70/b."""
    return re.search(r"(?<![\w/-])%s(?![\w/-])" % re.escape(rid), text) is not None


def named_by(records, word):
    """Ids of the records not closed that an owner-words record names."""
    text = flat(word)
    return [r["id"] for r in records if r["state"] not in words.CLOSED and whole_id(r["id"], text)]


def looked_at(was, card):
    """A field that says what the card is differs, or a `set --note` entry is new; priority, milestones and the like are no look."""
    if any(was.get(f) != card.get(f) for f in LOOK_FIELDS):
        return True
    added = counts(card.get("history", [])) - counts(was.get("history", []))
    return any(e.get("note") and "field" not in e for e in map(json.loads, added))


def named_and_left(head, base, new_words, computed=None):
    """(red, info) lines: the open cards that a new owner-words record names, left as they were (G2). Whether a card was looked
    at is read off the stored head; whether it is open, off `computed` ({id: record}): a card in work is info, its holder or a
    live launch having it, and one the facts finished is not open."""
    old = {r["id"]: r for r in base}
    said = [(w.get("id"), named_by(head, w)) for w in new_words]
    red, info = [], []
    for card in head:
        rid = card["id"]
        now = (computed or {}).get(rid, card)
        if rid not in old or now["state"] in words.CLOSED or looked_at(old[rid], card):
            continue
        found = ["%s: named by %s of this change" % (rid, w) for w, ids in said if rid in ids]
        if now["state"] == "in_work":
            info += ["%s, held by %s" % (line, now.get("by")) for line in found]
        else:
            red += found
    return red, info


def left_behind(root, ref, head, base):
    """(red, info, why): named_and_left over the two stores and the owner-words added since ref, the head's from the working tree."""
    was, why = words_at(root, ref)
    if why:
        return [], [], why[1]
    new, info = [], []
    if words.REG not in was:
        info = ["named_and_left: no owner-words at the base, G2 not judged"]
    if words.REG in was or os.path.exists(os.path.join(root, words.REG)):
        now, why = words.read_registry(root)
        if why:
            return [], [], why
        if words.REG in was:
            seen = {str(r.get("id")) for records in was.values() for r in records}  # a moved record is no new word
            new = [r for r in now if str(r.get("id")) not in seen]
    computed = {r["id"]: r for r in read_now(root)[0]["records"]} if new else {}
    red, held = named_and_left(head["records"], base["records"], new, computed)
    if red:
        red[-1] += "\n" + LEFT_DOOR
    return red, info + held, None


def git_list(root, ref, rel=LIST, parse=sealed_store):
    """(data, error) of a store at a git ref; data None with no error = the file is absent there. One blob reader for any store."""
    if git(root, "rev-parse", "--verify", ref + "^{commit}")[1]:
        return None, "cannot read ref %s" % ref
    # absence is an empty ls-tree, never a git message read in English (t-2103 findings 2, 17: a localized git or a
    # timeout is an unknown, not "no list")
    names, err = git(root, "ls-tree", "--name-only", ref, "--", rel)
    if err:
        return None, err
    if not names.strip():
        return None, None
    out, err = git(root, "show", "%s:%s" % (ref, rel))
    return (None, err) if err else parse(out, "%s@%s" % (rel, ref), False)


def words_at(root, ref):
    """({path: records} of the registries at a git ref, a path absent there left out; None), or (None, (path, error text))."""
    found = {}
    for path in words.REGS:
        records, why = git_list(root, ref, path, words.parse_bytes)
        if why:
            return None, (path, why)
        if records is not None:
            found[path] = records
    return found, None


def unborn(root):
    """True when git reads the repository and it holds no commit yet (the card's `no list at HEAD`); False on any error."""
    out, err = git(root, "rev-list", "-n", "1", "--all")
    return err is None and not out.strip()


def base_check(root, ref, data):
    """(red, info, why) of the --base judgement; why is the cannot-judge reason, else None."""
    base, why = git_list(root, ref)
    lost, why2 = merge_losses(root, ref) if not why else ([], None)
    if why or why2:
        return [], [], why or why2
    found = base_problems(data, base) if base else []
    if found:  # one door after them all, whatever their count; inside the last finding, so it prints without "red: "
        found[-1] += "\n" + BASE_DOOR
    left, info, why = left_behind(root, ref, data, base) if base else ([], [], None)
    if why:
        return [], [], why
    born = ["born: no list at the base, sources judged for form only"] if base is None else []
    return found + lost + left, born + info, None


def duplicate_numbers(recs, rows):
    """Info lines, never red: two open records of one group with one number (concurrent adds, E10) sort by idnum."""
    order, seen = milestone_order(recs), {}
    for r in recs:
        if r["state"] not in words.CLOSED and field_legal("number", r.get("number")):
            seen.setdefault((group_of(r, order, rows), r["number"]), []).append(r["id"])
    return ["duplicate number in %s: %s" % (group_text(g), ", ".join(ids)) for (g, _), ids in seen.items() if len(ids) > 1]


def cmd_check(root, a):
    try:
        rows = load_rows(root)
    except Refuse as e:
        print(e)
        return 2
    data, err = read_store(root)
    if err:
        print("cannot judge: " + err)
        return 2
    if data is None:
        print("not created yet")
        return 0
    red, info, seen = [], [], {}
    counts = id_counts(data["records"])
    for i, r in enumerate(data["records"]):
        if r["id"] in seen:
            red.append("duplicate id %s at lines %d and %d" % (r["id"], seen[r["id"]], i + 2))
        seen[r["id"]] = i + 2
        red += ["%s: %s" % (r["id"], p) for p in record_problems(r, rows, root, data["records"], counts)]
        gap = priority_gap(r, rows, r.get("priority"), "worklist.py set %s %s" % (r["id"], PRIORITY_FLAG))
        red += ["%s: %s" % (r["id"], gap)] if gap else []
        why = git(root, "cat-file", "-e", r["commit"] + "^{commit}")[1] if r["state"] == "done" and SHA_RE.fullmatch(str(r.get("commit"))) else None
        if why:  # cannot judge, named; the git words stay beside it, so an unreadable git is not read as a missing commit
            info.append("%s: commit not found locally (%s)" % (r["id"], why.splitlines()[0][:120]))
    if not sealed(data):
        red.append(SEAL_ERR)
    no_title = sum(1 for r in data["records"] if r["state"] not in words.CLOSED and "title_ru" not in r)
    info += ["open records without title_ru: %d" % no_title] if no_title else []
    info += duplicate_numbers(data["records"], rows)
    if a.base:
        red2, info2, why = base_check(root, a.base, data)
        if why:
            print("cannot judge: " + why)
            return 2
        red += red2
        info += info2
    else:
        info.append("no base: owner-value and history rules not judged")
    print("\n".join(["red: " + p for p in red] + info) or "green")
    return 1 if red else 0


def cmd_reseal(root, a):
    def run():
        rows = load_rows(root)
        data, err = read_store(root)
        if err or data is None:
            raise Refuse(err or "no list to reseal")
        counts = id_counts(data["records"])
        probs = [p for r in data["records"] for p in ["%s: %s" % (r["id"], x) for x in record_problems(r, rows, root, data["records"], counts)]]
        if probs:
            raise Refuse("\n".join(probs))
        # the card reseals on "git unreadable" too; its own edge invariant ("no value of hers changes ... without her
        # recorded word or her press in the pane") contradicts that, so unreadable git refuses (the safer, t-2103
        # finding 6); a repository with no commit is the card's "no list at HEAD"
        head, why = (None, None) if unborn(root) else git_list(root, "HEAD")
        if why:
            raise Refuse("cannot judge: " + why)
        if head:
            was = {r["id"]: r for r in head["records"]}
            for r in data["records"]:
                b = was.get(r["id"])
                keys = OWNER_FIELDS + ("owner_source", "agent_source")
                if (b and any(r.get(k) != b.get(k) for k in keys)) or (b is None and r.get("owner_source")):
                    raise Refuse("priority, release, milestones or number changed by hand: use set or owner-set (put the fields back by hand, reseal, repeat the call)")
        else:
            print("no committed list: owner fields not judged")
        data["reseals"].append({"date": now_ts(), "reason": text_check(a.reason, "reason")})
        save(root, data)
        print("resealed")
        return 0
    return locked(root, run)


# N2 (landing): the stores' merge. One pure three-way function per sealed store, git's merge driver.
MISSING = object()
# With two merge bases git first merges them by this driver; a refusal there made git take one base, and a released hold came
# back with exit 0 (L-677NVY). The inner merge writes MARK instead, so the final merge refuses unless both sides agree.
MARK = chr(1) + "bases disagree"  # git's virtual base only: every text a flag writes refuses a control character
DISAGREE = ("the two sides' merge bases disagree; bring this field to the same value on both sides (a hold: free the record "
            "on both), commit each, merge again")
GROUPS = {  # fields that change together: one scalar tuple three-way (`state_fields` sets and drops its group together)
    "state": ("state",) + STATE_FIELDS,
    "priority": ("priority", "owner_source.priority", "agent_source.priority"),
    "release": ("release", "marked_after_tag", "owner_source.release", "agent_source.release"),
    "milestones": ("milestones", "owner_source.milestones", "agent_source.milestones"),
    "number": ("number", "owner_source.number", "agent_source.number")}
# data, a row per field: scalar | append | a group name | source (the two source dicts: their group keys follow the groups)
MERGE_RULES = dict({f: "scalar" for f in ("id", "kind", "topic", "text", "source", "created", "goal", "for", "title_ru", "note_ru", "feature",
                                          "stage", "key", "doc", "refs", "owner_ids", "question", "discovered_from")},
                   repeats="append", history="append", owner_source="source", agent_source="source",
                   **{f: g for g, fs in GROUPS.items() for f in fs if "." not in f})


def marked(v):
    return (v[0] if isinstance(v, tuple) else v) == MARK  # a group is a tuple; its first member carries the mark


def both_changed(rid, name, b):
    return "%s %s: %s" % (rid, name, DISAGREE if marked(b) else "changed on both sides")


def pick(b, o, t, inner=False):
    """(value, ok): the three-way of one value; both sides changed differently -> not ok."""
    if inner and (marked(o) or marked(t)):  # before the equality tests: a mark on both sides must not give the third value
        return None, False
    if o == t or t == b:
        return o, True
    return (t, True) if o == b else (None, False)


def counts(entries):
    return collections.Counter(json.dumps(e, sort_keys=True, ensure_ascii=False) for e in entries)


def contained(base, side):
    """Every entry of base, whole, is on side at least as often as in base (a landing reorders, so no prefix)."""
    return not counts(base) - counts(side)


def merge_appended(rid, f, b, o, t):
    """(entries, problems) of an append-only list: ours, then theirs' entries ours lacks by count, in theirs' order."""
    probs = ["%s %s: an entry of the base is gone on %s" % (rid, f, n) for n, side in (("ours", o), ("theirs", t)) if not contained(b, side)]
    if probs or t == b:
        return o, probs
    if o == b:
        return t, []
    spare, out = counts(o), list(o)
    for e in t:
        k = json.dumps(e, sort_keys=True, ensure_ascii=False)
        if spare[k] > 0:
            spare[k] -= 1
        else:
            out.append(e)
    return out, []


def group_get(rec, path):
    src, _, key = path.rpartition(".")
    return rec.get(src, {}).get(key, MISSING) if src else rec.get(key, MISSING)


def merge_group(rid, name, b, o, t, out, inner=False):
    """One group three-way as a tuple; both sides changed to one owner field -> the side holding the owner_source key, else ours."""
    fs = GROUPS[name]
    w = fs.index("owner_source." + name) if name != "state" else 0  # the owner's member by name, not by position (finding 1)
    vb, vo, vt = (tuple(group_get(r, f) for f in fs) for r in (b, o, t))
    v, ok = pick(vb, vo, vt, inner)
    if not ok and name != "state" and vo[0] == vt[0]:
        v, ok = (vt if vo[w] is MISSING and vt[w] is not MISSING else vo), True
    if not ok and inner:
        v, ok = (MARK,) + (MISSING,) * (len(fs) - 1), True
    if not ok:
        return [both_changed(rid, name, vb)]
    for f, val in zip(fs, v):
        if val is not MISSING:
            src, _, key = f.rpartition(".")
            (out.setdefault(src, {}) if src else out)[key] = val
    return []


def merge_sources(rid, b, o, t, out):
    """The source dicts' keys no group owns are unruled: kept only when equal on all three."""
    rest = lambda r, s: {k: v for k, v in r.get(s, {}).items() if k not in OWNER_FIELDS}  # noqa: E731
    probs = []
    for s in ("owner_source", "agent_source"):
        if not rest(b, s) == rest(o, s) == rest(t, s):
            probs.append("%s %s: no merge rule" % (rid, s))
        out.setdefault(s, {}).update(rest(o, s))
    return probs


def merge_record(rid, b, o, t, inner=False):
    """(record, problems) of one id present on the base and both sides."""
    out, probs = {}, []
    for k in dict.fromkeys([*o, *t, *b]):
        rule = MERGE_RULES.get(k)
        if rule == "append":
            out[k], p = merge_appended(rid, k, b.get(k, []), o.get(k, []), t.get(k, []))
            probs += p
            if not out[k]:
                del out[k]
        elif rule in ("scalar", None):
            vs = [r.get(k, MISSING) for r in (b, o, t)]
            v, ok = pick(*vs, inner) if rule else (vs[1], vs[0] == vs[1] == vs[2])
            if not ok and rule and inner:
                v, ok = MARK, True
            if not ok:
                probs.append(both_changed(rid, k, vs[0]) if rule else "%s %s: no merge rule" % (rid, k))
            elif v is not MISSING:
                out[k] = v
    for g in GROUPS:
        probs += merge_group(rid, g, b, o, t, out, inner)
    probs += merge_sources(rid, b, o, t, out)
    for s in ("owner_source", "agent_source"):
        if s in out and not out[s]:
            del out[s]
    order = list(dict.fromkeys([*o, *t, *b]))
    return {k: out[k] for k in order if k in out}, probs


def merge_records(base, ours, theirs, inner=False):
    """(records, problems) by id: ours first, then theirs' new ones in theirs' order; a base id gone on a side is refused (I1)."""
    bm, om, tm = ({r["id"]: r for r in side} for side in (base, ours, theirs))
    probs = ["%s: present at the base, gone on %s" % (i, n) for i in bm for n, m in (("ours", om), ("theirs", tm)) if i not in m]
    out = []
    for r in ours:
        i, t = r["id"], tm.get(r["id"])
        if i in bm and t is not None:
            rec, p = merge_record(i, bm[i], r, t, inner)
            out.append(rec)
            probs += p
        else:
            if t is not None and t != r:  # new on both with two bodies: a clash, unreachable under tagged ids (a residual)
                probs.append("%s: clash, two different records" % i)
            out.append(r)
    return out + [r for r in theirs if r["id"] not in om], probs


def merge3(base, ours, theirs, inner=False):
    """(data, problems), pure, on parsed stores; base None = absent. The seal is the render's, never a side's."""
    base = base or {"records": [], "reseals": []}
    recs, probs = merge_records(base["records"], ours["records"], theirs["records"], inner)
    seals, p = merge_appended("store", "reseals", base["reseals"], ours["reseals"], theirs["reseals"])
    probs += p
    if probs:  # a post-check on a record already refused would only echo it
        return None, probs
    data = {"schema": SCHEMA, "records": recs, "reseals": seals, "seal": seal_of(recs)}
    if inner:  # the post-checks judge a store; run on git's virtual base they brought an owner's withdrawn value back
        return data, []
    ids = [r["id"] for r in recs]
    probs += ["duplicate id %s" % i for i in sorted(set(ids)) if ids.count(i) > 1]
    probs += ["%s: record missing field %s" % (r["id"], k) for r in recs for k in REQUIRED if k not in r]
    counts = id_counts(recs)
    for r in recs:
        problem = discovery_problem(r, counts)
        if problem:
            probs.append("%s: %s" % (r["id"], problem))
    probs += ["%s: %s has both sources" % (r["id"], f) for r in recs for f in OWNER_FIELDS
              if f in r.get("owner_source", {}) and f in r.get("agent_source", {})]
    probs += base_problems({"records": recs}, base)
    return data, probs


def render_data(data):
    return render(data["records"], data["reseals"])


Store = collections.namedtuple("Store", "parse merge3 render ids inner other")  # other: the second file records move to, or None


def word_store():
    return (words.parse_bytes, words.merge3, words.render, lambda recs: [r["id"] for r in recs],
            lambda b, o, t, **moves: words.merge3(b, o, t, inner=True, **moves))


STORES = {LIST: Store(sealed_store, merge3, render_data, lambda d: [r["id"] for r in d["records"]],
                      lambda b, o, t: merge3(b, o, t, inner=True), None),
          **{path: Store(*word_store(), other) for path, other in words.OTHER.items()}}


def side_other(rev, path, raw):
    """The records of the other registry on the side rev, or None when rev cannot be proven to be that side: its copy of path must be
    the bytes git gave the driver (merge-tree runs with a HEAD that may be no side)."""
    held, why = git(".", "cat-file", "blob", "%s:%s" % (rev, path))
    if why or held != raw:
        return None
    records, why = git_list(".", rev, STORES[path].other, words.parse_bytes)
    return None if why else records or []


def sides_of(path, ours, theirs):
    """(the other registry on our side, on theirs): ours is HEAD, theirs the commit of the one GITHEAD_<sha> variable of git merge
    (rebase, cherry-pick, revert set none). Windows gives the name in capitals."""
    named = [k[len("GITHEAD_"):].lower() for k in os.environ if k.upper().startswith("GITHEAD_")]
    return side_other("HEAD", path, ours), side_other(named[0], path, theirs) if len(named) == 1 else None


def merge_bytes(path, o, a, b, inner=False, others=(None, None)):
    """(bytes, problems) of one store path from git's three files' bytes; %O empty = no base (add/add, M5)."""
    st = STORES[path]
    base, err = (None, None) if o == b"" else st.parse(o, path, False)  # the base is judged by shape, never by seal
    if err:
        return None, ["base: " + err]
    sides = [st.parse(raw, path, True) for raw in (a, b)]
    probs = ["%s: %s" % (n, e) for n, (_, e) in zip(("ours", "theirs"), sides) if e]
    if probs:
        return None, probs
    moves = {"others": others, "rel": path} if st.other else {}
    merged, probs = (st.inner if inner else st.merge3)(base, sides[0][0], sides[1][0], **moves)
    return (None if probs else st.render(merged).encode("utf-8")), probs


def stop(code, lines):
    print("\n".join(lines + [words.DOOR % words.ABORT_ANY]))
    return code


def driver(args):
    """git's merge driver: merge [--inner] <O> <A> <B> <P>; --inner is the merge of two merge bases. Clean -> A written (tmp + replace), 0; a problem -> 1; a fault -> 2. Writes nothing else."""
    try:
        inner = args[:1] == ["--inner"]
        o, a, b, path = args[inner:]
        path = path.replace("\\", "/")
        if path not in STORES:
            return stop(2, ["driver fault: %s has no store row" % path])
        raws = [open(f, "rb").read() for f in (o, a, b)]
        asks = STORES[path].other and not inner  # the merge of two bases keeps what is gone: no side to read
        out, probs = merge_bytes(path, *raws, inner, sides_of(path, *raws[1:]) if asks else (None, None))
        if probs:
            return stop(1, ["conflict: %s: %s" % (path, p) for p in probs])
        words.replace_file(a, out)
        print("merged %s: %d records" % (path, len(STORES[path].ids(STORES[path].parse(out, path, False)[0]))))
        return 0
    except Exception as e:  # own fault: exit 2, A untouched as git gave it
        return stop(2, ["driver fault: %s" % e])


def store_loss(root, path, c, p):
    """(red lines, why): the ids of parent p gone at merge commit c in one store; ids only."""
    parse = STORES[path].parse
    was, why = git_list(root, p, path, parse)
    if why or was is None:
        return [], why
    now, why = git_list(root, c, path, parse)
    if why:
        return [], why
    if now is None:
        return ["%s@%s: store gone" % (path, c[:8])], None
    keep = set(STORES[path].ids(now))
    gone = [i for i in STORES[path].ids(was) if i not in keep]
    other = STORES[path].other
    if gone and other:  # moved, not lost, when the same bytes stand in the other registry of the same commit
        there, why = git_list(root, c, other, words.parse_bytes)
        if why:
            return [], why
        had, moved = words.by_id(was), words.by_id(there or [])
        gone = [i for i in gone if not words.same(moved.get(str(i)), had[str(i)])]
    return ["%s@%s: %s of parent %s is gone" % (path, c[:8], i, p[:8]) for i in gone], None


def merge_losses(root, base):
    """(red, why): per merge commit of base..HEAD, per parent, per store: an id of the parent missing at the commit (I1, I8)."""
    out, why = git(root, "rev-list", "--merges", base + "..HEAD")
    red, pairs = [], []
    for c in ([] if why else out.decode().split()):
        line, why = git(root, "rev-list", "--parents", "-n", "1", c)
        if why:
            break
        pairs += [(c, p) for p in line.decode().split()[1:]]
    for c, p in ([] if why else pairs):
        for path in STORES:
            lines, why = store_loss(root, path, c, p)
            if why:
                break
            red += lines
        if why:
            break
    return ([], why) if why else (red, None)


def option_help(cmd):
    """{option: help} of one subcommand (L-651BVV: a limit or a field add requires was learned only by a refusal)."""
    cut = "refused over it, never cut"
    out = {f: "at most %d characters, %s" % (TEXT_MAX, cut)
           for f in ("--text", "--title-ru", "--probe-action", "--reason", "--note", "--resolve")}
    out["--note-ru"] = "at most %d characters, %s" % (NOTE_MAX, cut)
    out["--question"] = "- (JSON on stdin): text and resolved at most %d characters, context at most %d, %s" % (TEXT_MAX, NOTE_MAX, cut)
    out["--name"] = "required; the name of the cloud session or card, at most 100 characters"
    out["--back"] = "take the records back from the cloud session of --name"
    out["--state"] = "one of: " + ", ".join(OWNER_STATE_FIELDS if cmd == "owner-set" else STATES)
    if cmd == "add":
        out.update({f: "required; " + out[f] for f in ("--text", "--title-ru")})
        out["--kind"] = out["--topic"] = "required"
        out["--source"] = "required; %s, the kinds stand in the line sources: below" % SOURCE_FORM
        out["--new"] = "write the record although records of the topic were shown (without it: exit 4, nothing written)"
        out["--feature"] = out["--priority"] = "required for a queue kind: every kind whose row in %s lacks queue: false (a question too)" % ROWS
    return out


def build_parser():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    p.add_argument("--session")
    sub = p.add_subparsers(dest="cmd", required=True)

    def cmd(name, *flags, ident=False, pos=None):
        s, told = sub.add_parser(name), option_help(name)
        if ident:
            s.add_argument("id")
        for f in flags:
            if f in ("--new", "--all", "--json", "--take-over", "--back"):
                s.add_argument(f, action="store_true", help=told.get(f))
            else:
                s.add_argument(f, dest=f.lstrip("-").replace("-", "_") + ("_" if f == "--for" else ""), help=told.get(f))
        return s
    add = cmd("add", "--kind", "--topic", "--text", "--source", "--goal", "--for", "--priority", "--release", "--new", "--title-ru", "--note-ru",
              "--feature", "--milestones", "--stage", "--key", "--question", "--owner-ids", "--doc")
    add.add_argument("--discovered-from", action="append", metavar="L-ID",
                     help="one existing record where this finding arose; no blocking, priority or release implications")
    cmd("repeat", "--source", ident=True)
    cmd("set", "--state", "--probe-action", "--probe-who", "--redecide", "--commit", "--answer", "--reason", "--for", "--priority",
        "--release", "--note", "--take-over", "--title-ru", "--note-ru", "--feature", "--milestones", "--stage", "--question", "--resolve", "--owner-ids", "--doc",
        "--before", "--after", ident=True)
    cmd("owner-set", "--state", "--probe-action", "--redecide", "--reason", "--priority", "--release", "--milestones", "--before",
        "--after", "--word", "--by", ident=True)
    cmd("list", "--topic", "--kind", "--state", "--for", "--all", "--grep")
    v = cmd("view", "--for", "--json")
    v.add_argument("--release", action="store_true")
    cmd("line")
    cmd("show", ident=True)
    cmd("unclosed")
    cmd("check", "--base")
    cmd("reseal", "--reason")
    cmd("ids")
    cmd("take", "--name", "--back").add_argument("ids", nargs="+", help="the records, each L-<n>")
    return p


COMMANDS = {"add": cmd_add, "repeat": cmd_repeat, "set": cmd_set, "owner-set": cmd_owner_set, "list": cmd_list, "view": cmd_view,
            "line": cmd_line, "show": cmd_show, "unclosed": cmd_unclosed, "check": cmd_check, "reseal": cmd_reseal, "ids": cmd_ids,
            "take": cmd_take}


def read_forms(a):
    """L-625EVD: a wrong form with one meaning is read as meant, one printed line each, before every check; the store gets the
    normal form. The one reader; a form not named here is refused as before."""
    def there(p):
        return os.path.exists(os.path.join(a.root, p))

    source, doc, goal = (getattr(a, k, None) or "" for k in ("source", "doc", "goal"))
    got = {}
    if WID_RE.fullmatch(source):
        got["source"] = "owner:" + source
    if doc.startswith("forge/") and there(doc):
        got["doc"] = doc[len("forge/"):]
    if goal and not goal.startswith("forge/") and not there(goal) and there("forge/" + goal):
        got["goal"] = "forge/" + goal
    for k, v in got.items():
        setattr(a, k, v)
        print("read as: %s" % v)


def main(argv=None):
    argv = sys.argv[1:] if argv is None else argv
    if argv[:1] == ["merge"]:  # git's merge driver: no argparse, no gate (SC7); it writes git's temp file, never the store
        return driver(argv[1:])
    p = build_parser()
    seen = argparse.Namespace()
    try:
        a, extra = p.parse_known_args(argv, seen)
    except SystemExit as e:  # the help has printed and leaves: only now is the rows file of --root read
        if e.code == 0 and getattr(seen, "cmd", None) in ("add", "set"):
            print(help_lists(seen.root, seen.cmd))
        raise
    if extra:  # argparse's own refusal; three sessions typed `view L-<n>` for one record's text, so those two name `show`
        said = "unrecognized arguments: " + " ".join(extra)
        if a.cmd in ("list", "view") and not extra[0].startswith("-"):
            said += "\none record with its text: python -B forge/tools/worklist.py show " + extra[0]
        p.error(said)
    read_forms(a)
    try:
        return COMMANDS[a.cmd](a.root, a)
    except Refuse as e:
        print(("refused: " if e.code == 2 else "") + str(e))
        return e.code


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
