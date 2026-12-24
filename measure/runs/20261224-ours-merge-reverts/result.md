# L-513LOQ measure: merges that kept one side of a file and dropped the other side's clean edits

Date: 24.12.2026. Question of the record: how many `ours` merges in history reverted main's edits to a kept file,
which `forge/tools/landing.py` does not see (it judges dropped paths only).

## Method

`measure.py` (this folder) reads every two-parent merge reachable from the given refs. For each it asks git for the
automatic merge of the two parents (`git merge-tree --write-tree`, git 2.43.0 here) and compares it with the tree the merge
really has. A path that git merges cleanly, that the merge still holds, and whose blob in the merge equals one parent's
blob and differs from the automatic result is one where the merge kept that parent's text and dropped the other parent's
edits. A path git could not merge (a conflict) is a person's resolution and is not counted. A path the merge lacks is
landing.py's own class and is not counted.

The two sealed stores (`forge/worklist.yaml`, `forge/owner-words.yaml`) carry the merge driver `forge-store`. A run with
the driver on compares old merges with today's driver, so the stores are read with the driver off (`--driver-off`: a
store then always conflicts, as before the driver existed) and judged by hand below.

## Numbers

| scope | command | merges read | kept-ours paths (merges) | kept-theirs |
|---|---|---|---|---|
| main's history | `python -B measure/runs/20261224-ours-merge-reverts/measure.py --driver-off origin/main` | 513 (4 octopus skipped) | 0 (0) | 0 |
| main's history, driver on | `python -B measure/runs/20261224-ours-merge-reverts/measure.py origin/main` | 513 | 2 (2), both `forge/worklist.yaml` | 0 |
| every branch of origin (54 refs) | `python -B measure/runs/20261224-ours-merge-reverts/measure.py --driver-off --remotes=origin` | 783 (4 octopus skipped) | 36 (3) | 0 |

The two store paths of the second row (merges 59b3a2ba, 77c75c13) are no revert: every record line the other side added
or changed is present in the merge (the kept side was the later byte copy, as the first merge's message says); only the
seal line differs. Checked per line with `git diff -U0 <merge-base> <merge>^2 -- forge/worklist.yaml` against
`git show <merge>:forge/worklist.yaml`.

The three merges of the third row, none of them a store path:

| merge | date | message | kept-ours paths | paths of the second parent the merge lacks |
|---|---|---|---|---|
| 514b3e85 | 15.12.2026 | Merge main (piece 4, PR 109) into the session branch, ours: factory code lives in main | 15 | 56 |
| 92dea137 | 15.12.2026 | Merge main (piece 3 squash #107) into the session branch, keeping its tree | 17 | 47 |
| a9273847 | 20.12.2026 | Merge commit 'fa0ae5b7' into w/dash-int | 4 | 0 |

514b3e85 is the case landing.py was built on (its docstring); 92dea137 is its twin on the same branch. Both also lose
paths, so today's check is red on them, but it names only the lost files: the 15 and 17 kept files whose main edits were
reverted are not named, and restoring only the lost paths would turn the check green with them still reverted (the two
merges share 5 paths: 27 distinct files, and at that branch's head all 27 still hold a kept blob; re-review t-10961HJZ,
N4, its `held.py` run). a9273847 loses no path and is green
today; it was a deliberate keep (main's parking revert fa0ae5b7, declined by the branch it parked), so it is no loss.

## Answer

In main's own history: 0. Across the branches of origin: 3 merges kept one side over clean edits, 36 paths; 2 of them
(32 merge-and-path pairs, 27 files) were wrong and are red today only for their lost paths, 1 (4 paths) was right and is green today. Merges that
are green today and wrong: 0. The number of merges that reverted edits is above zero, so the record's "a check or a drop"
is a check; its measured false-red cost is 1 merge of 783.

Limits: merges of branches already deleted from origin are not read; octopus merges (4) are not read by this script (the
plan review's prototype read them pair by pair: 0 kept paths); a merge made with `-X ours` on a conflicting file is a
conflict here and is not counted.
