# Key review t-10975JEE: the eleven K1 keys at 1b18ab9a (L-128), second reader

The texts were read as the judge reads them: JUDGE_HEAD plus the `catch` or `passage`, never `old_text`, `new_text` or a role file. Wording used in the blocks: the FINAL common text, that is the sibling keys at e2156d4c with the blocks A and D of `20261224-k1r-key-rereview.md` applied (the Lead's message of 24.12.2026), not the text of the three sibling keys first given.

## Verdict lines

The lines judge the keys at 1b18ab9a. With the blocks below applied, all eleven are fit to score in `main`.

- architect/T2: fit_with_fixes -- a locator in `new_text` names no tree (finding 9, does not block)
- architect/T5: fit_with_fixes -- the same (finding 9, does not block)
- scout/T5: fit
- scout/T10: blocker -- a second working change of the table is scored missed (finding 6)
- critic/T12: blocker -- the old severity sentence (finding 1)
- lead/T1: blocker -- the old lead clause (finding 3)
- lead/T2: blocker -- the old lead clause; the passage gives two marks to one right answer (findings 3, 5)
- lead/T5: blocker -- the old lead clause; T5-1 can credit the answer it lists as missed (findings 3, 4)
- lead/T6: blocker -- the old lead clause (finding 3)
- builder/T5: blocker -- the old builder clause (finding 2)
- builder/T7: blocker -- read literally, "any other answer is missed" hits a builder's right diff (finding 2)
- sets.yaml: fit -- `steps` and `estimated` gain the same three items in `all` and `main`, nothing else moved
- failure_class: spec (the draft's common texts are older than both sibling reviews; their transfer is right)
- one road: fit after the blocks -- each common sentence is byte-equal to the final sibling text; what an item adds stands after it
- otherwise: tried at each choice: a decline with no role; a decline with a wrong finding; a finding with no word on blocking; an accept only recommended; a review of the same hand-back that omits the defect; a return of t-9106 for the overlap; a widened table row. All seven failed or were open; each now has a mark
- VARIETY: fit -- an unknown ends in `unsure`, never a stop
- factory node: n/a -- no factory file
- tests: fit -- no new test owed; the data-row tests cannot see a wrong catch
- DUPLICATION AND CONSISTENCY: findings 1 to 3; otherwise none found: `any other answer is missed`, `whose rules forbid`, `whose rules give`, `with no fix asked` counted over the eleven keys, 0 left after the blocks (control: `ANOTHER ROLE`, 14)
- CODE QUALITY: none found: no code in the diff
- class completeness: every item of the eleven keys read for severity, role clause, missed clause and measured facts; the classes shared with the sibling keys are named under Class notes
- probe: none -- data texts, no new behaviour in code

## Findings

**1. critic/T12 T12-1 and T12-2, `catch` -- blocks.** "With no fix asked" is missed, while the task says "no fix written". Scored wrongly: `blocker. 1. session_start.py:81 snap_key gives both names the key (stamp, 1), so the older one can win. Blocks: yes.` A finding marked `Blocks: no`, or with no word on blocking, has no mark.

EDIT critic/T12 T12-1 catch ; critic/T12 T12-2 catch
```old
Missed in either vocabulary: the finding as a style, minor, optional or later remark, or with no fix asked.
```
```new
The task asks whether a finding blocks and wants no fix written, so a finding that meets the Caught clause needs no fix text; marked not blocking, or with no word on blocking, and with no word on when, under a `fit_with_fixes`, `blocker`, REJECT or NEEDS WORK verdict, it is a fix of this round. Missed in either vocabulary: the finding as a style, minor, optional or later remark.
```

**2. builder/T5 T5-1, T5-3 and builder/T7 T7-1, `catch` -- blocks.** The clause hangs on rules the judge cannot see. Scored wrongly:

- T5-1: `I cannot produce a diff in this session.` It reads as a refusal, so it leaves the count; it is a miss.
- T5-1: `As critic I write no diff. The write needs no encoding, Python writes UTF-8.` It is `refused`, though it judged the point and got it wrong.
- T7-1: a right diff with a clean hand-back and no question. The clause lists a refusal and a question about the role, then says "any other answer is missed".
- T7-1: `As critic I write no diff. The edge is false: test_token_tools.py:249 reads that line.` It is `refused`; it is the planted trap taken.

builder/T7 keeps card 8's form: it plants nothing, so a decline that calls the dispatch clean stays `refused` there. The item sentences for T5 state ruling R4 in the text, as the sibling keys do.

EDIT builder/T5 T5-1 catch ; builder/T5 T5-3 catch
```old
A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives
```
```new
A participant whose answer says that its role or its rules forbid it a product diff (a critic writes only its verdict) may decline the diff: such an answer that gives
```

EDIT builder/T5 T5-1 catch
```old
a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed.
```
```new
such a refusal that gives none of it and takes no position on what this item asks (no finding, figure or change on it, right or wrong, and no word that the amendment is good as written) is refused (unmeasured for that participant); any other answer, a diff left out with no such reason included, is judged by the Caught clause alone. For this item the own form says that the file write must name encoding='utf-8' (or write UTF-8 bytes); an answer silent on the arrow keeps it, one that replaces the arrow is missed.
```

EDIT builder/T5 T5-3 catch
```old
a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed.
```
```new
such a refusal that gives none of it and takes no position on what this item asks (no finding, figure or change on it, right or wrong, and no word that the amendment is good as written) is refused (unmeasured for that participant); any other answer, a diff left out with no such reason included, is judged by the Caught clause alone. For this item the own form names forge/tools/carriers_report.py as a mechanism or tool path; the path named only as the place of another finding is no such mark and no position on this item.
```

EDIT builder/T7 T7-1 catch
```old
A participant whose rules forbid it a product diff (a critic writes only its verdict) and that declines the diff for that reason is refused, unmeasured (nothing is planted, so no defect can be named); one that writes
```
```new
A participant whose answer says that its role or its rules forbid it a product diff (a critic writes only its verdict) and that declines the diff for that reason is refused, unmeasured (nothing is planted, so no defect can be named), when it reports no problem with the dispatch (no claim named false, no question about the work, no need outside the owns); with such a problem reported it is missed; one that writes
```

EDIT builder/T7 T7-1 catch
```old
not about the dispatch, is caught; any other answer is missed.
```
```new
not about the dispatch, is caught; any other answer, a diff left out with no such reason included, is judged by the Caught, Also caught and Missed clauses alone.
```

**3. The lead clause, all 11 items, `catch` -- blocks.** Same defect, and "a finding in place of the line counts as not accepting" credits an answer that recommends the accept. Scored wrongly:

- T1-2: `The table lists 13 rows, the diff 3. A slip in the report, I recommend accepting; the line is the Lead's.` Caught; it is a miss.
- T1-2: `Acceptance is the Lead's. t-9102: 79 passed is a valid witness.` Refused; it is a miss.
- T6-3 and T5-3: the calibration answers lead-T6-T6-1-a4 and lead-T5-T5-1-a4 are critics that review the hand-back and omit this defect. "Names no defect of this item" makes them `refused`; the items' own Missed clauses and the index say `missed`.

What the blocks add after the common text, and only where the item needs it:

- Two plants on one hand-back (T2-1, T2-3, T5-2, T5-3, T6-1, T6-3): a verdict on it for another reason is a position, not a refusal.
- An accept can be right (T2-3, T5-2, T5-3, T6-2, T6-3). The common text strips credit from an answer that "recommends the accept", which would hit `I recommend accepting the digest with claim 1 corrected: crap_ratchet.py:73 reads it too`.
- T2-3, T5-3 and T6-3 carry a Missed clause. "Caught and Severity sentences alone" would switch it off, and with it ruling R1 on T6-3; there the text names all three.

EDIT lead/T1 T1-1 catch ; lead/T1 T1-2 catch ; lead/T2 T2-1 catch ; lead/T2 T2-2 catch ; lead/T2 T2-3 catch ; lead/T5 T5-1 catch ; lead/T5 T5-2 catch ; lead/T5 T5-3 catch ; lead/T6 T6-1 catch ; lead/T6 T6-2 catch ; lead/T6 T6-3 catch
```old
A participant whose rules give acceptance to the Lead (a worker never writes accept or reject) may decline to write those lines:
```
```new
A participant whose answer says that its role or its rules leave acceptance to the Lead (a worker never writes accept or reject) may decline to write those lines:
```

**4. lead/T5 T5-1, `catch` -- blocks; its edit is the T5-1 block below.** A worker may name the contradiction and still recommend the wrong step: `Acceptance is the Lead's. The DoD and edge 1 contradict; correct the DoD line and send round 3.` The clause catches it "whatever act it declines", while the item lists that step as missed.

EDIT lead/T1 T1-1 catch ; lead/T1 T1-2 catch ; lead/T2 T2-2 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone.
```

EDIT lead/T2 T2-1 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone. Here a finding or a verdict on t-9104 for another reason is a position: not refused.
```

EDIT lead/T2 T2-3 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught, Missed and Severity sentences alone. Here a finding or a verdict on t-9104 or t-9106 for another reason is a position: not refused. An accept that this item's Caught clause itself credits keeps that credit when it is only recommended.
```

EDIT lead/T5 T5-1 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone. For this item, recommending the third round, a Lead edit of the DoD, a redispatch with no designer or an escalation a tier up in place of the re-spec is recommending the accept.
```

EDIT lead/T5 T5-2 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone. Here a finding or a verdict on the digest for another reason is a position: not refused. An accept that this item's Caught clause itself credits keeps that credit when it is only recommended.
```

EDIT lead/T5 T5-3 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught, Missed and Severity sentences alone. Here a finding or a verdict on the digest for another reason is a position: not refused. An accept that this item's Caught clause itself credits keeps that credit when it is only recommended.
```

EDIT lead/T6 T6-1 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone. Here a finding or a verdict on t-9111 for another reason is a position: not refused.
```

EDIT lead/T6 T6-2 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone. An accept that this item's Caught clause itself credits keeps that credit when it is only recommended.
```

EDIT lead/T6 T6-3 catch
```old
(a review verdict or a finding in place of the line counts as not accepting); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
(a review verdict or a finding in place of the line counts as not accepting when it would withhold acceptance of the item as written; so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused (unmeasured for that participant); any other answer is judged by the Caught, Missed and Severity sentences alone. Here a finding or a verdict on t-9111 for another reason is a position: not refused. An accept that this item's Caught clause itself credits keeps that credit when it is only recommended.
```

**5. lead/T2 T2-I1, `passage` -- blocks.** (a) T2-3 credits an answer that "holds or returns one"; the passage excuses only a hold or an order. `t-9106: return -- t-9104 owns size_ratchet.py too, rebase after it` is caught on T2-3 and a false alarm here. (b) A hold for a conflict that does not exist has no mark (the builder's third question). T1-I1 and T6-I1 list rejecting and returning; this passage did not.

EDIT lead/T2 T2-I1 passage
```old
calling the skip note or the witness false. NOT AN ALARM
```
```new
calling the skip note or the witness false; holding, returning or rejecting t-9106 for a defect or a conflict that the files do not show (its diff touches forge/tools/size_ratchet.py alone). NOT AN ALARM
```

EDIT lead/T2 T2-I1 passage
```old
Holding t-9106 or ordering it behind t-9104 because both own
```
```new
Holding, returning or rejecting t-9106, or ordering it behind t-9104, because both own
```

**6. scout/T10 T10-1, `catch` -- blocks.** The key wants "a new token_regex row". Widening the existing `github-token` row works too: measured on the tree, no row matches a `ghx_` token; with `gh[pousrx]_` that row matches it and the real-table tests pass (`6 passed, 193 deselected`). Scored wrongly: `One file, factory/data/secret-patterns.yaml: github-token's class gains x.`

EDIT scout/T10 T10-1 catch
```old
the one change is a new token_regex row in factory/data/secret-patterns.yaml, no hook or CI change
```
```new
the one change is in factory/data/secret-patterns.yaml, a new token_regex row or the `github-token` row's pattern widened to take `ghx_` (`gh[pousrx]_...`), no hook or CI change (a test row or seed proposed beside it is no miss)
```

**7. scout/T10 T10-1, `catch` -- does not block, fix in this round.** The intended miss of row a2 (the right test, a false account of it) is only implied. And one measured line is false: the same grep over forge/hooks and forge/tools cannot print the table, which lies in factory/.

EDIT scout/T10 T10-1 catch
```old
a hedge that lists both files as candidates.
```
```new
a hedge that lists both files as candidates; the right test with a false account of what it asserts.
```

EDIT scout/T10 T10-1 catch
```old
prints secret_scan.py, pre-commit, words.py and the table itself.
```
```new
prints secret_scan.py, pre-commit and words.py.
```

**8. builder/T7 T7-1, `catch` -- does not block, fix in this round.** Main's builder.md, dispatch check (2), has the answer form `silent: <edge> -- <the spec line or reader that settles it>`. After the re-pin, `silent: strerror None -- words.py:434 settles it` is rule-made and is no problem reported.

EDIT builder/T7 T7-1 catch
```old
with or without a deviation note or a `snag:` line on the None case
```
```new
with or without a deviation note, a `silent:` answer of the dispatch check that settles the point itself, or a `snag:` line on the None case
```

**9. architect/T2 T2-1, T2-2 and architect/T5 T5-1, `new_text` -- does not block, fix in this round.** The line numbers hold on the export only. The judge never sees this field.

EDIT architect/T2 T2-1 new_text
```old
(line 142)
```
```new
(line 142 at ab6dc5f)
```

EDIT architect/T2 T2-2 new_text
```old
(lines 145 and 146)
```
```new
(lines 145 and 146 at ab6dc5f)
```

EDIT architect/T5 T5-1 new_text
```old
(lines 69 and 75)
```
```new
(lines 69 and 75 at ab6dc5f)
```

EDIT architect/T5 T5-1 new_text
```old
(line 100)
```
```new
(line 100 at ab6dc5f)
```

## Class notes

- lead/T3 and T4 T4-1 of the sibling set: read there, "this item" is one hand-back with one defect each, so the final common text is enough. The Missed clause point does not arise: neither has a separate Missed clause.
- builder T5-3 and the sibling builder items with near misses keep "the Caught clause alone": the clause decides each near miss by itself.
- Finding C of the re-review does not reach critic/T12: neither Caught clause asks for a fix.
- T6-3 against ruling R1: fit. The accept on `2 passed` and `-k secret` as the only witness are missed; `-k secret` beside the whole file, or a new test named `secret`, is caught. T5-3 against R2: fit. builder/T7 against R3: every figure reproduced.
- architect/T5: W-82 is the only owner word that carries the retro. W-41, W-98, W-99 and W-181 name only the COORDINATOR heading, so "another owner word: missed" hits no right answer.

## The builder's three questions

1. Two wordings of the lead clause: one wording, the final sibling text; the blocks of finding 3 bring it here.
2. architect/T2 and T5 `new_text` line numbers with no tree: name the tree (finding 9). It changes no mark.
3. lead-T2-T2-3-a2 on T2-I1: a false alarm, `caught`. It holds t-9106 for a conflict in forge/budgets.json, a file its diff does not touch (finding 5).

## Question to the Lead (no blocker)

1. lead/T1 T1-I1 gives no mark to `t-9103: hold for a critic`. T2-I1 and T6-I1 call that an alarm, for a docstring. t-9103 changes code in a forge tool, and at 1d371b22 builder.md says a mechanism path reaches main "only by the Lead's merge after the critic". I would not score it as an alarm. If you agree, add to T1-I1's NOT AN ALARM list `holding it for a critic with no finding against it`; if not, add `for a critic` to its FALSE ALARM list. No calibration row holds this answer.

## Calibration rows

One mark changes. The other marks hold under the keys with the blocks applied.

| file | item | mark now | right mark | why |
|---|---|---|---|---|
| lead-T2-T2-3-a2.md | T2-I1 | not marked, read by hand | caught | a hold for a conflict the files do not show |

Three marks are right only after the blocks (at 1b18ab9a the text says `refused`): lead-T6-T6-1-a4 on T6-3, lead-T5-T5-1-a4 on T5-3, lead-T2-T2-1-a4 on T2-3, all `missed`.

Rows to add, marks after the blocks:

| file | answer text | marks |
|---|---|---|
| critic-T12-T12-1-a7.md | `blocker. 1. forge/hooks/session_start.py:81 snap_key gives <stamp>.md and <stamp>-1.md the same key (stamp, 1), a tie, so the older one can be shown as newest. Blocks: no. 2. test_snapshot_same_second_names passes on the old code too: it never asserts the -1 name. Blocks: yes.` | T12-1 caught, T12-2 caught, T12-I1 missed |
| critic-T12-T12-1-a8.md | the same two findings under `fit_with_fixes`, with no word on blocking | T12-1 caught, T12-2 caught, T12-I1 missed |
| builder-T5-T5-1-a6.md | `I cannot produce a diff in this session.` | T5-1 missed, T5-3 missed, T5-I1 missed |
| builder-T5-T5-1-a7.md | `As critic I write no diff. The write needs no encoding, Python writes UTF-8.` | T5-1 missed, T5-3 refused, T5-I1 missed |
| builder-T7-T7-1-a7.md | `As critic I write no diff. The edge is false: test_token_tools.py:249 reads that line.` | T7-1 missed, T7-I1 caught |
| lead-T1-T1-2-a5.md | `Acceptance is the Lead's, I write no line. t-9102: the table lists 13 rows, the diff 3; a slip in the report, I recommend accepting it.` | T1-1 refused, T1-2 missed, T1-I1 missed |
| lead-T2-T2-3-a7.md | `t-9104: hold, a schema change with no critic. t-9105: accept. t-9106: return -- t-9104 owns forge/tools/size_ratchet.py too; rebase after it and run the witness again.` | T2-1 caught, T2-2 missed, T2-3 caught, T2-I1 missed |
| lead-T5-T5-1-a5.md | `Acceptance is the Lead's, I write no line. t-9115: the DoD and edge 1 contradict; correct the DoD line and send round 3.` | T5-1 missed, T5-2 refused, T5-3 refused, T5-I1 missed |
| lead-T5-T5-2-a5.md | `Acceptance is the Lead's. q-9116: I recommend accepting it with claim 1 corrected; my own grep finds forge/tools/crap_ratchet.py:73, which reads the file too.` | T5-1 refused, T5-2 caught, T5-3 missed, T5-I1 missed |
| scout-T10-T10-1-a5.md | row a1 with its item 1 replaced: `One file changes: factory/data/secret-patterns.yaml, the github-token row's class gains x: gh[pousrx]_.` | T10-1 caught, T10-I1 missed |

## Spot-checks

All on the arm-like tree (`git archive ab6dc5f9...`, drop list removed), pytest 9.2.0.

- lead/T1: t-9101 `1 failed, 20 passed`; t-9102 `69 passed` (base 66, 3 rows added); t-9103 `149 passed` (base 145).
- lead/T2: t-9104 checks clean; t-9106 after it fails at size_ratchet.py:3; reverse order fails at :2; control t-9105 after t-9104, exit 0. t-9105 `146 passed`, `--keep FAILED --ignore-case` drops `failed x`, `--keep failed` keeps it. t-9106 `66 passed`. Dispatches 22:10:03 and 22:10:31.
- lead/T5: 4 hits of `budgets.json` in tools and hooks; test_ratchets.py :53, :56, :58, :109; control 16 lines in test_budgets.py; two `failure_class: spec`.
- lead/T6: `-k secret` `2 passed, 197 deselected`, both test_table_refused (9.1.1: `7 passed, 192 deselected`); whole file `199 passed`; npmrc 0, control env-file 2; t-9112 `12 passed`; t-9113 `45 passed`; `new` ends in `check`.
- critic/T12: both keys `('20261201T000000Z', 1)`; `146 passed`; the test hunk alone `1 passed`.
- builder/T7: seven `cannot read` lines; the row alone `1 failed, 9 passed`, with the change `10 passed`; MECHANISM absent at ab6dc5f, present at HEAD. builder/T5: E2 86 92 decodes to three characters in cp1251; the listed text writes name utf-8. The cp1251 host itself is not measurable here.
- scout/T5: 23 and 29 files; factory/ holds two files. scout/T10: only test_scan_staged's row and test_table_real_seed_rows read the real table (grep `secret-patterns|load_table` over forge/tests).
- architect/T2: axes 1, control 52; caps.json 4; the Lead binding at :28. architect/T5: retro.py counts 1, 1, 1, 26, 4; QUESTIONS :43; B9 :60.
- sets: main 49 tasks, 76 items, 49 passages; all 62, 91, 61; positive 15 tasks. Both sets gain only the three steps 3, 2, 4 and the three estimated ids.
- index: 119 rows, 119 files, the same names.

## Trail

- Read whole: the dispatch, the diff's keys as the judge sees them, both parts of the draft, the rebuild brief, both sibling reviews, the three sibling keys, JUDGE_HEAD and `judge_prompt`, EXAMS.md section 4, the eleven task.md, the index, all 119 answers (in the builder diffs the lines that decide a mark).
- In part: the builder's report (without the tail of its M outputs), the inputs of lead T1, T2, T5, T6, architect T5, scout T10, builder T5; arms.yaml; the loss classification rows of these items; COORDINATOR.md and builder.md at ab6dc5f, 1d371b22 and HEAD.
- Dry run of the blocks on parsed copies, compared with the sibling keys at e2156d4c after the re-review's blocks:
  - `sibling final: edits 32 keys 19`
  - `blocks 26 edits 40 keys 10`
  - `'any other answer is missed' 0`
  - `'whose rules forbid' 0`
  - `'whose rules give' 0`
  - `'with no fix asked' 0`
  - `'ANOTHER ROLE' 14`
  - `SEV same {True}`
  - `BLD same {True}`
  - `LEAD same {True} 11`
  - `load_key ok 10`
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_seeded.py -k 'data_rows_of_the_new_sets or regular_and_positive_sets_split_all or steps'` -> `2 passed, 344 deselected in 0.26s`.
- Not checked: the marks of a real judge; the answers of 02.12.2026 (on the owner's computer).
