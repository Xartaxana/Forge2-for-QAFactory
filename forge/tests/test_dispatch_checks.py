# card: L-518LOQ
"""Dispatch checks of L-518LOQ (forge/specs/20261219-dispatch-checks-spec.md items 1-4), through dispatch.main on a copy of one repo."""
import json
import os
import re
import shutil
import subprocess

import pytest

from test_token_tools import BASE, keyed, put, seeded
import dispatch  # on sys.path through test_token_tools

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CRAP = "python -B forge/tools/go_checks.py crap"
IDS = ("go-crap", "go-cognitive", "go-errcheck", "go-dead", "go-staticcheck", "go-clone")  # go-staticcheck: pull request 235, ST1005 red on CI after the accept
JOBS = [{"id": i, "command": "python -B forge/tools/go_checks.py " + i[3:], "card": "C1-9", "state": "built", "local": False} for i in IDS]
FILES = {"factory/own.go": "Alpha_Value here\n", "factory/a/x.go": "", "forge/tools/other.py": "alpha_value x.y\n", ".claude/agents/cy.md": "Значение и ЗНАЧЕНИЕ\n",
         ".github/w.yml": "xzy\n", "forge/archive/old.md": "alpha_value\n", "forge/specs/r.md": "alpha_value\n",
         "forge/ci-jobs.json": json.dumps(JOBS)}


@pytest.fixture(scope="module")
def tpl(tmp_path_factory):
    r = tmp_path_factory.mktemp("tpl")
    for k, v in FILES.items():
        put(r, k, v.encode())
    shutil.copy(os.path.join(FORGE, "batteries.json"), r / "forge" / "batteries.json")
    for c in (["init", "-q", "-b", "main"], ["add", "-A"], ["commit", "-qm", "x"]):
        subprocess.run(["git", "-C", str(r), "-c", "user.email=a@b", "-c", "user.name=n"] + c, check=True, capture_output=True)
    return r


def go(tpl, tmp_path, capsys, args, role="builder", owns=("factory/own.go",), drop=()):
    root = tmp_path / "r"
    shutil.copytree(tpl, root)
    seeded(root)
    [os.remove(root / d) for d in drop]
    base = BASE[3:]
    if "--dod" in args:  # a repeated single-value flag is refused
        del base[(i := base.index("--dod")):i + 2]
    argv = ["--root", str(root), "new", "--role", role] + base + args + ["--owns", *owns]
    code = dispatch.main(argv)
    return code, capsys.readouterr().out


ALPHA = "changes: ALPHA_value: %s"
DES = ("designer", ())
BAD = "battery: catalogue unreadable: k: rows not a list of texts"
KA, KB = ("battery: k: a", "battery: k: b")


def cat(rows, kind="k", code=0, frag=BAD, a=0):  # a hand-grown catalogue {"k": {"rows": rows}}, `--input kind`: (catalogue, args, exit, frags)
    return ({"k": {"rows": rows, "cases": "c"}}, ["--input", kind], code, [(frag, 1), (KA, a), (KB, 0)])


FACTS = [  # (role, owns, extra args, [(fragment, count)], expected from, catalogue or None, exit)
    *[("builder", ("factory/own.go",), x, f, "spec item 2 / F2: " + w, c, e) for (c, x, e, f), w in [
        (cat([], frag="battery: k: no rows"), "an empty rows list says no rows"),
        (cat(5), "rows an int is unreadable, no traceback"),
        (cat("abc"), "rows a string, no per-character lines"),
        (cat(None), "rows null"),
        (cat({"a": "b"}), "rows a dict"),
        (cat(["a", 1]), "a row not a text"),
        (cat(["a"], kind="nope", code=2, frag="known kinds: k"), "an unknown kind is refused naming the known ones")]],
    ("builder", ("factory/own.go",), ["--changes", "ALPHA_value"], [(ALPHA % "1 outside owns and given: forge/tools/other.py", 1)], "spec item 1: found only outside owns; archive and specs skipped", None, 0),
    ("builder", ("factory/own.go", "forge/tools/other.py"), ["--changes", "ALPHA_value"], [(ALPHA % "0 outside owns and given", 1)], "spec item 1 row: the same file inside owns counts 0", None, 0),
    ("builder", ("factory/own.go",), ["--changes", "ALPHA_value", "--given", "forge/tools/other.py"], [(ALPHA % "0 outside owns and given", 1)], "spec item 1 row: named in given counts 0", None, 0),
    ("builder", ("factory/own.go",), ["--changes", "x.y"], [("changes: x.y: 1 outside owns and given: forge/tools/other.py", 1)], "spec item 1 edge: regex specials literal (xzy in .github must not count)", None, 0),
    ("builder", ("factory/own.go",), ["--changes", "значение"], [("changes: значение: 1 outside owns and given: .claude/agents/cy.md", 1)], "spec item 1 edge: Cyrillic folds the casefold way", None, 0),
    ("builder", ("factory/own.go",), ["--changes", "  ", "ab", "ALPHA_value", "alpha_VALUE"], [("changes: empty text, skipped", 1), ("changes: ab: too short to search", 1), ("outside owns and given", 1)], "spec item 1 edges: empty, short, one search for a repeat", None, 0),
    ("builder", ("factory/own.go",), [], [("changes: none named -- name each changed value", 1)], "spec item 1: a factory builder with no --changes", None, 0),
    ("builder", ("forge/tools/other.py",), [], [("changes: none named -- name each changed value", 1)], "spec item 1 (F4c): forge/tools/ owns alone also want --changes", None, 0),
    ("builder", ("forge/specs/r.md",), [], [("changes: none named", 0)], "spec item 1: no line when owns are outside factory/ and forge/tools/", None, 0),
    *[(*DES, a, f, "spec item 3: " + w, None, 2 if ("measuring step", 0) in f else 0) for a, f, w in [  # a designer's --unknowns: refused, passed and printed, or passed with a line (S1)
        ([], [("missing: unknowns", 1), ("measuring step", 0)], "no --unknowns is refused"),
        (["--unknowns", "none"], [("needs a reason", 1), ("measuring step", 0)], "none without why is refused"),
        (["--unknowns", "none -- nothing measured"], [("unknowns: none -- nothing measured", 1), ("measuring step", 1), ("no `| ", 0)], "none -- why passes and prints"),
        (["--unknowns", "latency | time ten runs"], [("unknowns: latency | time ten runs", 1), ("measuring step", 1), ("no `| ", 0)], "a property line passes and prints"),
        (["--unknowns", "latency"], [("unknowns: latency: no `| <how to measure>`", 1), ("measuring step", 1)], "S1: an entry with no how passes and names itself")]],
]


FACTS += [pytest.param("builder", (own,), ["--dod", "`%s`" % dod], [("run the changed packages too", n)], "retro bd3b7f8f", None, 0, id="go_test-%d" % i)
          for i, (own, dod, n) in enumerate([("factory/tools/a.go (new)", "go -C factory test ./tools/x", 1), ("factory/tools/a.go (new)", "go test ./cmd/factory ./tools/x", 0),
                                             ("factory/tools/a.go (new)", "go test ./...", 0), ("factory/tools/a.go (new)", "go test -run 'A|B' './cmd/...'", 0), ("factory/tools/a_test.go (new)", "go test ./tools/x", 0), ("factory/own.go", "go test ./tools/x", 0)])]


@pytest.mark.parametrize("role,owns,extra,frags,source,catalogue,want", FACTS)
def test_fact_lines(tpl, tmp_path, capsys, role, owns, extra, frags, source, catalogue, want):
    if catalogue is not None:
        put(tpl, "forge/batteries.json", json.dumps(catalogue).encode())
    try:
        code, out = go(tpl, tmp_path, capsys, extra, role=role, owns=owns)
    finally:
        shutil.copy(os.path.join(FORGE, "batteries.json"), tpl / "forge" / "batteries.json")
    assert code == want and [out.count(f) for f, _ in frags] == [n for _, n in frags], out


def test_memory_line_is_for_a_designer(tpl, tmp_path, capsys):  # L-97 R8 (c): one fact line, no refusal; who runs it and what the draft carries
    for role, want in (("designer", 1), ("builder", 0)):
        code, out = go(tpl, tmp_path / role, capsys, ["--unknowns", "none -- x"], role=role)
        assert code == 0 and out.count("python -B forge/tools/memory.py find --ru") == want
        assert out.count("the LEAD runs") == out.count("`Память: <ru> / <en> -- <found | ничего>` in the brief's facts") == want


def test_changes_none_named_is_for_a_builder(tpl, tmp_path, capsys):  # spec item 1: absent for another role
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"], role="designer")
    assert code == 0 and "none named" not in out, out


KEPT = "kinds -> kept as written, shown as other"


@pytest.mark.parametrize("role,owns,cases,want", [  # W-779IMT, W-780IMT: who must say what happens in a case not named, and in what form
    ("designer", (), [], 1), ("builder", ("factory/own.go",), [], 1), ("builder", ("factory",), [], 1), ("builder", ("forge/tools/other.py", "factory/own.go"), [], 1),
    ("builder", ("forge/tools/other.py",), [], 0), ("critic", (), [], 0),
    ("designer", (), ["kinds of a finding"], 1), ("designer", (), [KEPT, "areas"], 1), ("designer", (), ["none"], 1), ("designer", (), ["kinds ->"], 1), ("designer", (), ["none -> none"], 1),
    ("designer", (), ["none -- a rename"], 0), ("designer", (), ["None of the outcomes -> kept"], 0), ("designer", (), [KEPT, "areas -> stored; named in the text"], 0), ("builder", ("factory/own.go",), [KEPT], 0),
    ("designer", (), ["a -> b\nc"], 2)])
def test_otherwise_line(tpl, tmp_path, capsys, monkeypatch, role, owns, cases, want):
    k = BASE.index("--otherwise")
    monkeypatch.setattr("test_dispatch_checks.BASE", BASE[:k] + BASE[k + 2:])
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"] + (["--otherwise", *cases] if cases else []), role=role, owns=owns)
    assert code == want and ("missing: otherwise" in out) == (want == 1) and ("--otherwise holds a newline" in out) == (want == 2), out


@pytest.mark.parametrize("role,owns,line,want", [  # the same judge on a header already written
    ("builder", "factory/own.go", "", True), ("builder", "`factory/a b.go` (new)", "", True),
    ("builder", "factory/own.go", "otherwise: %s\n" % KEPT, False), ("builder", "x/factory/own.go", "", False)])
def test_check_reads_the_otherwise_line(tmp_path, capsys, role, owns, line, want):
    keyed(tmp_path)
    dispatch.check("task: t-1\nrole: %s\ngiven:\nowns:\n%s\nnon-goals: n\n%s" % (role, owns, line), str(tmp_path), [])
    assert ("missing: otherwise" in capsys.readouterr().out) == want


CATALOGUE = json.loads(open(os.path.join(FORGE, "batteries.json"), encoding="utf-8").read())


def test_battery_prints_every_row_once(tpl, tmp_path, capsys):  # spec item 2: a known kind prints all its rows; a repeat once
    code, out = go(tpl, tmp_path, capsys, ["--input", "cli-args", "cli-args"], role="critic")
    assert code == 0 and [out.count("battery: cli-args: " + r) for r in CATALOGUE["cli-args"]["rows"]] == [1] * len(CATALOGUE["cli-args"]["rows"]) and out.count("battery: each row above") == 1


def test_battery_catalogue_unreadable_refuses_nothing(tpl, tmp_path, capsys):  # spec item 2 edge
    code, out = go(tpl, tmp_path, capsys, ["--input", "money"], drop=["forge/batteries.json"])
    assert code == 0 and "battery: catalogue unreadable:" in out, out


def test_catalogue_has_the_six_kinds_with_rows_and_cases():  # spec item 2: seeded with these kinds; a kind added later keeps it green
    assert {"generic", "os-error-text", "record-file", "transcript", "money", "cli-args"} <= set(CATALOGUE)
    assert all(isinstance(v["rows"], list) and v["rows"] and all(isinstance(r, str) for r in v["rows"]) and v["cases"] for v in CATALOGUE.values())


def test_check_names_unknowns_missing_for_a_designer_only(tmp_path, capsys):  # spec item 3: check on a header
    keyed(tmp_path)
    for role, want in (("designer", True), ("critic", False)):
        dispatch.check("task: t-1\nrole: %s\ngiven:\nowns:\nnon-goals: n\nhandoff: h\nedges: e\nDoD: `x`\nsiblings: s\n" % role, str(tmp_path), [])
        assert ("missing: unknowns" in capsys.readouterr().out) == want


GOCHECKS = " and ".join("`python -B forge/tools/go_checks.py %s`" % i[3:] for i in IDS[1:])
CIONLY = "ci-only: go-%s `python -B forge/tools/go_checks.py %s` runs on CI only (local false): name it in the DoD"


def test_ci_only_lines(tpl, tmp_path, capsys):  # spec item 4: one line per id the DoD lacks; crap4go does not name crap
    code, out = go(tpl, tmp_path, capsys, ["--dod", "`python -B forge/tools/go_checks.py crap4go`"])
    assert [CIONLY % (i[3:], i[3:]) in out for i in IDS] == [True] * len(IDS)  # item 4: errcheck and dead too
    code, out = go(tpl, tmp_path / "b", capsys, ["--dod", "`%s` and %s" % (CRAP, GOCHECKS)])
    assert "ci-only:" not in out
    code, out = go(tpl, tmp_path / "c", capsys, ["--dod", " and ".join("`python -B forge/tools/ci.py --only %s`" % i for i in IDS)])
    assert "ci-only:" not in out  # S2: a job named through ci.py --only is named, the reading ci_lines uses
    put(tpl, "forge/ci-jobs.json", json.dumps([dict(j, group="gog") for j in JOBS]).encode())
    try:
        code, out = go(tpl, tmp_path / "e", capsys, ["--dod", "`python -B forge/tools/ci.py --only gog`"])
        assert "ci-only:" not in out  # T1: a group names every row it holds
    finally:
        put(tpl, "forge/ci-jobs.json", json.dumps(JOBS).encode())
    code, out = go(tpl, tmp_path / "d", capsys, ["--dod", "`python -B forge/tools/ci.py --local --only go-crap` and %s" % GOCHECKS])
    assert CIONLY % ("crap", "crap") in out and "go-cognitive" not in out and "go-dead" not in out  # N2: ci.py skips a local-false job under --local, so it is not named


def test_ci_only_absent_id_and_owns_outside_factory(tpl, tmp_path, capsys):  # spec item 4 edges
    put(tpl, "forge/ci-jobs.json", json.dumps(JOBS[:1]).encode())
    try:
        code, out = go(tpl, tmp_path, capsys, [])
        assert "ci-only: go-cognitive absent from forge/ci-jobs.json" in out
        code, out = go(tpl, tmp_path / "b", capsys, [], owns=("forge/tools/other.py",))
        assert "ci-only:" not in out
    finally:
        put(tpl, "forge/ci-jobs.json", json.dumps(JOBS).encode())


def test_owns_missing_says_what_new_means(tmp_path, capsys):  # expected from: work-list record L-655BVV
    keyed(tmp_path)
    dispatch.check("task: t-1\nrole: critic\nowns:\nx.py\ny.py (new)\n", str(tmp_path), [])
    assert [x for x in capsys.readouterr().out.splitlines() if x.startswith("owns missing")] == ["owns missing: x.py (mark it (new)): the mark means absent under --root -- a new file, or one that lives only on another branch or worktree"]


# expected from: docs-line spec K2 and tests 1, 2, 4; edges E1, E2
MAP = {"code": {"roots": ["factory/"], "except": "_test\\.go$", "map": [{"paths": ["factory/a/"], "pages": ["P.md"]}, {"paths": ["factory/a/x.go"], "pages": ["Q.md", "P.md"]}]}}
OWED = ('docs line: not given -- forge/product-docs.json maps these owns to: P.md, Q.md; no page mapped for: factory/own.go; '
        'write --docs "<page> -- <what changes on it>" or "none -- <why>"')
TRIO = ("factory/a", "factory/a/x.go", "factory/own.go")


@pytest.mark.parametrize("data,role,owns,extra,want,line", [
    (MAP, "builder", TRIO, [], 0, OWED), (MAP, "builder", TRIO, ["--docs", " "], 0, OWED),
    *[(d, "builder", ("factory/own.go",), [], 0, "docs line: not judged by forge/product-docs.json: ") for d in (None, "{", {}, {"code": dict(MAP["code"], map=[{"paths": ["factory/own.go"], "pages": []}])})],  # L-702ZSW: the reader of `changes`, its refusals too
    ({"code": dict(MAP["code"], roots=["factory/a/"])}, "builder", ("factory",), [], 0, "maps these owns to: P.md, Q.md; write"),
    ({"code": dict(MAP["code"], roots=["forge/toolsmith/"])}, "builder", ("forge/tools", "forge/tools/other.py"), [], 0, ""), ({"code": dict(MAP["code"], roots=["factory/a/"], **{"except": "^factory/a/"})}, "builder", ("factory",), [], 0, ""), (MAP, "builder", ("factory/a_test.go (new)",), [], 0, ""), (MAP, "critic", TRIO, [], 0, ""),
    (MAP, "builder", TRIO, ["--docs", "a\nb"], 2, "")])
def test_docs_fact_line(tpl, tmp_path, capsys, data, role, owns, extra, want, line):
    if data is not None:
        put(tpl, "forge/product-docs.json", (data if isinstance(data, str) else json.dumps(data)).encode())
    try:
        code, out = go(tpl, tmp_path, capsys, extra, role=role, owns=owns)
    finally:
        (tpl / "forge" / "product-docs.json").unlink(missing_ok=True)
    assert code == want and out.count("docs line: ") == bool(line) and line in out and "\ndocs:" not in out, out


def test_docs_given_is_a_header_line(tpl, tmp_path, capsys):  # spec test 3: printed once, stored, no fact line
    code, out = go(tpl, tmp_path, capsys, ["--docs", " none -- tests only "])
    again = dispatch.main(["--root", str(tmp_path / "r"), "header", re.search(r"(?m)^task: (\S+)", out).group(1)])
    stored = capsys.readouterr().out
    assert (code, again) == (0, 0) and "docs line" not in out and [t.count("\ndocs: none -- tests only\nduties: ") for t in (out, stored)] == [1, 1], out + stored
