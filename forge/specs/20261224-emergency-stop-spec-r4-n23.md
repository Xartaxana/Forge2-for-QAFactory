# Emergency stop, phase 1, revision r4: nodes N2 and N3, the ceiling of one request

designer: draft t-10959XKW (24.12.2026), card L-589NRG, on main c6b645a. Brief: `forge/specs/20261224-emergency-stop-r4-brief.md`, part B.
Memory: emergency stop; ceiling -- not searched: `forge/tools/memory.py find` refuses, the memory folder is absent on this cloud host.

Replaces sections 4 and 5 of `forge/specs/20261223-emergency-stop-spec.md` (r3) whole, and the rows of its sections 7 and 8 for N2 and N3. Read r3 sections 1, 2, 6, 9, 10, 11, then this file; never r3 sections 3, 4, 5, 7, 8. "Digests": `forge/specs/recon/20261224-emergency-stop-readers-digests.md`; "probe": `forge/specs/recon/20261224-emergency-stop-repeat-next.md`. Item and test numbers of r3 are kept; new ones follow. Paths without a root are under `factory/tools/`. After the plan review `forge/specs/reviews/20261224-emergency-stop-r4-n23-review.md` (critic t-10961XKW, fit_with_fixes) its eleven findings are written in by the Lead.

## Dispatches

In the order Y, Z1, Z2; each compiles and passes its own tests alone. Y runs beside the builder of N1 (X) and writes nothing of X's; Z1 and Z2 are cut after X and Y stand.

| dispatch | owns |
|---|---|
| Y | `factory/data/free-stages.yaml`; `rows/rows.go`, `free_stages.go`, `free_stages_test.go`; `opened/opened.go`, `opened_test.go`; `forge/FACTORY.md` (section 11) |
| Z1 | new `free/ceiling.go`, `free/ceiling_test.go`; `free/free.go` (`Usage`, `subcommands`); `factory/data/assignments.yaml` (row `part_why_ceiling`); `rows/testdata/briefs/amend-rows.txt` (that name) |
| Z2 | the five files of Z1 again; `free/next.go`, `run.go`, `state.go`, `ask.go`, `state_test.go`; `factory/cmd/factory/project_test.go` (one line: in `TestStopHoldsEveryCommand` the lists of `free` gain the refused list `ceiling --set stages=50 --task <id>`, so the stop flag's walk holds the new verb; code review of N1, finding 3); `factory/START.md`; `factory/RULES.md` (one clause); `forge/FACTORY.md` (section 5); `forge/mechanisms.json` (row `factory/tools/free`) |

Z2 goes out as two dispatches in order, Z2a then Z2b (the Lead, 24.12.2026: Z1 took 225 code lines against its estimate of 95, so N3 whole is over one worker's ceiling; decided by the Lead, until the owner's word). **Z2a, the count and `status`:** N3 items 1 to 4 and 12; N2 test 1; tests 7, 8, 9, 15, 18, 19, 14 and row 13 as `status` shows it; files `free/ceiling.go`, `ceiling_test.go`, `free.go` (`status` alone), `state.go` (`timing` and the one variable of item 4), `state_test.go`. The line of one counter (line 8 or 6 of `part_why_ceiling`) is built by one function, which Z2b's question and four-fifths line call. **Z2b, the stop, the answer and the line:** N3 items 5 to 11, the [Z2] clause of N2 item 3 (with `--task`, `ceilingSet` prints line 9 and then calls `sayCeilings`, which prints what is spent and the notes; without `--task`, as today: the notes are never said twice), the texts of N3, N2 test 10, tests 1, 2, 17, 4, 12, 5, 3, 6, 10, 16, 11 and the hand-out of row 13 (no stop); every other file of the row Z2 above.

`free.go::status` is written by X, then by Z2a. The CI job `go-dead` (`forge/tools/go_checks.py`) is red after Y alone: `rows.Ceilings` has no caller in the program until Z1 (fork F6, ruled: the three land from one branch).

## Node N2: the numbers and the person's word

1. **[Y] One decode, two readers.** Today `rows.go::table[T any](r *os.Root, name string) ([]T, error)` decodes into an inline struct of `schema` and `rows`; an unknown key is refused one call down, by `local/json.go::DecodeJSON` (`DisallowUnknownFields`).
   - `rows.go` is split: `func read(r *os.Root, name string, into any) error` holds the `local.PackageData` call and its two error texts; `func whole(name, schema string, rows int) error` holds the third (`wrong schema or missing rows`). `table` calls both and keeps its struct, so `assignments` still refuses the key `ceilings`.
   - `free_stages.go`: `type freeFile struct` (`schema`, `rows []freeRow`, `ceilings []ceilingRow`) and `func freeData(r *os.Root) (freeFile, error)` = `read`, then `whole`: the one decode of the file, called by `FreeStages` and `Ceilings`. `FreeStages` keeps every error word.
2. **[Y] The list.** `func Ceilings(r *os.Root) ([]Ceiling, error)`; `type Ceiling struct { Name, Counter, Label, Unit string; Max, GapMax int }`; the data is r3 section 2, after `rows`. `ceilingRow` holds `max` and `gap_max` as `any`, so a wrong type is named by `Ceilings` and does not fail the whole file. Refused, `free-stages.yaml (W-608LOQ): ceiling <n> (<name>): <why>`:
   - `name` or `counter` no `identifier`, or `name` repeated; `label` blank; `unit` neither `seconds` nor `count`;
   - `max` absent or no `CeilingNumber`; `gap_max` absent on a `seconds` row, present on a `count` row, or no `CeilingNumber`.

   An absent or empty list: `free-stages.yaml (W-608LOQ): no ceilings, so nothing stops a request that runs away`. `FreeStages` does not judge the list.
   `func CeilingNumber(v any) (int, bool)` is the one range check: a `float64`, whole, 1 to 1000000000 (`CeilingMax`); the package rows, the words and the command call it.
3. **[Z1] The command** `factory free ceiling --set <name>=<n|default> [--task <id>]`: a row `ceiling` of `subcommands` (`task` and `set` take a value; `set` is needed; `run` is `ceilingSet` in `ceiling.go`); `Usage` gains `| free ceiling --set <name>=<n|default> [--task <id>]`. One name per call, cut at the first `=`.
   - The name must be a row of the package, else `free: no ceiling is named <the name, quoted>; the names: work_s, stages` (from the table).
   - `n` is decimal digits alone and a `CeilingNumber`, or the word `default`. No `=`, `0`, a sign, a fraction, another word, an empty value, a larger number: `free: a ceiling is a whole number from 1 to 1000000000, or the word default`. Both checks run before anything is written.
   - With `--task`: `lookup`, `readRows`, `state.go::refuseRunnerLed`, `appendRow` of `{"kind":"ceiling","name":...,"max":<n or "default">}`. `refuseRunnerLed` refuses by the shape of the rows (a last state row `running`, or a last `stage_start` with no `brief`, on a request that has not ended), not by a version value, in the words of `part_old_runner`. An ended request is refused by `mayWrite` inside `appendRow`.
   - Without it: the same object with `at` (RFC 3339, UTC) as a line of `ceilings.jsonl`, by `s.Append` under `s.Locked`, as `opened.go::Add` does.
   - It prints the ceiling that now holds and whose it is (line 9), then the notes of item 5; with `--task`, **[Z2]** also what is spent (N3 item 12). `goOn` is not called.
4. **[Y] The line reader.** `opened.go::Read` is split; the new exported helper is called by `Read` and by `ceiling.go`:
   `func Lines(s local.Store, name string, take func(line []byte) bool) (skipped int, err error)`: `ReadBounded(name, Max)`; a missing file is no line and no error; a byte-order mark dropped, CRLF taken, a blank line stepped over; `take` says whether it could use the line, `skipped` counts those it could not, a torn last line among them. `Read` returns what it returns today.
5. **[Z1] The one reader of the words.** `func words(rs []Row, table []rows.Ceiling) (said map[string]int, skipped int)`: the last word for a name decides, `default` deletes the name. A `ceiling` row is skipped (counted) when its name is no row of the package or its `max` is neither a `CeilingNumber` nor `default`. From a request it is given the rows of kind `ceiling` alone, so the record's own rows are never counted; from the project the objects `opened.Lines` hands on, where a line that is no object or of another `kind` is skipped.
   `func ceilings(s local.Store, items []rows.Assignment, rec Record, rs []Row) (list []held, notes []string, err error)` joins them: `type held struct { rows.Ceiling; whose int }`, `Max` replaced by the word that holds: the request's, the project's, the package row. An empty `rec.ID` means no request. `err` is a package defect alone.
   A skipped word never lowers or lifts anything. A place with skipped lines gives one note (line 10); a project file that cannot be read (a folder, over `opened.Max`, no rights) holds nothing and gives one note with its cause (line 11, `local.Cause`). Notes are printed by `free ceiling` [Z1], by `free status --task` and beside the next hand-out [Z2].
6. **[Z1]** The project's word is read at every hand-out, so it holds for a request already open. A word below what is spent is legal: the next hand-out stops with the question. At a ceiling stop a word is taken; the stop still stands.

### Texts of N2

**[Z1]** Row `part_why_ceiling`, stage null, written whole by Z1 (it uses lines 0 to 2 and 9 to 11, Z2 the rest). Its shape is that of `part_ask`, `part_ask_list`, `part_open_request`, `part_remind`; the last one, quoted: `"kind": "part_remind", "stage": null, "text": "...", "lines": ["Other requests not finished, cut or led in another chat: %(n)s; factory free status with no --task shows them."]`. Read by `ask.go::linesRow` with named constants, as `entry.go::openLines`; `lines` are one-line and not blank (`assignments.go::validatedAssignment`).

`text`: `it reached its ceiling (%(names)s). Spent: %(spent)s. Counted from %(since)s. Done so far: %(done)s`

| n | line |
|---|---|
| 0 | `the factory's default` |
| 1 | `the person's word for this project` |
| 2 | `the person's word for this request` |
| 3 | `the start of the request` |
| 4 | `the last go_on` |
| 5 | `no step yet` |
| 6 | `%(label)s: not counted: %(why)s` |
| 7 | `the record holds no time` |
| 8 | `%(label)s: %(used)s of %(max)s (%(whose)s)` |
| 9 | `%(label)s: at most %(max)s (%(whose)s)` |
| 10 | `free: %(n)s ceiling line(s) in %(place)s cannot be read and hold nothing` |
| 11 | `free: %(place)s cannot be read (%(why)s) and holds nothing` |
| 12 | `this version has no code for the counter %(counter)s` |
| 13 | `The time counts the factory's work between its own records: the time it waited for your answer is not counted, and one pause between two records counts for at most %(gap)s.` |

`place` is `.light-factory/ceilings.jsonl` or `<rec.Rel>/stages.jsonl`. Seconds are shown as a Go duration (`5h35m0s`), a count as digits.

**[Y]** `forge/FACTORY.md` section 11, two rows after the one of `questions_max` (in Russian, as the document is):
```text
| Потолок одного запроса | 20100 с работы и 110 шагов; у потолка запрос останавливается и спрашивает вас; один промежуток между записями считается не больше чем за 14400 с (W-708NRG) | `factory/data/free-stages.yaml`, список `ceilings` |
| Ваше число вместо потолка | `factory free ceiling --set <имя>=<число или default>`, для одного запроса с `--task <номер>` | `.light-factory/ceilings.jsonl` или `stages.jsonl` запроса |
```

### Tests of N2, strongest first within a dispatch

| # | by | input | expected |
|---|---|---|---|
| 5 | Y | `free_stages_test.go`: `max` absent, `0`, `-1`, `"5"`, `1.5`, over; a repeated name; a blank label; another unit; no list | `Ceilings` refuses naming the row (no list: its own words); `FreeStages` reads every one of these files |
| 11 | Y | `work_s` with no `gap_max`, with `0`; a `count` row with one | refused naming the row |
| 12 | Y | the key `ceilings` in `assignments.yaml`; an unknown key in `free-stages.yaml` | both refused |
| 13 | Y | `opened_test.go`: `Lines` over a missing file; a byte-order mark with CRLF; a torn last line; a folder; over `Max` | no line; both lines taken; one skipped; error; error; the tests of `Read` stay green |
| 14 | Y | the shipped file | `work_s` 20100 with 14400, `stages` 110 |
| 2 | Z1 | no word; project 50; request 30; request `default`; project `default` | 110, 50, 30, 50, 110, each with whose word |
| 3 | Z1 | `--set stages=` with `0`, `-1`, `1.5`, `ten`, empty, `1000000001`; `stages`; `nope=5`; with and without `--task`; then `=1` and `=1000000000` | refused, no file, no row; `nope=5` names the real names; the two bounds are kept |
| 6 | Z1 | `ceilings.jsonl`: a good row, then a torn line, `"max":0`, an unknown name, another kind (the stronger order: a line that cannot be used never takes a good word back; code review of N2, finding 1); the same with no good row; a folder; over the bound | the good row holds; else the default; one note each, with the count |
| 7 | Z1 | `--task` of an ended request; of one whose `stage_start` has no `brief`; of one whose last state row is `running` | `has ended`; the words of `part_old_runner` twice; no row |
| 9 | Z1 | merged into row 2 (code review of N2, finding 4): a request always has a `start` row, and row 2 compares the whole print | |
| 4 | Z1 | merged into row 3 | |
| 8 | Z1 | dropped: row 13 proves the mark and CRLF in the shared `Lines`, row 6 that `ceiling.go` reads through it | |
| 1 | Z2 | the shipped table: every `counter` is a key of `ceiling.go::counters` | held by N3 row 19, which prints the shipped table whole (code review of the count, finding 5) |
| 10 | Z2 | `--set stages=500 --task` at a ceiling stop | the row is written; after `go_on` 500 holds |

`estimate:` Y 65, Z1 95 new nonblank code lines (r3: 100 for both; added: the notes, the shared range check).

## Node N3: the count, the question, the line (all Z2)

Where: `ceiling.go` (`counters`, `(*runner).ceiling`, `pastCeilings`, `deadChoices`, `doneSteps`); `next.go::hand`, `::lead`, `::agentLed`; `run.go::deadEnd`, `::planLeft`; `state.go::refusal`, `::mayWrite`, `::lastState`, `::timing`; `free.go::Usage` (`--choice <retry|without|go_on|stop>`), `::offeredAt`, `::resume`, `::status`; `ask.go::saidQuestion`, `::saidNext`, `::askingStage`.

### The count

1. `var counters = map[string]func(counted) (used int, why string)`, by a row's `counter`; `type counted struct { rs []Row; from int; now time.Time; row rows.Ceiling; lines []string }` (`lines` are those of `part_why_ceiling`, read once by the caller: code review of the count, finding 4). `why` not empty means "not counted, because": shown with its words, never compared. A `counter` the map does not hold gives line 12.
   **The portion** starts at `from`: the later of the last `start` row and the last `resumed` row whose `choice` is `go_on`; with neither, 0. The other choices of a `resumed` row, `retry` (`free.go::answerAt`), `without` (`answerAt`, `closeList`) and `answered` (`ask.go::endWaiting`), start none.
2. `stage_starts`: the `stage_start` rows of the portion. A cut hand-out, a return, a checker's later page and an answer turn each write one, so each counts.
3. `work_seconds`. State rows are the kinds of `stateKinds` (`journal.StateKinds`: `running`, `done`, `dead_end`, `stopped`, `resumed`, `waiting`). Every other kind (`start`, `stage_start`, `gate`, `gate_return`, `ceiling`, `debt`, `carried`, `unattended`, `save_note`, `knowledge_*`, `doubted`, `saved`, and any this version does not know) is a point in time and changes no state.
   - The factory rests while the last state row is `waiting`, `dead_end`, `done` or `stopped`; else (none, `running`, `resumed`) it works. A state holds from its row on.
   - The sum runs over neighbouring rows of the portion with a readable time (`state.go::at`), plus from the last such row to `now`. An interval counts only when the factory works at its start and no untimed row inside it says it rests. An ended request so counts to its last row.
   - A negative interval counts 0; one over `gap_max` counts `gap_max` (r3 F3): a night, a closed chat, the time under the stop flag is one gap.
   - An untimed row is stepped over as a point; its state still counts. No row with a time: `why` is line 7.
   - Summed in whole nanoseconds (`time.Duration`; a sum of float seconds read 99 for exactly 100: code review of the count, finding 1), cut to whole seconds, at most 1000000000.
4. `state.go::timing` adds the time after `waiting` rows alone. The set {`waiting`, `dead_end`} becomes one variable read by `timing` and by item 3; "unknown" on a step back or a missing time stays. The end print then shows the wait at an answered dead end (the named exception of r3 section 1).

### The stop

5. `next.go::hand` is the one writer of briefs and of `stage_start`. Right after its `readRows`, before the brief is written, it calls `func (r *runner) ceiling(rs []Row, st rows.FreeStage) (say string, err error)`:
   - while the portion holds no `stage_start`, nothing is compared; `say` is the notes of N2 item 5;
   - a counter with `used >= max`: `deadEnd` (item 6), whose `errStop` is the `err`; `hand` returns it: no brief file, no `stage_start`; the notes are not printed on a stop, `free status --task` shows them;
   - else `say` is the notes, then the line of item 11; `hand` appends it to `door`, last.

   The choice between `part_next_led` and `part_next_same` already stands in `next.go::door`: nothing moves. `hand` is at about 12 of the 15 of `go_cognitive` (`forge/budgets.json`) and gains one: an estimate; CI counts, no builder does.
   On a hand-out `hand` returns `errHanded`. All five callers return its error unchanged, so none gets a branch for `errStop`. What stands when a ceiling is met:

   | caller | stands |
   |---|---|
   | `handOut` (from `stage`) | the `gate`, `doubted` and debt rows before it |
   | `sendBack` (from `giveBack`) | the `gate_return` row and the collector's file; `run.go::returnKept` keeps them single |
   | `handCut` (from `gateHanded`) | nothing new, no `cut` row |
   | `handPage` (from `gateHanded`) | the replies so far |
   | `ask.go::answerTurn` (from `asked`) | the answer files; no `stage_start` carries their numbers, so `partition` still finds them pending |

   All run inside `runner.lead`, called by `next` alone. `next` treats `errStop` as today: it reads the rows again and prints `view`: `state: dead_end` and the question whole (comparison: `state: stopped` and `why it stopped: ...`); exit 0.
   **`free said` never meets a ceiling**: `saidQuestion` writes the answer (`saidWrite`) and prints the way on; it calls neither `answerTurn` nor `hand`. The next `free next` hands the answer turn, so the answer is on disk before any ceiling is looked at, and is delivered after `go_on`. `--choice stop` at the list (`closeList`) calls `next`, but `listClosed` lets that stage hand nothing out.
6. `run.go::deadEnd` stays the one writer of `dead_end`: `func deadEnd(s local.Store, rec Record, st rows.FreeStage, why string, as deadAsk) error`; `type deadAsk struct { kind string; slots map[string]string; reached []string }`. `planLeft` passes `deadAsk{kind: "part_dead_end"}` (the name `asking` is taken by `ask_test.go`). Its four slots (`step`, `why`, `task`, `task_id`) stay, `slots` is added to them. With `reached`, the row written gains `"ceiling": reached`. Today it stops whenever `modeOf(rs) != "live"`; with `reached` it stops only in `comparison`:

   | mode of the `start` row | ordinary dead end | ceiling |
   |---|---|---|
   | `live` | question | question |
   | `comparison` | `stopped` | `stopped`, the same `why` |
   | `night` | `stopped` | question; it waits for the morning (r3 F1) |
   | none (`modeOf` gives "") or unknown | `stopped` | question: no work is lost |

7. The `why` is `part_why_ceiling`: `names` the labels at their maximum (`names` and `done` are joined by `, `); `spent` every counter by line 8 or 6, joined by `; `; `since` line 3 or 4; `done` from `doneSteps`: the labels of the stages with a `gate` row over the whole record, in order, each stage and group once, a checker with its number (`checking 1`); not a `gate` row whose stage then stood at an ordinary dead end before a new `stage_start`; none: line 5.
8. **The answer.** `deadChoices(row Row) []string`: `go_on, stop` for a row that holds the key `ceiling`, else `retry, stop`. Read by:
   - `offeredAt`, case `dead_end`. `retry` or `without` at a ceiling, and `go_on` at an ordinary dead end, at a wait or while running, get today's refusals; no row.
   - `refusal(row Row, id string) error`: it took the word; `agentLed`, `mayWrite`, `resume` pass the last state row, from a new helper `stateRow(rs) Row` that `lastState` reads too. An ordinary dead end keeps its words. A ceiling: `free: the request reached its ceiling and waits for the person's choice; the question: factory free status --task <id>; answer it: factory free resume --task <id> --choice <go_on|stop>`.
   - `ask.go::saidNext`, which holds the dead-end line (not `saidQuestion`): it takes the state row in place of the word. An ordinary dead end keeps its line; at a ceiling the line is `recorded; the request stands at its ceiling and waits for the person's choice: factory free status --task <id> shows the question; the stage gets these words after go_on` (no ready `--choice`: the choice is the person's). No branch is added in `saidQuestion`.
   - `ask.go::askingStage`: at a `dead_end` row that holds `ceiling` it returns `refusal(row, id)`; every other state keeps its words. A ceiling at a cut hand-out stops with a step in flight, whose worker may be alive and ask; today's words would send it to `free start`.

   `go_on` writes `resumed` with `"choice":"go_on"` through the present `answerAt`; `part_led_continue` follows. `stop` is the present ending.
9. **The same place.** The first act of `lead` is `rs = pastCeilings(rs)`: a copy without each `dead_end` row that holds `ceiling` and each `resumed` row with `go_on`; the file is untouched. `lead` then takes the step it was about to take:

   | the step the ceiling met | the rows show | handed after `go_on` |
   |---|---|---|
   | a first hand-out | a `gate` with no later `stage_start` | that stage or group |
   | a cut hand-out (`handCut`, W-732IMT) | the step in flight, not `cut`, no record file | the step once more with `cut: true`; its return is unspent |
   | the return after it | the step in flight with `cut: true`, its `gate_return` | the return, no second `gate_return` |
   | a checker's next page | the page in flight with its reply | the next page |
   | an answer turn | `waiting`, `resumed` `answered`, the answer pending | the answer turn |
   | the launch a `retry` gave | the ordinary `dead_end`, its `resumed` `retry` | that stage, `r.once` still armed |

   A cut hand-out right after `go_on` is the portion's first brief and is not compared; the return after it may be. A record file written while the request stood at the ceiling is gated, and the step is not handed again. Without the filter a ceiling right after a `retry` hides that retry.
10. Nothing done is redone: the `gate` row, `doubted`, `saved`, `returnKept` and `consumed` already see to it. By the probe one silent stage costs up to three counted steps.

### The line, `status`, the cost page

11. When a counter has `used >= max - max/5` and none is at its maximum, `say` holds `part_ceiling_near` with those counters (line 8, joined by `; `), at every hand-out from then on; in the leading agent's print, never in the brief file. `used` is what was spent before the brief being handed.
12. `free.go::status` with `--task`: after all it prints today (`view`, `openedNote`), one line per counter, `ceiling: ` and line 8 or 6, then the notes. Not for a request `runnerLed` names; an ended one is included. Not in `view`, so no end print changes. `status` with no `--task` prints none. What part A prints comes first and is its own. It writes nothing.
13. **Not written in this track (the Lead, until the owner's word): L-641XKW.** `dashboard/factory.go::overruled` reads a ceiling stop between checker 1 and checker 2 as a stop of the same stage before a new hand-out and drops checker 1's gap from the Factory page. The dashboard is outside this track and its files are held by another session: Z2 writes nothing under `dashboard/` and says this limit in its hand-back. No row shape of `free` avoids it (`stopStage` falls back to the stage handed last).

### Texts of N3

`assignments.yaml`, stage null, no `lines`; both names go into `amend-rows.txt`. `part_ceiling_near`: `Ceiling of this request, spent so far: %(spent)s.` and a line end. `part_ceiling_end`:
```text
The request stopped before the step "%(step)s" and waits for your choice. Why: %(why)s.
%(time)s(go_on) Go on from the same place; nothing done is done again. The factory: up to the same amount once more before it asks again, and its cost. You: nothing more. The result: as planned.
(stop) End the request here. The factory: nothing more. You: the record %(task)s and the debts below. The result: only what is done so far.
To change the number itself, say so in your own words; a new number does not lift this stop, so answer go_on after it.
Answer with one word: go_on or stop.
For the agent only: factory free resume --task %(task_id)s --choice <the word>. The choice is the person's: never answer it yourself and change no ceiling yourself; when nobody answers, end your turn. A new number in the person's own words: factory free ceiling --task %(task_id)s --set <name>=<n>, <name> one of %(names)s.
```
`time` is line 13 and a line end, with the largest `gap_max` of the `seconds` rows; empty when the table has none. `names` are the table's names. No number of `free-stages.yaml` is written into a text.

**Who tells the agent to end its turn.** `assignments.yaml` has no `common`. The rule stands in `factory/data/craft-pages.yaml`, `common.command_text`, the step "When a print shows a question for the person": end your turn with it word for word, leave out the lines that begin `For the agent only:`, run that line's command with the one offered word their reply names, "never choose for them". It covers this question; it does not change; no fork.

`factory/START.md`, "Work on one request", after part A's item: "- A request has a ceiling of work time and of steps handed out; each time it reaches one it stops before the next step and asks the person whether to go on. `factory free status --task <id>` shows what is spent and the numbers that hold. The time is counted without the wait for the person's answer, and one long pause counts only in part. The person can set other numbers: `factory free ceiling --set stages=<n>` for the project, with `--task <id>` for one request; `work_s` is the time in seconds; `default` returns to the package's number. Run it only on the person's words."

`factory/RULES.md`, Refusals and doors, after `at a dead end in comparison or night: stopped, named -- no question, the debts named in the report`: ` (a ceiling stop in night keeps its question and waits for the person's word)`. Nothing else.

`forge/FACTORY.md`, section 5, in Russian. One item after the item "**Тупик**": `- **Потолок.** Когда запрос потратил своё время работы или число шагов, он останавливается перед следующим шагом и спрашивает: «дальше / стоп». «Дальше» продолжает с того же места, и счёт начинается заново. Числа в разделе 11.` One row after the row "Тупик" in the table of modes: `| Потолок запроса | Вопрос человеку | Не спрашивают: остановлено и названо | Вопрос сохранён и ждёт утра |`.

`forge/mechanisms.json`, row `factory/tools/free`, end of `protects`: `; a request at its ceiling of work time or steps stops before the next hand-out with one question`. Row `factory/data/free-stages.yaml`, end of `protects`: `; the list ceilings holds the default ceiling of one request (work time with its gap cap, steps handed out), read by rows.Ceilings from the same one decode (L-589NRG)`, and its `origin` gains `; ceilings card L-589NRG` (snag of builder t-10963XKW).

### Tests of N3, strongest first

`ceiling_test.go` unless named. Helpers as they stand: `stub_test.go::host(t, mode)` (`happy` is `testdata/stub/happy.json`), `::turn`, `::walk`, `::reply`; `run_test.go::say`, `::setup`, `::staged`, `::launches`; `ask_test.go::saidQ`; `next_test.go::handedOnly`. Rows 7, 8, 9, 15 call the counter with `counted.now` set. Rows 3, 6 and 10 go through `next`: the test appends a point row (`{"kind":"point","at":...}`) whose `at` is the wanted number of seconds after the first row of the portion and ahead of the real clock; what follows is negative and counts 0, so the sum is exact.

| # | input | expected |
|---|---|---|
| 1 | the walk of `happy` with `stages=2` and `go_on` at each stop, beside the same walk with no word | the same stages and attempts in the run log, `done`; one `saved`, one `doubted` |
| 2 | `stages=2`: hand-outs 1, 2, 3 | two briefs; the third writes no brief, no `stage_start`, one `dead_end` with `ceiling`; the question printed whole, with `Done so far: planning, doing the work` |
| 17 | `handedOnly(t, "free_plan", 0, 0)`, a stage that leaves no file, `stages=1`: `next`, `go_on`, `next`, `next`, `go_on`, `next` | the ceiling, no `cut` row; the hand-out with `cut: true`; one `gate_return` and the ceiling; the return, still one `gate_return` |
| 4 | the stop on a checker's page 2, on an answer turn, right after a `retry`; stubs `pages3` (three pages), `question` (answer turn), `planbad` (`retry`) | after `go_on` exactly that hand-out, the answer in its brief; the retried planner's next failure has the words of `part_why_retry`; the question after `retry` says `Done so far: no step yet` |
| 12 | mode `comparison`; `night`; no `start` row; an unknown mode | `stopped` with `ceiling` and `why`; the others one `dead_end`, no `stopped`, and `go_on` hands the next brief. An ordinary dead end in `night` still ends `stopped` |
| 5 | `stop` at the ceiling; `retry` and `without` there; `go_on` at an ordinary dead end, at `waiting`, while running | ended by the present road; the others refused naming what is offered, no row |
| 3 | `work_s=100`, a `stage_start` in the portion: 99 s, 100 s, 101 s | handed, stopped, stopped |
| 15 | two rows 14399 s, 14400 s, 14401 s, 8 h apart; two gaps of 5 h; `work_s=7200` and one gap of 8 h | 14399, 14400, 14400, 14400; 28800, stops; 14400, stops |
| 7 | work 60 s, `waiting` 5000 s, `resumed`, work 60 s; the same with `dead_end`; now inside an open `waiting` | 120; 120; the wait not counted |
| 18 | five `stage_start` rows with a `resumed` of `answered`, `without`, `retry` between them; of `go_on` | 5 each; only those after `go_on` |
| 20 | dropped: L-641XKW (item 13) | |
| 6 | 3 of 5, 4 of 5 (steps); 79 of 100, 80 of 100 (seconds) | no line, one, no line, one; without it the print is byte-equal to today's |
| 9 | an untimed row between two others; an untimed `waiting`, then 5000 s; the same with an untimed `resumed` after it; no time in any row; a row of an unknown kind | stepped over; 0; 0; "not counted", steps still hold; a point in time, the state kept |
| 10 | a project word of 1 on a request that has spent 5; `work_s=1` and `go_on`, a point row 2 s after `go_on` standing before the second `next` | the next hand-out asks; one brief is handed, then it asks again |
| 13 | a record with no time in any row (`why`, as in row 9), and the test's own `free-stages.yaml` with a row whose `counter` no code knows; nothing is put into `counters` (tests run in parallel) | both shown as not counted with the reason; no stop |
| 16 | after a ceiling stop: `free next`; `free status`; `free said --question`; `free ask` | one refusal naming `free status` and `go_on\|stop`; the question whole; the answer kept and the line naming `go_on` with no `--choice`; refused with the ceiling words, no question file |
| 8 | a step back of 1 h between two rows; now before the last row | 0 for that interval |
| 11 | both counters at their maximum | one question, both named |
| 19 | `free status` of a running, of an ended request, of one version 1.0.0 led | two `ceiling:` lines last, no byte written; none for the third |
| 14 | `state_test.go`: `timing` over a `dead_end` answered after 30 s; over one not answered | 30 s; 0 s |

Stay green unedited: `next_test.go::TestRunnerLedRequestOnlyStops` (wants `--choice <retry|stop>`), `::TestNextReturnsOnceThenDeadEndsDebtsAndDrops`, `::TestCutStepIsHandedOnceMore`, `run_test.go::TestResumeRefusalsAndStop`, `::TestStopAtEveryState`, `state_test.go::TestTimingUnknown`.

**Limits, said in the hand-back.** (1) One stretch counts for at most 4 hours, so a single stage that hangs is not stopped by time; the second long stretch is (2 x 14400 > 20100). (2) A loop that hands out briefs is stopped at 110 steps, by one measured request about [private] tokens, an estimate, until phase 2. (3) A loop of calls that hands nothing out is finite (probe, conclusion (a), all six stages). (4) A loop that starts NEW requests gets a fresh ceiling each time: `free start` starts nothing while a readable request is open (`entry.go::openOthers`, `free.go::startLocked`), but `--new` passes that door and the agent can type it; only the stop flag holds such a loop. (5) A ceiling in a multi-page checker, after `retry` and in `night` was read in code, not probed: tests 4 and 12 are the first run.

`estimate:` 163 new nonblank code lines (r3: 155; added: the time line, the unknown counter).

## Readers

Counts are the Lead's, outside the owns (brief, Facts measured).

| file | readers | answer |
|---|---|---|
| `free/free.go` | 1, `knowledge/knowledge.go` | unchanged: names a door of `ask` |
| `free/next.go`, `state.go`, `ask.go` | 0 | the callers of `refusal` (three) and `saidNext` (one) are in Z2 |
| `free/run.go` | 3: `free/gates.go`, `free/onboard_test.go`, archive | unchanged: `deadEnd(` stands in `run.go` alone |
| `rows/free_stages.go`; `rows/rows.go` | 0; 1, archive | `free/brief.go::freeTable`, `free/gates_test.go`, `rows/walk_check_test.go` call `FreeStages`: same signature and words |
| `opened/opened.go` | 0 | `free.go::openedNote`, `changes.go::standing` call `Read`: same |
| `free-stages.yaml` | 4: `free/onboard_test.go`, `free/run_test.go`, `rows/free_stages_test.go`, `rows/walk_check_test.go`; my Grep adds `rows/walk_test.go` and the callers above | `rows/package.go` is gone. The tests that edit its text replace words of `rows` that the list does not hold: they stay; `free_stages_test.go` changes in Y |
| `assignments.yaml`; `amend-rows.txt` | 11; 2 (`rows/brief_test.go`, archive) | three rows added, none changed; `TestPartRows` needs the names in `amend-rows.txt`; `golden.json` holds none |
| `START.md` | 57 | one item added; `verbs_test.go` reads verbs, `free` is shipped; a red size ratchet is reported, not edited |
| `RULES.md` | 242, by rule key | Grep of the clause's words over the reader roots: 1 hit, itself. A mechanism path (`dispatch.py::MECHANISM`): the commit carries the axis lines |
| `forge/mechanisms.json`; `forge/FACTORY.md` | 54; 46 | one text grows, after X's row; rows added, none changed |

**Readers of `stages.jsonl` outside `free`** (Grep `StageRows|StateKinds|RowsFile|stages\.jsonl` over `factory`), against the kind `ceiling`, the field `ceiling`, the choice `go_on`:

| reader | answer |
|---|---|
| `journal/journal.go::StageRows`, `account.go::StateKinds` | takes any object; `ceiling` is no state row |
| `dashboard/capture.go::windows` | reads `stageEnds` alone: `ceiling` stepped over, `dead_end` ends the window |
| `dashboard/archive.go::closed`, `testing.go` | the last state row: a waiting night request reads as a dead end, which it is |
| `dashboard/factory.go::row` | an unknown kind adds nothing; `dead_end` shown with its `why` |
| `dashboard/factory.go::overruled` | **breaks** after a ceiling stop between two checkers: item 13, L-641XKW, not fixed here |
| the `choice` of a `resumed` row | read by nobody there (Grep `"choice"` in `dashboard`, `collect`, `journal`: none; control `"waiting"`: hits) |
| `collect` | reads no record (none; the same Grep hits in `dashboard`) |
| `measure/tools/arm.py::session_money` | wants `done` or `stopped`: comparison ends `stopped`; a waiting night request "has not ended", true |

Inside `free`: `entry.go::standsAt` calls a `dead_end` "it stands at a dead end and waits for the person's choice" and counts it as waiting: right for a night request at its ceiling; `free start` and the reminder then name it. `askingStage`: N3 item 8. `ceilings.jsonl` is new, read by `ceiling.go` alone; the change check leaves the work folder out in `changes.go::exitChanges`, so the person is never asked about it. It is not in the written `.gitignore`, like `opened.jsonl`: a project's number may travel with it.

Blind spots: Grep `deadEnd\(|part_dead_end|retry\|stop|FreeStages|opened\.jsonl|stages\.jsonl` over `factory`, `.claude`, `.github`, `forge/tools`, `forge/hooks`, `forge/tests`, `measure/tools`: 63 hits in 24 files, all in the tables above or tests that keep their words; `forge/tests/test_arm_prepare.py` writes a record of its own.

## Shared functions as landed on c6b645a

| function | as landed | ours |
|---|---|---|
| `free.go::Usage`, `::subcommands` | `--choice <retry\|without\|stop>`; six verbs | `ceiling` [Z1]; `go_on` [Z2] |
| `free.go::offeredAt(row, choice, id)` | a dead end gives `retry`, `stop` | from `deadChoices` |
| `free.go::status` | `listOpen`, or `view` and `openedNote` | lines after them; X's first |
| `state.go::refusal(word, id)` | three callers | takes the state row |
| `next.go::hand(st, k, page, text, returned)` | returns `errHanded`; five callers | the look and the line |
| `next.go::lead(rs)` | reads the last state row and `retry` | its first line |
| `run.go::deadEnd(s, rec, st, why)` | one caller | one more parameter |
| `ask.go::saidNext(state, open, list, id)` | holds the dead-end line | takes the state row |
| `rows.go::table`, `opened.go::Read` | decode and line loop inside | split [Y] |
| `state.go::view`, `next.go::door`, `::handCut`, `ask.go::linesRow` | print the stored `question`; hold the door, the cut, the check of `lines` | not touched |

## otherwise

| choice | a case it does not name |
|---|---|
| the counters of a ceiling row | shown as not counted with its reason, never compared; the others hold |
| `unit` in the package row | a package defect: the factory's own field, a safety limit |
| the mode of a request | empty or unknown keeps the question and loses no work |
| the choice at a ceiling stop | refused, naming what is offered; no row; in chat the agent shows the words once more |
| the person's word, on the command line | refused, naming the range or the names; nothing written |
| the person's word, in a file | holds nothing and is said at the next hand-out and by `free status`; the next word in order holds |
| the project file as a whole | missing: no word; unreadable, a folder, over the bound: no word, said |
| the kinds of rows in a record | a point in time, kept; changes no state |
| the time of a row | none or a step back adds nothing; no time at all: "not counted", steps hold |
| the value of a row's `ceiling` field | any value marks a ceiling stop |
| the package table cannot be read | the command fails in the package-defect words before a brief is written |

`project differs:` as r3 section 1: package defaults, the person's word replaces them; the places are the factory's own work folder, n/a -- package-internal. No node reads the project.
`free agent:` as r3 section 1: no; below four fifths a request prints what it prints today (test 6). A harness no package file names gets the same: only the factory's own record is read (W-662LOQ).
`variety: none -- no axis read beyond r3 section 1`

## Brief items

All settled by the items named in the review's table; 12 differs: `said` never reaches `answerTurn`, only `next` does (N3 item 5). Unknowns: items 18 and 12 answered; of the outside readers one breaks, `overruled` (N3 item 13, L-641XKW).

## Forks

- **F6 (F5 is part A's). How Y lands**, since `go-dead` is red after Y alone. (a) Y, Z1, Z2 land from one branch and CI judges it once Z1 stands; (b) Y merges with Z1; (c) Y merges alone with an allow row for the dead code, taken out by Z1. Ruled (a) by the Lead, until the owner's word: nothing half-built reaches main, and `forge/FACTORY.md` never names a command that is not there.

F1 to F4 stand as ruled; the text of F4 is the Lead's (K6).

## Small choices closed

- The agent's line of the question names `free ceiling`: the text invites a number, and the agent needs its door (P15).
- The sentence on time is a line of its own, left out when no row counts seconds.
- An untimed `waiting` followed by an untimed `resumed` hides an unknown wait, so the interval counts 0: the permissible error is a late stop.
- START.md and section 5 of `forge/FACTORY.md` are written by Z2, when they are true.
- `rows.CeilingNumber`, not `journal.Count`: that one takes 0, and `rows` does not import `journal`.

## Witness and DoD

From `factory/`, once after the last edit. Y: `go test -count=1 ./tools/rows ./tools/opened`. Z1: `go test -count=1 -run 'Ceiling|PartRows' ./tools/free ./tools/rows`. Z2: `go test -count=1 ./tools/free ./tools/rows`. The rest runs on CI. Test names of `ceiling_test.go` begin `TestCeiling`.
DoD: every item and test row of the dispatch; the change checks of r3 section 1 (Z2: Grep `"kind": "dead_end"` over `factory/tools`, non-test: one writer); package text in English; the hand-back lists the shared functions as they stood at the cut.

## Trail

Read on the working tree (c6b645a), whole: `free/next.go`, `run.go`, `state.go`, `ask.go`, `free.go`, `entry.go`, `stub_test.go`; `rows/rows.go`, `free_stages.go`, `assignments.go`, `free_stages_test.go`, `walk_check_test.go`, `walk_test.go`; `opened/opened.go`; `local/json.go`, `package_data.go`, `store.go`; `journal/account.go`; `free-stages.yaml`; `START.md`; `RULES.md`; the brief, r3, digests, probe, intent. In part: `free/changes.go`, `next_test.go`, `run_test.go`; `rows/brief_test.go`; `journal/journal.go`; `dashboard/capture.go`, `factory.go`; `assignments.yaml`; `craft-pages.yaml`; `forge/FACTORY.md`; `measure/tools/arm.py`. By Grep alone: `free/brief.go`, `state_test.go`, `ask_test.go::saidQ`, `run_test.go::launches`, `dashboard/archive.go`, `testing.go`, `local/options.go`, `refusal.go`, `forge/tools/go_checks.py`, the row of `forge/mechanisms.json`. Not read, estimate: `opened/opened_test.go`. No shell: nothing was run; line counts and complexity are estimates.
