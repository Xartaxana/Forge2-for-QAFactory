# card: C1-4
"""The journal: one JSON line per event in logs/journal/<session>.jsonl (cards C1-4, B2, B7, B9).

journal.py [--root D] --event E --note T (T at most 300 characters) [--task ID] [--by WHO] [--session S]   append one line (--by required on accept)
journal.py [--root D] read [--session S] [--last N]                              print the lines, ts order
journal.py [--root D] open                                                        <task>@<session> open, prepared; collisions; <task> rejects:<n>
journal.py [--root D] rejects <task>                                              every reject of the task: cause, role of the closed dispatch
B18: `--event accept --run "<cmd>"` runs cmd in the task's tree before the lock and stores the witness (required when a builder or
unread-role dispatch is in the window since the last accept); `--event reject --cause spec|capability|recon|tooling` is required.
A builder's task whose prepare holds a card (`work`, dispatch.py new --work) is accepted with --done L-n[,L-n] (nothing left of
them once in main) or --left "<what is left>", again after a reject or a new round; the line also holds `head`, the tip of
w/<task> at that moment, unless it is the branch's cut point or in main already.
A secret (a row of the secret table) in the note of an event of BY_HAND or in an accept's command or --left refuses it; one in the run's output is not stored.
An accept also prints one `owns check ...` line: the paths of branch w/<task> beyond the owns of its prepare lines, against the
commit the branch was cut from (its reflog's creation entry), else against origin/main with the reason in that line (a warning only).
An accept (beside that line) and a return (after its line) also print one `trail ...` line per critic or scout dispatch of the task:
trail.py, the file names of its Trail that its transcript never shows (L-437PKP; a warning only).
A return on a task whose prepared owns hold a text of the key `results` prints its page and how to accept it (dispatch.result_lines).
A return whose note says `blocker` or `blockers` (not `no blocker`, `0 blockers`, `non-blocker`, `blocker: none`), on a task
this session prepared for a critic, prints one `blocker: ...` line: the reject and the re-review that follow. It refuses nothing.
A return on a designer's task prints `memory line: present | absent in <file> | not judged: <why>`; a reject whose note begins
`escalating:` prints the owed `escalated` line. Neither refuses.

Exit: 0 done, 1 journal busy / an unparsable line (never skipped), 2 refused input (event, task, note, session).
The closed event list lives here and nowhere else; hooks of later cards import load() and open_tasks().
Tokens: with the project's key journal_tokens true a session_end and a session_spend line hold `tokens`, requests and token counts by role and model (`coordinator` there is
the role the hook's notes call `main`). The count is cumulative over the whole session, so the LAST line of a journal that holds
the field is the session's count: never add two of them. Not counted: the field is absent, never a zero.
B14: no --session and no FORGE_SESSION -> refused; a root that is a linked worktree -> refused (no take-over event);
`prepare` holds an id and its owns (repo-relative) before the launch and is written only by dispatch.py new;
`dispatch --task` names a prepared or dispatched id that is not closed; an accepted id is never reopened. Residual, known: a note that starts with a hyphen is given as --note=<text>.
L-634EVD: a non-tooling reject stores `attempt`, 1 + the task's earlier ones; a dispatch on a task whose earlier non-critic dispatch
stands open, with no `replaces:`, is written and shown as one `repeat dispatch:` line.
L-463WAS: a dispatch note begins role:<role> or <role>: (role one of ROLES; the second is stored as role:<role>), else it is refused; old lines are never rewritten.
"""
import argparse
import json
import os
import calendar
import hashlib
import importlib.util
import re
import subprocess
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
          "escalated",  # old rule 1047: work moved one tier up leaves its own line, or the journal would not show it
          "lead_degraded", "lead_restored",  # old rules 1141-1145 (t-2066): the Lead degradation window, COORDINATOR.md
          "defect_found", "calibrated",  # t-2071 F3: COORDINATOR.md's defect record (task = the ORIGINAL accept) and
          # calibration record had no event the one writer accepts
          "prepare")  # B14: the id and the owns held before a launch; only `dispatch` is a launch
MARKS = ("session_model", "session_spend")  # written by the budget hook on a cloud host; no sign of work (no_work)
EVENTS += MARKS
# dispatch_skipped, escalated, lead_degraded, lead_restored, defect_found, calibrated neither open nor close a task:
# only dispatch opens one; a late defect is recorded against accepted work, never by reopening it (COORDINATOR.md)
# (open_tasks); an escalated task stays open and the higher tier's dispatch continues it (the Lead's answer to t-2061)
NEEDS_TASK = ("dispatch", "accept", "reject", "return", "cap_warning", "cut", "escalated", "defect_found")
SESSION_RE = re.compile(r"[A-Za-z0-9_-]{1,128}")
# the line has no agent field: these events carry the agent as the note's prefix `<agent>: <reason>` (t-2061)
AGENT_NOTE = ("dispatch_skipped", "escalated", "lead_degraded", "lead_restored", "defect_found")
AGENT_NOTE_RE = re.compile(r"[a-z][a-z0-9-]*: ")
# The Lead's decision t-2101: a `return` is the worker stopping, not the acceptance, so it never closes
# a dispatch; the task stays open and is listed RESULT PENDING until its accept or reject
CLOSING = ("accept", "reject")
# a line of these moved the next number with a task nobody issued (t-901 gave t-906; 18 rejects with a stray CR in the number)
ON_ISSUED = ("accept", "reject", "return", "escalated", "defect_found")
# the events only a person or an agent types; the rest a hook or dispatch.py writes (`dispatch` by hand when its hook failed): never lost
BY_HAND = ON_ISSUED + ("session_end", "ask_owner", "decomposable", "dispatch_skipped", "lead_degraded", "lead_restored", "calibrated")
NOTE_MAX = 300
LEFT_MAX = 200  # --left of an accept: one line on a card's face
ASKED = ("builder",)  # whose accept owes a word on its card
LOCK_WAIT_S = 10
STAMP_WAIT_S = 1  # the longest a write waits, inside the lock, for a second no other session holds for its task (L-677NVY)
# L-652BVV: a return written after its round's closing line and the next prepare read like a refusal and named one move only
LATE_RETURN = ("return on prepared %s: the line is stored and changes no state. If it reports a round a reject or accept already closed, "
               "nothing more to write (next time: the return, the closing line, then the new header); if it reports the new round, "
               "record its dispatch and write this return again")
# F21 (retro 28.12.2026): a critic's `blocker` came back and no line said what follows; `blocking` is another word
BLOCKER = re.compile(r"(?<!\bno )(?<!\b0 )(?<!\bnon-)\bblockers?\b(?!: (?:none|0)(?:[,.;]|[ \t]+--|$))", re.IGNORECASE)
BLOCKER_LINE = ("blocker: the reviewed task gets a reject with its cause; its fix round owes a critic re-review; "
                "a patch from the critic is a fix too: another critic reads it")
# N1: the ONE id grammar. A 3-capital tag keeps two sessions' ids apart across clones; plain ids stay valid forever.
TAG_RE = re.compile(r"[A-Z]{3}")
# N5 + F6: plain or tagged, and no letter or digit right after (t-9KQ and t-9KQZW are typos, not t-9 / t-9KQZ); the tag text is
# TAG_RE's (the one copy); the pattern string is a byte copy of hooks/dispatch_line.py::TASK; the right guard (?![^\W_]) is any
# letter or digit, non-ASCII too (F9)
# not after a letter, digit or hyphen: `backlog-audit-20261101` (a date slug) would jump the series by 20 million (t-2133 F2)
TID = re.compile(r"(?<![A-Za-z0-9-])t-(\d+)(?:%s)?(?![^\W_])" % TAG_RE.pattern)
# L-438PKP F1: the ONE grammar of the `node: <id>` field a dispatch note carries: hooks/dispatch_line.py writes it with this pattern
# (HIO.tool_module); `\b`, so `subnode:` is no field; the id ends at a dot or a paren
NODE_RE = re.compile(r"\bnode:\s*([A-Za-z0-9_-]+)")
NUM_TEXT = r"[1-9]\d*"  # one number text for id_form and idnum
ID_PREFIXES = ("W", "D", "L", "t")


def jdir(root):
    return os.path.join(root, "logs", "journal")


def files(root):
    d = jdir(root)
    return sorted(os.path.join(d, f) for f in os.listdir(d) if f.endswith(".jsonl")) if os.path.isdir(d) else []


class Bad(str):
    """A problem of load(): the text a person reads, and the facts a reader judges by -- file (the .jsonl name) and n (the
    line; 0 = the whole file unreadable). t-2135 N5: session_start parsed this text by regex; a wording change failed open."""

    def __new__(cls, text, file, n=0):
        self = str.__new__(cls, text)
        self.file, self.n = file, n
        return self


def load(root, session=None):
    """Return (entries, bad, found): entries (ts, file, n, raw, obj) in ts order; bad = Bad items (an unparsable line, an
    object whose task or event is no string, an unreadable file); found = any file."""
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
            bad.append(Bad("unreadable file %s" % name, name))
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
                bad.append(Bad("unparsable line %d in %s" % (n, name), name, n))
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


GIT_HOOKS = ("pre-commit", "pre-push")  # the files of forge/hooks/git, pinned by test_git_hooks_tuple_is_the_folder


def git_refusal(o):
    """True for a git hook's refuse line (L-650BVV): it stands in the refused session's own file; `by` is the hook's name."""
    return bool(o) and o.get("event") == "refuse" and o.get("by") in GIT_HOOKS


def no_work(o):
    """A line that is no sign of a session at work: a git hook's refusal, or a mark of the budget hook (a mark after session_end
    must bring no session back to life and owe no retro)."""
    return git_refusal(o) or bool(o) and o.get("event") in MARKS


def keeps_tokens(root):
    """journal_tokens of the project data file at root; a fault reads as false and is said in one line."""
    try:
        import project  # late: inside the try, a fault here writes the line without counts
        return project.read(root, ("journal_tokens",), out=lambda text: None)["journal_tokens"]
    except Exception as exc:
        print("no token counts written, key journal_tokens not read: %s" % exc, file=sys.stderr)
        return False


def session_tokens(root, session):
    """{"<role>/<model>": counts} over the session's transcripts, {} with none; None and a stderr line when it cannot be counted."""
    try:
        import band  # late, as trail: retro.py imports this module
        import retro
        handles = retro.handle_roles(e[4] for e in load(root, session)[0])
        return band.rows(retro.asked(band.transcripts(session), ("", "9999"), handles))
    except Exception as exc:  # the line is written without the field
        print("tokens not counted: %r" % exc, file=sys.stderr)
        return None


def states(entries):
    """task -> "" (closed), "prepared", "open" or "pending" (its last dispatch/return/closing event is a return). A return with no
    prior dispatch, or after a close, is ignored; a new dispatch makes the task open again, not pending."""
    last = {}
    for e in entries:
        o = e[4] or {}
        t, ev = o.get("task", ""), o.get("event")
        if not t:
            continue
        if ev == "dispatch":
            last[t] = "open"
        elif ev == "prepare":  # holds the owns, runs nothing: a live state never falls back to prepared
            last[t] = last.get(t) or "prepared"
        elif t in last and ev in CLOSING:
            last[t] = ""
        elif last.get(t) in ("open", "pending") and ev == "return":  # a prepared task ran nothing: its return is ignored (walk t-9681 item 4)
            last[t] = "pending"
    return last


def pending(entries):
    """Task ids whose last closing-relevant event is a return: the worker stopped, the acceptance is still owed."""
    return [t for t, s in states(entries).items() if s == "pending"]


def take_lock(path, wait_s=None):
    """Hold an OS lock on the persistent file; the OS frees it when the process dies, so there is no staleness to guess
    and the file is never deleted. Return the open descriptor, or None after wait_s (default LOCK_WAIT_S; B17: 0 = no wait)."""
    fd = os.open(path, os.O_CREAT | os.O_RDWR)
    end = time.time() + (LOCK_WAIT_S if wait_s is None else wait_s)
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


def append_bytes(path, data):
    """Append data to path after ending an unfinished last line; existing bytes stay, an empty file gets no blank line (t-2105 N4).
    `write` calls it under the journal lock; the single-writer stores (price.py add-rate, seeded.py append) call it with none."""
    with open(path, "a+b") as fh:
        fh.seek(0, 2)
        lead = b""
        if fh.tell():
            fh.seek(-1, 2)
            # a writer killed mid-line left no newline: end that broken line so it stays its own named line
            lead = b"" if fh.read(1) == b"\n" else b"\n"
        fh.write(lead + data)


class Refused(Exception):
    """An input the journal refuses with its door (exit 2); nothing is written."""


NO_REPO = "not a git repository"


def waited(run, timeout):
    """communicate() of a started child, ended with its whole tree at the time-out: subprocess.run kills the child alone and
    then, on Windows, waits until every grandchild has closed the pipes."""
    try:
        return run.communicate(timeout=timeout)
    except subprocess.TimeoutExpired:
        import child  # late: only a time-out needs it, so a tree that holds journal.py alone still runs
        child.end(run)
        raise
    except BaseException:
        run.kill()
        raise


def git_rc(root, args, timeout=30, ok=(0,), env=None):
    """(returncode, stdout, "") of `git -C root <args>` for an exit inside ok, else (None, None, why): git absent, slower than
    timeout, or an exit outside ok (why = git's first 200 characters). GIT_* is dropped: an inherited GIT_DIR (a git hook's) would
    answer for another tree (t-2134 genv). The one runner; git_text hides the exit code, branch_in_main (L-61) reads it.
    `env` is laid over the cleaned environment."""
    clean = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    clean.update({"GIT_NO_REPLACE_OBJECTS": "1"}, **(env or {}))  # t-11383ZSB
    try:
        run = subprocess.Popen(["git", "-C", root] + list(args), stdout=subprocess.PIPE, stderr=subprocess.PIPE, text=True,
                               encoding="utf-8", errors="replace", env=clean, start_new_session=os.name != "nt")
        out, err = waited(run, timeout)
    except (OSError, subprocess.SubprocessError) as exc:
        return None, None, str(exc)[:200] or type(exc).__name__
    return (run.returncode, out, "") if run.returncode in ok else (None, None, err.strip()[:200] or "git exit %d" % run.returncode)


def git_text(root, args, timeout=30, ok=(0,)):
    """(stdout, "") of `git -C root <args>`, or (None, why): git absent, slower than timeout, or an exit outside ok (why = git's
    first 200 characters)."""
    rc, out, why = git_rc(root, args, timeout, ok)
    return (out, "") if rc is not None else (None, why)


def branch_in_main(root, ref, timeout=30, main="refs/heads/main"):
    """L-61, the one `is this ref in main` test: (True, "") when ref is an ancestor of `main` (or equal), (False, "") when
    not, (None, why) when git cannot say (absent, timeout, missing ref or main, any exit outside 0 and 1): an unknown never reads
    as in main (AR-27)."""
    rc, _, why = git_rc(root, ["merge-base", "--is-ancestor", ref, main], timeout, ok=(0, 1))
    return (None, why) if rc is None else (rc == 0, "")


def linked_worktree(root, timeout=30):
    """B14's ONE linked-worktree rule (rules 3 and 4, F2; L-50): (kind, why). kind `linked` when root's git dir differs from the
    common one; `main` when they are equal, or root is in no repository (why = git's line: a temp root has no linked
    worktree, as tests need); `unknown` when git fails or times out (why = the cause; told by the caller, never read as main)."""
    out, why = git_text(root, ["rev-parse", "--path-format=absolute", "--git-dir", "--git-common-dir"], timeout)
    dirs = [os.path.normcase(os.path.realpath(p)) for p in (out or "").splitlines()]
    if out is None:
        return ("main" if NO_REPO in why else "unknown"), why
    return ("unknown", "git answered %d lines, not 2" % len(dirs)) if len(dirs) != 2 else (
        "linked" if dirs[0] != dirs[1] else "main", "")


def linked(root):
    """B14 rule 4, the single-writer tools' reading (journal, words, worklist): True only for `linked`; `unknown` writes on with
    the line `worktree not judged: <why>` (the card's named residual)."""
    kind, why = linked_worktree(root)
    if kind == "unknown":
        print("worktree not judged: %s" % why)
    return kind == "linked"


def worktree_blocks(root, timeout=30):
    """(blocks, why): the ONE reader of `git worktree list --porcelain` (L-50; dispatch.worktrees, session_start): one dict per
    worktree, block 0 the main one; None and why when git cannot say."""
    out, why = git_text(root, ["worktree", "list", "--porcelain"], timeout)
    if out is None:
        return None, why
    return [dict((x.split(" ", 1) + [""])[:2] for x in b.splitlines()) for b in out.strip().split("\n\n") if b.strip()], ""


def nested_tree(root, path, timeout=30):
    """Why the worktree `path` is not to be removed: another one stands in its folder, or git cannot say; "" when none does. Git
    asks nothing about one in an ignored folder and deletes it with its unsaved work."""
    blocks, why = worktree_blocks(root, timeout)
    if blocks is None:
        return "the worktrees were not read: %s" % why
    top = os.path.join(os.path.normcase(path), "")
    return next(("another worktree stands in it: " + b["worktree"] for b in blocks
                 if os.path.normcase(b["worktree"]).startswith(top) and os.path.isdir(b["worktree"])), "")


def ids_in(text):
    return max((int(m) for m in TID.findall(text)), default=0)


def session_id(given):
    """The session of a line: --session, else FORGE_SESSION; never guessed (B14); one text for journal.py and dispatch.py."""
    session = given or os.environ.get("FORGE_SESSION")
    if not session:
        raise Refused("no session id: pass --session <id> (B2 prints it at start)")
    if not SESSION_RE.fullmatch(session):
        raise Refused("the session id must match [A-Za-z0-9_-]{1,128}")
    return session


def id_form(prefix):
    """The one regex text of an id: <prefix>-<number from 1><optional 3-capital tag>; a zero-led or 2-letter-tag id is malformed."""
    if prefix not in ID_PREFIXES:
        raise ValueError("no id prefix %r" % (prefix,))
    return r"%s-%s(?:%s)?" % (prefix, NUM_TEXT, TAG_RE.pattern)


def tag_of(session):
    """3 letters A-Z from the first 3 base-26 digits of sha256(session): pure, stable, no host name read."""
    n = int.from_bytes(hashlib.sha256(session.encode("utf-8")).digest(), "big")
    return "".join(chr(65 + (n // 26 ** i) % 26) for i in range(3))


def idnum(rid):
    """The numeric part of a plain or tagged id of any prefix, 0 for a text that is no id."""
    m = re.fullmatch(r"[A-Za-z]+-(%s)(?:%s)?" % (NUM_TEXT, TAG_RE.pattern), str(rid))
    return int(m.group(1)) if m else 0


def next_id(prefix, ids, session):
    """<prefix>-<1 + the largest number among ids of that prefix><tag of the session>; refused with no session (never untagged)."""
    sess = session_id(session)
    top = max((idnum(i) for i in ids if re.fullmatch(id_form(prefix), str(i))), default=0)
    return "%s-%d%s" % (prefix, top + 1, tag_of(sess))


def door(root, tool):
    """`run python -B "<main>/forge/tools/<tool>.py"` and what to give it, <main> from hooks/_io.main_checkout (hio loaded by path); any failure or
    None gives the literal <main checkout> (a cloud host has no such path; the refusal stands either way)."""
    try:
        spec = importlib.util.spec_from_file_location("forge_hio_door", os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks", "hio.py"))
        hio = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(hio)
        main = hio.io.main_checkout(root)[0]
    except Exception:  # noqa: BLE001 -- the door text must never raise
        main = None
    return "run python -B \"%s/forge/tools/%s.py\" with the same arguments and no --root" % (str(main).replace(os.sep, "/") if main else "<main checkout>", tool)


def main_root(root):
    if linked(root):
        raise Refused("root %s is a linked worktree: %s" % (root, door(root, "journal")))


def own_key(root, key, tail="; no id is issued"):
    """One value of the project's data file, or Refused. Late import: hooks load this module where project.py is not beside it."""
    import project
    try:
        return project.read(root, (key,), out=lambda text: None)[key]  # faults of other keys: dispatch.py new prints them
    except project.Broken as exc:
        raise Refused("%s%s" % (exc, tail))


def clone_ids(root, home):
    """source -> largest t-<digits> that other clones leave in tracked files: the work list, the owner words, at home the forge's
    words too, and the review file names t-NNNN-*. Not the whole tracked tree: test fixtures carry invented ids (L-143: a clone whose journals lacked
    another clone's unpushed lines issued t-9265 while the work list named t-9266..t-9283). An absent source is 0; a present
    unreadable one refuses."""
    top = {}
    for rel in ("forge/worklist.yaml", "forge/owner-words.yaml") + (("forge/forge-words.yaml",) if home else ()):
        p = os.path.join(root, rel)
        if not os.path.exists(p):
            top[rel] = 0
            continue
        try:
            with open(p, encoding="utf-8", errors="replace") as fh:
                top[rel] = ids_in(fh.read())
        except OSError as exc:
            raise Refused("%s is unreadable (%s): no id is issued" % (rel, exc))
    d = os.path.join(root, "forge", "specs", "reviews")
    top["forge/specs/reviews"] = 0
    if os.path.exists(d):
        try:
            names = os.listdir(d)
        except OSError as exc:
            raise Refused("forge/specs/reviews is unreadable (%s): no id is issued" % exc)
        top["forge/specs/reviews"] = max((int(m.group(1)) for m in (re.match(r"t-(\d+)(?:%s)?-" % TAG_RE.pattern, n) for n in names) if m), default=0)
    return top


def issue(root, seed_from, loaded, session):
    """(task, extra line fields): 1 + the largest t-<digits> of every raw journal line and of clone_ids (B14 rule 1, L-143). The
    first issue, while no line carries `issued`, takes its number from first_number."""
    entries, bad, _ = loaded
    tag = tag_of(session_id(session))  # N5: no session, no id (never untagged)
    if any(not b.n for b in bad):  # an unreadable file: unknown is never zero
        raise Refused("a journal file is unreadable (%s): no id is issued" % "; ".join(bad))
    top = {"journal": max((ids_in(e[3]) for e in entries), default=0)}
    top.update(clone_ids(root, own_key(root, "forge_home")))
    first = next(((e[1], e[2]) for e in entries if (e[4] or {}).get("issued") is True), None)
    if first:
        if seed_from:
            print("seeded already: %s:%d" % first)
        return "t-%d%s" % (max(top.values()) + 1, tag), {"issued": True}
    number, seed = first_number(root, top, seed_from)
    return "t-%d%s" % (number, tag), {"issued": True, "seed": seed}


def first_number(root, top, seed_from):
    """(number, seed text) of the first issue: the project's first_task, else 1 + the largest id of top, the tracked files and
    --seed-from, an older journal's folder (t-1966 F7)."""
    first = own_key(root, "first_task")
    if first is not None:
        if seed_from:  # ignoring the flag could issue numbers the older journal already holds
            raise Refused("first_task is %d and --seed-from is given: keep one; to seed from an older journal set first_task to null "
                          "in forge/project/project.json" % first)
        src, m = max(top.items(), key=lambda kv: kv[1])
        return max(first, m + 1), "first_task %d; largest t-%d from %s" % (first, m, src)
    if not seed_from:
        raise Refused("first issue: pass --seed-from <an older journal's folder>, or set first_task in forge/project/project.json "
                      "to the first number")
    out, why = git_text(root, ["grep", "-h", "-o", "-E", "(^|[^A-Za-z0-9-])t-[0-9]+"], 60, (0, 1))
    if out is None:
        raise Refused("git cannot list the tracked files: %s" % why)
    top["tracked files"] = ids_in(out)
    if not os.path.isdir(seed_from):
        raise Refused("--seed-from %s is not a directory (wrong path?)" % seed_from)
    top[seed_from] = 0
    for dp, _, names in os.walk(seed_from):
        for f in (n for n in names if n.endswith(".jsonl")):
            try:
                with open(os.path.join(dp, f), encoding="utf-8", errors="replace") as fh:
                    top[seed_from] = max(top[seed_from], ids_in(fh.read()))
            except OSError as exc:
                raise Refused("--seed-from file unreadable: %s" % exc)
    if not top[seed_from]:
        raise Refused("--seed-from %s holds no t-<digits> (wrong path?)" % seed_from)
    src, m = max(top.items(), key=lambda kv: kv[1])
    return m + 1, "%s; largest t-%d from %s" % (seed_from, m, src)


CAUSES = ("spec", "capability", "recon", "tooling")  # B18: the four causes of a reject
SECOND_MARKS = ("converging", "last round")  # open to the second non-tooling reject only; `escalating:` is open to any
SECOND_DOOR = ("a second non-tooling reject of %s since its last accept or escalation: begin the note with `converging` (the fixes ask "
               "nothing outside the acceptance border), `last round` (only wording or test rows are left; for the Lead's tier) or "
               "`escalating:` (the work goes one tier up, an `escalated` line follows); nothing written")
THIRD_DOOR = ("a third or later non-tooling reject of %s since its last accept or escalation: only one mark is open, begin the note "
              "with `escalating:` (the work goes one tier up, an `escalated` line follows); nothing written")
HANDLE = re.compile(r"handle:\S+")
OWED_LINE = 'owed: python -B forge/tools/journal.py --session %s --event escalated --task %s --by <lead or architect> --note "<role>: <reason>"'
REPEAT_LINE = ("repeat dispatch: %s had an open %s dispatch with no accept, reject or escalated line since, so a returned attempt is not counted. "
               "Work returned for fixes: write its reject, re-prepare with `dispatch.py new --task %s`, write this dispatch line again. "
               "A dead worker's replacement carries replaces:<old handle> (a hint, the line is written)")
ROLE_NOTE = re.compile(r"role:([a-z][a-z0-9-]*)(\s|$)")  # B2's dispatch note form
ROLES = ("scout", "builder", "critic", "designer")  # L-463WAS: dispatch.py::ROLES's tuple, pinned equal by test_journal_dispatch.py
ROLE_DOOR = ("the dispatch note names no role a reader can count (got %r): begin it `role:<role> ` or `<role>: `, role one of %s "
             "(`<role>: ` is stored as `role:<role> `), e.g. --note=\"role:builder handle:<agent id> node: <id>\"; nothing written")


def dispatch_note(note):
    """The note a dispatch line stores, or Refused (L-463WAS): a leading `role:<r>` of ROLES as given; a leading `<r>: ` of ROLES
    as `role:<r>` and the rest. The readers match the note's START (scan's ROLE_NOTE, retro.ROLE), so a role elsewhere is refused."""
    why = role_problem(note)
    if why:
        raise Refused(why)
    m = ROLE_NOTE.match(note)
    if m and m.group(1) in ROLES:
        return note
    m = AGENT_NOTE_RE.match(note)
    role = m.group(0)[:-2]
    rest = note[m.end():]
    new = "role:" + role + (" " + rest if rest else "")
    if len(new) > NOTE_MAX:
        raise Refused("the note is %d characters once `%s: ` is stored as `role:%s`, over %d; shorten it, it is never cut" % (
            len(new), role, role, NOTE_MAX))
    return new


def prep_line(s, prep, o):
    """A prepare line of scan(): the task's role so far; a builder prepare is a builder entry of the window until a dispatch reads it
    (the hook did not fire -> role unknown -> --run required, t-9118 F2 ii)."""
    if o.get("role"):
        prep[o["task"]] = o["role"]
    if o.get("role") == "builder":
        s["dod"] = o.get("dod")
        if not s["pend"]:
            s["win"].append("builder")
            s["pend"] = True


def scan(entries):
    """task -> {win: roles of the dispatches since its last accept, cur: role of the dispatch not yet closed, rej: [(file, n,
    cause, role of the dispatch it closed or None)]}, dod: the latest builder prepare's dod} (B18; the role is the
    dispatch note's `role:<r>`, else the task's latest prepare line's role, else `?`, which counts as a builder)."""
    objs = [(e, e[4]) for e in entries if e[4] and e[4].get("task")]
    prep = {}  # task -> role of its latest prepare AT OR BEFORE the line read: a later critic prepare never relabels a builder dispatch (t-9118 F2 iii)
    out = {o["task"]: {"win": [], "cur": None, "rej": [], "dod": None, "pend": False} for _, o in objs}
    for e, o in objs:
        s, ev = out[o["task"]], o.get("event")
        if ev == "prepare":
            prep_line(s, prep, o)
        elif ev == "dispatch":
            m = ROLE_NOTE.match(o.get("note") or "")
            s["cur"] = m.group(1) if m else prep.get(o["task"], "?")
            if s["pend"]:
                s["win"].pop()  # the prepared builder entry is now read through its dispatch
            s["pend"] = False
            s["win"].append(s["cur"])
        elif ev == "accept":
            s["win"], s["cur"], s["pend"] = [], None, False
        elif ev == "reject":
            s["rej"].append((e[1], e[2], o.get("cause", "?"), s["cur"]))
            s["cur"] = None
    return out


def builder_rejects(s):
    """(n, unknown): the rejects that closed a builder dispatch; a reject of unreadable role counts too and sets unknown."""
    roles = [r[3] for r in s["rej"] if r[3] in ("builder", "?")]
    return len(roles), "?" in roles


def dod_command(dod):
    """The backticked command of a stored DoD line (the Lead passes the whole `DoD:` line), whitespace collapsed."""
    m = re.search(r"`([^`]*)`", dod or "")  # the FIRST span anywhere: `tests green: `pytest x`` (t-9118 F5)
    return " ".join((m.group(1) if m else dod or "").split())


def task_tree(root, task):
    """The directory a witness runs in: the linked worktree of refs/heads/w/<task>, else root (the branch may be merged and its
    tree gone). Raise Refused when git cannot list worktrees, or that tree is marked prunable."""
    blocks, why = worktree_blocks(root)
    if blocks is None:
        raise Refused("cannot find the task's tree: %s" % why.splitlines()[0] if why else "cannot find the task's tree: git failed")
    for b in blocks:
        if b.get("branch") == "refs/heads/w/" + task:
            if "prunable" in b:
                raise Refused("the task's tree is gone: %s; prune it by hand, then accept from --root" % b.get("worktree"))
            return b["worktree"]
    return root


def witness(a, loaded, table):
    """B18 WITNESS: run a.run in the task's tree BEFORE the journal lock; return the witness dict, or None when no run is given
    and none is needed, or raise Refused. The run is the acceptor's own, never a retelling (H6, H27). A tail that a row of `table`
    (secret_rows) matches is withheld whole: a key's lines stand under the one that matches."""
    entries, bad, _ = loaded
    s = scan(entries).get(a.task, {"win": [], "dod": None})
    if not a.run:  # (the empty string is no run either)
        if bad:  # t-9118 F2 i: an unreadable line may be the builder's dispatch; an unknown never reads as `no builder`
            raise Refused("--run is required: journal incomplete: %s" % "; ".join(bad))
        if any(r in ("builder", "?") for r in s["win"]):
            raise Refused("--run is required: a builder (or a dispatch of unread role) of %s has not been run by the acceptor: "
                          "--run \"<the DoD command>\"" % a.task)
        return None
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    import trim  # one trimmer; imported late so a hook that loads journal.py alone is not bound to it
    tree = task_tree(a.root, a.task)
    head, why = git_text(tree, ["rev-parse", "HEAD"])
    if head is None:
        raise Refused("cannot find the task's tree: %s" % why)
    proc = subprocess.Popen(a.run, shell=True, cwd=tree, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)  # t-9118 F12
    tail = [ln.rstrip("\r") for ln in trim.trim_lines(trim.read_lines(proc.stdout, 200), 20, [r["pattern"] for r in table or []])]  # a Windows run ends lines with CR
    code = proc.wait()
    if code:
        hint = os.name == "nt" and re.search(r"""(?:^|[\s"'=>])/[a-zA-Z]/""", a.run)  # Git Bash's form of a drive path
        raise Refused("refused: the run exited %d; a red run is no witness -- reject with a cause, or fix and rerun%s" % (
            code, "; if a path is the cause: the command shell here is cmd.exe and wants C:\\..., not /c/..." if hint else ""))
    row = secret_hit(table, tail)
    if row:
        print("the run printed what row %s of the secret table matches: its output is not stored, the accept goes on" % row)
    if row or table is None:
        tail = ["[withheld: %s]" % ("the output matches row %s of the secret table" % row if row else "the secret table cannot be read")]
    want = dod_command(s["dod"])
    if not want:
        print("no dispatched DoD to compare")
    elif " ".join(a.run.split()) != want:
        print("run differs from the dispatched DoD: %s" % want)
    return {"cmd": a.run, "exit": code, "tail": "\n".join(tail), "tree": tree, "head": head.strip()}


def prepared_owns(task, entries):
    """The owns lists of the task's prepare lines that carry one (a critic's or designer's has none, retro a9acf148); None when
    one is not a list of paths, or the task has prepare lines and none carries owns: an unknown never reads as a pass."""
    preps = [o for o in (e[4] or {} for e in entries) if o.get("task") == task and o.get("event") == "prepare"]
    qs = [o["owns"] for o in preps if "owns" in o]
    if preps and not qs:
        return None
    return qs if all(isinstance(q, list) and all(isinstance(p, str) for p in q) for q in qs) else None


def cut_point(root, task):
    """(sha, why) L-445PGG: the commit w/<task> was cut from, read from the branch's own reflog: its oldest entry only when that is
    the creation (`branch: Created from <ref>`, <ref> neither naming nor sitting on the branch's own remote tip) and the branch still contains it; else
    (None, why) in one line. The spec's first form took the HEAD of the issuing checkout, which is not where a fix round is cut from
    (critic t-10493LOQ F1); taking the oldest line whatever it said turned a pruned creation entry, one git skips for a missing
    object, or a branch made from origin/w/<task> into a silent `no changed path` (re-review t-10501LOQ N1)."""
    ref = "refs/heads/w/" + task
    rc, out, why = git_rc(root, ["reflog", "show", "--format=%H%x09%gs", ref])
    if rc is None:
        return None, "cannot say: %s" % ((why.splitlines() or ["git failed"])[0])
    sha, _, subject = (out.splitlines() or [""])[-1].partition("\t")
    if not subject.startswith("branch: Created from "):
        return None, "no creation entry in the reflog of w/%s" % task
    # Re-review t-10512LOQ F1: `Created from HEAD` or `<sha>` on the own tip names no ref, so the sha is compared with the tip too;
    # equality only, no ancestry: a round 1 cut from the same piece would be sent to origin/main. A missing remote ref matches nothing.
    own = subject[len("branch: Created from "):]
    if not own.endswith("/w/" + task):
        tip = "refs/remotes/origin/w/" + task
        own = tip if sha == (git_rc(root, ["rev-parse", "--verify", "-q", tip], ok=(0, 1))[1] or "").strip() else None
    if own:
        return None, "w/%s was created from its own tip %s, not cut" % (task, own)
    rc, _, why = git_rc(root, ["merge-base", "--is-ancestor", sha, ref], ok=(0, 1))
    if rc is None:
        return None, "cannot say: %s" % ((why.splitlines() or ["git failed"])[0])
    return (sha, "") if rc == 0 else (None, "w/%s does not contain its cut point %s" % (task, sha[:9]))


def own_tip(root, task):
    """The tip of w/<task> as the `head` of an accept, "" with no branch and for a tip that holds nothing to land: the cut point, or
    a commit already in main (a branch that was only moved there; one that landed is found by its commits, cardfacts.task_landed).
    "" too when git cannot say which it is: a commit of main taken for a head would read as landed work."""
    tip = (git_text(root, ["rev-parse", "--verify", "-q", "refs/heads/w/" + task])[0] or "").strip()
    cut, why = cut_point(root, task) if tip else (None, "")
    if not tip or tip == cut or why.startswith("cannot say"):
        return ""
    for ref in ("refs/remotes/origin/main", "refs/heads/main"):
        absent = git_rc(root, ["rev-parse", "--verify", "-q", ref], ok=(0, 1))[0] == 1
        if not absent and branch_in_main(root, tip, main=ref)[0] is not False:
            return ""
    return tip


def pick_base(root, task):
    """(base, label, problem): the ref the branch diff is taken from, shared by changed() and the accept-time secret scan so both
    read one base (L-526LOQ). problem is None when base is set, "" when there is no branch w/<task>, else the one-line reason git
    cannot say. The base is the branch's cut point (cut_point) when that is not in origin/main already, else origin/main: with the
    reason in the label when there is no cut point, so one owns line says both (F5); with the plain label when the cut point is in
    origin/main, harmless as the re-review t-10501LOQ found (W3): it never lists a path that is not the task's, it only misses
    task paths already landed."""
    ref = "refs/heads/w/" + task
    (br, why), (orig, _) = (git_text(root, ["rev-parse", "--verify", "-q", r], ok=(0, 1)) for r in (ref, "refs/remotes/origin/main"))
    if br is None or not br.strip():
        return None, None, (why.splitlines() or ["git failed"])[0] if br is None else ""
    base = "refs/remotes/origin/main" if (orig or "").strip() else "refs/heads/main"
    label = base.split("/", 2)[2]
    sha, why = cut_point(root, task)
    if sha:
        rc, _, why = git_rc(root, ["merge-base", "--is-ancestor", sha, base], ok=(0, 1))
        if rc == 1:
            base, label = sha, "its cut point " + sha[:9]
        elif rc is None:
            label += " (cannot say: %s)" % ((why.splitlines() or ["git failed"])[0])
    else:
        label += " (%s)" % why
    return base, label, None


def changed(root, task):
    """(label, out) of the branch diff, or (None, the warning line) when the branch is absent or git cannot say.
    Run once per accept; owns_line and mechanism_line take it."""
    ref = "refs/heads/w/" + task
    base, label, problem = pick_base(root, task)
    if base is None:
        return None, "owns check not judged: %s" % problem if problem else "owns check: no branch w/%s, nothing compared" % task
    out, why = git_text(root, ["-c", "core.quotepath=false", "diff", "--no-renames", "--name-only", "%s...%s" % (base, ref)])
    if out is None:
        return None, "owns check not judged: %s" % (why.splitlines() or ["git failed"])[0]
    return label, out


SECRET_DOOR = "a secret in the task branch leaves its history before the accept"


def secret_gate(root, task):
    """L-526LOQ: the accept-time scan of the branch's own commits by the one scanner (secret_scan.py --range <base>..w/<task> --unpushed: a rebased
    branch's range re-lists pushed commits that pre-push judged; the base of changed()). Raises Refused on found (the scanner's file:line and row lines, never the value) and on cannot judge
    (fail-closed); no branch w/<task> is no scan. Reject needs none: it merges nothing."""
    base, _, problem = pick_base(root, task)
    if base is None and not problem:
        return
    if base is None:
        raise Refused("secret scan not judged: %s; nothing written" % problem)
    scanner = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks", "secret_scan.py")
    try:
        r = subprocess.run([sys.executable, "-B", scanner, "--root", root, "--range", "%s..refs/heads/w/%s" % (base, task), "--unpushed"],
                           capture_output=True, encoding="utf-8", errors="replace", timeout=120)  # the scanner writes UTF-8 (_io.guard)
    except (OSError, subprocess.SubprocessError) as exc:
        raise Refused("secret scan not judged: %s; nothing written" % exc)
    if r.returncode == 0:
        return
    if r.returncode == 1:
        raise Refused("accept refused, nothing written: %s\n%s" % (SECRET_DOOR, r.stdout.strip()))
    raise Refused("secret scan not judged (exit %s): %s; nothing written" % (r.returncode, (r.stderr.strip() or r.stdout.strip() or "no reason")[:300]))


def secret_rows(root):
    """The token rows of the one secret table, for the texts typed by hand and a run's output: pre-commit refuses the journal that holds one, and
    its lines are never rewritten. None, with a line printed, when the table cannot be read: a run's output is not stored then."""
    hooks = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks")
    if hooks not in sys.path:
        sys.path.append(hooks)
    import secret_scan  # late: a hook that loads journal.py alone is not bound to it
    try:
        return [r for r in secret_scan.load_table(root) if r["kind"] == "token_regex"]
    except secret_scan.Cannot as exc:
        print("--note and --run not judged for a secret, a run's output not stored: %s" % exc)
        return None


def secret_hit(rows, texts):
    """The id of the first row a text matches, line by line as the scan reads it or as a journal line writes it, else None; the
    value is never told."""
    import secret_scan
    forms = [f for t in texts for f in (*t.split("\n"), json.dumps(t, ensure_ascii=False))]
    return next((r["id"] for r in rows or [] for f in forms if r["rx"].search(f) and not secret_scan.is_ref(r, f)), None)


def vet_secret(a):
    """The secret_rows an event of BY_HAND is judged by; raises Refused when its note or command matches one, before the command runs."""
    table = secret_rows(a.root)
    row = secret_hit(table, [a.note, a.run or "", getattr(a, "left", None) or ""])
    if row:
        raise Refused("%s refused, nothing run or written: --note, --run or --left matches row %s of the secret table; take the value "
                      "out (a command reads it from the environment)" % (a.event, row))
    return table


def beyond(entries, task, diff):
    """COORDINATOR Acceptance, the owns check: the paths w/<task> changed since its cut point (changed(): origin/main when the reflog
    cannot say) that lie outside the union of the owns of the task's prepare lines. A warning line, never a refusal."""
    qs = prepared_owns(task, entries)
    if qs is None:
        return "owns check not judged: an owns field of %s is not a list of paths" % task
    base, out = diff
    if base is None:
        return out
    import dispatch  # the one path matcher (related, the ` (new)` suffix); late: dispatch.py imports this module
    extra = [p for p in out.splitlines() if p and not any(dispatch.related(p, q) for q in sum(qs, []))]
    head = "owns check against %s: " % base
    if not extra:
        return head + ("nothing beyond the owns" if out.strip() else "no changed path (merged already? the check comes before the fast-forward)")
    return head + "beyond the owns of %s%s (a warning; the accept goes on): %s" % (task, "" if qs else " (no prepare line)", ", ".join(extra))


def owns_line(root, task, loaded=None, diff=None):
    """beyond(), whatever breaks: a warning never changes an accept's exit code or its line. write passes the journal it loaded and
    the diff it ran once (critic t-10493LOQ F4); alone, both are read here."""
    try:
        return beyond((loaded or load(root))[0], task, diff or changed(root, task))
    except Exception as exc:  # noqa: BLE001 -- the accept is judged as today, whatever this check meets
        return "owns check not judged: %r" % exc


def trail_lines(root, task, entries):
    """trail.lines (L-437PKP), whatever breaks: a warning never changes the exit code or the line of the event."""
    try:
        import trail  # late: trail.py imports this module
        return trail.lines(root, task, entries)
    except Exception as exc:  # the event is written as today
        return ["trail_unchecked %s -: not judged: %s; check one trail line by hand" % (task, ascii(exc))]


def blocker_lines(entries, task, session, note):
    """[BLOCKER_LINE] for a return whose note says blocker, on a task this session's latest prepare gave a critic; else []."""
    roles = [o.get("role") for o in (e[4] or {} for e in entries if e[1] == session + ".jsonl")
             if o.get("task") == task and o.get("event") == "prepare"]
    return [BLOCKER_LINE] if roles[-1:] == ["critic"] and BLOCKER.search(note) else []


def acceptance_lines(root, task, entries):
    """How to accept a text, at a return on a task whose owns hold one; a fault of reading is one line: the return is stored."""
    paths = [p for owns in prepared_owns(task, entries) or [] for p in owns]
    if not paths:
        return []
    import dispatch  # late: dispatch.py imports this module
    try:
        return dispatch.result_lines(root, own_key(root, "results", ""), paths, "acceptance")
    except Refused as exc:
        return ["text result: not judged: %s" % exc]


def memory_line(root, task, entries):
    """[the line] at a return on a designer's task (its latest prepare): does the draft hold the memory note `dispatch.py new` asks
    for. An unknown is never read as absent, and a fault is one line: the return is stored."""
    preps = [o for o in (e[4] or {} for e in entries) if o.get("task") == task and o.get("event") == "prepare"]
    if not preps or preps[-1].get("role") != "designer":
        return []
    try:
        return ["memory line: %s" % memory_verdict(root, task, preps[-1].get("owns"))]
    except Exception as exc:  # the return is stored whatever happens
        return ["memory line: not judged: %s" % exc]


def memory_verdict(root, task, owns):
    """`present` or `absent in <files>` of the draft at the prepared owns, else at the path of the stored header's handoff; raise when
    no file is known or one that could hold the line is not read."""
    import dispatch  # late: dispatch.py imports this module
    if not owns:
        with open(dispatch.header_path(root, task), encoding="utf-8") as fh:
            owns = [dispatch.candidate(dispatch.parse(fh.read())[0]["handoff"][0])[0]]
    paths = [dispatch.NEW.sub("", p) for p in owns]
    try:
        trees = [task_tree(root, task), root]
    except Refused:  # git cannot name the task's tree: the root is still read
        trees = [root]
    unread = []
    for path in paths:
        found = next((f for f in (os.path.join(t, path) for t in trees) if os.path.exists(f)), None)
        try:
            with open(found or os.path.join(root, path), encoding="utf-8-sig") as fh:
                if any(line.startswith(dispatch.MEMORY_WORD) for line in fh):
                    return "present"
        except (OSError, UnicodeError) as exc:
            unread.append("%s (%s)" % (path, getattr(exc, "strerror", None) or type(exc).__name__))
    if unread:
        raise Refused("unread: %s" % ", ".join(unread))
    return "absent in %s (no line opens with the word)" % ", ".join(paths)


def return_report(a, task, session):
    """What a written return prints after its line."""
    entries = load(a.root)[0]  # critic t-9693 F8: read once, the journal is large
    for x in (trail_lines(a.root, task, entries) + blocker_lines(entries, task, session, a.note)
              + acceptance_lines(a.root, task, entries) + memory_line(a.root, task, entries)):
        print(x)
    state = states(entries).get(task)
    if state == "pending":  # retro 339087cb: returned tasks were left with no accept line, nothing told the Lead at the return
        print("next: accept or reject %s, or it stays RESULT PENDING in journal.py open (--note at most %d characters)" % (task, NOTE_MAX))
    elif state == "prepared":  # walk t-9681 item 4: a prepared task's return is ignored by states(); say so, exit stays 0
        print(LATE_RETURN % task if last_close(entries, task) else
              "return on prepared %s: no dispatch line after its last prepare; the line is stored and changes no state. "
              "A return of the round before is written before the next header of the task; a launch that was not recorded: "
              "record the dispatch, then write this return again" % task, file=sys.stderr)


def mechanism_line(root, task, diff=None):  # the mechanism paths of the branch diff by dispatch.mechanism_paths: a fact, whatever breaks
    try:
        base, out = diff or changed(root, task)
        import dispatch  # late: dispatch.py imports this module
        return "mechanism paths changed: not listed (%s)" % out if base is None else "mechanism paths changed against %s: %s" % (
            base, dispatch.mechanism_paths(out.splitlines(), root))
    except Exception as exc:  # noqa: BLE001 -- the accept is judged as today
        return "mechanism paths changed: not listed: %r" % exc


def vet_b18(a):
    """The problems (a list) of a --cause or --run on an event that does not take it (split out of vet_fields, t-9118 F3)."""
    cause, run = getattr(a, "cause", None), getattr(a, "run", None)  # dispatch.py's namespace for `prepare` has neither
    bad = ["--cause belongs to reject only"] if cause is not None and a.event != "reject" else []
    if a.event == "reject" and cause not in CAUSES:
        bad.append("--cause is required for reject, one of: %s" % ", ".join(CAUSES))
    flags = {"run": run, "done": getattr(a, "done", None), "left": getattr(a, "left", None)}
    return bad + ["--%s belongs to accept only" % k for k, v in flags.items() if v is not None and a.event != "accept"]


def role_problem(note):
    """The ROLE_DOOR text when a dispatch note begins with no role of ROLES in either form, else None (one rule, L-463WAS)."""
    m = ROLE_NOTE.match(note)
    if m and m.group(1) in ROLES:
        return None
    m = AGENT_NOTE_RE.match(note)
    return None if m and m.group(0)[:-2] in ROLES else ROLE_DOOR % (note[:30], "|".join(ROLES))


def note_problems(a):
    """The problems of a.note for a.event, one line each (L-464WAS)."""
    note = a.note or ""
    m = AGENT_NOTE_RE.match(note) if a.event in AGENT_NOTE else None
    if not note.strip():
        return ["the note is empty"]
    bad = ["the note is %d characters, over %d; shorten it, it is never cut" % (len(note), NOTE_MAX)] if len(note) > NOTE_MAX else []
    if a.event in AGENT_NOTE and not (m and note[m.end():].strip()):
        bad.append("the note of %s must have the form `<agent>: <reason>` (agent [a-z][a-z0-9-]*, a non-blank reason)" % a.event)
    return bad


def vet_fields(a):
    """The form problems (a list) of an event, task, note or acceptor the one writer will not carry: every one of the call at once
    (L-464WAS, the model of worklist.py's L-458WAS). A role-less dispatch note is one of them whenever another problem stands (a
    missing --task, a 301-character note); alone it waits for judge (I6)."""
    bad = vet_b18(a)
    if a.event not in EVENTS:
        bad.append("unknown event %r; the closed list: %s" % (a.event, ", ".join(EVENTS)))
    if a.event in NEEDS_TASK and not a.task:
        bad.append("--task is required for %s" % a.event)
    bad += note_problems(a)
    if a.event == "accept" and not a.by:  # t-2071 F4: a default acceptor read every unnamed accept as the Lead's
        bad.append("--by is required for accept: name the acceptor, read as a rank against the executor's")
    if a.event == "session_end" and not a.by:  # t-9713 (d): the Architect's session_end was written `by: lead` by the default
        bad.append("--by is required for session_end: name the closer (lead or architect)")
    why = role_problem(a.note or "") if bad and a.event == "dispatch" and (a.note or "").strip() else None
    return bad + [why] if why else bad


def last_close(entries, task):
    return next((e for e in reversed(entries) if e[4] and e[4].get("task") == task and e[4].get("event") in CLOSING), None)


def open_rejects(entries, task):
    """The task's non-tooling rejects over every session's journal, as `rejects` reads it, since its last accept or escalated line."""
    n = 0
    for o in (e[4] or {} for e in entries):
        if o.get("task") == task:
            if o.get("event") in ("accept", "escalated"):
                n = 0
            elif o.get("event") == "reject" and o.get("cause") != "tooling":
                n += 1
    return n


def reject_attempt(a, entries):
    """{"attempt": n} for a non-tooling reject: n counts the task's rejects of that kind, this one included, over its whole life (the
    ceiling of COORDINATOR.md, Escalation, counts all of them); {} for any other line."""
    if a.event != "reject" or a.cause == "tooling":
        return {}
    return {"attempt": 1 + sum(1 for r in scan(entries).get(a.task, {"rej": []})["rej"] if r[2] != "tooling")}


def open_dispatch(entries, task):
    """(role of the last, handles of all) of the task's non-critic dispatches since its last accept, reject or escalated line; (None, empty)."""
    role, handles = None, set()
    for o in (e[4] for e in entries if e[4] and e[4].get("task") == task):
        m = ROLE_NOTE.match(o.get("note") or "") if o.get("event") == "dispatch" else None
        if o.get("event") in ("accept", "reject", "escalated"):
            role, handles = None, set()
        elif m and m.group(1) != "critic":
            role, handles = m.group(1), handles | set(HANDLE.findall(o["note"]))
    return role, handles


def repeat_line(a, entries):
    """The hint on a dispatch that is no critic's, names no `replaces:` and finds an open non-critic dispatch of the task; "" for any
    other line, and for one launch written twice: of the last open role, a known handle or none beside the hook's (t-10925EVD G1, t-10926EVD H1)."""
    note = dispatch_note(a.note or "") if a.event == "dispatch" else ""
    if not note or note.startswith("role:critic") or "replaces:" in note:
        return ""
    role, handles = open_dispatch(entries, a.task)
    twice = handles and set(HANDLE.findall(note)) <= handles and ROLE_NOTE.match(note).group(1) == role
    return REPEAT_LINE % (a.task, role, a.task) if role and not twice else ""


def escalating(note):
    return note.lstrip().lower().startswith("escalating:")


def vet_reject(a, entries):
    """Raise Refused for a non-tooling reject that repeats one and whose note does not begin with a mark open to it."""
    note = a.note.lstrip().lower()
    if a.event != "reject" or a.cause == "tooling" or escalating(a.note):
        return
    n = open_rejects(entries, a.task)
    marked = note.startswith(SECOND_MARKS) and not note.startswith("converging void")  # void: counts as an ordinary reject
    if n > 1 or n and not marked:
        raise Refused((THIRD_DOOR if n > 1 else SECOND_DOOR) % a.task)


def vet_launch(a, entries, st):
    """Raise Refused for a prepare or dispatch of a.task that B14 bars (split out of judge, t-2133 F9 crap note)."""
    if a.event == "prepare" and st is None:
        raise Refused("%s was never prepared or dispatched: omit --task, the journal issues ids" % a.task)
    # COORDINATOR Acceptance: never a reopening; ANY accept counts, a late reject after it reopens nothing (t-2133 N2)
    if any(e[4] and e[4].get("task") == a.task and e[4].get("event") == "accept" for e in entries):
        raise Refused("%s is accepted: accepted work is never reopened -- defect_found against it, or omit --task for new work" % a.task)
    if a.event == "dispatch" and not st:
        raise Refused("%s is %s: prepare it first (python -B forge/tools/dispatch.py new ...%s)" % (
            a.task, "closed" if st == "" else "not prepared", " --task " + a.task if st == "" else ""))


def vet_issued(a, loaded):
    """Raise Refused for an ON_ISSUED event of a task no prepare or dispatch line names. ascii() shows a stray CR or space; what
    load() could not read is named, so an unread issue is never told as "never issued" alone."""
    entries, bad, _ = loaded
    if a.event in ON_ISSUED and states(entries).get(a.task) is None:
        raise Refused("%s of %s refused: that task was never prepared or dispatched in this journal; use the number `dispatch.py new` "
                      "printed (a task issued in another clone: pull its journal first); nothing written%s" % (
                          a.event, ascii(a.task), "; not read: " + "; ".join(bad) if bad else ""))


def judge(a, loaded, held, issued):
    """(task, extra line fields, tail text) of a line, or Refused: an unissued task (vet_issued), the prepare / dispatch rules of B14."""
    entries, bad, _ = loaded
    if a.event == "prepare" and not a.task:
        return issued[0], dict(issued[1]), ""
    st = states(entries).get(a.task)
    close = last_close(entries, a.task) if st == "" else None
    if bad and not held and a.event in ("prepare", "dispatch", "reject"):  # the state is judged on the readable part: say so (t-2133 F11)
        print("judged on an incomplete journal: %s" % "; ".join(bad))
    vet_issued(a, loaded)
    vet_reject(a, entries)
    if a.event in ("prepare", "dispatch"):
        try:
            vet_launch(a, entries, st)
        except Refused as exc:  # L-464WAS: a launch refusal and a role-less note are two problems of one call
            why = role_problem(a.note or "") if a.event == "dispatch" else None
            import words  # late: words.py imports this module
            raise Refused(words.refusal_text([str(exc), why] if why else [str(exc)])) from None
    if a.event in CLOSING and close:  # t-1966 F5: a late close is written and shown, never refused
        return a.task, reject_attempt(a, entries), "written; the task was already closed by %s:%d: %s" % (close[1], close[2], close[4].get("note") or "(no note)")
    extra = {"note": dispatch_note(a.note or "")} if a.event == "dispatch" else reject_attempt(a, entries)  # L-463WAS, after vet_launch (I6)
    return a.task or "", extra, repeat_line(a, entries)


def task_card(entries, task, owed=False):
    """The card of the task: the `work` of its newest builder prepare, else of its newest prepare of another role (with `owed`,
    the builder's alone: its accept owes a word); "" with none or `none -- <why>`. A line from before `work` is passed over."""
    works = [(o.get("role") in ASKED, str(o["work"])) for o in (e[4] or {} for e in entries)
             if o.get("task") == task and o.get("event") == "prepare" and o.get("work")]
    works = [w for asked, w in works if asked] or [w for _, w in works if not owed]
    card = works[-1] if works else ""
    return card if re.fullmatch(id_form("L"), card) else ""


def closed_state(data, card):
    """`done` or `dropped` when this reading of the list says so of the card, else ""."""
    import words  # late: words.py imports this module
    return next((r["state"] for r in (data or {}).get("records", []) if r["id"] == card and r["state"] in words.CLOSED), "")


def done_problems(data, ids):
    """Why a card named in --done cannot be called finished: absent, closed or a question."""
    if not ids:
        return ["--done names no card"]
    import words  # late: words.py imports this module
    records = {r["id"]: r for r in (data or {}).get("records", [])}
    bad = []
    for card in ids:
        rec = records.get(card)
        why = ("no such card" if rec is None else "the card is %s, leave it out" % rec["state"] if rec["state"] in words.CLOSED else
               "a question card" if rec["kind"] == "question" else "")
        bad += ["--done %s: %s; worklist.py list names the cards" % (card, why)] if why else []
    return bad


def left_problems(root, left):
    """Why the text of --left cannot stand on a card: the work list's own rules for a text (blank, length, one line, no line
    number) at LEFT_MAX, and the chat language."""
    import worklist  # late: worklist.py imports this module
    bad = worklist.text_problems(left, "--left", LEFT_MAX)
    try:
        if left.strip() and worklist.not_in_chat_language(root, left):
            bad.append("--left is not in the chat language: the owner reads it on the card")
    except worklist.Refuse as exc:
        bad.append(str(exc))
    return bad


def word_problems(a, entries, done, data, t):
    """The rule between the two flags and the task's own card. The word is owed again when a round or a reject of the task is newer
    than its last word, by the lists the card is judged by (cardfacts.task_of); a card that is done, by the facts too, owes none."""
    if a.left is not None:
        own = task_card(entries, a.task)
        if not own:
            return ["--left is about the task's own card and %s has none: leave it out" % a.task]
        if own in done:
            return ["--left speaks of %s and --done says nothing of it is left: drop one" % own]
        import worklist  # late: worklist.py imports this module
        state = closed_state(worklist.read_store(a.root)[0], own)  # as stored: one done by the facts goes back to work by this word
        return ["--left speaks of %s and the card is %s: leave it out, or worklist.py set %s --state open first" % (own, state, own)] if state else []
    card = task_card(entries, a.task, owed=True)
    said = max((x["at"] for x in t["accepts"] if card in x["done"] or x["left"]), default="")
    newest, what = max([(x, "dispatch") for x in t["rounds"]] + [(x, "reject") for x in t["rejects"]], default=("", ""))
    if not card or card in done or said and newest < said or closed_state(data, card):
        return []
    return ["accept of %s needs --done %s or --left \"<what is left of %s>\" (the merge is not something left: code sees it)%s" % (
        a.task, card, card, "; owed since the %s of %s" % (what, newest) if newest else "")]


def taken_back(data, t, done):
    """The lines on the cards an earlier accept of the task called finished and the reject after it took back, unfinished and not
    named again: nobody else is told (F7 of t-11542ZSB)."""
    if not t["accepts"] or not t["work"] or max(t["rejects"], default="") < t["accepts"][-1]["at"]:
        return []
    named = dict.fromkeys(c for x in t["accepts"] for c in x["done"] if c != t["card"] and c not in done)
    return ["the reject of %s took back that %s is finished: name it in --done too, if nothing of it is left" % (max(t["rejects"]), c)
            for c in named if not closed_state(data, c)]


def card_fields(a, loaded):
    """Set a.done, a.left and a.head of an accept line, or raise Refused; before the witness, so a refusal costs no run."""
    import cardfacts  # late: cardfacts.py imports this module
    entries = loaded[0]
    done = list(dict.fromkeys(p.strip() for v in a.done or [] for p in v.split(",") if p.strip()))
    t = cardfacts.task_of(a.task, [e for e in entries if e[4] and e[4].get("task") == a.task])
    data, err = None, ""
    if done or t["rejects"] or a.left is None and task_card(entries, a.task, owed=True):  # one computed reading for every rule below
        import worklist  # late: worklist.py imports this module
        data, _, err = worklist.read_now(a.root, loaded)
    bad = ([err] if err and done else done_problems(data, done)) if a.done is not None else []
    bad += left_problems(a.root, a.left) if a.left is not None else []
    bad += word_problems(a, entries, done, data, t)
    if bad:
        import words  # late: words.py imports this module
        raise Refused(words.refusal_text(bad))
    for line in taken_back(data, t, done):
        print(line)
    a.done, a.head = done, own_tip(a.root, a.task)


def extra_fields(a, proof):
    """The optional fields of a line: a prepare's role, owns, dod and work; a reject's cause; an accept's witness, done, left
    and head (split out of write, F3)."""
    pairs = (("role", a.role), ("owns", a.owns), ("dod", a.dod), ("work", getattr(a, "work", None))) if a.event == "prepare" else ()
    named = (("cause", getattr(a, "cause", None)), ("witness", proof), ("tokens", getattr(a, "tokens", None))) + tuple(
        (k, getattr(a, k, None)) for k in ("done", "left", "head"))
    return {k: v for k, v in pairs + named if v}


def write_problems(a, held):
    """(session, problems) L-464WAS: the form problems of the call, the unheld prepare, the session and the root, all at once."""
    bad = vet_fields(a)
    if a.event == "prepare" and not held:
        bad.append("prepare is written by dispatch.py new, which holds the id and the owns: python -B forge/tools/dispatch.py new ...")
    session = None
    for check in (lambda: session_id(a.session), lambda: None if held else main_root(a.root)):
        try:
            session = check() or session
        except Refused as exc:  # the root is judged though the session refused: both are named
            bad.append(str(exc))
    return session, bad


def stamp(entries, task, session):
    """The ts of a line written now. The caller holds the journal lock and passes the entries loaded under it. load() orders
    equal seconds by file name, so one session's reject and another's prepare of a task in one second read in the wrong order
    and a held path was given away (L-677NVY): wait for the next second, at most STAMP_WAIT_S, never refuse."""
    mine = session + ".jsonl"
    taken = {e[0] for e in entries if e[4] and e[4].get("task") == task and e[1] != mine} if task else set()
    end = time.monotonic() + STAMP_WAIT_S
    while True:
        late = time.monotonic() >= end  # read BEFORE the second: a wait that ends on the edge stamps the new second
        ts = time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())
        if late or ts not in taken:
            return ts
        time.sleep(0.02)


def count_tokens(a, session):
    if a.event in ("session_end", "session_spend") and keeps_tokens(a.root):
        a.tokens = session_tokens(a.root, session)


def write(a, held=False, issued=None):
    """Append one line. held: the caller (dispatch.py new) holds the journal lock, has judged the root and passes `issued`, the
    (task, fields) it took; `prepare` is written only so (one road to an id and its owns)."""
    session, bad = write_problems(a, held)
    if bad:
        import words  # late: words.py imports this module
        print(words.refusal_text(bad))
        return 2
    try:
        proof, table = None, vet_secret(a) if a.event in BY_HAND else None
        if a.event == "accept":  # the one event that reads the journal here: no other event pays a load (re-review t-10501LOQ N2)
            loaded = load(a.root)  # once: the witness and the owns line read this one journal (critic t-10493LOQ F4)
            vet_issued(a, loaded)  # before the witness: no command runs and no check is told for a task nobody issued
            card_fields(a, loaded)
            proof = witness(a, loaded, table)  # before the lock: a long run holds no one
            secret_gate(a.root, a.task)  # L-526LOQ: once per accept, after the witness; a refusal writes no line
            diff = changed(a.root, a.task)  # one changed() per accept (its two ancestry runs), shared by both lines below
            print(owns_line(a.root, a.task, loaded, diff))  # a warning after a passing witness; never changes the exit code or the line
            print(mechanism_line(a.root, a.task, diff))
            for x in trail_lines(a.root, a.task, loaded[0]):
                print(x)
    except Refused as exc:
        print(exc)
        return 2
    count_tokens(a, session)  # before the lock, like the witness: a long count holds no one
    os.makedirs(jdir(a.root), exist_ok=True)
    lock = os.path.join(jdir(a.root), ".lock")
    fd = None if held else take_lock(lock)
    if not held and fd is None:
        print("journal busy: %s held for over %d s, nothing written" % (lock, LOCK_WAIT_S))
        return 1
    try:
        try:
            fresh = load(a.root)  # under the lock: the accept road's `loaded` was read before its long witness run
            task, extra, tail = judge(a, fresh, held, issued)
        except Refused as exc:
            print(exc)
            return 2
        extra.update(extra_fields(a, proof))
        obj = {"ts": stamp(fresh[0], task, session), "task": task, "event": a.event,
               "by": a.by or "lead", "note": a.note, **extra}
        line = json.dumps(obj, ensure_ascii=False)
        path = os.path.join(jdir(a.root), session + ".jsonl")
        append_bytes(path, (line + "\n").encode("utf-8"))
    finally:
        if fd is not None:
            release_lock(fd)
    print(path)
    print(line)
    if tail:
        print(tail)
    elif a.event == "return":
        return_report(a, task, session)
    if a.event == "reject" and escalating(a.note):  # calibration 4: four tasks went a tier up with no line of it
        print(OWED_LINE % (session, task))
    return 0


def age(ts):
    try:
        m = int((time.time() - calendar.timegm(time.strptime(ts, "%Y-%m-%dT%H:%M:%SZ"))) // 60)
    except ValueError:
        return "age unknown"
    return "%d min" % m if m < 120 else "%d h" % (m // 60)


def open_lines(loaded, tasks):
    """`<task>@<session>` per open task, marked RESULT PENDING or PREPARED <age>; a line with no task or event is skipped (F6)."""
    st, wait, who, prep = states(loaded[0]), set(pending(loaded[0])), {}, {}
    for ts, f, n, raw, o in loaded[0]:
        o = o or {}
        if o.get("task") and o.get("event") in ("dispatch", "prepare"):
            who[o["task"]], prep[o["task"]] = f[:-6], ts
    return ["%s@%s%s" % (t, who.get(t, "?"), " RESULT PENDING" if t in wait else
                         " PREPARED %s" % age(prep[t]) if st[t] == "prepared" else "") for t in tasks]


def collisions(entries):
    issued = {}
    for ts, f, n, raw, o in entries:
        if o and o.get("issued") is True and o.get("task"):
            issued.setdefault(o["task"], []).append(f)
    return ["collision: %s issued in %s" % (t, ", ".join(fs)) for t, fs in issued.items() if len(fs) > 1]


def show_open(a):
    loaded = load(a.root)  # one read: a line appended between two reads showed a closed task as open
    status, tasks, bad = open_tasks(a.root, loaded)
    seen = scan(loaded[0])
    counts = {t: builder_rejects(seen[t]) for t in tasks if t in seen}
    tasks = [x for t, line in zip(tasks, open_lines(loaded, tasks)) for x in [line] + (
        ["%s rejects:%d%s" % (t, counts[t][0], "?" * counts[t][1])] if counts.get(t, (0,))[0] else [])]
    for c in collisions(loaded[0]):
        print(c)
    if status == "unknown":
        print("unknown -- no journal")
        return 0
    print("\n".join(bad + (tasks + ["incomplete"] if bad else tasks or ["none"])))  # the lines that did parse still count
    return 1 if bad else 0


def show_rejects(a):
    rows = scan(load(a.root)[0]).get(a.rtask, {"rej": []})["rej"]
    print("\n".join("%s:%d cause:%s role:%s" % (f, n, c, r or "none") for f, n, c, r in rows) or "%s: no rejects" % a.rtask)
    return 0


def show_read(a):
    entries, bad, _ = load(a.root, a.rsession)
    for ts, f, n, raw, obj in entries[-a.last:] if a.last and a.last > 0 else entries:
        print(raw if obj is not None else "unparsable line %d in %s" % (n, f))
    for b in bad:
        if not b.n:
            print(b)
    return 1 if bad else 0


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--done", action="append", help="accept: card ids with nothing left, comma-separated")
    p.add_argument("--left", help="accept: what is left of the task's card, at most %d characters" % LEFT_MAX)
    for f in ("root", "event", "note", "task", "by", "session", "cause", "run"):  # --by: lead when absent, except on accept (write refuses it)
        p.add_argument("--" + f, **({"default": ROOT} if f == "root" else
                                    {"help": "one of: %s" % ", ".join(EVENTS)} if f == "event" else  # retro ca8be048: -h hid the list
                                    {"help": "one of: %s" % ", ".join(CAUSES)} if f == "cause" else
                                    {"help": "at most %d characters, refused over it, never cut" % NOTE_MAX} if f == "note" else {}))  # retro aff20e1d: -h hid the limit
    p.set_defaults(role=None, owns=None, dod=None)  # prepare's fields come only from dispatch.py new (F5)
    sub = p.add_subparsers(dest="cmd")
    r = sub.add_parser("read")
    r.add_argument("--session", dest="rsession")
    r.add_argument("--last", type=int)
    sub.add_parser("open")
    sub.add_parser("rejects").add_argument("rtask")
    a = p.parse_args(argv)
    if a.cmd is None:
        if a.event is None:
            p.error("--event is required")
        return write(a)
    return {"read": show_read, "open": show_open, "rejects": show_rejects}[a.cmd](a)


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
