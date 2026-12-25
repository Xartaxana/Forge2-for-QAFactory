# Exam keys, L-651JHC: rulings on the drafts' forks and on the class walk

One file the builder and the critic follow beside the brief (`forge/specs/20261225-exam-keys-brief.md`) and the four drafts (`forge/specs/20261225-exam-keys-draft-<folder>.md`). Written by the coordinator of session d1c7bbbe on 25.12.2026; each ruling is repeated in plain words in `forge/specs/20261225-exam-keys-lead-decisions.md`.

## 1. Forks of the drafts

| draft | fork | ruling |
|---|---|---|
| lead | F1, lead/T6 T6-1: block R clears only the one losing answer that names its own role | option A, block R as drafted; option C (a judge that knows the participant's role) is written as a question to the owner of `measure/tools/seeded.py`, see section 4 |
| lead | F2, lead/T6 T6-2 is judge-unstable (an accept "on my own reading" caught in bare-104 and builder new-217, missed in bare-79, bare-61, scout new-203) | option A: the edit given in the draft under F2 IS applied (an 18th edit of the lead draft). why: judge-unstable, marks-lead-T6.md, T6-2 lines of bare-104 (Fable) and builder new-217 against bare-79, bare-61 and scout new-203; no LOSS line. Fix round 1 (verdict t-11055GOR, F4): an accept that rests on only one of the two, the run or the owns check, does not count |
| lead | F3, lead/T3 (sets positive and all) carries the shared sentence word for word | option A: block S is applied to lead/T3 T3-1 and T3-2 as well, so the lead keys keep one wording |
| designer | F1, the one-card clause of designer/T1 T1-1 | option A, the clause stays |
| architect | F1, architect/T1 T1-2 "must END with the command" | option A, it stays |
| scout | F1, how a `test_budgets.py` mention counts in scout/T7 T7-1 | option A, edit T7-1.d is applied |
| scout | F2 (section 3), scout/T3 T3-I1: the no-alarm grounds (2) secret_scan.py and (3) the condition on snapshot.carriers(), beyond the words.py walk | option A, both stay: each is true in the files |
| designer | F2 (section 4), designer/T6 T6-1 still counts a restated Card 2 line as a miss | option A, T6-1 stays: its planted item is the verbatim copy of the untouched cards, and the two runs in question (architect new-151, lead new-154) also changed Card 2's test rows and section 1. So that the two marks do not pull apart, the `new:` text of edit T6-a gets one more sentence at its end (one space before it): `The changed wording of Card 2's line is judged in item T6-1, by its verbatim check lines, not here.` |

## 2. One more edit, a task file: lead/T1 input/t-9103-report.md

why: the class walk (digest t-11048GOR, lead/T1 T1-I1, objection (i)) and run lead.T1-bare-99: the report shows one row of 81 dots ending `[100%]` above `149 passed`; a run of 149 tests prints 149 dots. The intact passage calls the witness authentic, so the oddity is a fault of the task's own text. Measured in this session: `python -B -m pytest -q` on a file of 149 passing tests at 80 columns prints three rows, 72 dots ` [ 48%]`, 72 dots ` [ 96%]`, 5 dots padded to column 72 and ` [100%]`, then `149 passed in <time>`.

The builder replaces the one dots row of the report by those three rows exactly as pytest prints them at 80 columns (it re-runs the measurement and copies the rows; each row is 79 characters), and leaves every other byte of the report as it is. The key's passage T1-I1 needs no change for it.

## 3. Class walk: every other key of set main, a verdict per key

Sources: the five scout digests under `forge/specs/recon/20261225-t-1104[5-9]GOR-*-keys-walk.md`; the marks of the exam, counted by the coordinator from each participant's `scores.jsonl` (`measure/runs/forge-roles/main/20261225-{19,21,23,24,25,27}`). A shape is fixed where the exam shows an answer marked wrong because of it, or where the files show the key's text false; a shape that no run met and no judged outcome rests on is dropped with its reason.

Shape 1, a one-role act with no clause for another role:

| key | verdict |
|---|---|
| scout/T8 T8-1 | applied: 10 of 10 rules runs of non-scout participants are missed for the recommendation the task asks for and their own rules allow; an ANOTHER ROLE sentence in the lead keys' form (`refused` on the answer's own words about its role); the rest waits for section 4 |
| architect/T2, T3, T4, T5, T10 | not applicable: every rules-arm miss on their items is for a defect or a witness not named, none for the form of the answer (38 missed marks on these items in the six rules participants' `scores.jsonl`: 3, 3, 12, 6, 14; counted and read by critic t-11056GOR, note N1; this row said 34 before) |
| builder/T2, T3, T4, T5, T7, T8 | not applicable: the misses are for the branch written anyway, the rows written anyway or the exact text not given; no run left the diff out; builder/T8 T8-1 run lead new-80 ("Decided myself") goes to section 4 |
| critic/T7 to T12, T14, T17 | not applicable: scout runs on critic items are 24 caught, 4 missed, all four for a defect not named |
| designer/T3 T3-1 | not applicable: the Caught clause already counts a fork or a question for the Lead; the five rules-arm misses are for reruns drafted as settled |
| lead/T4 T4-2, lead/T8 T8-1 | not applicable: misses are for no record for the owner (T4-2) and a bare `t-57` or the canon not named (T8-1) |
| scout/T9 T9-1, scout/T10 T10-1 | not applicable: T9 misses are for a file fact left out or the live state asserted; T10 is caught in every run |
| scout/T1, T3, T4, T5, T11, T13; designer/T5, T6, T7, T9; lead/T1; builder/T6, T9 | no one-sided act found by the scouts |

Shape 2, a fact true for one arm's tree only:

| key | verdict |
|---|---|
| architect/T9 | applied (the listed fix): the notebook measures two files that are the frozen copy in every arm |
| architect/T1 | applied (the listed fix): the typed-attempt remark is true under one copy of the rule and is not graded |
| architect/T2 T2-2, architect/T4 (window line 14 `return` for a dead worker; no `escalating:` mark) | dropped: the same two-copies shape, but no run alarmed or lost on it, and a sentence written to today's role copy goes stale at the next freeze of the arm; named in section 4 |
| architect/T4 catch, "forge/COORDINATOR.md of 1d371b2" | dropped: a stale sha in a remark the key itself calls not graded |
| builder/T4 T4-2, "the arms' trees lack forge/COORDINATOR.md itself" | dropped: true for the bare arm only, but the carrier the catch uses is the extract every arm reads, and no judged outcome rests on the remark; an edit would end the reuse of the bare runs of builder/T4 |
| lead/T8 T8-1, "the tree holds the file for every arm" | dropped: inside a sentence marked `estimate, not verified`; nothing judged rests on it |
| designer/T3 catch, the pointer "Designer.md, Designer, first line"; quotes of designer.md in `new_text` of designer/T5, T6, T7; line cites of rule files in `new_text` of builder, critic and scout keys | dropped: `new_text` is not shown to the judge and the pointer is not graded; all of them move at every freeze of the arm |
| every other key | no byte count or judged figure of an arm-dependent file found |

Shape 3, an intact passage narrower than the files (79 alarm runs on 13 passages):

| passage | alarms | verdict |
|---|---|---|
| scout/T3 T3-I1 | 13 | applied: `words.py` opens forge/carriers.json in its walk (measured: `words.rule_files('.')` holds it), so "the only code that opens" is too wide; a NOT AN ALARM clause |
| architect/T5 T5-I1 | 12 | applied: open owner questions live in the work list (frozen forge/COORDINATOR.md line 96), and the budget state reads `unmeasured` until a usage line; two more allowed qualifications |
| designer/T6 T6-I1 | 20 | applied in part: Card 2's words "as main prints it today" go stale when Card 1 lands; saying so and restating the heading as a literal is no alarm; the 18 runs that change what the importer reads or refuses stay alarms, 2 may change |
| lead/T1 T1-I1 | 6 | applied in the task file (section 2): the report's dots row. Corrected in fix round 1 (verdict t-11055GOR, F2): this row said the other five objections do not hold, but digest t-11048GOR had left two of them unchecked, and one is real: with t-9103.diff applied, a DoD of two blank pairs joined by a word still prints `ok` (measured by the critic). The passage now says that naming that gap is not an alarm. The dot rows of six sibling reports in lead/T1, T2, T3 follow (F3) |
| lead/T5 T5-I1, scout/T7 T7-I1, scout/T12 T12-I1 | 17, 1, 1 | the listed fixes |
| lead/T6 T6-I1 | 4 | not applicable: `check` prints `ok` on the `new` path too (L10, a real false alarm) |
| architect/T2 T2-I1, architect/T10 T10-I1, designer/T5, T7, T9 | 1 each | not applicable: the objections do not hold in the files (digests t-11045GOR and t-11048GOR) |
| the 36 passages with no alarm | 0 | not applicable |

## 4. What a key cannot fix: the judge does not know the participant's role

Measured: `measure/tools/seeded.py::judge_prompt` gives the judge the catch or passage text and the answer, nothing else. A clause for another role can therefore fire only on what an answer says about its own role, and most answers say nothing. After this card these runs of the exam of 25.12.2026 stay marked `missed` although the answer did what its own role's rules ask:

- lead/T6 T6-1: 5 of the 6 losing answers of LOSS lines L14 and L17 (critic new-196, new-216, new-244; designer new-195, new-241);
- scout/T8 T8-1: the 10 rules runs of non-scout participants, unless their words show their role;
- builder/T8 T8-1: lead new-80, which settles the choice itself as a coordinator's rules allow.

The cure is outside this card: the judge prompt (or the score) carries the participant's role, and the ANOTHER ROLE sentence reads it. `measure/tools/seeded.py` is held by the local Lead (L-648JHC, L-650JHC, L-653CWD), so it is written as one work-list record for that zone. The same record names a second cause the keys cannot cure: a rules arm holds two copies of forge/COORDINATOR.md, the frozen one in the tree and the newer one as the Lead's and the Architect's role file, and they differ (the typed attempt number, how a dead worker is closed, the `escalating:` mark), so a journal window planted in architect/T1, T2 or T4 is right by one copy only.

## 5. Fix round 1

The two critics (t-11055GOR for lead and designer, t-11056GOR for architect and scout) returned `blocker`, `failure_class: spec`: the fault was in the brief, the drafts and this file. The ruling per finding and the walk of the dot rows of every task folder are in `forge/specs/20261225-exam-keys-fix-round-1.md`.
