# card: L-705ZSB
"""The release build on a scratch home with an invented data file; expected values from the phase 2 spec, sections 3, 4 and 8."""
import hashlib
import json
import os
import shutil
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))

import forge_build
import start_project
import test_project
import words

clean_env = test_project.clean_env  # the autouse fixture: the CI road sets FORGE_BASE for every job

CYRILLIC = "forge/board/" + "".join(map(chr, (1055, 1077, 1095, 1100))) + " 1.cmd"  # a Russian word and a space
DATA = {"schema": "forge-build/1",
        "add": [{"from": "forge/project/LICENSE", "to": "forge/LICENSE", "part": "core"},
                {"from": "forge/project/page.md", "to": "README.md", "part": "page"}],
        "parts": [{"id": "bread", "gives": "bread", "files": ["forge/tools/bread.py"], "keys": {"calibration_tool": "forge/tools/bread.py"}}],
        "must": ["forge/docs/README.md"], "next": ["the next step"], "lines": ["forge/tools/bread.py"]}
HOME = {"forge/forge-build.json": json.dumps(DATA),
        "forge/VERSION": "1.0.0-alpha.1\n",
        "forge/CHANGELOG.md": "# Changelog of the forge\n\n## 1.0.0-alpha.1\n\n- bread\n",
        "forge/docs/README.md": "read\n",
        "forge/tools/oven.py": "bake\r\n",
        "forge/tools/bread.py": "loaf\n",
        CYRILLIC: "open\n",
        ".gitignore": "logs/\n# project lines\nsrc/\n",
        ".gitattributes": "* -text\n# project lines",
        "forge/project/LICENSE": "free\n",
        "forge/project/page.md": "[read](forge/docs/README.md) [loaf](forge/tools/bread.py)\n",
        "forge/project/project.json": json.dumps({**json.loads(start_project.data_text("Bakery", "en")),
                                                  "project_files": ["forge/project/**", "src/**"]})}
SHIPPED = {**{p: t.encode() for p, t in HOME.items() if not p.startswith("forge/project/")},
           ".gitignore": b"logs/\n# project lines\n", ".gitattributes": b"* -text\n# project lines\n",
           "forge/LICENSE": b"free\n", "README.md": HOME["forge/project/page.md"].encode()}


def git(root, *args, feed=None):
    return subprocess.run(["git", "-C", str(root), "-c", "user.email=a@b", "-c", "user.name=n", "-c", "core.autocrlf=false", *args],
                          check=True, capture_output=True, input=feed).stdout.decode("utf-8").strip()


def commit(root, files=None, data=None, index=()):
    """Write (None: delete) the files and commit; data: keys changed in the data file; index: (mode, path, text) with no file."""
    for path, text in {**(files or {}), **({"forge/forge-build.json": json.dumps({**DATA, **data})} if data else {})}.items():
        target = root / path
        target.parent.mkdir(parents=True, exist_ok=True)
        target.unlink() if text is None else target.write_bytes(text.encode())
    git(root, "add", "-A")
    for mode, path, text in index:
        blob = git(root, "hash-object", "-w", "--stdin", feed=text.encode())
        git(root, "update-index", "--add", "--cacheinfo", "%s,%s,%s" % (mode, blob, path))
    git(root, "commit", "-qm", "x", "--allow-empty")


@pytest.fixture(scope="module")
def template(tmp_path_factory):
    root = tmp_path_factory.mktemp("home")
    git(root, "init", "-q")
    git(root, "config", "core.protectNTFS", "false")  # git on Windows refuses the trailing-dot name of one row
    commit(root, HOME)
    (root / "forge/tools/oven.py").chmod(0o755)  # the disk too: where the system has the bit, the index alone reads as a change
    git(root, "update-index", "--chmod=+x", "forge/tools/oven.py")
    git(root, "commit", "-qm", "x")
    return root


@pytest.fixture
def home(template, tmp_path):
    return shutil.copytree(template, tmp_path / "home")


def build(capsys, home, out, *more):
    code = forge_build.main(["build", str(out), *more], root=home)
    got = capsys.readouterr()
    return code, got.out, got.err


def manifest(out):
    return json.loads((out / "forge/manifest.json").read_bytes())


def made(out):
    return {p.relative_to(out).as_posix(): p.read_bytes() for p in out.rglob("*") if p.is_file()}


# expected from: section 4 (the manifest), section 3 steps 3, 5 and 6 (parts, the cut, the digest record)
def test_build(home, tmp_path, capsys):
    code, out, err = build(capsys, home, tmp_path / "out")
    files = made(tmp_path / "out")
    doc = json.loads(files.pop("forge/manifest.json"))
    assert code == 0 and files == SHIPPED, err
    assert os.name == "nt" or os.access(tmp_path / "out/forge/tools/oven.py", os.X_OK)
    total = hashlib.sha256()
    for path in sorted(files):
        total.update(path.encode() + b"\0" + (b"1" if path == "forge/tools/oven.py" else b"0") + b"\0"
                     + {"README.md": b"page", "forge/tools/bread.py": b"bread"}.get(path, b"core") + b"\0"  # the part too
                     + (b"lines" if path == "forge/tools/bread.py" else b"") + b"\0"
                     + hashlib.sha256(files[path]).hexdigest().encode() + b"\n")
    assert out == total.hexdigest() + "\n"
    rows = {row.pop("path"): row for row in doc.pop("files")}
    want = {path: {"sha256": hashlib.sha256(raw).hexdigest(), "part": "core"} for path, raw in files.items()}
    want["README.md"]["part"], want["forge/tools/bread.py"]["part"] = "page", "bread"
    want["forge/tools/oven.py"]["exec"] = True
    want["forge/tools/bread.py"]["by"] = "lines"
    want[".gitignore"]["until"] = want[".gitattributes"]["until"] = "# project lines"
    assert rows == want and list(rows) == sorted(rows)
    assert doc == {"schema": "forge-manifest/1", "version": "1.0.0-alpha.1", "source": git(home, "rev-parse", "HEAD"),
                   "digest": out.strip(), "parts": [{k: DATA["parts"][0][k] for k in ("id", "gives", "keys")}]}
    assert "version 1.0.0-alpha.1, commit %s, %d files, parts: bread\n" % (doc["source"][:12], len(files) + 1) in err, err
    assert "the next step" in err and "not judged: no --against" in err and "not in the build" not in err and "absent:" not in err
    commit(home, {".gitignore": HOME[".gitignore"] + "more/\n", ".gitattributes": HOME[".gitattributes"] + "\nmore binary\n"})
    assert build(capsys, home, tmp_path / "below")[1] == out  # the parts above the markers did not change
    code, lean, err = build(capsys, home, tmp_path / "core", "--without", "bread", "--without", "bread")
    assert code == 0 and lean != out and "parts: none, the core alone" in err and "the next step" not in err and manifest(tmp_path / "core")["parts"] == []
    assert set(made(tmp_path / "core")) == {*files, "forge/manifest.json"} - {"forge/tools/bread.py"}
    (home / ".gitignore").write_bytes(forge_build.shaped(".gitignore", open(os.path.join(os.path.dirname(__file__), "../../.gitignore"), "rb").read()))
    git(home, "check-ignore", "-q", "logs/journal/.lock")  # this repository's own head, as cut (t-11411ZSB item 4)
    with open(os.path.join(os.path.dirname(__file__), "../forge-build.json"), "rb") as fh:  # the form pre-push reads (OWNER_LINE)
        assert any("owner-word: «go-ahead given» <YYYY-MM-DD>" in step for step in json.load(fh)["next"])


# expected from: R1 and section 8 (dirty, untracked, deleted, line ends, a replaced object, a commit that lands while the build runs)
def test_same_commit_same_bytes(home, tmp_path, capsys, monkeypatch):
    clean, source = build(capsys, home, tmp_path / "clean")[1], git(home, "rev-parse", "HEAD")
    (home / "forge/tools/oven.py").write_bytes(b"burnt")
    (home / "forge/new.md").write_bytes(b"x")
    (home / "forge/docs/README.md").unlink()
    (home / "forge/project/LICENSE").write_bytes(b"paid")  # a file of the project that ships by `add`
    (home / "src").mkdir()
    (home / "src/own.txt").write_bytes(b"x")
    git(home, "config", "core.autocrlf", "true")
    git(home, "replace", "HEAD:forge/tools/bread.py", "HEAD:forge/tools/oven.py")  # the commit's own object is built
    real = forge_build.listed

    def lands(*args):
        git(home, "commit", "-qam", "another")  # its tree is not the one the build began with
        return real(*args)
    monkeypatch.setattr(forge_build, "listed", lands)
    code, out, err = build(capsys, home, tmp_path / "dirty")
    assert (code, out) == (0, clean) and made(tmp_path / "dirty") == made(tmp_path / "clean")
    assert manifest(tmp_path / "dirty")["source"] == source != git(home, "rev-parse", "HEAD")
    assert "4 changed or untracked files of the release: forge/docs/README.md, forge/new.md, forge/project/LICENSE, forge/tools/oven.py\n" in err, err


def part(**changes):
    return {"parts": [{**DATA["parts"][0], **changes}]}


def added(to, source="forge/project/LICENSE"):
    return {"add": DATA["add"] + [{"from": source, "to": to, "part": "core"}]}


def odd_name(home):  # a name no system can pass as an argument: the raw bytes go to the index
    blob = git(home, "rev-parse", "HEAD:forge/tools/bread.py")
    git(home, "update-index", "--index-info", feed=b"100644 " + blob.encode() + b"\tforge/n\xff\n")
    git(home, "commit", "-qm", "x")


def lose_blob(home):
    blob = git(home, "rev-parse", "HEAD:forge/tools/bread.py")
    path = home / ".git/objects" / blob[:2] / blob[2:]
    path.chmod(0o666)
    path.unlink()


def page(path, raw=b"x\n"):
    """Commit a file with these bytes and name it in the key lines."""
    def done(home):
        (home / path).write_bytes(raw)
        commit(home, data={"lines": [path]})
    return done


# expected from: section 8, one row per refusal: (what is done to the home, the arguments, exit, what the line names)
REFUSED = {
    "no part": ({}, ["--without", "oven"], 1, "no part oven; the parts: bread"),
    "core is no part": ({}, ["--without", "core"], 1, "no part core"),
    "two parts": ({"data": {"parts": DATA["parts"] + [{**DATA["parts"][0], "id": "rye"}]}}, [], 2, "forge/tools/bread.py is named by the parts bread and rye"),
    "outside both": ({"files": {"top.txt": "x"}}, [], 2, "top.txt"),
    "unknown key of a part": ({"data": part(keys={"oven_tool": "forge/tools/bread.py"})}, [], 2, "part bread: key oven_tool"),
    "key value of no file": ({"data": part(keys={"calibration_tool": "forge/tools/oven.py"})}, [], 2, "key calibration_tool"),
    "part with no files": ({"data": part(files=[], keys={})}, [], 2, "part bread"),
    "part file absent": ({"data": part(files=["forge/tools/bread.py", "forge/tools/gone.py"])}, [], 2, "forge/tools/gone.py"),
    "part file of the project": ({"data": part(files=["forge/tools/bread.py", "forge/project/LICENSE"])}, [], 2, "forge/project/LICENSE"),
    "add.from absent": ({"data": added("forge/x", "forge/project/gone")}, [], 2, "forge/project/gone"),
    "add.to is general": ({"data": added("forge/tools/oven.py")}, [], 2, "forge/tools/oven.py"),
    "add.to twice": ({"data": added("forge/LICENSE")}, [], 2, "forge/LICENSE stands twice"),
    "add.to is the manifest": ({"data": added("forge/manifest.json")}, [], 2, "forge/manifest.json"),
    "add.to is a folder": ({"data": added("forge/board")}, [], 2, "forge/board is a file and a folder"),
    "path outside": ({"data": added("../x")}, [], 2, "../x leaves the repository"),
    "unknown key": ({"data": {"oven": 1}}, [], 2, "oven"),
    "missing key": ({"files": {"forge/forge-build.json": json.dumps({k: v for k, v in DATA.items() if k != "next"})}}, [], 2, "next"),
    "marker absent": ({"files": {".gitignore": "logs/\n"}}, [], 2, ".gitignore"),
    "marker twice": ({"files": {".gitignore": "# project lines\n# project lines\n"}}, [], 2, "stands 2 times"),
    "cut file absent": ({"files": {".gitignore": None}}, [], 2, ".gitignore"),
    "a link": ({"index": [("120000", "forge/link", "x")]}, [], 1, "forge/link"),
    "case": ({"index": [("100644", "forge/Tools/other.py", "x")]}, [], 1, "forge/Tools and forge/tools"),
    "trailing dot": ({"index": [("100644", "forge/docs./a.md", "x")]}, [], 1, "forge/docs."),
    "unwritable name": ({"index": [("100644", "forge/" + "n" * 300, "x")]}, [], 1, "forge/nnnn"),
    "broken link of the page": ({"files": {"forge/project/page.md": "[x](forge/gone.md)\n"}}, [], 1, "forge/gone.md"),
    "no changelog": ({"files": {"forge/CHANGELOG.md": None}}, [], 1, "forge/CHANGELOG.md"),
    "a name that is not UTF-8": (odd_name, [], 1, "a name is not UTF-8"),
    "blob lost": (lose_blob, [], 2, "forge/tools/bread.py"),
    "no HEAD": (lambda home: git(home, "update-ref", "-d", "HEAD"), [], 2, "git cannot name HEAD"),
    "add.part another word": ({"data": {"add": DATA["add"] + [{"from": "forge/VERSION", "to": "x", "part": "bread"}]}}, [], 2, "part is core or page"),
    "part id taken": ({"data": part(id="core")}, [], 2, "part core"),
    "another schema": ({"data": {"schema": "forge-build/2"}}, [], 2, "forge-build/1"),
    "data not JSON": ({"files": {"forge/forge-build.json": "{"}}, [], 2, "not valid JSON"),
    "data key twice": ({"files": {"forge/forge-build.json": '{"next": [], ' + json.dumps(DATA)[1:]}}, [], 2, "stands twice"),
    "a submodule": ({"index": [("160000", "forge/sub", "x")]}, [], 1, "forge/sub"),
    "a colon on Windows": pytest.param({"index": [("100644", "forge/a:b", "x")]}, [], 1, "forge/a:b",
                                       marks=pytest.mark.skipif(os.name != "nt", reason="a colon is a name elsewhere")),
    "no git": (lambda home: shutil.rmtree(home / ".git", onerror=lambda f, p, e: (os.chmod(p, 0o666), f(p))), [], 2, "git cannot name HEAD"),
    "against no checkout": ({}, ["--against", "{home}/forge"], 1, "is not the top"),
    "against itself": ({}, ["--against", "{home}"], 1, "is this repository"),
    "against an empty name": ({}, ["--against", ""], 1, "is not the top"),
    "lines absent": ({"data": {"lines": ["forge/gone.md"]}}, [], 2, "lines: forge/gone.md"),
    "lines twice": ({"data": {"lines": DATA["lines"] * 2}}, [], 2, "forge/tools/bread.py stands twice"),
    "lines of the project": ({"data": {"lines": ["forge/project/LICENSE"]}}, [], 2, "lines: forge/project/LICENSE"),
    "lines cut at a marker": ({"data": {"lines": [".gitignore"]}}, [], 2, "lines: .gitignore"),
    "lines with a tilde": (page("forge/a~b.md"), [], 2, "lines: forge/a~b.md"),
    "lines not UTF-8": (page("forge/x.md", b"\xff\n"), [], 2, "forge/x.md is no UTF-8 text"),
    "lines with CR LF": ({"data": {"lines": ["forge/tools/oven.py"]}}, [], 2, "forge/tools/oven.py is no UTF-8 text"),
    "lines with NUL": (page("forge/x.md", b"\0\n"), [], 2, "forge/x.md is no UTF-8 text"),
    # dispatch edges 10 and 8: a host's settings file of the release that is no hook file
    "settings cut": ({"files": {".claude/settings.json": "{"}}, [], 1, ".claude/settings.json is no hook file"),
    "settings empty": ({"files": {".codex/hooks.json": ""}}, [], 1, ".codex/hooks.json is no hook file"),
    "hooks of a group false": ({"files": {".claude/settings.json": '{"hooks": {"Stop": [{"hooks": false}]}}'}}, [], 1, "group hooks is not a list"),
    "hooks of a group 0": ({"files": {".codex/hooks.json": '{"hooks": {"Stop": [{"hooks": 0}]}}'}}, [], 1, "group hooks is not a list"),
}


@pytest.mark.parametrize("done, args, code, names", [r if hasattr(r, "marks") else pytest.param(*r) for r in REFUSED.values()], ids=REFUSED)
def test_refused(home, tmp_path, capsys, done, args, code, names):
    done(home) if callable(done) else done and commit(home, **done)
    got, out, err = build(capsys, home, tmp_path / "out", *[a.replace("{home}", str(home)) for a in args])
    assert (got, out) == (code, "") and names in err and "; door: " in err and err.count("\n") == 1, err
    assert os.listdir(tmp_path) == ["home"]  # nothing at OUT and no stage left


# expected from: the no-words-registry spec, section 5 and N4 edges 10 to 12: no file of a release cites a record
def test_a_record_cited_in_the_release(home, tmp_path, capsys):
    cfg = json.loads(HOME["forge/project/project.json"])
    cfg["project_files"].append(words.FORGE_REG)
    commit(home, {"forge/project/project.json": json.dumps(cfg), "forge/tests/test_bread.py": "W-401KQZ\n"})
    assert build(capsys, home, tmp_path / "bare")[0] == 0  # no registry at the commit: read as empty
    for files, code, names in (
            ({words.FORGE_REG: words.render([{"id": "W-401KQZ"}])}, 1, "forge/tests/test_bread.py:1: W-401KQZ: a general file"),
            ({words.FORGE_REG: "{"}, 2, words.FORGE_REG + ":1: broken syntax"),
            ({words.FORGE_REG: None, "forge/docs/W-402KQZ.md": "x"}, 1,
             "refused: a part in forge/forge-build.json or the name of a file: W-402KQZ: a general file"),
            ({"forge/project/page.md": "\nW-402KQZ\n"}, 1, "forge/project/page.md:2: W-402KQZ: a general file")):
        commit(home, files)
        got, out, err = build(capsys, home, tmp_path / "out")
        assert (got, out) == (code, "") and names in err and "; door: " in err and not (tmp_path / "out").exists(), err


def test_refused_out_made_meanwhile(home, tmp_path, capsys, monkeypatch):  # expected from: section 8, another run wins the name
    real = forge_build.write

    def also(stage, files):
        real(stage, files)
        (tmp_path / "out").mkdir()
        (tmp_path / "out/theirs").write_bytes(b"x")
    monkeypatch.setattr(forge_build, "write", also)
    code, out, err = build(capsys, home, tmp_path / "out")
    assert (code, out) == (1, "") and "cannot move the package to" in err and made(tmp_path / "out") == {"theirs": b"x"}, err
    assert sorted(os.listdir(tmp_path)) == ["home", "out"]


# expected from: section 8, OUT rows: today's texts of factory_build.py
@pytest.mark.parametrize("out, names", [("there", "there exists"), ("no/out", "is not a folder"), ("home/out", "is inside")])
def test_refused_folder(home, tmp_path, capsys, out, names):
    (tmp_path / "there").mkdir()
    code, _, err = build(capsys, home, tmp_path / out)
    assert code == 1 and names in err and "; door: " in err and sorted(os.listdir(tmp_path)) == ["home", "there"], err


LOG = "# Changelog of the forge\n\n"


# expected from: section 4 (the version's form, the changelog's top section, `must` with a mark and without)
@pytest.mark.parametrize("version, log, readme, code, names", [
    ("2.0.0", "## 2.0.0\n\n- x\n", "r", 0, "version 2.0.0, commit"),
    (None, None, "r", 2, "forge/VERSION"),
    ("1.0.0\n2", None, "r", 2, "<n>.<n>.<n>"),
    ("v1.0.0", None, "r", 2, "<n>.<n>.<n>"),
    ("2.0.0", "## 1.9.0\n\n- x\n", "r", 1, "`## 2.0.0`"),
    ("2.0.0", "## 2.0.0\n\n## 1.0.0\n\n- x\n", "r", 1, "`## 2.0.0`"),
    ("2.0.0-rc", "## 2.0.0-rc\n\n- x\n", None, 1, "forge/docs/README.md is absent and `must` names it"),
    ("2.0.0", "## 2.0.0\n\n- x\n", None, 1, "`must` names it"),
])
def test_version_and_changelog(home, tmp_path, capsys, version, log, readme, code, names):
    files = {"forge/VERSION": version, "forge/docs/README.md": readme, "forge/project/page.md": "no link\n"}
    commit(home, {**files, **({"forge/CHANGELOG.md": LOG + log} if log else {})})
    got, _, err = build(capsys, home, tmp_path / "out")
    assert got == code and names in err and (tmp_path / "out").exists() == (code == 0), err


# expected from: section 3, `--against`, and section 8 (the tag, a dirty checkout)
def test_against(home, tmp_path, capsys):
    build(capsys, home, tmp_path / "first")
    release = shutil.copytree(tmp_path / "first", tmp_path / "release")
    git(release, "init", "-q")
    git(release, "add", "-A")
    (release / "forge/tools/oven.py").chmod(0o644)
    git(release, "update-index", "--chmod=-x", "forge/tools/oven.py")
    git(release, "commit", "-qm", "x")
    err = build(capsys, home, tmp_path / "clean", "--against", str(release))[2]
    assert "is dirty" not in err and "\nA 0, D 0, M 1\n" in err, err  # only the bit the index there lost
    (release / "forge/LICENSE").write_bytes(b"other\n")
    git(release, "rm", "-q", "--cached", "forge/tools/bread.py")
    (release / "old.md").write_bytes(b"x")
    git(release, "add", "old.md")
    before = git(release, "status", "--porcelain")
    code, _, err = build(capsys, home, tmp_path / "out", "--against", str(release))
    assert code == 0 and git(release, "status", "--porcelain") == before, err
    assert "\nA forge/tools/bread.py\nD old.md\nM forge/LICENSE\nM mode forge/tools/oven.py\nA 1, D 1, M 2\n" in err, err
    assert "\ngit update-index --chmod=+x -- forge/tools/oven.py\n" in err and "is dirty" in err
    odd_name(release)  # git lists the name there, the comparison cannot read it
    code, _, err = build(capsys, home, tmp_path / "late", "--against", str(release))
    assert code == 2 and not (tmp_path / "late").exists(), err  # the rename is the last step
    git(release, "tag", "v1.0.0-alpha.1")
    code, _, err = build(capsys, home, tmp_path / "again", "--against", str(release))
    assert code == 1 and "the tag v1.0.0-alpha.1 exists" in err and not (tmp_path / "again").exists(), err


def link(at, to):
    """A link to a folder, made with no right of an administrator on Windows too."""
    if os.name == "nt":
        import _winapi
        _winapi.CreateJunction(str(to), str(at))
    else:
        os.symlink(to, at)


# expected from: phase 2 review, findings 1 and 5 (the whole mode of the index, no link on the disk, another repository's GIT_*)
def test_a_link_a_mode_and_a_foreign_git(home, tmp_path, capsys, monkeypatch):
    clean = build(capsys, home, tmp_path / "first")[1]
    release = shutil.copytree(tmp_path / "first", tmp_path / "release")
    git(release, "init", "-q")
    git(release, "add", "-A")
    git(release, "update-index", "--chmod=+x", "forge/tools/oven.py")
    blob = git(release, "rev-parse", ":forge/LICENSE")
    git(release, "update-index", "--cacheinfo", "120000,%s,forge/LICENSE" % blob)  # the disk holds the built bytes
    git(release, "commit", "-qm", "x")
    version = release / "forge/VERSION"  # the commit holds other bytes than the disk, and git is told not to look
    raw = version.read_bytes()
    version.write_bytes(b"9.9.9\n")
    git(release, "commit", "-qm", "y", "forge/VERSION")
    git(release, "update-index", "--assume-unchanged", "forge/VERSION")
    version.write_bytes(raw)
    shutil.move(release / "forge/docs", tmp_path / "docs")
    link(release / "forge/docs", tmp_path / "docs")
    other = tmp_path / "other"
    git(tmp_path, "init", "-q", str(other))
    for name, value in {"GIT_DIR": ".git", "GIT_WORK_TREE": "", "GIT_INDEX_FILE": ".git/index", "GIT_OBJECT_DIRECTORY": ".git/objects"}.items():
        monkeypatch.setenv(name, str(other / value))
    code, out, err = build(capsys, home, tmp_path / "out", "--against", str(release))
    assert (code, out) == (0, clean) and "\nM mode forge/LICENSE\nM staged forge/VERSION\nM link forge/docs/README.md\nA 0, D 0, M 3\n" in err, err


PERSON = """[user]
name = person
[commit]
gpgsign = true
[gpg]
program = no-such-gpg
[core]
hooksPath = no-such-hooks
[init]
templateDir = no-such-template
"""
PROBE = """import os, subprocess, sys
left = [k for k in ("GIT_DIR", "FORGE_BASE", "FORGE_SESSION") if k in os.environ]
who = subprocess.run(["git", "log", "-1", "--format=%an %ae"], capture_output=True, text=True).stdout.strip()
print("said by", who)
sys.exit(0 if not left and who == "prove prove@example.invalid" else "%s %s" % (left, who))
"""
CI = """import json, os, sys
if "matrix" in sys.argv:
    print(json.dumps({"include": [{"id": name} for name in open("forge/tools/entries").read().split()]}))
else:
    print("not judged: a row\\nok   bake  1.0 s\\ncuts not judged: a row\\nok   loaf  1.0 s\\n7 passed in 1 s")
    print("base", sys.argv[sys.argv.index("--base") + 1].strip("0") or "none", os.environ.get("GITHUB_ACTIONS"), *sys.argv[-1:])
"""
# stands for install.py: a dry run prints a code, the first one of an update stops, --write lays the release's files down
INSTALL = """import shutil, sys
from pathlib import Path
release = Path(sys.argv[0]).parents[2]
page, joins = Path(sys.argv[1], "forge/COORDINATOR.md"), "--keep-mine" in sys.argv and not (release / "forge/tools/lazy").exists()
mine = page.read_bytes() if "--session" not in sys.argv else b""
if "--session" not in sys.argv and "--keep-mine" not in sys.argv and not (release / "forge/tools/calm").exists():
    (release / "forge/tools/messy").exists() and page.write_bytes(b"half")
    sys.exit(print("waits: a line") or 1)
if "--write" not in sys.argv:
    sys.exit(print("no code" if (release / "forge/tools/mute").exists() else "plan code: 1"))
shutil.copytree(release, sys.argv[1], dirs_exist_ok=True)
if joins:
    page.write_bytes(mine.replace(b"three", b"three (the next version)").replace(b"- four\\n", b""))
if "--keep-mine" in sys.argv and (release / "forge/tools/later").exists():
    shutil.copy(release / "forge/tools/later", Path(sys.argv[1], "forge/tools/entries"))
"""
RULES = "- one\n- two\n- three\n- four\n- five\n"
ROOM = '{"rows": {"r": {"unit": "bytes", "paths": ["forge/COORDINATOR.md"], "ceiling": 9000}}}'
STUBS = {"forge/tools/install.py": INSTALL, "forge/COORDINATOR.md": RULES, "forge/budgets.json": ROOM, "forge/tools/probe.py": PROBE, "forge/tools/ci.py": CI,
         "forge/tools/entries": "quick suite",
         "forge/tools/red.py": "for n in range(70):\n    print('line', n)\nraise SystemExit(1)\n",
         "forge/tools/slow.py": "import time\ntime.sleep(60)\n"}
# the arguments, the check's names, what is replaced in the module, exit, what the output holds
PROVED = {
    "green": (["--no-tests"], ["probe.py"], {}, 0, ["tests not run: --no-tests", "ok git add, first commit: no output", "ok probe.py: said by prove", "prove: green", "not in the build",
                                                    "ok quick, first commit: not judged: a row [bake] | cuts not judged: a row [loaf] | 7 passed in 1 s | base none true quick\n",
                                                    "not run on the second commit: the tests and crap (the CI entry suite), nor on the first: --no-tests\n", "ok quick, second commit: "]),
    "a red check": (["--no-tests"], ["red.py", "probe.py"], {}, 1, ["red red.py: exit 1\nline 10\n", "ok probe.py", "prove: red: red.py\n"]),
    "with tests": ([], ["probe.py"], {}, 0, ["ok suite, first commit: ", "prove: green"]),
    "nothing but the suite": (["--no-tests"], ["probe.py"], {"entries": "suite"}, 1, ["red the entries of ci.py matrix, first commit: suite\n"]),
    "no suite entry": ([], ["probe.py"], {"entries": "quick"}, 1, ["red the entries of ci.py matrix, first commit: quick\n"]),
    "no end": (["--no-tests"], ["slow.py", "probe.py"], {"CAP_S": 5}, 1, ["red slow.py: no end in 5 s", "ok probe.py"]),
    "nothing starts": (["--no-tests"], ["probe.py"], {"PYTHON": "no-such-python"}, 1,
                       ["red install.py, the plan of the install: did not start", "red probe.py: did not start", "red git commit, first commit"]),
    "no such part": (["--without", "oven"], ["probe.py"], {}, 2, ["refused: no part oven; the parts: bread; door: "]),
    # edges 2, 3, 4 and 7 of dispatch t-11491ZSB, and section 10 of the phase 3 spec (the matrix read at each commit)
    "no plan code": (["--no-tests"], [], {"mute": "x"}, 1, ["red install.py, the install: no plan code", "red install.py, the update: no plan code"]),
    "no stop": (["--no-tests"], [], {"calm": "x"}, 1, ["red the stop: one line waits and nothing is written: 0 wait"]),
    "a stop that writes": (["--no-tests"], [], {"messy": "x"}, 1, ["red the stop: one line waits and nothing is written: 1 wait, git status:  M forge/COORDINATOR.md"]),
    "the release's lines do not come": (["--no-tests"], [], {"lazy": "x"}, 1, ["red the page after the update: forge/COORDINATOR.md does not hold"]),
    "an entry comes and one goes": (["--no-tests"], [], {"later": "fresh suite"}, 0,
                                    ["the matrix of the update adds: fresh; no longer has: quick\n", "ok fresh, second commit: ", "prove: green"]),
    "no page to change": (["--no-tests"], [], {"COORDINATOR.md": "- one\n"}, 2, ["cannot build here: forge/COORDINATOR.md has fewer than four"]),
    "no ceiling to raise": (["--no-tests"], [], {"budgets.json": '{"rows": {}}'}, 2, ["forge/budgets.json has no byte ceiling to raise"]),
}


# expected from: section 6 of the phase 2 spec (test_prove_names_the_red_step of section 9) and the eight edges of dispatch t-11384ZSB
@pytest.mark.parametrize("args, checks, instead, code, holds", PROVED.values(), ids=PROVED)
def test_prove_names_the_red_step(home, tmp_path, capsys, monkeypatch, args, checks, instead, code, holds):
    files = {name: text for name, text in instead.items() if not name.isupper()}
    where = {"COORDINATOR.md": "forge/", "budgets.json": "forge/"}
    commit(home, {**STUBS, **{where.get(name, "forge/tools/") + name: text for name, text in files.items()}})
    (home / "forge/tools/oven.py").write_bytes(b"burnt")  # not committed: the commit is proved
    (tmp_path / "scratch").mkdir()
    (tmp_path / ".gitconfig").write_text(PERSON)
    monkeypatch.setattr("tempfile.tempdir", str(tmp_path / "scratch"))
    for name, value in {"HOME": str(tmp_path), "GIT_DIR": "no-such-git", "FORGE_BASE": "0" * 40, "FORGE_SESSION": "s"}.items():
        monkeypatch.setenv(name, value)
    for name, value in {"CHECKS": checks, **instead}.items():
        if name not in files:
            monkeypatch.setattr(forge_build, name, value)
    got = forge_build.main(["prove", *args], root=home)
    said = "".join(capsys.readouterr())
    assert got == code and all(text in said for text in holds) and "line 9\n" not in said and "the next step" not in said, said
    assert "suite, second commit" not in said and ("ok suite," in said) == (code == 0 and not args), said
    assert (code == 2) == ("git init" not in said) and os.listdir(tmp_path / "scratch") == []  # a refused build runs no step


def test_prove_removes_the_folder_after_a_crash(home, tmp_path, monkeypatch):  # expected from: edge 4 of the dispatch
    commit(home, STUBS)
    monkeypatch.setattr("tempfile.tempdir", str(tmp_path))
    monkeypatch.setattr(forge_build, "fault_of", lambda *a: (_ for _ in ()).throw(KeyboardInterrupt()))
    with pytest.raises(KeyboardInterrupt):
        forge_build.main(["prove"], root=home)
    assert os.listdir(tmp_path) == ["home"]


SEES = """import json, subprocess, sys
if __name__ == "__main__":  # the rest of the module stays the real ci.py: the tools import its names
    read = lambda path: open(path, encoding="utf-8").read()
    if "matrix" in sys.argv:
        sys.exit(print(json.dumps({"include": [{"id": "quick"}]})))
    old = subprocess.run(["git", "show", sys.argv[sys.argv.index("--base") + 1] + ":forge/COORDINATOR.md"], capture_output=True, text=True).stdout
    doc = json.loads(read("forge/manifest.json"))
    print("base %s, sees %s %s %s %s" % (
        old.splitlines()[-1:], doc["version"], [part["id"] for part in doc["parts"]], read("forge/COORDINATOR.md").splitlines(),
        json.loads(read("forge/budgets.json"))["rows"]["r"]["ceiling"]))
    sys.exit(0)
"""


# expected from: edges 2 and 3 of dispatch t-11491ZSB (the four planted changes, the line both changed, --keep-mine); real tools
def test_prove_second_commit_is_a_real_update(home, capsys, monkeypatch):
    forge = os.path.join(os.path.dirname(__file__), "..")
    own = forge_build.project.read(str(forge_build.ROOT), ("project_files",))["project_files"]  # they ship in no release, and cite
    named = ["start/ci.yml", *(folder + "/" + name for folder in ("tools", "board")
                               for name in os.listdir(os.path.join(forge, folder))
                               if name.endswith(".py") and not forge_build.project.covers(own, "forge/%s/%s" % (folder, name)))]
    real = {"forge/" + name: open(os.path.join(forge, name), encoding="utf-8").read() for name in named}
    commit(home, {**STUBS, **real, "forge/tools/ci.py": SEES + real["forge/tools/ci.py"]}, data={"lines": ["forge/COORDINATOR.md"]})
    monkeypatch.setattr(forge_build, "CHECKS", ())
    got = forge_build.main(["prove", "--no-tests"], root=home)
    said = "".join(capsys.readouterr())
    before = "base [], sees 1.0.0-alpha.1 ['bread'] ['- one', '- two', '- three', '- four', '- five'] 9000"
    after = ("base [%r], sees 1.0.1 ['bread'] ['- one', '- two (ours)', '- three (the next version)', '- five', %r] 10000"
             % ((forge_build.OWN_LINE.decode(),) * 2))
    assert got == 0 and "ok quick, first commit: " + before in said and "ok quick, second commit: " + after in said, said
