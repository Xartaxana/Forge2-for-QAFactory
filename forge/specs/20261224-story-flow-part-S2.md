# The story flow, part S2: gates, stops, critic

Draft by the designer t-10975CWD, 24.12.2026, under the frame forge/specs/20261224-story-flow-frame-plan.md, v5. It rewrites the cards C3-3 (with the rest of A33), C4-2 (with A13, A22, A34), C4-3, A3 and A28 for the led road; their old texts describe a launcher and hooks that left. Code paths are under `factory/`, in the state after main is merged into `w/story-flow`. "The leader" is `factory free next`; "the record" is the story's `record.yaml`.

## 1. What this part gives

When a stage's executor ends, the leader does what it does for a free request, in the same function `free/run.go::gate`, with two steps added:

1. **Gate.** The stage's gate rows are checked. Problems go back to the executor at once, each with its way out.
2. The check of changed files, unchanged.
3. **Critic** (new), where the stage row names one.
4. **Stop** (new), where the stage row names one: a question with offered words, on the question path of the free request.
5. The `gate` row, then the next brief.

Direction of error: the exit check grows from advice (its trace findings are diagnostics today) to a gate. It errs toward a named problem, never toward a pass on what it did not read. A critic's finding never blocks a story for good. A stop errs toward asking again.

Inputs that must not pass: words that sound like consent at a stop; an option of another question; an executor writing an answer, an exit or a critic's mark; an empty marker beside live rows; a row of another group.

| node | cut | kind | nonblank lines, code / test (estimate) |
|---|---|---|---|
| N1 gate rows G1 to G6, by section and group | thin | data, code | 75 / 70 |
| N2 tool rows: `record.AddTool`, `questions`, `exits` | thin | code, fields | 75 / 65 |
| N3 "the change could not be read" | thin | data | 0 / 5 |
| N4 the bug-or-not question holds no work | thin | code | 45 / 45 |
| N5 limits, reasons, red causes, the knowledge list | later | data, code | 70 / 60 |
| N6 the other predicates of G1 to G6 | later | data, code | 130 / 125 |
| N7 second return; `without` at a dead end | later | code | 30 / 30 |
| N8 critic: step, marks, rounds, travelling findings | later | code, brief | 120 / 110 |
| N9 the probe | later | brief, code | 25 / 25 |
| N10 stops | later | data, code | 120 / 115 |
| N11 late requirement | later | code | 60 / 55 |
| N12 work goes on while an answer is awaited | later | code | 40 / 35 |
| N13 back from the report | later | code | 45 / 45 |

Thin: about 195 lines of code. Later: about 640. Estimates, not verified.

**Variety walk** (design spec, section 1). Axes 1-4, 7, 12: the executor's; no gate reads the form. 5: an unread source is a reason with attempts. 6: D's. 8: section 6, harness. 9: N10. 10: question texts as in the free request. 11: groups, N1, N12. 13: S1's. Nothing narrows. **Invariants:** AR-19, AR-23 (N1), AR-24 (N2), AR-27 (N5), AR-29, P27 (N6), P30 (N9), P13 (N10); each node's first test is its change check.

designer: this file. manifest-skip: owns -- the seams file names the builders.

## 2. Thin nodes

### N1. The gate rows G1 to G6

**Data.** Six rows in `data/gate-rules.yaml`, in the form of T1 to T5: `id` G1 to G6 for `sources`, `product`, `plan`, `tests`, `reds`, `report`; `over: ["leaves"]`, `when: "exit"`, `checks: "S2.1"`, `owner: "data"`, `class: "presence"`, `on_unknown: "ask"`. `debt` says what the next stage would miss, `door`: "add the row, or the empty outcome declared for that section". The branch's rows X1 and X7 and its field `implied`, which main no longer has, do not come back: G1 to G6 do X1's work, N5 does X7's.

A stage's `exit` stays **one gate id**, as in the free table. A gate id means the row with that id and every row whose id begins with it and a dot (`G4`, `G4.1`). For T1 to T5 this gives the one row they have. So S1 needs no list in `exit`.

**Code.**
- `pages_check/due.go::gatePairs` gains `{"exit", "S2.1"}`. The rule "exactly one row per pair" stays for the T predicates; a story predicate needs at least one row.
- `free/run.go::predicate` becomes `predicates(st)`: the gate's rows in table order. `exitProblems` asks `Gates[...]` for a T predicate and the new `storyProblems(st, rule, k)` (`free/story_gate.go`) for a story one. That function loads the record, calls `exitcheck.Check(rule, stage, group, snapshot)` and gives problem lines in the free gates' form: what is missing, then the way out.
- The return, the brief with the problems, the `gate_return` and `gate` rows and the collector's copy are the free request's own code.
- `left` treats a story problem as it treats a broken plan: a dead end. In live mode one question, in comparison and night the row `stopped` with the problems in its `why`. The free request's `debt` row goes on past a problem; here the next stage would read an empty section.
- `handCut` asks for a story: does the stage and group have any live row? None: the step is handed once more and no return is spent.
- `exit_check/check.go::Check` takes the rule and the group; `Result.owns` stays (stage and group equal). A new `Result.sees(row)` replaces `row.Group == r.Group` in `checkTrace`, `priorResults` and `coverage`: with a group, its rows and the rows of no group; with none, every row. Diagnostics stand in the return under "Seen, not owed".

Edges:
- Group A's row never pays group B's debt. Invariant: a group is closed by its own work.
- The record cannot be read: a problem naming `factory record load`, then a dead end. Invariant: a gate never passes on what it could not read.
- An empty marker beside live rows of the section stays a problem. Invariant: an empty outcome speaks for the whole section.
- At `tests` a dead end holds its own group; the others are handed first.

Tests, strongest first: a missing section gives one brief with its door, then a dead end in live mode, `stopped` in comparison, never the next stage; group 1 lacks a section while group 2 has it; an unreadable record; the report sees results of two groups; an empty step is handed again with no return spent; `TestGates` and the shipped T rows pass unchanged.

### N2. Rows only a tool writes: questions and exits

Files: `record/edit.go`, `record/history.go`, new `free/story_rows.go`.

- `record.AddTool(s, story, stage, group, batch)` is `Add` without the writer door, for `writer: tool` sections only. It has no command-line verb, so an executor cannot forge an answer. Rows get `by: factory`, `obtained_by: tool`. A live empty marker of that stage, group and section goes stale in the same locked step. Part P writes `runs` and `evidence` by the same function.
- `record/history.go::liveSet` keys the empty marker by stage and section. The group joins the key; otherwise "no automated tests" in group 1 refuses the tests of group 2.
- `questions`, with the names of the question file and its rows: `n`, `form` (`question`, `bug`, `stop`, `late`, `critical`), `blocks`, `text`, `holds` (refs:*), `options` (list). An answer is **a row of its own**: `answers` (ref:questions), `reply`, `option`, or `why` when it was carried. The question's row is never revised, because a revision makes the rows that rest on it stale. A question no live row answers is open.
- `exits`, with the names of the `gate` row: `problems` (list), `verdict` (enum `met`, `went_on`, `stopped`), `returns`, `rounds`, `critic` (enum `none`, `independent`, `not_independent`, `silent`), `text`.
- `mirror(rec)` adds what the record lacks: a row per question file, per answer, per carry. It runs at the end of `ask` and at the start of `next`, for a story only; a second run adds nothing. Replies pass `knowledge.Redacted` first. The `exits` row is written right after the `gate` row; the next `next` adds a missing one.
- An executor with nothing to ask writes the empty marker `no_questions`; the writer door allows it.

Edges: the record is busy when `ask` ends: the question file stands, one line says so, the next `next` adds the row (invariant: a question is never lost to bookkeeping). A late answer to an old question is written at the stage in flight (invariant: rows are only added).

Tests: an executor's `questions` row is refused while `AddTool` lands it; an empty marker in group 1 and rows in group 2 both stand; two mirrors add one row; a secret in a reply is masked; a finding that rests on the question stays live after the answer; a free request writes no record.

### N3. "The change could not be read"

`data/empty-outcomes.yaml` gains `{"kind": "change_unreadable", "section": "diff_hunks", "words": "the change could not be read"}`. An empty row holds no fields, so the reason stands in a finding with outcome `unavailable` and its attempts; C.1 checks that later. Test: the kind is taken, an unknown kind is refused.

### N4. The bug-or-not question holds no work

By the frame's Success (X2). Today `asked` closes every open question of an unattended request as carried, and `partition` never hands on a reply to a carried one.

- `factory free ask` gets a bare flag `--bug`, for a story only: "is this how it should be?" about something seen on the product. A free request refuses the flag, so nothing changes there. The file holds `"bug": true`; `Q` gets the field `Bug`.
- `partition` puts a `Bug` question in neither list: it parks nothing, is not carried, starts no answer turn. This holds in live and comparison; in night it is carried as any other.
- Every door the leader prints for a story names the open `--bug` questions word for word, with the `said` command and the words "nothing waits for this; go on".
- `said --question <n>` records the reply. It prints "goes into the next brief".
- `free/run.go::brief` appends `partAnswer` for each such reply that no `stage_start` row delivered yet, and the row's `answer` lists the number, so `consumed` works. It must not use `r.answers`: `hand` reads that as an answer turn and sends the brief to the old worker.
- Question and answer stand in the record, so the reds and the report read them there.
- The report's brief lists the ones without an answer under "asked, not answered". An answer that comes after the report was handed is kept and named in the end print, not taken in.

Edges: an ordinary question beside it in comparison is carried as today (invariant: comparison asks nothing else). A reply whose brief was cut goes out again, since `handCut` hands the same brief. Two replies to one question go together.

Tests: in comparison one ordinary and one `--bug` question: the first is carried, the next brief goes out at once; the reply stands in the brief after that, once; no reply: named at the report; a free request refuses the flag; the comparison tests of the free request stay unchanged.

## 3. Later nodes

### N5. Limits, reasons, red causes, the knowledge list

`data/gate-rules.yaml` gains three keys beside `rows`. `ReadGates(root)` in `pages_check/due.go` becomes the one reader; `ReadGateRules` returns its rows.

- `limits`: `returns_max` 2, `fix_rounds_max` 2, `follow_up_max` 2, for the story only. A missing value is a package defect.
- `reasons`: why an obligation has no result. `needs` names fields of `results`, which P holds:

| word | needs |
|---|---|
| `stand unavailable`, `source unavailable` | `attempts` |
| `no reliable expectation source`, `code not written yet`, `no tool for this surface` | `why` |
| `executed by agent, no evidence` | `why` |
| `person decided not to check` | `question`, an answered one |
| `not executable here` | `where` |
| `field absent from the response`, `step impossible in the product` | `why`, `question` |
| `other` | `why`, `attempts` |

- `red_causes`, the values of `reds.cause`: `product_bug` (needs `bug`), `test_error`, `case_or_expectation_error`, `expectation_stricter_than_requirement`, `environment`, `wrong_version`, `flaky`, `no_defect`, `mock_stale`, `other`. All need `root_cause`, which may say "not established: why".
- Otherwise: a word outside a list is kept as written, needs what `other` needs, and is shown as provisional under its own name. No reason counts as proven.
- **The knowledge list on the led road.** The leader knows it: the ids of the rows it put whole into the brief. They stand in the `stage_start` row as `knowledge` (S1), `[]` for none. S2.1 then also asks one finding per id (`about: knowledge:<id>`, an `outcome` with its `why`, `attempts` or `question`). A row without the field is unknown: the return hands the stage again, and that writes the list.

Tests: an unknown word with `why` and `attempts` is provisional, without them a problem; "person decided" citing an open question is a problem; an absent `knowledge` field is no pass, an empty one owes nothing.

### N6. The other predicates

Rows in the same form; `exit_check/story_rules.go` holds one map from predicate name to function. A row whose predicate has no function is refused by the reader, as today.

| row | predicate | what must be in the record | the door |
|---|---|---|---|
| G1.1 | S2.2 | each requirement has `text`, a live `source`, a `placement` (checked or not, and why) | complete the row |
| G1.2 | S2.3 | the understanding is newer (`seq`) than every source and requirement this stage wrote | revise the understanding |
| G2.1 | S2.4 | a run with evidence; with `no_runs`, a finding `unavailable` with attempts | start the product, or record the attempt |
| G3.1 | S2.5 | each requirement placed as checked has an expectation and a check with a `then` | add them, or change the placement |
| G3.2 | C.1 | each changed piece is named, or it could not be read and a finding says why | C |
| G4.1 | S2.6 | cases, tests and links agree both ways (`trace.go::gap`) | revise or withdraw |
| G4.2 | S2.7 | each obligation of the group has one live result with a run or evidence, or a reason with its needs | run it, record evidence, or give the reason |
| G4.3 | S2.8, `when: after_critic` | each live automated test has a probe finding (N9) | the critic once more, for those tests |
| G4.4 | P.1 | build and stand of each run; an unknown outcome is not green | P |
| G4.5 | C.2 | the real or substituted side and the answer's source | C |
| G5.1 | S2.9 | each red has a cause and a root cause; `product_bug` names a live bug; each suspicion handed over has an outcome | complete the row |
| G5.2 | C.3 | an expectation changed after a red has its ground | C |
| G6.1 | S2.10 | each obligation of every check has a result or a reason | give the reason |
| G6.2 | S2.11 | each late requirement is confirmed, withdrawn or shown as unconfirmed (N11) | withdraw what the person refused |
| G6.3 | D.1 | D | D |

With T1 to T5, G1 to G6, three critic rows and three stop rows the file holds 32 rows; the ceiling is 50 (FACTORY.md section 11).

- A problem about a row of an earlier stage belongs to the stage that is leaving; at the report it is met by naming it as not proven.
- Of these rows, a problem left after the last return is a dead end too, with `without` offered (N7).
- Code checks presence and links. Whether a reason is good or the list of changed pieces complete is the critic's and the person's.

Edges: an unrelated new row never reopens a met rule (invariant: a passed gate stays passed while its rows live); a story that starts at a later stage owes S2.5 for the requirements that stage wrote, and nothing of the skipped stage.

Tests: a table, rule by rule, met, problem, provisional; first S2.7 (evidence for one `then` does not close the other), S2.3, S2.11, S2.9.

### N7. Two returns, and going on without

- For a story the return is given while the stage and group have fewer than `returns_max` `gate_return` rows since their last `gate` row. The free request keeps `r.returned` and its one.
- The last return says so: meet the problems, give a reason, or ask the person what blocks.
- A story's dead end offers `retry`, `without`, `stop`. The `dead_end` row carries `"without": true`; `free.go::offeredAt` offers the word only then. With it the `exits` row says `went_on`, the next brief names what is missing, the report lists it. It is her decision about these problems, not a pass. Later questions are still asked.

Tests: the third failure is a dead end; `without` at a free request's dead end is refused as now; after it a later question still parks.

### N8. The critic

**The step.** With the gate met, the leader hands the critic's brief as a step: a `stage_start` row with `"critic": <round>`, the door `part_next_led`. If the leading agent does it itself, it says so with `next --alone` (S1), and the `exits` row reads `not_independent`.

**The brief** holds: the goal; the stage's craft pages with their `critic_criteria`; the commands that print the sections the stage left; the findings travelling to this stage; at `tests`, the group's checks of the approved plan. It says: you change nothing; quote the line; a defect is a finding with mark `open`; what you did not look at, your answers to the criteria and a strictness remark are notes; leave at least one note.

**Where it writes.** `findings`, with four new fields: `gate` (the critic row), `mark` (`open`, `fixed`, `not_taken`, `taken_failed`, `outside_control`, `travels`, `note`, `critical`), `probe`, `method`. Only a critic's step may write them, and only `findings` (S1: `record add` reads the step in flight). The executor's door: an ordinary finding.

**Rounds.**
- An `open` finding, with fewer than `fix_rounds_max` rounds spent: the findings go back by `sendBack`, the gate runs, a fresh critic reads the open findings and their rows only, and marks each `fixed`, `not_taken`, `taken_failed` or `outside_control`.
- `outside_control` travels at once; the rest open one more round while one is left, then travel.
- Travelling holds no gate and is no dead end (W-482XPQ). Later briefs name the findings about their rows; the executor fixes what it can; only a later critic, in the step it has anyway, sets `fixed`. The report lists the rest as left unfixed.
- A `note` opens no round and stands in the report under "not critiqued".
- Under an approved plan a fix changes no approved expectation; such a finding reaches the person unfixed (W-483XPQ, as FACTORY.md section 5 gives it).

Edges:
- No finding and no note: handed once more, then `critic: silent`, said at the stop and in the report, and the story goes on. Invariant: silence is never shown as approval.
- `change` at the stop starts the count anew. Invariant: only her word gives more rounds.
- A finding about a row that went stale is named to the next critic.

Tests, strongest first: an executor's `mark: fixed` is refused; a finding open after two rounds travels into the next brief, never a dead end; a note opens no round; the second read holds only open findings; a silent critic; group A's finding is not in group B's brief.

### N9. The probe breaks the test, not the product (A22)

In the tests critic's brief, per automated test, in this order: put the value a broken product would give in place of the product's answer; for a test on a double, change the double's answer; with neither, invert the check and say why; with nowhere to substitute, `impossible` and why. Never the expected value, the matcher or the message, and never a product file.

The critic works on a copy beside the original where the runner takes one, else in place, and restores the bytes. Each probe is a finding about the test: `probe` `failed`, `survived` or `impossible`; `method` `value`, `double`, `inversion` or `observed_red` (a red at the test's own check spares the probe). `survived` is an `open` finding. A timeout or a fault in setup is not a failed probe. `impossible` goes to the report as not proven and holds nothing.

Code: at the critic's hand the leader stores each live test file's sha256 in the `stage_start` row and compares at the return. A difference sends the critic back to restore; a second one is a dead end naming the file.

Tests: an unrestored test file; `survived` opens a round; S2.8 is met by each of the three words and by none otherwise.

### N10. The stops

**Data.** A stop is a gate row with `when: "stop"` and a field `steps`; the stage row's `stop` names it.

| row | stage | steps and words |
|---|---|---|
| G1.P | sources | `sources`: `agree`, `change`, `stop`; then `understanding`: `approve`, `always`, `change`, `partial`, `stop` |
| G3.P | plan | `approve`, `always`, `change`, `partial`, `intent`, `stop` |
| G5.P | reds | for each draft: `bug`, `not_bug`, `later` |

The text, with the price of each word, is an `assignments.yaml` row of kind `stop_question`, in the form of `changes_question`. The report has no stop while nothing goes outward (fork 2).

**Who asks.** The leader, in `gate`, as `changes` does it: `writeQuestion`, then `asked`. The file also holds `stop`, `step` and the sha256 of the document shown. All open questions of the stage park with it in one message; only G1.P comes as two (W-395JGZ). After a wait, `next` runs `gate` again; the stop's last answered question says whether the step is done.

**The path, extended once for both roads** (`free/ask.go`):
1. `Q.offers()` is true for a ban, a changes question and a stop. `wordsOnly` and `optionOffered` use it instead of each naming the kinds.
2. `saidQuestion` calls `opened.Add` only for a question with a glob. Today every option that reaches the call has one, so a free request sees no change.
3. `partition`: an option at a stop starts no answer turn, except `change`, `partial` and `not_bug`.
4. An offered word may repeat per item: `1:bug`, `2:not_bug`. `--option` takes a comma list, each number once; the question is open until every number has a word. N11 uses the same.

**Words at a stop** never pass it. They are kept, and `answerTurn`, the free request's own step, hands them to the stage's executor. It reads them as an option, edits, going back, a stop or a remark, does the edits, and leaves a finding about the question that says how it read them. Then the gate runs, the critic if rows changed, and the stop is asked again, with that reading as its first line: "You wrote ...; read as ...; choose a word". Words that seem to approve, stop or go back are thus confirmed by one question. After `follow_up_max` such turns no further turn starts; the stop stands and shows its words.

**The moves.**

| word | move |
|---|---|
| `agree` | the next step |
| `approve` | the stage is left; at G3.P `approved_plan_seq` is the record's `seq`; the live assumptions shown count as confirmed |
| `always` | as `approve`; the leader writes the knowledge row `stops_waived.<row>` with this answer as its source. Later stories show the document as "awaits your word" and go on |
| `change`, `partial` | an answer turn with her words; refused while there are none: "pass what to change first" |
| `intent` | back to `sources` (N13's walk); `approved_plan_seq` is cleared |
| `stop` | the request ends as `resume --choice stop` ends it |
| `bug`, `later` | the story goes on; `later` is an open question of the report |
| `not_bug` | one answer turn of the reds: withdraw the draft, write what she said as a requirement or an assumption |

No drafts: no stop. A manual pass with failed cases comes in the same message (W-396JGZ).

**Nobody to ask.** In comparison, in night and after `without` the stop is carried, `exits` says `went_on`, the report names it. `approved_plan_seq` stays empty.

Edges:
- A reply that is exactly one offered word counts as it (`offeredWord`).
- The document changed since it was shown: the stop is asked again and says why. Invariant: she approves what she was shown.
- A second word is refused: the first stands.

Tests, strongest first: "yes, go ahead" passes nothing, makes one turn, and the stop comes back; `change` without words is refused; `1:bug` of two drafts leaves it open; a changed document; comparison approves nothing; `opened.jsonl` is untouched by any stop. **`ask_test.go`, `changes_test.go` and `next_test.go`, unchanged, are the witness that a free request's questions behave as before; rows may be added, none changed.**

### N11. A late requirement (A3)

W-465JGZ: "точно не утверждать заново, но все новые требования должны быть подтверждены человеком".

- Late: the first row of its chain has a `seq` above `approved_plan_seq`, or, when that is empty, above the last `exits` row of `plan`. A reworded old requirement is not late.
- The stage that finds it writes it with `found_while` and goes on; the plan is neither reopened nor approved again. At `tests` and `reds` the same stage writes its expectation and check, and the next critic reads them. At `report` only the requirement is written; it stands as not proven (fork 3).
- With its gate met, the leader writes one question for all late requirements of the stage (`form: late`, per item `yes`, `no`, `later`). It holds no work: `partition` treats it as N4's question. Open ones come once more at the end, in the free request's list (`openList`).
- S2.11: `yes` is confirmed. `no` with a live row is a problem, whose door is to withdraw it. Everything else passes marked `unconfirmed: <why>` and is never counted as proven.
- An answer after the report that changes a status gives the report one answer turn.

Edges: comparison and night: every one is `unconfirmed`; a late requirement that changes the goal is a critical question (N13). Invariants: no second plan stop; none proven without her word.

Tests: one question and the next brief in the same step; `1:yes,2:no`: the second is a problem until withdrawn; no answer: `unconfirmed`; a reworded early one.

### N12. Work goes on while an answer is awaited (A28)

- Inside a stage: `part_ask` already says it. Between groups: a question or a dead end holds its own group; the leader hands the others first and says which waits. Between stages nothing runs ahead, except past questions that hold nothing.
- A question nothing rests on is a live `unknowns` row; at the end `openEntries` lists these for a story, as it lists `questions_open` for a free request.
- Asked again: `ask --follows <n>` names what is unsettled. After `follow_up_max` the next is refused and the stage ends as a dead end.
- A suspicion: `product` and `tests` may close a finding with outcome `handed` and a `why`. The reds' brief lists them, G5.1 owes each an outcome or a bug.
- A breach no test can show still becomes a bug draft: requirement, evidence, steps or why it cannot be repeated.

Edges: all groups wait: one message with all questions; an answer for group 1 while group 2 runs is kept until `next` (invariant: one worker per step); `handed` without `why` is a problem of the stage that wrote it.

Tests: group 1 waits, `next` hands group 2; both wait, one `waiting` row; the third follow-up; a handed finding with no outcome.

### N13. Back from the report, only for a critical error

By W-459HOU and W-462HOU, as FACTORY.md section 3 gives them. Critical: it changes the goal, the bounds or an expected behaviour, or makes the report's conclusion false.

- Whoever finds one at `report` writes it (`mark: critical`, or `ask --critical`), naming the rows. A mark reopens nothing.
- The leader asks one question: `reopen` the stage for these rows, or `leave`. In comparison and night it is `leave`, and the report calls it critical with stage, rows and ground.
- `reopen`: that stage is handed with the words and rows. Then the leader walks the later stages and runs each gate on the record as it stands; a stage with no problem is not handed again. The report always is.
- An error in the report's own text is fixed in its fix round. Everything else goes into the report.

Edges: a doubt whether it is critical is asked the same way; reopening `sources` ends in G1.P.

Tests: comparison reopens nothing and names it; `reopen` of `plan` hands plan, then only stages with problems, then the report; an ordinary finding reopens nothing.

## 4. Differs from the free request

| place | how it differs | reason |
|---|---|---|
| what a gate reads | the record, not the stage's own file | the story has one record between stages (provision 3) |
| one gate, several rows | `G4` is a family of rows | parts P, C and D own predicates, and they are built in portions; T gates follow the same rule with one row |
| a problem left after the return | a dead end, not a debt row | the next stage reads that section; the free request already does this for its plan |
| returns | two (later), not one | the frame, spine 4; the thin cut has one |
| `without` at a dead end | offered | a story has later stages to go on with; a free request's only dead end is a broken plan |
| critic | a step after the gate | the free request has its checker stages instead; F4 and spine 5 |
| questions | also rows of the record | later stages read them there; the files stay the first copy, written by the same code |
| `ask --bug` | holds no work, is not carried in comparison | the frame's Success; a free request's comparison mode is unchanged |
| non-blocking questions | from `unknowns`, not `questions_open` | a story stage has no file of its own; the list, its text and its end are the same |
| a stop | more kinds of offered words, and words per item | approval is the story's; path, file, `said`, park and answer turn are the same code |
| `exits` beside the `gate` row | a second row for the same event | the record must show which stages were left; field names are the same |

Same as the free request: `next`, `said`, `resume`, the modes and their words, `waiting`, `carried`, `dead_end`, `stopped`, the check of changed files, the cut step, the end list, redaction.

## 5. Readers of what changes

| changed | who reads it | effect |
|---|---|---|
| `data/gate-rules.yaml`, `pages_check/due.go` | `exit_check/check.go::loadRules`, `free/run.go::predicate`, `rows/package.go`, tests of `rows`, `exit_check`, `pages_check` | N1, N5; the orphan walk must know gate families and the `critic` and `stop` cells |
| the same | `forge/budgets.json` (`gate_rules`), `forge/mechanisms.json` | 32 rows under 50; the mechanism text is updated |
| `data/empty-outcomes.yaml` | `rows/schema.go`, `record` | no code change |
| `exit_check.Check` | `cmd/factory/exit_cli.go` | gets `--group` |
| `free/ask.go::Q` | `answers.go`, `brief.go`, `changes.go`, `free.go`, `next.go`, `onboard.go`, `run.go`, `save.go`, `state.go` | new fields are empty for a free request; `state.go` and `brief.go` print a stop's state |
| question files | `tools/dashboard` | not checked: the builder of N4 searches there first |

Search: `questionsOf\(|saidQuestion\(|unattended\(|\.wordsOnly\(|optionOffered\(|\.Options\b|deadEnd\(|ReadGateRules\(|gate-rules|empty-outcomes` over the branch's `.go`, `.py`, `.cmd`, `.json`; it stopped at its limit of 110 lines, so the list may be short. Markdown and YAML were not searched. The brief carried no readers list.

## 6. The answers a factory node owes

- **project differs:** a project's own words for reasons or causes are kept; `always` removes a stop, one cell of a stage row removes a critic; no automated tests: empty outcomes and manual evidence meet G4; no version control: C and P say what is unknown. At each limit the work is kept and the person can give more. File layout: n/a -- package-internal.
- **free agent:** not shown yet; the thin pass shows it. The part gives: no section silently empty, approval by a chosen word tied to the document shown, no late requirement counted as proven unasked. A free request gets nothing new and loses nothing, shown by its own tests.
- **harness:** no node names one. With no subagent the leading agent does the critic's step, and the record and the report say so.
- **owners of the checks:** S2.1 to S2.11: data (presence, xref). Critic rows: judgment, accepted by the next critic or the person. Stop rows: intent, the person.
- **RULES.md touched:** Refusals and doors; Contracts between code and roles (code reads offered words only, free words go to the asking stage's executor); Continuity between stages (an unknown is no pass; each required section has an empty outcome); One action, one way. The witness is the first test of each node.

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

Others may cite: the fields of `questions` and `exits` (N2); `record.AddTool`; the words of N5; the rows of N1 and N6; critic rows `G3.C`, `G4.C`, `G6.C`; stop rows `G1.P`, `G3.P`, `G5.P`.

- to S1: `exit` is one gate id, `G1` to `G6`; later `critic` G3.C, G4.C, G6.C at `plan`, `tests`, `report` and `stop` G1.P, G3.P, G5.P at `sources`, `plan`, `reds`.
- to S1: the leader's stage type must be what `gate`, `giveBack`, `sendBack`, `hand` and `asked` take, so that a story runs them unchanged; the other groups are handed before one parks.
- to S1: `factory record add` and `revise` take stage, group and writer from the step in flight. Today `Item.Group` is never set by `Add`, so no grouped row can exist. Thin.
- to S1: the fields of N2 in `data/record-schema.yaml`; `findings` gets `gate`, `mark`, `probe`, `method` and the outcome `handed`; `checkHeader` admits `approved_plan_seq`; `expectations` and `checks` optional at `tests` and `reds`.
- to S1: `knowledge: [<ids>]` in a story's `stage_start` row (N5); `next --alone` (N8).
- to S1: in `data/assignments.yaml` the line on `--bug` in the story's ask text; the critic and fix-round texts without launch words, with N8's marks and N9's order; `stop_question`; the story form of `part_dead_end`; slots for open `--bug` questions, travelling and handed findings.
- to S1: keep `factory exit check` as a command an executor may run before it ends: a problem found there costs a tool call, a return costs a brief.
- to P: `results` gets `why`, `attempts`, `question`, `where`; the text of P.1; the key `stops_waived` in `data/knowledge-keys.yaml`, taken only from the person's answer.
- to C: `reds.cause` takes N5's words; the texts of C.1, C.2, C.3; a field of `bugs` for "no test can show it".
- to C and S1: `record/fields.go::checkPath` takes only paths under the story's folder, so `tests.path` cannot name a test in the project. N9 needs the real path; the seams file says who widens it.
- to D: the report's parts for travelling findings, notes, reasons by word, unconfirmed requirements, stops not asked, `--bug` questions without an answer, a silent or not independent critic; the text of D.1; the operator's step of fork 1.
- craft pages, by one builder: `questions-to-person` -- a doubt "bug or not" in a story is asked with `--bug`; `test-code` -- N9's order, if the page lacks it. `critic_criteria`: no change.

## 8. Cost per story

Base: release 1.2.0's full request, 2314 s and 6.46 USD in one run, for about five steps: near 460 s and 1.3 USD a step. The free agent on LOCAL-1, derived from 1.1.0's average (5.59 USD, 2694 s) and the frame's 5.1 and 6.6 times: about 1.1 USD and 410 s. Five times that is about 5.5 USD and 2040 s for the whole story. All below is an estimate, not verified.

| what | adds |
|---|---|
| thin: gate, tool rows, `--bug` | no brief; a return, when a section is empty: about 150 s, 0.4 USD |
| second return | the same again, when it happens |
| critics: plan, two groups, report | 4 reads at half a step: about 900 s, 2.6 USD |
| fix round with its re-read | about 250 s, 0.7 USD each |
| stops | nothing when approved by a word; free words or `change`: one turn, about 150 s, 0.4 USD |
| late question; reopening | none in the usual story; a reopened stage costs its step |

**The critics alone take near half of the ceiling.** Proposal: after the thin pass switch them on one at a time, the tests' critic first, and keep each by what it caught. The switch is one cell of a stage row.

Savings: the executor's own `exit check`; all problems in one return; re-reads limited to open findings; no plan stage for a late requirement; no report stop while nothing goes outward; stages with no problem skipped on a reopening.

## 9. Forks

1. **Can her answer arrive in time?** In the thin pass nothing waits for a bug-or-not question, and a run may be one unbroken turn of the chat. If the operator cannot write between two steps, every answer comes after the report. (a) Never wait, as the frame says; try once before the runs whether a message reaches the chat between steps. (b) The leader ends its turn once, before the report, when such a question is open. Recommended: (a), and (b) only if the trial shows no message gets in. The draft runs on (a).
2. **Is there a stop at the report?** FACTORY.md section 4 places it before a write outward; F8 leaves such writes out. (a) No stop now; DELIVER adds it. (b) An approval at every report. Recommended: (a). FACTORY.md's flow picture shows the stop by default, so this may need the owner's word.
3. **Who plans the check of a late requirement?** The old card sends it to `plan`. (a) The stage that found it, read by the next critic. (b) The plan stage again, with its critic. Recommended: (a): a step cheaper, and W-465JGZ asks only for confirmation. Its price: a check written at `reds` is read by the report's critic only.
4. **What "two critic rounds" counts.** FACTORY.md section 11: two fix rounds, so up to three reads; the frame: two critic rounds. Recommended: two fix rounds. If two reads are meant, the value is 1 and nothing else changes.

Small choices closed here: an answer is a row of its own; the words and limits live in `gate-rules.yaml`, as this part has no other data file for them; one question with numbered items for bugs and late requirements; probes are findings, so no new section; the old option `prove_by_run` is `change` with words.

## 10. Not done, and the trail

- The owner's words were read as the frame, its reviews and FACTORY.md quote them; the registry search came back cut.
- No shell, nothing was run. The third review of the frame was not read; its X keys are taken from the frame.
- The token cap was passed while reading (271,056 of 250,000 by the hook's count), so the draft was not held against every old key of the five cards.

Contradictions met: those in forks 2 and 4.

Read whole: the frame v3 and v5, two reviews, both recons, FACTORY.md, RULES.md, both named reviews of 23.12.2026, the texts of the five cards, A13, A22, A33, A34; on main `free/ask.go`, `next.go`, `run.go`, `changes.go`; on the branch `exit_check`, `record` (`story`, `edit`, `fields`, `pause`, `storage`), `due.go`, the four story data files; the README of release 1.2.0. In part: `free/free.go`, `state.go`, `record/history.go`, `rows/rows.go`, main's `due.go`, `gates.go` and `gate-rules.yaml`, `assignments.yaml`, `craft-pages.yaml`, the design spec's section 1 and reasons.
