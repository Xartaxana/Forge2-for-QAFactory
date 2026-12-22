# card: C2-6 (the run record of the Savant 1.5 exam of 22.12.2026, L-133; kept as run, not as a tool)
"""The bare arm of the single exam (set `all`) on one gateway model in two steps, so an expired judge login does not hold
up the examinee. Trees, launch, judge prompt, reader and row forms are seeded.py's own; only the order differs.
  run_savant15.py answers <model> <jobs>   3 runs per task, judging deferred; writes <day folder>, prints it
  run_savant15.py judge <day folder> <jobs>  judges every deferred run; safe to repeat, stops at the first dead judge
"""
import concurrent.futures
import importlib
import json
import os
import sys

ROOT = os.path.abspath(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "..", ".."))
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
seeded = importlib.import_module("seeded")

DEFERRED, REPS = "judging deferred", 3
real_judge = seeded.judge_critic


def exam():
    doc = seeded.load_arms(ROOT)
    keys = {t: seeded.load_key(ROOT, *t.split("/")) for t in seeded.task_ids(ROOT, "all")}
    return doc, keys, seeded.Exam(ROOT, "builder", doc, keys, "all")


def answers(model, jobs):
    doc, keys, ex = exam()
    rows = [dict(r, model=model) for r in seeded.pick(doc, ["bare"])]
    seeded.check_steps(ROOT, "all", keys)
    seeded.preflight(doc, rows, "builder")
    seeded.check_packets(ROOT, keys)
    ex.endpoint = seeded.endpoint_check(doc, model)
    ex.repeat = REPS
    ex.out = seeded.claim_dir(os.path.join(ROOT, seeded.RUNS_REL, "all"), ex.stamp[:8])
    print("folder %s stamp %s tasks %d" % (ex.out, ex.stamp, len(keys)), flush=True)
    seeded.put_file(ex.out, "residual.txt", doc["launch"]["residual"].encode("utf-8") + b"\n")
    seeded.judge_critic = lambda ex, key, run_row, text: {
        r[0]: ("unmeasured", "-", DEFERRED) for r in seeded.all_items(key) if r[2] == "critic"}

    def one(task):
        for rep in range(1, REPS + 1):
            seeded.run_once(ex, task, rows[0], rep=rep)
        print("done", task, flush=True)
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        list(pool.map(one, sorted(keys)))
    seeded.put_file(ex.out, seeded.FINISHED, ex.stamp.encode("utf-8") + b"\n")
    seeded.cleanup(ex)
    print("answers complete:", ex.out)
    return 0


def judge(folder, jobs):
    doc, keys, ex = exam()
    ex.out = os.path.abspath(folder)
    path = os.path.join(ex.out, "scores.jsonl")
    scores = seeded.read_jsonl(path)
    runs = {r["run"]: r for r in seeded.read_jsonl(os.path.join(ex.out, "runs.jsonl"))}
    ex.here = set(runs)
    todo = sorted({s["run"] for s in scores if s.get("reason") == DEFERRED})
    print("to judge:", len(todo), flush=True)
    dead = []

    def one(rid):
        if dead:
            return
        out = os.path.join(doc["copies_root"], "forge-roles", "all", rid.split("-", 1)[0], rid, "out", "out.txt")
        row = runs[rid]
        marks = real_judge(ex, keys[row["task"]], row, seeded.text_at(out))
        if any(m[0] == "unmeasured" for m in marks.values()):
            dead.append(rid)
            return
        with seeded.ROWS_LOCK:
            for s in scores:
                if s["run"] == rid and s.get("reason") == DEFERRED:
                    s["catch"], s["judge"], s["reason"] = marks[s["item"]]
            with open(path + ".new", "w", encoding="utf-8", newline="\n") as f:
                f.writelines(json.dumps(s) + "\n" for s in scores)
            os.replace(path + ".new", path)
        print("judged", rid, flush=True)
    with concurrent.futures.ThreadPoolExecutor(jobs) as pool:
        list(pool.map(one, todo))
    left = len({s["run"] for s in scores if s.get("reason") == DEFERRED})
    print("left:", left, "judge failed on:", dead)
    return 1 if left else 0


if __name__ == "__main__":
    sys.exit({"answers": answers, "judge": judge}[sys.argv[1]](sys.argv[2], int(sys.argv[3])))
