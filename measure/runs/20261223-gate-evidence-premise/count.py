# card: L-581NRG (the premise count of the fixes spec, 23.12.2026; kept as run, not as a tool)
"""Count, over real free-request records, the rows a stricter T2 / T4 gate would refuse.

Usage: python -B count.py <list file>
The list file holds one path per line: every work.json and save.json found under a
`.light-factory` folder (see notes.md for the command that made the list).
Reads only; prints counts.
"""
import collections
import json
import os
import sys


def project_root(path):
    return path.replace("\\", "/").split("/.light-factory/")[0]


def count_work(doc, root, c):
    c["work.json"] += 1
    for row in doc.get("done") or []:
        if not isinstance(row, dict):
            c["done row that is no object"] += 1
            continue
        c["done rows"] += 1
        ev = row.get("evidence")
        if ev is None:
            c["done row with no evidence key"] += 1
        elif not isinstance(ev, list):
            c["done row whose evidence is no list"] += 1
        elif not ev:
            c["done row with an empty evidence list"] += 1
        else:
            for item in ev:
                full = os.path.join(root, item) if isinstance(item, str) else None
                if full is None:
                    c["evidence item that is no string"] += 1
                elif os.path.isdir(full):
                    c["evidence item that is a folder"] += 1
                elif os.path.isfile(full):
                    c["evidence item that is a file"] += 1
                else:
                    c["evidence item missing today"] += 1
    for row in doc.get("not_done") or []:
        if not isinstance(row, dict):
            c["not_done row that is no object"] += 1
            continue
        c["not_done rows"] += 1
        if not str(row.get("what") or "").strip():
            c["not_done row with no what"] += 1
        if not str(row.get("why") or "").strip():
            c["not_done row with no why"] += 1


def count_save(doc, c):
    c["save.json"] += 1
    for d in doc.get("defects") or []:
        if not isinstance(d, dict):
            c["defect that is no object"] += 1
            continue
        c["defects"] += 1
        if not str(d.get("file") or "").strip():
            c["defect with no file"] += 1


def main(list_file):
    c = collections.Counter()
    with open(list_file, encoding="utf-8") as fh:
        paths = [line.strip() for line in fh if line.strip()]
    for p in paths:
        try:
            with open(p, encoding="utf-8") as fh:
                doc = json.load(fh)
        except (OSError, ValueError):
            c["unreadable " + os.path.basename(p)] += 1
            continue
        if not isinstance(doc, dict):
            c["file that is no object"] += 1
        elif os.path.basename(p) == "work.json":
            count_work(doc, project_root(p), c)
        else:
            count_save(doc, c)
    for key in sorted(c):
        print(c[key], key)


if __name__ == "__main__":
    main(sys.argv[1])
