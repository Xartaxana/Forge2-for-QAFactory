# The story flow, part S2: gates, stops, critic

## Revision r2 (t-10992CWD, 24.12.2026)

By forge/specs/20261224-story-flow-seams.md, "the seams file", which wins over this draft; R1 to R12, A1 to A6 and "step N" are its rulings, frame changes and build steps.

- item 1 (R1, R2, R3) -> no G6, the report exits by T4, a dead end in a group stops the request -> N1, N6, N11, N12
- item 2 (R4, R6) -> a tool's rows pass the load -> N2; the timeout question -> N10
- item 3 (R5, R8) -> `Input`, the signature, the map -> N1; the verb -> after N1
- item 4 (R3, R9, R12, A3) -> N5, N8, N9
- item 5 -> sections 7 and 9
- cut to keep the size: N5 to N13 and sections 4, 5, 8, 10 hold their essentials; each later node is redrafted before it is built

## The draft

By the designer t-10975CWD, 24.12.2026, under the frame forge/specs/20261224-story-flow-frame-plan.md, v5. It rewrites the cards C3-3 (with the rest of A33), C4-2 (with A13, A22, A34), C4-3, A3 and A28 for the led road; their old texts describe a launcher and hooks that left. Code paths are under `factory/`, in the state after main is merged into `w/story-flow`. "The leader" is `factory free next`; "the record" is the story's `record.yaml`.

## 1. What this part gives

When a stage's executor ends, the leader does what it does for a free request, in the same function `free/run.go::gate`, with two steps added:

1. **Gate.** The stage's gate rows are checked. Problems go back to the executor at once, each with its way out.
2. The check of changed files, unchanged.
3. **Critic**, then **stop** (new, later), where the stage row names them.
4. The `gate` row, then the next brief.

Direction of error: the exit check grows from advice (its trace findings are diagnostics today) to a gate. It errs toward a named problem, never toward a pass on what it did not read. A critic's finding never blocks a story for good. A stop errs toward asking again.

Inputs that must not pass: words that sound like consent at a stop; an option of another question; an executor writing an answer, an exit or a critic's mark; an empty marker beside live rows; a row of another group.

| node | cut | kind | nonblank lines, code / test (estimate) |
|---|---|---|---|
| N1 gate rows G1 to G5, by section and group; T4 for a story | thin, step 2 | data, code | 190 / 120, about 60 removed |
| the `exit check` verb | thin, step 2 | code | 45 / 35, about 45 removed |
| N2 tool rows: `record.AddTool`, `questions`, `exits` | thin, step 3 | code, fields | 100 / 85 |
| N3 "the change could not be read" | thin, step 2 | data | 0 / 5 |
| N4 the bug-or-not question holds no work | thin, step 3 | code | 60 / 50 |
| N5 limits, reasons, red causes, the knowledge list | later | data, code | 70 / 60 |
| N6 the other predicates of G1 to G5 | later | data, code | 130 / 125 |
| N7 second return; `without` at a dead end | later | code | 30 / 30 |
| N8 critic: step, marks, rounds, travelling findings | later | code, brief | 120 / 110 |
| N9 the probe | later | brief, code | 25 / 25 |
| N10 stops | later | data, code | 120 / 115 |
| N11 late requirement | later | code | 60 / 55 |
| N12 work goes on while an answer is awaited | later | code | 40 / 35 |
| N13 back from the report | later | code | 45 / 45 |

Thin: about 395 nonblank lines of code (the first draft: 195, without `Input`, T4 for a story, the load of tool rows and the verb). Later: about 640. Estimates, not verified.

**Variety walk** (design spec, section 1). Axes 1-4, 7, 12: the executor's; no gate reads the form. 5: an unread source is a reason with attempts. 6: D's. 8: section 6, harness. 9: N10. 10: question texts as in the free request. 11: groups, N1, N12. 13: S1's. Nothing narrows. **Invariants:** AR-19, AR-23 (N1), AR-24 (N2), AR-27 (N5), AR-29, P27 (N6), P30 (N9), P13 (N10); each node's first test is its change check.

designer: this file. manifest-skip: owns -- the seams file names the builders.

## 2. Thin nodes

### N1. The gate rows G1 to G5, and T4 for a story

Built at step 2, in one change with S1-1, S1-3, S1-4, N3 and the verb.

**Data.** Five rows in `data/gate-rules.yaml`: `id` G1 to G5 for `sources`, `product`, `plan`, `tests`, `reds`; `over: ["leaves"]`, `when: "exit"`, `checks: "S2.1"`, `owner: "data"`, `class: "presence"`, `on_unknown: "ask"`. `debt` says what the next stage would miss, `door`: "add the row, or the empty outcome declared for that section". The report gets no row: its stage row names T4 (R1). The rows X1 and X7 and the field `implied`, which main no longer has, go: G1 to G5 do X1's work, N5 does X7's.

A stage's `exit` stays **one gate id**. A gate id means the row with that id and every row whose id begins with it and a dot (`G4`, `G4.1`), of the asked `when`. For T1 to T5 this gives the one row they have.

**Code, all at step 2.**

`pages_check/due.go`
- `gatePairs` loses the pairs of X1 and X7 and gains `{"exit", "S2.1"}`. "Exactly one row per pair" stays for the T predicates; a story predicate needs at least one row. `RowOrEmpty`, `KnowledgeOutcome`, `RuleFor` go.
- `GateRule` holds `debt` and `door` (main dropped both, the branch has them); `problems` asks for them in a row of a story predicate only.
- `Family(rules, gate, when) []GateRule` is the one reader of the rule above, for `free` and for the package walk of S1-1.

`exit_check/story_rules.go` (new): what every part's predicate is written against (R8).

```
type Gap struct{ Row, What string } // a row id or a section, and the words
type Input struct {
    Story    record.Story     // the snapshot
    Stage    string
    Group    string           // the group's word; "" on a stage with no groups
    Rows     []record.Item    // the live rows this group sees
    Changed  []changes.Change // nil in the thin pass
    NoChange string           // why there is no list
    Package  string           // the package root
    Hash     func(path string) (string, error)
    Answered func(question string) bool // by the id of a `questions` row
}
var predicates = map[string]func(in Input) (debts []Gap, unknown string, provisional []Provisional){"S2.1": leavesFilled}
```
`Changed`, `NoChange` and `Hash` are filled by C7 and C8, `Answered` by N2; until then `NoChange` says "not compared" and the two functions answer an error and no. An `unknown` that is not empty never becomes met. A test holds that this map and `gatePairs` name the same story predicates.

`exit_check`, the other files
- `check.go::Check(rules []GateRule, in Input) Result` runs each row's function: a gap is a debt with the row's `door`. `loadRules` goes. `Required(stage)` nil is an unknown stage, as today; an empty list owes nothing (S1-1).
- `predicates.go::checkLeaves` becomes `leavesFilled`; `Result.owns` stays (stage and group equal).
- New `sees(row, group)` replaces `row.Group == r.Group` in `trace.go::checkTrace`, `priorResults`, `coverage` and fills `Rows`: with a group, its rows and the rows of no group; with none, every row.
- `record/story.go::IsFinal` means the last stage of the route that requires a section, so the trace's closing look runs at `reds`: the report's exit reads no record.

`free/run.go`, after S1-4 changed the helpers' stage type
- `predicates(st)` gives the family of the stage's exit in table order. `predicate(st)` stays for its callers and `save.go::ran`: the T form of the gate, empty for a story's own rows. On an empty form `takenProblems` gives nothing.
- `exitProblems`: a T predicate asks `Gates[...]` as today; a family of story rows asks `storyProblems(st, rules, k)`. For a story whose exit is T4 it adds `noVerdict`.
- `gate`: the return, the brief with the problems, the `gate_return` and `gate` rows and the collector's copy are the free request's own. A story with a problem left asks no open list beside its dead end, as a plan that failed twice.
- `left`: any problem of a story, G or T4, is a dead end: live, one question; comparison and night, `stopped` with the problems in its `why`. No `debt` row, never `done`. `why` is the new row `part_why_gate`, for S1 to enter: "after one return this is still missing or wrong: %(problems)s", with the line "; groups of checks not led: %(groups)s" when some were not. `part_dead_end` serves as it ships. `deadEnd` writes the group (S1-4). `overGate` runs `left` again after a cut, with the same end.

`free/story_gate.go` (new): `storyProblems` loads the record, takes the group's word from the `group_name` of the step's `stage_start` row, calls `Check` and gives lines in the free gates' form: what is missing, `wayOut`, the door. An unknown is a problem too. Diagnostics stand only in the return's brief, under "Seen, not owed", never in the `gate` row.

`free/next.go::handCut`: for a stage with G rows the question is whether an executor's live row of this stage and group exists; none: the step is handed once more and no return is spent. With T4 it asks for `save.json`, as today.

`free/gates.go`: the missing-verdict lines of `wordProblems` become `noVerdict(doc, name)`, one sentence with two callers: `wordProblems` when `plan.json` says `tests_product`, `exitProblems` for a story. `gateSave` is not touched.

Edges:
- Group A's row never pays group B's debt. Invariant: a group is closed by its own work.
- The record cannot be read: a problem naming `factory record load --task <id>`, then a dead end. Invariant: a gate never passes on what it could not read.
- An empty marker beside live rows of the section stays a problem. Invariant: an empty outcome speaks for the whole section.
- A dead end in a group stops the request there and names the groups not led (R3). Invariant: no work is dropped in silence.
- `save.json` still absent or without `verdict` after the return: a dead end. Invariant: a story never closes without its report.

Tests, strongest first: a missing section gives one brief with its door, then a dead end in live mode, `stopped` in comparison, never the next stage; the same for `report` with no `save.json` and with no `verdict`, never `done`; group 1 lacks a section while group 2 has it; an unreadable record; `reds` sees results of two groups; an empty step is handed again with no return spent; a dead end in group 1 of 2 names group 2; `TestGates`, the T4 cases and the free request's tests pass unchanged. `pages_check_test.go` and `exit_check`'s tests follow the new rows and signature.

### The `exit check` verb (R5)

Built at step 2. `factory exit check --task <id>` prints what the gate would name for the step in flight, and writes nothing.

- `cmd/factory/exit_cli.go`: today's verb `exit_check`, its flags and its JSON print go; it takes `--task` and calls `free.ExitCheck(s, id, out)`. The verb's row in `main.go` is S1's.
- `free/story_gate.go::ExitCheck`: the step by `inFlight`, refused where `askingStage` refuses, with the door `factory free next --task <id>`; then `problems(st, k)`, the gate's own function, so the report's step shows T4's. It prints the lines of a return with "Seen, not owed", or "nothing is missing; end your step". Exit code 0 for none, 1 for problems, 2 for a refusal or an unread record.
- A free request is refused with the words that its gate runs at `factory free next`: nothing changes there.

Edges: called before the first row, it names every section (invariant: it tells what the gate would). Clean here and a problem at the gate: only a later write can cause it.

Tests: its lines equal the `problems` of the `gate_return` that follows; the request's folder is byte-equal before and after; no step in flight, a stopped request and a free request are refused; a step at `tests` reads its own group.

### N2. Rows only a tool writes: questions and exits

Built at step 3, after S1-2 and before P2. In `tools/record`:

- `edit.go::AddTool(s, request, stage, group, batch)` is `Add` for the sections the schema marks `writer: tool`, now `questions` and `exits` alone (R6); any other is refused. It has no verb. `append` takes the author: `by: factory`, `obtained_by: tool` here, today's pair in `Add` and `Revise`. A live empty marker of that stage, group and section goes stale in the same locked step.
- `fields.go::writerDoor`, called on write and on load, holds one rule for both: a row with fields in a tool's section is by `factory`, every other row, the empty marker `no_questions` included, is by the performer. `body` admits a tool's section at every stage of the route, whatever its leaves say.
- `history.go::checkItem` admits the two pairs of author and provenance and no mix; S1-2 already admits the group. `writerDoor` decides which pair fits the section.
- `edit.go::Stale` and `rowIndex.revision` refuse a row by `factory`: the new door would let an executor withdraw a question, or revise it into an empty marker.
- `history.go::liveSet.admit` keys the empty marker by stage, group and section; otherwise "no automated tests" in group 1 refuses the tests of group 2.

Fields (S1-6 enters them at step 1; numbers are text, as the schema has no number type):

- `questions`, with the names of the question file: `n`, `form` (`question`, `bug`, `stop`, `late`, `critical`, `timeout`), `blocks`, `text`, `holds` (refs:*), `options` (list). An answer is **a row of its own**: `answers` (ref:questions), `reply`, `option`, or `why` when it was carried. The question's row is never revised: a revision makes the rows that rest on it stale. A question no live row answers is open; `Input.Answered` reads this.
- `exits`, with the names of the `gate` row: `problems` (list), `verdict` (enum `met`, `went_on`, `stopped`), `returns`, `rounds`, `critic` (enum `none`, `independent`, `not_independent`, `silent`), `text`.

In `free/story_rows.go` (new; at step 2 its functions `mirror`, `bugDoor`, `bugReplies` stand empty, so that S1-4 calls them and its files are not opened again):

- `mirror` adds what the record lacks: a row per question file, per reply, per carry, and an `exits` row per `gate` row, matched in order. It runs at the end of `ask.go::ask`, at the start of a story's `next` and in `run.go::gate` right after the `gate` row; a second run adds nothing. Texts and replies pass `knowledge.Redacted` first.

Edges: the record is busy or unread: the question file and the `gate` row stand, one line says so, the next `next` adds the rows (invariant: a question is never lost to bookkeeping). A late answer to an old question is written at the stage in flight (invariant: rows are only added). A tool's row is no sign of work for `handCut`.

Tests: rows by `AddTool` at a stage whose leaves do not name them, with a group, load again; an executor's `questions` row is refused, and so are its `stale` and `revise` of a tool's row; a hand-made mix of author and provenance is refused at load; an empty marker in group 1 and rows in group 2 both stand; two mirrors add one row; a secret in a reply is masked; a finding that rests on the question stays live after the answer; a free request writes no record.

### N3. "The change could not be read"

Built at step 2. `data/empty-outcomes.yaml` gains `{"kind": "change_unreadable", "section": "diff_hunks", "words": "the change could not be read"}`. An empty row holds no fields, so the reason stands in a finding with outcome `unavailable` and its attempts; C.1 checks that later. Test: the kind is taken, an unknown kind is refused.

### N4. The bug-or-not question holds no work

Built at step 3. By the frame's Success (X2); her recorded word is looked up first (D-F1). Today `asked` closes every open question of an unattended request as carried, and `partition` never hands on a reply to a carried one.

- `free.go::subcommands` and `ask.go::ask`: `factory free ask` gets a bare flag `--bug`, for a story only: "is this how it should be?" about something seen on the product. A free request refuses the flag, so nothing changes there. The file holds `"bug": true`; `Q` gets the field `Bug`, read by `readQuestion`. In every mode but night `ask` prints "recorded; go on, nothing waits for this".
- `ask.go::partition` puts a `Bug` question in neither list: it parks nothing, is not carried, starts no answer turn. `openNums` skips it, or a `waiting` beside it would never end. This holds in live and comparison; in night it is carried as any other.
- `story_rows.go::bugDoor`: every door the leader prints for a story names the open `--bug` questions word for word, with the `said` command and the words "nothing waits for this; go on".
- `ask.go::saidNext`: `said --question <n>` records the reply and prints "goes into the next brief".
- `story_rows.go::bugReplies`, called by the one brief maker (R3): `partAnswer` for each such reply that no `stage_start` row delivered yet; the numbers go as `answer` through the extra fields of `startRow`, so `consumed` works. Never `r.answers`: `hand` reads that as an answer turn and sends the brief to the old worker.
- The brief's line, a row of its own for S1 to enter as `part_ask_bug`, in live **and comparison**, since `part_ask` goes out in live alone: "When you see something on the product and no source says whether it is meant to be so, look first whether the person has already said it (the knowledge in this brief, the record's questions and answers). If not, write the question to a file as for any question and run: factory free ask --task %(task_id)s --bug --blocks \"<what rests on it>\" --file <file>. Nothing waits for the answer: go on, and record what you saw as a finding. An answer comes with a later brief."
- Question and answer stand in the record, where the reds and the report read them. The report's brief lists the ones without an answer under "asked, not answered". An answer that comes after the report was handed is kept and named in the end print, not taken in.

Edges: an ordinary question beside it in comparison is carried as today (invariant: comparison asks nothing else). A reply whose brief was cut goes out again, since `handCut` hands the same brief. Two replies to one question go together.

Tests: in comparison one ordinary and one `--bug` question: the first is carried, the next brief goes out at once; the reply stands in the brief after that, once; no reply: named at the report; a free request refuses the flag; the comparison tests of the free request stay unchanged.

## 3. Later nodes

### N5. Limits, reasons, red causes, the knowledge list

`data/gate-rules.yaml` gains three keys beside `rows`. `ReadGates(root)` in `pages_check/due.go` becomes the one reader; `ReadGateRules` returns its rows.

- `limits`: `returns_max` 2, `fix_rounds_max` 2 (fix rounds, so up to three reads: A3), `follow_up_max` 2, for the story only. A missing value is a package defect.
- `reasons`, the words of `results.reason`: why an obligation has no result. `needs` names fields of `results` (R9: `attempts`, `question`, `where` beside P's `why`):

| word | needs |
|---|---|
| `stand unavailable`, `source unavailable`, `time limit twice`, `stand not reset` | `attempts` |
| `no reliable expectation source`, `code not written yet`, `no tool for this surface` | `why` |
| `executed by agent, no evidence`, `unstable: failed, then passed` | `why` |
| `person decided not to check` | `question`, an answered one |
| `waits for an answer` | `question` |
| `not executable here` | `where` |
| `field absent from the response`, `step impossible in the product` | `why`, `question` |
| `other` | `why`, `attempts` |

- `red_causes`, the values of `reds.cause`: `product_bug` (needs `bug`), `test_error`, `case_or_expectation_error`, `expectation_stricter_than_requirement`, `environment`, `wrong_version`, `flaky`, `no_defect`, `mock_stale`, `other`. All need `root_cause`, which may say "not established: why".
- Otherwise: a word outside a list is kept as written, needs what `other` needs, and is shown as provisional under its own name. No reason counts as proven.
- **The knowledge list on the led road.** The leader knows it: the ids of the rows it put whole into the brief. They stand in the `stage_start` row as `knowledge` (S1), `[]` for none. S2.1 then also asks one finding per id (`about: knowledge:<id>`, an `outcome` with its ground). A row without the field is unknown: the stage is handed again.

### N6. The other predicates

Rows in the same form, each naming a predicate of N1's map; one with no function is refused by the reader, as today. Each part writes its functions in its own file (R8). Placements are the seams file's: at the exits of `sources` to `reds` alone, none at `report`. A row with `"once": true` runs at a grouped stage only with its last group, over all groups.

| row | predicate | what must be in the record | the door |
|---|---|---|---|
| G1.1 | S2.2 | each requirement has `text`, a live `source`, a `placement` (checked or not, and why) | complete the row |
| G1.2 | S2.3 | the understanding is newer (`seq`) than every source and requirement this stage wrote | revise the understanding |
| G2.1 | S2.4 | a run with evidence; with `no_runs`, a finding `unavailable` with attempts | start the product, or record the attempt |
| G3.1 | S2.5 | each requirement placed as checked has an expectation and a check with a `then` | add them, or change the placement |
| G3.2, G3.3 | C.1 `change_named`, C.2 `expectation_sourced` | C | C |
| G4.1 | S2.6 | cases, tests and links agree both ways (`trace.go::gap`) | revise or withdraw |
| G4.2 | S2.7 | each obligation of the group has one live result with a run or evidence, or a reason with its needs | run it, record evidence, or give the reason |
| G4.3 | S2.8, `when: after_critic` | each live automated test has a probe finding (N9) | the critic once more, for those tests |
| G4.4 | C.3 `sides_named` | C, per group | C |
| G4.5, G5.2 | C.5 `red_change_grounded` | C, per group and at `reds` | C |
| G5.1 | S2.9 | each red has `cause`, `root_cause`, `acts`, `evidence`; `product_bug` names a live bug; each bug has `title`, `steps`, `expectation`, `source`, `fact`, `repro`, `file`; each suspicion handed over has an outcome. A missing `severity_why` is no debt | complete the row |
| G5.3 | S2.10 | each obligation of every check has a result or a reason | give the reason |
| G5.4 | S2.11 | each late requirement is confirmed, withdrawn or shown as unconfirmed (N11) | withdraw what the person refused |
| G1 to G5, a row each | C.4 `agent_changes_named`, `once` | C | C |
| the stages P names | P.1 to P.4 | P; P.3 is the one on build and stand | P |
| G1, G3, G4, a row each | D.1 `document_due`, `once` | D | D |
| a stage with a due document and a critic | D.2 `document_as_read`, `when: after_critic` | D, from N8's digests | D |

The count: T1 to T5 and G1 to G5, 10; S2.2 to S2.11, 10; C, 10; D, 5; P at three stages, 12; critic and stop, 6. That is 53 against the ceiling of 50 (FACTORY.md section 11): section 9, question 1.

A problem about a row of an earlier stage belongs to the stage that is leaving; one left after the last return is a dead end (N7). Code checks presence and links; whether a reason is good is the critic's and the person's.

Edges: an unrelated new row never reopens a met rule; a story that starts at a later stage owes nothing of the skipped ones.

### N7. Two returns, and going on without

- For a story the return is given while the stage and group have fewer than `returns_max` `gate_return` rows since their last `gate` row. The free request keeps `r.returned` and its one.
- A story's dead end offers `retry`, `without`, `stop`; at the report `without` is not offered, since nothing follows it (R1). The `dead_end` row carries `"without": true`; `free.go::offeredAt` offers the word only then. With it the `exits` row says `went_on`, the next brief names what is missing, the report lists it. It is her decision, not a pass.

### N8. The critic

**The step.** With the gate met, the leader hands the critic's brief as a step: a `stage_start` row with `"critic": <round>`, the door `part_next_led`; the chat's agent starts it (A5). The critic rows are G3.C, G4.C and, at `report`, T4.C, with `when: "critic"`; the stage row's `critic` names one. If the leading agent did the step itself, it says so with `next --self`, row `self_done` (R12), and the `exits` row reads `not_independent`.

The row also carries `documents`: the sha256 of each due document (a live `delivery` row's `path`) handed to this round, through the extra fields of `startRow` (R3). `Input` then gains `Read`, document to digest of the last round, for D.2.

**The brief** holds: the goal; the craft pages with their `critic_criteria`; the lines C and P give for this stage, as rows S1 enters; the commands that print the sections left; the findings travelling here; at `tests`, the group's planned checks. It says: you change nothing; quote the line; a defect is a finding with mark `open`; what you did not look at is a note; leave at least one note.

**Where it writes.** `findings`, in four fields: `gate` (the critic row), `mark` (`open`, `fixed`, `not_taken`, `taken_failed`, `outside_control`, `travels`, `note`, `critical`), `probe`, `method`. From this node on only a critic's step may write them, by the step in flight (R4).

**Rounds.** While an `open` finding stands and fix rounds are left: the findings go back by `sendBack`, the gate runs, a fresh critic reads the open findings and their rows only, and marks each. After the last round, or at `outside_control`, a finding travels: it holds no gate and is no dead end (W-482XPQ), later briefs name it, only a later critic sets `fixed`, the report lists the rest. A `note` opens no round. Under an approved plan a fix changes no approved expectation; such a finding reaches the person unfixed (W-483XPQ).

Edges: no finding and no note: handed once more, then `critic: silent`, said in the report, and the story goes on (invariant: silence is never shown as approval); `change` at the stop starts the count anew (invariant: only her word gives more rounds).

Tests: an executor's `mark: fixed` is refused; a finding open after two fix rounds travels, never a dead end.

### N9. The probe breaks the test, not the product (A22)

In the tests critic's brief, per automated test, in this order: put the value a broken product would give in place of the product's answer; for a test on a double, change the double's answer; with neither, invert the check and say why; else `impossible` and why. Never the expected value, the matcher or the message, never a product file; on a copy where the runner takes one, else in place, the bytes restored.

Each probe is a finding about the test: `probe` `failed`, `survived` or `impossible`; `method` `value`, `double`, `inversion` or `observed_red` (a red at the test's own check spares the probe). `survived` is an `open` finding. A timeout or a fault in setup is not a failed probe. `impossible` is reported as not proven and holds nothing.

Code: at the critic's hand the leader stores each live test file's sha256 in the `stage_start` row, by `startRow`'s extra fields, and compares at the return. A difference sends the critic back to restore; a second one is a dead end naming the file.

### N10. The stops

**Data.** A stop is a gate row with `when: "stop"` and a field `steps`; the stage row's `stop` names it.

| row | stage | steps and words |
|---|---|---|
| G1.P | sources | `sources`: `agree`, `change`, `stop`; then `understanding`: `approve`, `always`, `change`, `partial`, `stop` |
| G3.P | plan | `approve`, `always`, `change`, `partial`, `intent`, `stop` |
| G5.P | reds | for each draft: `bug`, `not_bug`, `later` |

The text, with the price of each word, is an `assignments.yaml` row of kind `stop_question`, in the form of `changes_question`. The report has no stop while nothing goes outward (fork 2). P adds the key `stops_waived` with this node (R9).

**The timeout question.** When two `timed out` runs of a group share checks and no later run finished them (P.2's own condition), the leader itself writes the question at the gate, by `writeQuestion`: `form: timeout`, `holds` the ids of those checks, the words `again` (with a longer limit), `without`, `stop`. `free ask` cannot name rows, and P.2 reads `holds`. From then on the brief no longer tells the executor to ask it. Where nobody is asked it is not written: P.2 takes `not run` with `why`. Test: P.2 is a debt before the question and none after.

**Who asks.** The leader, in `gate`, as `changes` does it: `writeQuestion`, then `asked`. The file also holds `stop`, `step` and the sha256 of the document shown. All open questions of the stage park with it in one message; only G1.P comes as two (W-395JGZ).

**The path, extended once for both roads** (`free/ask.go`): one `Q.offers()` for a ban, a changes question and a stop, in place of each kind named; `opened.Add` only for a question with a glob; an option at a stop starts no answer turn, except `change`, `partial` and `not_bug`; an offered word may repeat per item (`1:bug,2:not_bug`), and the question is open until every number has a word (N11 uses the same).

**Words at a stop** never pass it. `answerTurn`, the free request's own step, hands them to the stage's executor, which does the edits and leaves a finding that says how it read them. Then the gate runs, the critic if rows changed, and the stop is asked again with that reading as its first line. After `follow_up_max` such turns no further turn starts; the stop stands.

**The moves.**

- `agree`: the next step. `approve`: the stage is left; at G3.P `approved_plan_seq` is the record's `seq`. `always`: as `approve`, and a knowledge row `stops_waived.<row>` with this answer as its source.
- `change`, `partial`: an answer turn with her words, refused while there are none. `intent`: back to `sources`, `approved_plan_seq` cleared. `stop`: as `resume --choice stop`.
- `bug`, `later`: the story goes on. `not_bug`: one answer turn of the reds, to withdraw the draft and write what she said.

No drafts: no stop. A manual pass with failed cases comes in the same message (W-396JGZ). With nobody to ask the stop is carried, `exits` says `went_on`, the report names it, `approved_plan_seq` stays empty.

Edges:
- The document changed since it was shown: the stop is asked again and says why. Invariant: she approves what she was shown.
- A second word is refused: the first stands.

Tests: "yes, go ahead" passes nothing and the stop comes back; comparison approves nothing; the free request's question tests pass unchanged.

### N11. A late requirement (A3)

W-465JGZ: "точно не утверждать заново, но все новые требования должны быть подтверждены человеком".

- Late: the first row of its chain has a `seq` above `approved_plan_seq`, or, when that is empty, above the last `exits` row of `plan`.
- The stage that finds it writes it with `found_while` and goes on; the plan is not reopened. At `tests` and `reds` the same stage writes its expectation and check. At `report` only the requirement is written; the report's own text shows it as unconfirmed and not proven, with no gate (R1, fork 3).
- With its gate met, the leader writes one question for all late requirements of the stage (`form: late`, per item `yes`, `no`, `later`). It holds no work, as N4's. Open ones come once more at the end (`openList`).
- S2.11, at the exit of `reds`: `yes` is confirmed. `no` with a live row is a problem, whose door is to withdraw it. Everything else passes marked `unconfirmed: <why>` and is never counted as proven. A `no` that comes later goes into the report's brief; no gate sees it.

Edges: comparison and night: every one is `unconfirmed`; a late requirement that changes the goal is a critical question (N13). Invariants: no second plan stop; none proven without her word.

### N12. Work goes on while an answer is awaited (A28)

- A question or a dead end holds its own group; the leader hands the others first and says which waits. Until this node a dead end in a group stops the request (N1). Between stages nothing runs ahead.
- Asked again: `ask --follows <n>` names what is unsettled. After `follow_up_max` the next is refused and the stage ends as a dead end.
- A suspicion: `product` and `tests` may close a finding with outcome `handed` and a `why`; the reds' brief lists them, G5.1 owes each an outcome or a bug.

Edges: all groups wait: one message with all questions; an answer for group 1 while group 2 runs is kept until `next` (invariant: one worker per step); `handed` without `why` is a problem of the stage that wrote it.

### N13. Back from the report, only for a critical error

By W-459HOU and W-462HOU, as FACTORY.md section 3 gives them. Critical: it changes the goal, the bounds or an expected behaviour, or makes the report's conclusion false.

- Whoever finds one at `report` writes it (`mark: critical`, or `ask --critical`), naming the rows. A mark reopens nothing: the leader asks one question, `reopen` the stage for these rows or `leave`. In comparison and night it is `leave`, and the report calls it critical with stage, rows and ground.
- `reopen`: that stage is handed with the words and rows. Then each later gate runs on the record as it stands; a stage with no problem is not handed again, the report always is.

Edge: a doubt whether it is critical is asked the same way.

## 4. Differs from the free request

| place | how it differs | reason |
|---|---|---|
| what a gate reads | the record, not the stage's own file; at `report` the file, by the free T4 | one record between stages (provision 3) |
| a problem left after the return | a dead end, not a debt row, T4 included | the next stage reads that section, and a story never closes without its report |
| `verdict` missing | always a problem | a story always tests the product; there is no `plan.json` to say so |
| later: two returns, `without`, critic, stops | more returns, a step after the gate, words per item | spine 4 and 5; approval is the story's |
| questions, `gate` rows | also rows of the record | later stages read them there; the files stay the first copy |
| `ask --bug` | holds no work, is not carried in comparison | the frame's Success |

Same as the free request: `next`, `said`, `resume`, the modes and their words, `waiting`, `carried`, `dead_end`, `stopped`, the check of changed files, the cut step, the end list, redaction.

## 5. Readers of what changes

| changed | who reads it | effect |
|---|---|---|
| `data/gate-rules.yaml`, `pages_check/due.go` | `exit_check/check.go::loadRules`, `free/run.go::predicate`, `rows/package.go`, `rows/walk_check_test.go`, tests of `exit_check`, `pages_check` | N1, N5; the walk (S1-1) reads `Family`, drops `implied`, later knows the `critic` and `stop` cells |
| the same | `forge/budgets.json` (`gate_rules`), `forge/mechanisms.json` | 10 rows in the thin pass; later section 9, question 1 |
| `data/empty-outcomes.yaml` | `rows/schema.go`, `record` | no code change |
| `exit_check.Check` | `cmd/factory/exit_cli.go` | goes through `free.ExitCheck` |
| `free/run.go::predicate`, `problems` | `save.go::ran`, `state.go::gateFinds`, `next.go::handCut`, `save_test.go` | the first two read a free table; S1-4 gives a story its own |
| `record/story.go::IsFinal` | `exit_check/trace.go` alone | N1 |
| `writer: tool` | `record/edit.go`, `fields.go`; `record_test.go::TestWriterColumn` | N2 |
| `free/ask.go::Q` | `answers.go`, `brief.go`, `changes.go`, `free.go`, `next.go`, `onboard.go`, `run.go`, `save.go`, `state.go` | new fields are empty for a free request; `state.go` and `brief.go` print a stop's state |

Two searches over the branch's `.go`: the first draft's stopped at 110 lines; r2's, for the functions N1 and N2 change, was whole. The dashboard names no question file (0 hits for `questions/`; control `questions_open` 23). No readers list came with the brief.

## 6. The answers a factory node owes

- **project differs:** a project's own words for reasons or causes are kept; `always` removes a stop, one cell of a stage row removes a critic; no automated tests: empty outcomes and manual evidence meet G4; no version control: C and P say what is unknown. At each limit the work is kept and the person can give more. File layout: n/a -- package-internal.
- **free agent:** not shown yet; the thin pass shows it. The part gives: no section silently empty, approval by a chosen word tied to the document shown, no late requirement counted as proven unasked. A free request gets nothing new and loses nothing, shown by its own tests.
- **harness:** no node names one. With no subagent the leading agent does the critic's step, and the record says so.
- **owners of the checks:** S2.1 to S2.11: data (presence, xref). Critic rows: judgment, accepted by the next critic or the person. Stop rows: intent, the person.
- **RULES.md touched:** Refusals and doors; Contracts between code and roles (code reads offered words only); Continuity between stages (an unknown is no pass); One action, one way.
| choice | otherwise |
|---|---|
| a gate state the check cannot judge | returned, then a dead end; never a pass |
| an unknown reason or red cause | kept under its own word, provisional |
| an answer at a stop outside the offered words | kept, read by the executor, the stop asked again |
| a critic's mark outside the list | the writer names the list; the words stay in `text` |
| a silent critic | once more, then named |
| a mode outside the three | the record refuses it at the start, as today |
| an unknown `critic` or `stop` name in a stage row | package defect, naming the row |
| another route | its own rows; no code here names `story` or a stage id |

## 7. Requests

Ruled in forge/specs/20261224-story-flow-seams.md, sections 3, 4 and 6; none stands beside it.

## 8. Cost per story

Summed in section 7 of the seams file; all an estimate, not verified. Thin: no brief of its own; a return, when a section is empty, about 150 s and 0.4 USD, against one call of `exit check`. Later: four critic reads about 900 s and 2.6 USD, a fix round 250 s and 0.7 USD, free words at a stop one turn, 150 s and 0.4 USD; a stop answered by a word costs nothing.

The critics alone take near half of the ceiling. Proposal: switch them on one at a time, the tests' critic first, and keep each by what it caught.

## 9. Forks

Ruled in the seams file, section 5: fork 1, (a) nothing waits for a bug-or-not question; fork 2, (a) no stop at the report while nothing goes outward; fork 3, (a) the stage that found a late requirement plans its check; fork 4, two fix rounds.

Question 1, new, for N6 alone: by R2 and R8 the table reaches about 53 rows, over its ceiling of 50, since a predicate needs a row at each of its stages. (a) One row per predicate with a cell `stages`, about 37 rows; (b) raise the ceiling. Recommended: (a). The draft runs on the ruling.

Small choices closed here: an answer is a row of its own; words and limits live in `gate-rules.yaml`; the leader, not the executor, writes the timeout question (N10); a free request is refused by `exit check`.

## 10. Not done, and the trail

- No shell, nothing was run. The owner's words were read as the frame, its reviews and FACTORY.md quote them.
- The first draft was not held against every old key of the five cards.
- r2 read the branch in the worktree `story-flow-read`, at 779925c7. The remote branch stands at 70f772a5, which the two reviews read; it could not be opened without a shell. What differs between the two (above all `debt`, `door`, X1 and X7 after the merge of main) the builder of N1 reads first.

Read by r2: the seams file, its two reviews, part S1; on the branch `exit_check`, `record` and `free` (the files N1, N2 and N4 name), `due.go`, the story data files; in part `assignments.yaml`, parts C, D, P, main's `due.go`, `run.go`, `gates.go`. The first draft's trail is in git.
