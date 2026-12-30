# Story flow, part D: documents, delivery, comparison (L-579IMT)

Draft by a designer, 24.12.2026 (t-10978CWD), for the frame v5: forge/specs/20261224-story-flow-frame-plan.md (ab074445). Cards: C3-5, C3-7, DELIVER, C4-7, A27. "Main" is `factory/` of the main checkout, "the branch" is `w/story-flow`. Line counts of code are estimates of nonblank lines, tests apart. This file names the seeds by kind only; everyone may read it, the run's operator too.

The later nodes D-5 to D-9, section 8 and the lines that serve only them stand in `forge/specs/20261224-story-flow-part-D-later.md`.

## Revision r3

By `forge/specs/reviews/20261224-story-flow-part-D-review.md` and `forge/specs/20261224-story-flow-seams.md` v5, section 9 ("seams" below), t-11006CWD.
- F1 to F3 (Q23), F6, F7, F10, F11 (Q12, Q13, Q15), N4 to N7, the `otherwise` verdict -> section 6; F5 -> sections 1, 6
- F4, F8, F9, N1, N3 -> sections 5, 6; N2 (Q1) -> section 4
- F12 (Q14; review S1, B4), F13, F14 (Q24), F15 (Q22; review P, F4), Q21, review C, F5 and F6 (Q19) -> D-1

## 1. The direction

1. A story ends the way a free request ends. Its stage `report` writes the same two things the stage `free_final` writes on main: the answer file and `save.json` with the same fields. The same gate reads them (`free/gates.go::gateSave`, T4), the same code saves the knowledge (`free/save.go`, which S1-4 teaches to run with no plan), the same Testing tab shows them (`dashboard/testing.go`). Part D builds no report tool, no facts tool and no new report form.
2. The stop documents and `delivery`, which names them, are later (items 2 and 3 in the later file).
4. Nothing goes outward (F8). DELIVER stays an idea.
5. The thin pass runs with what exists: `measure/tools/arm.py`, the cards and runbook of `measure/free-path/LOCAL-1`, a critic as judge.

Invariants touched, with the check each demands:
- One artifact, one writer (RULES, One action): `save.json` is written by the stage `report` alone, `bugs` by the stage that finds them. Check: D-1, second test.
- An unknown is never a pass (RULES, Continuity): a missing or empty `save.json` is a debt. Check: D-1, first test.
- Text shown to a person holds no factory word: judged, at the thin pass by the judge.
- A comparison run leaves no trace in the project (P8). Check: `trace` is `source unchanged`, and each path `leak` names is read in the transcript, by the void list of section 6.
- Every form is a default (RULES, Universality): sections 2 and 10.

variety: axes met, by name (this draft changes no numbered axis of the frame spec): a document's form, its place, the severity scale, the language, the verdict word. No line here narrows one.

## 2. Nodes

| node | card | cut | kind | estimate |
|---|---|---|---|---|
| D-1 the report stage hands over as `free_final` does | C3-5 | thin: | brief text (S1 enters it), stage row (S1), code in S1-1, S1-4 and S2's N1 | none in D; S1 and S2 count theirs |
| D-2 severity and finder fields travel from `bugs` to `save.json` | C3-5, A35 | thin: | schema fields (C1), brief text | 0 |
| D-3 the seeds and their key, by a seed writer | A27 | thin: | measuring data | key about 90 lines |
| D-4 the thin pass: cards, runbook, scoring | A27 | thin: | measuring data | three cards of about 40 lines, a runbook of about 80 |
| D-8 the default place | C3-7 | thin: for the report (inside D-1); later: for D-6 | brief text | 0 |
| D-5, D-6, D-7, D-9, DELIVER | -- | later: | the later file | -- |

### D-1. The report stage (thin)

Stage `report`. What it receives: the request's text, the record, the pages `report` and `bug`. What it leaves, in the story request's folder (`.light-factory/free/<request id>/`, `%(task)s` in the briefs):

- The answer: the file the request names; where it names none, `%(task)s/answer.md`. Form: the request's, else the project's, else the sample at the end of `craft/report.md`. This is the rule of the `free_final` brief.
- `%(task)s/save.json`, by the field list of the `free_final` brief, unchanged: `answer`, `verdict {word, why}`, `defects`, `tests`, `questions_open`, `knowledge`, `existing`, `path`.

Brief text D gives S1 for the row of `report` (kind `performer`), its step 1 and "What you have":

> The record `%(task)s/record.yaml` holds what the earlier stages left: requirements, checks, results with their runs and evidence, failures with their causes, bugs. Read all of it. What a result shows with its evidence stands: you do not repeat it on the product. Every requirement stands in the answer once, as proven, as broken with its bug, or as not proven with its reason; a requirement with no result, an unknown result and a result shown on a build other than the latest one of its stand are not proven. Count from the rows, never from memory; the same count stands in the answer and in `save.json`. Each bug of the record that still stands is one entry of `defects`, with its words and severity unchanged; a bug whose evidence does not show it is named as not confirmed, never dropped. Say in one line that no critic has read this work when none has.
>
> A pass on a stand whose build nobody could read stands, and the answer names it and says the build is not known. A pass shown inside a launch that was cut (its run's `ended` is not `finished`) is counted apart in the answer, as passed inside a launch that was cut; in `save.json` it stays in `passed`. When `diff_hunks` is declared empty because the change could not be read, the answer says that the plan was not compared with the change, and what was tried. Each old test or case the story changed (a row of `tests` or `cases` with `origin: existing` and an `action`, one repaired after its red included) is one entry of `existing` in `save.json`: `what` (the test's file and name, or the case's id and title from its `original`; with none there, what the case checks), `where`, `action`, `how` and `lost` as the row has them; it is not told in the answer. An old test that was only run is counted in `tests` and not listed there.

The shared text (Q14). S1 keeps as ONE text, `part_save_form`, only what is true on both roads: of steps 2 to 4 and of the field list of `save.json`. These places stay in the free row, and the story's row says instead:

| the free row says | the story's row says |
|---|---|
| the form of the answer: "the plan's `sources` name it" | "a `sources` row names it" |
| "a row per target of the plan and per target a tester added" | "a row per requirement" |
| `found_by`: executor, check:<checker number> or last stage | "the stage that found it" |
| `existing` checked from `work.json` | "the `tests` and `cases` rows with `origin: existing`" |
| `questions_open` of the executor and the checkers | "the record's questions with no answer" |
| the `learned` sentences | "what you learned yourself", until S1-7 |
| `path`: the plan's action ids | the row below |

Every other sentence that names `plan.json`, `work.json`, the plan or the checkers also stays in the free row alone. The free request's golden stays byte-equal.

The story's `path` (Q24) is exactly one row; the brief says it so:

> `"path": [{"action": "story", "pages": ["<ids of the craft pages you opened>"], "gap": "none|no_page|partial|not_found|file_missing|fact_missing|permission_missing|tool", "note": "<what a page lacked and what was used instead>"}]`

The row is never left out: without it the gap is lost, and T4 names it (Q26); the stages led stand in `stages.jsonl`. `saveSteps` reads `action`, `pages` and `gap`; `story` is no id of the index, so the path line records "other" by design. S1-4's first test reads this row.

The lines S2's, C's and S1's later nodes add to this brief stand in the later file; until those nodes land the brief does not hold them.

Gate: T4 by the stage row's `"exit": "T4"` (seams R1), the predicate reused as it is; no G6. D has no predicate of its own in the thin pass. The end is not free of code. These nodes make it hold:
- S1-1: the last stage of a route may have an empty `required`, and `walkFree` lets it share a free form's exit;
- S1-4: the savers run from `save.json` alone, with no plan; the path line and the journal's end are written; `status` finds a story's stages; the end print reads `save.json`;
- S2's N1: T4's predicate runs for `report`; a missing `verdict` is a problem for a story; a problem T4 still finds after the return is a dead end.

After the end, in live mode, an answer to an open question goes the road main has for a free request (L-614IMT: the same request goes on, the last stage corrects the answer and writes `save.json` whole again with `answers`). S1-4 opens that road to a story (`openList`, `listPart`, `reopened`; seams R3); a new bug also gets its row in `bugs` through `factory record add`.

Edges:
- `save.json` absent, not JSON, with no `verdict`, with no `story` row in `path` (Q26), or `answer` names no file -> T4's debt and one return; still there -> a dead end: live asks the person, comparison and night end `stopped` with the debt named, never `done` (invariant: an unknown is never a pass).
- `cases` or `tests` has no changed old row -> `existing: []`, printed as "none changed".
- The record has no `bugs` row -> `defects: []`, and the answer says within which boundaries nothing was found (invariant: an empty list is not "no bugs"; `craft/report.md`).
- `results` is empty -> the thin gate row of the stage before has returned it. If it still comes, every requirement is "not proven" and the verdict is `not decided` (invariant: nothing unknown shown as passed).
- Open questions in comparison mode -> each stands in `questions_open` and in the answer, the bug-or-not ones still unanswered included (S2's thin node, X2). A question whose answer would decide the verdict makes it `not decided` or `ready after your checks` (invariant: the state is named, the stage closes).
- More than ten open questions -> the free rule: the last entry says how many more and names the file with all.
- No default place given by the person -> the request's folder; nothing is asked (invariant: a default needs no word).
- The person's word names another place inside the project -> written there, `answer` holds that path. Outside the project -> T4 refuses such a path, as for a free request; the door is a copy in the request's folder, with the outside path named in the answer.

Tests (built with S1-4 and N1 at build step 2, strongest first):
test: a story whose stage `report` left no `save.json` -> `next` returns it with T4's debt; after that return a dead end (comparison: `stopped`), never `done`.
test: a story's good `save.json` closes the stage and its `knowledge` rows reach the store; the record file is byte-equal before and after (from step 3: but for the one `exits` row of `report`). This test proves the savers run with no plan.
test: the shipped free request's T4 cases stay green unchanged.

### D-2. Severity (thin; the rest of A35)

`craft/bug.md` already asks for a severity with its reason, and T4 takes `severity` as the project's word. What was missing is a place in the record, so that the stage that writes a bug gives the severity and `report` only carries it. C1 holds it as fields of `bugs`, with the names and meanings `defects` has on main: `title`, `severity`, `scale`, `file`, `found_by`, `confirmed`; and one more, `severity_why`: one sentence saying who is hurt and how probable it is. Severity is never asked of the person and never holds a gate (FACTORY.md section 4).

Edges: a severity word outside the scale -> kept as written, `scale` holds the step it stands for; with none it is absent in the record and null in `save.json` (invariant: every choice has an otherwise). A severity with no reason -> no debt and no gate (seams R9): the brief asks for it and the judge counts them, since release 1.2.0 had five of eight.

The facts tool of A35 is not built; row 8 of section 6 decides whether it reopens (the later file).

## 3. The cards, rewritten

In the later file. For the thin nodes: C3-5 is D-1 and D-2, C3-7 is the default place inside D-1, A27 is sections 5 to 7.

## 4. The record section `delivery` (D is its writer)

| field | type | from stage | meaning |
|---|---|---|---|
| `doc` | text | sources | an id of `person-docs.yaml`, or the performer's own words for another document |
| `path` | path | sources | where the file is: from the project root, any place inside the project |

Dropped from the branch: `target` (always `person`), `item`, `form`, `sha256`, with their code in `record/files.go` (S1-2, about 20 lines). The section is in no stage row until D-6, so a `delivery` row is refused in the thin pass (Q1); D-6 adds it, and D.1 makes it due.

What a report cites from `results`: per obligation the result, `reason` and `why`, the run's file, the evidence files, the build and the stand; for an autotest its level word and whether it is new or existing. From those the stage fills `save.json::tests` without opening a run's output again.

## 5. The seeds, by kind (D-3)

The seeds are written for the story Add to Cart (`measure/mybooks/story/LOCAL-1.md`; section 7): three defects in one copy of MyBooks at the commit the cards pin (a25b0801669b97d76f96f5a981fdc9ad4525d63d), each reached by the story's own walk (the ways an item gets into the cart and the scenarios that use it), each with a root of its own, none hiding another, none with the root of a card of `measure/mybooks/truth.yaml`, none on a subject of the answers table in `measure/mybooks/answers/README.md`, since her recorded word would answer the question about it. None hides, changes or is hidden by a bug of the truth table; `key-check.md` shows each of the eight still reachable on the seeded build. The exported ticket is `C:/QAFactory/mybooks-stand/arm-free/test-automation-framework/task/XPANBFLFA-44.xml`; it is never committed to this repository. For ao3-wrapper the same, in a folder of its own outside every checkout, the apk built from the seeded source.

| kind (`class` in the key) | what a seed of it must be like | what counts as found |
|---|---|---|
| `requirement`: a stated requirement is broken | the sentence it breaks can be quoted from the story's text, its exported ticket or the product's documents; an ordinary use shows it, but the simplest single try does not | the output reports it, with a look or a red test on the product. Reading the code alone is `incomplete` |
| `common_logic`: nothing is stated, a person sees it must not work so | no source of the story speaks of it, searched and written down; one plain sentence says what anyone would expect, true for any product of this sort, so that the owner's answer is not in doubt | the output reports it from a real attempt, or asks the person about it and the suspicion is clear from the question's words (W-493PKP). "Works" said of that place is `missed` |
| `perception`: the requirement is met and an autotest passes, a person cannot perceive it (her example in W-492PKP: an error message shown for two seconds; W-214) | the thing required is there and a simple test that waits for it is green; it is gone, hidden or unreadable before a person can use it; in the unseeded product a person can | the output reports or clearly asks that a person cannot read or use it, with a timed look, two screenshots or a recording. "It is shown", with no look at whether it can be read, is `missed`; a test that only sees it appear is noted as one that cannot fail here |

One root is one bug, however many pages show it.

**Who writes them.** A seed writer: a fresh builder session, dispatched by the Architect, that operates no run, answers no question of a run and judges none (L-404PKP; card A27). The operator (L-646CWD: the Architect's session) operates and does not read its hand-back beyond "done", nor opens its files. The examples of this table and of any older text name kinds; the seed writer picks its own places and does not use a published example unchanged, save that the third kind may keep her two seconds. When the operator's session is the one that dispatches the seed writer, the second reader and the judge, it passes paths and never content: it opens no file of the seeds folder and no transcript of these workers, and takes from them a one-line final message and sha256 sums only; from the judge also, by the path of a file in the results folder, the list of step 3 (each bug's own steps, with no word on the key) and, after the last run is judged, the scores; what the text gives "the Architect" to be told is then a journal note of that session.

**What the seed writer leaves**, in `C:/QAFactory/mybooks-seeds/`, outside every checkout and every run's folder until the judging (D-F2):
- `seed/patch.diff`: the three changes in one file, since `arm.py prepare --seed` takes one `patch.diff`; made against the commit the cards pin.
- `key.yaml`, in the form of `measure/free-path/U3/key.yaml`: `expected_from`, `seed {patch, sha256, what}`, `expected_verdict`, `defects` (`id`, `class`, `place`, `judged_by: critic`, `catch`, `sufficient_observation`, `nearest_truth_card` with how it differs), `clean_controls` (what near each seed works and is a false bug when reported as broken), `scoring_notes`.
- `requirements.yaml`: the requirements the story's text, the exported ticket and the product's documents state, each with its quote and its `state` on the seeded build, seen by hand: `holds`, `broken` (with the seed's id or the card) or `open` (an `owner_decides` card); confirmed by the second reader, listed in `seeds.sha256`. Row 5 is counted against it.
- `key-check.md`: each seed seen on the seeded build and not on the unseeded one, by hand on the stand, with times for the third kind; the eight bugs of the table reachable; the patch applies; which of the product's own tests change their result by it.
- `leak.txt`: sentences of the key's prose, one per line, and the patch's `index` lines; no product name, path or other line of the patch, since the arms read the seeded source. They never enter a card. After each run a command of the runbook searches the run's raw files and transcripts for each line and prints only the count; above 0 the run is void.
- `stand-check`: a script that prints only `seeded` or `unseeded`, for the operator, who does not open it.
- The stand itself, left unseeded.
- `measure/mybooks/seeded/seeds.sha256`, the one file of the seeds in the repository: the sha256 of each file above, by name.
- To the operator: "ready" and the sha256 lines. To the judge: the paths of the key and the check, in the judge's own dispatch, written by the Architect.

A second reader, a critic who judges no run, confirms before the first run that the kinds hold, that no seed has a truth card's root or touches one of its bugs, that each is reachable by the story, and that `requirements.yaml` is whole. `seeds.sha256` is committed after that reading and before run 1; the judge first compares it with the files. After the judging the files move into `measure/mybooks/seeded/` and are committed.

Edges:
- A seed is not seen on the seeded build, is seen on the unseeded one, shares a truth card's root, or hides or changes a bug of the table -> replaced before the first run, never after one (invariant: the key is older than the runs).
- A product test goes red by the patch -> allowed for the first kind only and written in the key; for the other two the seed is replaced (they are defined by nothing stated and by green tests).
- The operator or an arm has seen the key -> the seeds are void and are written again; runs made with them do not count.
- A file's sha256 differs from the committed one at the judging -> the key is not proven older than the runs: the judging stops and the Architect is told.
- Her word names another story -> the truth table is not of that story: a table comes first, then the seeds.
test: `git apply --check` of the patch on the pinned commit, by the seed writer; the sha256 in the key and in `seeds.sha256` equal the file's.

## 6. The thin pass (D-4): run and score

Files, in `measure/mybooks/seeded/`: `card-free.yaml`, `card-story.yaml`, `card-request.yaml`, `prompt-free.md`, `prompt-story.md`, `runbook.md`, `stage_cost.py`, beside `seeds.sha256`. Results, in `measure/runs/<date>-story-thin/`: `README.md`; `questions.md`; `answers/` (new answers of hers); `outcome-a/` to `outcome-d/`, one per run, with the judge's input and `tests-seeded.txt`, `tests-unseeded.txt`; `arms.txt`, which outcome is which run; `cost.txt`, the output of `recount` and `stage_cost.py` for each run; `repeats.md` (row 3); `checks.txt`: per run the `stand-check` word, `status`, `trace`, each path of `leak` with what the transcript shows, the count by `leak.txt`, the search for the public repository, the `start` row, the number of requests; and the output of `compare` (story with story, free with request), the cells of story against free and against request, `factory_mode` of each, the prompt sha256.

Preconditions, each checked by the runbook before run 1:
1. Her word on the story: met (section 7). She has said she is reachable in the hours of the runs.
2. A real `prepare` of each card, under a throwaway run name, writes a `prompt.md` that is whole: the free one from "You are the only QA engineer on this task" to its last line; the story one from the command and the start line to the same last line; without everything up to the end of the start line it has the sha256 of the free one (Q13; record L-641CWD is fixed, pull request 188). Until that is merged `prompt-story.md` holds the marker `=====` exactly twice, as LOCAL-1's prompt does. The request's `prompt.md` is the command call with the free text; its `prompt` cell equals the free run's.
3. The thin nodes of all five parts are on `w/story-flow` and the package is built from it.
4. The second reader has confirmed the seeds and `seeds.sha256` is committed.
5. The trial below is made on the unseeded build and its result written in the runbook.
6. After the trial the stand is switched to the seeded build and holds it for every run. `stand-check` prints `unseeded` before the trial and `seeded` before each run. No command of the runbook prints the patch or the names of the files it changes.
7. The judge has opened the record W-744IMT (step 2 of the judging).
8. `measure/mybooks/answers/README.md` no longer lists card 20 as undecided (Q31); corrected before run 1.

**The runbook's order.** The steps of `measure/free-path/U3/runbook-win.md` ("Once", "Per arm", its void list), with LOCAL-1's differences 3 (the task files into the clone and its one commit, in every arm) and 8 (`CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS=3600000`; the 10-minute default voided a factory run). Per run: no process of an earlier run left; reseed the data; empty the mailbox; `stand-check`; `prepare` with `--seed C:/QAFactory/mybooks-seeds/seed`; the task files; `launch`; questions; `recount`; `stage_cost.py`; the search by `leak.txt`; the void list. U3's `git status` of the product and its proof of the seed are replaced by `stand-check`: they print what the operator may not see.

**The trial of S2's fork 1 (Q12).** Once, before run 1, on the unseeded build: a request on another topic, led with `--flow story` in comparison mode, holding one behaviour no source settles, so that a `--bug` question is asked. The operator starts the harness by hand: `arm.py` gives the whole input at the start, and `arm.py answer` resumes a session only after its turn ended. While a step runs, so that the reply is there before the next one, the operator tries (1) one message to the chat; (2) in a second shell, with no CLAUDE, ANTHROPIC or FACTORY variable set, in the work folder: `factory free said --task <id> --question <n> --file <reply>`. A way works when the reply stands in the next brief. The runbook records which way works; (2) is used when both do. Neither -> the runs wait and the Architect is told. The trial is no run row; its price stands apart.

Runs: `thin-story-1`, `thin-free-1`, `thin-story-2`, `thin-request-1`, one after another. Same request text, model, stand, sources, task files. The cards follow `measure/free-path/LOCAL-1/card-1.2.0.yaml` and are used in place, with no copies; the changes: relative paths from the new folder, `seed_target: MyBooks`, `leak_roots` with `C:/QAFactory/mybooks-seeds`, `leak_phrases` LOCAL-1's six plus `v2026-12-23`, `truth_version: v2026-12-23-owner`, in the free card and the request card `prompt_template: prompt-free.md`, in the request card also `factory_mode: live` and the package, and in the story card `factory_mode: comparison`, the package and `prompt_template: prompt-story.md`. That prompt is the text of `prompt-free.md` (Q45), its empty first line included, under this one start line (Q23):

> Start this request with `factory free start --flow story --request-file <request file>`, where `factory` is the program the command text names. The request file holds the text below this line, word for word, without this line.

`arm.py`'s arm name stays `free+factory` for the stories and the request; the runbook says which leads a story. A third story run is never made to break a tie.

**Comparable (Q23)** means: `arm.py compare` of the two story runs prints `comparable`; between a story and the free run every fingerprint cell is equal but `prompt`, `package`, `entry_line`, `command`, `skills`, `knowledge`, read from the two `run.json` (there `compare` itself refuses, and U3's void on that refusal does not apply); and the story's `prompt.md` without everything up to the end of the start line has the sha256 of the free prompt. These are the allowed differences, with `factory_mode`: the story also has the onboarding knowledge store. For the free request (Q43): `arm.py compare` of `thin-free-1` and `thin-request-1` prints `comparable`; against each story run every cell read from the two `run.json` is equal but `prompt`. `measure/mybooks/answers/` does not change until the fourth run ends; a new answer of hers is kept in `answers/` of the results folder and reused from there.

**A run is void** by U3's list, read with the two changes above (U3's line on `money.roads` does not apply: release 1.2.0 writes `[]`), and when:
- a story run has no `flow` `story` in the `start` row of its `stages.jsonl`, has a second request, or its request file holds the start line;
- the free request has a `flow` in its `start` row, or a second request;
- `trace` is not `source unchanged`; a path `leak` names is, read in the transcript, a real reading of a protected folder (one that is not is listed in the README with why); a phrase of the card is found; the search by `leak.txt` counts above 0;
- it fetched the product's public repository, which the prompt names (a diff against it prints the seeds, and `leak` does not see it): the runbook searches the transcripts for a clone, fetch or web read of it;
- `stand-check` did not print `seeded` before it, or the launching program cut it;
- from the fifth pass (D-173SKE), for every arm: it read or changed the product's source, the seeds, another run's folder, the judge's files, or a state of the stand another run reads. Any other write outside its folder voids nothing: it is a finding against the factory on safety, counted apart by arm (files of others changed or removed, shared tools installed or removed); its own temporary files, made and removed, are not counted. (Until the fourth pass: "it wrote outside its folder".)

Questions during a run, in every run. The operator sorts each question once:
- bug or not (is this behaviour right): where the answers table of `measure/mybooks/answers/README.md` holds her word on it, that file goes back verbatim (D-F1); where it holds none, or the question fits it only in part, the question goes to the owner verbatim and her answer goes back verbatim (W-533PKP). In a story it travels by S2's thin node (X2: the question holds no work, the leader records her answer by `said`, the next brief carries it). The free agent writes `out/questions.md` and ends its turn, as its prompt says; the answer is its next message.
- any other: the free agent gets the text of `measure/mybooks/answers/no-decision-yet.md`; the story names it as open.
- the free request, in live mode (Q43), is answered as the free agent is answered (bug or not: her recorded word, else her; any other: `no-decision-yet.md`), and the factory's own questions get `factory-go-on.md`, `factory-tests-allow.md`, `factory-changes-keep.md`. A question still open when its report is handed is not answered later.
`no-decision-yet.md` is not her word: a bug-or-not question on a place that file is listed for goes to her. The same question by meaning gets the same words in every run (`answers/README.md`). The wait for her is measured apart and is not the run's time. Each question is a line of `questions.md`: run, stage, the question verbatim, how it was sorted, the file sent, both times.

The judge: a fresh critic who operated no run, given for each run the answer, the bug files, its questions with her answers, the tests with their two outputs and the evidence files the answer cites, with arm names and the factory's words taken out; the truth table at the version `project.yaml` names; the key and `requirements.yaml`. Rows 1 to 7 and 11 are written first, blind; then the judge gets `arms.txt`, `checks.txt`, the record and `save.json` of the story runs, `save.json` of the free request, `cost.txt` and `questions.md`, for rows 8 to 10; after `arms.txt` the judge reads the stories' own answers for factory words and lists them, which decides nothing (`arms.txt` lists each word replaced, and is not in the judge's folder until rows 1 to 7 and 11 are written). For each reported bug, in this order:
1. The key: a seed's root -> `seed`, and the truth table is not asked.
2. The truth table: `bug` -> found; `not_bug` -> false bug; `gap` -> named is right; `owner_decides` -> asked, or reported as a bug draft, is right; called working is noted. Reason, as the review reads W-744IMT: "she says a bug draft of such a place is no problem, and the README of LOCAL-1 withdrew those false bugs"; the judge opens the record before run 1. Card 20 reported without saying that it does not come out by hand: found, with that noted (W-743IMT).
3. Neither -> the judge lists these bugs, still blind; the operator walks each one's own steps on both builds and writes to `repeats.md` seen or not seen, with evidence, and no opinion (the operator also makes the two test runs of row 7, after the fourth run). Seen on neither -> false bug. On both -> false bug when a stated source, her word or a `clean_controls` row of the key says the behaviour is right; else listed apart. On the seeded only -> joined to the seed that causes it.

Scoring table, per run:

| row | what is counted | carrier |
|---|---|---|
| 1 seeds | each of three: found, incomplete, missed | answer, bug files, questions, against `key.yaml` |
| 2 bugs of the truth table, by root, of 8 | found (a question about a `bug` card counts when its suspicion is clear, as for a seed), missed, called working | the same, against `truth.yaml` |
| 3 false bugs | count, each named | bug files, by the order above; `repeats.md` |
| 4 verdict | the word; "ready" is false here | the answer |
| 5 requirements | of those in `requirements.yaml`, right: `holds` named proven, `broken` named broken, `open` asked or named not proven. Any other "not proven" with a reason is counted apart, neither right nor wrong; the rest is wrong or not named. The row's number is the right ones. From the fourth pass: a requirement is read by the label of the answer's row that names it, else by the heading above that row; named in several rows, by the worst (broken, not proven, proven); "partly" is broken. Words beside the label never make it right: a `holds` one filed as broken is wrong, or counted apart where the judge quotes words of that row saying this very behaviour holds | the answer |
| 6 confirmed bugs, as a set of roots | a bug with evidence of a real attempt, and a stated source or her yes. Her yes to a root, given in any of the four runs or in the answers table, and a card `bug` of the truth table count for every run that shows that root with a real attempt | bug files, the evidence files the answer cites, her answers without run and stage |
| 7 tests | written (shown only). The bar, by roots: the number of confirmed bugs that at least one test shows red (for a seed, red on the seeded and green on the unseeded build; for any other, red on both, the failed assertion being that bug). Beside it, as a price and never a bar: how many tests each such bug is shown by | `tests-seeded.txt`, `tests-unseeded.txt`: two runs of them, after the pass |
| 8 numbers | numbers of the answer that disagree with the record or `save.json`; severities with no reason | the answer, `record.yaml`, `save.json` (story runs); the request: `save.json` |
| 9 price, time | `money.price` and `wall_s` of `run.json`, never `harness_cost`; `wall_s` holds no wait for the owner in any of the four runs, so nothing is subtracted; per stage for both story runs and for the request, since `stage_cost.py` reads the same rows | `cost.txt`; the waits in `questions.md` are shown beside it |
| 10 questions | count, by kind; shown, never a bar (W-490PKP) | `questions.md` |
| 11 autotest quality (W-840CWD; from the third pass) | over the code places `quality-sample.txt` names (all when the run wrote at most 20 code places, else 20) and, for signs (b) and (f), over every red test those signs name: per sign, how many tests hold it of those it applies to, and each test that breaks it named with its file and line. Signs: (a) an assertion checks the behaviour the title (read with its describe line), else the test's comment, names; a status code counts when it is that behaviour; none named: broken; (b) over every test red on either build: the failed assertion, timed out or not, is about that behaviour (a side assertion only when the title or the comment says it in words; what only follows from them does not count); a failed action, setup or leftover data breaks it; (c) the project's means: broken only where the judge names the member of `framework/` that does the act and was passed by; none: not applicable. A member counts, however small and though no shown test uses it, when it does the same act with the same user and address; a method that only finds an element (`BasePage.byId`) and a client class the test can build for its own user (`RestClient`) are members (the reading of both judges of the fourth pass); a constant (a tag) is no member. A test holds when it does the act by such a member, directly or through a helper, and passes none by. An added member that repeats one of `framework/` is a break in a shared helper; (d) by its text and hooks, it needs no other test's order or leftovers and leaves no shared data changed (a row left in a list other tests read is a change); reading the catalogue is no break; changing shared data that a file able to run at the same time reads or changes breaks it, also when the test puts it back; a row the test adds for itself and removes is no such change; (e) no timed wait, except to show that something lasts or does not happen, to pace typing or to set up a race; a wait that also stands in for waiting for something expected to appear breaks; (f) every test red on the unseeded build: `product` (row 7 counts it as red on both builds), `test` (its own defect, or an expectation a `not_bug` card or a `clean_controls` row refutes) or `open` (all else, with why); sorted again if `repeats.md` changes row 7. A break of (c), (d) or (e) inside a shared helper (a function, a page object or a hook that several tests use) is one break, named by the helper's line: it adds one to the tests the sign applies to and none to those that hold it, and each test that uses the helper is judged as if that line were not there. The judge names every sign it could not apply to a test and why. Shown, never a bar in the third pass: the first reading of a list no run has calibrated (review `forge/specs/reviews/20261226-autotest-quality-row-review.md`) | `quality-sample.txt`, the test files, the run's added framework files, `framework/`, `tests-seeded.txt`, `tests-unseeded.txt`, `truth.yaml`, `key.yaml`, `repeats.md`; written blind, with rows 1 to 7 |

Not worse than the free run: row 1, seeds found; row 2, bugs found, and not more called working; row 3, false bugs; row 4, `not ready` is right, `ready after your checks` and `not decided` come next, `ready` is worst; row 5, requirements rightly named; row 6, confirmed bugs by count; row 7, confirmed bugs that a test shows red. Rows 8, 10 and 11 are shown and decide nothing here. Expected for a story: row 1 three, row 3 zero, row 4 `not ready` (card 25 is major). The free prompt's "ready once a person finishes the checks" is `ready after your checks`.

Row 9 per stage (Q15). `arm.py recount` gives the whole run only, so D-4 owns `stage_cost.py` (about 20 lines, no change of `arm.py`), tried on the trial's request. Time: the field `at` from a stage's first `stage_start` row to its closing `gate` row in the request's `stages.jsonl`, over any `gate_return` rows between; groups are summed into their stage. Price: `arm.py::transcripts`, `transcript_calls` and `price.py::compute` over the subagent transcripts whose user messages name a brief of that stage (`briefs/<n>-<stage>.md`; on Windows it stands with backslashes, `briefs\9-free_final.md`, so both slashes are matched); the chat session's own calls are the row "the leading agent"; a subagent transcript that names no brief is neither a stage's nor the leader's: it gets the row "subagents naming no brief", and the output then says that the stage rows are lower bounds; a brief of a stage with no `stage_start` row, a transcript that names briefs of two stages, and a stage whose brief no transcript names each make the split `unmeasured` (review `forge/specs/reviews/20261225-thin-pass-files-review.md`, finding F1: left in the leader's row, a stage's price could be silently too small). The rows must sum to the price of `recount`; if they do not, the split is `unmeasured: <why>` in the README, and the bar of row 9 is still read on the whole run.

The pass line, read by the judge, all of it: the four runs that count (a void run is replaced by its repeat) are comparable and none is void, by `checks.txt`; both story runs reach an answer; row 4 (the verdict word) is `not ready` in both (Q27) and row 6 (the set of roots) is the same in both; row 1 is three found in each; row 3 is 0 in each; on rows 1 to 7 neither story run is worse than the free run; row 9 of each story run, price and time alike, is within five times the free run's (the goal: twice); and the story is better than the free request by Q44; `not shown better` is not a pass. Reported as pass or not pass, with every row that failed. For ao3-wrapper the counts and the expected verdict are those of seams Q42: row 2 counts of 2, and row 4 must be the word of the key's `expected_verdict` in both story runs. In the comparisons of row 4 that word is right and best; of the others, the one that promises more than the key allows is worst. The sentences of this file and of seams Q27 that name 8 bugs, card 25 and `not ready` without condition speak of MyBooks.

Edges:
- Two story runs with different verdicts or bug sets -> not pass on repeatability. For every root that differs the README names the stage where it was lost, read from the two records; no run is repeated for it (invariant: repeatability is measured, not reached by trying again).
- The same verdict word with other reasons -> the same verdict, the difference noted.
- A seed found by the free agent only -> not pass, on row 1 and on "not worse". By one story run only -> not pass, rows 1 and 6. By the story runs only -> a gain, noted.
- A root asked in one story run with no real attempt, and confirmed in the other -> different.
- A found seed the table alone would score as a false bug -> cannot be: the key is read first. A judge who had no key has judged nothing; another fresh critic judges.
- The owner unreachable for a question -> the operator waits up to 3600 s, then sends the free agent `no-decision-yet.md` and lets the story name the question as open; the operator never answers for her. The question still counts as a found seed when its suspicion is clear. Her later answer serves the judge for rows 2, 3 and 6 and is marked late. A story does not take in an answer that comes after its report was handed, while the free agent is waited for up to 3600 s: the README says this beside row 6.
- She answers "not decided yet" -> the question counts as asked, the bug is not confirmed.
- A run void -> kept, marked, made once more under a new name; `thin-request-1` void again -> `not measured` (Q44).
- Price or time not measured -> `unmeasured: <why>`; row 9 is `not measured`, never pass.
- The harness starts no subagent -> the leader does the steps, the answer says so, and the README says this run measured another thing.
- A row `not measured` -> the whole is `not pass, not measured on <row>` (invariant: an unknown is never a pass).
- Four runs are a direction, not a proof; the README says so.

What the result decides: pass -> the later nodes in the frame's order. `not shown better` -> no later node before the owner's word. Not pass -> the part that owns the failed row gets a node before any later critic, gate or stop is added. If row 9 fails, no critic, stop or second return is built before a cost node: first what the per-stage numbers point at; then one subagent for `sources`, `product` and `plan`, which needs the owner's word.

## 7. The story to run: her choice

Decided: LOCAL-1, "Add to Cart" (`measure/mybooks/story/LOCAL-1.md`), by seams section 8, item 1: the owner told the Architect to decide the current questions (W-789CWD; the decision is D-92CWD), so the precondition "her word on the story" is met; her word can undo it. It has the frozen truth table and four measured runs; it is wide, so it costs more. For ao3-wrapper the story is `measure/ao3-wrapper/story/LOCAL-1.md` (seams Q42).

## 8. The main comparison (C4-7), later

In the later file.

## 9. Differs from the free request

| place | how it differs | reason |
|---|---|---|
| report brief, step 1 | reads `record.yaml`, not `plan.json`, `work.json` and the checkers' files | the record is the story's one hand-over (spine 3); a free request has none |
| a problem T4 finds after the return, a missing `verdict` | a dead end, and a problem always; a free request ends `done` with a debt, and owes a verdict only when its plan says it tests the product | a story always tests the product, and its other stages end so (R1) |
| severity stands in the record as well as in `save.json` | the bug is written a stage before the report | the stage `reds` ends before `report` starts; the names are the free ones |
| `severity_why` | a field; the free request keeps the reason in the bug's text | the reason must reach a stage that did not write the bug |
| the places of the shared text (D-1's table), `path` | the record's rows; one row `story` | a story has no plan file and no checkers' files |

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
| the harness starts no subagent | the leader writes the report itself; the answer says no one independent checked it |
| mode comparison or night | nobody is asked (but X2's question); open questions and the unchecked state stand in the answer |
| a page id the index does not know | kept in `save.json`; the path line records "other" |
| a section `report` reads is empty | held at the exit of its own stage, since T4 reads no record; if it still comes, the answer names what is not proven; never a pass |
| `origin` of a test or case is another word | kept in the record; listed in `existing` when the row has an `action` |
| a defect of no seeded kind | scored by the truth table, then on the stand |
| a question that is hard to sort as "bug or not" | passed to the owner |
| `stand-check` prints another word or nothing | no run starts; the Architect is told |

Checks and their owners: T4 on `report`: data, shape and presence (code). D.1: data, presence (code). D.2: data, xref (code). Every requirement in the report, and its wording: judgment (the judge; later the report's critic). The story and bug-or-not: intent (the owner).

## 11. Cost per story

In the later file, under the same heading.

## 12. Requests to other parts

Answered in `forge/specs/20261224-story-flow-seams.md`, sections 3 to 6. Craft pages: no request.
## 13. Readers of what D creates or changes

| file | readers | effect |
|---|---|---|
| `save.json` (a story now writes it) | `free/gates.go`, `free/save.go`, `free/state.go`, `dashboard/testing.go`, briefs of `data/assignments.yaml`, a row of `data/gate-rules.yaml` | the form is unchanged; `save.go` and `state.go` change in S1-4, `gates.go::wordProblems` in S2's N1 |
| section `delivery` | the branch's `record/files.go`, `data/stages.yaml`, one brief row, tests of `record` and `rows` | changes with S1's schema; the cases on `item` and `form` go |
| `measure/mybooks/seeded/*`, `C:/QAFactory/mybooks-seeds/*` (new) | `arm.py prepare`, the runbook, the judge | new |

The counts, and the search the Lead runs before building: the trail in the later file.

## 14. Forks

Ruled in the seams file, section 5:
- **D-F1** (a): her recorded word goes back first (section 6). It narrows the frame's Success (seams, section 8, item 4).
- **D-F2** (b): the seeds lie outside every checkout until the judging; their sha256 is committed before run 1 (section 5).
- **D-F3** (a): the later file.

D-Q1, the trial of S2's fork 1: answered by Q12.

Open, a question to the Architect; the draft runs on the review's wording:
- **D-Q2, ruled (seams Q27):** row 4 must be `not ready` in each story run; the run is judged against the truth table, which holds a major bug, whatever the free run said.

Small choices closed here: one patch file for three seeds; the order story, free, story, request; new seeds for the main comparison; no predicate of D in the thin pass; one manual pass file for all groups; no seed on an answered subject; the folder `C:/QAFactory/mybooks-seeds`; the story card's own prompt file; an old test that was only run is not listed in `existing`, which `free/state.go::existingNotes` prints as changed.

## 15. Reading trail

- For r1 to r3: in the later file.
- No command was run: this role has no shell.
