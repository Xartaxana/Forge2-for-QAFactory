# card: B2
# hook: SessionStart
"""SessionStart hook (cards B2, B17 (c) (d) start facts): prints what to re-read at a session start and after a compaction.
It prints, sweeps worktrees (8) and sets the stores' merge driver in the git config, exit 0.

session_start.py [--root D]   D defaults to this repository. Input: the event JSON on stdin, field `source`
(startup|resume|clear|compact); empty, broken or unknown -> as startup.
Order -- stable lines first, volatile ones last (the start text must not break the prompt cache: it
is written once per session, and a stable head keeps the longest prefix byte-equal between sessions):
(1) forge/BOOT.md on every source; (2) the imperative line `re-read now: ...`, always, printed LAST (wl-21); (3) `hooks: harness <w> of <n> wired[ (...)]; git:
hooksPath <ok|wrong: v|unset>, <t> of <m> tracked executable; merge driver: <state>` (B17 (c)); (4) the carriers checklist on compact; then the volatile
lines: (5) `now: <date weekday HH:MM offset> | last: <ts> <event> <task> by <by> | snapshot: <newest> (<age> old) | open: <ids>`;
(6) `main: ahead <a>, behind <b> of origin/main (no fetch)` or `main: ahead/behind unknown (<why>)` (S10); (7) `old processes:
<k> started from this tree, older than 7200 s[: <pid> <age> <parent gone|parent <pid>> <head>; ...]` (B17 (d), advice: code
stops nothing); (8) `worktrees:` each linked worktree judged; on `startup` from the main checkout the closed, merged, clean ones are removed
LAST, under an OS lock, inside the start budget (B17 (e)); other sources only read;
(8b) B14 block (6), after the worktrees: the linked-worktree line (journal.linked_worktree: linked, or `not judged: <why>`),
`neighbours: ...` (the other journal files with no session_end, or `unknown`; they replace block (4)'s previous-session line,
B14 rule 5) and `dirty hand files: ...`; the refusals line `refused here: ...` stands after `hooks`, and
the `calibration: ...` line (item 2 of L-95), the `archive: ...` line (L-76: only when the transcript archiver needs a look;
the main checkout's session with no --root also starts it detached), after it the `spend: ...` line (L-739ZSB: only with a
token setting, when the last send is over a day old or cannot be told; the same main checkout, no --root) and the `session: <id>` line after the facts, all never cut; every source writes FORGE_SESSION into CLAUDE_ENV_FILE;
(8c) L-438PKP, after the linked-worktree line, cut FIRST (render cut 0, before the open list; the cut forms keep the count and name a command): `merged branches on origin: <n> (last fetch)[: <first ROWS_MAX>, and <k> more]`
(one git call on the local refs, no network, or `unknown -- <why>`) and `cards to close or note: <n>[: <id> (all <n> cards closed), ...]`
(worklist.closed_milestones); they only print, nothing is deleted or closed. The work list these lines and the neighbours' takes
read is the computed one (worklist.read_now), read once;
(10) `work list: ...` (card B11, one line from forge/tools/worklist.py `line`,
printed on every source, placed after the facts, absent when the tool is absent).
(11) L-462WAS (ruling Q4(a)): after the where-to-look block, the lines of the project data file (keys product_design and other_repos; a key that cannot be read is said on its line, `project data: ...` names a fault of another key): `product design: <path> -- before a product card` and, on every host, `other repos: <repo> (<note>); <repo> (<note>)`; on a cloud host (a CLOUD_HOSTS row's variable holds its value) each repo gains `: attached`, `: not attached` or `: unknown -- <why>` (beside the main checkout) and a three-line cloud block follows (how to attach another repository; the read road to another branch's stores and the own-branch road for records; the start script forge/tools/cloud_start.sh), cut to two lines: the cut marker and the start script.
Every call shares START_BUDGET_S; a call past it prints `not collected: start budget`.
Any error, or no readable payload -> the line `session_start not checked: <why>; read forge/BOOT.md and forge/COORDINATOR.md by
hand` (B17 (a), t-1973 F9; the facts still print as on startup). Limits come from forge/hooks/limits.json (missing -> defaults
and the line `limits.json missing: defaults`). COORDINATOR is named, not printed (wl-21); on compact and clear the budget.py
reminder mark is cleared.
Cap 9500 emitted bytes (a margin under Claude Code's 10,000-character hook stdout cap, past it the model gets a file path and a 2,000-character preview: code.claude.com/docs/en/hooks.md, t-9658). A fixed `where to look` block (WHERE: at most 10 lines, 1000 B, never cut) stands after the facts, before the re-read line. The project data lines and the cloud block (11) follow it. Cut order: the merged-branches and cards lines first (counts kept), then the open list, then the work list line, then the checklist, then the process and worktree rows
and the neighbours with the dirty hand files (`[cut: neighbours, dirty hand files]`), then the cloud block to its cut form (11), then the project data lines together (only a text past the cap gets there), each with a `[cut: <what>]` marker; a valid UTF-8 BOOT never; a non-UTF-8 BOOT last, to the cap, then a marker line: `shown with
replacement characters` or `cut after file byte <k> of <total>`.
"""
import datetime
import glob
import json
import os
import re
import subprocess
import sys
import time

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from hio import io as HIO  # noqa: E402

# t-9658: Claude Code caps hook stdout at 10,000 characters (code.claude.com/docs/en/hooks.md, JSON output); 9500 leaves the margin
CAP = 9500
OPEN_MAX = 10
GIT_WAIT_S = HIO.DEFAULTS["git_timeout_s"]  # the defaults stand once, in _io.py (limits.json overrides them in apply_limits)
START_BUDGET_S = HIO.DEFAULTS["start_budget_s"]  # B17 (c): every call of this hook shares it, counted from the hook's start
OLD_PROCESS_S = HIO.DEFAULTS["old_process_s"]  # B17 (d): strictly older is listed
ROWS_MAX = HIO.DEFAULTS["rows_max"]
PROCESS_LIST_TIMEOUT_S = HIO.DEFAULTS["process_list_timeout_s"]
CUT, CMD_MAX = HIO.CUT, HIO.CMD_MAX  # the one copy lives in _io.py (B17 (f))
# the listing and its helpers moved to _io.py as the ONE copy (B17 (f)); the names stay here for the callers and tests
PS_NT, NT_DATE, parse_nt, parse_ps, clip, age, head = HIO.PS_NT, HIO.NT_DATE, HIO.parse_nt, HIO.parse_ps, HIO.clip, HIO.age, HIO.head
CLOCK = time.monotonic  # the one clock of the budget (tests inject it)
T0 = None  # set by run() before the stdin read (t-2106 F3): the budget counts from the hook's start
UTC = datetime.timezone.utc
STAMP = re.compile(r"^(\d{8}T\d{6}Z)")
HOOK_MARK = re.compile(r"#\s*hook:\s*(\w+)$")
HOOK_CMD = re.compile(r'python(?:\s+-B)?\s+"\$CLAUDE_PROJECT_DIR/(forge/hooks/[\w.-]+\.py)"$')


def boot_block(root):
    """Return (text, present, bad). B17 (c): read BOOT on every source, including resume.
    bad: the raw bytes of a non-UTF-8 BOOT."""
    p = os.path.join(root, "forge", "BOOT.md")
    if not os.path.isfile(p):
        return "forge/BOOT.md not written yet (B1)", False, None
    with open(p, "rb") as fh:
        raw = fh.read()
    try:
        return raw.decode("utf-8"), True, None
    except UnicodeDecodeError:
        return "", True, raw


def span(raw, i):
    """(text, byte length) of the character at raw[i]: a valid one as is, a bad byte run as one U+FFFD."""
    chunk = raw[i:i + 4]
    try:
        ch = chunk.decode("utf-8")[0]
    except UnicodeDecodeError as exc:
        if exc.start == 0:
            return chr(0xFFFD), max(1, exc.end)
        ch = chunk[:exc.start].decode("utf-8")[0]
    return ch, len(ch.encode("utf-8"))


def bad_boot(raw, n):
    """The non-UTF-8 BOOT shown with replacement characters, cut to n text bytes at a character edge, then one marker line
    saying which: nothing cut, or cut after file byte k of the total (k = file bytes whose text was printed; t-2016 B2-N1)."""
    kept, used, k = [], 0, 0
    while k < len(raw):
        ch, size = span(raw, k)
        if used + len(ch.encode("utf-8")) > n:
            break
        kept.append(ch)
        used += len(ch.encode("utf-8"))
        k += size
    if k >= len(raw):
        return "".join(kept) + "\nforge/BOOT.md not UTF-8: shown with replacement characters, fix the file"
    return "".join(kept) + "\nforge/BOOT.md not UTF-8: cut after file byte %d of %d, fix the file" % (k, len(raw))


def open_text(status, tasks, bad):
    """tasks: journal.open_lines' `<task>@<session>[ RESULT PENDING | PREPARED <age>]` (B14 rule 5, t-2135 F6: one reader)."""
    if status == "unknown":
        return "unknown -- no journal"
    more = " and %d more" % (len(tasks) - OPEN_MAX) if len(tasks) > OPEN_MAX else ""
    text = (", ".join(clip(t) for t in tasks[:OPEN_MAX]) + more) or "none"  # F1
    return text + (" (incomplete: %d unreadable journal lines)" % len(bad) if status == "incomplete" else "")


def snap_key(name):
    """(stamp, suffix number): snapshot.py names a second snapshot of one second `<stamp>-2.md` (t-2010 B2-3)."""
    m = re.match(r"^(.*?)(?:-(\d+))?\.md$", name)
    return (m.group(1), int(m.group(2) or 1)) if m else (name, 0)


def spent():
    """True once the start budget is gone: no call starts after it (B17 (c))."""
    return T0 is not None and CLOCK() - T0 >= START_BUDGET_S


def room():
    """B17 (e) (3): a removal starts only when its one git call still fits the budget (AT the edge it runs)."""
    return T0 is None or CLOCK() - T0 + GIT_WAIT_S <= START_BUDGET_S


def apply_limits():
    """limits.json (B17): the keys become the module's limits; a missing key or file is printed (the line comes back)."""
    global START_BUDGET_S, GIT_WAIT_S, OLD_PROCESS_S, ROWS_MAX, PROCESS_LIST_TIMEOUT_S
    got, note = HIO.limits()
    START_BUDGET_S, GIT_WAIT_S, OLD_PROCESS_S = got["start_budget_s"], got["git_timeout_s"], got["old_process_s"]
    ROWS_MAX, PROCESS_LIST_TIMEOUT_S = got["rows_max"], got["process_list_timeout_s"]
    return note


def newest_snapshot(root, now):
    """The newest snapshot by name with its age: from the name's UTC stamp, else the file time marked `~` (B17 (c))."""
    folder = os.path.join(root, "logs", "journal", "snapshots")
    names = sorted((os.path.basename(n) for n in glob.glob(os.path.join(folder, "*.md"))), key=snap_key)
    if not names:
        return "none yet -- write one: python -B forge/tools/snapshot.py"
    m, made, mark = STAMP.match(names[-1]), None, ""
    try:
        made = datetime.datetime.strptime(m.group(1), "%Y%m%dT%H%M%SZ").replace(tzinfo=UTC) if m else None
    except ValueError:
        pass
    if made is None:
        made, mark = datetime.datetime.fromtimestamp(os.path.getmtime(os.path.join(folder, names[-1])), UTC), "~"
    return "logs/journal/snapshots/%s (%s%s old)" % (clip(names[-1]), mark, age((now - made).total_seconds()))


def now_text(now):
    """The local clock with the weekday, so a session never trusts a narrated time; minutes, no seconds."""
    z = now.strftime("%z")
    return now.strftime("%Y-%m-%d %a %H:%M ") + z[:3] + ":" + z[3:]


def last_text(entries, found):
    """The ts, event, task and agent of the journal's last parsed line; an unparsable tail says (incomplete)."""
    if not found:
        return "? -- no journal"
    parsed = [e for e in entries if e[4]]
    if not parsed:
        return "no journal lines" + (" (incomplete)" if entries else "")
    o = parsed[-1][4]
    tail = " (incomplete)" if parsed[-1] is not entries[-1] else ""
    return "%s %s %s by %s" % tuple(clip(o.get(k) or "-") for k in ("ts", "event", "task", "by")) + tail


def harness_hooks(root):
    """{forge/hooks/<file>: event} of the files whose first 3 lines carry `hook: <Event>`: the files are the list."""
    want = {}
    for p in sorted(glob.glob(os.path.join(root, "forge", "hooks", "*.py"))):
        with open(p, encoding="utf-8", errors="replace") as fh:
            for line in [fh.readline() for _ in range(3)]:
                m = HOOK_MARK.match(line.strip())
                if m:
                    want["forge/hooks/" + os.path.basename(p)] = m.group(1)
    return want


def harness_text(root, want):
    """Wired = .claude/settings.json names the file under its event; a missing file is broken,
    a command in no legal form unparsed, never guessed."""
    path = os.path.join(root, ".claude", "settings.json")
    if not os.path.isfile(path):
        return "harness 0 of %d wired (no settings.json)" % len(want)
    try:
        with open(path, encoding="utf-8") as fh:
            entries = HIO.tool_module("ratchets").hook_entries(json.load(fh))  # L-43, lazily; a non-object `hooks` raises: `?`
        wired, broken, unparsed = set(), 0, 0
        for event, h in entries:  # F5: flat
            m = HOOK_CMD.match(str(h.get("command", "")).strip())
            if not m:
                unparsed += 1
            elif not os.path.isfile(os.path.join(root, m.group(1))):
                broken += 1
            else:
                wired.add((m.group(1), event))
    except Exception as exc:  # the start never fails: ratchets.py, or project.py, which it imports, may not even parse
        return "harness ? (%s: %s)" % (type(exc).__name__, clip(exc))
    miss = [clip("%s@%s" % (os.path.basename(f), e)) for f, e in sorted(want.items()) if (f, e) not in wired]
    notes = (["not wired: " + ", ".join(miss)] if miss else []) + (["%d broken" % broken] if broken else []) + \
        (["%d unparsed" % unparsed] if unparsed else [])
    return "harness %d of %d wired" % (len(want) - len(miss), len(want)) + "".join(" (%s)" % n for n in notes)


def set_hooks_path(main):
    """An UNSET core.hooksPath is set at the start to the absolute forge/hooks/git of the main checkout (a fresh cloud
    clone never got it, so pre-push never ran and a red CI went unseen, retro aff20e1d); `set` | `unset` (no hook file there) |
    `unset (not set: <why>)`. Only called after a read that said unset; a value someone chose is never reached. A project's
    own hooks in .git/hooks would be silenced by the setting without a word, so with one there it is left unset and named."""
    folder = os.path.join(main, "forge", "hooks", "git")
    if not os.path.isdir(folder) or not any("." not in f and os.path.isfile(os.path.join(folder, f)) for f in os.listdir(folder)):
        return "unset"
    try:
        names, why = HIO.tool_module("install_joins").own_hooks(main, GIT_WAIT_S)
    except Exception as exc:  # the start never fails; hooks that cannot be looked for are never silenced
        names, why = None, "install_joins.py: %s" % exc
    if names is None:
        return "unset (not set: %s)" % clip(why)
    if names:
        return "unset (your own hooks stand in .git/hooks: %s)" % ", ".join(clip(n) for n in names)
    r, why = git_run(main, "config", "core.hooksPath", os.path.abspath(folder))
    if r is None:
        return "unset (not set: %s)" % why
    if r.returncode == 0:
        return "set"
    return "unset (not set: %s)" % clip((r.stderr.strip().splitlines() or ["git exit %d" % r.returncode])[0])


def git_hooks_text(root):
    """An unset core.hooksPath is SET here to main's forge/hooks/git (set_hooks_path; wrong is
    never overwritten); core.hooksPath resolves to forge/hooks/git of the main checkout; every extensionless file
    there is tracked with mode 100755. A relative hooksPath is resolved as git does: against the top of the work tree of `root`
    (git rev-parse --show-toplevel), so from a linked worktree whose hooks are not main's the line reads `wrong: <value>`
    (card B17 (c); t-2108 N1); the files are counted in the main checkout. A git call that
    fails is `?` with its reason, never a zero (AR-27, AR-28; t-2106 F2)."""
    if spent():  # no git call starts past the budget (t-2135 N4)
        return "? (not collected: start budget)"
    main, why = HIO.main_checkout(root, GIT_WAIT_S)  # t-2140: not dirname(common dir), wrong for --separate-git-dir
    if main is None:
        return "? (%s)" % why
    val, why = git_out(main, "config", "--get", "--type=path", "core.hooksPath")  # `~` opened, as git does
    if val is None:
        hp = "unset" if why == "git exit 1" else "? (%s)" % why
        if hp == "unset":
            hp = set_hooks_path(main)
    else:
        top, why = git_out(root, "rev-parse", "--show-toplevel")
        if top is None:
            hp = "? (%s)" % why
        else:
            same = os.path.normcase(os.path.normpath(os.path.join(top.strip(), val.strip()))) == \
                os.path.normcase(os.path.normpath(os.path.join(main, "forge", "hooks", "git")))
            hp = "ok" if same else "wrong: " + clip(val.strip())
            if not any(os.path.isdir(os.path.join(d, val.strip())) for d in (top.strip(), main)):  # an old kit's folder, taken out
                hp += " (no such folder; door: git config --unset core.hooksPath, with --global where it is set there, then a new session)"
    folder = os.path.join(main, "forge", "hooks", "git")
    files = sorted(f for f in os.listdir(folder) if "." not in f and os.path.isfile(os.path.join(folder, f))) \
        if os.path.isdir(folder) else []
    staged, why = git_out(main, "-c", "core.quotepath=false", "ls-files", "-s", "--", "forge/hooks/git")
    if staged is None:
        return "hooksPath %s, %d files, tracked ? (%s)" % (hp, len(files), why)
    modes = {}
    for line in staged.splitlines():
        head_, _, name = line.partition("\t")
        modes[name] = head_.split(" ")[0]
    execs = sum(modes.get("forge/hooks/git/" + f) == "100755" for f in files)
    loose = sum("forge/hooks/git/" + f not in modes for f in files)
    return "hooksPath %s, %d of %d tracked executable%s" % (hp, execs, len(files), " (%d untracked)" % loose if loose else "")


def hooks_text(root):
    """The `hooks:` start line; the warning stays for hooksPath unset (also `unset (not set: ...)`) and wrong, absent for set and ok
    (the start sets an unset value)."""
    if not os.path.isdir(os.path.join(root, "forge", "hooks")):
        return "hooks: none in the repo yet (C1-5)"
    git_part = git_hooks_text(root)
    # t-9637: in the cloud container hooksPath is unset, the git hooks never run and a red CI went unseen six pushes
    warn = "; pre-commit and pre-push checks do not run here, read CI on the PR after each push (gh api actions/runs; no PR: open a draft one)" \
        if git_part.startswith(("hooksPath unset", "hooksPath wrong")) else ""
    return "hooks: %s; git: %s%s" % (harness_text(root, harness_hooks(root)), git_part, warn)


def driver_text(root):
    """Landing N3: `merge driver: ok | set | not set (<why>) | ? (<why>)`. The stores' merge driver is set in the common git
    config at every start, so a clone the hook started never meets git's text merge on a store (words.driver_keys is the one source);
    `?` with its reason, never a guess (AR-27, AR-28). Idempotent: an equal value is read, not written."""
    if spent():
        return "merge driver: ? (not collected: start budget)"
    try:
        words = HIO.tool_module("words")
        read = words.DRIVER_READ
    except Exception as exc:  # noqa: BLE001 -- a broken words.py is a `?`, never a crash of the start text
        return "merge driver: ? (words.py: %s)" % clip(exc)
    main, why = HIO.main_checkout(root, GIT_WAIT_S)
    if main is None:
        return "merge driver: ? (%s)" % why
    got, why = git_out(main, *read)
    if got is None and why != "git exit 1":
        return "merge driver: ? (%s)" % why
    gaps = words.driver_gaps(got or "")
    for key, value in gaps:  # in writing order, stopped at the first failure: `recursive` is never left alone
        r, why = git_run(main, "config", key, value)
        if r is None:
            return "merge driver: ? (%s)" % why
        if r.returncode:
            return "merge driver: not set (%s)" % clip((r.stderr.strip().splitlines() or ["git exit %d" % r.returncode])[0])
    return "merge driver: set" if gaps else "merge driver: ok"


def process_list(now_s):
    """The start line's listing: HIO.process_list under the start budget and the PROCESS_LIST_TIMEOUT_S limit."""
    if spent():
        return None, 0, "not collected: start budget"
    return HIO.process_list(now_s, PROCESS_LIST_TIMEOUT_S)


def worktree_blocks(root):
    """(blocks, why): journal.worktree_blocks, the one reader (L-50), ONCE per run and shared (t-2106 F4); block 0 is the main one."""
    if spent():
        return None, "not collected: start budget"
    return HIO.tool_module("journal").worktree_blocks(root, GIT_WAIT_S)  # the one import helper (t-2141 N2)


def tree_roots(root, blocks):
    """The main root and every worktree path (t-1973 F7 (d)); git failing -> the main root only, marked."""
    paths = [b["worktree"] for b in blocks or [] if "worktree" in b]
    return [root] + paths, "" if blocks is not None else " (worktree roots not read)"


def from_tree(command, roots):
    """A root followed by a separator, a quote, whitespace or the end, case-insensitive in `/` form: `...-old` is not it."""
    c = command[:CMD_MAX].replace("\\", "/").lower()
    return any(re.search(re.escape(r.replace("\\", "/").rstrip("/").lower()) + r"(?=[/\"'\s]|$)", c) for r in roots)


def ancestors(by):
    """This hook and its ancestors (HIO.ancestors, the one walk; a list, the hook first)."""
    return HIO.ancestors(by)


def old_text(root, now_s, wt):
    """(full line, line with the rows cut): processes started from this tree, older than OLD_PROCESS_S (B17 (d))."""
    rows, unreadable, why = process_list(now_s)
    if rows is None:
        line = "old processes: ? (%s)" % why
        return line, line
    roots, note = tree_roots(root, wt[0])
    by = {r[0]: r for r in rows}
    skip = ancestors(by)
    old = sorted((r for r in rows if r[0] not in skip and now_s - r[2] > OLD_PROCESS_S and from_tree(r[3], roots)),
                 key=lambda r: (r[2], r[0]))

    def parent(r):  # absent, or created after the child (a reused pid) -> gone
        return "parent %d" % r[1] if HIO.valid_parent(by, r) else "parent gone"
    items = ["%d %s %s %s" % (r[0], age(now_s - r[2]), parent(r), head(r[3])) for r in old]
    more = " and %d more" % (len(items) - ROWS_MAX) if len(items) > ROWS_MAX else ""
    tail = (" (%d rows unreadable)" % unreadable if unreadable else "") + note
    lead = "old processes: %d started from this tree, older than %d s" % (len(old), OLD_PROCESS_S)
    if not items:
        return lead + tail, lead + tail
    # retro 30.12.2026: two processes lived for hours beside this count, which did not say what to do
    tail += " -- parent gone: read its command, then stop it by pid or name it to the owner; a live parent: leave it"
    return lead + ": " + "; ".join(items[:ROWS_MAX]) + more + tail, "%s [cut: %d rows; ps -eo pid,ppid,etime,args]%s" % (lead, len(items), tail)


def view_of(journal, root):
    """(entries, status, tasks) of the journal as it is now: the first read and the re-read before a removal share it."""
    loaded = journal.load(root)
    status, tasks, _ = journal.open_tasks(root, loaded)
    return loaded[0], status, tasks


def branch_of(b):
    return b.get("branch", "").replace("refs/heads/", "", 1)


def tree_state(root, b, view):
    """B17 (e) conditions (0)-(2): None when the worktree may go (not prunable; branch w/<task>; task closed, journal ok; the
    tip an ancestor of refs/heads/main), else why it is kept. Whatever cannot be established is kept."""
    entries, status, tasks = view
    branch = branch_of(b)
    task = branch[2:] if branch.startswith("w/") else ""
    sent = {(e[4] or {}).get("task") for e in entries if (e[4] or {}).get("event") == "dispatch"}
    if "prunable" in b:
        return "folder gone -- run git worktree prune by hand"
    if not task:
        return "state unknown: no task in branch name"
    if status != "ok":
        return "state unknown: " + ("no journal" if status == "unknown" else "journal incomplete")
    if task in tasks or task not in sent:
        return "task open@" + holders(entries).get(task, "?") if task in tasks else "state unknown: task never dispatched"
    if spent():
        return "state unknown: git failed: not collected: start budget"
    inside, why = HIO.tool_module("journal").branch_in_main(root, "refs/heads/" + branch, GIT_WAIT_S)  # L-61, the one test
    if inside is None:
        return "state unknown: git failed: %s" % clip(why.split("\n")[0])
    return None if inside else "branch not in main"


def holders(entries):
    """{task: session}: the file stem of each task's last dispatch (B14 rule 5: the worktree rows and the neighbours)."""
    return {(e[4] or {}).get("task"): e[1][:-6] for e in entries if (e[4] or {}).get("event") == "dispatch"}


def when(ts):
    """The aware time of a journal ts, or None when it does not parse (recent and calibration_text read it so)."""
    try:
        t = datetime.datetime.fromisoformat(str(ts).replace("Z", "+00:00"))
    except ValueError:
        return None
    return t.replace(tzinfo=t.tzinfo or UTC)


def recent(ts, now):
    """True when the journal timestamp is within 24 h; one that does not parse is old (the count line, never a neighbour)."""
    t = when(ts)
    return t is not None and (now - t).total_seconds() <= 86400


OVERDUE = " -- overdue: tell the owner once, open a --for architect record if none is open"


def calibration_text(entries, bad, found, now):
    """COORDINATOR (Journal, sessions and retro): the newest `calibrated` line of every journal, never one dated in the future.
    Errors lean toward the alarm: a future or unreadable date never counts as the last, an unparsable line says so."""
    if not found:
        return "calibration: unknown -- no journal"
    got = [when(e[0]) for e in entries if (e[4] or {}).get("event") == "calibrated"]
    ok = [t for t in got if t is not None and t <= now]
    last = max(ok) if ok else None
    text = "none ever ran" + OVERDUE if last is None else "last %s, %d days ago%s" % (
        last.astimezone(UTC).strftime("%Y-%m-%dT%H:%MZ"), (now - last).days, OVERDUE if (now - last).total_seconds() > 7 * 86400 else "")
    odd = " (%d calibrated lines dated in the future or unreadable, ignored)" % (len(got) - len(ok)) if len(got) > len(ok) else ""
    return "calibration: " + text + odd + (" (journal incomplete)" if bad else "")


def read_list(root, loaded=None):
    """(data, error) of the work list as the facts compute it (worklist.read_now); loaded is the journal already read."""
    if spent():
        return None, "not collected: start budget"
    try:
        data, _, error = HIO.tool_module("worklist").read_now(root, loaded, GIT_WAIT_S)  # lazily, the one import helper (t-2141 N2)
    except Exception as exc:  # noqa: BLE001 -- a broken worklist.py is a line, never a crash of the start text
        return None, clip(exc) or type(exc).__name__  # an exception with no text is a fault too, never `takes none`
    return data, error


def takes(listed):
    """{session: [L-ids]} the work list holds in_work; None when the list cannot be read (`takes ?`, never `none`)."""
    data, error = listed
    if error:
        return None
    out = {}
    for r in (data or {}).get("records", []):
        if r.get("state") == "in_work":
            out.setdefault(r.get("by"), []).append(r["id"])
    return out


def merged_text(root):
    """(full, cut) text of the merged-branches line (L-438PKP): origin's branches already merged into origin/main, from
    the local refs of the last fetch, ONE git call, no network; the names are shown without `origin/`. Prints only: nothing is deleted
    here (16 merged branches stood on the host on 09.12.2026). A missing origin/main or a failing git is `unknown -- <why>`, never a
    crash. The cut form keeps the count and names the command that prints the selection (t-9651 form)."""
    r, why = git_run(root, "branch", "-r", "--merged", "refs/remotes/origin/main", "--format=%(refname)")
    if r is None or r.returncode:
        text = "merged branches on origin: unknown -- %s" % clip(why or (r.stderr.strip().splitlines() or ["git exit %d" % r.returncode])[0])
        return text, text
    head = "refs/remotes/origin/"
    names = [n[len(head):] for n in r.stdout.split() if n.startswith(head) and n[len(head):] not in ("main", "HEAD")]
    return ("merged branches on origin: %d (last fetch)%s" % (len(names), listing(names, lambda n: n)),
            "merged branches on origin: %d [cut: names; git branch -r --merged refs/remotes/origin/main]" % len(names))


def listing(items, show):
    """`: a, b, ... and k more` for the first ROWS_MAX items (limits.json, as the other lists), empty for none (the two L-438PKP lines)."""
    if not items:
        return ""
    return ": " + ", ".join(show(i) for i in items[:ROWS_MAX]) + (", and %d more" % (len(items) - ROWS_MAX) if len(items) > ROWS_MAX else "")


def cards_text(root, listed=None):
    """(full, cut) text of the cards line: the milestones worklist.closed_milestones selects from the computed list `listed`. A
    broken list or tool is `unknown -- <why>`, never a crash; prints only, no card is closed here. The cut form keeps the count
    and names `worklist.py unclosed`, which prints the selection."""
    data, error = listed or read_list(root)
    if error:
        text = "cards to close or note: " + (error if error.startswith("not collected") else "unknown -- %s" % clip(error))
        return text, text
    try:
        found = ["%s (all %d cards closed)" % m
                 for m in HIO.tool_module("worklist").closed_milestones((data or {}).get("records", []))]
    except Exception as exc:  # noqa: BLE001 -- a broken worklist.py is a line, never a crash of the start text
        text = "cards to close or note: unknown -- %s" % clip(exc)
        return text, text
    return ("cards to close or note: %d%s" % (len(found), listing(found, str)),
            "cards to close or note: %d [cut: names; python -B forge/tools/worklist.py unclosed]" % len(found))


def mb_parts(root, listed):
    """The two L-438PKP lines as (full, cut) pairs: the first cut group of render, before the open list (F9: informational lines go first)."""
    return merged_text(root), cards_text(root, listed)


def neighbours(root, entries, tasks, sid, now, status="ok", bad=(), listed=None):
    """B14 rule 5: (full, cut) text of the other journal files (git-hooks.jsonl never) with no session_end last: those with a
    line in the last 24 h as rows with their open tasks and takes, the older ones as one count. No journal, an unreadable
    file or one with no parsed line -> `neighbours: unknown` (AR-27: the Lead commits main-checkout paths only when this shows no live neighbour);
    unparsable lines -> the count plus `(incomplete)`."""
    cut = "[cut: neighbours, dirty hand files; python -B forge/tools/journal.py open]"
    if status == "unknown":
        return "neighbours: unknown -- no journal", cut
    unreadable = [b for b in bad if not b.n]  # journal.Bad: n 0 is a whole file unreadable (t-2135 N5: facts, not wording)
    if unreadable:
        return "neighbours: unknown -- %s" % clip(unreadable[0]), cut
    # t-2135 N1, N5: a file with no parsed line (every line broken, or only `{}`) is unknown, never 0 live; read off the entries
    read = {e[1][:-6] for e in entries if e[4]} | {sid, "git-hooks"}
    blind = sorted({e[1][:-6] for e in entries} - read)
    if blind:
        return "neighbours: unknown -- no readable line in %s.jsonl" % clip(blind[0]), cut
    last = {e[1][:-6]: e for e in entries if e[4] and e[1][:-6] not in (sid, "git-hooks")}
    live = {s: e for s, e in sorted(last.items()) if e[4].get("event") != "session_end"}
    fresh, held, took = [s for s, e in live.items() if recent(e[0], now)], holders(entries), takes(listed or read_list(root))
    rows = ["- %s last %s: open %s; takes %s" % (clip(s), clip(live[s][0]), ", ".join(clip(t) for t in tasks if held.get(t) == s) or "none",
            "?" if took is None else ", ".join(took.get(s, [])) or "none") for s in fresh]
    more = ["- and %d more" % (len(rows) - ROWS_MAX)] if len(rows) > ROWS_MAX else []
    old = ["older sessions without session_end: %d" % (len(live) - len(fresh))] if len(live) > len(fresh) else []
    head_ = "neighbours: %d live in the last 24 h%s" % (len(fresh), " (incomplete)" if status == "incomplete" else "")
    return "\n".join([head_] + rows[:ROWS_MAX] + more + old), "[cut: %d live neighbours, dirty hand files; python -B forge/tools/journal.py open]" % len(fresh)


def nb_parts(root, entries, tasks, sid, now, status="ok", bad=(), listed=None):
    """The neighbours and the dirty hand files as one piece: (full, cut marker)."""
    journal = HIO.tool_module("journal")
    entries = [e for e in entries if not journal.no_work(e[4])]  # a git refusal (L-650BVV) or a hook's mark is no sign of life
    full, marker = neighbours(root, entries, tasks, sid, now, status, bad, listed)
    return full + "\n" + dirty_text(root), marker


def two_names(names):
    """Two names and a count: a carrier may be a folder, and four changed specs cut this line and the open list from the start text."""
    return ", ".join(names[:2]) + (", and %d more" % (len(names) - 2) if len(names) > 2 else "")


def under(root, name):
    """name as git writes it, from root and with `/`, or None when it leads out of root: git refuses the whole list for one such."""
    full, top = os.path.abspath(os.path.join(root, name)), os.path.abspath(root) + os.sep
    return full[len(top):].replace(os.sep, "/") if full.startswith(top) else None


def gone(root, hand, paths, changed):
    """(prose, names) of the rows that neither stand under root nor are in git's list of changes (a deleted tracked file is in it)."""
    away = [c for c in paths if not os.path.exists(os.path.join(root, c))]
    lost = [c for c in hand if c not in paths]
    lost += [c for c in away if not any(x == under(root, c) or x.startswith("%s/" % under(root, c)) for x in changed)]
    prose = [clip(c) for c in lost if " " in str(c) or not isinstance(c, str)]
    return prose, [clip(c) for c in lost if clip(c) not in prose]


def dirty_text(root):
    """B14 rule 4: the carriers.json rows with `writer: hand` that git lists as changed; no file, no writer column or no git
    answer -> unknown, never none. The rows come from snapshot.carrier_rows, the one reader (AR-13, t-2135 F3)."""
    snapshot = HIO.tool_module("snapshot")  # lazily, like checklist(); the one import helper (t-2140 F2)
    rows, error = snapshot.carrier_rows(root)
    if rows is None:  # t-2135 N6: absent or malformed, carrier_rows' own reason
        return "dirty hand files: unknown -- %s" % ("no carriers.json (B7)" if error == snapshot.ABSENT else clip(error))
    try:
        hand = [r["carrier"] for r in rows if r["writer"] == "hand"]
    except (KeyError, TypeError):
        return "dirty hand files: unknown -- no writer column in carriers.json (B7)"
    # t-2135 F2: git status on a pathspec that matches nothing exits 0 with no output, so a prose carrier would read `none`
    # a name is asked about, prose too, even when nothing stands there: git tells a deletion
    paths = [c for c in hand if isinstance(c, str) and (under(root, c) or os.path.exists(os.path.join(root, c)))]
    # t-2135 R2: under status.showUntrackedFiles=no an untracked hand file printed nothing and read `none`; the flag pins the view
    # -z: no name comes quoted; without renames each entry is one name
    out, why = git_out(root, "--literal-pathspecs", "status", "--short", "-z", "--no-renames", "--untracked-files=normal",
                       "--", *paths) if paths else ("", None)
    if out is None:
        return "dirty hand files: unknown (%s)" % why
    changed = [x[3:] for x in out.split("\0") if x]
    dirty = two_names([clip(x) for x in changed])
    # a new project has no forge/specs yet: a path that neither stands nor is in git's list is told as that, never `none`
    prose, absent = gone(root, hand, paths, changed)
    notes = [why + ", ".join(names) for why, names in (("unknown -- carrier is no path: ", prose), ("unknown -- not there: ", absent)) if names]
    if notes:
        return "dirty hand files: " + "; ".join(([dirty] if dirty else []) + notes)
    return "dirty hand files: " + (dirty or "none")


def remove_tree(root, b):
    """B17 (e) (4): ignored paths counted (git deletes them with the folder), `git worktree remove` WITHOUT force, then
    `git branch -d`; git's refusal keeps everything it covers and is printed. Returns the row text after the path. L-50: under
    status.showUntrackedFiles=no `worktree remove` deleted an untracked file and the ignored count read 0: both pin the view."""
    st, why = git_out(b["worktree"], "status", "--porcelain", "--ignored", "--untracked-files=normal")
    if st is None:
        return "state unknown: ignored paths not counted (%s)" % why
    ignored = sum(x.startswith("!!") for x in st.splitlines())
    held = HIO.tool_module("journal").nested_tree(root, b["worktree"], GIT_WAIT_S)
    if held:
        return clip(held, 200)
    r, why = git_run(root, "-c", "status.showUntrackedFiles=normal", "worktree", "remove", b["worktree"])
    if r is None or r.returncode:
        return "uncommitted paths or locked (git refused: %s)" % clip(why or (r.stderr.strip().split("\n") + [""])[0])
    kept, _ = git_run(root, "branch", "-d", branch_of(b))
    return "removed|%s%s" % ((" (%d ignored paths deleted)" % ignored) if ignored else "",
                             "" if kept is not None and kept.returncode == 0 else "\nbranch kept: %s (git refused -d)" % clip(branch_of(b)))


def task_tag(why):
    """B14 rule 5 (t-2135 F8, N2): the task state a row names, from a tree_state() reason (None: closed and merged).
    open@<s> is already the reason; a git failure is past the merge-base check, so a closed task; any other unknown is
    `task unknown`. Applied to the reason the row prints, the re-read's when there is one."""
    if why is None or why.startswith("state unknown: git failed"):
        return "; task closed"
    if why.startswith("task open@"):
        return ""
    return "; task unknown" if why.startswith(("state unknown", "folder gone")) else "; task closed"


def sweep_row(root, b, view, reread, sweeping, source, why):
    """One worktree row from why = tree_state(...): then (on a sweeping startup) the re-read of (1) and (2) and the removal."""
    tag = task_tag(why)  # from tree_state only: remove_tree's own `state unknown: ...` is a closed task's removal failing
    if why is None and not sweeping:
        why = "removable (not swept: %s)" % source
    elif why is None:
        again = tree_state(root, b, reread())  # (2b) a change keeps the worktree
        why, tag = ("changed since read: %s" % again, task_tag(again)) if again else (remove_tree(root, b), tag)
    # a path loses its head, not its end: five long paths printed as one, told apart only by the end
    path = b.get("worktree", "?")
    path = "..." + path[-60:] if len(path) > 60 else path
    name = "%s (%s)" % (clip(path), clip(branch_of(b) or "detached"))
    if why.startswith("removed|"):
        first, _, rest = why[8:].partition("\n")
        return "- removed: %s%s%s%s" % (name, first, tag, "\n" + rest if rest else "")
    return "- %s -- %s%s" % (name, why, tag)


def can_sweep(root, source):
    """(sweeping, note line): startup only, from the main checkout only, judged by the one rule (L-50). t-2135 R5: a
    path compare with block 0 read the main repo under its 8.3 name as a linked worktree; unknown is told, never swept."""
    if source != "startup":
        return False, ""
    kind, why = linked_kind(root)
    if kind == "unknown":
        return False, "worktrees: not swept -- not judged: %s" % clip(why)
    return (True, "") if kind == "main" else (False, "worktrees: not swept -- this session runs in a linked worktree")


def worktrees_text(root, source, wt, view, reread):
    """(full rows, rows cut): each linked worktree judged; on a startup from the main checkout the removable ones are removed
    LAST in the hook, under an OS lock taken without waiting, inside the budget (B17 (e))."""
    blocks, why = wt
    if blocks is None:
        # t-2135 R3: why is git's stderr now, which can span lines (a dubious-ownership refusal): its first line, one line
        line = "worktrees: ? -- %s" % clip((str(why).splitlines() or [""])[0], 200)
        return line, line
    if len(blocks) < 2:
        return "worktrees: none linked", "worktrees: none linked"
    sweeping, extra = can_sweep(root, source)
    lock, why = take_sweep_lock(root) if sweeping else (None, "")
    if sweeping and lock is None:
        sweeping, extra = False, "worktrees: swept by another session now" if not why else "worktrees: not swept -- %s" % why
    rows, late = [], 0
    try:
        for n, b in enumerate(blocks[1:]):
            why = tree_state(root, b, view)  # once per worktree: a second merge-base would spend the budget again (F6 iii)
            if sweeping and why is None and not room():
                late, sweeping = len(blocks) - 1 - n, False
            rows.append(sweep_row(root, b, view, reread, sweeping, "start budget" if late else source, why))
    finally:
        if lock is not None:
            sys.modules["journal"].release_lock(lock)
    tail = [extra] if extra else ["worktrees: %d not swept -- start budget" % late] if late else []
    lead = "worktrees: %d linked" % len(rows)
    more = ["- and %d more" % (len(rows) - ROWS_MAX)] if len(rows) > ROWS_MAX else []
    return "\n".join([lead] + rows[:ROWS_MAX] + more + tail), "\n".join(["%s [cut: %d rows; git worktree list]" % (lead, len(rows))] + tail)


def take_sweep_lock(root):
    """(lock, why): why is "" when the lock is held by another session, else the reason it could not be tried. The OS lock
    `<git common dir>/forge-sweep.lock` without waiting (wait_s=0)."""
    common, why = git_out(root, "rev-parse", "--path-format=absolute", "--git-common-dir")
    journal = sys.modules.get("journal")
    if common is None or journal is None:
        return None, why or "journal.py not loaded"
    try:
        return journal.take_lock(os.path.join(common.strip(), "forge-sweep.lock"), 0), ""
    except OSError as exc:
        return None, "lock not opened: %s" % clip(exc)


def checklist(root):
    """The rows come from snapshot.carriers(), the one reader (t-2010 B2-4): one wording for absent and malformed."""
    snapshot = HIO.tool_module("snapshot")  # lazily, like journal in compose
    rows, error = snapshot.carriers(root)
    return "carriers checklist: " + error if error else "\n".join(["carriers checklist:"] + ["- " + r for r in rows])


def work_text(root):
    """B11 block: the work list line. A failing tool is a line, never a crash (B2's fallback is the caller's); the tool's
    own words (`no records yet`, `unreadable -- ...`) come through whatever its exit code."""
    if spent():
        return "work list: not collected: start budget"
    tool = os.path.join(root, "forge", "tools", "worklist.py")
    if not os.path.exists(tool):
        return ""
    try:
        r = subprocess.run([sys.executable, "-B", tool, "--root", root, "line"], capture_output=True, text=True,
                           encoding="utf-8", timeout=GIT_WAIT_S * 2)
    except (OSError, subprocess.SubprocessError) as exc:
        return "work list: unknown -- %s" % exc
    first = (r.stdout.strip().splitlines() or [""])[0]
    return first[:200] if first.startswith("work list:") else "work list: unknown -- %s" % clip((r.stderr or r.stdout).strip() or "no output")


REFUSED = ("refused here: a journal, take or id-issuing add (worklist.py, words.py) without a session id; an id given to words.py add; a dispatch with an invented task id; a change to a record "
           "another session holds (door --take-over); single-writer tools whose root is a linked worktree; in the main checkout: "
           "stash, reset --hard, checkout or restore of . or a directory, clean on a dirty tree (door: byte copy or commit first); "
           "switch or checkout of a branch (door: your linked worktree); add -A, add or commit of . or a directory, a commit "
           "without paths (door: name your files); a push of a local/ ref or of local-only history, or of a history holding an old "
           "forge root (door: the pre-push line names it)")  # B14 rule 5 (+ card B19): fixed text, printed on every source, never cut


# t-9658: pointers with when each is needed, so a cut list never leaves the reader without the way to it. Fixed text,
# never cut; the owner/repo in the CI line is a placeholder the reader fills (no network call at start).
WHERE = "\n".join((
    "where to look (what: command or path -- when):",
    "open tasks, RESULT PENDING: python -B forge/tools/journal.py open -- before any dispatch or accept",
    "next work: python -B forge/tools/worklist.py list -- choosing the next work",
    "owner words: python -B forge/tools/words.py, memory.py find --ru --en -- before leaning on 'the owner decided', a new idea, a spec",
    "snapshot: logs/journal/snapshots/ (newest by name) -- after a compaction",
    "worktrees, neighbours: git worktree list -- before writing in the main checkout",
    "end-of-session carriers: forge/carriers.json -- on a session-end trigger",
    "CI: gh api repos/<owner>/<repo>/actions/runs -- on a PR and on main; no PR: a draft PR; conflict: merge main in; by hand: gh workflow run [forge-]ci.yml --ref <b>",
    "landing: git merge <ref>; on a stop: git merge --abort, remove the cause it names, merge again -- a neighbour's branch"))

# L-462WAS: three retros of 08..15.12 found these roads by trial on a cloud host. One row per host signal (AR-1): the environment
# variable, the value that marks the host (compared stripped and lower-case), the host's road to attach another repository.
# forge/tools/cloud_start.sh reads the same signal: change both
CLOUD_HOSTS = (("CLAUDE_CODE_REMOTE", "true", "the add_repo tool (it may be deferred: load it by name first)"),)
CLOUD_ROADS = ("another branch's stores, read only: git fetch origin <branch>; git show origin/<branch>:<path>; own records: "
               "commit on your branch, the holder lands it by git merge <ref> (forge/COORDINATOR.md, Parallel writers)")
CLOUD_CUT = "[cut: roads; CLOUD_HOSTS, CLOUD_ROADS in forge/hooks/session_start.py]"  # render level 5, the LAST cut (review F1)
# the one line a fresh cloud session acts on, so it stands in the cut form too
CLOUD_START = "cloud start: bash forge/tools/cloud_start.sh (unshallow, Python 3.12 for the local gates), then read forge/CLOUD.md"


def beside(root):
    """(names, "") of the git repositories beside this main checkout, lower-case (a folder of root's parent holding `.git`, root
    itself excluded), or (None, why): a linked worktree, a git failure, an unlistable parent (L-462WAS: never `not attached` on doubt)."""
    kind, why = linked_kind(root)
    if kind != "main":
        return None, "linked worktree" if kind == "linked" else clip(why)
    here = os.path.abspath(root)
    parent = os.path.dirname(here)
    try:
        names = os.listdir(parent)
    except OSError as exc:
        return None, clip(exc)
    return {n.lower() for n in names if os.path.join(parent, n) != here and os.path.exists(os.path.join(parent, n, ".git"))}, ""


def repos_text(root, cloud, rows):
    """L-462WAS, ruling Q4(a): the repositories of the key other_repos on every host; on a cloud host each with its state beside
    this checkout, by folder name, case-insensitive: `attached`, `not attached` or `unknown -- <why>`. Off the cloud, or with
    no row, no call."""
    if not rows:
        return ""
    names, why = beside(root) if cloud else (None, "")
    shown = []
    for row in rows[:ROWS_MAX]:
        state = "unknown -- " + why
        if names is not None:
            state = "attached" if row["repo"].rsplit("/", 1)[-1].lower() in names else "not attached"
        shown.append("%s (%s)%s" % (clip(row["repo"]), clip(row["note"]), ": " + state if cloud else ""))
    more = ", and %d more" % (len(rows) - ROWS_MAX) if len(rows) > ROWS_MAX else ""
    return "other repos: " + "; ".join(shown) + more


def project_lines(root, cloud):
    """(design, repos, data): the start lines read from the project data file, "" for a line left out. A key that cannot be
    read is said on its own line; project.py itself failing is said on both, and the start goes on."""
    try:
        values, faults, data = HIO.project_keys(root, ("product_design", "other_repos"))
    except Exception as exc:  # the start never fails
        why = "not judged: forge/tools/project.py: %s" % clip(exc, 200)
        return "product design: " + why, "other repos: " + why, ""
    path = values.get("product_design")
    design = "product design: %s -- before a product card" % clip(path, 200) if path else ""
    repos = repos_text(root, cloud, values.get("other_repos"))
    if "product_design" in faults:
        design = "product design: not judged: " + clip(faults["product_design"], 200)
    if "other_repos" in faults:
        repos = "other repos: not judged: " + clip(faults["other_repos"], 200)
    return design, repos, data


def cloud_text(environ):
    """L-462WAS: (full, cut) of the cloud block when a CLOUD_HOSTS row's variable holds its value (stripped, lower-case), else
    ("", ""). No git call, no network; render cuts it LAST (level 5); both forms hold CLOUD_START."""
    rows = [r for r in CLOUD_HOSTS if str(environ.get(r[0], "")).strip().lower() == r[1]]
    if not rows:
        return "", ""
    var, value, attach = rows[0]
    lead = "cloud host (%s=%s)" % (var, value)
    full = "%s: attach another repo read only with %s; it lands beside this checkout\n%s\n%s" % (lead, attach, CLOUD_ROADS, CLOUD_START)
    return full, lead + " " + CLOUD_CUT + "\n" + CLOUD_START


def cut_open(p):
    """t-9651: the marker says how many open tasks and RESULT PENDING went and the command that prints them, so a cut never reads as lost information."""
    n, pending = p.get("open_n", (None, None))
    if n is None:
        return "[cut: open list; python -B forge/tools/journal.py open]"
    return "[cut: open list: %d open, %d RESULT PENDING; python -B forge/tools/journal.py open]" % (n, pending)


def cut_work(text):
    """t-9651: the work list line starts with its counts; the marker keeps them (clipped) and names the command. Board answers
    keep a line of their own: the list command prints none of them."""
    marker = "[cut: work list: %s; python -B forge/tools/worklist.py list]" % text[len("work list:"):].strip()[:50]
    answers = re.search(r"; (board answers (?:on \d+ cards?|unknown))", text)
    if answers:
        marker += "\n[cut: %s; python -B forge/tools/worklist.py view --for owner]" % answers.group(1)
    return marker


def cut_checklist(text):
    """t-9651: the checklist is the carriers.json rows; the marker gives their count and the file."""
    return "[cut: checklist, %d rows; forge/carriers.json]" % max(0, text.count("\n"))


def render(p, cut):
    """p: the parts dict; cut = how many cuttable pieces go, in order: -1 none, 0 the merged-branches and cards lines (L-438PKP, first: F9), 1 the open list, 2 the work list line, 3 the checklist, 4 the
    process and worktree rows and the neighbours with the dirty hand files (the checklist goes before them), 5 the cloud block to its cut form (L-462WAS), 6 the project data
    lines together (LAST: only a text still past the cap, as with keys said `not judged`). Never cut: the refusals line, the calibration line (after the facts), the session line,
    the linked-worktree line. Stable lines first, volatile last (the module docstring says why)."""
    check = (cut_checklist(p["check"]) if cut >= 3 else p["check"]) if p["check"] else ""
    work = (cut_work(p["work"]) if cut >= 2 else p["work"]) if p["work"] else ""
    facts = "now: %s | last: %s | snapshot: %s | open: %s" % (p["now"], p["last"], p["snap"],
                                                             cut_open(p) if cut >= 1 else p["open"])
    old, wt = (p["old"][1], p["wt"][1]) if cut >= 4 else (p["old"][0], p["wt"][0])
    nb = p.get("nb", ("", ""))[cut >= 4]
    mb, cc = p.get("mb", ("", ""))[cut >= 0], p.get("cc", ("", ""))[cut >= 0]
    cloud = p.get("cloud", ("", ""))[cut >= 5]
    project = [p.get("design"), p.get("repos"), p.get("data")]
    if cut >= 6 and any(project):
        project = ["[cut: product design, other repos; forge/project/project.json]"]
    return "\n".join(x for x in (p.get("warn"), p["boot"], p["hooks"], REFUSED, check, facts, p.get("cal"), p.get("arch"), p.get("sid"), work, p["git"], old, wt,
                                 p.get("lw"), mb, cc, nb, WHERE, *project, cloud, p["field"]) if x)


def enc(text):
    """The one encoder: UTF-8 with replacement, so a lone surrogate costs a `?`, never the whole start text (t-2106 F1)."""
    return text.encode("utf-8", "replace")


def emitted(text):
    """The bytes that leave the hook: the text and the one `\\n` emit() adds (t-2010 B2-5)."""
    return len(enc(text + "\n"))


def fit(p):
    """The whole text, then with the two L-438PKP lines in their cut forms, then without the open list, then without the checklist too. Then the cloud block to its cut form (L-462WAS), last the project data lines. A valid UTF-8 BOOT is never cut;
    a non-UTF-8 one (p["bad"]) is cut last, to the cap, with a marker line (t-2010 B2-6)."""
    if p.get("bad") is not None:
        p = dict(p, boot=bad_boot(p["bad"], CAP))
    for cut in range(-1, 7):
        text = render(p, cut)
        if emitted(text) <= CAP:
            return text
    if p.get("bad") is None:
        return text
    n = CAP
    while True:
        text = render(dict(p, boot=bad_boot(p["bad"], n)), 6)
        if emitted(text) <= CAP or n <= 0:
            return text
        n -= max(1, emitted(text) - CAP)


def git_run(root, *args):
    """(CompletedProcess, None) of one git command in root whatever its exit code, or (None, why): absent, slower than
    GIT_WAIT_S or past the start budget. Never a fetch; read as UTF-8 with replacement."""
    if spent():
        return None, "not collected: start budget"
    try:
        return subprocess.run(["git", "--no-optional-locks", *args], cwd=root, capture_output=True, encoding="utf-8", errors="replace",
                              timeout=GIT_WAIT_S), None
    except FileNotFoundError:
        return None, "git not found"
    except subprocess.TimeoutExpired:
        return None, "git slower than %d s" % GIT_WAIT_S
    except OSError as exc:
        return None, "git failed: %s" % clip(exc)


def git_out(root, *args):
    """(stdout, None) of one git command in root, or (None, why)."""
    r, why = git_run(root, *args)
    if r is None:
        return None, why
    return (None, "git exit %d" % r.returncode) if r.returncode else (r.stdout, None)


def main_sync(root):
    """Plan S10: how far the local `main` is from `origin/main` (refs are shared by worktrees), from the refs as they are --
    no fetch. A missing ref or a failing git is said as unknown, never an error (the hook exits 0 anyway)."""
    for ref in ("main", "origin/main"):
        got, why = git_out(root, "rev-parse", "--verify", "--quiet", ref + "^{commit}")
        if got is None and why != "git exit 1":
            return "main: ahead/behind unknown (%s)" % why
        if got is None:
            return "main: ahead/behind unknown (%s missing)" % ref
    got, why = git_out(root, "rev-list", "--left-right", "--count", "main...origin/main")
    nums = (got or "").split()
    if len(nums) != 2 or not all(n.isdigit() for n in nums):
        return "main: ahead/behind unknown (%s)" % (why or "unreadable git output")
    return "main: ahead %s, behind %s of origin/main (no fetch)" % tuple(nums)


def linked_kind(root):
    """(kind, why) of journal.linked_worktree in GIT_WAIT_S: the one rule (L-50) for block 6's line and the sweep (t-2135 R5)."""
    if spent():  # t-2135 N4: no git call starts past the budget
        return "unknown", "not collected: start budget"
    return HIO.tool_module("journal").linked_worktree(root, GIT_WAIT_S)  # broken: body's guard (G1, t-2141 N2)


def linked_line(root):
    """B14 edge (t-2135 F4, L-50): linked_kind, every source; a git failure is told, never main (S4)."""
    kind, why = linked_kind(root)
    if kind == "unknown":
        return "linked worktree: not judged: %s" % clip(why)
    return "this session runs in a linked worktree: single-writer tools refuse here" if kind == "linked" else ""


def tool_note(root, tool, label):
    """The one line of a tool's at_session_start, "" for none. Only run() reaches it, and only with no --root: a test's
    made-up root never reaches the owner's archive or token counts. The main checkout is told by its `.git` folder (a linked
    worktree holds a file): HIO.main_checkout asks git, 0.12 s measured of the 0.1 s the start may grow."""
    try:
        if not os.path.isdir(os.path.join(root, ".git")):
            return ""
        return HIO.tool_module(tool).at_session_start(root)
    except Exception as exc:  # the start never fails because of such a tool
        return "%s: not started: %s" % (label, clip(exc))


def archive_note(root):
    """L-76 R5, R6: the main checkout's session starts the transcript archiver detached and prints its one line, if any."""
    return tool_note(root, "archive", "archive")


def rules_text(root):  # L-631EVD: the boundary only when the section budget.py shows at the move is the page's last, else nothing is skipped
    own = "forge/project/COORDINATOR.md"  # the project's own role lines, named when the page is there
    tail = ", " + own if os.path.isfile(os.path.join(root, own)) else ""
    try:
        page = HIO.tool_module("dispatch")
        before = page.section(root, page.PAGE, page.FORM)[2]
        if before:
            return (', forge/COORDINATOR.md lines 1-%d, up to its last section "Dispatch form", which comes by itself at the first '
                    'dispatch.py new (Lead, Architect)' % before) + tail
    except Exception:  # the start never fails
        pass
    return ", forge/COORDINATOR.md (Lead, Architect)" + tail


def compose(root, source, warn="", sid=None, env_note="", arch=""):
    journal = HIO.tool_module("journal")  # lazily: a broken journal.py is a fallback line, not a crash at import
    loaded = journal.load(root)
    status, tasks, bad = journal.open_tasks(root, loaded)
    view, reread = (loaded[0], status, tasks), lambda: view_of(journal, root)
    boot, present, badtext = boot_block(root)
    rules = rules_text(root)  # plan S6: workers get no SessionStart; the Lead's rules file is named here
    now_read = "re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md"  # wl-21 (2)
    field = now_read + rules if present else now_read + " (not written yet, B1)" + rules
    now, now_s, wt = datetime.datetime.now().astimezone(), time.time(), worktree_blocks(root)
    sid = clip(sid) if isinstance(sid, str) and sid else None
    listed = read_list(root, loaded)  # once: the cards line and the neighbours' takes
    olines, (mb, cc) = journal.open_lines(loaded, tasks), mb_parts(root, listed)
    cloud = cloud_text(os.environ)
    design, repos, data = project_lines(root, bool(cloud[0]))
    return fit({"warn": warn, "boot": boot, "bad": badtext, "field": field, "hooks": hooks_text(root) + "; " + driver_text(root),
                "check": checklist(root) if source == "compact" else "",
                "now": now_text(now), "last": last_text(loaded[0], loaded[2]), "snap": newest_snapshot(root, now),
                "cal": calibration_text(loaded[0], loaded[1], loaded[2], now), "arch": arch,
                "open": open_text(status, olines, bad), "open_n": (len(olines), sum("RESULT PENDING" in t for t in olines)), "git": main_sync(root), "old": old_text(root, now_s, wt),
                "work": work_text(root), "sid": "session: " + (sid or "unknown -- no session id in the hook input") + env_note,
                "lw": linked_line(root), "mb": mb, "cc": cc,
                "nb": nb_parts(root, loaded[0], tasks, sid, now, status, bad, listed),
                "design": design, "repos": repos, "data": data, "cloud": cloud,
                "wt": worktrees_text(root, source, wt, view, reread)})  # LAST: the sweep removes things (B17 (e))


def reset_coordinator_mark(root, value, source):
    """wl-21: a compaction or clear forgets what the session read, so budget.py's COORDINATOR reminder may fire once more. The
    state file is budget.py's: its one function writes it (A22). Never raises: nothing to reset is a session without a sidecar."""
    if source not in ("compact", "clear"):
        return
    try:
        import budget  # noqa: E402 -- lazily: a broken budget.py loses the reset, never the start text
        budget.clear_marks(root, (value or {}).get("session_id"), ("coord_read", "coord_told", "unmeasured", "nousage", "hung_orphans", "form_told"))
    except Exception:  # noqa: BLE001 -- the start text matters more than a reminder
        pass


def emit(text):
    """The text and one newline through the one writer (deadline, bytes: Windows' text layer would break the cap count). True when written."""
    return HIO.write_output(text + "\n")


def not_checked(why):
    """B17 (a), t-1973 F9: the ONE fallback text of this hook."""
    return "session_start not checked: %s; read forge/BOOT.md and forge/COORDINATOR.md by hand" % clip(why)


def write_session_env(session_id):
    """B2 Delivers SESSION ID (t-2135 F5): `export FORGE_SESSION=<id>` into the harness's per-session env file (CLAUDE_ENV_FILE,
    estimate: the card names it, the Lead's live K4 measures). Returns "" or one note ` (FORGE_SESSION not written: <why>)`;
    an id that is not journal.SESSION_RE is never written."""
    journal = HIO.tool_module("journal")  # needs no earlier call to put forge/tools on the path (t-2141 N2)
    if not isinstance(session_id, str) or not journal.SESSION_RE.fullmatch(session_id):
        return " (FORGE_SESSION not written: no valid session id)"
    path = os.environ.get("CLAUDE_ENV_FILE")
    if not path:
        return " (FORGE_SESSION not written: no CLAUDE_ENV_FILE)"
    try:
        with open(path, "a", encoding="utf-8", newline="\n") as fh:
            fh.write("export FORGE_SESSION=%s\n" % session_id)
    except OSError as exc:
        return " (FORGE_SESSION not written: %s)" % clip(exc)
    return ""


def body(value, note, root, limits_note="", arch=""):
    source = value.get("source") if value else None
    if source not in ("startup", "resume", "clear", "compact"):
        source = "startup"
    try:  # no readable payload: the facts still print as on startup, with the line first (B2 edge, t-1973 F1)
        reset_coordinator_mark(root, value, source)  # before the write: a stuck pipe ends the hook below
        env_note = write_session_env((value or {}).get("session_id"))
        if not emit(compose(root, source, "\n".join(x for x in (limits_note, not_checked(note) if value is None else "") if x),
                            (value or {}).get("session_id"), env_note, arch)):
            os._exit(0)  # the daemon thread still holds stdout, a normal exit would wait on it (t-2124 F1)
    except Exception as exc:  # noqa: BLE001 -- the hook never blocks or delays work (K1)
        print(not_checked(exc))
        HIO.journal(root, "hook_failed", "session_start", (value or {}).get("session_id"), "role:main session_start: %r" % exc)
    return 0


def run(argv):
    global T0
    T0 = time.monotonic()  # t-2106 F3: before the stdin read, so the card's 40 s bound holds from the hook's start
    root = os.path.dirname(os.path.dirname(HERE))
    if argv[:1] == ["--root"] and len(argv) == 2:
        root = argv[1]
    note = apply_limits()
    notes = () if argv else (archive_note(root), tool_note(root, "spend_share", "spend"))  # the harness passes no --root
    arch = "\n".join(x for x in notes if x)
    return HIO.guard(lambda v, n: body(v, n, root, note, arch), "warn", "json")


if __name__ == "__main__":
    sys.exit(run(sys.argv[1:]))
