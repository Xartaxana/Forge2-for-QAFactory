# Review t-11120NVY: the writers-protocol plan, second version (repeat plan gate, L-677NVY)

forge/specs/20261226-writers-protocol-plan.md: blocker -- the architecture holds, but fix-inner as prototyped still brings back an owner's withdrawn value, fix-stamp makes writes refuse, fix-entry leaves equal entries reachable, and one invariant is red on the right protocol in three steps. Every repair is local and has its text below.
failure_class: spec
blocking: F1 to F6. Not blocking, same round: F7 to F13.

Read at 581d733e; the head moved to 6c57f851 during the review (experiment docstrings only; plan and tools unchanged). Scratch (`S`): /tmp/claude-0/s/850279165629/scratchpad/t-11120NVY-1/.

## Findings

### Blocking

**F1. fix-inner: the defect stays reachable for an owner's value (section 5, row `fix-inner`).** Input, on the real tools (`S/owner2.py`): the ancestor holds priority P2 by word W-1. Clone A sets P1 by W-2, then P2 by W-1 again; clone B sets P3 by W-3, then P2 by W-1; each merges the other's first commit; final merge. Today: exit 0, P3 by W-3, a value both sides had withdrawn. With the prototype: the same. The inner driver marks the value, then `merge3`'s post-check (`base_problems`) reads the mark as "the owner's value changed without her (P2 -> bases disagree)" and exits 1, and git takes the first base's file. `discovered_from` is stopped the same way by `discovery_problem` (`S/pure.py`). One such record also loses every other record's mark in that merge, since the file is refused whole. With the post-checks skipped in inner mode the final merge refuses in both directions, and E4b still refuses.
Fix, add to the rule: "The inner driver returns its result before `merge3`'s post-checks (duplicate id, required field, `discovery_problem`, both sources, `base_problems`): they judge a store, and the inner result is only a base. In an inner merge a side that carries the mark gives the mark, whatever the base holds." Add to the inputs: "an owner field whose ancestor has an `owner_source`; `discovered_from`".
The second sentence closes a nested case: `pick(mark, mark, X)` gives X (`S/pure.py`; pure functions, needs a third root).

**F2. fix-stamp: "never a refusal" is false.** The wait happens under the lock, so writers of different sessions go through at one a second, and the lock gives up after 10 s (`LOCK_WAIT_S`). `S/stamp.py`, prototype of the rule: 16 sessions write one line each about 16 different tasks: 4 of 16 end `journal busy ... nothing written`, exit 1; 8 sessions take 6.3 s. Without the fix: 16 of 16, 0.2 s. A hook's line lost this way is only a line on stderr (`_io.py::journal`). The 0.4 % is an average and does not see a burst.
Fix, replace the rule: "no two lines of one task written in one root by different sessions share a second: under the lock, while another session's line **of the same task** carries the current second, the write waits for the next second (at most 1 s), then stamps". Premise: 0 (task, second) pairs in 12,036 lines, so no recorded write would have waited. Reason: `states`, `scan`, `last_close`, `vet_launch` and `collect`'s live set are computed per task. With this rule: 16 of 16 in 0.2 s, and E1 is still covered (its two lines share the task). Error direction: "a wait of at most 1 s; when the second has not moved after that (a clock set back), the line is stamped as today". `ReadIsWriteOrder` then reads "... reads a root's own lines **of one task** in the order they were written"; section 2.1's stamp row and F18 follow. A line with no task never waits.

**F3. The E1 trace cannot pass as written (section 3, "pins the second the tools see"; section 6, "a pinned second").** Under a pinned second, fix-stamp waits for a second that never comes: it hangs, or it ends at the cap and stamps the same second, and the row is red with the fix in. By reading, not run.
Fix: "A row that needs 'the same second' starts the tools' clock at the beginning of a second and lets it run, so an unfixed tool writes both lines in that second and a fixed one moves to the next."

**F4. `NoReturnedHold` is red in the main run with every protection on.** A hold is "holder and the second of the take", and `ended[r]` keeps holds. Take, Release, Take by one session with no `Tick`: the third step takes a hold that `ended` already contains. `S/model.py` (random walks of the plan's `Worklist` over the real `merge_record`, 40,000 walks per setting): 1,569 false reds with several writes in a second; 0 when each write has its own second. A ghost number per take does not repair it: the tools see the second, so the merge takes the re-taken hold for an unchanged one (by reading).
Fix, in 2.2's simplifications: "a session starts at most one hold (a take or a take-over) of the record in one second; a release and a second take inside one second is outside the model (one session, two tool calls; to the merge the record looks unchanged)", with a row in section 4. With that rule (`S/model2.py`): 0 reds with the fix, and `nomark` still finds E4b in 7 steps. Two roots still write in one second, which E5 needs.

**F5. fix-entry: "two sessions never write equal entries" is false.** `set_session` asks for a session only for a take, a take-over or an owned field. `S/nosess.py`, real tools: `set <id> --note same` with no session in two clones in one second: both exit 0, merge exit 0, one of two entries kept. A release or `done` of a record not held has the same road. Siblings in the same artifact, `S/pure.py`: two `owner-set` entries by one word (the source names the word, not the session) and two equal `repeats` entries: 1 of 2 kept each.
Fix: "an entry written by a call that has a session carries it; a call with none writes today's form. Residual, named in section 4: equal entries of two clones in one second from calls with no session, from two `owner-set` calls under one word, and equal `repeats` rows merge into one." If the Lead prefers to close it, all three writers get the key, and a call with no session still has no key. `EntryKept` stays as stated: the model's entries always have a session.

**F6. The fix node cannot show the witness section 5 asks for.** Node C must show "its trace of section 3 (E1, E5, E4b) ... red before the fix and green after", but the traces and the replayer belong to B, which starts after C is accepted.
Fix: "C's red-before is its own test rows in the tools' test files, run on the tools before the fix. B replays the three traces against the accepted tools and once against the commit before C, and shows both outputs."

### Same round, not blocking

**F7. The door of the new refusal does not work (row `fix-inner`, "its door is today's").** The text says "set the record on one side to agree". `S/inner.py`: with one side freed, the final merge still exits 1 in both directions, because against a marked base both sides must be equal, and `since` never is unless both are open. Fix: "when the base carries the mark the refusal says: the two sides' merge bases disagree; bring this field to the same value on both sides (a hold: free the record on both), commit each, merge again. The other side's tip may be checked out here for its commit."

**F8. The inner merge of the model has no base when it nests.** Two roots never have three bases, but the two bases can themselves have two. Each of the walks' settings met this about 105 times with 3 writes and 3 merges per root. Fix in the Merge row: "the base of the two bases is found by the same rule, so the inner merge may nest".

**F9. Controls: one switch breaks several invariants at once.** With the list lock off, one overwrite ends a hold (`HoldRule`) and drops its entry (`EntryKept`); `ids-nolock` on one path also breaks `GuardAtWrite`. TLC stops at the first broken invariant it reads. Fix in section 3: "a control's configuration lists only the invariant it must violate; `HoldRule` judges a merge against the base in use". The spike's configurations already do so.

**F10. `LineKept` can have a control.** "Cannot be switched off" is true of the append, not of A3: an action that drops a session's lines from a root (E2, a moved branch) breaks it. Fix: add control `branch-moves` -> `LineKept`, or let the joint file hold `controls: none -- <why>`; as written, the joint test has no form for this row.

**F11. Control `ours` has no trace.** Section 6 asks for one per control; section 3's table has no such row. Fix: add the row "P4 | two clones change the state differently, one base | refuse, list unchanged", or name `test_merge_driver_states` row 4 as its carrier and let the joint file accept a test in a trace's place.

**F12. Missing inputs of `fix-inner`'s configuration.** (a) `recursive` set with no inner driver: git falls back to its text merge, and the final merge refuses with "base: ... merge conflict marker" (`S/inner.py`, `halfcfg`). (b) Keys set, tools of an older branch in the tree: `driver fault: too many values to unpack`, then today's behaviour (`oldtools`). Fix: "write the inner driver's key first and `recursive` last; `driver_text` says `ok` only when all three values are right; (b) is a named residual". (c) `forge/tools/cloud_start.sh` sets no driver config (grep `forge-store|session_start|driver`: 0 hits; control: the same words hit in session_start.py); drop it from the row. (d) `worklist.py check` names a marked state, not a marked `title_ru` (`S/pure.py`): the refusing check must look for the mark in any field.

**F13. Small.** A4 should also say "a root's own clock is not set back". The one measured loss of a field (`repeats` of L-395JGZ, `-X ours`) is neither modelled nor named: add "history stands for `repeats` too, the same `merge_appended`" (without fix-entry's key, F5).

## (a) The first verdict's findings

1. applied
2. applied wrongly: modelled and fixed, but the fix refuses writes (F2) and its trace cannot pass (F3)
3. applied
4. applied; needs F9
5. applied
6. applied
7. applied wrongly: "never write equal entries" is false (F5)
8. applied wrongly: the hold is closed, the owner's value is not (F1); nesting unsaid (F8)
9. applied
10. applied
11. applied, except the `repeats` row (F13)
12. applied
13. applied
14. applied
15. applied
16. applied
17. applied
18. applied for the files; the order is broken by C's witness (F6)
19. applied: the listing by changed name is left to the designer, as the dispatch says
20. applied (a statement of the build)

## (b) Invariants

| invariant | true with the fixes in | its control |
|---|---|---|
| UniqueIds | fit, under A1, A3 | fit: `notag`, `ids-nolock` |
| HoldRule | fit by reading `hold_refused`, `take_over`, `merge_group`; not judged in my walks | fit_with_fixes: `hold-nolock` also breaks `EntryKept` (F9); `ours` fit |
| NoReturnedHold | blocker as worded (F4); with F4's rule 0 reds in 40,000 walks | fit: `nomark`, 9 finds, shortest is E4b |
| LineKept | fit, under A3 | none named; one exists (F10) |
| EntryKept | fit in the model (0 reds); of the tools only with F5's residual | fit_with_fixes: `entry-nolock` (F9); `nosession` fit |
| RecordKept | fit by reading `merge_records`; not run | fit: `add-nolock`, listed alone |
| GuardAtWrite | fit | fit: `life-nolock` |
| ReadIsWriteOrder | fit; per task after F2 | fit: `nowait` |

## (c) Fixes

- fix-stamp: blocker (F2, F3). It closes E1; the legal case it breaks is a burst of sessions.
- fix-entry: blocker (F5). It breaks no legal case found.
- fix-inner: blocker (F1); F7, F12. It closes E4b and scalars (`title_ru`: refused with the fix, "один" picked today). Three bases: the mark survives a third base, changed or not (`S/pure.py`). A premise the plan may add: the 21 criss-cross merges of the newest 400, replayed by `git merge-tree` with today's driver and with the inner one (`S/hist.py`): the same tree in 21 of 21, so no past merge would have been refused.

## (d) Neither modelled nor named

The `repeats` row (F13); equal entries with no session, by one word, and in `repeats` (F5); a retake in one second (F4). E1 to E9 are otherwise each modelled or named.

## (e) Build order

fit_with_fixes: A and C are disjoint, and B is the one writer of `forge/mechanisms.json`. The one breach is F6. A needs no file of C.

## Plan-gate questions

- Q1 fit to the spec: blocker -- F1 to F5.
- Q2 silent points: fit_with_fixes -- F8, F12, the stamp when the clock does not move (F2).
- Q3 seams: fit_with_fixes -- F6.
- Q4 class completeness: blocker -- F1 (owner groups), F5 (`repeats`, `owner-set`).
- Q5 tests: fit_with_fixes -- F3, F11. Volume, whole branch, estimates: about 190 test lines (2 there) against about 360 code lines without the model (77 there); it carries the table.
- Q6 duplication: fit -- the 15-line overlap of the clone helpers is named with its reason.
- Q7 code quality, Q8 hygiene: n/a -- no code, no package diff.
- Q9 ratchets: none raised.
- Q10 architecture: fit -- AR-13/AR-14, one writer per store, kept.
- VARIETY: blocker -- an ordinary burst ends in `journal busy` (F2).
- Q11 role judgment in code: fit -- none moved.
- Q12 one road: fit -- no language, project or case named.
- factory node: n/a -- forge tools only.
- otherwise: fit_with_fixes -- tried: no session (F5), a burst (F2), half a configuration and old tools (F12), a clock that does not move (F2, F3), one side freed (F7).
- premises: fit_with_fixes -- rerun: `e4fix.py`, as in out.txt. Its result is right for a hold and does not carry over to "another group" (F1). False: `cloud_start.sh` (F12).

class completeness: surface = "a value or an entry judged equal, changed or newest by its content". Walked: state, owner and scalar fields, history, `repeats`, one second in one root and in two, nested and third bases, configuration halves. Not run: Windows, rebase, `forge/owner-words.yaml` through the inner driver, `LineKept`/`RecordKept`/`HoldRule` in the walks, every other reader of `journal.load`'s order.
replacement texts: F1 to F13 re-read; run: F1 (owner value, E4b), F2 (burst; E1 by reading), F4 (walks); the others by reading only.
probe: none -- a plan gate; every patch was made on copies in the scratch folder.

## Trail

- Read whole: the plan; the first verdict; measure/runs/20261226-writers-protocol/README.md; 20261226-writers-protocol-decisions.md; experiments out.txt (long lines cut), exp.py, e1.py, e3.py, e4fix.py, count.py; forge/tools/tlc.py; runs.json and the three .cfg files.
- Read in part: journal.py (load, states, take_lock, append_bytes, issue, scan, vet_launch, judge, write, collisions); worklist.py (parse_store to session_of, hist, change_field, cmd_add to cmd_owner_set, record_problems, base_problems, MISSING to merge_losses, main); words.py (driver_want, merge_block, merge3, append, add); dispatch.py (collect, prepared, new); session_start.py (driver_text); _io.py (journal); landing.py (its git calls); trail.py (head; its `--help` prints nothing); test_token_tools.py (the two concurrent tests); forge/TESTING.md (items 5 to 7); mechanisms.json (four rows).
- Run, in `S`: stamp.py, inner.py, owner.py, owner2.py, pure.py, hist.py, model.py, model2.py, nosess.py; and `python -B measure/runs/20261226-writers-protocol/experiments/e4fix.py`.
- `stamp.py`: `all 16 exits [0 x12, 1 x4] wall 11.0 lines 12`; `task 16 exits [0 x16] wall 0.2 lines 16`.
- `owner2.py`: today and prototype `bases 2 exit 0 ... ('P3', {'priority': 'W-3KZK'})`; F1's text `bases 2 exit 1 ... priority: changed on both sides`.
- `nosess.py`: `exit 0 written [1, 1] kept 1`. `hist.py`: `criss-cross 21`, 21 lines `SAME`.
