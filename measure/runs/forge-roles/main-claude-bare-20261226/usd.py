# card: C2-6 (role-seeded sets; the bare rerun on the 5.6 models of 26.12.2026, W-838CWD; a run record, not a tool)
"""USD of the rerun: the `price` of every run row, each run id once, over the result folders under results/, by folder
kind, arm and model (the judge runs stay apart). Usage: python -B usd.py (from this folder)."""
import glob
import json
import os

seen, tot = set(), {}
for path in sorted(glob.glob(os.path.join(os.path.dirname(os.path.abspath(__file__)), "results", "*", "runs.jsonl"))):
    kind = "canary" if os.path.basename(os.path.dirname(path)).startswith("canary") else "main"
    for line in open(path, encoding="utf-8"):
        r = json.loads(line)
        if r["run"] in seen:
            continue
        seen.add(r["run"])
        price = r.get("price") if isinstance(r.get("price"), (int, float)) else None
        t = tot.setdefault((kind, r["arm"], r["fingerprint"]["model"]), [0, 0.0, 0])
        t[0] += 1
        if price is None:
            t[2] += 1
        else:
            t[1] += price
print("| set | arm | model | runs | USD | unpriced |")
print("|---|---|---|---|---|---|")
for (kind, arm, model), (n, usd, bad) in sorted(tot.items()):
    print("| %s | %s | %s | %d | %.2f | %d |" % (kind, arm, model, n, usd, bad))
