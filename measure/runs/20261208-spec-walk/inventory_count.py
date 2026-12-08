# card: C3-6 (the walk of L-114: counts of the fixed-things inventories of 02.12.2026, by class and by what happens on a difference)
"""Counts the rows of forge/specs/recon/20261202-t-921[1-4]-fixed-things-*.md. Run from the repo root: python -B measure/runs/20261208-spec-walk/inventory_count.py"""
import collections
import glob
import re

CLS = re.compile(r"^(I|O|R|P)(/(I|O|R|P))*\b")
DIFF = re.compile(r"\(?([a-e])\)?")
total = collections.Counter()
for path in sorted(glob.glob("forge/specs/recon/20261202-t-921[1-4]-fixed-things-*.md")):
    by_cls, by_diff, rows, faced = collections.Counter(), collections.Counter(), 0, collections.Counter()
    for line in open(path, encoding="utf-8"):
        cells = [c.strip() for c in line.strip().strip("|").lstrip("- ").split(" | ")]
        if len(cells) < 5 or not CLS.match(cells[2]):
            continue
        rows += 1
        cls = cells[2].split()[0]
        diff = DIFF.match(cells[3].replace("n/a", "z"))
        d = diff.group(1) if diff else "?"
        by_cls[cls] += 1
        by_diff[d] += 1
        if cls != "I":  # a row with a project-facing class
            faced[d] += 1
    name = path.split("20261202-")[1][:6]
    print(name, "rows", rows, "class", dict(sorted(by_cls.items())), "differs", dict(sorted(by_diff.items())), "non-I differs", dict(sorted(faced.items())))
    total.update({"rows": rows, "non_I": sum(faced.values()), "non_I_a": faced["a"], "non_I_c": faced["c"], "non_I_e": faced["e"], "non_I_b": faced["b"], "non_I_d": faced["d"]})
print("total", dict(total))
