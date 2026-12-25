# Re-review of the thin-pass files (D-4): the fix commit 782e3db1

Critic t-11032WZE, 25.12.2026. Tree: `/home/user/wt/t-11020WZE`, diff `8b1d759a..782e3db1` (seven files). Measured against `20261225-thin-pass-files-review.md` and rows 18 and 19 of `20261225-launcher-track-decisions.md`.

**Verdict: fit.** F1 to F9 are fixed; nothing blocks and no fix remains.

## Empirics: the price (run before the diff was read)

The first review's hand fixture, pointed at this tree:

| row | by hand, USD | script |
|---|---|---|
| sources | 0.30602 | 630.0 s, 0.306020 |
| report | 0.20000 | 240.0 s, 0.200000 |
| the leading agent | 0.13200 | 0.132000 |
| total | 0.63802 | 0.638020 |

`arm.session_money` on the same home: 0.63802. Nanosecond stamps give the same table.

| world | output now |
|---|---|
| worker 2's first message names no brief | sources 0.270020, report 0.200000, leader 0.132000 (unchanged), `subagents naming no brief` 0.036000, total 0.638020, then `subagent transcripts naming no brief: 1; the stage rows are lower bounds` |
| a helper that names no brief | stages and leader as in the hand table, the new row 0.200000, total 0.838020 = `session_money`, the same line |
| a brief of `report` with no `stage_start` row | `unmeasured: a brief of stage report, which has no stage_start row` |
| a worker later given another stage's brief (plain string, and a text block) | `unmeasured: one transcript names briefs of report and sources` |
| a new harmless row kind | the hand table |
| a row with no kind | ``unmeasured: a row of stages.jsonl with no `kind` `` |

Neighbours walked. The hand table comes back for: another stage's brief named only in a tool result, the brief named only in a worker's second message, a brief named in the leader's chat, a helper with no calls. `unmeasured` comes for: a stage whose only worker names no brief, a helper with no rate, a helper sharing the leader's message id, stages launched as own sessions, a stage with no tokens.

In each world with a printed split, the rows sum to the recount total, with calls in the new row too.

## Verdict lines, one per fix

- F1: fixed -- a row of its own, the lower-bound line, the leader's row untouched; a brief of a stage with no start row is unmeasured (row 18)
- F2: fixed -- every user message is read, tool results are not
- F3: fixed -- `ROW_KINDS` is gone, only a missing `kind` stops the split
- F4: fixed -- precondition 3 carries the WAITING text and its check word for word
- F5: fixed -- the `Test-Path` line stands in precondition 4
- F6: fixed -- both blocks run from `@'` to `'@ | python -B - $d` at column 0 inside a fence; the bodies taken out of the runbook each found their planted line
- F7: fixed -- `git ls-files --others --exclude-standard` and the sentence in step 8
- F8: fixed -- the row and the wider glob are in; the duplicate marker check left `test_thin_pass.py`, its behaviour is checked by `test_prompt_templates.py`
- F9: fixed -- the sentence stands under "Not proven here"
- measure/mybooks/answers/README.md: fit -- the newest full owner version of `truth.yaml` (v2026-11-05-owner) marks exactly 2, 4, 5, 6, 7, 8, 19, 22 `owner_decides`, eight cards; v2026-12-23-owner calls card 20 a bug. Precondition 8 of part D is met
- forge/tests/test_score.py, the badseed line: fit -- only `newline="\n"`, as the fixture's other `patch.diff` write has; no expectation changed
- mechanisms row: fit -- none added, as row 19 says
- tests: fit -- the new rows are at the script's door; expected prices come from the hand table and the 2 USD rate. The new test file on the old script: 5 failed, 8 passed, each failure an assertion on the claimed behaviour, none an import error
- added logic: none beyond the verdict and row 18. The brief pattern no longer depends on the known stages, which the "no start row" refusal needs; the count in the lower-bound line is its only extra.
- DUPLICATION AND CONSISTENCY: none found -- `BRIEF` matches the one writer of the name (`next.go:186`, `briefs/%d-%s.md`), the same on `w/story-flow`; the usage mapping kept by F3 is unchanged
- CODE QUALITY: none found -- the longest function touched is under 25 lines, nesting within 3
- one road / factory node: n/a -- nothing under `factory/` changes
- otherwise / VARIETY: fit -- unnamed subagent, unknown stage, unknown kind and missing kind each end in a printed row or a reason, exit 0
- class completeness: walked message form and order, transcript owner, empty helper, rate, shared id; no leftover
- Cyrillic: none added outside `answers/README.md`, which is Russian; in `seeded/` only `prompt-story.md` lines 10-14, as the first review allowed. No CRLF in the seven files

## Not proven

- The PowerShell paste of steps 9 and 10: no `pwsh` here. Column 0 and the bodies are checked, the paste is not.
- The form in which the harness stores a message sent to a running subagent (open since the first review).

## Trail

- Read: the header, the first review, decisions rows 15 to 21, the diff, `stage_cost.py`, `runbook.md`, both READMEs; part D and `truth.yaml` by search.
- DoD: `python -B -m pytest forge/tests/test_thin_pass.py forge/tests/test_prompt_templates.py -q -p no:cacheprovider` -> `23 passed in 0.93s`. `forge/tests/test_score.py` alone -> `259 passed in 23.87s`. Together 282, the builder's number.
- probe: none -- the runner refuses the target (`--target must be a .py file under forge/tools, forge/hooks, forge/board, measure/tools`, `outcome: invalid`, one try on a clone; control there 13 passed). In its place, the new test file ran on the old script in a second clone, both by `git checkout`: the 5 failures above.
- F4's negative: `git grep` for `"flow"` and `"bug"` in `factory/tools/free` on `origin/main` and `origin/w/story-flow` finds nothing; the same search finds `"request-file"`.
- CI: the REST list of runs for 782e3db1 holds 0 runs (3713 without the filter), and no remote branch known here contains the commit. The branch needs its push and pull request.
- Scratch: `/tmp/claude-0/s/707928842598/scratchpad/t-critic-d4-2`. `git status --porcelain` of the reviewed tree prints nothing.
