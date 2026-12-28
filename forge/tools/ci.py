# card: C1-6
"""Run the one job list (forge/ci-jobs.json) locally; the workflow reads the same list through `matrix`.

ci.py [--list P] [--base R] [--head R] [--base-fallback REF] [--only ID[,ID|GROUP...]] [--local]   run built rows, one line per job
ci.py matrix [--base R] [--head R] [--base-fallback REF] [--github-output F]   one JSON object: count, include (entries), not_built
ci.py check [--base R] [--head R] [--base-fallback REF]   not_built only shrinks; a built row is not deleted
A row with "local": false is not run under --local, or when FORGE_CI_LOCAL is exactly 1 (pre-push sets it; --local passes it
to every job): one "not run here: <id>" line, no verdict; matrix and check ignore both.
A row with "in_dod": true is one a builder of the product names in the DoD (dispatch.py prints the ones it does not).
On Actions, a row with a `feed` is fed by its source row's one run; elsewhere each runs its own command. The feed's commands
also take {share} (its temporary folder), {module} (`run`: the source's module call) and {exit} (`command`: the source's exit).
Off Actions, run and check with no resolved base take the merge base of origin/main and the head, and print its "base: <sha>" line, or "base: none -- ..."
when it does not resolve; matrix never does.

Tokens {tests}, {base}, {head}, {range} are filled in the run path only ({tests}: the project data file's test folders); a token with no value is exit 3 (not judged here,
red on Actions). The one exception is the first commit: with no base and a HEAD (or --head) that has no parent, a row whose
command holds {base} prints `not judged: the first commit has no base` and ends with 0, and a feed whose commands hold {base} is
not taken. On the first push of the default branch, or a forced one whose old commit is not there, matrix writes `whole=1`, which the workflow hands a job as
FORGE_WHOLE_HISTORY: {range} is then the head alone, its whole history; {base} is unchanged. Exit: 0 green, 1 a job failed (or the list rules broke), 2 cannot judge (the list absent or
malformed, --only a word naming no built row or group, --head, or a given --base outside matrix, not a commit).
The job ids, group names and commands live in the list only; this file names none of them.
"""
import argparse
import json
import os
import re
import subprocess
import sys
import tempfile
import time

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
LIST_REL = "forge/ci-jobs.json"
FIELDS = {"id", "command", "card", "state"}
OPTIONAL = {"local", "runner", "group", "setup", "feed", "in_dod"}
FEED = {"row", "before", "run", "after", "command"}  # the keys of `feed`, which sits on the row that receives
MODULE = "python -B -m "  # what a source command starts with when `run` takes its {module}
SETUP = ("go", "pip")  # what a row's command may need on a runner; the workflow names these two and no job
STATES = ("built", "not_built")
ID_RE = re.compile(r"[a-z0-9_-]+")  # an id reaches $GITHUB_OUTPUT: no newline, no key injection
RETIRE_RE = re.compile(r"^retire-job: (\S+) -- (\S.*)$", re.M)
# the one door of every base check, here because ci.py imports the standard library alone (and project.py, late)
BASE_DOOR = ("door: against a base this branch does not hold (a --base you named, a pull request's), merge the base in (git fetch origin, "
             "then git merge origin/main), then push; a finding against a base the branch holds, or one that stays after the merge, is real")
DEFAULT_REF = "refs/remotes/origin/main"  # L-461WAS: a local run given none takes its merge base with the head; so does push_base


TESTS = "{tests}"
BARE = re.compile(r"[\w./-]+")  # a path that a shell takes as one word
FIRST_COMMIT = "echo not judged: the first commit has no base"  # the row's own words in the log: never read as a judged green
WHOLE = "FORGE_WHOLE_HISTORY"  # the workflow sets it from matrix's `whole` output, the one job that sees `before`


class Refuse(Exception):
    """The list cannot be judged: exit 2 with the message."""


def check_fields(r, i, where):
    if not isinstance(r, dict) or set(r) - OPTIONAL != FIELDS:
        raise Refuse("%s: row %d must hold exactly %s (and optionally local, runner, group, setup, feed, in_dod)" % (where, i, ", ".join(sorted(FIELDS))))
    if not isinstance(r.get("local", True), bool):
        raise Refuse("%s: row %s local must be a JSON boolean" % (where, r["id"]))
    if not isinstance(r.get("in_dod", False), bool):
        raise Refuse("%s: row %s in_dod must be a JSON boolean" % (where, r["id"]))
    if r.get("runner", "ubuntu-latest") not in ("ubuntu-latest", "windows-latest"):
        raise Refuse("%s: row %s has an unsupported runner" % (where, r["id"]))
    group, setup = r.get("group", "g"), r.get("setup", [])
    if not isinstance(group, str) or not ID_RE.fullmatch(group):
        raise Refuse("%s: row %s group must be a string matching [a-z0-9_-]+" % (where, r["id"]))
    if not isinstance(setup, list) or len(set(map(str, setup))) != len(setup) or not all(i in SETUP for i in setup):
        raise Refuse("%s: row %s setup must be a list of distinct items of %s" % (where, r["id"], ", ".join(SETUP)))


def check_groups(rows, where):
    """A group is a matrix entry id: never a row id (--only would be ambiguous), one runner for all its rows."""
    ids, runners = {r["id"] for r in rows}, {}
    for r in rows:
        g = r.get("group")
        if g in ids:
            raise Refuse("%s: row %s group %s is the id of a row" % (where, r["id"], g))
        if g and runners.setdefault(g, r.get("runner", "ubuntu-latest")) != r.get("runner", "ubuntu-latest"):
            raise Refuse("%s: row %s group %s holds rows of two runners" % (where, r["id"], g))


def check_feeds(rows, where):
    """The shape of each `feed`, and its source (check_source)."""
    above, taken = {}, set()
    for r in rows:
        if "feed" in r:
            f = r["feed"]
            if not isinstance(f, dict) or set(f) != FEED or not all(isinstance(v, str) and v.strip() for v in f.values()):
                raise Refuse("%s: row %s feed must hold exactly %s, each a non-empty string" % (where, r["id"], ", ".join(sorted(FEED))))
            check_source(r, above, taken, where)
            taken.add(f["row"])
        above[r["id"]] = r


def check_source(r, above, taken, where):
    """The source is a built row above the receiver, in its entry, feeding no other row."""
    src = above.get(r["feed"]["row"])
    fits = src and src["state"] == "built" and entry_of(src) == entry_of(r) and src["id"] not in taken
    lacks = fits and "{module}" in r["feed"]["run"] and not src["command"].startswith(MODULE)
    if not fits or lacks:
        raise Refuse("%s: row %s feed row %s must be a built row above it in the same group, fed to one row only%s"
                     % (where, r["id"], r["feed"]["row"], ", its command starting with %r" % MODULE if lacks else ""))


def parse_rows(text, where):
    try:
        rows = json.loads(text)
    except ValueError as exc:
        raise Refuse("%s: not valid JSON (%s)" % (where, exc))
    return judge_rows(rows, where)


def judge_rows(rows, where):
    if not isinstance(rows, list):
        raise Refuse("%s: must be one JSON array of rows" % where)
    seen = set()
    for i, r in enumerate(rows):
        check_fields(r, i, where)
        name = r["id"]
        if not isinstance(name, str) or not name:
            raise Refuse("%s: row %d has no id" % (where, i))
        if not ID_RE.fullmatch(name):
            raise Refuse("%s: row %d id %r must match [a-z0-9_-]+" % (where, i, name))
        if name in seen:
            raise Refuse("%s: duplicate id %s" % (where, name))
        seen.add(name)
        if r["state"] not in STATES:
            raise Refuse("%s: row %s has unknown state %r" % (where, name, r["state"]))
        if not isinstance(r["card"], str) or not r["card"].strip():
            raise Refuse("%s: row %s has no card (a non-empty string)" % (where, name))
        if not isinstance(r["command"], str):
            raise Refuse("%s: row %s command must be a string" % (where, name))
        if r["state"] == "built" and not r["command"].strip():
            raise Refuse("%s: row %s is built but holds no command" % (where, name))
    check_groups(rows, where)
    check_feeds(rows, where)
    return rows


def load(path):
    try:
        with open(path, encoding="utf-8") as fh:
            text = fh.read()
    except OSError:
        raise Refuse("%s: absent or unreadable" % path)
    except UnicodeDecodeError:
        raise Refuse("%s: not UTF-8" % path)
    return parse_rows(text, path)


def jobs(root=None, rev=None, brought_to=None):
    """The one job list, both halves joined and judged, in the tree or at a commit; None when the commit holds none."""
    import project  # late: ci.py loads where it stands alone
    at = rev + ":" if rev else ""
    try:
        rows = project.rows(root or ROOT, LIST_REL, rev, brought_to)
    except project.Broken as exc:
        raise Refuse(at + str(exc))
    return None if rows is None else judge_rows(rows, at + LIST_REL)


def tests_value(root):
    """The paths of the code rows with the word tests, as words of a command; "" when no row has it."""
    import project  # late, as in jobs
    try:
        found = project.paths(project.read(root, ("code",))["code"], "tests")
    except project.Broken as exc:
        raise Refuse(str(exc))
    for path in found:
        if set(path) & set('"$`%'):  # these expand inside double quotes, in sh or in cmd.exe
            raise Refuse("%s: %s cannot stand in a command" % (project.REL, path))
    return " ".join(p if BARE.fullmatch(p) else '"%s"' % p for p in found)


def git(*args, root=None):
    return subprocess.run(["git", "-C", root or ROOT] + list(args), capture_output=True)


def out_of(r):
    return r.stdout.decode("utf-8", "replace").strip() if r.returncode == 0 else ""


def commit_of(ref, root=None):
    """The commit sha of ref, or ''."""
    return out_of(git("rev-parse", "--verify", "-q", ref + "^{commit}", root=root))


def resolve_base(base, head, fallback):
    """The one base resolution. Returns (base or None, note or None, invalid).

    L-443PGG: on Actions a merge-base equal to the head (a v* tag, a release-branch birth, a dispatch on main: no usable
    base, head on main's history) gives the head's first parent, `<head>^1`; a root commit keeps no base.

    A base that is empty, all zeros or not a commit has no value, unless the fallback ref resolves: then the base is
    the merge-base of that ref and the head (HEAD when none). A merge-base equal to the head commit, none, or an
    unresolved ref gives no base (a fallback never yields an empty range and never invents a base).
    invalid: a base was given that is neither empty, zeros nor a commit, and no fallback rescued it.
    """
    given = bool(base) and set(base) != {"0"}
    if given and commit_of(base):
        return base, None, False
    if fallback and commit_of(fallback):
        sha = out_of(git("merge-base", fallback, head or "HEAD"))
        tip = commit_of(head or "HEAD")
        if sha and sha != tip:
            return sha, "base: %s (merge-base with %s)" % (sha, fallback), False
        parent = commit_of((head or "HEAD") + "^1") if sha and on_actions() else ""
        if parent:
            return parent, "base: %s (first parent of the head)" % parent, False
        return None, None, False
    return None, None, given


def whole_history(base, fallback):
    """True on a push of the default branch that names no commit it goes on from: the first one (an all-zero `before`), or a
    forced one whose old commit is not in the clone. No earlier run is known to have judged what lies under its tip. What the runner does not tell (event, ref, `before`, branch
    name) takes the wider scan. A v* tag, a release branch and a hand start are not it (L-443PGG: their history is main's)."""
    if not on_actions() or base and commit_of(base):
        return False
    event, ref = os.environ.get("GITHUB_EVENT_NAME"), os.environ.get("GITHUB_REF")
    branch = (fallback or "").removeprefix("origin/")
    if event and event != "push":
        return False
    return not ref or not branch or ref == "refs/heads/" + branch


def on_actions():
    """True on a GitHub Actions runner: the runner sets GITHUB_ACTIONS=true in every step; no other value counts."""
    return os.environ.get("GITHUB_ACTIONS") == "true"


def branch_base(tip, head=None, root=None):
    """The merge base of tip and head (HEAD when none): what a branch changed is judged from where it left the base
    (L-654BVV: against the tip, a branch behind main read main's newer entries as its own losses). The tip itself when
    git names no merge base (unrelated histories, a shallow clone, a head that is no commit)."""
    return out_of(git("merge-base", tip, head or "HEAD", root=root)) or tip


def default_base(root=None, head=None):
    """L-461WAS: (sha, note), the merge base of DEFAULT_REF and the head, for a run given no base; unresolved, (None, a note
    saying why). On Actions (None, None): the workflow passes its own base. The ONE default: ci.py's run and check and ratchets.base_of read it."""
    if on_actions():
        return None, None
    found = git("rev-parse", "--verify", "-q", DEFAULT_REF + "^{commit}", root=root)
    sha = out_of(found)
    if sha:
        base = branch_base(sha, head, root)
        if base == sha:
            return sha, "base: %s (origin/main as last fetched; no --base given)" % sha
        return base, "base: %s (merge-base of the head and origin/main as last fetched, %s; no --base given)" % (base, sha)
    why = (found.stderr.decode("utf-8", "replace").strip().splitlines() or ["no such ref"])[0]
    return None, "base: none -- %s does not resolve here (%s); pass --base <ref> or git fetch origin" % (DEFAULT_REF, why)


def base_for(a):
    """(base, note): resolve_base, then default_base whenever no base resolved, fallback or not (one run, one base: the jobs
    would take it anyway). A given --base that is no commit is exit 2. matrix keeps today's rule: it feeds the workflow."""
    base, note, invalid = resolve_base(a.base, a.head, a.fallback)
    if a.cmd == "matrix":
        return base, note
    if invalid:
        raise Refuse("--base %s: not a commit here" % a.base)
    if base is None:
        base, note = default_base(head=a.head)
    return base, note


def fill(cmd, base, head, root=None):
    """Fill {tests}, {range}, {base}, {head}; None when a token present in cmd has no value."""
    if TESTS in cmd:
        found = tests_value(root or ROOT)
        if not found:
            print("no value for {tests}: no code row with the word tests")
            return None
        cmd = cmd.replace(TESTS, found)
    since = None if os.environ.get(WHOLE) == "1" else base
    rng = ("%s..%s" % (since, head) if since else head) if head else None
    for token, value in (("{range}", rng), ("{base}", base), ("{head}", head)):
        if token in cmd:
            if not value:
                return None
            cmd = cmd.replace(token, value)
    return cmd


def not_built_line(rows):
    ids = [r["id"] for r in rows if r["state"] == "not_built"]
    return "not built: %d%s" % (len(ids), " (%s)" % ", ".join(ids) if ids else ""), ids


def job_env(base, local=False):
    """The env of every job: FORGE_BASE is the base this run resolved, else absent, never inherited (F245); FORGE_CI_LOCAL=1
    when the run is local, so a job's own skipped_here agrees. A job's git reads the real object, not a `git replace`
    stand-in (t-11383ZSB)."""
    env = dict({k: v for k, v in os.environ.items() if k not in ("FORGE_BASE", WHOLE)}, GIT_NO_REPLACE_OBJECTS="1")
    if base:
        env["FORGE_BASE"] = base
    if local:
        env["FORGE_CI_LOCAL"] = "1"
    return env


def runs_locally(r):
    """L-461WAS: the ONE runs-locally predicate of a job row (here and dispatch.py::ci_lines): no `local` key, or true."""
    return r.get("local", True) is not False


def local_run(flag=False):
    """--local, else FORGE_CI_LOCAL exactly 1 (job_env's and pre-push's carrier)."""
    return bool(flag) or os.environ.get("FORGE_CI_LOCAL") == "1"


def skipped_here(r, local=False):
    return not runs_locally(r) and local_run(local)


def entry_of(r):
    """The ONE place a row meets its matrix entry: its group, else its own id."""
    return r.get("group", r["id"])


def entries(rows):
    """One dict per entry of BUILT rows (first built row's order): id, runner when not the default, go/pip = union of setups."""
    out = {}
    for r in rows:
        if r["state"] != "built":
            continue
        e = out.setdefault(entry_of(r), {"id": entry_of(r), "go": False, "pip": False})
        if r.get("runner", "ubuntu-latest") != "ubuntu-latest":
            e["runner"] = r["runner"]
        for item in r.get("setup", SETUP):  # a missing key over-provisions, never under-provisions
            e[item] = True
    return list(out.values())


def expand(rows, value):
    """(ids, unknown): value split at `,`; each word a built row id or an entry id. ids = the built rows named, list order,
    once each; unknown = the words naming neither (an empty word too). The ONE expander (run_all, dispatch.py::ci_named)."""
    words = value.split(",")
    built = [r for r in rows if r["state"] == "built"]
    known = {r["id"] for r in built} | {entry_of(r) for r in built}
    return [r["id"] for r in built if r["id"] in words or entry_of(r) in words], [w for w in words if w not in known]


def tree_changes():
    """The `git status --porcelain` lines now (Q4 a: rows of one entry share one checkout)."""
    return set(out_of(git("status", "--porcelain")).splitlines())


def tree_note(before, rid):
    after = tree_changes()
    if after != before:
        print("tree changed after %s: %s" % (rid, ", ".join(sorted(l[3:] for l in after ^ before)[:3])))
    return after


def selected(rows, only):
    """The built rows `only` names (every built row when None); an unknown or empty word refuses."""
    if only is None:
        return [r for r in rows if r["state"] == "built"]
    ids, unknown = expand(rows, only)
    if unknown or not ids:
        raise Refuse("--only %s: not a built row or group of the list" % (unknown[0] if unknown else only))
    keep = set(ids)
    return [r for r in rows if r["state"] == "built" and r["id"] in keep]


def put(text, share, **more):
    """A feed command with {share} and each named token replaced; {base}, {head}, {range} stay for fill."""
    for name, value in dict(more, share=share).items():
        text = text.replace("{%s}" % name, value)
    return text


def shell(cmd, base, here):
    """The exit of one command; None (a token with no value) is 3, part not judged."""
    if cmd is None:
        return 3
    sys.stdout.flush()  # piped, as on Actions, a row's own words would land above the verdicts of the rows before it
    return subprocess.run(cmd, shell=True, cwd=ROOT, env=job_env(base, here)).returncode


def open_feeds(todo, top, base, head, here):
    """{source id: (receiver row, folder)}: the feeds this run takes -- on Actions, not local, both rows in it. On the first
    commit a feed any command of which holds {base} is not taken: each row is then judged, or not, by its own command."""
    feeds, ids = {}, {r["id"]: r["command"] for r in todo}
    if not on_actions() or here:
        return feeds
    for r in todo:
        f = r.get("feed")
        if not f or f["row"] not in ids:
            continue
        if not base and "{base}" in put(" ".join(f.values()), "", module=ids[f["row"]]) and first_commit(head):
            print("feed not taken: %s -> %s (the first commit has no base): each row runs its own command" % (f["row"], r["id"]))
            continue
        share = os.path.join(top, r["id"])
        os.mkdir(share)
        code = shell(fill(put(f["before"], share), base, head), base, here)
        if code:
            print("feed not taken: %s -> %s (before exit %d): each row runs its own command" % (f["row"], r["id"], code))
        else:
            feeds[f["row"]] = (r, share)
    return feeds


def first_commit(head):
    """True when the header of the raw commit (head, or HEAD) reads and holds no `parent` line: not HEAD^, which a shallow
    clone hides, and not a `git replace` stand-in. A commit that cannot be read is no first commit: red."""
    r = git("--no-replace-objects", "cat-file", "commit", head or "HEAD")
    return r.returncode == 0 and b"\nparent " not in r.stdout.split(b"\n\n", 1)[0]


def commands(todo, feeds, base, head, here):
    """{row id: the command it runs}: the source of a taken feed runs the feed's `run` in place of its own. On the first
    commit a row whose command that will run holds {base} only says that it is not judged; any other missing value stays None."""
    cmds = {}
    for r in todo:
        if skipped_here(r, here):  # a row that will not run is not filled: its token never stops the others
            continue
        cmd = r["command"]
        if r["id"] in feeds:
            receiver, share = feeds[r["id"]]
            cmd = put(receiver["feed"]["run"], share, module=cmd[len(MODULE):])
        first = not base and "{base}" in cmd and first_commit(head)
        filled = fill(cmd, "none" if first else base, head)  # "none" only asks whether anything but the base is missing
        cmds[r["id"]] = FIRST_COMMIT if first and filled is not None else filled
    return cmds


def close_feed(r, code, feeds, cmds, base, head, here):
    """After a source row ran: turn its data into the file, then set the receiver's command, none when that failed."""
    if r["id"] not in feeds or cmds[r["id"]] is None:
        return
    receiver, share = feeds[r["id"]]
    started = time.monotonic()
    done = shell(fill(put(receiver["feed"]["after"], share), base, head), base, here)
    print("feed %s -> %s: after exit %d  %.1f s" % (r["id"], receiver["id"], done, time.monotonic() - started))
    cmds[receiver["id"]] = None if done else fill(put(receiver["feed"]["command"], share, exit=str(code)), base, head)


def verdict(rid, code, secs, actions):
    """Print the one verdict line of a row that ran; True when it failed (exit 3 fails on Actions only)."""
    if code == 0:
        print("ok   %s  %s" % (rid, secs))
        return False
    if code == 3 and not actions:
        print("not judged here: %s" % rid)
        return False
    print("FAIL %s (exit %d)  %s" % (rid, code, secs))
    if actions:
        print("::error title=%s::FAIL %s (exit %d)" % (rid, rid, code))
    return True


def run_all(rows, base, head, only=None, local=False):
    actions, here = on_actions(), local_run(local)
    todo = selected(rows, only)
    seen = tree_changes() if actions and len(todo) > 1 else None
    failed = []
    # ignore_cleanup_errors: a leftover file must not turn a green run red
    with tempfile.TemporaryDirectory(prefix="ci-feed-", ignore_cleanup_errors=True) as top:
        feeds = open_feeds(todo, top, base, head, here)
        cmds = commands(todo, feeds, base, head, here)
        for r in todo:
            if skipped_here(r, here):  # owner 01.12.2026: the whole set runs on Actions only
                print("not run here: %s (local: false; Actions runs it)" % r["id"])
                continue
            started = time.monotonic()
            code = shell(cmds[r["id"]], base, here)
            if verdict(r["id"], code, "%.1f s" % (time.monotonic() - started), actions):
                failed.append(r["id"])
            close_feed(r, code, feeds, cmds, base, head, here)
            if seen is not None:
                seen = tree_note(seen, r["id"])
    if only is None:
        print(not_built_line(rows)[0])
    if failed:
        print("failed: %s" % ", ".join(failed))
    return 1 if failed else 0


def matrix(rows, base, head, gh_path=None, whole=False):
    """Only the id, runner and setup flags of an entry reach the workflow, never a command."""
    include = entries(rows)
    line, ids = not_built_line(rows)
    print(json.dumps({"count": len(include), "include": include, "not_built": ids}))
    if gh_path:
        with open(gh_path, "a", encoding="utf-8") as fh:
            fh.write("include=%s\ncount=%d\nnb_line=%s\nbase=%s\nhead=%s\nwhole=%s\n"
                     % (json.dumps({"include": include}), len(include), line, base or "", head or "", "1" if whole else ""))
    return 0


def check(rows, base, head):
    if not base:
        print("no base: the list rules were not judged (pass --base <ref>)")
        return 0
    import project  # late, as in jobs
    old = jobs(ROOT, base, head or project.TREE)  # no --head: the rows judged are the tree's
    if old is None:
        print("born: %s holds no list, nothing to compare" % base)
        return 0
    before = {r["id"] for r in old if r["state"] == "not_built"}
    grown = [r["id"] for r in rows if r["state"] == "not_built" and r["id"] not in before]
    now = {r["id"] for r in rows}
    gone = [r["id"] for r in old if r["state"] == "built" and r["id"] not in now]
    log = git("log", "--no-show-signature", "--format=%B", "%s..%s" % (base, head or "HEAD")).stdout.decode("utf-8", "replace")
    retired = {m.group(1): m.group(2).strip() for m in RETIRE_RE.finditer(log)}
    bad = False
    if grown:
        print("FAIL not_built grew against %s: %s (a new job enters built)" % (base, ", ".join(grown)))
        bad = True
    dropped = []
    for jid in gone:
        if jid in retired:
            print("retired: %s -- %s" % (jid, retired[jid]))
        else:
            dropped.append(jid)
    if dropped:
        print("FAIL built row absent against %s: %s (a commit message line `retire-job: <id> -- <reason>` retires it)"
              % (base, ", ".join(dropped)))
        bad = True
    if not bad:
        print("ok   not_built did not grow and no built row is gone against %s" % base)
    else:
        print(BASE_DOOR)
    return 1 if bad else 0


def main(argv):
    ap = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    ap.add_argument("cmd", nargs="?", choices=("matrix", "check"))
    ap.add_argument("--list", dest="list_path", default=None)  # no file named: the joined list
    ap.add_argument("--base")
    ap.add_argument("--head")
    ap.add_argument("--base-fallback", dest="fallback")
    ap.add_argument("--only")
    ap.add_argument("--github-output", dest="gh_path")
    ap.add_argument("--local", action="store_true")
    a = ap.parse_args(argv)
    for stream in (sys.stdout, sys.stderr):  # outside text (a commit message, an id) never crashes a print
        fix = getattr(stream, "reconfigure", None)  # a replaced or absent stream has none (review t-1947, N6)
        if fix:
            fix(errors="backslashreplace")
    try:
        rows = load(a.list_path) if a.list_path is not None else jobs()
        if a.head and not commit_of(a.head):
            raise Refuse("--head %r: not a commit here" % a.head)
        base, note = base_for(a)
        if note:
            print(note, file=sys.stderr if a.cmd == "matrix" else sys.stdout)
        if a.cmd == "matrix":
            return matrix(rows, base, a.head, a.gh_path, whole_history(a.base, a.fallback))
        if a.cmd == "check":
            return check(rows, base, a.head)
        return run_all(rows, base, a.head, a.only, a.local)
    except Refuse as exc:
        print("cannot judge: %s" % exc)
        return 2


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
