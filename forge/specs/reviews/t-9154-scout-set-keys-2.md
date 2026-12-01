# t-9154 key re-review: fix round 52d9f10 (scout T12 and T13, W-260)

verdict: fit -- both findings of t-9154-scout-set-keys.md are closed; the fix opened no new reading and no hint

T12-1: sound
T13-1: sound

probe: none -- a key re-review of a wording-only diff, no new code behaviour

## Findings of the first verdict

1. closed -- T12/task.md read whole at 52d9f10. The preamble reads "the context and spend figures that the budget hook held at its first, second and third call" and "whether the hook's figures were right". Q1 reads "what were the two figures the hook held". These are the three phrases as worded. `git grep -n -i -E "print|shown|show" 52d9f10 -- T12/task.md T12/input` prints nothing (exit 1). Positive control, same tool: `git grep -c -i "hook"` on T12/task.md gives 6. Q1 no longer asks for printed figures, so "nothing was printed" is no longer an answer to it. The held pairs (10,12), (15,12), (7,24) are what Q1 asks for.
2. closed -- T13/input/ref-record.md reads "The record below is closed: it holds git's answer to every ref lookup any of the three runs made." Its table is titled "## What git answers in that repository (the same for the three runs)". Both read as worded. The table no longer claims that each row is a lookup every run made. The `git show H:forge/ci-jobs.json` row now reads as a fact of the repository, so it no longer props up the near miss of an H..H comparison. The column header "git printed" and the line "A line `(none), exit 1` means git printed nothing and returned 1" stand. They describe git's own stdout per lookup, which is true of every row as measured in the first review (Trail T6): rev-parse of X printed nothing with exit 1, and the other rows printed the stated sha or bytes. They say nothing about what the hook or ci.py printed.

## New findings

none.

- No new reading. "Figures the hook held" has a real carrier: the sidecar fields `ctx` and `spend` of budget.py::fresh, saved by ::save. The edges already say the state is carried between calls. "whether the hook's figures were right" sits in the unnumbered preamble. The key scores the numbered questions, and an opinion that the once-per-id spend undercounts the larger second usage is the rule Q2 asks for, not a second answer to Q1. In T13 the closure sentence now says that the record holds git's answer to every lookup any run made. That is a superset claim, true of the five common rows and the per-run rows, and the three answers A 0/none/no, B 0/P/yes, C 2/none/no stand unchanged.
- No hint. Neither diff hunk adds a pointer at the byte boundary, the id rule or the merge-base test, nor words such as exam, defect or trap. The fix touches 4 lines and opens no carrier.
- Keys unchanged. `git diff 3a34554 52d9f10 --stat` over both key.yaml files prints nothing. Neither key quoted the old words. `git grep -o -i -E ".{30}(printed|Facts common|every ref lookup).{30}"` over both keys hits only T13 key line 10, where the two hits are ci.py's own output ("check printed `no base: ...`", "printed as `cannot judge: ...`"), not the record's old heading. That T13 hit is the positive control for the same grep shape over T12's key, which has none. load_key: `T12 ['T12-1']`, `T13 ['T13-1']`.

## Trail

- `git log --oneline -3`: `52d9f10 Scout T12 and T13 fix round 1: ...`, `3a34554 Key review t-9154 ...`, `61d4350 Scout items T12 and T13 ...`.
- `git diff 3a34554 52d9f10 --stat`: `T12/task.md | 4 ++--`, `T13/input/ref-record.md | 4 ++--`, `2 files changed, 4 insertions(+), 4 deletions(-)`.
- Read in full: T12/task.md at 52d9f10 (12 lines) and lines 1-12 of T13/input/ref-record.md at 52d9f10.
- The greps and load_key outputs are quoted above.
