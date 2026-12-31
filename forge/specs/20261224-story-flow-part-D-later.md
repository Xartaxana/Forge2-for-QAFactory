# Story flow, part D: the later nodes (L-579IMT)

The nodes D-5 to D-9 of `forge/specs/20261224-story-flow-part-D.md` (the part file), moved here word for word at its revision r3 with the lines that serve only them. Nothing here is built for the thin pass; each node is redrafted before it is built, against the branch and the seams file of that day. "Section N" below is a section of the part file, except section 8, which stands here. The three answers RULES asks (project differs, free agent, harness) stand in section 10 of the part file for these nodes too. D-8 has no text of its own beyond the table of section 2 and the card C3-7 of section 3.

## Nodes

### D-5. The Testing tab (later)

A story has no `plan.json`, so the tab does not show its `save.json`. Change `dashboard/archive.go::builder.plan`: with no `plan.json` and a `record.yaml`, the document is `{title: understanding.title, goal: understanding.goal, tests_product: true}` (no `title` -> as a plan with none).

Edges: both files there -> `plan.json` wins. The record cannot be read -> the present words for an unreadable plan, never "did not test".
test: a story folder with a record and a `save.json` -> one tab; with a torn record -> not readable; the cases of `testing_test.go` unchanged.

### D-6. Which document is due when (later, with the stops)

`factory/data/person-docs.yaml`, one row per document, read by the briefs (the default file) and by D.1:

| id | stage | due | default file | page |
|---|---|---|---|---|
| understanding | sources | always | `%(task)s/understanding.md` | requirements |
| test_plan | plan | always | `%(task)s/test-plan.md` | check-selection |
| manual_pass | tests | manual_checks | `%(task)s/manual-pass.md` | manual-pass |

`due: manual_checks` means: when a live `checks` row has `mode: manual`. The manual pass comes with the bug question when one of its checks failed, else with the report (W-396JGZ). Reader: one function in `tools/rows`.

Predicate D.1, `document_due`, in `exit_check/docs.go` with the signature of seams R8: at the exit of `sources`, `plan` and `tests`, for each due row of that stage, a live `delivery` row with that `doc` exists and its `path` opens and is not blank. Debt: "the <document> is not written"; door: write it at <default file> or where their word says, then add the row with `factory record add`. In `tests` it is one file for all groups, checked once at the stage's exit.

Edges: the project's own form or folder -> `path` says where, D.1 reads no form. A stage redone -> the row is revised. A waived stop -> still due (FACTORY.md section 4).
test: no `test_plan` row, or one naming a blank file -> one debt; a path in the project's own folder -> none; `manual_pass` is owed only with a manual check.

### D-7. The document shown is the one the critic read (later, with the critic)

Predicate D.2, `document_as_read`, in `exit_check/docs.go`, `when: after_critic`: the digest of the file at the document's `path` equals the digest the critic's last round recorded. S2's N8 stores it there for each due document the critic read. Unequal -> the critic reads it again; at the limit of rounds the stop says it changed after the critic. A person's word cannot close this debt (FACTORY.md section 3).
test: a file changed by one byte after the round -> debt; unchanged -> none.

## 8. The main comparison (C4-7), later

After all later nodes. Projects: MyBooks and ao3-wrapper (waits for C0-3; with one project the card stays open). Per project two story runs, one free run (FACTORY.md section 14), new seeds by section 5, and one run as a free request of the same package, with the bar of seams Q44.

Counted: rows 1 to 10; 11 traceability (requirements with a check and its result or a reason); 12 what each critic round and return changed, against its cost (it keeps or drops the report's critic, W-461HOU); 13 the documents of the stops.

Acceptance: the pass line of section 6, every bug of the truth table found, better than the free run on rows 5 and 11, better than the free request by Q44. Judge control: a story's result with its evidence altered must score lower than its original; if not, one new judging, then `unmeasured`.

## Lines of the shared sections that serve only these nodes

Section 2, D-2, the tool that is not built:

The facts list of A35 and the tool `docs_build.py facts` are NOT built. RULES, Minimal code, asks which result gets worse without it: only numbers that disagree with the rows. The judge counts those in both story runs (section 6, row 8). Two or more in the two runs together reopen the node as one verb that prints the counts of the record (about 80 lines); fewer close it.

Section 3, the cards, rewritten:

**C3-5 Person documents.** D-1 and D-2; later D-5, D-6, D-7. Numbers come from the record's rows by the performer; a tool for them only on D-2's measured condition. Read for: the three outcomes, "left with you" whole, no factory word, no money figure (P18, P21).

**C3-7 Default place.** One default for every file a story writes for the person: the request's folder, as for a free request. Only the person moves it (W-570PGG, W-572PGG), in the request's text or by a knowledge row; there is no key and no table of targets.

**DELIVER.** An idea behind the owner's word (F8). It will carry: the exact text approved once per address, a receipt, no blind retry of an unknown send (SEC-4), the tracker's markup and attachments (B-240, B-241), case ids written into tests (C4-8), its fields on `delivery`.

**A27 The thin pass.** Sections 5 to 7. **C4-7 The main comparison.** Section 8.

Section 11, cost (`estimate, not verified`):

| what | time | price |
|---|---|---|
| later: understanding, plan; manual pass | 60 to 90 s each; 60 s | 0.2 USD each; 0.1 USD |

Section 14, forks:
- **D-F3** (a): the free-path comparison of the old C4-7 becomes a work-list record, written at the acceptance of D. Its runs stand under `measure/runs/phase4/free-path/`; which scenarios are still owed was not checked.

Section 9, differs from the free request:

| place | how it differs | reason |
|---|---|---|
| three stop documents, `delivery`, `person-docs.yaml`, D.1, D.2 | the free request has none | only a story stops for approval of an understanding and a plan |
| the Testing tab reads the record when there is no `plan.json` (D-5) | another source for the title | a `plan.json` made for the tab would be a second store |

Section 10, otherwise:

| choice | a case it does not name |
|---|---|
| `doc` id | kept and shown, owes nothing |
| `due` word of `person-docs.yaml` | the document counts as due and the debt names the word |
| an answer at a stop outside the options | S2's rule: no answer, the stop stands; the document is unchanged |

Section 13, readers:

| file | readers | effect |
|---|---|---|
| `person-docs.yaml` (new) | D-6's reader, D.1, S1's briefs | new, later |
| `builder.plan` | `dashboard/archive.go::tested`, `testing.go` | unchanged for a free request |

Section 1, the direction:

2. A story adds only the documents a stop shows: the understanding, the test plan, the manual pass. All three are later, since the thin pass has no stop.
3. The record section `delivery` holds only those stop documents. The report and the bugs are already named by `save.json` (`answer`, `defects[].file`); a second list would be a second source.

Section 4, the field `path` of `delivery`:

`path` is of the type `path` (seams R10): a file the factory opens, bound by the project's root alone, checked by S1's `record/fields.go::checkPath`. So a document in the project's own folder is taken.

Section 6, what the result decides, the forecast:

Row 9 may well fail: the forecast is seven to eight times the free agent against a ceiling of five (seams, section 7), on the unmeasured guess that a story's step costs what a free request's does. The bar stays.

Section 2, the table of nodes:

| node | card | cut | kind | estimate |
|---|---|---|---|---|
| D-5 the Testing tab knows a story | C3-5 | later: | code | about 15 |
| D-6 the stop documents and which is due when | C3-5 | later: | one data file, one reader, predicate D.1, brief text | about 45 (reader 25, D.1 20) |
| D-7 the shown document is the one the critic read | C3-5 | later: | predicate D.2 | about 15 |
| D-9 the main comparison | C4-7 | later: | measuring run | 0 |
| DELIVER | DELIVER | not in this design | -- | -- |

Section 2, D-1, the report's brief. Lines added later, each with the node that makes its rows; until then the brief does not hold them:
- S2: "Name each finding and note that travelled here, a requirement nobody confirmed, a stop that was not asked, and a critic that was silent or not independent. Give the reason of a result by its word and in a sentence."
- C5, C6: "A result whose sides were all substituted is `checked only on a mock` and never stands for the real side."
- C7, C8: "What could not be compared (the files the agents changed, a test changed after its red) is named as not compared."
- S1-7: "Each live `findings` row with `kind: learned` that lasts goes into `knowledge` of `save.json`, once."

## Reading trail of r1 to r3 (section 15 of the part file, moved here)

- For r3, whole: the verdict on part D, the seams file v5, LOCAL-1's card, prompt and runbook, U3's Windows runbook, `answers/README.md`, main's `free_final` brief. In part: the reviews of P (F4), C (F5, F6) and S1 (B4), S1-4's end in S1's draft, the frame's Success, main's `free/save.go`, `gates.go::pathProblems`, `arm.py::fill_prompt`, `truth.yaml`. The claims about the merged branch are the reviews'; it was not read.

- Read whole: the frame (v3; of v5 the parts up to the spine's end, "Frozen now" at v4); both verdicts; FACTORY.md; RULES.md; cards-after-one-road-b; the READMEs of LOCAL-1 and release 1.2.0; `truth.yaml`, `project.yaml`, `free-prompt.md`, `answers/README.md`, `SOURCES.md`, the story; the branch's `record-schema.yaml`, `stages.yaml`, `craft/report.md`, `record/files.go`; main's `free-stages.yaml`, `dashboard/testing.go`, the `free_final` brief; the key of U3; the runbook and card of LOCAL-1.
- Read in part: the old texts of C3-5, C3-7, C4-7, A27; `free/gates.go` (T2 to T4); `arm.py` (head, seeding, stand); `dashboard/archive.go::tested`; the work-list notes of the five cards; the first lines of L-641CWD and L-404PKP. In MyBooks, some sources of the cart, for whether seeds of the three kinds are possible there: they are; the places looked at are not named here.
- Not opened: the two recon files and architect-queue-5 (used as the frame and the verdicts state them); W-533PKP and W-783CWD in the registry (as the frame quotes them); W-214, W-396JGZ, W-493PKP, W-570PGG, W-572PGG (as FACTORY.md, RULES.md and the old cards state them); L-614IMT's code (as the brief and the README of 1.2.0 state it: `estimate`).
- For r2, whole: the seams file v3, its two reviews, the frame v5, `free/save.go`, LOCAL-1's prompt, U3's Windows runbook. In part: `gates.go`, `state.go`, `arm.py` (prepare, launch, answer, money), the drafts S1, S2 and C. The branch was read in the worktree `C:/QAFactory/forge2-wt/story-flow-read`; its commit was not checked.
- Counted with Grep: `save.json` in 15 files of main's `factory/`, 6 of them not tests; `"delivery"` in 6 files of the branch's `factory/`, 4 not tests. `dispatch.py::READER_ROOTS` was not searched whole: `estimate`; for the Lead to run before building: `git grep -n -i -E 'save\.json|"delivery"|person-docs'`.

## Revision r2 of the part file (its record, moved here)

By the seams file `forge/specs/20261224-story-flow-seams.md` v3, section 6, D ("seams" below), t-10995CWD.
- 1 -> the code behind the story's end, a dead end, two thin lines, later lines -> sections 1, 2 (D-1), 9, 10
- 2 -> `delivery`, `understanding.title`, the critic's digest -> D-2, D-5, D-6, D-7, section 4
- 3 -> Add to Cart, the start line, the trial, cost per stage -> sections 5, 6, 7, 11
- 4 -> forks ruled, requests a pointer -> sections 5, 6, 12 to 15
- size -> later nodes D-5, D-6, D-7, D-9 and section 3 cut to essentials; each is redrafted before it is built

## 11. Cost per story

Basis: one free request of 1.2.0: 2314 s, [private] USD. On LOCAL-1 the last stage took 230 s over two runs, 115 s each. No story has run on the led road: every figure below is `estimate, not verified`.

| what | time | price |
|---|---|---|
| thin: the stage `report` | 115 to 230 s | a quarter to a half of a step's price |
| one return of it | 60 s | 0.2 USD |
| a turn for late answers | 60 to 120 s | 0.2 to 0.4 USD |

Tool calls: about 10 to 15 in `report`. Saved: checkers' files, a facts tool, a second bug list. In the sum (seams, section 7) the report lies inside the six steps of a thin story, about 2900 to 3050 s; the later nodes of D add about 240 s and 0.5 USD; returns and late answers apart.
