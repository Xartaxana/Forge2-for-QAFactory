# card: A27
# The repeated thin pass, operator script (run from the repository root): tokens and model calls per stage of a story run (reads what stage_cost.py reads).
import sys, importlib
sys.path.insert(0, "measure/tools"); sys.path.insert(0, "measure/mybooks/seeded")
arm = importlib.import_module("arm"); sc = importlib.import_module("stage_cost")
for run in sys.argv[1:]:
    d = "C:/QAFactory/mybooks-runs/%s/free+factory" % run
    work = arm.prepared_record(d)["work"]
    rows = sc.request_rows(work)
    stages = list(sc.stage_times(rows))
    tr = [(sc.user_text(f) if "subagents" in f.parts else None, sc.calls_of(f)) for f in arm.transcripts(work)]
    owned, _ = sc.calls_by_owner(stages, tr)
    print("=====", run)
    for name, calls in owned.items():
        if not calls: continue
        t = {"in": 0, "out": 0, "cache_read": 0, "cache_write": 0, "cache_write_1h": 0}
        for model, u in calls.values():
            c = arm.counts_of(u)
            for k in t: t[k] += c.get(k, 0)
        print("%-18s calls %4d | out %7d | cache_read %9d | cache_write %7d | in %6d" % (name, len(calls), t["out"], t["cache_read"], t["cache_write"] + t["cache_write_1h"], t["in"]))
