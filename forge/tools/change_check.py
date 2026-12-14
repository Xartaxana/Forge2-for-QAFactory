# card: B13
"""Optional structural cross-check. Only identifiers and declared edges matter, not row prose."""
from change_snapshot import parse_snapshot, run


def links(findings, source, row, target, known):
    """Keep dangling edges distinct from an explicitly empty list."""
    refs = row["requirements" if target == "requirement" else "plan"]
    if not refs:
        findings.append({"code": f"{source}_without_{target}", source: row["id"]})
    valid = set()
    for ref in refs:
        if ref in known:
            valid.add(ref)
        else:
            findings.append({"code": f"unknown_{target}", source: row["id"], target: ref})
    return valid


def mismatches(check, requirements, plans, planned_by, plan_requirements):
    # Reverse links avoid repeatedly expanding a large plan for each check.
    for req in requirements:
        if planned_by[req].isdisjoint(plans):
            yield {"code": "check_requirement_not_planned", "check": check, "requirement": req}
    for plan in plans:
        planned = plan_requirements[plan]
        if requirements and planned and requirements.isdisjoint(planned):
            yield {"code": "check_plan_mismatch", "check": check, "plan": plan}


def analyze(value):
    """python -B forge/tools/change_check.py < snapshot.json
    Read one forge-change/1 snapshot. Report explicit link gaps only, never completeness
    or test results. Exit 0 includes findings; exit 2 means the input could not be used.
    """
    snapshot = parse_snapshot(value)
    findings = []
    planned_by = {row["id"]: set() for row in snapshot["requirements"]}
    plan_requirements = {}
    for row in snapshot["plan"]:
        plan = row["id"]
        plan_requirements[plan] = links(findings, "plan", row, "requirement", planned_by)
        for req in plan_requirements[plan]:
            planned_by[req].add(plan)

    checked_requirements, checked_plans = set(), set()
    for row in snapshot["checks"]:
        requirements = links(findings, "check", row, "requirement", planned_by)
        plans = links(findings, "check", row, "plan", plan_requirements)
        checked_requirements.update(requirements)
        checked_plans.update(plans)
        findings.extend(mismatches(row["id"], requirements, plans, planned_by, plan_requirements))

    for req, plans in planned_by.items():
        if not plans:
            findings.append({"code": "requirement_without_plan", "requirement": req})
        if req not in checked_requirements:
            findings.append({"code": "requirement_without_check", "requirement": req})
    for plan in plan_requirements.keys() - checked_plans:
        findings.append({"code": "plan_without_check", "plan": plan})

    findings.sort(key=lambda f: (f["code"], f.get("requirement", ""), f.get("plan", ""), f.get("check", "")))
    return {"schema": "forge-change-check/1", "scope": "explicit_links_only", "completeness": "unknown",
            "results": "not_evaluated", "findings": findings}


if __name__ == "__main__":
    raise SystemExit(run(analyze))
