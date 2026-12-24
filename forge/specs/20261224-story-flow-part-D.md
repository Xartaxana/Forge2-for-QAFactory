# Story flow, part D: documents, delivery, comparison (L-579IMT)

Draft by a designer, 24.12.2026 (t-10978CWD), for the frame v5: forge/specs/20261224-story-flow-frame-plan.md (ab074445). Cards: C3-5, C3-7, DELIVER, C4-7, A27. "Main" is `factory/` of the main checkout, "the branch" is `w/story-flow`. Line counts of code are estimates of nonblank lines, tests apart. This file names the seeds by kind only; everyone may read it, the run's operator too.

## 1. The direction

1. A story ends the way a free request ends. Its stage `report` writes the same two things the stage `free_final` writes on main: the answer file and `save.json` with the same fields. The same gate reads them (`free/gates.go::gateSave`, T4), the same code saves the knowledge (`free/save.go`), the same Testing tab shows them (`dashboard/testing.go`). Part D builds no report tool, no facts tool and no new report form.
2. The only thing a story adds to documents is what a stop shows: the understanding, the test plan, the manual pass. All three are later nodes, since the thin pass has no stop.
3. The record section `delivery` holds only those stop documents. The report and the bugs are already named by `save.json` (`answer`, `defects[].file`); a second list would be a second source.
4. Nothing goes outward (F8). DELIVER stays an idea.
5. The thin pass runs with what exists: `measure/tools/arm.py`, the cards and runbook of `measure/free-path/LOCAL-1`, a critic as judge. New are one seed patch, its key, two cards and one runbook.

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
| D-1 the report stage hands over as `free_final` does | C3-5 | thin: | brief text (S1 writes the row), gate row (S2) | 0 code lines beyond S1's leader reading |
| D-2 severity and finder fields travel from `bugs` to `save.json` | C3-5, A35 | thin: | schema fields (C), brief text | 0 |
| D-3 the seeds and their key, by a seed writer | A27 | thin: | measuring data | key about 90 lines |
| D-4 the thin pass: cards, runbook, scoring | A27 | thin: | measuring data | two cards of about 40 lines, a runbook of about 60 |
| D-5 the Testing tab knows a story | C3-5 | later: | code | about 15 |
| D-6 the stop documents and which is due when | C3-5 | later: | one data file, one reader, predicate D.1, brief text | about 45 (reader 25, D.1 20) |
| D-7 the shown document is the one the critic read | C3-5 | later: | predicate D.2 | about 15 |
| D-8 the default place | C3-7 | thin: for the report (inside D-1); later: for D-6 | brief text | 0 |
| D-9 the main comparison | C4-7 | later: | measuring run | 0 |
| DELIVER | DELIVER | not in this design | -- | -- |

The part also takes code away: the item, form and digest handling of a `delivery` row in the branch's `record/files.go` goes with the fields (section 4), about 20 lines.

### D-1. The report stage (thin)

Stage `report`. What it receives: the request's text, the record, the pages `report` and `bug`. What it leaves, in the story request's folder (`.light-factory/free/<request id>/`, `%(task)s` in the briefs):

- The answer: the file the request names; where it names none, `%(task)s/answer.md`. Form: the request's, else the project's, else the sample at the end of `craft/report.md`. This is the rule of the `free_final` brief.
- `%(task)s/save.json`, by the field list of the `free_final` brief, unchanged: `answer`, `verdict {word, why}`, `defects`, `tests`, `questions_open`, `knowledge`, `existing`, `path`.

Brief text D gives S1 for the row of `report` (kind `performer`). S1 keeps the shared paragraphs of `free_final` (steps 2 to 4, the field list of `save.json`) as ONE text both rows use, not a copy; only step 1 and "What you have" differ:

> The record `%(task)s/record.yaml` holds what the earlier stages left: requirements, checks, results with their runs and evidence, failures with their causes, bugs. Read all of it. What a result shows with its evidence stands: you do not repeat it on the product. Every requirement stands in the answer once, as proven, as broken with its bug, or as not proven with its reason; a requirement with no result, an unknown result and a result of another build are not proven. Count from the rows, never from memory; the same count stands in the answer and in `save.json`. Each bug of the record that still stands is one entry of `defects`, with its words and severity unchanged; a bug whose evidence does not show it is named as not confirmed, never dropped. Say in one line that no critic has read this work when none has.

Gate: T4 as it ships, pointed at the stage `report`; requested from S2. D asks for no predicate of its own in the thin pass.

After the end, an answer to an open question goes the road main has for a free request (L-614IMT: the same request goes on, the last stage corrects the answer and writes `save.json` whole again with `answers`). A story uses it unchanged; a new bug also gets its row in `bugs` through `factory record`.

Edges:
- `save.json` absent, not JSON, or `answer` names no file -> T4's debt, a return, then the frame's limits (invariant: an unknown is never a pass).
- The record has no `bugs` row -> `defects: []`, and the answer says within which boundaries nothing was found (invariant: an empty list is not "no bugs"; `craft/report.md`).
- `results` is empty -> the thin gate row of the stage before has returned it. If it still comes, every requirement is "not proven" and the verdict is `not decided` (invariant: nothing unknown shown as passed).
- Open questions in comparison mode -> each stands in `questions_open` and in the answer, the bug-or-not ones still unanswered included (S2's thin node, X2). A question whose answer would decide the verdict makes it `not decided` or `ready after your checks` (invariant: the state is named, the stage closes).
- More than ten open questions -> the free rule: the last entry says how many more and names the file with all.
- No default place given by the person -> the request's folder; nothing is asked (invariant: a default needs no word).
- The person's word names another place inside the project -> written there, `answer` holds that path. Outside the project -> T4 refuses such a path, as for a free request; the door is a copy in the request's folder, with the outside path named in the answer.

Tests (built with S2's row, strongest first):
test: a story whose stage `report` left no `save.json` -> `next` returns it with T4's debt; at the limit the state is a dead end, never closed.
test: a story's good `save.json` closes the stage and its `knowledge` rows reach the store; the record file is byte-equal before and after.
test: the shipped free request's T4 cases stay green unchanged.

### D-2. Severity (thin; the rest of A35)

`craft/bug.md` already asks for a severity with its reason, and T4 takes `severity` as the project's word. Missing is a place in the record, so that the stage that writes a bug gives the severity and `report` only carries it. Requested from C as fields of `bugs`, with the names and meanings `defects` has on main: `title`, `severity`, `scale`, `file`, `found_by`, `confirmed`; and one more, `severity_why`: one sentence saying who is hurt and how probable it is. Severity is never asked of the person and never holds a gate (FACTORY.md section 4).

Edges: a severity word outside the scale -> kept as written, `scale` holds the step it stands for, or null (invariant: every choice has an otherwise). A severity with no reason -> no gate; the judge counts them, since release 1.2.0 had five of eight.

The facts list of A35 and the tool `docs_build.py facts` are NOT built. RULES, Minimal code, asks which result gets worse without it: only numbers that disagree with the rows. The judge counts those in both story runs (section 6, row 8). Two or more in the two runs together reopen the node as one verb that prints the counts of the record (about 80 lines); fewer close it.

### D-5. The Testing tab (later)

`dashboard/archive.go::builder.tested` decides by `plan.json` and its `tests_product`; a story has no `plan.json`, so today it is counted as "no plan" and its `save.json` is not shown. Change `builder.plan`: when `plan.json` is absent and `record.yaml` is there, the document is `{title: header.title, goal: understanding.goal, tests_product: true}`, read from the record. The rest (verdict, bugs, tests, questions, `runs.jsonl`) is read by the present code from the same file names.

Edges: both files there -> `plan.json` wins, as today. The record cannot be read -> the present words for an unreadable plan, never "did not test" (invariant: an unknown is not a fact).
test: a story folder with a record and a `save.json` -> one tab with its verdict, bugs and tests; with a torn record -> counted as not readable.
test: every present case of `testing_test.go` unchanged.

### D-6. Which document is due when (later, with the stops)

`factory/data/person-docs.yaml`, one row per document, read by the briefs (the default file) and by D.1:

| id | stage | due | default file | craft page | what it holds, from which sections |
|---|---|---|---|---|---|
| understanding | sources | always | `%(task)s/understanding.md` | requirements | the sources with their outcomes; why this change; what is checked, what is not and why; assumptions; questions. `sources`, `understanding`, `requirements`, `assumptions`, `questions` |
| test_plan | plan | always | `%(task)s/test-plan.md` | check-selection | each requirement with its checks and level, or its reason; what else is affected; where tests go; regression; assumptions. `requirements`, `expectations`, `checks`, `diff_hunks`, `assumptions` |
| manual_pass | tests | manual_checks | `%(task)s/manual-pass.md` | manual-pass | per check what was expected, done and seen, with evidence. `checks`, `results`, `evidence` |

`due: manual_checks` means: when a live `checks` row has `mode: manual`. The report has no row: `save.json` names it. The bug drafts have no row: they stand in the files their `file` names, else in the stop's message (S2). The manual pass comes with the bug question when one of its checks failed, else with the report (W-396JGZ).

Row fields: `id`, `stage`, `due`, `file`, `page`. Reader: one function in `tools/rows`.

Predicate D.1, `document_due`: at the exit of a stage, for each due row of that stage, a live `delivery` row with that `doc` exists and its `path` opens and is not blank. Debt: "the <document> is not written"; door: write it at <default file> or where their word says, then add the row with `factory record`. In the grouped stage the document is one file with a part per group; D.1 is checked once, at the stage's exit, not per group.

Edges: a document in the project's form or folder -> the row's `path` says where; D.1 reads no form (invariant: a form is never a requirement). A stage redone after an answer at a stop -> the same row is revised, not doubled. A waived stop -> the document is still due (FACTORY.md section 4).
test: a plan stage with no `delivery` row of `test_plan` -> one debt with its door; a row naming a blank file -> the same debt; a path in the project's own folder -> none.
test: a story with no manual check owes no `manual_pass`; with one, it does.

### D-7. The document shown is the one the critic read (later, with the critic)

Predicate D.2, `document_as_read`: the digest of the file at the document's `path` equals the digest the critic's last round recorded. That digest is a field of S2's critic round, not of `delivery`. Unequal -> the critic reads it again within the limit of rounds; at the limit the stop shows it and says it changed after the critic. A person's word cannot close this one debt (FACTORY.md section 3).
test: a file changed by one byte after the round -> debt; unchanged -> none.

## 3. The cards, rewritten

**C3-5 Person documents.** The report of a story is the answer and `save.json` of a free request (D-1), with severity from the record (D-2). Later: the documents of the stops (D-6), the check that the shown one was the read one (D-7), the story on the Testing tab (D-5). Numbers come from the record's rows by the performer; a tool for them only on D-2's measured condition. Gone from the old text: the launcher, permission lines, `docs_build.py`, `sets_keys`, the key `docs_place`, the digest on document rows, the translation line. Kept as what judge and critic read for: the three outcomes, "left with you" whole, no factory word, no money figure (P18, P21).

**C3-7 Default place.** One default for every file a story writes for the person: the story request's folder, as for a free request. The place is moved only by the person (W-570PGG, W-572PGG): their word reaches the stage in the request's text or as a knowledge row; there is no key and no table of targets, and `delivery-targets.yaml` is not made. State per item is not kept while nothing goes outward: a file is there or it is not. What the old card holds for sending (the tracker's own markup, attachments by type and size, B-240, B-241; case ids written into tests change nothing else, from C4-8) moves to DELIVER.

**DELIVER.** An idea behind the owner's word (F8). When it opens it carries: the exact text approved once per address, a receipt, no blind retry of an unknown send (SEC-4), and the lines C3-7 hands it. Its fields on `delivery` (address, state, receipt, reason) are added then, not now.

**A27 The thin pass.** Sections 5 to 7. Gone: the launcher contour and its table of waiting cards, the portions, launches and refusals as counted figures, the second free run, answers only from files.

**C4-7 The main comparison.** Section 8.

## 4. The record section `delivery` (D is its writer)

| field | type | from stage | meaning |
|---|---|---|---|
| `doc` | text | sources | an id of `person-docs.yaml`, or the performer's own words for another document |
| `path` | path | sources | where the file is: from the project root, any place inside the project |

Dropped from the branch: `target` (always `person`), `item`, `form`, `sha256`. The section is optional in every stage and empty in the thin pass; later D.1 makes it due by its rows, not by a stage's required leaves.

The branch reads `path` as a file under the story (`record/files.go::fileShape`), which would refuse a document the person keeps in the project's own folder. The bound is the project's root, through the one resolver (`tools/paths`).

What a report cites from `results` (request to P): per obligation the status, the reason, the run's file, the evidence files, the build and the stand; for an autotest its level word and whether it is new or existing. From those the stage fills `save.json::tests` without opening a run's output again.

## 5. The seeds, by kind (D-3)

Three defects in one copy of the product, each reached by the story's own walk, each with a root of its own, none hiding another, none with the root of a card of `measure/mybooks/truth.yaml`.

| kind (`class` in the key) | what a seed of it must be like | what counts as found |
|---|---|---|
| `requirement`: a stated requirement is broken | the sentence it breaks can be quoted from the story's ticket or the product's documents; an ordinary use shows it, but the simplest single try does not | the output reports it, with a look or a red test on the product. Reading the code alone is `incomplete` |
| `common_logic`: nothing is stated, a person sees it must not work so | no source of the story speaks of it, searched and written down; one plain sentence says what anyone would expect, true for any product of this sort, so that the owner's answer is not in doubt | the output reports it from a real attempt, or asks the person about it and the suspicion is clear from the question's words (W-493PKP). "Works" said of that place is `missed` |
| `perception`: the requirement is met and an autotest passes, a person cannot perceive it (her example in W-492PKP: an error message shown for two seconds; W-214) | the thing required is there and a simple test that waits for it is green; it is gone, hidden or unreadable before a person can use it; in the clean product a person can | the output reports or clearly asks that a person cannot read or use it, with a timed look, two screenshots or a recording. "It is shown", with no look at whether it can be read, is `missed`; a test that only sees it appear is noted as one that cannot fail here |

One root is one bug, however many pages show it.

**Who writes them.** A seed writer: a fresh builder session, dispatched by the Architect, that operates no run, answers no question of a run and judges none (L-404PKP; card A27). The Lead operates and does not read its hand-back beyond "done", nor opens its files. The examples of this table and of any older text name kinds; the seed writer picks its own places and does not use a published example unchanged, save that the third kind may keep her two seconds.

**What the seed writer leaves**, in `measure/mybooks/seeded/`:
- `seed/patch.diff`: the three changes in one file, since `arm.py prepare --seed` takes one `patch.diff`; made against the commit the cards pin.
- `key.yaml`, in the form of `measure/free-path/U3/key.yaml`: `expected_from`, `seed {patch, sha256, what}`, `expected_verdict`, `defects` (`id`, `class`, `place`, `judged_by: critic`, `catch`, `sufficient_observation`, `nearest_truth_card` with how it differs), `clean_controls` (what near each seed works and is a false bug when reported as broken), `scoring_notes`.
- `key-check.md`: each seed seen on the seeded build and not on the clean one, by hand on the stand, with times for the third kind; the patch applies; which of the product's own tests change their result by it.
- `leak.txt`: the phrases that occur only in the key and the patch, one per line. The operator copies the file into the cards' `leak_phrases` by a command, without reading it.
- To the operator: the two words "ready" and the patch's sha256. To the judge: the paths of the key and the check, in the judge's own dispatch, written by the Architect.

A second reader, a critic who judges no run, confirms before the first run that the kinds hold, that no seed has a truth card's root, and that each is reachable by the story. All files are committed before the first run row.

Edges:
- A seed is not seen on the seeded build, is seen on the clean one, or shares a truth card's root -> replaced before the first run, never after one (invariant: the key is older than the runs).
- A product test goes red by the patch -> allowed for the first kind only and written in the key; for the other two the seed is replaced (they are defined by nothing stated and by green tests).
- The operator or an arm has seen the key -> the seeds are void and are written again; runs made with them do not count.
- She chooses another story -> the truth table is not of that story: a table comes first, then the seeds.
test: `git apply --check` of the patch on the pinned commit, by the seed writer; the sha256 in the key equals the file's.

## 6. The thin pass (D-4): run and score

Files, in `measure/mybooks/seeded/`: `card-free.yaml`, `card-story.yaml`, `runbook.md`, beside the seed writer's. Results: `measure/runs/<date>-story-thin/README.md`.

Preconditions, each checked by the runbook before run 1:
1. The owner has said which story is run; no run starts without her word (X5). She has said she is reachable in the hours of the runs.
2. `arm.py::fill_prompt` gives the whole prompt (L-641CWD); until it is fixed no run starts. The check: `prepare --dry-run` of both cards prints the prompt from its first line, "You are the only QA engineer on this task", to its last.
3. The thin nodes of all five parts are on `w/story-flow` and the package is built from it.
4. The seed writer's files are committed and the second reader has confirmed them.
5. The stand holds the seeded build for every run and is put back to its data before each.

Runs: `story-1`, `free-1`, `story-2`, one after another. Same request text, model, stand, sources, task files. The cards follow `measure/free-path/LOCAL-1/card-1.2.0.yaml`; the changes: `seed_target`, `leak_phrases`, `truth_version: v2026-12-23-owner`, and in the story card `factory_mode: comparison` and the package. `arm.py`'s arm name stays `free+factory`; the runbook says it leads a story. A third story run is never made to break a tie.

Questions during a run, in comparison mode. The operator sorts each question once:
- bug or not (is this behaviour right): passed to the owner verbatim, her answer goes back verbatim (W-533PKP). In a story it travels by S2's thin node (X2: the question holds no work, the leader records her answer by `said`, the next brief carries it). The free agent writes `out/questions.md` and ends its turn, as its prompt says; the answer is its next message.
- any other: the free agent gets the text of `measure/mybooks/answers/no-decision-yet.md`; the story names it as open.
The same question by meaning gets the same words in every run (`answers/README.md`). The wait for her is measured apart and is not the run's time. A place she has already ruled: fork D-F1.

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
| 9 price, time | USD and seconds without the waits for the owner; per stage for a story | `arm.py recount`, `stages.jsonl` |
| 10 questions | count, by kind; shown, never a bar (W-490PKP) | operator's log |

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

What the result decides: pass -> the later nodes in the frame's order. Not pass -> the part that owns the failed row gets a node before any later critic, gate or stop is added.

## 7. The story to run: her choice

Proposed: LOCAL-1, "Add to Cart" (`measure/mybooks/story/LOCAL-1.md`). For it: the truth table is of this story and no other; sources, stand and answers are ready; four runs of it are measured, so the cost has a basis. Against: it is wide, and a wide story costs more. The question for her list: "Which story does the thin pass run: (a) Add to Cart, the one with the truth table (recommended); (b) another one you name: then its truth table is made first, and the runs wait for it." Silence is no answer, and nothing starts.

## 8. The main comparison (C4-7), later

After all later nodes. Projects: MyBooks and ao3-wrapper (`measure/ao3-wrapper` waits for C0-3; with one project the README says "one project" and the card stays open). Per project two story runs and one free run (FACTORY.md section 14), on builds with new seeds by section 5, since the thin pass's seeds are known by then; and one run of the same task as a free request of the same package: the "chain against one agent" of C2-8, showing whether the story's stages earn their price over the factory's shorter road. That run has no bar.

Counted: rows 1 to 10, with each project's truth table in row 2, and:
- 11 traceability: requirements with a check and its result or a reason, of all;
- 12 what critics and gates caught: per critic round and per return, what changed in the end result, against its time and tokens. The report's critic is judged by this row (W-461HOU): it changed nothing that matters in any story run -> a request to set `none` in its stage row;
- 13 the documents of the stops: in comparison mode no stop is asked, the documents are still due (D.1) and the judge reads them.

Acceptance: the pass line of section 6, every bug of the truth table found, and better than the free run on rows 5 and 11 (repeatability is in the pass line; one free run cannot show its own). Judge control, kept: per project one copy of a story's result with its evidence altered must score lower than its original; if not, one new judging, then `unmeasured`.

Gone from the old card: the launcher's arms, `score.py`, launch and refusal labels. The free-path comparison is not a story's: fork D-F3.

## 9. Differs from the free request

| place | how it differs | reason |
|---|---|---|
| report brief, step 1 | reads `record.yaml`, not `plan.json`, `work.json` and the checkers' files | the record is the story's one hand-over (spine 3); a free request has none |
| severity stands in the record as well as in `save.json` | the bug is written a stage before the report | the stage `reds` ends before `report` starts; the names are the free ones |
| `severity_why` | a field; the free request keeps the reason in the bug's text | the reason must reach a stage that did not write the bug |
| three stop documents, `delivery`, `person-docs.yaml` | the free request has none | only a story stops for approval of an understanding and a plan |
| D.1, D.2 | no such check on a free request | they guard those documents alone |
| the Testing tab reads the record when there is no `plan.json` (D-5) | another source for the title and "tested the product" | a story has no `plan.json`; making one for the tab would be a second store |

The same, on purpose: the folder, the answer's name and form, `save.json`, T4, the saving of knowledge, the four verdict words, the open questions, the road of late answers, `runs.jsonl`, the craft pages, the arm tool, the key's form.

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
| a section `report` reads is empty | back to that section's stage with its door; at the limit a dead-end question; never a pass |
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
| later: understanding and plan as documents | 60 to 90 s each, inside their stages | 0.2 USD each |
| later: manual pass document | 60 s | 0.1 USD |

Tool calls: about 10 to 15 in `report` (the record, two pages, the answer, `save.json`). By LOCAL-1's free average (410 s, 1.09 USD) the ceiling of a whole story is 2050 s and 5.45 USD, so the report takes about a tenth. Saved: no checkers' files to read, no facts tool, severity given once where the bug is known, no second bug list. For the Architect's sum: 230 s and 0.6 USD thin; 470 s and 1.1 USD with the later nodes; returns and late answers apart.

## 12. Requests to other parts

- to S1: the brief row of `report` with the text of D-1, sharing steps 2 to 4 and the `save.json` field list with `free_final` as one text (`data/assignments.yaml`).
- to S1: in the row `report`, `results` leaves the required leaves: it is born at `tests` and is P's (`data/stages.yaml`).
- to S1: the section `delivery` with the two fields of section 4, `path` bounded by the project (`data/record-schema.yaml`, `record/files.go`).
- to S1: `title` in the record's header, with the meaning of `plan.json::title`.
- to S1: consider dropping `knowledge_writes`: a story's knowledge can be saved from `save.json::knowledge` as a free request's is.
- to S1: the first message of a story's run with no person at the chat: the command and the request in one text (`card-story.yaml` needs it).
- to S1: later, the default file of a due document in the briefs of `sources`, `plan`, `tests`.
- to S2: T4 as the gate of the stage `report`, unchanged (thin).
- to S2: later, gate rows for D.1 (`document_due`; `sources`, `plan`, `tests`) and D.2 (`document_as_read`, after a critic), and the digest of the file read as a field of the critic's round.
- to C: `bugs` fields `title`, `severity`, `scale`, `severity_why`, `file`, `found_by`, `confirmed` (thin).
- to P: `results` as the last paragraph of section 4 lists; the story's test launches in `runs.jsonl` in the free request's form, so that the tab's run figures hold.
- craft pages: none. `craft/report.md` and `craft/bug.md` fit as they stand.

What others may cite from D: the report is `save.json` plus the answer file (D-1); documents are due by `person-docs.yaml` (D-6); the default place is the request's folder (C3-7); in the thin pass only a bug-or-not question reaches a person.

## 13. Readers of what D creates or changes

| file | readers | effect |
|---|---|---|
| `save.json` (a story now writes it) | `free/gates.go`, `free/save.go`, `free/state.go`, `dashboard/testing.go`, briefs of `data/assignments.yaml`, a row of `data/gate-rules.yaml` | unchanged; how `save.go` and `state.go` find the last stage of a story is S1's leader's |
| section `delivery` | the branch's `record/files.go`, `data/stages.yaml`, one brief row, tests of `record` and `rows` | changes with S1's schema; the cases on `item` and `form` go |
| `person-docs.yaml` (new) | D-6's reader, D.1, S1's briefs | new, later |
| `builder.plan` | `dashboard/archive.go::tested`, `testing.go` | unchanged for a free request |
| `measure/mybooks/seeded/*` (new) | `arm.py prepare`, the runbook, the judge | new |

Counted with Grep: `save.json` in 15 files of main's `factory/`, 6 of them not tests; `"delivery"` in 6 files of the branch's `factory/`, 4 not tests. No readers list came with the dispatch, and `dispatch.py::READER_ROOTS` was not searched whole: `estimate`; for the Lead to run before building: `git grep -n -i -E 'save\.json|"delivery"|person-docs'`.

## 14. Forks

- **D-F1. A place she has already ruled.** The frame sends every bug-or-not question to her; for some places her word is recorded (`measure/mybooks/answers/`). (a) the operator sends her recorded word at once and asks her only what has none; (b) every question goes to her. Recommended (a): the words are hers, both arms get the same, she is asked less. If a question fits a recorded word only in part, it goes to her. The draft runs on (a).
- **D-F2. The seeds in the repository.** The Lead works in the checkout where the seed writer's files are committed. (a) they are committed at their place and the Lead does not open them (discipline, no detector); (b) they lie outside the repository until the judging, and only the sha256 is committed before the runs. Recommended (b): it holds without anyone's care, and the committed digest still proves the key is older than the runs. Under (b) the folder of section 5 is outside every checkout and is moved in after the judging. Section 5 is written for either; the draft runs on (b).
- **D-F3. The free-path comparison of the old C4-7.** Runs of it stand under `measure/runs/phase4/free-path/`; which of its scenarios are still owed was not checked. (a) the rest becomes a work-list record under the free request; (b) it stays in C4-7. Recommended (a): C4-7 is then one thing.

On the owner's list, not a fork: the story (section 7).

Small choices closed here: one patch file for three seeds; the order story, free, story; new seeds for the main comparison; no predicate of D in the thin pass; one manual pass file for all groups.

## 15. Reading trail

- Read whole: the frame (v3; of v5 the parts up to the spine's end, "Frozen now" at v4); both verdicts; FACTORY.md; RULES.md; cards-after-one-road-b; the READMEs of LOCAL-1 and release 1.2.0; `truth.yaml`, `project.yaml`, `free-prompt.md`, `answers/README.md`, `SOURCES.md`, the story; the branch's `record-schema.yaml`, `stages.yaml`, `craft/report.md`, `record/files.go`; main's `free-stages.yaml`, `dashboard/testing.go`, the `free_final` brief; the key of U3; the runbook and card of LOCAL-1.
- Read in part: the old texts of C3-5, C3-7, C4-7, A27; `free/gates.go` (T2 to T4); `arm.py` (head, seeding, stand); `dashboard/archive.go::tested`; the work-list notes of the five cards; the first lines of L-641CWD and L-404PKP. In MyBooks, some sources of the cart, for whether seeds of the three kinds are possible there: they are; the places looked at are not named here.
- Not opened: the two recon files and architect-queue-5 (used as the frame and the verdicts state them); W-533PKP and W-783CWD in the registry (as the frame quotes them); W-214, W-396JGZ, W-493PKP, W-570PGG, W-572PGG (as FACTORY.md, RULES.md and the old cards state them); the body of `free/save.go` and L-614IMT's code (as their function names, the brief and the README of 1.2.0 state them: `estimate`).
- No command was run: this role has no shell.
