# Re-review t-10377LOQ: NL fix round (b5b09e82..208d618e)

Scope: only the NL fix diff on w/t-10377LOQ, head 208d618e. The diff touches `launch.go` and `launch_test.go`. Prior review: `forge/specs/reviews/20261216-t-10377LOQ-free-wave1-launch-journal-collect-review.md` (F1-F5). NP's shipped row was read in part C card NP (`forge/specs/20261216-free-stages-plan-amend.md`, `### NP`, build, first item).

## Verdict lines

NL: fit_with_fixes -- F1 to F5 are fixed. The Lead's two rulings match NP's shipped row (measured). The fix adds one defect: N1, a `resume_argv` with no slot silently drops the session id. N1 does not block NL's merge because no shipped row reaches it, but it must be fixed before NP. No finding blocks: 0 blocking.
F1: fixed -- `launch.go::Launch.Call` compares `m[typeKey]` with `l.Result.Type`. `launch.go::resultWord` is gone, and `typeKey` ("type") is the one code word, named in its comment. NP row {type "result", reply "result", ...} at 208d618e: reply="first" session="s1" cost="0.3". The same row at b5b09e82 gives reply="" (red-before, Trail)
F2: fixed -- `launch.go::Launch.Command` fills `%(session)s` in each `resume_argv` entry and appends nothing. The row `["--resume","s0","--tools=x"]` in `launch_test.go::TestCall` would fail on the old append
F3: fixed -- `launch.go::Launch.Cost` accepts a float64 only when it is >= 0 and finite, and a string only when it matches `decimalCost` (digits, optional fraction). Every value from the prior review now gives `unknown` (row in `launch_test.go::TestCost`). The neighbours of the same surface are still open: N3
F4: fixed -- `launch_test.go::TestShippedAndFixtureProfiles` checks `launch` or `yes|no|unknown` in the refusal. Probe M2 killed
F5: fixed -- `launch.go::Launch.Command` sets `cmd.Env = []string{}` before the loop. The row drops every name and expects an empty, non-nil Env. Probe M3 killed
rulings vs NP: fit -- NP's `result.type "result"` is now a value read from data, and NP's `resume_argv ["--resume","%(session)s"]` has its slot filled by `Command`. Both were measured with NP's field object (Trail). NP's `%(server)s` and `%(path)s` still need expanding: see the seam note
tests: fit_with_fixes -- probe M1 survived. Putting `"result"` back as a code literal is the exact F1 regression, and no row sees it, because every row uses a type value of `"result"` (N2). F2, F3, F4 and F5 have killing rows. No duplicate rows, and the file budget holds (one stub world)
one road: fit -- by the Lead's ruling, the line key `type` stays in code as the one door, named at `launch.go::typeKey`. The type value is data, so a host whose result line is `turn.completed` is now a data row
variety: fit -- an unknown or odd cost gives `unknown`, and nothing halts. N1 is a silent default on an odd `resume_argv`, so this line depends on N1 being fixed
duplication and consistency: fit_with_fixes -- `launch.go::decimalCost` is a second copy of the cost form check. The first is NJ's `journal.go::validCost` (w/t-10373LOQ, not on NL's base), so NL could not reuse it. The two copies already disagree (N3)
code quality: fit_with_fixes -- the doc comment on `launch.go::ResultFields` says "every name is data", but `Type` now holds a value (N4). The longest function is `Call` at about 50 lines; nesting is at most 3; no dead branch
architecture: fit_with_fixes -- the fix touches the AR-1 claim ("no harness word in code"), and the fix commit names no AR-n (N5, carried with F7 to the squash)
hygiene: fit -- LF everywhere (0 CR in `git show 208d618e`); 0 Cyrillic in the diff or the commit (control `анна` -> 4)
class completeness: surface 1 = the argv slot (F2). Walked: a slot present, no `resume_argv` (the row exists), a `resume_argv` without the slot (N1), and the id inserted as one argv element with no shell. Surface 2 = the cost text between NL and NJ (F3). Walked: sign, Inf/NaN, exponent, hex, negative zero (N3), magnitude and length against NJ's 32-character cap (N3), leading zeros ("00.10" passes both). Surface 3 = the result-line match (F1). Walked: the type value, the key name, an empty `Type` (it matches only `"type":""`; shipped rows are not confirmed)
probe: M1 survived, M2 killed, M3 killed (runner `forge/tools/mutate_once.py --root`, run on a scratch clone at 208d618e; controls green; the clone stayed clean after the runs)

## Findings

N1 (new, introduced by F2; does not block NL, fix before NP; file `launch.go::Launch.Command`). Input: `ResumeArgv ["--resume"]`, resume "s0". Output: args `["h","--resume"]` with no error (measured). Before the fix the id was appended, so the session now disappears without a word, and the harness either opens a fresh session or fails. That is a silent default on a point the card leaves silent. Fix: `launch.go::Launch.valid` refuses a non-empty `resume_argv` that has no `%(session)s` entry, naming the slot. The profile is then not loadable, `Confirmed` is false and nothing halts. Add one row in `launch_test.go::TestShippedAndFixtureProfiles`.

N2 (tests, fix before merge, non-blocking). Probe M1 (`m[typeKey] != "result"`) survived `TestCall`. Fix: one row in `launch_test.go::TestCall`: `stub(t,"two")` with `Result.Type` "assistant" gives Reply "" and cost `unknown`. The mutant matches the "result" lines and fails that row.

N3 (non-blocking; `launch.go::Launch.Cost`). Measured: float `-0` (also from JSON `{"c":-0}`) gives "-0". `1e-40` and `1e40` give strings of 42 and 41 characters, and a 40-digit string passes unchanged. NJ's `journal.go::validCost` refuses all of these ("-" is not a digit; `len(c) <= 32`), so `StageSession` would fail. The inputs are not physical, but this is the F3 class with two axes left open. Fix: return "0" for a zero, and return `unknown` when the text would be over 32 characters. Convergence to one cost form after NL and NJ both land is proposed as a node for the Lead's NX squash (owner: Lead).

N4 (non-blocking; `launch.go::ResultFields`). Doc comment fix: `type` is the value a result line carries; the other four are field names. Part B card NL still says "(`type`, `reply`, ... field names)". The Lead's ruling (a) should be written into that card at acceptance (owner: Lead).

N5 (non-blocking). The commit `208d618e` names neither AR-1 nor the rulings it applies. Carry this into the NX squash message together with F7.

## Seam notes

NP: `launch.go::sessionSlot` with `strings.ReplaceAll` is the only expander. NP's `%(server)s` (expanded once per server) and `%(path)s` should go through one expander next to it, not a second copy. If N1 is fixed in `valid`, NP's row with the slot passes it.

## Spot-checks

- NP row quote: `resume_argv` ["--resume","%(session)s"]; `result` {type "result", reply "result", session "session_id", cost "total_cost_usd", duration_ms "duration_ms"} (amend `### NP`, build).
- `%(` in non-test Go under factory/: 2 hits, both in `launch.go`, so no earlier expander exists to reuse. Positive control of the same shape: those hits themselves.

## Trail

Read: CLAUDE.md, critic rules, prior review, `git diff b5b09e82..208d618e`, `launch.go` and `launch_test.go` whole, `adapter.go::load`, card NP, NJ `journal.go::validCost`.

Mechanical re-run (worktree, after the last probe; status clean):
```
$ cd /home/user/wt/t-10377LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/host_adapter/ ./cmd/factory/
ok  	factory/tools/host_adapter	0.414s
ok  	factory/cmd/factory	0.683s
```
Red-before F1 (`git archive` byte copies in scratchpad/t-10377LOQ-2/{old,new} plus `zz_critic_test.go`; no product byte changed):
```
b5b09e82: NP row: reply="" session="" cost="unknown" dur=0 err=<nil>   --- FAIL: TestCriticF1
208d618e: NP row: reply="first" session="s1" cost="0.3" dur=1.5 err=<nil>   --- PASS
Cost(-0) = "-0"; Cost(1e-40) = "0.0000000000000000000000000000000000000001"; Cost(1e+40) = "1000...0" (41); Cost("00.10") = "00.10"
resume_argv without slot: args=["h" "--resume"] err=<nil>
json -0: Cost = "-0"
```
Probes (clone scratchpad/t-10377LOQ-2/clone at 208d618e, `git status --porcelain` empty before and after):
```
M1 launch.go  m[typeKey] != l.Result.Type -> m[typeKey] != "result"      TestCall: control PASS, mutant PASS  outcome: survived
M2 adapter.go ": launch must be an object" -> ": not a profile"           TestShippedAndFixtureProfiles: control PASS, mutant FAIL launch_test.go:143 "... not a profile ..."  outcome: killed
M3 launch.go  cmd.Env = []string{} // never nil -> // never nil           TestCall: control PASS, mutant FAIL launch_test.go:90 "env after dropping all: []"  outcome: killed
```
