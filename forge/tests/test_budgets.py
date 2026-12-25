# card: C1-2
"""Data-joint tests of C1-2: budgets.json and universality-names.json read by size_ratchet.py and universality.py (in-process
on temp trees). Git fixtures only for raises: one module-scoped repository per tool. `expected from:` names each source."""
import contextlib
import io
import json
import os
import re
import shutil
import subprocess
import sys

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "measure", "tools"))
import ratchets  # noqa: E402
import size_ratchet as sz  # noqa: E402
import universality as uni  # noqa: E402

REGF = "forge/owner-words.yaml"
B = {"rules_worker": {"unit": "bytes", "paths": ["CLAUDE.md"], "ceiling": 12288},
     "factory_code": {"unit": "nonblank_lines", "paths": ["factory/tools/**/*.py"], "ceiling": 3},
     "gate_rules": {"unit": "rows", "paths": ["factory/data/gate-rules.yaml"], "ceiling": 45},
     "stage_start_load": None, "crap_limit": {"unit": "limit", "ceiling": 20}}


@pytest.fixture(autouse=True)
def clean_env(monkeypatch):
    for k in [k for k in os.environ if k.startswith("GIT_")] + ["FORGE_BASE"]:
        monkeypatch.delenv(k, raising=False)


def put(root, files):
    for rel, text in files.items():
        p = os.path.join(root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        if text is None:  # a removal
            os.remove(p)
            continue
        with open(p, "wb") as fh:
            fh.write(text if isinstance(text, bytes) else text.encode("utf-8"))


def budg(rows):
    return {"forge/budgets.json": json.dumps({"schema": "budgets/1", "rows": rows})}


def names(allow=(), basis=None):
    return {"forge/universality-names.json": json.dumps(
        {"basis": basis or uni.basis(), "names": {"runner": ["pytest"], "tracker": ["jira"], "framework": ["playwright"]},
         "allow": list(allow)})}


FORMS = {"result_place": ["junit.xml", "TestResults"], "level": ["unit", "smoke", "e2e", "e2e_ui"], "doc_heading": ["left to you"]}


def forms(kinds=None):  # a list with form kinds beside a name; names() has none, so it also proves "no form kind, no form scan"
    doc = json.loads(names()["forge/universality-names.json"])
    return {"forge/universality-names.json": json.dumps(dict(doc, names=dict(doc["names"], **(kinds or FORMS))))}


def run(mod, root, *args):
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        code = mod.main(["--root", str(root)] + list(args))
    return code, buf.getvalue()


def row(f, **kw):
    return dict({"file": "factory/tools/%s.py" % f, "token": "pytest", "reason": "r"}, **kw)


def ceil(**kw):
    return {k: dict(v, ceiling=kw.get(k, v["ceiling"])) if v else v for k, v in B.items()}


def world(tmp_path_factory, steps):
    """One repository for a module: steps are (message, files or None); (root, shas, checkout(i)). t-1992 N6."""
    g = str(tmp_path_factory.mktemp("g"))
    cmd = ["git", "-C", g, "-c", "user.name=t", "-c", "user.email=t@t"]
    sh = lambda *a: subprocess.run(cmd + list(a), capture_output=True).stdout.decode().strip()
    sh("init", "-q")
    tracked = set()
    for msg, files in steps:
        put(g, files or {})
        if set(files or ()) - tracked:  # a new path is added once; later commits use -a (fewer processes)
            sh("add", "-A")
            tracked |= set(files)
        tracked -= {f for f, c in (files or {}).items() if c is None}  # a deleted path is untracked: a later re-creation needs `add` again
        sh("commit", "-q", "-a", "--allow-empty", "--no-verify", "-m", msg)
    shas = sh("rev-list", "--reverse", "HEAD").split()
    return g, shas, lambda i: sh("checkout", "-q", shas[i])


@pytest.fixture(scope="module")
def repo(tmp_path_factory):
    fc = B["factory_code"]
    reg = lambda rows, text=None: {REGF: text or json.dumps({"schema": "words/2", "records": rows})}
    plain = reg([{"id": "W-1", "kind": "word"}, {"id": "D-1", "kind": "decision"}, {"id": "W-2", "kind": "word"},
                 {"id": "W-3", "kind": "word", "supersedes": "W-2"}])
    steps = [(msg, rows and dict(budg(rows), **extra)) for msg, rows, extra in (
        ("empty", None, {}), ("budgets", B, plain), ("raise", ceil(factory_code=4), {}),
        ("ratchet-raise: budgets.json factory_code -- W-1", ceil(factory_code=4), {}),
        ("budget-raise: crap_limit -- x", ceil(factory_code=2, crap_limit=21), {}),
        ("removed", {k: v for k, v in B.items() if k != "factory_code"}, {}),
        ("unit", dict(B, factory_code=dict(fc, unit="bytes")), {}),
        ("paths", dict(B, factory_code=dict(fc, paths=["nothing/*.py"])), {}),
        ("quoted\n\n  > ratchet-raise: budgets.json factory_code -- W-9", ceil(factory_code=5), {}),
        ("ratchet-raise: budgets.json factory_code -- D-1", ceil(factory_code=6), {}),
        ("ratchet-raise: budgets.json factory_code -- W-2", ceil(factory_code=7), {}),
        ("ratchet-raise: budgets.json factory_code -- W-1", ceil(factory_code=8), reg(None, "{not json")),
        ("the ceiling dropped", ceil(factory_code=None), plain),
        ("ratchet-raise: budgets.json factory_code -- W-1", ceil(factory_code=None), {}),
        ("over its ceiling", ceil(factory_code=None, rules_worker=1), {"CLAUDE.md": "ab\n"}))]
    return world(tmp_path_factory, steps)


# expected from: B20 part9:127, 132, 139; C1-2 part2:100; F245; the owner's word 26.11 about 11:01 (crap_limit); t-1991 B2, F5, M1 (F8 rows: test_universality);
# rows (9,8), (10,9), (11,10): F252 and the t-2023 brief (red on a kind outside kinds, on a superseded record, on an absent or unreadable registry)
@pytest.mark.parametrize("head, base, env, code, has, hasnt", [
    (2, 1, 0, 1, "new: forge/budgets.json::factory_code", None),
    (2, 1, 1, 1, "new: forge/budgets.json::factory_code", None),
    (3, 1, 0, 0, "", "new:"),
    (9, 8, 0, 1, "cannot resolve D-1: kind decision, wants word", None),
    (10, 9, 0, 1, "cannot resolve W-2: superseded by W-3", None),
    (11, 10, 0, 1, "cannot resolve W-1: not in forge/owner-words.yaml or the registry is unreadable", None),
    (3, 0, 0, 0, "born", None),
    (4, 3, 0, 1, "new: forge/budgets.json::crap_limit", "::factory_code"),
    (4, 0, 0, 0, "born", "new:"),
    (4, None, 0, 0, "raises not judged: no base", "new:"),
    (4, "nope", 0, 2, "not a commit", None),
    (3, 2, 0, 0, "ceiling 4", "new:"),
    (5, 4, 0, 1, "row removed", None),
    (6, 4, 0, 1, "scan narrowed", None),
    (7, 4, 0, 1, "scan narrowed", None),
    (8, 4, 0, 1, "cannot resolve W-9", "needs"),
    (12, 11, 0, 1, "new: forge/budgets.json::factory_code", None),  # W-226: a dropped ceiling is a raise
    (13, 11, 0, 0, "", "new:"),  # the line with a live word covers it
    (13, 12, 0, 0, "", "new:"),
    (14, 13, 0, 1, "value 3 > ceiling 1", "door:"),  # red, but no base finding
])
def test_raises(repo, monkeypatch, head, base, env, code, has, hasnt):
    g, shas, checkout = repo
    checkout(head)
    ref = shas[base] if isinstance(base, int) else base
    if env:
        monkeypatch.setenv("FORGE_BASE", ref)
    c, o = run(sz, g, *(["--base", ref] if ref and not env else []))
    assert c == code and has in o and (hasnt is None or hasnt not in o) and ("\n" + o).count("\ndoor:") == (c == 1 and hasnt != "door:"), o


# expected from: C1-2 part2:100-105; B16 part8:105 and F180 (not set); B20 part9:134 (figure line); the brief section 4
@pytest.mark.parametrize("files, code, has", [
    ({}, 0, ["not set", "absent: 0", "tests: 0 lines, product: 0 lines"]),
    ({"factory/tools/a.py": "a = 1\n\nb = 2\nc = 3\n"}, 0, ["3 nonblank_lines"]),
    ({"factory/tools/a.py": "a\nb\nc\nd\n"}, 1, ["new: forge/budgets.json::factory_code"]),
    ({"factory/data/gate-rules.yaml": "{not json"}, 2, ["cannot judge"]),
    ({"factory/data/gate-rules.yaml": '{"rows": []}', "forge/tools/t.py": "x\n", "forge/tests/t.py": "x\ny\n"}, 0,
     ["gate_rules: 0 rows", "tests: 2 lines, product: 1 lines (ratio 2.00)"]),
    ({"forge/budgets.json": "{not json"}, 2, ["cannot judge"]),
    ({"forge/budgets.json": json.dumps({"rows": {"x": {"unit": "bytes", "paths": ["a"], "ceiling": -1}}})}, 2, ["ceiling"]),
    ({"forge/budgets.json": json.dumps({"rows": {"crap_limit": None}})}, 2, ["unit"]),
    (budg({"go_coverage": {"unit": "limit", "floor": 85}}), 0, ["go_coverage: floor 85"]),
    (budg({"go_coverage": {"unit": "limit", "floor": 101}}), 2, ["go_coverage"]),
    (budg({"go_coverage": {"unit": "limit", "floor": True}}), 2, ["go_coverage"]),
    (budg({"go_other": {"unit": "limit", "floor": 80}}), 0, ["go_other: floor 80"]),  # verdict F9: a floor row is told by its shape, any key
    (budg({"go_other": {"unit": "limit", "floor": -1}}), 2, ["row go_other"]),
    (budg({"go_other": {"unit": "limit", "floor": 80, "ceiling": 90}}), 2, ["row go_other"]),
    ({"factory/cmd/x/main.go": "package main\n", "factory/cmd/x/main_test.go": "package main\n"}, 0,
     ["tests: 1 lines, product: 1 lines"]),
    ({"forge/budgets.json": json.dumps({"rows": {"x": {"unit": "bytes", "paths": ["a"], "ceiling": None}}}), "a": "12345"}, 0,
     ["x: 5 bytes (no ceiling: measured only)"]),  # W-226
    ({"forge/budgets.json": json.dumps({"rows": {"crap_limit": {"unit": "limit", "ceiling": None}}})}, 2, ["ceiling"]),
    ({"forge/budgets.json": json.dumps({"rows": {"stage_start_load": {"unit": "bytes"}}})}, 2, ["C4-6 not built"]),
    ({"forge/hooks/git/pre-push": "a\nb\n", "forge/tools/t.py": "x\n"}, 0, ["product: 3 lines"]),
    ({"forge/tests/old.py": b"# caf\xe9\n"}, 0, ["(ratio n/a: forge/tests/old.py: not UTF-8 at byte offset 5)"]),
    ({"forge/hooks/git/blob": b"\x00\xff"}, 0, ["(ratio n/a: forge/hooks/git/blob: not UTF-8 at byte offset 1)"]),
    ({"factory/tools/a.py": b"a = '\xe9'\n"}, 2, ["factory/tools/a.py: not UTF-8"]),
    (budg({"mechanisms": {"unit": "mechanisms", "ceiling": None}}), 2, ["HEAD: tree unreadable"]),  # AR-27, t-2128 G1: no repo
])
def test_size(tmp_path, files, code, has):
    put(tmp_path, dict(budg(B), **files))
    c, o = run(sz, tmp_path)
    assert c == code and all(h in o for h in has), o


def test_files_absent(tmp_path):
    assert (run(sz, tmp_path)[0], run(uni, tmp_path)[0]) == (2, 2)


def test_coverage_ratchet():
    # expected from: C1-9, B20. A lower coverage requirement loosens the budget.
    before = {"go_coverage": {"unit": "limit", "floor": 85}}
    after = {"go_coverage": {"unit": "limit", "floor": 84}}
    assert "go_coverage" in sz.raised(before, after)
    assert not sz.raised(after, before)


# expected from: C1-2 part2:100 (case-insensitive, word-bounded, code/comments/strings; factory/data not counted); B20 part9:129,
# 131-132; t-1992 N5 and the Lead's edge (PytestRunner, JiraClient, getJiraIssue, playwrightConfig flagged, pytestish not);
# t-1998 F2 probe and the Lead's ruling Q3 (a non-UTF-8 file is a red finding, 1, and the run's other findings are kept)
@pytest.mark.parametrize("files, allow, code, has, hasnt", [
    ({"factory/tools/x.py": "# runs PyTest\nr = 'pytestish'\n", "factory/data/d.yaml": "r: pytest\n"}, [], 1,
     "factory/tools/x.py:1", "x.py:2"),
    ({"factory/hooks/h": "a = 'pytest'\n"}, [], 1, "factory/hooks/h:1", "d.yaml"),
    ({"factory/cmd/x/main.go": "package main // PyTest\n"}, [], 1, "factory/cmd/x/main.go:1", None),
    ({"forge/factory-build.json": '{"out":"factory/bin"}', "factory/bin/x": b"\xff"}, [], 0, "", "factory/bin/x"),
    ({"factory/tools/j.py": "def run_pytest(): pass\n"}, [], 1, "j.py:1", None),
    ({"factory/tools/j.py": "x = 'pytest3'\n"}, [], 1, "j.py:1", None),
    *[({"factory/tools/c.py": src}, [], 1, "c.py:1", None)  # t-1992 N5: camelCase steps and an acronym's end
      for src in ("class PytestRunner:", "JiraClient()", "x = getJiraIssue", "'playwrightConfig'", "JIRAClient")],
    ({"factory/tools/c.py": "x = 'pytestish' + 'myjira'\n"}, [], 0, "", "c.py"),
    ({"factory/tools/y.py": "a = 'pytest'\n"}, [row("y")], 0, "", "y.py:"),
    ({"factory/tools/y.py": "a = 'pytest'\n"}, [row("y", reason="")], 1, "reason", None),
    ({"factory/tools/y.py": "a = 'pytest'\n"}, [row("y"), row("z")], 1, "stale: factory/tools/z.py::pytest", "y.py:"),
    ({"factory/tools/y.py": "a = 1\n"}, [row("y")], 2, "found nothing", None),
    ({"factory/tools/y.py": "a = 1\n"}, [row("y"), row("y")], 2, "duplicate", None),
    ({"factory/notes.md": "ok\nzh \u0436\n"}, [], 1, "factory/notes.md:2", None),
    ({"factory/plant.PNG": b"\x89PNG\x00\xff"}, [], 0, "listed: 1 files not judged (binary): factory/plant.PNG", "cannot parse"),  # L-423PKP
    ({"factory/bad.txt": b"\xff\xfe\x00x"}, [], 1, "new: factory/bad.txt cannot parse", None),  # t-1998 F2 (Lead Q3): 1, as crap
    ({"factory/bad.txt": b"\xff", "factory/notes.md": "zh \u0436\n"}, [], 1, ("factory/bad.txt", "factory/notes.md:1"), None),
])
def test_universality(tmp_path, files, allow, code, has, hasnt):
    put(tmp_path, dict(names(allow), **files))
    c, o = run(uni, tmp_path)
    assert c == code and all(h in o for h in (has if isinstance(has, tuple) else (has,))) and (hasnt is None or hasnt not in o), o


# expected from: C1-8 K6. Git membership cannot change the text scan.
def test_universality_release_binaries(tmp_path_factory):
    index = json.loads(names()["forge/universality-names.json"])
    index["names"]["harness"] = ["claude"]
    files = {"forge/universality-names.json": json.dumps(index),
             "forge/factory-build.json": '{"out":"factory/bin"}',
             "factory/bin/linux-amd64/factory": b"\xff", ".gitignore": "factory/bin/windows-amd64/"}
    root, _, _ = world(tmp_path_factory, [("release", files)])
    ignored = "factory/bin/windows-amd64/factory.exe"
    put(root, {ignored: b"\xff"})
    assert subprocess.check_output(["git", "-C", root, "ls-files", "factory/bin"]).strip() == b"factory/bin/linux-amd64/factory"
    subprocess.run(["git", "-C", root, "check-ignore", "-q", ignored], check=True)
    code, report = run(uni, root)
    assert code == 0 and "cannot parse" not in report, report
    put(root, {"factory/cmd/factory/main.go": 'package main // "claude"', "factory/bad.txt": b"\xff"})
    code, report = run(uni, root)
    assert code == 1 and "factory/cmd/factory/main.go:1" in report and "factory/bad.txt cannot parse" in report, report


# expected from: C1-9 K5: each Go package folder owes a mechanism row and tests do not count as product
def test_go_packages(tmp_path_factory):
    files = {"factory/tools/a/a.go": "package a\n\nfunc a() {}\n", "factory/cmd/b/main.go": "package main\n",
             "factory/tools/a/a_test.go": "package a\n\nfunc TestA() {}\n", "factory/other_test.go": "package factory\n"}
    g, shas, _ = world(tmp_path_factory, [("base", budg(B)), ("go", files)])
    found = sz.items(g, "HEAD")
    assert {"factory/tools/a", "factory/cmd/b"} <= found
    output = io.StringIO()
    with contextlib.redirect_stdout(output):
        assert sz.owed(g, shas[0], print) == 1
    assert "factory/tools/a" in output.getvalue() and "factory/cmd/b" in output.getvalue()
    assert sz.figure(g) == "tests: 3 lines, product: 3 lines (ratio 1.00)"
    assert sz.measure(g, {"paths": ["factory/**/*.go"], "unit": "nonblank_lines"}) == 3


# expected from: hardcode guard spec N1 keys K1-K4 and section 2 (marker form, paired rule, roots); W-540PKP
D, T = "factory/data/d.yaml", "factory/tools/a.py"

@pytest.mark.parametrize("files, code, has, hasnt", [
    ({T: "x = TestResultsDir\n"}, 1, "a.py::testresults factory/tools/a.py:1 (result_place)", None),  # K1 camel step
    ({T: "# LEFT TO YOU\n"}, 1, "(doc_heading)", None),  # K1 case
    ({T: "a = 'e2e_ui', 'unit'\n"}, 1, "a.py::e2e_ui", "a.py::e2e "),  # K1 longest token first
    ({T: "a = 'unit'\n"}, 0, "", "a.py"), ({T: "a = 'unit', 'Unit'\n"}, 0, "", "a.py"),  # K2 one distinct token: no site
    ({T: "a = 'unit', 'smoke'\n"}, 1, "a.py::smoke", None),  # K2 two distinct
    ({D: '{"w": "unit smoke", "default_of": "key:x"}\n'}, 0, "default: %s:1 unit -> key:x" % D, "new:"),  # K3
    ({D: '{"w": "unit smoke", "default_of":"entry:y"}\n'}, 0, "-> entry:y", "new:"),
    ({D: '{"w": "unit smoke", "default_of": "levels"}\n'}, 1, "d.yaml::default_of %s:1 default marker needs" % D, None),
    ({D: '{"default_of": "levels"}\n'}, 1, "default marker needs", None),  # a malformed marker, hit or not
    ({D: '{"default_of": "key:x"}\nunit smoke\n'}, 1, "%s:2 (level)" % D, "default:"),  # the line above marks nothing
    ({T: 'a = "unit smoke"  # "default_of": "key:x"\n'}, 1, "(a default_of marker counts in factory/data only", None),
    ({D: '{"w": "unit", "default_of": "key:x"}\nsmoke\n'}, 1, "%s:2 (level)" % D, None),  # K2/K3 a marked hit counts toward the pair
    ({D: "r: pytest junit\n"}, 0, "", "new:"), ({D: "r: junit.xml\n"}, 1, "%s:1 (result_place)" % D, None),  # K4
])
def test_universality_forms(tmp_path, files, code, has, hasnt):
    put(tmp_path, dict(forms(), **files))
    c, o = run(uni, tmp_path)
    assert c == code and has in o and (hasnt is None or hasnt not in o), o


# expected from: hardcode guard spec N1 K7, K8 (one planted run over a copy of the real tree and list: planted N, caught N; the
# clean-tree half is the exact set) and the plan's success item 1; python is the local minor, the shipped basis names CI's
def test_universality_planted(tmp_path):
    here = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    shutil.copytree(os.path.join(here, "factory"), tmp_path / "factory")
    doc = json.load(open(os.path.join(here, "forge/universality-names.json")))
    put(tmp_path, {"forge/universality-names.json": json.dumps(dict(doc, basis=dict(doc["basis"], python=uni.basis()["python"])))})
    shutil.copyfile(os.path.join(here, "forge/factory-build.json"), tmp_path / "forge/factory-build.json")
    want = set()
    for kind in uni.FORMS:
        for root in uni.NAME_ROOTS + (uni.DATA_ROOT,):
            toks = doc["names"][kind][:2 if kind in uni.PAIRED else 1]
            f = "%s/planted_%s.txt" % (root, kind)
            put(tmp_path, {f: " ".join(toks) + "\n"})
            want |= {"new: %s %s:1 (%s)" % (ratchets.label((f, t.lower())), f, kind) for t in toks}
    c, o = run(uni, tmp_path)
    assert c == 1 and {l for l in o.splitlines() if l.startswith("new:")} == want, o


# expected from: B20 part9:130, 139 (basis drift exit 2, another Python minor exit 3); C1-2 part2:100 (kinds); AR-28 (an empty table)
@pytest.mark.parametrize("data, code, has", [
    ({"basis": dict(uni.basis(), tool="0")}, 2, "basis tool 0 -> 1"),
    ({"basis": dict(uni.basis(), python="9.9")}, 3, "not judged here"),
    ({"basis": {}}, 2, "missing"),
    ({"names": {"runner": []}}, 2, "non-empty list"),
    ({"names": {"cook": ["x"]}}, 2, "outside"),
    ({"names": {}}, 2, "never a pass"),
    ({"names": {"runner": ["junit"], "result_place": [" Junit "]}}, 2, "token Junit is listed under runner and result_place"),
])
def test_names_file(tmp_path, data, code, has):
    put(tmp_path, {"forge/universality-names.json": json.dumps(dict(json.loads(names()["forge/universality-names.json"]), **data))})
    c, o = run(uni, tmp_path)
    assert c == code and has in o, o


# expected from: B20 part9:131-132 (--update shrinks, never empties, --record unresolved); brief section 4
def test_update(tmp_path):
    put(tmp_path, dict(names([row("y"), row("z")]), **{"factory/tools/y.py": "a = 'pytest'\n"}))
    assert "cannot resolve W-1" in run(uni, tmp_path, "--update", "--record", "W-1")[1]
    assert run(uni, tmp_path, "--update")[0] == 0 and run(uni, tmp_path)[0] == 0
    os.remove(tmp_path / "factory/tools/y.py")
    put(tmp_path, {"factory/tools/z.py": "a = 'pytest'\n"})
    c, o = run(uni, tmp_path, "--update")
    assert c == 1 and "refused" in o


@pytest.fixture(scope="module")
def uni_repo(tmp_path_factory):
    doc = json.loads(names()["forge/universality-names.json"])
    state = lambda y, **kw: {"forge/universality-names.json": json.dumps(dict(doc, **kw)), "factory/tools/y.py": y}
    clean, held = state("a = 1\n"), state("a = 'pytest'\n", allow=[row("y")])  # each state green but for its raises
    wide = state("a = 1\n", names=dict(doc["names"], runner=["pytest", "jest"]),
                 basis=dict(uni.basis(), roots=uni.basis()["roots"] + ["x"]))
    other = state("a = 1\n", basis=dict(uni.basis(), constants=dict(uni.basis()["constants"], match="x")))
    older = state("a = 1\n", basis=dict(uni.basis(), python="0.0"))  # a value no live interpreter matches (t-1995 P1)
    return world(tmp_path_factory, [("m", clean), ("m", held), ("m", None), ("m", clean),
                                    ("ratchet-raise: universality-names.json clear -- W-1", None), ("m", wide), ("m", clean),
                                    ("m", other), ("m", clean), ("m", older), ("m", clean), ("m", state("a = 'pytest'\n"))])


# expected from: t-1991 M2, t-1992 N4, t-1994 F1 (probe P3), t-1995 P1 (answer section 8) and the brief section 4 (allow row added, allow emptied, name
# removed, a basis change are raises, N13 `clear` and `basis`; this repo has no registry, so a raise line cannot resolve; no change is green)
@pytest.mark.parametrize("head, base, code, has, hasnt", [
    (1, 0, 1, "allow row added needs", None),
    (2, 1, 0, "", "new:"),
    (3, 2, 1, "universality-names.json::clear allow emptied needs", None),
    (4, 2, 1, "cannot resolve W-1", "needs"),
    (6, 5, 1, "name removed needs", None),
    (6, 5, 1, "names.json::basis basis changed needs", None),
    (8, 7, 1, "names.json::basis basis changed needs", None),
    (10, 9, 0, "", "basis"),  # t-1995 P1: a python-only basis change is not a raise
    (11, 10, 1, "factory/tools/y.py:1", "door:"),  # red, but no base finding
])
def test_universality_raises(uni_repo, head, base, code, has, hasnt):
    g, shas, checkout = uni_repo
    checkout(head)
    c, o = run(uni, g, "--base", shas[base])
    assert c == code and has in o and (hasnt is None or hasnt not in o) and ("\n" + o).count("\ndoor:") == (c == 1 and hasnt != "door:"), o


# expected from: t-1994 M3 mutant and F2 probe P1 (N15: --update warns about an uncommitted path in scope; the files_of glob
# factory/tools/**/*.py also holds a file directly under factory/tools); the dirty file is restored before the asserts
def test_update_warns(uni_repo):
    g, shas, checkout = uni_repo
    checkout(8)
    with open(os.path.join(g, "factory/tools/y.py"), "rb") as fh:
        kept = fh.read()
    put(g, {"factory/tools/y.py": "a = 2\n"})
    c, o = run(uni, g, "--update")
    said = []
    ratchets.update(g, "", {"allow": []}, "allow", uni.key_of, set(), None, uni.RECORD, ["factory/tools/**/*.py"], said.append)
    put(g, {"factory/tools/y.py": kept})
    assert c == 0 and "uncommitted changes in scope: 1 paths" in o and said and "1 paths" in said[0], (o, said)


# expected from: t-1992 N2 and the brief section 4 (no list file -> empty list; a file not born has no drift, is never written)
def test_no_list_file(tmp_path):
    path, said = str(tmp_path / "absent.json"), []
    data, rows = ratchets.load_list(path, "x", uni.key_of)
    assert (data, rows) == ({"basis": None, "allow": []}, []) and ratchets.check_basis(None, uni.basis(), "d") is None
    assert ratchets.update(str(tmp_path), path, data, "allow", uni.key_of, set(), None, uni.RECORD, ["f"], said.append) == 0
    assert not os.path.exists(path) and said == []


# expected from: t-1991 F1, F4; the brief section 4 (a resolved record opens the road; the dead scanner is exit 2); t-1997
# probe A (the Lead's ruling (2): a bad base, 2, beats an unresolved record) and probe D (X3: universality takes no --list)
def test_doors(tmp_path):
    put(tmp_path, dict(names([row("y")], dict(uni.basis(), python="9.9")), **{"factory/tools/y.py": "a = 'pytest'\n"}))
    assert [run(uni, tmp_path, *a)[0] for a in (["--base", "nope"], ["--update", "--record", "D-1", "--base", "nope"])] == [2, 2]
    with pytest.raises(SystemExit, match="2"):
        run(uni, tmp_path, "--list")
    put(tmp_path, names([row("z")]))
    allow = lambda: json.load(open(tmp_path / "forge/universality-names.json"))["allow"]
    assert run(uni, tmp_path, "--update", "--record", "W-1")[0] == 1 and allow() == [row("z")]
    put(tmp_path, {REGF: json.dumps({"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]})})
    run(uni, tmp_path, "--update", "--record", "W-1")
    assert allow() == []
    with pytest.raises(ratchets.Refuse, match="none of the 2"):
        ratchets.judge_list([(("f", "t"), "")], [], str, 0, 2)


# expected from: B16 (b) part8:104 and K2, the verdict t-2128 rows W1-W5: a new tool/hook/yaml/settings entry without a `mechanism:` line red, with it
# green, a `card <id>` part allowed, a blank part red, a covered id is a whole token, a removed tool green, a rename red, a line for no new item printed;
# review 2: G3 (a command id is built encoded, its line covers it), G6 (the Lead: a command-less entry printed, no item), G10 (the Lead: gate rows by
# id, a dashboard.yaml refused), G1/G5 (malformed settings and a ci row with no id: exit 2); review 3: H1 (a tool path with a space is covered by
# its printed id, N23), H2 (a gate row with a non-string id: exit 2)
FULL = {"protects": "p", "origin": "o", "cost": "c", "pays": "y", "detector": "d", "skip": "s"}
RJ = lambda ids, over={}: {sz.ROWS: json.dumps({"rows": [dict(FULL, id=i, **over.get(i, {})) for i in ids]})}  # a row per line is the file's form, not read here
S, Y, Z, T = sz.ROWS, "forge/tools/y.py", "forge/tools/z.py", "forge/tools/"
A, Y2 = T + "a.py", T + "y2.py"
PY ='python "$X/forge/hooks/%s"'
SET = lambda ev, *cmds: json.dumps({"hooks": {ev: [{"hooks": [{"type": "command", "command": c} if c else {"type": "prompt"} for c in cmds]}]}})


@pytest.fixture(scope="module")
def mech(tmp_path_factory):
    h, sh = PY % "h.py", "bash forge/hooks/guard.sh"
    steps = [("base", dict(budg({"mechanisms": {"unit": "mechanisms", "ceiling": None}}), **{"forge/tools/a.py": "a\n", "forge/hooks/check.py": "c\n", "forge/ci-jobs.json": '[{"id": "size"}]'})),
             ("tool", {"forge/tools/x.py": "x\n"}), ("y with a row", dict(RJ([S, Y]), **{Y: "y\n"})),
             ("z with a row lacking cost", dict(RJ([S, Y, Z], {Z: {"cost": ""}}), **{Z: "z\n"})), ("git hook", {"forge/hooks/git/pre-push": "p\n"}),
             ("yaml", {"forge/k.yaml": "k: 1\n"}), ("settings", {".claude/settings.json": SET("Stop", h)}),
             ("moved between events", {".claude/settings.json": SET("Start", h)}), ("note", {"README": "r\n"}),
             ("non-python and prompt entries", {".claude/settings.json": SET("Start", h, sh, None)}), ("factory yaml", {"factory/data/q.yaml": "q: 1\n"}),
             ("refs_scan with a row", dict(RJ([S, Y, Z, T + "refs_scan.py"], {Z: {"cost": ""}}), **{T + "refs_scan.py": "r\n", "forge/ci-jobs.json": '[{"id": "size"}, {"id": "refs"}]'})),
             ("precheck", {"forge/tools/precheck.py": "p\n", ".claude/settings.json": SET("Start", h, sh, None, PY % "check.py")}),
             ("x removed, a row naming no item", dict(RJ([S, Y, Z, T + "refs_scan.py", T + "q.py"], {Z: {"cost": ""}}), **{"forge/tools/x.py": None})),
             ("rename", {"forge/tools/y.py": None, "forge/tools/y2.py": "y\n"}), ("non-ascii name", {"forge/tools/\u0444.py": "f\n"}),
             ("echo hi and a b with rows", dict(RJ([S, Y, Z, T + "refs_scan.py", T + "q.py", "settings:echo%20hi", T + "a%20b.py"], {Z: {"cost": ""}}),
                  **{".claude/settings.json": SET("Stop", h, sh, None, PY % "check.py", "echo  hi"), "forge/tools/a b.py": "ab\n"})),
             ("gate", {"factory/data/gate-rules.yaml": '{"rows": [{"id": "X1"}]}'}),
             ("ci row with no id", {"forge/ci-jobs.json": '[{"id": "size"}, {"name": "refs"}]'}),
             ("malformed settings", {"forge/ci-jobs.json": '[{"id": "size"}]', ".claude/settings.json": '{"hooks": {"Stop": {"hooks": []}}}'}),
             ("views", {".claude/settings.json": SET("Stop", h), "factory/data/dashboard.yaml": '{"rows": []}'}),
             ("gate id not a string", {"factory/data/dashboard.yaml": None, "factory/data/gate-rules.yaml": '{"rows": [{"id": 5}]}'}),
             ("a, y2 answered", dict(RJ([S, A, Y2]), **{"factory/data/gate-rules.yaml": '{"rows": []}'})), ("y2 partial", RJ([S, A, Y2], {Y2: {"detector": "none -- no check", "origin": "none -- prediction"}})), ("y2 loses protects", RJ([S, A, Y2], {Y2: {"detector": "", "protects": ""}})),
             ("repeated id", RJ([S, A, A])), ("rows a dict", {S: '{"rows": {"a": 1}}'}), ("file null", {S: "null"}), ("file deleted", {S: None}),
             ("nine view rows", dict(RJ([S, A, Y2]), **{"factory/data/dashboard.yaml": json.dumps({"rows": [{"id": "V%d" % n} for n in range(1, 10)]})})),
             ("shell tool", {"forge/tools/x.sh": "x\n"})]
    return world(tmp_path_factory, steps)


@pytest.mark.parametrize("head, code, has", [(1, 1, "x.py no complete row in forge/mechanisms.json: lacks protects, origin, cost, pays, detector, skip"), (2, 0, "mechanism rows:"), (3, 1, "z.py no complete row in forge/mechanisms.json: lacks cost\n"),
                                             (4, 1, "mechanism::forge/hooks/git/pre-push"), (5, 1, "mechanism::forge/k.yaml"),
                                             (6, 1, "mechanism::settings:h.py"), (7, 0, "mechanisms:"), (8, 0, "mechanisms:"),
                                             (9, 1, "mechanism::settings:guard.sh"), (10, 1, "mechanism::factory/data/q.yaml"),
                                             (11, 1, "mechanism::ci:refs"), (12, 1, "mechanism::settings:check.py"),
                                             (13, 0, "ignored: mechanism row `forge/tools/q.py`"), (14, 1, "mechanism::forge/tools/y2.py"),
                                             (15, 1, "mechanism::forge/tools/"),
                                             (16, 0, "not counted: Stop hook entry without a command (type prompt)"),
                                             (17, 1, "mechanism::gate:X1"), (18, 2, "forge/ci-jobs.json: each row needs"),
                                             (19, 2, "hooks must be"),
                                             (21, 2, "gate-rules.yaml: each row needs"),
                                             (30, 1, "mechanism::forge/tools/x.sh")])  # t-10997AQF review F14
def test_mechanism_lines(mech, head, code, has):
    g, shas, checkout = mech
    checkout(head)
    c, o = run(sz, g, "--base", shas[head - 1])
    assert c == code and has in o and ("new:" in o) == (code == 1), o
    assert head != 11 or "refs_scan" not in o  # the ci job `refs` is not answered by the row of the tool `refs_scan.py`
    assert head != 8 or "mechanism lines not judged" in run(sz, g)[1]  # no base: nothing owed, and it says so (F5)


# expected from: 2.4 of the spec 20261202-code-held-build.md and W-285: gaps only shrink against the base named, a null or deleted file is judged as such
@pytest.mark.parametrize("head, base, code, has", [(23, 22, 1, "y2.py no complete row in forge/mechanisms.json: lacks detector\n"),
                                             (24, 23, 1, "y2.py no complete row in forge/mechanisms.json: lacks protects\n"), (25, 22, 2, "a repeated id"),
                                             (26, 22, 2, 'must be {"rows"'), (27, 22, 2, 'must be {"rows"'), (28, 22, 1, "mechanism::forge/mechanisms.json deleted"), (29, 22, 1, "mechanism::view:V9"), (0, 0, 0, "mechanism rows: 0 of")])
def test_mechanism_rows(mech, head, base, code, has):
    g, shas, checkout = mech
    checkout(head)
    c, o = run(sz, g, "--base", shas[base])
    assert c == code and has in o and ("new:" in o) == (code == 1), o


# expected from: B16 (a) part8:103 (layer3_kept counts the reason lines under the heading, shrink-only), K4, AGENTS 1024 B row; PARA is the real
# heading paragraph of forge/TESTING.md, which wraps, never its live lines (verdict t-2128 F1; review 2 G2, G4: K3 a later section, K4 a split list)
PARA = re.search(r"Kept outside the layers.*?\n[ \t\r]*\n", open(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))),
                                                                             "TESTING.md"), "rb").read().decode(), re.S).group(0)
@pytest.mark.parametrize("text, code, has", [("Kept outside the layers\n- a\n- b\n", 1, "layer3_kept"), ("Kept outside the layers\n- a\n", 0, "1 kept"),
                                             ("no heading\n- a\n", 0, "0 kept"), (PARA + "none yet.\n", 0, "0 kept"),
                                             (PARA + "- a\n  wraps\n- b\n\n## Later\n- x\n", 1, "2 kept"),
                                             ("Kept outside the layers\n- t1\n- t2\n\n- t3\n", 1, "3 kept")])
def test_layer3_kept(tmp_path, text, code, has):
    put(tmp_path, dict(budg({"layer3_kept": {"unit": "kept", "paths": ["T.md"], "ceiling": 1}}), **{"T.md": text}))
    c, o = run(sz, tmp_path)
    assert c == code and has in o, o


# expected from: ratchets.py::ROOTS (the C1-3 roots; factory stands in the first three lists by its subfolders), L-622IQC
def test_code_root_lists():
    import calibration
    import refs
    import rule_cuts as rc
    miss = [(r, name) for r in ratchets.ROOTS if r != "factory" for name, held in (
        ("rule_cuts.CODE", r + "/" in rc.CODE), ("refs.CODE_DIRS", r + "/" in refs.CODE_DIRS),
        ("size_ratchet.PRODUCT", r + "/**/*.py" in sz.PRODUCT)) if not held]
    miss += [(r, "calibration.CODE_ROOTS") for r in ratchets.ROOTS if not (r + "/").startswith(calibration.CODE_ROOTS)]
    assert not miss, "root missing from a list: %s" % miss
