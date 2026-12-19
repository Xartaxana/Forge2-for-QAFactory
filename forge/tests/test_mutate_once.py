# card: C1-9
"""Story of a manual critic probe on a clean Go review tree."""

import importlib.util
import json
import subprocess
import sys
from pathlib import Path

import pytest

RUNNER = Path(__file__).resolve().parents[1] / "tools" / "mutate_once.py"
SPEC = importlib.util.spec_from_file_location("mutate_once", RUNNER)
mutate_once = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(mutate_once)


@pytest.fixture(scope="module")
def tree(tmp_path_factory):
    root = tmp_path_factory.mktemp("review-tree")
    package = root / "factory" / "flag"
    package.mkdir(parents=True)
    (package.parent / "go.mod").write_bytes(b"module fixture\n\ngo 1.20\n")
    (package / "flag.go").write_bytes(b"package flag\n\nfunc allowed() bool { return true }\n")
    (package / "flag_test.go").write_bytes(
        b'package flag\nimport "testing"\n'
        b'func TestAllowed(t *testing.T) {\n'
        b'    t.Run("load-bearing", func(t *testing.T) {\n'
        b'        if !allowed() { t.Fatal("allowed must be true") }\n'
        b'    })\n'
        b'    t.Run("sibling", func(t *testing.T) { t.Fatal("must not run") })\n'
        b'}\n'
        b'func TestAllowedOther(t *testing.T) { t.Fatal("must not run") }\n'
    )
    for args in (["init"], ["add", "."], ["-c", "user.name=Fixture", "-c", "user.email=fixture@example.test",
                                          "commit", "-m", "Control"]):
        subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)
    return root


# expected from: L-154 item 3 and the critic's Mechanical layer and probe rules.
@pytest.mark.parametrize("test,replacement,outcome,phase", [
    ("TestAllowed/load-bearing", "return false", "killed", "mutant"),
    ("TestAllowed/load-bearing", "return !false", "survived", "mutant"),
    ("TestAllowed/load-bearing", "return missing", "invalid", "mutant"),
    ("TestAllowed/missing", "return false", "invalid", "control"),
    ("TestAllowed/sibling", "return false", "invalid", "control"),
])
def test_review_probe(tree, monkeypatch, capsys, test, replacement, outcome, phase):
    target = "factory/flag/flag.go"
    original = (tree / target).read_bytes()
    run = subprocess.run

    def command(args, **kwargs):
        if args[0] != "go":
            return run(args, **kwargs)
        child = test.split("/")[1].replace("-", r"\-")
        assert args[1:] == ["test", "-json", "-count=1", "-timeout=90s", "-run", f"^TestAllowed$/^{child}$", "."]
        assert kwargs["cwd"] == tree / "factory" / "flag"
        # R1: the go env file must not reach the probe, or a failing mutant test reads green.
        assert kwargs["env"]["GOENV"] == "off" and kwargs["env"]["GOFLAGS"] == "" and kwargs["env"]["GOWORK"] == "off"
        source = (tree / target).read_bytes()
        if b"return missing" in source:
            return subprocess.CompletedProcess(args, 1, '{"Action":"build-fail"}', "")
        if test.endswith("/missing"):
            return subprocess.CompletedProcess(args, 0, '{"Action":"pass","Test":"TestAllowed"}', "")
        failed = b"return false" in source or test.endswith("/sibling")
        events = [{"Test": test, "Action": action} for action in ("run", "fail" if failed else "pass")]
        return subprocess.CompletedProcess(args, int(failed), "\n".join(map(json.dumps, events)), "")

    monkeypatch.setattr(mutate_once.subprocess, "run", command)
    monkeypatch.setattr(sys, "argv", [str(RUNNER), "--root", str(tree), "--target", target,
                                    "--old", "return true", "--new", replacement, "--package", "flag", "--test", test])
    assert mutate_once.main() == (2 if outcome == "invalid" else 0)
    output = capsys.readouterr().out
    assert output.endswith(f"outcome: {outcome}\n"), output
    assert (f"mutant: {test}" in output) == (phase == "mutant"), output
    assert (tree / target).read_bytes() == original
    assert not subprocess.check_output(["git", "status", "--porcelain"], cwd=tree)


@pytest.fixture(scope="module")
def pytree(tmp_path_factory):
    root = tmp_path_factory.mktemp("py-tree")
    (root / "forge" / "tools").mkdir(parents=True)
    (root / "forge" / "tests").mkdir()
    (root / "forge" / "tools" / "gate.py").write_bytes(b"def allowed():\n    return True\n")
    (root / "forge" / "tests" / "test_gate.py").write_bytes(
        b"import sys\nsys.path.insert(0, 'forge/tools')\nimport gate\n"
        b"def test_allowed():\n    assert gate.allowed()\n"
    )
    for args in (["init"], ["add", "."], ["-c", "user.name=Fixture", "-c", "user.email=fixture@example.test",
                                          "commit", "-m", "Control"]):
        subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)
    return root


# expected from: L-116 edge 1 (pass = 1 passed, fail = a failed test, else invalid) and edge 3.
@pytest.mark.parametrize("test,replacement,outcome,code", [
    ("forge/tests/test_gate.py::test_allowed", "return False", "killed", 0),
    ("forge/tests/test_gate.py::test_allowed", "return not False", "survived", 0),
    ("forge/tests/test_gate.py::test_missing", "return False", "invalid", 2),
])
def test_python_probe(pytree, monkeypatch, capsys, test, replacement, outcome, code):
    target = "forge/tools/gate.py"
    original = (pytree / target).read_bytes()
    monkeypatch.setattr(sys, "argv", [str(RUNNER), "--root", str(pytree), "--target", target,
                                    "--old", "return True", "--new", replacement, "--test", test])
    assert mutate_once.main() == code
    assert capsys.readouterr().out.endswith(f"outcome: {outcome}\n")
    assert (pytree / target).read_bytes() == original
    assert not subprocess.check_output(["git", "status", "--porcelain"], cwd=pytree)


def test_python_refuses_package(pytree, monkeypatch, capsys):
    monkeypatch.setattr(sys, "argv", [str(RUNNER), "--root", str(pytree), "--target", "forge/tools/gate.py",
                                    "--old", "return True", "--new", "return False", "--package", "x",
                                    "--test", "forge/tests/test_gate.py::test_allowed"])
    assert mutate_once.main() == 2
    assert "--package is refused" in capsys.readouterr().out
