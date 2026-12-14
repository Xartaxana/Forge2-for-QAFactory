# card: B11
"""Expected from: Next move pilot, stuck hint: only fresh matching evidence warrants changing the diagnostic."""
from copy import deepcopy
from pathlib import Path
import sys

import pytest

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
from stuck_assist import analyze_stuck  # noqa: E402

A = {"id": "a1", "symptom": "private:timeout", "approach": "private-cache", "result": "failed"}
B, C = dict(A, id="a2"), dict(A, id="a3")
ALT = "trace-input"
FULL = [dict(A, id=str(i)) for i in range(32)]


@pytest.mark.parametrize("value,status,diagnostic", [
    ({"attempts": [A, B], "diagnostic": ALT}, "repeated_failure", ALT),
    ({"attempts": [A, A]}, "unknown", None),
    ({"attempts": [A, dict(B, id="A1")]}, "unknown", None),
    ({"attempts": [A, dict(B, approach="network")]}, "no_repeat", None),
    ({"attempts": [A, dict(B, symptom="bad-input")]}, "no_repeat", None),
    ({"attempts": [A, dict(B, result="passed"), C]}, "no_repeat", None),
    ({"attempts": [A, dict(B, result="inconclusive"), C]}, "no_repeat", None),
    ({"attempts": [A, B, dict(C, result="passed")]}, "no_repeat", None),
    ({"attempts": [dict(A, result="passed"), B, C]}, "repeated_failure", None),
    ({"attempts": [A], "diagnostic": ALT}, "no_repeat", None),
    ({"attempts": [dict(A, approach=ALT.upper()), B, C], "diagnostic": ALT}, "repeated_failure", None),
    ({"attempts": [A, B], "diagnostic": "shutdown"}, "repeated_failure", None),
    ({"attempts": [A, B], "diagnostic": ["private command"]}, "repeated_failure", None),
    ({"attempts": FULL}, "repeated_failure", None),
    ({"attempts": FULL + [C]}, "unknown", None),
    ({"attempts": []}, "unknown", None),
    (None, "unknown", None),
    ({"attempts": [A, dict(B, result="pending")]}, "unknown", None),
    ({"attempts": [A, dict(B, id="b" * 61)]}, "unknown", None),
    ({"attempts": [A, dict(B, symptom="private prose")]}, "unknown", None),
    ({"attempts": [A, dict(B, approach={})]}, "unknown", None),
    ({"attempts": [None, A, B]}, "unknown", None),
    ({"attempts": [A, B], "command": ALT}, "unknown", None),
])
def test_stuck_hint(value, status, diagnostic):
    original = deepcopy(value)
    result = analyze_stuck(value)
    assert value == original and "private" not in repr(result)
    assert result.keys() == {"status", "review", "diagnostic"}
    assert (result["status"], result["diagnostic"]) == (status, diagnostic)
    if status == "repeated_failure":
        review = " ".join(result["review"])
        assert all(term in review for term in ("expected", "different hypothesis", "narrow control", "cause unknown"))
    else:
        assert result["review"] == []
