# card: B11 (optional next-move supplement, not the held-card probe)
"""Read one caller-described fork. No lookup, experiment, decision, grant or change to work-list state."""
from change_snapshot import valid_id

REQUIRED = {"kind", "depends_on", "answer"}
FIELDS = REQUIRED | {"reversible", "changes_choice", "probe", "observation"}
MAX_MINUTES = 15


def _valid_probe(probe):
    return (isinstance(probe, dict) and probe.keys() == {"kind", "in_scope", "minutes", "if_yes", "if_no"}
            and probe["kind"] in ("read", "test", "simulation") and isinstance(probe["in_scope"], bool)
            and type(probe["minutes"]) is int and probe["minutes"] > 0
            and valid_id(probe["if_yes"], 60) and valid_id(probe["if_no"], 60))


def _valid_observation(item):
    fields = {"ref", "result", "limit"}
    if not isinstance(item, dict) or not fields <= item.keys() <= fields | {"level"}:
        return False
    # Caller label only: neither inferred from a fixture nor used as authority for the fork.
    if "level" in item:
        level = item["level"]
        if type(level) is not int or not 0 <= level <= 5:
            return False
    return (valid_id(item["ref"], 60) and item["result"] in ("yes", "no", "inconclusive")
            and item["limit"] in ("local", "fixture", "sample", "unknown"))


def _valid_fork(value):
    if not isinstance(value, dict) or not REQUIRED <= value.keys() <= FIELDS:
        return False
    return (value["kind"] in ("technical", "product", "release", "access")
            and valid_id(value["depends_on"], 60) and value["answer"] in ("known", "unknown")
            and all(isinstance(value[k], bool) for k in ("reversible", "changes_choice") if k in value)
            and ("probe" not in value or _valid_probe(value["probe"]))
            and ("observation" not in value or ("probe" in value and _valid_observation(value["observation"]))))


def _gap(fork):
    """A missing statement is not a negative answer; neither justifies a new experiment."""
    if "reversible" not in fork:
        return "Reversibility is unconfirmed."
    if "changes_choice" not in fork:
        return "It is unclear whether an answer would change the choice."
    probe = fork.get("probe")
    if not probe:
        return "No comparison was supplied."
    if not probe["in_scope"]:
        return "The probe is outside the stated scope."
    if probe["minutes"] > MAX_MINUTES:
        return f"The probe exceeds the {MAX_MINUTES}-minute limit."
    if probe["if_yes"] == probe["if_no"]:
        return "Both outcomes lead to the same option."
    return None


def _advice(fork):
    if fork["answer"] == "known":
        return ("known", "An answer was reported, not verified.",
                "Check the original source and its scope. This is not permission to act.")
    # Even a successful local test cannot settle an owner's decision.
    if fork["kind"] != "technical" or fork.get("reversible") is False:
        return ("ask_owner", "The unresolved choice needs an owner decision.",
                "Ask the owner about the named dependency only. Continue independent work.")
    if "observation" in fork:
        return ("reported", "The caller reported an observation, not proof.",
                "Review its limits before comparing options. It grants no permission.")
    if fork.get("reversible") and fork.get("changes_choice") is False:
        return ("reversible", "The answer would not change the choice.",
                "State the assumption and consider a reversible local step within existing permission.")
    gap = _gap(fork)
    if gap:
        return "unconfirmed", gap, "Keep this choice open and continue independent work."
    return ("spike", "The stated outcomes distinguish two technical options.",
            "Only if already permitted, consider one isolated probe. Stop at the limit and note any uncertainty.")


def analyze_fork(value):
    """Return bounded advisory data only. Labels are opaque, and reported observations never become a chosen option."""
    if _valid_fork(value):
        status, reason, next_step = _advice(value)
    else:
        status = "unknown"
        reason = "Missing fork context." if value is None else "Invalid or incomplete fork context."
        next_step = "Check the fork kind, dependency, answer state and optional details."
        value = {}
    return {"status": status, "reason": reason, "next_step": next_step,
            "kind": value.get("kind"), "depends_on": value.get("depends_on"),
            "spike": dict(value["probe"]) if status == "spike" else None,
            "reported": dict(value["observation"]) if "observation" in value else None}
