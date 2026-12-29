# The story after the fifth pass, part D: two checkers at once (t-11558CWD)

Cards L-698CWD, L-619IMT. Plan: `forge/specs/20261229-story-after-pass-5-plan.md` v2, point 5, step C. Base: `w/story-road` at 9d1f75236 with parts A, B and C built. No shell: nothing was run or compiled; every count of lines and "estimate" is unverified, commands in section 11.

manifest line: `designer: forge/specs/20261229-story-fixes-d-two-checkers-spec.md`

## 0. Said first: the honest count

**Advice: do not build it before release 2.0.0.** Keep this text under L-619IMT, whose milestone is already after-2.0.0.

| | Go lines, estimate | time saved, at most | share |
|---|---|---|---|
| D1, the story: the critic reads while the second tester tests | 100 | 254 s and 369 s | 5.5 % of 4620 s, 4.4 % of 8429 s |
| D2, the free request: the second checker's first page beside the first checker | 20 more | 371 s | 6 % of 6205 s (sum of the steps) |
| both checkers wholly side by side, each with its own `next` | 160 to 175 | 1476 s in that request | 24 %, only with things to divide |

- **The 405 and 522 s of the plan are too high:** wall time, the wait for the person's answer not taken out (`time-thin5-story-1.txt`). The critic's own work was 253.6 + 31.1 s and 368.5 + 34.9 s (`brief-cost.txt`, briefs 13 and 14 of story-1, 12 and 13 of story-2). The short second turn cannot be saved.
- After what has to wait for the second tester (one test launch, his findings, the questions) about 200 s and 290 s are left: estimate.
- No money is saved. One more hand-out to the same subagent costs about 31 to 35 s and 0.20 to 0.22 USD, by the critic's answer turns above.
- W-942CWD asks for instructions with a minimum of code: TD-2 of part A is that; 100 lines in a shared leader for 5 % is not. The bar of 120: D1 is under it, with D2 on it.

## 1. The two words of the owner, and who decides

W-745IMT, 23.12.2026: one stand, one after another, "or it is hard to investigate"; two stands (rare), in parallel is allowed. W-942CWD, 29.12.2026: at the same time only when they do not disturb each other: own users, data, pages, browsers, emulators.

They agree where one of the two does not touch the stand: the story's critic, who reads the record and files (his tools took 31 s and 74 s). They leave a choice where both act on one stand with a user each: fork F2, the owner's.

| pair | who decides | from what | default |
|---|---|---|---|
| story: second tester and critic (D1) | the stages table: `ahead` on the critic | his first part starts nothing on the stand | absent: in turn |
| free request: two second testers (D2) | the executor, who used the stand | field `apart` of `work.json`: what each has of its own; code reads only that it is there | absent, empty, unreadable: in turn |

**What the person sees.** Nothing to answer: one line of the chat's agent that two checks run at once, and both in `free status`; the report is silent on it.

**What share of real requests gains.** Routes `answer`, `work`, the onboarding, and a request with one checker: nothing. A story: up to the numbers above where the harness runs two subagents at a time, else nothing. A free request with two checkers: under "two stands only" almost none (rare by the owner's own word); under "a user each is enough" those whose stand gives out users freely. How many of a user's requests that is, nobody has measured.

## 2. Success, frame, variety

Built when: the critic's first part runs beside the second tester; every row is signed by its writer; the critic still reads the second tester's findings and asks all open questions in one message before the return; one print serves any number of subagents.

Owners served: who writes, what is in flight -- data (code), class xref; may the two work at once -- judgment (the executor) or the table; one stand -- intent (the person).

Invariants and how kept (RULES):
- One artifact, one writer: section 4. Refusals and doors: each new refusal names a command its reader has. Closed variety in data: the key `ahead`. Contracts: code reads the presence of `apart`, never its words. Continuity: both `ahead` and `apart` have writer and reader in one node.
- Frame spine 1 (one leader), 4 (a gate at each exit): kept. Code starts no process. What the checkers check stays; one launch moves to later in the critic's work.

variety: none -- no path, format, language, tool or level of a project is read.
project differs: D1 `n/a -- package-internal`. D2: what can be divided is the executor's own words, no list; a stand of an unknown kind, or doubt: no field, in turn.
free agent: it runs no second checker, so nothing gets worse than it.
harness: none is named; the print serves two, one and no subagent.

## 3. The design in one paragraph

The critic is handed **ahead**: his first part goes out in the same `next` as the second tester's first part, as an ordinary `stage_start` row with `"ahead": true`, written before the tester's row. All else goes on in turn by today's code: the tester's parts, replies, gate, return, questions. When the leader comes to checker 2 it finds his first part handed already: it asks for his reply and hands his **last part**: the tester's findings, the launch, the questions, the closing row. So the last non-ahead `stage_start` is always the one step in flight, as every reader takes it today.

Point 4 of the brief: the questions stay in the critic's own last part, not in part B's second reading, which an ordinary story does not have. It grows no step, but one hand-out to the same subagent.

## 4. State and moves (D1)

"beside" is an `ahead` row with no later `stage_start` or `gate` of the same stage and group.

| # | state | `next` does | who lifts it |
|---|---|---|---|
| S1 | testing passed, nobody handed | hands checker 2 ahead, then checker 1; two doors in one print | -- |
| S2 | cut or ceiling between the two rows | nothing in flight; `next` (after `go_on`) hands checker 1 alone, checker 2 not twice | `next` |
| S3 | checker 1 in flight, checker 2 beside | gates or feeds checker 1 only | `next` |
| S4 | checker 1 returned, cut, or asked the person | as today, for him alone; checker 2 works on, or has ended and waits | the tester, or the person |
| S5 | checker 1 passed, checker 2 beside, no reply | refused by `needSaid`, naming `said` and `status` | the reply |
| S6 | checker 1 passed, reply there | hands checker 2 his last part | `next` |
| S7 | checker 2's last part in flight | today's gate, return, questions | the critic |
| S8 | the request ended | every write is refused, as today | -- |

A `next` run while the critic still works costs one refused command (S5) and no turn.

**Rows written at once do not collide.** `record/storage.go::edit` loads, changes and renames `record.yaml` under one lock, ids given inside it; `appendRow` and `claimRows` hold another for `stages.jsonl`. A waiter tries for 10 s, then gets `ErrBusy` (`local/store.go::Locked`). Said files are one a checker.

## 5. Functions (D1)

New file `free/beside.go`, card line L-698CWD:

```go
// beside is the hand-outs made ahead of their turn whose checker has not been taken up again: he works, or has ended and waits.
func beside(rs []Row) (out []Row) {
	for i, row := range rs {
		if row["ahead"] == true && !slices.ContainsFunc(rs[i+1:], func(o Row) bool {
			return (kindOf(o) == "stage_start" || kindOf(o) == "gate") && o["stage"] == row["stage"] && num(o, "group") == num(row, "group")
		}) {
			out = append(out, row)
		}
	}
	return out
}

// checker hands checker k, with the first one those the table lets work ahead; one handed ahead is taken up where he stands.
func (r *runner) checker(st rows.FreeStage, k int) error {
	rs, err := readRows(r.s, r.rec)
	if err != nil {
		return err
	}
	ahead := beside(rs)
	if i := slices.IndexFunc(ahead, func(row Row) bool { return row["stage"] == st.ID && num(row, "group") == k }); i >= 0 {
		return r.gateHanded(ahead[i])
	}
	if k == 1 && len(ahead) == 0 {
		if err = r.handAhead(st); err != nil {
			return err
		}
	}
	return r.stage(st, k)
}

func (r *runner) handAhead(st rows.FreeStage) error {
	for n, c := range st.Checkers {
		if !c.Ahead || len(r.parts(st, n+1)) < 2 { // with no later part nobody would show him the first one's findings
			continue
		}
		text, err := r.brief(st, n+1)
		if err != nil {
			return err
		}
		r.ahead = true
		err = r.hand(st, n+1, 1, text, false)
		r.ahead = false
		if !errors.Is(err, errHanded) {
			return err
		}
	}
	return nil
}
```

| function | now | new | also touched by |
|---|---|---|---|
| `rows/free_stages.go::Checker`, `checkersProblem` | id, label, core, asks | `Ahead bool`, `json:"ahead"`; refused on the first checker and with fewer than two portions: "ahead belongs to a later checker with two portions" | B (`Returns`, another type) |
| `run.go::stageGroups` | `r.stage(st, k)` in the loop | `r.checker(st, k)` | -- |
| `state.go::inFlight` | the last `stage_start` after the last gate | walks back from the end to the last `gate`; the first `stage_start` met with no `ahead` | read by C's `late` road |
| `next.go::startRow` | | `row["ahead"] = true` when `r.ahead`, a new bool of `runner` | -- |
| `next.go::door` | two texts | gets `k`; with `r.ahead` it renders `part_beside` (slots `brief`, `who`, `said` = `r.saidCommand(k, 1)`); in `part_next_same` the slot `stage` is the step's label, for a flow's checker followed by ", " and his label: two workers did "checking" | -- |
| `next.go::hand` | adds `replyNote` | none for an ahead one (his text holds it); for another step, when `beside(rs)` holds a row of another group and `page` is the last or `again`, it adds line 0 of `part_beside` | B: `returnOpen` stays |
| `ask.go::askingStage(rs, id, k)` | the step in flight | below | C calls `inFlight`, not this |
| `ask.go::ask` | | takes `--checker`; refused for a row with `ahead` | C changes other functions |
| `story_gate.go::StepOf(s, id, k)`, `StoryOpen(s, id, k, out)` | | pass `k` on | B changes `storyAsks` |
| `cmd/factory/record_cli.go` | | `--checker <n>` on `add`, `revise`, `stale`, and on `load` beside `--open`; no number: `local.Usage`; the rule "name one selection" counts without it | -- |
| `free.go` | | `--checker` in the flags of `ask` and in `Usage` | -- |
| `state.go::doorLine` | the step in flight | after it, or alone when nothing is in flight, line 1 of `part_beside` for each `beside` row | -- |

`askingStage`, in order:
1. `k` names a `beside` row, and the state is no end and no dead end, or is a ceiling's stop -> that row. A ceiling met by the tester must not lose the critic's rows.
2. an end or a dead end -> the present refusal.
3. `k` > 0, a step is in flight and its group is not `k` -> "free: checker K is not at work now; factory free status --task ID names who is".
4. `k` is 0 and a `beside` row stands -> "free: two checkers are at work: add --checker N, your number in your brief". So no row is signed by the wrong one.
5. a step is in flight -> it; else the present error.

`ask` for an ahead row: "free: you work beside another checker: write it as a findings row that begins `Open question:`; your last part asks". No question of his exists while the tester works, so `partition`, `waitingOpen`, `park` and the question file stay as they are.

Data, `free-stages.yaml`, the critic: `"ahead":true`, and after `critic_start` a second portion `{"moment":"critic_end","pages":["test-data"]}`. That page holds TD-2, which neither checker is handed today.

**One subagent at a time, or none:** critic part 1, tester, critic's last part, by the same print; what he had not seen comes in the last part.

## 6. Readers of "the last `stage_start`"

Grep over `factory/**/*.go` without tests, `"stage_start"|"gate"|inFlight\(|askingStage\(|StepOf\(|stepOut\(|returnKept\(`: about 50 lines (estimate); the known ones of `free/next.go` are the positive control.

| reader | answer |
|---|---|
| `inFlight` in `leadOn`, `saidStep`, `shrunk` | changes in D1 as above; each means the step whose turn it is |
| `askingStage` in `ask`, `StepOf` | changes in D1 |
| `stepOut` in `doorLine`; in `entry.go::standsAt` | `doorLine` changes; the list of open requests names the step, one label for both: unchanged |
| `handCut` | unchanged: a story's check has no file of its own, so it never fires there. D2 meets it: section 8 |
| `door`: the last row's stage | same stage for both; the label tells them apart |
| `late` of part C: the last row's `replies` | unchanged: words said while both work go to the tester by an answer turn; the critic's last part is composed anew and holds all replies (`fill.questions`) |
| `overGate`, `afterGate` | unchanged: checker 1's gate leads to group 2, whose turn `checker` takes up |
| `checkReturn`, `returnOpen`, `mended`, `mark` of part B | unchanged: they start after checker 2's gate; the second reading is a row with no `ahead` |
| `returnKept`, `attempt`, `givenOut`, `core`, `judgedAgain` | unchanged: by stage and group |
| `ceiling.go::stageStarts`, `ceiling` | unchanged: two rows count as two; the count grows by the critic's second part |
| `ceiling.go::worked` | unchanged; while the tester's question waits, the critic's time is not counted: the ceiling comes a little later |
| `behind`, `listPart`, `reopened`, `knowledgeCounts`, `lead`, `runnerLed` | unchanged: no stop, list, planner or runner stands at a check |
| `dashboard/capture.go::windows`, `page.go` | unchanged: one stage, so its time is the union. A `waiting` row ends the window: the critic's spend during the tester's question shows as general chat, a known limit; the sum holds |
| `dashboard/factory.go::overruled`, `row` | unchanged |

Blind spots: built names: none seen. Texts: section 7. No readers list came with the brief: section 11, 3.

## 7. Texts, word for word (D1)

**part_beside**, new, `stage` null, after `part_next_same`:

> Two checks can go on at the same time here. If you can run two subagents at once: give this first brief (%(who)s) to a fresh one now, do not wait for it, and go straight on with the second brief below; tell the person in one line that two checks run at once. If you can run only one at a time, or none: do this first brief to its end, then go on with the second.
> Brief: %(brief)s
> When it has ended, whichever ends first, give its reply: %(said)s
> Do not run factory free next for it: the line under the second brief says when.

`"lines": ["This is the last part of this checker. Another one works beside it: run the last line above only when that one has ended too and you have given its reply.\n", "Beside it %(who)s works, by the brief %(brief)s, handed out at %(since)s. When it has ended, give its reply: %(said)s\nIf its worker is gone, give that brief again to a subagent with a fresh context.\n"]`

**critic**, before the sentence that begins ``Load `--trace` ``:

> Your work comes in two parts; when a later part stands at the end of this brief, that part says what is done now. In the first part you only read, for the second tester may be at work on the product: start nothing that uses the stand, its users or its data. Answer the five questions as far as reading goes, write each fault as a row at once, and choose the test you will break for question 3. The launch, the second tester's findings, the question to the person, `--open` and the closing row are the last part's; a question for the person is an `Open question:` row until then. End the first part with a short reply: the test you chose, and what you left for the last part. Another checker writes to the same record: put `--checker 2` into each `factory record add`, `revise`, `stale`, `load --open` and `factory free ask` of yours, whatever a line below shows.

**second_tester**, before step 1:

> The critic may be reading the record while you work: put `--checker 1` into each `factory record add`, `revise`, `stale`, `load --open` and `factory free ask` of yours, whatever a line below shows.

**critic_end**, new row of the kind `moment`, after `second_walk`:

> ## Part %(n)d of %(of)d: the end of your reading
>
> The first part is done: go on from your rows and the reply above. The second tester has ended.
>
> %(pages)s
>
> 1. Load `findings` and the rows the second tester's findings name. Does one of them change an answer you gave, or show a fault of the record you passed over? Write it, or correct your own row. His finding is not repeated in a row of yours.
> 2. Question 3: break the test you chose, as said above, with a user and data of your own, and keep the output.
> 3. Take the live `findings` rows that begin `Open question:`, his and yours, and ask them as one question, as said above.
> 4. Close with the row whose `closes` says what you opened in both parts and what you did not. Then run `--open` and put right what it names.

`START.md`, "Every brief goes to a subagent", after the words `the person sees a blocking question when its stage returns;` add: ` when a print hands two briefs at once, it says how to run them and when to go on;`. No other word there changes.

`docs/story.md`, the section on the check, at its end: `Where your harness can run two subagents at a time, the critic begins to read while the second tester tests; else their parts go in turn. He starts nothing on your stand until the second tester has ended; then he reads those findings and asks you what is open. The key is ahead of the critic in factory/data/free-stages.yaml.`

## 8. D2, the free request (only after F1 (c) and F2)

An outline: its texts hang on F2, so its card is written after that ruling and is not ready for a builder.
- `free_execute` writes `apart` into `work.json`: what each of two testers has of its own; null when anything is shared or in doubt. `beside.go::apart()` reads it: no file, unread, another type: "".
- `handAhead` for the free row: with `apart`, the first page of checker 2 when he has two or more; the later pages in his turn, as today. Both briefs end with the words of `apart`; the ahead one leaves out `part_earlier`, for that file is half written.
- `handCut` (its worker left no `checks/2.md`) takes the words said since the row given to it, not since the last hand-out.
- Price: his first page does not see the first tester's findings, so doubles come (L-619IMT).

## 9. Nodes

**D1.** owns: `factory/tools/free/beside.go` (new), `run.go`, `next.go`, `state.go`, `ask.go`, `story_gate.go`, `free.go`, `factory/tools/rows/free_stages.go`, `factory/cmd/factory/record_cli.go`, `factory/data/free-stages.yaml`, `factory/data/assignments.yaml` (section 7), `factory/START.md`, `factory/docs/story.md`; tests `beside_test.go` (new), `story_walk_test.go`, `free_stages_test.go`, and those of the present tests that call `StepOf`, `StoryOpen` or `askingStage`.
estimate: 100 lines of Go (beside.go 45, `askingStage` and its callers 20, `door` and `hand` 14, `record_cli.go` 9, `doorLine` 7, the table 4, `inFlight` 1), 80 of tests.

- test: TestTwoCheckers "both write": one `next` prints two briefs; `StepOf` with 2 and with 1 gives each his number, with none it is refused ("add --checker"); the tester's gate finds his own row. Guards the signature.
- test: same, "the tester ends first": `next` with no reply of checker 2 is refused and names `--checker 2 --page 1`; after `said` his last part holds that reply. Guards S5, S6.
- test: same, "a ceiling between them": reached at checker 1's hand-out; checker 2 still adds a row; after `go_on` checker 1 alone is handed. Guards S2.
- test: same, "the tester asks": he is parked and answered; checker 2's `ask` is refused; the critic's last part holds the answer. Guards that no question goes to the other.
- test: same, "one returned": the tester's gate gives him back, the last-part line in the print; then checker 2 is taken up, not handed anew. Guards S4.
- test: TestFreeStages' table, two refused rows: `ahead` on the first checker, `ahead` with one portion.
- Present tests that change: TestShippedStoryWalk (the check's road: critic part 1, tester 1, tester 2, critic part 2; both `--checker`); those that name the label in `part_next_same` for a flow's checker. The free request's tests stay unchanged and green: no row there has `ahead`.

**D2**, after D1 and F2. owns: `beside.go`, `brief.go`, `next.go` (`handCut`), `assignments.yaml`, `factory/docs/free-request.md`, `beside_test.go`. estimate: 20 lines of Go, 30 of tests.
- test: with `apart` page 1 of checker 2 goes ahead and names no `checks/1.md`, page 2 does; `apart` null or missing, `work.json` unread: today's order.

DoD of each: the named tests green; `go_checks.py staticcheck`; the walk of RULES by headings in the commit text; no Cyrillic; `free` tests of a free request untouched in D1.

## 10. otherwise

| choice | a case it does not name | what happens |
|---|---|---|
| how many checkers | one, or three | one: nothing goes ahead; three: each with the key goes ahead and is taken up in its turn |
| `ahead` of the table | absent | in turn, today's road |
| parts of the ahead checker | one is left (a changed table) | in turn |
| a request begun in turn under an older package | the critic not handed yet | goes on in turn, or ahead if checker 1 is not handed either |
| | the critic already at work by a one-part brief | his last message is asked for as the reply to part 1, then the last part: one turn more, nothing lost |
| the critic's worker is gone | in his first part | `status` names his brief; the rows he wrote stand |
| he closes in part 1 all the same | | the last part still comes; the gate takes either row |
| he starts something on the stand all the same | | discipline, no detector; his output shows it |
| `--checker` | missing while two work; a number not at work | refused, with the way out; nothing is written |
| both ask the person | | the tester's first, the critic's in his last part: two messages, as today |
| stop | `resume --choice stop`, `factory stop` | the next command of both is refused; rows written stand |
| `apart` (D2) | words that say they share a thing | code cannot tell: they go at once, and each brief shows the words; the executor's text asks for null when in doubt |
| mode | comparison, night | the same |
| what a wrong turn costs | | early `next`, a forgotten `--checker`: one refused command. Two testers on one shared user: 62 minutes in the old factory (the plan's table), so D2 defaults to in turn |

## 11. For the Lead to run

1. Lines after each node: the count command of `forge/project/ROLES.md`, builder.
2. `go test ./factory/tools/free ./factory/tools/rows ./factory/cmd/factory` from the worktree, before D1 and after each node.
3. The readers search for `inFlight`, `askingStage`, `StepOf`, `StoryOpen` over `READER_ROOTS` less `RECORDS`.

## 12. Forks

- **F1. Build it at all.** (a) recommended: not before 2.0.0; the text waits under L-619IMT, and TD-2 of part A stays the whole of point 5. (b) D1 alone, about 100 lines, for about 200 to 290 s a story; the free request keeps its road and is the named node D2. (c) D1 and D2, about 120 lines. A version with `next --checker` for whole lanes (160 to 175 lines) only if (c) shows a gain on a divided stand.
- **F2. The owner's: two testers on ONE stand, each with an own user.** W-745IMT says in turn, W-942CWD reads as allowed. (a) recommended: in turn, since own users do not make a fault easier to investigate; at once only with a stand each. (b) an own user, data and browser are enough. It touches D2 alone. Until answered: (a).
- **F3. The critic's last part.** (a) recommended: as drafted, one hand-out of about 31 to 35 s and 0.2 USD more. (b) no last part: the second tester's questions go to the second reading of part B or, in an ordinary story, into the report's open questions: cheaper, but against W-943CWD (all questions before the report), and nobody reads his findings before the return.

## 13. Small choices closed

The ahead row stands before the tester's. `ask` is refused in the critic's first part.

## 14. Trail

Read whole: the given files but the frame plan (to its forks); `stop.go`, `feed.go`, `brief.go`, `ceiling.go`, `free.go`, `rows/free_stages.go`, `record/{edit,story,storage}.go`, `record_cli.go`; `time-thin5-*.txt`; W-745IMT, W-942CWD, L-619IMT. In part: `capture.go`, `dashboard/factory.go`, `entry.go`, `store.go`, `page.go`, `record-schema.yaml` (findings), part A (TD-1 to TD-3), `brief-cost.txt` (the check lines). Not read: `gates.go`, `docs/story.md`, `docs/free-request.md`, every test file: the tests named are taken from part B's text, and the builder says where a present test holds other words.
Facts added, each from its carrier: the 405 and 522 s hold a wait; both stores stand under a lock; `said --checker` tells the checkers apart; checker 2's pages took 371, 405 and 1060 s.
Contradictions met: the saving in the brief against `brief-cost.txt` (section 0); W-745IMT against W-942CWD (F2); no grown step against nothing lost: met but for one hand-out (F3).
