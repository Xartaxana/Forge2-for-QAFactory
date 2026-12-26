# card: L-130 (the Codex exam on gpt-6.2-sol, W-831JHC: token sums for the report; a run record, not a tool)
"""Sum harness.usage of Codex arm runs by model, over every run folder of the worktree.

Usage: python -B tok_sum.py <runs root> <copies root>
A run id counts once however many resume folders list it; a run with no raw.txt
or no harness.usage is counted as missing.
"""
import glob
import json
import os
import sys

root, copies = sys.argv[1], sys.argv[2]
runs = {}
for f in sorted(glob.glob(os.path.join(root, "*", "runs.jsonl"))):
    for line in open(f, encoding="utf-8"):
        try:
            r = json.loads(line)
        except ValueError:
            continue
        fp = r.get("fingerprint") or {}
        model = fp.get("model", "")
        if not model.startswith("gpt-") or r.get("arm") not in ("new", "bare"):
            continue
        runs.setdefault(r["run"], (model, r["arm"]))

raws = {}
for p in glob.glob(os.path.join(copies, "*", "out", "*", "raw.txt")):
    raws[os.path.basename(os.path.dirname(p))] = p

keys = ("input_tokens", "cached_input_tokens", "output_tokens", "reasoning_output_tokens")
tot = {}
for run, (model, arm) in runs.items():
    t = tot.setdefault((model, arm), {"runs": 0, "missing": 0, **{k: 0 for k in keys}})
    t["runs"] += 1
    p = raws.get(run)
    u = None
    if p:
        try:
            u = json.load(open(p, encoding="utf-8")).get("harness", {}).get("usage")
        except ValueError:
            u = None
    if not u:
        t["missing"] += 1
        continue
    for k in keys:
        t[k] += int(u.get(k) or 0)

print("| model | arm | run ids | no usage | input | of it cached | output | of it reasoning |")
print("|---|---|---|---|---|---|---|---|")
for (model, arm), t in sorted(tot.items()):
    print(f"| {model} | {arm} | {t['runs']} | {t['missing']} | {t['input_tokens']:,} | "
          f"{t['cached_input_tokens']:,} | {t['output_tokens']:,} | {t['reasoning_output_tokens']:,} |")
