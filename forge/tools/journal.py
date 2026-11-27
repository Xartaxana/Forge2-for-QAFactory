# card: C1-4
"""The journal: one JSON line per event in logs/journal/<session>.jsonl (cards C1-4, B2, B7, B9).

journal.py [--root D] --event E --note T [--task ID] [--by WHO] [--session S]   append one line (--by required on accept)
journal.py [--root D] read [--session S] [--last N]                              print the lines, ts order
journal.py [--root D] open                                                        task ids dispatched, not closed

Exit: 0 done, 1 journal busy / an unparsable line (never skipped), 2 refused input (event, task, note, session).
The closed event list lives here and nowhere else; hooks of later cards import load() and open_tasks().
Two residuals, known: without --session and FORGE_SESSION a line may land in another live session's file (hooks pass
the session), and a note that starts with a hyphen is given as --note=<text> (argparse refuses `--note -x`).
"""
import argparse
import json
import os
import re
import sys
import time

try:  # one capability, two stdlib doors: the OS lock of take_lock
    import msvcrt
    fcntl = None
except ImportError:
    import fcntl
    msvcrt = None

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
EVENTS = ("dispatch", "accept", "reject", "return", "session_end", "cap_warning", "cut", "hook_failed", "refuse",
          "ask_owner", "decomposable",  # decomposable (plan S9): a worker's `decomposable: <split>` hand-back, the split in the note
          "dispatch_skipped",  # t-2059 B4: COORDINATOR.md makes this event the Lead's only legal door to do a role's work itself
          "escalated",  # old rule 1047, returned by the owner 26.11.2026: work moved one tier up
          "lead_degraded", "lead_restored",  # old rules 1141-1145 (t-2066): the Lead degradation window, COORDINATOR.md
          "defect_found", "calibrated",  # t-2071 F3: COORDINATOR.md's defect record (task = the ORIGINAL accept) and
          # calibration record had no event the one writer accepts
          "takeover")  # B14 2: worklist.py set --take-over writes it here, one road (t-2103 finding 11: it was refused)
# dispatch_skipped, escalated, lead_degraded, lead_restored, defect_found, calibrated, takeover neither open nor close a task:
# only dispatch opens one; a late defect is recorded against accepted work, never by reopening it (COORDINATOR.md)
# (open_tasks); an escalated task stays open and the higher tier's dispatch continues it (the Lead's answer to t-2061)
NEEDS_TASK = ("dispatch", "accept", "reject", "return", "cap_warning", "cut", "escalated", "defect_found", "takeover")
SESSION_RE = re.compile(r"[A-Za-z0-9_-]{1,128}")
# B14 (its C1-4 amends): the takeover note is `L-<n> from <session>: <reason>` and its task is that L-<n>;
# the session part is SESSION_RE itself, never a copy that drifts (t-2103 finding 20)
TAKEOVER_NOTE_RE = re.compile(r"(L-[1-9]\d*) from (?:%s): \S" % SESSION_RE.pattern)
# the line has no agent field: these events carry the agent as the note's prefix `<agent>: <reason>` (t-2061)
AGENT_NOTE = ("dispatch_skipped", "escalated", "lead_degraded", "lead_restored", "defect_found")
AGENT_NOTE_RE = re.compile(r"[a-z][a-z0-9-]*: ")
# FR-1127 (carried, the Lead's decision t-2101): a `return` is the worker stopping, not the acceptance, so it never closes
# a dispatch; the task stays open and is listed RESULT PENDING until its accept or reject
CLOSING = ("accept", "reject")
NOTE_MAX = 300
LOCK_WAIT_S = 10


def jdir(root):
    return os.path.join(root, "logs", "journal")


def files(root):
    d = jdir(root)
    return sorted(os.path.join(d, f) for f in os.listdir(d) if f.endswith(".jsonl")) if os.path.isdir(d) else []


def load(root, session=None):
    """Return (entries, bad, found): entries (ts, file, n, raw, obj) in ts order; bad = problem texts (an unparsable
    line, an object whose task or event is no string, an unreadable file); found = any file."""
    paths = files(root)
    if session is not None:
        paths = [p for p in paths if os.path.basename(p) == session + ".jsonl"]
    out, bad = [], []
    for p in paths:
        name, last_ts = os.path.basename(p), ""
        try:
            with open(p, encoding="utf-8", errors="replace", newline="") as fh:
                rows = fh.read().split("\n")
        except OSError:
            bad.append("unreadable file %s" % name)
            continue
        for n, raw in enumerate(rows, 1):
            if not raw.strip():
                continue
            try:
                obj = json.loads(raw)
                if not isinstance(obj, dict) or not all(isinstance(obj.get(k, ""), str) for k in ("task", "event")):
                    raise ValueError
                last_ts = str(obj.get("ts", ""))
            except ValueError:
                obj = None
                bad.append("unparsable line %d in %s" % (n, name))
            out.append((last_ts, name, n, raw, obj))
    out.sort(key=lambda e: (e[0], e[1], e[2]))
    return out, bad, bool(paths)


def open_tasks(root, loaded=None):
    """Return (status, tasks, bad): status is ok, unknown (no .jsonl) or incomplete (a problem in bad).
    loaded is a result of load(root), so a caller that read the journal does not read it twice."""
    entries, bad, found = loaded or load(root)
    if not found:
        return "unknown", [], bad
    return ("incomplete" if bad else "ok"), [t for t, s in states(entries).items() if s], bad


def states(entries):
    """task -> "" (closed), "open" or "pending" (its last dispatch/return/closing event is a return). A return with no
    prior dispatch, or after a close, is ignored; a new dispatch makes the task open again, not pending."""
    last = {}
    for e in entries:
        o = e[4] or {}
        t, ev = o.get("task", ""), o.get("event")
        if not t:
            continue
        if ev == "dispatch":
            last[t] = "open"
        elif t in last and ev in CLOSING:
            last[t] = ""
        elif last.get(t) and ev == "return":
            last[t] = "pending"
    return last


def pending(entries):
    """Task ids whose last closing-relevant event is a return: the worker stopped, the acceptance is still owed."""
    return [t for t, s in states(entries).items() if s == "pending"]


def pick_session(root, given):
    if given is None:
        given = os.environ.get("FORGE_SESSION")
    if given is None:
        d = jdir(root)
        cand = [os.path.join(d, f) for f in os.listdir(d)
                if f.endswith(".jsonl") and f != "git-hooks.jsonl"] if os.path.isdir(d) else []
        given = os.path.basename(max(cand, key=lambda p: os.stat(p).st_mtime))[:-6] if cand else \
            "s-" + time.strftime("%Y%m%dT%H%M%SZ", time.gmtime())
    return given


def take_lock(path):
    """Hold an OS lock on the persistent file; the OS frees it when the process dies, so there is no staleness to guess
    and the file is never deleted. Return the open descriptor, or None after LOCK_WAIT_S."""
    fd = os.open(path, os.O_CREAT | os.O_RDWR)
    end = time.time() + LOCK_WAIT_S
    while True:
        try:
            if msvcrt:
                os.lseek(fd, 0, 0)
                msvcrt.locking(fd, msvcrt.LK_NBLCK, 1)
            else:
                fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)
            return fd
        except OSError:
            if time.time() > end:
                os.close(fd)
                return None
            time.sleep(0.02)


def release_lock(fd):
    """The one unlock of take_lock's descriptor (B3-6: words.py calls it too, no copy of this block)."""
    if msvcrt:  # a lock left at close is freed by Windows only after a delay: unlock first (review t-1947, N3)
        try:
            os.lseek(fd, 0, 0)
            msvcrt.locking(fd, msvcrt.LK_UNLCK, 1)
        except OSError:
            pass
    os.close(fd)


def write(a):
    if a.event not in EVENTS:
        print("unknown event %r; the closed list: %s" % (a.event, ", ".join(EVENTS)))
        return 2
    if a.event in NEEDS_TASK and not a.task:
        print("--task is required for %s" % a.event)
        return 2
    note = a.note or ""
    if not note.strip():
        print("the note is empty")
        return 2
    if len(note) > NOTE_MAX:
        print("the note is %d characters, over %d; shorten it, it is never cut" % (len(note), NOTE_MAX))
        return 2
    m = AGENT_NOTE_RE.match(note) if a.event in AGENT_NOTE else None
    if a.event in AGENT_NOTE and not (m and note[m.end():].strip()):
        print("the note of %s must have the form `<agent>: <reason>` (agent [a-z][a-z0-9-]*, a non-blank reason)" % a.event)
        return 2
    t = TAKEOVER_NOTE_RE.match(note) if a.event == "takeover" else None
    if a.event == "takeover" and not (t and t.group(1) == a.task):
        print("the note of takeover must have the form `L-<n> from <session>: <reason>`, L-<n> equal to --task")
        return 2
    if a.event == "accept" and not a.by:  # t-2071 F4: a default acceptor read every unnamed accept as the Lead's
        print("--by is required for accept: name the acceptor, read as a rank against the executor's")
        return 2
    session = pick_session(a.root, a.session)
    if not SESSION_RE.fullmatch(session):
        print("the session id must match [A-Za-z0-9_-]{1,128}")
        return 2
    obj = {"ts": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()), "task": a.task or "", "event": a.event,
           "by": a.by or "lead", "note": note}
    line = json.dumps(obj, ensure_ascii=False)
    os.makedirs(jdir(a.root), exist_ok=True)
    lock = os.path.join(jdir(a.root), ".lock")
    fd = take_lock(lock)
    if fd is None:
        print("journal busy: %s held for over %d s, nothing written" % (lock, LOCK_WAIT_S))
        return 1
    try:
        path = os.path.join(jdir(a.root), session + ".jsonl")
        with open(path, "a+b") as fh:
            fh.seek(0, 2)
            lead = b""
            if fh.tell():
                fh.seek(-1, 2)
                # a writer killed mid-line left no newline: end that broken line so it stays its own named line
                lead = b"" if fh.read(1) == b"\n" else b"\n"
            fh.write(lead + (line + "\n").encode("utf-8"))
    finally:
        release_lock(fd)
    print(path)
    print(line)
    return 0


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    p.add_argument("--event")
    p.add_argument("--note")
    p.add_argument("--task")
    p.add_argument("--by")  # lead when absent, except on accept (write refuses it)
    p.add_argument("--session")
    sub = p.add_subparsers(dest="cmd")
    r = sub.add_parser("read")
    r.add_argument("--session", dest="rsession")
    r.add_argument("--last", type=int)
    sub.add_parser("open")
    a = p.parse_args(argv)
    if a.cmd is None:
        if a.event is None:
            p.error("--event is required")
        return write(a)
    if a.cmd == "read":
        entries, bad, _ = load(a.root, a.rsession)
        shown = entries[-a.last:] if a.last and a.last > 0 else entries
        for ts, f, n, raw, obj in shown:
            print(raw if obj is not None else "unparsable line %d in %s" % (n, f))
        for b in bad:
            if b.startswith("unreadable"):
                print(b)
        return 1 if bad else 0
    loaded = load(a.root)  # one read: a line appended between two reads showed a closed task as open
    status, tasks, bad = open_tasks(a.root, loaded)
    wait = set(pending(loaded[0]))
    tasks = [t + (" RESULT PENDING" if t in wait else "") for t in tasks]
    if status == "unknown":
        print("unknown -- no journal")
        return 0
    for b in bad:
        print(b)
    if bad:
        print("\n".join(tasks + ["incomplete"]))  # the lines that did parse still count: F1's new line must be seen
        return 1
    print("\n".join(tasks) if tasks else "none")
    return 0


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
