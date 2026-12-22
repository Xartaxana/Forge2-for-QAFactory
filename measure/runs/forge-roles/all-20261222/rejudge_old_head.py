# card: C2-6 (the old-judge row of the Savant 1.5 exam of 22.12.2026, L-133; kept as run, not as a tool)
"""The same Savant answers under the judge prompt and reader of 02.12.2026 (the other bare models' own judge).
usage: rejudge_old_head.py <old tree (git archive of the 02.12 commit)> <jobs>   -> scores-old-judge.jsonl here"""
import concurrent.futures, importlib, json, os, sys
OLD, HERE = os.path.abspath(sys.argv[1]), os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.abspath(os.path.join(HERE, "..", "..", "..", ".."))
sys.path.insert(0, os.path.join(OLD, "measure", "tools"))
seeded = importlib.import_module("seeded")
assert os.path.abspath(seeded.__file__).startswith(OLD)
import threading
lock = threading.Lock()
new_id0, keep0 = seeded.new_id, seeded.keep_judge
def new_id(*a):
    with lock: return new_id0(*a)
def keep(*a):
    with lock: return keep0(*a)
seeded.new_id, seeded.keep_judge = new_id, keep
F = os.path.join(ROOT, "measure", "runs", "forge-roles", "all", "20261222")
runs = {r["run"]: r for r in map(json.loads, open(os.path.join(F, "runs.jsonl"), encoding="utf8"))}
scores = [json.loads(l) for l in open(os.path.join(HERE, "scores-before-judging.jsonl"), encoding="utf8")]
doc = seeded.load_arms(OLD)
keys = {t: seeded.load_key(ROOT, *t.split("/")) for t in {s["task"] for s in scores}}
ex = seeded.Exam(ROOT, "builder", doc, keys, "all")
ex.out = os.path.join(HERE, "old-judge")
def one(rid):
    row = runs[rid]
    text = open(os.path.join(doc["copies_root"], "forge-roles", "all", rid.split("-", 1)[0], rid, "out", "out.txt"), encoding="utf8").read()
    return rid, seeded.judge_critic(ex, keys[row["task"]], row, text)
with concurrent.futures.ThreadPoolExecutor(int(sys.argv[2])) as pool:
    marks = dict(pool.map(one, sorted({s["run"] for s in scores})))
for s in scores:
    if s.get("reason") == "judging deferred":
        m = marks[s["run"]][s["item"]]
        s["catch"], s["judge"], s["reason"] = m[0], m[1], m[2] if len(m) > 2 else ""
with open(os.path.join(HERE, "scores-old-judge.jsonl"), "w", encoding="utf8", newline="\n") as f:
    f.writelines(json.dumps(s) + "\n" for s in scores)
print("done", len(scores), "unmeasured", sum(s["catch"] not in ("caught", "missed") for s in scores))
