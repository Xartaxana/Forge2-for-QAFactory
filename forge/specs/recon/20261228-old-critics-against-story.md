# What the old factory's critics judged, against the new story (L-714CWD, W-905CWD, W-906CWD)

The Lead's own targeted pass, 28.12.2026. Old: `C:/QAFactory/QAFactory/qa-factory/` at 8310d66: `agents/qa-case-critic.md` whole, `references/code-review-rubric.md` whole, `agents/qa-code-critic.md` from its line 30, `agents/qa-automator.md` and `agents/qa-failure-analyst.md` by a search for assert. New: branch w/story-road at d90cc67d7: `factory/data/free-stages.yaml` (steps, core pages), the critic's assignment in `factory/data/assignments.yaml`, `factory/craft/` pages test-code, automate, red-analysis, levels, check-selection by search.

## Who judges what today

- The story has two checkers, both after testing: the second tester (looks on the product) and one critic. The critic gets the pages test-code and automate only: not test-case, not check-selection.
- Nobody but the person judges the plan before testing. The old factory had a critic at the register, the plan and the cases, and one at the plan of the autotests before a line of them was written.
- Nobody judges the written cases against the page they were written by.

## Fit to carry over

| Old rule | Where it stood | New story |
|---|---|---|
| Merge candidates: lay cases or tests side by side by requirement and setup-and-action form; each pair that differs by one branch gets an answer, `merge` or `keep` with a reason (one red line could not tell them apart, or another level) | case critic, dimension 2b, "Anti-duplicate" | `levels.md` and `check-selection.md` say it to the author; the critic's question 2 asks only "is any test extra" |
| A new test where one can be extended by a step or an assert; a repeat of an existing test; the same setup and action not parametrised; a split made only over the number of expected results | code rubric, "On the plan" | the author's rule in `test-code.md` and `automate.md`; the critic does not ask it |
| Several inputs of ONE requirement (-1, 0, 1.5, "abc") are one case | case critic, dimension 2 | contradicted by `test-code.md`, "each invalid value is its own parameter" |
| An independent assert never stands behind one that can stop the test: the framework's non-stopping form, else before the red one, else the result is recorded as blocked by that check | automator; code rubric, dimension 6; code critic, "A Then hidden behind a red" | half: `test-code.md`, "Independent observations stay visible"; `red-analysis.md`, "Independent checks after the red are reordered or split". The record as blocked and the critic's question are missing |
| A soft check whose next read is junk behind a failure is a fault | code rubric, dimension 6 | missing |
| The red line names the expected result and the branch without opening the code | code critic | stands in `test-code.md` |
| Seed the defect: plant the fault the row is aimed at; would the case fail? | case critic, dimension 8 | the author's question on tests; not asked of the plan or the cases |
| Every requirement of the plan has a row or a reason; a level above the risk; a row with no hypothesis of what can break; a limit with no row at it and beyond it | case critic at the plan | the planner's own pages; no second reader before testing |
| A case: every step reachable from the one before, preconditions named, an expected result observable, no result that contradicts another source | case critic, dimensions 3, 7b, 7e, 8 | `test-case.md` for the author; no critic |
| An assert stricter than the requirement; an expected value with no source; a refusal that does not tell its cause | code rubric | stand in `test-code.md`, which the critic has |

## Not fit

Closed lists of verdict words, forms with ids and hashes, roll-call files, receipts, round counters, a probe tool per assert: they are the old factory's machinery (W-794CWD). A critic at every step: three more passes on every story, while the price already stands over five times the free agent's.

## The five behaviours neither story tested

By a search of both records (requirements, targets, checks, findings, assumptions, bugs), 28.12.2026; the same script finds the other behaviours, so an empty answer is not a miscalled tool. The list is from `forge/specs/reviews/20261228-thin-pass-4-tests-needed.md`, B5.

| Behaviour | story-1 | story-2 | Where it was lost |
|---|---|---|---|
| two moves of the guest's cart at once | in no row | a main target; one look by hand, "overlap not shown"; the check says "call merge twice" | a target weakened when it became a check |
| a free book ordered | in no row | in no row | extremes were taken of the entered field, never of the data the feature reads |
| a book added while the order is being placed | in no row | an open question, a requirement and a check; the check adds after the price is quoted, before paying | "while" became "before" |
| the line grows past the limit by adding again | the limit is tried in one request only | the same | the limit was tried on the request, not on what adds up |
| checkout says how many copies are left | the test asks the title only | the test asks "Insufficient stock" only; the number is required on the cart page only | the expected result asks less than the person needs, or no source asks it of checkout |

So the loss is at the plan and at the step from plan to check. `test-design.md` holds "Concurrent and repeated actions" and an edge "zero"; the planner has that page. No reader compared the checks with the targets before testing. The critic at the end asks "was every check done as the plan says", not "does the check still ask what its target asked".

Not measured: why each author left them out (the transcripts hold no reasoning); whether each is a bug by the key.

## The plan's critic, line by line (added after W-910CWD and W-911CWD)

Old: `agents/qa-case-critic.md` at S3 ("Where bugs hide", "Techniques", "Good outcome"), `references/coverage-design.md` by its first 140 lines, `skills/qa-story/phases/s3.md` by its critic lines. New: `factory/craft/check-selection.md`, "Self-check before you finish" and "How checked", at d90cc67d7. The page was carried over with a plan critic in mind and says "each self-check line is a criterion for the plan critic"; the story has nobody who reads it so.

| Old critic of the plan | On the page today |
|---|---|
| a unit of the sources with no requirement; a compound requirement; a boundary the text is silent on | yes, first line |
| plant the defect of the row's hypothesis: would the result fail? a row with no hypothesis | yes |
| a level higher than the risk needs, with no reason | yes |
| cases one branch apart; the same requirement twice | yes |
| the expected value's source read; the code is no source; a source that says the opposite | yes |
| one requirement walked from the source to the expected result, a lost word is a finding | yes, for the requirement; not for the plan's target |
| what the author doubted; an empty list as a claim; the one fact that voids the approach; quote, not paraphrase; what was not looked at | yes, "How checked" |
| each assumption: common logic, read from the code, or a business decision to be asked | yes, "How checked" |
| a requirement with no row and no reason | the gate and the first line |
| **a branch of the change no row walks** | asked of the planner (`story_plan`, step 3), of no reader |
| **a limit with no row at it and beyond it; a class of input with no row** | on `test-design`, as an author's rule |
| **a check weaker than its target** ("at once" to "twice") | nowhere |
| obligations with ids, receipts, revision marks, coverage deltas, two windows, a round budget | machinery, not taken |

So the critic of the plan needs the page the planner had, `test-design`, and three questions more; not a page of its own.

## The critics of cases and of autotests, line by line (added after the owner's question, W-906CWD)

The first table above took the main points of these two; this one goes through every criterion. Old: `agents/qa-case-critic.md` whole (the eight dimensions, techniques), `references/code-review-rubric.md` whole, `agents/qa-code-critic.md` from its line 30. New: `test-case.md`, `test-code.md` (craft part and How checked), `check-selection.md` by search, the critic's row, at d90cc67d7. "Page" means the author asks it of the work and the critic, who gets the page (T11.5), judges by it.

### Cases

| Old criterion | Today | Verdict |
|---|---|---|
| every requirement covered or a reason; every plan row has its case (1, 7) | gate and the critic's question 4 | is there |
| several inputs of one requirement are one case; cases one branch apart merge (2, 2b) | `test-case`; the critic: `join` or `keep` | T11.1 |
| a lower level possible? (2b) | `check-selection`, `levels` | is there; the plan's critic asks it |
| a result observable by another channel; a precondition with its giver (3) | `test-case` | is there |
| the techniques and values of the plan reach the case's data (4) | only "a class nobody tried" | **taken**: a value the check names that no parameter or assert takes, T11.1 |
| a negative case with proof that its branch is reachable (5, 8) | `check-selection`, `test-code` | is there |
| a result another source contradicts (7b) | `check-selection` | is there; the plan's critic asks it |
| "as before" names its working base (7c) | `check-selection`, `test-code` | is there |
| a value typed key by key stays whole, the focus kept (7d) | `check-selection`, `test-code`, `manual-pass` | is there |
| the field the result reads exists (7e) | `check-selection`, `test-code` | is there |
| a result answers its own requirement, not another's (7f) | `check-selection` | is there; the critic at the end by `proves`, T3.5 |
| a time-dependent result has a tolerance and "cannot tell" (7g) | both pages | is there |
| plant the defect: would the case fail? (8) | `check-selection` for the check, `test-code` for the test; `test-case`, "a case that can only pass" | is there |
| steps reachable, on the walked path; roles the project knows; a new word that hides the code as a source | `test-case`, `check-selection` | is there |
| frontmatter, roll-call, verdict words, receipts, rounds (6, forms) | - | machinery, not taken |

### Autotests

| Old criterion | Today | Verdict |
|---|---|---|
| every expected result of the case is asserted, the data table not trimmed (1) | `links`, the gate; the list of asserts under How checked | is there; the table: T11.1 as above |
| no tautology; a refusal that tells its cause; a control by the same account; state unchanged after a refusal (2) | `test-code` | is there |
| a relation asserts both sides and a working base; cancelling actions after each (2) | `test-code` | is there |
| a masked value compared with a masked value (2) | nowhere | **taken**: T6.11 |
| an ambiguous expected result must fail under each reading (2, `alternatives`) | the reading is asked about before testing | not taken: a question replaces it |
| no sleep, no read of a changing state, no order dependence (3); own data, cleaned up, safe in parallel (4) | `test-code`, `test-data` | is there |
| the project's fixtures and helpers; no second fixture or helper (5) | `test-code`; the critic's question 1 | is there |
| an independent result behind a red; a junk read behind a soft check (6) | half | T6.3, T11.1 |
| masking: skip, deleted or weakened assert, an expectation moved to the observed (8); a test changed after its red (9) | `test-code`; question 5, the lines `was failed` | is there |
| a new test where one can be extended; the same setup not parametrised; a split by the count of results | `test-code`, `automate`, for the author | T11.1, T11.4 |
| an assert stricter than the requirement; a value with no source; a level above need | `test-code`, `test-case` | is there |
| a "blocked by the environment" that is the product's red | question 4 and 5: does the reason hold, is it shown | is there; `blocked` by the gate, C5.2 |
| a count matched by text counts all that repeats the word | nowhere | **taken**: T6.11 |
| a green on a mock proves the mock | `test-doubles`, `test-code` | is there |
| every new test probed with a broken value | the riskiest green ones, question 3 | not taken for every test: one seen red has answered; the rest by reading |
| the promised refactor is done; the plan of autotests with its keys and slices | no such plan in the story | not taken |
| probe tools, manifests, causes from a closed list, window records | - | machinery, not taken |

### When they judged

The old factory judged the cases before a test was written, and the plan of the autotests before their code. The story judges the checks before testing (the plan's critic, new) and the cases with the tests at the end, with one return. The Lead's choice: no third critic in the middle, because cases and tests are written by one tester in one go and the tester answers `join` questions before the first line (T11.4). What would change it: the next pass, when the critic at the end sends back tests or cases that had to be rebuilt.
