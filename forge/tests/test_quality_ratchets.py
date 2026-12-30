# card: C1-9
"""C1-9 suppression and dead-code ratchets."""
import json
import contextlib
import io
from types import SimpleNamespace
from pathlib import Path
import subprocess
import sys

import pytest

ROOT = Path(__file__).resolve().parents[2]
TOOLS = ROOT / "forge" / "tools"
sys.path.insert(0, str(TOOLS))
import suppress_ratchet as suppress
import vulture_ratchet as vulture
from helpers import data_file
from test_ratchets import basis_of, put


@pytest.fixture(autouse=True)
def isolate_fixture_root(monkeypatch, tmp_path):
    # These temporary source trees have no Git history from the Actions checkout.
    monkeypatch.delenv("FORGE_BASE", raising=False)
    put(str(tmp_path), data_file())


def run(tool, root, *args):
    output = io.StringIO()
    with contextlib.redirect_stdout(output):
        code = {"suppress": suppress, "vulture": vulture}[tool].main(["--root", str(root), *args])
    return SimpleNamespace(returncode=code, stdout=output.getvalue())


def baseline(root, tool, basis, rows):
    path = root / "forge" / "baselines" / (tool + ".json")
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps({"basis": basis, "rows": rows}), encoding="utf-8")


def write(root, path, text):
    file = root / path
    file.parent.mkdir(parents=True, exist_ok=True)
    file.write_text(text, encoding="utf-8")


def test_suppress_comments_and_scope(tmp_path):
    write(tmp_path, "forge/a.py", "s = '# noqa'\n# noqa\n# type: ignore\n# pragma: no cover\n")
    write(tmp_path, "forge/a.md", "# noqa\n")
    result = run("suppress", tmp_path)
    assert result.returncode == 1
    assert all(x in result.stdout for x in ("::noqa", "::type:%20ignore", "::pragma:%20no%20cover"))
    assert "a.md" not in result.stdout
    assert result.stdout.count("::noqa") == 1


def test_suppress_stale_and_bakery_requires_word(tmp_path):
    write(tmp_path, "forge/a.py", "# noqa\n")
    write(tmp_path, "bakery/a.go", 'var x = "//nolint"\n')
    baseline(tmp_path, "suppress", basis_of(suppress), [
        {"id": "forge/old.py::noqa", "reason": "old"},
        {"id": "bakery/a.go:://nolint", "reason": "old"},
    ])
    result = run("suppress", tmp_path)
    assert result.returncode == 1
    assert "stale: forge/old.py::noqa" in result.stdout
    assert "product suppression needs a person's word" in result.stdout


def test_go_analyzer_directives(tmp_path):
    write(tmp_path, "bakery/a.go", "//lint:file-ignore U1000 ignored\n//gocognit:ignore\n")
    result = run("suppress", tmp_path)
    assert result.returncode == 1
    assert "lint:file-ignore" in result.stdout and "gocognit:ignore" in result.stdout


def test_vulture_new_and_stale(tmp_path):
    pytest.importorskip("vulture")
    write(tmp_path, "forge/tools/a.py", "def unused_function():\n    pass\n")
    result = run("vulture", tmp_path)
    assert result.returncode == 1
    assert "forge/tools/a.py::function::unused_function" in result.stdout
    baseline(tmp_path, "vulture", basis_of(vulture), [{"id": "forge/tools/old.py::function::old", "reason": "old"}])
    result = run("vulture", tmp_path)
    assert result.returncode == 1
    assert "stale: forge/tools/old.py::function::old" in result.stdout


def test_vulture_unavailable(tmp_path):
    result = subprocess.run([sys.executable, "-S", str(TOOLS / "vulture_ratchet.py"), "--root", str(tmp_path)],
                            capture_output=True, text=True, env={})
    assert result.returncode == 2
    assert "vulture not importable" in result.stdout


def test_bakery_suppression_recorded_word(tmp_path, monkeypatch):
    write(tmp_path, "bakery/a.go", "//nolint\n")
    write(tmp_path, "forge/owner-words.yaml", '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}')
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    result = run("suppress", tmp_path, "--update", "--record", "W-1")
    assert result.returncode == 0 and "base:" not in result.stdout, result.stdout  # R7: --update judges nothing against a base
    result = run("suppress", tmp_path)
    assert result.returncode == 0, result.stdout


# expected from: rulings R3, R7, Q1 (the drift line names the install and the run; --update --record reads the same text)
def test_suppress_python_drift_names_remedy(tmp_path, monkeypatch):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    write(tmp_path, "forge/a.py", "x = 1  # type: ignore\n")
    baseline(tmp_path, "suppress", dict(basis_of(suppress), python="0.0"), [{"id": "forge/a.py::type:%20ignore", "reason": "r"}])
    write(tmp_path, "forge/owner-words.yaml", '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}')
    want = "python0.0 -m pip install -r forge/ci-requirements.txt, then python0.0 -B forge/tools/suppress_ratchet.py (elsewhere)"
    result = run("suppress", tmp_path, "--update", "--record", "W-1")
    assert result.returncode == 3 and want in result.stdout, result.stdout


def test_repeated_suppression_is_new(tmp_path, capsys):
    write(tmp_path, "forge/a.py", "# noqa\n")
    baseline(tmp_path, "suppress", basis_of(suppress), [{"id": "forge/a.py::noqa", "reason": "old"}])
    write(tmp_path, "forge/a.py", "# noqa\n# noqa\n")
    assert suppress.main(["--root", str(tmp_path)]) == 1
    output = capsys.readouterr().out
    assert "new: forge/a.py::noqa::x2" in output
    assert "stale: forge/a.py::noqa" in output


def test_repeated_vulture_name_is_new(tmp_path, capsys):
    pytest.importorskip("vulture")
    write(tmp_path, "forge/tools/a.py", "class A:\n    def unused(self): pass\n")
    baseline(tmp_path, "vulture", basis_of(vulture), [{"id": "forge/tools/a.py::method::unused", "reason": "old"}])
    write(tmp_path, "forge/tools/a.py", "class A:\n    def unused(self): pass\nclass B:\n    def unused(self): pass\n")
    assert vulture.main(["--root", str(tmp_path)]) == 1
    output = capsys.readouterr().out
    assert "new: forge/tools/a.py::method::unused::x2" in output
    assert "stale: forge/tools/a.py::method::unused" in output
