# card: L-469LOQ
"""Name files a branch silently lost against its base (a merge that took ours and dropped them), and conflict markers a
branch left inside a file it changed.

landing.py [--root D] [--base REF] [--head REF]   base: --base, else FORGE_BASE, else ci's default (ratchets.base_of); head HEAD
M = merge-base(base, head). A path in M's tree that head's tree lacks is a deletion when a non-merge commit of M..head
deleted it (a rename is a deletion of the old path); otherwise a silent loss, named with the first merge of M..head whose
tree lacks it while one of its parents has it. A path changed between M and head whose text at head has a line beginning with
seven `<`, `>` or `|` (the diff3 base) and then a space or the line end is a conflict left unresolved (forge/calibration.md
stood so in main; binary files are skipped; the `=` line alone is legal text, and so is an indented marker). Exit: 0 neither, 1 lost paths or markers, 2 cannot judge (AR-27/AR-28: a bad ref or a git
error is named, never green).
What green means: on a PR, base is the PR base, so every merge of main that dropped a file is caught. On main's push, base is
the previous tip: a merge or fast-forward landing is judged, a squash landing is green (the PR run is the gate). On a branch
push, base is the branch's previous tip: a first-hop ours merge is green on its own push and red at the PR and at a branch
that takes it.
Door (AR-9): a deliberate removal is its own non-merge commit that deletes the path (git rm), after restoring it from the base.
Case: ccr-31bbe3ed-ng613n 514b3e8 merged main with ours and 15784d8 took it: 56 factory files gone, no warning.
"""
import argparse
import os
import re
import sys

import ci
import ratchets

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SHOW = 50
MARKER = "^(<{7}|>{7}|[|]{7})([[:space:]]|$)"  # worklist.py::parse_store has a wider one: no line of a store begins so, a document's may
Refuse = ratchets.Refuse


def git(root, *args):
    r = ratchets.git(root, *args)
    if r.returncode:
        raise Refuse("git %s: %s" % (" ".join(args[:2]), r.stderr.decode("utf-8", "replace").strip()))
    return ratchets.text_of(r)


def deleted_by_commits(root, span):
    out = git(root, "log", "--no-merges", "--no-renames", "--diff-filter=D", "--name-only", "-z", "--format=", span)
    return set(p.lstrip("\n") for p in out.split("\0") if p.strip())


def first_merge(root, span, lost):
    """Oldest merge of the span whose tree lacks each lost path while a parent's tree has it (the merge that dropped it)."""
    trees, found = {}, {}

    def tree(sha):
        if sha not in trees:
            trees[sha] = set(ratchets.tree_names(root, sha))
        return trees[sha]

    for line in git(root, "rev-list", "--merges", "--parents", "--reverse", span).splitlines():
        sha, parents = line.split()[0], line.split()[1:]
        for p in lost:
            if p not in found and p not in tree(sha) and any(p in tree(q) for q in parents):
                found[p] = sha[:8]
    return found


def markers(root, mb, head):
    """[(path, line number)] of the conflict-marker lines at head in the paths changed since mb. One `git grep` over head's
    whole tree, narrowed to the changed set here: no command line can grow too long."""
    changed = set(git(root, "diff", "--no-renames", "--name-only", "-z", mb, head).split("\0")) - {""}
    if not changed:
        return []
    r = ratchets.git(root, "grep", "-n", "-I", "-z", "-E", "--no-color", "--no-column", "--full-name", MARKER, head)
    if r.returncode not in (0, 1):  # 1: no match
        raise Refuse("git grep: %s" % r.stderr.decode("utf-8", "replace").strip())
    found = re.findall(r"([^\0]*)\0(\d+)\0[^\n]*\n", ratchets.text_of(r))
    return [(p, int(n)) for p, n in ((name[len(head) + 1:], n) for name, n in found) if p in changed]


def judge(root, base, head):
    """(lost [(path, merge)], marked [(path, line)])."""
    base = ratchets.base_of(root, base)
    if not base:
        raise Refuse("no base to judge against")
    if not ci.commit_of(head, root):
        raise Refuse("head %s: not a commit here" % head)
    mb = git(root, "merge-base", base, head).strip()
    if not mb:
        raise Refuse("no merge-base of %s and %s" % (base, head))
    span = "%s..%s" % (mb, head)
    gone = set(ratchets.tree_names(root, mb)) - set(ratchets.tree_names(root, head))
    lost = sorted(gone - deleted_by_commits(root, span)) if gone else []
    merges = first_merge(root, span, lost) if lost else {}
    return [(p, merges.get(p)) for p in lost], markers(root, mb, head)


def red(title, rows, door):
    if not rows:
        return 0
    print("landing: red, %d %s" % (len(rows), title))
    for row in rows[:SHOW]:
        print("  " + row)
    if len(rows) > SHOW:
        print("  ... and %d more" % (len(rows) - SHOW))
    print("door: " + door)
    return 1


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--root", default=ROOT)
    ap.add_argument("--base", default=None)
    ap.add_argument("--head", default="HEAD")
    a = ap.parse_args(argv)
    try:
        lost, marked = judge(a.root, a.base, a.head)
    except Refuse as exc:
        print("landing: cannot judge: %s" % exc)
        return 2
    code = red("path(s) in the base lost with no deleting commit:", ["%s  (first lacked at merge %s)" % (p, m or "not found") for p, m in lost],
               "restore the path from the base; if the removal was meant, restore it, then `git rm` it in its own commit.")
    code |= red("conflict marker line(s) in changed files:", ["%s:%d" % row for row in marked], "resolve the merge in that file, then commit it; a quoted marker is indented.")
    if not code:
        print("landing: green, no path lost silently and no conflict marker in a changed file (head %s)" % a.head)
    return code


if __name__ == "__main__":
    sys.exit(main())
