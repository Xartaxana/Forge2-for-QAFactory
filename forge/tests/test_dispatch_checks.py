# card: L-518LOQ
"""Dispatch checks of L-518LOQ (forge/specs/20261219-dispatch-checks-spec.md items 1-4), through dispatch.main on a copy of one repo."""
import json
import os
import shutil
import subprocess

import pytest

from test_token_tools import BASE, put, seeded
import dispatch  # noqa: E402 -- on sys.path through test_token_tools

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
CRAP = "python -B forge/tools/go_checks.py crap"
JOBS = [{"id": i, "command": "python -B forge/tools/go_checks.py " + i[3:], "card": "C1-9", "state": "built", "local": False} for i in ("go-crap", "go-cognitive")]
FILES = {"factory/own.go": "Alpha_Value here\n", "forge/tools/other.py": "alpha_value x.y\n", ".claude/agents/cy.md": "Значение и ЗНАЧЕНИЕ\n",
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
    argv = ["--root", str(root), "new", "--role", role] + BASE[3:] + args + ["--owns", *owns]
    code = dispatch.main(argv)
    return code, capsys.readouterr().out


ALPHA = "changes: ALPHA_value: %s"
CHANGES = [  # (changes, owns, extra args, [(fragment, count)], expected from)
    (["ALPHA_value"], ("factory/own.go",), [], [(ALPHA % "1 outside owns and given: forge/tools/other.py", 1)], "spec item 1: found only outside owns; archive and specs skipped"),
    (["ALPHA_value"], ("factory/own.go", "forge/tools/other.py"), [], [(ALPHA % "0 outside owns and given", 1)], "spec item 1 row: the same file inside owns counts 0"),
    (["ALPHA_value"], ("factory/own.go",), ["--given", "forge/tools/other.py"], [(ALPHA % "0 outside owns and given", 1)], "spec item 1 row: named in given counts 0"),
    (["x.y"], ("factory/own.go",), [], [("changes: x.y: 1 outside owns and given: forge/tools/other.py", 1)], "spec item 1 edge: regex specials literal (xzy in .github must not count)"),
    (["значение"], ("factory/own.go",), [], [("changes: значение: 1 outside owns and given: .claude/agents/cy.md", 1)], "spec item 1 edge: Cyrillic folds the casefold way"),
    (["  ", "ab", "ALPHA_value", "alpha_VALUE"], ("factory/own.go",), [], [("changes: empty text, skipped", 1), ("changes: ab: too short to search", 1), ("outside owns and given", 1)], "spec item 1 edges: empty, short, one search for a repeat"),
    ([], ("factory/own.go",), [], [("changes: none named -- name each changed value", 1)], "spec item 1: a factory builder with no --changes"),
    ([], ("forge/specs/r.md",), [], [("changes: none named", 0)], "spec item 1: no line when owns are outside factory/ and forge/tools/"),
]


@pytest.mark.parametrize("changes,owns,extra,frags,source", CHANGES)
def test_changes(tpl, tmp_path, capsys, changes, owns, extra, frags, source):
    code, out = go(tpl, tmp_path, capsys, extra + (["--changes"] + changes if changes else []), owns=owns)
    assert [out.count(f) for f, _ in frags] == [n for _, n in frags], out


def test_changes_none_named_is_for_a_builder(tpl, tmp_path, capsys):  # spec item 1: absent for another role
    code, out = go(tpl, tmp_path, capsys, ["--unknowns", "none -- x"], role="designer")
    assert code == 0 and "none named" not in out, out


CATALOGUE = json.loads(open(os.path.join(FORGE, "batteries.json"), encoding="utf-8").read())


def test_battery_prints_every_row_once(tpl, tmp_path, capsys):  # spec item 2: a known kind prints all its rows; a repeat once
    code, out = go(tpl, tmp_path, capsys, ["--input", "cli-args", "cli-args"], role="critic")
    assert code == 0 and [out.count("battery: cli-args: " + r) for r in CATALOGUE["cli-args"]["rows"]] == [1] * 5 and out.count("battery: each row above") == 1


def test_battery_unknown_kind_refused_naming_known(tpl, tmp_path, capsys):  # spec item 2 edge
    code, out = go(tpl, tmp_path, capsys, ["--input", "nope"])
    assert code == 2 and "known kinds: generic, os-error-text, record-file, transcript, money, cli-args" in out, out


def test_battery_catalogue_unreadable_refuses_nothing(tpl, tmp_path, capsys):  # spec item 2 edge
    code, out = go(tpl, tmp_path, capsys, ["--input", "money"], drop=["forge/batteries.json"])
    assert code == 0 and "battery: catalogue unreadable:" in out, out


def test_battery_kind_with_no_rows(tpl, tmp_path, capsys):  # spec item 2 edge: an empty rows list
    put(tpl, "forge/batteries.json", b'{"empty": {"rows": [], "cases": "c"}}')
    try:
        code, out = go(tpl, tmp_path, capsys, ["--input", "empty"])
    finally:
        shutil.copy(os.path.join(FORGE, "batteries.json"), tpl / "forge" / "batteries.json")
    assert code == 0 and "battery: empty: no rows" in out, out


def test_catalogue_has_the_six_kinds_with_rows_and_cases():  # spec item 2: seeded with exactly these kinds
    assert list(CATALOGUE) == ["generic", "os-error-text", "record-file", "transcript", "money", "cli-args"]
    assert all(v["rows"] and v["cases"] for v in CATALOGUE.values())


UNKNOWNS = [  # (--unknowns args, exit, fragment in the output, expected from)
    ([], 2, "missing: unknowns", "spec item 3: a designer without --unknowns is refused"),
    (["none"], 2, "needs a reason", "spec item 3: none without why is refused"),
    (["none -- nothing measured"], 0, "unknowns: none -- nothing measured", "spec item 3: none -- why passes and prints"),
    (["latency | time ten runs"], 0, "unknowns: latency | time ten runs", "spec item 3: a property line passes and prints"),
]


@pytest.mark.parametrize("args,code,frag,source", UNKNOWNS)
def test_designer_unknowns(tpl, tmp_path, capsys, args, code, frag, source):
    got, out = go(tpl, tmp_path, capsys, ["--unknowns"] + args if args else [], role="designer", owns=())
    assert got == code and frag in out and ("measuring step" in out) == (code == 0), out


def test_check_names_unknowns_missing_for_a_designer_only(tmp_path, capsys):  # spec item 3: check on a header
    for role, want in (("designer", True), ("critic", False)):
        dispatch.check("task: t-1\nrole: %s\ngiven:\nowns:\nnon-goals: n\nhandoff: h\nedges: e\nDoD: `x`\nsiblings: s\n" % role, str(tmp_path), [])
        assert ("missing: unknowns" in capsys.readouterr().out) == want


CIONLY = "ci-only: go-%s `python -B forge/tools/go_checks.py %s` runs on CI only (local false): name it in the DoD"


def test_ci_only_lines(tpl, tmp_path, capsys):  # spec item 4: one line per id the DoD lacks; crap4go does not name crap
    code, out = go(tpl, tmp_path, capsys, ["--dod", "`python -B forge/tools/go_checks.py crap4go`"])
    assert CIONLY % ("crap", "crap") in out and CIONLY % ("cognitive", "cognitive") in out
    code, out = go(tpl, tmp_path / "b", capsys, ["--dod", "`%s` and `python -B forge/tools/go_checks.py cognitive`" % CRAP])
    assert "ci-only:" not in out


def test_ci_only_absent_id_and_owns_outside_factory(tpl, tmp_path, capsys):  # spec item 4 edges
    put(tpl, "forge/ci-jobs.json", json.dumps(JOBS[:1]).encode())
    try:
        code, out = go(tpl, tmp_path, capsys, [])
        assert "ci-only: go-cognitive absent from forge/ci-jobs.json" in out
        code, out = go(tpl, tmp_path / "b", capsys, [], owns=("forge/tools/other.py",))
        assert "ci-only:" not in out
    finally:
        put(tpl, "forge/ci-jobs.json", json.dumps(JOBS).encode())
