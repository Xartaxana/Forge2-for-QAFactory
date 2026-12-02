# card: C1-4
"""Print a dispatch's header lines checked, or check a header already written (cards C1-4, B5).

dispatch.py [--root D] new --role R [--task T] --given P... --owns P... --non-goals X --handoff X --edges X --dod CMD
                           --siblings X [--test X] [--session S] [--seed-from D] [--worktree-base D] [--card C] [--carry-skip R]
                                                        issue the id (no --task), check the header and the owns, write one
                                                        `prepare` line; exit 0 only when check passes and the line is written
dispatch.py [--root D] check <file | ->                 one line `missing: <name>` per absent line; else ok

owns: repo-relative, or absolute inside the root or inside a linked worktree of its repository; the line stores them repo-relative
(held_by compares them across worktrees); --worktree-base D prints them in the header as D/<issued id>/<path> (t-2133 F1: the id
is issued from the main checkout, then the worktree is added there).
Exit: 0 ok, 1 something missing or repeated, an owns path outside the root and its worktrees or held by another prepared task
(B14, D-4: a refusal writes nothing), 2 unknown role, a newline in a value, no session id or a file that cannot be read. Lines inside fences or after > are no header lines.
Card B18 (d) paths: a given word that is absolute or holds a slash must exist (a given keeps its whole text when that exists, else its
first word is judged; URLs and prose with no slash print `not a path, not checked`), an owns path must exist or end ` (new)`; more
than 200 path entries is a refusal. (e) held owns: a path inside another open task's owns refuses `new`; a path last written by a closed task whose
branch w/<task> is not in main only prints `note: ... (closed, not in main)` naming the latest such task, never a refusal; open dispatches with no owns print `held owns: <n> open dispatches
carry no owns`. (f) the `duties:` line is printed by `new`; a header without it is `missing: duties`.
`check` gates nothing. The caps line reads forge/caps.json (card B5), a JSON array of rows with role,
tokens_warn, tokens_stop, wall_warn_s, wall_stop_s; absent, malformed or with no worker row -> `caps: missing`; a role
without its row -> the strictest worker row and a note (reader: hooks/budget.py; not loadable -> `caps: missing` naming it).
"""
import argparse
import importlib.util
import os
import re
import subprocess
import sys

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import journal  # noqa: E402 -- one lock, one writer, one state reader

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
ROLES = ("scout", "builder", "critic", "designer")
NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test", "carry", "duties")
PATHS = ("given", "owns")
CAP = 200  # card B18 (d): path entries judged per dispatch; more is a refusal with a door, never a false ok
NEW = re.compile(r"\s+\(new\)$")  # an owns path that does not exist yet is marked so
# card B18 (f), H35/H40: told at every dispatch, never hooked or counted
DUTIES = ("one verification run after your last edit, its output in your hand-back; you never run journal.py with accept or "
          "reject -- your verdict goes in your handoff")
HEAD = re.compile(r"^(%s):(.*)$" % "|".join(re.escape(n) for n in NAMES))
TICKS = re.compile(r"`[^`\n]+`")
WIDE = 2  # whole test files in one pytest run (no -k, no ::) that make it wide; t-9167 ran 2 for 807 s
PYTEST = re.compile(r"\bpytest\b([^;&|]*)")
TAIL = "`.,;:)]"  # trailing set of the word and of its cut, written once (t-9118 W3: `C:/x/spec.md;#h` was refused)
KEY = re.compile(r"^[A-Za-z0-9_-]+:(\s|$)")  # a drive path (C:/x) has a slash after its colon, so it is no key


BUDGET = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "hooks", "budget.py")


def caps_line(root, role):
    """The caps line is budget.py's (card B5, t-2027 F10): the hook and the header print one text from one reader and one
    usability test (t-2032 N3). The hook is loaded by path (its dependency on hio.py rides along), so dispatch.py never imports
    the hook at import time; a hook that cannot be loaded, for any reason (a SyntaxError included), names itself (t-2032 N6)."""
    try:
        spec = importlib.util.spec_from_file_location("forge_hooks_budget", BUDGET)
        mod = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(mod)
        # the key stays `caps:` (check parses it); the value says `limits` so it is not read as usage (t-2110)
        return mod.caps_line(root, role).replace("limits:", "caps: limits", 1)
    except Exception:  # noqa: BLE001 -- the header is printed either way, the cause named
        return "caps: missing -- forge/hooks/budget.py not loadable (B5)"


def worktrees(root):
    """root and every linked worktree of its repository (git worktree list); a root outside a repository has only itself.
    Any other git failure says `worktrees not read: <why>` (t-2133 N4: an unknown is never a silent narrowing to the root)."""
    blocks, why = journal.worktree_blocks(root)  # the one reader of the list (L-50)
    if blocks is None and journal.NO_REPO not in why:
        print("worktrees not read: %s" % why)
    return [root] + [b["worktree"].strip() for b in blocks or [] if "worktree" in b]


def rel_owns(bases, path):
    """An owns path in its repo-relative form (forward slashes): given relative, or absolute inside one of bases; else None.
    The longest base wins: a worktree nested inside the root is its own base, not a root subfolder (t-2133 N3)."""
    if not os.path.isabs(path):
        q = os.path.normpath(path).replace(os.sep, "/")
        return None if q == ".." or q.startswith("../") else q
    base = max((b for b in bases if inside(b, path)), key=lambda b: len(os.path.abspath(b)), default=None)
    return None if base is None else os.path.relpath(path, base).replace(os.sep, "/")


def inside(root, path):
    if not os.path.isabs(path):
        return False
    try:
        r, q = os.path.normcase(os.path.abspath(root)), os.path.normcase(os.path.abspath(path))
        return os.path.commonpath([r, q]) == r
    except ValueError:
        return False


FENCE = re.compile(r"^\s*(`{3,}|~{3,})(.*)$")  # a fence marker, indented or not


def parse(text):
    """Return ({name: (inline value, [path lines])}, [repeated names]). Fenced and > quoted lines are no header lines
    (R11-f); the first of a repeated name stays; a key-shaped line ends a path block, any other line joins it."""
    out, rep, cur, fence = {}, [], None, None
    for ln in text.splitlines():
        f = FENCE.match(ln)
        if fence is None and f:
            fence = f.group(1)
            continue
        if fence is not None:
            # closed only by its own character, at least as long, nothing after it (review t-1947, N1); an unclosed
            # fence leaves the rest unread: a missing line is reported, never a false ok
            if f and f.group(1)[0] == fence[0] and len(f.group(1)) >= len(fence) and not f.group(2).strip():
                fence = None
            continue
        if ln.startswith(">"):
            continue
        m = HEAD.match(ln)
        if m:
            cur = m.group(1)
            if cur in out:
                rep.append(cur)
                cur = None
            else:
                out[cur] = (m.group(2).strip(), [])
        elif KEY.match(ln):
            cur = None
        elif cur in PATHS and ln.strip():
            out[cur][1].append(ln.strip())
    return out, rep


def carry_problems(v, root):
    """B15: `carry: <card> -- <row ids> | none | skipped: <reason>`; the row ids must stand in a ledger (a hand-typed id is no id)."""
    if re.fullmatch(r"skipped -- \S.*", v):  # a builder dispatch with no card (a class fix, a records task): the Lead's word alone
        return []
    m = re.fullmatch(r"(\S+) -- (none|skipped: \S.*|[A-Z]{2,3}-\d+(?:, [A-Z]{2,3}-\d+)*)", v)
    if not m:
        return ["carry: not `<card> -- <row ids> | none | skipped: <reason>`"]
    ids = re.findall(r"[A-Z]{2,3}-\d+", m.group(2))
    if not ids:
        return []
    try:
        import carry
        known = {c[0] for _, L in carry.ledgers(root) for _, _, c in L["rows"]}
    except Exception as e:  # noqa: BLE001 -- a ledger that cannot be read is named, never passed
        return ["carry: ledgers unreadable: %s" % e]
    return ["carry: row id %s is in no ledger" % i for i in ids if i not in known]


def entries(h, n):
    return ([h[n][0]] if h[n][0] else []) + h[n][1]


def entry(raw):
    """(text, new) of one given/owns entry: the whole text, unwrapped from the ONE pair of backticks `new` puts round every entry
    that holds a space (t-9118 F1: the card's K4 example `C:/x/spec.md -- the frame` was judged as a path and refused); new = the
    entry ends with ` (new)`, outside or inside the pair, which the text never carries. A given takes its first word in judge()."""
    t, n1 = NEW.subn("", raw.strip())
    if len(t) > 1 and t[0] == t[-1] == "`":
        t = t[1:-1]
    t, n2 = NEW.subn("", t)
    return t, bool(n1 or n2)


def problems(n, h, role, bases, root):
    """The problem lines of header name n (empty when it is fine); bases: worktrees(root), read once by the caller (t-2133 N4);
    root: the ledgers the `carry:` row ids are judged against (card B15)."""
    if n not in h:
        return ["missing: " + n] if n not in ("test", "carry") or role == "builder" else []
    v, paths = h[n]
    if n == "carry":
        return carry_problems(v, root)
    if n not in PATHS:
        return value_problems(n, v)
    paths = entries(h, n)
    bad = ["missing: owns"] if n == "owns" and role == "builder" and not paths else []
    paths = [entry(p)[0] for p in paths]
    return bad + ["owns path not inside the root or a linked worktree of it: %s" % p for p in paths
                  if n == "owns" and "://" not in p and rel_owns(bases, p) is None]


def value_problems(n, v):
    """The problem line of a one-line name (empty value; a DoD with no backticked command). Taken out of problems at the
    B15/B18 merge seam (t-2123): the two cards' branches together passed complexity 15."""
    if not v or (n == "DoD" and not TICKS.search(v)):
        return ["missing: %s" % n + (" (no backticked command)" if n == "DoD" and v else "")]
    return []


def reach(h, root, bases):
    """(notes, bad) of card B18 (d): a given word that is absolute or holds a slash must exist, an owns path must exist or be marked
    (new); the owns path is judged under root (a worktree is cut from it). Past CAP entries nothing is judged: a refusal."""
    es = [(n, raw) for n in PATHS if n in h for raw in entries(h, n)]
    if len(es) > CAP:
        return [], ["paths not checked: %d over %d -- own the directory, or split the dispatch" % (len(es), CAP)]
    notes, bad = [], []
    for n, raw in es:
        r = judge(n, raw, root, bases)
        if r:
            (notes if r[0] else bad).append(r[1])
    return notes, bad


def candidate(t):
    """The path a given names when its whole text is no path: a leading backticked span's inner text (card (d) `as its backticked
    text`; t-9118 N2: `` `C:/x/journal.py` -- the writer `` was judged with its ticks), else the first word; trailing `,;:` go
    (N3: `factory/RULES.md;` of s-2119h was refused while the file exists). Only trailing: `C:/x` keeps its drive colon. The first
    word also loses wrapping ticks, `(` `[` and the trailing `.,;:)]` of refs.py words_of (N7: `(C:/x/spec.md)` and the
    hand-written `` `C:/x/y` and `z` ``, whose outer ticks entry() takes for one pair, were refused while the file exists).
    Returns (word, cut): the span and the word strip one set (t-9118 W2: `` `(C:/x/spec.md)` x `` was refused), and the cut at
    `::` or `#` as words_of does is written once (the rule files prescribe `path::symbol` givens; s-9118j was refused).
    Known limit (review r6 W4): a file whose own name ends in a character of TAIL cannot be given with a cut -- give it uncut."""
    m = TICKS.match(t)
    w = (m.group(0)[1:-1] if m else (t.split() or [""])[0]).lstrip("`([").rstrip(TAIL)
    return w, re.split(r"::|#", w)[0].rstrip(TAIL)


def judge(n, raw, root, bases):
    """(is_note, line) for one entry, or None when it is fine. A given keeps its whole text when that exists under root, else its
    first whitespace-free word is the candidate (prose after a path is allowed); an owns entry keeps its whole text. Readings in
    one order, the first that exists wins: the whole text, the word uncut (t-9118 W1: a file named `h#a.md` before prose), the
    word cut at `::` or `#` -- and the cut passes only as a FILE (N9: `C:/x/dir#gone.md` passed on the folder `dir`); a missing
    given is named by its uncut word."""
    p, new = entry(raw)
    w = c = p
    if n == "given" and not os.path.exists(os.path.join(root, p)):
        w, c = candidate(p)
    if "://" in c or (n == "given" and not (os.path.isabs(c) or "/" in c or "\\" in c)):
        return True, "not a path, not checked: %s" % raw
    if n == "given":
        return None if os.path.exists(os.path.join(root, w)) or os.path.isfile(os.path.join(root, c)) else \
            (False, "given missing: %s -- write the absolute path, or prose without a slash" % w)
    rel = rel_owns(bases, p)
    if not new and rel is not None and not os.path.exists(os.path.join(root, rel)):
        return False, "owns missing: %s (mark it (new))" % p
    return None


def check(text, root, bases=None):
    h, rep = parse(text)
    role = h.get("role", ("", []))[0]
    if role and role not in ROLES:
        print("unknown role %r; roles: %s" % (role, ", ".join(ROLES)))
        return 2
    bases = worktrees(root) if bases is None else bases
    bad = ["repeated: " + n for n in rep]
    for n in NAMES:
        bad += problems(n, h, role, bases, root)
    notes, gone = reach(h, root, bases)
    bad += gone
    print("\n".join(notes + bad + ([] if bad else ["ok"])))
    return 1 if bad else 0


def carry_line(a):
    """The `carry:` line of a dispatch (card B15), printed by carry.py rows --card; never typed. A refusal comes back as its
    own text (no `carry:` prefix) and `new` exits 1; the Lead's informed pass is --carry-skip."""
    if not a.card:
        return "carry: skipped -- %s" % a.carry_skip if a.carry_skip else None
    if a.carry_skip:
        return "carry: %s -- skipped: %s" % (a.card, a.carry_skip)
    r = subprocess.run([sys.executable, "-B", os.path.join(os.path.dirname(os.path.abspath(__file__)), "carry.py"), "--root",
                        a.root, "rows", "--card", a.card], capture_output=True)
    return (r.stdout + r.stderr).decode("utf-8", "replace").strip() or "carry: %s refused" % a.card


def related(p, q):
    """Equal, inside or containing, by path components (t-1974 F3 (ii): forge/tools2/x.py is not inside forge/tools); ` (new)` stripped."""
    p, q = (os.path.normcase(os.path.normpath(NEW.sub("", x.strip().strip("`")))).split(os.sep) for x in (p, q))
    n = min(len(p), len(q))
    return p[:n] == q[:n]


def in_main(root, task):
    """True when branch w/<task> is held back (exists, not an ancestor of main), False when it is free (absent, or in main), else the
    reason text (`held owns not judged: git failed: <first line>`), said inside a closed task's note. `rev-list <branch> ^main` prints a commit exactly when merge-base --is-ancestor would say no, and git_text hides
    exit codes. A root with no repository has no branch (as journal.linked_worktree reads it)."""
    ref = "refs/heads/w/%s" % task
    out, why = journal.git_text(root, ["rev-parse", "--verify", "-q", ref])
    if out is None:
        return False if journal.NO_REPO in why or why == "git exit 1" else "held owns not judged: git failed: %s" % (why.splitlines() or [""])[0]
    if not out.strip():
        return False
    out, why = journal.git_text(root, ["rev-list", "-n1", ref, "^refs/heads/main"])
    return bool(out.strip()) if out is not None else "held owns not judged: git failed: %s" % (why.splitlines() or [""])[0]


def collect(entries, task):
    """(live, closed) owns of the tasks other than `task`, {task: [owns]}: live = every prepare line since its last close (t-2133 N1),
    closed = closed by accept or reject; an owns field that is not a list, while its task is open, is the refusal text (an unknown never reads as free; a closed task's unknown blocks nobody)."""
    live, closed, bad = {}, {}, set()
    for e in entries:
        o = e[4] or {}
        t = o.get("task")
        if not t or t == task:
            continue
        if o.get("event") in journal.CLOSING:
            if t in live:  # t-9118 N1: a path once written stays noted until w/<t> is in main, whatever a later prepare owns
                closed[t] = closed.pop(t, []) + live.pop(t)  # re-inserted: the dict order is the order of the close lines
                bad.discard(t)  # an unknown of a finished task blocks nobody
        elif o.get("event") == "prepare":
            q = o.get("owns", [])
            if not isinstance(q, list) or not all(isinstance(x, str) for x in q):
                bad.add(t)
                q = []
            live[t] = live.get(t, []) + q
    return "held owns not judged: journal incomplete" if bad else (live, closed)


def judge_held(groups, owns, root):
    """The refusal line for the first path of owns held by a task of groups ((state, {task: owns}) pairs), else None; a path of a closed
    task whose branch w/<task> is not in main prints one note naming the latest such task (B18 (e)), never a refusal."""
    door = " -- return or accept %s if it is dead or done (B14 rule 6), or narrow your owns"
    note = None
    for state, group in groups:
        for t, qs in group.items():
            p = next((NEW.sub("", x) for x in owns for q in qs if related(x, q)), None)
            held = p is not None and (state == "open" or in_main(root, t))
            if held and state == "open":
                return "held: %s by %s (open)%s" % (p, t, door % t)
            note = "note: %s was last written by %s (closed, %s): its branch w/%s may hold newer bytes than main" % (
                p, t, held if isinstance(held, str) else "not in main", t) if held else note  # a git unknown is said, never a refusal
    print(note) if note else None  # the owner's word of 01.12.2026: a finished task's files are free; the latest closed one is named
    return None


def held_by(entries, task, owns, root):
    """The refusal line for the first path of owns held by ANOTHER task, else None (collect, judge_held); an owns field that is not
    a list, while its task is open, is `not judged`. Open dispatches with no owns hold nothing, said once (card B18 (e) edge, t-9118 F7)."""
    got = collect(entries, task)
    if isinstance(got, str):
        return got
    live, closed = got
    bare = sum(1 for qs in live.values() if not qs)
    if bare:
        print("held owns: %d open dispatches carry no owns" % bare)
    return judge_held((("open", live), ("closed", closed)), owns, root)


def refusal(a):
    """The text refusing the flags of `new` before the journal is touched (exit 2), else None."""
    if a.role not in ROLES:
        return "unknown role %r; roles: %s" % (a.role, ", ".join(ROLES))
    flags = {"task": a.task, "non-goals": a.non_goals, "handoff": a.handoff, "edges": a.edges, "dod": a.dod,
             "siblings": a.siblings, "test": a.test, "worktree-base": a.worktree_base}
    for f, v in list(flags.items()) + [("given", " ".join(a.given)), ("owns", " ".join(a.owns))]:
        if v and re.search(r"[\r\n]", v):
            return "--%s holds a newline; a one-line value takes none" % f
    try:
        journal.session_id(a.session)
        journal.main_root(a.root)
    except journal.Refused as exc:
        return str(exc)
    return None


def header(a, task, owns, dod, carry):
    rows = ["task: %s" % task, "role: %s" % a.role, caps_line(a.root, a.role)]
    for n, paths in (("given", a.given), ("owns", owns)):
        rows += ["%s:" % n] + ["`%s`" % q if " " in q else q for q in paths]
    rows += ["non-goals: %s" % (a.non_goals or ""), "handoff: %s" % (a.handoff or ""), "edges: %s" % (a.edges or ""),
             "DoD: %s" % (dod or ""), "siblings: %s" % (a.siblings or "")]
    if a.test or a.role == "builder":
        rows.append("test: %s" % (a.test or ""))
    if carry:
        rows.append(carry)
    rows.append("duties: " + DUTIES)
    return "\n".join(rows) + "\n"


def owns_forms(a, task, bases):
    """(rels, shown) of the owns flags: repo-relative as stored, and as the header prints them (under --worktree-base when given)."""
    got = [rel_owns(bases, p) for p in a.owns]
    rels = [g or p for g, p in zip(got, a.owns)]  # an unresolvable path stays as given: check names it
    base = (a.worktree_base or "").rstrip("/\\").replace("\\", "/")
    return rels, ["%s/%s/%s" % (base, task, g) if base and g else r for g, r in zip(got, rels)]


def clash_of(loaded, task, rels, root):
    """The held-owns verdict of `new` (prepared's held block): None when free, else the refusal text."""
    if not loaded[2]:
        print("held owns: no journal")  # nothing can hold a path
        return None
    return "held owns not judged: journal incomplete" if loaded[1] else held_by(loaded[0], task, rels, root)


def wide(text):
    """L-95 item 1: one warning per pytest run in a backticked span of text that is wide: no path, a directory or WIDE whole files."""
    out = []
    for run in [r for span in TICKS.findall(text or "") for r in PYTEST.findall(span.strip("`"))]:
        words = [w.strip("\"'").replace("\\", "/") for w in run.split()]
        files = [w for w in words if re.search(r"\.py($|::)", w)]
        dirs = [w for w in words if not w.startswith("-") and w not in files and ("/" in w or w in (".", ".."))]
        whole = [f for f in files if "::" not in f]
        many = len(whole) >= WIDE and not any(w.startswith("-k") for w in words)
        why = "a directory" if dirs else "no path" if not files else "%d whole files" % len(whole) if many else ""
        out += ["warning: wide test run (%s): `pytest%s` -- narrow it by -k, :: or fewer files (CLAUDE.md Worker duties); "
                "nothing is refused" % (why, run.rstrip())] if why else []
    return out


def prepared(a, loaded, carry):
    """Run under the journal lock: issue the id, print the header, check it and the owns; write the `prepare` line on success."""
    if loaded[1]:
        print("judged on an incomplete journal: %s" % "; ".join(loaded[1]))
    try:
        task, extra = (a.task, {}) if a.task else journal.issue(a.root, a.seed_from, loaded)
    except journal.Refused as exc:
        print(exc)
        return 2
    dod = a.dod
    if dod and not TICKS.search(dod):
        dod = "`%s`" % dod
    bases = worktrees(a.root)
    rels, shown = owns_forms(a, task, bases)
    print(header(a, task, shown, dod, carry), end="")
    if a.role == "builder":
        for line in wide("%s %s" % (dod or "", a.test or "")):
            print(line)
    code = check(header(a, task, rels, dod, carry), a.root, bases)  # one git worktree list per new (t-2133 N4)
    clash = clash_of(loaded, task, rels, a.root)
    if clash:
        print(clash)
    if code or clash:
        return code or 1
    ns = argparse.Namespace(root=a.root, event="prepare", note="prepared: %s %s" % (a.role, task), task=a.task, by="lead",
                            session=a.session, role=a.role, owns=rels, dod=dod)
    return journal.write(ns, held=True, issued=(task, extra))


def new(a):
    why = refusal(a)
    if why:
        print(why)
        return 2
    carry = carry_line(a)  # card B15: produced, or refused, before the journal is touched (D-4: a refusal writes nothing)
    if carry and not carry.startswith("carry:"):
        print(carry)
        return 1
    lock = os.path.join(journal.jdir(a.root), ".lock")
    os.makedirs(os.path.dirname(lock), exist_ok=True)
    fd = journal.take_lock(lock)  # one lock from the id to the line: two requests for one area cannot both win (D-4)
    if fd is None:
        print("journal busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))
        return 1
    try:
        return prepared(a, journal.load(a.root), carry)
    finally:
        journal.release_lock(fd)


def main(argv=None):
    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    p.add_argument("--root", default=ROOT)
    sub = p.add_subparsers(dest="cmd", required=True)
    n = sub.add_parser("new")
    n.add_argument("--role", required=True)
    for f in ("task", "non-goals", "handoff", "edges", "dod", "siblings", "test"):
        n.add_argument("--" + f, dest=f.replace("-", "_"))
    n.add_argument("--session")
    n.add_argument("--seed-from")
    n.add_argument("--worktree-base")
    n.add_argument("--card")
    n.add_argument("--carry-skip")
    for f in PATHS:
        n.add_argument("--" + f, nargs="*", default=[])
    c = sub.add_parser("check")
    c.add_argument("file")
    a = p.parse_args(argv)
    if a.cmd == "new":
        return new(a)
    try:
        text = sys.stdin.buffer.read() if a.file == "-" else open(a.file, "rb").read()
    except OSError:
        print("cannot read %s" % a.file)
        return 2
    return check(text.decode("utf-8", "replace"), a.root)


if __name__ == "__main__":
    sys.stdout.reconfigure(encoding="utf-8")
    sys.exit(main())
