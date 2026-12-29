# Re-review: the fix of t-11654CWD's findings (t-11657CWD, `75d8263a9..3f4af3911` on w/t-11650CWD)

**w/t-11650CWD: fit_with_fixes -- the three blockers are gone and nothing blocks; R1 to R4 are to be fixed before merge.**

- briefs on runs (F1, F2, F4 to F6): fit
- `asked` in the report brief and `openEntries`: fit_with_fixes -- R1, R2
- test row: fit_with_fixes -- R3
- free request: fit_with_fixes -- R4

## V1: the first review's findings

Compared by script: each `new` text of F1, F2, F4 to F6 stands in its entry, word for word.

- F1: closed. `story_plan_check` step 2 measures by the page alone. "The page it sends to" can be opened: every craft page is copied to the request's `pages/` (`record.go::craftFiles`).
- F2: closed. The paragraph on answers sends back to step 2.
- F3: closed at its source, step 5 of the report brief; the left-over case (a report with nothing to ask) too. New faults: R1, R2.
- F4: closed, `part_check_again` step 4.
- F5: closed, `part_check_return`.
- F6: closed, `story_plan`.
- F7: closed. The new sentence of `story.md` is true, with other words than the review's, which the changed F3 needs; the spec's "word for word" is not exact there.
- F8: closed, spec and commit; one clause is false: R2.

## V2: the cuts

- C1 to C11 are all in, each old passage gone from its entry. C1: four bullets stand under "four questions".
- C2, C3, C5 to C11: nothing lost. C6 and C7 rest on the critic's opening and question 3, which the same brief carries. C11 rests on step 6 ("after every row you added").
- C4: the first review's ground is not exact. That the person is not shown `Plan changed:` rows stands only in the critic's brief now, not in step 5 of the reader's. No fix: step 5 sends every doubt to the person anyway.
- Around the fix one word no longer agrees: "the last entry says how many" while asked entries follow the ten (in R1).

## V3 to V6

- V3, readers of `questions_open`:
  - `openList`: only asked entries give an empty text, so no question is written and the request closes. Right.
  - closing print (`openQuestions`): shows them, also after a stop. Right.
  - gates (`notLists`): judge only that it is a list. Right.
  - last turn's answers: the list is asked once a stage. Right.
  - ceiling with no `save.json`: `askedText` still prints the question. Right.
  - page: the first report is right while asked entries stand last; after the last turn wrong, R1.
- V4: the form shows no such field; the sentence gives key and value and follows the form, so it is enough. A string "true", or a plain-text entry, is asked once more. A mark on a question nobody was asked: R2.
- V5: a free request keeps the question and asks it twice, or may drop it: R4. After `without` no list is asked at all (`unattended`).
- V6: only one side. The row holds `true` and a missing field, no other value: R3.

## Findings

1. **R1, before merge.** `factory/tools/dashboard/testing.go::questions` numbers an entry without `number` by its place. Input: a list of 2 and one asked entry; the person answers 1. The last turn writes `[{"number": 2}, {"asked": true}]`; the page shows two rows numbered 2. With 1 to 3 asked and only 3 left, the asked one becomes 2, the number of a question already answered.
2. **R2, before merge.** Spec: a slip "never hides a question". It does when `"asked": true` stands on a question nobody was asked: it is left out of the list and shows only as open. Tie the mark to what the brief shows as asked, and correct the spec.
3. **R3, before merge.** The mutant `m["asked"] != nil` survives, so `"asked": false` or `"yes"` could hide a question with the test green, against the spec's own `otherwise`.
4. **R4, before merge.** The free request is the twin and owes the same (RULES.md, A change finds its twins); the spec's "not touched" gives another reason. Its last brief asks for each question "the person did not decide yet", while the block above calls the asked one "closed: do not ask it again" (`askedText`). Followed one way it is asked twice, the other way it is lost from the list and the page. That a performer does either is an estimate, not verified. The code already serves it; only words are missing.

## Replacement texts

Each old passage was found exactly once in its entry (decoded text).

**R1, R2** `performer story_report` (+71, +4)
- old: `A question put to the person before the report, which they left undecided or went on without, is an entry too, after all the others and beyond the 10, with "asked": true: it stands`
- new: `A question that stands above under Asked and answered so far, which the person left undecided or went on without, is an entry too, after all the others and beyond the 10, with "asked": true and "number": <the next one no other question has>: it stands`
- old: `When more are left, the last entry says`
- new: `When more are left, the last of the 10 says`

**R2** spec, `otherwise:`
- old: `so a slip asks once too often and never hides a question.`
- new: `so that slip asks once too often; "asked": true on a question nobody was asked keeps it out of the list, and it shows only as open in the closing print and on the page.`

**R3** `run_test.go`, `TestQuestionEntriesReadAsText`, first entry
- old: `"waits_for":"you"},"second?"`
- new: `"waits_for":"you","asked":"yes"},"second?"`

**R4** `performer free_final` (+215, +4)
- old: `an answer above settles is left out. The`
- new: `an answer above settles is left out. One the person was asked during the work and left undecided comes after all the others and beyond the 10, with "asked": true and "number": <the next one no other question has>: it stays open and is not asked again. The`
- old and new of "the last entry says": as in R1.

**R4** `performer free_execute` (+162), for the route that ends with the work
- old: `are carried into it; empty when none.`
- new: `are carried into it; one the person was asked and left undecided is last, as {"text": "<the question>", "asked": true, "number": <the next one no other has>}, and is not asked again; empty when none.`

replacement texts: R1 to R4 re-read; not re-read: none. Traced, not run: R1 on lists of 2 and 3 and on more than ten; R3 on the code (listed) and on the mutant (dropped, red).

## Standing lines

- class completeness: walked every reader of the field in `factory/`, the story's first and last report turn, the free routes; the planner's own `answer` route keeps an undecided question and may ask it once more, nothing is lost
- project differs: answered, true. free agent: answered, no worse; with R4 a free request gets the same
- harness: answered, true. one road: fit with R4 (one field, one reader, both flows); no language, runner or project named
- otherwise: tried `asked` missing, `true`, a string, a plain-text entry, a false mark (R2)
- variety: fit -- an unknown value of `asked` is asked, no stage stops
- DUPLICATION AND CONSISTENCY: none found: `questions_open`, `openEntries`, `journal.Question(` grepped over `factory/`; one place skips
- CODE QUALITY: none found: three lines, no new function
- Tests (Q5): R3; no duplicate row, no new file. Ratchets: not read, the branch has no pull request (`gh pr list`: `[]`)
- hygiene: LF kept. Start load recounted: +452 over seven entries, as the spec says; R1 and R4 add 456
- request to the Lead: the tail of `go_checks.py staticcheck`, owed by a diff with Go code, was not attached

## Trail

- Read: the five given files, the fix diff, entries `story_plan_check`, `story_report`, `part_check_again`, `part_final_again` whole, `critic` and the free entries in part; `ask.go`, `run.go`, `state.go`, `brief.go`, `record.go`, `testing.go` at the readers.
- `go -C factory test -count=1 -run 'TestQuestionEntriesReadAsText|Brief' ./tools/free`: `ok  	factory/tools/free	7.263s`; `./tools/rows`: `ok  	factory/tools/rows	28.883s`.
- Probe, `mutate_once.py --root` the worktree, `ask.go`, `TestQuestionEntriesReadAsText`: `== true` to `!= nil`: `outcome: survived`; `== true` to `== "never"`: `outcome: killed` (`4. asked before?` in the list). Unmutated control: PASS.
- `git status --porcelain` of the worktree before and after: nothing printed.
