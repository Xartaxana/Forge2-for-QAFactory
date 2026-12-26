# Re-review of the fix round: an answer after the end (L-664CWD), task t-11085JOR

Reviewed: `e2182a98..8b08c034` (four files) against the section Fixes of `20261225-late-answer-code.md`. Nothing else is judged again. Paths are under `factory/tools/free/`.

Overall: **fit**, 0 blocking, no new fix.

## Findings: the five fixes

1. `save_test.go::TestStaleRows`: fit -- fixed as written. Only the source of the third seeded row changed, to `late-answer:r-old`; the expected count stays. Probe 1 proves the row now guards `save.go::ending`.
2. `late.go::saidLate`, `lateQuestion`: fit -- fixed as written. The cut stands once, at the call of `AddLate`, so it covers `--asked` and a numbered question alike; a question with no such line passes unchanged (test calls 1 to 3). A question that is only that line becomes empty and is refused by `lateText`. The comment and the test's fifth call are as asked. Probe 2 kills on both roads.
3. `next.go::questionArg`: fit -- fixed as written. The refusal stands once in the package, same words; both callers return its error, and `late.go` no longer imports `strconv`. On a request not ended, `said` behaves as before: same condition, same refusal, same call of `saidQuestion`.
4. `next.go::saidFlags`: fit -- the review's words exactly.
5. `late_test.go::TestLateRefusalsWriteNothing`: fit -- fixed as written. The dropped row had the same input as the row that stays (`store`, `garbage`), so no refusal case is lost. Its words `nothing was kept` are now asked by the 2001-byte row, and the one `fmt.Errorf` in `saidLate` heads both refusals.

beyond the five: nothing -- every changed line belongs to one of them; the comment over `questionArg` is the first review's own text.

## Seam and class notes

class completeness: walked both ways to name a question (fix 2), both callers of the refusal (fix 3), `said` on a live request, and `saidPage`, whose own flag parse is unchanged.
tests (Q5): fit -- one row fewer, no new row, two probes killed.
DUPLICATION AND CONSISTENCY (Q6): fit -- none found: `stands alone (with` grepped over `factory`, one refusal and one comment in `next.go`.
CODE QUALITY (Q7): fit -- none found: `gofmt -l tools/free` and `go vet ./tools/free` silent; `questionArg` is 7 lines.
one road (Q12): fit -- no language, project or case is named in the diff.
factory node: fit -- the diff changes none of the node's answers that the first review judged.
otherwise: fit -- tried: `--asked` with only the agent's line (refused as empty, by reading); `--question x` on an ended and a live request (one refusal, by reading).
replacement texts: none.

The proposed node of the first review (the P3a sentence) is not in this diff and was not to be; it stays with the owner named there.

## Trail

- Read: the first review whole; the fix diff whole; `knowledge/late.go` whole; `late.go` from `forAgent` to its end; `saidFlags`, `said`, `questionArg`; `ending`; the two late tests the diff touches.
- The DoD command, once, in the worktree:
  ```text
  ok  	factory/tools/free	40.408s
  ok  	factory/tools/knowledge	(cached)
  ```
- Control, uncached, in a throwaway clone at 8b08c034: `go test -count=1 ./tools/free -run 'TestStaleRows|TestLate|TestAsked|TestAskAndSaid' -v` -> 8 tests PASS, 0.398s.
- Probes by `mutate_once.py --root <that clone>`, each with its own green control:
  1. `ending` back to `knowledge.Cited` -> `outcome: killed` in `TestStaleRows` (save_test.go:337: "no deploys" printed as `no longer kept (moved)`). The first review could not run this one.
  2. `saidLate` without the cut -> `outcome: killed` in `TestLateAnswerChangesNothingHanded` (row 5 for `--asked`, and the stored permission's row).
- `git status --porcelain` prints nothing in the clone and in the worktree afterwards.
- One command of mine held a `git checkout` for the clone and was refused by the hook `foreign_write`; nothing of it ran, and the clone was made without a checkout.
- Not run: CI, ratchets, any stage.
