# card: L-98
"""Runs the pairs of the hard memory measure: both arms of a question at once, pair after pair; no new pair once the sum with the trial reaches 20 USD (a run with no price counts as its 5 USD cap)."""
import glob, json, os, subprocess, sys
HERE = os.path.dirname(os.path.abspath(__file__))


def spent():
    return sum(json.load(open(p, encoding="utf-8"))["usd"] or 5 for p in glob.glob(os.path.join(HERE, "*", "row.json")))


for q in sys.argv[1:]:
    if spent() >= 20:
        print("stopped before question", q, "spent", round(spent(), 2)); break
    for p in [subprocess.Popen([sys.executable, "-B", os.path.join(HERE, "run_arm.py"), q, arm, "1"]) for arm in "AB"]:
        p.wait()
    print("question", q, "done, spent", round(spent(), 2), flush=True)
