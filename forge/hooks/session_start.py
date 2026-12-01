# card: B2
# hook: SessionStart
"""SessionStart hook (cards B2, B17 (c) (d) start facts): prints what to re-read at a session start and after a compaction.
It prints only, exit 0.

session_start.py [--root D]   D defaults to this repository. Input: the event JSON on stdin, field `source`
(startup|resume|clear|compact); empty, broken or unknown -> as startup.
Order -- stable lines first, volatile ones last (owner's word 27.11.2026: the start text must not break the prompt cache; it
is written once per session, and a stable head keeps the longest prefix byte-equal between sessions):
(1) forge/BOOT.md on every source; (2) the imperative line `re-read now: ...`, always, printed LAST (wl-21); (3) `hooks: harness <w> of <n> wired[ (...)]; git:
hooksPath <ok|wrong: v|unset>, <t> of <m> tracked executable` (B17 (c)); (4) the carriers checklist on compact; then the volatile
lines: (5) `now: <date weekday HH:MM offset> | last: <ts> <event> <task> by <by> | snapshot: <newest> (<age> old) | open: <ids>`;
(6) `main: ahead <a>, behind <b> of origin/main (no fetch)` or `main: ahead/behind unknown (<why>)` (S10); (7) `old processes:
<k> started from this tree, older than 7200 s[: <pid> <age> <parent gone|parent <pid>> <head>; ...]` (B17 (d), advice: code
stops nothing); (8) `worktrees:` each linked worktree judged; on `startup` from the main checkout the closed, merged, clean ones are removed
LAST, under an OS lock, inside the start budget (B17 (e)); other sources only read;
(8b) B14 block (6), after the worktrees: the linked-worktree line (journal.linked_worktree: linked, or `not judged: <why>`),
`neighbours: ...` (the other journal files with no session_end, or `unknown`; they replace block (4)'s previous-session line,
B14 rule 5) and `dirty hand files: ...`; the refusals line `refused here: ...` stands after `hooks`, and
the `session: <id>` line after the facts, both never cut; every source writes FORGE_SESSION into CLAUDE_ENV_FILE;
(10) `work list: ...` (card B11, one line from forge/tools/worklist.py `line`,
printed on every source, placed after the facts, absent when the tool is absent). Every call shares START_BUDGET_S; a call past it prints `not collected: start budget`.
Any error, or no readable payload -> the line `session_start not checked: <why>; read forge/BOOT.md and forge/COORDINATOR.md by
hand` (B17 (a), t-1973 F9; the facts still print as on startup). Limits come from forge/hooks/limits.json (missing -> defaults
and the line `limits.json missing: defaults`). COORDINATOR is named, not printed (wl-21); on compact and clear the budget.py
reminder mark is cleared.
Cap 6144 emitted bytes: the open list is cut first, then the work list line, then the checklist, then the process and worktree rows
and the neighbours with the dirty hand files (`[cut: neighbours, dirty hand files]`), each with a `[cut: <what>]` marker; a valid UTF-8 BOOT never; a non-UTF-8 BOOT last, to the cap, then a marker line: `shown with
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

CAP = 6144
OPEN_MAX = 10
GIT_WAIT_S = HIO.DEFAULTS["git_timeout_s"]  # the defaults stand once, in _io.py (limits.json overrides them in apply_limits)
START_BUDGET_S = HIO.DEFAULTS["start_budget_s"]  # B17 (c): every call of this hook shares it, counted from the hook's start
OLD_PROCESS_S = HIO.DEFAULTS["old_process_s"]  # B17 (d): strictly older is listed
ROWS_MAX = HIO.DEFAULTS["rows_max"]
PROCESS_LIST_TIMEOUT_S = HIO.DEFAULTS["process_list_timeout_s"]
CUT = 64  # FH-4107: one cut for every outside value (journal fields, command heads, paths)
CMD_MAX = 65536  # FH-5131
CLOCK = time.monotonic  # the one clock of the budget (tests inject it)
T0 = None  # set by run() before the stdin read (t-2106 F3): the budget counts from the hook's start
UTC = datetime.timezone.utc
STAMP = re.compile(r"^(\d{8}T\d{6}Z)")
HOOK_MARK = re.compile(r"#\s*hook:\s*(\w+)$")
HOOK_CMD = re.compile(r'python(?:\s+-B)?\s+"\$CLAUDE_PROJECT_DIR/(forge/hooks/[\w.-]+\.py)"$')
NT_DATE = re.compile(r"/Date\((-?\d+)\)/")
PS_NT = ("[Console]::OutputEncoding=[Text.Encoding]::UTF8; Get-CimInstance Win32_Process | "
         "Select-Object ProcessId,ParentProcessId,CreationDate,CommandLine | ConvertTo-Json -Compress")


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


def clip(value, cut=CUT):
    """An outside value on one line: control characters as \\uXXXX, cut at `cut` characters (FH-4107)."""
    return "".join(c if c.isprintable() else "\\u%04x" % ord(c) for c in str(value))[:cut]


def age(seconds):
    m = max(0, int(seconds)) // 60
    return "%dm" % m if m < 60 else "%dh%02dm" % divmod(m, 60) if m < 1440 else "%dd%02dh" % (m // 1440, m % 1440 // 60)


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
    """FH-4111: the local clock with the weekday, so a session never trusts a narrated time; minutes, no seconds."""
    z = now.strftime("%z")
    return now.strftime("%Y-%m-%d %a %H:%M ") + z[:3] + ":" + z[3:]


def last_text(entries, found):
    """FH-4115: ts, event, task and agent of the journal's last parsed line; an unparsable tail says (incomplete)."""
    if not found:
        return "? -- no journal"
    parsed = [e for e in entries if e[4]]
    if not parsed:
        return "no journal lines" + (" (incomplete)" if entries else "")
    o = parsed[-1][4]
    tail = " (incomplete)" if parsed[-1] is not entries[-1] else ""
    return "%s %s %s by %s" % tuple(clip(o.get(k) or "-") for k in ("ts", "event", "task", "by")) + tail


def harness_hooks(root):
    """{forge/hooks/<file>: event} of the files whose first 3 lines carry `hook: <Event>`: the files are the list (FH-2009)."""
    want = {}
    for p in sorted(glob.glob(os.path.join(root, "forge", "hooks", "*.py"))):
        with open(p, encoding="utf-8", errors="replace") as fh:
            for line in [fh.readline() for _ in range(3)]:
                m = HOOK_MARK.match(line.strip())
                if m:
                    want["forge/hooks/" + os.path.basename(p)] = m.group(1)
    return want


def harness_text(root, want):
    """FH-2029, FH-2033, FH-2034: wired = .claude/settings.json names the file under its event; a missing file is broken,
    a command in no legal form unparsed, never guessed."""
    path = os.path.join(root, ".claude", "settings.json")
    if not os.path.isfile(path):
        return "harness 0 of %d wired (no settings.json)" % len(want)
    try:
        with open(path, encoding="utf-8") as fh:
            events = json.load(fh).get("hooks", {})  # a non-object `hooks` raises below: `?`, never read as empty
        wired, broken, unparsed = set(), 0, 0
        for event, h in [(e, h) for e, groups in events.items() for g in groups for h in g.get("hooks") or []]:  # F5: flat
            m = HOOK_CMD.match(str(h.get("command", "")).strip())
            if not m:
                unparsed += 1
            elif not os.path.isfile(os.path.join(root, m.group(1))):
                broken += 1
            else:
                wired.add((m.group(1), event))
    except (OSError, ValueError, AttributeError, TypeError):
        return "harness ?"
    miss = [clip("%s@%s" % (os.path.basename(f), e)) for f, e in sorted(want.items()) if (f, e) not in wired]
    notes = (["not wired: " + ", ".join(miss)] if miss else []) + (["%d broken" % broken] if broken else []) + \
        (["%d unparsed" % unparsed] if unparsed else [])
    return "harness %d of %d wired" % (len(want) - len(miss), len(want)) + "".join(" (%s)" % n for n in notes)


def git_hooks_text(root):
    """FH-2030, FH-2032, FH-2035: core.hooksPath resolves to forge/hooks/git of the main checkout; every extensionless file
    there is tracked with mode 100755. A relative hooksPath is resolved as git does: against the top of the work tree of `root`
    (git rev-parse --show-toplevel), so from a linked worktree whose hooks are not main's the line reads `wrong: <value>`
    (card B17 (c); t-2108 N1); the files are counted in the main checkout. A git call that
    fails is `?` with its reason, never a zero (AR-27, AR-28; t-2106 F2)."""
    if spent():  # no git call starts past the budget (t-2135 N4)
        return "? (not collected: start budget)"
    main, why = HIO.main_checkout(root, GIT_WAIT_S)  # t-2140: not dirname(common dir), wrong for --separate-git-dir
    if main is None:
        return "? (%s)" % why
    val, why = git_out(main, "config", "--get", "core.hooksPath")
    if val is None:
        hp = "unset" if why == "git exit 1" else "? (%s)" % why
    else:
        top, why = git_out(root, "rev-parse", "--show-toplevel")
        if top is None:
            hp = "? (%s)" % why
        else:
            same = os.path.normcase(os.path.normpath(os.path.join(top.strip(), val.strip()))) == \
                os.path.normcase(os.path.normpath(os.path.join(main, "forge", "hooks", "git")))
            hp = "ok" if same else "wrong: " + clip(val.strip())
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
    if not os.path.isdir(os.path.join(root, "forge", "hooks")):
        return "hooks: none in the repo yet (C1-5)"
    return "hooks: %s; git: %s" % (harness_text(root, harness_hooks(root)), git_hooks_text(root))


def parse_nt(text):
    data = json.loads(text)
    data = [data] if isinstance(data, dict) else data
    if not isinstance(data, list):
        raise ValueError("not a list")
    out = []
    for d in data:
        d = d if isinstance(d, dict) else {}
        m, pid, ppid = NT_DATE.match(str(d.get("CreationDate") or "")), d.get("ProcessId"), d.get("ParentProcessId")
        ok = m and isinstance(pid, int) and isinstance(ppid, int)
        out.append((pid, ppid, int(m.group(1)) / 1000.0, d.get("CommandLine") or "") if ok else None)
    return out


def parse_ps(text, now_s):
    out = []
    for line in (x for x in text.splitlines() if x.strip()):
        parts = line.split(None, 3)
        ok = len(parts) >= 3 and all(p.isdigit() for p in parts[:3])
        out.append((int(parts[0]), int(parts[1]), now_s - int(parts[2]), parts[3] if len(parts) > 3 else "") if ok else None)
    return out


def process_list(now_s):
    """(rows, unreadable, why): rows [(pid, ppid, created_s, command)] from ONE OS call (FH-5121), or None with why."""
    if spent():
        return None, 0, "not collected: start budget"
    if os.name == "nt":
        argv, kw = ["powershell", "-NoProfile", "-NonInteractive", "-Command", PS_NT], {"creationflags": 0x08000000}
    else:
        argv, kw = ["ps", "-eo", "pid=,ppid=,etimes=,args="], {}
    try:
        r = subprocess.run(argv, capture_output=True, timeout=PROCESS_LIST_TIMEOUT_S, **kw)
        text = r.stdout.decode("utf-8")
        raw = (parse_nt(text) if os.name == "nt" else parse_ps(text, now_s)) if text.strip() and not r.returncode else None
    except subprocess.TimeoutExpired:
        return None, 0, "process list slower than %d s" % PROCESS_LIST_TIMEOUT_S
    except (OSError, ValueError) as exc:
        return None, 0, "process list unreadable: %s" % clip(exc)
    if raw is None:
        return None, 0, "process list exit %d, %d bytes" % (r.returncode, len(r.stdout))
    rows = [x for x in raw if x]
    return (rows or None), len(raw) - len(rows), ("" if rows else "all rows unreadable")


def worktree_blocks(root):
    """(blocks, why): journal.worktree_blocks, the one reader (L-50), ONCE per run and shared (t-2106 F4); block 0 is the main one."""
    if spent():
        return None, "not collected: start budget"
    import journal  # noqa: E402 -- compose put forge/tools on the path and loaded it
    return journal.worktree_blocks(root, GIT_WAIT_S)


def tree_roots(root, blocks):
    """The main root and every worktree path (t-1973 F7 (d)); git failing -> the main root only, marked."""
    paths = [b["worktree"] for b in blocks or [] if "worktree" in b]
    return [root] + paths, "" if blocks is not None else " (worktree roots not read)"


def from_tree(command, roots):
    """A root followed by a separator, a quote, whitespace or the end, case-insensitive in `/` form: `...-old` is not it."""
    c = command[:CMD_MAX].replace("\\", "/").lower()
    return any(re.search(re.escape(r.replace("\\", "/").rstrip("/").lower()) + r"(?=[/\"'\s]|$)", c) for r in roots)


def head(command):
    """The executable's basename plus its arguments, cut like every outside value (t-1973 F7 (c))."""
    c = command.strip()
    exe, rest = c[1:].partition('"')[::2] if c.startswith('"') else c.partition(" ")[::2]
    return clip((re.split(r"[/\\]", exe)[-1] + " " + rest.strip()).strip())


def ancestors(by):
    """This hook and its ancestors; a parent link counts only when the parent is older than the child (FH-5117, FH-5118)."""
    out, pid = set(), os.getpid()
    while pid in by and pid not in out:
        out.add(pid)
        parent = by.get(by[pid][1])
        pid = parent[0] if parent and parent[2] <= by[pid][2] else None
    return out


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

    def parent(r):  # FH-5127: absent, or created after the child (a reused pid) -> gone
        p = by.get(r[1])
        return "parent %d" % r[1] if p and p[2] <= r[2] else "parent gone"
    items = ["%d %s %s %s" % (r[0], age(now_s - r[2]), parent(r), head(r[3])) for r in old]
    more = " and %d more" % (len(items) - ROWS_MAX) if len(items) > ROWS_MAX else ""
    tail = (" (%d rows unreadable)" % unreadable if unreadable else "") + note
    lead = "old processes: %d started from this tree, older than %d s" % (len(old), OLD_PROCESS_S)
    if not items:
        return lead + tail, lead + tail
    return lead + ": " + "; ".join(items[:ROWS_MAX]) + more + tail, lead + " [cut: rows]" + tail


def view_of(journal, root):
    """(entries, status, tasks) of the journal as it is now: the first read and the re-read before a removal share it."""
    loaded = journal.load(root)
    status, tasks, _ = journal.open_tasks(root, loaded)
    return loaded[0], status, tasks


def branch_of(b):
    return b.get("branch", "").replace("refs/heads/", "", 1)


def tree_state(root, b, view):
    """B17 (e) conditions (0)-(2): None when the worktree may go (not prunable; branch w/<task>; task closed, journal ok; the
    tip an ancestor of refs/heads/main), else why it is kept. Whatever cannot be established is kept (FH-3100)."""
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
    r, why = git_run(root, "merge-base", "--is-ancestor", "refs/heads/" + branch, "refs/heads/main")
    if r is not None and r.returncode in (0, 1):
        return None if r.returncode == 0 else "branch not in main"
    return "state unknown: git failed: %s" % (why or clip(r.stderr.strip().split("\n")[0]))


def holders(entries):
    """{task: session}: the file stem of each task's last dispatch (B14 rule 5: the worktree rows and the neighbours)."""
    return {(e[4] or {}).get("task"): e[1][:-6] for e in entries if (e[4] or {}).get("event") == "dispatch"}


def recent(ts, now):
    """True when the journal timestamp is within 24 h; one that does not parse is old (the count line, never a neighbour)."""
    try:
        t = datetime.datetime.fromisoformat(ts.replace("Z", "+00:00"))
    except ValueError:
        return False
    return (now - t.replace(tzinfo=t.tzinfo or UTC)).total_seconds() <= 86400


def takes(root):
    """{session: [L-ids]} the work list holds in_work; None when the list cannot be read (`takes ?`, never `none`).
    AR-13: worklist.py's read_store is the one reader of forge/worklist.yaml (schema, required fields, conflict markers)."""
    try:
        import worklist  # noqa: E402 -- lazily, like journal: compose put forge/tools on the path
        data, error = worklist.read_store(root)
    except Exception:  # noqa: BLE001 -- a broken worklist.py is `takes ?`, never a crash of the start text
        return None
    if error:
        return None
    out = {}
    for r in (data or {}).get("records", []):
        if r.get("state") == "in_work":
            out.setdefault(r.get("by"), []).append(r["id"])
    return out


def neighbours(root, entries, tasks, sid, now, status="ok", bad=()):
    """B14 rule 5: (full, cut) text of the other journal files (git-hooks.jsonl never) with no session_end last: those with a
    line in the last 24 h as rows with their open tasks and takes, the older ones as one count. No journal, an unreadable
    file or one with no parsed line -> `neighbours: unknown` (AR-27: the Lead commits main-checkout paths only when this shows no live neighbour);
    unparsable lines -> the count plus `(incomplete)`."""
    cut = "[cut: neighbours, dirty hand files]"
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
    fresh, held, took = [s for s, e in live.items() if recent(e[0], now)], holders(entries), takes(root)
    rows = ["- %s last %s: open %s; takes %s" % (clip(s), clip(live[s][0]), ", ".join(clip(t) for t in tasks if held.get(t) == s) or "none",
            "?" if took is None else ", ".join(took.get(s, [])) or "none") for s in fresh]
    more = ["- and %d more" % (len(rows) - ROWS_MAX)] if len(rows) > ROWS_MAX else []
    old = ["older sessions without session_end: %d" % (len(live) - len(fresh))] if len(live) > len(fresh) else []
    head_ = "neighbours: %d live in the last 24 h%s" % (len(fresh), " (incomplete)" if status == "incomplete" else "")
    return "\n".join([head_] + rows[:ROWS_MAX] + more + old), cut


def nb_parts(root, entries, tasks, sid, now, status="ok", bad=()):
    """The neighbours and the dirty hand files as one piece: (full, cut marker)."""
    full, marker = neighbours(root, entries, tasks, sid, now, status, bad)
    return full + "\n" + dirty_text(root), marker


def dirty_text(root):
    """B14 rule 4: the carriers.json rows with `writer: hand` that git lists as changed; no file, no writer column or no git
    answer -> unknown, never none. The rows come from snapshot.carrier_rows, the one reader (AR-13, t-2135 F3)."""
    sys.path.insert(0, os.path.join(HERE, "..", "tools"))
    import snapshot  # noqa: E402 -- lazily, like checklist()
    rows, error = snapshot.carrier_rows(root)
    if rows is None:  # t-2135 N6: absent or malformed, carrier_rows' own reason
        return "dirty hand files: unknown -- %s" % ("no carriers.json (B7)" if error == snapshot.ABSENT else clip(error))
    try:
        hand = [r["carrier"] for r in rows if r["writer"] == "hand"]
    except (KeyError, TypeError):
        return "dirty hand files: unknown -- no writer column in carriers.json (B7)"
    # t-2135 F2: git status on a pathspec that matches nothing exits 0 with no output, so a prose carrier would read `none`
    paths = [c for c in hand if isinstance(c, str) and os.path.exists(os.path.join(root, c))]
    prose = [clip(c) for c in hand if c not in paths]
    # t-2135 R2: under status.showUntrackedFiles=no an untracked hand file printed nothing and read `none`; the flag pins the view
    out, why = git_out(root, "status", "--short", "--untracked-files=normal", "--", *paths) if paths else ("", None)
    if out is None:
        return "dirty hand files: unknown (%s)" % why
    dirty = ", ".join(clip(x[3:]) for x in out.splitlines())
    if prose:
        return "dirty hand files: " + "; ".join(([dirty] if dirty else []) + ["unknown -- carrier is no path: " + ", ".join(prose)])
    return "dirty hand files: " + (dirty or "none")


def remove_tree(root, b):
    """B17 (e) (4): ignored paths counted (git deletes them with the folder), `git worktree remove` WITHOUT force, then
    `git branch -d`; git's refusal keeps everything it covers and is printed. Returns the row text after the path. L-50: under
    status.showUntrackedFiles=no `worktree remove` deleted an untracked file and the ignored count read 0: both pin the view."""
    st, why = git_out(b["worktree"], "status", "--porcelain", "--ignored", "--untracked-files=normal")
    if st is None:
        return "state unknown: ignored paths not counted (%s)" % why
    ignored = sum(x.startswith("!!") for x in st.splitlines())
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
        again = tree_state(root, b, reread())  # (2b) FH-3109: a change keeps the worktree
        why, tag = ("changed since read: %s" % again, task_tag(again)) if again else (remove_tree(root, b), tag)
    name = "%s (%s)" % (clip(b.get("worktree", "?")), clip(branch_of(b) or "detached"))
    if why.startswith("removed|"):
        first, _, rest = why[8:].partition("\n")
        return "- removed: %s%s%s%s" % (name, first, tag, "\n" + rest if rest else "")
    return "- %s -- %s%s" % (name, why, tag)


def can_sweep(root, source):
    """(sweeping, note line): startup only, from the main checkout only (FH-3105), judged by the one rule (L-50). t-2135 R5: a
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
    return "\n".join([lead] + rows[:ROWS_MAX] + more + tail), "\n".join([lead + " [cut: rows]"] + tail)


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
    sys.path.insert(0, os.path.join(HERE, "..", "tools"))
    import snapshot  # noqa: E402 -- lazily, like journal in compose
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


REFUSED = ("refused here: a journal or take write without a session id; a dispatch with an invented task id; a change to a record "
           "another session holds (door --take-over); single-writer tools whose root is a linked worktree; in the main checkout: "
           "stash, reset --hard, checkout or restore of . or a directory, clean on a dirty tree (door: byte copy or commit first); "
           "switch or checkout of a branch (door: your linked worktree); add -A, add or commit of . or a directory, a commit "
           "without paths (door: name your files)")  # B14 rule 5: fixed text, printed on every source, never cut


def render(p, cut):
    """p: the parts dict; cut = how many cuttable pieces go, in order: 1 the open list, 2 the work list line, 3 the checklist, 4 the
    process and worktree rows and the neighbours with the dirty hand files (the checklist goes before them). Never cut: the refusals
    line, the session line, the linked-worktree line. Stable lines first, volatile last (the module docstring says why)."""
    check = ("[cut: checklist]" if cut >= 3 else p["check"]) if p["check"] else ""
    work = ("[cut: work list]" if cut >= 2 else p["work"]) if p["work"] else ""
    facts = "now: %s | last: %s | snapshot: %s | open: %s" % (p["now"], p["last"], p["snap"],
                                                             "[cut: open list]" if cut >= 1 else p["open"])
    old, wt = (p["old"][1], p["wt"][1]) if cut >= 4 else (p["old"][0], p["wt"][0])
    nb = p.get("nb", ("", ""))[cut >= 4]
    return "\n".join(x for x in (p.get("warn"), p["boot"], p["hooks"], REFUSED, check, facts, p.get("sid"), work, p["git"], old, wt,
                                 p.get("lw"), nb, p["field"]) if x)


def enc(text):
    """The one encoder: UTF-8 with replacement, so a lone surrogate costs a `?`, never the whole start text (t-2106 F1)."""
    return text.encode("utf-8", "replace")


def emitted(text):
    """The bytes that leave the hook: the text and the one `\\n` emit() adds (t-2010 B2-5)."""
    return len(enc(text + "\n"))


def fit(p):
    """The whole text, then without the open list, then without the checklist too. A valid UTF-8 BOOT is never cut;
    a non-UTF-8 one (p["bad"]) is cut last, to the cap, with a marker line (t-2010 B2-6)."""
    if p.get("bad") is not None:
        p = dict(p, boot=bad_boot(p["bad"], CAP))
    for cut in range(5):
        text = render(p, cut)
        if emitted(text) <= CAP:
            return text
    if p.get("bad") is None:
        return text
    n = CAP
    while True:
        text = render(dict(p, boot=bad_boot(p["bad"], n)), 4)
        if emitted(text) <= CAP or n <= 0:
            return text
        n -= max(1, emitted(text) - CAP)


def git_run(root, *args):
    """(CompletedProcess, None) of one git command in root whatever its exit code, or (None, why): absent, slower than
    GIT_WAIT_S or past the start budget. Never a fetch; read as UTF-8 with replacement (FH-2043)."""
    if spent():
        return None, "not collected: start budget"
    try:
        return subprocess.run(["git", *args], cwd=root, capture_output=True, encoding="utf-8", errors="replace",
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
    import journal  # noqa: E402 -- compose loaded it; a broken journal.py already fell to body's guard there (G1)
    return journal.linked_worktree(root, GIT_WAIT_S)


def linked_line(root):
    """B14 edge (t-2135 F4, L-50): linked_kind, every source; a git failure is told, never main (S4)."""
    kind, why = linked_kind(root)
    if kind == "unknown":
        return "linked worktree: not judged: %s" % clip(why)
    return "this session runs in a linked worktree: single-writer tools refuse here" if kind == "linked" else ""


def compose(root, source, warn="", sid=None, env_note=""):
    sys.path.insert(0, os.path.join(HERE, "..", "tools"))
    import journal  # noqa: E402 -- lazily: a broken journal.py is a fallback line, not a crash at import
    loaded = journal.load(root)
    status, tasks, bad = journal.open_tasks(root, loaded)
    view, reread = (loaded[0], status, tasks), lambda: view_of(journal, root)
    boot, present, badtext = boot_block(root)
    rules = ", forge/COORDINATOR.md (Lead, Architect)"  # plan S6: workers get no SessionStart; the Lead's rules file is named here
    now_read = "re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md"  # wl-21 (2)
    field = now_read + rules if present else now_read + " (not written yet, B1)" + rules
    now, now_s, wt = datetime.datetime.now().astimezone(), time.time(), worktree_blocks(root)
    sid = clip(sid) if isinstance(sid, str) and sid else None
    return fit({"warn": warn, "boot": boot, "bad": badtext, "field": field, "hooks": hooks_text(root),
                "check": checklist(root) if source == "compact" else "",
                "now": now_text(now), "last": last_text(loaded[0], loaded[2]), "snap": newest_snapshot(root, now),
                "open": open_text(status, journal.open_lines(loaded, tasks), bad), "git": main_sync(root), "old": old_text(root, now_s, wt),
                "work": work_text(root), "sid": "session: " + (sid or "unknown -- no session id in the hook input") + env_note,
                "lw": linked_line(root),
                "nb": nb_parts(root, loaded[0], tasks, sid, now, status, bad),
                "wt": worktrees_text(root, source, wt, view, reread)})  # LAST: the sweep removes things (B17 (e))


def reset_coordinator_mark(root, value, source):
    """wl-21: a compaction or clear forgets what the session read, so budget.py's COORDINATOR reminder may fire once more. The
    state file is budget.py's: its one function writes it (A22). Never raises: nothing to reset is a session without a sidecar."""
    if source not in ("compact", "clear"):
        return
    try:
        import budget  # noqa: E402 -- lazily: a broken budget.py loses the reset, never the start text
        budget.clear_marks(root, (value or {}).get("session_id"), ("coord_read", "coord_told"))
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
    import journal  # noqa: E402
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


def body(value, note, root, limits_note=""):
    source = value.get("source") if value else None
    if source not in ("startup", "resume", "clear", "compact"):
        source = "startup"
    try:  # no readable payload: the facts still print as on startup, with the line first (B2 edge, t-1973 F1)
        reset_coordinator_mark(root, value, source)  # before the write: a stuck pipe ends the hook below
        sys.path.insert(0, os.path.join(HERE, "..", "tools"))
        env_note = write_session_env((value or {}).get("session_id"))
        if not emit(compose(root, source, "\n".join(x for x in (limits_note, not_checked(note) if value is None else "") if x),
                            (value or {}).get("session_id"), env_note)):
            os._exit(0)  # FH-3038, FH-4110: the daemon thread still holds stdout, a normal exit would wait on it (t-2124 F1)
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
    return HIO.guard(lambda v, n: body(v, n, root, note), "warn", "json")


if __name__ == "__main__":
    sys.exit(run(sys.argv[1:]))
