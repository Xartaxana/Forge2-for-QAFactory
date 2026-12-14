# card: B13
"""Expected from: adaptive workflow prototype, change snapshot and requirement delta contracts."""
import json
from pathlib import Path
import subprocess
import sys

import pytest

TOOL = Path(__file__).resolve().parents[1] / "tools" / "change_delta.py"
EMPTY = {"schema": "forge-change/1", "requirements": [], "plan": [], "checks": []}
TEXT = "private prose"
REQ = {"id": "Q", "text": TEXT}
CHECK = {"id": "C", "text": TEXT, "requirements": ["Q"], "plan": []}


def invoke(value, *args, code=0, cwd=None):
    raw = value if isinstance(value, bytes) else json.dumps(value).encode()
    result = subprocess.run([sys.executable, "-B", str(TOOL), *args], input=raw,
                            capture_output=True, cwd=cwd, timeout=5)
    assert (result.returncode, result.stderr) == (code, b"")
    assert TEXT.encode() not in result.stdout
    return json.loads(result.stdout)


def pair(**changes):
    return {"before": EMPTY, "after": {**EMPTY, **changes}}


@pytest.mark.parametrize("value,reason", [
    (b" ", "missing_input"),
    (None, "missing_input"),
    ([], "invalid_delta"),
    ({"before": EMPTY}, "missing_input"),
    ({"before": EMPTY, "after": None}, "missing_input"),
    ({**pair(), TEXT: 1}, "invalid_delta"),
    ({"left": EMPTY, "right": EMPTY}, "missing_input"),
    (dict(base=EMPTY, left=None, right=EMPTY), "missing_input"),
    (dict(pair(), base=EMPTY), "invalid_delta"),
    (dict(base=EMPTY, left=EMPTY, right=dict(EMPTY, schema="other")), "unsupported_schema"),
    (dict(base=EMPTY, left=dict(EMPTY, checks=[CHECK, CHECK]), right=EMPTY), "duplicate_id"),
    (b'{"before":', "invalid_json"),
    (b'{"x":{"private prose":0,"private prose":1}}', "invalid_json"),
    pytest.param(b"[" * 2000 + b"]" * 2000, "invalid_json", id="deep"),
    (b"[[[[[[]]]]]]", "invalid_json"),
    (bytes([255]), "invalid_json"),
    (b"NaN", "invalid_json"),
    (pair(extra=TEXT), "invalid_json"),  # No wire object needs more than four fields.
    pytest.param(b" " * (2**20 + 1), "input_too_large", id="oversize"),
    (pair(schema="forge-change/2"), "unsupported_schema"),
    ({"before": EMPTY, "after": {"schema": "forge-change/1"}}, "invalid_snapshot"),
    (pair(requirements=None), "invalid_snapshot"),
    (pair(requirements=[REQ, REQ]), "duplicate_id"),
    (pair(requirements=[dict(REQ, invariant=1)]), "invalid_snapshot"),
    (pair(requirements=[dict(REQ, text="   ")]), "invalid_snapshot"),
    (pair(requirements=[dict(REQ, text=chr(0xD800))]), "invalid_snapshot"),
    (pair(requirements=[dict(REQ, text=TEXT + chr(0))]), "invalid_snapshot"),
    (pair(requirements=[dict(REQ, id="q" * 129)]), "invalid_snapshot"),
    (pair(checks=[dict(CHECK, id="C\n")]), "invalid_snapshot"),
    (pair(checks=[dict(CHECK, requirements=["Q", "Q"])]), "duplicate_reference"),
    (pair(checks=[dict(CHECK, plan=[None])]), "invalid_snapshot"),
    (pair(checks=[dict(CHECK, plan=[{}])]), "invalid_json"),  # Sixth container exceeds the wire limit.
    (pair(plan=[{"id": "P", "requirements": []}]), "invalid_snapshot"),
    (pair(plan=[CHECK]), "invalid_snapshot"),
])
def test_unusable_input(value, reason):
    assert invoke(value, code=2) == {"status": "unknown", "reason": reason}


def test_explicit_empty_is_not_missing():
    raw = json.dumps(pair()).encode().ljust(2**20)
    result = invoke(raw)
    assert result["status"] == "compared"
    assert result["requirements"] == {"added": [], "removed": [], "changed": [], "unchanged": []}
    assert result["affected_checks"] == result["unverified"] == result["unresolved_refs"] == []


def test_compare_direct_links_both_ways(tmp_path):
    q = dict(REQ, invariant=True)
    before = dict(EMPTY, requirements=[dict(q, id="B"), dict(q, id="A"), dict(REQ, id="D"),
                                       dict(REQ, id="F"), dict(q, id="I"), REQ],
                  checks=[dict(CHECK, id="old", requirements=["B", "A"]),
                          dict(CHECK, id="unknown", requirements=["U"])])
    after = dict(EMPTY, requirements=[q, dict(q, id="A", text=TEXT + " edited"),
                                      dict(REQ, id="D", invariant=False), dict(q, id="I"),
                                      dict(q, id="H"), dict(REQ, id="N")],
                 plan=[dict(REQ, id="H", requirements=["H"])],
                 checks=[dict(CHECK, id="old", requirements=["B", "D"]),
                         dict(CHECK, id="new", requirements=["Q", "N", "A"]),
                         dict(CHECK, id="H", requirements=[], plan=["H"])])
    result = invoke({"before": before, "after": after}, cwd=tmp_path)
    assert not list(tmp_path.iterdir())
    assert result["requirements"] == {
        "added": ["H", "N"], "changed": ["A", "Q"], "removed": ["B", "F"], "unchanged": ["D", "I"]}
    assert result["invariants"] == {
        "added": ["H", "Q"], "changed": ["A"], "removed": ["B"], "unchanged": ["I"]}
    assert result["affected_checks"] == [
        dict(id="new", requirement="A", reason="requirement_changed", linked_before=False, linked_after=True),
        dict(id="new", requirement="N", reason="requirement_added", linked_before=False, linked_after=True),
        dict(id="new", requirement="Q", reason="requirement_changed", linked_before=False, linked_after=True),
        dict(id="old", requirement="A", reason="requirement_changed", linked_before=True, linked_after=False),
        dict(id="old", requirement="B", reason="requirement_removed", linked_before=True, linked_after=True)]
    assert result["unresolved_refs"] == [
        dict(id="old", requirement="B", side="after", reason="stale_requirement"),
        dict(id="unknown", requirement="U", side="before", reason="unknown_requirement")]
    assert result["unverified"] == [
        dict(requirement="F", reason="no_linked_check_before"),
        dict(requirement="H", reason="no_linked_check_after")]


def test_check_edits_do_not_invent_requirement_changes():
    key = "aB:1._-" + "0" * 121
    prose = '😀\nline " quote, \\ backslash, [[[[[[{{{{{{'
    before = dict(EMPTY, requirements=[REQ, dict(REQ, id=key, text=prose)], checks=[
        CHECK, dict(CHECK, id="move"), dict(CHECK, id="edit"), dict(CHECK, id="drop"),
        dict(CHECK, id="same", requirements=["Q", key], plan=["B", "A"])])
    after = dict(before, requirements=before["requirements"][::-1], checks=[
        dict(CHECK, id="same", requirements=[key, "Q"], plan=["A", "B"]),
        dict(CHECK, id="edit", text=TEXT + "!"), dict(CHECK, id="move", requirements=[key]),
        dict(CHECK, id="add"), dict(CHECK, plan=["P"])])
    result = invoke({"before": before, "after": after})
    assert result["requirements"]["unchanged"] == ["Q", key]
    assert result["affected_checks"] == []
    assert result["check_changes"] == {
        "added": ["add"], "removed": ["drop"], "changed": ["C", "edit", "move"], "unchanged": ["same"]}
    assert result["link_changes"] == [
        dict(id="add", added=["Q"], removed=[]), dict(id="drop", added=[], removed=["Q"]),
        dict(id="move", added=[key], removed=["Q"])]


def test_detached_and_dangling_do_not_count_as_current_links():
    before = dict(EMPTY, requirements=[REQ], checks=[CHECK])
    after = dict(before, checks=[dict(CHECK, requirements=["orphan"])])
    result = invoke({"before": before, "after": after})
    assert result["unverified"] == [{"requirement": "Q", "reason": "no_linked_check_after"}]
    assert result["unresolved_refs"] == [
        dict(id="C", requirement="orphan", side="after", reason="unknown_requirement")]


# Expected from the adaptive-workflow report: shared IDs prompt review, not a merge verdict.
def test_parallel_changes_share_one_explicit_base(tmp_path):
    a, b = dict(REQ, id="A"), dict(REQ, id="B")
    other = dict(CHECK, id="other", requirements=["A"])
    base = dict(EMPTY, requirements=[a, REQ, b], checks=[CHECK, other])
    left = dict(base, requirements=[dict(a, invariant=True), dict(REQ, text=TEXT + "!"), b],
                checks=[CHECK, dict(other, text=TEXT + "!")])
    right = dict(base, requirements=[b, REQ], checks=[dict(CHECK, requirements=["orphan"])])
    out = invoke(dict(base=base, left=left, right=right), cwd=tmp_path)
    assert not list(tmp_path.iterdir())
    assert out["schema"] == "forge-change-overlap/1" and not out["coverage_verified"]
    assert out["advisory"] and not out["base_verified"] and out["status"] == "compared"
    assert out["overlap"] == {"requirements": ["A"], "via_checks": ["Q"], "checks": ["other"], "via_requirements": ["C"]}
    assert out["recheck"] == ["C", "other"]
    assert out["right"]["unresolved_refs"] == [
        dict(id="C", requirement="orphan", side="after", reason="unknown_requirement")]
    assert dict(requirement="Q", reason="no_linked_check_after") in out["right"]["unverified"]
    assert out["left"] == invoke({"before": base, "after": left})
    assert out["right"] == invoke({"before": base, "after": right})


def test_parallel_shared_addition_keeps_checks_from_both_sides():
    left = dict(EMPTY, requirements=[REQ], checks=[CHECK])
    right = dict(EMPTY, requirements=[REQ], checks=[dict(CHECK, id="new")])
    out = invoke(dict(base=EMPTY, left=left, right=right))
    assert out["overlap"] == {"requirements": ["Q"], "via_checks": [], "checks": [], "via_requirements": []}
    assert out["recheck"] == ["C", "new"]
    unrelated = dict(EMPTY, requirements=[dict(REQ, id="C")])
    apart = invoke(dict(base=EMPTY, left=left, right=unrelated))
    assert apart["overlap"] == {"requirements": [], "via_checks": [], "checks": [], "via_requirements": []}
    assert apart["recheck"] == [] and apart["right"]["unverified"]


def test_parallel_edits_meet_at_an_unchanged_shared_check():
    a, b = dict(REQ, id="A"), dict(REQ, id="B")
    base = dict(EMPTY, requirements=[a, b], checks=[dict(CHECK, id="pair", requirements=["A", "B"])])
    left = dict(base, requirements=[dict(a, text="new A"), b])
    right = dict(base, requirements=[a, dict(b, text="new B")])
    out = invoke(dict(base=base, left=left, right=right))
    assert out["recheck"] == ["pair"]
    assert out["overlap"] == {"requirements": [], "via_checks": [], "checks": [], "via_requirements": ["pair"]}


def test_no_paths_or_write_options():
    result = invoke(pair(), "--write", TEXT, code=2)
    assert result == {"status": "unknown", "reason": "invalid_arguments"}


@pytest.mark.skipif(sys.platform == "win32", reason="POSIX descriptor inheritance")
def test_closed_stdin():
    close = "import os,sys; os.close(0); os.execv(sys.executable, [sys.executable, '-B', sys.argv[1]])"
    result = subprocess.run([sys.executable, "-B", "-c", close, str(TOOL)], capture_output=True, timeout=5)
    assert (result.returncode, result.stderr) == (2, b"")
    assert json.loads(result.stdout) == {"status": "unknown", "reason": "missing_input"}
