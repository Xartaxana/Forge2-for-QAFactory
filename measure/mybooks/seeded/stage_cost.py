# card: A27
"""Time and price per stage of one story run (part D section 6, "Row 9 per stage"). arm.py recount gives the whole run only.

python -B measure/mybooks/seeded/stage_cost.py --prepared <arm dir>   (run after recount; a hand-started trial has no run.json)
A stage's time runs from its stage_start row to its closing gate row. Its price is that of the subagent transcripts whose
user messages name a brief of it. The leading agent is the chat session's own calls; subagents naming no brief have a row
of their own, and the stage rows are then lower bounds. What cannot be split is `unmeasured: <why>`, never a smaller
number. Exit 0 printed (split or not), 2 the arm dir is not a prepared one."""
import argparse
import datetime
import importlib
import os
import re
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tools"))
arm, price = (importlib.import_module(name) for name in ("arm", "price"))

LEADER, UNNAMED = "the leading agent", "subagents naming no brief"
BRIEF = re.compile(r"briefs/+\d+-([^/\s]+?)\.md")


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
        if not isinstance(kind, str):
            raise Unmeasured("a row of stages.jsonl with no `kind`")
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


def calls_of(path):
    """The calls of one transcript; beside a why they are partial and never priced."""
    calls, why = arm.transcript_calls([path])
    if why:
        raise Unmeasured(why)
    return calls


def calls_by_owner(stages, transcripts):
    """({stage, LEADER or UNNAMED: calls}, the subagents whose calls went to UNNAMED) of
    [(a subagent's user text, or None for a chat session, calls)]."""
    owned, named_once, unnamed = {name: {} for name in [*stages, LEADER, UNNAMED]}, set(), 0
    for said, calls in transcripts:
        named = [] if said is None else sorted(set(BRIEF.findall(said.replace("\\", "/"))))
        for stage in named:
            if stage not in stages:
                raise Unmeasured("a brief of stage %s, which has no stage_start row" % stage)
        if len(named) > 1:
            raise Unmeasured("one transcript names briefs of %s" % " and ".join(named))
        owner = named[0] if named else LEADER if said is None else UNNAMED
        unnamed += owner == UNNAMED and bool(calls)
        for key, (model, usage) in calls.items():  # one row's copies merge as the whole run's do
            why = arm.keep_call(owned[owner], key, model, usage)
            if why:
                raise Unmeasured("%s: %s" % (owner, why))
        named_once.update(named)
    for stage in stages:
        if stage not in named_once:  # its cost would hide in another row
            raise Unmeasured("no subagent transcript names a brief of stage %s" % stage)
    return owned, unnamed


def price_of(name, calls, at):
    """(price, currency) of one row's calls, summed as arm.session_money does (which gives only the whole)."""
    tokens = {}
    for model, u in calls.values():
        t = arm.counts_of(u)
        arm.add_tokens(tokens, {price.bucket(model, u.get("speed"), t["in"] + t["cache_read"] + t["cache_write"] + t["cache_write_1h"]): t})
    got = price.compute(tokens, None, at)
    if "currency" not in got:
        raise Unmeasured("%s: %s" % (name, got["price"].removeprefix("unmeasured: ")))
    return got["price"], got["currency"]


def split(rows, transcripts, whole, at):
    """The text of the table, or `unmeasured: <why>`; `whole` is the price `recount` gives, the sum the rows must reach."""
    try:
        seconds = stage_times(rows)
        owned, unnamed = calls_by_owner(list(seconds), transcripts)
        priced = {name: price_of(name, calls, at) for name, calls in owned.items() if calls or name != UNNAMED}
        if type(whole) not in (int, float):
            raise Unmeasured("no price of the whole run: %s" % whole)
        total = sum(p for p, _ in priced.values())
        if abs(total - whole) > 1e-6:
            raise Unmeasured("the rows sum to %.6f, recount says %.6f (run recount again)" % (total, whole))
    except (Unmeasured, price.ratchets.Refuse) as exc:
        return "unmeasured: %s" % exc
    lines = ["%s: %.1f s, %.6f %s" % (name, seconds[name], *priced[name]) for name in seconds]
    lines += ["%s: %.6f %s" % (name, *priced[name]) for name in (LEADER, UNNAMED) if name in priced]
    lines.append("total: %.6f %s" % (total, priced[LEADER][1]))
    if unnamed:
        lines.append("subagent transcripts naming no brief: %d; the stage rows are lower bounds" % unnamed)
    return "\n".join(lines)


def user_text(path):
    """The text of every user message (a later one can hand a worker another brief); a tool result is not what was said."""
    said = []
    for line in path.read_text(encoding="utf-8", errors="replace").split("\n"):
        message = (arm.doc_of(line) or {}).get("message")
        if not (isinstance(message, dict) and message.get("role") == "user"):
            continue
        content = message.get("content")
        blocks = content if isinstance(content, list) else [{"type": "text", "text": content}]
        said += [b["text"] for b in blocks if isinstance(b, dict) and b.get("type") == "text" and isinstance(b.get("text"), str)]
    return "\n".join(said)


def request_rows(work):
    files = sorted(Path(work, arm.PKG, "free").glob("*/stages.jsonl"))
    if len(files) != 1:
        raise Unmeasured("no stages.jsonl" if not files else "%d requests in one run" % len(files))
    return [arm.doc_of(l) or {} for l in files[0].read_text(encoding="utf-8", errors="replace").split("\n") if l.strip()]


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
        transcripts = [(user_text(f) if "subagents" in f.parts else None, calls_of(f)) for f in arm.transcripts(work)]
    except (Unmeasured, arm.Unreadable, arm.Refuse, price.ratchets.Refuse) as exc:
        return "unmeasured: %s" % exc
    whole = money.get("price") if isinstance(money, dict) else None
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
