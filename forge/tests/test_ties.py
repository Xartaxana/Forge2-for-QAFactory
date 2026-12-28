# card: L-705ZSB
"""Data-joint tests of the ties check: one small git repository, an invented product.

expected from: the node draft forge/specs/20261227-forge-standalone-n1-data-file-spec.md, sections 6 and 8."""
import json
import os
from pathlib import Path

import pytest

import test_project
from test_project import GOOD, commit, doc, git, put
import project
import ratchets
import ties

clean_env = test_project.clean_env  # the autouse fixture holds here too


@pytest.fixture(scope="module")
def repo(tmp_path_factory):
    root = str(tmp_path_factory.mktemp("home"))
    git(root, "init", "-q")
    put(root, "CLAUDE.md", b"clean\n")
    commit(root, "no data file")
    return root


@pytest.fixture
def home(repo, monkeypatch):
    """The repository with its data file; what a row writes through `add` is removed after it."""
    monkeypatch.setattr(ratchets, "resolve", lambda *a, **k: None)  # the registry of records is not under test
    put(repo, project.REL, GOOD)
    added = {}  # a set in the order written

    def add(rel, content, track=True):
        put(repo, rel, content if isinstance(content, bytes) else content.encode("utf-8"))
        added[rel] = True
        if track:
            git(repo, "add", "-f", rel)

    add.root = repo
    yield add
    for rel in added:
        git(repo, "rm", "-q", "-f", "--cached", "--ignore-unmatch", rel)
        os.remove(os.path.join(repo, rel))
    if os.path.exists(os.path.join(repo, ties.SPEC.rel)):
        os.remove(os.path.join(repo, ties.SPEC.rel))


def run(capsys, root, *args):
    capsys.readouterr()
    code = ties.main(["--root", root] + list(args))
    return code, capsys.readouterr().out


@pytest.mark.parametrize("rel,text,line", [
    ("forge/tools/a.py", "x = 1\n# the CRUMB oven\n", "forge/tools/a.py:2: crumb"),
    (".claude/agents/a.md", "crumb\n" * 8, ".claude/agents/a.md:1: crumb, also lines 2, 3, 4, 5, 6 +2"),
    ("forge/project/deep/er/n.md", "crumb\n", None), ("README.md", "crumb\n", None),
    ("forge/specs/a.md", "crumb\n", None), ("forge/specs/deep/a.md", "crumb\n", "a.md:1: crumb"),  # `*` stays in its folder
    ("forge/a.md", "see Bakery/x\n", "forge/a.md:1: bakery"), ("forge/a.md", "bakery\\x\n", ":1: bakery"),
    ("forge/a.py", 'join("bakery", "tools")\n', ":1: bakery"), ("forge/a.py", "d['bakery']\n", ":1: bakery"),
    ("forge/a.md", "mybakery/ a.bakery/ x-bakery/ the bakery opens \"bakery shop\"\n", None),
])
def test_a_general_file_that_names_the_project_is_red(home, capsys, rel, text, line):
    home(rel, text)
    code, out = run(capsys, home.root)
    assert (code, line in out if line else "new:" not in out) == (1 if line else 0, True), out


@pytest.mark.parametrize("changes,args,code,piece", [
    ({"forge_home": False}, (), 0, "not judged here: forge_home is false"),
    ({"forge_home": False}, ("--home",), 1, "forge/project/project.json::forge_home"),
    ({"names": []}, (), 2, "no names"), ({"names": "x"}, (), 2, "key names"),
    ({"first_task": 0}, ("--home",), 0, "key first_task"),
])
def test_the_keys_decide_whether_it_judges(home, capsys, changes, args, code, piece):
    put(home.root, project.REL, doc(**changes))
    got, out = run(capsys, home.root, *args)
    assert got == code and out.count(piece) == 1, out


def test_no_git_cannot_judge(tmp_path, capsys):
    put(tmp_path, project.REL, GOOD)
    code, out = run(capsys, str(tmp_path))
    assert code == 2 and "git cannot list the files" in out


def test_the_baseline_holds_one_row_per_file_and_name(home, capsys):
    put(home.root, project.REL, doc(names=GOOD["names"] + [{"id": "loaf", "kind": "regex", "value": "хлеб" + chr(0xD83C)}]))
    home("forge/one.md", "crumb\ncrumb\n")
    home("forge/two.md", "crumb\n")
    assert run(capsys, home.root, "--update", "--record", "D-1")[0] == 0
    text = Path(home.root, ties.SPEC.rel).read_text(encoding="utf-8")
    assert [r["id"] for r in json.loads(text)["rows"]] == ["forge/one.md::crumb", "forge/two.md::crumb"] and "хлеб" in text
    assert run(capsys, home.root)[0] == 0
    home("forge/two.md", "clean\n")
    code, out = run(capsys, home.root)
    assert code == 1 and "stale: forge/two.md::crumb" in out
    assert run(capsys, home.root, "--update")[0] == 0
    assert "хлеб" in Path(home.root, ties.SPEC.rel).read_text(encoding="utf-8")  # both writers keep the letters as written
    assert run(capsys, home.root)[0] == 0
    home("forge/one.md", "clean\n")
    code, out = run(capsys, home.root)
    assert code == 2 and "scanner found nothing" in out
    put(home.root, project.REL, doc(names=[{"id": "crumb", "kind": "regex", "value": "oven"}]))
    code, out = run(capsys, home.root)
    assert code == 2 and "basis names" in out and "ratchet-raise: ties.json basis" in out


def test_what_is_not_judged(home, capsys):
    home("forge/loose.md", "crumb\n", track=False)
    home("forge/p.png", "crumb\n")
    home("forge/forge-words.yaml", "crumb\n")
    home(".gitignore", "a\n# project lines\ncrumb\n")
    code, out = run(capsys, home.root)
    assert code == 0 and "new:" not in out, out
    assert "files not judged (binary): forge/p.png" in out and "not judged: forge/forge-words.yaml (verbatim records)" in out
    home(".gitattributes", "crumb\n# project lines\n")
    home("forge/bad.md", b"\xff\n")
    code, out = run(capsys, home.root)
    assert code == 1 and ".gitattributes:1: crumb" in out and "new: forge/bad.md cannot parse" in out


def test_boundary_against_a_base_is_printed_and_judges_nothing(home, capsys):
    code, out = run(capsys, home.root, "--base", "HEAD")
    assert code == 0 and "born: " in out and "holds no forge/project/project.json" in out
    git(home.root, "add", project.REL)
    git(home.root, "commit", "-q", "-m", "data")
    put(home.root, project.REL, doc(project_files=GOOD["project_files"] + ["forge/oven/**"], names=GOOD["names"][:1]))
    code, out = run(capsys, home.root, "--base", "HEAD")
    assert code == 0 and "boundary: project_files + forge/oven/**" in out and "boundary: names - " in out, out
    git(home.root, "reset", "-q", "--hard", "HEAD~1")


def test_a_closed_baseline_is_not_born_again(home, capsys):
    home("forge/one.md", "crumb\n")
    assert run(capsys, home.root, "--update", "--record", "D-1")[0] == 0
    code, out = run(capsys, home.root, "--base", "HEAD")
    assert code == 1 and "none is born again" in out, out
