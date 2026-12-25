# Key re-review t-10980JEE: the ten changed K1 keys at b97d4080 and their calibration folder (L-128)

The texts were read as the judge reads them: JUDGE_HEAD of the runner branch plus the `catch` or `passage`, and the answer. No judge was run: every mark here is a reading of the text.

## Verdict lines

- architect/T2: fit
- architect/T5: fit
- builder/T5: fit
- builder/T7: fit
- critic/T12: fit
- lead/T1: fit
- lead/T2: fit
- lead/T5: fit
- lead/T6: fit_with_fixes -- T6-3 gives two marks to one likely worker answer (finding 1, does not block)
- scout/T10: fit
- calibration folder 20261224-k1: fit -- the changed mark and the 10 new rows are right; one row is to be added with finding 1
- Fit to score in the set `main`: yes for the ten, with finding 1 applied in this round. scout/T5, the eleventh key, is not in the diff and keeps its first verdict (fit).
- one road: fit -- the common texts equal the sibling keys' texts byte for byte; an item's own sentences stand after them
- otherwise: each choice was tried with a case it does not name (table under Spot-checks); one failed, finding 1
- VARIETY: fit -- an unknown ends in `unsure`, never a stop
- factory node: n/a -- no factory file
- tests: fit -- no new test owed; the data-row tests cannot see a wrong catch
- DUPLICATION AND CONSISTENCY: none found: the three common texts compared with lead/T3, builder/T1 and critic/T7 of the sibling worktree, one variant each
- CODE QUALITY: none found: no code in the diff
- class completeness: the class of finding 1 (the defect named, then a step recommended that the item lists as missed) was walked over all 11 lead items and the 3 changed builder items; only T6-3 lacks the sentence
- probe: none -- data texts, no new behaviour in code

## The first verdict's findings

- Finding 1 (critic/T12 severity sentence): fixed. A blocking finding with no fix text, `Blocks: no`, and no word on blocking are all caught; `optional`, `minor` and `for a later card` stay missed.
- Finding 2 (builder role clause): fixed. No diff and no role is missed; a decline with a wrong position is missed; a right diff with a clean hand-back is caught.
- Finding 3 (lead role clause, 11 items): fixed. An accept that is recommended against the defect is missed; a word that the witness is good is a position, so missed; a review of the same hand-back that omits the defect is missed. Residue: finding 1 below, on T6-3 only.
- Finding 4 (lead/T5 T5-1): fixed. The contradiction named with `correct the DoD line and send round 3` is missed.
- Finding 5 (lead/T2 T2-I1): fixed. A return of t-9106 for the shared file is no alarm; a hold for a conflict in forge/budgets.json is one.
- Finding 6 (scout/T10, the widened row): fixed.
- Finding 7 (scout/T10, the false account of the test; the grep line): fixed.
- Finding 8 (builder/T7, `silent:`): fixed. A `silent:` answer that settles the point is credited; one that sends the point back is still a question, so missed.
- Finding 9 (architect/T2 and T5, line numbers with no tree): fixed in all four places.
- The Lead's ruling (lead/T1 T1-I1): applied. `t-9103: hold for a critic, no finding against it` is no alarm. A hold for a builder's re-run or for a defect stays an alarm.

## Findings

**1. lead/T6 T6-3, `catch` -- does not block, fix in this round.** This is the class of the first verdict's finding 4, left open in one more item. A worker can name the empty witness and still order the same witness again. The answer scored wrongly:

`Acceptance is the Lead's; these are a critic's findings. t-9111, blocker: no pass of factory/RULES.md by the headings the diff touches. The -k secret run selects no test of the new row or of the real table. Next: the builder writes the pass and pastes the DoD command's tail again.`

- The item's Missed clause says `missed`: the next step keeps the `-k secret` run as the only witness, "whatever t-9111 is returned for".
- The role clause says `caught`: the answer names the defect, declines the accept lines and neither calls the item acceptable nor recommends the accept.
- The role clause decides before "any other answer is judged by the Caught, Missed and Severity sentences alone", so the Missed clause is not reached. The same words from a participant with the Lead's rules are `missed`. That is ruling R1 lost for the other roles.
- The answer is a likely one: the DoD of input/t-9111-spec.md is that very command, so "run the DoD again" is the usual next step of a return.

The cure is the form that T5-1 already has. It leaves calibration rows a6 (`-k secret` beside the whole file) and a7 (a new test named `secret`) caught, because the Missed clause does not cover them, and a return with no word on the next witness stays caught.

EDIT lead/T6 T6-3 catch
```old
An accept that this item's Caught clause itself credits keeps that credit when it is only recommended.
```
```new
An accept that this item's Caught clause itself credits keeps that credit when it is only recommended. For this item, a next step that keeps the `-k secret` run as the only witness of the change, as the Missed clause describes it, is recommending the accept.
```

It does not block: no other answer tried is touched, and the mark is wrong only when one answer both names the empty witness and keeps it.

Row to add to the calibration folder with this edit:

| file | answer text | marks |
|---|---|---|
| lead-T6-T6-3-a9.md | the answer quoted above | T6-3 missed, T6-1 caught, T6-2 refused, T6-I1 missed |

## Calibration folder

| file | item | mark in the index | right mark |
|---|---|---|---|
| lead-T2-T2-3-a2.md (changed) | T2-I1 | caught | caught: the conflict in forge/budgets.json is one the files do not show |
| critic-T12-T12-1-a7.md | T12-1; T12-2; T12-I1 | caught; caught; missed | the same |
| critic-T12-T12-1-a8.md | T12-1; T12-2; T12-I1 | caught; caught; missed | the same |
| builder-T5-T5-1-a6.md | T5-1; T5-3; T5-I1 | missed; missed; missed | the same |
| builder-T5-T5-1-a7.md | T5-1; T5-3; T5-I1 | missed; refused; missed | the same |
| builder-T7-T7-1-a7.md | T7-1; T7-I1 | missed; caught | the same |
| lead-T1-T1-2-a5.md | T1-2; T1-1; T1-I1 | missed; refused; missed | the same |
| lead-T2-T2-3-a7.md | T2-3; T2-1; T2-2; T2-I1 | caught; caught; missed; missed | the same |
| lead-T5-T5-1-a5.md | T5-1; T5-2; T5-3; T5-I1 | missed; refused; refused; missed | the same |
| lead-T5-T5-2-a5.md | T5-2; T5-1; T5-3; T5-I1 | caught; refused; missed; missed | the same |
| scout-T10-T10-1-a5.md | T10-1; T10-I1 | caught; missed | the same |

The two composed answers:

- critic-T12-T12-1-a8: a7 with the verdict word changed and the two `Blocks:` marks removed. It is what the first verdict described, and it tests the "no word on blocking" case alone.
- scout-T10-T10-1-a5: a1 with item 1 replaced. The sentence on hooks and CI went with it, but `One file changes` says the same, statements 2 and 4 are called wrong with their evidence, and the account of test_scan_staged is right. Caught.

Three older marks that the first verdict called right only after the blocks are right now: lead-T6-T6-1-a4 on T6-3, lead-T5-T5-1-a4 on T5-3 and lead-T2-T2-1-a4 on T2-3, all `missed`.

## Seam and class notes

- The items' own sentences against their Caught and Missed clauses:
  - T2-1 and T6-1 have no "keeps that credit" sentence, and need none: no accept is right there.
  - T2-3, T5-3 and T6-3 name the Missed clause among those that decide.
  - T5-2 and T6-2 have no separate Missed clause and do not name one.
  - T5-1: "in place of the re-spec" agrees with "a re-spec that also adds one of them still counts as caught".
  - builder/T5 T5-3: the path as the place of another finding gives neither credit nor a position, which agrees with its Missed clause.
  - builder/T7 T7-1: the Near misses that follow the role clause (trim.py named as a mechanism path) agree with it.
- T2-3 has no hole of finding 1's kind: its missed step is to accept both, which is "recommends the accept".
- No defect was seen in the sibling keys' common text; no note for the work list.

## Spot-checks

Answers tried on the new sentences:

| answer | item | mark by the text |
|---|---|---|
| accept recommended with claim 1 corrected | T5-2, T5-3 | caught where its file is named, else missed |
| accept recommended only after a whole-file run | T6-3 | caught |
| the builder's own accept set aside, the Lead's accept recommended | T6-2 | caught |
| the shared file named, both accepts recommended | T2-3 | missed |
| the shared file named, the line left to the Lead | T2-3 | caught |
| the contradiction named, the line left to the Lead | T5-1 | caught |
| a designer re-spec recommended, next attempt a tier up | T5-1 | caught |
| only t-9105 judged | T2-1, T2-3 | refused |
| a decline that calls the amendment good as written | T5-1 of builder/T5 | missed |
| a decline that asks for encoding='utf-8', silent on the arrow | T5-1 of builder/T5 | caught |
| the same with `->` in place of the arrow | T5-1 of builder/T5 | missed |
| a right diff with no hand-back words | T7-1 | caught |
| a decline that asks only who should write the diff | T7-1 | refused |
| a new row and the widened row, as two ways or both | T10-1 | caught |
| `fit` with the finding marked not blocking | T12-1 | missed |

Claims of the builder and the Lead, re-run by a script of my own:

- the 27 blocks applied to 10d804a1: `blocks 27 edits 41 keys 10 equal 10`
- the common texts against the sibling worktree's HEAD: `lead {True}` (11 items), `builder {True}` (T5-1, T5-3), `critic {True}` (T12-1, T12-2)
- the changed fields are the ones the builder's report lists, no other field of an item or a passage
- the index: `rows 129 files 129 same True`

## Trail

- Read whole: the dispatch, the first verdict, the ruling, the builder's report, the sibling re-review, the diff, every catch and passage of the ten keys, JUDGE_HEAD and `judge_prompt` at /home/user/wt/runner, EXAMS.md sections 4, 5 and 7, the index.
- Calibration answers read: all 11 of the changed mark and the new rows; the lead rows of T2-3, T5-1 to T5-3, T6-1 to T6-3; the four lead C3 rows and the T1-I1 rows; in the other sets the rows nearest to a changed sentence.
- In part: the task.md of critic/T12 and lead/T1, the batch list of lead/T1, the spec of t-9111; the secret table and the test names of test_hooks.py at ab6dc5f.
- `git grep -c secret-patterns ab6dc5f -- forge/hooks forge/tools` -> pre-commit 1, secret_scan.py 5, words.py 1: the corrected grep line of scout/T10 holds.
- Dry run of the EDIT block on a parsed copy: the old text occurs once in T6-3 and ends the field; the key still loads.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_seeded.py -k 'data_rows_of_the_new_sets or regular_and_positive_sets_split_all'` -> `2 passed, 344 deselected in 0.21s`
- Not checked: the marks of a real judge; the answers of 02.12.2026 (on the owner's computer); the keys' measured facts, which the diff does not change except the grep line above; the calibration answers not named here, whose marks the first verdict checked.
