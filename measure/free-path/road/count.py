#!/usr/bin/env python3
# card: L-467LOQ (a one-off probe of the free-request road spike)
"""Counts of one run of the road spike, from the arm dir arm.py wrote and the mock's own state; spike code, see road.py.

count.py <arm dir>...   one JSON row per arm dir: the run row's time, turns and cost, the result files, and for a road
arm the commands called (by the raw transcript and by the mock's calls.jsonl), the pages opened, the outcomes sent
and whether the hand-over block reached the last message.
"""
import collections
import glob
import json
import os
import re
import sys

CALL = re.compile(r"\.road/road\"?\s+(start|plan|step|page|ask|answer|done)\b(?:\s+(--hook|--template|--file))?")


def lines(path):
    if not os.path.isfile(path):
        return []
    with open(path, encoding="utf-8", errors="replace") as fh:
        return [json.loads(x) for x in fh if x.strip().startswith("{")]


def row(arm_dir):
    run = json.load(open(os.path.join(arm_dir, "run.json"), encoding="utf-8"))
    work = json.load(open(os.path.join(arm_dir, "prepare.json"), encoding="utf-8"))["work"]
    out = {"run": run["run"], "wall_s": run["wall_s"], "turns": run["turns"], "cost": (run.get("harness_cost") or {}).get("amount"),
           "status": run["status"], "leak": run["leak"]}
    raw_calls, last_text, segments, durs, texts = collections.Counter(), "", 0, [], []
    for raw in sorted(glob.glob(os.path.join(arm_dir, "harness", "raw-*.jsonl"))):
        segments += 1
        for d in lines(raw):
            msg = d.get("message") if isinstance(d.get("message"), dict) else {}
            for c in msg.get("content", []) if isinstance(msg.get("content"), list) else []:
                if isinstance(c, dict) and c.get("type") == "tool_use":
                    for m in CALL.finditer(json.dumps(c.get("input"))):
                        raw_calls[" ".join(x for x in m.groups() if x)] += 1
            if d.get("type") == "result":
                last_text = d.get("result") or ""
                texts.append(last_text)
                durs.append(round((d.get("duration_ms") or 0) / 1000, 1))
    out["segments"] = segments
    # wall_s of run.json also counts the wait for a background command's time limit; the results' own durations do not
    out["result_s"] = durs
    o = os.path.join(work, "out")
    out["bugs"] = sorted(os.listdir(os.path.join(o, "bugs"))) if os.path.isdir(os.path.join(o, "bugs")) else []
    out["evidence_files"] = len(os.listdir(os.path.join(o, "evidence"))) if os.path.isdir(os.path.join(o, "evidence")) else 0
    state = os.path.join(work, ".road", "state")
    if not os.path.isdir(os.path.join(work, ".road")):
        return out
    rec = json.load(open(os.path.join(state, "record.json"), encoding="utf-8")) if os.path.isfile(os.path.join(state, "record.json")) else {}
    calls = lines(os.path.join(state, "calls.jsonl"))
    hooks = [c for c in calls if c.get("call") == "hook"]
    done = rec.get("done", {})
    out["road"] = {
        "raw_calls": dict(raw_calls),
        "pages_opened": sorted({r["page"] for r in lines(os.path.join(state, "opens.jsonl"))}),
        "plans": len(rec.get("plans", [])),
        "planned_actions": [a.get("id") for a in rec["plans"][-1]["actions"]] if rec.get("plans") else [],
        "actions_state": {a.get("id"): a.get("state") for a in done.get("actions", [])},
        "outcomes": dict(collections.Counter(i.get("outcome") for i in done.get("items", []))),
        "questions": [{"id": q["id"], "answered": q["answer"] is not None} for q in rec.get("questions", [])],
        "knowledge_added": [k.get("text") for k in rec.get("knowledge_added", [])],
        "gaps": [g for g in done.get("gaps", []) if isinstance(g, dict) and g.get("gap") not in (None, "none")] if isinstance(done.get("gaps"), list) else None,
        "hook_fired": len(hooks), "hook_sent_back": sum(1 for h in hooks if h.get("status") in ("owed", "no-start") and h.get("returns", 0) < 2),
        "handed": rec.get("handed"), "block_in_a_final_message": any("HAND-OVER " in t for t in texts),
        "checks": [{k: c.get(k) for k in ("round", "status", "lines", "verdicts", "dropped", "missing", "cost", "wall_s")} for c in rec.get("check_rows", [])],
        "open_findings": len(rec.get("open_findings", [])),
    }
    return out


if __name__ == "__main__":
    for d in sys.argv[1:]:
        print(json.dumps(row(d), ensure_ascii=False))
