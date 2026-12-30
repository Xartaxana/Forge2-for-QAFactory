# Story flow, part P: a run and its proof (C4-4, A9, A29)

## Revision r3 (t-11004CWD, by the part's review forge/specs/reviews/20261224-story-flow-part-P-review.md and the seams file v5, section 9)

- F1, F4, F6, F11 -> the brief lines, with `finished` said and Q21's `quote` in place of F6's wording -> P3
- F2, F3, F5, F8, F9, F10, F13 -> P2 rewritten whole: a text for every refusal, the order of the checks, `measure` over S1-2's `fileStore`, `derivedFrom`, the test rows
- Q21 -> `results.quote` -> P1, P2, P3; sections 1, 2, 4, 5, 6
- F7 (Q4) -> P2 point 8; PQ-1 and PQ-2 ruled -> section 7
- F12 -> P4 in the second file; P4 and P5 moved there -> forge/specs/20261224-story-flow-part-P-later.md
- F14 -> S1-2's own fix (`fileStore` and `#`, `::`, `:<digits>`, `factory.*`); nothing changes here
- review D, F15 (Q22) -> P3, `report`; review C, N1 (Q20) -> P1, `readers`
- the estimate of P2 -> its heading and section 8
- moved word for word to the second file, to stay under the cap: the block of revision r2, the four ruled forks PF-1 to PF-4, the cards' texts (section 9)

Draft of the designer t-10976CWD, 24.12.2026, revised by t-10993CWD, for the frame forge/specs/20261224-story-flow-frame-plan.md (v5) as amended by the seams file, which wins over this draft. Owner's word that starts the design: W-783CWD, "нет времени ждать итогов использования. Делаем сейчас". Code is named as `path::symbol`: "main" is `factory/` of the main checkout, "branch" is `w/story-flow` before main is merged into it. Not built, not run: the designer had no shell. Every number of cost here is `estimate, not verified`.

designer: this file, for the acceptance of the Lead

## 1. The direction in short

The executor runs the project's tests itself, sends the output to a file in the request's `evidence/` folder, and writes rows. The one small tool is `factory record add`, extended: it takes `runs`, `evidence` and `results` rows, opens each named file, adds what it measured (sha256 and size), and refuses a `passed` that nothing can show. No new verb, no runner, no parser, no copy of files.

Why no separate tool: the branch already lets an executor name a case file while code adds its digest (`tools/record/files.go::attachDigest`). A run is the same act. All other content of a run row is the executor's word whoever types it, so a second verb would add a door and no truth.

Variety walk (axes by name; the designer did not open the old frame spec's numbered list, see the trail):
- test runner and its output: any form is kept, and code knows none; its one look inside is whether a `quote` stands in the file (Q21).
- where tests run (here, CI, a remote stand, by hand): one row form; the output or the link's text is saved to a file.
- stands: one, many, none: the project's own name in `stand`, or `none: <what was tried>`.
- build identity: known, unknown, stated by another: `build` with `build_from`, or `unknown: <what was tried>`.
- operating system and harness: nothing depends on them; the harness's own time limit is said in `why`.
- narrows: none. The word set of `results.result` is closed, and its member `unknown` takes the rest.

## 2. Differs from the free request

What main does today: `data/assignments.yaml` row `part_runs` has every stage append one line per launch to `runs.jsonl` (`run` = the file with the output); `work.json::done[].evidence` lists files; `save.json::tests[].list[].result` is `passed | failed | not run` with `why`; gate T2 (`tools/free/gates.go::evidenceFault`) checks that each evidence file exists. The stand, the build and the exit are kept nowhere as fields: they stand in prose by the pages `stand` and `test-code`.

| the same thing | free request | story | reason |
|---|---|---|---|
| folder of proof | `evidence/` of the request's folder | the same; no `runs/` folder | no difference |
| the line per launch | `runs.jsonl`, brief part `part_runs` | the same file, same part, same words | no difference; the dashboard (`tools/dashboard/testing.go::runRates`) reads it unchanged |
| the output's name | `run` | `runs.run`, the same path as in the line | no difference; it joins row and line |
| a sentence of reason | `why` | `why` | no difference |
| the outcome word | `result`: passed, failed, not run | `results.result`: the same three and `unknown` | a free request may leave an unclear outcome in prose; a story joins each outcome to a requirement, so the unclear one needs its own word or it becomes a pass or a gap |
| a pass printed before a launch was cut | counted by the agent | counted with `results.quote`, the output's own line | the gate can point to the proof, and no second launch is needed (Q21) |
| who writes | the agent writes JSON files | `factory record add` | frame, spine 3: one record with links |
| a run | only its counts | also a `runs` row: command, exit, how it ended, stand, build | the counts cannot say on which build a requirement was shown; the row does not repeat the counts |
| an evidence file | a path in a list | an `evidence` row with an id | one file serves several results and a bug; C needs the sides of the check on it; code adds the digest |
| which files count | any file inside the project | the type `path` has the same bound; a run's output and a capture must also lie inside the request's folder (P2, `proofShape`) | the bytes are opened again by later stages; a project's own report folder is overwritten by its next run. The way out is the free request's own: copy it to `evidence/` |
| when it is checked | at the stage's gate | at the write, and again at the gate later | a row refused at once costs one call, a returned stage costs a brief |
| `results.run` | a file | the id of a `runs` row | the stand and the build are reached through it; the file is one step away |
| `results.reason`, `attempts`, `question`, `where` beside `why` | only `why` | all, optional | the frame gives S2 the reason words (A33), and S2's words need these fields |

A free request changes in nothing here: `tools/free` is not touched, its tests stay as they are.

## 3. Nodes

All code on `w/story-flow`. What is written when, by the build order of the seams file, section 4:

| step | file and function | written | by |
|---|---|---|---|
| 1 | `data/record-schema.yaml`, sections `runs`, `evidence`, `results` | P1 | S1's builder |
| 1 | `exit_check/trace.go::resultGap`; `status` renamed in the fixtures of `record` and `exit_check` | `result` for `status`; the words of P1 | S1's builder |
| 4 | `record/proof.go`, `proof_test.go`; `files.go::needsDigest`, `attachDigest`, `checkDigest`; `fields.go::checkContent`, `field`; `history.go::derivedFrom` | P2, after S2's N2 (step 3) has left the package `record` | P's builder |
| 4, beside P2 | `data/assignments.yaml`, the story's briefs | P3's lines word for word | S1's builder |
| later | `exit_check/proof.go`, `proof_test.go` | P4 | P's builder |
| later | craft pages; the critic's rows, entered when N8 lands | P5 | S1's builder for the rows |
| later, with S2's N10 | `data/knowledge-keys.yaml` | P6 | P's builder |

Between step 1 and step 4 the record takes the three sections with no proof check; nothing ships in between.

### P1 (thin, build step 1): the proof fields. Data

owns: the text of three sections; S1's builder enters it into `factory/data/record-schema.yaml`. Every field below is `text` unless another type is given. The schema's two service keys: `from_stage` stays as the branch has it, `product` for `runs` and `evidence`, `tests` for `results`; `readers` of a field is `["record"]`, and `["exit_check", "record"]` for a `ref` or `refs` type (Q20): here `runs.checks`, `evidence.run`, and `obligation`, `run`, `evidence`, `question` of `results`. A `path` is written as the brief prints it, from the project's root.

`runs` (prefix `RUN`): the key `writer` is removed; the branch's fields `path`, `status`, `variant` are replaced by

| field | need | meaning |
|---|---|---|
| `command` | yes | the command as run, or where it ran ("CI pipeline 812") |
| `run` | yes, type `path` | the file with this launch's output, a file of its own |
| `exit_said` | yes | the exit as the executor saw it: `0`, `1`, `none` |
| `ended` | yes | `finished`, `timed out`, `cut`; any other word is kept as said |
| `stand` | yes | the project's name for the stand, or `none: <what was tried, or why none is needed>` |
| `build` | yes | the build's own identifier, exactly as read, or `unknown: <what was tried>` |
| `build_from` | unless unknown | the command or place it was read from |
| `purpose` | no | `checks`, `health`, `reset`, `narrower`; any other word kept |
| `checks` | no, type `refs:checks` | the checks it was made for |
| `why` | no | what a reader must know: a time limit and whose, a part of the output not kept |
| `sha256`, `bytes` | by code | measured from the file |

`evidence` (prefix `EVD`): the key `writer` is removed; `variant` is removed;

| field | need | meaning |
|---|---|---|
| `path` | yes, type `path` | the kept file |
| `shows` | yes | one sentence: what it shows |
| `run` | either this, type `ref:runs` | the launch that made it; its stand and build hold |
| `stand`, `build`, `build_from` | or these | for a capture with no launch (a manual pass) |
| `real`, `substituted`, `answers_from`, `absent` | no, type `list` each | C's fields for the sides of a check, for a row no link names; C owns their meaning and check (C.3 `sides_named`) |
| `sha256`, `bytes` | by code | measured |

`results` (prefix `RES`): `obligation`, `run`, `evidence`, `variant` stay as on the branch; `status` becomes `result`;

| field | need | meaning |
|---|---|---|
| `result` | yes | enum `passed`, `failed`, `not run`, `unknown` |
| `why` | unless passed or failed | one sentence, the project's own word included (skipped, flaky, quarantined) |
| `quote` | for `passed` on a launch whose `ended` is not `finished` | the line of the launch's saved output that shows this check passing, as the file has it; a part of the line is enough |
| `reason` | no in the thin pass | S2's words (A33); needed when S2's N5 lands |
| `attempts` | no, type `list` | what was tried to get the result |
| `question` | no, type `ref:questions` | the question whose answer the result waits for or rests on |
| `where` | no | where the check could be run, when it cannot be run here |

Which reason needs which of these fields is S2's rule (N5); P2 does not check it.

The branch's thirteen words map so: green, passed -> `passed`; red, failed, bug -> `failed` (the bug is linked by `reds.bug`); blocked, waiting, deferred, not_planned, unreachable, not_run, not_reached -> `not run` with `why`; pending -> `unknown`.

How the exit is marked as the executor's word (N7): by the field's name `exit_said`, and by the mark every record row already has, `obtained_by: agent_word` (`tools/record/edit.go::append`). Only `sha256` and `bytes` are measured by code, and a caller who supplies them is refused.

test: `tools/rows/schema_test.go` passes on the shipped file; a row with the old field `status` is refused as unknown.

### P2 (thin, build step 4): the write check. Code, about 155 nonblank lines

owns: `factory/tools/record/proof.go` (new); in the same package `files.go::needsDigest`, `attachDigest`, `checkDigest`, `fields.go::checkContent`, `field`, `history.go::derivedFrom`; `factory/tools/record/proof_test.go` (new). It starts from what S1-2 (step 1) and S2's N2 (step 3) left in the package, not from the branch as read here: N2's admission of a tool's rows and groups, and S1-2's `checkPath`, `availablePath` and `fileStore`, stay as found. The builder's first act is to re-read these names on the merged branch and to report one that moved. `factory/tools/local/store.go` does not change.

The three sections are written by the executor through `factory record add`, `revise` and `stale` with `--task <id>`. The command takes the stage and the group from the step in flight; `proofShape` reads neither.

The order of the checks on a row, so that the text the performer sees is P2's:
- `checkContent`, first: a `sha256` or `bytes` from the caller;
- `checkContent`, per field: `field`, which now says why by the kind of refusal (point 3);
- `checkContent`, last: `proofShape` (point 4), at the write and at every load; it only chooses by section: `launchShape` for `runs` and `evidence`, `resultShape` for `results`. A row with a word for an empty section never reaches it (`body` returns first);
- after `checkContent`, at the write only: `attachDigest` (point 5), then `quoteStands` (point 6). At a load P2 opens no kept file, so a lost file never makes the record unreadable.

A general check the builder finds before one of these, which would answer a case below in general words, is moved behind it or prints its text.

1. `proof.go::measure(s local.Store, value string) (sum, size string, err error)`, about 10 lines: S1-2's `files.go::fileStore` gives the store and the name, `Store.Read` the bytes, `record.Digest` the sum, `len` the size. No limit: an output is never cut. An absent file returns `fs.ErrNotExist`. The price: a file is held in memory while it is measured; streaming can come when C8 exports `changes.go::hash`.
2. `proof.go::fileKey(section string) string`: `run` for `runs`, `path` for `evidence`, else empty. `<request folder>` in every text below is printed as the real path, `paths.WorkRel(s.Project, s.Work, "free/" + <the header's request>)`.
3. `fields.go::field`, for every section, replaces "expected path (text)" and its like for three kinds; any other refusal (a reference, a list) keeps its text, which names the field and the door:
   - a path: `<field>: name one ordinary file inside the project by its path from the project's root; copy a file kept elsewhere to <request folder>/evidence/, and of a folder keep its log or an archive`;
   - a secret: `<field>: mask the secret value, then add again`; for `quote`, whose words must stand in the file: `quote: leave the secret value out; a part of the line is enough`;
   - a closed word: `<field>: use one of <the enum>; your own word goes into why`, the last clause only where the section has a field `why`.
4. `proof.go::(v validation) proofShape(row Item) error`. In this order:
   - `runs` and `evidence`, the file of `fileKey` lies inside the request's folder, by `paths.Rel` from that folder to the path joined to the project's root. Refusal: `<field>: a run or a capture keeps a file of this request; copy it to <request folder>/evidence/ and name the copy`. This is P's own rule; the type `path` is bounded only by the project's root and serves the other sections.
   - `runs`: the fields P1 marks "yes"; `evidence`: `path` and `shows`. Refusal: `<field> is needed: <its meaning in P1>`.
   - `stand` and `build`: the word before the first colon, trimmed and without case, decides: `unknown` in `build`, `none` in `stand`. With nothing after it: `build: say what was tried: unknown: <what was tried>`; `stand: say why: none: <why none is needed, or what was tried>`.
   - `build_from`, unless the build is unknown: `build_from is needed: the command or place the build was read from; or write build as unknown: <what was tried>`.
   - `evidence` with neither `run` nor both `stand` and `build`: `evidence needs run, or stand and build`. With `stand` and `build`, the two rules above hold.
   - `results` with no `result`: `result is needed: passed, failed, not run or unknown`.
   - `not run` and `unknown` with no `why`: `<result> needs why: one sentence`.
   - `failed`: a named `run` or `evidence` row whose `bytes` is not `0`; `ended` is not read, since a launch cut later may already show the failure. Refusal: `failed needs a launch's output or a capture that is not empty; way out: save what you saw to a file under <request folder>/evidence/ and name it`.
   - `passed`, when `run` is named: its `bytes` is not `0`, and its `ended` is exactly `finished` or the row has a `quote` that is not blank. When no `run` is named: at least one `evidence` row whose `bytes` is not `0` and which names no `run`, or names one whose `ended` is exactly `finished`; a `quote` does not help here, since no launch is named for it. An `evidence` row that names no `run` but keeps the file of an earlier `runs` row (the comparison of point 5) counts as naming that row, the latest one if there are several; whether that row is live is not asked, so a load judges as the write did (test: a cut launch's own output added as a capture with no `run` carries no `passed`, and the refusal names the run).
   - Refusal of a `passed` whose launch, named in `run` or reached through `evidence`, left output and did not finish: `passed on <RUN-n> needs run and quote: its ended is "<word>", not finished; way out: name <RUN-n> in run and put into quote the line of <its file> that shows this check passing; or correct its ended if the launch did finish; or launch the check again in a part that finishes; or write result unknown with why`.
   - Refusal of any other `passed`: `passed needs a launch whose ended is finished and whose output is not empty, or a capture; <RUN-n> has ended "<word>", <n> bytes; way out: correct that row if the launch did finish; run again in parts that finish; a runner that is silent on success: run it with its verbose output; else write result unknown with why`. With no launch named, the clause on `<RUN-n>` is left out.
5. `files.go::attachDigest`: `needsDigest` also names `runs` and `evidence`; for them it calls `measure` and sets `sha256` and `bytes`. `cases` keeps the digest S1-2 attaches at step 1; `delivery` is not measured. Two refusals:
   - an absent file (`checkPath` lets it through): `<field>: no file at <path>; save the output under <request folder>/evidence/ and name that file; copy there a file kept outside`.
   - a live row (`rowIndex.ref(id, "*", true)`) names the same file with another sha256, the two paths both reduced by `paths.Rel` from the project's root and compared by `paths.Same`: `RUN-1 keeps this file; save this launch's output in a file of its own; if RUN-1's own output was overwritten, withdraw RUN-1 with factory record stale`. The same file with the same sha256 is allowed (a run's output is also evidence).
6. `proof.go::quoteStands(s local.Store, quote, file string) error`, about 14 lines, called at the write for a `results` row that has both `quote` and `run`: the trimmed `quote` stands in the bytes of the run's file, line ends read alike. The bytes are first compared by `record.Digest` with the run row's `sha256`; an absent file or another digest is refused: `quote: <file> is no longer the output <RUN-n> was measured on; put that output back, or withdraw <RUN-n> with factory record stale and launch the check again; or write result unknown with why` (`quoteStands(s local.Store, quote, file, sum string) error`; test: the file written over after the run row, and the file removed). Code checks this one thing and knows no format. Refusal: `quote: this text does not stand in <file>; copy a part of one line as the file has it (a file that is not UTF-8: save a UTF-8 copy and name it with factory record revise); or launch the check again in a part that finishes; or write result unknown with why`. A `quote` with no `run` is kept and nothing rests on it.
7. The digest's own checks, and what goes stale:
   - `files.go::checkDigest`: for the two sections a stored sha256 of 64 hex digits and a decimal `bytes`, refused with the text it has for `cases` and the field's name (a record edited by hand; Q17 says the way on).
   - `fields.go::checkContent` refuses `bytes` from a caller where it refuses `sha256`, but `bytes` only in these two sections: `sha256 and bytes are measured by code: leave them out`.
   - `history.go::derivedFrom`: for `results`, `run` and every id of `evidence` (`includeRefs` takes a list); for `evidence`, `run`. So when a run is corrected (`factory record revise`) or withdrawn (`factory record stale`), the captures that name it and the results that rest on either become stale and are written again; a capture corrected or withdrawn does the same to its results. Invariant: no result outlives its proof.
8. Fixtures. From step 1 on, every fixture row of the three sections has this form: `runs` and `evidence` name a file the test saved under the request's `evidence/` and have every field P1 marks "yes", with `build_from` unless the build is unknown; an `evidence` row has `shows`, and `run` or its own `stand` and `build`; a run has `ended` `finished` where a pass rests on it; `passed` and `failed` name a run or evidence row; `unknown` and `not run` have `why`. The builders of steps 1 to 3 write them so; P's builder changes none, and a fixture P2 refuses is a finding against its step. A test that holds the old words of `field` changes with it.

test (`proof_test.go`, one table through `record.Add` and `record.Load`, strongest first; a refused row also holds that nothing was written and that its text names the way out; about 130 lines):
- `passed` on a run `timed out`, on `cut`, on an unfamiliar `ended` word ("aborted by the lab"), each with no `quote`, and on a finished run with a 0-byte file: refused; the first three name both the second launch and `unknown` with `why`. Expected from: an unknown result is never green.
- `passed` with no `run` and an evidence row that names a `cut` run, with and without a `quote`: refused, the text names that run.
- `passed` on the `timed out` run with a `quote` that stands in its file: accepted, and the record loads after the file is gone; with a `quote` that does not stand there, and with a blank one: refused. Expected from: Q21.
- `passed` with neither run nor evidence: refused; the same row as `unknown` with `why`: accepted; as `not run` without `why`: refused. `failed` with no proof: refused; `failed` on a `timed out` run with output: accepted.
- a capture withdrawn: the result that rests only on it is stale. A run row revised, and one withdrawn: its result, the capture that names it, and a result that names only that capture are stale.
- the unfamiliar `ended` word on the run row itself: accepted and kept as said.
- a run with `build` `unknown: no version route` and `stand` `none: unit tests`: accepted, and `passed` on it accepted (P.3 names it later); `build` `unknown`, `Unknown:` and `unknown: `: refused.
- the same file with changed bytes named by a second launch, also in a second spelling of the path: refused, naming the first row; the same bytes as evidence: accepted.
- a run's output at the project's root, and one in another request's folder: refused, the way out names this request's `evidence/`; a path outside the project, an absent file, and `result` `skipped`: refused with their words of points 3 and 5.
- `evidence` with neither `run` nor `stand` and `build`: refused.
- a file over the record's 8 MiB limit (`storage.go::storyLimit`): accepted, its `bytes` true.
- `sha256` or `bytes` from the caller: refused (the first row to drop if the budget binds: `TestLocalFiles` holds `sha256` for `cases`).

### P3 (thin, build step 4): the brief lines. Data

owns: the words below; S1's builder enters them into `factory/data/assignments.yaml` word for word, and a sentence of S1-5 that says the same goes. No line names a stage or group flag: the command reads both from the step in flight.

To the briefs of the stages `product`, `tests` and `reds`, after the free request's `part_runs` unchanged:

> Send each launch's output to a file of its own under `%(task)s/evidence/`, never through your own context; read it by searching for a test's name or the summary. Then add one `runs` row, the `evidence` rows and, in a next call, the `results` rows with the ids you got. `ended` is `finished`, `timed out` or `cut`, else your own word; only a `finished` launch can carry a `passed` without a `quote`. `exit_said` is what you saw, or `none`. `stand` is the project's name for it, or `none: <why none is needed, or what you tried>`. Copy `build` exactly from the product itself (the project knowledge names how; else a version route, the page, the package, the commit the stand was started from), and say in `build_from` where you read it; read it again after a restart or a deployment. What you cannot establish is `unknown: <what you tried>`. An `evidence` row names its `run`, or its own `stand` and `build`. `passed` and `failed` need a launch's output or a saved capture; `not run` and `unknown` need `why`.
> Where the output and the exit disagree, the result follows what the output shows, and `why` says so. Zero tests executed is `unknown`, never `passed`. A check that failed and then passed with nothing changed is `unknown`, with both outcomes in `why`.
> A launch that hit a time limit is a `runs` row with `ended` `timed out`. It can show a `failed`. A `passed` on it, or on any launch that did not finish, names the `run` and has a `quote`: the line of its saved output that shows this check passing, copied as the file has it (a part of the line is enough). A check it reached with no such line is `unknown`, a check it did not reach is `not run`. Then launch those again in a part that finishes (one file, one test, or a longer limit you may set). If it times out for the same checks again, stop trying: ask the person (what ran, the limit, what is not reached; try again with a longer limit, go on without it, stop) and go on with the rest. Where nobody is asked, leave `not run` with that `why`.
> After a launch that timed out or was cut on a stand that keeps data, bring the stand back to a known state in the project's way before the next launch there, and write that as a `runs` row with `purpose` `reset`. With no way to do it, results from that stand are `unknown` until the person says it is fine.
> An output too large to keep whole: keep the part with the summary and the failures, and say in `why` what is left out.

To `product` alone (A9, the stand check):

> Before the smoke look, write one `runs` row with `purpose` `health`: the command that shows the stand is up, the stand's name, the build. Say which accounts and secrets the checks will need as names, each present or absent, never a value. A product that needs no stand: `stand` is `none: <why>`, and the command is the one that shows it starts. No stand can be reached: no invented run; give the rows `{"section": "runs", "empty": "no_runs"}` and `{"section": "evidence", "empty": "no_evidence"}`, and a `findings` row about `product`, outcome `unavailable`, with what you tried.

To `report`:

> An exit (`exit_said`) is the agent's word: do not write it as measured. Cite a result by its `why`, its evidence file, its stand and its build. Name every result shown on a build other than the latest one of its stand as not proven for the current build; a pass on a build nobody could read stands, and you name it. Count apart the passes whose launch has `ended` other than `finished`, as passed inside a launch that was cut.

test: S1's brief test holds that the three stages carry the part and `part_runs`, and that the part names `finished` and `quote`, the two words P2 asks for.

### P4 and P5 (later): the gate predicates P.1 to P.4, the critic lines and the craft lines stand in forge/specs/20261224-story-flow-part-P-later.md

### P6 (thin: nothing to build; later: one row): `data/knowledge-keys.yaml`

Later: P adds the row `stops_waived` when S2's N10 lands, in the words N10 states: per stop row, set only by the person's own answer; with no row, every stop is asked. In the thin pass the file does not change. The key `stand` already carries `name`, `build_identity`, `reset`, `sharing` and their `variants`; the key `commands` carries `test`, `run` and `screenshot`. A free request keeps "this stand may be reset freely" as a text row of a stand's scope (page `onboarding`), and a story reads the same rows.

## 4. Edges

| edge | what happens | invariant |
|---|---|---|
| a command times out once | row `timed out`; a pass it printed is written with its `quote`; what it did not reach is `not run`; one narrower launch (P3) | a launch that did not finish shows a pass only by a line of its own output (P2, Q21) |
| a pass on a cut launch reached through `evidence` alone | refused; name the `run` and quote the line (P2) | the same |
| the saved output is not UTF-8, so the quote is not found | refused; save a UTF-8 copy and revise the run row, or launch again (P2) | the way out is in the refusal |
| twice on the same checks | the person is asked; with nobody to ask, `not run` and named (P3, later `P.2`) | no silent third try |
| output too large to keep whole | no limit in code; a part may be kept and is said in `why` | nothing is cut silently |
| no stand | none needed: `none: <why>` and a run that shows the product starts; none reached: the empty rows and a finding (P3) | absence is a recorded state |
| unknown build | `unknown: <tried>`; the pass is named in the report, later `P.3` | an unknown is never told as a fact |
| unknown result | `unknown` with `why` | an unknown is never green |
| 0 bytes of output | no `passed` can rest on it | the same |
| exit contradicts the output | the result follows the output, `why` says it; the critic checks (P5). The thin pass has no critic: there only the executor and the judge of the measurement see it | code never judges a project's output |
| two groups on one stand | groups of `tests` always go one after another (the seams file, F-S1-3) | no run changes another's stand |
| the output lies outside the request's folder | refused; copy it to `evidence/` (P2) | a kept output is not overwritten by the project's next run |
| a run in CI or on a remote stand | the same row; the log saved to a file, `build_from` names who stated the build | one road |
| a manual check with no capture | `unknown`, `why`: "passed by the agent's word, no capture: ..." | a word alone is no proof |
| a wrong row | `record revise` or `record stale`; its results go stale | every state has a way out |
| the record is busy | the file is already saved; the same call is made again | proof is never lost to a lock |
| a text field holds a secret | refused as in every record row (`local.Store.Check`) | no secret value in the record |

Direction of error: P2 errs toward refusing a pass. Adversarial inputs that must stay caught: a pass on a cut run with a capture added beside it (the run rule decides); a pass that names only the capture of a cut run; a quote that is not in the file; a pass on an empty file; a second launch written over the first one's file; a supplied digest. Not caught by code, and said here: a hand-made output file with false text; a quote that stands in the file and shows another check. The critic's own rerun (P5) is what can catch it; in the thin pass nothing does.

## 5. The questions of factory/RULES.md

- owner and class: field presence and digest: data, presence and xref, code. Whether a file shows the claim, whether a build was read rightly: judgment, the executor, then the tests critic. A second timeout and an unresettable stand: intent, the person.
- invariants touched: "An unknown is never reported as a fact"; "A gate does not decide on an unknown"; "One action, one way"; "Every choice has an otherwise"; "Every field read has a producer". Each is kept by P2's table test and by the P3 lines; the change check for a builder is the walk of those headings in the hand-back.
- project differs: runner, output form, command, CI: any, never parsed. Names of stands, builds, levels: the project's own words. The place of evidence: the request's folder, which only the person changes (W-570PGG). Time limit: the project's or the harness's, said in `why`. Stand reset and sharing: a knowledge row or the person's word. Field names, the four result words, the digest: n/a -- package-internal.
- free agent: no, not worse in what it can do: it runs what it likes, and keeps the same files as in a free request. It adds one or two record calls per launch and gives each requirement a result with its stand and build. To an agent on a free request it gives the two craft lines of P5 and no demand.
- harness: nothing here names a harness, starts a process or needs a subagent. Where the harness starts none, the leader writes the same rows itself. A harness with no package file works the same.

otherwise:

| choice | a case it does not name |
|---|---|
| `ended` | the word is kept; it is not `finished`, so a pass rests on it only with a `quote` |
| `quote` | any text is kept; with a `run` it must stand in that run's file, whatever the format |
| `purpose` | the word is kept and nothing is decided by it |
| `result` | `unknown` takes it, the project's own word in `why` |
| `exit_said` | any text is kept; nothing is decided by it |
| `stand`, `build` | any name is kept; `none: ` and `unknown: ` carry what was tried |
| `real`, `substituted`, `answers_from`, `absent` | C's words, C's otherwise |
| `reason`, `attempts`, `question`, `where` | S2's words, S2's otherwise; until N5 any text is kept |
| a file at a place the project names otherwise | a run or a capture: copied to `evidence/`; a case: any place inside the project |
| the answer to the timeout question | free words go to the executor that asked; they pass nothing |
| mode comparison or night | nobody is asked; `not run` or `unknown` with `why`, named in the report |
| a file kind code cannot read | only measured; where a `quote` is needed and cannot stand in it, launch again or `unknown` |

## 6. Requests to other parts

Every request of the first draft is answered in the seams file forge/specs/20261224-story-flow-seams.md (sections 3 to 6); none stands here.

What others may cite from P: `results.result`, `why`, `reason`, `quote`; through `results.run` the fields `stand`, `build`, `build_from`, `command`, `run`; `evidence.path` and `shows`; `exit_said` always as the agent's word. `checks.variant`, when used, is the name of a stand as in `runs.stand`. A result row stands on a live run or a capture; it goes stale with its run or its capture; `passed` cannot be written on an empty run, nor on an unfinished one without a `quote` from its output; no code judges the content of a kept file.

## 7. Forks

All four are ruled in the seams file, section 5, as this draft recommended: PF-1 (a), PF-2 (a), PF-3 (a) for the thin pass with (c) as a node for both roads, written as a work-list record at the acceptance of P, PF-4 (a). They stand with their options and reasons in forge/specs/20261224-story-flow-part-P-later.md.

The two questions of revision r2 are ruled in the seams file, section 9:

- PQ-1, who opens a project file and when. Ruled: Q3. S1-2 writes `fileStore` and the digest of `cases` at step 1; P2 measures through it at step 4.
- PQ-2, the fixtures of steps 1 to 3. Ruled: Q4; the form is P2 point 8.

Small choices closed by the designer: `ended` in place of `status`, so that a launch and a result do not share a word; `exit_said` as the name of the mark; `bytes` as text, since the schema has no number type; no start and end times, since the record's order is enough for every rule here; no ids of rows in the same packet, so results go in a second call. In the revision: at `reds` P.1, P.3 and P.4 judge the whole record, since the seams file (A1) makes that the record's last check. In r3: the quote is looked up at the write only, so a load opens no kept file; line ends are read alike; a `quote` with no `run` is kept and proves nothing; "your own word goes into why" is printed only where the section has `why`.

## 8. What the part costs a story (estimate, not verified)

- Calls of the tool: `product` 2, each group of `tests` 2 to 4, `reds` 2, `report` 1: about 10 for a story of two groups. The free request makes none of these.
- Tokens: about 300 to 500 written per call, so 3,000 to 5,000 written for the story; the brief lines add about 600 read by each of three stages.
- Time: about 60 to 120 s in all, against 2314 s of the one full free request measured on release 1.2.0 (measure/runs/20261223-release-1.2.0/README.md): 3 to 5 per cent. Money: 0.2 to 0.5 USD against its [private].
- Build reading: one cheap call per stand and restart.
- Where it saves: outputs never pass through a context; `reds` and `report` find the stand, the build and the file in the row and do not run again to learn them; a bad row is refused at once and not by a returned stage. Not measured, so not counted.
- Command for the Lead after the thin pass: count the calls of `factory record add` and their turns in the transcripts of the two factory runs, and set them against the runs' `harness/segments.json`.

Code: thin about 155 nonblank lines and 130 of tests (r2 said 115 and 90): `measure` 10, `fileKey` 5, `proofShape` 68, `quoteStands` 14, `attachDigest` and the same-file rule 28, the digest's checks 10, `derivedFrom` 4, the texts of `field` 16. `Store.Digest` (25) left; the refusal texts, the quote and the `unknown` word came. Later about 85 and as many of tests.

## 9. The cards' new texts

The texts of C4-4, A9 and A29 stand in forge/specs/20261224-story-flow-part-P-later.md.

## 10. Readers of what changes

| file or field | who reads it | effect |
|---|---|---|
| `data/record-schema.yaml` | `tools/rows/schema.go::ReadSchema`, `tools/record/contract.go`, `tools/rows` tests, `tools/install` test, the walk tests | unchanged code; P1's data; a fixture that names a removed field changes at build step 1 |
| `results.status` | `exit_check/trace.go::resultGap`; tests of `record` and `exit_check` | S1's builder, build step 1 |
| `runs`, `evidence` rows | `exit_check/trace.go::resultGap`, `gap`, `connected` | unchanged: they read ids only |
| `writer` | `fields.go::writerDoor`, `TestWriterColumn` | P changes neither: `questions` and `exits` keep it, `knowledge_writes` leaves the schema (R7) |
| `cases` rows | `files.go::attachDigest` | S1-2, step 1 |
| the refusal texts of `fields.go::field` | every section's writer through `factory record add` and `revise`; tests of `record` that hold the old words | three kinds get a text of their own (P2 point 3) |
| `results.quote` | `proof.go::proofShape`, `quoteStands`; the performer of `report`, through `runs.ended` | new, optional |
| `runs.jsonl` | `dashboard/testing.go::runRates` | unchanged |
| schema readers named `docs_build` | no such tool exists | dropped at build step 2 (Q20); P names none |

The Lead's list of readers was not attached to the brief. Blind-spot search by the designer: `record-schema|record_schema|runs\.jsonl` over go, py, yaml, yml and json files of the branch: 68 hits in 25 files. Those under `measure/` and `forge/tests/` were listed by name and not opened. The search over `READER_ROOTS` of `forge/tools/dispatch.py` is owed by the Lead before dispatch of P2.

## 11. Trail

- Read whole: the frame v3, its spine 0, parts table and "Frozen now" of v4, both verdicts, both recons, FACTORY.md, RULES.md, cards-after-one-road-b, architect-queue-5; the texts of C4-4, A9, A14, A29 and their work-list notes (A14 is dropped into C4-4); on the branch the schema, the stage rows, the empty outcomes, the gate rows, `record` (edit, fields, files, history, story, storage, contract, trace), `exit_check` (check, predicates, trace), `local/store.go`, `record_cli.go`, `record_test.go`; on main `assignments.yaml`, `free-stages.yaml`, `gate-rules.yaml`, `knowledge-keys.yaml`, `gates.go` (T2 to T4), `runRates`, the page `stand` (branch copy).
- Not read: the old frame spec and its numbered variety axes; the third verdict on the frame; `ask.go`; the pages `automate` and `test-data` whole.
- "Main keeps no stand, build or exit as a field" rests on `assignments.yaml` and `gates.go` read; a search for `product_build|build_said|exit_code` in main's Go tools gave 0 hits, and the same call's other pattern (functions named evidence) gave 5.
- The revision (t-10993CWD) read whole: the seams file, its two reviews, the frame v5; and, in the checkout `C:/QAFactory/forge2-wt/story-flow-read` at 779925c7, `record/{files,fields,history,storage,edit}.go`, `local/store.go`, `exit_check/{trace,result}.go`, `record-schema.yaml`, `stages.yaml`; in part `record_test.go`, `check_test.go`, `paths.go`, `free/{state,gates}.go`. The branch's head is 70f772a5; its later commits (main merged in) were not readable without a shell, and what the draft says of them rests on the second review.
- The revision r3 (t-11004CWD) read whole: this draft, its review, sections 3, 6 to 10 of the seams file v5; in part section 4 there, S1-2 of S1's draft, the named findings of the reviews of C, D and S1; on main the slot `%(task)s/evidence/` in `assignments.yaml`. The branch's code was not opened: what is said of it rests on the review.
- Not run: any test, any command.
