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


# every parser user and the two direct callers, as a subprocess: the input comes from outside (a cwd, a flag)
USERS = ["clone_ratchet", "crap_ratchet", "lint_ratchet", "size_ratchet", "suppress_ratchet", "universality",
         "vulture_ratchet", "rule_cuts", "go_checks", "refs"]


SUB = {"refs": ["check"], "go_checks": ["fmt"]}


def run_tool(name, cwd, *args):
    cmd = [sys.executable, "-B", os.path.join(TOOLS, name + ".py")] + list(args)
    return subprocess.run(cmd, cwd=str(cwd), capture_output=True, text=True, timeout=120)


@pytest.mark.parametrize("name", USERS)
def test_user_foreign_cwd_exit_2_with_refused_line(name, other):
    r = run_tool(name, other / "sub", *SUB.get(name, []))
    assert r.returncode == 2 and "refused:" in r.stderr and "Traceback" not in r.stderr


@pytest.mark.parametrize("name", USERS)
def test_user_explicit_root_not_refused(name, other):
    r = run_tool(name, other, "--root", str(other), *SUB.get(name, []))
    assert "refused:" not in r.stderr + r.stdout
