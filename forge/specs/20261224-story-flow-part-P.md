# Story flow, part P: a run and its proof (C4-4, A9, A29)

## Revision r2 (t-10993CWD, by the seams file forge/specs/20261224-story-flow-seams.md v3, section 6, P)

- item 1 (R6, R9, R10) -> four side fields; `attempts`, `question`, `where`; no `writer: tool`; the path's bound, its conversion and the folder rule -> P1, P2, P6
- item 2 -> requests replaced by a pointer; the empty rows in P3's `product` line; `resultGap` is S1's -> P2 point 7, P3, sections 6 and 10
- item 3 (R8) -> stages, names and signature of each predicate -> P4
- item 4 -> build steps per node, forks closed -> section 3, section 7
- two questions on the build order -> section 7, PQ-1 and PQ-2

Draft of the designer t-10976CWD, 24.12.2026, revised by t-10993CWD, for the frame forge/specs/20261224-story-flow-frame-plan.md (v5) as amended by the seams file, which wins over this draft. Owner's word that starts the design: W-783CWD, "нет времени ждать итогов использования. Делаем сейчас". Code is named as `path::symbol`: "main" is `factory/` of the main checkout, "branch" is `w/story-flow` before main is merged into it. Not built, not run: the designer had no shell. Every number of cost here is `estimate, not verified`.

designer: this file, for the acceptance of the Lead

## 1. The direction in short

The executor runs the project's tests itself, sends the output to a file in the request's `evidence/` folder, and writes rows. The one small tool is `factory record add`, extended: it takes `runs`, `evidence` and `results` rows, opens each named file, adds what it measured (sha256 and size), and refuses a `passed` that nothing can show. No new verb, no runner, no parser, no copy of files.

Why no separate tool: the branch already lets an executor name a case file while code adds its digest (`tools/record/files.go::attachDigest`). A run is the same act. All other content of a run row is the executor's word whoever types it, so a second verb would add a door and no truth.

Variety walk (axes by name; the designer did not open the old frame spec's numbered list, see the trail):
- test runner and its output: never read by code; any form is kept.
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
| 4 | `record/proof.go`, `proof_test.go`; `files.go::attachDigest`, `checkDigest`; `fields.go::checkContent`; `history.go::primaryRef`; `local/store.go::Digest`; the fixtures of P2 point 7 | P2, after S2's N2 (step 3) has left the package `record` | P's builder |
| 4, beside P2 | `data/assignments.yaml`, the story's briefs | P3's lines word for word | S1's builder |
| later | `exit_check/proof.go`, `proof_test.go` | P4 | P's builder |
| later | craft pages; the critic's rows, entered when N8 lands | P5 | S1's builder for the rows |
| later, with S2's N10 | `data/knowledge-keys.yaml` | P6 | P's builder |

Between step 1 and step 4 the record takes the three sections with no proof check; nothing ships in between.

### P1 (thin, build step 1): the proof fields. Data

owns: the text of three sections; S1's builder enters it into `factory/data/record-schema.yaml`. Every field below is `text` unless another type is given. The schema's two service keys: `from_stage` stays as the branch has it, `product` for `runs` and `evidence`, `tests` for `results`; `readers` is never empty (`rows/schema.go` refuses that) and holds `record`, with `exit_check` where the branch has it. A `path` is written as the brief prints it, from the project's root.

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
| `reason` | no in the thin pass | S2's words (A33); needed when S2's N5 lands |
| `attempts` | no, type `list` | what was tried to get the result |
| `question` | no, type `ref:questions` | the question whose answer the result waits for or rests on |
| `where` | no | where the check could be run, when it cannot be run here |

Which reason needs which of these fields is S2's rule (N5); P2 does not check it.

The branch's thirteen words map so: green, passed -> `passed`; red, failed, bug -> `failed` (the bug is linked by `reds.bug`); blocked, waiting, deferred, not_planned, unreachable, not_run, not_reached -> `not run` with `why`; pending -> `unknown`.

How the exit is marked as the executor's word (N7): by the field's name `exit_said`, and by the mark every record row already has, `obtained_by: agent_word` (`tools/record/edit.go::append`). Only `sha256` and `bytes` are measured by code, and a caller who supplies them is refused.

test: `tools/rows/schema_test.go` passes on the shipped file; a row with the old field `status` is refused as unknown.

### P2 (thin, build step 4): the write check. Code, about 115 nonblank lines

owns: `factory/tools/record/proof.go` (new), the named functions in `files.go`, `fields.go`, `history.go` of the same package, `factory/tools/local/store.go` (one function), `factory/tools/record/proof_test.go` (new), and the fixture lines named below. It starts from what S1-2 (step 1) and S2's N2 (step 3) left in the package, not from the branch as read here: N2's admission of a tool's rows and groups, and S1-2's `checkPath` and `availablePath`, stay as found.

The three sections are written by the executor through `factory record add`, `revise` and `stale` with `--task <id>`. The command takes the stage and the group from the step in flight; `proofShape` reads neither.

1. `local.Store.Digest(file string) (sum string, size int64, err error)`, about 25 lines. `file` is a project path, as the row holds it. This is where P converts it for the store, whose root is the work folder: the function opens `os.OpenRoot(s.Project)`, tests the path's form and its components as `access` does (the form test that opens `store.go::validate` is lifted into a helper both call; `ordinaryPath` is called as it is; the refusal of a first name `factory` is not carried over, since at the project's root that name is the project's own), opens the file and streams it through sha256 with `io.Copy`. An absent file returns `fs.ErrNotExist`. No size limit. Invariants: a large output is never cut and never read into memory; nothing outside the project is opened.
2. `proof.go::fileKey(section string) string`: `run` for `runs`, `path` for `evidence`, else empty.
3. `proof.go::(v validation) proofShape(row Item) error`, called at the end of `fields.go::checkContent`, so it holds at the write and at every load. A row with a word for an empty section never reaches it (`body` returns first). Checks in this order; each refusal names the field and its way out:
   - `runs` and `evidence`, the file of `fileKey`: it lies inside the request's folder, by `paths.Rel` from the folder of this record's `record.yaml` to the path joined to the project's root; the folder comes from the one expression S1-2 leaves for `checkPath`, not from a second one. Refusal: `a run or a capture keeps a file of this request; way out: copy it to <request folder>/evidence/ and name the copy`. This is P's own rule; the type `path` is bounded only by the project's root and serves the other sections.
   - `runs`: the needed fields are there; `build_from` is there unless `build` begins `unknown: `; `unknown: ` and `none: ` have words after them.
   - `evidence`: `path` and `shows`; then `run`, or both `stand` and `build` by the same rule.
   - `results`: `result` is there. For `not run` and `unknown`: `why` is there. For `passed`: when `run` is named, that row's `ended` is exactly `finished` and its `bytes` is not `0`; when no `run` is named, at least one `evidence` row whose `bytes` is not `0`. For `failed`: a named `run` or `evidence` row whose `bytes` is not `0`; `ended` is not read, since a launch cut later may already show the failure.
   - The refusal of a `passed`: `passed needs a launch that finished and left output, or a capture; way out: name it, run the check again in a narrower launch, or write result unknown with why`.
4. `files.go::attachDigest`: for `runs` and `evidence` it calls `Store.Digest` with the project path and sets `sha256` and `bytes`; for `cases` it calls the same function in place of `ReadBounded` and sets `sha256` only, so a case kept at the project's own place is measured too (PQ-1). `delivery` is not measured: S1-2 dropped its item code. For `runs` and `evidence` a missing file is refused with the free request's door: save the output under `<request folder>/evidence/` and name that file; copy there a file kept outside. When a live row (`rowIndex.ref(id, "*", true)`) names the same path, compared without case, with another sha256: refused, `RUN-1 keeps this file; save this launch's output in a file of its own`. The same path with the same sha256 is allowed (a run's output is also evidence).
5. `files.go::checkDigest`: for the two sections a stored sha256 of 64 hex digits and a decimal `bytes`. `fields.go::checkContent` refuses `bytes` from a caller where it refuses `sha256`, but only in these two sections.
6. `history.go::primaryRef`: `results` returns `run`. So when a run row is corrected (`factory record revise`) or withdrawn (`factory record stale`), the results that rest on it become stale and are written again. Invariant: no result outlives its run.
7. Existing fixtures. At step 1 S1's builder has renamed `status` to `result` and `pending` to `unknown`, and changed `trace.go::resultGap`; P touches no file of `exit_check` but its fixture. At step 4 P's builder adds what `proofShape` now asks: a `why` on the two `unknown` rows of `record_test.go` (`TestTypedStory`, `TestReviseAndStale`), and for the rows `failed` and `passed` of `exit_check/check_test.go::TestLocalCoverage` an evidence row whose file the test saves. `TestWriterColumn` still finds `questions` and `exits`. Rows that the tests of steps 2 and 3 write: PQ-2.

test (`proof_test.go`, one table through `record.Add` and `record.Load`, strongest first; about 90 lines):
- `passed` on a run `timed out`, on `cut`, on an unfamiliar `ended` word ("aborted by the lab"), on a run with a 0-byte file: each refused, nothing written. Expected from: an unknown result is never green.
- `passed` with neither run nor evidence: refused; the same row as `unknown` with `why`: accepted.
- the unfamiliar `ended` word on the run row itself: accepted and kept as said.
- `failed` on a `timed out` run with output: accepted.
- a run with `build` `unknown: no version route` and `stand` `none: unit tests`: accepted; `passed` on it accepted (P.3 names it later); `unknown: ` with nothing after it: refused.
- the same file with changed bytes named by a second launch: refused, naming the first row; the same bytes as evidence: accepted.
- a file over the record's 8 MiB limit (`storage.go::storyLimit`): accepted, its `bytes` true.
- a run's output at the project's root, and one in another request's folder: refused, the way out names this request's `evidence/`; a `cases` row on a project file outside the work folder: accepted, its sha256 true.
- `sha256` or `bytes` from the caller: refused.
- a run row revised: its result is stale, the evidence row stays live.

### P3 (thin, build step 4): the brief lines. Data

owns: the words below; S1's builder enters them into `factory/data/assignments.yaml` word for word, and a sentence of S1-5 that says the same goes. No line names a stage or group flag: the command reads both from the step in flight.

To the briefs of the stages `product`, `tests` and `reds`, after the free request's `part_runs` unchanged:

> Send each launch's output to a file of its own under `<request folder>/evidence/`, never through your own context; read it by searching for a test's name or the summary. Then add one `runs` row, the `evidence` rows and, in a next call, the `results` rows with the ids you got. `exit_said` is what you saw. Read the build from the product itself (the project knowledge names how; else a version route, the page, the package, the commit the stand was started from) and copy it exactly; read it again after a restart or a deployment. What you cannot establish is `unknown: <what you tried>`.
> Where the output and the exit disagree, the result follows what the output shows, and `why` says so. Zero tests executed is `unknown`, never `passed`. A check that failed and then passed with nothing changed is `unknown`, with both outcomes in `why`.
> A launch that hit a time limit is a `runs` row with `ended` `timed out`, and the results it did not reach are `not run`. Then make one narrower launch (one file, one test, or a longer limit you may set). If it times out for the same checks again, stop trying: ask the person (what ran, the limit, what is not reached; try again with a longer limit, go on without it, stop) and go on with the rest. Where nobody is asked, leave `not run` with that `why`.
> After a launch that timed out or was cut on a stand that keeps data, bring the stand back to a known state in the project's way before the next launch there, and write that as a `runs` row with `purpose` `reset`. With no way to do it, results from that stand are `unknown` until the person says it is fine.
> An output too large to keep whole: keep the part with the summary and the failures, and say in `why` what is left out.

To `product` alone (A9, the stand check):

> Before the smoke look, write one `runs` row with `purpose` `health`: the command that shows the stand is up, the stand's name, the build. Say which accounts and secrets the checks will need as names, each present or absent, never a value. No stand: no invented run; give the rows `{"section": "runs", "empty": "no_runs"}` and `{"section": "evidence", "empty": "no_evidence"}`, and a `findings` row about `product`, outcome `unavailable`, with what you tried.

To `report`:

> Cite a result by its `why`, its evidence file, its stand and its build. An exit is the agent's word: do not write it as measured. Name every result shown on an unknown build, or on a build other than the latest one of its stand, as not proven for the current build.

test: S1's brief test holds that the three stages carry the part and `part_runs`.

### P4 (later): gate predicates. Rows and their ids by S2; code by P, about 85 nonblank lines in `factory/tools/exit_check/proof.go` with its test

Each is `func(in Input) (debts []Gap, unknown string, provisional []Provisional)`, with S2's `Input`, and stands in S2's one map by its name. It judges live rows and owes nothing where there are none to judge. None stands at `report`, whose gate T4 reads no record; so `reds` is the last check and looks at the whole record.

| predicate, name | at the exit of | rows it judges | rows it also reads |
|---|---|---|---|
| P.1 `proof_files_hold` | `product`; `tests`, per group; `reds` | `runs` and `evidence` of the stage and group; at `reds`, all of the record | none |
| P.2 `second_timeout_asked` | `product`; `tests`, per group; `reds` | `runs` of the stage and group | `questions`; `results` on the same checks |
| P.3 `pass_on_current_build` | `tests`, per group; `reds` | `results` of the group; at `reds`, all of the record | every `runs` and `evidence` row of the record, for the stand's latest build |
| P.4 `reset_after_broken` | `tests`, per group; `reds` | as P.3 | every `runs` row of the record, in its order |

`sources` and `plan` leave neither `runs` nor `evidence`, so no P row stands there. P.3 and P.4 read past the group, since another group or the product look may have changed the stand.

- `P.1` kept files still hold: each `runs` and `evidence` file opens and has its stored sha256. Door: restore the file, or withdraw the row and run again. Protects: the proof a person opens is the proof that was judged.
- `P.2` a second timeout is asked: two runs with `ended` `timed out` that share an id in `checks` (with no `checks` on both: the same `command`), no later `finished` run on those checks, and no question whose `holds` names them (the tool writes `holds`, S2's N10). Door: ask, or a finished narrower run. In comparison and night it is no debt when the results are `not run` with `why`. Protects: no silent third try and no silent gap (A14).
- `P.3` a pass counts on the current build of the stand it names. The current build of a stand is the `build` of the latest run or evidence row there that is not `unknown`. A `passed` on another build, or on an unknown build of a stand whose build another row knows, is a debt; on a stand whose build nobody ever read it stands and is named, as a `provisional` entry (PF-2). A check that names a `variant` needs a run whose `stand` is that name, or whose field `in_place_of` (added by this node: the planned stand, what kept it out and when seen, who allowed the other) begins with it. Door: run again on the current build, or `unknown` with `why`. Protects: a pass on an old build or on another stand is not proof of this one.
- `P.4` a broken launch is followed by a reset: a `passed` whose run is on a stand where the latest earlier run not `finished` has no later `finished` run with `purpose` `reset` before it. A stand beginning `none: ` is skipped. Door: reset and run again, or `unknown`. Protects: no pass from a stand left half-way (A29).

What a predicate cannot read is a debt with a door, never a pass; at the limit of returns it follows spine 4. `unknown` is returned only for a state no executor can change (the seams file, A2), here none known: a kept file that cannot be opened is the executor's to restore.

Also this node's, in the schema and in `attachDigest`: the later fields of `runs` that C8 reads, `failed` (`refs:tests`, the executor's word) and `test_files` (`list` of `<path> <sha256>`, measured by code at the write, refused from a caller), and `in_place_of`.

test: per predicate the debt, its clean twin, and an unreadable input; `P.3` with builds `42`, `43`, `unknown`; `P.2` in all three modes; `P.3` at `reds` with a new build read there after the group's pass: a debt.

### P5 (later): critic lines and craft lines. Data

To the critic after `tests` (a row S1 enters when S2's N8 lands): open the kept output of every run a `passed` rests on; where it contradicts `exit_said` or the result, or shows no test ran, return it as a finding that quotes the line; run one test of your own choice again for a command the agent composed itself. This is the check for an exit the output contradicts: code never compares them.

Craft page `stand`, one line, good for a free request too: "After a launch that was cut or timed out, the stand's state is unknown: bring it back the project's way, or ask, before you trust the next result there." Craft page `test-code`, one line: "After a launch hits a time limit, make one narrower launch; at the second time limit on the same tests stop and ask."

### P6 (thin: nothing to build; later: one row): `data/knowledge-keys.yaml`

Later: P adds the row `stops_waived` when S2's N10 lands, in the words N10 states: per stop row, set only by the person's own answer; with no row, every stop is asked. In the thin pass the file does not change. The key `stand` already carries `name`, `build_identity`, `reset`, `sharing` and their `variants`; the key `commands` carries `test`, `run` and `screenshot`. A free request keeps "this stand may be reset freely" as a text row of a stand's scope (page `onboarding`), and a story reads the same rows.
## 4. Edges

| edge | what happens | invariant |
|---|---|---|
| a command times out once | row `timed out`, results `not run`, one narrower launch (P3) | a launch that did not finish never shows a pass (P2) |
| twice on the same checks | the person is asked; with nobody to ask, `not run` and named (P3, later `P.2`) | no silent third try |
| output too large to keep whole | no limit in code; a part may be kept and is said in `why` | nothing is cut silently |
| no stand | `none: <tried>`; no invented run | absence is a recorded state |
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

Direction of error: P2 errs toward refusing a pass. Adversarial inputs that must stay caught: a pass on a cut run with a capture added beside it (the run rule decides); a pass on an empty file; a second launch written over the first one's file; a supplied digest. Not caught by code, and said here: a hand-made output file with false text. The critic's own rerun (P5) is what can catch it; in the thin pass nothing does.

## 5. The questions of factory/RULES.md

- owner and class: field presence and digest: data, presence and xref, code. Whether a file shows the claim, whether a build was read rightly: judgment, the executor, then the tests critic. A second timeout and an unresettable stand: intent, the person.
- invariants touched: "An unknown is never reported as a fact"; "A gate does not decide on an unknown"; "One action, one way"; "Every choice has an otherwise"; "Every field read has a producer". Each is kept by P2's table test and by the P3 lines; the change check for a builder is the walk of those headings in the hand-back.
- project differs: runner, output form, command, CI: any, never parsed. Names of stands, builds, levels: the project's own words. The place of evidence: the request's folder, which only the person changes (W-570PGG). Time limit: the project's or the harness's, said in `why`. Stand reset and sharing: a knowledge row or the person's word. Field names, the four result words, the digest: n/a -- package-internal.
- free agent: no, not worse in what it can do: it runs what it likes, and keeps the same files as in a free request. It adds one or two record calls per launch and gives each requirement a result with its stand and build. To an agent on a free request it gives the two craft lines of P5 and no demand.
- harness: nothing here names a harness, starts a process or needs a subagent. Where the harness starts none, the leader writes the same rows itself. A harness with no package file works the same.

otherwise:

| choice | a case it does not name |
|---|---|
| `ended` | the word is kept; it is not `finished`, so no pass rests on it |
| `purpose` | the word is kept and nothing is decided by it |
| `result` | `unknown` takes it, the project's own word in `why` |
| `exit_said` | any text is kept; nothing is decided by it |
| `stand`, `build` | any name is kept; `none: ` and `unknown: ` carry what was tried |
| `real`, `substituted`, `answers_from`, `absent` | C's words, C's otherwise |
| `reason`, `attempts`, `question`, `where` | S2's words, S2's otherwise; until N5 any text is kept |
| a file at a place the project names otherwise | a run or a capture: copied to `evidence/`; a case: any place inside the project |
| the answer to the timeout question | free words go to the executor that asked; they pass nothing |
| mode comparison or night | nobody is asked; `not run` or `unknown` with `why`, named in the report |
| a file kind code cannot read | never read, only measured |

## 6. Requests to other parts

Every request of the first draft is answered in the seams file forge/specs/20261224-story-flow-seams.md (sections 3 to 6); none stands here.

What others may cite from P: `results.result`, `why`, `reason`; through `results.run` the fields `stand`, `build`, `build_from`, `command`, `run`; `evidence.path` and `shows`; `exit_said` always as the agent's word. `checks.variant`, when used, is the name of a stand as in `runs.stand`. A result row stands on a live run or a capture; it goes stale with its run; `passed` cannot be written on an unfinished or empty run; no code reads the content of a kept file.

## 7. Forks

All four are ruled in the seams file, section 5, as this draft recommended: PF-1 (a), PF-2 (a), PF-3 (a) for the thin pass with (c) as a node for both roads, written as a work-list record at the acceptance of P, PF-4 (a). They stand below for their reasons.

Two questions of the revision, both on the build order of the seams file, section 4; the draft runs on the order as written:

- PQ-1. From step 1 a `cases.path` is a project path, but `attachDigest` learns to open one only at step 4 (P2); in between every `cases` row is refused ("save the file under this story"), and `TestLocalFiles` with it. Also `checkPath` reads through the store, whose root is the work folder, so a conversion to a store name cannot reach a file of the project outside it, which R10 admits. Recommendation: S1's builder writes `Store.Digest` (P2 point 1) and the `cases` line of `attachDigest` (point 4) at step 1 from this card, and lets `checkPath` open the file from the project's root by the same helper; P2 then adds the rest at step 4.
- PQ-2. The stubs and tests of steps 2 and 3 (S1-4, N1, N2, N4) that write `runs`, `evidence` or `results` rows will be refused by P2 at step 4 when they name no saved file, and no step gives P's builder those files. Recommendation: from step 1 on, a fixture row of the three sections is written in the form P2 accepts: a saved file under the request's `evidence/`, `ended` `finished` for a pass, a `why` for `unknown` and `not run`.

- PF-1. The frame says `runs` and `evidence` take rows only from a tool. Is `factory record add`, extended as in P2, that tool, or should a separate verb exist? (a) extend it, the flag `writer: tool` leaves both sections; (b) a verb of its own, about 60 lines more and a second way to add a row. Recommendation: (a); the draft runs on it.
- PF-2. A pass on a stand whose build nobody could ever read: (a) it stands and the report names it; (b) it never counts. (b) leaves a project with no version route with no proven requirement at all. Recommendation: (a), the old A9's rule. FACTORY.md section 10 says a green counts only on the current build, and (a) reads an unreadable build as "cannot be told", so the owner may want to see it.
- PF-3. A kept output may hold a secret. (a) keep it as it is, as the free request does today, and rely on the page `test-data` (mask what you write) and on the work folder staying out of git; (b) refuse a file in which the secret patterns match, which also refuses honest API logs and changes raw proof; (c) keep it and mark the row, about 10 lines. Recommendation: (a) for the thin pass, and (c) for both roads at once, a free request included, as one later node.
- PF-4. Launch counts: (a) a story also writes `runs.jsonl`, as here, so the dashboard's cards work unchanged; (b) the counts become fields of the `runs` row and the tool writes the line. (b) saves one append per launch and needs number fields in the schema, about 40 lines. Recommendation: (a), then (b) if the thin pass shows the lines are forgotten.

Small choices closed by the designer: `ended` in place of `status`, so that a launch and a result do not share a word; `exit_said` as the name of the mark; `bytes` as text, since the schema has no number type; no start and end times, since the record's order is enough for every rule here; no ids of rows in the same packet, so results go in a second call. In the revision: at `reds` P.1, P.3 and P.4 judge the whole record, since the seams file (A1) makes that the record's last check.

## 8. What the part costs a story (estimate, not verified)

- Calls of the tool: `product` 2, each group of `tests` 2 to 4, `reds` 2, `report` 1: about 10 for a story of two groups. The free request makes none of these.
- Tokens: about 300 to 500 written per call, so 3,000 to 5,000 written for the story; the brief lines add about 600 read by each of three stages.
- Time: about 60 to 120 s in all, against 2314 s of the one full free request measured on release 1.2.0 (measure/runs/20261223-release-1.2.0/README.md): 3 to 5 per cent. Money: 0.2 to 0.5 USD against its 6.46.
- Build reading: one cheap call per stand and restart.
- Where it saves: outputs never pass through a context; `reds` and `report` find the stand, the build and the file in the row and do not run again to learn them; a bad row is refused at once and not by a returned stage. Not measured, so not counted.
- Command for the Lead after the thin pass: count the calls of `factory record add` and their turns in the transcripts of the two factory runs, and set them against the runs' `harness/segments.json`.

Code: thin about 115 lines (95 in the first draft; the folder rule and the opening from the project's root add about 20) and 95 of tests; later about 85 and as many of tests.

## 9. The cards' new texts

- C4-4, run and evidence rows. The executor runs the project's tests itself and keeps each launch's output as a file. `factory record add` takes the run, the evidence and the results, measures the file and refuses a pass that no finished launch or capture shows. A second time limit on the same checks asks. Nodes P1, P2, P3; later `P.1`, `P.2`, P5. Gone: `run_tests.py`, `evidence.py`, `runner-forms.yaml`, rebind, attempt ids, the run's re-run list.
- A9, the stand and the build. Each run and each capture names its stand and build as read from the product, or says what was tried. The product stage makes the stand check, with secrets as names only. A pass counts on the current build of the stand it names; another stand in its place is said with its reason and who allowed it. Nodes P1, P3; later `P.3`. Gone: `stand.py`, launch builds, `tests_commit` (C's baseline by git covers a changed test).
- A29, one stand, one run. Groups on one stand go one after another; after a broken launch the stand is reset before a result there counts. Node P3 and S1's order of groups; later `P.4`. Gone: claims, leases, locks, the stand's state file, waiting for a stand of another story (two requests on one stand are told to the person by the free request's start text, `part_open_list`).

## 10. Readers of what changes

| file or field | who reads it | effect |
|---|---|---|
| `data/record-schema.yaml` | `tools/rows/schema.go::ReadSchema`, `tools/record/contract.go`, `tools/rows` tests, `tools/install` test, the walk tests | unchanged code; P1's data; a fixture that names a removed field changes at build step 1 |
| `results.status` | `exit_check/trace.go::resultGap`; tests of `record` and `exit_check` | S1's builder, build step 1 |
| `runs`, `evidence` rows | `exit_check/trace.go::resultGap`, `gap`, `connected` | unchanged: they read ids only |
| `writer` | `fields.go::writerDoor`, `TestWriterColumn` | P changes neither: `questions` and `exits` keep it, `knowledge_writes` leaves the schema (R7) |
| `local/store.go` | every package | one function added, one form test lifted out of `validate` with no change of behaviour |
| `cases` rows | `files.go::attachDigest` | measured through `Store.Digest` (P2 point 4) |
| `runs.jsonl` | `dashboard/testing.go::runRates` | unchanged |
| schema readers named `docs_build` | no such tool exists | D says who reads; P claims no reader |

The Lead's list of readers was not attached to the brief. Blind-spot search by the designer: `record-schema|record_schema|runs\.jsonl` over go, py, yaml, yml and json files of the branch: 68 hits in 25 files. Those under `measure/` and `forge/tests/` were listed by name and not opened. The search over `READER_ROOTS` of `forge/tools/dispatch.py` is owed by the Lead before dispatch of P2.

## 11. Trail

- Read whole: the frame v3, its spine 0, parts table and "Frozen now" of v4, both verdicts, both recons, FACTORY.md, RULES.md, cards-after-one-road-b, architect-queue-5; the texts of C4-4, A9, A14, A29 and their work-list notes (A14 is dropped into C4-4); on the branch the schema, the stage rows, the empty outcomes, the gate rows, `record` (edit, fields, files, history, story, storage, contract, trace), `exit_check` (check, predicates, trace), `local/store.go`, `record_cli.go`, `record_test.go`; on main `assignments.yaml`, `free-stages.yaml`, `gate-rules.yaml`, `knowledge-keys.yaml`, `gates.go` (T2 to T4), `runRates`, the page `stand` (branch copy).
- Not read: the old frame spec and its numbered variety axes; the third verdict on the frame; `ask.go`; the pages `automate` and `test-data` whole.
- "Main keeps no stand, build or exit as a field" rests on `assignments.yaml` and `gates.go` read; a search for `product_build|build_said|exit_code` in main's Go tools gave 0 hits, and the same call's other pattern (functions named evidence) gave 5.
- The revision (t-10993CWD) read whole: the seams file, its two reviews, the frame v5; and, in the checkout `C:/QAFactory/forge2-wt/story-flow-read` at 779925c7, `record/{files,fields,history,storage,edit}.go`, `local/store.go`, `exit_check/{trace,result}.go`, `record-schema.yaml`, `stages.yaml`; in part `record_test.go`, `check_test.go`, `paths.go`, `free/{state,gates}.go`. The branch's head is 70f772a5; its later commits (main merged in) were not readable without a shell, and what the draft says of them rests on the second review.
- Not run: any test, any command.
