# landing.py: a merge that kept one side of a file and dropped the other side's edits (L-513LOQ)

One task, one file of code (`forge/tools/landing.py`) and its test (`forge/tests/test_landing.py`). The check is a new red
of an existing gate (the CI row `landing` and the pre-push run of the same row), so its premise is measured, its error
direction and awkward inputs are written here before code, and a critic reads this text as a plan.

## Premise, measured

`measure/runs/20261224-ours-merge-reverts/result.md`: over the 783 two-parent merges of every branch of origin, 3 merges
kept their first parent's text of 36 files that git would have merged cleanly, so the second parent's edits to those files
were dropped with no conflict and no commit saying so. Two of the three also lose paths (today's red names only those
paths); one (a9273847, 4 files) loses none and is green today. In main's own history the number is 0: the check guards
the road into main, as the lost-path check does.

## What is judged

M = merge-base(base, head), as today. For every merge X of `M..head` with exactly two parents P1, P2:

1. A = the automatic merge of P1 and P2: `git merge-tree --write-tree --name-only -z --no-messages P1 P2` (exit 0 clean,
   1 conflicts; its first field's last line is the tree id, the following fields are the conflicted paths).
2. A path is KEPT at X when all hold: X's tree holds it; it is not a conflicted path of A; X's blob differs from A's blob
   (or A lacks the path); X's blob equals the blob of exactly one parent, the other parent's blob differs (or that parent
   lacks the path).
3. A kept path is CLEARED when a non-merge commit of `X..head` changes it (the person's own commit about that file), or
   when the path carries a `merge` attribute naming a driver (`git check-attr merge`: any value other than `unspecified`,
   `set`, `unset`, `text`, `binary`, `union`): a driver's file is judged by its own tool (the two sealed stores are checked
   by `worklist.py check` and `words.py check`).
4. Every kept path not cleared is red:
   `landing: red, <n> path(s) a merge kept from one parent, dropping the other parent's edits:` then one row per path
   `<path>  (merge <sha8> kept its first|second parent's text)`, then
   `door: bring the dropped edits back into the path and commit; if dropping them was meant, say so in a commit of its own that changes the path after the merge.`
   The rows go through the existing `red()` (the 50-row cap, the `door:` line); exit 1 as for the two existing reds.
5. The green line names the third thing too: `landing: green, no path lost silently, no conflict marker in a changed file
   and no merge kept one side over the other's edits (head <head>)`.

## Error direction

A false red stops a push or a PR on a merge that was right; a false green lets main's edits vanish unseen. The second is
the failure the record names, so in doubt the check is red and the door is cheap (one commit that touches the path).
Named cases and their side:

- A conflict resolved wholly to one side: green. Git stopped and a person chose; the check cannot tell a right choice from
  a wrong one, and a red on every conflict resolution would be noise.
- A hand edit inside the merge (the blob equals neither parent): green. Not this class.
- A deliberate keep (the branch declines main's change to a file): red until a non-merge commit after the merge changes
  the path. This is the cost: one commit. It mirrors the lost-path door (AR-9: a deliberate removal is its own commit).
- A later merge of the same span that brings the dropped edits back: still red (no non-merge commit changed the path).
  Accepted: rare, and the door still opens it.

## Awkward inputs

- No merge in the span: `merge-tree` is never called; green as today.
- An octopus merge (three or more parents): not judged for this class; one line `landing: note, merge <sha8> has <n>
  parents: its kept sides are not judged`, exit unchanged. (4 of 787 merges in history.)
- `git merge-tree --write-tree` unknown to the local git (before 2.38), or any other exit than 0 or 1: `landing: cannot
  judge: git merge-tree: <stderr>`, exit 2 (AR-27/AR-28: never green). Estimate, not verified: the owner's Git for Windows
  is 2.38 or newer; the Actions runner is.
- A merge driver that prints on stdout (the store driver prints `merged forge/worklist.yaml: <n> records` before the tree
  id): the tree id is the last line of the first field.
- A path with a newline or a non-ASCII name: `-z` everywhere; names decoded as the file's other git calls do
  (`ratchets.text_of`).
- A criss-cross merge (several merge bases): git's own recursive merge decides A; nothing is added here.
- A binary file, a symlink, a mode change with the same blob: blobs are compared by id; a mode-only difference is not this
  class.
- A rename on one side: the old path X still holds with one parent's blob and A lacks is a kept path (the rename was
  dropped): red, correctly.
- More than 50 red rows: the existing cap line.

## Invariants the position must keep

The new judgment runs after the two existing ones and never changes their rows; a `Refuse` from it is exit 2 for the
whole run (an unknown never passes); `judge()` keeps returning the lost and marked lists as today (tests call it through
the CLI). No new file, no new CI row, no new config key.

## Test rows (strongest first; the builder writes top-down within the test budget)

Expected values come from this spec, never from the code.

1. Red-before: `main` edits `k.txt`; branch `b`, cut before that edit and touching another file, merges main with
   `-s ours`. `--base main --head b` is exit 1, names `k.txt`, the merge's short id and `first parent`. (Today: exit 0.)
2. The same with one more non-merge commit on `b` that changes `k.txt`: exit 0.
3. Both sides edit the same line of `k.txt` and the merge resolves the conflict to ours: exit 0.
4. A clean real merge (git's own result): exit 0.
5. `k.txt` carries `merge=mydriver` in `.gitattributes`: exit 0.
6. The mirror: a merge whose tree keeps the second parent's `k.txt` over the first parent's clean edit (built with
   `git commit-tree`): exit 1, `second parent`.
7. A hand edit inside the merge (neither parent's blob): exit 0.
8. An octopus merge: the `note` line, exit unchanged.

## Axes (forge/siblings.md), for the commit

Filled by the builder from the map, one line per axis; the coordinator's reading: the detector is the CI row `landing`
(already registered); the skip answer is the pre-push and CI row (code on the path); no new store, form or role duty.
