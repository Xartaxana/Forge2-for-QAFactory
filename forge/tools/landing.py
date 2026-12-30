# card: L-469LOQ
"""Name files a branch silently lost against its base (a merge that took ours and dropped them), conflict markers a branch
left inside a file it changed, and paths a merge kept from one parent over the other parent's clean edits.

landing.py [--root D] [--base REF] [--head REF]   base: --base, else FORGE_BASE, else ci's default (ratchets.base_of); head HEAD
M = merge-base(base, head). A path in M's tree that head's tree lacks is a deletion when a non-merge commit of M..head
deleted it (a rename is a deletion of the old path); otherwise a silent loss, named with the first merge of M..head whose
tree lacks it while one of its parents has it. A path changed between M and head whose text at head has a line beginning with
seven `<`, `>` or `|` (the diff3 base) and then a space or the line end is a conflict left unresolved (forge/calibration.md
stood so in main; binary files are skipped; the `=` line alone is legal text, and so is an indented marker).
A kept side (L-513LOQ; forge/specs/20261224-landing-kept-side-spec.md): for every merge of M..head and every pair of its parents, git's
own merge of the pair is made again (merge-tree; attributes read at head). A path the merge holds, that git merges without
conflict, whose entry (mode, object id) differs from git's result and equals one parent's but not the other's, was kept. A non-merge
commit descending from the merge clears it: it holds git's result at the path, or its message has the line `kept: <path>`. A path
with a merge driver is named in a note, not judged here (the note for the owner-words registry says what is). The floor is git 2.43.0, measured on upstream builds: 2.40.0 refuses
--attr-source, 2.41.0 and 2.42.0 crash in merge-tree with it; each is "cannot judge", and only a span with a merge asks.
A reverted field (L-642HJZ; forge/specs/20261225-store-revert-check-spec.md): a field of an owner-words record (of either file,
forge/owner-words.yaml or forge/forge-words.yaml; a record is compared by id when it moved between the two) whose value at
head differs from M's and equals one it had earlier in M's history is red. R is the newest commit of that history that wrote M's
value; a commit of M..head descending from R with the line `kept: <record id>` clears the record. A shallow repository, a store
unparsable at M or head, or M's record not found in the history is "cannot judge"; a store unchanged since M is not judged here,
nor is one that holds a conflict marker at head: it is red by its marker lines, exit 1.
A record of M that stands in neither file at head is red on its own; a commit of M..head with the line `kept: <record id>` clears it.
Exit: 0 none of the five, 1 lost paths, markers, kept sides or reverted fields, 2 cannot judge (AR-27/AR-28: a bad ref or a git
error is named, never green).
What green means: on a PR, base is the PR base, so every merge of main that dropped a file is caught. On main's push, base is
the previous tip: a merge or fast-forward landing is judged, a squash landing is green for lost paths and kept sides (the PR
run is the gate), and a reverted field in it is red unless its message has the line `kept: <record id>`. On a branch
push, base is the branch's previous tip: a first-hop ours merge is green on its own push and red at the PR and at a branch
that takes it.
Door (AR-9): a deliberate removal is its own non-merge commit that deletes the path (git rm), after restoring it from the base.
A deliberate keep of one side is a commit after the merge (it may be empty) with the line `kept: <path>`.
Case: ccr-31bbe3ed-ng613n 514b3e8 merged main with ours and 15784d8 took it: 56 files gone, no warning.
"""
import argparse
import itertools
import json
import os
import re
import subprocess
import sys

import ci
import ratchets
import words
import worklist

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
SHOW = 50
MARKER = "^(<{7}|>{7}|[|]{7})([[:space:]]|$)"  # worklist.py::parse_store has a wider one: no line of a store begins so, a document's may
Refuse = ratchets.Refuse
# five settings of the automatic merge are pinned against local config: renames, directoryRenames, renameLimit, default and
# renormalize (reviews t-10961HJZ N1, t-10962HJZ F2); .git/info/attributes and a user-wide attributes file still apply
MERGE_TREE = ("-c", "merge.renames=true", "-c", "merge.directoryRenames=conflict", "-c", "merge.renameLimit=0", "-c", "merge.default=text",
              "-c", "merge.renormalize=false", "merge-tree", "--write-tree", "--allow-unrelated-histories", "--name-only", "-z", "--no-messages")
BUILT_IN = ("unspecified", "set", "unset", "text", "binary", "union")  # `merge` attribute values that name no driver


def git(root, *args, feed=None):
    """The text of one git call; feed is its stdin."""
    if feed is None:
        r = ratchets.git(root, *args)
    else:
        r = subprocess.run(["git", "-C", root] + list(args), input=feed.encode("utf-8"), capture_output=True)
    if r.returncode:
        raise Refuse("git %s: %s" % (" ".join(args[:2]), r.stderr.decode("utf-8", "replace").strip()))
    return ratchets.text_of(r)


def deleted_by_commits(root, span):
    out = git(root, "log", "--no-show-signature", "--no-merges", "--no-renames", "--diff-filter=D", "--name-only", "-z", "--format=", span)
    return set(p.lstrip("\n") for p in out.split("\0") if p.strip())


def merges_of(root, span):
    """[(sha, parents)] of the merges of span, oldest first in topological order, for both judgments that name an oldest merge."""
    out = git(root, "rev-list", "--merges", "--parents", "--topo-order", "--reverse", span)
    return [(sha, parents) for sha, *parents in (line.split() for line in out.splitlines())]


def first_merge(root, span, lost):
    """Oldest merge of the span whose tree lacks each lost path while a parent's tree has it (the merge that dropped it)."""
    trees, found = {}, {}

    def tree(sha):
        if sha not in trees:
            trees[sha] = set(ratchets.tree_names(root, sha))
        return trees[sha]

    for sha, parents in merges_of(root, span):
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


def auto_merge(root, head, ours, theirs):
    """(tree, conflicted paths) of git's own merge of two parents. A merge driver may print lines before the tree id."""
    r = ratchets.git(root, "--attr-source=" + head, *MERGE_TREE, ours, theirs)
    fields = ratchets.text_of(r).split("\0")
    tree = fields[0].split("\n")[-1]
    if r.returncode not in (0, 1) or not re.fullmatch("[0-9a-f]{40}|[0-9a-f]{64}", tree):
        raise Refuse("git merge-tree: %s (needs git 2.43.0 or newer; this is %s)" % (
            r.stderr.decode("utf-8", "replace").strip() or "exit %d" % r.returncode, git(root, "--version").strip()))
    return tree, set(fields[1:]) - {""}


def differing(root, old, new):
    """{path: status letter} of the paths whose entry (mode, object id) differs between two tree-ish."""
    f = git(root, "diff-tree", "-r", "-z", "--no-renames", "--ignore-submodules=none", "--name-status", old, new).split("\0")
    return dict(zip(f[1::2], f[0::2]))


def kept_sides(root, head, sha, parents):
    """[(path, parent number from 1, git's tree of the pair)] of merge sha, pair by pair in parent order."""
    found = []
    for i, j in itertools.combinations(range(len(parents)), 2):
        tree, conflicted = auto_merge(root, head, parents[i], parents[j])
        off = [p for p, status in differing(root, tree, sha).items() if status != "D" and p not in conflicted]
        if off:  # kept from the parent the merge does not differ from, when it differs from exactly one
            from_i, from_j = differing(root, parents[i], sha), differing(root, parents[j], sha)
            found += [(p, (j if p in from_i else i) + 1, tree) for p in off if (p in from_i) != (p in from_j)]
    return found


def brought_back(root, tree, commit_trees):
    """A predicate: does some tree of commit_trees hold a path with tree's entry (absent equals absent)? One call for all of them."""
    asked = ["%s %s" % (tree, t) for t in dict.fromkeys(commit_trees)]
    out = git(root, "diff-tree", "--stdin", "-r", "-z", "--no-renames", "--ignore-submodules=none", "--name-only",
              feed="".join(line + "\n" for line in asked))
    differs = []
    for token in out.split("\0"):  # git prints each asked line, then its differing paths; the lines come in the order asked
        while len(differs) < len(asked) and token.startswith(asked[len(differs)] + "\n"):
            token = token[len(asked[len(differs)]) + 1:]
            differs.append(set())
        if token:
            if not differs:
                raise Refuse("git diff-tree: an answer before the first tree pair")
            differs[-1].add(token)
    if len(differs) != len(asked):
        raise Refuse("git diff-tree: %d of %d tree pairs answered" % (len(differs), len(asked)))
    return lambda path: any(path not in d for d in differs)


def declared_in(messages):
    """What the whole `kept: ` lines of the messages name: a path for a kept side, a record id for a reverted field."""
    return set(line[len("kept: "):] for m in messages for line in m.split("\n") if line.startswith("kept: "))


def uncleared(root, head, sha, found):
    """The rows of found that no non-merge commit descending from merge sha clears."""
    f = git(root, "log", "--no-show-signature", "--encoding=UTF-8", "-z", "--no-merges", "--ancestry-path",
            "--format=%T%x00%B", "%s..%s" % (sha, head)).split("\0")
    trees, messages = f[:-1:2], f[1::2]
    declared = declared_in(messages)
    left = [row for row in found if row[0] not in declared]
    back = {tree: brought_back(root, tree, trees) for tree in set(row[2] for row in left)}
    return [row for row in left if not back[row[2]](row[0])]


def merge_drivers(root, head, paths):
    """{path: driver name} of the paths whose `merge` attribute at head names a driver."""
    if not paths:
        return {}
    f = git(root, "check-attr", "-z", "--stdin", "--source=" + head, "merge", feed="".join(p + "\0" for p in paths)).split("\0")
    return {path: value for path, value in zip(f[0::3], f[2::3]) if value not in BUILT_IN}


def kept(root, mb, head):
    """(red rows, note lines) for the paths a merge of mb..head kept from one parent; each path named with its oldest such merge."""
    hits = {}
    for sha, parents in merges_of(root, "%s..%s" % (mb, head)):
        found = kept_sides(root, head, sha, parents)
        if found:
            for path, number, _ in uncleared(root, head, sha, found):
                hits.setdefault(path, (sha[:8], number))
    drivers = merge_drivers(root, head, sorted(hits))
    rows = ["%s  (merge %s kept its parent %d's text)" % ((p,) + hits[p]) for p in sorted(hits) if p not in drivers]
    notes = ["landing: note, %s kept one side at merge %s, %s: merge driver %s" % (
        p, hits[p][0], "only values the merge base holds are judged here" if p in words.REGS else "not judged here", drivers[p])
        for p in sorted(drivers)]
    return rows, notes


def stored(root, rev, point, door=""):
    """({id: record}, {id: path}) of both registries at rev; an unreadable one is "cannot judge", never an empty store."""
    held, error = worklist.words_at(root, rev)
    if error:
        raise Refuse("%s at %s: %s%s" % (error[0], point, error[1], door))
    records, where = {}, {}
    for path, rows in held.items():
        for record in rows:
            records[str(record.get("id"))], where[str(record.get("id"))] = record, path
    return records, where


def history(root, mb):
    """{record id: [(commit, record)]}, newest commit first (topo order): every version of a record that an added line of mb's
    history holds, one record per line. --full-history keeps the side branches; --root, the first commit under local config."""
    out = git(root, "log", "--full-history", "--topo-order", "--diff-merges=first-parent", "--root", "-p", "-U0", "--text",
              "--no-ext-diff", "--no-textconv", "--no-color", "--no-show-signature", "--format=commit %H", mb, "--", *words.REGS)
    found, sha = {}, None
    for line in out.split("\n"):  # not splitlines: a record may hold U+2028
        if line.startswith("commit "):
            sha = line.split()[1]
        elif line.startswith("+  {"):
            try:
                record = json.loads(line[1:].rstrip("\r ").rstrip(","))
            except ValueError:
                continue
            found.setdefault(str(record.get("id")), []).append((sha, record))
    return found


def messages_of(root, *spec):
    return git(root, "log", "--no-show-signature", "--encoding=UTF-8", "-z", "--format=%B", *spec).split("\0")


def went_back(root, mb, head, old, new, where):
    """The red rows of the record fields whose value at head differs from mb's and stood earlier in mb's history."""
    changed = [(i, f) for i in old if i in new for f in {**old[i], **new[i]} if old[i].get(f) != new[i].get(f)]
    if not changed:
        return []
    if git(root, "rev-parse", "--is-shallow-repository").strip() != "false":
        raise Refuse("a shallow repository: the history of %s is cut short (fetch the whole history)" % words.REG)
    versions, rows = history(root, mb), []
    for i, f in changed:
        seen = versions.get(i, [])
        if all(record != old[i] for _, record in seen):
            raise Refuse("record %s at the merge base %s is not among the versions its history holds" % (i, mb[:8]))
        if all(record.get(f) != new[i].get(f) for _, record in seen):
            continue  # a new value
        wrote = next(sha for sha, record in seen if record.get(f) == old[i].get(f))
        if i not in declared_in(messages_of(root, "--ancestry-path", "%s..%s" % (wrote, head), "^" + mb)):
            rows.append("%s %s: %s at head, %s at the merge base %s (%s)" % (
                i, f, json.dumps(new[i].get(f))[:120], json.dumps(old[i].get(f))[:120], mb[:8], where[i]))
    return rows


def reverted(root, mb, head):
    """(rows of the fields that went back, rows of mb's records that stand in neither registry at head)."""
    old_ids, new_ids = ([git(root, "ls-tree", rev, "--", path).split()[2:3] for path in words.REGS] for rev in (mb, head))
    # the project's file born or lost (judge's first finding) or both files the same bytes: not parsed
    if not (old_ids[0] and new_ids[0]) or old_ids == new_ids:
        return [], []
    old, _ = stored(root, mb, "the merge base %s" % mb[:8],
                    " (if this branch is the repair, it lands by the Lead over this exit 2, named in the pull request)")
    new, where = stored(root, head, "head")
    gone = [i for i in old if i not in new]
    if gone:
        declared = declared_in(messages_of(root, "%s..%s" % (mb, head)))
        gone = ["%s (at the merge base %s)" % (i, mb[:8]) for i in gone if i not in declared]
    return went_back(root, mb, head, old, new, where), gone


def judge(root, base, head):
    """(lost [(path, merge)], marked [(path, line)], (kept rows, kept notes), (reverted rows, rows of records gone))."""
    base = ratchets.base_of(root, base, head)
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
    marked = markers(root, mb, head)
    # a marked store cannot parse: red by its lines, not exit 2
    back = ([], []) if set(words.REGS) & set(dict(marked)) else reverted(root, mb, head)
    return [(p, merges.get(p)) for p in lost], marked, kept(root, mb, head), back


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
        lost, marked, (sides, notes), (back, gone) = judge(a.root, a.base, a.head)
    except Refuse as exc:
        print("landing: cannot judge: %s" % exc)
        return 2
    code = red("path(s) in the base lost with no deleting commit:", ["%s  (first lacked at merge %s)" % (p, m or "not found") for p, m in lost],
               "restore the path from the base; if the removal was meant, restore it, then `git rm` it in its own commit.")
    code |= red("conflict marker line(s) in changed files:", ["%s:%d" % row for row in marked], "resolve the merge in that file, then commit it; a quoted marker is indented.")
    code |= red("path(s) a merge kept from one parent, dropping the other parent's edits:", sides,
                "bring the dropped edits back and commit; if the keep was meant, or newer edits are mixed in, add a commit after "
                'the merge (it may be empty) with a line "kept: <path>" for each path.')
    code |= red("record field(s) went back to a value it had earlier in the merge base's history:", back,
                "put the merge base's value back (git show <merge base>:<the registry the row names>) and commit; if the return was "
                'meant, add a commit after the merge or the return (it may be empty) with a line "kept: <record id>" for each record.')
    code |= red("record(s) of the merge base in neither registry:", gone,
                'restore it from the merge base; if the removal was meant, add a commit with a line "kept: <record id>".')
    for note in notes:
        print(note)
    if not code:
        print("landing: green, no path lost silently, no conflict marker in a changed file, no merge kept one side over the "
              "other's edits, no record field went back to an earlier value and no record left both registries (head %s)" % a.head)
    return code


if __name__ == "__main__":
    sys.exit(main())
