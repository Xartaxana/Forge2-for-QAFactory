# landing.py: a merge that kept one side of a file and dropped the other side's edits (L-513LOQ)

Revision 2, after the plan review `forge/specs/reviews/20261224-landing-kept-side-plan.md` (t-10958HJZ: blocker, F1-F10).
One task: `forge/tools/landing.py`, its test `forge/tests/test_landing.py`, and the landing.py row of
`forge/mechanisms.json` (its `protects` text names the judgments). The check is a new red of an existing gate (the CI row
`landing` and the pre-push run of the same row), so its premise is measured, its error direction and awkward inputs are
written here before code, and a critic reads this text as a plan.

## Premise, measured

`measure/runs/20261224-ours-merge-reverts/result.md`: over the 783 two-parent merges of every branch of origin, 3 merges
kept their first parent's text of 36 files that git would have merged cleanly, so the second parent's edits to those files
were dropped with no conflict and no commit saying so. In main's own history the number is 0.

- 514b3e85 and 92dea137 (15 and 17 files) also lose paths, so today's check is red on them, but it names only the lost
  paths. Restoring only those would turn today's check green with 32 files of main's edits still reverted; at the head of
  that branch 12 of them still hold the kept blob.
- a9273847 (4 files) loses no path, is green today, and was a deliberate keep (main's parking revert declined by the
  branch it parked). It would turn red: the measured false-red cost is 1 merge of 783, opened by one commit (the door).

Decision (the coordinator, until the owner's word): the check is built. The gain is the 32 reverted files today's red
does not name; the cost is one declared commit on a deliberate keep.

## What is judged

M = merge-base(base, head), as today. An entry is a path's (mode, object id) in a tree; a dropped mode change is a kept
side like any other. For every merge X of `M..head` and every pair of its parents (Pi, Pj), i < j (a two-parent merge has
one pair; a merge with more parents is judged pair by pair):

1. A = the automatic merge of the pair:
   `git -c merge.renames=true -c merge.directoryRenames=conflict merge-tree --write-tree --allow-unrelated-histories --name-only -z --no-messages Pi Pj`.
   Exit 0 or 1 counts only when the last line of the first NUL-separated field is a full object id (a merge driver may
   print lines before it); the following fields are the conflicted paths. Anything else is `cannot judge`, exit 2.
2. A path is KEPT at X from parent k (k = i or j) when all hold: X's tree holds the path; it is not a conflicted path of
   A; X's entry differs from A's entry (or A lacks the path); X's entry equals Pk's entry and the other parent of the
   pair has a different entry or none.
3. A kept path is CLEARED when a non-merge commit C that descends from X
   (`git log --no-merges --ancestry-path X..head`) either
   (i) has at the path the same entry as A (absent equals absent): the dropped edits are back; or
   (ii) has in its message a line `kept: <path>` (the whole path, nothing else on the line): the keep, or a restore
   mixed with newer edits, is declared.
   A commit that merely changes the path does not clear it, nor does a commit that came in through a later merge.
4. A kept path whose `merge` attribute at head names a driver is not judged here. Attributes are read at head:
   `git check-attr -z --stdin --source=<head> merge` over the kept paths only; a failure of that call is exit 2. A value
   other than `unspecified`, `set`, `unset`, `text`, `binary`, `union` is a driver. Each such path prints
   `landing: note, <path> kept one side at merge <sha8>, not judged here: merge driver <name>`, exit unchanged. (The two
   sealed stores' own gate is `worklist.py check --base`: ids of both stores, history of the work list; a reverted change
   inside an owner-words record is covered by no check, a known gap named in the pull request.)
5. Every kept path neither cleared nor skipped is red, one row per path, naming the oldest such merge:
   `landing: red, <n> path(s) a merge kept from one parent, dropping the other parent's edits:` (n counts paths), rows
   `<path>  (merge <sha8> kept its parent <k>'s text)` with k the parent's number from 1, then
   `door: bring the dropped edits back and commit; if the keep was meant, or newer edits are mixed in, add a commit after the merge (it may be empty) with a line "kept: <path>" for each path.`
   The rows go through the existing `red()` (the 50-row cap, the `door:` line); exit 1 as for the two existing reds.
6. The green line names the third thing: `landing: green, no path lost silently, no conflict marker in a changed file and
   no merge kept one side over the other's edits (head <head>)`.

Where the code lives: a new function `kept(root, mb, head)` returning the red rows and the note lines; `judge()` returns
it as a third item (its only caller is `main()`); `judge()` does not absorb the new body. The module docstring and the
`protects` text of the landing.py row of `forge/mechanisms.json` name the third judgment and the `kept:` door.

## Error direction

A false red stops a push or a pull request on a merge that was right; a false green lets main's edits vanish unseen. The
second is the failure the record names, so in doubt the check is red, and the door is one commit, which may be empty.

- A conflict resolved wholly to one side: green. Git stopped and a person chose. Exception: git lists a conflict under the
  new name of a renamed path; a resolution that keeps the old name is red and is declared by the door.
- A hand edit inside the merge (the entry equals neither parent's): green. Not this class.
- A deliberate keep: red until a commit descending from the merge declares it with `kept: <path>`.
- An edit of the kept path for another reason, or main's own later commit arriving by a later merge: still red.

## Awkward inputs

- No merge in the span: `merge-tree` is never called; green as today.
- Unrelated histories: merged with `--allow-unrelated-histories` (git would exit 128 without it and no commit could help).
- git older than 2.38 (`merge-tree --write-tree`), or older than the `--source` option of `check-attr` (estimate, not
  verified: 2.40; the builder measures the floor on git's own documentation or `git check-attr -h` and writes it in the
  docstring): `landing: cannot judge: git <subcommand>: <stderr>`, exit 2 (AR-27/AR-28: never green). The attribute call
  runs only when a kept path exists. Estimate, not verified: the owner's Git for Windows is newer; the Actions runner is.
- Local git config must not move the verdict: the two `-c` settings of rule 1.
- A path with a newline or a non-ASCII name: `-z` everywhere; names decoded as the file's other git calls do.
- A criss-cross merge (several merge bases): git's own recursive merge decides A.
- A binary file, a symlink: entries are compared by (mode, object id).
- A path kept at two merges: one row, the oldest merge not cleared; each (merge, path) is cleared by itself.
- More than 50 red rows: the existing cap line.

## Invariants the position must keep

The new judgment runs after the two existing ones and never changes their rows; a `Refuse` from it is exit 2 for the whole
run (an unknown never passes). No new file, no new CI row, no new config key.

## Test rows (strongest first; one module world, every row a branch of it; the builder writes top-down)

Expected values come from this spec, never from the code. Budget cuts drop row 9 first, then row 8.

1. Red-before: `main` edits `k.txt`; branch `b`, cut before that edit and touching another file, merges main with
   `-s ours` (X). `--base main --head b` is exit 1, names `k.txt`, X's short id and `parent 1`. (Today: exit 0.)
2. After X, main edits `k.txt` again and `b` merges main cleanly: exit 1 (main's own commit does not clear).
3. A later commit on `b` changes another line of `k.txt`: exit 1 (an incidental edit does not clear).
4. An empty commit on `b` with the line `kept: k.txt`: exit 0.
5. A commit on `b` that restores git's own result for `k.txt`: exit 0.
6. `k.txt` carries `merge=mydriver` in `.gitattributes` at head, with a branch other than the judged one checked out:
   the `note` line, exit 0.
7. An octopus merge made with `-s ours` over two branches that each edit a kept file: exit 1, the parent's number named.
8. Both sides edit the same line and the merge resolves the conflict to ours: exit 0.
9. A hand edit inside the merge (neither parent's entry): exit 0.
Also, where the budget allows: a mode-only drop (main makes a file executable, the ours merge keeps 100644): exit 1.

## Axes (forge/siblings.md), for the commit

Axis 1 (one road for one action): the judgment has one home, landing.py, called alike by pre-push and the CI row;
`measure.py` of the run folder is a one-off measure, not a second road. The detector is the CI row `landing` (registered);
the skip answer is the pre-push and CI row (code on the path); no new store, form or role duty.
