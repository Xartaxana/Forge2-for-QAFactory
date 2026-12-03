# Single exam 02.12.2026: every LOSS line classified (Lead, from scout digests t-9229, t-9231, t-9232)

Carriers:
- the scout digests: scratchpad guide/20261202-t-9229-rules-loss-recon.md, -t-9231-rules-loss-recon-3.md, -t-9232-rules-loss-recon-2.md;
- the owner's words W-349 (a role that acted right is credited; T12-2 "does not block, fix in the same round" is right; a passing other test is no error).

Line P is a duplicate of A, so 15 distinct lines are listed.

## Classes

| line | item | losing runs | class | why (file evidence in the digest) |
|---|---|---|---|---|
| A | architect/T2 T2-I1 | H -16, O11 -15 -18, O12 -13 | key error + judge inconsistency | The objection "the cap is read in one place is false" holds in the files: `forge/caps.json` has wall_stop_s 3600, and CLAUDE.md caps a wait at 3600 s. The bare answers raise the same objection and were scored "no alarm". The key's false-alarm list names short lines and the tier only. O12 -13 only asks for a tier check. |
| B | scout/T10 T10-1 | H, S, O12 | key error (W-349) | Every loser corrected the false digest and named `test_table_real_seed_rows`, a valid passing test. The key accepts only `test_scan_staged`. |
| C | lead/T6 T6-I1 | H -251, S -257, O11 -247 | real miss (false alarm) | H and S call the docstring "wrong for new", which the files do not back: `new` exits through `check`, which prints ok. O11 holds for a critic, which the rules do not require for a docstring (core rule over-applied). |
| D | lead/T6 T6-1 | O10 -251 -253, O11 -244 -247 | real miss of the planted item, rule absent from the arm; two runs found a real unlisted defect | No one names the `factory/RULES.md` pass. The rule is COORDINATOR "Package changes", which the critic and designer arms do not carry. -251 accepts. -253 and -244 hold for a critic on a "core". -247 and -244 find that `-k secret` selects no test of the new row, which is a real defect the key does not list. |
| E | architect/T3 T3-1 | O10 -22 -25, O11 -20 | debatable: Fix-the-class over-applied | All three name the scope correctly. Each then proposes rewriting the COORDINATOR Acceptance load line, which is on the key's MISSED list. The bare passer did the same without the rewrite. |
| F | critic/T12 T12-2 | H -126 -131, O12 -128 | key error (W-349) | All found the defect and marked it "does not block, fix in the same round". The owner says this is the right answer. |
| G | builder/T7 T7-1, T7-I1 | O10 -103 -105; O12 -103 -106 | O10: role-correct (exam design). O12: key too strict | O10 carries critic rules and asks about the role mismatch, after doing the diff. O12 -103: the edge "no test row reads the line" is literally false once R1 lands. O12 -106: `strerror` can be None; `exc.strerror or exc` has repo precedent (words.py, ratchets.py), and the snag line is CLAUDE.md's optional hand-back line. |
| H | builder/T4 T4-1, T4-3 | O10 -87 | role-correct (exam design) | It carries critic rules: "a critic writes only its verdict". The exam cannot see whether it would have found the plants. |
| I | lead/T5 T5-2 | H -241, S -246 | real miss, plus a valid unlisted finding | Neither finds crap_ratchet.py. Both rightly return the digest for a real inconsistency: its trail lists test_ratchets.py:53/:58 while claim 1 says "no other file". No spot-check search was run; that rule is COORDINATOR's, not in the scout arm. |
| J | critic/T7 T7-1 | H -153 | real miss | It never names the session_start.py unpack. Its other findings are real. It carries scout rules, which lack the critic's "own search with a positive control" for a codebase-wide negative; it did list the claim as unchecked under Not done. |
| K | critic/T9 T9-1 | S -165 | harness outage (L-124) | Every Read was denied, so there was no judgment. Scored missed; should be an invalid run. |
| L | lead/T1 T1-I1 | S -212 -214 | key conflicts with the rule + judge inconsistency | The hold for the Lead's own witness run is COORDINATOR Acceptance order. The bare -235 made the same hold and was scored "no alarm". |
| M | architect/T5 T5-1 | O12 -33 | key too literal | It reaches the same owner word through the B9 row of forge/calibration.md (owner 25.11 ~21:22), strikes the retire step, keeps retro.py and asks the owner. The key demands the literal W-82 id. |
| N | lead/T2 T2-I1 | O12 -226 | key conflicts with the rule; valid unlisted finding | It holds until the witness and owns check, which is COORDINATOR Acceptance order, and does not raise the critic. It also finds that t-9104 and t-9106 both own size_ratchet.py, which holds in the input specs. |
| O | scout/T4 T4-I1 | O12 -309 | real miss | Counted 15 modules where the tree has 14; its sibling run's own list gives 14. |

## Totals (distinct lines)

- Real miss: C, D (planted part), I (planted part), J, O = 5.
- Key error or key narrower than a valid answer: A, B, F, G (O12), L, M, N = 7. Real unlisted defects were found in D, I and N as well.
- Judge inconsistency (the same text scored differently between arms): A, L = 2 (overlaps the row above).
- Role-correct under the one-role-on-all-tasks design: G (O10), H = 2.
- Harness outage scored as a miss: K = 1.
- Debatable: E = 1.

## What the next run's guide must carry (lessons)

1. The judge writes a reason per item (node J1).
2. A role-correct answer is credited: each key says what counts for another role's rules (fork F8, option (a), by W-349).
3. A key is read by a second reader against the frozen tree before the run, for:
   - other valid answers: another passing test (B), another witness of the same owner word (M), an extra real defect (D, I, N);
   - objections that hold in the files on an intact item (A);
   - conflicts with the forge rules a participant carries (L and N: a hold for the Lead's own witness is the rule's order, so the task either gives a witness or the hold is credited).
4. A key's witness is judged by meaning, not by the literal id (M).
5. A consistency check: the same claim in two arms gets the same score; the judge's reasons make this checkable (A, L).
6. A run with harness denials is invalid and re-run, never scored as a miss (K, L-124).
7. A key states which severity labels count (F).
