# card: C2-6 (role-seeded sets, S11-1; the run record of the single exam of 02.12.2026, L-102; kept as run, not as a tool)
"""Read-only status of the running exam: per result folder the model, arm runs, spend, harness, unmeasured; the total spend."""
import json, os, sys, collections
BASE = "C:/QAFactory/forge2-wt/single-exam/measure/runs/forge-roles/all"
SINCE = "20261202"  # the UTC day of this exam's first launch, or more of the stamp its run ids begin with: earlier runs are not counted
ROOT = os.path.abspath(os.path.join(BASE, "..", "..", "..", ".."))  # BASE is <root>/measure/runs/forge-roles/<set>
sys.path.insert(0, os.path.join(ROOT, "measure", "tools"))
import run_share, seeded  # a tracked row holds no price: it stands in the full rows under this computer's copies root
PRICES = run_share.prices(seeded.load_arms(ROOT)["copies_root"], os.path.basename(BASE))
def rd(f, n):
    p = os.path.join(f, n)
    if not os.path.isfile(p): return []
    out = []
    for l in open(p, encoding="utf-8"):
        try: out.append(json.loads(l))
        except Exception: pass
    return out
total, seen, launched, figures, none = 0.0, set(), 0, 0, 0
for d in sorted(os.listdir(BASE)):
    f = os.path.join(BASE, d)
    r = rd(f, "runs.jsonl"); s = rd(f, "scores.jsonl")
    fresh = [x for x in r if x.get("run") not in seen and str(x.get("run")) >= SINCE]
    seen.update(x.get("run") for x in r)
    usd = sum(PRICES.get(x.get("run"), 0.0) for x in fresh); total += usd
    launched += len(fresh); figures += sum(x.get("run") in PRICES for x in fresh)
    none += sum(x.get("status") == "measured" and x.get("run") not in PRICES for x in fresh)
    a = [x for x in r if x.get("arm") != "judge"]
    if not a: print(d, "no arm rows yet"); continue
    arms = collections.Counter(x.get("arm") for x in a)
    print(d, a[0].get("fingerprint", {}).get("model"), dict(arms), "tasks %d" % len(set(x.get("task") for x in a)),
          "new USD %.2f" % usd, "harness", sorted(set(str(x.get("fingerprint", {}).get("harness")) for x in a)),
          "unmeasured runs %d" % sum(1 for x in r if x.get("status") != "measured"),
          "bad catch %d" % sum(1 for x in s if x.get("catch") not in ("caught", "missed")),
          "finished" if os.path.isfile(os.path.join(f, "finished.txt")) else "running")
print("TOTAL USD %.2f" % total)
print("runs of this exam (since %s): %d, measured with no figure: %d" % (SINCE, launched, none))
if len(sys.argv) > 1:
    if not figures: print("cap not judged"); sys.exit(9)  # an unknown price never passes a cap
    sys.exit(0 if total < float(sys.argv[1]) else 9)
