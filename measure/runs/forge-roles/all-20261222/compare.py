# card: C2-6 (the comparison table of the Savant 1.5 exam of 22.12.2026, L-133; kept as run, not as a tool)
"""Bare arms side by side: all 62 tasks and the tasks whose text and key did not change since 02.12.2026.
usage: compare.py [savant scores file]   rule all = caught in every run; majority = in 2 of 3; intact raised in any run = false alarm"""
import collections, json, os, sys
R = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "all")
CH = {"builder/T2", "builder/T4", "builder/T5", "builder/T9", "scout/T9"}
def load(p): return [json.loads(l) for l in open(p, encoding="utf8")]
sv = sys.argv[1] if len(sys.argv) > 1 else os.path.join(R, "20261222", "scores.jsonl")
P = [("fable-5-2", os.path.join(R, "20261202-3", "scores.jsonl")), ("opus-5-5", os.path.join(R, "20261202-4", "scores.jsonl")),
     ("haiku-5-5", os.path.join(R, "20261202-2", "scores.jsonl")), ("sonnet-5-5", os.path.join(R, "20261202", "scores.jsonl")), ("savant-1.5", sv)]
for title, skip in (("all tasks", set()), ("unchanged tasks", CH)):
    print(title)
    for name, path in P:
        g, k = collections.defaultdict(list), {}
        for s in load(path):
            if s["task"] in skip: continue
            i = (s["task"], s["item"]); g[i].append(s["catch"]); k[i] = s["kind"]
        it = [v for i, v in g.items() if k[i] == "item"]; pa = [v for i, v in g.items() if k[i] == "intact"]
        c = [v.count("caught") for v in it]
        by = collections.Counter(i[0].split("/")[0] for i, v in g.items() if k[i] == "item" and all(x == "caught" for x in v))
        print("  %-11s all %d/%d majority %d any %d never %d | runs caught %d/%d | false alarms %d/%d | unmeasured %d | %s" % (
            name, sum(x == len(v) for x, v in zip(c, it)), len(it), sum(x * 2 > len(v) for x, v in zip(c, it)), sum(x > 0 for x in c),
            sum(x == 0 for x in c), sum(c), sum(map(len, it)), sum("caught" in v for v in pa), len(pa),
            sum(x not in ("caught", "missed") for v in it + pa for x in v), dict(sorted(by.items()))))
