# card: L-705ZSB
"""The plan and the writing of an install and of an update, over a scratch release of invented files: phase 3 spec, sections 2, 3, 6 and 8."""
import io
import contextlib
import json
import os
import pathlib
import re
import shlex
import shutil
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import helpers
import install
import models
import release_manifest as rm
import start_project

helpers.quiet_git(os.environ)
PAGE, IGNORE = "CLAUDE.md", ".gitignore"
TABLE = b'{"rows": {}}\n'


def text(words):
    return "".join(w + "\n" for w in words.split()).encode()


def put(root, rel, raw):
    path = os.path.join(root, rel)
    if raw is None:
        os.remove(path)
        return
    os.makedirs(os.path.dirname(path), exist_ok=True)
    with open(path, "wb") as fh:
        fh.write(raw)


def release(root, files, version="1.0.0", lines=(PAGE,), log=None, api=(), bits=(), keys=()):
    """A release folder; returns (the manifest's head, its rows)."""
    files = {"forge/CHANGELOG.md": log or ("## %s\n\nsaid of %s\n" % (version, version)).encode(), **files}
    rows = [rm.row_of(path, raw, "api" if path in api else "core", path in bits, path in lines) for path, raw in sorted(files.items())]
    head = {"schema": rm.SCHEMA, "version": version, "source": "a" * 40, "digest": rm.digest_of(rows), "parts": [{"id": "api", "gives": "a thing", "keys": dict(keys)}] if api else []}
    for path, raw in files.items():
        put(root, path, raw)
    put(root, rm.MANIFEST, rm.rendered(head, rows))
    return head, rows


def git(root, *args):
    subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t.invalid", "-c", "commit.gpgsign=false",
                    "-c", "core.autocrlf=false", *args], check=True, capture_output=True)


def commit(root):
    git(root, "add", "-A", "-f")
    git(root, "commit", "-q", "--allow-empty", "-m", "c")


def installed(root, files, lines=(PAGE,), bits=()):
    """A project as an install of the release 1.0.0 with these files left it, committed."""
    head, rows = release(root, files, lines=lines, bits=bits)
    for path in lines:
        if path in files:
            put(root, rm.kept_name(path), files[path])
    put(root, "forge/project/project.json", start_project.data_text("Bread", "en").encode())
    put(root, models.REL, models.made(files))
    git(root, "init", "-q", "-b", "main")
    git(root, "config", "core.autocrlf", "false")  # an undo must give these bytes back on every machine
    commit(root)


def run(target, folder, *more):
    out = io.StringIO()
    with contextlib.redirect_stdout(out):
        code = install.main([str(target), *more], folder=str(folder))
    return code, out.getvalue()


def tree(root):
    """Every byte under a folder, git's index and all."""
    return {os.path.join(top, name): open(os.path.join(top, name), "rb").read()
            for top, _, names in os.walk(root) for name in names}


# ---- section 3, one row each: (in 1.0.0, in the project, in 1.1.0) -> (act, bytes after, the row's text, from, by, a word said)
OLD, NEW, MINE = b"old\n", b"new\n", b"mine\n"
HEAD, NEW_HEAD = b"*.tmp\n# project lines\n", b"*.bak\n# project lines\n"
P_OLD, P_MINE, P_NEW = text("a b c d e"), text("a B c d e"), text("a b c D e")
GONE = object()
CASES = {
    "F1": ((OLD, OLD, NEW), ("replace", NEW, NEW, None, "forge/CHANGELOG.md, forge/F1, forge/F12, forge/F3")),
    "F2": ((OLD, OLD, OLD), ("same", OLD, OLD, None, None)),
    "F3": ((OLD, b"old\r\n", NEW), ("replace", NEW, NEW, None, "line ends of forge/F3 were converted")),
    "F4": ((OLD, NEW, NEW), ("recorded", NEW, NEW, None, "forge/F4")),
    "F5": ((OLD, MINE, OLD), ("edited", MINE, OLD, None, "yours: forge/F5")),
    "F6": ((P_OLD, P_MINE, P_NEW), ("join", text("a B c D e"), P_NEW, None, "by lines: CLAUDE.md: 1 lines come, 1 are yours, 0 wait")),
    "F7": ((OLD, MINE, NEW), ("yours", MINE, OLD, "1.0.0", "yours, the new version is not in: forge/F7 (yours since 1.0.0)")),
    "F8": ((OLD, GONE, NEW), ("absent", None, OLD, "1.0.0", "deleted by you, not brought back: forge/F8")),
    "F9": ((OLD, OLD, GONE), ("delete", None, None, None, "gone: forge/F9")),
    "F10": ((OLD, MINE, GONE), ("left", MINE, None, None, "yours now: forge/F10")),
    "F11": ((GONE, GONE, NEW), ("new", NEW, NEW, None, "new: forge/F11")),
    "F12": ((GONE, b"new\r\n", NEW), ("replace", NEW, NEW, None, "line ends of forge/F12 were converted")),
    "F13": ((HEAD, HEAD + b"keep/\n", NEW_HEAD), ("replace", NEW_HEAD + b"keep/\n", NEW_HEAD, None, IGNORE)),
    "F14": ((OLD, MINE, NEW), ("yours", MINE, OLD, "1.0.0", "yours, the new version is not in: AGENTS.md")),
    "F15": ((OLD, GONE, GONE), ("none", None, None, None, None)),
}
PATHS = {"F6": PAGE, "F13": IGNORE, "F14": "AGENTS.md"}


@pytest.fixture(scope="module")
def world(tmp_path_factory):
    old, project, new = (str(tmp_path_factory.mktemp(name)) for name in ("old", "project", "new"))
    at = {case: PATHS.get(case, "forge/" + case) for case in CASES}
    installed(project, {at[c]: files[0] for c, (files, _) in CASES.items() if files[0] is not GONE})
    for case, ((_, mine, _), _) in CASES.items():
        if mine is not GONE:
            put(project, at[case], mine)
        elif os.path.exists(os.path.join(project, at[case])):
            put(project, at[case], None)
    commit(project)
    release(new, {at[c]: f[2] for c, (f, _) in CASES.items() if f[2] is not GONE}, "1.1.0", lines=(PAGE, "AGENTS.md"))
    incoming = install.release_of(new)
    rows, _ = install.rows_of(incoming, install.project_of(project, incoming), False)
    before = tree(project)
    said = run(project, new)
    assert tree(project) == before  # U4: the plan writes nothing
    return at, {row.path: row for row in rows}, said


@pytest.mark.parametrize("case", CASES)
def test_files(world, case):
    at, rows, (code, out) = world
    act, after, delivered, since, word = CASES[case][1]
    path = at[case]
    assert code == 0, out
    if path in rows:
        assert (rows[path].act, rows[path].after) == (act, after)
    else:
        assert act == "none"
    entries = {r["path"]: r for r in rm.read(rows[rm.MANIFEST].after)["files"]}
    if delivered is None:
        assert path not in entries
    else:
        row = entries[path]
        assert (row["sha256"], row.get("from"), "by" in row) == (rm.row_of(path, delivered, "core")["sha256"], since, case == "F6")
    assert word is None or word in out, out
    kept = rows.get(rm.kept_name(path))  # section 6: a row with `by` and its kept text have one digest
    assert (kept.after == delivered) if case == "F6" else kept is None


# expected from: the dispatch's three planted cases (the release's line comes, the project's stays, a line both changed stops)
@pytest.mark.parametrize("base,mine,theirs,line", [
    pytest.param("a b c d e f g", "a b c M e F g", "a B c T e f g", 4, id="apart"),
    pytest.param("a b c d e f", "a b M D e f", "a B T d e f", 3, id="neighbours"),
    pytest.param("a b c", "M b C", "T B c", 1, id="first-and-last"),
])
def test_update(tmp_path, base, mine, theirs, line):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    installed(project, {PAGE: text(base), TOOL: GREEN})
    put(project, PAGE, text(mine))
    commit(project)
    release(new, {PAGE: text(theirs), TOOL: GREEN}, "1.1.0")
    before = tree(project)
    code, out = run(project, new)
    assert code == 1 and "waits: CLAUDE.md, line %d\n  yours: M" % line in out and "--keep-mine" in out, out
    assert "plan code" not in out
    code, out = run(project, new, "--keep-mine")
    assert code == 0 and "the release's: T" in out and "does not come: CLAUDE.md: T" in out, out
    assert re.search(r"(?m)^plan code: [0-9a-f]{12}$", out) and tree(project) == before
    code, out = write(project, new, "--keep-mine")
    assert code == 0 and work(project)[PAGE].count(b"M") == 1 and b"T" not in work(project)[PAGE], out


def test_plan_code(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    installed(project, {PAGE: text("a b c"), "forge/t": OLD})
    put(project, PAGE, text("a M c"))
    commit(project)

    def code_of(theirs, tool=NEW):
        shutil.rmtree(new, ignore_errors=True)
        release(new, {PAGE: text(theirs), "forge/t": tool}, "1.1.0")
        return re.search(r"plan code: (\w+)", run(project, new, "--keep-mine")[1])[1]

    first = code_of("a T c")
    assert code_of("a T c") == first
    assert code_of("a U c") != first and code_of("a T c", b"other\n") != first  # U3: a line that is kept, a file of the release
    put(project, PAGE, text("a M2 c"))
    commit(project)
    assert code_of("a T c") != first
    before = tree(project)
    for given in (first, ""):  # U3: the code of another plan writes nothing
        code, out = run(project, new, "--keep-mine", "--write", given)
        assert code == 1 and "nothing is written" in out and tree(project) == before, out


# ---- steps 7 and 9: the writing
TOOL, HOOK = "forge/tools/project.py", "forge/hooks/git/pre-commit"
GREEN, RED = b"raise SystemExit(0)\n", b"raise SystemExit('the data file is red')\n"


def work(root):
    """The files of a work tree, git's own left out."""
    return {os.path.relpath(path, root).replace(os.sep, "/"): raw for path, raw in tree(root).items()
            if os.sep + ".git" + os.sep not in path}


def write(project, new, *more):
    """The dry run, then --write with its code."""
    code, out = run(project, new, *more)
    assert code == 0, out
    return run(project, new, *more, "--write", re.search(r"plan code: (\w+)", out)[1])


def pair(tmp_path, tool=GREEN):
    project, new = str(tmp_path / "p [a] ж $x"), str(tmp_path / "n")  # edge: a space, Cyrillic, a [ and a $ in the path
    before = {PAGE: text("a b c"), "AGENTS.md": text("z"), "forge/t": OLD, "forge/gone": OLD, TOOL: GREEN, HOOK: OLD}
    installed(project, before, lines=(PAGE, "AGENTS.md"), bits=(HOOK,))
    release(new, {PAGE: text("a b d"), "AGENTS.md": text("z"), "forge/t": NEW, "forge/sub/new": NEW, TOOL: tool, HOOK: NEW},
            "1.1.0", lines=(PAGE, "AGENTS.md"), bits=(HOOK,))
    return project, new


def mode(root, path):
    return subprocess.run(["git", "-C", root, "ls-files", "-s", "--", path], capture_output=True, text=True).stdout[:6]


# expected from: section 2, the writer and the closing check; section 8, the executable bit and a second run
def test_write(tmp_path):
    project, new = pair(tmp_path)
    code, out = write(project, new)
    assert code == 0 and "written and checked" in out and "add -A -- " in out, out
    assert "not judged: tests" in out and "end every session" in out and "staged already: 1 files" in out, out
    got = work(project)
    assert (got[PAGE], got["forge/t"], got["forge/sub/new"], got[rm.kept_name(PAGE)]) == (text("a b d"), NEW, NEW, text("a b d"))
    assert "forge/gone" not in got and got[rm.MANIFEST] == work(new)[rm.MANIFEST] and mode(project, HOOK) == "100755"
    commit(project)
    before = tree(project)
    code, out = run(project, new)
    assert code == 0 and "the same version, nothing changed" in out and tree(project) == before, out
    os.chmod(os.path.join(project, HOOK), 0o644)
    git(project, "update-index", "--chmod=-x", HOOK)  # only the right to run is left to do
    git(project, "commit", "-q", "-m", "c")
    code, out = write(project, new)
    assert code == 0 and mode(project, HOOK) == "100755", out


def undone(project, commands):
    for command in commands:
        subprocess.run(shlex.split(command), check=True, capture_output=True)
    assert not subprocess.run(["git", "-C", project, "status", "--porcelain"], capture_output=True).stdout


# expected from: section 2, the writer: the half-way line and its undo; section 8, a file held open, a full disk
@pytest.mark.parametrize("call,at", [("replace", 1), ("replace", 5), ("remove", 1)])
def test_cut_write(tmp_path, monkeypatch, call, at):
    project, new = pair(tmp_path)
    before, real, calls = work(project), getattr(os, call), []

    def held(*args):
        calls.append(args)
        if len(calls) == at:
            raise PermissionError(13, "Permission denied")
        real(*args)

    monkeypatch.setattr(os, call, held)
    code, out = write(project, new)
    monkeypatch.undo()
    assert code == 1 and "not finished: " in out and ": Permission denied; written: " in out, out
    assert work(project)[rm.MANIFEST] == before[rm.MANIFEST]  # the manifest last: the old one stands
    code, again = run(project, new)
    assert code == 1 and "stash push" in again, again
    assert "git -C '" in out and 'git -C "' not in out + again  # a shell would read the $x of the root's name
    undone(project, [line.strip() for line in out.splitlines() if line.startswith("  git -C")])
    assert work(project) == before and write(project, new)[0] == 0


def aside(out):
    """The two commands of a refusal: what puts the files aside, what brings them back."""
    return re.search(r"run that was cut: (git .*) ; to bring it back, the staged too: (git .*)", out).groups()


def fresh_start(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    git(str(tmp_path), "init", "-q", "-b", "main", "p")
    git(project, "config", "core.autocrlf", "false")
    put(project, "own.txt", OLD)
    commit(project)
    release(new, {TOOL: GREEN, HOOK: OLD}, bits=(HOOK,))
    return project, new, ("--session", "s1", "--chat-language", "en", "--product", "Bread")


# expected from: section 5, Start, and section 8: a run cut after the manifest, before the end of the start
@pytest.mark.parametrize("door", ["half-way", "next-run"])
def test_cut_start(tmp_path, monkeypatch, door):
    project, new, args = fresh_start(tmp_path)

    def full(*_):
        raise OSError(28, "No space left on device")

    monkeypatch.setattr(start_project.words, "create_empty", full)
    code, out = write(project, new, *args)
    monkeypatch.undo()
    assert code == 1 and "not finished: the start" in out, out
    if door == "half-way":
        commands = [line.strip() for line in out.splitlines() if line.startswith("  git -C")]
    else:  # a killed run prints nothing: the next one names what puts its files aside
        commands = aside(run(project, new, *args)[1])[:1]
    undone(project, commands)
    assert work(project) == {"own.txt": OLD} and not mode(project, HOOK)
    code, out = write(project, new, *args)
    assert code == 0 and "started in " in out and "written and checked" in out and mode(project, HOOK) == "100755", out


# expected from: U1: a start that refuses has written nothing, the file it met is the person's
def test_start_refused_late(tmp_path, monkeypatch):
    project, new, args = fresh_start(tmp_path)
    real = install.write_rows
    monkeypatch.setattr(install, "write_rows", lambda root, rows: (real(root, rows), put(root, "forge/BOOT.md", MINE))[0])
    code, out = write(project, new, *args)
    assert code == 1 and "not finished: the start" in out and "clean -f" in out and '"forge/BOOT.md"' not in out, out


# expected from: U1: the command a refusal prints loses no byte of the person's, a cut run's files or not
def test_refusal_loses_nothing(tmp_path):
    project, new = pair(tmp_path)
    put(project, ".git/info/exclude", b"forge/sub/\n")
    put(project, PAGE, NEW)
    git(project, "add", PAGE)
    sign = rm.DELIVERED + "it's $x.txt"
    for path in (PAGE, "forge/sub/new", "forge/t.forge-new", sign):  # staged and changed again, ignored, untracked, a sign
        put(project, path, MINE)
    before = work(project)
    away, back = aside(run(project, new)[1])
    assert '"%s"' % sign not in away, away  # a shell would read the $x
    undone(project, [away])
    assert "forge/sub/new" not in work(project)
    subprocess.run(shlex.split(back), check=True, capture_output=True)
    staged = subprocess.run(["git", "-C", project, "show", ":" + PAGE], capture_output=True).stdout
    assert work(project) == before and staged == NEW


# expected from: section 8, a file changed between the plan and its own write; U1: the undo names nothing of another
def test_changed_under_the_run(tmp_path, monkeypatch):
    project, new = pair(tmp_path)
    real = install.write_rows
    monkeypatch.setattr(install, "write_rows", lambda root, rows: (put(root, "forge/sub/new", MINE), real(root, rows))[1])
    code, out = write(project, new)
    assert code == 1 and "forge/sub/new: changed since the plan was made" in out, out
    assert "forge/sub/new\"" not in out and work(project)["forge/sub/new"] == MINE, out


# expected from: section 2, the closing check (a) and (b): bytes that are not the plan's, a red data file
def test_red_check(tmp_path, monkeypatch):
    project, new = pair(tmp_path, RED)
    before, real = work(project), install.mark
    monkeypatch.setattr(install, "mark", lambda root, *more: (real(root, *more), put(root, "forge/t", MINE)))
    code, out = write(project, new)
    assert code == 1 and "the data file is red" in out and "written and checked" not in out and "restore --source=HEAD" in out, out
    assert "not read back as written: forge/t\n" in out, out
    undone(project, [line.strip() for line in out.splitlines() if line.startswith("  git -C")])  # the hook is staged already
    assert work(project) == before


# expected from: section 7, The ceiling: the byte rows are measured on the texts that would be written
def test_ceiling(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    budgets = b'{"rows": {"rules_worker": {"unit": "bytes", "paths": ["CLAUDE.md"], "ceiling": 7}}}\n'
    installed(project, {PAGE: text("a b c"), "forge/budgets.json": budgets})
    release(new, {PAGE: text("a b c d"), "forge/budgets.json": budgets}, "1.1.0")
    out = run(project, new)[1]
    assert "rules_worker: 8 of 7: put a ceiling into forge/project/budgets.json" in out, out


# expected from: section 6: what stayed is remembered over two releases, and the kept line stops again on the second text
def test_two_updates_later(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    installed(project, {PAGE: text("a b c"), "forge/t": OLD, "forge/gone": OLD, TOOL: GREEN})
    put(project, PAGE, text("a M c"))
    put(project, "forge/t", MINE)
    put(project, "forge/gone", None)
    commit(project)
    release(new, {PAGE: text("a T c"), "forge/t": NEW, "forge/gone": NEW, TOOL: GREEN}, "1.1.0")
    assert write(project, new, "--keep-mine")[0] == 0
    commit(project)
    release(new, {PAGE: text("a U c"), "forge/t": text("third"), "forge/gone": text("third"), TOOL: GREEN}, "1.2.0")
    code, out = run(project, new)
    assert code == 1 and "  yours: M\n  delivered: T\n  the release's: U" in out, out
    assert write(project, new, "--keep-mine")[0] == 0
    rows = {row["path"]: row for row in rm.read(work(project)[rm.MANIFEST])["files"]}
    assert work(project)["forge/t"] == MINE and "forge/gone" not in work(project)
    assert [rows[path].get("from") for path in ("forge/t", "forge/gone")] == ["1.0.0", "1.0.0"]


# ---- section 6, the table of versions: (the incoming version, another digest, the changelog) -> (exit, said, not said)
LOG = b"## %s\n\ns4\n\n## 1.1.0\n\ns3\n\n## 1.0.0\n\ns2\n\n## 0.9.0\n\ns1\n"


@pytest.mark.parametrize("version,changed,log,code,said,unsaid", [
    pytest.param("1.0.1", True, b"## 1.0.1\n\ns3\n\n## 1.0.0\n\ns2\n", 0, "s3", "s2", id="newer-by-one"),
    pytest.param("1.2.0", True, LOG % b"1.2.0", 0, "s3", "s2", id="newer-by-many"),
    pytest.param("1.0.0", False, None, 0, "the same version, nothing changed", "plan code", id="same"),
    pytest.param("1.0.0", True, None, 1, "one version is one release; door: take the release again", "plan code", id="same-other-digest"),
    pytest.param("0.9.0", True, None, 1, "the project has 1.0.0, this release is the older 0.9.0; door: git", "plan code", id="older"),
    pytest.param("1.2.0", True, b"## 1.2.0\n\ns4\n\n## 0.9.0\n\ns1\n", 0, "no heading of 1.0.0", "s1", id="no-heading"),
])
def test_versions(tmp_path, version, changed, log, code, said, unsaid):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    installed(project, {"forge/t": OLD})
    release(new, {"forge/t": NEW if changed else OLD}, version, log=log or b"## 1.0.0\n\nsaid of 1.0.0\n")
    got, out = run(project, new)
    assert got == code and said in out and unsaid not in out, out


def test_order():  # expected from: section 6, a number before a word, a marked version before the one without
    versions = ["0.9.9", "1.0.0-rc.2", "1.0.0-rc.10", "1.0.0-rc.a", "1.0.0", "1.0.10"]
    assert sorted(reversed(versions), key=rm.order) == versions


# expected from: dispatch edges 1 and 2: the project's own workflow and a changed template; a rule gone into a file that stays
def test_notes_of_what_stays(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    installed(project, {PAGE: text("a b c e"), "forge/t": OLD, install.SHIPPED_CI: OLD})
    put(project, "forge/t", text("mine e"))
    put(project, start_project.WORKFLOW, MINE)
    commit(project)
    release(new, {PAGE: text("a c"), "forge/t": text("b e"), install.SHIPPED_CI: NEW}, "1.1.0")
    code, out = run(project, new)
    assert code == 0 and "the shipped workflow changed, %s is yours" % start_project.WORKFLOW in out, out
    assert out.count("leaves CLAUDE.md") == 1, out  # not e: the project's file holds it
    assert "leaves CLAUDE.md; the release has it in forge/t, which stays yours: put it there by hand if you want it: b\n" in out, out


# expected from: dispatch edge 3: a folder of the start that is a link out, refused by the installer and by a start alone
@pytest.mark.parametrize("folder", [".github/workflows", "logs"])
def test_linked_folder(tmp_path, capsys, folder):
    project, new, args = fresh_start(tmp_path)
    away = tmp_path / "away"
    away.mkdir()
    os.makedirs(os.path.dirname(os.path.join(project, folder)), exist_ok=True)
    link(str(away), os.path.join(project, folder))
    code, out = run(project, new, *args)
    assert code == 1 and out.count(folder + " is a link") == 1 and "plan code" not in out, out
    assert start_project.main(["--root", project, *args]) == 2 and folder + " is a link" in capsys.readouterr().out
    assert not os.listdir(away) and not os.path.exists(os.path.join(project, "forge"))


# expected from: dispatch edge 4: the undo names what the run made, a half-written target too, and no file of another
@pytest.mark.parametrize("half", [False, True])
def test_start_names_its_own(tmp_path, monkeypatch, half):
    project, new, args = fresh_start(tmp_path)
    real = start_project.words.create_empty

    def meets(root, rel, text=None):
        if rel == "forge/BOOT.md":
            put(root, rel, MINE)  # half: this run's own, cut; else another's, met by the exclusive create
            if half:
                raise OSError(28, "No space left on device")
        return real(root, rel, text)

    monkeypatch.setattr(start_project.words, "create_empty", meets)
    out = write(project, new, *args)[1]
    for command in [line.strip() for line in out.splitlines() if line.startswith("  git -C")]:
        subprocess.run(shlex.split(command), check=True, capture_output=True)
    assert work(project) == {"own.txt": OLD, **({} if half else {"forge/BOOT.md": MINE})}, out


# ---- section 8 and section 2, the refusals
def edit(where, rel, raw):
    return lambda w: put(w[where], rel, raw)


def committed(rel, raw):
    return lambda w: (put(w["p"], rel, raw), commit(w["p"]))


def manifest(change):
    def act(w):
        with open(os.path.join(w["p"], rm.MANIFEST), "rb") as fh:
            raw = fh.read()
        committed(rm.MANIFEST, change(raw))(w)
    return act


def data_without(w):
    doc = start_project.data_text("Bread", "en").replace('  "chat_language": "en",\n', "")
    committed("forge/project/project.json", doc.encode())(w)


def linked(w):
    """`forge` of the project moved out and a link, on Windows a junction, left in its place."""
    there, away = os.path.join(w["p"], "forge"), os.path.join(w["top"], "away")
    os.rename(there, away)
    link(away, there)


def link(away, there):
    if os.name == "nt":
        import _winapi
        _winapi.CreateJunction(away, there)
    else:
        os.symlink(away, there)


def renamed(w):
    git(w["p"], "mv", "CLAUDE.md", "x")
    git(w["p"], "mv", "x", "Claude.md")
    commit(w["p"])


def staged(w):
    put(w["p"], "forge/t", MINE)
    git(w["p"], "add", "forge/t")


def writable(remove, path, _):
    os.chmod(path, 0o700)
    remove(path)


def fresh(w):
    """No forge in the project: one commit, a file of its own."""
    shutil.rmtree(w["p"], onerror=writable)
    put(w["p"], "own.txt", OLD)
    git(w["p"], "init", "-q", "-b", "main")
    commit(w["p"])


def both(*acts):
    return lambda w: [act(w) for act in acts]


def target(path):
    return lambda w: w.update(t=path(w))


def bare(w):
    subprocess.run(["git", "init", "-q", "--bare", os.path.join(w["top"], "bare")], check=True)
    w["t"] = os.path.join(w["top"], "bare")


def git_env(w):
    w["env"] = {"GIT_DIR": os.path.join(w["top"], "nowhere"), "GIT_LITERAL_PATHSPECS": "1"}
    git(w["p"], "config", "core.autocrlf", "true")
    git(w["p"], "config", "status.showUntrackedFiles", "no")


START = ["--session", "s", "--chat-language", "en", "--product", "Bread"]
REFUSED = [  # (act, exit, what the output says)
    ("release-absent", edit("n", "forge/t", None), 2, "release: forge/t is absent; door: take the release again"),
    ("release-edited", edit("n", "forge/t", MINE), 2, "forge/t is not the released file"),
    ("release-line-ends", edit("n", "forge/t", b"new\r\n"), 2, "the line ends were converted"),
    ("release-no-manifest", edit("n", rm.MANIFEST, None), 2, "manifest.json is absent"),
    ("release-broken-manifest", edit("n", rm.MANIFEST, b"{"), 2, "not valid JSON"),
    ("release-other-digest", lambda w: put(w["n"], rm.MANIFEST, re.sub(
        rb'"digest": "\w+"', b'"digest": "' + b"0" * 64 + b'"', open(os.path.join(w["n"], rm.MANIFEST), "rb").read())), 2, "digest"),
    ("release-extra-file", edit("n", "forge/extra", OLD), 0, "plan code"),
    ("no-folder", target(lambda w: os.path.join(w["top"], "none")), 1, "is no folder"),
    ("no-repository", target(lambda w: os.path.join(w["top"], "plain")), 1, "not a git repository; door: git init"),
    ("subfolder", target(lambda w: os.path.join(w["p"], "forge")), 1, "a folder inside the repository"),
    ("bare", bare, 1, "bare repository"),
    ("release-itself", target(lambda w: w["n"]), 1, "the release folder"),
    ("inside-release", target(lambda w: os.path.join(w["n"], "forge")), 1, "the release folder"),
    ("around-release", target(lambda w: os.path.dirname(w["n"])), 1, "the release folder"),
    ("forge-home", committed("forge/project/project.json", start_project.data_text("Bread", "en").replace(
        '"forge_home": false', '"forge_home": true').encode()), 1, "the forge's home"),
    ("manifest-empty", manifest(lambda raw: b""), 2, "empty; door: git -C "),
    ("manifest-cut", manifest(lambda raw: raw[:40]), 2, "door: git -C "),
    ("hand-copy", both(lambda w: put(w["p"], rm.MANIFEST, None), committed("forge/t", MINE), committed(".codex/config.toml", MINE)), 1,
     "from its text: forge/CHANGELOG.md, forge/t; door: delete these alone in one commit, run again, then put your edits back; do not "
     "delete .codex/config.toml, CLAUDE.md: "),
    ("hand-copy-no-data", both(fresh, committed("forge/t", MINE)), 1, "door: give the call"),
    ("data-missing-key", data_without, 1, 'lacks the key chat_language'),
    ("data-broken", committed("forge/project/project.json", b"{"), 2, "door: restore it from git"),
    ("start-option-with-data", lambda w: w["args"].extend(["--product", "B"]), 1, "the start is not run"),
    ("kept-edited", committed(rm.kept_name(PAGE), MINE), 1, "the kept text"),
    ("page-not-utf8", committed(PAGE, b"\xff\n"), 1, "not UTF-8"),
    ("store-schema", committed("forge/worklist.yaml", b'{"schema": "worklist/9", "records": []}'), 1,
     "the file names worklist/9, the tool expects worklist/1"),
    ("table", committed("forge/project/budgets.json", b'{"nope": 1}'), 1, "door: change forge/project/budgets.json there"),
    ("changed", edit("p", "forge/t", MINE), 1, "untracked or ignored: forge/t;"),
    ("staged", staged, 1, "untracked or ignored: forge/t;"),
    ("untracked-new", edit("p", "forge/new", NEW), 1, "untracked or ignored: forge/new;"),
    ("ignored", both(committed(".git/info/exclude", b"forge/new\n"), edit("p", "forge/new", NEW)), 1, "ignored: forge/new;"),
    ("told-not-to-look", both(lambda w: git(w["p"], "update-index", "--assume-unchanged", PAGE), edit("p", PAGE, MINE)), 1,
     "hidden from git, untracked or ignored: CLAUDE.md;"),
    ("sparse", both(lambda w: git(w["p"], "update-index", "--skip-worktree", PAGE), edit("p", PAGE, None)), 1,
     "hidden from git, untracked or ignored: CLAUDE.md;"),
    ("models-uncommitted", edit("p", "forge/project/models.json", b"{}\n"), 1, "untracked or ignored: forge/project/models.json;"),
    ("forge-new-beside", edit("p", "forge/t.forge-new", NEW), 1, "forge/t.forge-new"),
    ("dirty-outside", edit("p", "own.txt", MINE), 0, "plan code"),
    ("link", linked, 1, "forge is a link"),
    ("folder-for-file", lambda w: os.mkdir(os.path.join(w["p"], "forge", "new")), 1, "forge/new is a folder where a file goes"),
    ("case", renamed, 1, "Claude.md and CLAUDE.md are one name but for case"),
    ("no-commit", both(fresh, lambda w: shutil.rmtree(os.path.join(w["p"], ".git"), onerror=writable),
                       lambda w: git(w["p"], "init", "-q"), edit("p", "forge/t", NEW)), 1, "make the first commit"),
    ("all-together", both(committed(rm.kept_name(PAGE), MINE), edit("p", "forge/t", MINE)), 1, "  - the kept text"),
    ("inherited-git-and-config", git_env, 0, "plan code"),
    ("old-kit", both(fresh, committed("tools/journal_validator.py", OLD)), 1, "the old kit is here: tools/journal_validator.py; door: take it out as forge/docs/move-from-old-kit.md"),
    ("old-kit-config", both(fresh, committed("delegation.config.yaml", OLD)), 1, "the old kit is here: delegation.config.yaml; door"),
    ("start-folder-is-a-file", both(fresh, committed("logs", MINE), lambda w: w["args"].extend(START)), 1, "logs is a file where a folder goes"),
    ("start-folder-case", both(fresh, committed(".GitHub/x", MINE), lambda w: w["args"].extend(START)), 1, ".GitHub and .github are one name but for case"),
    ("flag-twice", lambda w: w["args"].extend(["--keep-mine", "--keep-mine"]), 0, "plan code"),
    # dispatch edge 5: the part's key would name a file the manifest cannot hold
    ("part-over-own-file", both(lambda w: release(w["n"], {"forge/a": NEW}, "1.1.0", api=("forge/a",), keys={"calibration_tool": "forge/a"}),
                                committed("forge/a", MINE), lambda w: w["args"].extend(["--part", "api"])), 1,
     "part api: its key calibration_tool names forge/a, which stays yours"),
    # the release moved the edited file into the part: its row goes along, so the key has its file
    ("part-takes-edited-file", both(lambda w: release(w["n"], {"forge/t": NEW}, "1.1.0", api=("forge/t",), keys={"calibration_tool": "forge/t"}),
                                    committed("forge/t", MINE), lambda w: w["args"].extend(["--part", "api"])), 0, "plan code"),
    # dispatch edge 6 and the battery of a record file: the budget table as the project may leave it
    *(("budgets-%d" % at, committed("forge/budgets.json", raw), 1, said) for at, (raw, said) in enumerate([
        (b"[]", "must hold"), (b"[1]", "must hold"), (b"5", "must hold"), (b'"x"', "must hold"), (b"{}", "must hold"),
        (b'{"rows": null}', "must hold"), (b"", "empty"), (b'{"rows": {}, "rows": {}}', "stands twice"),
        (b'{"rows": {"r": {"unit": "bytes", "paths": ["x"], "ceiling": -1}}}', "row r: check unit"),
        (b'{"rows": {"r": {"unit": "words", "paths": ["x"], "ceiling": 1}}}', "row r: check unit")])),
    # L-703DJU: a link loop under a byte row's `**` is exit 2 with its door, never a traceback
    ("budget-link-loop", both(edit("p", "s/f", OLD), lambda w: helpers.symlink_to(pathlib.Path(w["p"], "s", "l"), "..", target_is_directory=True),
                              committed("forge/budgets.json", b'{"rows": {"r": {"unit": "bytes", "paths": ["s/**"], "ceiling": 7}}}')), 2, "s/l: a link loop"),
]


@pytest.fixture(scope="module")
def template(tmp_path_factory):
    top = tmp_path_factory.mktemp("template")
    installed(str(top / "p"), {PAGE: text("a b c"), "forge/t": OLD, "forge/budgets.json": TABLE})
    put(str(top / "p"), "own.txt", OLD)
    os.mkdir(top / "plain")
    commit(str(top / "p"))
    release(str(top / "n"), {PAGE: text("a b d"), "forge/t": NEW, "forge/new": NEW, "forge/budgets.json": TABLE,
                            ".codex/config.toml": NEW}, "1.1.0")
    return top


@pytest.mark.parametrize("act,code,said", [pytest.param(*row[1:], id=row[0]) for row in REFUSED])
def test_refused(tmp_path, monkeypatch, template, act, code, said):
    top = str(tmp_path / "w [a] ж")  # edge: a space, Cyrillic and a [ in every path
    shutil.copytree(template, top)
    w = {"top": top, "p": os.path.join(top, "p"), "n": os.path.join(top, "n"), "args": [], "env": {}}
    act(w)
    for key, value in w["env"].items():
        monkeypatch.setenv(key, value)
    monkeypatch.chdir(top)
    where = os.path.relpath(w.get("t", w["p"]), top)  # edge: the target given relative
    before = tree(top)
    got, out = run(where, w["n"], *w["args"])
    assert got == code and said in out, out
    assert tree(top) == before
    if code:
        refusals = [line for line in out.splitlines() if "; door: " in line]
        assert refusals and out.rstrip().endswith(refusals[-1]), out


# expected from: t-11447ZSB finding 5; a locked file has no world on every system, so `open` is stood in for
def test_not_readable(tmp_path, monkeypatch):
    def locked(path, mode):
        raise OSError(13, "Permission denied")
    put(str(tmp_path), rm.MANIFEST, b"{}")
    monkeypatch.setattr(install, "open", locked, raising=False)
    code, out = run(tmp_path, tmp_path)
    assert code == 2 and "Permission denied" in out and "manifest.json" in out and "; door: make it readable" in out, out


# expected from: section 4, "Shown", and card N2b: one stop, then --keep-mine; a comes and a goes on a page nobody changed
# too (test_notes) and on a new one
def test_hook_files(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    ours, codex = ".claude/settings.json", ".codex/hooks.json"

    def page(theme, command, **more):
        doc = {"theme": theme, "hooks": {"Stop": [{"hooks": [{"command": command}]}]}, **more}
        return (json.dumps(doc, indent=2) + "\n").encode()

    installed(project, {ours: page("a", "ring.py", gone=1)}, lines=(ours,))
    put(project, ours, page("b", "ring.py", gone=1))
    commit(project)
    release(new, {ours: page("c", "ring.py", fresh=2), codex: page("d", "tick.py")}, "1.1.0", lines=(ours, codex))
    code, out = run(project, new)
    assert code == 1 and "plan code" not in out and "written anew" not in out, out
    assert 'waits: %s\n  yours: theme: "b"\n  delivered: theme: "a"\n  the release\'s: theme: "c"' % ours in out, out
    code, out = run(project, new, "--keep-mine")
    assert code == 0, out
    for said in ("by key and hook: %s: 1 wait" % ours, 'does not come: %s: theme: "c"' % ours,
                 "written anew, line breaks and escapes may change: " + ours, "comes: %s: fresh: 2" % ours,
                 "goes: %s: gone: 1" % ours, 'comes: %s: theme: "d"' % codex,
                 "hooks the host will run: %s: Stop, ring.py, as before" % ours,
                 'hooks the host will run: %s: Stop, {"command": "tick.py"}, added' % codex):
        assert said + "\n" in out, out


def role(model, *body, head=""):
    held = "model: %s\n" % model if model else ""
    return ("---\n%sname: r\n%s---\n%s" % (head, held, "".join(x + "\n" for x in body))).encode()


def toml(model, *lines, head=""):
    return ('%smodel = "%s"\n%s' % (head, model, "".join(x + "\n" for x in lines))).encode()


def settings(model, **more):
    return (json.dumps({"model": model, **more}, indent=2) + "\n").encode()


# expected from: the models plan, sections 5.3, 5.5 and 6: an update changes no model that stands and no model name makes a
# clash; the release's new default is named once; models.json is made once, of what stands after the run
@pytest.mark.parametrize("held", ["made", None, b"{"], ids=["file", "no-file", "broken-file"])
def test_models_stand(tmp_path, held):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    scout, critic, gone = (".claude/agents/%s.md" % name for name in ("scout", "critic", "builder"))
    lead, codex, unread, config = (".claude/settings.json", ".codex/agents/scout.toml", ".codex/agents/builder.toml",
                                   ".codex/config.toml")
    old = {scout: role("a", "one"), critic: role("a", "one"), gone: role("a"), lead: settings("a", effort="one"),
           codex: toml("a", 'x = "one"'), unread: toml("a", 'x = "one"'), config: toml("a", 'x = "one"')}
    theirs = {scout: role("b", "two", "three"), critic: role("b", "two"), gone: role("b"),
              lead: settings("b", effort="two", new=1), codex: toml("b", 'x = "two"', "y = 1"),
              unread: toml("b", 'x = "two"', "y = 1"), config: toml("b", 'x = "two"', "y = 1")}
    mine = {scout: role("x", "one", head="own: 1\n"), critic: role(None, "one"), lead: settings("x", effort="one", own=1),
            codex: toml("x", 'x = "one"', head="own = 1\n"), unread: toml("a", 'x = "one"', head="junk\n")}
    installed(project, {**old, TOOL: GREEN}, lines=tuple(path for path in old if path != config))  # config first joins lines here
    for path, raw in mine.items():
        put(project, path, raw)
    put(project, gone, None)
    named = models.made({**old, **mine, gone: None})
    put(project, models.REL, named if held == "made" else held) if held else put(project, models.REL, None)
    commit(project)
    release(new, {**theirs, TOOL: GREEN}, "1.1.0", lines=tuple(theirs))
    code, out = write(project, new)
    assert code == 0, out
    got = work(project)
    want = {scout: role("x", "two", "three", head="own: 1\n"), critic: role(None, "two"),
            lead: settings("x", effort="two", own=1, new=1), codex: toml("x", 'x = "two"', "y = 1", head="own = 1\n"),
            unread: toml("a", 'x = "two"', "y = 1", head="junk\n"), config: toml("a", 'x = "two"', "y = 1")}
    assert {path: got.get(path) for path in [*want, gone]} == {**want, gone: None}
    assert {path: got[rm.kept_name(path)] for path in want} == {path: theirs[path] for path in want}
    for path, yours in ((scout, "x"), (lead, "x"), (codex, "x"), (config, "a")):
        assert out.count("the release's default model in %s is b, yours stays %s\n" % (path, yours)) == 1, out
    assert got[models.REL] == (held if held == b"{" else named)
    for path in (critic, unread):
        assert ("%s names no model that the models file can hold: null in %s," % (path, models.REL) in out) == (held is None), out
    if held is None:
        doc = models.parse(got[models.REL])[0]
        assert (doc["claude"]["scout"], doc["claude"]["critic"], doc["claude"]["builder"], doc["codex"]["lead"]) == ("x", None, None, "a")
    commit(project)
    code, out = run(project, new)
    assert code == 0 and "the same version, nothing changed" in out and "default model" not in out, out


# expected from: forge/docs/install.md, "A model name never stops an update"; a value no judge has passed is not printed
def test_a_model_beside_a_changed_word(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    scout, critic = (".claude/agents/%s.md" % name for name in ("scout", "critic"))
    installed(project, {scout: role("a # old"), critic: role("a"), TOOL: GREEN}, lines=(scout, critic))
    put(project, scout, role("x # old"))
    put(project, critic, role("sk-planted"))
    put(project, models.REL, None)
    commit(project)
    release(new, {scout: role("b # new"), critic: role("b", "two"), TOOL: GREEN}, "1.1.0", lines=(scout, critic))
    code, out = write(project, new)
    assert code == 0 and work(project)[scout] == role("x # new"), out
    assert "yours stays (looks like a key, not printed)" in out and "%s names no model that the models file can" % critic in out
    assert "sk-planted" not in out, out


# expected from: forge/docs/install.md: a line both changed waits, a dropped model line too; the default is told while a release comes in
def test_a_dropped_model_and_a_page_of_the_project(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    scout, critic = (".claude/agents/%s.md" % name for name in ("scout", "critic"))
    installed(project, {scout: role("a"), TOOL: GREEN}, lines=(scout,))
    put(project, scout, role("x"))
    put(project, critic, role("own"))
    commit(project)
    release(new, {scout: role(None), critic: role("b"), TOOL: GREEN}, "1.1.0", lines=(scout, critic))
    code, out = run(project, new)
    assert code == 1 and "waits: %s" % scout in out, out
    code, out = write(project, new, "--keep-mine")
    assert code == 0 and work(project)[scout] == role("x") and out.count("yours stays own") == 1, out
    commit(project)
    assert "default model" not in run(project, new)[1]


# expected from: the models plan, section 5.1: a file joins `lines` under a project's own edit; the delivered text is this release's
def test_an_edited_file_joins_lines(tmp_path):
    project, new, last = (str(tmp_path / name) for name in "pnl")
    config = ".codex/config.toml"
    installed(project, {config: toml("a", 'x = "one"'), TOOL: GREEN}, lines=())
    put(project, config, toml("own", 'x = "one"'))
    commit(project)
    for folder, version, line in ((new, "1.1.0", "one"), (last, "1.2.0", "two")):
        release(folder, {config: toml("a", 'x = "%s"' % line), TOOL: GREEN}, version, lines=(config,))
        code, out = write(project, folder)
        assert code == 0 and work(project)[config] == toml("own", 'x = "%s"' % line) and "default model" not in out, out
        commit(project)


# expected from: section 5 (a new project gets the core alone) and section 2 step 8 (the files the start will make, in the code)
def test_install(tmp_path, template):
    project, new = str(tmp_path / "p"), str(template / "n")
    git(str(tmp_path), "init", "-q", "-b", "main", "p")
    args = ("--session", "s1", "--chat-language", "en", "--product", "Bread")
    put(project, ".git/info/exclude", b"/forge/worklist.yaml\n")
    code, out = run(project, new, *args)
    assert code == 0 and "git add -f: forge/worklist.yaml\n" in out and "an install" in out and "new: .codex/config.toml, CLAUDE.md, forge/CHANGELOG.md, forge/budgets.json, forge/new, forge/t" in out, out
    assert "the start will make: forge/worklist.yaml" in out and "forge/project/project.json" in out, out
    assert run(project, new, *args[:-1], "Cake")[1].splitlines()[-1] != out.splitlines()[-1]
    assert os.listdir(project) == [".git"]
    code, out = run(project, new)
    assert code == 1 and "--chat-language" in out and "--product" in out, out


# expected from: section 3 (a line gone to a file that stays yours; the workflow pair; a part not here), section 4 (L6, L8)
# and section 8 (a path git ignores)
def test_notes(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    flow, beside = "forge/start/ci.yml", ".github/workflows/forge-ci.yml"
    installed(project, {PAGE: text("a b k d e c f"), "AGENTS.md": text("z"), "forge/t": OLD, "forge/moved": OLD, flow: OLD,
                        ".claude/settings.json": b"{}\n"}, lines=(PAGE, "AGENTS.md"))
    put(project, PAGE, text("a k D e c f"))
    put(project, "forge/t", MINE)
    put(project, ".github/workflows/ci.yml", MINE)
    put(project, beside, OLD)
    put(project, ".git/info/exclude", b"forge/fresh\n")
    commit(project)
    release(new, {PAGE: text("a e f"), "AGENTS.md": text("z b d"), "forge/t": text("new c"), "forge/moved": OLD, flow: NEW,
                  "forge/fresh": NEW, ".claude/settings.json": b'{"model": "m", "hooks": {"PreCompact": [{"hooks": [{"command": "bake.py"}]}]}}'}, "1.1.0", lines=(PAGE, "AGENTS.md"), api=("forge/moved",))
    out = run(project, new, "--keep-mine")[1]
    for said in ("came to AGENTS.md, you had deleted it in CLAUDE.md: b",
                 "the release has the delivered text of CLAUDE.md in AGENTS.md: d",
                 "leaves CLAUDE.md; the release has it in forge/t, which stays yours: put it there by hand if you want it: c",
                 "forge/start/ci.yml, " + beside, "in a part that is not here: forge/moved", "not here: api (a thing)",
                 "not in your commits, change that line or git add -f: forge/fresh",
                 'hooks the host will run: .claude/settings.json: PreCompact, {"command": "bake.py"}, added',
                 'comes: .claude/settings.json: model: "m"'):
        assert said in out, out
    assert "workflows/ci.yml" not in out  # the project's own workflow is not named


# expected from: the first page of the release before install.py: a line that hides logs/ is named, the journal is kept there
@pytest.mark.parametrize("own, told", [(b"logs/\n", 1), (b"x\nlogs/*\n", 2),
                                       (b"logs/**\n*.jsonl\n!/logs/\n!/logs/journal/\n!/logs/journal/*.jsonl\n", 0), (b"logs/budget/\n", 0)])
def test_hidden_journal(tmp_path, own, told):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    installed(project, {PAGE: text("a")})
    put(project, ".git/info/exclude", own)
    release(new, {PAGE: text("a")})
    code, out = run(project, new)
    assert code == 0 and ("your commits: .git/info/exclude:%d: " % told in out) == ("git ignores logs/journal" in out) == (told > 0) and "the same version, nothing changed" in out, out


# expected from: section 5 and card N4's DoD: every line of a project's own files stands after the install, git shows only
# those changed, a run cut at a joined file is undone byte for byte, the next release leaves the lines
def test_first_meeting(tmp_path, monkeypatch):
    project, new, args = fresh_start(tmp_path)
    ours, config = ".claude/settings.json", ".codex/config.toml"

    def hook(command):
        return (json.dumps({"hooks": {"Stop": [{"hooks": [{"command": command}]}]}}) + "\n").encode()

    own = {PAGE: b"mine\n", IGNORE: b"keep/\n", ".gitattributes": b"*.bin binary\n", ours: hook("own.py"),
           ".github/workflows/ci.yml": b"name: own\n", config: b"own = 1\n"}
    for path, raw in own.items():
        put(project, path, raw)
    commit(project)
    put(project, ".git/hooks/pre-push", b"#!/bin/sh\n")
    files = {PAGE: b"rule\n", IGNORE: HEAD, ".gitattributes": HEAD, ours: hook("ring.py"), config: b"theirs = 1\n", TOOL: GREEN}
    release(new, files, lines=(PAGE, ours))
    before, real, calls = work(project), os.replace, []

    def held(*a):
        calls.append(a)
        if len(calls) == 4:  # joined files stand before it in the order of writing
            raise PermissionError(13, "Permission denied")
        real(*a)

    monkeypatch.setattr(os, "replace", held)
    code, out = write(project, new, *args)
    monkeypatch.undo()
    assert code == 1 and "not finished: " in out, out
    undone(project, [line.strip() for line in out.splitlines() if line.startswith("  git -C")])
    assert work(project) == before
    code, out = write(project, new, *args)
    assert code == 0 and "written and checked" in out and "yours, the new version is not in: " + config in out, out
    assert "own hooks stand in .git/hooks: pre-push;" in out and "the same input to both" in out, out
    assert "turns a CR LF into LF: *.bin binary; for a file" in out, out
    line = re.search(r"to both: (.*) <your own command>", out)[1].replace('forge/hooks/git/pre-push "$@"', "cat") + " cat"
    for refs in (b"", b"a b\nc d\n"):  # an empty line for no ref is a line the forge's hook refuses
        assert subprocess.run([shutil.which("sh"), "-c", line], input=refs, capture_output=True, check=True).stdout == refs * 2
    got = work(project)
    assert got[PAGE] == b"mine\n\nrule\n" and got[IGNORE] == HEAD + b"keep/\n" and b"*.bin binary\n" in got[".gitattributes"]
    assert b"own.py" in got[ours] and b"ring.py" in got[ours] and got[config] == own[config]
    status = subprocess.run(["git", "-C", project, "status", "--porcelain"], capture_output=True, text=True).stdout
    assert {line[3:] for line in status.splitlines() if line[:2] == " M"} == {PAGE, IGNORE, ".gitattributes", ours}
    commit(project)
    before = tree(project)
    code, out = run(project, new)
    assert code == 0 and "the same version, nothing changed" in out and config in out and tree(project) == before, out
    release(new, dict(files, **{PAGE: b"rule\nmore\n", IGNORE: b"*.bak\n# project lines\n"}), "1.1.0", lines=(PAGE, ours))
    assert write(project, new)[0] == 0
    got = work(project)
    assert got[PAGE] == b"mine\n\nrule\nmore\n" and got[IGNORE] == b"*.bak\n# project lines\nkeep/\n" and b"own.py" in got[ours]


# expected from: section 5: with tracked files and no .gitattributes the folders of the forge are kept; with none, the head alone
@pytest.mark.parametrize("tracked", [True, False])
def test_attributes_of_none(tmp_path, tracked):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    git(str(tmp_path), "init", "-q", "-b", "main", "p")
    if tracked:
        put(project, "own.txt", OLD)
        commit(project)
    release(new, {".gitattributes": HEAD})
    incoming = install.release_of(new)
    rows, _ = install.rows_of(incoming, install.project_of(project, incoming), False)
    after = {row.path: row.after for row in rows}[".gitattributes"]
    assert after.startswith(HEAD + b"* !text\nforge/** text=auto eol=lf\n") if tracked else after == HEAD
    if tracked:  # edge: a Windows checkout's CR LF, in a file of the forge and in one of the project's own beside it
        git(project, "config", "core.autocrlf", "true")
        put(project, ".gitattributes", after)
        crlf = {".claude/own.sh": b"a\r\n", "forge/t": b"b\r\n", "forge/b": b"\0\r\n"}
        for path, raw in crlf.items():
            put(project, path, raw)
        git(project, "add", "-A")
        held = [subprocess.run(["git", "-C", project, "show", ":" + path], capture_output=True).stdout for path in crlf]
        assert held == [b"a\n", b"b\n", b"\0\r\n"]


# expected from: section 5, Parts, the table's rows in order: brought and its key set; a deleted file named; a part gone
def test_parts(tmp_path):
    project, new = str(tmp_path / "p"), str(tmp_path / "n")
    api, key = "forge/api.md", "price_module"
    installed(project, {"forge/t": OLD, TOOL: GREEN})

    def held():
        got = work(project)
        parts = [part["id"] for part in rm.read(got[rm.MANIFEST])["parts"]]
        return parts, json.loads(got["forge/project/project.json"])[key]

    release(new, {"forge/t": OLD, TOOL: GREEN, api: NEW}, "1.1.0", api=(api,), keys={key: api})
    code, out = run(project, new, "--part", "core")
    assert code == 1 and "core is no part of this release; the parts: api;" in out, out
    assert "not here: api (a thing)" in run(project, new)[1]
    assert write(project, new, "--part", "api", "--part", "api")[0] == 0
    assert held() == (["api"], api)
    commit(project)
    data = "forge/project/project.json"
    put(project, data, work(project)[data].replace(b'"forge/api.md"', b"null"))
    commit(project)
    assert write(project, new, "--part", "api")[0] == 0 and held() == (["api"], api)  # asked for again: set again
    commit(project)
    put(project, api, None)
    commit(project)
    out = run(project, new)[1]
    assert "part api is not whole: " + api in out and "key %s of forge/project/project.json names %s" % (key, api) in out, out
    put(project, data, work(project)[data].replace(b'"forge/api.md"', b"null"))
    commit(project)
    assert "set in" not in run(project, new, "--part", "api")[1]  # its file is not there
    release(new, {"forge/t": OLD, TOOL: GREEN}, "1.2.0")
    assert write(project, new)[0] == 0 and held() == ([], None)


@pytest.mark.parametrize("shell", ["sh -c", "powershell -NoProfile -Command", "pwsh -NoProfile -Command"])
def test_quoted_names_in_a_shell(shell):
    exe, *rest = shell.split()
    if not shutil.which(exe):
        pytest.skip("no %s here" % exe)
    names = ["C:/plain name", "C:/O'Brien", "b/$HOME", "C:/My$HOME O'Brien !a%b", ".git's/$x"]
    code = " ".join(["& " * (exe != "sh") + install.quoted(sys.executable.replace(os.sep, "/")), "-c", "'import sys; print(ascii(sys.argv[1:]))'"]
                    + [install.quoted(n) for n in names])
    out = subprocess.run([shutil.which(exe), *rest, code], capture_output=True, check=True, timeout=120).stdout.decode()
    assert out.strip() == ascii(names)
