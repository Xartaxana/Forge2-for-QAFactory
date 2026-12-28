# card: L-705ZSB
"""The tools read their folders from the key `code` of the project data file, on an invented product in tmp_path.

expected from: the node draft forge/specs/20261228-forge-standalone-n2-ratchets-spec.md, sections 4, 5 and 6."""
import json
import subprocess

import pytest

import test_ratchets as tr
from helpers import CODE, data_file

suppress = pytest.importorskip("suppress_ratchet")  # by name: test_ratchets has put the tools on sys.path
vulture = pytest.importorskip("vulture_ratchet")
clean_env = tr.clean_env  # the autouse fixture, by assignment: no GIT_*, no FORGE_BASE
TOOLS = dict(tr.TOOLS, suppress=suppress, vulture=vulture)
NO_PRODUCT = {k: v for k, v in json.loads(data_file()["forge/project/project.json"]).items() if k != "product_root"}


# expected from: section 5 (key absent, null or wrong type, file unreadable: exit 2 naming it; an unknown key: one line, 0)
@pytest.mark.parametrize("name, files, code, has", [(n, f, c, h) for n in TOOLS for f, c, h in (
    ({}, 2, "forge/project/project.json: absent"), (data_file(code=None), 2, "key code: null is not legal"),
    (data_file(oven=1), 0, "key oven: unknown"))]
    + [("suppress", {"forge/project/project.json": json.dumps(NO_PRODUCT)}, 2, "key product_root: missing")])
def test_key_faults(tmp_path, name, files, code, has):
    if name == "vulture":
        pytest.importorskip("vulture")
    tr.put(str(tmp_path), files)
    got, out = tr.run(TOOLS[name], tmp_path)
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
