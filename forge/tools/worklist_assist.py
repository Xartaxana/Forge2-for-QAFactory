# card: B11
"""Explicit context for the optional Next move hint; no execution or authority."""
from collections import Counter
from io import BytesIO

import ratchets
from change_snapshot import SnapshotError, read_json, valid_id

SCHEMA = "worklist-assistance/1"
LIMIT = 16 * 1024
PARTS = {"fork", "stuck"}


def unknown(reason):
    return {"status": "unknown", "reason": reason, "authorizes_action": False}


def supplied(lines, visible_ids, patterns):
    from review_packet import token
    if not lines or None in lines:
        return unknown("missing or unreadable assistance input")
    text = "\n".join(lines)
    obj = read_json(BytesIO(text.encode("utf-8")), max_bytes=LIMIT, max_fields=8)
    if not isinstance(obj, dict) or obj.get("schema") != SCHEMA or set(obj) - (PARTS | {"schema", "card"}):
        return unknown("unsupported assistance envelope")
    card = obj.get("card")
    if not valid_id(card, 60) or card not in visible_ids:
        return unknown("select an exact card ID in the current view")
    if not PARTS.intersection(obj):
        return unknown("no fork or stuck context was supplied")
    if any(token(s, patterns) for s in input_strings(obj)):
        return unknown("remove credential-like context before requesting assistance")
    return obj


def input_strings(value):
    """Inspect decoded strings, including escaped metadata, without echoing any rejects."""
    if isinstance(value, str):
        yield value
    elif isinstance(value, dict):
        for member in value.values():
            yield from input_strings(member)
    elif isinstance(value, list):
        for member in value:
            yield from input_strings(member)


def read_assistance(view, records):
    # Only the opted-in CLI imports this reader. The configured token table comes
    # from Forge, not the --root caller or the submitted JSON.
    from review_packet import scanner
    try:
        lines, _ = scanner.HIO.read_input("lines", max_bytes=LIMIT, deadline_s=2)
        # A non-strict worklist view can contain duplicate IDs, including
        # records hidden by a filter. They cannot bind assistance uniquely.
        counts = Counter(rec["id"] for rec in records if isinstance(rec["id"], str))
        visible = {card["id"] for group in view.get("groups", []) for card in group["records"]
                   if counts[card["id"]] == 1}
        patterns = [row["rx"] for row in scanner.load_table(ratchets.ROOT) if row["kind"] == "token_regex"]
        obj = supplied(lines, visible, patterns)
    except SnapshotError:
        return unknown("invalid bounded assistance JSON")
    except scanner.Cannot:
        return unknown("assistance credential guard unavailable")
    return decide(obj)


def decide(obj):
    if obj.get("status") == "unknown":
        return obj
    result = {"status": "advisory", "card": obj["card"], "authorizes_action": False}
    if "fork" in obj:
        from fork_assist import analyze_fork
        result["fork"] = analyze_fork(obj["fork"])
    if "stuck" in obj:
        from stuck_assist import analyze_stuck
        result["stuck"] = analyze_stuck(obj["stuck"])
    return result


def print_assistance(out):
    if out["status"] == "unknown":
        print("Focused assistance (unknown): " + out["reason"])
        return
    print("Focused assistance for %s (advisory, no action authorized):" % out["card"])
    if "fork" in out:
        print_fork(out["fork"])
    if "stuck" in out:
        print_stuck(out["stuck"])


def print_fork(fork):
    print("  Decision fork: %s. %s" % (fork["status"], fork["reason"]))
    if dependency := fork["depends_on"]:
        print("  Affected part: %s." % dependency)
    print("  " + fork["next_step"])
    if spike := fork["spike"]:
        print("  Spike proposal: %s, up to %d min; yes → %s, no → %s. Not executed." %
              (spike["kind"], spike["minutes"], spike["if_yes"], spike["if_no"]))
    if reported := fork["reported"]:
        print("  Caller-reported: %s (%s; limit %s). Not verified." %
              (reported["ref"], reported["result"], reported["limit"]))
        if "level" in reported:
            print("  Reported evidence level: %d/5 (not independently assigned)." % reported["level"])


def print_stuck(stuck):
    print("  Repeated-attempt check: %s." % stuck["status"])
    for step in stuck["review"]:
        print("  " + step)
    if stuck["diagnostic"]:
        print("  Diagnostic proposal: %s. Not executed." % stuck["diagnostic"])
