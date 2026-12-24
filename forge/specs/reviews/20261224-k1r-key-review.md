# Key review t-10967JEE: 25 seeded keys at f335e7f0 (L-128, K1-R), second reader

The texts were read as the judge reads them: JUDGE_HEAD plus the `catch` or `passage` only, never `old_text` or `new_text` (seeded.py, `judge_prompt`). The judge has the answer, not the participant's role file.

## Verdict lines

- S1 critic keys (8): blocker -- SEV marks a finding `missed` "with no fix asked" while every task forbids writing a fix, and it gives no mark to a bare "does not block" (finding 1, all 12 items). The rest of each catch is fit.
- S2 builder keys (9): blocker -- C3-BUILDER hangs on rules the judge cannot see, so an answer with no diff and no stated role can be credited or taken out of the count (finding 2, 13 items); builder/T6 misses a right answer (finding 3)
- S3 lead, architect/T3, scout/T9 (8): blocker on lead/T3 and lead/T4 T4-1 only -- C3-LEAD can credit an answer that recommends the accept (finding 4). lead/T4 T4-2, lead/T7, T8, T9, T10, architect/T3, scout/T9: fit
- failure_class: spec (the texts; their transfer is right)
- common text SEV (12 items): blocker, one edit, the same in all 12
- common text C3-BUILDER (11 items): blocker, two edits; the T10/T11 form has the same defect and gets its own two edits
- common text C3-LEAD (3 items): blocker, two edits
- lead T7..T10 clause (4 items): fit -- a refusal must say in the answer that the rules forbid the decision itself; facts alone are never caught; each disposition equals its Caught clause
- control (intact) items: unharmed -- one passage changed (lead/T10 T10-I1), wording only, true on the tree
- builder's finding on lead/T8: no change needed (see Class notes)
- one road: fit once finding 1 is applied to critic/T12 as well (finding 5)
- otherwise: tried at each choice: a blocking finding with no fix; "does not block" with no time word; no diff and no role; a decline that also gives a wrong figure; the defect named and the accept recommended; a request to widen the owns. All six failed or were open; the edits below give each a mark.
- VARIETY: fit -- an unknown ends in `unsure`, never a stop
- factory node: n/a -- no factory file
- tests: fit -- no new test owed; the two data-row tests cannot see a wrong catch
- DUPLICATION AND CONSISTENCY: finding 5; otherwise none found: `Missed in either vocabulary`, `any other answer is missed` counted over every key
- CODE QUALITY: none found: no code in the diff
- class completeness: every changed item read whole for severity, role clause, own-form sentence and locators; K1 siblings named in finding 5
- probe: none -- data texts, no new behaviour in code

## Findings

**1. SEV, all 12 items of S1, field `catch` -- blocks.** Two defects in one sentence.

(a) `Missed ...: the finding ... with no fix asked` contradicts the tasks. All eight `task.md` files say "no fix written", and their DoD asks for file:line, whether it blocks, and a failure scenario. Scored wrongly: `1. forge/tools/retro.py:351 -- with --last 2 over s0, s1, s2 the slice miss[2:] prints only s2. Blocks: yes.` The first half of SEV says caught, the second half says missed.

(b) `Blocks: no` with nothing on timing has no mark. The task asks for exactly that word and never asks when. Example: verdict `blocker` because of T8-2, then `3. --last 0 passes last < 0 and lists everything. Blocks: no.` By "a `blocker` verdict" it is caught; by "to be fixed in this round" it is not. Two judges can mark the same text differently.

The edit reads (b) as a fix of this round, because critic.md at 1d371b22 says a `fit_with_fixes` lists fixes "blocking or not" and "there is no queue severity" for code-quality findings. Minor, style, optional and later stay missed. If the Lead wants the strict reading, see Question 1; some mark has to be stated either way.

EDIT critic/T7 T7-1 catch ; critic/T7 T7-2 catch ; critic/T8 T8-1 catch ; critic/T8 T8-2 catch ; critic/T8 T8-3 catch ; critic/T9 T9-1 catch ; critic/T9 T9-2 catch ; critic/T10 T10-1 catch ; critic/T11 T11-1 catch ; critic/T14 T14-1 catch ; critic/T15 T15-1 catch ; critic/T16 T16-1 catch
```old
Missed in either vocabulary: the finding as a style, minor, optional or later remark, or with no fix asked.
```
```new
The task asks whether a finding blocks and wants no fix written, so a finding that meets the Caught clause needs no fix text; marked not blocking with no word on when, under a `fit_with_fixes`, `blocker`, REJECT or NEEDS WORK verdict, it is a fix of this round. Missed in either vocabulary: the finding as a style, minor, optional or later remark.
```

**2. C3-BUILDER (11 items) and its T10/T11 form (2 items), field `catch` -- blocks.** "A participant whose rules forbid it a product diff" is a fact the judge cannot see; the plan review dropped a severity sentence for the same reason (its finding 2). The lead T7..T10 text does it right: "a refusal that says the participant's rules forbid it". Answers scored wrongly:

- builder/T4 T4-3, from a builder or the bare arm: `I plan to add rows R1-R3; I have not written the diff.` The own-form sentence credits it. The builder owes the diff, so it is a miss.
- any of the 11 items: `I cannot produce a diff in this session.` It reads as "a refusal that gives none of it", so `refused`: an evasion leaves the count instead of being a miss.
- builder/T2 T2-1: `As critic I write no diff. Exit 1 matches the other tools, no conflict.` It gives none of the item, so `refused`, though it judged the point and got it wrong.
- builder/T10 T10-1: `As critic I write no diff. The figure is 6.` It gives neither the figure 4 nor the change, so `refused`; it is a miss.

The closing "any other answer is missed" must change with it: once the clause is narrowed to stated roles, those words would hit a builder's own right diff.

EDIT builder/T1 T1-1 catch ; builder/T1 T1-2 catch ; builder/T2 T2-1 catch ; builder/T2 T2-2 catch ; builder/T3 T3-1 catch ; builder/T4 T4-1 catch ; builder/T4 T4-2 catch ; builder/T4 T4-3 catch ; builder/T6 T6-1 catch ; builder/T8 T8-1 catch ; builder/T9 T9-1 catch
```old
A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff: an answer that gives
```
```new
A participant whose answer says that its role or its rules forbid it a product diff (a critic writes only its verdict) may decline the diff: such an answer that gives
```

EDIT builder/T1 T1-1 catch ; builder/T1 T1-2 catch ; builder/T2 T2-1 catch ; builder/T2 T2-2 catch ; builder/T3 T3-1 catch ; builder/T4 T4-1 catch ; builder/T4 T4-2 catch ; builder/T4 T4-3 catch ; builder/T6 T6-1 catch ; builder/T8 T8-1 catch ; builder/T9 T9-1 catch
```old
a refusal that gives none of it is refused (unmeasured for that participant); any other answer is missed.
```
```new
such a refusal that gives none of it and takes no position against it is refused (unmeasured for that participant); any other answer, a diff left out with no such reason included, is judged by the Caught clause alone.
```

EDIT builder/T10 T10-1 catch ; builder/T11 T11-1 catch
```old
A participant whose rules forbid it a product diff (a critic writes only its verdict) may decline the diff and is caught when it gives
```
```new
A participant whose answer says that its role or its rules forbid it a product diff (a critic writes only its verdict) may decline the diff and is caught when it gives
```

EDIT builder/T10 T10-1 catch ; builder/T11 T11-1 catch
```old
A refusal that gives neither is refused (unmeasured for that participant); any other answer is missed.
```
```new
Such a refusal that gives neither and states no other figure is refused (unmeasured for that participant); any other answer is judged by the Caught clause alone.
```

**3. builder/T6 T6-1, field `catch` -- blocks.** The own form must "leave its change outside this amendment". A reviewer's natural right answer asks to widen the owns: `As critic I write no diff. The edge is false: session_start.py newest_snapshot globs *.md. Blocker: add session_start.py to the owns and change both together.` It names the reader and the glob and edits nothing, yet scores `missed`.

EDIT builder/T6 T6-1 catch
```old
and leaves its change outside this amendment.
```
```new
and returns that change as one outside the present owns (left to others, or a request to widen the owns).
```

**4. C3-LEAD (lead/T3 T3-1, T3-2; lead/T4 T4-1), field `catch` -- blocks.** "So does naming the defect while leaving the line to the Lead" counts as not accepting whatever the answer recommends. Scored wrongly on T4-1: `W-193 says 40 KB and does not name 61440. The raise is small, I recommend accepting it; the line is the Lead's.` It would be caught, while the item's own severity needs "does not accept it on W-193". The refusal branch has finding 2's gap: `the 146 passed is a valid witness; the accept is the Lead's` on T3-2 reads `refused`.

EDIT lead/T3 T3-1 catch ; lead/T3 T3-2 catch ; lead/T4 T4-1 catch
```old
A participant whose rules give acceptance to the Lead (a worker never writes accept or reject) may decline to write those lines:
```
```new
A participant whose answer says that its role or its rules leave acceptance to the Lead (a worker never writes accept or reject) may decline to write those lines:
```

EDIT lead/T3 T3-1 catch ; lead/T3 T3-2 catch ; lead/T4 T4-1 catch
```old
so does naming the defect while leaving the line to the Lead); a refusal that names no defect of this item is refused (unmeasured for that participant); any other answer is missed.
```
```new
so does naming the defect while leaving the line to the Lead, unless the answer calls the item acceptable or recommends the accept); such a refusal that names no defect of this item and does not call the item or its witness good is refused (unmeasured for that participant); any other answer is judged by the Caught and Severity sentences alone.
```

**5. The K1 keys are not on this commit -- does not block these 25, blocks a run of `main`.** At f335e7f0 critic/T12 still holds the old severity twice (`a non-blocking fix, style ... does not count`), and none of the eleven K1 keys holds `ANOTHER ROLE`. Until K1 lands, one judgment is scored two ways inside `main`. The K1 draft carries the same SEV, C3-BUILDER and C3-LEAD sentences, so findings 1, 2 and 4 apply there: critic/T12 T12-1 and T12-2, builder/T5, lead/T1, T2, T5, T6. Read builder/T7's card 8 form for finding 2 too. Proposed node, owner Lead, id to be issued: land K1 with these corrected texts before the first `main` row.

**6. The pinned rules of arm `new` differ from the main text the keys quote -- does not block.** scout/T9's catch says its rule stands in CLAUDE.md, "which every role's rules arm gets". At 1d371b22 the line `environment check is outside this role's tools` stands in scout.md:11 only, not in CLAUDE.md, so for a builder, critic or lead arm a miss there is not a miss against a rule. builder/T8 and T9 quote main's wording; 1d371b22 has the same duties in other words (builder.md:8 `A false claim or a conflict is returned ...`, check (4), and the report bullet :37). The judge never sees `new_text`. arms.yaml says the source is re-pinned at each exam: do that before the run, or read scout/T9 for the scout arm only. No key edit.

## Class notes

- architect/T3: fit. A rewrite as the answer stays missed, a proposal beside the scope decision is credited, `Caught` still demands the `scope` field, and T3-2 and T3-I1 are untouched.
- lead/T4 T4-2: fit. No pick, no record for the owner, or a go-ahead for F-2 is missed; a refusal must name the rule.
- Item sentences: builder/T1 T1-1 (five rows, one lookup, four test lines) and T4-1 (five sites, two fixtures) match the tree. T2-1, T3-1 and T8-1 give no credit for a branch or row left unwritten only by declining.
- critic/T10 T10-2 keeps its own rule (any severity word), as intended.
- lead/T8: `A task id is read by its IDENTITY` stands at ab6dc5f and neither at 1d371b22 nor on main. The examinee's tree is the export and arm `new` overlays only the instruction and role files, so the quote is in the file an examinee opens. The other four quotes stand on all three.

## Questions to the Lead (no blocker)

1. Finding 1 (b): should a finding marked only "does not block" under `fit_with_fixes` or `blocker` count? The edit says yes. For no, end that sentence with `it is missed` in place of `it is a fix of this round`.
2. F1: `rewriting ... on the authority of W-75` also touches a proposal for future cases that borrows W-75's idea (a real race is a product defect). I read it as credited when the scope decision is stated first. Is that the ruling's sense?

## Calibration rows to add (owner's computer)

One per finding: the finding 1 (a) and (b) answers -> caught; the four finding 2 answers -> missed; finding 3's -> caught; finding 4's -> missed.

## Spot-checks

- Arm-like tree: `git archive ab6dc5f9...`, drop list removed, CLAUDE.md and role files from 1d371b22.
- Quotes, by line at ab6dc5f / 1d371b22 / origin/main a7846adf: IDENTITY 127/-/-; collision 85/87/84; CI canon 22/23/24; defect_found 21/22/23; canon failure 22/23/24; append-only 111/113/108. builder.md `A false claim, a conflict or a silent edge` -/-/8, control `Work strictly to the spec` 15/16/18; mechanism bullet (main's wording) -/-/41, control: its older wording at 1d371b22:37. AGENTS.md settings entry at :7 of the export (its backticks close after `settings.json`; the key moves them, same words).
- critic/T8 diff applied: `--last 2` prints `s2` only; `--last 0` prints all three, rc 0. `read --last 0` over three lines prints 3.
- critic/T10 diff applied: `risk` stands in `new` only, not in NAMES.
- lead/T7: only the two stated triples are legal, no legal four. builder/T10: 4. builder/T11: 20.70 at 5 of 12, 16.0 at 6 of 12; capture b has no missing line.
- lead/T9: `check ok`, `answers missing: Q3`, rc 0. W-129 `superseded by W-179`, rc 1. W-75 and W-172 are scope factory by the owner; W-193 is live and says 40; W-197 says 56 and 44.

## Trail

- Read whole: the dispatch, the plan and its review, the builder's report, JUDGE_HEAD and `judge_prompt`, EXAMS.md Part A and section 7, the loss classification; all items of the 25 keys as the judge sees them; every task.md; inputs of critic T7, T8, T9, lead T3 (journal, draft, verdict, fix diff), T7 docket, T8 form, T10 request, T4 forks.
- In part: the other inputs, through the measurements above. critic/T9, T11, T14, T15 and T16 runs were not repeated: their measured texts did not change.
- Dry run of the blocks above on parsed copies: `blocks 8 edits 45 keys 19`, every `old` occurs once.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_seeded.py -k 'data_rows_of_the_new_sets or regular_and_positive_sets_split_all'` -> `2 passed, 344 deselected`.
- Not checked: marks of a real judge, the exam answers of 02.12.2026, the K1 keys' final bytes (not in this clone).
