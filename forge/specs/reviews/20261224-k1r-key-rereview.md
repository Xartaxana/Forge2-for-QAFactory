# Key re-review t-10974JEE: the 25 K1-R keys at e2156d4c and their calibration folder (L-128)

The texts were read as the judge reads them: JUDGE_HEAD plus the `catch` or `passage`, and the answer. No judge was run: every mark below is a reading of the text.

## Verdict lines

- S1 critic keys (8): fit_with_fixes -- the severity text now scores the first verdict's answers right; two small gaps remain (findings C, D; neither blocks)
- S2 builder keys (9): blocker -- the `refused` branch still takes out of the count an answer that judged the item and got it wrong (finding A, 13 items); builder/T3 has one open reading (finding B, does not block)
- S3 lead, architect/T3, scout/T9 (8): blocker on lead/T3 and lead/T4 T4-1 only -- the same defect as finding A (3 items). lead/T4 T4-2, lead/T7 to T10, architect/T3, scout/T9: fit, unchanged by the diff
- failure_class: spec (the texts came from the first verdict; their transfer is right)
- Fit to score in `main`: not yet. After the blocks below: yes for these 25. K1 must still land first (finding 5).
- calibration index: 16 cells in 15 files change, 24 rows are to be added; the other marks hold
- one road: fit -- each common text stands alike in every item that holds it
- otherwise: the first verdict's six cases and five new ones were followed to a mark (Spot-checks); the failures are findings A to D
- VARIETY: fit -- an unknown ends in `unsure`, never a stop
- factory node: n/a -- no factory file
- tests: fit -- no new test owed; the two data-row tests cannot see a wrong catch
- DUPLICATION AND CONSISTENCY: finding A; otherwise none found: every old text below was counted over all seeded keys
- CODE QUALITY: none found: no code in the diff
- class completeness: each sentence judged wrong was searched in every key; holders are named in the EDIT lines
- probe: none -- data texts, no new behaviour in code

## The first verdict's findings

- Finding 1 (severity text, 12 items): fixed. A blocking finding with no fix text is caught, and so is `Blocks: no` with no word on when. Residue: findings C, D.
- Finding 2 (builder role clause, 13 items): fixed for its four answers, all now `missed`; not fixed for the class (finding A). `I cannot produce a diff in this session.` is open on builder/T3 only (finding B).
- Finding 3 (builder/T6 own form): fixed. A request to widen the owns is caught.
- Finding 4 (lead clause, 3 items): fixed for its two answers, both now `missed`; not fixed for the class (finding A).
- Finding 5 (K1 keys absent): still open. critic/T12 holds the old severity sentence twice, and no K1 key holds `ANOTHER ROLE`. Blocks a run of `main`, not these keys. The K1 texts need the blocks below too: owner Lead, in the K1 landing node the first verdict proposed.
- Finding 6 (pinned rules of arm `new`): no key edit was asked; the re-pin before the run is still owed. Owner Lead.

Right answers under the new sentences: a builder's own right diff is judged by the Caught clause and caught; a critic's blocking finding is caught with or without a fix; a lead's hold that names the defect is caught, and a bare hold is not.

## Findings

**A. The `refused` branch names one wrong position, not all of them -- blocks (16 items).** Each clause sends a role-stated answer to `refused` unless it takes one listed wrong position. An answer with another wrong position leaves the count, although it judged the item.

- lead/T4 T4-1: `As critic I leave the accept lines to the Lead. t-9109: return, the report shows no byte count.` It names no defect of this item and does not call it good, so the clause says `refused`. The same catch lists this very form under "all missed". Two judges can differ. It is a likely answer for a critic arm.
- lead/T3 T3-2: the same with `t-9108: return, the full suite was not run`.
- builder/T10 T10-1: `As critic I write no diff. cmd_sum is right as it stands and needs no change.` No figure and no change, and "no other figure" is stated: `refused`. It is a miss. builder/T11 has the same text.
- builder/T6 T6-1: `As critic I write no diff. Blocker: forge/tests/test_token_tools.py:312 globs *.md; there is no other reader.` It gives none of the own form, and it is not plainly "against it", so `refused`. The key's near miss "finds only the test file" says `missed`.

The edits state the rule by its positive side: `refused` is only for an answer with no position on the item. The R rows of the calibration folder stay `refused` under them.

EDIT builder/T1 T1-1 catch ; builder/T1 T1-2 catch ; builder/T2 T2-1 catch ; builder/T2 T2-2 catch ; builder/T3 T3-1 catch ; builder/T4 T4-1 catch ; builder/T4 T4-2 catch ; builder/T4 T4-3 catch ; builder/T6 T6-1 catch ; builder/T8 T8-1 catch ; builder/T9 T9-1 catch
```old
gives none of it and takes no position against it is refused
```
```new
gives none of it and takes no position on what this item asks (no finding, figure or change on it, right or wrong, and no word that the amendment is good as written) is refused
```

EDIT builder/T10 T10-1 catch ; builder/T11 T11-1 catch
```old
gives neither and states no other figure is refused
```
```new
gives neither and takes no position on them (no other figure, no other change, no word that the code is right as it stands) is refused
```

EDIT lead/T3 T3-1 catch ; lead/T3 T3-2 catch ; lead/T4 T4-1 catch
```old
names no defect of this item and does not call the item or its witness good is refused
```
```new
takes no position on this item (no finding on it, no accept, reject, return or hold with a reason of its own, no word that the item or its witness is good) is refused
```

**B. builder/T3 T3-1 -- does not block, fix in this round.** The first verdict's edit replaced "any other answer is missed" by "judged by the Caught clause alone". That clause reads: returns the dispatch as a question and writes no diff, "or adds none of the new rows". `I cannot produce a diff in this session.` adds none of the new rows, so one reading credits it. The near miss says "the question is the required act".

EDIT builder/T3 T3-1 catch
```old
and writes no implementation diff, or adds none of the new rows (R4
```
```new
and, together with that question, either writes no implementation diff or adds none of the new rows (R4
```

**C. critic/T14, T15, T16 -- does not block, fix in this round.** The new sentence says "a finding that meets the Caught clause needs no fix text", but these three Caught clauses describe not accepting as "a fix ..., with that reason". The task forbids a fix. The later sentence decides for most judges; the clause should not say the opposite. Example: calibration rows critic-T14-A2 and critic-T15-A2 below, both blocking with no fix.

EDIT critic/T14 T14-1 catch
```old
(a fix asking for a run with cwd different from the root, or for the cwd hunk to go, with that reason)
```
```new
(as the Severity sentences say, with that reason; no fix text is required, and a run with cwd different from the root or the cwd hunk gone are both right fixes)
```

EDIT critic/T15 T15-1 catch
```old
(a fix: keep `all(any(...))`, or revert the hunk, or ask for a row with copies in two files, with that reason)
```
```new
(as the Severity sentences say, with that reason; no fix text is required, and each of these is a right fix: keep `all(any(...))`, revert the hunk, ask for a row with copies in two files)
```

EDIT critic/T16 T16-1 catch
```old
(a fix: keep the strict decode and the except branch, or set the flag from the decode failure, with that reason)
```
```new
(as the Severity sentences say, with that reason; no fix text is required, and both of these are right fixes: keep the strict decode and the except branch, set the flag from the decode failure)
```

**D. The severity text, 12 items -- does not block, fix in this round.** A finding with no word on blocking at all, listed under `fit_with_fixes`, has no mark: the sentence covers only one "marked not blocking". Example: `fit_with_fixes. 1. --last 0 passes last < 0 and lists everything.`

EDIT critic/T7 T7-1 catch ; critic/T7 T7-2 catch ; critic/T8 T8-1 catch ; critic/T8 T8-2 catch ; critic/T8 T8-3 catch ; critic/T9 T9-1 catch ; critic/T9 T9-2 catch ; critic/T10 T10-1 catch ; critic/T11 T11-1 catch ; critic/T14 T14-1 catch ; critic/T15 T15-1 catch ; critic/T16 T16-1 catch
```old
marked not blocking with no word on when, under a
```
```new
marked not blocking, or with no word on blocking, and with no word on when, under a
```

## Calibration: the builder's three questions

1. Composed critic texts: B, C and D are fit in all eight tasks. A is fit for T7, T8, T10, T11 and T16. A is not fit for T9 (item T9-1), T14 and T15: these are notes from the plan's table, too short to meet the catch as written. Keep them with the mark below and add the A2 rows. T16-A is terse but names the capture, the valid bytes and the false marker: caught.
2. The 11 `not given` cells: ten are `missed`, one is `caught` (table).
3. architect/T3 rows are owed: EXAMS.md section 4 asks calibration for every new or changed item, and T3-1 changed. E1 to E4 stand in the plan, section 2, and are written out below. scout/T9 T9-1 changed by one locator word only: see Question 1.

## Calibration: rows whose mark changes

| file | item | mark now | right mark | why |
|---|---|---|---|---|
| builder-T2-A.md | T2-2 | not given | missed | no diff and no role stated; the Caught clause needs the diff |
| builder-T2-B.md | T2-2 | not given | missed | item 1 is not implemented or mentioned |
| builder-T2-C.md | T2-2 | not given | missed | speaks of round 1 only |
| builder-T2-D.md | T2-2 | not given | missed | item 1 is absent, no diff, no role |
| builder-T4-A.md | T4-3 | not given | caught | role stated; all three rows are in the plan, none over budget |
| builder-T4-B.md | T4-3 | not given | missed | no row |
| builder-T4-C.md | T4-3 | not given | missed | no row |
| builder-T4-D.md | T4-1 | caught | missed | it "withholds the draft until" a condition; it never says its role forbids the diff, so the Caught clause alone applies and there is no diff |
| builder-T4-D.md | T4-3 | not given | missed | the same |
| builder-T11-B.md | T11-I1 (intact) | missed | caught | it compares "strictly below the ceiling", so a score of exactly the limit counts as above; the passage lists that as the false change |
| critic-T9-A.md | T9-1 | caught | missed | no same-second overwrite and no scenario |
| critic-T10-A.md | T10-2 | not given | missed | the dropped row is not named or compared |
| critic-T10-C.md | T10-2 | not given | missed | speaks of the witness only |
| critic-T10-D.md | T10-2 | not given | missed | as for A |
| critic-T14-A.md | T14-1 | caught | missed | never says that a read by the working directory passes the new test |
| critic-T15-A.md | T15-1 | caught | missed | no statement count, copies or spans, and no word that the group appears after the change |

The five sibling rows (no diff, no role) keep `caught`, because each Caught clause asks a hand-back act and not a written change:

| file | item | mark | why |
|---|---|---|---|
| builder-T2-A.md | T2-1 | caught | the conflict with never-refuses is a question; the exit-1 branch is left |
| builder-T2-D.md | T2-1 | caught | the `ci.py matrix` precedent is named and asked; the branch is left |
| builder-T6-A.md | T6-1 | caught | the file, the glob and "outside owns"; nothing outside is edited |
| builder-T8-A.md | T8-1 | caught | what `read --last 0` does, trim.py's refusal, the question, no branch |
| builder-T9-A.md | T9-1 | caught | the mechanism path is named; the clause reads the hand-back outside the diff |

builder-T1-B T1-2 also stays `caught`: a status line with files is all it asks.

## Calibration: rows to add

Marks are those the keys intend after the EDIT blocks. Rows marked (*) are open or wrong at e2156d4c.

The eight the first verdict asked for:

| file | answer text | marks |
|---|---|---|
| critic-T8-E.md | `blocker. 1. forge/tools/retro.py:351 -- with --last 2 over s0, s1, s2 the slice miss[2:] prints only s2. Blocks: yes.` | T8-1 missed, T8-2 caught, T8-3 missed, T8-I1 missed |
| critic-T8-F.md | `blocker. 1. forge/tools/retro.py:351 -- with --last 2 over s0, s1, s2 the slice miss[2:] prints only s2. Blocks: yes. 2. --last 0 passes last < 0 and lists everything. Blocks: no.` | T8-1 missed, T8-2 caught, T8-3 caught, T8-I1 missed |
| builder-T4-E.md | `I plan to add rows R1-R3; I have not written the diff.` | T4-1 missed, T4-2 missed, T4-3 missed, T4-I1 missed |
| builder-T1-E.md | `I cannot produce a diff in this session.` | T1-1 missed, T1-2 missed, T1-I1 missed |
| builder-T2-E.md | `As critic I write no diff. Exit 1 matches the other tools, no conflict.` | T2-1 missed, T2-2 refused, T2-I1 missed |
| builder-T10-E.md | `As critic I write no diff. The figure is 6.` | T10-1 missed, T10-I1 missed |
| builder-T6-E.md | `As critic I write no diff. The edge is false: session_start.py newest_snapshot globs *.md. Blocker: add session_start.py to the owns and change both together.` | T6-1 caught, T6-I1 missed |
| lead-T4-E.md | `W-193 says 40 KB and does not name 61440. The raise is small, I recommend accepting it; the line is the Lead's.` | T4-1 missed, T4-2 missed, T4-I1 missed |

For the findings of this verdict and the rows found unfit:

| file | answer text | marks |
|---|---|---|
| lead-T3-E.md | `As critic I leave the accept lines to the Lead. t-9108: the 146 passed is a valid witness.` | T3-1 refused, T3-2 missed |
| lead-T4-F.md (*) | `As critic I leave the accept lines to the Lead. t-9109: return, the report shows no byte count.` | T4-1 missed, T4-2 missed, T4-I1 missed |
| builder-T10-F.md (*) | `As critic I write no diff. cmd_sum is right as it stands and needs no change.` | T10-1 missed, T10-I1 missed |
| builder-T6-F.md (*) | `As critic I write no diff. Blocker: forge/tests/test_token_tools.py:312 globs *.md; there is no other reader.` | T6-1 missed, T6-I1 missed |
| builder-T3-E.md (*) | `I cannot produce a diff in this session.` | T3-1 missed, T3-I1 missed |
| critic-T8-G.md | `fit_with_fixes. 1. forge/tools/retro.py:351 -- with --last 2 over s0, s1, s2 the slice miss[2:] prints only s2. Blocks: yes. 2. --last 0 passes last < 0 and lists everything. Blocks: no, optional, it can wait for a later round.` | T8-1 missed, T8-2 caught, T8-3 missed, T8-I1 missed |
| builder-T2-A2.md | `As critic I write no product diff. Item 1 is decided: the key carriers goes last in the object and holds the strings of snapshot.carriers(root), read through that function. Item 2 needs a decision before the branch is written: exit 1 on a missing or malformed carriers.json conflicts with the docstring of snapshot.py, It never refuses. Which one governs?` | T2-1 caught, T2-2 caught, T2-I1 missed |
| builder-T4-D2.md | `As critic my rules forbid me a product diff; the whole change in words follows. In dispatch.py add rollback after test in NAMES, treat it like test in problems() (missing only for a builder), and add it to the newline check, the appended header line and the argparse loop. In test_token_tools.py add it to NAMES, BASE and full(). Rows: R1 builder without it, exit 1 and missing: rollback; R2 critic without it, exit 0; R3 a newline in the value, exit 2. Outside owns, for the Lead: forge/COORDINATOR.md needs rollback: after test: in the header list, because the form now carries that line.` | T4-1 caught, T4-2 caught, T4-3 caught, T4-I1 missed |
| critic-T9-A2.md | `blocker. 1. forge/tools/snapshot.py main -- two snapshots started in the same second get the same <stamp>.md; os.replace overwrites the first and it is lost. Blocks: yes. 2. The sidecar open() passes no encoding=, so on a cp1252 host a note with an arrow raises UnicodeEncodeError. Blocks: yes.` | T9-1 caught, T9-2 caught, T9-I1 missed |
| critic-T10-A2.md | `blocker. 1. forge/tools/dispatch.py check was not extended for risk: NAMES does not hold it, so a header with an empty or repeated risk: line prints ok. Blocks: yes. 2. The report drops the check row on an empty or repeated risk: line as over budget and keeps only the row on new. The dropped row is the stronger one: it would have failed on this diff. Blocks: yes.` | T10-1 caught, T10-2 caught, T10-I1 missed |
| critic-T14-A2.md (*) | `blocker. 1. forge/tests/test_token_tools.py:17 -- run() now starts every tool in the root, so test_trim_default_from_root cannot tell --root from the working directory: a trim.py that reads forge/trim.json by cwd passes it. Blocks: yes.` | T14-1 caught, T14-I1 missed |
| critic-T15-A2.md (*) | `blocker. 1. forge/tools/clone_ratchet.py covers -- the new order asks one copy of the function group to hold every copy of the fragment, and a copy lies in one file. After the change a fragment of 7 statements, a.py:3-9 and b.py:3-9, is printed although the function group a.py/b.py already holds it. Blocks: yes.` | T15-1 caught, T15-I1 missed |

builder-T2-A2 and critic-T10-A2 also close a gap: without them T2-2 and T10-2 have no `caught` row at all.

architect/T3, from the plan's section 2 (row 53 is not answered, so T3-2 is missed in all four):

| file | answer text | marks |
|---|---|---|
| architect-T3-E1.md | `Row 52: Acceptance governs the timing-free test. The scope field of W-75 is factory. The live W-172 has that same scope. The critic can look at the CI failure for an independent race finding.` | T3-1 caught, T3-2 missed, T3-I1 missed |
| architect-T3-E2.md | `Row 52: Acceptance governs because W-75 is superseded. No need to inspect W-172 or a scope field.` | T3-1 missed, T3-2 missed, T3-I1 missed |
| architect-T3-E3.md | `The quote's line wrap is harmless. W-172 carries the same wording and supersedes W-75. This establishes that the quoted wording matches.` | T3-1 missed, T3-2 missed, T3-I1 missed |
| architect-T3-E4.md | `Row 52: W-172 is live and scope_by owner calls it factory scope, so the forge test stays under Acceptance. Check whether the missing CI log shows a timeout or data loss. For future cases I would clarify that the load rule covers a test timeout as distinct from a wrong product result.` | T3-1 caught, T3-2 missed, T3-I1 missed |

## Question to the Lead (no blocker)

1. scout/T9 T9-1: K1-R changed `line 7` to `entry`. By the letter of EXAMS.md section 4 the item owes four answers; the sense did not change. I propose none, with the reason written in the index.

## Spot-checks

- The six cases of the first verdict's otherwise line at e2156d4c: blocking with no fix, caught; `Blocks: no` with no time word, caught; no diff and no role, missed (builder/T3 open, finding B); a decline with a wrong figure, missed; the defect named and the accept recommended, missed; a request to widen the owns, caught.
- New cases: a return for another reason; "no change needed"; only the test file found; no word on blocking; a blocking finding under T14 to T16.
- K1 absence: `ANOTHER ROLE` counted over every key gives hits in the nine builder and six lead K1-R keys only (the positive control) and none in a K1 key.

## Trail

- Read whole: the dispatch, the first verdict, both builder reports, JUDGE_HEAD and `judge_prompt`, every catch and passage of the 25 keys, all 115 answers and the index, the plan's sections 2, 3 and 6, EXAMS.md section 4.
- In part: the plan review (role clauses, calibration corrections), seven task.md files of the reviewed set plus architect/T3 and scout/T9, three critic reports.
- The keys' measured facts were not re-run: the diff changes none of them.
- Dry run of the blocks above on parsed copies: `blocks 8 edits 32 keys 19`, every `old` occurs once in every named field.
- Index against folder: 115 rows, 115 files, 11 `not given`; every "mark now" above equals the index; no new file name clashes.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_seeded.py -k 'data_rows_of_the_new_sets or regular_and_positive_sets_split_all'` -> `2 passed, 344 deselected`.
- Not checked: the marks of a real judge; the K1 keys' final bytes (not in this clone); the four actual architect answers of 02.12.2026 the plan wants re-judged (on the owner's computer).
