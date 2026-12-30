# card: A27
# The repeated thin pass, operator script (run from the repository root): the price of a story run split by token kind (output, cache read, cache write, input), whole run and tests stage.
import sys, importlib
sys.path.insert(0, "measure/tools"); sys.path.insert(0, "measure/mybooks/seeded")
arm = importlib.import_module("arm"); sc = importlib.import_module("stage_cost"); price = importlib.import_module("price")
KINDS = ("out", "cache_read", "cache_write", "cache_write_1h", "in")
def money(calls, at, only=None):
    tokens = {}
    for model, u in calls.values():
        t = arm.counts_of(u)
        b = price.bucket(model, u.get("speed"), t["in"] + t["cache_read"] + t["cache_write"] + t["cache_write_1h"])
        if only: t = {k: (v if k == only else 0) for k, v in t.items()}
        arm.add_tokens(tokens, {b: t})
    return price.compute(tokens, None, at)["price"]
for run in sys.argv[1:]:
    d = "C:/QAFactory/mybooks-runs/%s/free+factory" % run
    work = arm.prepared_record(d)["work"]; at = str(arm.read_strict(d + "/run.json").get("start"))[:10]
    rows = sc.request_rows(work); stages = list(sc.stage_times(rows))
    tr = [(sc.user_text(f) if "subagents" in f.parts else None, sc.calls_of(f)) for f in arm.transcripts(work)]
    owned, _ = sc.calls_by_owner(stages, tr)
    allc = {}
    for name, calls in owned.items(): allc.update({(name, k): v for k, v in calls.items()})
    for title, calls in (("whole run", allc), ("tests stage", owned["tests"])):
        whole = money(calls, at)
        print("%-14s %-12s %.2f USD = " % (run, title, whole) + ", ".join("%s %.2f" % (k, money(calls, at, k)) for k in KINDS))
