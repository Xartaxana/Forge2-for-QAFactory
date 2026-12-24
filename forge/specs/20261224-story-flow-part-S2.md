# The story flow, part S2: gates, stops, critic

## Revision r3 (t-11003CWD, 25.12.2026)

By the review `reviews/20261224-story-flow-part-S2-review.md` (B, F) and section 9 of the seams file (Q), which wins where they differ.

- B1, Q17 -> an unread record stops `next`, no return -> N1 edges and tests, the verb, N2 edges
- B2, Q16 -> an empty `required` owes nothing -> N1, `check.go`
- B3 -> `debt`, `protects`, `door`, `origin` of the five rows -> N1, data
- B4 -> stage, group, `verdict`, `returns`, `form` of a mirrored row -> N2, `mirror`
- B5, Q25 -> `r.bugs`, sent under the key `bug_answer` -> N4
- F1, F2 -> the way of the diagnostics, `met`, the parts of `part_why_gate` -> N1
- F3, F9 -> four small wordings, the slot `open_bug` -> N4
- F4, Q4 -> fixtures in P2's form -> tests of N1, N2
- F5, Q10, review C N3 -> `Answered` is not in the thin pass -> N1, N2
- F6, F7, review P F12, Q5, Q6 -> the later file, N6, N10, N11
- F8 -> `mechanisms.json` -> section 5; F10 -> section 10
- review S1 B3, Q7 -> who shows and enters the rows S2 supplies, where the hooks are called -> N1, N2, N4
- review D F14, Q24 -> T4 on a story's `path` row -> N1
- review section 7 -> five rows -> section 6, the table
- moved to the later file, word for word: N5 to N13 and what serves only them in sections 1, 4, 5, 6, 8, 9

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
| N1 gate rows G1 to G5, by section and group; T4 for a story | thin, step 2 | data, code | 200 / 125, about 65 removed |
| the `exit check` verb | thin, step 2 | code | 45 / 35, about 45 removed |
| N2 tool rows: `record.AddTool`, `questions`, `exits` | thin, step 3 | code, fields | 115 / 95 |
| N3 "the change could not be read" | thin, step 2 | data | 0 / 5 |
| N4 the bug-or-not question holds no work | thin, step 3 | code | 65 / 60 |
| N5 to N13: limits, the other predicates, critic, stops, late work | later | the later file | about 640 / 600 |

Thin: about 425 nonblank lines of code and 320 of tests. r2 had 395 and 295; r3 adds the diagnostics' own way and `met` (N1), the stage, group and verdict of a mirrored row (N2), `r.bugs` and its key (N4). About 110 lines go. Estimates, not verified.

**Variety walk** (design spec, section 1). Axes 1-4, 7, 12: the executor's; no gate reads the form. 5: an unread source is a reason with attempts. 6: D's. 8: section 6, harness. 9: N10. 10: question texts as in the free request. 11: groups, N1, N12. 13: S1's. Nothing narrows. **Invariants:** AR-19, AR-23 (N1), AR-24 (N2), AR-27 (N5), AR-29, P27 (N6), P30 (N9), P13 (N10); each node's first test is its change check.

designer: this file. manifest-skip: owns -- the seams file names the builders.

## 2. Thin nodes

### N1. The gate rows G1 to G5, and T4 for a story

Built at step 2, in one change with S1-1, S1-3, S1-4, N3 and the verb.

**Data.** Five rows in `data/gate-rules.yaml`: `id` G1 to G5 for `sources`, `product`, `plan`, `tests`, `reds`; `over: ["leaves"]`, `when: "exit"`, `checks: "S2.1"`, `owner: "data"`, `class: "presence"`, `on_unknown: "ask"`. On all five rows `debt` and `protects` are X1's on the branch, word for word ("Each required section needs a live row from this stage or a declared empty outcome."; "the next stage reads data that exists"); `door`: "Add the missing row, or the section's empty word where this brief lists one."; `origin`: "story flow S2 N1; X1". T1 to T5 keep their `debt` and `door`, since S1-5's slot `exit` prints T4's at `report`; only `implied` leaves their rows. The report gets no row: its stage row names T4 (R1). The rows X1 and X7 and the field `implied`, which main no longer has, go: G1 to G5 do X1's work, N5 does X7's.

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
    Answered func(question string) bool // by a `questions` id or `answer:<task>/<n>`; entered with the first later predicate that reads it
}
var predicates = map[string]func(in Input) (debts []Gap, unknown string, provisional []Provisional){"S2.1": leavesFilled}
```
`Changed`, `NoChange` and `Hash` are filled by C7 and C8; until then `NoChange` says "not compared" and `Hash` answers an error. `Answered` is not built in the thin pass (Q10): what N2 leaves in the record answers a `questions` id alone, and the form `answer:<task>/<n>` comes with the function. An `unknown` that is not empty never becomes met. A test holds that this map and `gatePairs` name the same story predicates.

`exit_check`, the other files
- `check.go::Check(rules []GateRule, in Input) Result` runs each row's function: a gap is a debt with the row's `door`. `loadRules` goes. This replaces S1-1's condition on `IsFinal` in `check.go`: `Required(stage) == nil` is an unknown stage ("Cannot resolve the stage"), a non-nil empty list owes nothing. That only the last stage may have an empty list is checked by the reader of `stages.yaml` (S1-1), not here.
- `Check` sets `met` when there is no debt and no unknown; no code sets it today. `ExitCode`, `Unreadable` and the JSON tags of `result.go` go when their last caller goes.
- `predicates.go::checkLeaves` becomes `leavesFilled`, which compares stage and group with `in`; `Result.owns` stays (stage and group equal).
- New `sees(row, group)` replaces `row.Group == r.Group` in `trace.go::checkTrace`, `priorResults`, `coverage` and fills `Rows`: with a group, its rows and the rows of no group; with none, every row.
- `record/story.go::IsFinal` means the last stage of the route that requires a section, so the trace's closing look runs at `reds`: the report's exit reads no record.

`free/run.go`, after S1-4 changed the helpers' stage type
- `predicates(st)` gives the family of the stage's exit in table order. `predicate(st)` stays for its callers and `save.go::ran`: the T form of the gate, empty for a story's own rows. On an empty form `takenProblems` gives nothing.
- `exitProblems`: a T predicate asks `Gates[...]` as today; a family of story rows asks `storyProblems(st, rules, k)`. For a story whose exit is T4 it adds `noVerdict` and `noStoryRow`. It keeps the diagnostics `storyProblems` returns in `r.seen`, which `giveBack` and `ExitCheck` print.
- T4 reads a story's `save.json` by `gateSave` as it is. Its `path` is one row whose `action` is `story`, with the stages led as its steps (Q24); D-1 gives the exact form, and the gate asks for no plan id, as a story has no plan. A `path` with no row whose `action` is `story` is a problem of `exitProblems`, returned and then a dead end as any other (Q26). `gateSave` does not change, so a free request's empty `path` passes as today.
- `gate`: the return, the brief with the problems, the `gate_return` and `gate` rows and the collector's copy are the free request's own. A story with a problem left asks no open list beside its dead end, as a plan that failed twice.
- `left`: any problem of a story, G or T4, is a dead end: live, one question; comparison and night, `stopped` with the problems in its `why`. No `debt` row, never `done`. `why` is the new row `part_why_gate`, which S1 enters at step 2, word for word: `text`: "after one return this is still missing or wrong: %(problems)s"; `lines[0]`: "; groups of checks not led: %(groups)s", rendered and appended when `r.notLed` (S1-4) names any, since `RenderBrief` refuses an unfilled slot. `part_dead_end` serves as it ships, and no row `part_dead_end_story` exists (Q7). `deadEnd` writes the group (S1-4). `overGate` runs `left` again after a cut, with the same end.

`free/story_gate.go` (new): `storyProblems` loads the record, takes the group's word from the `group_name` of the step's `stage_start` row, calls `Check` and gives lines in the free gates' form: what is missing, `wayOut`, the door. An unknown is a problem too. It returns the problems and, apart, the diagnostics; a record that does not open is an error, which `gate` hands up to `next` as a refusal. Diagnostics stand only in the return's brief, under "Seen, not owed", never in the `gate` row.

`free/next.go::handCut`: for a stage with G rows the question is whether an executor's live row of this stage and group exists; none: the step is handed once more and no return is spent. With T4 it asks for `save.json`, as today. It reads the record before the gate does, so the refusal of an unread record stands here too.

`free/gates.go`: the missing-verdict lines of `wordProblems` become `noVerdict(doc, name)`, one sentence with two callers: `wordProblems` when `plan.json` says `tests_product`, `exitProblems` for a story. Beside it stands `noStoryRow(doc, name)`, called by `exitProblems` alone: "`path` of `<name>` has no row with `action` `story`; way out: write the one row {\"action\": \"story\", \"pages\": [the craft pages you opened], \"gap\": \"none\"}". It says nothing when `save.json` does not read or `path` is no list: those are `gateSave`'s problems. `gateSave` is not touched.

Edges:
- Group A's row never pays group B's debt. Invariant: a group is closed by its own work.
- The record cannot be read: `next` stops with the refusal, which names the file and `factory record load --task <id>`; no row, no return, no brief, since the return's brief is itself made from the record. `next` can be run again; `factory free resume --task <id> --choice stop` still ends the request. `exit check` ends with code 2. Invariant: a gate never passes on what it could not read.
- An empty marker beside live rows of the section stays a problem. Invariant: an empty outcome speaks for the whole section.
- A dead end in a group stops the request there and names the groups not led (R3). Invariant: no work is dropped in silence.
- `save.json` still absent or without `verdict` after the return: a dead end. Invariant: a story never closes without its report.

Tests, strongest first: a missing section gives one brief with its door, then a dead end in live mode, `stopped` in comparison, never the next stage; the same for `report` with no `save.json` and with no `verdict`, never `done` (a missing `save.json` gives three hand-outs, the first, the one after the cut and the return; then the dead end); group 1 lacks a section while group 2 has it; an unreadable record: `next` refuses, the rows file is byte-equal, no brief; at `report` an empty `required` is met, an unknown stage is refused; a `save.json` with Q24's `path` row passes; with `path` `[]`, or with rows of other actions only, it is returned, then a dead end, never `done`; a free request's `path` `[]` passes as today; diagnostics alone give no return and no row; `reds` sees results of two groups; an empty step is handed again with no return spent; a dead end in group 1 of 2 names group 2; `TestGates`, the T4 cases and the free request's tests pass unchanged. `pages_check_test.go` and `exit_check`'s tests follow the new rows and signature. Fixture rows of `runs`, `evidence` and `results` have P2's form (a saved file per run), so that P2 refuses none at step 4 (Q4).

### The `exit check` verb (R5)

Built at step 2. `factory exit check --task <id>` prints what the gate would name for the step in flight, and writes nothing.

- `cmd/factory/exit_cli.go`: today's verb `exit_check`, its flags and its JSON print go; it takes `--task` and calls `free.ExitCheck(s, id, out)`. The verb's row in `main.go` is S1's.
- `free/story_gate.go::ExitCheck`: the step by `inFlight`, refused where `askingStage` refuses, with the door `factory free next --task <id>`; then `problems(st, k)`, the gate's own function, so the report's step shows T4's. It opens the record first at every stage, `report` included, as `next` does: one that does not open is the refusal of N1, code 2. It prints the lines of a return with "Seen, not owed", or "nothing is missing; end your step". Exit code 0 for none, 1 for problems, 2 for a refusal or an unread record.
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

- `questions`, with the names of the question file: `n`, `form` (`question`, `bug`, `stop`, `late`, `critical`, `timeout`), `blocks`, `text`, `holds` (refs:*), `options` (list). An answer is **a row of its own**: `answers` (ref:questions), `reply`, `option`, or `why` when it was carried. The question's row is never revised: a revision makes the rows that rest on it stale. A question no live row answers is open.
- `exits`, with the names of the `gate` row: `problems` (list), `verdict` (enum `met`, `went_on`, `stopped`), `returns`, `rounds`, `critic` (enum `none`, `independent`, `not_independent`, `silent`), `text`.

In `free/story_rows.go` (new; at step 2 its functions `mirror`, `bugDoor`, `bugReplies` stand empty, so that S1-4 calls them and its files are not opened again). Their forms, fixed at step 2: `mirror(s, rec, out) error`, which prints its one line to `out`; `bugDoor(s, rec) (string, error)`; `(r *runner) bugReplies(st leadStage) (string, error)`, whose text fills the slot `open_bug`. The runner's field `bugs` is there too, and `hand` adds `bug_answer` to `extra` when it is not empty. What step 3 still opens is what N4 names: `free.go` (the flag, `Usage`) and, in `ask.go`, `ask`, `partition`, `openNums`, `saidNext`, `readQuestion` and `consumed`. The functions:

- `mirror` adds what the record lacks: a row per question file, per reply, per carry, and an `exits` row per `gate` row, matched in order. It runs at the end of `ask.go::ask`, at the start of a story's `next` and in `run.go::gate` right after the `gate` row; a second run adds nothing. Texts and replies pass `knowledge.Redacted` first.
- **Where a mirrored row stands.** An `exits` row takes the stage and the group of its `gate` row. A question's row takes the question's stage and the `group_name` of the last `stage_start` of that stage. A reply or a carry takes those of the last `stage_start` row, in flight or not.
- **What it says.** `verdict` is `met` when the `gate` row's `problems` are empty, else `stopped`; `went_on` is written only from N7 on. `returns` counts the `gate_return` rows of that stage and group since its previous `gate` row; `rounds` is "0" and `critic` `none` until N8. `form` is `bug` for a `--bug` question and `question` for every other one the thin pass has, the permission, the changes and the list included. An empty list field is left out, since the record refuses an empty list.
- `bugDoor` and `bugReplies` are N4's. S1-4 calls `bugDoor` in the doors a story prints and `bugReplies` in `brief`.

Edges: the record is busy, or `ask` cannot read it: the question file and the `gate` row stand, one line says so, the next `next` adds the rows (invariant: a question is never lost to bookkeeping). At `next` a record that cannot be read is N1's refusal. A late answer to an old question is written at the stage in flight (invariant: rows are only added). A tool's row is no sign of work for `handCut`.

Tests: rows by `AddTool` at a stage whose leaves do not name them, with a group, load again; an executor's `questions` row is refused, and so are its `stale` and `revise` of a tool's row; a hand-made mix of author and provenance is refused at load; an empty marker in group 1 and rows in group 2 both stand; two mirrors add one row; a `next` cut between the `gate` row and the mirror, in group 2, gives an `exits` row of `tests` and group 2 on the next `next`; a secret in a reply is masked; a finding that rests on the question stays live after the answer; a free request writes no record. Fixture rows of `runs`, `evidence` and `results` have P2's form (Q4). From this step D-1's test of the report's end holds that the record gains the one `exits` row of `report` and nothing else.

### N3. "The change could not be read"

Built at step 2. `data/empty-outcomes.yaml` gains `{"kind": "change_unreadable", "section": "diff_hunks", "words": "the change could not be read"}`. An empty row holds no fields, so the reason stands in a finding with outcome `unavailable` and its attempts; C.1 checks that later. Test: the kind is taken, an unknown kind is refused.

### N4. The bug-or-not question holds no work

Built at step 3. By the frame's Success (X2); her recorded word is looked up first (D-F1). Today `asked` closes every open question of an unattended request as carried, and `partition` never hands on a reply to a carried one.

- `free.go::subcommands` and `ask.go::ask`: `factory free ask` gets a bare flag `--bug`, for a story only: "is this how it should be?" about something seen on the product. A free request refuses the flag, so nothing changes there. `--bug` and `--ban` are refused together: a permission does hold work. `free.go::Usage` gains `[--bug]`. The file holds `"bug": true`; `Q` gets the field `Bug`, read by `readQuestion`. In every mode but night `ask` prints "recorded; go on, nothing waits for this".
- `ask.go::partition` puts a `Bug` question in neither list: it parks nothing, is not carried, starts no answer turn. `openNums` skips it, or a `waiting` beside it would never end. This holds in live and comparison; in night it is carried as any other.
- `story_rows.go::bugDoor` names the open `--bug` questions word for word, with the `said` command and the words "nothing waits for this; go on". For a story `next.go::hand` prints it after its door and `ask.go::park` after its questions; the texts pass `knowledge.Redacted`.
- `ask.go::saidNext`: `said --question <n>` records the reply and prints "recorded; it goes into the next brief, or, when none follows, it is named at the end".
- `story_rows.go::bugReplies`, called by the one brief maker (R3): `partAnswer` for each such reply that no `stage_start` row delivered yet. It keeps the numbers in a runner field of its own, `r.bugs`. They go through the extra fields of `startRow` under their own key, `bug_answer`, beside the `answer` that `startRow` sets from `r.answers` and that no extra field overwrites (Q25); `consumed` reads both keys. They never enter `r.answers`: `hand` reads that as an answer turn and sends the brief to the old worker.
- The brief's slot `open_bug` (S1-5) holds the new replies at every stage, the open questions at the last stage alone.
- The brief's line, a row of its own that S1 enters as `part_ask_bug` at step 4, after the flag, and that `brief` appends on a story in live **and comparison**, not in night, since `part_ask` goes out in live alone: "When you see something on the product and no source says whether it is meant to be so, look first whether the person has already said it (the knowledge in this brief, the record's questions and answers). If not, write the question to a file as for any question and run: factory free ask --task %(task_id)s --bug --blocks \"<what rests on it>\" --file <file>. Nothing waits for the answer: go on, and record what you saw as a finding. An answer comes with a later brief."
- Question and answer stand in the record, where the reds and the report read them. The report's brief lists the ones without an answer under "asked, not answered". An answer that comes after the report was handed is kept and named in the end print, not taken in.

Edges: an ordinary question beside it in comparison is carried as today (invariant: comparison asks nothing else). A reply whose brief was cut goes out again, since `handCut` hands the same brief. Two replies to one question go together.

Tests: in comparison one ordinary and one `--bug` question: the first is carried, the next brief goes out at once; the reply stands in the brief after that, once; in live an ordinary and a `--bug` question answered together: one answer turn, both numbers in its row (`answer` and `bug_answer`), neither handed again; no reply: named at the report; a free request refuses the flag, and a story refuses it beside `--ban`; the comparison tests of the free request stay unchanged.

## 3. Later nodes

N5 to N13 stand in forge/specs/20261224-story-flow-part-S2-later.md, with their answers, cost and edges; each is redrafted before it is built. The thin nodes name them only to say what does not come yet.

## 4. Differs from the free request

| place | how it differs | reason |
|---|---|---|
| what a gate reads | the record, not the stage's own file; at `report` the file, by the free T4 | one record between stages (provision 3) |
| a problem left after the return | a dead end, not a debt row, T4 included | the next stage reads that section, and a story never closes without its report |
| `verdict` missing | always a problem | a story always tests the product; there is no `plan.json` to say so |
| questions, `gate` rows | also rows of the record | later stages read them there; the files stay the first copy |
| `ask --bug` | holds no work, is not carried in comparison | the frame's Success |

Same as the free request: `next`, `said`, `resume`, the modes and their words, `waiting`, `carried`, `dead_end`, `stopped`, the check of changed files, the cut step, the end list, redaction.

## 5. Readers of what changes

| changed | who reads it | effect |
|---|---|---|
| `data/gate-rules.yaml`, `pages_check/due.go` | `exit_check/check.go::loadRules`, `free/run.go::predicate`, `rows/package.go`, `rows/walk_check_test.go`, tests of `exit_check`, `pages_check` | N1, N5; the walk (S1-1) reads `Family`, drops `implied` |
| the same | `forge/budgets.json` (`gate_rules`), `forge/mechanisms.json` | 10 rows in the thin pass, about 37 by N6's form later (Q6). `size_ratchet.py` counts each row as `gate:<id>`: step 2 puts `gate:G1` to `gate:G5` into `mechanisms.json` in place of `gate:X1` and `gate:X7`, and mends the text of the `gate-rules.yaml` row |
| `data/empty-outcomes.yaml` | `rows/schema.go`, `record` | no code change |
| `exit_check.Check` | `cmd/factory/exit_cli.go` | goes through `free.ExitCheck` |
| `free/run.go::predicate`, `problems` | `save.go::ran`, `state.go::gateFinds`, `next.go::handCut`, `save_test.go` | the first two read a free table; S1-4 gives a story its own |
| `record/story.go::IsFinal` | `exit_check/trace.go` alone | N1 |
| `writer: tool` | `record/edit.go`, `fields.go`; `record_test.go::TestWriterColumn` | N2 |
| `free/ask.go::Q` | `answers.go`, `brief.go`, `changes.go`, `free.go`, `next.go`, `onboard.go`, `run.go`, `save.go`, `state.go` | the new field `Bug` is empty for a free request |
| the `stage_start` row's new key `bug_answer` | `consumed`, `bugReplies` | N4; a row without it delivered no such reply |

Two searches over the branch's `.go`: the first draft's stopped at 110 lines; r2's, for the functions N1 and N2 change, was whole. The dashboard names no question file (0 hits for `questions/`; control `questions_open` 23). No readers list came with the brief.

## 6. The answers a factory node owes

These answers cover each thin node, N1 to N4 and the verb; the later file holds those of N5 to N13.

- **project differs:** no automated tests: empty outcomes and manual evidence meet G4 (N1); no version control: `change_unreadable` (N3), and C and P say what is unknown; a project's own words in questions and replies are kept as written (N2, N4). At the one return's limit the work is kept and the person can give more. File layout: n/a -- package-internal.
- **free agent:** not shown yet; the thin pass shows it. The part gives: no section silently empty (N1, the verb), and a bug-or-not question kept and answered while the work goes on (N2, N4). A free request gets nothing new and loses nothing, shown by its own tests.
- **harness:** no node names one, and none needs a package file for it.
- **owners of the checks:** S2.1: data (presence).
- **RULES.md touched:** Refusals and doors; Contracts between code and roles (code reads offered words only); Continuity between stages (an unknown is no pass); One action, one way.
| choice | otherwise |
|---|---|
| a gate state the check cannot judge | returned, then a dead end; never a pass |
| a section with a `never` row in the empty outcomes | the door offers the empty word only where the brief lists one; the row itself is owed |
| a record that cannot be read | `next` refuses and names the file and `factory record load`; nothing is written, `resume --choice stop` still ends the request |
| a question of a kind not listed | mirrored with `form` `question`, its words kept |
| a reply when no brief follows | recorded, named at the end |
| `--bug` beside `--ban` | refused, both ways out named: ask them as two questions |
| a mode outside the three | the record refuses it at the start, as today |
| another route | its own rows; no code here names `story` or a stage id |

## 7. Requests

Ruled in forge/specs/20261224-story-flow-seams.md, sections 3, 4 and 6; none stands beside it.

## 8. Cost per story

Summed in section 7 of the seams file; all an estimate, not verified. Thin: no brief of its own; a return, when a section is empty, about 150 s and 0.4 USD, against one call of `exit check`. The later nodes' cost stands in the later file.

## 9. Forks

Ruled in the seams file, section 5: fork 1, (a) nothing waits for a bug-or-not question; fork 2, (a) no stop at the report while nothing goes outward; fork 3, (a) the stage that found a late requirement plans its check; fork 4, two fix rounds.

r2's question 1, the count of gate rows, is ruled: one row per predicate with a cell `stages` (seams file, Q6), for N6 in the later file.

r3's question 1 is ruled: `exitProblems` names a missing `story` row (seams file, Q26), in N1.

Small choices closed here: an answer is a row of its own; words and limits live in `gate-rules.yaml`; a free request is refused by `exit check`; the key of N4's reply numbers is `bug_answer`.

## 10. Not done, and the trail

- No shell, nothing was run. The owner's words were read as the frame, its reviews and FACTORY.md quote them.
- The first draft was not held against every old key of the five cards.
- Checked at 70f772a5, by the review: `exit_check`, `record`, `pages_check`, `gate-rules.yaml`, `run.go` and `next.go` are the same as at 779925c7; X1, X7, `implied`, `debt` and `door` are there.
- r3 read no code: the review's reading of the merged branch is taken. It read the seams file and the review of this part whole, and the reviews of S1, C, P and D for the findings named above.

Read by r2: the seams file, its two reviews, part S1; on the branch `exit_check`, `record` and `free` (the files N1, N2 and N4 name), `due.go`, the story data files; in part `assignments.yaml`, parts C, D, P, main's `due.go`, `run.go`, `gates.go`. The first draft's trail is in git.
