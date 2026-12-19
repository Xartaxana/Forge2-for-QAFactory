#!/usr/bin/env python3
# card: L-467LOQ (a one-off probe of the free-request road spike)
"""Runs stage 1 (the planner) alone over the labelled route set and compares its route with the label.

  run.py --base <a prepared arm dir with a clean clone> --out-root <dir for copies> --repo <forge repo> --result <json> [--jobs 4]

Each request gets its own copy of the base arm dir; the planner tests nothing, so the copies share the stand safely.
"""
import argparse
import concurrent.futures
import json
import os
import shutil
import subprocess
import sys


def one(a, item):
    arm = os.path.join(a.out_root, item["id"], "free")
    if not os.path.isdir(arm):
        shutil.copytree(a.base, arm, symlinks=True)
    req = os.path.join(arm, "request.md")
    with open(req, "w", encoding="utf-8") as fh:
        fh.write(item["request"] + "\n")
    stages = a.stages or os.path.join(a.repo, "measure", "free-path", "road", "stages.py")
    run = subprocess.run([sys.executable, "-B", stages, "--arm", arm, "--repo", a.repo, "--only-plan", "--request-file", req,
                          "--knowledge", os.path.join(a.repo, "measure", "free-path", "road", "knowledge.json")],
                         stdout=subprocess.PIPE, stderr=subprocess.PIPE, timeout=1500)
    row = {"id": item["id"], "label": item["route"], "borderline": item["borderline"], "got": None}
    prep = json.load(open(os.path.join(arm, "prepare.json"), encoding="utf-8"))
    task = os.path.join(arm, os.path.basename(prep["work"]), ".task")
    try:
        plan = json.load(open(os.path.join(task, "plan.json"), encoding="utf-8"))
        row.update(got=plan.get("route"), route_why=plan.get("route_why"), actions=[x.get("id") for x in plan.get("actions") or []],
                   checks=[c.get("group") or c.get("pages") for c in plan.get("checks") or []])
    except (OSError, ValueError) as exc:
        row["error"] = str(exc)[:200]
    ans = os.path.join(task, "answer.md")
    row["answer_bytes"] = os.path.getsize(ans) if os.path.isfile(ans) else 0
    for line in open(os.path.join(arm, "stages", "rows.jsonl"), encoding="utf-8"):
        d = json.loads(line)
        if d.get("stage") == "plan":
            row["cost"] = round(row.get("cost", 0) + (d.get("cost") or 0), 4)
            row["result_s"] = round(row.get("result_s", 0) + (d.get("result_s") or 0), 1)
        if "gate" in d:
            row["gate_problems"] = d["problems"]
    row["match"] = row["got"] == row["label"]
    if run.returncode not in (0, 1):
        row["exit"] = run.returncode
    return row


def main():
    ap = argparse.ArgumentParser()
    for flag in ("--base", "--out-root", "--repo", "--result"):
        ap.add_argument(flag, required=True)
    ap.add_argument("--set", default=None)
    ap.add_argument("--stages", default=None, help="another copy of the stage mock (a brief under trial)")
    ap.add_argument("--jobs", type=int, default=4)
    ap.add_argument("--only", nargs="*")
    a = ap.parse_args()
    items = json.load(open(a.set or os.path.join(a.repo, "measure", "free-path", "route-set", "set.json"), encoding="utf-8"))["items"]
    if a.only:
        items = [i for i in items if i["id"] in a.only]
    with concurrent.futures.ThreadPoolExecutor(a.jobs) as pool:
        rows = list(pool.map(lambda i: one(a, i), items))
    hit = sum(1 for r in rows if r["match"])
    doc = {"rows": rows, "match": hit, "of": len(rows), "cost": round(sum(r.get("cost", 0) for r in rows), 3)}
    with open(a.result, "w", encoding="utf-8") as fh:
        json.dump(doc, fh, indent=1, ensure_ascii=False)
    for r in rows:
        print("%-3s label %-13s got %-13s %s %5.1fs $%.3f %s" % (r["id"], r["label"], r["got"], "ok " if r["match"] else "MISS", r.get("result_s", 0), r.get("cost", 0), "(borderline)" if r["borderline"] else ""))
    print("match %d of %d, cost %.2f" % (hit, len(rows), doc["cost"]))
    return 0


if __name__ == "__main__":
    sys.exit(main())
