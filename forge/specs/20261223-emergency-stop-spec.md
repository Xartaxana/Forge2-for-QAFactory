# Emergency stop, phase 1: the stop flag and the ceiling of one request

designer: draft t-10842NRG (23.12.2026). Revision r1 (Architect, 23.12.2026): forks F1 to F4 ruled and written in, section 11. Revision r2 (Architect, 23.12.2026): the 17 findings of the plan review `forge/specs/reviews/20261223-emergency-stop-spec-review.md` (critic t-10845NRG) written in; its blocker, the gap cap of F3, is re-ruled in section 11. Revision r3 (Architect, 23.12.2026): re-read on the landed base, origin/main a1a643a1; sections 7, 8 and 12 brought to it, one precision in N1 item 6; no behaviour of the three nodes changed. Revision r4 (cloud coordinator session a97e646a, 24.12.2026, the build day): the readers were re-checked on main c6b645a (`forge/specs/recon/20261224-emergency-stop-readers-digests.md`) and today's code contradicts sections 3, 4, 5, 7, 8 and 12 in the places listed in `forge/specs/20261224-emergency-stop-r4-brief.md`; those sections are SUPERSEDED by `forge/specs/20261224-emergency-stop-spec-r4-n1.md` (N1) and `forge/specs/20261224-emergency-stop-spec-r4-n23.md` (N2, N3), and a builder reads sections 1, 2, 6, 9, 10, 11 here and then the r4 file of its node. Fork F4 was measured again on copies of a record at all six stages and its text in section 11 carries the result; the forks the build day needed (K1 to K6 of the brief) are decided by the Lead, until the owner's word.
Built from 24.12.2026 on the owner's word of that day for item 5, the emergency stop, phase 1 ("делаем"), which lifts the "not now" of W-709NRG; the Architect session on her computer recorded it, and the record is not in main yet, so its id is not cited here.
Intent: `forge/specs/20261223-emergency-stop-plan.md` (accepted by the owner 23.12.2026, W-706NRG, W-707NRG, W-708NRG). Recon: `forge/specs/recon/20261223-emergency-stop-scouts.md`.
Base: drafted on branch `w/walk-110` (worktree t-10817IMT); re-read on origin/main a1a643a1, where that branch (PR 140) and the fix L-581NRG (PR 141, `forge/specs/20261223-review-fixes-spec.md`) stand (r3). The builder is cut from main at or after that commit; section 8 lists every shared function as it stands there, and the one change announced after it.

Three nodes, one builder, in this order: N1 the flag, N2 the numbers and the person's word, N3 the count, the question and the hand-out line. N1 can ship alone; N3 needs N2.

## 1. Frame

**What changes for the person.** One command stops the factory in a project and one lets it work again. A request that has worked longer, or handed out more steps, than its ceiling asks once before it goes on.

**What code still does not do.** It interrupts no running stage (no hook, W-689IMT), starts nothing, judges no text, and cannot tell a person from an agent at the command line.

**Direction of error.**
- Ceiling: a ceiling that fires on correct long work hinders; one that never fires protects nothing. The permissible error is a LATE stop: it stands at ten times the largest measured request, it is looked at only at a hand-out (so it overshoots by one stage), and a counter that cannot be read holds nothing while the others hold. A false stop costs one question and loses no work.
- Flag: the permissible error is a FALSE stop. Anything standing under the flag's name stops the factory, readable or not; lifting is one command.

**Outside inputs, who controls each, and the awkward cases.**

| input | who can write it | awkward inputs, all covered by a test row below |
|---|---|---|
| the flag file `.light-factory/stopped.json` | the person, any agent, a git checkout that carries it | empty, not JSON, a folder (empty or not), a link, unreadable, over the bound, a `by` holding line ends or instructions |
| a ceiling value: the package row, the project's word, the request's word | the package (digest-checked at install); the person or an agent through `free ceiling`; an editor of the file | absent, 0, negative, a fraction, not a number, over the largest, an unknown name, a value below what is spent |
| the times in `stages.jsonl` | the machine's clock at each write; an editor of the file | no `start` row, no time at all, a step backwards, a jump forwards, a computer asleep |

**Invariants of the frame spec's section 1 and `factory/RULES.md` touched, each with its change check (part of the DoD).**
- The thresholds ruling (the factory's own loops are data rows; the work is kept, a person's word continues): numbers live in `free-stages.yaml`; check: N3 test 1 (the walk ends as it would with no ceiling).
- One stop road (RULES, Refusals and doors, `dead_end`): the ceiling's stop is written by `run.go::deadEnd` alone; check: Grep `"kind": "dead_end"` over `factory/tools`, non-test: one writer.
- The person's text through one form (RULES, Text shown to a person): the question row has the shape of `part_dead_end`; check: N3 test 2.
- Every refusal has a door the refused party can use (P15): check: N1 test 1 and N3 test 5 open each printed door.
- Every recorded state has a way out: flag -> `--lift`; a person's ceiling -> `default`; the ceiling stop -> `go_on`, `stop`.
- An unknown is named and is never a pass in silence: an uncounted counter and an unread word are said.
- Closed variety is data: counters are rows; no branch names a counter, a harness or a project.
- The factory adds nothing to a normal request (the yardstick): below four fifths no print of `start`, `next` or an end changes by a byte; check: N3 test 6 and the existing goldens. One named exception: the end print's "waiting for the person" now holds the time a request stood at an answered dead end (N3 item 4), which it left out before.

**Variety walk.** Axes 1 to 7 (language, surface, tests, readiness, sources, destination, stand): not touched, no node reads the project. Axis 8 (host profile): not read in phase 1; a harness no package file names gets the same work time and steps (W-662LOQ). Axis 9 (stops and who answers): widened by one stop, answered by the person; `stops_waived` belongs to the story flow and is not read here. Axes 10 to 13: not touched; an onboarding request is a request and has the same ceiling. No `narrows` line.

`project differs:` The numbers are package defaults; a bigger project replaces them by the person's word for the project or for one request (N2). The places of the flag and of the word file are the factory's own work folder: n/a -- package-internal. The clock and the stage list come from the factory's own record.
`free agent:` A free agent has no ceiling, so below the ceiling the factory must behave as it does today, and it does (N3 test 6). A free request is the only flow that uses the ceiling. The flag stops every flow. Outside a flow the flag also refuses `knowledge` and `collect`: that is what the person asked for.

**Checks added: owner and class.** The flag look: intent, safety (P13). The ceiling: intent (the person's number), safety. The shape of the ceiling rows: data, shape. The value given to `free ceiling`: data, shape.

## 2. Contracts

**Flag file** `<work root>/stopped.json`, one JSON object: `{"at": "<RFC 3339, UTC>", "by": "<account name>"}`. One writer and one remover: package `stop`. The flag stands when anything exists under that name.

**Ceiling rows** in `factory/data/free-stages.yaml`, beside `rows`:

```json
"ceilings": [
  {"name":"work_s","counter":"work_seconds","label":"time at work","unit":"seconds","max":20100,"gap_max":14400},
  {"name":"stages","counter":"stage_starts","label":"steps handed out","unit":"count","max":110}
]
```

`name` is what the person sets; `counter` picks the code that counts; `label` and `unit` are how it is shown. `gap_max`, legal only on a row counted in seconds and needed there, is the most one gap between two records may count (N3 item 3, F3). The numbers: ten times the largest of eight measured requests (W-708NRG; `measure/runs/20261223-emergency-stop/request_times.out`).

**The person's word**, one line per word, the last one for a name decides: `{"kind":"ceiling","name":"stages","max":50,"at":"..."}`; `"max":"default"` takes the word back. For one request it is a row of the request's `stages.jsonl` (not a state row); for the project a line of `<work root>/ceilings.jsonl`. Order: the request's word, the project's word, the package row.

**The stop row**: the present `dead_end` row plus `"ceiling": ["<name>", ...]` (the counters that reached their maximum). In comparison the present `stopped` row with the same field. In night the same `dead_end` row as in live: nobody is asked, the request waits, and the person's `go_on` or `stop` in the morning answers it (F1, W-708NRG). **The answer row**: the present `resumed` row with `"choice":"go_on"`.

**Portion.** Counting starts at the `start` of the record or at the last `resumed` row with `go_on`, whichever is later. After `go_on` every counter starts from zero and the same maximum holds again.

**The one comparison**, the same for every counter: before a hand-out `used >= max` stops; `used >= max - max/5` (whole division; equals four fifths rounded up) prints the line. For steps this hands exactly `max` briefs and refuses the next one.

**A portion always hands at least one brief**: while the portion holds no `stage_start`, no counter is compared. Without this a small time ceiling would ask again after every `go_on` and nothing would ever run.

## 3. Node N1: the stop flag

Where:
- new package `factory/tools/stop/stop.go`: `Usage`, `CheckArgs`, `Run`, `Standing`; test `stop_test.go`;
- `factory/cmd/factory/main.go::command` (a new field), `::commands`, `::run`; `factory/cmd/factory/project.go` (the thin caller of `stop.Run`);
- `factory/tools/free/free.go::status` (one line) and a new exported `free.ReadOnly`; `factory/tools/journal` (a new exported `ReadOnly`);
- `factory/tools/install/swap.go` (the text of the written `.gitignore`);
- `factory/START.md`; `forge/mechanisms.json` (a row for the new package); tests `factory/cmd/factory/project_test.go`, `factory/tools/install/install_test.go`.

Behaviour:
1. `factory stop` finds the project by `paths.Find(".")` and creates the flag with `local.Store{Project, Work}.Create`. It opens neither the package, nor the install receipt, nor the knowledge file: an emergency stop works when those are broken. `by` is the account name from `os/user` with everything up to the last backslash dropped (no machine name); when the system gives none, `"by":"unknown"`. Outside a project: the present "no root" refusal of `paths.Find`.
   It prints: `The factory is stopped in this project. A stage already at work is not interrupted, but its next factory command is refused and tells it to end its turn; stop it in your harness. To let the factory work again: factory stop --lift; then factory free next --task <id> hands the unfinished step once more.`
2. `factory stop` while a flag stands changes nothing, prints the standing line of item 4 and exits 0. The first stop keeps its time.
3. `factory stop --lift` removes what stands under the name through an `os.Root` opened on the work root (a file, a link itself, an empty folder) and prints `The factory works again in this project. Go on with a request: factory free next --task <id>; its id: factory journal tickets --ticket <ticket>`. No flag: `No stop stands in this project.`, exit 0. A folder that is not empty: refused, naming `.light-factory/stopped.json` as a folder with files in it, to be moved away by hand. Nothing inside a folder is ever deleted. A removal that fails for any other cause (the file held open, no rights): exit 1, the path and the system's cause named, and the words `the stop still stands`.
4. `stop.Standing(work string) (line string, stands bool)` is the one reader. It looks with `Lstat`: absent -> not standing; any other outcome, an error included -> standing. It then reads at most 4096 bytes with `local.Store.ReadBounded` and decodes with `local.DecodeJSON`. `at` counts only when it parses as RFC 3339; `by` only when it is 1 to 64 characters after `local.ModelView` and holds no line end. The line, always exactly one:
   `The factory is stopped in this project (by <by>, <at>). No command works until the person lifts it: factory stop --lift (factory is the program under .light-factory/factory/bin/). factory free status --task <id> and factory journal tickets still answer. If you are an agent: show the person this line, end your turn, and never lift it yourself.`
   With a part it could not read the bracket is `(who and when: not readable)`. `by` is printed quoted (`strconv.Quote`), because anyone can write the file.
5. `main.go::run` is the one entry. After the arguments' own check and before the command's `run` it asks `paths.Find(".")` and `stop.Standing`. When the flag stands and the command may not work under it, it reports the line on stderr, prints nothing on stdout and returns the command's `stoppedExit` (1 unless set). When `paths.Find` fails, `run` goes on, and the command gives its own refusal. The look stands here and not in `project`, because `host_adapter` and `exit_check` open the project past `project`.
6. The new field of `command` is `whileStopped func(args []string) bool`; nil means refused, so a command added later is refused by default. A second new field, `stoppedExit int`, is set for `exit_check` alone, to 2: its code 1 means open debts (`exit_check/result.go::ExitCode`), and 2 is its "unreadable". The rows of `commands()` are positional literals of four values today (`{"version", "version", version, checkVersion}`): they become keyed literals, so that a row which names neither new field compiles and is refused.

| works while the flag stands | why |
|---|---|
| `stop`, `stop --lift` | the only way out |
| `version` | reads no project |
| `install` | replaces or checks the package and hands no work out; a broken factory must be repairable without lifting the stop first. While a flag stands it prints the standing line on stderr and goes on |
| `journal tickets` | the only command that gives a lost request id (START.md, Recover the assignment); it only reads |
| `free status` | the person decides by what is done so far; it writes nothing (`run_test.go::TestStatusWritesNothingAndNamesABigRowsFile`) |

   Everything else is refused, `free resume --choice stop` included: it writes the record and the journal. `free.ReadOnly(args []string) bool` is true for `status` alone and stands beside `subcommands`; `journal.ReadOnly(args []string) bool` is true for `tickets` alone.
7. `free.go::status` prints the standing line first when a flag stands. Nothing is printed when none does. While a flag stands `status` leaves out its own `continue: factory free next` line: it would stand under "no command works".
8. The `.gitignore` the installer creates gains `/stopped.json*`: the stop belongs to this copy of the project. An existing `.gitignore` is kept as today; a flag that arrives with a checkout stands, and its line says who and when.

START.md, in "Work on one request", one new item: "Emergency: `factory stop` stops the factory in this project: from then on no factory command hands out work, only `factory free status --task <id>` answers. A stage already at work is not interrupted, but its next factory command is refused and it ends its turn; stop it in your harness. `factory stop --lift` lets the factory work again, and `factory free next --task <id>` then hands the unfinished step once more. Both are the person's: an agent runs them only when the person asks for it in their own words."

Limits, said in the hand-back: a command that had started before the flag was set finishes, and may hand out one brief. A stage stopped in the middle loses what it had not yet recorded (a question it was about to ask), and the hand-out after the lift is that stage's one return. A package of an earlier release installed while the flag stands does not know the flag, and work goes on: `install` prints the standing line so that the person sees it. A nested project with its own `.light-factory` has its own flag. The background build of the cost page, when the flag stands, does nothing.

Tests, strongest first (`stop_test.go` unless named):

| # | input | expected | protects |
|---|---|---|---|
| 1 | `project_test.go`: the flag set through `run`; every command of `commands()` with an argument list its own check accepts | the commands of the table work; every other exits 1 (`exit_check`: 2), empty stdout, one stderr line; the printed door is run; then the same `free next` hands a brief | no command works past the flag; the door opens. The walk fails for a later command with neither a list nor an entry |
| 2 | the same, `free next` on a request with a brief to hand | no new row, no brief file | no brief under the flag |
| 3 | the flag is empty, not JSON, `[]`, over 4096 bytes, an empty folder, a folder with a file, a dangling link (skipped where links cannot be made) | stands, "not readable", one line | fail closed |
| 4 | each of them lifted | gone; the folder with a file refused and its file still there | a way out of every state; nothing of the person's deleted |
| 5 | `by` holding a line end, 65 characters, or text with an instruction | one line; the first two not readable; the third quoted | the file is data, not orders |
| 6 | set twice | exit 0, the first time kept | no double state |
| 7 | set and lifted with a broken `knowledge.yaml` and with no `install.json` | both work | an emergency command depends on nothing |
| 8 | lifted when none stands; run outside a project | exit 0 with the line; the "no root" refusal | named outcomes |
| 9 | `free status` under the flag | the standing line, then the present print | the person sees both |
| 10 | `install_test.go`: the created `.gitignore` | holds the new line; an existing file unchanged | the stop stays local |
| 11 | a lift whose removal fails (the name is a file the test holds open, or a root that refuses the removal) | exit 1, the path, `the stop still stands`; the flag stands | a failed way out is said |
| 12 | `journal tickets` and `install` under the flag | both work; `install` prints the standing line on stderr; `journal refile` is refused | a lost id is found; nothing is written |
| 13 | `free status` under the flag | no `continue: factory free next` line | one message, not two |

`estimate:` 105 new non-blank code lines.

## 4. Node N2: the numbers and the person's word

Where:
- `factory/data/free-stages.yaml` (the `ceilings` list);
- `factory/tools/rows/free_stages.go`: new `Ceiling`, `Ceilings`, and `FreeStages`; `rows.go::table` (split, see 1);
- new `factory/tools/free/ceiling.go` (holds N2 and N3); `free.go::Usage`, `::subcommands`; `factory/tools/opened/opened.go` (the line reader of `Read` as one exported helper);
- tests `rows/free_stages_test.go`, new `free/ceiling_test.go`;
- `factory/START.md`; `forge/FACTORY.md` (section 11, two rows in Russian: the numbers, their place, the command).

Behaviour:
1. `rows.Ceilings(r *os.Root) ([]Ceiling, error)` reads the list. The package reader refuses unknown keys, so `FreeStages` must know the key too: the read half of `rows.go::table` becomes a helper that decodes into a given struct, and `free_stages.go` has one struct with `schema`, `rows` and `ceilings` for both readers. The other tables keep refusing the key. The present error words of `FreeStages` do not change.
2. A row is refused, as a package defect in the words the file uses today (`free-stages.yaml (W-608LOQ): ceiling <n> (<name>): ...`), when `name` or `counter` is no identifier or a name repeats, `label` is blank, `unit` is neither `seconds` nor `count`, or `max` is absent or outside 1 to 1000000000, or `gap_max` is absent on a `seconds` row, present on a `count` row, or outside 1 to 1000000000. An absent or empty list is refused by `Ceilings`: the safeguard never vanishes in silence. `FreeStages` alone does not judge the list, so a table with none still reads as stages.
3. `factory free ceiling --set <name>=<n|default> [--task <id>]`, a new row of `subcommands` with `set` needed. One name per call.
   - The name must be a row of the package; otherwise refused, naming the names there are.
   - `n` is decimal digits alone, 1 to 1000000000; `0`, a sign, a fraction, a word other than `default`, an empty value or a larger number is refused: `free: a ceiling is a whole number from 1 to 1000000000, or the word default`.
   - With `--task` it appends the row to the request by `appendRow` (so an ended request refuses as today), after `refuseRunnerLed`. Without it, it appends the line to `ceilings.jsonl` under the store's lock, as `opened.Add` does.
   - A request standing at a ceiling stop takes the word like any open request; the stop still stands and `go_on` is still needed.
   - It prints the ceiling that now holds, whose it is, and what the request has spent when `--task` is given.
   - `Usage` gains `free ceiling --set <name>=<n|default> [--task <id>]`.
4. `ceiling.go::words` is the one reader of both places. It takes rows and returns name -> value and how many rows it skipped. In a request's `stages.jsonl` only rows of kind `ceiling` are looked at; every other row is the record's own and is never counted as skipped. In `ceilings.jsonl` a line of another `kind` is skipped. In both, a `ceiling` row is skipped when its name is none the package holds or its `max` is neither a whole number in range nor `default`. The project file is read through the line reader `opened.go::Read` already has (a byte-order mark dropped, CRLF taken, a torn last line counted as unread): that reader is split out of `Read` into one exported helper of package `opened` and called by both, no second copy. The file is read whole or not at all within `opened.Max`; missing is no word; unreadable, a folder or over the bound is no word, said. A skipped or unread word never lowers or lifts anything: the next word in order holds, and one line says so, `free: <n> ceiling line(s) in <place> cannot be read and hold nothing`, in `free status`, in `free ceiling` and beside the next hand-out.
5. The project's word is read at every hand-out, so it holds for a request already open. A word below what is already spent is legal: the next hand-out stops with the question.

START.md, after the emergency item: "A request has a ceiling of work time and of steps handed out; each time it reaches one it stops before the next step and asks the person whether to go on. `factory free status --task <id>` shows what is spent and the numbers that hold. The time is counted without the wait for the person's answer, and one long pause counts only in part. The person can set other numbers: `factory free ceiling --set stages=<n>` for the project, with `--task <id>` for one request; `work_s` is the time in seconds; `default` returns to the package's number. Run it only on the person's words." No number of `free-stages.yaml` is copied into START.md.

Tests, strongest first:

| # | input | expected | protects |
|---|---|---|---|
| 1 | shipped tables: every `counter` has a function in `ceiling.go::counters` | true | a row with no code behind it never ships |
| 2 | no word; project 50; request 30; request `default`; project `default` | 110, 50, 30, 50, 110 | the order, and the way back |
| 3 | `--set stages=` with `0`, `-1`, `1.5`, `ten`, empty, `1000000001`; `nope=5` | refused, nothing written; the last names the real names | a wrong value never holds |
| 4 | `=1` and `=1000000000` | kept | the ends of the range |
| 5 | package rows: `max` absent, 0, -1, `"5"`, 1.5, over; a repeated name; a blank label; another unit; no list | `Ceilings` refuses naming the row; `FreeStages` still reads the last | the package is whole |
| 6 | `ceilings.jsonl`: a torn line, `"max":0`, an unknown name, then a good row; a folder; over the bound | the good row holds; else the default holds; the line is said | an unread word is named, never guessed |
| 7 | `--task` of an ended request; of a 1.0.0 request | the present refusals | one write check |
| 8 | `ceilings.jsonl` saved with a byte-order mark and CRLF, one good row | the row holds, nothing is said | a file from a plain editor reads |
| 9 | a request with no word: `start`, `stage_start`, `gate` rows | no "cannot be read" line in any print | the record's own rows are not words |
| 10 | `--set stages=500 --task` at a ceiling stop | the row is written; `free next` is still refused naming `go_on`; after `go_on` 500 holds | a raise does not lift the stop |
| 11 | package row `work_s` with no `gap_max`, with 0; a `count` row with one | refused naming the row | the cap is whole |

`estimate:` 100 new non-blank code lines.

## 5. Node N3: the count, the question, the line

Where:
- `factory/tools/free/ceiling.go`: `counters`, `spent`, `(*runner).ceiling`, `pastCeilings`, `deadChoices`;
- `next.go::hand`, `::lead`, `::agentLed`; `run.go::deadEnd`, `::planLeft` (its caller), the `runner` struct; `free.go::Usage` (its `--choice` list gains `go_on`), `::offeredAt`, `::resume`, `::status`; `state.go::refusal`, `::mayWrite`, `::timing`; `ask.go::saidQuestion`;
- `factory/RULES.md` (one clause, item 6); `factory/data/assignments.yaml`: new rows `part_why_ceiling`, `part_ceiling_end`, `part_ceiling_near`; `factory/tools/rows/testdata/briefs/amend-rows.txt` (the three names);
- tests `ceiling_test.go`, `state_test.go`.

The count:
1. `counters` maps a row's `counter` to `func(c counted) (used int, why string)`. `counted` holds the store, the record, all rows, the index where the portion starts, and now. `why` not empty means "not counted, because": such a counter is shown with its words and never compared.
2. `stage_starts`: the `stage_start` rows of the portion. A returned stage, a later checker page and an answer turn each write one, so each counts.
3. `work_seconds`: the sum, over neighbouring rows with a time, of the seconds between them, plus the seconds from the last such row to now. An interval counts only when the state at its start is one the factory works in; it does not count while the last state row is `waiting`, `dead_end`, `done` or `stopped`. A negative interval counts 0. An interval longer than the row's `gap_max` (14400 s) counts as `gap_max`: a computer asleep, a closed chat or a day under the stop flag is not all work (F3). A row with no readable time is stepped over as a point in time, and its state still counts: an interval has the state of the last row before its end, untimed rows included (work, an untimed `waiting`, then 5000 s: not counted). The first row need not be `start`. No row with a time: `why` = the row's words "the record holds no time". The sum is kept as a fraction and cut to whole seconds, at most 1000000000.
4. `state.go::timing` (the end print "waiting for the person") today adds `waiting` rows only; the new stop would make one print hold two answers. The set {`waiting`, `dead_end`} becomes one variable read by both. Its "unknown" on a backwards step stays.

The stop:
5. `next.go::hand` is the one writer of briefs. Its first act after reading the rows is `r.ceiling(rs, st)`. When a counter of the portion is at its maximum this calls `deadEnd` and returns `errStop`: no brief file, no `stage_start`. All callers already pass `errStop` up to `next`, which prints the record's state with the question. `hand` stands near the complexity limit (14 of 15 by my reading, an estimate): the choice between `part_next_led` and `part_next_same` moves to a helper.
6. `deadEnd` takes two more things: the kind of the question row (`part_dead_end` for its present caller, `part_ceiling_end` here) and extra fields for the row it writes. Its four slots, its modes and its order stay. A row with `ceiling` ends `stopped` in mode `comparison` alone, with the same `why`; in every other mode, an empty or unknown one included (`modeOf` gives "" with no `start` row), it is the `dead_end` question, so no unknown mode loses work. In night nobody is asked: the print tells the agent to end its turn, and in the morning `free status` shows the question whole; her `go_on` goes on from the same place (F1, W-708NRG). A later `free next` does not show the question: it is refused by `agentLed` in one line (item 8). An ordinary dead end keeps today's rule in every mode. `factory/RULES.md`, Refusals and doors, the clause "at a dead end in comparison or night: stopped, named" gains: "a ceiling stop in night keeps its question and waits for the person's word"; the file is in this node's owns for that clause alone.
7. `part_why_ceiling` is the `why`: every counter as `<label>: <used> of <max> (<whose word>)`, seconds shown as a duration (`5h35m0s`), then where counting began, then what is done. "Done" is the labels of the stages with a `gate` row, a checker with its number, in order, each once.
8. The answer. `deadChoices(row)` gives `go_on, stop` for a row with `ceiling`, else `retry, stop`. Read by it: `offeredAt`; `refusal`, which takes the state row in place of the word and, for a row with `ceiling`, first names `factory free status --task <id>` as the place of the question and then prints `--choice <go_on|stop>`; `saidQuestion`, whose line at a dead end names the first choice. `stop` is the present ending. `go_on` writes `resumed` by the present `answerAt`, and the present door line follows.
9. The same place. `lead` first drops from its view of the rows every `dead_end` row with `ceiling` and every `resumed` row with `go_on` (`pastCeilings`, a copy; the file is untouched). What is left is the record as it stood before the stop, so `lead` takes the step it was about to take: a first hand-out, a return, a checker's next page, an answer turn or the launch a `retry` gave. Without the filter a ceiling met right after a `retry` would hide that retry, and the failed plan would be asked about twice.
10. Nothing done is redone: the gate row, the savers' marks (`doubted`, `saved`) and `returnKept` already keep each step from running twice; no node changes them.

The line:
11. When a counter of the portion has reached four fifths and none is at its maximum, `hand` prints `part_ceiling_near` after the door, with those counters only. At every hand-out from then on: the numbers change and no state is kept. It goes to the leading agent's print, never into the brief file.
12. `free status` (not the end print, so a normal request reads the same) gains one line per counter in the words of item 7, for a request this version leads, an ended one included (counted to its last row).

Texts (`assignments.yaml`, stage null):

`part_why_ceiling`: `it reached its ceiling (%(names)s). Spent: %(spent)s. Counted from %(since)s. Done so far: %(done)s`; its `lines`, by number: `the factory's default` | `the person's word for this project` | `the person's word for this request` | `the start of the request` | `the last go_on` | `no step yet` | `not counted: %(why)s` | `the record holds no time`.

`part_ceiling_end`:
```text
The request stopped before the step "%(step)s" and waits for your choice. Why: %(why)s.
The time counts the factory's work between its own records: the time it waited for your answer is not counted, and one pause between two records counts for at most %(gap)s.
(go_on) Go on from the same place; nothing done is done again. The factory: up to the same amount once more before it asks again, and its cost. You: nothing more. The result: as planned.
(stop) End the request here. The factory: nothing more. You: the record %(task)s and the debts below. The result: only what is done so far.
To change the number itself, say so in your own words; a new number does not lift this stop, so answer go_on after it.
Answer with one word: go_on or stop.
For the agent only: factory free resume --task %(task_id)s --choice <the word>. The choice is the person's: never answer it yourself and change no ceiling yourself; when nobody answers, end your turn.
```

`part_ceiling_near`: `Ceiling of this request, spent so far: %(spent)s.` and a line end.

The slot `%(gap)s` is the seconds row's `gap_max` shown as a duration (`4h0m0s`); no number of `free-stages.yaml` is written into a text.

`common.command_text` does not change: it already tells the agent to end its turn with the question, to leave out the `For the agent only:` line and never to choose.

Tests, strongest first (`ceiling_test.go`; the clock is set by writing rows with their own `at`):

| # | input | expected | protects |
|---|---|---|---|
| 1 | the stub walk `happy` with `stages=2` for the request, `go_on` at each stop, beside the same walk with no word | same stages, briefs and `done`; no stage handed twice; one `saved`, one `doubted` | goes on from the same place |
| 2 | `stages=2`: hand-outs 1, 2, 3 | two briefs; the third writes no brief and one `dead_end` with `ceiling`; the print holds the question whole; `free next` again is refused naming `go_on\|stop` | AT the ceiling and one past it |
| 3 | time ceiling 100, the portion holding a `stage_start`: 99 s, 100 s, 101 s of work | handed, stopped, stopped | the same for time |
| 4 | the stop falls on a return, on a checker's page 2, on an answer turn, and right after a `retry` | after `go_on` exactly that hand-out follows; one `gate_return` row; the retried planner gets its brief, no second dead end | item 9 |
| 5 | `stop` at the ceiling; `retry` and `without` there; `go_on` at an ordinary dead end and while running | ended by the present road; the others refused naming what is offered; no row | doors and choices |
| 6 | 3 of 5, 4 of 5 (steps); 79 of 100, 80 of 100 (seconds) | no line, one line, no line, one line; without it the print is byte-equal to the present one | four fifths, AT and before |
| 7 | rows: work 60 s, `waiting` 5000 s, work 60 s; the same with `dead_end`; now inside an open `waiting` | 120; 120; the wait not counted | her answer time is free |
| 8 | a step back of 1 h between two rows; now before the last row | counts 0 for that interval, never negative | the clock never pays time back |
| 9 | no `start` row; a row with no time between two others; work, an untimed `waiting`, then 5000 s; no time in any row; no `start` row and a counter at its maximum | counted from the first time; stepped over; the 5000 s not counted; "not counted", steps still hold; a `dead_end` question, never `stopped` | an unknown is named, and an unknown mode loses no work |
| 10 | a project word of 1 set on a request that has spent 5; `work_s=1` and `go_on` | the next hand-out asks; after `go_on` one brief is handed, then it asks again | every portion moves; no endless question |
| 11 | both counters at their maximum | one question, both named | one question |
| 12 | mode comparison; mode night | comparison: `stopped` with the `why`, nobody asked. Night: one `dead_end` with `ceiling` and the question, no `stopped`; `go_on` then hands the next brief; an ordinary dead end in night still ends `stopped` | F1: the night's work waits for her word and is not lost |
| 15 | two rows 14399 s, 14400 s, 14401 s and 8 h apart, the factory at work; two gaps of 5 h; a person's `work_s=7200` and one gap of 8 h | counts 14399, 14400, 14400, 14400; 28800, so the default stops; 14400, so her number stops | F3: one pause is not a stop, two long stretches are |
| 16 | `free next` after a ceiling stop | one refusal line naming `free status` and `go_on\|stop`; `free status` prints the question whole | the morning reader finds the question |
| 13 | a table with a third row whose counter answers `why` (put in by the test) | shown as not counted, no stop, no code changed | the shape carries phases 2 to 4 |
| 14 | `state_test.go`: `timing` over a `dead_end` answered after 30 s | 30 s | one figure of waiting |

Limits, said in the hand-back. (1) With the cap of F3 one stretch between two records counts for at most 4 hours, so a single stage that hangs or sleeps is not stopped by time; the second long stretch is (2 x 14400 > 20100). (2) A loop that hands out briefs is stopped by the steps row at 110; by one measured request ([private] tokens over 10 steps, `walk_pages.out`) that is about [private] tokens, an estimate, until the tokens row of phase 2 exists. (3) A loop of calls that hands nothing out is finite (F4). (4) A loop that starts NEW requests gets a fresh ceiling each time (`entry.go::otherState` refuses a second request only while one is `waiting`): per request is her word (W-708NRG), and only the stop flag holds such a loop.

`estimate:` 155 new non-blank code lines.

## 6. Phases 2 to 4: where they plug in

Phase 2 (tokens and launched agents, Claude Code): two rows in `ceilings` and two functions in `counters`, which call the cost page's reader (`dashboard/capture.go`, `host_adapter/transcript.go`) and answer `why` = "not visible on this harness" where no profile describes the session file. The portion's index gives them the time to count from. Their numbers come from the probe over the eight requests.

Phase 3 (the harness's own limit inside a stage): touches the host profile rows and the subagent file, not this code. It covers what phase 1 cannot see, a stage that never returns.

Phase 4 (Codex): the same rows of phase 2 begin to count when the profile gets a `transcript`; until then they say "not visible on this harness", while time and steps hold.

## 7. Readers of every touched file

The Lead's list, each answered; then what my Grep adds.

| file | readers | answer |
|---|---|---|
| `cmd/factory/main.go` | forge tests `test_budgets.py`, `test_factory_build.py`, `test_rule_cuts.py`; archive | unchanged: they read the path and the build, not the table; the builder runs them on CI |
| the same, in Go | `verbs_test.go`, `project_test.go` | `TestShippedVerbsAreNamed` needs `stop` named outside its package: START.md does it. `TestUsageBeforeStore` walks the new command by itself |
| `project.go` | archive | unchanged |
| `next.go` | `forge/mechanisms.json` | row text changes in N3 |
| `run.go` | `gates.go`, `onboard_test.go` | unchanged: neither calls `deadEnd` (Grep `deadEnd\(`: `run.go` alone in non-test code) |
| `free.go` | `knowledge/knowledge.go` | unchanged: names a door of `ask` |
| `state.go` | none outside | `refusal` has three callers: `agentLed`, `mayWrite`, `resume`; all in N3 |
| `free-stages.yaml` | `rows/free_stages.go` and test, `free/onboard_test.go`, `free/run_test.go`, `rows/package.go`, `rows/walk_check_test.go`, `rows/walk_test.go` | the first changes in N2; the walk reads through `FreeStages`; the others edit words of `rows` by text and stay |
| the same | `forge/FACTORY.md`, `forge/mechanisms.json` | N2 |
| `assignments.yaml` | the 15 of the Lead's list (on the landed base 14 outside the owns, `ask.go` being one of the owns) | three rows added, none changed; `rows/brief_test.go::TestPartRows` needs the names in `amend-rows.txt`; `golden.json` holds none of them |
| `START.md` | the 58 of the Lead's list | two items added; `verbs_test.go` reads the commands; no reader pins the rest (forge tests of its size: the builder reports a red ratchet, does not edit it) |
| `ask.go`, `rows.go`, `rows/free_stages.go` | their packages | in N2, N3 |
| `install/swap.go` | `install_test.go` | checks that the text contains the old line: stays green; row 10 of N1 added |
| `factory/RULES.md` (one clause) | 244 files name the file, by rule key; Grep `dead end in comparison\|comparison or night` over the reader roots: the clause itself alone | no reader pins the clause's words; the file is a mechanism path, so its commit carries the axis lines (COORDINATOR, Cost of a mechanism) |
| `journal/commands.go` (the new `ReadOnly`) | one archive file | unchanged; its verbs are the keys of `allowed`: `tickets`, `refile` |
| `stages.jsonl` (new field, new row kind, new choice) | `dashboard/capture.go::windows`; `free` | unchanged: it reads only its `stageEnds` kinds; `dead_end` is one, `ceiling` is not |
| a night request standing at `dead_end` | `entry.go::otherState`, which prints a `dead_end` as an open request | unchanged: it now can meet one in night; its line is right for it |
| new `stopped.json`, `ceilings.jsonl` | package `stop`; `ceiling.go` | the change check leaves out the work folder (`changes.go::openPlaces`) |

Blind spots, one Grep over `factory`, `.claude`, `.github`, `forge/tools`, `forge/hooks`, `forge/tests`, `measure/tools` in the base tree, pattern `deadEnd\(|part_dead_end|retry\|stop|FreeStages|cmd/factory/main\.go|opened\.jsonl`: 38 hits in 19 files, all answered above or test text that does not move; `dashboard/end.go` names the program only. Pinned value: `next_test.go::TestRunnerLedRequestOnlyStops` wants `--choice <retry|stop>` at an ordinary dead end: stays true. Repeated on origin/main a1a643a1 (r3), in a tree checked out at that commit: the same Grep gives 38 hits in 19 files again, and `python -B forge/tools/dispatch.py context --all --owns <the files of this table>` gives the readers the table names, counted outside the owns (`assignments.yaml` 14, `START.md` 58 with `RULES.md` among them, `free-stages.yaml` 7; `state.go`, `ask.go`, `rows/free_stages.go`, `opened/opened.go` none outside).

## 8. Functions shared with the fix L-581NRG, as they stand on the landed base (a1a643a1, r3)

| function | as landed | ours |
|---|---|---|
| `free.go::Usage` | `said` takes `--file <file>` or `--option`; the list `--choice <retry\|without\|stop>` is as before | the `ceiling` verb added; `go_on` in the `--choice` list |
| `free.go::subcommands` | `said` has the `file` flag | one row, `ceiling` |
| `free.go::offeredAt(row, choice, id)` | the same shape; its `said` door names `--file` and `paths.ReplyFile` | the choices of a dead end come from `deadChoices` |
| `ask.go::saidQuestion` | takes `file`; its write is split out as `saidWrite` (the function stood at 17 over the limit of 15) | one printed word; no branch is added in it |
| `state.go::refusal(word, id)` | unchanged; three callers: `free.go::resume`, `next.go::agentLed`, `state.go::mayWrite` | takes the state row in place of the word |
| `state.go::view` | calls the new `openQuestions` | not touched |
| `next.go` | `said`, the new `saidFlags`, `readReply(path)`, `saidCommand`; the package's `stdin` variable is gone | `hand`, `lead`, `agentLed` |
| `run.go::deadEnd(s, rec, st, why)` | unchanged: a function with one caller, in `run.go`, and the one writer of a `dead_end` row | two more parameters (N3 item 6) |
| `changes.go::debt`, `gates.go::wayOut` | the debt's line for the person is cut at the way-out mark | not touched: the ceiling writes no debt |
| `assignments.yaml` | `gate_return`, `part_ask_led`, performer rows | three new rows |
| `START.md` | Recover the assignment; Work on one request now names `free said ... --file .light-factory/reply.md` | two new items in the second |
| `run.go::giveBack` | not touched (its text only) | not touched |
| new on the base: `paths.ReplyFile`, `local.ReadText` | the reply file's one name; a bounded reader of a person's file | not used: `free ceiling` reads no file of the person. Under the flag `free said` is refused like every other command; a reply file already written stays where it is |

Announced after this re-read, not landed: branch `w/free-tests-parallel` (the test worlds of package `free` hold their stub themselves; `t.Setenv("FREE_STUB")` leaves `run_test.go`). It moves test helpers only. The test rows of N3 name the stub walk `happy` (`stub_test.go::host`, `::walk`), not the helper's inside: the builder writes them with the helper that stands on main at the build, and the 291 s of the witness may change with it.

## 9. Requirements that pull against each other

1. "The clock counts work" against "from the record alone": a closed laptop in the middle of a stage, or a day under the stop flag, looks like work. Ruled in F3: one gap counts for at most `gap_max`, 14400 s.
2. "Everything obeys the flag" against "the person can end a request": under the flag `free resume --choice stop` is refused; the person lifts, then ends. Chosen for one plain rule.
3. "A ceiling at the next hand-out" against "catches a loop of calls": a call that hands nothing out (a refused `next`, a repeated question) reaches no ceiling. Ruled in F4: such calls are finite, measured at planning and read in code for the later stages.
4. RULES asks for the person's lasting answers in the answer registry; the registry takes a rights value only when it cites a recorded question. Ruled in F2: a file of its own.

## 10. Non-goals, live proof, witness

Non-goals: no watchdog, hook, daily ceiling, self-extension by the agent, launch by code, loop detector; no change to the story flow; no new page of craft; no change to `common.command_text`.

Live proof (named here, run by the Architect): the three runs of the plan's success section (a lowered ceiling stops, asks and goes on; a stage that never ends belongs to phase 3; the flag holds every command), and `free status` over copies of the eight measured records: every counter under its ceiling. Until then: coded, not verified by a live run.

DoD of the builder: every item and test row above; the change checks of section 1; the hand-back lists each function of section 8 as it stands on the landed base; package text in English.

Witness: from `factory/`, once after the last edit: `go test -count=1 ./tools/stop ./tools/free ./tools/rows ./tools/install ./tools/opened ./tools/journal ./cmd/factory`. While working only `-run <the new rows>` of one package (`./tools/free` alone took 291 s on 23.12.2026 by the fixes spec). Wider checks run on CI.

`estimate:` 360 new non-blank code lines in all (105 + 100 + 155), an estimate, not a measurement. The plan guessed 150 to 250; the difference is the person's own numbers (N2) and a flag that works on a broken install.

## 11. Forks and small choices

Forks the designer returned, as the Architect ruled them on 23.12.2026 (the designer's options stand in its hand-back, journal t-10842NRG):

- **F1. The ceiling in night mode: the question is kept and the request waits.** Her word W-708NRG chose "stop" out of: stop, keep the work, show it in the morning and wait for her word; or let the agent extend by itself. A request `stopped` for good could not go on in the morning, and the work would be done again. So in night a ceiling writes the `dead_end` row with its question and asks nobody; comparison keeps `stopped` (nobody ever answers there). Cost: one condition in `deadEnd`, one clause of RULES (N3 item 6), test 12.
- **F2. The person's number for the project lives in a file of its own, set by `free ceiling`.** An emergency setting must be settable in one command when no stage is asking anything; the answer registry takes a value only as the cited answer to a recorded question. The precedent is `opened.jsonl`. What is lost is named: code cannot tell who ran the command (plan, mismatch 5); the texts forbid the agent to change a ceiling.
- **F3. One gap counts for at most `gap_max`, a data value of the seconds row, 14400 s.** Her word: a user at normal work must not meet the ceiling, and a computer closed overnight is normal work; so one pause must never be a stop: 14400 < 20100. Her word W-707NRG also asks for a ceiling of time, so long stretches must reach it: two of them do (28800), and a person's lower number is reached by one. The first ruling of r1 (1800 s, the designer's recommendation) made the time ceiling unreachable for any request shaped like the measured ones (11 steps x 1800 = 19800 < 20100): the review's finding 1, withdrawn. What is still lost is said under N3, Limits (1).
- **F4. A repeated `free next` while a stage is out: nothing is added.** Measured on 23.12.2026 with the 1.1.0 binary on a copy of a walk project (`measure/runs/20261223-emergency-stop/repeat_next.out`), at the planning stage: the second call writes a return and hands a second brief, the third writes a dead end with the person's question, the fourth and fifth are refused and write nothing. At later stages, read in code and not run (review, finding 9): a missing work record gives one return, then a debt, and the request goes on to `done` or to a refusal that writes no row. Either way the calls are finite, and every brief handed is a `stage_start` the steps ceiling counts. No counter of calls.
  Measured again before code (r4, 24.12.2026; `forge/specs/recon/20261224-emergency-stop-repeat-next.md`, builder t-10957XKW, code c6b645a, mode live, the stub `testdata/stub/happy.json`, every call on a COPY of a request's record, never on a live one), at all six stages, each call after the hand-out with no record file written. The road changed since the 23.12 run: the first repeated call hands the SAME step once more with `cut: true` (`next.go::handCut`, W-732IMT), the second writes the one return and hands the step again, the third closes the stage. By stage: plan -- cut, return, then `gate` and `dead_end`, and calls four and five are refused with the dead-end line and write nothing (2 briefs after the first); execute -- cut, return, then `gate`, `debt` and the first checker page, call four writes nothing (3 briefs); checker with no reply on page 1 -- the first call is refused and writes nothing; checker replied -- cut, return, then `debt` and the second checker page (3 briefs); final and onboard -- cut, return, then `debt` and on to `done` (2 briefs). What holds: (a) the calls are finite at every stage, and (b) every brief handed is one `stage_start` row, so the steps ceiling counts each. What the old text had wrong: one silent stage costs up to three counted steps, not two (the cut hand-out is the third). Not measured: a record file that is present and bad, a checker page after the first, the calls after `retry`, the night and comparison modes, a runner-led record, the built program (the probe ran `free.Run` in a test). N3 follows the cut hand-out in its list of steps (the r4 file of N2 and N3).

Small choices closed here:
- One verb with a flag, `stop` and `stop --lift`, not two verbs.
- The flag's texts live in the code of package `stop`, not in `assignments.yaml`: they must print when the package's data cannot be read.
- `by` is the account name: the system gives nothing better, and it proves nothing about who typed.
- Lifting leaves no record; the time under the flag is one gap and counts for at most `gap_max` (F3).
- `go_on` restarts every counter, not only the one that fired: one rule, one question at a time.
- The answer word is `go_on`, not `retry`: `retry` runs the step again after a failure and arms the "one launch left" rule.
- The four-fifths line comes at every hand-out from then on; printing it once would need a row of its own.
- There is no word for "no ceiling": the largest number serves.
- `by` and every value are checked where they are read as well as where they are written: files can be edited by hand.

## 12. Trail

Read whole on the base tree: `free/state.go`, `next.go`, `run.go`, `free.go`, `ask.go`, `entry.go`, `changes.go`, `record.go`; `cmd/factory/main.go`, `project.go`, `exit_cli.go`, `version.go`, `verbs_test.go`, `project_test.go`; `rows/free_stages.go`, `package.go`, `walk_check_test.go`, `brief_test.go`; `local/store.go`, `json.go`, `package_data.go`; `opened/opened.go`; `knowledge/cli.go`, `keys.go`, `patterns.go`; `free-stages.yaml`, `knowledge-keys.yaml`, `START.md`; `next_test.go`. In part: `free/brief.go`, `run_test.go`, `state_test.go`, `stub_test.go`, `assignments.yaml`, `craft-pages.yaml`, `dashboard/capture.go`, `rows/rows.go`, `paths/paths.go`, `record/mode.go`, `install/swap.go`, `forge/FACTORY.md`. Forge: the plan, the scouts' file, `factory/RULES.md`, the frame spec's section 1, the fixes spec, `forge/siblings.md`.

Not read: the rest of `knowledge.go` (its function list only), `save.go` (its function list only: `closeEnded` is reached by the present road), the omitted long rows of `forge/mechanisms.json`. No shell: nothing was run; every count of lines and of complexity is an estimate.

r3, the Architect's re-read on origin/main a1a643a1 (a tree checked out at that commit, removed after): `git diff 646e890a origin/main -- factory/` read for `free.go`, `next.go`, `state.go`, `ask.go`, `entry.go`, `changes.go`, `paths/paths.go` and `START.md` (25 files changed there in all; `cmd/factory`, `run.go`, the code of `rows`, `opened`, `install` and `free-stages.yaml` are not among them); Grep for every function, test and row name this spec leans on: each found once where the spec says; `deadEnd(` and `"kind": "dead_end"` in non-test code: `run.go` alone; `main.go::run` read (the look goes between `c.check` and `c.run`); the Grep and the readers command of section 7 repeated. Not measured: the complexity of `hand` and of `saidQuestion` (no counter on this machine; CI counts).
