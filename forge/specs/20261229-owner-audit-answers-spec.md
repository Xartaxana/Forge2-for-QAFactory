# Spec: the owner's answers to the audit (L-740CWD, L-742CWD; W-965CWD to W-970CWD)

designer: skip -- the texts follow six short answers of the owner; the Lead holds the facts, a plan critic reads this

Base: branch w/t-11616CWD at 1761a32f5, where the nodes of `20261229-report-proves-spec.md` and `20261229-what-earns-a-test-spec.md` stand.

## 1. Facts

- Passes no test holds: 11 in thin5-story-1, 10 in thin6-story-1, 0 in thin5-story-2; each has at least one non-empty file (21 of 21 a text, 15 of 21 also a picture). Counted over the records and the disk, 29.12.2026. So the proof exists; the requirements file did not name it.
- Green tests never seen red: 26 of 65 in thin5-story-2, 16 of 41 in thin6-story-1 (tests linked to an expected result, less those with a failed one). In thin5-story-1 every linked test file has a red, its rows being whole files.
- The old factory: every assert got the value a broken product would give (`probe_by_code.py`); the product's side was broken only when the critic doubted that the test looks at it. The new page `test-code.md` keeps both for the critic; the brief `story_check` narrows them to "take the riskiest, whatever your page asks of every test".
- Asked against built: `impact-analysis.md` and `check-selection.md` order both directions (missing and extra); no step of a story loads the first page, and the brief `story_plan`, step 3, orders only that a changed piece without a check be named. In the three runs the product's history held one commit, so nothing could be compared; the steps said so.

## 2. The changes

Changed after the plan critic (t-11620CWD, blocker) and three later words of the owner; what stands is section 5, and where it differs from A to E, section 5 holds.

A. Tries (W-965CWD: no duty for every bug, leave as it is). Every text of L-740CWD on tries goes back to what stood before it, in `craft/bug.md` (Outcome, Craft, Self-check, the critic's block) and `data/craft-pages.yaml`: "the evidence and the repro"; "Say how many times it reproduced. A failure seen once in a dirty state may be the stand."

B. Cause (W-966CWD: to search the code is not owed; which step breaks, and in which other scenarios the bug shows, is). In `craft/bug.md`, "Whatever the form, the bug carries", instead of "the cause in words, each statement with ... the readings tried": "the cause as a person can see it: which step breaks (without it, or with another value there, the fault does not come), and the other scenarios where it shows, each tried or marked not tried; a place in the code only when you met it, never owed; when the step cannot be told, `not established: <why>`". Outcome, Self-check and the critic's block say "the step that breaks and the other scenarios, or why not established". The example: "Cause: step 3, sending the form with a changed count: untouched, the same booking is right. The same fault with -1 and abc (the red run of the test) and from the phone page (evidence/e-14.png); in the admin's form: not tried." The section on manifestations stays the home of their detail.

C. Evidence at every expected result (W-967CWD). `trace.go::expected`: the last cell becomes `evidence: ...`, for a pass, a fail and any other outcome alike: each test with its assert; without one the files of its results' live evidence, else the output of its run; `by hand` before them where the check is by hand; the link's reason (`one look was enough: ...`) before them; `none` when nothing stands. The words `shown by:` go. `story_report`, step 2, needs no word more.

D. Tests seen to fail (W-969CWD: perhaps the old factory's mutation tests should return). `story_check`, question 3, instead of "Of the green ones take the riskiest, whatever your page asks of every test: copy it": "Of the green ones take each that proves something of a `main` target, then what you can of the rest, riskiest first; many in one run. Copy it". And after "leave the assert as it is, run it, keep the output, remove the copy.": "Give the wrong answer where the product answers (the service's reply on its way to the page, the stored data), not in the test's own expected value; a test that stays green goes back." The rest of the question stays.

E. Asked against built (W-970CWD). `story_plan`, step 3: "Read the change with the project's own version control or review tool, when there is one, by `%(task)s/pages/impact-analysis.md`, and hold it against the requirements both ways. What a requirement asks and the change does not do, wholly or in part, is a `findings` row that begins `Not built:`; its check stands all the same. What the change does and no requirement asks for (a shared helper reworked, a default, a clean-up on the way) is one that begins `Beyond the story:`, with what else in the product uses it; those places get a target and a check that what worked before still works. Each has `files`. With one of either, one `Open question:` row for all of them: is it meant, should it go back, or is it tested as it is. A changed piece none of your checks covers is a `findings` row with `files`; a change you could not read is a finding that says what you tried."
`story_report`, step 3, after the sentence on requirements added later: "What begins `Not built:` or `Beyond the story:` stands in a part of its own, with what was checked of it; when the change could not be read, that part says that what was built was not held against what was asked."

## 3. Edges

| Case | What happens |
|---|---|
| the change is the whole product, or its history one commit | the finding "could not read" and the report's one line; no question |
| the ticket's branch holds other tickets' work too | beyond the story, named by its commits; one question |
| a refactoring with no visible effect | beyond the story; the places that use it are checked against the before |
| no version control at hand, only a diff file or a release note | read as the change |
| a requirement whose check fails because it was not built | a red with its bug, as today; `Not built:` was the warning, not a second bug |
| nobody to ask (night) | the row stays, the report says it |
| a test whose product answer cannot be replaced | said so, judged by reading, counted not seen |
| a long list of green tests | many in one run; what was not tried is named and counted |
| an expected result with a test and files | the test stands; its files are in the run |
| an old record | reads as today |

otherwise: `main` in no target -> the riskiest tests, as today; the project names its own mutation tool -> the critic may take it.
project differs: the project's own review tool and its own bug form come first. free agent: both pages serve a free request as before; no new duty there (W-968CWD). Harness: texts, one print.

## 4. Proof and size

`TestChain` red on the old cell, green on the new. Live: D and A to C by the next story on this package; E needs a product copy whose history holds a story's commit with a piece left out and a piece reworked beside it: planted for the live check of late requirements, read off the plan's rows and the report.
estimate: 10 lines of code changed, 0 new; five brief and page texts.

## 5. What was built

- B, C, D, E, F6 and the report's part: the critic's replacement texts, `forge/specs/reviews/20261229-owner-audit-answers-plan-review.md`, F1 to F6. D adds "Ask how this product could really break there" (W-973CWD: the main ones are checked the way the project could break). F7: the pointer to `impact-analysis.md` is not added.
- A, by W-971CWD instead of the old sentence: one reproduction from a clean start by the steps as written is enough; a count only when it comes sometimes; a step the fault does not need is not in the bug.
- The free request (W-972CWD): both briefs go back to their text before L-740CWD, with their golden file; the list of what was checked and passed is asked by `craft/report.md` alone, "in a testing request".
- The fixes of the code critic t-11618CWD: 2 to 5, 7, 8 and its "could go"; 1 and 6 fell away with the two words above.
- `evidence` cell: decided by the results of the deciding word; a run and a linked test give the tests; else the files, three at most; `not run` and no result give `none`.
