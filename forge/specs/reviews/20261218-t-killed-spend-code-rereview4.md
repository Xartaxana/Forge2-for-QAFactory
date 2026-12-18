# Code re-review t-10451LOQ: killed spend, round 4 (fix diff 6f78517b..53b62c5f) against review 3 F1 and F2

Scope: re-review: tier. Only F1 and F2 of forge/specs/reviews/20261218-t-killed-spend-code-review3.md are judged against `git diff 6f78517b..53b62c5f` (run_test.go +14 -2, no production change). Review 3's F3 (commit message) is the Lead's merge-commit fix and is out of scope here.

## Verdict lines

- verdict: fit -- 0 blocking findings, 0 fixes
- F1 (T2 hash clause, run_test.go:1239-1244): fit -- `mid := sum(t, rec, s)` is read after the `s.Locked` block and before the second stop, and the test fails on `!errors.Is(inner, local.ErrBusy) || mid != before`. This is review 3's first fix option as written. Probe 1 (M7) is killed by this clause at 1240 with `stages.jsonl changed: true`, not by the second stop. The Fatalf text says what the body checks.
- drop of `sum(t, rec, s) == before` after the second stop: fit -- the dropped clause only asserted "the second stop changed stages.jsonl", and review 3 found it always false on correct code. Its behaviour is still checked in two places. (a) `mid != before` now proves that the refused stop left stages.jsonl byte-equal to the `staged(..., "launched", time.Hour, start)` world. The table row "stale running" (run_test.go:1204, asserted at 1214-1219) builds the same world and asserts `state: stopped`, then a following stop refused with `has ended (stopped)` and the hash unchanged. That is stronger than "the hash changed". (b) In T2, `spend: unknown (0 of 1 known)` after the second stop shows that exactly one killed event was written, so the busy stop wrote no journal event. Nothing is lost.
- F2 (no-session row, run_test.go:283-291): fit -- the row patches happy's `"session": "s-plan"` to `""`; its reply stays. It expects `Must(runStages)` and Spend `unknown (4 of 5 known)`. Source: happy.json has four session templates (s-plan, s-exec, s-final, and `s-chk%GROUP%` once per group). T6 counts five read sessions for a happy run plus the dead launch: `unknown (5 of 6 known)` at run_test.go:817. Both of P2's halves are killed. Probe 2 removes the skip and dies at 288 with `refused: check the session identity and event fields before recording`. Probe 3 removes the killed event and dies at 290 with `"1.2"`. `patched` fails on a missing needle (run_test.go:379), so the row cannot pass vacuously.
- tests (Q5): fit -- 3 of 3 probes killed, each against a green control in the same tree. There is no new file and no duplicate row: review 3's grep for a no-session row found 0 hits before this diff. The row adds one host world inside the existing function. Every expected value has a source.
- DUPLICATION AND CONSISTENCY: none found -- the row reuses `host`, `patched`, `setup`, `runStages` and `journal.Spend`, and T2 reuses `sum`. No reader or helper is re-implemented.
- CODE QUALITY: none found -- 14 lines; nesting stays at 1; no dead branch. The Fatalf ends a function in which nothing runs after the check.
- one road: n/a -- the diff is test-only and no shared mechanism is reached.
- factory node: n/a -- this is a fix round of test rows, not a new node.
- VARIETY: n/a -- no production code changed.
- class completeness: the sibling of F1 is the same "read after the act" shape in the table loop (run_test.go:1217-1218). There `before` is read before the act and `sum` after it, which is correct. For F2, both halves of P2's no-session path were walked: the skip (probe 2) and the killed event (probe 3). The neighbour, a reply-less and session-less result, goes through `died` (run.go:827). That path is T8's, and probe 3's kill at 281 shows T8 covers it.

## Findings

None.

## Spot-checks

- builder claim "M7 killed at run_test.go:1240 with `stages.jsonl changed: true`": reproduced (probe 1).
- builder claim "skip-line mutant killed at run_test.go:288": reproduced (probe 2).
- builder claim "expected value from happy's five sessions": checked against happy.json and T6. The grep of `"session": *"[^"]*"` prints 4 templates, and the per-group one makes 5 sessions as T6 counts them; positive control: the same grep finds `"reply"` 4 times. The expected value is T6's five sessions, with free_plan moved from known to killed.

## Trail

- `git status --porcelain` printed nothing before the probes and after each one.
- `git diff 6f78517b..53b62c5f` read whole. Also read: run_test.go:262-291, 375-387, 731-737, 1195-1245; free.go:425-462 (answerAt, ending); run.go:320-345, 805-840; review 3 F1-F3; factory/RULES.md headings, and Measurement and money read for the measurer line.
- DoD: `cd factory && go test -count=1 ./tools/free/... && go vet ./tools/free/...` printed `ok factory/tools/free 40.955s`, then vet printed nothing, exit 0.
- probe 1: `mutate_once.py --root /home/user/wt/t-10451LOQ --target factory/tools/free/free.go --test TestStopAtEveryState`. It changes `ending` to `return nil` and moves `writeOwed(s, rec, rs)` after `claim(...)`. Control PASS. Mutant: `run_test.go:1240: a stop with the journal held: record busy: ... stages.jsonl changed: true`. outcome: killed
- probe 2: `--target factory/tools/free/run.go --test TestDeadEndsAndEntry`, replacing `err != nil || res.Session == "" { // no session` with `err != nil { // no session`. Control PASS. Mutant: `run_test.go:288: refused: check the session identity and event fields before recording`. outcome: killed
- probe 3: same target and test, replacing `hostadapter.ErrCancelled) || err == nil && res.Session == "" {` with `hostadapter.ErrCancelled) {`. Control PASS. Mutant: `run_test.go:281: ... "unknown"` and `run_test.go:290: Spend after a reply with no session: "1.2"`. outcome: killed
