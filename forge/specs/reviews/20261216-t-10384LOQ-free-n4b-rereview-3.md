# t-10384LOQ N4b, re-review 3 (fix diff c3fc1185..b2a4d221)

Gate: diff. Under re-review: forge/specs/reviews/20261216-t-10384LOQ-free-n4b-rereview-2.md (R7 blocker, R8 fix before merge). Clone: scratchpad/t-10384LOQ-5/repo at b2a4d221. `git status --porcelain` printed nothing before and after the probes.

## Verdict

- N4b fix round 3: fit -- R7 and R8 are fixed. This diff adds no new finding. 0 blocking findings.
- R7: fixed: free.go::resume, `case road != "launched" && choice != "stop":` and the updated docstring. The test is run_test.go TestWaitStatusRunAreReadOnly: the oddEnd rows (retry and without are refused with the sha unchanged, and stop gives `state: stopped` plus the debt). Probe 1 (the fix reverted) is killed at run_test.go:727.
- R8: fixed: run_test.go TestResumeRetryAndRefusals reads the error of `s.Locked` and calls t.Fatal before `<-done`. All 5 knowledge adds (run_test.go:415, 474, 799, 819, 822) go through `added` (run_test.go:830-835), which uses t.Helper and t.Fatal. `grep knowledge.Run run_test.go` finds only the helper's add and the `set parallel_max` at 429, whose result was already read.
- The 16 unread fixture writes: droppable. They are not the R8 class (ruling below). Line for the Lead: `dropped: the 16 unread appendRow/os.WriteFile results in run_test.go are not R8's class -- each appendRow's effect is read by the next assertion, so a refused append turns the row red; the os.WriteFile calls write the test's own 0600 temp/record files, which only the environment can refuse, never a code change`.
- tests (Q5): fit -- I ran 2 probes and both were killed against a green control. The new rows sit inside an existing world, so no new world or file was added and there is no duplicate row.
- one road: fit -- the diff narrows one refusal by the choice. It adds no branch on a language, project or road name: `unknownRoad` is still the one refusal text, shared with runnable.
- factory node: fit -- the commit says `project differs: n/a -- package-internal` and `free agent: S8F, unchanged by this round`. The node is unchanged by this round.
- VARIETY: fit -- an unknown road value no longer blocks the person's `stop`. retry and without stay refused and name the status door. That is not a silent default and it does not hand the work to a person, because both imply a leader the record does not name.
- DUPLICATION AND CONSISTENCY: fit -- `added` replaces 5 copies of one call shape, 2 checked and 3 unchecked, with one helper. I grepped `knowledge.Run(` in factory/tools/free/*_test.go and found no second helper.
- CODE QUALITY: fit -- free.go changes by 1 condition and 2 docstring lines. The test helper has 4 lines at nesting 1. No dead branch, no unread result in the changed lines, no CRLF.
- class completeness: I walked resume's choice-by-road matrix and its refusals. See Seam and class notes.
- probe: 2 runs through forge/tools/mutate_once.py --root <clone>. Both were killed, each next to a green control (Trail).

## Findings

None blocking and none non-blocking in this diff.

Ruling on the 16 unread fixture writes (run_test.go: appendRow at 238, 622, 779, 800, 801, 823; os.WriteFile at 185, 191, 195, 249, 266, 342, 802, 810, 852, 880). The card added all 16: they are `+` lines in `git diff d536c9f5 HEAD`, the branch base. This fix diff added none of them.
- R8's class is an unread result whose failure turns a guard row false-green or hangs the test, and whose failure can come from code under change. A refused `knowledge add` (a new required flag) left the store empty, and R3's row then passed with the `m == 0` guard deleted. An `s.Locked` ErrBusy hung the test for 10 minutes.
- appendRow (6 sites): the next assertion reads each row's effect.
  - 238: the error must name `"waiting"`.
  - 622: `debt: checking: a gap`.
  - 779: the last kind must be `resumed`.
  - 800 and 801: `knowledge written: KN-1` and `not saved (path): ...`.
  - 823: `0 of 1`. Without KN-2's row the line would count 2.
  - So a refused append (ErrClaimLost, ErrBusy) turns the row red. It cannot pass falsely.
- os.WriteFile (10 sites): the targets are the test's own files in t.TempDir() or the record directory. The store creates those 0600 for the owner (tools/local/store.go:190), so only the environment can refuse the write, never a code change.
  - 8 of the 10 are followed by a positive check of their effect (the grant refusal text, `dead`, the stub's dead_end `why`, `question open: ...`, the doubt file count).
  - 266 and 810 could pass vacuously, but only if a write into a directory the test just created fails. Every other step of the same world would fail on that disk first.
- So this is not the same class, and it is droppable with the line above. Fixing it would add 16 `if err` blocks with no failure scenario behind them. That is the opposite of the owner's ask that tests be the necessary ones.

## Seam and class notes

Resume, traced (free.go:271-330):
- `stop` on an unknown road: case 1 is false (the road is not led/solo). Case 2 is false (the choice is stop). Case 3 is false (it is neither retry nor without). The code leaves the switch into the end branch, which claims `stopped` with `again` and calls view. Correct.
- `without` on an unknown road: case 2 refuses. Correct, and probe 2 confirms the row guards it.
- stop on led/solo: `break`. Stop on launched: falls through. Both are unchanged.

The other refusals in resume:
- "not at a dead end" (a state with no dead_end has its own doors).
- "not offered". It cannot close the only way out: the one writer of dead_end (run.go:641) takes its choices from choicesFor, which always appends `stop` (run.go:612).

Neighbour outside resume: runnable refuses `run` on an unknown road. This is unchanged and is R2's ruling, because a takeover would spawn as if launched. It is not the same class as R7, because `run` reads the road and `stop` does not. A stale `running` has no `stop` verb on any road, so the unknown road removes no exit that other roads have.

Seams: the fix diff touches only free.go::resume (1 condition) and run_test.go. Nothing is reordered, and no file of another node is touched.

## Spot-checks

- The builder's claim "red on c3fc1185" is reproduced by probe 1, which restores c3fc1185's line on the b2a4d221 tests. The FAIL is at run_test.go:727 with the `not known to run` refusal. It is not an import or collection error.
- The Locked fix, traced: on ErrBusy, fn never runs, t.Fatal fires and `<-done` is never reached. If writeRow fails inside fn, the goroutine already started and sends into the buffered channel (cap 1), so it does not leak.
- The oddEnd stop row also checks `debt: checking: a gap`. The end branch is road-independent and run_test.go:623 already checks the debt print. This is one more substring in the same row, not a second row, and it adds no run time. It is not a finding.
- CRLF: `grep -c $'\r'` over the diff gives 0.
- Cyrillic: a Python [U+0400-U+04FF] count gives 0 for the diff and 0 for the commit message, and 4 on the positive control `тест`.
- The commit names the invariants it touches: way out / identity and evidence, refusals and doors, universality, writing factory code, one action one way. They match the diff.

## Trail

Read:
- the re-review 2 verdict, whole
- `git diff c3fc1185 b2a4d221` (2 files, +30 -18) and the commit message
- free.go:266-330
- state.go:105-135 and 240-262
- run.go:598-613
- run_test.go: 180-200, 234-256, 260-272, 336-348, 618-626, 775-790, 800-815, 846-860, 874-892
- the tools/local/store.go file modes (grep)

Control run, then probe 1 (`GOTOOLCHAIN=go1.26.12 python3 -B forge/tools/mutate_once.py --root <clone> --target factory/tools/free/free.go --old 'case road != "launched" && choice != "stop":' --new 'case road != "launched":' --package tools/free --test TestWaitStatusRunAreReadOnly`):
```
control: TestWaitStatusRunAreReadOnly
--- PASS: TestWaitStatusRunAreReadOnly (1.13s)
mutant: TestWaitStatusRunAreReadOnly
    run_test.go:727: stop on an unknown road: free: the road "weird" of this request is not known to run; see factory free status --task r-71eace00
--- FAIL: TestWaitStatusRunAreReadOnly (1.12s)
outcome: killed
```
After probe 1, the sha256 of free.go equals `git show HEAD:` (5e6d8176...) and the status is empty.

Probe 2 (`--new 'case road != "launched" && choice == "retry":'`, same test):
```
    run_test.go:722: resume --choice without on r-06b3596f: <nil>
    run_test.go:727: stop on an unknown road: free: the request is not at a dead end; see factory free status --task r-06b3596f
--- FAIL: TestWaitStatusRunAreReadOnly (1.14s)
outcome: killed
```
The status after it is empty.

DoD run (`cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/collect/ ./tools/rows/ ./cmd/factory/`), run before the probes on the clean b2a4d221:
```
ok  	factory/tools/free	18.844s
ok  	factory/tools/collect	0.118s
ok  	factory/tools/rows	0.603s
ok  	factory/cmd/factory	0.631s
```
