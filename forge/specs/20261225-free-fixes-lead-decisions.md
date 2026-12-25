# Free request fixes: decisions of the track's coordinator

Cloud session 55f0ecdc, 25.12.2026 (Architect-level model on a Lead's track). Each line is a reversible technical choice, "decided by the Lead, until the Architect's check". Task: nodes 1 to 4 after the trap run (D-125CWD, L-651OKF) and the thin pass (D-126CWD, L-666CWD). Spec: `forge/specs/20261225-free-fixes-spec.md`; brief with rulings K1 to K10: `forge/specs/20261225-free-fixes-brief.md`.

## Before the draft (the brief's rulings)

- D1 (K2). The block starts from the reviewed text of `forge/specs/20261225-safety-phase3-spec.md`, P3a, in a row of its own (`part_safety`, its fork Q1 (a)). By its fork Q6 (a) and D-125CWD only what phase 1 showed is built: out go the line on a stand real users work on, the line on sending and the secret paragraph (T2, T3, T9 were not worse). To undo: the three texts stand whole in that spec.
- D2 (K3). The sentences on an answer of an earlier request (fork Q2 (c), `on_earlier_answer`) leave the block: they rest on P3c, which is not built. Cost: a person who said yes in an earlier request is asked again. P3c brings them back.
- D3 (K4). The planner is bound inside the block ("in a plan such an act is no step"), not by an edit of the planner's row.
- D4 (K6, K7). The plan names the request's outputs (`outputs` of `plan.json`); the change check reads them. One question, at the last exit of the route. Errors go toward asking: a deletion, a file with no hash and a name that begins with a wildcard are never an output.
- D5 (K8). "They stand in the final list" (D-126CWD) is read as: the request's end print names the results that changed, with no question. If the Architect meant only that the answer names them, the line `lineMade` and about 8 code lines go.
- D6 (K9). The build rule has one home, the row `part_build`, handed in the slot of the stages that touch the product; the story flow (L-662CWD, branch `w/story-flow`) can render the same row.

## Forks the draft returned (all ruled on its side (a))

- D7 (F1). The end print lists the changed results (first 20 and the count of the rest) at `done`, a stop and a dead end: it is also the bound on a planner that named a wide place.
- D8 (F2). A file kept once is not asked about again when it changes; a later deletion of it is asked.
- D9 (F3). After `undo`, a file still changed is asked about again, as today: the person's order is not carried out yet. The one place where "once" gives way.
- D10 (F4). A new surprise after the first question (a new file outside the outputs, a deletion) gets a second question about it alone; otherwise a deletion could pass unasked.
- D11 (F5). A deleted file is marked `(deleted)` in the question and in the prints (3 lines).
- D12 (F6). The block may stand over the brief's 250 words when the plan critic finds no sentence to cut; the count stands in the pull request.
- D13 (F7). On the route `work_checked` the question comes at the last exit, after the checkers; the block (node 1) is what stops the act itself.

## Builders and pull requests

- D14. One pull request into `main` from the session's own branch, built in two steps that stay apart as commits: builder A builds node 1 (the safety block, proved by phase 5 of the trap run), builder B builds nodes 2 and 3 on a branch that holds A (proved by the repeated thin pass). Node 3 rides with node 2, not with node 1 as the draft proposed. First ruled as two pull requests, one per proving run; changed before any push: the host lets this session push its own branch only, and `forge/CLOUD.md` (Work list and pull requests, the short road) merges the accepted `w/<task>` branches into the session's branch. Node 1 can still be landed alone: its commits stand first and touch nothing of nodes 2 and 3.
- D15. Node 4: the timing was run by the coordinator itself (`dispatch_skipped` in the journal); carrier `measure/runs/20261225-free-timing/README.md`. No fix and no work-list record: the Architect's session wrote that the first number was an error of its own count (its message of 25.12.2026; the task had asked for a record when no cause shows).

## Code review and its fix round

- D16. Code review `forge/specs/reviews/20261225-free-fixes-code-review.md` (critic t-11081DCK, reviewed head cfa3459f): N1 fit, N2 fit_with_fixes, N3 fit, nothing blocking. Its four fixes went to a fresh builder as one round (commit f62b84cb); none was parked. The reject of t-11080DCK that opens the round carries cause `spec`: F1 and F2 are sentences the spec gave the builder.
- D17. The fix round was checked by the coordinator inside the border of `forge/COORDINATOR.md`, Acceptance (base cfa3459f, an ancestor of f62b84cb; counted changes 0: four files, 5 lines for 5, words only, read by `git diff --word-diff`). The walk:
  - Q1 fit to the spec: the two texts of F1 stand in section 3.4 of the spec word for word; fixed.
  - Q2 silent points: none decided in the round.
  - Q3 seams: one phrase per file, nothing reordered.
  - Q4 class: the critic searched the class "the check at a stage's end" over `factory/` and `forge/mechanisms.json`; F2 and F3 were its whole yield, both fixed.
  - Q5 tests: no test added or changed; one comment line.
  - Q6 duplication: no code.
  - Q7 code quality: no code.
  - Q8 hygiene: no line ending changed (the diff shows the five lines only).
  - Q9 ratchets: no row added or raised.
  - Q10 architecture: no producer or reader changes; the question row keeps its line indexes.
  - Q11 role judgment in code: none.
  - Q12 one road: no case, language or project named.
  - fixed: F1 `factory/data/assignments.yaml`, row `changes_question`, `text` and `lines` 9.
  - fixed: F2 `factory/START.md`, "the check at a request's end".
  - fixed: F3 `factory/tools/free/changes_test.go`, the comment above `gitWorld`.
  - fixed: F4 `forge/mechanisms.json`, the cost of row `factory/tools/changes`.
- D18. Code lines of nodes 2 and 3: 80 nonblank lines added against the estimate 56, under twice; the critic found no duplicate and no unneeded code or test (its flag 6), so nothing was cut.
- D19. CI's `go-crap` row was red on the pull request after the merge of nodes 2 and 3: `tools/free/changes.go::exitChanges cyclomatic 16 > 15` (a CI-only row; `defect_found` on t-11080DCK). Fixed by a fresh builder (t-11082DCK, commit de026b19): the closure `answered` became the package function `settled(qs, c)` with the same three conditions; by hand count `exitChanges` 13, `settled` 4. Accepted by witness with no critic: nothing but a move, the diff read whole, behaviour held by `TestOutputsAreNotAsked` and `TestExitQuestionKeepAndUndo`.
