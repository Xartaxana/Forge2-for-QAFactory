# card: L-677NVY
"""Premises of the three fixes of record L-677NVY, counted on this repository's own data.
Run from the repository root: python -B measure/runs/20261226-writers-protocol/experiments/count.py [merges]
Prints: seconds that hold journal lines of two or more session files; (task, second) pairs met in two or more files;
history entries of the work list that are equal by value inside one record; merge commits with two or more merge bases
(the newest <merges> merge commits, default 400)."""
import collections
import glob
import json
import os
import subprocess
import sys


def journal_seconds():
    by, pairs, lines = collections.defaultdict(set), collections.defaultdict(set), 0
    files = sorted(glob.glob("logs/journal/*.jsonl"))
    for p in files:
        name = os.path.basename(p)
        with open(p, encoding="utf-8", errors="replace") as fh:
            for raw in fh:
                try:
                    o = json.loads(raw)
                except ValueError:
                    continue
                lines += 1
                by[o.get("ts", "")].add(name)
                if o.get("task"):
                    pairs[(o["task"], o.get("ts", ""))].add(name)
    print("journal: %d lines in %d files, %d distinct seconds" % (lines, len(files), len(by)))
    print("seconds holding lines of 2+ files: %d" % sum(1 for fs in by.values() if len(fs) > 1))
    print("(task, second) pairs in 2+ files: %d" % sum(1 for fs in pairs.values() if len(fs) > 1))


def equal_entries():
    with open("forge/worklist.yaml", encoding="utf-8") as fh:
        recs = json.load(fh)["records"]
    total = dup = takes = 0
    keys = collections.Counter()
    for r in recs:
        hist = r.get("history", [])
        c = collections.Counter(json.dumps(e, sort_keys=True, ensure_ascii=False) for e in hist)
        total += len(hist)
        dup += sum(v - 1 for v in c.values())
        takes += sum(1 for e in hist if e.get("to") == "in_work" and e.get("from") != "in_work")
        keys.update(k for e in hist for k in e)
    print("work list: %d records, %d history entries, %d take entries, keys %s" % (len(recs), total, takes, dict(keys)))
    print("entries equal by value to an earlier entry of the same record: %d" % dup)


def merge_bases(limit):
    def git(*a):
        return subprocess.run(["git"] + list(a), capture_output=True, text=True).stdout.split()
    merges = git("log", "--merges", "--format=%H", "-n", str(limit))
    n = collections.Counter(len(git("merge-base", "--all", h + "^1", h + "^2")) for h in merges)
    print("merge commits read: %d; by number of merge bases: %s" % (len(merges), dict(sorted(n.items()))))


if __name__ == "__main__":
    journal_seconds()
    equal_entries()
    merge_bases(int(sys.argv[1]) if len(sys.argv) > 1 else 400)
