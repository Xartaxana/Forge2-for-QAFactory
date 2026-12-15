# card: C1-9
"""Data-joint tests of the Go checks against fixture module and tool output."""
import contextlib
import importlib.util
import io
import os
import subprocess
import sys

import pytest

TOOLS = os.path.join(os.path.dirname(os.path.dirname(__file__)), "tools")
sys.path.insert(0, TOOLS)  # go_checks imports ratchets
SPEC = importlib.util.spec_from_file_location("go_checks", os.path.join(TOOLS, "go_checks.py"))
go_checks = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(go_checks)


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
    ("race", "module x", "", 1, "WARNING: DATA RACE", 1, "DATA RACE"),
    ("fuzz", "module x", "", 0, "PASS", 2, "FuzzRenderPage missing"),
    ("fuzz", "module x", "", 1, "oracle rejected input", 1, "oracle rejected"),
    ("windows", "module x", "", 0, "ok", 0, "0 findings"),
    ("windows", "module x", "linux", 0, "ok", 2, "native Windows required"),
    ("dead", "module x", "", 0, "unreachable func: unused", 1, "unreachable"),
    ("dead", "module x", "install", 1, "offline", 2, "offline"),
    ("dead", "module x", "silent", 0, "unreachable func: unused", 2, "positive control of dead did not fire"),
    ("clone", "module x", "", 0, "a.go:1: duplicate of b.go:2", 1, "duplicate of"),
    ("staticcheck", "module x", "", 1, "unused (U1000)", 1, "U1000"),
    ("errcheck", "module x", "", 1, "ignored error", 1, "ignored error"),
    ("errcheck", "module x", "", 1, "", 2, "without a report"),
    ("staticcheck", "module x", "", 1, "unused (U1000)", 1, "factory: unused (U1000)"),
    ("staticcheck", "module x", "", 1, "unused (U1000)", 1, "forge/tools/go_metrics: unused (U1000)"),
    ("errcheck", "module x", "", 1, "ignored error", 1, "forge/tools/go_metrics: ignored error"),
    ("clone", "module x", "", 0, "a.go:1: duplicate of b.go:2", 1, "forge/tools/go_metrics: a.go:1"),
    ("staticcheck", "module x", "nometrics", 0, "", 2, "go_metrics absent"),
    ("errcheck", "module x", "nometrics", 0, "", 2, "go_metrics absent"),
    ("clone", "module x", "nometrics", 0, "", 2, "go_metrics absent"),
    ("cognitive", "module x", "", 0, "", 0, "0 findings"),
    ("cognitive", "module x", "", 1, "16 main over", 1, "factory: 16 main over"),
    ("cognitive", "module x", "", 1, "16 main over", 1, "forge/tools/go_metrics: 16 main over"),
    ("cognitive", "module x", "nometrics", 0, "", 2, "go_metrics absent"),
    ("cognitive", "module x", "invalid", 0, "", 2, "go_cognitive requires"),
    ("crap", "module x", "", 0, "go-crap: 0 findings", 0, "0 findings"),
    ("crap", "module x", "", 1, "go-crap: 1 findings", 1, "1 findings"),
    ("crap", "module x", "", 2, "missing profile", 2, "missing profile"),
    ("crap", "module x", "", 0, "", 2, "invalid metrics result"),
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
    if check == "windows":
        monkeypatch.setattr(sys, "platform", "linux" if extra == "linux" else "win32")
    if check in ("cognitive", "crap", "staticcheck", "errcheck", "clone"):
        (tmp_path / "forge").mkdir()
        if extra != "nometrics":
            (tmp_path / "forge/tools/go_metrics").mkdir(parents=True)
        budget = '{"rows":{"go_cognitive":{"unit":"limit","ceiling":13}}}'
        (tmp_path / "forge/budgets.json").write_text("{}" if extra == "invalid" else budget, encoding="utf-8")
    monkeypatch.setattr(go_checks.shutil, "which", lambda _: None if extra == "missing" else "go")
    def command(a, **k):
        if extra == "no_tool":
            raise OSError("missing")
        if a[:2] == ["go", "install"] and extra != "install":
            assert "@v" in a[2] and k["env"]["GOBIN"] != str(factory)
            return subprocess.CompletedProcess(a, 0, "", "")
        if k["cwd"].endswith("go_control"):
            return subprocess.CompletedProcess(a, 0, "" if extra == "silent" else check + ".go:1: seeded", "")
        if check == "cognitive":
            assert a[1:] == ["-test=false", "-exact-recursion", "-over", "13", "."]
        if check == "crap" and a[0] == "go":
            return subprocess.CompletedProcess(a, 0, "", "")
        if check == "fuzz" and "-list" in a and returncode:
            return subprocess.CompletedProcess(a, 0, "FuzzRenderPage\n", "")
        return subprocess.CompletedProcess(a, returncode, output, "")
    monkeypatch.setattr(go_checks.subprocess, "run", command)
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        result = go_checks.main([check, "--root", str(tmp_path)])
    assert result == expected and has in buf.getvalue(), buf.getvalue()


def test_inherited_goflags_never_reach_go(monkeypatch):
    seen = []
    monkeypatch.setenv("GOFLAGS", "-run=^NONE$")
    monkeypatch.setattr(go_checks.subprocess, "run", lambda a, **k: seen.append(k["env"]) or subprocess.CompletedProcess(a, 0, "", ""))
    go_checks.execute(["go", "test"], ".")
    assert seen[0]["GOFLAGS"] == "" and seen[0]["GOWORK"] == "off" and seen[0]["GOENV"] == "off"


def test_dead_judges_factory_only(tmp_path, monkeypatch):
    # dead's arg is ./cmd/factory, which go_metrics does not have: its folders column is factory alone.
    assert go_checks.ANALYZERS["dead"][2] == ("factory",)
    assert all(go_checks.ANALYZERS[c][2] == ("factory", go_checks.OWN) for c in ("staticcheck", "errcheck", "clone", "cognitive"))
