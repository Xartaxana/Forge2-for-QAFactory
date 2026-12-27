# card: L-646CWD
# The third thin pass, operator script (run from the repository root): the price and time of every brief of a story run
# (the work, each critic reading, each fix round), by the `critic` and `fix` fields of stages.jsonl.
# Usage: python -B measure/runs/20261226-story-thin-3/tools/brief_cost.py <run> [<run> ...]
import datetime, re, sys
from pathlib import Path
sys.path.insert(0, "measure/tools"); sys.path.insert(0, "measure/mybooks/seeded")
import arm, stage_cost as sc

ONE = re.compile(r"briefs/+(\d+-[^/\s]+?\.md)")
for name in sys.argv[1:]:
    d = "C:/QAFactory/" + "mybooks-" + "runs/%s/free+factory" % name
    work = arm.prepared_record(d)["work"]
    rows = sc.request_rows(work)
    at = str(arm.read_strict(d + "/run.json").get("start"))[:10]
    price = {}
    for f in arm.transcripts(work):
        if "subagents" not in Path(f).parts:
            continue
        named = sorted(set(ONE.findall(sc.user_text(Path(f)).replace("\\", "/"))))
        if len(named) == 1:
            p, _ = sc.price_of(named[0], sc.calls_of(Path(f)), at)
            price[named[0]] = price.get(named[0], 0.0) + p
    starts = [r for r in rows if r.get("kind") in ("stage_start", "gate", "waiting", "done")]
    print("== %s" % name)
    tot = {"work": [0.0, 0.0], "critic": [0.0, 0.0], "fix": [0.0, 0.0]}
    for i, r in enumerate(starts):
        if r.get("kind") != "stage_start":
            continue
        end = next((x for x in starts[i + 1:] if x.get("stage") == r.get("stage") or x.get("kind") == "done"), None)
        secs = (sc.when(end) - sc.when(r)).total_seconds() if end else float("nan")
        kind = "critic" if r.get("critic") else "fix" if r.get("fix") else "work"
        brief = str(r.get("brief", "")).split("/")[-1]
        p = price.get(brief)
        tot[kind][0] += secs; tot[kind][1] += p or 0.0
        print("%-8s %-6s %-18s %7.0f s  %s" % (r.get("stage"), kind + (" %s" % (r.get("critic") or r.get("fix")) if kind != "work" else ""), brief, secs, "%.3f USD" % p if p is not None else "no transcript names it"))
    print("sums: " + "; ".join("%s %.0f s, %.3f USD" % (k, v[0], v[1]) for k, v in tot.items()) + "; priced briefs %.3f USD" % sum(price.values()))
