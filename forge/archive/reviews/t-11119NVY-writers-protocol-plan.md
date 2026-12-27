# Review t-11119NVY: plan of the TLA+ model of the parallel-writers protocol (plan gate, L-677NVY)

forge/specs/20261226-writers-protocol-plan.md: blocker -- P3, P5 and P4 as worded are false of today's code, P2's own control (a) does not break it, and the "outside" table hides three races reproduced on the real tools. The approach is sound; sections 2 to 4 need one rewrite.
failure_class: spec

Plan lines are those of a0215fa5; `P:<n>` is a line of the plan. E1 to E9 and T1 are experiments in the scratchpad (Trail), run on the real tools in throwaway repositories.

## Findings

### Blocking

1. **P5 is red on the real protocol as soon as Merge is on (P:77).** E4: two clones each ran `dispatch.py new` on path `p`, both exit 0; after `git pull`, `journal.py open` in one root lists `t-9KZK PREPARED` and `t-9WHK PREPARED`, both holding `p`. P:95 admits the case, yet P5 is stated over every state. Likewise clone A accepts t, B (holding t's prepare) dispatches it, they merge: a dispatch stands after an accept. The plan's error, not the tools'. Fix: judge at the write (R5 below).
2. **P5 also hides a real defect: same-second lines of two sessions (P:89).** `journal.py::load` sorts by `(ts, file, line)`, `ts` has whole seconds, and `::states` and `dispatch.py::collect` replay that order, not the write order. E1: session `zz` rejects t-9, session `aa` re-prepares it on `p` in the same second (exit 0). The sort puts `aa` first, so t-9 reads closed; session `bb` then prepares t-10 on `p` (exit 0), and the dispatch of t-9 is refused as closed. P:89 dismisses "`ts` order" because "a refusal writes nothing"; no refusal is involved here. No journal has it yet (0 task-and-second pairs in two files; control: 29 tasks do span two files, 12,034 lines). Clock skew between clones widens it (not run). Fix: model a line's key as (second, session, n) and handle the defect by the plan's own rule (P:79), or name it outside with this path and a record.
3. **P3 is false of the code (P:75).** "Every write that succeeded (... a holder) is still in the root's files after any later step": a take-over replaces `by`, and `worklist.py::state_fields` pops it on close. TLC goes red on Take, TakeOver. Fix: R3.
4. **P2's control (a) does not break P2 as stated (P:74).** With no list lock the second whole-file write drops the first take *and its history entry*, so the list holds no trace. T1, a 20-line model of that race: the invariant read "in that list's history" ends at exit 0, no error; with a history variable of the takes that succeeded it ends at exit 12. The first half ("has one holder") is always true, since `by` is one field. Also `worklist.py::hist` writes no session on a take, so a judge of real files cannot tell whose take an entry is. Fix: R2.
5. **P1 to P5 need variables the state table does not have (P:31-36).** "Issue events", "every write that succeeded", "keeps ... of both sides", "changes nothing" and "follows an accept" speak of the past or of a step; lines "joined as sets" have no order. The spike had `issued`; the plan dropped it. Fix: add history variables to the table: `issued`, `wrote` (facts of calls that exited 0) and `broken` (set by an action that breaks a rule at the write or merge).
6. **P4's control does not break P4 as stated (P:76).** The statement covers records, history entries and lines. "Ours wins when both sides changed" on the state group keeps all three, because history is still appended; what is lost is a field, which P4 does not name. Fix: R4.
7. **P4 is violated today by two equal entries (P:47, P:76).** `worklist.py::merge_appended` compares entries by value and count, and a take's entry is only date (seconds), from, to, note. E8: both sides add one equal entry, one remains, no problem reported. E5: `s1` and `s2` took one record in two clones, their entries equal (one second); after `s1`'s release the merge exits 0, the record is `in_work` by `s2`, and its history ends `in_work -> open`: `s2`'s take entry is gone. Fix: the model's entry carries no session; the plan then either keeps this as a named residual or gives the entry its session (a small node). The replayed rows must not depend on the second they run in: give every take and note its own text.
8. **Two roots already merge criss-cross (P:92, F8).** The cited review says so itself: "a criss-cross arises when A lands M while M lands A" (archive, landing r4 review, F3). E7: two clones, each merging the other's earlier tip, have 2 merge bases. E4b: each side took and released, each merged the other's *take* commit; the final merge prints `conflict: ... state: changed on both sides` from git's inner driver call, yet exits 0, and the holder flips from `s2` to `s1`, who had released the record. A phantom hold, no take-over. Cause: the model's Merge takes the other root's live state, while git takes a commit that may lag. Fix: finding (c).
9. **One actor per session leaves out the race the journal lock alone prevents (P:49, P:73).** The rules tell a worker and the Lead to send independent calls in one message, so one session runs two `dispatch.py new` at once, with one tag. E6, lock patched out: two such calls issued the same id in 9 of 10 rounds. P1's only control is "no tag"; the spike's `nolock` control was dropped. Fix: at least one session with two processes, and a P1 control "tag kept, no lock".
10. **The assumption "a session stays in one root, and a root never loses its lines" is used and not named (P:53-61).** E3: one session, two clones: `t-9KZK` twice. E2: one shared checkout, `s1` issues and commits on branch x, the checkout moves to branch y cut from main, `s1` issues again: `t-9KZK` twice, and merging x stops on a conflict in `s1.jsonl`. Both break P1 with distinct tags. Fix: assumption A3 with these two cases, `discipline`, and a record if the Lead wants a guard.
11. **Measured rows of the protocol are missing from both the model and the table (P:16, P:88).** The README's 15 protocol rows include: two records with one queue `number` after two clones each added (`give_number`, still only a warning), three pre-push refusals against a base not held, a dirty store blocking a merge. None is in P1 to P5 or in "outside". P:16 counts the `number` row as "issue of an id"; it is not, so P1 covers 7 rows, not 8. P:88 says "10 of the 25" but names kinds that make 7; missing: the CI lock failure, the ours merge of 27 code files, commit K1. Fix: a row for each.
12. **Three concurrent tests can pass with the lock gone (P:74, 75, 77).** See (d).

### Fix in the same round, not blocking

13. P:102, `tlc.py::run_one`: a control passes on exit 12 whichever invariant broke. Each control row names its invariant and the runner looks for it in TLC's output. Non-control runs need a sign that Merge, a refused merge and TakeOver were reached (`-coverage`, or a witness run); otherwise a bound of two steps can make them empty.
14. P:44: "nothing follows an accept" is false: `journal.py::judge` writes a late accept or reject, and an accept of an id never prepared (`test_journal_concurrent_writers` does that). A dispatch on an `open` or `pending` task is legal too.
15. P:46: "a write to a record another session holds is refused" is false for `cmd_repeat` (E9: exit 0) and `cmd_owner_set`, which never call `hold_refused`, and for a renumber by `set_number`. Name them outside.
16. P:43: the held paths are not "an open task's paths" but `dispatch.py::collect`'s: the newest list per role since the last close. A narrower second header frees a path. State the simplification.
17. P:47, "a refusal changes nothing": true of the work list only. E5: during the stopped merge the other clone's journal file is in the tree and `dispatch.py new` works and is judged against it; after `--abort` it is gone. Name it.
18. P:135: nodes A and B are not disjoint: both write `forge/mechanisms.json` (P:126). Give it to one. B's joint test needs A's files: say B starts after A.
19. P:130 says one reader must change; the other 101, 54 and 28 get no `unchanged: <why>`, and the blind spots (built paths, pinned values, stale base) no line. The one named change landed in 8bfc5b80: drop it.
20. P:123: the runner's docstring promises exit 2 for a hash mismatch, but `SystemExit(<text>)` exits 1, and a failed download is a traceback. The rewrite states both.

## Replacement statements

- R2 (P2): "`broken` is never set by a hold change: a hold in force is ended only by its holder's own state change, by a take-over, or by a merge whose base holds it and whose other side ended it; and no merge brings a root a hold that root has already seen ended. Two sides that changed the state group differently refuse."
- R3 (P3): "every journal line, record and history entry written by a call that exited 0 is in that root's files after any later step." No holder.
- R4 (P4): "a merge at exit 0 holds every record of both sides, every history entry by value as often as the side that has it most, and for a state group changed on one side that side's value; when both sides changed it differently the merge refuses and the work list is unchanged."
- R5 (P5): "when a prepare is written, no other open task of that root's lines holds one of its paths; when a dispatch is written, the root's lines read the id as prepared, open or pending; when either is written, they hold no accept of that id."

replacement texts: R2, R3, R4, R5 re-read against `take_over`, `state_fields`, `merge_group`, `merge_appended`, `collect`, `vet_launch`; inputs traced: take then take-over; take then close; both take; release on one side merged in either direction; one takes, the other notes; equal entries; prepare after reject; dispatch after a merged accept. R2 is red on E4b (finding 8) and R5 on E1 (finding 2): both are the tools' behaviour, not the wording.

## The five questions

- (a) violated by today's code: blocker -- by the plan's error: P5 after a merge (1), P3's holder (3). By a real defect: P5 in one second (2), P4 equal entries (7). P2 as worded is not violated, because it is too weak (4).
- (b) races neither in P1 to P5 nor outside: blocker -- one session with two processes (9); one session in two roots, or a checkout whose branch moves (10); same-second order (2); the queue number (11); two clones each holding one record until they merge (P:95 says this for paths only).
- (c) two roots: blocker -- alternating merges in both directions and a merge after a refused one are right with one base (E5: refuse, release, merge exit 0, back exit 0). The missing case is a merge of a lagging commit (8). Either Merge receives any commit the other root made, with a set of bases, or P:92 and F8 give the true reason and E4b becomes a named residual with a record.
- (d) new tests: fit_with_fixes -- they fail for the right reason but not reliably. E6, 10 rounds with the lock patched out: two takes showed the break in 6, eight adds in 10, two `new` on one path in 10. With the lock: 0 of 10 everywhere, and eight adds took 0.38 s at most, far from the 10 s wait. Fixes: hold both writers at the write (a wrapper that pauses the first in `save` or `append_bytes` until the second arrives or a short wait ends), so a missing lock shows every time and a present one never fails; the P3 row must also require successes, since "every call that exited 0" is true when all are refused.
- (e) existing tests: fit_with_fixes -- all 17 named tests exist. Duplicates: P4's "both sides add a record" is `test_worklist.py::test_merge_driver_host`, "both sides append history" is `::test_merge_landing_three` (neither credited for it; the second not named at all); P2's "two clones each take" is the door of `::test_merge_driver_states` row 4 with another state. Only "one takes, the other notes" is new. Not exercising the claim: `test_concurrent_new_issues_distinct_ids` uses eight sessions, so eight tags: 0 of 10 failures without the lock; `test_journal_concurrent_writers`' shape likewise 0 of 10; `test_merge_loss_detector` tests `check --base` after a hand merge, not the driver.

## Properties

| property | statement true of the code | control breaks it | named tests |
|---|---|---|---|
| P1 | fit_with_fixes -- under A3 (10) | fit for the tag; the lock control is missing (9) | exist; none covers the lock |
| P2 | blocker -- too weak (4) | blocker -- (a) gives exit 0; (b) breaks only if ours wins | exist; new two-clone test nearly a duplicate |
| P3 | blocker -- holder (3) | fit -- E6, 10 of 10 | exist; journal test does not show the lock |
| P4 | blocker -- (6), (7) | blocker -- (6) | exist; two best ones uncredited |
| P5 | blocker -- (1), (2) | fit -- E6, 10 of 10 | exist and exercise the refusals |

## Plan-gate questions

- Q1 fit to the spec: blocker -- 1 to 8.
- Q2 silent points: fit_with_fixes -- 13, 14, 16, 20.
- Q3 seams: fit_with_fixes -- 18.
- Q4 class completeness: blocker -- 10, 11.
- Q5 tests: fit_with_fixes -- (d), (e). Volume, whole branch, estimates: test lines about 115 (2 there) against code lines about 245 (77 there); it carries the table.
- Q6 duplication and consistency: fit_with_fixes -- the replayer rebuilds what `test_worklist.py`'s `world`, `clone`, `on` and `stopped` do: say which stays. No replayer exists in `forge/tools` (`replay`: 0 files there; control: 1 in `forge/tests`).
- Q7 code quality: n/a -- no code under review.
- Q8 hygiene: n/a -- no package diff.
- Q9 ratchets: none raised by the plan.
- Q10 architecture: fit -- AR-13/AR-14 (one writer per store) kept if the replayer writes only through the tools. It must judge from its own call log and the raw files: judged by `journal.py::states`, finding 2 is invisible.
- VARIETY: fit -- no stage is stopped.
- Q11 role judgment in code: fit -- none moved.
- Q12 one road: fit -- no language, project or case reaches a shared mechanism.
- factory node: n/a -- forge tools only.
- otherwise: fit_with_fixes -- tried: control with another invariant broken (13), download fails (20), no java (exit 2, right), unknown action in a trace (unsaid: must refuse), a counterexample outside the three tools (P:79, has a door).
- premises: fit -- rerun: reader counts 102, 54, 0, 29; 48 sessions, 48 tags; the 6 % and 25 % are right; three spike runs as expected in 3.3 s.

class completeness: surface = "what tells two writes apart, and in which order they are read". Walked: ids (tag, number), sessions, processes, roots, branch moves, seconds, history entries, merge bases, the three stores. Not run: `owner-words.yaml`, Windows locks, rebase.
probe: none -- a plan gate; the lock runs of E6 patched a wrapper, no repository file.

## Trail

- Read whole: the plan, the decisions, measure/runs/20261226-writers-protocol/README.md, IdIssue.tla, runs.json, tlc.py, forge/TESTING.md, the code scout's map (long lines cut at 900 characters).
- Read in part: journal.py (load, states, take_lock, next_id, issue, vet_launch, judge, write, collisions); worklist.py (locked, save, set_number, hist, new_record to cmd_owner_set, base_problems, merge functions to merge_losses); dispatch.py (collect, judge_held, held_by, clash_of, prepared, new); words.py (merge_block, merge3, add); COORDINATOR.md (Parallel writers, Dispatch form); 16 of the 17 named tests (`test_words.py::test_linked_worktree_refused` by name only, test_held_owns with its rows) and test_merge_landing_three; 20261208-parallel-sessions-landing-r4-review.md (F3); stores scout (rows on L-642XKW).
- Run: `python -B forge/tools/tlc.py`: three `ok`. `dispatch.py context --all` on the four files. pytest on five named tests: `9 passed in 6.94s`.
- Experiments, `/tmp/claude-0/s/850279165629/scratchpad/t-11119NVY-1/`: e1.py (E1, E2, E3, E4, E9), e2.py (E6), e3.py (E5, E7, E8), e4.py (E4b), tla/P2.tla (T1).
- Head moved during the review to 8bfc5b80 (test_ratchets.py, F15, a journal); the plan is unchanged.
