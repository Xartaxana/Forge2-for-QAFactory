# Code review: emergency stop, node N3 first half, dispatch Z2a (t-10969XKW)

Reviewed: 6777e623 (builder t-10968XKW) on 9b1014c6. Spec: `forge/specs/20261224-emergency-stop-spec-r4-n23.md` ("the spec"), N3 items 1 to 4 and 12. Paths without a root are under `factory/tools/`.

## Verdict lines

- Z2a, commit 6777e623: fit_with_fixes -- 0 blockers, 2 major, 3 minor in the diff, 1 gap in the dispatch split; all "fix before merge", none adds a function, a state or a write path
- 1, the clock: fit_with_fixes -- every interval rule holds; one arithmetic error reads 1 s low (finding 1)
- 2, the portion: fit_with_fixes -- the code is right, no test holds it for `work_seconds` (finding 2)
- 3, `why`: fit -- shown with its words, never as a number; an unknown counter gives line 12; the shipped counters are keys
- 4, `timing`: fit -- see Spot-checks
- 5, `status`: fit_with_fixes -- order, exclusions and "writes nothing" hold; whose word and the notes are untested (finding 3)
- 6, names for Z2b: fit_with_fixes -- all usable as they are; one piece of work has no owner (finding 6)
- 7, audit: fit_with_fixes -- 8 net code lines and 10 test lines can go (findings 1, 4, 5); the rest is the behaviour's own size
- 8, CI-only checks: fit -- run here, no hit
- 9, silent edge and `otherwise` answers: fit -- all the safe way
- tests: fit_with_fixes -- findings 2, 3, 5
- one road: fit -- no language, harness, project or case is named; counters are looked up by the data row's key
- factory node: fit -- `project differs:`, `free agent:` and the harness answer (W-662LOQ) stand in the spec's `otherwise` section and hold for this half: only the factory's own record is read
- otherwise: fit -- cases tried: an unknown row kind while resting and while working; an unknown counter; a `choice` that is a list (no panic, starts no portion); `at` a number, absent; a missing `gap_max`; no `start` row
- VARIETY: fit -- no axis value is read; nothing blocks
- DUPLICATION AND CONSISTENCY: fit -- none found: `dupl` at 100 and 45 names no pair with `ceiling.go`; by grep of `.Sub(` and `.Seconds()`, the near ones are `free/state.go::timing` (waits only) and `dashboard/page.go::timelines` (caps a gap too, over transcripts, a union of intervals); neither can be reused
- CODE QUALITY: fit_with_fixes -- an unreachable branch and a repeated tail (findings 4 and 1); longest new function 22 lines, nesting 3
- architecture: fit -- `awaitsPerson` has one writer and two readers; `state.go::at`, `kindRows`, `journal.StateClosed` are reused; no second reader of the record
- fit to RULES: fit, by my own reading -- the quoted hand-back holds no RULES pass and names no touched invariant, so there was no such claim to sample; the fix round's hand-back must carry both
- ratchets, exclusions, `remains:` doors: none added or raised
- class completeness: walked magnitude, sign, fraction, type, absence, order of rows and nesting of rest and untimed rows; the neighbour `timing` also sums floats but prints rounded (`%.0f`) and is compared with nothing, so it stays
- probe: 3 runs on a scratch repository -- 1 killed, 2 survived (findings 2 and 3)

## Findings

"Logic" = a new function, branch, state or write path. Findings 1, 2, 4 and 5 were applied together with 3 on a scratch copy: `go test ./tools/free` ok, `go vet` and `gofmt` silent, `errcheck` and `deadcode` no hit, `worked` at cognitive 11 (13 today).

**1. Major, fix before merge. `free/ceiling.go::worked`, `::gap`: a sum of float seconds reads one second low.** Input: `work_seconds` over rows at 0, 0.2, 0.9 and 1 s, now = 1 s. Output 0, expected 1. In my run, rows with nanosecond stamps spanning exactly 100 s read 99 in 6 of 20000 random records with 5 inner rows, and in 523 of 20000 with 30. Then `99 >= 100` is false and the stop comes one hand-out late.
Severity: the dispatch calls a low count that makes a ceiling late a blocker. I grade it major because the error is under a second and matters only when the true sum is an exact whole second; it cannot grow. That exact case is what Z2b's tests 3 and 6 build ("so the sum is exact"), so they would fail now and then. If the Lead reads the edge literally, this is the blocker.
Fix: sum `time.Duration`, and let `now` be the last row, which removes the repeated tail. Replace the three functions (with finding 4), and import `cmp`:
```go
// workSeconds is the time the factory worked in the portion; a record with no time holds none to count.
func workSeconds(c counted) (int, string) {
	sum, timed := worked(c.rs[c.from:], c.now, c.row.GapMax)
	if !timed {
		return 0, c.lines[ceilingNoTime]
	}
	return int(sum / time.Second), ""
}

// worked sums the intervals from each row with a time to the next, now being the last. An interval is left out when the
// factory rests at its start, or a row without a time inside it says it rests. timed: a row had a time. The sum is of whole
// nanoseconds: a sum of float seconds read 99 for exactly 100.
func worked(rs []Row, now time.Time, limit int) (sum time.Duration, timed bool) {
	var last time.Time
	rests, skip := false, false
	for _, r := range append(slices.Clip(rs), Row{"at": now.Format(time.RFC3339Nano)}) {
		if t := at(r); !t.IsZero() {
			timed = !last.IsZero()
			if timed && !skip {
				sum = min(sum+gap(last, t, limit), rows.CeilingMax*time.Second)
			}
			last, skip = t, false
		}
		if k := kindOf(r); slices.Contains(stateKinds, k) {
			rests = slices.Contains(awaitsPerson, k) || journal.StateClosed(k)
		}
		skip = skip || rests
	}
	return sum, timed
}

// gap is what one interval counts: nothing for a clock that stepped back, at most limit seconds (when the row has one).
func gap(from, to time.Time, limit int) time.Duration {
	return min(max(to.Sub(from), 0), time.Duration(cmp.Or(limit, rows.CeilingMax))*time.Second)
}
```
The cap inside the loop is needed: a Duration overflows after about ten of the largest gaps. Keep `cmp.Or`: a bare `limit` of 0 would count nothing, the dangerous way.
Test: in `ceiling_test.go::record` replace the `Atoi` branch by
```go
		if n, err := strconv.ParseFloat(when, 64); err == nil {
			row["at"] = base.Add(time.Duration(n * 1e9)).Format(time.RFC3339Nano)
```
and add to `TestCeilingCount` the row (red on today's code: `0 "", want 1 ""`)
```go
		{"work_seconds", "start@0 p@0.2 p@0.9 p@1", 1, 14400, 1, ""},
```
Logic: no.

**2. Major, fix before merge. `free/ceiling_test.go::TestCeilingCount`: no row holds the portion of `work_seconds`.** Probe 1 made `workSeconds` count the whole record (`c.rs[c.from:]` to `c.rs`) and the test stayed green. With that defect a request at its time ceiling would stop again right after its first brief, for ever. The two `stage_starts` rows cover only the other counter. The code is right today.
Fix, one row:
```go
		{"work_seconds", "start@0 p@60 dead_end@100 resumed/go_on@200 p@230", 230, 14400, 30, ""},
```
Logic: no.

**3. Minor, fix before merge. `free/ceiling_test.go::TestCeilingStatus`: every world has only package numbers and no unreadable word.** Probe 3 printed "the factory's default" for every ceiling and the test stayed green, so `status` could name the wrong owner of the person's number. The notes of N3 item 12 ("then the notes") are held by no row either: no world of the test has one.
Fix: one line after `rec, _ := record(...)`, and the expected words:
```go
		testpkg.Must(t, os.WriteFile(filepath.Join(s.Work, ceilingsFile), []byte(`{"kind":"ceiling","name":"stages","max":50}`+"\nx\n"), 0o600))
```
```go
	const note = "free: 1 ceiling line(s) in .light-factory/ceilings.jsonl cannot be read and hold nothing\n"
	const steps = "\nceiling: steps handed out: 1 of 50 (the person's word for this project)\n" + note
```
and `+ note` at the end of the `odd` row's `last`. Logic: no.

**4. Minor, fix before merge. `free/ceiling.go::workSeconds` reads the text row again and holds an unreachable branch.** `tallies` has already checked the same `linesRow` call, so the `err` branch cannot run, and if it did it would show an error text as a reason. Fix: in `counted` replace `items []rows.Assignment` by `lines []string // of part_why_ceiling`; in `tallies` pass `text.Lines` in place of `items`; in `TestCeilingCount`:
```go
	text := testpkg.Ok(linesRow(testpkg.Ok(rows.ReadAssignments(s.Package))(t), "part_why_ceiling", ceilingLines))(t)
```
in place of `items := ...`, and `text.Lines` in the `counted` literal. This changes a field that the spec's N3 item 1 names: the Lead edits that one word. Phase 2's counters get their words the same way. Logic: no, a branch goes.

**5. Minor, fix before merge. Two test cuts, weakest first.**
- `TestCeilingCount`: the row `start@0 p@28800, 28800, 14400, 14400` stands twice, word for word. Delete the second (1 line).
- `TestCeilingShippedCounters` (9 nonblank lines with its comment) is weaker than row 1 of `TestCeilingStatus`. That row prints the shipped table whole: a shipped row with an unknown counter would read "not counted" or add a third `ceiling: ` line, and either fails it. Delete it, and note in the spec's N2 test 1 "held by N3 row 19". Logic: no.

**6. Dispatch gap, for Z2b's dispatch before it starts (not a fix of this diff).** N2 item 3 ends "with `--task`, **[Z2]** also what is spent (N3 item 12)". The section Dispatches gives this neither to Z2a (N3 items 1 to 4 and 12) nor to Z2b (N3 items 5 to 11, N2 test 10), and `ceilingSet` does not print it. Add to Z2b: "N2 item 3, the [Z2] clause: with `--task`, `ceilingSet` prints line 9 and then calls `sayCeilings`, which prints the notes; without it, as today". Printing the notes in both places would say each twice. Owner: the Lead, in that dispatch.

## Audit: what goes and what stays

| cut | nonblank lines | adds logic |
|---|---|---|
| findings 1 and 4 together, `ceiling.go` | 335 to 327, -8 net | no |
| finding 5, tests | -10 | no |
| findings 1 to 3, tests added | +4; with the cuts the file goes 238 to 232 | no |

What stays: `counters` and `counted` (item 1), `portionStart`, `stageStarts`, `worked`, `gap`, `tally` and `tallies`, `counterLine` (the dispatch asks for one builder), `sayCeilings`. None repeats package code: `portionStart` cannot be `lastKind`, since it reads `choice`. About 125 code lines are the behaviour's own size; the estimate of 60 was low.

## Seam and class notes for Z2b

- `(*runner).ceiling(rs, st)` can call `tallies(r.s, r.items, r.rec, rs, time.Now())` and use `t.used >= t.Max` where `t.why == ""`, `t.used >= t.Max-t.Max/5`, `t.line` joined by `; ` for `spent` and the near line, `t.Name` for the row's field and `names`, and `t.GapMax` for line 13. It never needs `counterLine` itself.
- "No `stage_start` in the portion yet": `len(kindRows(rs[portionStart(rs):], "stage_start")) == 0`. The notes come back all the same, as item 5 wants. `since`: `rs[portionStart(rs)]["choice"] == "go_on"`.
- Reads per hand-out: the package table once, the project's file once; `r.items` is already in memory.
- Z2b adds constants for lines 3, 4, 5 and 13. Nothing else must change now.

## Spot-checks

- Clock, my table on a scratch copy, all as the spec: `running` after `resumed` 40 of 40; `stopped` then 390 s, 10; `waiting`, untimed `resumed`, then a row, 110 (the interval that starts at rest is out); 1.9 s gives 1; a `start` later than a `go_on` wins; neither gives 0. The builder's rows, read against item 3, cover AT, under and over `gap_max`, the tail, both rests, a step back, now before the last row, no time and the cap. The only sequences reading low are those of finding 1; none reads high.
- Silent edge: no `gap_max` counts the whole gap, so the stop comes earlier, the safe way; `rows.Ceilings` refuses such a row before that. The other two answers (an unknown kind is a point, another choice starts no portion) are the spec's own.
- `timing`: the only change is that a row of `awaitsPerson` counts, where only `waiting` did. A record with no `dead_end` takes the same path and prints the same bytes; "unknown" stays (`TestTimingUnknown` unedited and green). `timing` and `worked` read the one variable.
- `status`: `sayStopped` first, `sayCeilings` last, after `view` and `openedNote`; `listOpen` returns before it; `runnerLed` returns before any read; the test's snapshot holds "writes nothing". No other print calls `sayCeilings` (Grep: one caller), so no end print gains a line.
- `similar:` claim on `dashboard/page.go`: true, read at `timelines` and `active`.
- CI-only: `gocognit` highest `worked` 13 of 15; `errcheck -blank` no hit; `deadcode -test ./cmd/factory` no hit in `tools/free`; coverage of the new functions 75 to 100 % in the narrow run; `universality.py` (python3.12) no line for these files. `crap` was not run: estimate, no hit, since cyclomatic is low and coverage high.
- Line ends LF as `.gitattributes` asks; no Cyrillic in the commit (grep: 0).

## Trail

Read whole: the commit; the spec; r3 sections 1, 2, 6, 9, 10, 11; `ceiling.go`, `state.go`. In part: `free.go::status`, `::openedNote`; `next.go::hand`, `::door`; `run.go::runner`; `ask.go::linesRow`; `brief.go::fill`; `rows/free_stages.go` by grep; `dashboard/page.go`; the row `part_why_ceiling`; test helpers. `factory/RULES.md` whole.

Probes, `mutate_once.py --root <scratchpad>/t-10969XKW-1 --target factory/tools/free/ceiling.go --package tools/free` (a scratch repository of the copied tree, clean; each control passed; sha256 of `ceiling.go` after the runs equals the worktree's, a9e0b16f):

| # | test | old -> new | outcome |
|---|---|---|---|
| 1 | TestCeilingCount | `worked(c.rs[c.from:], c.now` -> `worked(c.rs, c.now` | survived |
| 2 | TestCeilingCount | `skip = skip \|\| rests` -> `skip = rests` | killed: `waiting@- resumed@- p@5000: 5000 "", want 0 ""` |
| 3 | TestCeilingStatus | `"whose": lines[t.whose]})` -> `"whose": lines[ceilingDefault]})` | survived |

Scratch copy `t-10969XKW-2`: my clock table and the fixes. New rows on the old code: `start@0 p@0.2 p@0.9 p@1: 0 "", want 1 ""`; with the fixes: `ok factory/tools/free 15.650s`. The worktree was only read; `git status --porcelain` there prints nothing.
