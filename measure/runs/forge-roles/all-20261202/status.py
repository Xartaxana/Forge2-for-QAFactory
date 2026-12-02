# card: C2-6 (role-seeded sets, S11-1; the run record of the single exam of 02.12.2026, L-102; kept as run, not as a tool)
"""Read-only status of the running exam: per result folder the model, arm runs, spend, harness, unmeasured; the total spend."""
import json, os, sys, collections
BASE = "C:/QAFactory/forge2-wt/single-exam/measure/runs/forge-roles/all"
def rd(f, n):
    p = os.path.join(f, n)
    if not os.path.isfile(p): return []
    out = []
    for l in open(p, encoding="utf-8"):
        try: out.append(json.loads(l))
        except Exception: pass
    return out
def num(v):
    try: return float(v)
    except Exception: return 0.0
total, seen = 0.0, set()
for d in sorted(os.listdir(BASE)):
    f = os.path.join(BASE, d)
    r = rd(f, "runs.jsonl"); s = rd(f, "scores.jsonl")
    fresh = [x for x in r if x.get("run") not in seen]
    seen.update(x.get("run") for x in r)
    usd = sum(num(x.get("price")) for x in fresh); total += usd
    a = [x for x in r if x.get("arm") != "judge"]
    if not a: print(d, "no arm rows yet"); continue
    arms = collections.Counter(x.get("arm") for x in a)
    print(d, a[0].get("fingerprint", {}).get("model"), dict(arms), "tasks %d" % len(set(x.get("task") for x in a)),
          "new USD %.2f" % usd, "harness", sorted(set(str(x.get("fingerprint", {}).get("harness")) for x in a)),
          "unmeasured runs %d" % sum(1 for x in r if x.get("status") != "measured"),
          "bad catch %d" % sum(1 for x in s if x.get("catch") not in ("caught", "missed")),
          "finished" if os.path.isfile(os.path.join(f, "finished.txt")) else "running")
print("TOTAL USD %.2f" % total)
if len(sys.argv) > 1: sys.exit(0 if total < float(sys.argv[1]) else 9)
