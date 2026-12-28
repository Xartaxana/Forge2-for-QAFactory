# card: L-705ZSB
"""Data-joint tests of C1-2 and C1-8: universality-names.json read by universality.py (in-process on temp trees). Git fixtures only
for raises: one module-scoped repository. `expected from:` names each source."""
import json
import os
import shutil
import subprocess
import sys

import pytest

import test_budgets
from test_budgets import REGF, put, run, world
import ratchets
import universality as uni

clean_env = test_budgets.clean_env


def names(allow=(), basis=None):
    return {"forge/universality-names.json": json.dumps(
        {"basis": basis or uni.basis(), "names": {"runner": ["pytest"], "tracker": ["jira"], "framework": ["playwright"]},
         "allow": list(allow)})}


FORMS = {"result_place": ["junit.xml", "TestResults"], "level": ["unit", "smoke", "e2e", "e2e_ui"], "doc_heading": ["left to you"]}


def forms(kinds=None):  # a list with form kinds beside a name; names() has none, so it also proves "no form kind, no form scan"
    doc = json.loads(names()["forge/universality-names.json"])
    return {"forge/universality-names.json": json.dumps(dict(doc, names=dict(doc["names"], **(kinds or FORMS))))}


def row(f, **kw):
    return dict({"file": "factory/tools/%s.py" % f, "token": "pytest", "reason": "r"}, **kw)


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
    doc = json.load(open(os.path.join(here, "forge/universality-names.json"), encoding="utf-8"))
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
    allow = lambda: json.load(open(tmp_path / "forge/universality-names.json", encoding="utf-8"))["allow"]
    assert run(uni, tmp_path, "--update", "--record", "W-1")[0] == 1 and allow() == [row("z")]
    put(tmp_path, {REGF: json.dumps({"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]})})
    run(uni, tmp_path, "--update", "--record", "W-1")
    assert allow() == []
    with pytest.raises(ratchets.Refuse, match="none of the 2"):
        ratchets.judge_list([(("f", "t"), "")], [], str, 0, 2)


# expected from: t-2137 F1 (a raw tuple key is encoded: two different allow rows give two raise keys, and a removed name is one token)
def test_raw_keys_stay_distinct():
    rows = lambda *fs: {"basis": 1, "allow": [{"file": f, "token": "x"} for f in fs]}
    assert len(ratchets.raised(rows(), rows("a b.md", "a%20b.md"), uni.SPEC)) == 2
    assert list(uni.names_removed({"names": {"k": ["test rail"]}}, {})) == ["test%20rail"]


def ask(cwd, args, stdin=b"", **env):  # the decode is strict ASCII: a non-ASCII byte in the output fails the test
    got = subprocess.run([sys.executable, "-B", uni.__file__, "text", *args], cwd=cwd, input=stdin, capture_output=True,
                         env=dict(os.environ, PYTHONIOENCODING="cp1252", **env))
    return got.returncode, (got.stdout + got.stderr).decode("ascii").replace("\r\n", "\n")


# expected from: text command spec (20261228) section 1 and section 4 rows 1, 3, 4; section 3 (an empty source never passes)
ZHE, NAME = "\u0436".encode("utf-8"), "\u0436 'q'.txt"
ACCENTS = "\ufeffcaf\u00e9 \u201cq\u201d \u2018r\u2019\n".encode("utf-8")


@pytest.mark.parametrize("args, stdin, code, has", [
    (["-"], b"ok\n" + ZHE + b"\n", 1, "stdin:2: U+0436\ntext: 2 lines read, 1 with Cyrillic\n"),
    (["-"], ZHE * 6, 1, "stdin:1:" + " U+0436" * 5 + "\n"),
    (["-"], ACCENTS, 0, "text: 1 lines read, 0 with"),
    (["-", NAME], b"a\n", 1, "\\u0436 'q'.txt:1: U+0436\ntext: 2 lines read, 1 with"),
    (["-"], b"", 2, "text: 0 lines read, 0 with Cyrillic\n"),
    (["-", NAME], b"", 2, "text: 1 lines read, 1 with"),  # the empty source first: a later one does not clear it
    (["-"], b"\xff", 2, "cannot judge: stdin: not UTF-8"),
    (["bad"], b"", 2, "cannot judge: bad: not UTF-8"),
    (["absent"], b"", 2, "cannot judge: "),
    ([""], b"", 2, "cannot judge: "),
    ([], b"", 2, "usage: universality.py text"),
    (["--no"], b"", 2, "usage: universality.py text"),
])
def test_text(tmp_path, args, stdin, code, has):
    put(tmp_path, {NAME: ZHE, "bad": b"\xff"})
    c, o = ask(tmp_path, args, stdin)
    assert c == code and has in o and "Traceback" not in o, o


@pytest.fixture(scope="module")
def messages(tmp_path_factory):  # the second commit holds Cyrillic in its body only
    return world(tmp_path_factory, [("one", None), ("two\n\nbody \u0436", None), ("three", None)])


# expected from: section 1 (subject and body, ten characters of the id, an empty range) and section 4 rows 2, 3
@pytest.mark.parametrize("spans, code, has", [
    (["{0}..{2}"], 1, "{id}:3: U+0436\ntext: "),
    (["{1}..{2}"], 0, "0 with Cyrillic"),
    (["{0}..{1}", "{1}..{2}"], 1, "{id}:3:"),  # a flag given twice: both are read
    (["{2}..{2}"], 2, "text: 0 lines read"),
    (["nope..{2}"], 2, "cannot judge: git log nope.."),
    ([""], 2, "cannot judge: "),
    (["{2}"], 2, ": not A..B"),
    (["--all"], 2, "cannot judge: git log --all"),  # a revision, never a git option
])
def test_text_range(messages, spans, code, has):
    root, shas, _ = messages
    c, o = ask(root, ["--root", root] + ["--range=" + s.format(*shas) for s in spans])
    assert c == code and has.format(id=shas[1][:10]) in o and "Traceback" not in o, o


def test_text_no_git(tmp_path):  # expected from: section 1, exit 2: git fails
    c, o = ask(tmp_path, ["--root", str(tmp_path), "--range", "a..b"], PATH=str(tmp_path))
    assert c == 2 and o.startswith("cannot judge: ") and "Traceback" not in o, o


# expected from: C1-2 (a tree with no list file is refused; split from test_budgets.py::test_files_absent)
def test_files_absent(tmp_path):
    assert run(uni, tmp_path)[0] == 2
