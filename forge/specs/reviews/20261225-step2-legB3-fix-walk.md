# Walk of the last round of story flow step 2, leg B3 (t-11040EEQ)

Read by the Lead: the diff dd985f32..1dac0552 (two files, 18 lines added, 7 removed) against finding N1 of `forge/specs/reviews/20261225-step2-legB3-code-r2.md`.

- N1, done: `factory/tools/free/story_gate.go::sayFound` prints each problem through `knowledge.OneLine`; each line of `r.seen` passes `OneLine` before `seenText` builds the block, and the block's own header, a text of the factory, is no longer masked. The runner of `ExitCheck` is made for the one call and writes nothing, so the change of `r.seen` in place reaches no row.
- The test row: `story_gate_test.go::TestExitCheck`, at `report`, writes `save.json` twice (the fixture's literal, then `Bearer`, a line end and a 32-character token as `tests[0].level` with `passed: -1`) under the shipped secret table laid over the fixture's, and holds that the output names `passed` of `tests`, returns an error and holds neither secret. The builder saw it red before the fix with the token on the printed line. The call's error is checked (errcheck 0).
- No product logic beyond the one call: nothing a gate judges or writes changed; `run.go` is not in the diff.
- Sibling reported and left: `free/state.go` prints a stored question and `why it stopped` through `knowledge.Redacted` in `free status`. Both lines are main's free road, unchanged by this step, and joining their lines would change a free request's print: a record for the Lead with its executor, not this round.

Witness, on 1dac0552: `go build ./... && go vet ./... && go test -count=1 ./...` in `factory/` gives `ok` for all 18 packages; `go_checks.py` fmt, cognitive, dead, staticcheck and errcheck give 0 findings each; `universality.py` exits 0.
