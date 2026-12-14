# card: B13
"""Advisory comparison only: shape and explicit links, not meaning, approval or coverage."""
from change_snapshot import SnapshotError, parse_snapshot, run


def _classify(before, after):
    common = before.keys() & after.keys()
    return {
        "added": sorted(after.keys() - before.keys()),
        "removed": sorted(before.keys() - after.keys()),
        "changed": sorted(key for key in common if before[key] != after[key]),
        "unchanged": sorted(key for key in common if before[key] == after[key]),
    }


def _index(snapshot):
    requirements = {row["id"]: row for row in snapshot["requirements"]}
    invariants = {key: row for key, row in requirements.items() if row["invariant"]}
    checks = {row["id"]: {"text": row["text"], "requirements": set(row["requirements"]),
                          "plan": set(row["plan"])} for row in snapshot["checks"]}
    return requirements, invariants, checks


def _links(checks):
    return {(key, req) for key, row in checks.items() for req in row["requirements"]}


def _rewired(before, after):
    changes = []
    for key in sorted(before.keys() | after.keys()):
        old = before[key]["requirements"] if key in before else set()
        new = after[key]["requirements"] if key in after else set()
        if old != new:
            changes.append({"id": key, "added": sorted(new - old), "removed": sorted(old - new)})
    return changes


def _affected(delta, old, new):
    # Keep both ends: an edit that detached a check must not hide that check from review.
    reasons = {req: "requirement_" + kind for kind in ("added", "removed", "changed") for req in delta[kind]}
    return [{"id": key, "requirement": req, "reason": reasons[req],
             "linked_before": (key, req) in old, "linked_after": (key, req) in new}
            for key, req in sorted(old | new) if req in reasons]


def _unresolved(before, after, old, new):
    issues = []
    for key, req in sorted(old | new):
        if (key, req) in old and req not in before:
            issues.append({"id": key, "requirement": req, "side": "before", "reason": "unknown_requirement"})
        if (key, req) in new and req not in after:
            reason = "stale_requirement" if req in before else "unknown_requirement"
            issues.append({"id": key, "requirement": req, "side": "after", "reason": reason})
    return issues


def _unverified(delta, old, new):
    linked_before = {req for _, req in old}
    linked_after = {req for _, req in new}
    review = set(delta["added"] + delta["changed"]) | (set(delta["unchanged"]) & linked_before)
    gaps = {req: "no_linked_check_after" for req in review - linked_after}
    for req in set(delta["removed"]) - linked_before:
        gaps[req] = "no_linked_check_before"
    return [{"requirement": req, "reason": gaps[req]} for req in sorted(gaps)]


def analyze(value):
    """python -B forge/tools/change_delta.py < delta.json
    Supply an object with before and after forge-change/1 snapshots on stdin (UTF-8, max 1 MiB).
    Compare by ID and exact text, including invariant flags. Check links are sets.
    Only direct requirement links suggest affected checks. No plan traversal or coverage judgment.
    Exit 0: compared, even with review items. Exit 2: unknown; correct the input and rerun."""
    if value is None:
        raise SnapshotError("missing_input")
    if not isinstance(value, dict):
        raise SnapshotError("invalid_delta")
    if not {"before", "after"} <= value.keys():
        raise SnapshotError("missing_input")
    if len(value) != 2:
        raise SnapshotError("invalid_delta")
    before, old_inv, old_checks = _index(parse_snapshot(value["before"]))
    after, new_inv, new_checks = _index(parse_snapshot(value["after"]))
    delta = _classify(before, after)
    old, new = _links(old_checks), _links(new_checks)
    return {
        "schema": "forge-change-delta/1", "status": "compared", "scope": "requirements_and_direct_check_links",
        "requirements": delta, "invariants": _classify(old_inv, new_inv),
        "check_changes": _classify(old_checks, new_checks), "link_changes": _rewired(old_checks, new_checks),
        "affected_checks": _affected(delta, old, new), "unresolved_refs": _unresolved(before, after, old, new),
        "unverified": _unverified(delta, old, new),
    }


if __name__ == "__main__":
    raise SystemExit(run(analyze))
