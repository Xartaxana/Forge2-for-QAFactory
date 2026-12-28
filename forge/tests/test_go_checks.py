# card: C1-9
"""Data-joint tests of the Go checks against fixture module and tool output."""
import contextlib
import importlib.util
import io
import json
import os
import subprocess
import sys

import pytest

TOOLS = os.path.join(os.path.dirname(os.path.dirname(__file__)), "tools")
sys.path.insert(0, TOOLS)  # go_checks imports ratchets
SPEC = importlib.util.spec_from_file_location("go_checks", os.path.join(TOOLS, "go_checks.py"))
go_checks = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(go_checks)


# expected from: C1-9 K1, K2 and edges (the dead rows for tools/testpkg/: t-10687LOQ, t-10688LOQ B1): forbidden module directives, missing tools and failing Go commands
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
    ("dead", "module x", "", 0, "tools/testpkg/copy.go:9:6: unreachable func: Profile", 0, "0 findings"),
    ("dead", "module x", "", 0, "tools\\testpkg\\copy.go:9:6: unreachable func: Profile", 0, "0 findings"),
    ("dead", "module x", "", 0, "tools/testpkgx/a.go:1:6: unreachable func: A", 1, "tools/testpkgx/a.go"),
    ("dead", "module x", "", 0, "tools/x/testpkg_helper.go:1:6: unreachable func: B", 1, "testpkg_helper.go"),
    ("dead", "module x", "", 0, "tools/testpkg/c.go:1:6: unreachable func: P\ntools/y/b.go:2:6: unreachable func: Q", 1, "tools/y/b.go"),
    ("dead", "module x", "install", 1, "offline", 2, "offline"),
    ("dead", "module x", "silent", 0, "unreachable func: unused", 2, "positive control of dead did not fire"),
    ("errcheck", "module x", "", 1, "", 2, "without a report"),
    ("staticcheck", "module x", "", 1, "unused (U1000)", 1, "factory: unused (U1000)"),
    ("staticcheck", "module x", "", 1, "unused (U1000)", 1, "forge/tools/go_metrics: unused (U1000)"),
    ("errcheck", "module x", "", 1, "ignored error", 1, "forge/tools/go_metrics: ignored error"),
    ("clone", "module x", "", 0, "a.go:1: duplicate of b.go:2", 1, "forge/tools/go_metrics: a.go:1"),
    ("cognitive", "module x", "", 0, "", 0, "0 findings"),
    ("cognitive", "module x", "", 1, "16 main over", 1, "factory: 16 main over"),
    ("cognitive", "module x", "", 1, "16 main over", 1, "forge/tools/go_metrics: 16 main over"),
    ("cognitive", "module x", "nometrics", 0, "", 2, "go_metrics absent"),
    ("cognitive", "module x", "invalid", 0, "", 2, "go_cognitive requires"),
    ("crap", "module x", "", 0, "go-crap: 0 findings", 0, "0 findings"),
    ("crap", "module x", "", 1, "go-crap: 1 findings", 1, "1 findings"),
    ("crap", "module x", "", 2, "missing profile", 2, "missing profile"),
    ("crap", "module x", "", 0, "", 2, "invalid metrics result"),
    # expected from: the text-and-complexity-commands spec, sections 2 and 3: both modules, a control that finds nothing is exit 2
    ("cyclomatic", "module x", "", 0, "go-cyclomatic: 0 findings; 3 functions", 0, "forge/tools/go_metrics: go-cyclomatic: 0 findings; 3"),
    ("cyclomatic", "module x", "", 1, "go-cyclomatic: 1 findings; 3 functions\nnew: a.go::f cyclomatic 16 > 15", 1, "factory: a.go::f"),
    ("cyclomatic", "module x", "silent", 0, "go-cyclomatic: 0 findings; 3 functions", 2, "positive control of cyclomatic did not fire"),
    ("cyclomatic", "module x", "", 2, "cannot judge: no functions", 2, "no functions"),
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
    if check in ("cognitive", "crap", "staticcheck", "errcheck", "clone", "cyclomatic"):
        (tmp_path / "forge").mkdir()
        if extra != "nometrics":
            (tmp_path / "forge/tools/go_metrics").mkdir(parents=True)
        budget = '{"rows":{"go_cognitive":{"unit":"limit","ceiling":13}}}'
        if check == "cyclomatic":
            budget = '{"rows":{"crap_limit":{"ceiling":20},"go_cyclomatic":{"ceiling":15}}}'
        (tmp_path / "forge/budgets.json").write_text("{}" if extra == "invalid" else budget, encoding="utf-8")
    monkeypatch.setattr(go_checks.shutil, "which", lambda _: None if extra == "missing" else "go")
    def command(a, **k):
        if extra == "no_tool":
            raise OSError("missing")
        if a[:2] == ["go", "install"] and extra != "install":
            assert "@v" in a[2] and k["env"]["GOBIN"] != str(factory)
            return subprocess.CompletedProcess(a, 0, "", "")
        if check == "cyclomatic":
            if k["cwd"].endswith("go_control"):  # no function of the control is over the real limit: it is judged at 0
                with open(a[-1], encoding="utf-8") as fh:
                    assert json.load(fh)["rows"]["go_cyclomatic"]["ceiling"] == 0
            if a[0] == "go" or k["cwd"].endswith("go_control"):
                return subprocess.CompletedProcess(a, int(a[0] != "go" and extra != "silent"), "go-cyclomatic: ", "")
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


# expected from: L-446PGG edge: both modules judged with the same budgets, one first line 'go-crap: ', helper findings labelled,
# exit 1 on either, a helper with no test files or a failing helper test refuses with its name
@pytest.mark.parametrize("fact,helper,test_out,test_rc,expected,has", [
    ("go-crap: 0 findings\n", "go-crap: 0 findings\n", "ok", 0, 0, "0 findings\n"),
    ("go-crap: 0 findings\n", "go-crap: 1 findings\nnew: m.go::3:f crap 9\n", "ok", 0, 1, "forge/tools/go_metrics: new: m.go::3:f"),
    ("go-crap: 1 findings\nnew: x.go::1:g\n", "go-crap: 0 findings\n", "ok", 0, 1, "new: x.go::1:g"),
    ("go-crap: 0 findings\n", "go-crap: 0 findings\n", "? x [no test files]", 0, 2, "forge/tools/go_metrics has no test files"),
    ("go-crap: 0 findings\n", "go-crap: 0 findings\n", "FAIL", 1, 2, "go test in factory failed"),
])
def test_metrics_judges_both_modules(tmp_path, monkeypatch, fact, helper, test_out, test_rc, expected, has):
    (tmp_path / "factory").mkdir()
    (tmp_path / "factory/go.mod").write_text("module x", encoding="utf-8")
    (tmp_path / "forge/tools/go_metrics").mkdir(parents=True)
    (tmp_path / "forge/budgets.json").write_text("{}", encoding="utf-8")
    seen = []
    def command(a, **k):
        seen.append((a[0], k["cwd"]))
        if a[:2] == ["go", "build"]:
            return subprocess.CompletedProcess(a, 0, "", "")
        if a[0] == "go":
            # the factory's own tests may have untested packages; only the helper's "no test files" refuses
            return subprocess.CompletedProcess(a, test_rc, test_out if k["cwd"].endswith("go_metrics") else "ok", "")
        return subprocess.CompletedProcess(a, 0 if "0 findings" in (fact if k["cwd"].endswith("factory") else helper) else 1,
                                           fact if k["cwd"].endswith("factory") else helper, "")
    monkeypatch.setattr(go_checks.subprocess, "run", command)
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        result = go_checks.main(["crap", "--root", str(tmp_path)])
    out = buf.getvalue()
    assert result == expected and has in out, out
    if expected != 2:
        assert out.startswith("go-crap: ") and out.count("\ngo-crap: ") == 0
        assert [c for c in seen if c[1].endswith("go_metrics") and c[0] != "go"], seen


def test_inherited_goflags_never_reach_go(monkeypatch):
    seen = []
    monkeypatch.setenv("GOFLAGS", "-run=^NONE$")
    monkeypatch.setattr(go_checks.subprocess, "run", lambda a, **k: seen.append(k["env"]) or subprocess.CompletedProcess(a, 0, "", ""))
    go_checks.execute(["go", "test"], ".")
    assert seen[0]["GOFLAGS"] == "" and seen[0]["GOWORK"] == "off" and seen[0]["GOENV"] == "off"



FIX = os.path.join(os.path.dirname(__file__), "fixtures", "crap4go")


def read_fixture(name):
    with open(os.path.join(FIX, name), encoding="utf-8") as handle:
        return handle.read()


# expected from: C1-9 go-crap4go edge: equal 0 findings, a differing score, a name in one list only, duplicate names as a multiset, no output exit 2;
# rereview R2 (the Lead's ruling: 0/0 on complexity only), R3 (the reviewer's two-a input, CRAP 2.032 and 2.004 both print 2.0), R4
@pytest.mark.parametrize("old,new,which,returncode,expected,has", [
    ("crap 12 > 0 (complexity 3, covered 0/7)", "crap 3 > 0 (complexity 3, covered 0/0)", "gm", 0, 0, "0 findings"),
    ("crap 12 > 0 (complexity 3, covered 0/7)", "crap 4 > 0 (complexity 4, covered 0/0)", "gm", 0, 1, "1 findings"),
    (("4.1", "4/4) defaults 0 crap4go-crap 2"), ("4.1\nS.a  x  2   80.0%      2.0\nT.a  x  2   90.0%      2.0", "4/4) defaults 0 crap4go-crap 2\nnew: x.go::3:a crap 2.032 > 0 (complexity 2, covered 8/10) defaults 0 crap4go-crap 2.032\n"
     "new: x.go::9:a crap 2.004 > 0 (complexity 2, covered 9/10) defaults 0 crap4go-crap 2.004"), "both", 0, 0, "0 findings"),
    # rereview R6: a 0/0 and a 3/3 String, killing `t[2]` (TypeError) and `t[2] or 100.0` (file order pairs 3/3 with 0.0%)
    (("4.1", "4/4) defaults 0 crap4go-crap 2"), ("4.1\nS.String  x  1  100.0%  1.0\nT.String  x  1  0.0%  2.0", "4/4) defaults 0 crap4go-crap 2\nnew: x.go::3:String crap 1 > 0 (complexity 1, covered 3/3) defaults 0 crap4go-crap 1\n"
     "new: x.go::9:String crap 1 > 0 (complexity 1, covered 0/0) defaults 0 crap4go-crap 1"), "both", 0, 0, "0 findings"),
    # rereview R7: equal Cov% 50.0 at one decimal, CRAP 142.4 listed before 142.6; killing the dropped -t[1] tie-break
    (("4.1", "4/4) defaults 0 crap4go-crap 2"), ("4.1\nS.b  x  30  50.0%  142.4\nT.b  x  30  50.0%  142.6", "4/4) defaults 0 crap4go-crap 2\nnew: x.go::5:b crap 142.6351 > 0 (complexity 30, covered 2499/5000) defaults 0 crap4go-crap 142.6351\n"
     "new: x.go::9:b crap 142.3651 > 0 (complexity 30, covered 2501/5000) defaults 0 crap4go-crap 142.3651"), "both", 0, 0, "0 findings"),
    # rereview R8: 36/40 against 37/41, coverage delta 0.2439 with CRAP inside 0.05; kills COVER_TOLERANCE 0.5
    ("90.2%", "90.0%", "c4", 0, 1, "Run:"),
    ("", "", "empty-c4", 0, 2, "parsed 0 crap4go and 4 go_metrics"),
    ("", "", "", 0, 0, "0 findings"),
    ("2  100.0%      2.0", "2   99.0%      2.0", "c4", 0, 1, "1 findings"),
    ("", "", "budget", 0, 2, "rows.crap_limit.ceiling"),
    ("", "", "empty-gm", 0, 2, "parsed 4 crap4go and 0 go_metrics"),
    ("(complexity 3, covered 0/7)", "(complexity 4, covered 0/7)", "gm", 0, 1, "main: crap4go [(3, 12.0, 0.0)], go_metrics [(4, 12.0, 0.0)]"),
    ("defaults 0 crap4go-crap 12\n", "defaults 0 crap4go-crap 12.3\n", "gm", 0, 1, "main:"),
    ("main                           main", "mainx                          main", "c4", 0, 1, "2 findings"),
    ("covered 4/4) defaults 0 crap4go-crap 2", "covered 4/4) defaults 0 crap4go-crap 2.5", "gm", 0, 1, "render:"),
    ("local                                  3   50.0%      4.1", "local                                  3   50.0%      4.1\nextra                          local                                  1  100.0%      1.0", "c4", 0, 1, "extra: crap4go [(1, 1.0, 100.0)], go_metrics absent"),
    ("", "", "", 1, 2, "crap4go exited 1"),
    # t-10313PGG: crap4go counts a default as one more complexity; go_metrics (complexity 2, one default) is 3 like crap4go
    ("crap 4.125 > 0 (complexity 3, covered 2/4) defaults 0", "crap 2.5 > 0 (complexity 2, covered 2/4) defaults 1", "gm", 0, 0, "0 findings"),
    ("crap 4.125 > 0 (complexity 3, covered 2/4) defaults 0 crap4go-crap 4.125", "crap 2.5 > 0 (complexity 2, covered 2/4) defaults 2 crap4go-crap 6", "gm", 0, 1,
     "render: crap4go [(2, 2.0, 100.0), (3, 4.1, 50.0)], go_metrics [(2, 2.0, 100.0), (4, 6.0, 50.0)]"),
    (" defaults 0", "", "gm", 0, 2, "lacks 'defaults' or 'crap4go-crap'"),
    (" crap4go-crap 4.125", "", "gm", 0, 2, "lacks 'defaults' or 'crap4go-crap'"),
])
def test_crap4go(tmp_path, monkeypatch, old, new, which, returncode, expected, has):
    texts = {"c4": read_fixture("crap4go.txt"), "gm": read_fixture("go_metrics.txt")}
    if which.startswith("empty-"):
        texts[which[6:]] = ""  # nothing parsed on that side, cannot judge
    for side, o, n in zip(("c4", "gm"), old, new) if which == "both" else [(which, old, new)] if which in texts else []:
        assert o in texts[side], o
        texts[side] = texts[side].replace(o, n)
    (tmp_path / "factory").mkdir()
    (tmp_path / "factory/go.mod").write_text("module x", encoding="utf-8")
    (tmp_path / "forge").mkdir()
    rows = {"crap_limit": {"unit": "limit", "ceiling": 20}, "go_cyclomatic": {"unit": "limit", "ceiling": 15}}
    if which == "budget":
        del rows["crap_limit"]
    (tmp_path / "forge/budgets.json").write_text(json.dumps({"rows": rows}), encoding="utf-8")
    monkeypatch.setattr(go_checks.shutil, "which", lambda _: "go")
    def command(a, **k):
        if a[0] == "go":
            assert a[1] != "install" or ("@v" in a[2] and k["env"]["GOBIN"] != str(tmp_path / "factory"))
            return subprocess.CompletedProcess(a, 0, "", "")
        if os.path.splitext(os.path.basename(a[0]))[0] == "crap4go":  # crap4go.exe on Windows (rereview R5)
            assert k["cwd"] != str(tmp_path / "factory")  # crap4go leaves no target/ in the repo
            return subprocess.CompletedProcess(a, returncode, texts["c4"], "")
        assert "-defaults" in a  # without it the shift to crap4go's count has no input
        assert json_ceilings(a[a.index("-budgets") + 1]) == (0, 0)
        return subprocess.CompletedProcess(a, 1, texts["gm"], "")
    monkeypatch.setattr(go_checks.subprocess, "run", command)
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        result = go_checks.main(["crap4go", "--root", str(tmp_path)])
    assert result == expected and has in buf.getvalue(), buf.getvalue()


def json_ceilings(path):
    with open(path, encoding="utf-8") as handle:
        rows = json.load(handle)["rows"]
    return rows["crap_limit"]["ceiling"], rows["go_cyclomatic"]["ceiling"]


# expected from: N8 draft section 6, T1: the general half holds crap_limit, the twin the Go limits, and go_metrics is handed all four;
# section 3 for cyclomatic (go_metrics takes one path, so it gets the joined table); a broken twin is exit 2 and is named
@pytest.mark.parametrize("check,broken", [("crap", False), ("cognitive", False), ("crap4go", False), ("cyclomatic", False), ("crap", True)])
def test_both_halves_reach_the_go_tools(tmp_path, monkeypatch, check, broken):
    for folder in ("factory", "forge/tools/go_metrics", "forge/project"):
        (tmp_path / folder).mkdir(parents=True)
    (tmp_path / "factory/go.mod").write_text("module x", encoding="utf-8")
    general = {"crap_limit": {"unit": "limit", "ceiling": 20}}
    twin = {"go_cyclomatic": {"unit": "limit", "ceiling": 15}, "go_coverage": {"unit": "limit", "floor": 85},
            "go_cognitive": {"unit": "limit", "ceiling": 13}}
    (tmp_path / "forge/budgets.json").write_text(json.dumps({"rows": general}), encoding="utf-8")
    (tmp_path / "forge/project/budgets.json").write_text("{bad" if broken else json.dumps({"rows": twin}), encoding="utf-8")
    handed, analyzer = [], []
    def command(a, **k):
        if a[0] == "go":
            return subprocess.CompletedProcess(a, 0, "ok", "")
        seeded = k["cwd"].endswith("go_control")
        if os.path.basename(a[0]).startswith("crap4go"):
            return subprocess.CompletedProcess(a, 0, read_fixture("crap4go.txt"), "")
        if "-budgets" not in a:  # the cognitive analyzer
            analyzer.append(a[1:])
            return subprocess.CompletedProcess(a, 0, "cognitive.go:1: seeded" if seeded else "", "")
        with open(a[a.index("-budgets") + 1], encoding="utf-8") as handle:
            handed.append(json.load(handle)["rows"])
        if "-cyclomatic" in a:
            return subprocess.CompletedProcess(a, int(seeded), "go-cyclomatic: ", "")
        return subprocess.CompletedProcess(a, 0, read_fixture("go_metrics.txt") if "-defaults" in a else "go-crap: 0 findings\n", "")
    monkeypatch.setattr(go_checks.subprocess, "run", command)
    monkeypatch.setattr(go_checks.shutil, "which", lambda _: "go")
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        result = go_checks.main([check, "--root", str(tmp_path)])
    out = buf.getvalue()
    if broken:
        assert result == 2 and "forge/project/budgets.json" in out, out
        return
    assert result == 0, out
    joined = dict(general, **twin)
    zero = dict(joined, crap_limit={"unit": "limit", "ceiling": 0}, go_cyclomatic={"unit": "limit", "ceiling": 0})
    assert handed == {"crap": [joined, joined], "cognitive": [], "crap4go": [zero], "cyclomatic": [zero, joined, joined]}[check]
    assert check != "cognitive" or ["-test=false", "-exact-recursion", "-over", "13", "."] in analyzer
