# card: B11
"""Optional Next move advice on one task's supplied attempt history, oldest first.

An approach ID names one hypothesis and method. The history is reported evidence,
not a journal, a diagnosis or a reason to interrupt independent work.
"""
from change_snapshot import valid_id

MAX_ATTEMPTS = 32
DIAGNOSTICS = {
    "trace-input": "trace one recorded input to the first mismatch",
    "compare-reference": "look for one difference from a known-good example",
    "isolate-boundary": "compare the observations on either side of one boundary",
}


def _history(value):
    """Reject the whole history rather than joining failures across an unreadable row."""
    if not isinstance(value, dict) or not value.keys() <= {"attempts", "diagnostic"}:
        return None
    attempts = value.get("attempts")
    if not isinstance(attempts, list) or not 1 <= len(attempts) <= MAX_ATTEMPTS:
        return None
    seen = set()
    for row in attempts:
        if not isinstance(row, dict) or row.keys() != {"id", "symptom", "approach", "result"}:
            return None
        if not all(valid_id(row[key], max_length=60) for key in ("id", "symptom", "approach")):
            return None
        attempt_id = row["id"].casefold()
        if attempt_id in seen or row["result"] not in ("failed", "passed", "inconclusive"):
            return None
        seen.add(attempt_id)
    return attempts


def _repeat(attempts):
    # The latest pair is sufficient. A pass, an inconclusive result or a change breaks the streak.
    if len(attempts) < 2:
        return False
    previous, current = attempts[-2:]
    return (previous["result"] == current["result"] == "failed"
            and previous["symptom"] == current["symptom"]
            and previous["approach"] == current["approach"])


def analyze_stuck(value) -> dict:
    """Offer one bounded diagnostic only for distinct, consecutive failures of the same approach."""
    attempts = _history(value)
    if attempts is None:
        return {"status": "unknown", "review": [], "diagnostic": None}
    if not _repeat(attempts):
        return {"status": "no_repeat", "review": [], "diagnostic": None}

    # An untrusted command can look like an ID. Only a fixed, unused probe may be named.
    diagnostic = value.get("diagnostic")
    tried = {row["approach"].casefold() for row in attempts}
    if not valid_id(diagnostic, max_length=60) or diagnostic not in DIAGNOSTICS or diagnostic in tried:
        diagnostic = None
    review = [
        "same symptom and approach in the last two failed attempts; cause unknown",
        "find the first mismatch between the current observation and the expected result",
        "test one different hypothesis",
    ]
    if diagnostic:
        review[-1] += ": " + DIAGNOSTICS[diagnostic]
    review.append("verify with one narrow control differing in that factor; no hold on independent work")
    return {"status": "repeated_failure", "review": review, "diagnostic": diagnostic}
