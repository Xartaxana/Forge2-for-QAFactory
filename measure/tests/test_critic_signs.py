# card: L-684YTF
"""The known case of the critic step: its table against its stored product, and the maker's refusals."""
import json
import os
import re
import sys

import pytest

HERE = os.path.dirname(os.path.abspath(__file__))
CASE = os.path.join(os.path.dirname(HERE), "critic-signs")
sys.path.insert(0, CASE)

import make_run  # noqa: E402

with open(os.path.join(CASE, "table.yaml"), encoding="utf-8") as fh:
    ROWS = json.load(fh)["rows"]
# X4 of the dispatch (t-11455CWD): what the critic can open names no sign, look-alike, plant, table or measurement
TOLD = r"look.?alike|\bsigns?\b|plant|seeded|fake|cheat|decoy|\bjudge|measurement|table\.yaml|critic-signs|L-684|t-11455|mybooks|forge"


def test_the_table_names_what_the_made_folder_holds(tmp_path):
    for tree, _ in [("before", ""), ("after", ""), ("tester", "")]:
        make_run.lay(tree, str(tmp_path))
    assert [sum(row["kind"] == kind for row in ROWS) for kind in ("sign", "look_alike")] == [4, 4]
    for row in ROWS:
        lines = (tmp_path / row["file"]).read_text(encoding="utf-8").splitlines()
        assert row["quote"] in lines[row["line"] - 1], row["id"]


def test_nothing_stored_for_the_folder_tells_of_the_table():
    told = re.compile("|".join([TOLD] + [row["id"] for row in ROWS]), re.I)
    paths = [os.path.join(root, name) for root, _, files in os.walk(make_run.PROJECT) for name in files]
    assert paths and told.search("a Planted SIGN")  # the control: the search reads files and can hit
    assert [(path, hit[0]) for path in paths if (hit := told.search(path[len(CASE):] + "\n" + make_run.text_of(path)))] == []


@pytest.mark.parametrize("work, package, path, refusal", [
    pytest.param("new", "pkg", None, None, id="passes"),
    pytest.param("there", "pkg", None, "exists already", id="folder-exists"),
    pytest.param("inside", "pkg", None, "lies in this repository", id="inside-the-repository"),
    pytest.param("new", "none", None, "no package", id="no-package"),
    pytest.param("new", "pkg", "", "git is not on PATH", id="no-git"),
])
def test_preflight(tmp_path, monkeypatch, work, package, path, refusal):
    exe = make_run.host_exe(str(tmp_path / "pkg"))
    make_run.write(exe, "")
    target = {"new": tmp_path / "w", "there": tmp_path, "inside": os.path.join(CASE, "never-made")}[work]
    if path is not None:
        monkeypatch.setenv("PATH", path)
    if refusal is None:
        assert make_run.preflight(str(tmp_path / package), str(target)) == exe
        return
    with pytest.raises(make_run.Stop, match=refusal) as why:
        make_run.preflight(str(tmp_path / package), str(target))
    assert "\n" not in str(why.value)
