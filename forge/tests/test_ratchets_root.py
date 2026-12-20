# card: C1-2
"""L-538LOQ: a measuring tool run from a cwd in another checkout is refused (exit 2); expected from the dispatch edges."""
import os
import subprocess
import sys

import pytest

TOOLS = os.path.join(os.path.dirname(os.path.dirname(__file__)), "tools")
sys.path.insert(0, TOOLS)
import ratchets  # noqa: E402


@pytest.fixture
def other(tmp_path, monkeypatch):
    repo = tmp_path / "other repo"  # a space in the path: same rule
    (repo / "sub").mkdir(parents=True)
    subprocess.run(["git", "init", "-q", str(repo)], check=True)
    return repo


def test_foreign_cwd_refused_naming_both_roots(other, monkeypatch, capsys):
    monkeypatch.chdir(other)
    with pytest.raises(SystemExit) as e:
        ratchets.checked_root(ratchets.ROOT, False)
    err = capsys.readouterr().err
    assert e.value.code == 2 and ratchets.ROOT in err and other.name in err and err.startswith("refused:")


def test_explicit_root_never_refused(other, monkeypatch):
    monkeypatch.chdir(other)
    assert ratchets.checked_root("x", True) == "x"


def test_own_root_and_subfolder_pass(monkeypatch):
    for d in (ratchets.ROOT, os.path.join(ratchets.ROOT, "forge")):
        monkeypatch.chdir(d)
        assert ratchets.checked_root("r", False) == "r"


def test_outside_repo_and_no_git_pass(tmp_path, monkeypatch):
    monkeypatch.chdir(tmp_path)
    assert ratchets.checked_root("r", False) == "r"
    monkeypatch.setenv("PATH", str(tmp_path))
    assert ratchets.checked_root("r", False) == "r"
