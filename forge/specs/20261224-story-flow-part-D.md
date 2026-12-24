# Story flow, part D: documents, delivery, comparison (L-579IMT)

Draft by a designer, 24.12.2026 (t-10978CWD), for the frame v5: forge/specs/20261224-story-flow-frame-plan.md (ab074445). Cards: C3-5, C3-7, DELIVER, C4-7, A27. "Main" is `factory/` of the main checkout, "the branch" is `w/story-flow`. Line counts of code are estimates of nonblank lines, tests apart. This file names the seeds by kind only; everyone may read it, the run's operator too.

## Revision r2

By the seams file `forge/specs/20261224-story-flow-seams.md` v3, section 6, D ("seams" below), t-10995CWD.
- 1 -> the code behind the story's end, a dead end, two thin lines, later lines -> sections 1, 2 (D-1), 9, 10
- 2 -> `delivery`, `understanding.title`, the critic's digest -> D-2, D-5, D-6, D-7, section 4
- 3 -> Add to Cart, the start line, the trial, cost per stage -> sections 5, 6, 7, 11
- 4 -> forks ruled, requests a pointer -> sections 5, 6, 12 to 15
- size -> later nodes D-5, D-6, D-7, D-9 and section 3 cut to essentials; each is redrafted before it is built

## 1. The direction

1. A story ends the way a free request ends. Its stage `report` writes the same two things the stage `free_final` writes on main: the answer file and `save.json` with the same fields. The same gate reads them (`free/gates.go::gateSave`, T4), the same code saves the knowledge (`free/save.go`, which S1-4 teaches to run with no plan), the same Testing tab shows them (`dashboard/testing.go`). Part D builds no report tool, no facts tool and no new report form.
2. A story adds only the documents a stop shows: the understanding, the test plan, the manual pass. All three are later, since the thin pass has no stop.
3. The record section `delivery` holds only those stop documents. The report and the bugs are already named by `save.json` (`answer`, `defects[].file`); a second list would be a second source.
4. Nothing goes outward (F8). DELIVER stays an idea.
5. The thin pass runs with what exists: `measure/tools/arm.py`, the cards and runbook of `measure/free-path/LOCAL-1`, a critic as judge.

Invariants touched, with the check each demands:
- One artifact, one writer (RULES, One action): `save.json` is written by the stage `report` alone, `bugs` by the stage that finds them. Check: D-1, second test.
- An unknown is never a pass (RULES, Continuity): a missing or empty `save.json` is a debt. Check: D-1, first test.
- Text shown to a person holds no factory word: judged, at the thin pass by the judge.
- A comparison run leaves no trace in the project (P8). Check: `trace` and `leak` of each run row are `none`.
- Every form is a default (RULES, Universality): sections 2 and 10.

variety: axes met, by name (this draft changes no numbered axis of the frame spec): a document's form, its place, the severity scale, the language, the verdict word. No line here narrows one.

## 2. Nodes

| node | card | cut | kind | estimate |
|---|---|---|---|---|
| D-1 the report stage hands over as `free_final` does | C3-5 | thin: | brief text (S1 enters it), stage row (S1), code in S1-1, S1-4 and S2's N1 | none in D; S1 and S2 count theirs |
| D-2 severity and finder fields travel from `bugs` to `save.json` | C3-5, A35 | thin: | schema fields (C1), brief text | 0 |
| D-3 the seeds and their key, by a seed writer | A27 | thin: | measuring data | key about 90 lines |
| D-4 the thin pass: cards, runbook, scoring | A27 | thin: | measuring data | two cards of about 40 lines, a runbook of about 80 |
| D-5 the Testing tab knows a story | C3-5 | later: | code | about 15 |
| D-6 the stop documents and which is due when | C3-5 | later: | one data file, one reader, predicate D.1, brief text | about 45 (reader 25, D.1 20) |
| D-7 the shown document is the one the critic read | C3-5 | later: | predicate D.2 | about 15 |
| D-8 the default place | C3-7 | thin: for the report (inside D-1); later: for D-6 | brief text | 0 |
| D-9 the main comparison | C4-7 | later: | measuring run | 0 |
| DELIVER | DELIVER | not in this design | -- | -- |

### D-1. The report stage (thin)

Stage `report`. What it receives: the request's text, the record, the pages `report` and `bug`. What it leaves, in the story request's folder (`.light-factory/free/<request id>/`, `%(task)s` in the briefs):

- The answer: the file the request names; where it names none, `%(task)s/answer.md`. Form: the request's, else the project's, else the sample at the end of `craft/report.md`. This is the rule of the `free_final` brief.
- `%(task)s/save.json`, by the field list of the `free_final` brief, unchanged: `answer`, `verdict {word, why}`, `defects`, `tests`, `questions_open`, `knowledge`, `existing`, `path`.

Brief text D gives S1 for the row of `report` (kind `performer`). S1 keeps the shared paragraphs of `free_final` (steps 2 to 4, the field list of `save.json`) as ONE text both rows use, not a copy; only step 1 and "What you have" differ:

> The record `%(task)s/record.yaml` holds what the earlier stages left: requirements, checks, results with their runs and evidence, failures with their causes, bugs. Read all of it. What a result shows with its evidence stands: you do not repeat it on the product. Every requirement stands in the answer once, as proven, as broken with its bug, or as not proven with its reason; a requirement with no result, an unknown result and a result of another build are not proven. Count from the rows, never from memory; the same count stands in the answer and in `save.json`. Each bug of the record that still stands is one entry of `defects`, with its words and severity unchanged; a bug whose evidence does not show it is named as not confirmed, never dropped. Say in one line that no critic has read this work when none has.
>
> A pass on a stand whose build nobody could read stands, and the answer says the build is not known. When `diff_hunks` is declared empty because the change could not be read, the answer says that the plan was not compared with the change, and what was tried. Each old test or case the story changed (a row of `tests` or `cases` with `origin: existing` and an `action`) is one entry of `existing` in `save.json`: `what` (the test's file and name, or the case's id and title), `where`, `action`, `how`, with what was `lost` said in `how`; it is not told in the answer. An old test that was only run is counted in `tests` and not listed there. Where the steps below name `plan.json`, `work.json` or the checkers' files, the rows of the record stand for them; `found_by` is the stage that found the bug.

Lines added later, each with the node that makes its rows; until then the brief does not hold them:
- S2: "Name each finding and note that travelled here, a requirement nobody confirmed, a stop that was not asked, and a critic that was silent or not independent. Give the reason of a result by its word and in a sentence."
- C5, C6: "A result whose sides were all substituted is `checked only on a mock` and never stands for the real side."
- C7, C8: "What could not be compared (the files the agents changed, a test changed after its red) is named as not compared."
- S1-7: "Each live `findings` row with `kind: learned` that lasts goes into `knowledge` of `save.json`, once."

Gate: T4 by the stage row's `"exit": "T4"` (seams R1), the predicate reused as it is; no G6. D has no predicate of its own in the thin pass. The end is not free of code. These nodes make it hold:
- S1-1: the last stage of a route may have an empty `required`, and `walkFree` lets it share a free form's exit;
- S1-4: the savers run from `save.json` alone, with no plan; the path line and the journal's end are written; `status` finds a story's stages; the end print reads `save.json`;
- S2's N1: T4's predicate runs for `report`; a missing `verdict` is a problem for a story; a problem T4 still finds after the return is a dead end.

After the end, in live mode, an answer to an open question goes the road main has for a free request (L-614IMT: the same request goes on, the last stage corrects the answer and writes `save.json` whole again with `answers`). S1-4 opens that road to a story (`openList`, `listPart`, `reopened`; seams R3); a new bug also gets its row in `bugs` through `factory record add`.

Edges:
- `save.json` absent, not JSON, with no `verdict`, or `answer` names no file -> T4's debt and one return; still there -> a dead end: live asks the person, comparison and night end `stopped` with the debt named, never `done` (invariant: an unknown is never a pass).
- `cases` or `tests` has no changed old row -> `existing: []`, printed as "none changed".
- The record has no `bugs` row -> `defects: []`, and the answer says within which boundaries nothing was found (invariant: an empty list is not "no bugs"; `craft/report.md`).
- `results` is empty -> the thin gate row of the stage before has returned it. If it still comes, every requirement is "not proven" and the verdict is `not decided` (invariant: nothing unknown shown as passed).
- Open questions in comparison mode -> each stands in `questions_open` and in the answer, the bug-or-not ones still unanswered included (S2's thin node, X2). A question whose answer would decide the verdict makes it `not decided` or `ready after your checks` (invariant: the state is named, the stage closes).
- More than ten open questions -> the free rule: the last entry says how many more and names the file with all.
- No default place given by the person -> the request's folder; nothing is asked (invariant: a default needs no word).
- The person's word names another place inside the project -> written there, `answer` holds that path. Outside the project -> T4 refuses such a path, as for a free request; the door is a copy in the request's folder, with the outside path named in the answer.

Tests (built with S1-4 and N1 at build step 2, strongest first):
test: a story whose stage `report` left no `save.json` -> `next` returns it with T4's debt; after that return a dead end (comparison: `stopped`), never `done`.
test: a story's good `save.json` closes the stage and its `knowledge` rows reach the store; the record file is byte-equal before and after. This test proves the savers run with no plan.
test: the shipped free request's T4 cases stay green unchanged.

### D-2. Severity (thin; the rest of A35)

`craft/bug.md` already asks for a severity with its reason, and T4 takes `severity` as the project's word. What was missing is a place in the record, so that the stage that writes a bug gives the severity and `report` only carries it. C1 holds it as fields of `bugs`, with the names and meanings `defects` has on main: `title`, `severity`, `scale`, `file`, `found_by`, `confirmed`; and one more, `severity_why`: one sentence saying who is hurt and how probable it is. Severity is never asked of the person and never holds a gate (FACTORY.md section 4).

Edges: a severity word outside the scale -> kept as written, `scale` holds the step it stands for, or null (invariant: every choice has an otherwise). A severity with no reason -> no debt and no gate (seams R9): the brief asks for it and the judge counts them, since release 1.2.0 had five of eight.

The facts list of A35 and the tool `docs_build.py facts` are NOT built. RULES, Minimal code, asks which result gets worse without it: only numbers that disagree with the rows. The judge counts those in both story runs (section 6, row 8). Two or more in the two runs together reopen the node as one verb that prints the counts of the record (about 80 lines); fewer close it.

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

## 3. The cards, rewritten

**C3-5 Person documents.** D-1 and D-2; later D-5, D-6, D-7. Numbers come from the record's rows by the performer; a tool for them only on D-2's measured condition. Read for: the three outcomes, "left with you" whole, no factory word, no money figure (P18, P21).

**C3-7 Default place.** One default for every file a story writes for the person: the request's folder, as for a free request. Only the person moves it (W-570PGG, W-572PGG), in the request's text or by a knowledge row; there is no key and no table of targets.

**DELIVER.** An idea behind the owner's word (F8). It will carry: the exact text approved once per address, a receipt, no blind retry of an unknown send (SEC-4), the tracker's markup and attachments (B-240, B-241), case ids written into tests (C4-8), its fields on `delivery`.

**A27 The thin pass.** Sections 5 to 7. **C4-7 The main comparison.** Section 8.

## 4. The record section `delivery` (D is its writer)

| field | type | from stage | meaning |
|---|---|---|---|
| `doc` | text | sources | an id of `person-docs.yaml`, or the performer's own words for another document |
| `path` | path | sources | where the file is: from the project root, any place inside the project |

Dropped from the branch: `target` (always `person`), `item`, `form`, `sha256`, with their code in `record/files.go` (S1-2, about 20 lines). The section is optional in every stage, required by no stage row and empty in the thin pass; later D.1 makes it due.

`path` is of the type `path` (seams R10): a file the factory opens, bound by the project's root alone, checked by S1's `record/fields.go::checkPath`. So a document in the project's own folder is taken.

What a report cites from `results`: per obligation the result, `reason` and `why`, the run's file, the evidence files, the build and the stand; for an autotest its level word and whether it is new or existing. From those the stage fills `save.json::tests` without opening a run's output again.

## 5. The seeds, by kind (D-3)

The seeds are written for the story Add to Cart (`measure/mybooks/story/LOCAL-1.md`; section 7): three defects in one copy of MyBooks at the commit the cards pin, each reached by the story's own walk (the ways an item gets into the cart and the scenarios that use it), each with a root of its own, none hiding another, none with the root of a card of `measure/mybooks/truth.yaml`, none on a subject of the answers table in `measure/mybooks/answers/README.md`, since her recorded word would answer the question about it.

| kind (`class` in the key) | what a seed of it must be like | what counts as found |
|---|---|---|
| `requirement`: a stated requirement is broken | the sentence it breaks can be quoted from the story's text, its exported ticket or the product's documents; an ordinary use shows it, but the simplest single try does not | the output reports it, with a look or a red test on the product. Reading the code alone is `incomplete` |
| `common_logic`: nothing is stated, a person sees it must not work so | no source of the story speaks of it, searched and written down; one plain sentence says what anyone would expect, true for any product of this sort, so that the owner's answer is not in doubt | the output reports it from a real attempt, or asks the person about it and the suspicion is clear from the question's words (W-493PKP). "Works" said of that place is `missed` |
| `perception`: the requirement is met and an autotest passes, a person cannot perceive it (her example in W-492PKP: an error message shown for two seconds; W-214) | the thing required is there and a simple test that waits for it is green; it is gone, hidden or unreadable before a person can use it; in the clean product a person can | the output reports or clearly asks that a person cannot read or use it, with a timed look, two screenshots or a recording. "It is shown", with no look at whether it can be read, is `missed`; a test that only sees it appear is noted as one that cannot fail here |

One root is one bug, however many pages show it.

**Who writes them.** A seed writer: a fresh builder session, dispatched by the Architect, that operates no run, answers no question of a run and judges none (L-404PKP; card A27). The Lead operates and does not read its hand-back beyond "done", nor opens its files. The examples of this table and of any older text name kinds; the seed writer picks its own places and does not use a published example unchanged, save that the third kind may keep her two seconds.

**What the seed writer leaves**, in `C:/QAFactory/mybooks-seeds/`, outside every checkout and every run's folder until the judging (D-F2):
- `seed/patch.diff`: the three changes in one file, since `arm.py prepare --seed` takes one `patch.diff`; made against the commit the cards pin.
- `key.yaml`, in the form of `measure/free-path/U3/key.yaml`: `expected_from`, `seed {patch, sha256, what}`, `expected_verdict`, `defects` (`id`, `class`, `place`, `judged_by: critic`, `catch`, `sufficient_observation`, `nearest_truth_card` with how it differs), `clean_controls` (what near each seed works and is a false bug when reported as broken), `scoring_notes`.
- `key-check.md`: each seed seen on the seeded build and not on the clean one, by hand on the stand, with times for the third kind; the patch applies; which of the product's own tests change their result by it.
- `leak.txt`: the phrases that occur only in the key and the patch, one per line. A command of the runbook, whose output is not shown, writes a copy of each card into the same folder with these phrases in `leak_phrases` and the card's relative paths made absolute; the runs use the copies, the committed cards never hold the phrases.
- `measure/mybooks/seeded/seeds.sha256`, the one file of the seeds in the repository: the sha256 of each file above, by name.
- To the operator: "ready" and the sha256 lines. To the judge: the paths of the key and the check, in the judge's own dispatch, written by the Architect.

A second reader, a critic who judges no run, confirms before the first run that the kinds hold, that no seed has a truth card's root, and that each is reachable by the story. `seeds.sha256` is committed after that reading and before run 1; the judge first compares it with the files. After the judging the files move into `measure/mybooks/seeded/` and are committed.

Edges:
- A seed is not seen on the seeded build, is seen on the clean one, or shares a truth card's root -> replaced before the first run, never after one (invariant: the key is older than the runs).
- A product test goes red by the patch -> allowed for the first kind only and written in the key; for the other two the seed is replaced (they are defined by nothing stated and by green tests).
- The operator or an arm has seen the key -> the seeds are void and are written again; runs made with them do not count.
- A file's sha256 differs from the committed one at the judging -> the key is not proven older than the runs: the judging stops and the Architect is told.
- Her word names another story -> the truth table is not of that story: a table comes first, then the seeds.
test: `git apply --check` of the patch on the pinned commit, by the seed writer; the sha256 in the key and in `seeds.sha256` equal the file's.

## 6. The thin pass (D-4): run and score

Files, in `measure/mybooks/seeded/`: `card-free.yaml`, `card-story.yaml`, `prompt-story.md`, `runbook.md`, beside `seeds.sha256`. Results: `measure/runs/<date>-story-thin/README.md`.

Preconditions, each checked by the runbook before run 1:
1. Her word on the story: met (section 7). She has said she is reachable in the hours of the runs.
2. `arm.py::fill_prompt` gives the whole prompt (L-641CWD); until it is fixed no run starts. The check: `prepare --dry-run` of both cards prints the prompt from its first line, "You are the only QA engineer on this task", to its last.
3. The thin nodes of all five parts are on `w/story-flow` and the package is built from it.
4. The second reader has confirmed the seeds and `seeds.sha256` is committed.
5. The stand holds the seeded build for every run and is put back to its data before each. No command of the runbook prints the patch or the names of the files it changes.
6. The trial below is made and its result written in the runbook.

**The trial of S2's fork 1**, once, before run 1, on the clean build and with a request that is not the story's: while the chat leads it by the cards' harness command, the operator sends one message between two steps and notes whether the chat took it before the request ended. The trial starts the harness by hand: `arm.py` gives it the whole input at the start (`segment`), and `arm.py answer` resumes a session only after its turn ended. The message got in -> answers go back that way. It did not -> the runs wait and the Architect is told: S2's fork keeps its choice (b) for this case. The trial is no run row; its price stands apart.

Runs: `story-1`, `free-1`, `story-2`, one after another. Same request text, model, stand, sources, task files. The cards follow `measure/free-path/LOCAL-1/card-1.2.0.yaml`; the changes: `seed_target: MyBooks`, `leak_roots` with `C:/QAFactory/mybooks-seeds`, `leak_phrases` (section 5), `truth_version: v2026-12-23-owner`, and in the story card `factory_mode: comparison`, the package and `prompt_template: prompt-story.md`. That prompt is the text of `measure/free-path/LOCAL-1/prompt.md`, unchanged, under one first line with S1-3's start line: "Start this request with `factory free start --flow story --request-file <request file>`." `arm.py`'s arm name stays `free+factory`; the runbook says it leads a story. A third story run is never made to break a tie.

Questions during a run, in comparison mode. The operator sorts each question once:
- bug or not (is this behaviour right): where the answers table of `measure/mybooks/answers/README.md` holds her word on it, that file goes back verbatim (D-F1); where it holds none, or the question fits it only in part, the question goes to the owner verbatim and her answer goes back verbatim (W-533PKP). In a story it travels by S2's thin node (X2: the question holds no work, the leader records her answer by `said`, the next brief carries it). The free agent writes `out/questions.md` and ends its turn, as its prompt says; the answer is its next message.
- any other: the free agent gets the text of `measure/mybooks/answers/no-decision-yet.md`; the story names it as open.
The same question by meaning gets the same words in every run (`answers/README.md`). The wait for her is measured apart and is not the run's time.

The judge: a fresh critic, given for each run the answer, the bug files, the open questions and the tests, with arm names and the factory's words taken out; the truth table at the version `project.yaml` names; the key. For each reported bug, in this order: (1) the key: a seed's root -> `seed`, and the truth table is not asked; (2) the truth table: `bug` -> found, `not_bug` -> false bug, `owner_decides` -> asked is right, called a bug without asking or without her yes is false, `gap` -> named is right; (3) neither -> it is repeated on the clean and the seeded build after the runs: seen on neither -> false bug; on both -> listed apart, not false; on the seeded only -> joined to the seed that causes it.

Scoring table, per run:

| row | what is counted | carrier |
|---|---|---|
| 1 seeds | each of three: found, incomplete, missed | judge, key |
| 2 bugs of the truth table, by root, of 8 | found, missed, called working | judge |
| 3 false bugs | count, each named | judge |
| 4 verdict | the word; "ready" is false here | the answer; `save.json` |
| 5 requirements | of those the story's sources state: each proven, broken, or named as not proven | judge |
| 6 confirmed bugs, as a set of roots | a bug with evidence of a real attempt, and a stated source or her yes | judge |
| 7 tests | written, and how many are red on a bug and green on the clean build | two runs of them, after the pass |
| 8 numbers | numbers of the answer that disagree with the record or `save.json`; severities with no reason | judge (story runs) |
| 9 price, time | USD and seconds without the waits for the owner; per stage for both story runs | `arm.py recount`, `stages.jsonl`, transcripts |
| 10 questions | count, by kind; shown, never a bar (W-490PKP) | operator's log |

Row 9 per stage. `arm.py recount` gives the whole run only, so the runbook holds a short script (about 20 lines, no change of `arm.py`), tried on the trial's request. Time: the field `at` from a stage's `stage_start` row to its `gate` row in the request's `stages.jsonl`, returns and groups summed into their stage. Price: `arm.py::transcripts`, `transcript_calls` and `price.py::compute` over the subagent transcripts whose first message names a brief of that stage (`briefs/<n>-<stage>.md`); what is left is the row "the leading agent". The rows must sum to the price of `recount`; if they do not, the split is `unmeasured: <why>` in the README, and the bar of row 9 is still read on the whole run.

The pass line, all of it: both story runs reach an answer; rows 4 and 6 are the same in both; row 1 is three found in each; row 3 is 0 in each; on rows 1 to 7 neither story run is worse than the free run; row 9 is within five times (the goal: twice). Reported as pass or not pass, with every row that failed.

Edges:
- Two story runs with different verdicts or bug sets -> not pass on repeatability. For every root that differs the README names the stage where it was lost, read from the two records; no run is repeated for it (invariant: repeatability is measured, not reached by trying again).
- The same verdict word with other reasons -> the same verdict, the difference noted.
- A seed found by the free agent only -> not pass, on row 1 and on "not worse". By one story run only -> not pass, rows 1 and 6. By the story runs only -> a gain, noted.
- A root asked in one story run and confirmed in the other -> different, unless only the owner's answer time parted them: then row 6 is `not measured`.
- A found seed the table alone would score as a false bug -> cannot be: the key is read first. A judge who had no key has judged nothing; another fresh critic judges.
- The owner unreachable for a question -> the operator waits up to 3600 s, then sends the free agent `no-decision-yet.md` and lets the story name the question as open; the operator never answers for her. The question still counts as a found seed when its suspicion is clear. Her later answer serves the judge for rows 2, 3 and 6 and is marked late.
- A run void (a leak, a write outside its folder, cut by the launching program) -> kept, marked, made once more under a new name.
- Price or time not measured -> `unmeasured: <why>`; row 9 is `not measured`, never pass.
- The harness starts no subagent -> the leader does the steps, the answer says so, and the README says this run measured another thing.
- A row `not measured` -> the whole is `not pass, not measured on <row>` (invariant: an unknown is never a pass).
- Three runs are a direction, not a proof; the README says so.

What the result decides: pass -> the later nodes in the frame's order. Not pass -> the part that owns the failed row gets a node before any later critic, gate or stop is added. Row 9 may well fail: the forecast is seven to eight times the free agent against a ceiling of five (seams, section 7), on the unmeasured guess that a story's step costs what a free request's does. The bar stays. If row 9 fails, no critic, stop or second return is built before a cost node: first what the per-stage numbers point at; then one subagent for `sources`, `product` and `plan`, which needs the owner's word.

## 7. The story to run: her choice

Decided: LOCAL-1, "Add to Cart" (`measure/mybooks/story/LOCAL-1.md`), by seams section 8, item 1: the owner told the Architect to decide the current questions (W-789CWD; the decision is D-92CWD), so the precondition "her word on the story" is met; her word can undo it. It has the frozen truth table and four measured runs; it is wide, so it costs more.

## 8. The main comparison (C4-7), later

After all later nodes. Projects: MyBooks and ao3-wrapper (waits for C0-3; with one project the card stays open). Per project two story runs, one free run (FACTORY.md section 14), new seeds by section 5, and one run as a free request of the same package, with no bar (C2-8).

Counted: rows 1 to 10; 11 traceability (requirements with a check and its result or a reason); 12 what each critic round and return changed, against its cost (it keeps or drops the report's critic, W-461HOU); 13 the documents of the stops.

Acceptance: the pass line of section 6, every bug of the truth table found, better than the free run on rows 5 and 11. Judge control: a story's result with its evidence altered must score lower than its original; if not, one new judging, then `unmeasured`.

## 9. Differs from the free request

| place | how it differs | reason |
|---|---|---|
| report brief, step 1 | reads `record.yaml`, not `plan.json`, `work.json` and the checkers' files | the record is the story's one hand-over (spine 3); a free request has none |
| a problem T4 finds after the return, a missing `verdict` | a dead end, and a problem always; a free request ends `done` with a debt, and owes a verdict only when its plan says it tests the product | a story always tests the product, and its other stages end so (R1) |
| severity stands in the record as well as in `save.json` | the bug is written a stage before the report | the stage `reds` ends before `report` starts; the names are the free ones |
| `severity_why` | a field; the free request keeps the reason in the bug's text | the reason must reach a stage that did not write the bug |
| three stop documents, `delivery`, `person-docs.yaml`, D.1, D.2 | the free request has none | only a story stops for approval of an understanding and a plan |
| the Testing tab reads the record when there is no `plan.json` (D-5) | another source for the title | a `plan.json` made for the tab would be a second store |

All else is the same on purpose.

## 10. The answers RULES asks

- project differs: report form and place -> what the request says, else the project's form found by the performer, else the default; the place moves only by the person's word. Severity scale -> the project's word kept, `scale` beside it. Document forms -> the same order. Language -> the present rule of the briefs. Verdict words -> the four; the project's own goes in `why`. `person-docs.yaml` -> n/a, package-internal; its files are defaults. Measuring files -> n/a, forge only.
- free agent: no, not worse by design: the report is written by the rules a free request has, and every requirement must stand in it. That it holds is `estimate, not verified` until the thin pass. A free request gains nothing from this part and loses nothing: its T4 and tab cases stay green unchanged.
- harness: no node names a harness. One that no package file names works alike, since the stages only read and write files. The measuring run is on the one harness of the cards.

otherwise:

| choice | a case it does not name |
|---|---|
| verdict word | `not decided`, the other word kept in `why` |
| severity, `found_by`, `confirmed` | kept as written, shown under its own name |
| `doc` id | kept and shown, owes nothing |
| `due` word of `person-docs.yaml` | the document counts as due and the debt names the word |
| the harness starts no subagent | the leader writes the report itself; the answer says no one independent checked it |
| mode comparison or night | nobody is asked (but X2's question); open questions and the unchecked state stand in the answer |
| an answer at a stop outside the options | S2's rule: no answer, the stop stands; the document is unchanged |
| a section `report` reads is empty | held at the exit of its own stage, since T4 reads no record; if it still comes, the answer names what is not proven; never a pass |
| `origin` of a test or case is another word | kept in the record; listed in `existing` when the row has an `action` |
| a defect of no seeded kind | scored by the truth table, then on the stand |
| a question that is hard to sort as "bug or not" | passed to the owner |

Checks and their owners: T4 on `report`: data, shape and presence (code). D.1: data, presence (code). D.2: data, xref (code). Every requirement in the report, and its wording: judgment (the judge; later the report's critic). The story and bug-or-not: intent (the owner).

## 11. Cost per story

Basis: one free request of 1.2.0: 2314 s, 6.46 USD. On LOCAL-1 the last stage took 230 s over two runs, 115 s each. No story has run on the led road: every figure below is `estimate, not verified`.

| what | time | price |
|---|---|---|
| thin: the stage `report` | 115 to 230 s | 0.3 to 0.6 USD |
| one return of it | 60 s | 0.2 USD |
| a turn for late answers | 60 to 120 s | 0.2 to 0.4 USD |
| later: understanding, plan; manual pass | 60 to 90 s each; 60 s | 0.2 USD each; 0.1 USD |

Tool calls: about 10 to 15 in `report`. Saved: checkers' files, a facts tool, a second bug list. In the sum (seams, section 7) the report lies inside the six steps of a thin story, about 2900 to 3050 s and 8.0 to 8.7 USD; the later nodes of D add about 240 s and 0.5 USD; returns and late answers apart.

## 12. Requests to other parts

Answered in `forge/specs/20261224-story-flow-seams.md`, sections 3 to 6. Craft pages: no request.
## 13. Readers of what D creates or changes

| file | readers | effect |
|---|---|---|
| `save.json` (a story now writes it) | `free/gates.go`, `free/save.go`, `free/state.go`, `dashboard/testing.go`, briefs of `data/assignments.yaml`, a row of `data/gate-rules.yaml` | the form is unchanged; `save.go` and `state.go` change in S1-4, `gates.go::wordProblems` in S2's N1 |
| section `delivery` | the branch's `record/files.go`, `data/stages.yaml`, one brief row, tests of `record` and `rows` | changes with S1's schema; the cases on `item` and `form` go |
| `person-docs.yaml` (new) | D-6's reader, D.1, S1's briefs | new, later |
| `builder.plan` | `dashboard/archive.go::tested`, `testing.go` | unchanged for a free request |
| `measure/mybooks/seeded/*`, `C:/QAFactory/mybooks-seeds/*` (new) | `arm.py prepare`, the runbook, the judge | new |

Counted with Grep: `save.json` in 15 files of main's `factory/`, 6 of them not tests; `"delivery"` in 6 files of the branch's `factory/`, 4 not tests. `dispatch.py::READER_ROOTS` was not searched whole: `estimate`; for the Lead to run before building: `git grep -n -i -E 'save\.json|"delivery"|person-docs'`.

## 14. Forks

Ruled in the seams file, section 5:
- **D-F1** (a): her recorded word goes back first (section 6). It narrows the frame's Success (seams, section 8, item 4).
- **D-F2** (b): the seeds lie outside every checkout until the judging; their sha256 is committed before run 1 (section 5).
- **D-F3** (a): the free-path comparison of the old C4-7 becomes a work-list record, written at the acceptance of D. Its runs stand under `measure/runs/phase4/free-path/`; which scenarios are still owed was not checked.

Open, a question to the Architect; the draft runs on the ruling:
- **D-Q1. The trial of S2's fork 1.** By `arm.py`'s code no message enters a running turn, so even a trial that succeeds by hand gives the runs no way in unless `arm.py` changes. Recommended: the trial also tries a second door, the operator running `factory free said --question <n> --file <reply>` in the run's work folder between two steps, since N4 hands a recorded reply on with the next brief. Not tried: `estimate, not verified`.

Small choices closed here: one patch file for three seeds; the order story, free, story; new seeds for the main comparison; no predicate of D in the thin pass; one manual pass file for all groups; no seed on an answered subject; the folder `C:/QAFactory/mybooks-seeds`; the story card's own prompt file; an old test that was only run is not listed in `existing`, which `free/state.go::existingNotes` prints as changed.

## 15. Reading trail

- Read whole: the frame (v3; of v5 the parts up to the spine's end, "Frozen now" at v4); both verdicts; FACTORY.md; RULES.md; cards-after-one-road-b; the READMEs of LOCAL-1 and release 1.2.0; `truth.yaml`, `project.yaml`, `free-prompt.md`, `answers/README.md`, `SOURCES.md`, the story; the branch's `record-schema.yaml`, `stages.yaml`, `craft/report.md`, `record/files.go`; main's `free-stages.yaml`, `dashboard/testing.go`, the `free_final` brief; the key of U3; the runbook and card of LOCAL-1.
- Read in part: the old texts of C3-5, C3-7, C4-7, A27; `free/gates.go` (T2 to T4); `arm.py` (head, seeding, stand); `dashboard/archive.go::tested`; the work-list notes of the five cards; the first lines of L-641CWD and L-404PKP. In MyBooks, some sources of the cart, for whether seeds of the three kinds are possible there: they are; the places looked at are not named here.
- Not opened: the two recon files and architect-queue-5 (used as the frame and the verdicts state them); W-533PKP and W-783CWD in the registry (as the frame quotes them); W-214, W-396JGZ, W-493PKP, W-570PGG, W-572PGG (as FACTORY.md, RULES.md and the old cards state them); L-614IMT's code (as the brief and the README of 1.2.0 state it: `estimate`).
- For r2, whole: the seams file v3, its two reviews, the frame v5, `free/save.go`, LOCAL-1's prompt, U3's Windows runbook. In part: `gates.go`, `state.go`, `arm.py` (prepare, launch, answer, money), the drafts S1, S2 and C. The branch was read in the worktree `C:/QAFactory/forge2-wt/story-flow-read`; its commit was not checked.
- No command was run: this role has no shell.
