# card: L-98
"""Blind pack for the judge: blind.py <map file outside the repo>. Shuffled answers, search narration removed, texts of the cited records beside them."""
import json, os, random, re, sys
HERE = os.path.dirname(os.path.abspath(__file__))
TREE = "C:/QAFactory/wt-memory-measure/forge/"
ID = r"\b[WDL]-\d{1,4}(?:[A-Z]{3})?\b"
CUT = [("7-B-1", r"\n*\*\*Осторожно с поиском:\*\*[^\n]*", ""), ("5-B-1", "в инструкциях фабрики поиск не нашёл", "в инструкциях фабрики нет")]
runs = ["%d-%s-1" % (q, a) for q in range(1, 9) for a in "AB"] + ["8-B-1x"]
rnd = random.Random()
out = os.path.join(HERE, "judge"); os.makedirs(out)
recs = {}
for name in ("owner-words.yaml", "worklist.yaml"):
    for line in open(TREE + name, encoding="utf-8"):
        m = re.search(r'"id": "(%s)"' % ID.replace(r"\b", ""), line)
        if m: recs.setdefault(m[1], line.strip())
where = {}
for q in "12345678":
    names = [r for r in runs if r[0] == q]; rnd.shuffle(names); cited = set()
    for letter, r in zip("XYZ", names):
        t = open(os.path.join(HERE, r, "answer.md"), encoding="utf-8").read()
        for run, pat, new in CUT:
            if run == r:
                t, n = re.subn(pat, new, t); assert n == 1, run
        ids = set(re.findall(ID, t)); cited |= ids
        print(q, letter, "cited", len(ids), "absent from registries:", sorted(ids - set(recs)))
        open(os.path.join(out, "q%s-%s.md" % (q, letter)), "w", encoding="utf-8").write(t.strip() + "\n")
        where["q%s-%s" % (q, letter)] = r
    open(os.path.join(out, "records-q%s.txt" % q), "w", encoding="utf-8").write("\n\n".join(recs[i] for i in sorted(cited) if i in recs))
json.dump(where, open(sys.argv[1], "w"), indent=1)
