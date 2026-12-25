# card: C2-6 (role-seeded sets, S11-1; the comparer of the judge calibration pass of 25.12.2026: judged.txt against the intended marks of index.md; kept as run, not as a tool)
# Compare judged.txt of a judge-calibration folder with the intended marks of its index.md.
# usage: python -B judge_cmp.py <calibration folder path> [--write]
# Prints one line per differing mark and the totals; --write also writes <folder>/first-pass.txt.
import os
import re
import sys

D = sys.argv[1]
ITEM = re.compile(r"^T\d+-[A-Za-z0-9]+$")


def cells(line):
    return [c.strip() for c in line.strip().strip("|").split("|")]


def judged():
    out = {}
    for ln in open(os.path.join(D, "judged.txt"), encoding="utf-8"):
        p = [x.strip() for x in ln.rstrip("\n").split(" | ")]
        if len(p) < 4:
            continue
        marks = {}
        for m in p[3].split("; "):
            if "=" in m:
                k, v = m.split("=", 1)
                marks[k] = v
        out[p[0]] = (p[2], marks)
    return out


def expected():
    exp, head = {}, None
    for ln in open(os.path.join(D, "index.md"), encoding="utf-8"):
        if not ln.startswith("|"):
            head = None if not ln.strip() else head
            continue
        c = cells(ln)
        if set("".join(c)) <= set("-: "):
            continue
        if "file" in c:
            head = c
            continue
        if head is None or len(c) != len(head):
            continue
        row = dict(zip(head, c))
        e = exp.setdefault(row["file"], {})
        for k, v in row.items():
            if ITEM.match(k):
                e[k] = v
        if "item" in row and "expected mark" in row:          # k1 form
            m3 = re.match(r"^(\S+) \((.+)\)$", row["expected mark"])
            if ITEM.match(row["item"]):
                e[row["item"]] = row["expected mark"]
            elif m3:                                           # a row of a rule, its items in brackets
                for k in m3.group(2).split(","):
                    e[k.strip()] = m3.group(1)
            else:
                e[row["item"]] = row["expected mark"]
            for part in row.get("other items", "").split(","):
                m = re.match(r"^\s*(T\d+-[A-Za-z0-9]+)\s+(.+?)\s*$", part)
                if m:
                    e[m.group(1)] = m.group(2)
        elif "item" in row:                                    # l127 form: the task's one item
            e["@item"] = row["item"]
        if "intact" in row:
            e["@intact"] = row["intact"]
    return exp


def norm(s):
    s = re.sub(r"\s+", " ", s.strip().lower())
    return "refused" if s == "unmeasured: role refused" else s


def main():
    jd, exp = judged(), expected()
    lines, agree, differ, unread = [], 0, 0, 0
    for f in sorted(exp):
        if f not in jd:
            lines.append("%s | NOT JUDGED" % f)
            unread += 1
            continue
        code, marks = jd[f]
        want = dict(exp[f])
        intact_ids = [k for k in marks if "-I" in k]
        plain_ids = [k for k in marks if "-I" not in k]
        if "@intact" in want:
            v = want.pop("@intact")
            if norm(v) != "none":
                for k in intact_ids:
                    want.setdefault(k, v)
        if "@item" in want:
            v = want.pop("@item")
            for k in plain_ids:
                want.setdefault(k, v)
        for k in sorted(want):
            w, got = want[k], marks.get(k)
            if got is None:
                lines.append("%s | %s | expected %s | judge has no such item | %s" % (f, k, w, code))
                differ += 1
            elif norm(got) == norm(w) or norm(got).startswith(norm(w)) or norm(w).startswith(norm(got)):
                agree += 1
            else:
                lines.append("%s | %s | expected %s | judge %s | %s" % (f, k, w, got, code))
                differ += 1
    extra = sorted(set(jd) - set(exp))
    total = "marks agree %d, differ %d; files in index %d, judged %d, not judged %d, judged with no index row %d" % (
        agree, differ, len(exp), len(jd), unread, len(extra))
    for ln in lines:
        print(ln)
    for f in extra:
        print("%s | no row in index.md | %s" % (f, "; ".join("%s=%s" % kv for kv in sorted(jd[f][1].items()))))
    print(total)
    if "--write" in sys.argv:
        with open(os.path.join(D, "first-pass.txt"), "w", encoding="utf-8", newline="\n") as fh:
            fh.write("\n".join(lines + [total]) + "\n")


main()
