owner-audit-answers plan: blocker -- wrong proof (C), overlong step (D), refused check (E) (failure_class: spec)

A: fit; today's quotes stand word for word.

## Findings (F1-F5 block)

**F1, C, `trace.go::asserted`; report's author, person.** thin5-story-1 CHK-3.2 failed by hand (pictures, no run); its linked test would hide them. `not run` would show an unrun test. RES-13 holds 34 files, 3,106 characters. Replace the choice:
> a deciding result with a run gives each linked test with its assert, else its evidence files, else the run's output; one without a run gives its evidence files; `not run`, no result or nothing found: `none`. Over three files: the first three, `and <n> more`.

**F2, D, critic, question 3.** `main` was 10/16, 10/16, 6/22 targets: "each" is likely most of 65 tests in 30 minutes. A wrong answer the test does not name rightly leaves it green, yet it "goes back". Unit and api tests have no "page". Replace:
> Of the green ones take, whatever your page asks of every test, the riskiest for each `main` target, then others while time lasts; many in one run. Copy each under `%(task)s/checks/`; make wrong the very thing it names where the product answers (its reply, a call's value, a record of your own), never the expected value. Leave the assert as it is, run it, keep the output, remove the copy. One that stays green goes back; one that falls before its assert is not seen to fail.

**F3, E, planner, step 3.** A check needs `requirements`; "still works" has none: refused. `files` refuses a missing path. The stop prints no `findings`. A branch behind main shows main's work as "beyond"; one commit, the whole product. Replace:
> Read the change with the project's own version control or review tool, else from the diff or release note given: what the story added since it left the main line, not what main got since. When it cannot be read or told from the rest of the product, one finding says what you tried; go on to step 4. Hold it against the requirements both ways. What one asks and the change lacks, even in part, is a `findings` row `Not built: ...`; its check stands. What none asks for (a reworked helper, a default) is one `Beyond the story: ...`, with what else uses it; those places get a target, a requirement that they work as before (source: the product before the change, else an assumption) and its check. Name `files` that exist. One `Open question:` row names all these differences: meant, to go back, or tested as it is? A changed piece no check covers is a `findings` row.

**F4, E, report, step 3.** The tester cannot end a planner's finding (`edit.go::own`): a `Not built:` proved wrong reaches the person. Replace:
> `Not built:` and `Beyond the story:` rows stand in a part of their own, each with its bug or what was checked; a `Not built:` whose checks all passed is left out. If the change could not be read, say what was built was not held against what was asked.

**F5, B, `bug.md`; tester, developer.** "Cause" already means root cause (`red-analysis.md`) and a class in `reds`. The example says step 3; the value enters at 2. Scenarios repeat Manifestations. Replace (elsewhere: "the step that breaks, or why not established"):
> the step that breaks: without it, or with another value there, the fault does not come; a place in the code only when you met it; else `not established: <why>`

Manifestations adds: "a scenario not tried is marked so". Example: "Breaks at: step 2, 0 in Guests: with 2 the booking is right."

**F6.** `story_plan_check`, first question, adds "or a difference from the requirements that no row names". Update `docs/story.md`'s `--chain` sentence.

**F7.** False premise: `story_sources` already loads `impact-analysis.md`; E's pointer could go.

project differs: fit
free agent: fit
harness: fit
one road: fit
otherwise: F1, F3 (VARIETY too)
duplication: F5
seams: F6
volume (estimate): 118 test, 120 code lines; plan 10: edit `TestChain`
class completeness: briefs, pages, fields, prints, docs
replacement texts: F1-F6 re-read; traced: outcomes, branch, one commit
probe: none -- plan gate
Trail: given files, `record-schema.yaml`, `fields.go`, `stop.go`, three records
