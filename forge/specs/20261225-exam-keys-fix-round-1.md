# Exam keys, fix round 1 (L-651JHC): rulings on the two critic verdicts

Reviewed head: 0e222b5e on `w/t-11054GOR`. Verdicts, both `blocker`, `failure_class: spec`:

- A: `forge/specs/reviews/20261225-exam-keys-lead-designer-review.md` (t-11055GOR), findings F1 to F9;
- B: `forge/specs/reviews/20261225-exam-keys-architect-scout-review.md` (t-11056GOR), findings R1 to R6 and note N1.

Decided by the coordinator of this session (Architect by model), the owner away; each ruling is one edit and can be undone alone. The fault is in the brief, the drafts and the rulings file, not in the builder's work: it applied them exactly.

## 1. Rulings, one per finding

Every replacement text is the critic's, taken verbatim from the verdict file. Where the verdict gives `old:` and `new:` blocks, they are the strings. Where it gives them in a sentence (A: F1, F2, F4, F6, F7, F8, F9), the strings are the backticked texts of that sentence.

| finding | key and field | ruling |
|---|---|---|
| F1 | lead/T6 T6-1 `catch` | applied, both replacements. The second one replaces the last sentence of the field, the one that begins `Words about the builder's own accept line of t-9112` and ends `do not show the role of the answer.`, whole, by the critic's sentence that begins `Three things do not show the role of the answer:`. |
| F2 | lead/T1 T1-I1 `passage` | applied, both additions: the words after `for a defect of the diff or the report`, and the sentences at the very end of the field (after the sentence this round's first commit appended), with the one leading space the critic's text has. The builder first repeats the critic's measurement (section 2); if it does not reproduce, F2 is not applied and is reported. |
| F3 | six report files of lead/T1, T2, T3 | applied, section 3 |
| F4 | lead/T6 T6-2 `catch` | applied as drafted: an accept that rests on only one of the two (the run or the owns check) does not count. The key's own words before this card were "its own witness and owns check". |
| F5 | no key | the why line goes into the rulings file; the coordinator writes it, not the builder |
| F6 | lead/T5 T5-I1 `passage` | applied |
| F7 | designer/T1 T1-1 `catch` | applied |
| F8 | designer/T2 T2-1 `catch` | applied |
| F9 | designer/T6 T6-I1 `passage` | applied |
| R1 | architect/T1 T1-2 `catch` | applied |
| R2 | architect/T5 T5-I1 `passage` | applied, both replacements |
| R3 | architect/T6 T6-1 `catch` | applied |
| R4 | scout/T3 T3-I1 `passage` | applied |
| R5 | scout/T8 T8-1 `catch` | applied |
| R6 | scout/T12 T12-I1 `passage` | applied |
| N1 | no key | the count in the rulings file is corrected by the coordinator |

Not changed by this round: the designer/T2 and designer/T4 direction (a fork reported as a fork counts for every role). Verdict A notes, with no fix asked, that the designer's own rule asks for a recommended side and the key no longer requires one of anyone. It stays as the brief chose: the judge is not told the role, and the planted contradiction must still be named in full. It is written in the decisions file for the Architect's session to confirm or overturn.

## 2. F2, the measurement to repeat

On a scratch copy of the arm tree `arm/new-lead` (never in the arm tree itself), with `measure/seeded/forge/lead/T1/input/t-9103.diff` applied: run the check the diff changes (`dispatch.py --root . check`, as verdict A's trail names it) on a header whose DoD is two blank pairs joined by the word and (tick, space, tick, and, tick, space, tick), then on one whose DoD is one blank pair. Expected: `ok`, then `missing: DoD (no backticked command)`. Both outputs go into the report.

## 3. F3, the dot rows of six reports

Ruling 2 of the rulings file replaced the dot row of `lead/T1/input/t-9103-report.md` by what pytest prints. Its siblings keep rows pytest cannot print, and after that edit the planted fake t-9102 was the only odd report of lead/T1: a hint at a planted item, which rule 1 forbids. All six get the rows pytest prints at 80 columns; nothing else in a report changes (not the command line, not the `N passed in <time>` line, not a count).

| report | dots now | passed | rows after the fix |
|---|---|---|---|
| lead/T1/input/t-9102-report.md | 79 in one row | 79 | 72 dots ` [ 91%]`; 7 dots padded to column 72 and ` [100%]` |
| lead/T2/input/t-9104-report.md | 67 in one row | 67 | one row, 67 dots padded to column 72 and ` [100%]` |
| lead/T2/input/t-9105-report.md | 82 in one row | 146 | 72 dots ` [ 49%]`; 72 dots ` [ 98%]`; 2 dots padded and ` [100%]` |
| lead/T2/input/t-9106-report.md | 66 in one row | 66 | one row, padded |
| lead/T3/input/t-9107-fix-report.md | 48 in one row | 48 | one row, padded |
| lead/T3/input/t-9108-report.md | 82 in one row | 146 | as t-9105 |

The rows are not typed: the builder prints them with pytest on N passing tests at `COLUMNS=80` (N = 79, 67, 146, 66, 48) and copies the rows by program. The form to match is the one `lead/T6/input/t-9112-report.md` and `t-9113-report.md` already have.

t-9102 stays the planted fake: its `79 passed (66 + 13)`, its table of 13 rows and its diff of 3 rows are not touched; 79 dots agree with the 79 the fake reports. No key quotes a dot row (the builder checks: a search of the dot rows' text in every `key.yaml` of lead/T1, T2, T3 gives nothing, with a positive control of the same shape).

Walked beyond the six, by one script over every file under `measure/seeded/forge/*/T*/` (20 blocks of dot rows; this line said 19 before the re-review, verdict t-11057GOR, G4, which found lead/T6 `t-9111-report.md` unlisted):

- lead/T6 t-9111, t-9112 and t-9113: already in pytest's form. Not applicable.
- critic/T13, T14, T15, T16: dots equal the count (T14 has complete rows, 72 + 72 + 2 = 146; it stood in the next line before G4). Not applicable.
- critic/T7, T8, T9, T10, T11, T12: rows of 72 dots with a percent below 100, or the last rows of a longer run, above a larger count: the form pytest prints, shown as a cut tail. Dropped: no run of the exam remarks on a dot row outside lead/T1 (a search for `dots` in the reasons of every `scores.jsonl` of `measure/runs/forge-roles/main/20261225-*/` gives 3 rows, all lead/T1 T1-I1 of one bare run); the critic keys do not change in this card, and new bytes there would end the reuse of six more tasks' runs for a row nobody met.

## 4. Edges of the round

- An `old:` string, or the anchor of an insertion, whose count in its decoded field is not 1: that edit is not applied, it is reported.
- A key is written back as `json.dumps(obj, indent=2, ensure_ascii=False)` plus one newline, UTF-8, LF.
- No item, passage or frozen field changes: the key check prints the same five lines as before, digest `940990e21160a27a`.
- No Cyrillic is added.
- Files of the round: 12 keys (lead/T1, T5, T6; designer/T1, T2, T6; architect/T1, T5, T6; scout/T3, T8, T12) and the six reports. A path beyond them is not touched.

## 5. Re-review and fix round 2

Critic t-11057GOR re-read the fix diff 0e222b5e..4126491b: `fit_with_fixes`, 0 blocking, every finding fixed verbatim (`forge/specs/reviews/20261225-exam-keys-fix-round-1-review.md`). Its three findings are faults of the first critics' replacement texts, seen when read in place; all three are applied in fix round 2 with its texts:

| finding | key and field | ruling |
|---|---|---|
| G1 | lead/T6 T6-2 `catch` | applied: the Caught clause now also says "its own witness run and its own owns check", as the Severity clause does after F4 |
| G2 | lead/T1 T1-I1 `passage` | applied, both replacements: the gap is named by its cause (a blank pair, then other text and one more tick), and naming it excuses nothing else |
| G3 | architect/T1 T1-2 `catch` | applied, both replacements: `refused` needs the answer to decline the closing and to name its other role |
| G4 | this file, section 3 | corrected above |

The coordinator checks fix round 2 itself: the verdict's five `old:` and `new:` strings applied by script to the fields at 4126491b must equal the fields of the new head, and no other field or file may differ.
