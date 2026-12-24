# card: L-513LOQ (the measure of merges that kept one side, 24.12.2026; kept as run, not a tool)
"""L-513LOQ measure: merges that kept one parent's text of a file and dropped the other parent's clean edits to it.

python -B measure/runs/20261224-ours-merge-reverts/measure.py [--driver-off] [REV ...]   (default: origin/main)
For each two-parent merge M reachable from REV: A = `git merge-tree --write-tree P1 P2` (the automatic merge). A path that A
merges cleanly, that M holds, and whose blob in M differs from A's is counted as
  kept-ours   M's blob == P1's blob != P2's   (the second parent's edits to a kept file are gone: the L-513LOQ class)
  kept-theirs M's blob == P2's blob != P1's   (the mirror)
  hand        any other blob                   (a hand edit inside the merge; not this class)
A path A could not merge (conflict) and M holds with one parent's blob is `conflict-ours` / `conflict-theirs`: a person's
resolution, listed, not counted as a revert. A path M lacks is landing.py's class (dropped paths), not counted here.
"""
import collections
import subprocess
import sys


def git(*args, ok=(0,)):
    r = subprocess.run(("git",) + args, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if r.returncode not in ok:
        raise SystemExit("git %s: %s" % (" ".join(args), r.stderr.decode("utf-8", "replace")))
    return r.returncode, r.stdout.decode("utf-8", "replace")


def blobs(tree):
    out = {}
    for rec in git("ls-tree", "-r", "-z", tree)[1].split("\0"):
        if rec:
            meta, path = rec.split("\t", 1)
            out[path] = meta.split()[2]
    return out


def main(revs):
    merges = [l.split() for l in git("rev-list", "--merges", "--parents", *revs)[1].splitlines()]
    total, rows, skipped = collections.Counter(), [], 0
    for sha, *parents in merges:
        if len(parents) != 2:
            skipped += 1
            continue
        code, out = git(*PRE, "merge-tree", "--write-tree", "--name-only", "-z", "--no-messages", parents[0], parents[1], ok=(0, 1))
        parts = out.split("\0")  # a merge driver may print before the tree id: the id is the last line of the first field
        auto, conflicted = parts[0].strip().splitlines()[-1].strip(), {p for p in parts[1:] if p}
        a, m, p1, p2 = blobs(auto), blobs(sha), blobs(parents[0]), blobs(parents[1])
        for path in sorted(set(m) & (set(p1) | set(p2))):
            if path in conflicted:
                if p1.get(path) != p2.get(path) and m[path] in (p1.get(path), p2.get(path)):
                    kind = "conflict-ours" if m[path] == p1.get(path) else "conflict-theirs"
                else:
                    continue
            elif m[path] == a.get(path):
                continue
            elif m[path] == p1.get(path) != p2.get(path):
                kind = "kept-ours"
            elif m[path] == p2.get(path) != p1.get(path):
                kind = "kept-theirs"
            else:
                kind = "hand"
            total[kind] += 1
            rows.append((kind, sha[:10], path))
    print("merges read: %d (octopus skipped: %d) of %s" % (len(merges) - skipped, skipped, " ".join(revs)))
    for kind in ("kept-ours", "kept-theirs", "hand", "conflict-ours", "conflict-theirs"):
        ms = sorted({r[1] for r in rows if r[0] == kind})
        print("%s: %d path(s) in %d merge(s)" % (kind, total[kind], len(ms)))
    for kind, sha, path in rows:
        if kind in ("kept-ours", "kept-theirs", "hand"):
            print("  %s %s %s" % (kind, sha, path))


if __name__ == "__main__":
    args = sys.argv[1:]
    PRE = ("-c", "merge.forge-store.driver=false") if "--driver-off" in args else ()  # the stores then always conflict, as before the driver
    main([x for x in args if x != "--driver-off"] or ["origin/main"])
