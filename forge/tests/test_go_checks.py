# card: C1-9
"""Data-joint tests of the Go checks against fixture module and tool output."""
import contextlib
import io
import os
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(__file__)), "tools"))
import go_checks  # noqa: E402


# expected from: C1-9 K1, K2 and edges: forbidden module directives, missing tools and failing Go commands
@pytest.mark.parametrize("check,mod,extra,returncode,output,expected,has", [
    ("mod", "module x", "", 0, "", 0, "0 findings"),
    ("mod", "module x\nrequire (\n x v1.0.0\n)", "", 0, "", 1, "require"),
    ("mod", "module x\nreplace x => y", "", 0, "", 1, "replace"),
    ("mod", "module x\nexclude x v1.0.0", "", 0, "", 1, "exclude"),
    ("mod", "module x", "sum", 0, "", 1, "go.sum"),
    ("fmt", "module x", "", 0, "bad.go\n", 1, "gofmt -w factory/bad.go"),
    ("fmt", "module x", "", 0, "", 0, "0 findings"),
    ("fmt", "module x", "empty", 0, "", 0, "0 findings"),
    ("fmt", "module x", "", 1, "bad syntax", 2, "gofmt failed"),
    ("fmt", "module x", "no_tool", 0, "", 2, "cannot run gofmt"),
    ("vet", "module x", "", 1, "Printf mismatch", 1, "Printf mismatch"),
    ("vet", "module x", "", 1, "", 1, "go vet ./... failed"),
    ("vet", "module x", "", 0, "", 0, "0 findings"),
    ("test", "module x", "", 1, "FAIL x", 1, "FAIL x"),
    ("test", "module x", "", 0, "ok x coverage: 0.0%", 0, "coverage: 0.0%"),
    ("test", "module x", "missing", 0, "", 2, "go absent"),
    ("mod", "", "no_mod", 0, "", 2, "go.mod absent"),
])
def test_checks(tmp_path, monkeypatch, check, mod, extra, returncode, output, expected, has):
    factory = tmp_path / "factory"
    factory.mkdir()
    if extra != "no_mod":
        (factory / "go.mod").write_text(mod, encoding="utf-8")
    if extra != "empty":
        (factory / "main.go").write_text("package main", encoding="utf-8")
    if extra == "sum":
        (factory / "go.sum").write_text("x", encoding="utf-8")
    monkeypatch.setattr(go_checks.shutil, "which", lambda _: None if extra == "missing" else "go")
    def command(*a, **k):
        if extra == "no_tool":
            raise OSError("missing")
        return subprocess.CompletedProcess(a, returncode, output, "")
    monkeypatch.setattr(go_checks.subprocess, "run", command)
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        result = go_checks.main([check, "--root", str(tmp_path)])
    assert result == expected and has in buf.getvalue(), buf.getvalue()
