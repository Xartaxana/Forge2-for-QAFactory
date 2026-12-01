# card: C1-4
"""Print a dispatch's header lines checked, or check a header already written (cards C1-4, B5).

dispatch.py [--root D] new --role R [--task T] --given P... --owns P... --non-goals X --handoff X --edges X --dod CMD
                           --siblings X [--test X] [--session S] [--seed-from D] [--worktree-base D]
                                                        issue the id (no --task), check the header and the owns, write one
                                                        `prepare` line; exit 0 only when check passes and the line is written
dispatch.py [--root D] check <file | ->                 one line `missing: <name>` per absent line; else ok

owns: repo-relative, or absolute inside the root or inside a linked worktree of its repository; the line stores them repo-relative
(held_by compares them across worktrees); --worktree-base D prints them in the header as D/<issued id>/<path> (t-2133 F1: the id
is issued from the main checkout, then the worktree is added there).
Exit: 0 ok, 1 something missing or repeated, an owns path outside the root and its worktrees or held by another prepared task
(B14, D-4: a refusal writes nothing), 2 unknown role, a newline in a value, no session id or a file that cannot be read. Lines inside fences or after > are no header lines.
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
NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test")
PATHS = ("given", "owns")
HEAD = re.compile(r"^(%s):(.*)$" % "|".join(re.escape(n) for n in NAMES))
TICKS = re.compile(r"`[^`\n]+`")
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
    try:
        r = subprocess.run(["git", "-C", root, "worktree", "list", "--porcelain"], capture_output=True, text=True, timeout=30)
    except (OSError, subprocess.SubprocessError) as exc:
        print("worktrees not read: %s" % exc)
        return [root]
    if r.returncode:
        if "not a git repository" not in r.stderr:
            print("worktrees not read: %s" % r.stderr.strip()[:200])
        return [root]
    return [root] + [ln[9:].strip() for ln in r.stdout.splitlines() if ln.startswith("worktree ")]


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


def problems(n, h, role, bases):
    """The problem lines of header name n (empty when it is fine); bases: worktrees(root), read once by the caller (t-2133 N4)."""
    if n not in h:
        return ["missing: " + n] if n != "test" or role == "builder" else []
    v, paths = h[n]
    if n not in PATHS:
        if not v or (n == "DoD" and not TICKS.search(v)):
            return ["missing: %s" % n + (" (no backticked command)" if n == "DoD" and v else "")]
        return []
    bad = []
    paths = ([v] if v else []) + paths
    if n == "owns" and role == "builder" and not paths:
        bad.append("missing: owns")
    paths = [p[1:-1] if len(p) > 1 and p[0] == p[-1] == "`" else p for p in paths]
    return bad + ["owns path not inside the root or a linked worktree of it: %s" % p for p in paths
                  if n == "owns" and rel_owns(bases, p) is None]


def check(text, root, bases=None):
    h, rep = parse(text)
    role = h.get("role", ("", []))[0]
    if role and role not in ROLES:
        print("unknown role %r; roles: %s" % (role, ", ".join(ROLES)))
        return 2
    bases = worktrees(root) if bases is None else bases
    bad = ["repeated: " + n for n in rep]
    for n in NAMES:
        bad += problems(n, h, role, bases)
    print("\n".join(bad) if bad else "ok")
    return 1 if bad else 0


def related(p, q):
    p, q = (os.path.normcase(os.path.normpath(x.strip("`"))) for x in (p, q))
    return p == q or p.startswith(q + os.sep) or q.startswith(p + os.sep)


def held_by(entries, task, owns):
    """`<other task>@<session>` of the first prepared or open task holding a path related to owns, else None. A live task holds
    the owns of every prepare line since its last close (t-2133 N1: a critic re-prepare under the builder's id kept only its own)."""
    live, held = journal.states(entries), {}
    for e in entries:
        o = e[4] or {}
        t = o.get("task")
        if not t or t == task:
            continue
        if o.get("event") in journal.CLOSING:
            held.pop(t, None)
        elif o.get("event") == "prepare" and isinstance(o.get("owns"), list):
            held[t] = (held.get(t, ([], ""))[0] + o["owns"], e[1][:-6])
    return next(("%s@%s (%s)" % (t, s, q) for t, (qs, s) in held.items() if live.get(t) for q in qs
                 if any(related(p, q) for p in owns)), None)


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


def header(a, task, owns, dod):
    rows = ["task: %s" % task, "role: %s" % a.role, caps_line(a.root, a.role)]
    for n, paths in (("given", a.given), ("owns", owns)):
        rows += ["%s:" % n] + ["`%s`" % q if " " in q else q for q in paths]
    rows += ["non-goals: %s" % (a.non_goals or ""), "handoff: %s" % (a.handoff or ""), "edges: %s" % (a.edges or ""),
             "DoD: %s" % (dod or ""), "siblings: %s" % (a.siblings or "")]
    if a.test or a.role == "builder":
        rows.append("test: %s" % (a.test or ""))
    return "\n".join(rows) + "\n"


def prepared(a, loaded):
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
    got = [rel_owns(bases, p) for p in a.owns]
    rels = [g or p for g, p in zip(got, a.owns)]  # an unresolvable path stays as given: check names it
    base = (a.worktree_base or "").rstrip("/\\").replace("\\", "/")
    text = header(a, task, ["%s/%s/%s" % (base, task, g) if base and g else r for g, r in zip(got, rels)], dod)
    print(text, end="")
    code = check(header(a, task, rels, dod), a.root, bases)  # one git worktree list per new (t-2133 N4)
    clash = held_by(loaded[0], task, rels)
    if clash:
        print("owns held: %s" % clash)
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
    lock = os.path.join(journal.jdir(a.root), ".lock")
    os.makedirs(os.path.dirname(lock), exist_ok=True)
    fd = journal.take_lock(lock)  # one lock from the id to the line: two requests for one area cannot both win (D-4)
    if fd is None:
        print("journal busy: %s held for over %d s, nothing written" % (lock, journal.LOCK_WAIT_S))
        return 1
    try:
        return prepared(a, journal.load(a.root))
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
