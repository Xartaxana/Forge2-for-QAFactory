# card: L-705ZSB
"""Node N7: one run of start_project.py starts a project. Every tree here is its own; the tool is never called without --root."""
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

# the targets in the order of writing, from section 2.3 of the node's draft, never read from TARGETS
EIGHT = ["forge/worklist.yaml", "forge/owner-words.yaml", "forge/worklist-rows.yaml", "forge/BOOT.md", "forge/project/COORDINATOR.md",
         "forge/project/ROLES.md", "forge/project/PRINCIPLES.md", "forge/project/project.json"]


def git(root, *args):
    subprocess.run(["git", "-C", str(root), "-c", "user.email=a@b", "-c", "user.name=n"] + list(args), check=True, capture_output=True)


def new_repo(root):
    root.mkdir()
    git(root, "init", "-q")
    return root


def start(root, session="s1", language="en", product="Bread"):
    return start_project.main(["--root", str(root), "--session", session, "--chat-language", language, "--product", product])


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
    assert out.count("not there:") == 5 and "project: green, %d keys" % len(project.KEYS) in out, out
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
@pytest.mark.parametrize("files, folders", [*(([rel], []) for rel in EIGHT), (["forge/BOOT.md"], ["forge/worklist.yaml"]), (EIGHT, [])])
def test_a_standing_target_refuses_the_run(tmp_path, capsys, files, folders):
    root = new_repo(tmp_path / "r")
    for rel in folders:
        (root / rel).mkdir(parents=True)
    for rel in files:
        (root / rel).parent.mkdir(parents=True, exist_ok=True)
        (root / rel).write_bytes(b"")
    before = tree(root)
    there = [rel for rel in EIGHT if rel in files + folders]
    assert start(root) == 2 and tree(root) == before
    out = capsys.readouterr().out
    assert "%d of 8 targets exist: %s\n" % (len(there), ", ".join(there)) in out and ("not there:" in out) == (len(there) < 8), out


# expected from: section 2.3 (a fault after the look, and a cut); the data file is written last
@pytest.mark.parametrize("n", range(8))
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
        EIGHT[n], ", ".join(EIGHT[:n]) or "none", EIGHT[n]) in out
    monkeypatch.setattr(words, "create_empty", real)
    assert start(root) == (2 if n else 0)
    assert not n or "%d of 8 targets exist: %s\n" % (n, ", ".join(EIGHT[:n])) in capsys.readouterr().out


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
def test_the_data_file_and_the_pages(tmp_path, language, product):
    root = new_repo(tmp_path / "r")
    assert start(root, language=language, product=product) == 0
    data, problems = project.load(str(root))
    assert problems == [] and set(data) == set(project.KEYS) and data["dispatch_module"] is None and data["code"] == []
    assert (data["forge_home"], data["first_task"], data["chat_language"], data["board_areas"][0]["label"]) == (False, 1, language, product)
    assert not [rel for rel in EIGHT[:7] if product in (root / rel).read_text(encoding="utf-8")]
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
    assert ("before the first commit: bring forge/secret-patterns.yaml" in capsys.readouterr().out) != shipped
    if shipped:
        assert secret_scan.load_table(str(root))
