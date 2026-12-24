# Re-review: the fix round of the emergency stop, f7413bfb (t-10990XKW)

Reviewed: f7413bfb on 9da67632 only, against `20261224-emergency-stop-n3b-code-review.md`. Paths are under `factory/tools/`.

## Verdict lines

- fix round f7413bfb: fit_with_fixes -- 0 blocking; all seven fixes do what was asked; one test row is missing (finding 1)
- `doneSteps` old against new: fit -- equal on every sequence a request can write
- `ceilingSet` old against new: fit -- 360 runs equal
- tests: fit_with_fixes -- the changed tests can still fail; finding 1
- one road: fit -- no language, harness, project or case named
- factory node: fit -- no form, path or limit added; the node's answers stand in the spec
- otherwise: fit -- cases tried: an ordinary dead end at another stage (label rule below); any value of `ceiling` still marks a ceiling stop
- VARIETY: fit -- no axis value is read
- DUPLICATION AND CONSISTENCY: fit -- none found: `clone` 0; grep of `deadEnd(` gives one writer, two callers
- CODE QUALITY: fit -- one function fewer; `cognitive` 0, `errcheck` 0
- architecture: fit -- writers and readers unchanged; the hand-back names the invariants
- ratchets, exclusions, `remains:` doors: none touched
- class completeness: walked ceilings 0 to 5 on ten request shapes, the group axis, the write errors of `ceilingSet`
- probe: 3 mutants through the runner: 2 killed, 1 survived (my first draft of the row below, replaced)

## The fixes

1. fixed -- `free/ceiling_test.go`: six `turn` errors checked; `errcheck` 0 findings.
2. fixed -- `::TestCeilingLook`: the point row stands before the loop and after `go_on`. It can fail: the early return set to `false` is killed.
3. fixed -- `::TestCeilingWordOrder`: with 1.1 s of sleep before each call it passes; with the old record and the same sleeps it fails (`time at work: 1s`), so it still sees counted time.
4. fixed -- `free/free.go::resume`: the text is the asked one, word for word.
5. fixed -- `free/ceiling.go`: `failedAfter` is gone, `doneSteps` is one pass, `ceilingSet` prints as asked.
6. fixed -- `forge/mechanisms.json`: both rows; 5 stage rows, 2 ceiling rows, 14 nonblank lines counted; the named tests exist.
7. fixed -- the hand-back has the three RULES headings and the invariants.

Not asked by the verdict: nothing. The doc comment of `doneSteps` follows its body.

## Question 2: the two bodies of `doneSteps`

- Real rows: both bodies ran on every prefix of every rows file read by the whole `./tools/free` suite plus 60 walks: 18,252 reads, 508 distinct sequences, 0 differences.
- Generated: all 1,948,717 sequences of up to 6 rows. 302,688 differ; none of the 269,269 a request can write does.
- They differ in two shapes, neither writable:
  - `gate free_plan, stage_start, dead_end free_plan`: old keeps "planning", new drops it. The planner is not gated again after a pass: a reply to the last stage's list goes to the work stage (`ask.go::takerOf`), and each `retry` follows a failed gate.
  - `gate free_check group 1, dead_end free_check`: old drops "checking 1", new keeps it.
- The group: a `dead_end` row carries none, so its label is the bare "checking" and never matches "checking 1". This is harmless today: only `run.go::planLeft` writes an ordinary dead end, for the planner, which has no group. In older versions other stages' dead ends came from the runner, whose requests are refused.

## Question 3: probe B

Yes, reachable. A reply to the open list hands "doing the work" again after its gate; the ceiling stops that hand-out; after `go_on` the gate returns the stage and the ceiling stops again. The second question must still name "doing the work". One stop is not enough: the list is built before the stop's own row is written.

## Findings

**1. Minor, fix before merge, does not block. `free/ceiling_test.go::TestCeilingStopsAndGoesOn`: nothing holds that a ceiling stop takes no finished stage back.** With `|| isCeilingStop(r)` dropped, the person reads "Done so far: planning, checking 1, checking 2." and the suite stays green. The gap is older than this fix.
Fix: add at the end of the function (green on the head, kills the mutant; `vet`, `gofmt`, `errcheck`, `cognitive`, `clone` clean). Logic: no.

```go
	s, rec = listWorld(t, []any{"a?"}, false) // a stage that passed its gate, stopped when handed again and then returned: it stays done
	walk(t, s, rec)
	ok(t, s, rec, "ceiling", "--set", "stages=1")
	saidQ(t, s, rec, 1, "yes")
	walk(t, s, rec)
	ok(t, s, rec, "resume", "--choice", "go_on")
	walk(t, s, rec)
	rs = testpkg.Ok(readRows(s, rec))(t)
	if q := str(last(t, s, rec, "dead_end")["question"]); len(kindRows(rs, "dead_end")) != 2 || !strings.Contains(q, "Done so far: planning, doing the work, checking 1, checking 2.") {
		t.Errorf("a stage handed again: %v\n%s", kinds(rs), q)
	}
```

Expected value from: the meaning of "Done so far", the stages that passed a gate.

## Trail

Read: the diff, the verdict and `factory/RULES.md` whole; `free/ceiling.go`, `next.go`, `state.go`; parts of `run.go`, `free.go`, `ask.go` and the tests; `deadEnd` callers at 1f52d40a, cb8b3440, bfb3ec9a.

- Clone 1, at f7413bfb: `go test -count=1 ./tools/free ./tools/stop ./cmd/factory ./tools/rows` -> ok 19.255s, 0.027s, 0.807s, 0.093s; `vet`, `gofmt` silent; `mechanisms.json` parses
- Scratch tests there: `TestZZFuzz` -> `sequences 1948717, differ 302688; writable 269269, differ 0`; `TestZZSet` -> `cases 360`, PASS (10 worlds, 6 words, with and without `--task`, no write error or one at write 1 or 2; output, error and files compared, times and ids masked); the suite with the comparison in `readRows` -> ok 54.163s, `18252 same`
- Clone 2 (`mutate_once.py`, controls green): `if false {`, `TestCeilingLook` -> killed; `kind != "dead_end"`, `TestCeilingStopsAndGoesOn` with a one-stop row -> survived, with the row above -> killed; `./tools/free` with the row -> ok 18.851s
- During the review the branch moved to 4b7e1571 (two `readonly_test.go` files, not reviewed). Clone 2 was made after that; `ceiling.go` and `free.go` are the same there.
- Not done: no CI run read. `/home/user/wt/merge` was not written to.
