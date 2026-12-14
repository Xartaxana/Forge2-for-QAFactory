# card: B11 (optional next-move supplement, not a work-list writer)
"""Expected from: adaptive workflow pilot, fork assistance; CLAUDE one experiment, COORDINATOR owner questions."""
from copy import deepcopy
from pathlib import Path
import sys

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
from fork_assist import analyze_fork  # noqa: E402

FORK = {"kind": "technical", "depends_on": "AC-1", "answer": "unknown"}
PROBE = {"kind": "test", "in_scope": True, "minutes": 5, "if_yes": "A", "if_no": "B"}
OPEN = dict(FORK, reversible=True, changes_choice=True, probe=PROBE)
OBS = {"ref": "E-1", "result": "yes", "limit": "fixture"}


# Same declared experiment, different authority, impact, scope and evidence. No answer is inferred from a test.
@pytest.mark.parametrize("data,status", [
    (dict(OPEN, kind="release", observation=OBS), "ask_owner"),
    (dict(OPEN, kind="product"), "ask_owner"),
    (dict(OPEN, kind="access"), "ask_owner"),
    (dict(OPEN, reversible=False), "ask_owner"),
    (dict(OPEN, answer="known"), "known"),
    (dict(OPEN, kind="release", answer="known"), "known"),
    (dict(OPEN, observation=OBS), "reported"),
    (dict(OPEN, observation=dict(OBS, level=0)), "reported"),
    (dict(OPEN, observation=dict(OBS, level=3)), "reported"),
    (dict(OPEN, kind="release", observation=dict(OBS, level=5)), "ask_owner"),
    (dict(OPEN, observation=dict(OBS, level=True)), "unknown"),
    (dict(OPEN, observation=dict(OBS, level=3.0)), "unknown"),
    (dict(OPEN, observation=dict(OBS, level=-1)), "unknown"),
    (dict(OPEN, observation=dict(OBS, level=6)), "unknown"),
    (dict(OPEN, observation=dict(OBS, result="inconclusive", limit="unknown")), "reported"),
    (OPEN, "spike"),
    (dict(OPEN, probe=dict(PROBE, kind="read", minutes=1)), "spike"),
    (dict(OPEN, probe=dict(PROBE, kind="simulation", minutes=15)), "spike"),
    (dict(OPEN, changes_choice=False), "reversible"),
    (dict(FORK, changes_choice=True, probe=PROBE), "unconfirmed"),
    (dict(FORK, reversible=True, probe=PROBE), "unconfirmed"),
    (dict(FORK, reversible=True, changes_choice=True), "unconfirmed"),
    (dict(OPEN, probe=dict(PROBE, minutes=0)), "unknown"),
    (dict(OPEN, probe=dict(PROBE, minutes=16)), "unconfirmed"),
    (dict(OPEN, probe=dict(PROBE, if_yes="B")), "unconfirmed"),
    (dict(OPEN, probe=dict(PROBE, in_scope=False)), "unconfirmed"),
    (dict(OPEN, probe=dict(PROBE, minutes=True)), "unknown"),
    (dict(OPEN, probe=dict(PROBE, kind="shell")), "unknown"),
    (dict(OPEN, probe=dict(PROBE, command="private text")), "unknown"),
    (dict(OPEN, probe=dict(PROBE, in_scope=1)), "unknown"),
    (dict(OPEN, observation=dict(OBS, limit="")), "unknown"),
    (dict(FORK, observation=OBS), "unknown"),
    (dict(OPEN, changes_choice=1), "unknown"),
    (dict(OPEN, depends_on="x" * 60), "spike"),
    (dict(OPEN, depends_on="x" * 61), "unknown"),
    (dict(OPEN, depends_on="private text"), "unknown"),
    (dict(OPEN, kind=[]), "unknown"),
    (dict(OPEN, extra=True), "unknown"),
    ({"kind": "technical"}, "unknown"),
    (None, "unknown"),
])
def test_fork(data, status):
    before = deepcopy(data)
    hint = analyze_fork(data)
    assert data == before
    assert hint["status"] == status and hint["reason"] and hint["next_step"]
    assert hint["spike"] == (data["probe"] if status == "spike" else None)
    valid = data if status != "unknown" else {}
    assert hint["depends_on"] == valid.get("depends_on") and hint["kind"] == valid.get("kind")
    assert hint["reported"] == valid.get("observation")
    assert "private text" not in str(hint)
    if status == "ask_owner":
        assert "owner" in hint["next_step"] and "independent" in hint["next_step"]
    if status in ("reported", "known"):
        assert "reported" in hint["reason"] and "permission" in hint["next_step"]
