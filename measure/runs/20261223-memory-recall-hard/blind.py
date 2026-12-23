# card: L-98
"""Blind pack for the judges: blind.py <map file outside the repo>. Shuffled answers without session names and transcript line numbers; ids absent from the registries are printed."""
import json, os, random, re, sys
HERE = os.path.dirname(os.path.abspath(__file__))
TREE = "C:/QAFactory/wt-memory-measure/forge/"
ID = r"\b[WDL]-\d{1,4}(?:[A-Z]{3})?\b"
CUT = [(r"\s*\([^()\n]*строк[аи] \d[^()\n]*\)", ""), (r",? сессия `?[0-9a-f]{8}`?", ""), (r",? строк[аи] \d+(?:[–-]\d+)?(?: и далее)?", "")]
known = {m for name in ("owner-words.yaml", "worklist.yaml") for m in re.findall(r'"id": "(%s)"' % ID.replace(r"\b", ""), open(TREE + name, encoding="utf-8").read())}
out = os.path.join(HERE, "judge"); os.makedirs(out); where = {}
for q in "123456":
    runs = ["%s-%s-1" % (q, a) for a in "AB"]; random.SystemRandom().shuffle(runs)
    for letter, run in zip("XY", runs):
        t = open(os.path.join(HERE, run, "answer.md"), encoding="utf-8").read(); n = 0
        for pat, new in CUT:
            t, k = re.subn(pat, new, t); n += k
        ids = set(re.findall(ID, t))
        print(q, letter, "cuts", n, "ids", len(ids), "absent:", sorted(ids - known))
        open(os.path.join(out, "q%s-%s.md" % (q, letter)), "w", encoding="utf-8").write(t.strip() + "\n")
        where["q%s-%s" % (q, letter)] = run
json.dump(where, open(sys.argv[1], "w"), indent=1)
