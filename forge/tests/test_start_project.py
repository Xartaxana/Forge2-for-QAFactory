# card: L-705ZSB
"""Node N7: one run of start_project.py starts a project. Every tree here is its own; the tool is never called without --root."""
import json
import os
import shutil
import subprocess
import sys

import pytest

for part in ("tools", "hooks"):
    sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), part))

import journal
import project
import secret_scan
import start_project
import test_project
import words
from helpers import SECRET_TABLE
from test_token_tools import BASE, run

clean_env = test_project.clean_env  # the autouse fixture: the CI road sets FORGE_BASE for every job

# the targets in the order of writing, from section 2.3 of the node's draft and section 7 of the phase 2 spec, never read from TARGETS
WORKFLOW, BESIDE = ".github/workflows/ci.yml", ".github/workflows/forge-ci.yml"
NINE = ["forge/worklist.yaml", "forge/owner-words.yaml", "forge/worklist-rows.yaml", "forge/BOOT.md", "forge/project/COORDINATOR.md",
        "forge/project/ROLES.md", "forge/project/PRINCIPLES.md", "forge/project/models.json", WORKFLOW, "forge/project/project.json"]
SHIPPED = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "start", "ci.yml")


def git(root, *args):
    subprocess.run(["git", "-C", str(root), "-c", "user.email=a@b", "-c", "user.name=n"] + list(args), check=True, capture_output=True)


def new_repo(root):
    root.mkdir()
    git(root, "init", "-q")
    return root


def start(root, session="s1", language="en", product="Bread", *more):
    return start_project.main(["--root", str(root), "--session", session, "--chat-language", language, "--product", product, *more])


def tree(root):
    return {p.relative_to(root).as_posix(): p.read_bytes() if p.is_file() else None for p in root.rglob("*") if ".git" not in p.parts}


# expected from: section 5 of the draft, rows 1 to 9 (the key count: every key of project.py, one more than the draft counted)
def test_a_new_project_works_after_one_run(tmp_path, monkeypatch):
    monkeypatch.setenv("CLAUDE_CONFIG_DIR", str(tmp_path / "cfg"))
    root = new_repo(tmp_path / "новый проект")

    def call(tool, *args, stdin=b""):
        code, out = run(tool, list(args), root, stdin=stdin, cwd=str(root))
        assert code == 0, (tool, args, out)
        return out
    call("start_project.py", "--session", "s1", "--chat-language", "ru", "--product", "Хлеб")
    out = call("project.py", "check")
    assert out.count("not there:") == 8 and "project: green, %d keys" % len(project.KEYS) in out, out
    (root / "forge" / "PRINCIPLES.md").write_text("- P1: bake.\n", encoding="utf-8")
    (root / "forge" / "refs.json").write_text('{"card_id": "A<n>", "scan": [{"glob": "forge/*.md"}]}', encoding="utf-8")
    git(root, "add", "-A")
    out = call("../hooks/session_start.py", stdin=b'{"source": "startup", "session_id": "s1"}')
    assert "what this project builds" in out and "forge/project/COORDINATOR.md" in out and "product design:" not in out and "other repos:" not in out, out
    out = call("words.py", "check")
    assert "0 citations" in out and "red:" not in out, out
    assert "red:" not in call("worklist.py", "check") and call("worklist.py", "list").strip() == ""
    assert "no cards yet: not judged" in call("refs.py", "check")
    out = call("dispatch.py", *BASE, "--owns", "forge/x.py (new)")
    task = "t-1" + journal.tag_of("s1")
    assert out.startswith("task: %s\n" % task) and '"seed": "first_task 1; ' in out, out
    call("journal.py", "--event", "dispatch", "--task", task, "--session", "s1", "--note", "role:builder handle:a")
    assert task + "@s1" in call("journal.py", "open")
    call("worklist.py", "--session", "s1", "add", "--kind", "task", "--topic", "product", "--source", "session:s1", "--feature", "start",
         "--title-ru", "первая", "--text", "first", "--priority", "P1")
    assert journal.tag_of("s1") in call("worklist.py", "list")
    for part in ("tools", "board"):  # as in a real project: refs.py asks the root's own list tool
        shutil.copytree(os.path.join(os.path.dirname(os.path.dirname(journal.__file__)), part), root / "forge" / part)
    assert "no cards yet: card ids not judged" in call("refs.py", "check")
    (root / "forge" / "specs").mkdir()
    (root / "forge" / "specs" / "a.md").write_text("### A1 first\n", encoding="utf-8")
    git(root, "add", "-A")
    call("refs.py", "check")


# expected from: section 2.3 (Look) and the dispatch's edges: any target that stands refuses the whole run, nothing is created
@pytest.mark.parametrize("files, folders", [*(([rel], []) for rel in NINE if rel != WORKFLOW),
                                            (["forge/BOOT.md"], ["forge/worklist.yaml"]), ([*NINE, BESIDE], []),
                                            # a project begun before models.json: git never held it, no line sends a person to fetch it
                                            ([*(rel for rel in NINE if rel != "forge/project/models.json"), BESIDE], [])])
def test_a_standing_target_refuses_the_run(tmp_path, capsys, files, folders):
    root = new_repo(tmp_path / "r")
    for rel in folders:
        (root / rel).mkdir(parents=True)
    for rel in files:
        (root / rel).parent.mkdir(parents=True, exist_ok=True)
        (root / rel).write_bytes(b"")
    before = tree(root)
    there = [rel for rel in (BESIDE if x == WORKFLOW and x in files else x for x in NINE) if rel in files + folders]
    assert start(root) == 2 and tree(root) == before
    out = capsys.readouterr().out
    gone = set(NINE) - set(files) - {"forge/project/models.json"}
    assert "%d of 10 targets exist: %s\n" % (len(there), ", ".join(there)) in out and ("not there:" in out) == bool(gone), out


# expected from: section 2.3 (a fault after the look, and a cut); the data file is written last
@pytest.mark.parametrize("n", range(10))
def test_a_run_cut_at_each_write_names_what_stands(tmp_path, capsys, monkeypatch, n):
    root, real, calls = new_repo(tmp_path / "r"), words.create_empty, []

    def cut(*args):
        calls.append(args)
        if len(calls) > n:
            raise OSError("disk full")
        return real(*args)
    monkeypatch.setattr(words, "create_empty", cut)
    assert start(root) == 1
    out = capsys.readouterr().out
    assert "not finished: %s: disk full; written: %s; remove what is written, and %s if it stands, then run again\n" % (
        NINE[n], ", ".join(NINE[:n]) or "none", NINE[n]) in out
    monkeypatch.setattr(words, "create_empty", real)
    assert start(root) == (2 if n else 0)
    assert not n or "%d of 10 targets exist: %s\n" % (n, ", ".join(NINE[:n])) in capsys.readouterr().out


def test_a_file_another_run_made_is_not_named_for_removal(tmp_path, capsys, monkeypatch):  # expected from: section 2.3 (two runs at once)
    root = new_repo(tmp_path / "r")
    monkeypatch.setattr(words, "create_empty", lambda *args: "it exists")
    assert start(root) == 1
    assert "forge/worklist.yaml: it exists; written: none; remove what is written, then run again" in capsys.readouterr().out


def test_a_file_in_place_of_a_folder(tmp_path, capsys):  # expected from: section 6, `forge/project` is a file
    root = new_repo(tmp_path / "r")
    (root / "forge").mkdir()
    (root / "forge" / "project").write_bytes(b"x")
    assert start(root) == 1 and (root / "forge" / "project").read_bytes() == b"x"
    out = capsys.readouterr().out
    assert "not finished: forge/project: " in out and "written: none; remove what is written, then run again" in out


# expected from: section 2.2 and section 2.1: the refused roots, and every problem of one call at once
def test_refused_roots_and_arguments(tmp_path, capsys):
    main = new_repo(tmp_path / "m")
    git(main, "commit", "-q", "--allow-empty", "-m", "x")
    git(main, "worktree", "add", "-q", str(tmp_path / "w"), "-b", "w/d")
    (tmp_path / "plain").mkdir()
    for name, said in (("w", " with the same arguments"), ("plain", "run git init there first"), ("absent", "is no folder")):
        assert start(tmp_path / name) == 2 and said in capsys.readouterr().out
    assert os.listdir(tmp_path / "plain") == [] and not (tmp_path / "absent").exists() and not (tmp_path / "w" / "forge").exists()
    assert start(main, "a b", "EN", " ") == 2 and start(main, product="a\nb") == 2 and not (main / "forge").exists()
    out = capsys.readouterr().out
    assert out.startswith("3 problems in one call") and all(w in out for w in ("session id", "--chat-language:", "--product:")), out


@pytest.mark.parametrize("head, told", [("refs/heads/trunk", True), ("refs/heads/main", False), (None, False)])
def test_a_trunk_that_is_not_main_is_told(tmp_path, capsys, head, told):  # expected from: fix round spec K; unborn counts
    root = new_repo(tmp_path / "r")
    git(root, "symbolic-ref", "HEAD", head or "refs/heads/trunk")
    if not head:
        git(root, "commit", "-qm", "x", "--allow-empty"), git(root, "checkout", "-q", "--detach")
    assert start(root) == 0 and ("git branch -m <your trunk> main" in capsys.readouterr().out) == told


# expected from: section 2.4 (the data file's values) and section 3 (the headings of ROLES.md; the name stands in no page)
@pytest.mark.parametrize("language, product", [("en", "Bread"), ("de", '"П5" & P5')])
def test_the_data_file_and_the_pages(tmp_path, capsys, language, product):
    root = new_repo(tmp_path / "r")
    (root / ".claude/agents").mkdir(parents=True)
    (root / ".claude/agents/scout.md").write_bytes(b"---\nmodel: own-1\n---\n")
    (root / ".claude/agents/critic.md").write_bytes(b"---\nname: own\n---\n")
    assert start(root, language=language, product=product) == 0
    assert capsys.readouterr().out.count("names no model that the models file can hold") == 1
    assert json.loads((root / "forge/project/models.json").read_bytes())["claude"]["scout"] == "own-1"
    data, problems = project.load(str(root))
    assert problems == [] and set(data) == set(project.KEYS) and data["dispatch_module"] is None and data["product_scope"] == "project" and data["journal_tokens"] is True
    assert (data["forge_home"], data["first_task"], data["chat_language"], data["board_areas"][0]["label"]) == (False, 1, language, product)
    assert data["code"] == [{"path": "forge/tests", "uses": ["tests"]}] and data["calibration_tool"] == "forge/tools/calibration.py"
    assert {".github/workflows/**", "forge/remote.json"} <= set(data["project_files"])
    assert not [rel for rel in NINE[:7] if product in (root / rel).read_text(encoding="utf-8")]
    heads = [x for x in (root / "forge/project/ROLES.md").read_text(encoding="utf-8").splitlines() if x.startswith("## ")]
    assert heads == ["## Worker duties", *("## " + role for role in journal.ROLES)]


# expected from: the phase 2 spec, section 7 (the table is a file of the release; a copy without it brings it itself)
@pytest.mark.parametrize("shipped", [True, False])
def test_the_secret_table(tmp_path, capsys, shipped):
    root = new_repo(tmp_path / "r")
    if shipped:
        (root / "forge").mkdir()
        (root / "forge" / "secret-patterns.yaml").write_text(SECRET_TABLE, encoding="utf-8")
    assert start(root) == 0
    out = capsys.readouterr().out
    assert ("before the first commit: bring forge/secret-patterns.yaml" in out) != shipped and "a commit made before it is not checked" in out
    if shipped:
        assert secret_scan.load_table(str(root))


# expected from: the phase 2 spec, section 7, the row CI: a ci.yml of the project's own is not touched
def test_a_workflow_of_the_projects_own(tmp_path, capsys):
    root = new_repo(tmp_path / "r")
    (root / ".github/workflows").mkdir(parents=True)
    (root / WORKFLOW).write_bytes(b"mine")
    (root / "forge").mkdir()
    (root / "forge/remote.json").write_bytes(b"{}")  # brought by hand: nobody is told to write it
    assert start(root) == 0 and (root / WORKFLOW).read_bytes() == b"mine"
    with open(SHIPPED, "rb") as fh:
        assert (root / BESIDE).read_bytes() == fh.read()
    out = capsys.readouterr().out
    assert out.count("the forge's workflow is %s; if yours has a job all-green too, rename" % BESIDE) == 1 and "with the keys origin" not in out, out


# expected from: the trial of a started project on GitHub, 28.12.2026: hooks committed from Windows had no executable bit
@pytest.mark.parametrize("ignored", [False, True])
def test_the_git_hooks_are_staged_with_the_bit(tmp_path, capsys, ignored):
    root = new_repo(tmp_path / "r")
    git(root, "config", "core.fileMode", "false")  # what `git init` sets on Windows
    hook, page = "forge/hooks/git/pre-push", "forge/hooks/git/a.md"  # and no manifest: a copy made by hand
    (root / hook).parent.mkdir(parents=True)
    (root / hook).write_bytes(b"#!/bin/sh\n")
    (root / page).write_bytes(b"x")
    if ignored:
        (root / ".gitignore").write_bytes(b"forge/hooks/\n")
    assert start(root) == 0
    out = capsys.readouterr().out
    if ignored:
        assert "before the first commit: git add --chmod=+x -- %s; " % hook in out and "staged with" not in out, out
        return
    assert "staged with the right to run: %s\n" % hook in out, out
    assert os.access(root / hook, os.X_OK)  # says something on Linux and macOS alone, where git looks at the file on the disk
    git(root, "add", "-A")
    modes = {line.split("\t")[1]: line[:6] for line in journal.git_text(str(root), ["ls-files", "-s"])[0].splitlines()}
    assert (modes[hook], modes[page]) == ("100755", "100644")


# expected from: section 7, `--origin`, and the three keys `pre-push` requires (the row forge/remote.json)
@pytest.mark.parametrize("origin, ok", [
    ("https://github.com/me/bread.git", True), ("git@github.com:me/bread.git", True), ("ssh://git@host:22/me/bread", True),
    ("https://me:s3cret@github.com/me/bread", False), ("https://me:12/s3cret@host/bread", False), ("HTTPS://s3cret@host/bread", False), ("", False),
    ("https://h.io/me/bread?access_token=s3cret", False), ("https://h.io/bread#s3cret", False), ("https://s3cret%40h.io/me/bread", False),
    ("git@https://me:s3cret@h.io/bread", False), ("git+https://s3cret@h.io/bread", False), ("https://h.io/my%20shop/bread", True),
    ("https://github.com", False), ("bread", False), (None, True)])
def test_origin(tmp_path, capsys, origin, ok):
    root = new_repo(tmp_path / "r")
    assert start(root, "s1", "en", "Bread", *([] if origin is None else ["--origin", origin])) == (0 if ok else 2)
    out = capsys.readouterr().out
    assert "s3cret" not in out and ("with the keys origin" in out) == (origin is None), out
    path = root / "forge/remote.json"
    assert path.exists() == (ok and origin is not None) and (root / "forge/project/project.json").exists() == ok
    if path.exists():
        assert json.loads(path.read_bytes()) == {"origin": origin, "measure_cleared": None, "old_roots": []}


PARTS = [{"id": "api", "gives": "g", "keys": {}}, {"id": "other-vendor", "gives": "g", "keys": {"other_vendor_adapter": "forge/a.py"}}]
FILES = [{"path": path, "sha256": "0" * 64, "part": word}
         for path, word in (("forge/api.md", "api"), ("forge/a.py", "other-vendor"), ("forge/b.py", "other-vendor"))]


def manifest(**changes):
    top = {"schema": "forge-manifest/1", "version": "1.0.0", "source": "0" * 40, "digest": "0" * 64}
    return json.dumps({**top, "parts": PARTS, "files": FILES, **changes}).encode()


def row(**changes):
    return manifest(files=[dict(FILES[0], **changes), *FILES[1:]])


# expected from: phase 3, node N1 (the judge gains these forms; a later release may add a key); section 7, the table of the manifest's states: (the manifest, the files gone, exit, the output holds, the adapter)
@pytest.mark.parametrize("raw, gone, code, said, adapter", [
    (manifest(), [], 0, "parts: api, other-vendor\n", "forge/a.py"),
    (manifest(parts=[]), [], 0, "parts: none, the core alone\n", None),
    (None, [], 0, "parts not judged: no forge/manifest.json, this copy is no release\n", None),
    (manifest(), ["forge/b.py"], 0, "parts: api\npart other-vendor is not whole: forge/b.py is gone\n", None),
    (manifest(), ["forge/a.py", "forge/b.py"], 0, "parts: api\n", None),
    (b"", [], 2, "take the release again", None),
    (manifest()[:40], [], 2, "take the release again", None),
    (b"parts", [], 2, "take the release again", None),
    (manifest(schema="forge-manifest/2"), [], 2, "take the release again", None),
    (manifest(parts=[dict(PARTS[0], keys={"oven": "forge/api.md"})]), [], 2, "take the release again", None),
    (manifest(parts=[dict(PARTS[0], keys={"calibration_tool": "forge/a.py"})]), [], 2, "take the release again", None),
    (manifest(parts=[dict(PARTS[0], keys={"chat_language": "forge/api.md"})]), [], 2, "take the release again", None),
    (row(by="lines", exec=True, until="# project lines", new=None, **{"from": "1.0.0-rc.1"}), [], 0, "parts: api, other-vendor\n", "forge/a.py"),
    (manifest(version="v1"), [], 2, "version: must be", None),
    (manifest(digest=None), [], 2, "digest: must be", None),
    (manifest(source="HEAD"), [], 2, "source: must be", None),
    (row(sha256=None), [], 2, "files: row 1: sha256", None),
    (row(sha256=7), [], 2, "files: row 1: sha256", None),
    (row(sha256="0" * 63), [], 2, "files: row 1: sha256", None),
    (row(sha256="A" * 64), [], 2, "files: row 1: sha256", None),
    (manifest(files=[*FILES, FILES[0]]), [], 2, "forge/api.md and forge/api.md: one path twice", None),
    (manifest(files=[*FILES, dict(FILES[0], path="forge/API.md")]), [], 2, "forge/api.md and forge/API.md: one path twice", None),
    (row(by="words"), [], 2, "by of forge/api.md", None),
    (row(until="# mine"), [], 2, "until of forge/api.md", None),
    (row(exec=False), [], 2, "exec of forge/api.md", None),
    (row(exec=1), [], 2, "exec of forge/api.md", None),
    (row(**{"from": "v1"}), [], 2, "from of forge/api.md", None),
    (row(**{"from": 1}), [], 2, "from of forge/api.md", None),
    (manifest()[:-1] + b', "files": []}', [], 2, "a key stands twice", None),
])
def test_the_manifest(tmp_path, capsys, raw, gone, code, said, adapter):
    root = new_repo(tmp_path / "r")
    for row in FILES:
        (root / row["path"]).parent.mkdir(exist_ok=True)
        if row["path"] not in gone:
            (root / row["path"]).write_bytes(b"x")
    if raw is not None:
        (root / "forge/manifest.json").write_bytes(raw)
    (root / "forge/VERSION").write_bytes(b"1.2.3\n")
    before = tree(root)
    assert start(root) == code
    out = capsys.readouterr().out
    assert said in out and ("not whole" in out) == ("not whole" in said), out
    if code:
        assert tree(root) == before
    else:
        assert project.load(str(root))[0]["other_vendor_adapter"] == adapter and "forge version 1.2.3\n" in out
