# card: A27
"""Time and price per stage of one story run (part D section 6, "Row 9 per stage"). arm.py recount gives the whole run only.

python -B measure/mybooks/seeded/stage_cost.py --prepared <arm dir>   (run after recount; a hand-started trial has no run.json)
--briefs prints instead a line a hand-out (one stage_start row), its figures from the lines of its transcripts that follow
the message naming its brief (L-698CWD); what cannot be placed is `unmeasured: <why>` in that figure's place.
A stage's time runs from its stage_start row to its closing gate row. Its price is that of the subagent transcripts whose
user messages name a brief of it. The leading agent is the chat session's own calls; subagents naming no brief have a row
of their own, and the stage rows are then lower bounds. What cannot be split is `unmeasured: <why>`, never a smaller
number. Exit 0 printed (split or not), 2 the arm dir is not a prepared one."""
import argparse
import collections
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
HANDOUT = re.compile(r"briefs/+(\d+-[^/\s]+?\.md)")
Part = collections.namedtuple("Part", "name text")  # some lines of one transcript, read by arm.transcript_calls as a file
Part.read_text = lambda self, **_: self.text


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


def said_in(line):
    """The texts of one transcript line that is a user message; a tool result is not what was said."""
    message = (arm.doc_of(line) or {}).get("message")
    if not (isinstance(message, dict) and message.get("role") == "user"):
        return []
    content = message.get("content")
    blocks = content if isinstance(content, list) else [{"type": "text", "text": content}]
    return [b["text"] for b in blocks if isinstance(b, dict) and b.get("type") == "text" and isinstance(b.get("text"), str)]


def lines_of(path):
    return path.read_text(encoding="utf-8", errors="replace").split("\n")


def user_text(path):
    """The text of every user message (a later one can hand a worker another brief)."""
    return "\n".join(text for line in lines_of(path) for text in said_in(line))


def cut(path, briefs):
    """[(brief, lines)] of one transcript, split at a user message naming a brief not named before; brief None: the lines
    before the first such message, or after one naming several new briefs at once."""
    parts, named = [(None, [])], set()
    for line in lines_of(path):
        text = "\n".join(said_in(line)).replace("\\", "/")
        new = [n for n in dict.fromkeys(HANDOUT.findall(text)) if n in briefs and n not in named]
        if new:
            named.update(new)
            parts.append((new[0] if len(new) == 1 else None, []))
        parts[-1][1].append(line)
    return parts


def calls_by_brief(files, briefs):
    """{(stage, brief or None): calls}; a message met twice stays with the brief it was first met under."""
    under, home = {}, {}
    for path in files:
        named = set(BRIEF.findall(user_text(path).replace("\\", "/"))) if "subagents" in path.parts else set()
        if not named:
            continue
        stage = named.pop()  # calls_by_owner has refused a transcript of two stages
        for brief, lines in cut(path, briefs):
            for key, (model, usage) in calls_of(Part(path.name, "\n".join(lines))).items():
                owner = home.setdefault((stage, key), brief)
                why = arm.keep_call(under.setdefault((stage, owner), {}), key, model, usage)
                if why:
                    raise Unmeasured("%s: %s" % (stage, why))
    return under


def seconds_of(rows, i):
    """A hand-out runs to the next hand-out, gate or wait of its own stage and group, or the end of the request."""
    start = rows[i]
    try:
        for r in rows[i + 1:]:
            own = r.get("stage") == start.get("stage") and r.get("group") == start.get("group")
            if r.get("kind") in ("done", "stopped") or own and r.get("kind") in ("stage_start", "gate", "waiting"):
                return "%.1f s" % (when(r) - when(start)).total_seconds()
        raise Unmeasured("no row ends it")
    except Unmeasured as exc:
        return "seconds unmeasured: %s" % exc


def figures(calls, lost, wrong, at):
    """Price, calls and largest context of one hand-out; `lost` and `wrong` say why its step cannot be trusted."""
    if not calls:
        return ["%s unmeasured: no call stands under this brief" % f for f in ("price", "calls", "largest context")]
    money = "price unmeasured: %s" % wrong if wrong else "%.6f %s" % price_of("a hand-out", calls, at)
    if lost:
        return [money, "calls unmeasured: %s" % lost, "largest context unmeasured: %s" % lost]
    largest = max(sum(arm.counts_of(u)[k] for k in ("in", "cache_read", "cache_write", "cache_write_1h")) for _, u in calls.values())
    return [money, "%d calls" % len(calls), "largest context %d tokens" % largest]


def handouts(rows, files, at):
    """The lines of --briefs. A step's hand-outs must sum to the step's price as the table by step counts it."""
    starts = [i for i, r in enumerate(rows) if r.get("kind") == "stage_start"]
    if not starts:
        raise Unmeasured("no stage_start row")
    stage_of = {i: str(rows[i].get("stage")) for i in starts}
    brief_of = {i: str(rows[i].get("brief") or "").rsplit("/", 1)[-1] for i in starts}
    transcripts = [(user_text(f) if "subagents" in f.parts else None, calls_of(f)) for f in files]
    named = {stage for said, _ in transcripts if said for stage in BRIEF.findall(said.replace("\\", "/"))}
    owned, unnamed = calls_by_owner([s for s in dict.fromkeys(stage_of.values()) if s in named], transcripts)
    under = calls_by_brief(files, set(brief_of.values()))
    lost, wrong = {}, {}
    for stage in dict.fromkeys(stage_of.values()):
        total = sum(price_of(b, calls, at)[0] for (s, b), calls in under.items() if s == stage and b and calls)
        step = price_of(stage, owned[stage], at)[0] if stage in owned else total
        if under.get((stage, None)):
            lost[stage] = "%d calls of %s cannot be placed under one brief" % (len(under[stage, None]), stage)
        if abs(total - step) > 1e-6:
            wrong[stage] = "the hand-outs of %s sum to %.6f, the step is %.6f" % (stage, total, step)
            wrong[stage] += "; " + lost[stage] if stage in lost else ""
    lines = []
    for i in starts:
        stage, brief = stage_of[i], brief_of[i]
        got = figures(under.get((stage, brief)) if brief else None, lost.get(stage), wrong.get(stage), at)
        if not brief:
            got = ["%s unmeasured: the stage_start row names no brief" % f for f in ("price", "calls", "largest context")]
        lines.append("%s %s: %s" % (stage, brief or "(no brief)", ", ".join([seconds_of(rows, i), *got])))
    if unnamed:
        lines.append("subagent transcripts naming no brief: %d; the hand-out lines are lower bounds" % unnamed)
    return "\n".join(lines)


def request_rows(work):
    files = sorted(Path(work, arm.PKG, "free").glob("*/stages.jsonl"))
    if len(files) != 1:
        raise Unmeasured("no stages.jsonl" if not files else "%d requests in one run" % len(files))
    return [arm.doc_of(l) or {} for l in files[0].read_text(encoding="utf-8", errors="replace").split("\n") if l.strip()]


def measured(arm_dir, work, briefs=False):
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
        if briefs:
            return handouts(rows, arm.transcripts(work), at)
        transcripts = [(user_text(f) if "subagents" in f.parts else None, calls_of(f)) for f in arm.transcripts(work)]
    except (Unmeasured, arm.Unreadable, arm.Refuse, price.ratchets.Refuse) as exc:
        return "unmeasured: %s" % exc
    whole = money.get("price") if isinstance(money, dict) else None
    return split(rows, transcripts, whole, at)


def main(argv):
    p = argparse.ArgumentParser(prog="stage_cost.py")
    p.add_argument("--prepared", required=True)
    p.add_argument("--briefs", action="store_true")
    a = p.parse_args(argv)
    try:
        work = arm.prepared_record(a.prepared)["work"]
    except arm.Refuse as exc:
        print("refused: %s" % exc)
        return 2
    print(measured(a.prepared, work, a.briefs))
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
