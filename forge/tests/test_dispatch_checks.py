# card: L-518LOQ
"""Dispatch checks of L-518LOQ (forge/specs/20261219-dispatch-checks-spec.md items 1-4), through dispatch.main on a copy of one repo."""
import json
import os
import re
import shutil
import subprocess

import pytest

from test_token_tools import BASE, NOCARD, keyed, put, seeded
import dispatch  # on sys.path through test_token_tools

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CRAP = "python -B forge/tools/oven.py crap"
IDS = ("oven-crap", "oven-cognitive", "oven-errs", "oven-dead", "oven-style", "oven-clone")  # the invented product's CI-only jobs
JOBS = [{"id": i, "command": "python -B forge/tools/oven.py " + i[5:], "card": "C1-9", "state": "built", "local": False, "in_dod": True} for i in IDS]
FILES = {"bakery/own.go": "Alpha_Value here\n", "bakery/a/x.go": "", "forge/tools/other.py": "alpha_value x.y\n", ".claude/agents/cy.md": "Значение и ЗНАЧЕНИЕ\n",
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


def go(tpl, tmp_path, capsys, args, role="builder", owns=("bakery/own.go",), drop=(), keys=None, memory=("--memory", "not searched: a test")):
    root = tmp_path / "r"
    shutil.copytree(tpl, root)
    seeded(root)
    keyed(root, **keys or {})
    [os.remove(root / d) for d in drop]
    base = BASE[3:]
    if "--dod" in args:  # a repeated single-value flag is refused
        del base[(i := base.index("--dod")):i + 2]
    argv = ["--root", str(root), "new", "--role", role] + base + args + [*memory * (role == "designer"), "--owns", *owns]
    code = dispatch.main(argv)
    return code, capsys.readouterr().out


ALPHA = "changes: ALPHA_value: %s"
DES = ("designer", ())
BAD = "battery: catalogue unreadable: k: rows not a list of texts"
KA, KB = ("battery: k: a", "battery: k: b")


def cat(rows, kind="k", code=0, frag=BAD, a=0):  # a hand-grown catalogue {"k": {"rows": rows}}, `--input kind`: (catalogue, args, exit, frags)
    return ({"k": {"rows": rows, "cases": "c"}}, ["--input", kind], code, [(frag, 1), (KA, a), (KB, 0)])


FACTS = [  # (role, owns, extra args, [(fragment, count)], expected from, catalogue or None, exit)
    *[("builder", ("bakery/own.go",), x, f, "spec item 2 / F2: " + w, c, e) for (c, x, e, f), w in [
        (cat([], frag="battery: k: no rows"), "an empty rows list says no rows"),
        (cat(5), "rows an int is unreadable, no traceback"),
        (cat("abc"), "rows a string, no per-character lines"),
        (cat(None), "rows null"),
        (cat({"a": "b"}), "rows a dict"),
        (cat(["a", 1]), "a row not a text"),
        (cat(["a"], kind="nope", code=2, frag="known kinds: k"), "an unknown kind is refused naming the known ones")]],
    ("builder", ("bakery/own.go",), ["--changes", "ALPHA_value"], [(ALPHA % "1 outside owns and given: forge/tools/other.py", 1)], "spec item 1: found only outside owns; archive and specs skipped", None, 0),
    ("builder", ("bakery/own.go", "forge/tools/other.py"), ["--changes", "ALPHA_value"], [(ALPHA % "0 outside owns and given", 1)], "spec item 1 row: the same file inside owns counts 0", None, 0),
    ("builder", ("bakery/own.go",), ["--changes", "ALPHA_value", "--given", "forge/tools/other.py"], [(ALPHA % "0 outside owns and given", 1)], "spec item 1 row: named in given counts 0", None, 0),
    ("builder", ("bakery/own.go",), ["--changes", "x.y"], [("changes: x.y: 1 outside owns and given: forge/tools/other.py", 1)], "spec item 1 edge: regex specials literal (xzy in .github must not count)", None, 0),
    ("builder", ("bakery/own.go",), ["--changes", "значение"], [("changes: значение: 1 outside owns and given: .claude/agents/cy.md", 1)], "spec item 1 edge: Cyrillic folds the casefold way", None, 0),
    ("builder", ("bakery/own.go",), ["--changes", "  ", "ab", "ALPHA_value", "alpha_VALUE"], [("changes: empty text, skipped", 1), ("changes: ab: too short to search", 1), ("outside owns and given", 1)], "spec item 1 edges: empty, short, one search for a repeat", None, 0),
    ("builder", ("bakery/own.go",), [], [("changes: none named -- name each changed value", 1)], "spec item 1: a builder of the product with no --changes", None, 0),
    ("builder", ("forge/tools/other.py",), [], [("changes: none named -- name each changed value", 1)], "spec item 1 (F4c): forge/tools/ owns alone also want --changes", None, 0),
    ("builder", ("forge/specs/r.md",), [], [("changes: none named", 0)], "spec item 1: no line when owns are outside the product and forge/tools/", None, 0),
    *[(*DES, a, f, "spec item 3: " + w, None, 2 if ("measuring step", 0) in f else 0) for a, f, w in [  # a designer's --unknowns: refused, passed and printed, or passed with a line (S1)
        ([], [("missing: unknowns", 1), ("measuring step", 0)], "no --unknowns is refused"),
        (["--unknowns", "none"], [("needs a reason", 1), ("measuring step", 0)], "none without why is refused"),
        (["--unknowns", "none -- nothing measured"], [("unknowns: none -- nothing measured", 1), ("measuring step", 1), ("no `| ", 0)], "none -- why passes and prints"),
        (["--unknowns", "latency | time ten runs"], [("unknowns: latency | time ten runs", 1), ("measuring step", 1), ("no `| ", 0)], "a property line passes and prints"),
        (["--unknowns", "latency"], [("unknowns: latency: no `| <how to measure>`", 1), ("measuring step", 1)], "S1: an entry with no how passes and names itself")]],
]


@pytest.mark.parametrize("role,owns,extra,frags,source,catalogue,want", FACTS)
def test_fact_lines(tpl, tmp_path, capsys, role, owns, extra, frags, source, catalogue, want):
    if catalogue is not None:
        put(tpl, "forge/batteries.json", json.dumps(catalogue).encode())
    try:
        code, out = go(tpl, tmp_path, capsys, extra, role=role, owns=owns)
    finally:
        shutil.copy(os.path.join(FORGE, "batteries.json"), tpl / "forge" / "batteries.json")
    assert code == want and [out.count(f) for f, _ in frags] == [n for _, n in frags], out


def test_memory_line_is_for_a_designer(tpl, tmp_path, capsys):  # expected from: spec 2.3, 2.4: after a sound header, P2 and the minimum
    for role, want in (("designer", 1), ("builder", 0)):
        code, out = go(tpl, tmp_path / role, capsys, ["--unknowns", "none -- x"], role=role)
        assert code == 0 and [out.count(x + "\n") for x in ("journal.py looks for `Память:` there at the return)", *dispatch.BRIEF_MINIMUM)] == [want] * 10, out


P = "Память:"
ABSENT, UNSOUND = "missing: memory -- ", "--memory is neither of its two forms -- "


@pytest.mark.parametrize("role,value,want,said", [  # expected from: spec 2.6; said: how the refusal opens, or the row printed
    ("designer", None, 2, ABSENT), ("designer", "", 2, ABSENT),
    *[("designer", v, 2, UNSOUND) for v in (P, "not searched", "not searched:", P + " not searched:", P.lower() + " a / b -- c", "a / b -- c")],
    ("designer", P + " a\nb", 2, "--memory holds a newline"),
    *[("designer", v, 0, "memory line: " + w) for v, w in ((P + " a / b -- c",) * 2, ("not searched: cloud host", P + " not searched: cloud host"), (P + " not searched: x",) * 2)],
    ("builder", "anything", 0, "memory line: anything"), ("builder", None, 0, None),
    ("builder", "a\nb", 2, "--memory holds a newline")])
def test_memory_flag(tpl, tmp_path, capsys, role, value, want, said):
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"] + ([] if value is None else ["--memory", value]), role=role, memory=())
    assert code == want and (said in out if said else "memory line:" not in out), out
    assert (tmp_path / "r" / "logs" / "journal" / "s1.jsonl").exists() == (want == 0)
    if want:
        assert out.count("the LEAD runs") == (said in (ABSENT, UNSOUND)) and {x in out for x in dispatch.BRIEF_MINIMUM} == {role == "designer"}, out


def test_a_designer_hears_everything_at_once(tpl, tmp_path, capsys, monkeypatch):  # expected from: the brief, Edges
    k, e = BASE.index("--otherwise"), BASE.index("--edges")
    monkeypatch.setattr("test_dispatch_checks.BASE", [x for i, x in enumerate(BASE) if i not in (k, k + 1, e, e + 1)])
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x", "--edges", ""], role="designer", memory=())
    assert code == 2 and all("missing: " + n in out for n in ("memory", "otherwise", "edges")) and "missing: DoD" not in out, out


@pytest.mark.parametrize("role,edges,want", [  # expected from: F28 (c), spec 2.3: whole words, in any case
    ("builder", [], 1), ("builder", ["two at once"], 0), ("builder", ["BEFORE the lock"], 0), ("builder", ["reorder"], 1), ("critic", [], 0)])
def test_order_of_events_line(tpl, tmp_path, capsys, role, edges, want):
    out = go(tpl, tmp_path, capsys, ["--edges", *edges] if edges else [], role=role)[1]
    assert out.count("order of events: the edges hold none of the words first, before, after, while, until, then, order, twice, at once, never comes -- "
                     "do they say what comes first, what if two come at once, what if one never comes? (a fact, nothing is refused)\n") == want, out


def test_changes_none_named_is_for_a_builder(tpl, tmp_path, capsys):  # spec item 1: absent for another role
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"], role="designer")
    assert code == 0 and "none named" not in out, out


KEPT = "kinds -> kept as written, shown as other"


@pytest.mark.parametrize("role,owns,cases,want", [  # who must say what happens in a case not named, and in what form
    ("designer", (), [], 1), ("builder", ("bakery/own.go",), [], 1), ("builder", ("bakery",), [], 1), ("builder", ("forge/tools/other.py", "bakery/own.go"), [], 1),
    ("builder", ("forge/tools/other.py",), [], 0), ("critic", (), [], 0),
    ("designer", (), ["kinds of a finding"], 1), ("designer", (), [KEPT, "areas"], 1), ("designer", (), ["none"], 1), ("designer", (), ["kinds ->"], 1), ("designer", (), ["none -> none"], 1),
    ("designer", (), ["none -- a rename"], 0), ("designer", (), ["None of the outcomes -> kept"], 0), ("designer", (), [KEPT, "areas -> stored; named in the text"], 0), ("builder", ("bakery/own.go",), [KEPT], 0),
    ("designer", (), ["a -> b\nc"], 2)])
def test_otherwise_line(tpl, tmp_path, capsys, monkeypatch, role, owns, cases, want):
    k = BASE.index("--otherwise")
    monkeypatch.setattr("test_dispatch_checks.BASE", BASE[:k] + BASE[k + 2:])
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"] + (["--otherwise", *cases] if cases else []), role=role, owns=owns)
    assert code == want and ("missing: otherwise" in out) == (want == 1) and ("--otherwise holds a newline" in out) == (want == 2), out


@pytest.mark.parametrize("role,owns,line,want", [  # the same judge on a header already written
    ("builder", "bakery/own.go", "", True), ("builder", "`bakery/a b.go` (new)", "", True),
    ("builder", "bakery/own.go", "otherwise: %s\n" % KEPT, False), ("builder", "x/bakery/own.go", "", False)])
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
        assert ("missing: unknowns" in (out := capsys.readouterr().out)) == want and "memory" not in out


GOCHECKS = " and ".join("`python -B forge/tools/oven.py %s`" % i[5:] for i in IDS[1:])
CIONLY = "ci-only: oven-%s `python -B forge/tools/oven.py %s` runs on CI only (local false): name it in the DoD"


def test_ci_only_lines(tpl, tmp_path, capsys):  # spec item 4: one line per id the DoD lacks; crap2 does not name crap
    code, out = go(tpl, tmp_path, capsys, ["--dod", "`python -B forge/tools/oven.py crap2`"])
    assert [CIONLY % (i[5:], i[5:]) in out for i in IDS] == [True] * len(IDS)  # item 4: every marked row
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
    code, out = go(tpl, tmp_path / "d", capsys, ["--dod", "`python -B forge/tools/ci.py --local --only oven-crap` and %s" % GOCHECKS])
    assert CIONLY % ("crap", "crap") in out and "oven-cognitive" not in out and "oven-dead" not in out  # N2: ci.py skips a local-false job under --local, so it is not named


def test_ci_only_owns_outside_the_product(tpl, tmp_path, capsys):  # spec item 4 edges
    code, out = go(tpl, tmp_path, capsys, [], owns=("forge/tools/other.py",))
    assert "ci-only:" not in out
    put(tpl, "forge/ci-jobs.json", json.dumps([dict(JOBS[0], in_dod=False), JOBS[1], dict(JOBS[2], local=True)]).encode())
    try:
        out = go(tpl, tmp_path / "b", capsys, [])[1]
        assert out.count("ci-only: ") == 1 and "ci-only: oven-cognitive" in out  # only a marked row that no local run takes
    finally:
        put(tpl, "forge/ci-jobs.json", json.dumps(JOBS).encode())


def test_owns_missing_says_what_new_means(tmp_path, capsys):  # expected from: work-list record L-655BVV
    keyed(tmp_path)
    dispatch.check("task: t-1\nrole: critic\nowns:\nx.py\ny.py (new)\n", str(tmp_path), [])
    assert [x for x in capsys.readouterr().out.splitlines() if x.startswith("owns missing")] == ["owns missing: x.py (mark it (new)): the mark means absent under --root -- a new file, or one that lives only on another branch or worktree"]


# expected from: docs-line spec K2 and tests 1, 2, 4; edges E1, E2
MAP = {"code": {"roots": ["bakery/"], "except": "_test\\.go$", "map": [{"paths": ["bakery/a/"], "pages": ["P.md"]}, {"paths": ["bakery/a/x.go"], "pages": ["Q.md", "P.md"]}]}}
OWED = ('docs line: not given -- bakery/docs.json maps these owns to: P.md, Q.md; no page mapped for: bakery/own.go; '
        'write --docs "<page> -- <what changes on it>" or "none -- <why>"')
TRIO = ("bakery/a", "bakery/a/x.go", "bakery/own.go")


@pytest.mark.parametrize("data,role,owns,extra,want,line", [
    (MAP, "builder", TRIO, [], 0, OWED), (MAP, "builder", TRIO, ["--docs", " "], 0, OWED),
    *[(d, "builder", ("bakery/own.go",), [], 0, "docs line: not judged by bakery/docs.json: ") for d in (None, "{", {}, {"code": dict(MAP["code"], map=[{"paths": ["bakery/own.go"], "pages": []}])})],  # L-702ZSW: the reader of `changes`, its refusals too
    ({"code": dict(MAP["code"], roots=["bakery/a/"])}, "builder", ("bakery",), [], 0, "maps these owns to: P.md, Q.md; write"),
    ({"code": dict(MAP["code"], roots=["forge/toolsmith/"])}, "builder", ("forge/tools", "forge/tools/other.py"), [], 0, ""), ({"code": dict(MAP["code"], roots=["bakery/a/"], **{"except": "^bakery/a/"})}, "builder", ("bakery",), [], 0, ""), (MAP, "builder", ("bakery/a_test.go (new)",), [], 0, ""), (MAP, "critic", TRIO, [], 0, ""),
    (MAP, "builder", TRIO, ["--docs", "a\nb"], 2, "")])
def test_docs_fact_line(tpl, tmp_path, capsys, data, role, owns, extra, want, line):
    if data is not None:
        put(tpl, "bakery/docs.json", (data if isinstance(data, str) else json.dumps(data)).encode())
    try:
        code, out = go(tpl, tmp_path, capsys, extra, role=role, owns=owns)
    finally:
        (tpl / "bakery" / "docs.json").unlink(missing_ok=True)
    assert code == want and out.count("docs line: ") == bool(line) and line in out and "\ndocs:" not in out, out


def test_docs_given_is_a_header_line(tpl, tmp_path, capsys):  # spec test 3: printed once, stored, no fact line
    code, out = go(tpl, tmp_path, capsys, ["--docs", " none -- tests only "])
    again = dispatch.main(["--root", str(tmp_path / "r"), "header", re.search(r"(?m)^task: (\S+)", out).group(1)])
    stored = capsys.readouterr().out
    assert (code, again) == (0, 0) and "docs line" not in out and [t.count("\ndocs: none -- tests only\nduties: ") for t in (out, stored)] == [1, 1], out + stored


def said(root, capsys, args):
    return dispatch.main(["--root", str(root), *args]), capsys.readouterr().out


def damaged(root, how):
    path = root / "forge" / "project" / "project.json"
    data = json.loads(path.read_text(encoding="utf-8"))
    how(data)
    path.write_text(json.dumps(data), encoding="utf-8")


# expected from: the node draft of N5, sections 3.1 and 8.2 (T1-T6, T8) and its frame, 3.1: a missing key is never read as null
@pytest.mark.parametrize("how,code,word", [
    *[(lambda d, k=k: d.pop(k), 2, "key %s: missing" % k) for k in dispatch.KEYS_OF["new"]], (None, 2, "project.json: absent"),
    (lambda d: d.update(code=None), 2, "key code: null is not legal"), (lambda d: d.update(product_root=5), 2, "key product_root: "),
    (lambda d: d.update(oven=1), 0, "key oven: unknown")])
def test_new_stops_on_a_fault_of_its_key(tmp_path, capsys, how, code, word):
    seeded(tmp_path)
    damaged(tmp_path, how) if how else os.remove(tmp_path / "forge" / "project" / "project.json")
    got, out = said(tmp_path, capsys, ["new", "--role", "nobody" if code else "critic", *BASE[3:], "--owns", "x (new)"])
    assert got == code and word in out and ("unknown role" in out and "task:" not in out) == bool(code), out
    assert sorted(p.name for p in (tmp_path / "logs" / "journal").glob("*.jsonl")) == (["seed.jsonl"] if code else ["s1.jsonl", "seed.jsonl"])


def test_check_and_context_stop_on_their_key_and_the_rest_read_none(tmp_path, capsys):
    seeded(tmp_path)
    put(tmp_path, "logs/journal/headers/t-9.txt", b"task: t-9\n")

    def keyless():
        with pytest.raises(SystemExit):
            dispatch.main(["new", "--help"])
        return capsys.readouterr().out, said(tmp_path, capsys, ["form"]), said(tmp_path, capsys, ["header", "t-9"])

    sound = keyless()
    damaged(tmp_path, lambda d: d.pop("product_root"))
    for args in (["check", str(tmp_path / "logs/journal/headers/t-9.txt")], ["context", "--owns", "x"]):
        got, out = said(tmp_path, capsys, args)
        assert got == 2 and out.count("\n") == 1 and "key product_root: missing" in out, out
    assert said(tmp_path, capsys, ["context"]) == (2, "context: no --owns\n")
    put(tmp_path, "forge/project/project.json", b"{")
    assert keyless() == sound and sound[2] == (0, "task: t-9\n")


@pytest.mark.parametrize("product,rules,owns,want", [  # want: otherwise asked, ci-only lines, `changes: none named`
    ("bakery", "bakery/RULES.md", "bakery/x.go (new)", (1, 1, 1)), ("bakery", None, "bakery", (1, 0, 0)), ("bakery", None, "bakery2/x.go (new)", (0, 0, 0)),
    ("bakery", None, "forge/tools/other.py", (0, 0, 1)), (None, None, "bakery/own.go", (0, 0, 0)), (None, None, "forge/tools/other.py", (0, 0, 1)),
    ("\u043f\u0435\u043a\u0430\u0440\u043d\u044f a", None, "\u043f\u0435\u043a\u0430\u0440\u043d\u044f a/x.go (new)", (1, 1, 1))])
def test_checks_of_the_product(tpl, tmp_path, capsys, monkeypatch, product, rules, owns, want):
    k = BASE.index("--otherwise")
    monkeypatch.setattr("test_dispatch_checks.BASE", BASE[:k] + BASE[k + 2:])
    code, out = go(tpl, tmp_path, capsys, [], owns=(owns,), keys={"product_root": product, "product_rules": rules})
    assert (code, "ci-only: " in out, "changes: none named" in out) == want and ("missing: otherwise" in out) == want[0], out
    pointer = "carried on (%s, Every choice has an otherwise); or " % rules if rules else "carried on; or "
    assert (pointer in out) == bool(want[0]), out


PAGE, OPEN = 'role rules: forge/project/ROLES.md, "## %s" -- the project\'s own rules for this role, a part of the launch text', \
    '  (a code block stands open here: read "## builder" in forge/project/ROLES.md)'
TWO = "\u044f" * 2996  # 5992 bytes: with `a` above it the printed section is 6000 bytes at one `x`, 6001 at two


@pytest.mark.parametrize("role,data,want", [
    ("builder", None, []), ("builder", "## critic\nx\n", []), ("builder", "## builder\n\n## critic\nx\n", []),
    *[(r, "## %s\none\n\ntwo\n## owner\nno\n" % r, [PAGE % r, "  one", "  two"]) for r in dispatch.ROLES],
    ("builder", "## builder\n```\n## in a block\n", [PAGE % "builder", "  ```", OPEN]),
    ("builder", "## builder\na\n%sx\n" % TWO, [PAGE % "builder", "  a", "  %sx" % TWO]),
    ("builder", "## builder\na\n%sxx\n" % TWO, [PAGE % "builder", "  a", '  [cut: 1 more lines, read "## builder" in forge/project/ROLES.md]']),
    ("builder", "```\n## Builder\n```\n", []),
    ("builder", "~~~\n```\n~~~\n## Builder\nx\n", ['role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
    ("builder", "## Builder\nx\n", ['role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
    ("builder", "## builder\na\n## Builder\nx\n", [PAGE % "builder", "  a", 'role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
    ("builder", b"\xff", ["role rules: not printed: forge/project/ROLES.md not text, not read"])])
def test_role_section_follows_the_header(tpl, tmp_path, capsys, role, data, want):
    root = tmp_path / "page"
    shutil.copytree(tpl, root)
    seeded(root)
    data is None or put(root, "forge/project/ROLES.md", data if isinstance(data, bytes) else data.encode())
    out = said(root, capsys, ["new", "--role", role, *BASE[3:], "--unknowns", "none -- x", "--memory", "not searched: x", "--owns", "bakery/own.go"])[1]
    assert out.split("\nduties: ")[1].split("\n", 1)[1].split("context: facts")[0] == "".join(x + "\n" for x in want), out
    task = re.search(r"(?m)^task: (\S+)", out).group(1)
    assert "role rules" not in said(root, capsys, ["header", task])[1]


@pytest.mark.parametrize("runs,want", [("runs", ("tests", "tools")), (None, ("tests", "tools", "x"))])
def test_reader_roots_come_from_the_keys(tpl, tmp_path, capsys, runs, want):
    root = tmp_path / "r"
    shutil.copytree(tpl, root)
    for rel in ("runs/tests/n.md", "runs/tools/n.md", "runs/x/n.md", "bakery2/n.md", "forge/forge-words.yaml"):
        put(root, rel, b"zed.go")
    for args in (["add", "-A"], ["commit", "-qm", "y"]):
        subprocess.run(["git", "-C", str(root), "-c", "user.email=a@b", "-c", "user.name=n", *args], check=True, capture_output=True)
    keyed(root, measure_root=runs)
    out = said(root, capsys, ["context", "--owns", "bakery/zed.go (new)"])[1]
    names = ", ".join("runs/%s/n.md" % w for w in want)
    assert "\nreaders: bakery/zed.go: %d outside owns: %s\n" % (len(want), names) in out, out


def test_mechanism_paths_for_a_caller_with_no_keys(tmp_path):  # journal.py and calibration.py give two arguments
    paths = ["bakery/RULES.md", "forge/project/P.md", "forge/forge-words.yaml"]
    keyed(tmp_path)
    assert dispatch.mechanism_paths(paths, str(tmp_path)) == "bakery/RULES.md (MECHANISM), forge/project/P.md (MECHANISM)"
    keyed(tmp_path, product_rules=None)
    assert dispatch.mechanism_paths(paths, str(tmp_path)) == "forge/project/P.md (MECHANISM)"
    os.remove(tmp_path / "forge" / "project" / "project.json")
    assert dispatch.mechanism_paths(paths, str(tmp_path)) == "forge/project/P.md (MECHANISM) (project keys not read)"


def test_no_documentation_map_no_docs_line(tpl, tmp_path, capsys):
    code, out = go(tpl, tmp_path, capsys, [], keys={"docs_data": None})
    assert code == 0 and "docs line" not in out, out


LEAD = "missing: memory -- before the draft the LEAD runs `python -B forge/tools/memory.py find "
BOTH = '--ru "<term>; <term>" --en "<term>; <term>"`'
TAIL = ', or --memory "Память: not searched: <why>"; the same line stands in the brief\'s facts'


@pytest.mark.parametrize("lang,command,label", [
    ("ru", BOTH, "<ru> / <en> -- <found | \u043d\u0438\u0447\u0435\u0433\u043e>"),
    ("en", '--ru none --en "<term>; <term>"`', "none / <en> -- <found | nothing>"),
    ("de", BOTH + " (--ru takes the terms in the chat language, de)", "<de> / <en> -- <found | nothing>")])
def test_memory_line_in_the_chat_language(tpl, tmp_path, capsys, lang, command, label):
    out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"], role="designer", keys={"chat_language": lang}, memory=())[1]
    assert LEAD + command + ' and gives what it found as --memory "Память: ' + label + '"' + TAIL in out.splitlines(), out


@pytest.mark.parametrize("args,line", [
    ([], "carry: skipped -- this project keeps no carry ledgers"), (["--card", "A1"], "carry: A1 -- skipped: this project keeps no carry ledgers"),
    (["--carry-skip", "why"], "carry: skipped -- why")])
def test_no_carry_ledgers(tpl, tmp_path, capsys, monkeypatch, args, line):
    monkeypatch.setattr("test_dispatch_checks.BASE", NOCARD + ["--otherwise", "none -- a test"])
    code, out = go(tpl, tmp_path, capsys, args, keys={"carry_ledgers": None})
    assert code == 0 and "\n%s\n" % line in out, out
    dispatch.check("role: builder\ncarry: A1 -- XX-9\n", str(tmp_path / "r"), [])
    assert "carry:" not in capsys.readouterr().out  # no ledger to look the id up in, and the form is sound


def module(duty='return "; OVEN"', facts='return ["oven: a fact"]'):  # an invented module of the key dispatch_module
    return "def duty(*a):\n    %s\ndef facts(*a):\n    %s\n" % (duty, facts)


@pytest.mark.parametrize("text,fault", [  # expected from: the node's brief: any fault of the module is one line and `new` goes on as with null
    (None, "FileNotFoundError"), ("def duty(:\n", "SyntaxError"), ("import sys\nsys.exit(3)\n", "SystemExit(3)"), ("def facts(*a):\n    return []\n", "AttributeError"),
    ("def duty(*a):\n    return ''\n", "AttributeError"), (module(duty="raise ValueError()"), "ValueError"), (module(facts="raise KeyError()"), "KeyError"),
    (module(duty="return None"), "TypeError"), (module(duty="return '; OVEN\\nrole: critic'"), "ValueError"), (module(facts="return 'oven'"), "TypeError"),
    (module('print("role: critic"); a[2].append("x"); return ""', "return []"), ""),
    (module("import journal; journal.release_lock(journal.take_lock(journal.jdir(a[1]) + '/.lock', 0)); return ''", "return []"), ""),  # a fault when the module runs under the journal lock
    (module('return ""', "return []"), ""), (module(), "")])
def test_the_projects_module(tpl, tmp_path, capsys, text, fault):
    def run(sub, key):
        if key and text is not None:
            put(tpl, "oven.py", text.encode())
        code, out = go(tpl, tmp_path / sub, capsys, [], keys={"dispatch_module": key})
        (tpl / "oven.py").unlink(missing_ok=True)
        return code, [x for x in out.replace(str(tmp_path / sub), "").splitlines() if not x.startswith('{"ts": ')]  # that line holds the time
    (code, got), (base, null) = run("a", "oven.py"), run("b", None)
    said = [x for x in got if x.startswith("dispatch module not used: oven.py: ")]
    assert (code, base, len(said)) == (0, 0, bool(fault)) and all(fault in x for x in said), got
    assert [x for x in got if x not in said and x != "oven: a fact"] == [x.replace("; sign a", "; OVEN; sign a") if text == module() else x for x in null]
    assert got.count("oven: a fact") == (text == module())


# expected from: forge-standalone phase 4 spec, sections 3, 4 and 6 (test 1); the skill page is an invented one
TEXTS = [{"kind": "a page of notes", "path": "notes", "page": "notes/RULES.md"}, {"kind": "an answer", "path": "my answers", "page": "A.md"}]
SKILL = ".claude/skills/text-result/SKILL.md"
NOTE, ANSWER = "text result: a page of notes (notes) is judged by notes/RULES.md", "text result: an answer (my answers) is judged by A.md"
SAY = NOTE + " -- %s: go by `edges:` and say so"


@pytest.mark.parametrize("role,paths,page,want", [
    ("builder", ["notes/rye.md (new)"], b"r", [NOTE, "  b-rule"]),
    ("critic", ["{r}/notes/\u00e9.md"], b"r", [NOTE, "  c-rule"]),
    ("critic", ["`my answers/q.md`", "notes/\u00e9.md -- the draft"], b"r", [NOTE, ANSWER, "  c-rule"]),
    ("builder", ["notes"], "gone", [SAY % "absent, not read", "  b-rule"]),
    ("builder", ["notes"], b"", [SAY % "empty", "  b-rule"]),
    ("builder", ["notes"], "no skill", [NOTE, "  rule not printed: %s absent, not read" % SKILL]),
    ("builder", ["notes2/x.md (new)", "notes/RULES.md"], b"r", []),
    ("scout", ["notes/\u00e9.md"], b"r", [])])
def test_a_text_gets_its_page_and_rules(tpl, tmp_path, capsys, role, paths, page, want):
    root = tmp_path / "r"
    shutil.copytree(tpl, root)
    seeded(root)
    keyed(root, results=TEXTS)
    for rel in ("notes/\u00e9.md", "my answers/q.md"):
        put(root, rel, b"t")
    put(root, "A.md", b"r")
    if page != "gone":
        put(root, "notes/RULES.md", b"r" if page == "no skill" else page)
    if page != "no skill":
        put(root, SKILL, b"## builder\nb-rule\n## critic\nc-rule\n## acceptance\na-rule\n")
    flag = "--owns" if role == "builder" else "--given"
    code, out = said(root, capsys, ["new", "--role", role, *BASE[3:], flag, *[p.format(r=root.as_posix()) for p in paths]])
    got = [x for x in out.splitlines() if x.startswith("text result:") or x.endswith("-rule") or "rule not printed" in x]
    assert (code, got) == (0, want), out


def listed(tpl, root, records=None):
    """A copy of the repo at root with a work list: L-1 open, L-2 held on a recorded word, L-3 done, L-4 held by a session, L-5 held on the owner's word."""
    shutil.copytree(tpl, root)
    seeded(root)
    cards = [("L-1", "open", ""), ("L-2", "held", "held on W-5"), ("L-3", "done", ""), ("L-4", "held", "waits for the oven"),
             ("L-5", "held", "held on the owner's word")]
    records = records or [{"id": i, "kind": "task", "topic": "t", "text": "x", "title_ru": "title of " + i, "source": "s", "created": "2026-11-01", "state": s,
                           "history": [{"date": "2026-11-02T00:00:00Z", "from": "open", "to": s, "note": n}]} for i, s, n in cards]
    put(root, "forge/worklist.yaml", json.dumps({"schema": "worklist/1", "records": records}).encode())
    put(root, "forge/worklist-rows.yaml", json.dumps({"schema": "worklist-rows/1", "kinds": [{"id": "task", "label": "t", "color": "#000000"}],
                                                      "topics": [], "sources": []}).encode())
    return root


def launched(root, capsys, args, role="builder"):
    """(exit, output, the prepare lines written) of one `new` in root."""
    code, out = said(root, capsys, ["new", "--role", role, *BASE[3:], *args, "--owns", "bakery/own.go"])
    lines = (root / "logs" / "journal" / "s1.jsonl")
    return code, out, [json.loads(x) for x in lines.read_text(encoding="utf-8").splitlines()] if lines.exists() else []


# expected from: spec 20261229 board-true-by-itself, N2, the table of `new`, and section 2 (the doors; the word or the pane)
@pytest.mark.parametrize("args, code, word, work", [
    ([], 2, "--work L-1   title of L-1", None),
    (["--work", "L-2"], 2, "ask the owner first, then worklist.py set L-2 --state open", None),
    (["--work", "L-4"], 2, "the card is held; worklist.py set L-4 --state open", None),
    (["--work", "L-5"], 2, "ask the owner first, then worklist.py set L-5", None),
    (["--work", "L-3"], 2, "the card is done; worklist.py set L-3 --state open", None),
    (["--work", "L-9"], 2, "no such card", None),
    (["--work", "none"], 2, "needs a reason", None),
    (["--work", "none -- a retro"], 0, "", "none -- a retro"),
    (["--work", "L-1"], 0, "", "L-1")])
def test_new_ties_the_task_to_a_card(tpl, tmp_path, capsys, args, code, word, work):
    got, out, lines = launched(listed(tpl, tmp_path / "r"), capsys, args)
    assert (got, [(x.get("work"), x["by"]) for x in lines]) == (code, [] if code else [(work, "dispatch")]) and word in out, out


@pytest.mark.parametrize("shape, code, word", [("no list", 0, ""), ("broken", 2, "broken syntax"), ("all closed", 0, "")])
def test_new_asks_for_no_card_where_none_can_be_named(tpl, tmp_path, capsys, shape, code, word):  # expected from: N2 edges; section 2
    root = listed(tpl, tmp_path / "r", [{"id": "L-3", "kind": "task", "topic": "t", "text": "x", "source": "s", "created": "2026-11-01", "state": "done"}])
    if shape == "all closed":
        os.remove(root / "forge" / "worklist-rows.yaml")
    else:
        os.remove(root / "forge" / "worklist.yaml") if shape == "no list" else put(root, "forge/worklist.yaml", b"{")
    got, out, lines = launched(root, capsys, [])
    assert (got, [("work" in x) for x in lines]) == (code, [] if code else [False]) and word in out, out


def test_a_second_prepare_keeps_the_card(tpl, tmp_path, capsys):  # expected from: N2: --task with no --work; a critic's prepare does not erase it
    root = listed(tpl, tmp_path / "r")
    task = launched(root, capsys, ["--work", "L-1"])[2][0]["task"]
    for role, flag, want in [("critic", [], "L-1"), ("critic", ["--work", "none -- a review"], "none -- a review"), ("builder", [], "L-1"),
                             ("builder", ["--work", "none -- b"], "none -- b"), ("builder", [], "none -- b")]:
        got, out, lines = launched(root, capsys, ["--task", task, *flag], role=role)
        assert (got, lines[-1].get("work")) == (0, want), (role, flag, out)


def test_a_reviewers_none_is_no_word_for_the_builder(tpl, tmp_path, capsys):  # expected from: N2 edges; --task takes the newest value
    root = listed(tpl, tmp_path / "r")
    task = launched(root, capsys, ["--work", "none -- a review"], role="critic")[2][0]["task"]
    for role, flag, code, want in [("builder", [], 2, "none -- a review"), ("builder", ["--work", "L-1"], 0, "L-1"), ("critic", [], 0, "L-1")]:
        got, out, lines = launched(root, capsys, ["--task", task, *flag], role=role)
        assert (got, lines[-1].get("work"), "missing: work" in out) == (code, want, bool(code)), (role, flag, out)


def test_the_ready_flags_stand_one_a_line_beside_another_fault(tpl, tmp_path, capsys):  # expected from: section 2: at most five, in work
    records = [{"id": "L-%d" % n, "kind": "task", "topic": "t", "text": "x", "title_ru": "title", "source": "s", "created": "2026-11-01",
                "state": "open" if n == 1 else "in_work"} for n in range(1, 8)]
    got, out, lines = launched(listed(tpl, tmp_path / "r", records), capsys, ["--worktree-base", "a\nb"])
    assert (got, lines, [x for x in out.splitlines() if "--work L-" in x]) == (2, [], ["      --work L-%d   title" % n for n in range(2, 7)]), out
