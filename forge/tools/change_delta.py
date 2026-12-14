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


def _compare(base, proposal):
    before, old_inv, old_checks = base
    after, new_inv, new_checks = proposal
    delta = _classify(before, after)
    old, new = _links(old_checks), _links(new_checks)
    return {
        "schema": "forge-change-delta/1", "status": "compared", "scope": "requirements_and_direct_check_links",
        "requirements": delta, "invariants": _classify(old_inv, new_inv),
        "check_changes": _classify(old_checks, new_checks), "link_changes": _rewired(old_checks, new_checks),
        "affected_checks": _affected(delta, old, new), "unresolved_refs": _unresolved(before, after, old, new),
        "unverified": _unverified(delta, old, new),
    }


def _edits(changes):
    return set(changes["added"] + changes["changed"] + changes["removed"])


def _footprint(delta, links):
    requirements = _edits(delta["requirements"])
    checks = _edits(delta["check_changes"])
    # Only this side and its base count. A link added solely by the other
    # proposal cannot establish that this side touched its endpoint.
    touched = requirements | {req for key, req in links if key in checks}
    return requirements, checks, touched


def _impacted_checks(delta, edits):
    # A and B may be edited independently but assessed by the same unchanged
    # check. Stop at this direct edge: do not expand it into sibling requirements.
    return edits | {row["id"] for row in delta["affected_checks"]}


def _parallel(base, left, right):
    old_links = _links(base[2])
    left_links = old_links | _links(left[2])
    right_links = old_links | _links(right[2])
    a, b = _compare(base, left), _compare(base, right)
    a_req, a_check, a_all = _footprint(a, left_links)
    b_req, b_check, b_all = _footprint(b, right_links)
    direct, shared, checks = a_req & b_req, a_all & b_all, a_check & b_check
    impacted = _impacted_checks(a, a_check) & _impacted_checks(b, b_check)
    revisit = impacted | {key for key, req in left_links | right_links if req in shared}
    return {
        "schema": "forge-change-overlap/1", "status": "compared", "advisory": True,
        "base_verified": False, "coverage_verified": False, "left": a, "right": b,
        "overlap": {"requirements": sorted(direct), "checks": sorted(checks),
                    "via_checks": sorted(shared - direct),
                    "via_requirements": sorted(impacted - checks)},
        "recheck": sorted(revisit),
    }


def analyze(value):
    """python -B forge/tools/change_delta.py < delta.json
    Supply forge-change/1 snapshots on stdin (UTF-8, max 1 MiB) as {before, after}
    or {base, left, right} to compare two proposals against one declared base.
    Compare by ID and exact text, including invariant flags. Check links are sets.
    Parallel review lists IDs edited on both sides, shared requirements reached
    via edited checks, and shared checks reached via edited requirements.
    Revisit the listed checks, including removed checks. Even identical
    edits overlap. No Git ancestry, plan traversal, coverage, merge or blocking verdict.
    Exit 0: compared, even with review items. Exit 2: unknown; correct the input and rerun."""
    if value is None:
        raise SnapshotError("missing_input")
    if not isinstance(value, dict):
        raise SnapshotError("invalid_delta")
    if value.keys() == {"base", "left", "right"}:
        return _parallel(*(_index(parse_snapshot(value[k])) for k in ("base", "left", "right")))
    if not {"before", "after"} <= value.keys():
        raise SnapshotError("missing_input")
    if len(value) != 2:
        raise SnapshotError("invalid_delta")
    return _compare(_index(parse_snapshot(value["before"])), _index(parse_snapshot(value["after"])))


if __name__ == "__main__":
    raise SystemExit(run(analyze))
