# card: C1-9
"""Story of a manual critic probe on a clean Go review tree."""

import json
import os
import subprocess
import sys
from pathlib import Path

import pytest
from helpers import data_file

RUNNER = Path(__file__).resolve().parents[1] / "tools" / "mutate_once.py"
sys.path.insert(0, str(RUNNER.parent))
import mutate_once


@pytest.fixture(scope="module")
def tree(tmp_path_factory):
    root = tmp_path_factory.mktemp("review-tree")
    package = root / "bakery" / "flag"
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
    for rel, text in data_file().items():
        (root / rel).parent.mkdir(parents=True)
        (root / rel).write_text(text, encoding="utf-8")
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
    target = "bakery/flag/flag.go"
    original = (tree / target).read_bytes()
    run = subprocess.run

    def command(args, **kwargs):
        if args[0] != "go":
            return run(args, **kwargs)
        child = test.split("/")[1].replace("-", r"\-")
        assert args[1:] == ["test", "-json", "-count=1", "-timeout=300s", "-run", f"^TestAllowed$/^{child}$", "."]
        assert kwargs["cwd"] == tree / "bakery" / "flag" and kwargs["timeout"] == 330  # F20: the outer limit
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
    (root / "forge" / "board").mkdir()
    (root / "forge" / "tools" / "gate.py").write_bytes(b"def allowed():\n    return True\n")
    (root / "forge" / "tests" / "test_gate.py").write_bytes(
        b"import sys\nsys.path.insert(0, 'forge/tools')\nimport gate\n"
        b"def test_allowed():\n    assert gate.allowed()\n"
        b"import pytest\n@pytest.mark.parametrize('v', ['a::b', 'c'])\n"
        b"def test_params(v):\n    assert gate.allowed()\n"
    )
    (root / "forge" / "tools" / "test_helper.py").write_bytes(b"X = 1\n")
    (root / "forge" / "tools" / "notes.txt").write_bytes(b"X = 1\n")
    (root / "forge" / "board" / "x.py").write_bytes(b"def allowed():\n    return True\ndef test_allowed():\n    assert allowed()\n")
    (root / "forge" / "other.py").write_bytes(b"X = 1\n")
    for rel, text in data_file().items():
        (root / rel).parent.mkdir(parents=True)
        (root / rel).write_text(text, encoding="utf-8")
    for args in (["init"], ["add", "."], ["-c", "user.name=Fixture", "-c", "user.email=fixture@example.test",
                                          "commit", "-m", "Control"]):
        subprocess.run(["git", *args], cwd=root, check=True, capture_output=True)
        if args == ["init"]:
            (root / ".git" / "info").mkdir(exist_ok=True)
            (root / ".git" / "info" / "exclude").write_bytes(b"ignored.py\n")
    (root / "forge" / "tools" / "ignored.py").write_bytes(b"X = 1\n")
    return root


# expected from: L-116 edge 1 (pass = 1 passed, fail = a failed test, else invalid) and edge 3.
@pytest.mark.parametrize("test,replacement,outcome,code", [
    ("forge/tests/test_gate.py::test_allowed", "return False", "killed", 0),
    ("forge/tests/test_gate.py::test_allowed", "return not False", "survived", 0),
    ("forge/tests/test_gate.py::test_missing", "return False", "invalid", 2),
    ("forge/tests/test_gate.py::test_params", "return False", "killed", 0),
    ("forge/tests/test_gate.py::test_params[a::b]", "return False", "killed", 0),
    ("forge/tests/test_gate.py::test_params", "return not False", "survived", 0),
    ("forge/board/x.py::test_allowed", "return False", "killed", 0),  # expected from: L-621IQC
])
def test_python_probe(pytree, monkeypatch, capsys, test, replacement, outcome, code):
    target = test.split("::")[0] if test.startswith("forge/board/") else "forge/tools/gate.py"
    original = (pytree / target).read_bytes()
    monkeypatch.setattr(sys, "argv", [str(RUNNER), "--root", str(pytree), "--target", target,
                                    "--old", "return True", "--new", replacement, "--test", test])
    assert mutate_once.main() == code
    assert capsys.readouterr().out.endswith(f"outcome: {outcome}\n")
    assert (pytree / target).read_bytes() == original
    assert not subprocess.check_output(["git", "status", "--porcelain"], cwd=pytree)


# expected from: the Lead's rule (re-review fix A): only the last non-empty stdout line counts.
def test_python_nested_failed_prose_is_not_a_kill(pytree, monkeypatch, capsys):
    target = "forge/tools/gate.py"
    run = subprocess.run

    def command(args, **kwargs):
        if args[0] != sys.executable:
            return run(args, **kwargs)
        assert kwargs["timeout"] == 330  # F20: the Python run
        if b"return False" in (pytree / target).read_bytes():
            out = "nested run said: 1 failed in 0.01s\n\n1 error in 0.02s\n"
            return subprocess.CompletedProcess(args, 1, out, "")
        return subprocess.CompletedProcess(args, 0, "1 passed in 0.01s\n", "")

    monkeypatch.setattr(mutate_once.subprocess, "run", command)
    monkeypatch.setattr(sys, "argv", [str(RUNNER), "--root", str(pytree), "--target", target, "--old", "return True",
                                    "--new", "return False", "--test", "forge/tests/test_gate.py::test_allowed"])
    assert mutate_once.main() == 2
    assert capsys.readouterr().out.endswith("outcome: invalid\n")


# expected from: the t-10603LOQ review snag: a pytest summary with `N subtests passed` (a test using subTest) is a judged run.
def test_python_subtests_summary_is_judged(pytree, monkeypatch, capsys):
    target = "forge/tools/gate.py"
    run = subprocess.run

    def command(args, **kwargs):
        if args[0] != sys.executable:
            return run(args, **kwargs)
        if b"return False" in (pytree / target).read_bytes():
            return subprocess.CompletedProcess(args, 1, "1 failed, 2 subtests passed, 1 subtests failed in 0.01s\n", "")
        return subprocess.CompletedProcess(args, 0, "1 passed, 21 subtests passed in 3.98s\n", "")

    monkeypatch.setattr(mutate_once.subprocess, "run", command)
    monkeypatch.setattr(sys, "argv", [str(RUNNER), "--root", str(pytree), "--target", target, "--old", "return True",
                                    "--new", "return False", "--test", "forge/tests/test_gate.py::test_allowed"])
    assert mutate_once.main() == 0
    assert capsys.readouterr().out.endswith("outcome: killed\n")


# expected from: L-116 edges 1-2 (a .py file under the four roots, not a test file, tracked, inside root).
@pytest.mark.parametrize("target,test,package,message", [
    ("forge/tools/gate.py", "forge/tests/test_gate.py::test_allowed", "x", "--package is refused"),
    ("forge/other.py", "forge/tests/test_gate.py::test_allowed", None, "--target must be a .py file under"),
    ("forge/tools/notes.txt", "forge/tests/test_gate.py::test_allowed", None, "--target must be a .py file under"),
    ("forge/tools/test_helper.py", "forge/tests/test_gate.py::test_allowed", None, "must not be a test file"),
    ("forge/tools/ignored.py", "forge/tests/test_gate.py::test_allowed", None, "probe: Command"),
    ("forge/tools/gate.py", "OUTSIDE::test_allowed", None, "expected a relative path inside"),
])
def test_python_refuses(pytree, monkeypatch, capsys, target, test, package, message):
    (pytree.parent / "outside.py").touch()  # the word names this file beside the scratch tree: relpath to the runner raises across two drives
    test = test.replace("OUTSIDE", os.path.relpath(pytree.parent / "outside.py", pytree)) if "OUTSIDE" in test else test
    argv = ["--root", str(pytree), "--target", target, "--old", "X", "--new", "Y", "--test", test]
    monkeypatch.setattr(sys, "argv", [str(RUNNER), *argv, *(["--package", package] if package else [])])
    assert mutate_once.main() == 2
    output = capsys.readouterr().out
    assert message in output and "control:" not in output, output
