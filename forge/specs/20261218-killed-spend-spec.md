# Spec: the spend of a killed launch (L-503LOQ; code task t-10444LOQ; designer task t-10448LOQ)

Status: draft for the Lead's acceptance. It re-specs after two `failure_class: spec` rejects (review F1-F5, re-review R1-R4).
Brief: forge/specs/20261218-killed-spend-brief.md. Code base for the round: w/t-10444LOQ at 1675a0f6 (round 2). Line counts are net against b510ad24.

## 0. The answers in one screen

1. **The one in-flight predicate** is `owed(rs []Row) (j, c int)` in run.go (section 2). It reads only rows that no runner can append to any more. For the factory's last launch it returns one of three answers: in flight or lost (write its `killed:` event), measured (write its own session event again, from its `stage_session` row), or settled (write nothing). One writer, `writeOwed`, serves two roads: the ending (stop, or `without` on the last stage) and the takeover of a dead runner.
2. **call keeps its own writes.** It does not consult the predicate. call is the launch: it knows the outcome and the measured duration, and it writes each closing row only after the journal can be repaired from the rows. call goes through the same two event writers, `killedLaunch` and `sessionEvent`. One change in call: the `stage_session` row is now appended BEFORE its journal event. This order closes the re-review seam window (section 3).
3. **Stop road order.** The ending's journal event is written inside the claim's own locked step, after `again` and before the ending row, on the rows read under that lock. Then the rows are read again and `view` prints. The stop's own print therefore already counts the killed launch (F1). A refused journal write refuses the stop as a whole, and nothing is lost (section 4).
4. **Tests**: rows T1-T8 (section 6). Each names the mutant it kills. None depends on timing: there is no live runner beside a stop, or a lock is held across the whole call. Spend strings are pinned exactly, and the `wall_s` copy is replaced by one helper, `capped`.
5. **Edges**: section 7, one invariant per row.

## 1. Section 1: invariants, variety, the factory node

- `variety: none -- the change reads no variety axis; journal events and record rows are package-internal data, and no project, language or host value is branched on.`
- Frame spec section 1: the frame spec is not in `given` and was not found (Glob `forge/specs/*frame*.md`: 0 hits). Named under "needed beyond the manifest". The RULES lines below are walked instead.
- Invariants touched (factory/RULES.md) and the check each one demands (copied into the DoD, section 11):
  - Measurement and money, "An unknown is never reported as a fact". No road leaves a launch that ran out of Spend, and no measured launch gets a `killed:` id next to its own session. Check: T1, T3, T4, T5.
  - Measurement and money, "A story's spend is the sessions its own journal names -- a record of what the factory launched". A stage the agent ran (a `brief` row) is not a factory launch, so owed gives it nothing. Check: T1 case `resumed`.
  - Measurement and money, "A measurer is code and gets a test ... a case that fails without it". Every row in section 6 is red on its named mutant.
  - Identity and evidence, "Every state the factory can record has a sanctioned way out". The ending and the takeover are never blocked for good by a journal refusal: a busy lock is retried, and an input refusal falls back to the killed event (edges E9-E13).
  - One action, one way, everywhere, "one artifact, one writer" and "a tool that exists for a problem is wired everywhere". There is one writer per journal event form (`killedLaunch`, `sessionEvent`) and one predicate (`owed`) on every road that reads rows. Spend is still read only through journal.Spend.
  - Changing the factory. The commit names these lines (F5 is still open).
- Checks added or altered, with owner and class:
  - owed's closing-row scan: owner data (code), class xref (stage_start to its row of the same stage and group).
  - owed's `brief` test: owner data (code), class presence.
  - The ending pre's journal write: owner data (code), class presence. It now gates the ending row.
  - writeOwed's input-refusal fallback: owner data (code), class shape (the journal's own validation).
- Direction of error, now that claim's precondition gates on a journal write (an existing function in a more consequential role):
  - A journal failure refuses the ending. It never lets the ending stand with the event lost.
  - Every residual window errs toward `unknown`, never toward a number (E7).
  - Adversarial inputs: a held journal lock (T2, T3, T5), a session id the journal refuses (E13), and a stage_start row with no stage (E14).
- `project differs: none -- package-internal: the journal event id killed:<stage>/<group>/<attempt>, the row order inside call and the record rows are the package's own data; a project holds none of them.`
- `free agent: it prints no spend at all, so an honest unknown is not worse; a free request's agent-led road (led/solo) is unchanged: owed skips a brief row, so the agent's own stages add nothing.`

## 2. The predicate (brief item 1)

File: factory/tools/free/run.go. Place it after `killedLaunch`. Signature and exact rule:

```go
// owed is the one in-flight predicate (t-10444LOQ): which launch of rs may still lack its journal event, and from which row it is
// written. rs are rows no runner can append to any more: the takeover's, read after its own claim, and the ending's, read inside its
// claim's locked step. j is the last stage_start row; one with `brief` is a stage the agent ran (next.go hand), not a factory launch:
// none. The last row after j with j's stage and group and kind stage_session, dead or gate decides: none -> (j, -1), in flight or
// lost, its event is the killed one; stage_session -> (j, c), measured, its event is written again from row c (call appends the row
// before the event); dead or gate -> (-1, -1), settled: that row's writer wrote the event first, or none was owed.
func owed(rs []Row) (j, c int) {
	if j = lastKind(rs, "stage_start"); j < 0 || str(rs[j]["brief"]) != "" {
		return -1, -1
	}
	c = -1
	for i := j + 1; i < len(rs); i++ {
		if k := kindOf(rs[i]); (k == "stage_session" || k == "dead" || k == "gate") && rs[i]["stage"] == rs[j]["stage"] && num(rs[i], "group") == num(rs[j], "group") {
			c = i
		}
	}
	if c >= 0 && kindOf(rs[c]) != "stage_session" {
		return -1, -1
	}
	return j, c
}
```

The four cases the brief names:
- A session row already written gives (j, c). The event is written again from the row, and the same session id merges in bestCosts (max of equal costs).
- A dead row already written gives none. call writes its killed event before `died`, and the takeover writes `writeOwed` before its dead row. A dead row from ErrHostLaunch owes nothing (no process started).
- A gate row after it gives none. A gate follows only a launch that returned, whose event call wrote before returning (section 3 order).
- The call:828/call:833 window (the seam note) no longer exists in that form. call now appends the row first (section 3). Its mirror window, "row written, event not yet", gives (j, c), and the event is written from the row. That is exact, and the runner's own later write merges.

Why "last stage_start" is enough: one runner has at most one launch in flight (call is sequential), and its launch is the last stage_start. Every earlier factory launch was closed by its own writer, or by the takeover that came after it.

Roads it serves, all through `writeOwed` (section 5):

| road | rows it reads | call site |
|---|---|---|
| ending: stop, and `without` on the last stage (free.go answerAt) | the rows the claim's pre receives, under the rows lock | the claim's pre, after `again` |
| takeover of a dead runner (run.go takeover; also reached from next.go leadOn) | `rs`, read by runStages after the new claim | before the takeover's `dead` row |
| cap and cancel in call | none: call is the launch (section 3) | not called; call uses the same two writers |

## 3. call keeps its own writes (brief item 2)

Decision: call keeps its own `killedLaunch` write with the measured seconds, and it writes its known event through `sessionEvent`. It does not call owed. Three reasons:
- The duration is only measured there.
- call is the launch, so it knows the outcome instead of reading it back from rows.
- Rows built in memory hold `int` group and attempt, and owed's `num` reads only float64. Routing call through owed would make an in-memory row compare equal by accident.

The one rule both writers keep is: **every journal event is written before the row that settles its launch for owed, or from a row that carries it.**
- Kill path (unchanged from round 2): `killedLaunch` comes before `died`'s dead row. If the write is refused, call returns before any dead row is written. owed then sees no closing row and writes the killed event again.
- Known path (CHANGED): append the `stage_session` row first, then `sessionEvent(row)`. If the row is refused (claim lost), no event is written, and the ending already wrote `killed:` (E7). If the event is refused, the row stands, and owed writes the event again from it.

Exact code for the tail of call, replacing the lines after `CallCancel` in 1675a0f6:

```go
	t0 := time.Now()
	res, err = l.CallCancel(strings.NewReader(stdin), resume, time.Duration(wall)*time.Second, r.cancel)
	if errors.Is(err, hostadapter.ErrCap) || errors.Is(err, hostadapter.ErrCancelled) || err == nil && res.Session == "" { // Q1 (a)
		// a launch that ran and left no session spent what the factory cannot read: its own id, never the resumed one's (whose
		// known cost would hide it), so Spend says `unknown (k of n known)` (t-10444LOQ)
		if werr := killedLaunch(r.s, r.rec, start, time.Since(t0).Seconds()); werr != nil {
			return res, werr
		}
	}
	if err != nil || res.Session == "" && res.Reply == "" {
		return res, r.died(st, k, err)
	}
	r.lastSession, r.lastReply = res.Session, res.Reply
	// the row before its journal event: a reader of the rows (owed) then writes the event from the row, so no window shows a
	// measured launch as unread (t-10444LOQ, re-review seam note)
	sr := Row{"kind": "stage_session", "stage": st.ID, "group": k, "session": res.Session, "cost": res.Cost, "duration_s": res.DurationS}
	if err = appendRow(r.s, r.rec, sr, r.claim); err != nil {
		return res, err
	}
	return res, sessionEvent(r.s, r.rec, sr)
```

If the Lead answers Q1 (b), drop `|| err == nil && res.Session == ""` and keep round 2's comment wording.

## 4. The order on the stop road (brief item 3)

In free.go answerAt, the ending branch runs these steps in this order. Steps 1-3 are one locked step.
1. `again(rows)`: the state row is still i. A retry or a second stop that landed first refuses here, before any write.
2. `writeOwed(s, rec, rows)`. `rows` are read under the rows lock. No runner can append while the lock is held, and after step 3 its appends are refused (mayWrite).
3. `claim` appends the ending row (`stopped` / `done`).
4. `readRows`, then `view`. The `spend:` line reads the journal after step 2.

Exact code, replacing answerAt from `end, kind := endRow(...)` to its end and deleting `killInFlight` (function and call):

```go
	end, kind := endRow(rs, row, choice)
	// the one check-and-append: a retry answered at the same instant claimed `running`, and this ending then refuses (finding 2); the
	// launch the ending leaves gets its journal event in the same locked step, on rows no runner can append to any more and before
	// the ending row: the print below counts it, and a refused write refuses the ending whole, to be retried (t-10444LOQ)
	ending := func(rows []Row) error {
		if err := again(rows); err != nil {
			return err
		}
		return writeOwed(s, rec, rows)
	}
	if _, err = claim(s, rec, kind, ending, end); err != nil {
		return err
	}
	rs, err = readRows(s, rec)
	return view(s, rec, rs, out, err)
```

Lock order: the journal lock is taken inside the rows lock only here. No code takes the rows lock inside the journal lock, because journal.locked bodies touch only the journal file. A live runner's beat may wait for the rows lock up to `s.Wait` (10 s). beats tolerate a transient error (run.go beats comment), and Stale is 3 heartbeats.

## 5. Builder cards

### Card A: factory/tools/free/run.go

1. Add `owed` (section 2), and `writeOwed` and `sessionEvent` below it:

```go
// writeOwed writes the journal event owed(rs) names through the launch event writers: the stage_session row's own event again (the
// same id merges in Spend) or killedLaunch. An event the journal refuses as input (neither ErrBusy nor ErrUnwritable) never reached
// it from call either: the launch is then written killed, so no ending and no takeover is blocked for good.
func writeOwed(s local.Store, rec Record, rs []Row) error {
	j, c := owed(rs)
	if j < 0 {
		return nil
	}
	if c >= 0 {
		err := sessionEvent(s, rec, rs[c])
		if err == nil || errors.Is(err, local.ErrBusy) || errors.Is(err, journal.ErrUnwritable) {
			return err
		}
	}
	return killedLaunch(s, rec, rs[j], 0)
}

// sessionEvent is the journal event of a measured launch, from its stage_session row (call's own, or one read back).
func sessionEvent(s local.Store, rec Record, row Row) error {
	d, _ := row["duration_s"].(float64)
	return journal.StageSession(s, rec.ID, str(row["stage"]), str(row["session"]), str(row["cost"]), d)
}
```

   journal.locked returns only nil, ErrBusy, an input refusal, or ErrUnwritable (journal.go locked). So "neither ErrBusy nor ErrUnwritable" is exactly an input refusal.
2. `killedLaunch`: keep it byte for byte, and fix its comment's caller list to "call (measured seconds) and writeOwed (0)".
3. takeover: delete round 2's `killedLaunch(r.s, r.rec, rs[j], 0)` block after the dead row. Insert this block after the `r.at(id)` error check and before the `dead` appendRow:

```go
	// before the dead row, which settles the launch for owed: a refused write leaves it in flight for the next takeover (t-10444LOQ)
	if err = writeOwed(r.s, r.rec, rs); err != nil {
		return pos{}, err
	}
```

   The takeover's own `j` (last stage_start, `j >= g`) is owed's j. The dead row and the relaunch are unchanged (bounds).
4. call: section 3's code.

### Card B: factory/tools/free/free.go

Section 4's code. Delete `killInFlight`. No import changes: `slices` is still used in resume.

### Card C: factory/tools/free/run_test.go

Section 6, written top-down. Add the helper `capped` beside `patched`:

```go
// capped sets free_plan's wall_s to 1 s in the package's launches.yaml, so a launch that sleeps is killed at its cap.
func capped(t *testing.T, s local.Store) {
	t.Helper()
	f, from := filepath.Join(s.Package, "data/launches.yaml"), `"stage":"free_plan","tokens":300000,"wall_s":2400`
	b := testpkg.Ok(os.ReadFile(f))(t)
	if !strings.Contains(string(b), from) {
		t.Fatalf("launches.yaml has no %s", from)
	}
	testpkg.Must(t, os.WriteFile(f, []byte(strings.Replace(string(b), from, `"stage":"free_plan","tokens":300000,"wall_s":1`, 1)), 0o600))
}
```

Use it at the two copies (TestDeadEndsAndEntry's past-wall block, TestResumedLaunchKilledLeavesUnknownSpend). Delete TestStopARunningRunner's `spend:` check (run_test.go, the `else if ... "spend: unknown (0 of 1 known)"` branch). It is a race (R2) and is not a row.

## 6. Test rows (brief item 4), strongest first

The lock form is the one TestStartTakesTheFreeStartLock already uses (entry_test.go): `s.Wait = 300 * time.Millisecond`, then `s.Locked("requests/journal", func() error { inner = ...; return nil })`. Every expected value has an `Expected from` source.

| id | test (where) | world -> exact expectation | mutant it kills (red value) | why no timing race |
|---|---|---|---|---|
| T1 | TestStopAtEveryState: add field `spend string` and assert `strings.Contains(out, "spend: "+c.spend+"\n")` | `stale running` + `more` stage_start free_plan/0/1 -> `unknown (0 of 1 known)`; new `measured`: launched, 0, stage_start free_plan/0/1 + stage_session {free_plan, 0, session "s-w", cost "0.5", duration_s 2} -> `0.5`; `dead end`: put stage_start + dead (free_plan/0) before its dead_end -> `unknown`; new `gated`: stage_start + gate (free_plan/0) -> `unknown`; `resumed` (led): put stage_start free_plan/0/1 with `"brief":"briefs/1-free_plan.md"` before `resumed` -> `unknown`; `fresh running`, `waiting` -> `unknown` | M1 no writeOwed on the ending (`unknown`, stale running). M2 owed treats a session row as no close (`unknown (0 of 1 known)`, measured). M3 owed treats a session row as settled, round 2's killInFlight (`unknown`, measured). M4 `dead` dropped from the closing kinds (`unknown (0 of 1 known)`, dead end). M5 `gate` dropped (`unknown (0 of 1 known)`, gated). M6 the `brief` test dropped (`unknown (0 of 1 known)`, resumed) | no runner exists; staged writes every row before the stop and nothing else writes |
| T2 | TestStopAtEveryState, after the loop: the stale running + stage_start world | stop with the journal lock held -> `errors.Is(inner, local.ErrBusy)` and `sum` of stages.jsonl unchanged; then stop again with no lock -> `spend: unknown (0 of 1 known)` | M7 writeOwed after the claim (round 2 order): the first stop writes `stopped` (hash changed), and the second stop is refused `has ended` | the lock is held across the whole first stop; only `s.Wait` expiring ends it, and the result does not depend on when |
| T3 | new TestMeasuredRowBeforeItsEvent | host `happy`, setup live, journal lock held around `runStages` -> `errors.Is(inner, local.ErrBusy)`, `count(rs, "stage_session") == 1`; then stop -> `spend: 0.1` (Expected from: happy.json free_plan cost 0.1; the row is written again by writeOwed) | M8 call writes the event before its row (b510ad24 order): count 0, stop prints `unknown (0 of 1 known)` | runStages runs in-process and synchronously; the lock is held for all of it; no beat before 30 s |
| T4 | TestTakeoverRelaunchesTheStageInFlight, second staged world | stage_start free_plan/0/1 + stage_session {free_plan, 0, "s-lost", "0.5", 2} with no journal event -> after `run` and `settled`, Spend `1.8` (Expected from: re-review E2, 0.5 + happy's 1.3) | M9 takeover writes killed unconditionally (round 2): `unknown (5 of 6 known)`. M3 in takeover: `1.3` | Spend is read after `settled`; the world is fixed before `run`; one runner |
| T5 | TestTakeoverRelaunchesTheStageInFlight, third world | the in-flight world + a fresh `claim(s, rec, "running", nil, Row{})`; journal lock held around `runStages(s, rec.ID, id)` -> ErrBusy, `count(rs, "dead") == 0`, no launch log line | M10 writeOwed after the dead row: one dead row, and the next takeover would skip the launch | in-process, the lock held across the whole call |
| T6 | TestTakeoverRelaunchesTheStageInFlight, first world (existing) | prefix -> exact `unknown (5 of 6 known)` (Expected from: re-review E3) | M11 a second killed id for the same launch (7 sessions) | as T4 |
| T7 | TestResumedLaunchKilledLeavesUnknownSpend (existing, `capped`) | prefix -> exact `unknown (1 of 3 known)`; extend its Expected-from line: "3: s-plan known, killed:free_plan/0/2, killed:free_plan/0/4 (re-review E4)" | F3's resume-id mutant (`0.1`) | synchronous runStages; the 1 s cap against the stub's 60 s sleep is the only end |
| T8 | TestDeadEndsAndEntry, after the past-wall block (only if Q1 (a)) | `host(t,"die")`, `deadScript(t, "free_plan", 2)`, setup live, runStages -> Spend `unknown (0 of 2 known)` (Expected from: stub `die` = no result line, exit 1, twice -> two killed ids) | M12 Q1's clause dropped: `unknown` | synchronous; the stub dies deterministically by counter |

Past wall_s (`unknown (0 of 2 known)`, existing) stays and now uses `capped`. It holds the int branch of killedLaunch (re-review probe 3). T1 holds the float64 branch.

Not covered by a row: M13, "writeOwed on answerAt's argument `rs` instead of the pre's `rows`". It differs only if a runner appends between resume's read and the claim, which takes concurrency. The code shape guards it: the closure reads only its parameter. Named here so that nobody claims a row for it.

## 7. Edges (brief item 5)

| # | edge | behaviour | invariant |
|---|---|---|---|
| E1 | rs has no stage_start (a stop before the first launch) | owed none; `spend: unknown` | no evidence is `unknown`, never a number |
| E2 | the last stage_start has `brief` (led/solo) | none | only factory launches are spend (RULES P18 line) |
| E3 | a session row after it, event already in the journal | written again; the same id merges (max of equal) | a duplicate never changes Spend |
| E4 | a session row after it, event not yet written (the runner is between its row and event, or died or was refused there) | written from the row; a live runner's later write merges | a measured launch is never reported unread |
| E5 | a dead row after it | none | a dead row means its writer already wrote what was owed |
| E6 | a gate row after it, with or without a session row before | none | a gate follows only a returned launch whose event call wrote |
| E7 | the ending claims between CallCancel's return and call's row (a residual window) | call's row is refused (ErrClaimLost), and call writes no event; the ending wrote `killed:` | the launch is counted once, as unknown, never as a number (Q2) |
| E8 | kill path: killed event written, dead row not yet, and the ending or a takeover lands | the same `killed:` id is written again and merges (E1 of the review) | the same killed id twice reads once |
| E9 | journal refused (busy) on the ending | the claim's pre fails, so there is no ending row; the error is local.ErrBusy, whose text names the move (retry / the held lock) | a refused write refuses the stop whole; the event is never lost |
| E10 | journal refused on the takeover | no dead row, and the runner returns the error (runner.log); the next `run` or a stop retries | the launch stays in flight for owed |
| E11 | journal refused in call, kill path | `return res, werr` before `died`: no dead row | owed writes it later |
| E12 | journal refused in call, known path | the row stands, and call returns the error | owed writes it from the row later |
| E13 | the journal refuses a row's own event as input (empty or unsafe session, negative duration) | writeOwed falls back to `killedLaunch` | the journal never took those bytes from call either: unknown, counted once; no ending or takeover is blocked for good |
| E14 | a stage_start with no `stage` (a hand-edited record) | killedLaunch is refused as input, and the error is returned | not reachable from factory writers: call and hand set `stage` from the stages table |
| E15 | a resumed launch is killed | its own `killed:<stage>/<group>/<attempt>` from its stage_start, never `resume` or `res.Session` | `unknown (1 of 3 known)` (T7) |
| E16 | a resumed launch is measured, and its row is written again | the row's cost is the session's running total; max keeps the largest | Spend unchanged |
| E17 | attempt or group as int (call's row) or float64 (read back) | killedLaunch's `at` reads both; owed reads only read-back rows | the id carries the real attempt, never `/0/0` (probe 3) |
| E18 | a row with no `attempt` | id `.../0` | still unknown, never a number |
| E19 | two endings at once, or a retry and a stop at once | `again` runs before writeOwed, so the loser writes nothing | one event per ending |
| E20 | `without` on the last stage (the `done` ending) | the same pre; the last launch is gated, so none | one road for both endings |
| E21 | leadOn's own-launch relaunch (next.go, not owned) | no write | the launch before a `led` road row is closed: r.led runs in `granted`, before any stage_start (Q4) |
| E22 | a live runner beats while the ending waits on the journal lock | the beat waits up to s.Wait and tolerates ErrBusy | the claim does not go Stale (3 heartbeats > 10 s) |
| E23 | the ending's journal write succeeds, then the ending row append fails (disk) | event without ending; the runner goes on | errs toward unknown only |

## 8. Forks (questions to the Lead, each with a recommendation)

- **Q1: a launch that ran and returned no session** (stub `die`: no result line, exit 1; or a reply with no session id). Today it gets a `dead` row and no journal event, so Spend leaves out a launch that ran. This is the same defect class in call (Fix the class).
  - (a) RECOMMENDED: add `|| err == nil && res.Session == ""` to call's killed condition. Cost: 0 production lines and 1 test row (T8).
  - (b) Leave it as it is and name it as a residual.
  - Under both options, host_adapter's "the launch's input could not be written" (a post-start error with no sentinel) stays a residual. A sentinel would mean a host_adapter change, which is outside the bounds.
- **Q2: the refused-row window (E7).** A launch call measured, whose row the record refused because the ending landed first, reads unknown.
  - (a) RECOMMENDED: accept it. The record never held the measurement, it is counted once, and the error is `unknown`.
  - (b) On ErrClaimLost of its row with `resume == ""`, call writes the measured cost under the killed id, which merges to known. That is +4 lines, and resumed launches cannot use it (a running total would count twice).
- **Q3: does ask.go::consumed share the predicate?**
  - (a) RECOMMENDED: no. consumed asks whether question n's words reached a session:
    - It asks this of every answer-turn row, not only the last launch.
    - It must take the FIRST closing row (a later relaunch's session must not count), while owed takes the last (a gate after a session settles it).
    - A `brief` row counts as delivered for consumed and as none for owed: the same field, opposite meanings, both right.
    - `gate` is not a closing kind there.
    One function would need a flag per axis. The twin is named in owed's comment through `next.go hand` and here.
  - (b) A shared `sameLaunch(r, start Row) bool` helper for the stage-and-group clause (deaths, attempt, consumed, owed). It needs ask.go in owns, and it is a refactor with no defect behind it.
- **Q4: next.go leadOn.**
  - (a) RECOMMENDED: no change (E21).
  - (b) Add `writeOwed` before `r.fresh` in leadOn: next.go in owns, +3 lines, a no-op on every reachable row set.

Contradictions in the brief:
- The brief estimates about 30 lines; this spec needs about 71 (section 10). The predicate, the row-first order and the input fallback are what the four named cases and the way-out rule cost.
- Item 1 says "use it on every road: cap and cancel in call", while item 2 asks whether call keeps its own write. Decided: call keeps it and uses the same writers (section 3).
- "No change to the record rows": the order of call's row against its journal event changes. No row kind or field changes.

## 9. Small choices closed by the designer

- Names: `owed`, `writeOwed`, `sessionEvent`. `settle` was avoided because the test helper `settled` exists.
- writeOwed writes the known event again on every ending whose last launch has a session row. That is one duplicate journal line per stop, and Spend is unchanged (E3). Avoiding it would need a journal reader that journal.go does not export (bounds).
- Killed events from the ending and the takeover carry duration 0. Spend reads no duration.
- The racy smoke check in TestStopARunningRunner is deleted rather than kept.

## 10. Estimate (nonblank production lines, comments included, net against b510ad24)

run.go is about +63:
- owed 18
- writeOwed 14
- sessionEvent 5
- killedLaunch 13
- call +10
- takeover +3

free.go is about +8 (the pre closure; killInFlight gone). The total is **about 71**, of which about 52 are code. Q1 (a) adds none; Q4 (b) would add 3. Tests: about 45 lines net (T1 to T8 plus capped, less the two copies and the racy check).

## 11. DoD for the code round

- owns: factory/tools/free/run.go, factory/tools/free/free.go, factory/tools/free/run_test.go.
- `designer: forge/specs/20261218-killed-spend-spec.md` (once the Lead accepts it).
- `manifest-skip: factory/tools/free/ask.go -- Q3 (a), no change`
- `manifest-skip: factory/tools/free/next.go -- Q4 (a), E21`
- Test lines, strongest first:
  - `test: go test -count=1 -run '^(TestStopAtEveryState|TestMeasuredRowBeforeItsEvent|TestTakeoverRelaunchesTheStageInFlight|TestResumedLaunchKilledLeavesUnknownSpend|TestDeadEndsAndEntry)$' ./tools/free/`
  - `test: go vet ./tools/free/...`
- Red before: each of T1-T5 is red on 1675a0f6 with the value named in section 6, as a real assertion failure. T6 and T7 are pins (they are green on 1675a0f6), and T8 is red only under Q1 (a).
- Hand-back: one mutant probe each for M1, M7, M8 and M9 (forge/tools/mutate_once.py, the re-review's form), each with outcome `killed`.
- The commit names RULES Measurement and money (two lines), Identity and evidence (way out) and One action (one writer); `project differs:` and `free agent:` as in section 1; and the cause: "the in-flight reading differed per road, and call wrote its event before the row that lets it be repaired".
- No change to host_adapter, journal.go, Spend's text, the row kinds and fields, or the dead row. No record-side stage_session row for a kill.

## 12. Readers (the brief's list, answered)

The brief ran `dispatch.py context --all --owns run.go free.go run_test.go` and got 3 hits:
- run.go, read by forge/mechanisms.json (the runner row: "one lock around each row write"; its detector names TestClaimsAndRows, TestStartRunsStages, TestGrantChangeLeadsTheRequest, TestDeadEndsAndEntry): **unchanged**. No test is renamed, and each row write still has one lock; the ending's journal lock nests inside it.
- free.go: none.
- run_test.go, read by factory/tools/free/ask_test.go (it uses `staged`): **unchanged**. `staged` is untouched, and `capped` is new and used only in run_test.go.

Blind spots (critic.md, readers search):
- Transitive readers: Spend's printers (state.go view, which feeds status, wait and the ending print). Their code is unchanged; their output differs only on the worlds in sections 6 and 7.
- Built name: `killed:`+attemptEnv(...), unchanged from round 2. No reader parses it (review: commands.go reads only free_start and path_end sessions).
- Pinned values: Grep `unknown \(` over factory/tools/free/*_test.go on the branch gives 4 hits (run_test.go: past wall, takeover prefix, the racy stop check, resumed prefix). All four are handled in section 6.
- Short stems:
  - `owed(`: in forge/tools/size_ratchet.py and measure/free-path/road/road.py (Python, other packages); no Go symbol in factory/tools/free.
  - `writeOwed`, `sessionEvent`, `capped(` in Go: 0 hits in factory/. The `capped` hits are in forge/tools/dispatch.py (Python).
- Prose out of scope: see the Grep below.
- Stale base: `base b510ad24 is origin/main: estimate, not verified -- no shell`.

Grep over dispatch.py::READER_ROOTS (`forge/ factory/ .claude/ measure/tools/ .github/ CLAUDE.md AGENTS.md`) less RECORDS (`forge/specs/ forge/owner-words.yaml forge/worklist.yaml logs/journal/`):
- Pattern `killInFlight|killedLaunch|killed:` (-i) on the main checkout gives 8 files, all forge/archive prose about other tasks; 0 hits in factory/.
- Positive control: the same pattern on /home/user/wt/t-10444LOQ hits free.go (4) and run.go (4).

## 13. Reading trail

- Read whole: the brief; both reviews; the round diff (scratchpad t-10448LOQ-1/round12.diff); factory/RULES.md.
- Read in part:
  - Branch 1675a0f6: free.go answerAt and killInFlight; run.go runStages, entry, afterClaim, deaths, takeover, stage, pass, gate, giveBack, call, killedLaunch, granted, died, attemptEnv, attempt.
  - Branch, other files: ask.go num, consumed and askingStage; next.go noFlowFirst, agentLed, lead, leadOn, gateHanded and hand; state.go readRows, lastKind, holds, mayWrite, appendRow, claim, stillAt and view; stateKinds.
  - Test files: run_test.go (await, setup, patched, staged, say, settled, deadScript, TestDeadEndsAndEntry, TestTakeoverRelaunchesTheStageInFlight, TestStopARunningRunner, TestResumedLaunchKilledLeavesUnknownSpend, TestStopAtEveryState); stub_test.go ops; entry_test.go TestStartTakesTheFreeStartLock; state_test.go TestClaimEndsAtAnyStateRow; testdata/stub happy.json and noreply.json.
  - Main checkout: journal.go read, safeSession, safeStageSession, StageSession, Spend, bestCosts, appendEvent, locked and invalid; host_adapter launch.go CallCancel and results, and adapter.go's session check; local/store.go Locked and ErrBusy; forge/mechanisms.json, the runner row.
- Facts used are what those files say (no shell): E1-E4 are the reviewers' measurements. The 1.8, 1.3 and 0.1 values come from happy.json and re-review E2/E3. T8's value is `estimate, not verified`: the builder confirms the red `unknown` on 1675a0f6.

## 14. Lead rulings (t-10448LOQ accepted as a draft, before the plan critic)

- Q1: (a). A launch that ran and left no session is written killed (T8). Decided by the Lead: the same defect class in call.
- Q2: (a). The refused-row window reads unknown, counted once.
- Q3: (a). consumed keeps its own reading; the twin is named in owed's comment.
- Q4: (a). leadOn unchanged (E21).
- The estimate of about 71 nonblank production lines is accepted for the plan critic to judge; the brief's 30 was the Lead's guess before the windows were known.
- The ending's journal write inside the claim's pre is a gate change (an existing function in a more consequential role): it goes to a critic as a plan before any code.

## 15. Plan review t-10449LOQ (fit_with_fixes, 0 blocking): the Lead's fixes, binding on the code round

Review: forge/specs/reviews/20261218-t-killed-spend-plan-review.md.

- P1: add the T1 case `refused row`: stage_start free_plan/0/1 + stage_session {free_plan, 0, session "unknown", cost "0.5", duration_s 2} -> `spend: unknown (0 of 1 known)` (Expected from: journal safeSession refuses "unknown"; the fallback writes `killed:free_plan/0/1`). M14 (`return err` for any non-nil sessionEvent error) joins the hand-back probes.
- P2: call skips `sessionEvent` when `res.Session == ""` (one line; the killed event of Q1 (a) already counts that launch), so a reply with no session no longer ends the runner on an input error. E24 (new): the stage_session row now precedes the journal's input checks; its cost is already bounded by launch.go (decimal or `unknown`), its session is the host's own id, the same value the runner keeps for resume; a value the journal refuses still reaches Spend as unknown through writeOwed's fallback (E13). Accepted.
- P3: E9 gains its cost and door: while the journal lock is held (a crashed holder's lock is never broken), every stop is refused with ErrBusy, whose text names the lock file and its deletion; the launch meanwhile runs at most to its wall cap, one launch of unplanned spend, the direction RULES Refusals and doors allows over a false number. E22 covers every runner row write, not only beats: a row write that expires at s.Wait while the ending holds the rows lock returns ErrBusy, the runner exits, the stale claim goes to a takeover, and owed writes `killed:` (unknown-safe).
- P4: the frame spec is forge/specs/20261125-forge2-light-factory-spec.md, section 1. Section 1 above and the commit name AR-25 (every stage state has a move), AR-27 and AR-28 (an unknown never passes).
- P5: section 12 lines: `base b510ad24 is behind origin/main: no overlap in free, journal or local`; `ask.go::consumed -- unchanged: the stage_session row still means the launch returned`; numeric Spend pins run_test.go (happy and cost worlds) -- unchanged, no Q1 path reaches them.
- P6: T1 `gated` is built as stage_start + stage_session {s-w, 0.5} + gate (a shape factory writers produce). The gate settles the launch, nothing is written, and the staged world has no journal event, so the stop prints `spend: unknown`. Under M5 (gate dropped from the closing kinds) the session row becomes the close, its event is written, and the print reads `spend: 0.5`: red.
