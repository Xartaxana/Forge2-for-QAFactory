# card: C1-3
"""Data-joint tests of C1-3: the three ratchets (crap, lint, clone) read a small temp tree, in-process through main(argv); ci.py
passes FORGE_BASE to its jobs. The coverage JSON is a fixture, a missing module a monkeypatched sys.modules; one test runs coverage."""
import ast
import contextlib
import io
import json
import os
import re
import subprocess
import sys
import tempfile

import pytest

sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools"))
import ci
import clone_ratchet as clone
import crap_ratchet as crap
import lint_ratchet as lint
import ratchets
from helpers import data_file, symlink_to

# expected from: card B15 edges (non-UTF-8 or BOM -> the refusal names file and byte offset; a clean file reads as before)
@pytest.mark.parametrize("raw,word", [(b"ab\xff", "f.md: not UTF-8 at byte offset 2"), (b"\xef\xbb\xbfx", "at byte offset 0: BOM"), (b"ok", "")])
def test_text_file_offset_and_bom(tmp_path, raw, word):
    (tmp_path / "f.md").write_bytes(raw)
    if not word:
        assert ratchets.text_file(str(tmp_path), "f.md") == "ok"
    else:
        with pytest.raises(ratchets.Refuse, match=re.escape(word)):
            ratchets.text_file(str(tmp_path), "f.md")


TOOLS = {"crap": crap, "lint": lint, "clone": clone}
P = "bakery/tools/u.py"
HOOK = "#!/usr/bin/env python\n"


@pytest.fixture(autouse=True)
def clean_env(monkeypatch):
    for k in [k for k in os.environ if k.startswith(("GIT_", "COVERAGE"))] + ["FORGE_BASE"]:
        monkeypatch.delenv(k, raising=False)


def put(root, files):
    for rel, text in files.items():
        p = os.path.join(root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, "wb") as fh:
            fh.write(text if isinstance(text, bytes) else text.encode("utf-8"))


def run(mod, root, *args):
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        code = mod.main(["--root", str(root)] + list(args))
    return code, buf.getvalue()


def new(out):
    return re.findall(r"^new: (\S+)", out, re.M)


def world(tmp_path, files, limit=20):
    """The files and forge/budgets.json: limit an int, "absent", raw text, or the rows dict."""
    root = str(tmp_path)
    put(root, {**data_file(), **files})
    rows = limit if isinstance(limit, dict) else {"crap_limit": {"unit": "limit", "ceiling": limit}}
    if limit != "absent":
        put(root, {"forge/budgets.json": limit if isinstance(limit, str) else json.dumps({"schema": "budgets/1", "rows": rows})})
    return root


def basis_of(mod):
    """mod.basis() with the invented rows loaded, as main loads them before it asks."""
    with tempfile.TemporaryDirectory() as folder:
        put(folder, data_file())
        mod.SPEC.load(folder)
    return mod.basis()


def fn(name, c):  # complexity c by the F243 rule: 1 + (c - 1) ifs
    return "def %s(x):\n%s    return x\n\n" % (name, "".join("    if x == %d:\n        x += 1\n" % i for i in range(c - 1)))


def body(name, k, v):  # k statements; locals and literals differ with v, the normalised code does not
    s = ["    %s = z.get(%d)\n" % (v, len(v))] + ["    %s = %s + z.get(%d)\n" % (v, v, i) for i in range(1, k - 1)]
    return "def %s(z):\n%s    return %s\n\n" % (name, "".join(s), v)


def frag(name, k, v, tail):  # k equal statements then a tail that differs
    return "def %s(z):\n%s    %s\n\n" % (name, "".join("    %s = z.get(%d)\n" % (v, i) for i in range(k)), tail)


def cov(root, files, covered, tests="0", excl=False, data=True, keyf=str):
    out = {}
    for path, src in files.items():
        ex, miss = set(), set()
        for d in [d for d in ast.parse(src).body if isinstance(d, ast.FunctionDef)]:
            ex.add(d.lineno)
            (ex if d.name in covered else miss).update(s.lineno for s in ast.walk(d) if isinstance(s, ast.stmt) and s is not d)
        out[keyf(path)] = {"executed_lines": sorted(ex), "missing_lines": sorted(miss), "excluded_lines": sorted(ex) if excl else []}
    put(root, {"cov.json": json.dumps({"files": out if data else {}})})
    return ["--coverage-json", os.path.join(root, "cov.json"), "--tests-exit", tests]


LAY = {p: fn("f20", 20) + fn("f21", 21) for p in ("bakery/a.py", "forge/tools/a.py", "forge/hooks/a.py", "scales/tools/a.py")}
LAY["forge/hooks/git/pre-x"] = HOOK + fn("f20", 20) + fn("f21", 21)
OUT = {"forge/hooks/git/pre-x.next": HOOK + fn("f22", 22), "forge/hooks/b.py.next": fn("f22", 22), "forge/tools/d.json": "{}",
       "forge/hooks/git/sh": "#!/bin/sh\n" + fn("f22", 22), "bakery/tests/test_t.py": fn("t22", 22)}
H5, ALL = {P: fn("h5", 5)}, {"f20", "f21", "g25", "g26", "v5"}
DRIFT = dict(H5, **{"forge/baselines/crap.json": json.dumps({"basis": dict(basis_of(crap), python="0.0"), "rows": []})})


# expected from: C1-3 part2:109-113 and the brief (PART 2 section 4 limits, coverage, F241 (a), F253 (a), F255 (a), F256)
@pytest.mark.parametrize("files, kw, code, ids, has", [
    (dict(LAY, **OUT), {"covered": ALL}, 1, [p + "::f21" for p in LAY], ""),  # c20 green, c21 red, .next and sh and tests out
    ({P: fn("u5", 5) + fn("u4", 4) + fn("v5", 5)}, {"covered": {"v5"}}, 1, [P + "::u5"], ""),  # c5 red, c4 at the limit green
    ({P: fn("v5", 5)}, {"covered": ALL, "excl": True}, 1, [P + "::v5"], ""),  # excluded = missing
    ({P: fn("g25", 25) + fn("g26", 26)}, {"limit": 25, "covered": ALL}, 1, [P + "::g26"], ""),
    ({P: fn("v5", 5)}, {"covered": ALL, "tests": "1"}, 3, [], "tests exit 1"),
    ({P: fn("v5", 5)}, {"covered": ALL, "data": False}, 3, [], "not measured: " + P),
    (H5, {}, 3, [], "pip install -r forge/ci-requirements.txt"),
    ({P: fn("h5", 5) + fn("big", 21)}, {}, 1, [P + "::big"], "not judged"),  # exit 1 beats 3
    (H5, {"limit": "absent"}, 2, [], "crap_limit"),
    (H5, {"limit": "{not json"}, 2, [], "crap_limit"),
    (H5, {"limit": {}}, 2, [], "crap_limit"),
    (H5, {"limit": {"crap_limit": {"unit": "bytes", "ceiling": 20}}}, 2, [], "crap_limit"),
    (H5, {"limit": {"crap_limit": {"unit": "limit", "ceiling": "20"}}}, 2, [], "crap_limit"),
    (H5, {"limit": True}, 2, [], "crap_limit"),
    (H5, {"limit": -1}, 2, [], "crap_limit"),
    ({P: fn("v5", 5)}, {"covered": set(), "key": "win"}, 1, [P + "::v5"], ""),  # M3: a Windows key
    ({P: fn("v5", 5)}, {"covered": set(), "key": "abs"}, 1, [P + "::v5"], ""),  # M3: an absolute key under the root
])
def test_crap(tmp_path, monkeypatch, files, kw, code, ids, has):
    root = world(tmp_path, files, kw.get("limit", 20))
    args = []
    if "covered" in kw:
        kf = {"win": lambda p: p.replace("/", "\\"), "abs": lambda p: root.replace("\\", "/") + "/" + p}.get(kw.get("key"), str)
        args = cov(root, files, kw["covered"], kw.get("tests", "0"), kw.get("excl", False), kw.get("data", True), kf)
    else:
        monkeypatch.setitem(sys.modules, "coverage", None)
    c, o = run(crap, root, *args)
    assert c == code and sorted(new(o)) == sorted(ids) and has in o, o


# expected from: PART 2 section 4 coverage and JSON edges (a named input that cannot be read is never covered, and 2 beats 1
# and 3 even when nothing needs coverage); F254 usage
@pytest.mark.parametrize("text, args, code, has, files", [
    (None, ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "coverage JSON", H5),
    ("{not json", ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "coverage JSON", H5),
    ('{"files": []}', ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "files", H5),
    ('{"files": {"p": {"executed_lines": ["a"], "missing_lines": []}}}', ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "integers", H5),
    ('{"files": {"p": {"executed_lines": [1]}}}', ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "missing_lines", H5),
    ('{"files": {}}', ["--coverage-json", "{j}"], 3, "tests exit not given", H5),
    ('{"files": {}}', ["--tests-exit", "0"], 2, "usage", H5),
    ("{not json", ["--coverage-json", "{j}", "--tests-exit", "1"], 2, "coverage JSON", H5),  # F4: 2 beats 3
    (None, ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "coverage JSON", {P: fn("h4", 4)}),  # F4: read first, though no function needs coverage
    (None, ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "coverage JSON", DRIFT),  # t-1997 X2 probe E: 2 beats drift 3
    ("{not json", ["--coverage-json", "{j}", "--tests-exit", "0", "--update", "--record", "D-1"], 2, "coverage JSON", H5),  # X2
    ('{"files": {}, "files": {}}', ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "duplicate key files", H5),  # L-62: never the last value
    ('{"files": NaN}', ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "NaN is no number", H5),  # L-62
    ("[" * 100000, ["--coverage-json", "{j}", "--tests-exit", "0"], 2, "coverage JSON: not valid UTF-8 JSON (maximum recursion", H5),  # L-62
])
def test_coverage_input(tmp_path, text, args, code, has, files):
    root = world(tmp_path, files)
    j = os.path.join(root, "cov.json")
    put(root, {"cov.json": text} if text else {})
    c, o = run(crap, root, *[j if a == "{j}" else a for a in args])
    assert c == code and has in o, o


# expected from: N3.4 and the CRAP_CLAUSE (--local reaches the road: a local: false tests row is not judged here, exit 3)
def test_crap_local_door(tmp_path, monkeypatch):
    monkeypatch.delenv("FORGE_CI_LOCAL", raising=False)
    monkeypatch.setattr(crap, "check_coverage", lambda: None)
    row = {"id": "tests", "command": "python -B -m pytest forge/tests", "card": "x", "state": "built", "local": False}
    c, o = run(crap, world(tmp_path, dict(H5, **{"forge/ci-jobs.json": json.dumps([row])})), "--local")
    assert c == 3 and "tests row is local: false" in o, o


# expected from: PART 2 N23 (an identity is one token, whitespace %20) and N25 (rows of a part not judged are skipped, mutant M2)
@pytest.mark.parametrize("rel, rid", [(P, P + "::h5"), ("bakery/tools/a b.py", "bakery/tools/a%20b.py::h5")])
def test_crap_rows(tmp_path, monkeypatch, rel, rid):
    root = world(tmp_path, {rel: fn("h5", 5)})
    put(root, {"forge/baselines/crap.json": json.dumps({"basis": basis_of(crap), "rows": [{"id": rid, "reason": "r"}]})})
    monkeypatch.setitem(sys.modules, "coverage", None)
    c, o = run(crap, root)
    assert c == 3 and "stale" not in o and rid + " complexity 5" in run(crap, root, "--list")[1], o


# expected from: t-2128 review H3 (encode injective: 'a b' != 'a%20b'; a space is still %20, a literal % is %25) and N23
@pytest.mark.parametrize("text, want", [("a b", "a%20b"), ("a%20b", "a%2520b"), ("50%", "50%25"), ("", "")])
def test_encode_injective(text, want):
    assert ratchets.encode(text) == want
    assert ratchets.label(want) == want and ratchets.finding(want, "d") == "new: %s d" % want  # printing never escapes a built id twice (kills M2)


# expected from: PART 2 N23 (a lint identity with whitespace in its arguments is one token)
def test_lint_identity(tmp_path):
    root = world(tmp_path, {P: "from os import *\nfrom re import *\nx = path\n"}, "absent")
    assert P + "::ImportStarUsage:path,os,%20re " in run(lint, root, "--list")[1]


# expected from: F243 (the rule text) and PART 2 N22 (rows, qualnames, #k)
@pytest.mark.parametrize("src, want", [
    ("def f(x):\n    if x:\n        pass\n", {"f": 2}),
    ("def f(x):\n    for i in x:\n        pass\n    while x:\n        pass\n", {"f": 3}),
    ("def f(x):\n    try:\n        pass\n    except A:\n        pass\n    except B:\n        pass\n", {"f": 3}),
    ("def f(x):\n    return [a for a in x if a] if x else 0\n", {"f": 3}),
    ("def f(x):\n    assert x and x or x\n", {"f": 4}),
    ("def f(x):\n    match x:\n        case 1:\n            pass\n        case 2:\n            pass\n", {"f": 3}),
    ("def f(x):\n    with x:\n        pass\n", {"f": 1}),
    ("def f(x):\n    def g(y):\n        if y:\n            pass\n    return g\n", {"f": 1, "f.g": 2}),
    ("def f(x):\n    return lambda y: y if x else 0\n", {"f": 2}),
    ("class C:\n    if True:\n        pass\n    def m(self):\n        pass\n", {"C.m": 1}),
    ("def f(x):\n    pass\n\n\ndef f(x):\n    if x:\n        pass\n", {"f": 1, "f#2": 2}),
])
def test_complexity(tmp_path, src, want):
    c, o = run(crap, world(tmp_path, {"bakery/tools/s.py": src}, 100), "--list")
    got = {k: int(v) for k, v in re.findall(r"^bakery/tools/s\.py::(\S+) complexity (\d+)", o, re.M)}
    assert c == 0 and got == want, o


SRC = "import os\nimport re\n"
IDS = ["bakery/tools/x.py::UnusedImport:os", "bakery/tools/x.py::UnusedImport:re"]


# expected from: B20 part9:129-132, 138-140 (K1 a moved finding, K2 basis, K3 stale and --update, K4 dead scanner), reason rule
@pytest.mark.parametrize("src, rows, basis, args, code, has, left", [
    ("\n" * 10 + SRC, "ok", {}, [], 0, "", 2),
    (SRC, "bare", {}, [], 1, "row has no reason", 2),
    (SRC, "bare", {}, ["--update"], 1, "row has no reason", 2),  # t-1997 mutant M2: a reasonless row keeps --update red
    (SRC, "ok", {"python": "3.0"}, [], 3, "py -3.0 -m pip install -r forge/ci-requirements.txt, then py -3.0 -B forge/tools/lint_ratchet.py (Windows)", 2),  # expected from: ruling R3
    (SRC, "ok", {"tool": "pyflakes 0.0"}, [], 2, "0.0", 2),
    (SRC, "ok", {"roots": ["bakery", "forge/tools", "forge/hooks", "scales/tools"]}, [], 2, "roots", 2),
    ("import os\n", "ok", {}, [], 1, "stale: " + IDS[1], 2),
    ("import os\n", "ok", {}, ["--update"], 0, "updated", 1),
    ("x = 1\n", "ok", {}, [], 2, "ratchet-raise: lint.json clear -- <id>", 2),
    ("x = 1\n", "ok", {}, ["--update"], 2, "--update --record <W-n | D-n>", 2),
    ("x = 1\n", "ok", {}, ["--update", "--record", "W-1"], 0, "updated: 2 stale rows removed", 0),
    ("x = 1\n", "ok", {}, ["--update", "--record", "D-1"], 1, "cannot resolve D-1", 2),
    (None, "ok", {}, ["--update", "--record", "W-1"], 2, "not there: bakery; door", 2),
])
def test_list_rules(tmp_path, src, rows, basis, args, code, has, left):
    root = world(tmp_path, {"bakery/tools/x.py" if src else "moved/x.py": src or "x = 1\n", "forge/owner-words.yaml": '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}'})
    path = "forge/baselines/lint.json"
    put(root, {path: json.dumps({"basis": dict(basis_of(lint), **basis), "rows": [
        {"id": i, "reason": "r"} if rows == "ok" else {"id": i} for i in IDS]})})
    for folder in lint.SPEC.roots[0 if src else 1:]:  # basis_of loaded them; without a source the first, bakery, has moved
        put(root, {folder + "/y.py": "x = 1\n"})  # files are read there: a count of files alone does not tell the move
    c, o = run(lint, root, *args)
    assert c == code and has in o and len(json.load(open(os.path.join(root, path), encoding="utf-8"))["rows"]) == left, o


# expected from: B20 part9:127-132 (a row added, the list emptied and a basis change are raises; python alone is not)
@pytest.mark.parametrize("old, now, keys", [
    ({"rows": [{"id": "a"}], "basis": {"t": 1}}, {"rows": [{"id": "a"}, {"id": "b"}], "basis": {"t": 1}}, {"b"}),
    ({"rows": [{"id": "a"}], "basis": {}}, {"rows": [], "basis": {}}, {"clear"}),
    ({"rows": [], "basis": {"t": 1}}, {"rows": [], "basis": {"t": 2}}, {"basis"}),
    ({"rows": [], "basis": {"python": "3.11"}}, {"rows": [], "basis": {"python": "3.12"}}, set()),
    ({"nothing": 1}, {"rows": [], "basis": {}}, None),
])
def test_raised(old, now, keys):
    if keys is None:
        with pytest.raises(ratchets.Refuse):
            ratchets.raised(old, now, crap.SPEC)
    else:
        assert set(ratchets.raised(old, now, crap.SPEC)) == keys


A = {"forge/tools/c1.py": body("p", 5, "w"), "forge/hooks/c2.py": body("q", 5, "kk")}
B = {"forge/tools/e1.py": body("m", 6, "a"), "forge/hooks/e2.py": body("n", 6, "bb")}


# expected from: PART 2 N27 and section 4 (5 statements AT, 4 below; window 6 AT, 5 below; one scope; tests out, F256)
@pytest.mark.parametrize("files, has, hasnt", [
    (dict(A, **{"forge/tools/d1.py": body("p4", 4, "w"), "forge/hooks/d2.py": body("q4", 4, "kk"),
                "bakery/tests/test_c.py": body("t", 5, "m")}), ["function 5 statements, 2 copies", "c1.py", "c2.py"],
     ["d1.py", "test_c.py"]),
    ({"forge/tools/d1.py": body("p4", 4, "w"), "forge/hooks/d2.py": body("q4", 4, "kk")}, [], ["new:"]),
    ({"forge/tools/f1.py": frag("a", 6, "w", "print(w)"), "forge/hooks/f2.py": frag("b", 6, "kk", "del kk")},
     ["fragment 6 statements, 2 copies"], []),
    ({"forge/tools/f1.py": frag("a", 5, "w", "print(w)"), "forge/hooks/f2.py": frag("b", 5, "kk", "del kk")}, [], ["new:"]),
    ({"forge/tools/t.py": "".join("x%d = %s\n" % (i, " + ".join(["1"] * 1500)) for i in range(6))}, [], ["new:"]),  # F5: deep, parses
])
def test_clone_measure(tmp_path, files, has, hasnt):
    c, o = run(clone, world(tmp_path, files, "absent"))
    assert c == (1 if has else 0) and all(h in o for h in has) and not any(h in o for h in hasnt), o


# expected from: B20 part9:131 (c) the diverged hint; PART 2 N27 (shrunk is green)
def test_clone_rows(tmp_path):
    root = world(tmp_path, dict(A, **B), "absent")
    fp = {"A": "", "B": ""}
    for line in [ln for ln in run(clone, root)[1].splitlines() if ln.startswith("new: ")]:
        fp["A" if "c1.py" in line else "B"] = line.split()[1]
    rows = [{"id": fp["A"], "members": ["forge/tools/c1.py", "forge/hooks/c2.py", "forge/tools/e1.py"], "reason": "r"},
            {"id": fp["B"], "members": ["forge/tools/e1.py", "forge/hooks/e2.py"], "reason": "r"}]
    put(root, {"forge/baselines/clone.json": json.dumps({"basis": basis_of(clone), "rows": rows})})
    c, o = run(clone, root)
    assert c == 0 and "shrunk: " + fp["A"] in o and "new:" not in o, o
    put(root, {"forge/hooks/c2.py": "def q(z):\n    return 1\n"})
    c, o = run(clone, root)
    assert c == 1 and "stale: %s diverged: changed in one place" % fp["A"] in o, o


# expected from: PART 2 section 4 scope and reading (cannot parse is red in every tool, never allowed; --update refused)
@pytest.mark.parametrize("name", list(TOOLS))
@pytest.mark.parametrize("src", ["def (:\n", b"s = '\xe9'\n", "x = " + " + ".join(["1"] * 60000) + "\n"], ids=["syntax", "latin1", "deep"])
def test_unreadable(tmp_path, name, src):
    root = world(tmp_path, {"bakery/tools/bad.py": src, "forge/tools/ok.py": "x = 1\n"})
    c, o = run(TOOLS[name], root)
    c2, o2 = run(TOOLS[name], root, "--update")
    assert (c, c2) == (1, 1) and "new: bakery/tools/bad.py cannot parse" in o and not os.path.exists(root + "/forge/baselines"), o2


# expected from: PART 2 N29 and F246 (one driver: an unresolved --record is exit 1 before any scan; a scope no file of which could
# be read at all is exit 2, N2; one read but not parsed is still read, c13's red in all three); t-1997 probe A (the Lead's
# ruling (2): a bad base, 2, beats an unresolved record) and probe F (N23: a row id is one token, a hand row with a space is 2);
# t-1998 F1 probe and the Lead's ruling Q2 (non-python basis drift 2 > unresolved record 1 > python-minor drift 3)
NO_D1 = "cannot resolve D-1: the registry cannot be read: forge/owner-words.yaml: No such file or directory " + ratchets.words.REPAIR_DOOR  # F4 (t-9766JGZ)


@pytest.mark.parametrize("name", list(TOOLS))
@pytest.mark.parametrize("files, args, deny, code, has", [
    ({}, ["--update", "--record", "D-1"], False, 1, NO_D1),
    ({}, ["--update", "--record", "D-1", "--base", "nope"], False, 2, "base nope: not a commit"),
    ({"forge/baselines/%s.json" % n: json.dumps({"basis": {}, "rows": [{"id": "a b.py::h5", "reason": "r"}]}) for n in TOOLS},
     [], False, 2, 'row id "a b.py::h5" holds whitespace'),
    ({"bakery/tools/bad.py": "x = 1\n"}, [], True, 2, "read none of the 1 files"),
    ({"bakery/tools/bad.py": "def (:\n"}, [], False, 1, "cannot parse"),
    ({"forge/baselines/%s.json" % n: json.dumps({"basis": {}, "rows": []}) for n in TOOLS}, ["--update", "--record", "D-1"],
     False, 2, "basis tool missing"),  # t-1998 F1 (Lead Q2): a non-python basis drift, 2, beats an unresolved record
    ({"forge/baselines/%s.json" % n: {"python": "0.0"} for n in TOOLS}, ["--update", "--record", "D-1"], False, 1,
     NO_D1),  # t-1998 F1: an unresolved record, 1, beats a python-minor drift, 3 (a dict: the tool's basis)
])
def test_driver(tmp_path, monkeypatch, name, files, args, deny, code, has):
    def denied(root, rel):
        raise PermissionError(13, "denied")
    if deny:
        monkeypatch.setattr(ratchets, "raw_of", denied)
    files = {rel: json.dumps({"basis": dict(basis_of(TOOLS[name]), **t), "rows": []}) if isinstance(t, dict) else t
             for rel, t in files.items()}
    c, o = run(TOOLS[name], world(tmp_path, files, "absent"), *args)
    assert c == code and has in o, o


# expected from: t-1997 probe B (an unexpected error is exit 2, its line never an absolute path: entry prints describe)
def test_entry(tmp_path, monkeypatch):
    put(str(tmp_path / "s"), {"checks.py/a.py": "", "one.py": ""})  # expected from: fix round spec B
    assert ratchets.files_of(str(tmp_path / "s"), ratchets.suffixed(["checks.py", "one.py"], ".py")) == ["checks.py/a.py", "one.py"]
    def boom(mod, argv):
        raise PermissionError(13, "denied", "/abs/secret/b.py")
    monkeypatch.setattr(ratchets, "drive", boom)
    c, o = run(crap, tmp_path)
    assert c == 2 and "cannot judge: PermissionError: denied" in o and "secret" not in o, o


# expected from: PART 2 section 4 (an empty file is green; K1 the empty repository; pyflakes first, exit 2 with the door)
@pytest.mark.parametrize("name", list(TOOLS))
@pytest.mark.parametrize("files", [{}, {"bakery/tools/e.py": ""}])
def test_clean_inputs(tmp_path, name, files):
    assert run(TOOLS[name], world(tmp_path, files, "absent"))[0] == 0


def test_pyflakes_absent(tmp_path, monkeypatch):
    for mod in ("pyflakes", "pyflakes.api"):  # both: an earlier row may have cached the submodule
        monkeypatch.setitem(sys.modules, mod, None)
    c, o = run(lint, world(tmp_path, {}, "absent"))
    assert c == 2 and "pip install -r forge/ci-requirements.txt" in o


# expected from: PART 2 F254 (a): the tests row of the one job list, `python -B -m pytest <args>`
@pytest.mark.parametrize("jobs, want", [
    ([{"id": "tests", "command": "python -B -m pytest forge/tests -q", "card": "x", "state": "built"}], "forge/tests -q"),
    ([{"id": "tests", "command": "python -B -m pytest forge/tests", "card": "x", "state": "not_built"}], crap.NotJudged),
    ([{"id": "tests", "command": "pytest forge/tests", "card": "x", "state": "built"}], crap.NotJudged),
    ([], crap.NotJudged),
    (None, ratchets.Refuse),
    ([{"id": "tests", "command": "python -B -m pytest forge/tests", "card": "x", "state": "built", "local": False}], crap.NotJudged),
])
def test_tests_command(tmp_path, monkeypatch, jobs, want):
    monkeypatch.setenv("FORGE_CI_LOCAL", "1")  # verdict t-9173 r2 N4 (5); a row with no local key is still judged under it
    put(str(tmp_path), {"forge/ci-jobs.json": json.dumps(jobs)} if jobs is not None else {})
    if isinstance(want, str):
        assert crap.tests_command(str(tmp_path)) == want
    else:
        with pytest.raises(want):
            crap.tests_command(str(tmp_path))


# expected from: F245 (c) and PART 2 section 4 (a job sees FORGE_BASE iff ci.py resolved a base, and it equals that base)
@pytest.mark.parametrize("given, want_base", [(True, True), (False, False)])
def test_ci_base(tmp_path, monkeypatch, given, want_base):
    head, got = ci.commit_of("HEAD"), os.path.join(str(tmp_path), "got.txt")
    put(str(tmp_path), {"job.py": "import os, sys\nopen(sys.argv[1], 'w').write(os.environ.get('FORGE_BASE', ''))\n"})
    put(str(tmp_path), {"jobs.json": json.dumps([{"id": "fb", "card": "x", "state": "built", "command": '"%s" -B "%s" "%s"' % (
        sys.executable, os.path.join(str(tmp_path), "job.py"), got)}])})
    monkeypatch.setenv("FORGE_BASE", "deadbeef")
    if not given:
        monkeypatch.setenv("GITHUB_ACTIONS", "true")  # on a dev clone origin/main resolves and would be the default
    with contextlib.redirect_stdout(io.StringIO()):
        assert ci.main(["--list", os.path.join(str(tmp_path), "jobs.json")] + (["--base", head] if given else [])) == 0
    assert head and open(got).read() == (head if want_base else "")


# ci.py rows through main(argv): one temp git repo (4 commits) stands for ci.ROOT; the list under test is a file passed by --list
def row(i, state="built", cmd=None):
    return {"id": i, "card": "x", "state": state, "command": (cmd if cmd is not None else '"%s" -c "import sys; sys.exit(0)"' % sys.executable) if state == "built" else ""}


def exit_with(n, tail=""):
    return '"%s" -c "import sys; sys.exit(%d)"%s' % (sys.executable, n, tail)


OLD = [row("a"), row("b"), row("nb", "not_built")]


@pytest.fixture(scope="module")
def repo(tmp_path_factory):
    root, shas = str(tmp_path_factory.mktemp("cirepo")), {}
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull)

    def git(*a):
        return subprocess.run(["git", "-C", root, "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false"] + list(a),
                              check=True, capture_output=True, env=env).stdout.decode().strip()
    git("init", "-q")
    for name, msg, text in (("c0", "born", None), ("c1", "list", json.dumps(OLD).encode()), ("c2", "retire-job: b -- merged away", None),
                            ("c3", "bad", b"\xff\xfe")):
        if text:
            put(root, {"forge/ci-jobs.json": text})
        git("add", "-A")
        git("commit", "-q", "--allow-empty", "-m", msg)
        shas[name] = git("rev-parse", "HEAD")
    shas["root"] = root
    shas["d"], shas["lone"] = (git("commit-tree", "HEAD^{tree}", "-m", "d", *p) for p in (["-p", shas["c1"]], []))  # L-654BVV
    return shas


@pytest.fixture
def ci_repo(repo, monkeypatch):
    monkeypatch.setattr(ci, "ROOT", repo["root"])
    return repo


def go(tmp_path, now, args, shas):
    """ci.main over the list `now` (rows or raw bytes); an argument @c1 is that commit's sha. Returns (code, stdout)."""
    path = os.path.join(str(tmp_path), "jobs.json")
    put(str(tmp_path), {"jobs.json": now if isinstance(now, bytes) else json.dumps(now)})
    argv = ["--list", path] + [shas[a[1:]] if a.startswith("@") else a for a in args]
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        code = ci.main(argv)
    return code, buf.getvalue()


# expected from: shrink-only part4b-2:16 and TESTING.md rule 6; a built row is not deleted, retire-job: <id> -- <reason> door: plan
# the light plan of 25.11, item 3; exit 2 on an unjudgeable base: part2:141. has = the id the verdict names
# (None: the exit code only)
@pytest.mark.parametrize("now, args, code, has", [
    (OLD, [], 0, None),
    (OLD, ["--base", "@c0"], 0, None),
    (OLD, ["--base", "@c1", "--head", "@c1"], 0, None),
    (OLD + [row("n2", "not_built")], ["--base", "@c1", "--head", "@c1"], 1, "n2"),
    ([row("a"), row("nb", "not_built")], ["--base", "@c1", "--head", "@c1"], 1, "b"),
    ([row("a"), row("nb", "not_built")], ["--base", "@c1", "--head", "@c2"], 0, "b"),
    ([row("b"), row("nb", "not_built")], ["--base", "@c1", "--head", "@c2"], 1, "a"),
    (OLD, ["--base", "@c3", "--head", "@c3"], 2, "@c3:forge/ci-jobs.json"),
    (OLD, ["--base", "nope"], 2, "nope"),
])
def test_ci_check(tmp_path, ci_repo, now, args, code, has):
    c, o = go(tmp_path, now, ["check"] + args, ci_repo)
    has = ci_repo[has[1:3]] + has[3:] if has and has[0] == "@" else has  # @cN = that commit's sha
    assert c == code and (has is None or re.search(r"\b%s\b" % re.escape(has), o.split(" (")[0])) and ("\n" + o).count("\ndoor:") == (c == 1), o  # the parenthesised tail is ci.py's prose


# expected from: the output lines' readers in .github/workflows/ci.yml (job `list` outputs, job `matrix` `if`, job `all-green` env and verdict; data joint, TESTING.md rule 2) and part4b-2:16
# (green, not built: N (<ids>)); base= and head= are empty when not given; base= is the base ci.py resolved (ci.yml: the `ci.py matrix` step, job `matrix` BASE/HEAD env and `--only` step, F245 (c)):
# zeros are no base, the fallback's merge-base with head is c1
@pytest.mark.parametrize("args, base, head", [
    ([], "", ""),
    (["--base", "@c1", "--head", "@c2"], "c1", "c2"),
    (["--head", "@c2"], "", "c2"),
    (["--base", "0" * 40, "--head", "@c3", "--base-fallback", "@c1"], "c1", "c3"),
])
def test_ci_matrix(tmp_path, ci_repo, args, base, head):
    gh = os.path.join(str(tmp_path), "out.txt")
    c, o = go(tmp_path, OLD, ["matrix"] + args + ["--github-output", gh], ci_repo)
    out = dict(l.split("=", 1) for l in open(gh, encoding="utf-8").read().splitlines())
    assert c == 0 and json.loads(out["include"]) == {"include": [{"id": "a", "go": True, "pip": True}, {"id": "b", "go": True, "pip": True}]} and out["count"] == "2", out
    assert out["nb_line"] == "not built: 1 (nb)" and out["base"] == ci_repo.get(base, "") and out["head"] == ci_repo.get(head, ""), out


# expected from: TESTING.md rule 7 and part4b-2:21 (exit 3 is not judged here, red on Actions; a token with no value is 3);
# part2:141 only for 'not built: <job>, listed' (--only names a built row)
G = [dict(row("a"), group="g"), dict(row("b", cmd=exit_with(1)), group="g"), row("c")]


@pytest.mark.parametrize("rows, args, actions, code, has, hasnt", [
    ([row("a")], [], None, 0, ["ok   a", "not built: 0"], ["FAIL"]),
    ([row("a", cmd=exit_with(1)), row("b"), row("nb", "not_built")], [], None, 1, ["FAIL a (exit 1)", "ok   b", "not built: 1 (nb)", "failed: a"], []),
    ([row("a", cmd=exit_with(3))], [], None, 0, ["not judged here: a"], ["FAIL", "failed"]),
    ([row("a", cmd=exit_with(3))], [], "true", 1, ["FAIL a (exit 3)", "failed: a"], ["not judged"]),
    ([row("a", cmd=exit_with(0, " {base}"))], [], None, 0, ["not judged here: a"], ["FAIL"]),
    ([row("a", cmd=exit_with(0, " {base}"))], [], "true", 1, ["FAIL a (exit 3)"], ["not judged"]),
    ([row("a", cmd=exit_with(0, " {base}"))], ["--base", "@c1"], "true", 0, ["ok   a"], ["FAIL"]),
    ([row("a", cmd=exit_with(1)), row("b")], ["--only", "b"], None, 0, ["ok   b"], ["FAIL", "not built"]),
    ([row("a"), row("nb", "not_built")], ["--only", "nb"], None, 2, ["cannot judge: --only nb"], ["ok"]),
    ([row("a")], ["--only", "zz"], "true", 2, ["cannot judge: --only zz"], ["ok"]),
    (G, ["--only", "g"], None, 1, ["ok   a", "FAIL b (exit 1)", "failed: b"], ["ok   c"]),
    (G, ["--only", "a,c"], None, 0, ["ok   a", "ok   c"], ["FAIL"]),
    (G, ["--only", "g,zz"], None, 2, ["cannot judge: --only zz"], ["ok", "FAIL"]),
    (G, ["--only", "a,,b"], None, 2, ["cannot judge: --only"], ["ok", "FAIL"]),
    (G, ["--only", ""], None, 2, ["cannot judge: --only"], ["ok", "FAIL"]),
    ([dict(row("n", "not_built"), group="h"), row("a")], ["--only", "h"], None, 2, ["cannot judge: --only h"], ["ok"]),
    (G, ["--only", "g"], "true", 1, ["::error title=b::"], []),
])
def test_ci_run_all(tmp_path, ci_repo, monkeypatch, rows, args, actions, code, has, hasnt):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False) if actions is None else monkeypatch.setenv("GITHUB_ACTIONS", actions)
    c, o = go(tmp_path, rows, args, ci_repo)
    assert c == code and all(h in o for h in has) and not any(h in o for h in hasnt), o


# expected from: dispatch t-9173 (L-93): FORGE_CI_LOCAL=1 skips a `local: false` row with one line, no verdict; any other value runs it;
# `local` must be a JSON boolean; matrix ignores both
LOCAL = [row("a"), dict(row("t", cmd=exit_with(1)), local=False)]
SKIP = "not run here: t (local: false; Actions runs it)"


@pytest.mark.parametrize("rows, args, env, code, has, hasnt", [
    (LOCAL, [], "1", 0, [SKIP, "ok   a"], ["FAIL", "failed"]),
    (LOCAL, [], None, 1, ["FAIL t (exit 1)"], ["not run here"]),
    (LOCAL, [], "0", 1, ["FAIL t (exit 1)"], ["not run here"]),
    (LOCAL, ["--only", "t"], "1", 0, [SKIP], ["FAIL", "ok"]),
    (LOCAL, ["--local"], None, 0, [SKIP, "ok   a"], ["FAIL", "failed"]),  # expected from: brief part C (a flag for cmd.exe)
    ([LOCAL[1]], [], "1", 0, [SKIP], ["FAIL", "ok"]),
    ([dict(row("t", "not_built"), local=False)], [], "1", 0, ["not built: 1 (t)"], ["not run here"]),
])
def test_ci_local_false(tmp_path, ci_repo, monkeypatch, rows, args, env, code, has, hasnt):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    monkeypatch.delenv("FORGE_CI_LOCAL", raising=False) if env is None else monkeypatch.setenv("FORGE_CI_LOCAL", env)
    c, o = go(tmp_path, rows, args, ci_repo)
    assert c == code and all(h in o for h in has) and not any(h in o for h in hasnt), o


# expected from: brief part C; N1.4 (--local reaches the jobs as FORGE_CI_LOCAL=1)
@pytest.mark.parametrize("args, want", [(["--local"], "ok   p"), ([], "FAIL p (exit 1)")])
def test_ci_local_reaches_jobs(tmp_path, ci_repo, monkeypatch, args, want):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    monkeypatch.delenv("FORGE_CI_LOCAL", raising=False)
    cmd = '"%s" -c "import os, sys; sys.exit(os.environ.get(\'FORGE_CI_LOCAL\') != \'1\')"' % sys.executable
    assert want in go(tmp_path, [row("p", cmd=cmd)], args, ci_repo)[1]


def test_ci_matrix_ignores_local(tmp_path, ci_repo, monkeypatch):
    monkeypatch.setenv("FORGE_CI_LOCAL", "1")
    assert go(tmp_path, LOCAL, ["matrix"], ci_repo) == (0, json.dumps({"count": 2, "include": [{"id": "a", "go": True, "pip": True}, {"id": "t", "go": True, "pip": True}], "not_built": []}) + "\n")


def py(code, *args):
    return '"%s" -c "import os, sys; %s" %s' % (sys.executable, code, " ".join(args))


# expected from: 20261225-ci-tests-once-draft.md section 4 and T1 of its section 6; a's own command exits 5, b's own 6
@pytest.mark.parametrize("before, run_, after, tail, args, actions, code, has", [
    (0, 0, 0, "", ["--only", "g"], True, 0, ["ok   a", "feed a -> b: after exit 0", "ok   b"]),
    (0, 1, 0, "", [], True, 1, ["FAIL a (exit 1)", "feed a -> b: after exit 0", "FAIL b (exit 4)"]),
    (0, 0, 2, "", [], True, 1, ["ok   a", "feed a -> b: after exit 2", "FAIL b (exit 3)"]),
    (1, 0, 0, "", [], True, 1, ["feed not taken: a -> b (before exit 1)", "FAIL a (exit 5)", "FAIL b (exit 6)"]),
    (1, 0, 0, "", ["--only", "b"], True, 1, ["FAIL b (exit 6)"]),  # before 1: a feed tried here would print its line
    (0, 0, 0, "", ["--only", "a"], True, 1, ["FAIL a (exit 5)"]),
    (0, 0, 0, "", [], False, 1, ["FAIL a (exit 5)", "FAIL b (exit 6)"]),
    (1, 0, 0, "", ["--local"], True, 1, ["not run here: a", "FAIL b (exit 6)"]),
    (0, 0, 0, " {base}", [], True, 1, ["FAIL a (exit 3)", "FAIL b (exit 6)"]),  # a source that never ran
    (0, 0, 0, " {base}", ["--head", "@c0"], True, 1, ["feed not taken: a -> b (the first", "FAIL a (exit 5)", "FAIL b (exit 6)"]),
    (0, 0, 0, " {base}", ["--base", "@c1", "--head", "@c2"], True, 0, ["ok   a", "feed a -> b: after exit 0", "ok   b"]),
])
def test_ci_feed(tmp_path, ci_repo, monkeypatch, capfd, before, run_, after, tail, args, actions, code, has):
    monkeypatch.setenv("GITHUB_ACTIONS", "true") if actions else monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    monkeypatch.delenv("FORGE_CI_LOCAL", raising=False)
    feed = {"row": "a", "before": exit_with(before),
            "run": py("open(sys.argv[1] + '/x', 'w'); sys.exit(%d)" % run_, '"{share}"') + tail,
            "after": py("os.replace(sys.argv[1] + '/x', sys.argv[1] + '/y'); sys.exit(%d)" % after, '"{share}"'),
            "command": py("sys.exit(0 if os.path.exists(sys.argv[1] + '/y') and sys.argv[2] == '0' else 4)", '"{share}"', "{exit}")}
    rows = [dict(row("a", cmd=exit_with(5)), group="g", local=False), dict(row("b", cmd=exit_with(6)), group="g", feed=feed)]
    c, o = go(tmp_path, rows, args, ci_repo)
    o += capfd.readouterr().out  # a row's own words go to the process's stdout
    assert c == code and all(h in o for h in has) and ("feed" in o) == any("feed" in h for h in has), o


# expected from: the N1 card of 20261220-ci-groups-draft.md (T1, T3, T4, T5, T6, T7, T9; sections 3, 4, 8, I3, I8)
def test_ci_every_built_row_in_one_entry():
    rows = [dict(row("a"), group="g"), dict(row("b"), group="g"), row("c"), dict(row("nb", "not_built"), group="g"), dict(row("w"), runner="windows-latest")]
    ran = [i for e in ci.entries(rows) for i in ci.expand(rows, e["id"])[0]]
    assert sorted(ran) == sorted(r["id"] for r in rows if r["state"] == "built"), ran


FEED = {"row": "a", "before": "b", "run": "r", "after": "f", "command": "c"}
SRC = dict(row("a"), group="g")


def fed(i="b", group="g", **kw):
    return dict(row(i), group=group, feed=dict(FEED, **kw))


@pytest.mark.parametrize("rows, code, has", [
    ([dict(row("a"), group="b"), row("b")], 2, "row a"),
    ([dict(row("a"), group="nb"), row("nb", "not_built")], 2, "row a"),
    ([dict(row("a"), group="Quick A")], 2, "row a"),
    ([dict(row("a"), group="g"), dict(row("b"), group="g", runner="windows-latest")], 2, "row b"),
    *[([dict(row("a"), setup=v)], 2, "row a") for v in ("go", ["go", "go"], ["node"])],
    ([dict(row("a"), group="g"), dict(row("b"), group="g", runner="ubuntu-latest")], 0, ""),
    ([SRC, fed()], 0, ""),
    *[([SRC, dict(fed(), feed=v)], 2, "row b") for v in (None, dict(FEED, extra="x"), dict(FEED, after=" "), {k: v for k, v in FEED.items() if k != "after"})],
    *[([SRC, fed(row=v)], 2, "row b") for v in ("b", "zz")],
    ([fed(), SRC], 2, "row b"),
    ([SRC, fed(group="h")], 2, "row b"),
    ([dict(row("a", "not_built"), group="g"), fed()], 2, "row b"),
    ([SRC, fed(run="{module}")], 2, "row b"),
    ([SRC, fed(), fed("c")], 2, "row c"),
])
def test_ci_group_refused(tmp_path, ci_repo, rows, code, has):
    c, o = go(tmp_path, rows, ["matrix"], ci_repo)
    assert c == code and has in o and ("cannot judge" in o) == (code == 2), o


# the base rows of T4: on Actions a merge-base equal to the head gives the head's first parent
Z = "0" * 40


@pytest.mark.parametrize("actions, args, base", [
    (True, ["--base", Z, "--head", "@c3", "--base-fallback", "@c3"], "c2"),
    (True, ["--base", "", "--head", "@c2", "--base-fallback", "@c3"], "c1"),
    (True, ["--base", Z, "--head", "@c0", "--base-fallback", "@c3"], ""),
    (False, ["--base", Z, "--head", "@c3", "--base-fallback", "@c3"], ""),
    (True, ["--base", "@c1", "--head", "@c3", "--base-fallback", "@c3"], "c1"),
    (True, ["--base", Z, "--head", "@c3", "--base-fallback", "@c1"], "c1"),
])
def test_ci_matrix_first_parent(tmp_path, ci_repo, monkeypatch, actions, args, base):
    monkeypatch.setenv("GITHUB_ACTIONS", "true") if actions else monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    gh = os.path.join(str(tmp_path), "out.txt")
    assert go(tmp_path, OLD, ["matrix"] + args + ["--github-output", gh], ci_repo)[0] == 0
    assert "base=%s\n" % ci_repo.get(base, "") in open(gh, encoding="utf-8").read()


# expected from: dispatch t-11418ZSB item 1 and its edges; a state that cannot be told takes the wider scan
@pytest.mark.parametrize("actions, event, ref, before, whole", [
    ("true", "push", "refs/heads/main", Z, True), ("true", "push", None, Z, True), ("true", None, "refs/heads/main", Z, True),
    ("true", "push", "refs/tags/v1", Z, False), ("true", "push", "refs/heads/release", Z, False),
    ("true", "push", "refs/heads/main", "", True), ("true", "push", "refs/heads/main", "b" * 40, True), ("true", "push", "refs/tags/v1", "b" * 40, False),
    ("true", "workflow_dispatch", "refs/heads/main", "", False),
    ("true", "pull_request", "refs/pull/1/merge", "@c2", False),
    ("true", "push", "refs/heads/main", "@c2", False), (None, "push", "refs/heads/main", Z, False),
])
def test_ci_first_push(tmp_path, ci_repo, monkeypatch, actions, event, ref, before, whole):
    clone_at, gh, got = (str(tmp_path / n) for n in ("clone", "gh.txt", "got.txt"))
    subprocess.run(["git", "clone", "-q", ci_repo["root"], clone_at], check=True)
    subprocess.run(["git", "-C", clone_at, "update-ref", "refs/remotes/origin/main", ci_repo["c3"]], check=True)
    monkeypatch.setattr(ci, "ROOT", clone_at)
    for name, value in (("GITHUB_ACTIONS", actions), ("GITHUB_EVENT_NAME", event), ("GITHUB_REF", ref)):
        monkeypatch.delenv(name, raising=False) if value is None else monkeypatch.setenv(name, value)
    go(tmp_path, OLD, ["matrix", "--base", before, "--head", "@c3", "--base-fallback", "origin/main", "--github-output", gh], ci_repo)
    out = dict(line.split("=", 1) for line in open(gh, encoding="utf-8").read().splitlines())
    monkeypatch.setenv("FORGE_WHOLE_HISTORY", out.get("whole", ""))  # what the workflow hands the matrix job
    assert out["whole"] == ("1" if whole else "")
    job = [row("s", cmd=py("open(sys.argv[1], 'w').write(' '.join(sys.argv[2:]))", '"%s"' % got, "{range}", "{base}"))]
    go(tmp_path, job, ["--base", out["base"], "--head", "@c3"], ci_repo)
    base, head = ci_repo["c2"], ci_repo["c3"]
    assert not actions or open(got).read() == "%s %s" % (head if whole else base + ".." + head, base)  # off Actions: no base
    text = open(os.path.join(os.path.dirname(__file__), "..", "start", "ci.yml"), encoding="utf-8").read()
    assert "whole: ${{ steps.m.outputs.whole }}" in text and "FORGE_WHOLE_HISTORY: ${{ needs.list.outputs.whole }}" in text


# expected from: dispatch t-11418ZSB item 5 (the door names the kinds the key takes) and item 4 (a dead scanner stays refused)
@pytest.mark.parametrize("kinds, shown", [(("word",), "<W-n>"), (("word", "decision"), "<W-n | D-n>")])
def test_raise_door_kinds(repo, kinds, shown):
    said = []
    ratchets.judge_raises(repo["root"], repo["c1"], "f.json", {"k": ("k", kinds)}, said.append)
    ratchets.update(repo["root"], "f.json", {"rows": [{"id": "a"}]}, "rows", ratchets.ident, {"a"}, None, kinds, [], said.append)
    assert len(said) == 2 and all(shown in line for line in said), said
    with pytest.raises(ratchets.Refuse, match="read none"):
        ratchets.judge_list([], [{"id": "a"}], ratchets.ident, 0, 1, mended=True)


def test_ci_matrix_groups(tmp_path, ci_repo):
    rows = [dict(row("a"), group="g", setup=[]), dict(row("b"), group="g", setup=["pip"]), row("c"), dict(row("n", "not_built"), group="h")]
    assert json.loads(go(tmp_path, rows, ["matrix"], ci_repo)[1])["include"] == [{"id": "g", "go": False, "pip": True}, {"id": "c", "go": True, "pip": True}]


def test_ci_tree_change_noted(tmp_path, monkeypatch):
    subprocess.run(["git", "init", "-q", str(tmp_path)], check=True)
    monkeypatch.setattr(ci, "ROOT", str(tmp_path))
    monkeypatch.setenv("GITHUB_ACTIONS", "true")
    rows = [row("a", cmd='"%s" -c "open(\'x.txt\', \'w\')"' % sys.executable), row("b")]
    buf = io.StringIO()
    with contextlib.redirect_stdout(buf):
        code = ci.run_all(rows, None, None, "a,b")
    assert code == 0 and "tree changed after a: x.txt" in buf.getvalue() and "tree changed after b" not in buf.getvalue()


def test_ci_native_runner(tmp_path, ci_repo):
    rows = [dict(row("win"), runner="windows-latest")]
    code, report = go(tmp_path, rows, ["matrix"], ci_repo)
    assert code == 0 and json.loads(report)["include"] == [{"id": "win", "go": True, "pip": True, "runner": "windows-latest"}]
    assert go(tmp_path, bad(runner="self-hosted"), [], ci_repo)[0] == 2


@pytest.mark.parametrize("key,val", [("local", "false"), ("local", 0), ("local", None), ("in_dod", "true")])
def test_ci_local_not_boolean_refused(tmp_path, ci_repo, key, val):
    c, o = go(tmp_path, bad(**{key: val}), [], ci_repo)
    assert c == 2 and "cannot judge" in o and "row a" in o and key + " must be" in o, o


def bad(**kw):
    return [dict(row("a"), **kw)]


# expected from: part2:141 (ci-jobs.json absent or malformed -> exit 2 naming it); 'cannot judge' is the dispatch's word
@pytest.mark.parametrize("text", [
    (b"{not json"),
    (b""),
    (b"\xff\xfe"),
    (b'{"a": 1}'),
    (b"[1]"),
    (b'[[{"id": "a"}]]'),
    (json.dumps(bad(extra=1)).encode()),
    (json.dumps([{"id": "a", "card": "x", "state": "built"}]).encode()),
    (json.dumps(bad(id="")).encode()),
    (json.dumps(bad(id="a\nb")).encode()),
    (json.dumps(bad(id="A")).encode()),
    (json.dumps(bad() + bad()).encode()),
    (json.dumps(bad(state="done")).encode()),
    (json.dumps(bad(card=" ")).encode()),
    (json.dumps(bad(command=5)).encode()),
    (json.dumps(bad(command=" ")).encode()),
])
def test_ci_rows_refused(tmp_path, ci_repo, text):
    c, o = go(tmp_path, text, [], ci_repo)
    assert c == 2 and "cannot judge" in o and os.path.join(str(tmp_path), "jobs.json") in o, o


# expected from: t-1992 N15 (--update warns about uncommitted paths in scope) and L-50 (a new file under
# status.showUntrackedFiles=no is still uncommitted)
def test_update_warns_under_untracked_off(tmp_path):
    root, said = str(tmp_path), []
    for a in (["init", "-q"], ["config", "status.showUntrackedFiles", "no"]):
        subprocess.run(["git", "-C", root] + a, check=True)
    put(root, {"bakery/tools/new.py": "x = 1\n"})
    ratchets.update(root, "", {"allow": []}, "allow", str, set(), None, (), ["bakery/tools/**/*.py"], said.append)
    assert said == ["uncommitted changes in scope: 1 paths -- the list describes the committed tree"]


@pytest.mark.parametrize("doc, want", [
    ({"hooks": {"A": [{"hooks": [{"command": "x"}, {"type": "t"}]}], "B": [{"hooks": [{"command": "y"}]}]}},
     [("A", {"command": "x"}), ("A", {"type": "t"}), ("B", {"command": "y"})]),
    ({"hooks": {"A": [{}, {"hooks": None}]}}, []),
    ({}, []), ({"hooks": None}, []),
    ({"hooks": []}, TypeError), ({"hooks": {"A": ["s"]}}, TypeError), ({"hooks": {"A": [{"hooks": ["s"]}]}}, TypeError),
    ({"hooks": {"A": {"hooks": []}}}, TypeError), ({"hooks": {"A": [{"hooks": {"a": 1}}]}}, TypeError),
])
def test_hook_entries(doc, want):
    if want is TypeError:
        with pytest.raises(TypeError):
            ratchets.hook_entries(doc)
    else:
        assert ratchets.hook_entries(doc) == want


def at(shas, v):
    return shas[v[1:]] if v and v.startswith("@") else v


def note(sha, base=None):
    how = "origin/main as last fetched" if base in (None, sha) else "merge-base of the head and origin/main as last fetched, " + sha
    return "base: %s (%s; no --base given)" % (base or sha, how)

NONE_REF = "refs/remotes/none/main"
NONE_NOTE = "base: none -- %s does not resolve here (no such ref); pass --base <ref> or git fetch origin" % NONE_REF


# expected from: brief part C; rulings R1, R6, Q3; ci.default_base docstring
@pytest.mark.parametrize("act, env, arg, want, shown", [
    (None, None, None, "@c1", "n"), ("true", None, None, None, ""),
    (None, None, "0" * 40, "@c1", "n"), (None, "", None, "@c1", "n"),
    ("false", None, None, "@c1", "n"), ("True", None, None, "@c1", "n"),
])
def test_default_base(repo, monkeypatch, capsys, act, env, arg, want, shown):
    monkeypatch.setattr(ci, "DEFAULT_REF", repo["c1"])
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False) if act is None else monkeypatch.setenv("GITHUB_ACTIONS", act)
    monkeypatch.delenv("FORGE_BASE", raising=False) if env is None else monkeypatch.setenv("FORGE_BASE", at(repo, env))
    assert ratchets.base_of(repo["root"], at(repo, arg)) == at(repo, want)
    assert capsys.readouterr().out.strip() == (note(repo["c1"]) if shown else "")


def test_default_base_unresolved(repo, tmp_path, monkeypatch, capsys):
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    monkeypatch.setattr(ci, "DEFAULT_REF", NONE_REF)
    assert ratchets.base_of(repo["root"], None) is None and capsys.readouterr().out.strip() == NONE_NOTE
    monkeypatch.setattr(ci, "DEFAULT_REF", "refs/remotes/origin/main")  # expected from: ruling R1 (the real ref's text)
    assert ratchets.base_of(str(tmp_path), None) is None
    assert capsys.readouterr().out.startswith("base: none -- refs/remotes/origin/main does not resolve here (fatal: not a git repository")


def fb_job(tmp_path, got):
    put(str(tmp_path), {"job.py": "import os, sys\nopen(sys.argv[1], 'w').write(os.environ.get('FORGE_BASE', ''))\n"})
    return [row("fb", cmd='"%s" -B "%s" "%s"' % (sys.executable, os.path.join(str(tmp_path), "job.py"), got))]


# expected from: brief part C; rulings R1, R2, Q3
@pytest.mark.parametrize("args, act, ref, code, want, has, hasnt", [
    ([], None, "@c1", 0, "@c1", ["n"], []), ([], "true", "@c1", 0, "", [], ["base:"]),
    (["--base", "nope"], None, "@c1", 2, None, ["cannot judge: --base nope: not a commit here"], []),
    (["--base-fallback", NONE_REF], None, "@c1", 0, "@c1", ["n"], []),
    ([], None, NONE_REF, 0, "", [NONE_NOTE], []),
    ([], None, "@d", 0, "@c1", ["n"], []),  # expected from: L-654BVV spec T1, T2 (E3; E4, E9; E5)
    (["--head", "@c0"], None, "@d", 0, "@c0", ["n"], []),
    ([], None, "@lone", 0, "@lone", ["n"], []),
])
def test_ci_default_base(tmp_path, ci_repo, monkeypatch, args, act, ref, code, want, has, hasnt):
    monkeypatch.setattr(ci, "DEFAULT_REF", at(ci_repo, ref))
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False) if act is None else monkeypatch.setenv("GITHUB_ACTIONS", act)
    got = os.path.join(str(tmp_path), "got.txt")
    c, o = go(tmp_path, fb_job(tmp_path, got), args, ci_repo)
    has = [note(at(ci_repo, ref), at(ci_repo, want)) if h == "n" else h for h in has]
    assert c == code and all(h in o for h in has) and not any(h in o for h in hasnt), o
    assert (open(got).read() if os.path.exists(got) else None) == (at(ci_repo, want) if want is not None else None)
    assert o.count(NONE_NOTE) == (1 if NONE_NOTE in has else 0)


# expected from: rulings R2 (check takes the default; matrix keeps its rule)
def test_ci_check_and_matrix_default(tmp_path, ci_repo, monkeypatch):
    monkeypatch.setattr(ci, "DEFAULT_REF", ci_repo["c1"])
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    assert go(tmp_path, OLD, ["check"], ci_repo) == (0, note(ci_repo["c1"]) + "\nok   not_built did not grow and no built row is gone against " + ci_repo["c1"] + "\n")
    gh = os.path.join(str(tmp_path), "gh.txt")
    c, o = go(tmp_path, OLD, ["matrix", "--github-output", gh], ci_repo)
    assert c == 0 and "base:" not in o and "\nbase=\n" in open(gh).read()


# expected from: L-541LOQ (a child run below the root is measured) and C1-3 (coverage keys are root-relative)
def test_coverage_child_in_a_subfolder(tmp_path):
    pytest.importorskip("coverage")  # clean_env has dropped COVERAGE_*, so an outer crap run does not measure this one
    put(tmp_path, {**data_file(), "forge/tools/tool.py": "x = 1\n", "forge/board/b.py": "x = 1\n", "tmp/keep": "", "test_child.py":
        "import subprocess, sys\nfrom pathlib import Path\ndef test_child():\n    root = Path(__file__).parent\n"
        "    subprocess.run([sys.executable, root / 'forge/board/b.py'], cwd=root / 'forge', check=True)\n"})
    out = crap.run_coverage(str(tmp_path), "test_child.py -q -p no:cacheprovider", str(tmp_path / "tmp"))
    assert 1 in crap.read_cov(out, str(tmp_path))["forge/board/b.py"][0]


# expected from: dispatch t-11785THK edges and test line (a link back into a folder on its own path under `**` -> refused
# naming the link, never a hang; a link that closes no loop -> followed; only what the parts before `**` match is walked)
WALK = """import sys; sys.path.insert(0, sys.argv[1])
import product_docs, project, ratchets
reader, root, pattern = sys.argv[2:]
try:
    print(project._there(root, pattern) if reader == "project" else sys.modules[reader].files_of(root, [pattern]))
except (project.Loop, ratchets.Refuse) as exc:
    print(type(exc).__name__, exc)
"""
UP = {"s/sub/l1": "..", "s/sub/l2": ".."}
ASIDE = {"s/l1": "../u", "s/l2": "../u"}  # one folder reached twice is no loop
FAR = {"s/a/back/l1": "..", "s/a/back/l2": ".."}  # beside what `s/*/t/**` matches


@pytest.mark.parametrize("reader, links, pattern, said", [
    ("ratchets", UP, "s/**", "Refuse s/sub/l1: a link loop"),
    ("product_docs", UP, "s/**/*.md", "Refuse s/sub/l1: a link loop"),
    ("project", UP, "s/**/no.x", "Loop s/sub/l1: a link loop"),
    ("ratchets", {"s/a/x": "../b", "s/b/y": "../a"}, "s/**", "Refuse s/a/x/y: a link loop"),
    ("ratchets", ASIDE, "s/**/*.md", "['s/a/t/f.md', 's/l1/f.md', 's/l2/f.md']"),
    ("ratchets", FAR, "s/*/t/**/*.md", "['s/a/t/f.md']"),
    ("product_docs", FAR, "s/*/t/**/*.md", "['s/a/t/f.md']"),
    ("product_docs", UP, "s/su**/f.md", "[]"),  # `su**` is no `**` part
])
def test_a_link_loop_is_refused_not_walked_for_ever(tmp_path, reader, links, pattern, said):
    put(str(tmp_path), {"u/f.md": "", "s/a/t/f.md": ""} if links is not UP else {"s/sub/f.txt": ""})
    for rel, to in links.items():
        os.makedirs((tmp_path / rel).parent, exist_ok=True)
        symlink_to(tmp_path / rel, to, target_is_directory=True)
    got = subprocess.run([sys.executable, "-B", "-c", WALK, os.path.dirname(ratchets.__file__), reader, str(tmp_path), pattern],
                         capture_output=True, text=True, timeout=20)
    assert got.stdout.startswith(said), got.stdout + got.stderr
