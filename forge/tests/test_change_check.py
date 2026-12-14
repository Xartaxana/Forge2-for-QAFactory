# card: B13
"""CLI joint: the same forge-change/1 snapshot as the requirement delta."""
import json
from pathlib import Path
import subprocess
import sys

import pytest

TOOL = Path(__file__).resolve().parents[1] / "tools" / "change_check.py"


def snapshot(requirements, plans, checks):
    return {"schema": "forge-change/1",
            "requirements": [{"id": r, "text": "private", "invariant": True} for r in requirements],
            "plan": [{"id": p, "text": "private", "requirements": rs} for p, rs in plans],
            "checks": [{"id": c, "text": "private", "requirements": rs, "plan": ps} for c, rs, ps in checks]}


# expected from: adaptive workflow comparison, optional link check (B13 structural references).
@pytest.mark.parametrize("data,findings", [
    (snapshot(["A", "B", "C", "D"], [("p2", ["B", "X"]), ("p1", ["A"]), ("p3", ["C"]), ("p4", [])],
              [("c1", ["C", "A", "X"], ["px", "p2", "p1"]), ("c2", [], [])]), [
        {"code": "check_plan_mismatch", "check": "c1", "plan": "p2"},
        {"code": "check_requirement_not_planned", "check": "c1", "requirement": "C"},
        {"code": "check_without_plan", "check": "c2"},
        {"code": "check_without_requirement", "check": "c2"},
        {"code": "plan_without_check", "plan": "p3"},
        {"code": "plan_without_check", "plan": "p4"},
        {"code": "plan_without_requirement", "plan": "p4"},
        {"code": "requirement_without_check", "requirement": "B"},
        {"code": "requirement_without_check", "requirement": "D"},
        {"code": "requirement_without_plan", "requirement": "D"},
        {"code": "unknown_plan", "check": "c1", "plan": "px"},
        {"code": "unknown_requirement", "check": "c1", "requirement": "X"},
        {"code": "unknown_requirement", "plan": "p2", "requirement": "X"}]),
    (snapshot(["R", "r"], [("R", ["R"]), ("r", ["r"])], [("R", ["r", "R"], ["R", "r"])]), []),
    (snapshot([], [], []), []),
    (snapshot(["r", "r"], [], []), None),
])
def test_link_check(tmp_path, data, findings):
    expected = {"schema": "forge-change-check/1", "scope": "explicit_links_only", "completeness": "unknown",
                "results": "not_evaluated", "findings": findings}
    if findings is None:
        expected = {"status": "unknown", "reason": "duplicate_id"}
    for _ in range(2):
        run = subprocess.run([sys.executable, "-B", str(TOOL)], cwd=tmp_path, input=json.dumps(data).encode(),
                             capture_output=True, timeout=5)
        assert run.returncode == (2 if findings is None else 0), run.stderr
        assert run.stderr == b"" and json.loads(run.stdout) == expected
        assert not list(tmp_path.iterdir())
        for key in ("requirements", "plan", "checks"):
            data[key].reverse()
