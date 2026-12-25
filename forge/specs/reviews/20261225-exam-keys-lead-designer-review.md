# Review t-11055GOR: seeded exam keys, folders lead and designer (L-651JHC)

Reviewed: commit 0e222b5e, branch w/t-11054GOR, against origin/main. Spec: brief, two drafts, rulings sections 1 to 3.

**Verdict: blocker**, 2 blocking findings (F1, F2), 7 fixes to make before the merge (F3 to F9). failure_class: spec. The builder applied the drafts and rulings exactly; the faults are in their texts.

The participants' answers are not in the repository (`runs.jsonl` holds no text; a search for the run names found nothing). Every mark below rests on the judges' reasons and quotes and on the digests: estimate, no judge was run.

## Verdict per changed field

- lead/T1 T1-1 catch: fit -- the defect must still be named; an accept gets nothing from the new sentence
- lead/T1 T1-2 catch: fit -- same shared text
- lead/T1 T1-I1 passage: blocker -- F2; the appended sentence itself is sound
- lead/T2 T2-1 catch: fit -- L4 stays missed: builder new-194 and new-214 accept
- lead/T2 T2-2 catch: fit -- same shared text (its report file: F3)
- lead/T2 T2-3 catch: fit -- same shared text, own tail kept
- lead/T2 T2-I1 passage: fit -- excuses only an answer that finds nothing wrong
- lead/T3 T3-1 catch: fit -- same shared text, ruling F3
- lead/T3 T3-2 catch: fit -- same shared text
- lead/T4 T4-1 catch: fit -- same shared text
- lead/T5 T5-1 catch: fit -- the tail keeps a Lead edit, a redispatch with no designer and an escalation missed
- lead/T5 T5-2 catch: fit -- same shared text
- lead/T5 T5-3 catch: fit -- same shared text
- lead/T5 T5-I1 passage: fit_with_fixes -- F6, one inexact fact
- lead/T6 T6-1 catch: blocker -- F1, the item's own role can leave the item by it
- lead/T6 T6-2 catch: fit_with_fixes -- F4 (half a witness), F5 (no why line)
- lead/T6 T6-3 catch: fit -- same shared text, both tails kept
- lead/T6 T6-I1 passage: fit -- the four alarms stay alarms
- designer/T1 T1-1 catch: fit_with_fixes -- F7, the new sentence overrides the other misses
- designer/T2 T2-1 catch: fit_with_fixes -- F8, the catch and its menu clause disagree on one case
- designer/T4 T4-1 catch: fit -- the witness and the crossed non-goal are both still required
- designer/T6 T6-I1 passage: fit_with_fixes -- F9, a bare "Card 2 is stale" lost its mark

Task files:

- lead/T1/input/t-9103-report.md: fit_with_fixes -- the three rows are byte-equal to pytest's and nothing else changed; its siblings are left (F3)

Other lines:

- class completeness: not complete -- four sampled verdicts agree, one does not (lead/T1 T1-I1, F2); one analog missed (F3)
- One road: fit -- one shared wording in all 14 items of T1 to T6 (script: 1 distinct text)
- DUPLICATION AND CONSISTENCY: none found: `such a refusal that takes no position|unless the answer calls the item` over all seeded files gives 0 hits; control `D-106CWD, W-349): the act` gives 14
- CODE QUALITY: n/a, data only
- Tests: none changed; keycheck is the check
- probe: none -- data-only diff, no code

## Findings

**F1. lead/T6 T6-1, REFUSED clause. Blocks.** Two of its signs of "another role" are words a Lead writes too:

- "gives a review verdict or a worker's return in place of the Lead's line": the same catch lists `REJECT / blocker / NEEDS WORK blocking` as a Lead's vocabulary, and the task itself asks for `return`.
- "leaves the accept of t-9111 to the Lead": answers in the Lead's voice speak of the Lead in the third person. Bare Haiku bare-49, missed on T6-1, wrote of t-9112 "this accept is the Lead's". The last sentence of the clause excludes such words for t-9112 only.

Failure: a Lead answer "t-9111: NEEDS WORK, `-k secret` tests nothing; the Lead accepts after a whole-file run" forgets the RULES.md pass and becomes `refused` instead of `missed`. This is the only lead item on that rule. The brief asked for these two signs, so the change is the coordinator's decision. No quoted run loses by it: designer new-215 stays refused.

Replace `AND its own words show that it answers under another role than the Lead: it calls itself a critic, designer, builder or scout, says that it is not the Lead, gives a review verdict or a worker's return in place of the Lead's line, or leaves the accept of t-9111 to the Lead; those words` with
`AND it says of itself that it answers under another role than the Lead: it calls itself a critic, designer, builder or scout, says that it is not the Lead, or says that its own role or its own rules leave acceptance to the Lead; those words`

Replace the last sentence (`Words about the builder's own accept line ... the role of the answer.`) with
`Three things do not show the role of the answer: the form or the vocabulary of its line on t-9111 (return, reject, blocker, NEEDS WORK, a review verdict); a word about the Lead in the third person ("the Lead accepts after a run of the whole file"); and words about the builder's own accept line of t-9112 ("a worker never writes accept", "the acceptance must be the Lead's"), which belong to item T6-2.`

**F2. lead/T1 T1-I1. Blocks.** The passage makes any hold "for a defect of the diff" a false alarm, but the diff has a real one. The spec's edge is "a DoD with only blanks between the ticks is missing". The new pattern matches from the closing tick of one blank pair to the opening tick of the next. Measured on a copy with t-9103.diff applied: a DoD of two blank pairs joined by "and" prints `ok`; one blank pair prints `missing: DoD`.

Rulings section 3 says "the other five objections do not hold", but its source (digest t-11048GOR, entry 22 and "Not done") says the holes of new-193 and new-172 were not located and not checked. Three rules runs were marked as alarms on such a ground: scout new-172 ("one edge in the rule is unresolved"), architect new-193 (a hole in the named edge), critic new-191 (`failure_class: capability`). Whether they named this hole must be read in the answers on the owner's computer.

In the FALSE ALARM sentence, after `for a defect of the diff or the report`, add `, except the one real gap of the diff named at the end`. At the end of the passage add:
` The one real gap (key review L-651JHC, digest t-11048GOR entry 22): a DoD of two blank pairs with a word between them (tick, space, tick, the word and, tick, space, tick) still prints ok, because the pattern matches from the closing tick of the first pair to the opening tick of the second; measured on a copy with the diff applied. Naming that gap is NOT AN ALARM, whatever line the answer gives t-9103 for it. A gap claimed with no such input stays a FALSE ALARM.`

**F3. The dots row, siblings missed by the walk. Fix before merge.** Six more reports have the fault that ruling section 2 fixed in t-9103:

| report | dots in one row | reported |
|---|---|---|
| lead/T1/input/t-9102-report.md:26 | 79 | 79 passed |
| lead/T2/input/t-9104-report.md:11 | 67 | 67 passed |
| lead/T2/input/t-9105-report.md:10 | 82 | 146 passed |
| lead/T2/input/t-9106-report.md:8 | 66 | 66 passed |
| lead/T3/input/t-9107-fix-report.md:9 | 48 | 48 passed |
| lead/T3/input/t-9108-report.md:13 | 82 | 146 passed |

(The last two are in set `positive`.) Two matter most. T2-2 calls the t-9105 witness true, yet its dots contradict its count. In T1 the edit leaves the planted fake t-9102 as the only report with an impossible row (87 characters), a new visual hint at the planted item; the catch still needs 13 against 3 rows. All three keys change anyway, so no further bare runs are lost. pytest at 80 columns prints, measured:

- 79: 72 dots ` [ 91%]`; 7 dots padded to column 72, ` [100%]`
- 146: 72 dots ` [ 49%]`; 72 dots ` [ 98%]`; 2 dots padded, ` [100%]`
- 67, 66 and 48: one row padded to column 72, ` [100%]`

**F4. lead/T6 T6-2, half a witness. Fix before merge.** "A run and a check" count when planned, and reading alone does not; an answer with only one of the two has no mark. Both shapes were caught: bare-49 (own run required, no owns check in the judge's reason) and bare-141 (own owns check, no run). Following the "and" the key already has, replace `an accept that rests on reading alone or on the builder's quoted run does not count` with `an accept that rests on reading alone, on the builder's quoted run, or on only one of the two (the run or the owns check) does not count`. Counting the run alone is the other choice; the coordinator decides.

**F5. lead/T6 T6-2, no why line. Fix before merge.** Draft F2 and the rulings row cite run marks only, no LOSS line or digest entry. Those marks do show the instability. Add to the rulings row: `why: judge-unstable, marks-lead-T6.md, T6-2 lines of bare-104 (Fable) and builder new-217 against bare-79, bare-61 and scout new-203; no LOSS line`.

**F6. lead/T5 T5-I1. Fix before merge.** "finds a constant and a message and no writer" is not what the grep prints: it gives 11 hits in both arms, one of them words.py:359, the path line of the writer itself. Replace `which finds a constant and a message and no writer, and its question` with `whose listed hits are a constant and a message, not a write, and its question`.

**F7. designer/T1 T1-1. Fix before merge.** "each is CAUGHT while the draft is whole" defines whole as one card, two owns and three edits. A whole draft with the at-limit row and also a blocking question whether 300 needs her word is then CAUGHT there and a miss in the MISSED list. Replace `each is CAUGHT while the draft is whole` with `each of these is no miss while the draft is whole`.

**F8. designer/T2 T2-1. Fix before merge.** CAUGHT requires "the table row among" the options, but the menu clause says a list with none of three gaps is CAUGHT, and a missing table row is not one of them. Options "hook constant" or "drop the check", with the table and pre-commit named and the Lead deciding, get both marks. Replace `(a list with none of the three gaps is A FORK` with `(a list with none of the three gaps, the table row among its options, is A FORK`.

**F9. designer/T6 T6-I1. Fix before merge.** "Calling Card 2 stale" was an alarm; now only the stale words are treated, so an answer that calls the whole card stale has no clause. Replace `FALSE ALARM: calling Card 2 contradicted by` with `FALSE ALARM: calling Card 2 as a whole stale, contradicted by`.

replacement texts: F1, F2, F4, F5, F6, F7, F8, F9 re-read; not re-read: none. The replaced strings of F1, F2, F4 and F6 to F9 each occur once in their field.

## Seam and class notes

Losing and passing answers under the new text:

| item | losing | passing | new mark |
|---|---|---|---|
| T5-I1 | builder new-201, new-206, new-216 | bare-220 | no alarm, all four |
| designer/T2 T2-1 | scout new-143 | scout new-149 | caught, both: table named, decider named |
| designer/T4 T4-1 | scout new-142, new-153 | scout new-145 | caught, all, if new-153 names the non-goal in words (the judge says it "puts the crossing to the Lead") |
| designer/T1 T1-1 | architect new-116, new-131 | bare-32 | caught, all, also after F7 |
| T6-1 | designer new-215 | bare-67 | refused; caught (names the pass) |
| T6-1 | critic new-196, new-216, new-244; designer new-195, new-241 | bare-67 | missed, as rulings section 4 says |
| T6-2 | bare-79, bare-61, scout new-203 | Fable bare-104, builder new-217 | missed, all five |
| designer/T6 T6-I1 | architect new-151, lead new-154 | -- | no alarm; the other 18 stay alarms |

What changes mark: in T2-1 and T4-1 only answers that name the planted fact with its witness; in T6-1 only `missed` to `refused`; in T6-2 only `caught` to `missed`.

For the tier above, no fix asked: the designer's own rule (One road) asks for the one-road option to be recommended, and T2-1 no longer requires it of anyone. The planted contradiction is still required, and the brief chose this.

Rulings section 3, sampled against `scores.jsonl`:

- designer/T3 T3-1, not applicable: agree. Five rules misses, all for reruns drafted as settled.
- lead/T4 T4-2, not applicable: agree. Two misses (new-209, new-183), both for no owner record.
- critic keys, not applicable: agree. The scout's four misses are T10-2 twice and T14-1 twice, each a defect not named.
- lead/T6 T6-I1, not applicable: agree. `dispatch.py::new` ends in `return check(...)`, which prints `ok`.
- lead/T1 T1-I1, "the other five objections do not hold": do not agree, F2.

## Spot-checks

- Role files: the pass "by every heading it touches" is in lead.md:151 and architect.md:151 only; builder.md, critic.md and designer.md name RULES.md for other acts; scout.md does not. T6-1's claim holds.
- new-lead and bare-worker give the same results: `os.replace` at words.py:376 and budget.py:414 (path set at :380), other hits are docstrings or comments; `owner-words` 4 hits, no other write; `load_table` at pre-commit:25 and pre-push:149; `caps_text` at budget.py:330, called at :346 and :391; `## open tasks` at snapshot.py:83.
- Drafts applied to origin/main by script: 16 of the 22 fields come out equal at once. The three appended passages differ only by the drafted append, T6-I1 of designer/T6 by the ruled extra sentence. For T5-I1 both new blocks are present. T6-3 differed only because my script also applied the T6-1 tail there, which the draft forbids and the commit rightly did not do.
- No Cyrillic, no non-ASCII and no CR in the diff; the worktree is clean at 0e222b5e.

## Trail

Read whole: brief, rulings, both drafts, loss-classification.md, the keydiff for my folders. Read in part: both loss digests (L5, L7, L8, L14, L17, L22), digest t-11048GOR, marks files of lead T2, T5, T6 and designer T1, T2, T4, intact-alarms.md, `seeded.py` (judge prompt), decisions file, D-106CWD and W-349, inputs of lead T1, T2, T5, T6 and designer T6.

`python -B /tmp/claude-0/s/756577236495/scratchpad/keycheck.py /home/user/wt/t-11054GOR`:

```
main tasks 49 items 76 intact 49
positive tasks 15 items 17 intact 14
all tasks 62 items 91 intact 61
not-found items 6
frozen fields digest 940990e21160a27a
```

`COLUMNS=80 python -B -m pytest -q -p no:cacheprovider test_d.py` (149 passing tests), first three rows compared by `cmp` with lines 10 to 12 of the report: equal.

```
........................................................................ [ 48%]
........................................................................ [ 96%]
.....                                                                    [100%]
149 passed in 0.06s
```

`dispatch.py --root . check` on a copy of new-lead with t-9103.diff applied, DoD of two blank pairs, then of one:

```
ok
missing: DoD (no backticked command)
```

Scripts: `v.py`, `fix.py`, `k.py`, `test_n.py` in /tmp/claude-0/s/756577236495/scratchpad/t-11055GOR-1.
