# card: L-469LOQ
"""Name files a branch silently lost against its base (a merge that took ours and dropped them).

landing.py [--root D] [--base REF] [--head REF]   base default origin/main, head default HEAD
M = merge-base(base, head). A path in M's tree that head's tree lacks is a deletion when a non-merge
commit of M..head deleted it (a rename is a deletion of the old path); otherwise a silent loss, named with
the first merge commit of M..head that lacks it. Exit: 0 none lost, 1 lost paths, 2 cannot judge.
Case: ccr-31bbe3ed-ng613n 514b3e8 merged main with ours and 15784d8 took it: 56 factory files gone, no warning.
"""
import argparse
import os
import subprocess
import sys

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SHOW = 50


class Refuse(Exception):
    """Cannot be judged: exit 2 with the message."""


def git(root, *args):
    r = subprocess.run(["git", "-C", root] + list(args), capture_output=True)
    if r.returncode:
        raise Refuse("git %s: %s" % (" ".join(args[:2]), r.stderr.decode("utf-8", "replace").strip()))
    return r.stdout.decode("utf-8", "replace")


def names(root, ref):
    return set(p for p in git(root, "ls-tree", "-r", "--name-only", "-z", ref).split("\0") if p)


def deleted_by_commits(root, span):
    out = git(root, "log", "--no-merges", "--no-renames", "--diff-filter=D", "--name-only", "-z", "--format=", span)
    return set(p.lstrip("\n") for p in out.split("\0") if p.strip())


def first_merge(root, span, lost):
    """Oldest merge of the span whose tree lacks each lost path; None when no merge does."""
    found = {}
    for sha in git(root, "rev-list", "--merges", "--reverse", span).split():
        have = names(root, sha)
        for p in lost:
            if p not in found and p not in have:
                found[p] = sha[:8]
    return found


def judge(root, base, head):
    for ref in (base, head):
        git(root, "rev-parse", "--verify", "--quiet", ref + "^{commit}")
    mb = git(root, "merge-base", base, head).strip()
    if not mb:
        raise Refuse("no merge-base of %s and %s" % (base, head))
    span = "%s..%s" % (mb, head)
    gone = names(root, mb) - names(root, head)
    if not gone:
        return []
    lost = sorted(gone - deleted_by_commits(root, span))
    merges = first_merge(root, span, lost) if lost else {}
    return [(p, merges.get(p)) for p in lost]


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--base", default="origin/main")
    ap.add_argument("--head", default="HEAD")
    a = ap.parse_args(argv)
    try:
        lost = judge(a.root, a.base, a.head)
    except Refuse as exc:
        print("landing: cannot judge: %s" % exc)
        return 2
    if not lost:
        print("landing: green, no path lost silently (%s..%s)" % (a.base, a.head))
        return 0
    print("landing: red, %d path(s) in the base lost with no deleting commit:" % len(lost))
    for p, m in lost[:SHOW]:
        print("  %s  (first lacked at merge %s)" % (p, m or "not found"))
    if len(lost) > SHOW:
        print("  ... and %d more" % (len(lost) - SHOW))
    return 1


if __name__ == "__main__":
    sys.exit(main())
