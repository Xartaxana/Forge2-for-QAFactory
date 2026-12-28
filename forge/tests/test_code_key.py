# card: L-705ZSB
"""The tools read their folders from the key `code` of the project data file, on an invented product in tmp_path.

expected from: the node draft forge/specs/20261228-forge-standalone-n2-ratchets-spec.md, sections 4, 5 and 6."""
import json
import subprocess

import pytest

import test_budgets as tb
import test_ratchets as tr
import suppress_ratchet as suppress  # after test_ratchets, which puts the tools on sys.path
import vulture_ratchet as vulture
from helpers import CODE, data_file

ci, crap, sz = tr.ci, tr.crap, tb.sz
clean_env = tr.clean_env  # the autouse fixture, by assignment: no GIT_*, no FORGE_BASE
TOOLS = dict(tr.TOOLS, suppress=suppress, vulture=vulture)
NO_PRODUCT = {k: v for k, v in json.loads(data_file()["forge/project/project.json"]).items() if k != "product_root"}


# expected from: section 5 (key absent, null or wrong type, file unreadable: exit 2 naming it; an unknown key: one line, 0)
FAULTS = (({}, 2, "forge/project/project.json: absent"), (data_file(code=None), 2, "key code: null is not legal"),
          (data_file(oven=1), 0, "key oven: unknown"))
SIZE = FAULTS + ((data_file(counted_rows=None), 2, "key counted_rows: null is not legal"),)


@pytest.mark.parametrize("name, files, code, has", [(n, f, c, h) for n in TOOLS for f, c, h in FAULTS]
    + [("suppress", {"forge/project/project.json": json.dumps(NO_PRODUCT)}, 2, "key product_root: missing")]
    + [("size", {**f, "forge/budgets.json": '{"rows": {}}'}, c, h) for f, c, h in SIZE])
def test_key_faults(tmp_path, name, files, code, has):
    if name == "vulture":
        pytest.importorskip("vulture")
    tr.put(str(tmp_path), files)
    got, out = tr.run(TOOLS.get(name, sz), tmp_path)
    assert got == code and out.count(has) == 1, out


MARKED = "x = 1  # noqa\n"


def listed(mod, *rows):
    return {"forge/baselines/suppress.json": json.dumps({"basis": tr.basis_of(mod), "rows": list(rows)})}


# expected from: sections 5 and 6 (test N): a narrowed `code` under a baseline is the basis door, exit 2
@pytest.mark.parametrize("kept", [CODE[:-1], CODE[:-2]], ids=["one row", "all rows"])
def test_narrowed_code_is_refused_by_the_basis(tmp_path, kept):
    tr.put(str(tmp_path), {**data_file(code=kept), "forge/a.py": MARKED,
                           **listed(suppress, {"id": "forge/a.py::noqa", "reason": "r"})})
    got, out = tr.run(suppress, tmp_path)
    assert got == 2 and "basis roots" in out, out


# expected from: section 5 (no row and no baseline: `not judged:`, 0; rows and baseline gone in one change: red, clear and basis)
def test_no_row_is_said_and_a_deleted_baseline_is_still_red(tmp_path):
    root = str(tmp_path)
    tr.put(root, {**data_file(), "forge/a.py": MARKED, **listed(suppress, {"id": "forge/a.py::noqa", "reason": "r"})})
    for args in (["init", "-q"], ["add", "-A"], ["-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "-m", "c"]):
        subprocess.run(["git", "-C", root] + args, check=True)
    (tmp_path / "forge/baselines/suppress.json").unlink()
    tr.put(root, data_file(code=CODE[:-2]))
    got, out = tr.run(suppress, root, "--base", "HEAD")
    assert got == 1 and "suppress.json::clear" in out and "suppress.json::basis" in out, out
    got, out = tr.run(suppress, root)  # no origin/main here, so no base: the same tree with nothing to compare
    assert got == 0 and "not judged: no code row with the word suppress or suppress-go" in out, out


# expected from: section 5 (a `code` path that is a file or holds a space is judged)
def test_a_row_naming_one_file_is_judged(tmp_path):
    tr.put(str(tmp_path), {**data_file(code=[{"path": "old bakery/x.py", "uses": ["ratchet"]}]),
                           "old bakery/x.py": "import os\n", "old bakery/y.py": "import os\n"})
    got, out = tr.run(tr.lint, tmp_path)
    assert got == 1 and tr.new(out) == ["old%20bakery/x.py::UnusedImport:os"], out


# expected from: sections 4.3 and 6 (test P): under product_root a marker needs a person's word; a null one asks for none
@pytest.mark.parametrize("product, record, code", [("bakery", "", 1), ("bakery", "W-1", 0), (None, "", 0)])
def test_product_marker_needs_a_word(tmp_path, product, record, code):
    row = {"id": "bakery/a.go:://nolint", "reason": "r", "record": record}
    tr.put(str(tmp_path), {**data_file(product_root=product), "bakery/a.go": "//nolint\n", **listed(suppress, row),
                           "forge/owner-words.yaml": '{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}'})
    got, out = tr.run(suppress, tmp_path)
    assert got == code and ("product suppression needs a person's word" in out) == (code == 1), out


# expected from: sections 4.5, 5 and 6 (test T): the folders of tests as words of a command; no row is no value
@pytest.mark.parametrize("paths, want", [(None, "run forge/tests scales/tests"), (["old bakery/t"], 'run "old bakery/t"'), ([], None),
                                         (["a$b"], "a$b cannot stand in a command")])
def test_tests_token(tmp_path, paths, want):
    tr.put(str(tmp_path), data_file() if paths is None else data_file(code=[{"path": p, "uses": ["tests"]} for p in paths]))
    try:
        got = ci.fill("run {tests}", None, None, str(tmp_path))
    except ci.Refuse as exc:
        got = str(exc).split(": ", 1)[1]
    assert got == want


def job(i, **more):
    return dict({"id": i, "command": "python -c pass {tests}", "card": "x", "state": "built"}, **more)


# expected from: sections 4.5 and 6 (test T): a row not run here is not filled; a broken key is exit 2 for a run with the row
def test_the_token_is_read_only_for_a_row_that_runs(tmp_path, monkeypatch, capsys):
    monkeypatch.setattr(ci, "ROOT", str(tmp_path))
    monkeypatch.delenv("GITHUB_ACTIONS", raising=False)
    tr.put(str(tmp_path), {**data_file(code=None), "forge/ci-jobs.json": json.dumps([job("tests", local=False)])})
    assert ci.main([]) == 2 and "key code: null" in capsys.readouterr().out
    assert ci.main(["--local"]) == 0 and "not run here: tests" in capsys.readouterr().out
    other = str(tmp_path / "other")  # a --root that is not ci.ROOT: the token is read from the root that was named
    tr.put(other, {**data_file(code=[]), "forge/ci-jobs.json": json.dumps([job("tests", command=crap.PYTEST + "{tests}")])})
    with pytest.raises(crap.NotJudged, match="no value"):
        crap.tests_command(other)


# expected from: phase 2 spec, node N6 (Q3): only a commit with no parent is excused; a second commit, its depth-1 clone: 3; no commit as base: 2
@pytest.mark.parametrize("n, depth, args, want", [(1, 0, [], 0), (2, 0, [], 1), (1, 0, ["--base", "1" * 40], 2), (2, 1, [], 1)])
def test_only_the_first_commit_needs_no_base(tmp_path_factory, monkeypatch, capfd, n, depth, args, want):
    rows = {"jobs.json": json.dumps([job("w", command="echo {base}")])}  # the message below is no `parent` line of the header
    root = tb.world(tmp_path_factory, [("c\n\nparent " + "0" * 40, rows)] + [("d", None)] * (n - 1))[0]
    if depth:
        subprocess.run(["git", "clone", "-q", "--no-local", "--depth", "1", root, root + "c"], check=True)
        root += "c"
    monkeypatch.setenv("GITHUB_ACTIONS", "true")  # a row that ends with 3 then makes ci.py exit 1
    monkeypatch.setattr(ci, "ROOT", root)
    got, out = ci.main(["--list", root + "/jobs.json", "--head", "HEAD", *args]), capfd.readouterr().out
    assert (got, "not judged: the first commit has no base" in out, "(exit 3)" in out) == (want, want == 0, want == 1), out


def test_rc_source_without_a_ratchet_row(tmp_path):  # expected from: the same node: the folders of the word tests
    tr.put(str(tmp_path), {**data_file(code=[{"path": "t", "uses": ["tests"]}]), "t/a.py": ""})
    assert "source =\n    t\npatch" in open(crap.write_rc(str(tmp_path), str(tmp_path)), encoding="utf-8").read()


def budgets(**row):
    return json.dumps({"rows": {k: dict({"unit": "nonblank_lines", "ceiling": 9}, **v) for k, v in row.items()}})


# expected from: sections 5 and 6 (test J): a twin deleted at HEAD is red as any lost row; general rows come before the project's
def test_a_deleted_twin_is_red(tmp_path_factory, monkeypatch, capsys):
    mech = dict(tb.FULL, id="forge/tools/a.py")
    base = {**data_file(), "forge/tools/a.py": "a\n", "forge/budgets.json": '{"rows": {}}', "forge/mechanisms.json": '{"rows": []}',
            "forge/ci-jobs.json": json.dumps([job("a")]), "forge/project/ci-jobs.json": json.dumps([job("b")]),
            "forge/project/budgets.json": budgets(own={"paths": ["a"]}), "forge/project/mechanisms.json": json.dumps({"rows": [mech]})}
    gone = {k: None for k in base if k.startswith("forge/project/") and k != "forge/project/project.json"}
    g, shas, _ = tb.world(tmp_path_factory, [("base", base), ("gone", gone)])
    monkeypatch.setattr(ci, "ROOT", g)
    assert ci.main(["check", "--base", shas[0]]) == 1 and "built row absent" in capsys.readouterr().out
    got, out = tr.run(sz, g, "--base", shas[0])
    assert got == 1 and "forge/budgets.json::own" in out and "new: mechanism::forge/tools/a.py" in out, out
    feed = dict.fromkeys(("before", "run", "after", "command"), "c")
    tr.put(g, {"forge/ci-jobs.json": json.dumps([job("a", group="g", feed=dict(feed, row="b"))]),
               "forge/project/ci-jobs.json": json.dumps([job("b", group="g")])})
    assert ci.main([]) == 2 and "feed row b" in capsys.readouterr().out


# expected from: sections 4.4 and 6 (test U): a row with `uses` measures its word's folders, Go files for a Go word
def test_a_budget_row_measures_the_folders_of_its_word(tmp_path):
    rows = budgets(x={"uses": "go", "ceiling": 1}, y={"uses": "ratchet"}, z={"uses": "suppress-go"})
    tr.put(str(tmp_path), {**data_file(code=CODE[:-1]), "forge/budgets.json": rows,
                           "bakery/tools/a.go": "package a\n\nfunc a() {}\nfunc b() {}\n", "bakery/a.py": "a\nb\n"})
    got, out = tr.run(sz, tmp_path)
    assert got == 1 and "value 3 > ceiling 1" in out and "y: 2 nonblank_lines" in out, out
    assert "not judged: no code row with the word suppress-go\n" in out, out


# expected from: sections 4.4 (with fork F2) and 6 (test U); the literal globs are those of section 4.2's `suffixed`
def test_a_budget_row_against_its_base(tmp_path_factory):
    globs = ["%s/**/*.py" % p for p in ("bakery", "forge/tools", "forge/hooks", "forge/board", "scales/tools")]
    less = data_file(code=CODE[1:] + [{"path": "oven", "uses": ["mechanism"]}], counted_rows=[])
    g, shas, checkout = tb.world(tmp_path_factory, [
        ("old", {"forge/budgets.json": budgets(y={"paths": globs}), "forge/mechanisms.json": '{"rows": []}', "oven/a.py": "a\n"}),
        ("data", data_file()), ("uses", {"forge/budgets.json": budgets(y={"uses": "ratchet"})}), ("less", less)])
    checkout(1)
    got, out = tr.run(sz, g, "--base", shas[0])
    assert "holds no forge/project/project.json; the rows of the working tree are taken" in out, out
    assert got == 1 and tr.new(out) == ["mechanism::forge/project/project.json"], out
    checkout(2)
    got, out = tr.run(sz, g, "--base", shas[1])
    assert got == 0 and "narrowed" not in out, out
    checkout(3)
    got, out = tr.run(sz, g, "--base", shas[2])
    assert got == 1 and "scan narrowed" in out and "narrowed: code bakery lost the word ratchet" in out, out
    assert "narrowed: counted_rows lost bakery/data/dashboard.yaml" in out, out
    assert "new: mechanism::oven/a.py" in out, out  # the base is read by its own rows: a widened code owes the files it adds
