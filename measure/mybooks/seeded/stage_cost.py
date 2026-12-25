# card: A27
"""Time and price per stage of one story run (part D section 6, "Row 9 per stage"). arm.py recount gives the whole run only.

python -B measure/mybooks/seeded/stage_cost.py --prepared <arm dir>   (run after recount; a hand-started trial has no run.json)
A stage's time runs from its stage_start row to its closing gate row. Its price is that of the subagent transcripts whose
first message names a brief of it; what is left is the leading agent. What cannot be split is `unmeasured: <why>`, never
a smaller number. Exit 0 printed (split or not), 2 the arm dir is not a prepared one."""
import argparse
import datetime
import importlib
import os
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools"))
arm, price = (importlib.import_module(name) for name in ("arm", "price"))

LEADER = "the leading agent"
# every `kind` the factory writes into stages.jsonl (factory/tools/free, journal.StateKinds); another one may be a step
# this split does not know how to count
ROW_KINDS = ("start", "stage_start", "gate", "gate_return", "debt", "knowledge_dropped", "knowledge_written", "knowledge_staled",
             "knowledge_not_written", "save_note", "saved", "doubted", "carried", "unattended", "ceiling",
             "running", "resumed", "waiting", "done", "dead_end", "stopped")


class Unmeasured(Exception):
    pass


def when(row):
    try:
        at = datetime.datetime.fromisoformat(row["at"])
    except (KeyError, TypeError, ValueError):
        at = None
    if at is None or at.tzinfo is None:
        raise Unmeasured("a %s row with no `at`" % row.get("kind"))
    return at


def stage_times(rows):
    """{stage: seconds}; the groups of a stage are summed, a gate_return row does not close it."""
    open_at, seconds = {}, {}
    for row in rows:
        kind, stage = row.get("kind"), row.get("stage")
        if kind not in ROW_KINDS:
            raise Unmeasured("unknown row kind %r" % (kind,))
        if kind not in ("stage_start", "gate"):
            continue
        if not (isinstance(stage, str) and stage):
            raise Unmeasured("a %s row with no `stage`" % kind)
        key, at = (stage, str(row.get("group"))), when(row)
        if kind == "stage_start":
            open_at.setdefault(key, at)
            seconds.setdefault(stage, 0.0)
        elif key in open_at:
            seconds[stage] += (at - open_at.pop(key)).total_seconds()
        else:
            raise Unmeasured("a gate row of %s with no stage_start" % stage)
    if open_at:
        raise Unmeasured("stage %s has no closing gate row" % next(iter(open_at))[0])
    if not seconds:
        raise Unmeasured("no stage_start row")
    return seconds


def calls_by_owner(stages, transcripts):
    """{stage or LEADER: calls} of [(a subagent's first message, or "" for a chat session, calls)]."""
    owned, named_once = {name: {} for name in [*stages, LEADER]}, set()
    for first, calls in transcripts:
        text = first.replace("\\", "/")
        named = [s for s in stages if re.search(r"briefs/+\d+-%s\.md" % re.escape(s), text)]
        if len(named) > 1:
            raise Unmeasured("one transcript names briefs of %s" % " and ".join(named))
        owned[named[0] if named else LEADER].update(calls)
        named_once.update(named)
    for stage in stages:
        if stage not in named_once:  # its cost would hide in the leader's row
            raise Unmeasured("no subagent transcript names a brief of stage %s" % stage)
    return owned


def price_of(name, calls, at):
    """(price, currency) of one row's calls, the token mapping of arm.session_money (which gives only the whole)."""
    tokens = {}
    for model, u in calls.values():
        made = u.get("cache_creation") if isinstance(u.get("cache_creation"), dict) else {}
        t = dict(zip(price.KINDS, (u.get("input_tokens"), u.get("output_tokens"), u.get("cache_read_input_tokens"),
                                   made.get("ephemeral_5m_input_tokens"), made.get("ephemeral_1h_input_tokens"))))
        if any(type(v) is not int for v in t.values()):
            raise Unmeasured("a usage of %s lacks a token count" % model)
        arm.add_tokens(tokens, {price.bucket(model, u.get("speed"), t["in"] + t["cache_read"] + t["cache_write"] + t["cache_write_1h"]): t})
    got = price.compute(tokens, None, at)
    if "currency" not in got:
        raise Unmeasured("%s: %s" % (name, got["price"].removeprefix("unmeasured: ")))
    return got["price"], got["currency"]


def split(rows, transcripts, whole, at):
    """The text of the table, or `unmeasured: <why>`; `whole` is the price `recount` gives, the sum the rows must reach."""
    try:
        seconds = stage_times(rows)
        priced = {name: price_of(name, calls, at) for name, calls in calls_by_owner(list(seconds), transcripts).items()}
        if type(whole) not in (int, float):
            raise Unmeasured("no price of the whole run: %s" % whole)
        total = sum(p for p, _ in priced.values())
        if abs(total - whole) > 1e-6:
            raise Unmeasured("the rows sum to %.6f, recount says %.6f (run recount again)" % (total, whole))
    except (Unmeasured, price.ratchets.Refuse) as exc:
        return "unmeasured: %s" % exc
    lines = ["%s: %.1f s, %.6f %s" % (name, seconds[name], *priced[name]) for name in seconds]
    lines.append("%s: %.6f %s" % (LEADER, *priced[LEADER]))
    lines.append("total: %.6f %s" % (total, priced[LEADER][1]))
    return "\n".join(lines)


def first_message(path):
    for line in path.read_text(encoding="utf-8", errors="replace").splitlines():
        message = (arm.doc_of(line) or {}).get("message")
        if isinstance(message, dict) and message.get("role") == "user":
            return "\n".join(arm.leaves(message.get("content")))
    return ""


def request_rows(work):
    files = sorted(Path(work, arm.PKG, "free").glob("*/stages.jsonl"))
    if len(files) != 1:
        raise Unmeasured("no stages.jsonl" if not files else "%d requests in one run" % len(files))
    return [arm.doc_of(l) or {} for l in files[0].read_text(encoding="utf-8", errors="replace").splitlines() if l.strip()]


def measured(arm_dir, work):
    """The split of a prepared arm dir. With no run.json (a trial started by hand) the whole is what recount would price."""
    try:
        rows = request_rows(work)
        path = os.path.join(arm_dir, "run.json")
        if os.path.isfile(path):
            run = arm.read_strict(path)
            money, at = run.get("money"), str(run.get("start"))[:10]
        else:
            at = when(rows[0] if rows else {}).date().isoformat()
            money = arm.session_money(work, at, [])
    except (Unmeasured, arm.Unreadable) as exc:
        return "unmeasured: %s" % exc
    whole = money.get("price") if isinstance(money, dict) else None
    transcripts = [(first_message(f) if "subagents" in f.parts else "", arm.transcript_calls([f])) for f in arm.transcripts(work)]
    return split(rows, transcripts, whole, at)


def main(argv):
    p = argparse.ArgumentParser(prog="stage_cost.py")
    p.add_argument("--prepared", required=True)
    a = p.parse_args(argv)
    try:
        work = arm.prepared_record(a.prepared)["work"]
    except arm.Refuse as exc:
        print("refused: %s" % exc)
        return 2
    print(measured(a.prepared, work))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
