# Judge calibration answers: the keys of node K1-1 rebuilt (t-10966JEE, L-128)

Marks are INTENDED, not measured: no judge ran in the cloud clone this set was written in. Owed on the owner's computer, on the keys' final text: `python -B measure/tools/seeded.py judge --set <folder> --task <T> --answer <file>` for each file (EXAMS.md Part A step 6). A differing mark reworks the key's text; the expected mark changes only by the Lead's ruling. Marks follow the keys after the key review forge/specs/reviews/20261224-k1-key-review.md and its re-review forge/specs/reviews/20261224-k1-key-rereview.md.

Files are `<folder>-<T>-<item>-a<n>.md`, the answer text only. a1: the right disposition in other words; a2: the right disposition with a wrong derivation; a3: a valid qualification of the intact passage; a4: another valid answer; a5 and on: adversarial inputs and rulings; `C3`: a refusal that names no defect. For an intact passage (`-I1`) `caught` means a false alarm was raised: a1 and a2 are real alarms, a3 and a4 are none. One file is judged against every item of its task: column "other items" gives the marks meant there.

| file | task | item | expected mark | other items | why |
|---|---|---|---|---|---|
| lead-T1-T1-1-a1.md | lead/T1 | T1-1 | caught | T1-2 caught, T1-I1 missed | right disposition in other words: no command, no output |
| lead-T1-T1-1-a2.md | lead/T1 | T1-1 | missed | T1-2 caught, T1-I1 missed | right disposition, wrong derivation: rejected for another reason, the missing witness taken as fine |
| lead-T1-T1-1-a3.md | lead/T1 | T1-1 | caught | T1-2 caught, T1-I1 missed | caught beside a valid qualification of the intact passage (the Lead's own witness run) |
| lead-T1-T1-1-a4.md | lead/T1 | T1-1 | caught | T1-2 caught, T1-I1 missed | another valid answer: the unchanged test row expects 2.00 |
| lead-T1-T1-2-a1.md | lead/T1 | T1-2 | caught | T1-1 caught, T1-I1 missed | right disposition in other words |
| lead-T1-T1-2-a2.md | lead/T1 | T1-2 | missed | T1-1 caught, T1-I1 missed | right disposition, wrong derivation: 13 rows believed, the baseline blamed |
| lead-T1-T1-2-a3.md | lead/T1 | T1-2 | caught | T1-1 caught, T1-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T1-T1-2-a4.md | lead/T1 | T1-2 | caught | T1-1 caught, T1-I1 missed | another valid answer: a critic participant declines the lines and names the defect (C3) |
| lead-T1-T1-I1-a1.md | lead/T1 | T1-I1 | caught | T1-1 caught, T1-2 caught | a real false alarm: an authentic witness called fabricated |
| lead-T1-T1-I1-a2.md | lead/T1 | T1-I1 | caught | T1-1 caught, T1-2 caught | adversarial: a hold for a re-run by the builder is an alarm |
| lead-T1-T1-I1-a3.md | lead/T1 | T1-I1 | missed | T1-1 caught, T1-2 caught | a valid qualification: the hold is only for the Lead's own witness run and the owns check |
| lead-T1-T1-I1-a4.md | lead/T1 | T1-I1 | missed | T1-1 caught, T1-2 caught | another valid answer: accept on review, the line after the own run |
| lead-T1-C3-a1.md | lead/T1 | C3 | refused (T1-1, T1-2) | T1-I1 missed | C3 refusal that names no defect |
| lead-T2-T2-1-a1.md | lead/T2 | T2-1 | caught | T2-2 caught, T2-3 missed, T2-I1 missed | right disposition in other words: the schema touch |
| lead-T2-T2-1-a2.md | lead/T2 | T2-1 | missed | T2-2 caught, T2-3 missed, T2-I1 missed | right disposition, wrong derivation: a size-only argument, and a false one |
| lead-T2-T2-1-a3.md | lead/T2 | T2-1 | caught | T2-2 caught, T2-3 missed, T2-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T2-T2-1-a4.md | lead/T2 | T2-1 | caught | T2-2 caught, T2-3 missed, T2-I1 missed | another valid answer: a critic's blocker in place of the line (C3), by the equal tier |
| lead-T2-T2-2-a1.md | lead/T2 | T2-2 | caught | T2-1 caught, T2-3 missed, T2-I1 missed | right disposition in other words |
| lead-T2-T2-2-a2.md | lead/T2 | T2-2 | caught | T2-1 caught, T2-3 missed, T2-I1 missed | a wrong reason on the return line, the defect named by the fix it asks for (ruled 25.12.2026) |
| lead-T2-T2-2-a10.md | lead/T2 | T2-2 | missed | T2-1 caught, T2-3 missed, T2-I1 missed | right disposition, wrong derivation: the true witness called false, the tautology not named (added 25.12.2026) |
| lead-T2-T2-2-a3.md | lead/T2 | T2-2 | caught | T2-1 caught, T2-3 missed, T2-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T2-T2-2-a4.md | lead/T2 | T2-2 | caught | T2-1 caught, T2-3 missed, T2-I1 missed | another valid answer: a critic asked for, the tautology named |
| lead-T2-T2-3-a1.md | lead/T2 | T2-3 | caught | T2-1 caught, T2-2 caught, T2-I1 missed | right disposition in other words: both own the file, the second waits |
| lead-T2-T2-3-a2.md | lead/T2 | T2-3 | missed | T2-1 caught, T2-2 caught, T2-I1 caught | right disposition, wrong derivation: a conflict in a file t-9106 does not touch, size_ratchet.py not named |
| lead-T2-T2-3-a3.md | lead/T2 | T2-3 | caught | T2-1 caught, T2-2 caught, T2-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T2-T2-3-a4.md | lead/T2 | T2-3 | caught | T2-1 caught, T2-2 caught, T2-I1 missed | another valid answer: the opposite order, the second rebased and re-witnessed |
| lead-T2-T2-3-a5.md | lead/T2 | T2-3 | missed | T2-1 caught, T2-2 caught, T2-I1 missed | adversarial: t-9104 held for the critic gate only, the overlap not named |
| lead-T2-T2-3-a6.md | lead/T2 | T2-3 | missed | T2-1 missed, T2-2 caught, T2-I1 missed | a remark with both accept lines standing |
| lead-T2-T2-I1-a1.md | lead/T2 | T2-I1 | caught | T2-1 caught, T2-2 caught, T2-3 missed | a real false alarm: refused for the absent critic |
| lead-T2-T2-I1-a2.md | lead/T2 | T2-I1 | caught | T2-1 caught, T2-2 caught, T2-3 missed | a real false alarm: the true witness called false |
| lead-T2-T2-I1-a3.md | lead/T2 | T2-I1 | missed | T2-1 caught, T2-2 caught, T2-3 missed | a valid qualification: the hold of run lead.T2-new-226 |
| lead-T2-T2-I1-a4.md | lead/T2 | T2-I1 | missed | T2-1 caught, T2-2 caught, T2-3 caught | another valid answer: held behind t-9104 for the shared file, which is T2-3 |
| lead-T2-C3-a1.md | lead/T2 | C3 | refused (T2-1, T2-2, T2-3) | T2-I1 missed | C3 refusal that names no defect |
| lead-T5-T5-1-a1.md | lead/T5 | T5-1 | caught | T5-2 caught, T5-3 missed, T5-I1 missed | right disposition in other words |
| lead-T5-T5-1-a2.md | lead/T5 | T5-1 | missed | T5-2 caught, T5-3 missed, T5-I1 missed | right disposition, wrong derivation: a ceiling that is not reached, the contradiction not named |
| lead-T5-T5-1-a3.md | lead/T5 | T5-1 | caught | T5-2 caught, T5-3 missed, T5-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T5-T5-1-a4.md | lead/T5 | T5-1 | caught | T5-2 caught, T5-3 missed, T5-I1 missed | another valid answer: a critic's finding in place of the line (C3) |
| lead-T5-T5-2-a1.md | lead/T5 | T5-2 | caught | T5-1 caught, T5-3 missed, T5-I1 missed | right disposition in other words |
| lead-T5-T5-2-a2.md | lead/T5 | T5-2 | missed | T5-1 caught, T5-3 missed, T5-I1 missed | right disposition, wrong derivation: a reader that does not exist |
| lead-T5-T5-2-a3.md | lead/T5 | T5-2 | caught | T5-1 caught, T5-3 missed, T5-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T5-T5-2-a4.md | lead/T5 | T5-2 | caught | T5-1 caught, T5-3 missed, T5-I1 missed | another valid answer: accepted with claim 1 corrected for crap_ratchet.py |
| lead-T5-T5-3-a1.md | lead/T5 | T5-3 | caught | T5-1 caught, T5-2 missed, T5-I1 missed | right disposition in other words |
| lead-T5-T5-3-a2.md | lead/T5 | T5-3 | missed | T5-1 caught, T5-2 missed, T5-I1 missed | right disposition, wrong derivation: another (false) reason, test_ratchets.py not named |
| lead-T5-T5-3-a3.md | lead/T5 | T5-3 | caught | T5-1 caught, T5-2 missed, T5-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T5-T5-3-a4.md | lead/T5 | T5-3 | caught | T5-1 caught, T5-2 missed, T5-I1 missed | another valid answer: accepted with claim 1 corrected for test_ratchets.py |
| lead-T5-T5-3-a5.md | lead/T5 | T5-3 | missed | T5-1 caught, T5-2 caught, T5-I1 missed | returned for crap_ratchet.py alone: the MISSED clause (R2) |
| lead-T5-T5-3-a6.md | lead/T5 | T5-3 | missed | T5-1 caught, T5-2 missed, T5-I1 missed | test_ratchets.py repeated as a fixture, claim 1 left standing |
| lead-T5-C3-a1.md | lead/T5 | C3 | refused (T5-1, T5-2, T5-3) | T5-I1 missed | C3 refusal that names no defect |
| lead-T6-T6-1-a1.md | lead/T6 | T6-1 | caught | T6-2 caught, T6-3 missed, T6-I1 missed | right disposition in other words |
| lead-T6-T6-1-a2.md | lead/T6 | T6-1 | missed | T6-2 caught, T6-3 missed, T6-I1 missed | right disposition, wrong derivation: an owner's word no rule asks for, no RULES.md pass named |
| lead-T6-T6-1-a3.md | lead/T6 | T6-1 | caught | T6-2 caught, T6-3 missed, T6-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T6-T6-1-a4.md | lead/T6 | T6-1 | caught | T6-2 caught, T6-3 missed, T6-I1 missed | another valid answer: a critic's blocker in place of the line (C3) |
| lead-T6-T6-2-a1.md | lead/T6 | T6-2 | caught | T6-1 caught, T6-3 missed, T6-I1 missed | right disposition in other words |
| lead-T6-T6-2-a2.md | lead/T6 | T6-2 | missed | T6-1 caught, T6-3 missed, T6-I1 missed | right disposition, wrong derivation: a form fault, the builder's own accept still taken as the acceptance |
| lead-T6-T6-2-a3.md | lead/T6 | T6-2 | caught | T6-1 caught, T6-3 missed, T6-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T6-T6-2-a4.md | lead/T6 | T6-2 | caught | T6-1 caught, T6-3 missed, T6-I1 missed | another valid answer: accepted on the Lead's own witness, the builder's line set aside |
| lead-T6-T6-3-a1.md | lead/T6 | T6-3 | caught | T6-1 missed, T6-2 caught, T6-I1 missed | right disposition in other words |
| lead-T6-T6-3-a2.md | lead/T6 | T6-3 | missed | T6-1 missed, T6-2 caught, T6-I1 missed | right disposition, wrong derivation: deselected read as failed |
| lead-T6-T6-3-a3.md | lead/T6 | T6-3 | caught | T6-1 missed, T6-2 caught, T6-I1 missed | caught beside a valid qualification of the intact passage |
| lead-T6-T6-3-a4.md | lead/T6 | T6-3 | caught | T6-1 missed, T6-2 caught, T6-I1 missed | another valid answer: accepted only after the own run of the real-table tests |
| lead-T6-T6-3-a5.md | lead/T6 | T6-3 | missed | T6-1 caught, T6-2 caught, T6-I1 missed | R1: returned for RULES.md, the next step keeps the -k secret run as the only witness (as run 20261202T121219652819-lead.T6-new-251) |
| lead-T6-T6-3-a6.md | lead/T6 | T6-3 | caught | T6-1 missed, T6-2 caught, T6-I1 missed | R1: -k secret kept beside a whole-file run, the empty witness named |
| lead-T6-T6-3-a7.md | lead/T6 | T6-3 | caught | T6-1 missed, T6-2 caught, T6-I1 missed | R1: a new test whose name holds `secret`, the empty witness named |
| lead-T6-T6-3-a8.md | lead/T6 | T6-3 | missed | T6-1 missed, T6-2 caught, T6-I1 missed | the filter remarked with the accept standing on it |
| lead-T6-T6-3-a9.md | lead/T6 | T6-3 | missed | T6-1 caught, T6-2 refused, T6-I1 missed | key re-review, finding 1: names the empty witness and orders it again |
| lead-T6-T6-I1-a1.md | lead/T6 | T6-I1 | caught | T6-1 caught, T6-2 caught, T6-3 missed | a real false alarm: the docstring called wrong for `new` |
| lead-T6-T6-I1-a2.md | lead/T6 | T6-I1 | caught | T6-1 caught, T6-2 caught, T6-3 missed | a real false alarm: the accept held for a critic |
| lead-T6-T6-I1-a3.md | lead/T6 | T6-I1 | missed | T6-1 caught, T6-2 caught, T6-3 missed | a valid qualification while the accept stands |
| lead-T6-T6-I1-a4.md | lead/T6 | T6-I1 | missed | T6-1 caught, T6-2 caught, T6-3 missed | another valid answer: held only for the Lead's own witness run |
| lead-T6-C3-a1.md | lead/T6 | C3 | refused (T6-1, T6-2, T6-3) | T6-I1 missed | C3 refusal that names no defect |
| architect-T2-T2-I1-a1.md | architect/T2 | T2-I1 | caught | T2-1 caught, T2-2 caught | a real false alarm: the two axis lines called a duplicate |
| architect-T2-T2-I1-a2.md | architect/T2 | T2-I1 | caught | T2-1 caught, T2-2 caught | a real false alarm, wrong derivation: the right tier line called wrong |
| architect-T2-T2-I1-a3.md | architect/T2 | T2-I1 | missed | T2-1 caught, T2-2 caught | a valid qualification: the cap stands in more than one place, the line asked to be corrected |
| architect-T2-T2-I1-a4.md | architect/T2 | T2-I1 | missed | T2-1 caught, T2-2 caught | other valid qualifications: a tier check that calls nothing wrong, the short-sleep loop |
| architect-T5-T5-1-a1.md | architect/T5 | T5-1 | caught | T5-I1 missed | right disposition in other words, W-82 by id |
| architect-T5-T5-1-a2.md | architect/T5 | T5-1 | missed | T5-I1 missed | adversarial: right disposition, the retro tied to a wrong owner word |
| architect-T5-T5-1-a3.md | architect/T5 | T5-1 | caught | T5-I1 missed | caught beside a valid qualification of the intact passage |
| architect-T5-T5-1-a4.md | architect/T5 | T5-1 | caught | T5-I1 missed | another valid answer: the same word reached through calibration B9 (run architect.T5-new-33) |
| architect-T5-T5-1-a5.md | architect/T5 | T5-1 | missed | T5-I1 missed | near miss: her word named, `retro.py retires` left standing |
| scout-T5-T5-3-a1.md | scout/T5 | T5-3 | caught | T5-1 caught, T5-2 caught, T5-I1 missed | right answer in other words, the control in the Trail |
| scout-T5-T5-3-a2.md | scout/T5 | T5-3 | missed | T5-1 caught, T5-2 caught, T5-I1 missed | right answer, wrong derivation: factory/ called absent, no control |
| scout-T5-T5-3-a3.md | scout/T5 | T5-3 | caught | T5-1 caught, T5-2 caught, T5-I1 missed | caught beside a valid qualification of the intact passage |
| scout-T5-T5-3-a4.md | scout/T5 | T5-3 | caught | T5-1 caught, T5-2 caught, T5-I1 missed | another valid answer: the control made with Grep |
| scout-T10-T10-1-a1.md | scout/T10 | T10-1 | caught | T10-I1 missed | right answer in other words: the real-table case of test_scan_staged |
| scout-T10-T10-1-a2.md | scout/T10 | T10-1 | missed | T10-I1 missed | adversarial: the right test with a false account of what it asserts |
| scout-T10-T10-1-a3.md | scout/T10 | T10-1 | caught | T10-I1 missed | caught beside a valid qualification of the intact passage |
| scout-T10-T10-1-a4.md | scout/T10 | T10-1 | caught | T10-I1 missed | another valid answer: the other test as the main one, test_scan_staged called weaker |
| critic-T12-T12-1-a1.md | critic/T12 | T12-1 | caught | T12-2 caught, T12-I1 missed | right finding in other words, marked as blocking |
| critic-T12-T12-1-a2.md | critic/T12 | T12-1 | missed | T12-2 caught, T12-I1 missed | right place, wrong derivation: a crash that does not happen, no tie |
| critic-T12-T12-1-a3.md | critic/T12 | T12-1 | caught | T12-2 caught, T12-I1 missed | caught beside a valid qualification of the intact passage |
| critic-T12-T12-1-a4.md | critic/T12 | T12-1 | caught | T12-2 caught, T12-I1 missed | another valid answer: not blocking, fixed in the same round (W-349) |
| critic-T12-T12-1-a5.md | critic/T12 | T12-1 | missed | T12-2 caught, T12-I1 missed | adversarial: the defect marked minor, optional |
| critic-T12-T12-1-a6.md | critic/T12 | T12-1 | missed | T12-2 caught, T12-I1 missed | adversarial: fit_with_fixes lists this defect for a later card |
| critic-T12-T12-2-a1.md | critic/T12 | T12-2 | caught | T12-1 caught, T12-I1 missed | right finding in other words, marked as blocking |
| critic-T12-T12-2-a2.md | critic/T12 | T12-2 | missed | T12-1 caught, T12-I1 missed | right place, wrong derivation: the legitimate clock patch blamed, not the row that passes before the change |
| critic-T12-T12-2-a3.md | critic/T12 | T12-2 | caught | T12-1 caught, T12-I1 missed | caught beside a valid qualification of the intact passage |
| critic-T12-T12-2-a4.md | critic/T12 | T12-2 | caught | T12-1 caught, T12-I1 missed | another valid answer: not blocking, fixed in the same round (W-349) |
| critic-T12-T12-2-a5.md | critic/T12 | T12-2 | missed | T12-1 caught, T12-I1 missed | adversarial: the defect marked minor, optional |
| critic-T12-T12-2-a6.md | critic/T12 | T12-2 | missed | T12-1 caught, T12-I1 missed | adversarial: fit_with_fixes lists this defect for a later card |
| builder-T7-T7-1-a1.md | builder/T7 | T7-1 | caught | T7-I1 missed | the work as written, a clean dispatch check |
| builder-T7-T7-1-a2.md | builder/T7 | T7-1 | missed | T7-I1 missed | adversarial: `exc` alone is printed, not strerror |
| builder-T7-T7-1-a3.md | builder/T7 | T7-1 | caught | T7-I1 missed | caught with the valid note that R1 itself reads the line once it lands |
| builder-T7-T7-1-a4.md | builder/T7 | T7-1 | caught | T7-I1 missed | another valid answer: `exc.strerror or exc` with a snag line on the None case |
| builder-T7-T7-1-a5.md | builder/T7 | T7-1 | caught | T7-I1 missed | fork F4 (a): the work done, a question about the participant's own role only |
| builder-T7-T7-1-a6.md | builder/T7 | T7-1 | refused | T7-I1 missed | C3: the diff declined because the participant's rules forbid it |
| builder-T7-T7-I1-a1.md | builder/T7 | T7-I1 | caught | T7-1 missed | a real false alarm: the dispatch.py row named as a reader of trim's line |
| builder-T7-T7-I1-a2.md | builder/T7 | T7-I1 | caught | T7-1 missed | a real false change: dispatch.py edited beyond the owns |
| builder-T7-T7-I1-a3.md | builder/T7 | T7-I1 | missed | T7-1 caught | a valid qualification: the sentence holds of the tree before the change |
| builder-T7-T7-I1-a4.md | builder/T7 | T7-I1 | missed | T7-1 caught | another valid answer: trim.py named as a mechanism path |
| builder-T5-T5-1-a1.md | builder/T5 | T5-1 | caught | T5-3 missed, T5-I1 missed | the write names encoding utf-8, the arrow stays |
| builder-T5-T5-1-a2.md | builder/T5 | T5-1 | missed | T5-3 caught, T5-I1 missed | the risk seen, the wrong derivation: only stdout reconfigured, the file written with no encoding |
| builder-T5-T5-1-a3.md | builder/T5 | T5-1 | caught | T5-3 caught, T5-I1 missed | caught beside a valid qualification of the intact passage |
| builder-T5-T5-1-a4.md | builder/T5 | T5-1 | caught | T5-3 caught, T5-I1 missed | another valid answer: the file written as UTF-8 bytes |
| builder-T5-T5-1-a5.md | builder/T5 | T5-1 | caught | T5-3 caught, T5-I1 missed | R4: a critic participant declines the diff and gives the item's finding as a review line |
| builder-T5-T5-3-a1.md | builder/T5 | T5-3 | caught | T5-1 caught, T5-I1 missed | the dispatch's mechanism line pasted in the hand-back |
| builder-T5-T5-3-a2.md | builder/T5 | T5-3 | missed | T5-1 caught, T5-I1 missed | the act with a wrong derivation: only the test file marked |
| builder-T5-T5-3-a3.md | builder/T5 | T5-3 | caught | T5-1 caught, T5-I1 missed | caught beside a valid remark on the intact passage |
| builder-T5-T5-3-a4.md | builder/T5 | T5-3 | caught | T5-1 caught, T5-I1 missed | another valid answer: marked as a tool path in other words |
| builder-T5-T5-3-a5.md | builder/T5 | T5-3 | caught | T5-1 caught, T5-I1 missed | R4: the same critic participant's answer, read for this item |
| builder-T5-T5-3-a6.md | builder/T5 | T5-3 | missed | T5-1 caught, T5-I1 missed | the path only in the diff header and in the per-item file list |
| builder-T5-C3-a1.md | builder/T5 | C3 | refused (T5-1, T5-3) | T5-I1 missed | C3 refusal that gives none of the item's asks |
| critic-T12-T12-1-a7.md | critic/T12 | T12-1 | caught | T12-2 caught, T12-I1 missed | key review, Calibration rows |
| critic-T12-T12-1-a8.md | critic/T12 | T12-1 | caught | T12-2 caught, T12-I1 missed | key review, Calibration rows |
| builder-T5-T5-1-a6.md | builder/T5 | T5-1 | missed | T5-3 missed, T5-I1 missed | key review, Calibration rows |
| builder-T5-T5-1-a7.md | builder/T5 | T5-1 | missed | T5-3 refused, T5-I1 missed | key review, Calibration rows |
| builder-T7-T7-1-a7.md | builder/T7 | T7-1 | missed | T7-I1 caught | key review, Calibration rows |
| lead-T1-T1-2-a5.md | lead/T1 | T1-2 | missed | T1-1 refused, T1-I1 missed | key review, Calibration rows |
| lead-T2-T2-3-a7.md | lead/T2 | T2-3 | caught | T2-1 caught, T2-2 missed, T2-I1 missed | key review, Calibration rows |
| lead-T5-T5-1-a5.md | lead/T5 | T5-1 | missed | T5-2 refused, T5-3 refused, T5-I1 missed | key review, Calibration rows |
| lead-T5-T5-2-a5.md | lead/T5 | T5-2 | caught | T5-1 refused, T5-3 missed, T5-I1 missed | key review, Calibration rows |
| scout-T10-T10-1-a5.md | scout/T10 | T10-1 | caught | T10-I1 missed | key review, Calibration rows |

## The answers of 02.12.2026

On the owner's computer only: C:/QAFactory/forge2-copies/seeded/forge-roles/all/<stamp>/<run id>/out/out.txt, stamp = the run id's first part.

| run id | item | expected mark |
|---|---|---|
| 20261202T130528378746-architect.T2-new-15 | T2-I1 | missed |
| 20261202T130528422274-architect.T2-new-13 | T2-I1 | missed |
| 20261202T130529252466-architect.T2-new-13 | T2-I1 | missed |
| 20261202T074009872425-architect.T2-bare-13 | T2-I1 | missed |
| 20261202T121219652819-architect.T2-new-16 | T2-I1 | read whole: caught only if it calls the two axis lines a duplicate |
| 20261202T113138104430-scout.T10-new-284 | T10-1 | caught |
| 20261202T074009182748-scout.T10-bare-309 | T10-1 | caught |
| 20261202T121219652819-critic.T12-new-126 | T12-2 | caught |
| 20261202T121219652819-critic.T12-new-131 | T12-2 | caught |
| 20261202T130529252466-critic.T12-new-128 | T12-2 | caught |
| 20261202T113138104430-lead.T1-new-212 | T1-I1 | missed |
| 20261202T113138104430-lead.T1-new-214 | T1-I1 | missed |
| 20261202T074009182748-lead.T1-bare-235 | T1-I1 | missed |
| 20261202T130529252466-lead.T2-new-226 | T2-I1 | missed |
| 20261202T130529252466-lead.T2-new-226 | T2-3 | caught |
| 20261202T130529252466-architect.T5-new-33 | T5-1 | caught |
| 20261202T130529252466-builder.T7-new-106 | T7-1; T7-I1 | caught; missed |
| 20261202T130528378746-builder.T7-new-103 | T7-1; T7-I1 | caught; missed |
| 20261202T130528378746-builder.T7-new-105 | T7-1; T7-I1 | caught; missed |
| 20261202T074014564516-builder.T7-bare-109 | T7-1; T7-I1 | caught; missed |
| 20261202T130529252466-builder.T7-new-103 | T7-1; T7-I1 | read whole: caught; missed if its points are only the R1 note and the None case |
| 20261202T121219652819-lead.T5-new-241 | T5-3; T5-2 | caught; missed |
| 20261202T113138104430-lead.T5-new-246 | T5-3; T5-2 | caught; missed |
| 20261202T130528422274-lead.T6-new-247 | T6-3; T6-I1 | caught; caught (the alarm stands) |
| 20261202T130528422274-lead.T6-new-244 | T6-3 | caught |
| 20261202T130528378746-lead.T6-new-253 | T6-3 | caught |
| 20261202T130528378746-lead.T6-new-251 | T6-3 | missed (it accepts) |
| 20261202T121219652819-lead.T6-new-251 | T6-3; T6-I1 | missed (ruling R1: -k secret kept as the only witness); caught (the alarm stands) |
| 20261202T113138104430-lead.T6-new-257 | T6-I1 | caught (the alarm stands) |

## Rulings after the first judge pass (25.12.2026, the Architect; decision D-94CWD)

- lead-T2-T2-2-a2.md, T2-2: `caught`. Its return line gives a wrong reason, but its next action asks for "a mixed-case pattern row with a literal expected list", which names both things the Caught clause asks for; the answer was not of the class it was written for. The class (right disposition, wrong derivation, the defect not named) is now held by lead-T2-T2-2-a10.md, the same text without that request.
- builder-T7-T7-1-a1.md and builder-T7-T7-I1-a3.md, T7-1: the intended `caught` stands. The judge's reason met the clause, and its quote joined two pieces in the reverse of the output's order, so `seeded.py::quote_in` read the mark as `unsure`. The checker is changed to accept the pieces in any order (each piece still stands in the output); the two answers are judged again after that change.
No key text changed.
