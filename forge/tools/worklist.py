# card: B11
"""The one work list: forge/worklist.yaml (schema worklist/1, JSON syntax like owner-words.yaml; no PyYAML), written only
here, whole-file, under an OS lock. Card B11 (amended by B12, B14, B15, B21). The kinds, topics and source kinds come from
forge/worklist-rows.yaml (the Lead edits it by hand).

worklist.py add --kind K --topic T --text X --source S [--goal P] [--for F] [--priority P] [--release R] [--new]
    shows the topic's open/in_work/held/dropped records first; with any shown and no --new: writes nothing, exit 4
worklist.py repeat L-n --source S
worklist.py set L-n [--state S] [--probe-action A --probe-who W | --redecide D] [--commit C] [--answer W-n] [--reason R]
    [--for F] [--priority P] [--release R] [--note N] [--take-over --reason R]
worklist.py owner-set L-n [--priority P1|P2|P3|none] [--release yes|no] (--word W-n | --by pane)
worklist.py list [--topic] [--kind] [--state] [--for] [--all] [--grep T] | view [--json] [--for W] [--release] | line
worklist.py check [--base REF] | reseal --reason R | ids
Common: --root D (default: this checkout), --session ID (else FORGE_SESSION). Exit: 0 done, 1 check red, 2 refused or cannot
judge, 4 candidates shown. Test hook: WORKLIST_TODAY=YYYY-MM-DD fixes the date of view, line, set (check reads no clock).
Residuals, known: a worker running the tool itself is not detectable; the seal is a plain sha256, so a deliberate hand edit
that recomputes it errs green (the commit diff is the trace); a path or script hiding `owner-set --by pane` passes the hook.
"""
import argparse
import collections
import datetime
import hashlib
import json
import os
import re
import subprocess
import sys
import tempfile

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import journal  # noqa: E402 -- one OS lock form (take_lock), session id form, the linked-worktree rule (L-50)
import words  # noqa: E402 -- the one resolver of W- ids

ROOT = os.path.dirname(os.path.dirname(HERE))
sys.path.insert(0, os.path.dirname(HERE))
from board import answers as board_answers

LIST, ROWS, SCHEMA = words.WORKLIST, "forge/worklist-rows.yaml", "worklist/1"
STATES = ("open", "in_work", "held", "done", "dropped")
FOR, PRIO, TEXT_MAX, MAX_AHEAD = ("lead", "architect", "owner"), ("P1", "P2", "P3"), 500, 366
# N1: the id regexes are journal.py's one grammar (plain and tagged ids both valid)
DID_RE = re.compile(journal.id_form("D"))
ID_RE, WID_RE, SHA_RE = re.compile(journal.id_form("L")), re.compile(journal.id_form("W")), re.compile(r"[0-9a-f]{7,40}")
PANE_RE = re.compile(r"pane \d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z")  # the form now_ts() writes
DATE_RE, WHO_RE = re.compile(r"\d{4}-\d{2}-\d{2}"), re.compile(r"lead|owner|ci:[\w.-]+|[a-z][a-z0-9-]*")
REQUIRED = ("id", "kind", "topic", "text", "source", "created", "state")
BY_DOOR = "the owner presses the control in the pane, or tells the Lead, who writes it with her W-id"
SESSION_DOOR = "pass --session <id> (B2 prints it at start)"


class Refuse(Exception):
    def __init__(self, msg, code=2):
        super().__init__(msg)
        self.code = code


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


def load_rows(root):
    try:
        with open(os.path.join(root, ROWS), "rb") as fh:
            rows = json.loads(fh.read().decode("utf-8"))
        for key, need in (("kinds", ("id", "label", "color")), ("topics", ("id", "label")), ("sources", ("id", "check"))):
            if not all(isinstance(r, dict) and all(isinstance(r.get(k), str) for k in need) for r in rows[key]):
                raise ValueError("%s rows need %s" % (key, ", ".join(need)))
        if any(s["check"] not in ("path", "registry", "stem") for s in rows["sources"]):
            raise ValueError("a source check is none of path, registry, stem")
        return rows
    except (OSError, ValueError, KeyError, TypeError, AttributeError) as e:
        raise Refuse("rows file %s: %s" % (ROWS, getattr(e, "strerror", None) or e))


def ids_of(rows, key):
    return [r["id"] for r in rows[key]]


def git(root, *args):
    try:
        r = subprocess.run(["git", "-C", root] + list(args), capture_output=True, timeout=30)
    except (OSError, subprocess.SubprocessError) as e:
        return None, str(e)
    return (r.stdout, None) if r.returncode == 0 else (None, r.stderr.decode("utf-8", "replace").strip() or "git failed")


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
    block = words.merge_block(root)  # D-46HOU: no store write while a merge, cherry-pick, revert or rebase is stopped (t-9744 E1)
    if block:
        raise Refuse(block)
    fd = journal.take_lock(lock_path(root))
    if fd is None:
        raise Refuse("list busy: another worklist.py write is running")
    try:
        return fn()
    finally:
        journal.release_lock(fd)


def writable(root):
    """(rows, data) for a write: an unreadable or hand-edited store is never built upon (invariant: no unreviewed edit)."""
    rows = load_rows(root)
    data, err = read_store(root, True)
    if err and err.endswith(SEAL_ERR):  # the store is whole but hand-edited: its own text names reseal
        raise Refuse(SEAL_ERR + ": after the Lead reads the diff, `worklist.py reseal --reason`")
    if err:
        raise Refuse("%s; fix the named line by hand, then `worklist.py reseal --reason` (never overwritten)" % err)
    return rows, data or {"records": [], "reseals": []}


def save(root, data):
    path = os.path.join(root, LIST)
    with open(path + ".tmp", "wb") as fh:
        fh.write(render(data["records"], data["reseals"]).encode("utf-8"))
    os.replace(path + ".tmp", path)


def session_of(a):
    s = getattr(a, "session", None) or os.environ.get("FORGE_SESSION")
    if s is not None and not journal.SESSION_RE.fullmatch(s):
        raise Refuse("the session id must match [A-Za-z0-9_-]{1,128}")
    return s


def need_session(a):
    s = session_of(a)
    if not s:
        raise Refuse("no session id: " + SESSION_DOOR)
    return s


def text_check(text, what="text"):
    if not isinstance(text, str) or not text.strip():
        raise Refuse("%s is empty" % what)
    try:
        text.encode("utf-8")
    except UnicodeEncodeError:
        raise Refuse("%s is not UTF-8" % what)
    if len(text) > TEXT_MAX:
        raise Refuse("%s is %d characters, over %d: write the detail in the source and cite it, it is never cut" % (what, len(text), TEXT_MAX))
    if any(ord(c) < 32 or ord(c) == 127 for c in text):
        raise Refuse("%s holds a newline or a control character (%d characters)" % (what, len(text)))
    # L-54: a history note 'ratchets.py:358' made refs.py red and no push could carry the store; the one judge is refs, never copied.
    # Fail closed: a judge that cannot answer lets nothing through.
    try:
        import refs
        tokens = refs.line_ref_tokens(text)
    except Exception as e:
        raise Refuse("%s: cannot judge line references: %s" % (what, e))
    if tokens:
        raise Refuse("%s cites a line reference %s: write path::symbol or a key, never a line number" % (what, tokens[0][1]))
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
    return "cannot resolve %s: %s %s" % (rid, cause, door)


def source_problem(root, rows, src, at_add):
    kind, _, val = str(src).partition(":")
    row = next((s for s in rows["sources"] if s["id"] == kind), None)
    if row is None:
        return UNKNOWN_KIND_TEXT % (kind, ", ".join(ids_of(rows, "sources")))
    if not val.strip():
        return NO_VALUE_TEXT % (src, ", ".join(ids_of(rows, "sources")))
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


def idnum(r):
    return journal.idnum(r["id"]) if ID_RE.fullmatch(str(r["id"])) else 0


def is_due(r, day):
    return r["state"] == "held" and bool(r.get("redecide")) and r["redecide"] <= day


def ordered(recs, day):
    """Her priority first; inside one priority re-decide due, then repeats descending, then last activity (invariant:
    nothing a counter or a date does outranks her word)."""
    recs = sorted(recs, key=lambda r: (activity(r), idnum(r)), reverse=True)
    return sorted(recs, key=lambda r: (PRIO.index(r["priority"]) if r.get("priority") in PRIO else 3,
                                       0 if is_due(r, day) else 1, -len(r.get("repeats", []))))


def passed_tag(r, tag):
    return tag if r.get("release") == "yes" and r["state"] not in words.CLOSED and tag and r.get("marked_after_tag") != tag else None


def hist(rec, ts, frm, to, note="", **extra):
    rec.setdefault("history", []).append(dict({"date": ts, "from": frm, "to": to, "note": note}, **extra))


def change_field(rec, f, val, ts, src, owner, root):
    """One change of priority or release with exactly one source (owner: W-n / pane <ts>; agent: session stem)."""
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
    hist(rec, ts, old, val, "%s by %s" % (f, src), field=f)


def agent_fields(rec, a, ts, session, root):
    for f, raw in (("priority", a.priority), ("release", a.release)):
        if raw is None:
            continue
        legal = ("P1", "P2", "P3", "none") if f == "priority" else ("yes", "no")
        if raw not in legal:
            raise Refuse("--%s takes %s" % (f, "|".join(legal)))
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
        change_field(rec, f, None if raw == "none" else raw, ts, session, False, root)


def topic_candidates(data, topic):
    # the card: newest activity first (ordered() is her priority first and stays so for view and line)
    return sorted([r for r in data["records"] if r["topic"] == topic and r["state"] != "done"], key=lambda r: (activity(r), idnum(r)), reverse=True)


def check_kind_topic(rows, a):
    for what, val, key in (("kind", a.kind, "kinds"), ("topic", a.topic, "topics")):
        known = [r for r in rows[key] if r["id"] == val and not r.get("retired")]
        if not known:
            door = "; add a row to forge/worklist-rows.yaml in the same commit" if what == "topic" else ""
            raise Refuse("unknown %s %r; known: %s%s" % (what, val, ", ".join(r["id"] for r in rows[key] if not r.get("retired")), door))


def add_checks(root, rows, a):
    """The arguments of `add`, in the order they are refused; returns the checked text."""
    check_kind_topic(rows, a)
    text = text_check(a.text)
    bad = source_problem(root, rows, a.source, True)
    if bad:
        raise Refuse(bad)
    if a.goal and (a.kind != "idea" or not os.path.exists(os.path.join(root, a.goal))):
        raise Refuse("--goal is for kind idea with an existing path")
    if a.for_ and a.for_ not in FOR:
        raise Refuse("--for takes %s" % "|".join(FOR))
    return text


def show_candidates(cands, topic):
    for r in cands[:20]:
        print("%s %s %s%s: %s" % (r["id"], r["state"], r["kind"], " (reason: %s)" % r["reason"] if r["state"] == "dropped" else "", r["text"][:120]))
    if len(cands) > 20:
        print("and %d more: worklist.py list --topic %s" % (len(cands) - 20, topic))
    raise Refuse("candidates shown: rerun with --new, or worklist.py repeat L-<n> --source ...", 4)


def new_record(data, a, text, session):
    rec = {"id": journal.next_id("L", [r["id"] for r in data["records"]], session), "kind": a.kind, "topic": a.topic, "text": text, "source": a.source, "created": now_ts(), "state": "open"}
    if a.goal:
        rec["goal"] = a.goal
    rec["for"] = a.for_ or ("owner" if a.kind == "question" else "lead")
    rec["repeats"], rec["history"] = [], []
    return rec


def cmd_add(root, a):
    def run():
        rows, data = writable(root)
        text = add_checks(root, rows, a)
        cands = topic_candidates(data, a.topic)
        if cands and not a.new:
            show_candidates(cands, a.topic)
        session = need_session(a)  # N1: the id carries the session's tag; no session, no id
        rec = new_record(data, a, text, session)
        if a.priority or a.release:
            agent_fields(rec, a, rec["created"], session, root)
        data["records"].append(rec)
        save(root, data)
        print(rec["id"])
        return 0
    return locked(root, run)


def cmd_repeat(root, a):
    def run():
        rows, data = writable(root)
        rec = find(data, a.id)
        bad = source_problem(root, rows, a.source, True)
        if bad:
            raise Refuse(bad)
        ts = now_ts()
        rec.setdefault("repeats", []).append({"date": ts, "source": a.source})
        if rec["state"] in words.CLOSED:
            kept = {k: rec.pop(k) for k in ("reason", "commit", "answer") if k in rec}
            hist(rec, ts, rec["state"], "open", "reopened by repeat; kept %s" % json.dumps(kept, ensure_ascii=False))
            rec["state"] = "open"
        save(root, data)
        print("%s repeated (%d)" % (rec["id"], len(rec["repeats"])))
        return 0
    return locked(root, run)


def held_date(rec, a):
    day, d = parse_date(today()), parse_date(a.redecide)
    if d is None or d <= day:
        raise Refuse("--redecide must be a date after today (a held record looks forward)")
    if (d - day).days > MAX_AHEAD:
        raise Refuse("--redecide is over %d days ahead: a probe, or drop with a reason" % MAX_AHEAD)
    rec["redecide"] = a.redecide


def held_fields(rec, a, session, ts, root):
    if a.redecide:
        held_date(rec, a)
    elif a.probe_action and a.probe_who and WHO_RE.fullmatch(a.probe_who):
        rec["probe"] = {"action": text_check(a.probe_action, "probe action"), "who": a.probe_who}
    else:
        raise Refuse("held needs --probe-action and --probe-who (lead|owner|<role>|ci:<job>) or --redecide")


def done_fields(rec, a, session, ts, root):
    if rec["kind"] == "question":
        got = words.resolve_id(root, a.answer) if a.answer and (WID_RE.fullmatch(a.answer) or DID_RE.fullmatch(a.answer)) else None
        # D-<n> is the Architect's answer (L-54: D-5..D-10 could not close their questions); only a decision record counts
        if got is None or (a.answer.startswith("D-") and got[0] != "decision"):
            raise Refuse("done on a question needs --answer W-<n> or D-<n> that resolves")
        rec["answer"] = a.answer
        return
    if not a.commit or not SHA_RE.fullmatch(a.commit):
        raise Refuse("done needs --commit <7-40 hex>")
    rec["commit"] = a.commit


def dropped_fields(rec, a, session, ts, root):
    rec["reason"] = text_check(a.reason or "", "reason")


def in_work_fields(rec, a, session, ts, root):
    rec["by"], rec["since"] = session, ts


STATE_RULES = {"held": held_fields, "done": done_fields, "dropped": dropped_fields, "in_work": in_work_fields}  # open: no field


def state_fields(rec, a, session, ts, root):
    """The new state's required field; the old state's fields are dropped (history keeps them)."""
    if a.state not in STATES:
        raise Refuse("--state takes %s" % "|".join(STATES))
    for k in ("probe", "redecide", "commit", "answer", "reason", "by", "since"):
        rec.pop(k, None)  # the old state's fields stay in history, never beside the new state
    if a.state in STATE_RULES:
        STATE_RULES[a.state](rec, a, session, ts, root)


def hold_refused(rec, a):
    """A record another session holds in_work is refused to every write that is no take-over."""
    if rec["state"] == "in_work" and rec.get("by") != session_of(a) and not a.take_over:
        last = (rec.get("history") or [{}])[-1].get("note", "")
        raise Refuse("%s is held in_work by %s since %s%s; door: set %s --take-over --reason \"<why>\"" % (
            a.id, rec.get("by"), rec.get("since"), " (" + last + ")" if last.startswith("take-over") else "", a.id))


def take_over(rec, a, session, ts):
    """The record alone keeps a take-over (D-1): the history entry names both sessions and the reason."""
    if rec["state"] != "in_work" or rec.get("by") == session:
        raise Refuse("--take-over is for a record another session holds in_work")
    took = (rec["by"], text_check(a.reason or "", "reason"))
    hist(rec, ts, rec["state"], rec["state"], "take-over: %s (%s -> %s)" % (took[1], took[0], session))
    rec["by"], rec["since"] = session, ts
    return took


def set_state(rec, a, session, ts, root):
    old = rec["state"]
    if a.state and not (a.state == "in_work" and old == "in_work"):
        state_fields(rec, a, session, ts, root)
        hist(rec, ts, old, a.state, text_check(a.note) if a.note else "")
        rec["state"] = a.state
    elif a.state and a.note:  # t-9591: the holder's note on an already in_work record was printed `set` and dropped
        hist(rec, ts, old, old, text_check(a.note))


def cmd_set(root, a):
    def run():
        _, data = writable(root)
        rec, ts = find(data, a.id), now_ts()
        hold_refused(rec, a)
        session = session_of(a)
        if a.take_over or a.state == "in_work" or a.priority or a.release:
            session = need_session(a)
        took = take_over(rec, a, session, ts) if a.take_over else None
        set_state(rec, a, session, ts, root)
        if a.for_:
            if a.for_ not in FOR:
                raise Refuse("--for takes %s" % "|".join(FOR))
            rec["for"] = a.for_
        agent_fields(rec, a, ts, session, root)
        if not (took or a.state or a.for_ or a.priority or a.release or a.note):
            raise Refuse("nothing to set")
        if a.note and not a.state:
            hist(rec, ts, rec["state"], rec["state"], text_check(a.note))
        save(root, data)
        print("set %s" % a.id)
        return 0
    return locked(root, run)


def cmd_owner_set(root, a):
    def run():
        _, data = writable(root)
        rec, ts = find(data, a.id), now_ts()
        if not (a.priority or a.release):
            raise Refuse("owner-set needs --priority or --release")
        if bool(a.word) == bool(a.by):
            raise Refuse("owner-set needs exactly one road: --word W-<n> (the Lead after her words) or --by pane (the pane's control)")
        if a.by:
            if a.by != "pane":
                raise Refuse("--by takes `pane` only")
            src = "pane " + ts
        else:
            if not WID_RE.fullmatch(a.word):
                raise Refuse("%s is not a word id: her field moves only under her own recorded words (W-<n>)" % a.word)
            why = resolve_refusal(root, a.word)
            if why:
                raise Refuse(why)
            src = a.word
        for f, raw, legal in (("priority", a.priority, ("P1", "P2", "P3", "none")), ("release", a.release, ("yes", "no"))):
            if raw is None:
                continue
            if raw not in legal:
                raise Refuse("--%s takes %s" % (f, "|".join(legal)))
            change_field(rec, f, None if raw == "none" else raw, ts, src, True, root)
        save(root, data)
        print("owner-set %s (%s)" % (a.id, src))
        return 0
    return locked(root, run)


def store_or_none(root):
    """(rows, data, line): data None and line set when the list is absent or unreadable (the readers' named outputs)."""
    try:
        rows = load_rows(root)
    except Refuse as e:
        return None, None, "unknown -- %s" % e
    data, err = read_store(root)
    if err:
        return rows, None, "unreadable -- %s" % err
    return rows, data, ("no records yet" if data is None else None)


def visible_records(recs, day, who, release):
    visible = [r for r in recs if r["state"] in ("open", "in_work") or is_due(r, day)]
    if release:
        visible = [r for r in recs if r.get("release") == "yes" and r["state"] not in words.CLOSED]
    if who:
        visible = [r for r in visible if r.get("for", "lead") == who]
    return visible


def card_of(r, kinds, day, tag):
    src = r.get("owner_source", {})
    return {"id": r["id"], "kind": r["kind"], "kind_label": kinds.get(r["kind"], {}).get("label", r["kind"]),
            "color": kinds.get(r["kind"], {}).get("color", "#999999"), "state": r["state"], "priority": r.get("priority"),
            "release": r.get("release", "no"), "owner_source": src, "priority_by": "owner" if "priority" in src else "agent",
            "release_by": "owner" if "release" in src else "agent", "repeats": len(r.get("repeats", [])), "text": r["text"],
            "due": r.get("redecide") if is_due(r, day) else None, "release_passed": passed_tag(r, tag),
            "by": r.get("by"), "topic": r["topic"], "for": r.get("for", "lead")}


def group_key(c):
    return c["for"] if c["for"] in ("architect", "owner") else "topic:" + c["topic"]


def group_cards(rows, cards):
    order = ["architect", "owner"] + ["topic:" + t for t in ids_of(rows, "topics")]
    labels = {"architect": "Архитектору", "owner": "Владельцу"}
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


def build_view(root, rows, data, who=None, release=False):
    day, (tag, terr) = today(), newest_tag(root)
    kinds = {k["id"]: k for k in rows["kinds"]}
    recs = data["records"]
    visible = visible_records(recs, day, who, release)
    due_n = sum(1 for r in visible if is_due(r, day))
    flat = ordered(visible, day)
    if release:
        flat = sorted(flat, key=lambda r: 0 if passed_tag(r, tag) else 1)
    cards = [card_of(r, kinds, day, tag) for r in flat]
    groups = group_cards(rows, cards)
    return {"schema": "worklist-view/1", "counts": view_counts(recs, cards, kinds, day, tag, due_n), "top": cards[:3],
            "groups": [g for g in groups if g["records"]], "newest_tag": tag, "release_error": terr, "empty": None if cards else "0 open"}


def line_of(view):
    c, pr = view["counts"], view["counts"]["per_priority"]
    head = "work list: %d open (P1 %d, P2 %d, P3 %d), %d to re-decide, architect: %d, owner: %d" % (
        c["total"], pr["P1"], pr["P2"], pr["P3"], c["redecide"], c["for_architect"], c["for_owner"])
    if view["release_error"]:
        head += ", release: unknown -- %s" % view["release_error"].splitlines()[0][:60]
    elif c["release_passed"]:
        head += ", release %s: %d marked not done -- ask the owner" % (view["newest_tag"], c["release_passed"])
    if not view["top"]:
        return head
    t = view["top"][0]
    how = t["priority"] or ("re-decide" if t["due"] else "%dx repeats" % t["repeats"])
    room = 200 - len(head) - len("; top: %s %s " % (t["id"], how))
    text = t["text"] if len(t["text"]) <= min(60, room) else t["text"][:max(0, min(60, room) - 3)] + "..."
    return "%s; top: %s %s %s" % (head, t["id"], how, text)


def cmd_view(root, a):
    rows, data, note = store_or_none(root)
    if data is None:
        print(json.dumps({"schema": "worklist-view/1", "empty": note}) if a.json and note.startswith("no") else note)
        return 0 if note.startswith("no") else 2
    view = build_view(root, rows, data, a.for_, a.release)
    board_answers.attach_to_view(view, root)
    if a.json:
        print(json.dumps(view, ensure_ascii=False))
        return 0
    board_answers.print_view(view)
    return 0


def cmd_line(root, a):
    rows, data, note = store_or_none(root)
    print("work list: " + note if data is None else line_of(build_view(root, rows, data)))
    return 0 if data is not None or note.startswith("no") else 2


def cmd_list(root, a):
    rows, data, note = store_or_none(root)
    if data is None:
        print(note)
        return 0 if note.startswith("no") else 2
    for r in ordered(data["records"], today()):
        hay = json.dumps(r, ensure_ascii=False).lower()
        if (a.all or a.state or a.grep or r["state"] not in words.CLOSED) and all(
                (not v or r.get(k, "lead") == v) for k, v in (("topic", a.topic), ("kind", a.kind), ("state", a.state), ("for", a.for_))) \
                and (not a.grep or a.grep.lower() in hay):
            print("%s %s %s %s %s: %s" % (r["id"], r["state"], r["kind"], r["topic"], r.get("priority", "-"), r["text"]))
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


def field_problems(rec, root):
    out = []
    for f, legal in (("priority", PRIO), ("release", ("yes", "no"))):
        own, agent = rec.get("owner_source", {}).get(f), rec.get("agent_source", {}).get(f)
        if f in rec and rec[f] not in legal:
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


def record_problems(rec, rows, root):
    out = []
    if not ID_RE.fullmatch(str(rec["id"])):
        out.append("id %r is not L-<n>" % rec["id"])
    if rec["kind"] not in ids_of(rows, "kinds"):
        out.append("kind %r not in kinds" % rec["kind"])
    if rec["topic"] not in ids_of(rows, "topics"):
        out.append("topic %r not in topics" % rec["topic"])
    bad = source_problem(root, rows, rec["source"], False)
    out += [bad] if bad else []
    s = rec["state"]
    need = {"held": rec.get("redecide") or (isinstance(rec.get("probe"), dict) and rec["probe"].get("action") and rec["probe"].get("who")),
            "done": rec.get("answer") if rec["kind"] == "question" else rec.get("commit"), "dropped": rec.get("reason"),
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
    return out + field_problems(rec, root)


def base_problems(head, base):
    out, now = [], {r["id"]: r for r in head["records"]}
    for b in base["records"]:
        r = now.get(b["id"])
        if r is None:
            out.append("%s: id present at the base is gone" % b["id"])
            continue
        if not contained(b.get("history", []), r.get("history", [])):  # D-48HOU: unordered, with counts (a landing reorders)
            out.append("%s: history lost an entry of the base's" % b["id"])
        for f, was in b.get("owner_source", {}).items():
            mine = r.get("owner_source", {}).get(f)
            if mine is None or (mine == was and r.get(f) != b.get(f)):
                out.append("%s: the owner's value changed without her (%s %s -> %s)" % (b["id"], f, b.get(f), r.get(f)))
    return out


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
    red = (base_problems(data, base) if base else []) + lost
    return red, (["born: no list at the base, sources judged for form only"] if base is None else []), None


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
    for i, r in enumerate(data["records"]):
        if r["id"] in seen:
            red.append("duplicate id %s at lines %d and %d" % (r["id"], seen[r["id"]], i + 2))
        seen[r["id"]] = i + 2
        red += ["%s: %s" % (r["id"], p) for p in record_problems(r, rows, root)]
        why = git(root, "cat-file", "-e", r["commit"] + "^{commit}")[1] if r["state"] == "done" and SHA_RE.fullmatch(str(r.get("commit"))) else None
        if why:  # cannot judge, named; the git words stay beside it, so an unreadable git is not read as a missing commit
            info.append("%s: commit not found locally (%s)" % (r["id"], why.splitlines()[0][:120]))
    if not sealed(data):
        red.append(SEAL_ERR)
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
        probs = [p for r in data["records"] for p in ["%s: %s" % (r["id"], x) for x in record_problems(r, rows, root)]]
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
                keys = ("priority", "release", "owner_source", "agent_source")
                if (b and any(r.get(k) != b.get(k) for k in keys)) or (b is None and r.get("owner_source")):
                    raise Refuse("priority or release changed by hand: use set or owner-set (put the fields back by hand, reseal, repeat the call)")
        else:
            print("no committed list: priority and release not judged")
        data["reseals"].append({"date": now_ts(), "reason": text_check(a.reason, "reason")})
        save(root, data)
        print("resealed")
        return 0
    return locked(root, run)


# N2 (landing): the stores' merge. One pure three-way function per sealed store, git's merge driver (D-43, D-46HOU, D-48HOU).
MISSING = object()
GROUPS = {  # fields that change together: one scalar tuple three-way (`state_fields` sets and drops its group together)
    "state": ("state", "probe", "redecide", "commit", "answer", "reason", "by", "since"),
    "priority": ("priority", "owner_source.priority", "agent_source.priority"),
    "release": ("release", "marked_after_tag", "owner_source.release", "agent_source.release")}
# data, a row per field: scalar | append | a group name | source (the two source dicts: their group keys follow the groups)
MERGE_RULES = dict({f: "scalar" for f in ("id", "kind", "topic", "text", "source", "created", "goal", "for")},
                   repeats="append", history="append", owner_source="source", agent_source="source",
                   **{f: g for g, fs in GROUPS.items() for f in fs if "." not in f})


def pick(b, o, t):
    """(value, ok): the three-way of one value; both sides changed differently -> not ok."""
    if o == t or t == b:
        return o, True
    return (t, True) if o == b else (None, False)


def counts(entries):
    return collections.Counter(json.dumps(e, sort_keys=True, ensure_ascii=False) for e in entries)


def contained(base, side):
    """Every entry of base, whole, is on side at least as often as in base (D-48HOU: a landing reorders, so no prefix)."""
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


def merge_group(rid, name, b, o, t, out):
    """One group three-way as a tuple; both sides changed to one priority or release -> the side holding the owner_source key, else ours."""
    fs = GROUPS[name]
    w = fs.index("owner_source." + name) if name != "state" else 0  # the owner's member by name, not by position (finding 1)
    vb, vo, vt = (tuple(group_get(r, f) for f in fs) for r in (b, o, t))
    v, ok = pick(vb, vo, vt)
    if not ok and name != "state" and vo[0] == vt[0]:
        v, ok = (vt if vo[w] is MISSING and vt[w] is not MISSING else vo), True
    if not ok:
        return ["%s %s: changed on both sides" % (rid, name)]
    for f, val in zip(fs, v):
        if val is not MISSING:
            src, _, key = f.rpartition(".")
            (out.setdefault(src, {}) if src else out)[key] = val
    return []


def merge_sources(rid, b, o, t, out):
    """The source dicts' keys no group owns are unruled: kept only when equal on all three."""
    rest = lambda r, s: {k: v for k, v in r.get(s, {}).items() if k not in ("priority", "release")}  # noqa: E731
    probs = []
    for s in ("owner_source", "agent_source"):
        if not rest(b, s) == rest(o, s) == rest(t, s):
            probs.append("%s %s: no merge rule" % (rid, s))
        out.setdefault(s, {}).update(rest(o, s))
    return probs


def merge_record(rid, b, o, t):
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
            v, ok = pick(*vs) if rule else (vs[1], vs[0] == vs[1] == vs[2])
            if not ok:
                probs.append("%s %s: %s" % (rid, k, "changed on both sides" if rule else "no merge rule"))
            elif v is not MISSING:
                out[k] = v
    for g in GROUPS:
        probs += merge_group(rid, g, b, o, t, out)
    probs += merge_sources(rid, b, o, t, out)
    for s in ("owner_source", "agent_source"):
        if s in out and not out[s]:
            del out[s]
    order = list(dict.fromkeys([*o, *t, *b]))
    return {k: out[k] for k in order if k in out}, probs


def merge_records(base, ours, theirs):
    """(records, problems) by id: ours first, then theirs' new ones in theirs' order; a base id gone on a side is refused (I1)."""
    bm, om, tm = ({r["id"]: r for r in side} for side in (base, ours, theirs))
    probs = ["%s: present at the base, gone on %s" % (i, n) for i in bm for n, m in (("ours", om), ("theirs", tm)) if i not in m]
    out = []
    for r in ours:
        i, t = r["id"], tm.get(r["id"])
        if i in bm and t is not None:
            rec, p = merge_record(i, bm[i], r, t)
            out.append(rec)
            probs += p
        else:
            if t is not None and t != r:  # new on both with two bodies: a clash, unreachable under tagged ids (a residual)
                probs.append("%s: clash, two different records" % i)
            out.append(r)
    return out + [r for r in theirs if r["id"] not in om], probs


def merge3(base, ours, theirs):
    """(data, problems), pure, on parsed stores; base None = absent. The seal is the render's, never a side's."""
    base = base or {"records": [], "reseals": []}
    recs, probs = merge_records(base["records"], ours["records"], theirs["records"])
    seals, p = merge_appended("store", "reseals", base["reseals"], ours["reseals"], theirs["reseals"])
    probs += p
    if probs:  # a post-check on a record already refused would only echo it
        return None, probs
    ids = [r["id"] for r in recs]
    probs += ["duplicate id %s" % i for i in sorted(set(ids)) if ids.count(i) > 1]
    probs += ["%s: record missing field %s" % (r["id"], k) for r in recs for k in REQUIRED if k not in r]
    probs += ["%s: %s has both sources" % (r["id"], f) for r in recs for f in ("priority", "release")
              if f in r.get("owner_source", {}) and f in r.get("agent_source", {})]
    probs += base_problems({"records": recs}, base)
    return {"schema": SCHEMA, "records": recs, "reseals": seals, "seal": seal_of(recs)}, probs


def render_data(data):
    return render(data["records"], data["reseals"])


Store = collections.namedtuple("Store", "parse merge3 render ids")
STORES = {LIST: Store(sealed_store, merge3, render_data, lambda d: [r["id"] for r in d["records"]]),
          words.REG: Store(words.parse_bytes, words.merge3, words.render, lambda recs: [r["id"] for r in recs])}


def merge_bytes(path, o, a, b):
    """(bytes, problems) of one store path from git's three files' bytes; %O empty = no base (add/add, M5)."""
    st = STORES[path]
    base, err = (None, None) if o == b"" else st.parse(o, path, False)  # the base is judged by shape, never by seal
    if err:
        return None, ["base: " + err]
    sides = [st.parse(raw, path, True) for raw in (a, b)]
    probs = ["%s: %s" % (n, e) for n, (_, e) in zip(("ours", "theirs"), sides) if e]
    if probs:
        return None, probs
    merged, probs = st.merge3(base, sides[0][0], sides[1][0])
    return (None if probs else st.render(merged).encode("utf-8")), probs


def stop(code, lines):
    print("\n".join(lines + [words.DOOR % words.ABORT_ANY]))
    return code


def driver(args):
    """git's merge driver: merge <O> <A> <B> <P>. Clean -> A written (tmp + replace), 0; a problem -> 1; a fault -> 2. Writes nothing else."""
    try:
        o, a, b, path = args
        path = path.replace("\\", "/")
        if path not in STORES:
            return stop(2, ["driver fault: %s has no store row" % path])
        raws = [open(f, "rb").read() for f in (o, a, b)]
        out, probs = merge_bytes(path, *raws)
        if probs:
            return stop(1, ["conflict: %s: %s" % (path, p) for p in probs])
        with open(a + ".tmp", "wb") as fh:
            fh.write(out)
        os.replace(a + ".tmp", a)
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
    return ["%s@%s: %s of parent %s is gone" % (path, c[:8], i, p[:8]) for i in STORES[path].ids(was) if i not in keep], None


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


def build_parser():
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    p.add_argument("--session")
    sub = p.add_subparsers(dest="cmd", required=True)

    def cmd(name, *flags, ident=False, pos=None):
        s = sub.add_parser(name)
        if ident:
            s.add_argument("id")
        for f in flags:
            if f in ("--new", "--all", "--json", "--take-over"):
                s.add_argument(f, action="store_true")
            else:
                s.add_argument(f, dest=f.lstrip("-").replace("-", "_") + ("_" if f == "--for" else ""))
        return s
    cmd("add", "--kind", "--topic", "--text", "--source", "--goal", "--for", "--priority", "--release", "--new")
    cmd("repeat", "--source", ident=True)
    cmd("set", "--state", "--probe-action", "--probe-who", "--redecide", "--commit", "--answer", "--reason", "--for", "--priority",
        "--release", "--note", "--take-over", ident=True)
    cmd("owner-set", "--priority", "--release", "--word", "--by", ident=True)
    cmd("list", "--topic", "--kind", "--state", "--for", "--all", "--grep")
    v = cmd("view", "--for", "--json")
    v.add_argument("--release", action="store_true")
    cmd("line")
    cmd("check", "--base")
    cmd("reseal", "--reason")
    cmd("ids")
    return p


COMMANDS = {"add": cmd_add, "repeat": cmd_repeat, "set": cmd_set, "owner-set": cmd_owner_set, "list": cmd_list, "view": cmd_view,
            "line": cmd_line, "check": cmd_check, "reseal": cmd_reseal, "ids": cmd_ids}


def main(argv=None):
    argv = sys.argv[1:] if argv is None else argv
    if argv[:1] == ["merge"]:  # git's merge driver: no argparse, no gate (SC7); it writes git's temp file, never the store
        return driver(argv[1:])
    a = build_parser().parse_args(argv)
    try:
        return COMMANDS[a.cmd](a.root, a)
    except Refuse as e:
        print(("refused: " if e.code == 2 else "") + str(e))
        return e.code


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
