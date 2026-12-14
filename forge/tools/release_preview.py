# card: B11
"""What-if membership of the work list's open release marks. No writer or release operation."""
import json


def label(value):
    """Keep titles, tag names, Git diagnostics and rejected arguments short and on one printable line."""
    if not isinstance(value, str):
        return None
    head = value if len(value) <= 96 else value[:93] + "..."
    return "".join(ch if ch.isprintable() else "?" for ch in head)


def item(record, rank, proposal):
    return {"id": record["id"], "rank": rank, "title": label(record.get("title_ru")),
            "state": record["state"], "priority": record.get("priority"),
            "current_release": record.get("release"), "proposal": proposal}


def project(index, ranks, current, args):
    """All output follows the one global queue rank, never flag order, urgency or set iteration."""
    include, exclude, now = set(args.include), set(args.exclude), set(args.now)
    requested = include | exclude | now
    for rid in sorted(requested):
        if rid not in index:
            raise ValueError("unknown worklist id %r" % label(rid))
        if rid not in ranks:
            raise ValueError("%s is closed or outside the work queue" % rid)
        if rid in include and rid in exclude:
            raise ValueError("%s: choose either --include or --exclude" % rid)
    proposed = (current | include) - exclude
    proposals = dict.fromkeys(include, "include")
    proposals.update(dict.fromkeys(exclude, "exclude"))

    def ordered(ids):
        return [rid for rid in ranks if rid in ids]

    # Neither a milestone named 'release' nor a plan reference is a mark or a dependency edge.
    return {"schema": "worklist-release-preview/1", "authorizes_release": False, "decision_authority": "owner",
            "current": ordered(current), "proposed": ordered(proposed),
            "added": ordered(proposed - current), "removed": ordered(current - proposed), "now": ordered(now),
            "items": [item(index[rid], ranks[rid], proposals.get(rid)) for rid in ordered(current | requested)],
            "dependencies": "unknown", "readiness": "unknown"}


def render(report):
    def ids(key):
        return ", ".join(report[key]) or "none"

    lines = ["Read-only release preview; the owner decides. No release authorization.",
             "Current open marks (%d): %s" % (len(report["current"]), ids("current")),
             "Proposed (%d): %s" % (len(report["proposed"]), ids("proposed")),
             "Added: %s | Removed: %s" % (ids("added"), ids("removed")),
             "Now (urgency only, no change to marks or queue): %s" % ids("now")]
    if report["release_error"]:
        lines.append("Current passed marks: unknown (local tags unavailable)")
    elif report["newest_tag"]:
        lines.append("Current passed marks (%s): %s%s" % (report["newest_tag"], ids("current_passed"),
                                                         " (ask the owner)" if report["current_passed"] else ""))
    else:
        lines.append("Current passed marks: none (no local v* tag)")
    lines.append("Dependencies: unknown from worklist marks. Readiness not assessed.")
    for card in report["items"]:
        mark = "%s:%s" % (card["current_by"], card["current_release"]) if card["current_release"] else "unmarked"
        lines.append("#%s %s %s %s | current=%s | proposal=%s%s" % (
            card["rank"], card["id"], card["state"], card["priority"] or "-", mark, card["proposal"] or "unchanged",
            " | title=" + json.dumps(card["title"], ensure_ascii=False) if card["title"] else ""))
    return "\n".join(lines)
