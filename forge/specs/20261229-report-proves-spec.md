# Spec: a report proves its conclusions (L-740CWD)

designer: this file, t-11610CWD

## 1. Frame

Node T: texts. Node C: one print (fork F1). One builder.
Invariants (`factory/RULES.md`; the report says how each is kept): Identity and evidence; Delivery and reporting; Contracts between code and roles; Universality; One action, one way. FACTORY.md: exits of stages 5 and 6.
variety: none -- no axis is read.

Today:

| Item | Story | Plain request |
|---|---|---|
| 1 cause | red-analysis page only | bug page lacks it |
| 2 tries | a line apart | same |
| 3 picture | not asked | same |
| 4 passed | recorded, not printed | by target |
| 5 list | requirements print | missing |
| 6 seen to fail | report's brief | missing |

Unknowns, answered:
- Code writes "by hand" (`trace.go::asserted`, a manual check with no link). "One look was enough" is the tester's `links.why`, printed there too. `fields.go::proof` refuses a pass with neither run nor evidence, so the record always holds the file.
- The bug page reaches the plain executor before its first bug, and the last stage.

## 2. Node T, word for word

`craft/bug.md`:

- **1, 2.** Outcome: "the evidence and the failing test (or why there is none)," -> "the evidence, how many tries showed it, the cause or why it is not established, the failing test (or why there is none),"
- **1, 2.** Whatever the form: "the evidence and the repro;" -> "the evidence and how many tries showed it; the cause in words, each statement with what confirms it (a named run, a place in the code) or marked not verified, or `not established: <why>` with the readings tried;"
- **1-3.** "A template with no place for severity, impact or the red test is written in its own style where it allows, never refused." -> "What the template has no place for is added in its style where it allows, else said in your account of the work (on a flow, the story record), never refused."
- **2.** "Say how many times it reproduced." -> "Say how many times you tried this bug from its start, by hand or by its test, and how many showed it, counted from its own kept runs and looks: `3 of 3`, `2 of 20`; with none, `not tried: <why>`."
- **3.** New, after the product's own error: "A fault a person sees on a screen has a picture that shows it, named in the bug; any other has the output that shows it (an answer, a file, stored data). With no way to take one, say so."
- **3.** "A real person's data in a quoted value is masked" -> "A secret or a real person's data, in a quote or a picture, is masked".
- Example, after Fact: "Cause: the guests field has no input check, in the form or in the service: the request holds 0 and is saved (evidence/e-12); -1 and abc are saved too (the red run of the test). Where in the code: not established: the code was not given." `evidence/e-13 (the list)` -> `evidence/e-13.png (the list with 0 guests)`.
- Self-check: "the evidence and the failing test or why there is none?" -> "how many tries showed it or why none was made, the evidence (a picture where a screen shows the fault, or why there is none), the cause or why it is not established, and the failing test or why there is none?"

`craft-pages.yaml`, `bug`, first criterion: "evidence and repro are present" -> "evidence, tries and cause (or why not established) are present"; regenerate the page's block.

`craft/report.md`:

- **4, 5.** Whatever the form, after `"left to you";`: "in a testing request, the list of what was checked and passed, a line an expected behaviour, with its source and the test or evidence file that shows it, here or, when long, in a file this report names; one with neither, or whose file is missing or empty, is left off and named as not proven;"
- Self-check: "Can each claim point to its witness," -> "Can each claim, each passed result too, name the test or file that shows it,"
- Sample, before Tests:

```
## Checked and passed -- 5

- A member or an admin cancels in time and the slot is free (requirement 1) -- autotest "cancel frees the slot"
- A second cancel, again or from another tab, changes nothing (requirement 1) -- evidence/cancel-two-tabs.png
- A cancel 24:01 before the slot is accepted (requirement 2) -- api test "cancel at 24:01"
- A cancel 23:59 before the slot is refused (requirement 2) -- api test "cancel at 23:59"
- A call with another member's id is refused (requirement 3) -- evidence/foreign-booking.txt
```

- **6.** New bullet after Keep three things apart: "Beside the count of green tests stands one line, counted from kept outputs: `Seen to fail on a broken product: <n> of <m> green tests written or changed here`, or `not known`." (Room is left here for a later sentence: the owner's open question; no page text.) Sample, under the Tests table: the line with 2 of 4.

`assignments.yaml`:

- **5.** `free_execute`, after "Each row of `done` names at least one file that shows its result.": "Where you tested a product, each expected behaviour you checked, passed ones too, has a row of its own, and its `result` names the source that asks for it."
- **5.** `free_final`: "Say too, in a few lines, what was checked and works, each thing with the source that asks for it; what nobody looked at is not among them." -> "What was checked and passed is listed as that page says; where the request tests no product, a few lines say what was checked and works, each with its source, and a one-line question needs none. What nobody looked at is never among it."
- **6.** `story_report`: "One line beside the tests says how many of the green ones were seen to fail on a broken product, by the critic's last closing row, a test changed after it counted as only read, and that the rest were only read (with no such row, that it is not known whether any was seen to fail);" -> "The page's line on tests seen to fail is counted from the critic's last closing row, a test changed after it not counted as seen (with no such row, `not known`);" And at the end of step 2: "The requirements file is the page's list of what was checked and passed: the report names it and does not copy it."

## 3. Node C, item 4

`trace.go::asserted`: a passed result with no linked test also prints its live evidence's `files`, else its run's `output`: "by hand; shown by: out/evidence/look.txt". A pass whose cell is `-` today prints only "shown by: <file>". Other outcomes print as today. `docs/story.md`, the `--chain` sentence, adds: "and, for a pass no test proves, the file that shows it".

test: `TestChain`: a manual pass names its evidence; one on a run alone, the output; `not run` and linked passes stay unchanged.

## 4. Edges

| Case | Result |
|---|---|
| code closed | a run is enough, else `not established` |
| 1 of 20 | the count as it is |
| filed by somebody else | cited as today, their ticket untouched |
| project's own test | named in link or list |
| question, cases only, autotests only | a few lines or none, as today; no list |

otherwise:

| Choice | Case not named |
|---|---|
| what shows a cause or fault | the tester's words, any file |
| evidence or run (code) | line as today |
| the file is deleted later | its path still prints |
| testing or not | the plan's `tests_product` |

project differs: its templates, places and report form win; ours is the default.
free agent: no worse; both roads gain the proof. Any harness: texts and one print.

## 5. Live run

Next pass, both roads: cause and tries in every bug; a judge reads each bug without a picture; no pass without test or file in `out/requirements.md`; the plain report has the list and item 6's line; a one-line question has no list.

## 6. Size

estimate: T 0 code lines, 12 text lines changed, 11 added, 4 golden texts; C 15 code, 10 test, 1 docs.
owns: `factory/craft/{bug,report}.md`, `factory/data/{assignments,craft-pages}.yaml`, `factory/tools/rows/testdata/briefs/golden.json`, `factory/tools/record/{trace,trace_test}.go`, `factory/docs/story.md`.
DoD: tests of `rows`, `pages_check`, `record`, `free`.
Siblings unchanged: `red-analysis.md`, `manual-pass.md`, `record-schema.yaml`, `docs/craft-pages.md`, FACTORY.md. Readers in `forge/` (Grep, page and `trace.go` names): specs and archive only.

## 7. Forks

- F1, ruled by the Lead: node C. The record holds the file and the print drops it, so a copy by hand would only drift.
- F2, decided by the Lead until the owner's word: the path is named and the file stays outside the repository, as the bug files do today. W-425JGZ (31.10.2026) speaks of pictures of manual cases in the old factory's report; W-963CWD (29.12.2026) asks that the report's data confirm each conclusion.

Closed small: "repeated" (W-759IMT) stays somebody else's confirmation, so item 2 says "tried"; item 6 counts tests written or changed here; the record gets no cause field.

## 8. Trail

Read: given files, `record-schema.yaml`, `free-stages.yaml`, `trace.go`, `fields.go`, `automate.md`, `manual-pass.md`, owner's words. No shell: nothing run; estimates not verified.
