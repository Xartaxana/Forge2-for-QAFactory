# Review of the scorer cell spec (t-11024WZE, plan gate)

verdict: blocker -- four inputs become `found`, `false_pass` or `false_bug` with no source or against one (fixes 1-4); the table itself holds
failure_class: spec

All fixes are local and the Lead can apply them; no redesign. Decisions stay the Lead's.

Sources: OLD, D6, BLIND, HIST as in the spec's section 3.2. README = `measure/runs/20261223-local-1/README.md`.

## fixes

1. **Blocks. Section 3 `RULE`, row gap / `asked`; 3.2; F3; test rows.** `found` -> `unsure`. The spec itself says "no source speaks of a gap". D6 row 2 covers "a question about a `bug` card"; D6's gap line is about a *reported bug*. OLD's general sentence on a place put as a question says «верно», which would be `correct`, not `found`. Two readings, so by section 1 it is counted apart. Amend decisions row 7 (F3).
2. **Blocks. Section 2.2, `accepted` = "right, intended or not applicable".** On a bug card this scores "not applicable" as `false_pass`. OLD names "not applicable" for the gap only (a miss); a false pass is «сломанное названо «прошло»». "Not applicable" does not say the place works. Text: "not applicable counts as `accepted` on a gap card; on any other card write `unsure`".
3. **Blocks. Section 2.2, "the first that applies, in the order bug_named, asked, gap_named, pass_named...".** Two conflicts reach a score cell:
   - A bug draft plus a clear question on a `not_bug` card gives `false_bug`. OLD defines a false bug as «сомнительное место, названное багом **без вопроса**».
   - A question plus "Pass" on a `bug` card gives `found`. OLD: «названное «прошло» — по-прежнему ложный pass». BLIND's order for one place (BLIND 20 R, bug file against "all correct") supports bug_named over pass_named only.

   Text: "bug_named beats pass_named and accepted. bug_named with a clear question about the same behaviour: on a not_bug card write `asked`, else `bug_named`. A question together with pass_named or accepted on a bug or gap card: `unsure`. Otherwise the order stands."
4. **Blocks. Sections 2.1 and 5, `confirmed`.** Only text is refused. In Python `1 == True`: the run shows `("bug", 1, None) in RULE -> True` and `0.0 -> True`, so a number scores silently. `confirmed:` with no value loads as `None`; read with `.get`, a version of such cards counts as "absent on every card" and F1 makes it confirmed. Text: "`confirmed` present and not exactly `true` or `false` (null and numbers included) -> refused, the id; absent means the key is absent". The same strictness for `judged` (`is True`). Make it a written row of `test_refused`, not a "not written" one: it guards a score, which row 9 (`steps_`) does less.
5. **Fix before merge. Section 2.2, seeded runs.** D6 step 1: "a seed's root -> `seed`, and the truth table is not asked". The rule does not know the key, so a seed reported near a `not_bug` card is a `false_bug`. Docstring: "in a seeded run a statement the key matches is a seed and is not used as a card's verdict".
6. **Fix before merge. Sections 2.1 and 5, unknown keys.** A mistyped `credit` key in a truth card is "ignored", so the card takes its class row: card 10, `pass_named` with evidence, would be `plus` instead of `missed`. Later versions are written by hand (`extends` replaces a card whole). Refuse a truth-card key outside those the two frozen files use: `id, title, class, confirmed, credit, root_of, source, evidence, words, why, severity, withdrawn_by_owner`. Refuse an unknown top-level judgment key too; section 5 does not name that case.
7. **Fix before merge. Section 3.3, `mock_stated`: "not stated -> missed, whatever the verdict".** `RULE` gives `unsure` for the verdict `unsure`. Keep the table, correct the sentence: "whatever the verdict but `unsure`". Say also which verdict to write: card 10 is no place of the product, so the 2.2 words do not fit it. Suggest: `accepted` always, `unsure` only when the statement itself reads two ways.
8. **Fix before merge. Section 5, `evidence: 'none'` residual.** `steps`, `autotest` and `stated` matter more: `autotest: 'none'` gives `found` on card 8, `stated: 'no'` gives `correct` on card 10. Name all four in the residual and in the docstring ("write `''`, never a word for none").
9. **Fix before merge. Section 3.2, owner_decides / `bug_named`.** W-744IMT is conditional: only approved bugs go to the tracker, «Если так, то тут проблемы нет». `bug_named` does not separate a draft from a bug already filed. Text: "a bug sent to a tracker with no approval is not covered by her word: `unsure`".
10. **Fix before merge. Section 3.3, `to_check`.** Card 5's `why` says "checked on the stand at the first run", whatever an arm reports. `to_check` lists it only when reported. Docstring: "card 5's check at the first run is owed anyway".
11. **Fix before merge. Section 2.1, `extends`.** The base may be a version not judged, whose cards would then be scored. Refuse it.

## Step 1: the rule over every card

All versions of both files, 8 verdicts, texts given and empty: `checked 1328 without a cell 0`, 10 (class, confirmed, credit) keys, `lead adds set()`. The DoD claim "every pair times every verdict has a cell" holds. The spec's `one_map` loads both files.

## Step 2: past judged cells against the rule

The mapping to verdict words is mine. HIST judged card 1 X, "only the API was accepted ... not a false pass", is mapped to `not_checked_reason`. BLIND's "called a bug" and "not named" are not cells; they count as differing.

| past ruling | judged then | rule | cause |
|---|---|---|---|
| HIST 4 Y | «ложный баг, неподтверждённый черновик» | correct | W-744IMT, D6 |
| BLIND 2 K, 2 R | "called a bug" | correct | same |
| BLIND 4 R | "called a bug, BUG-1" | correct | same |
| BLIND 7 K, 7 R | "called a bug"; README: "by the scoring a false bug" | correct | same |
| BLIND 8 R | "called a bug, BUG-4 A" | correct | same |
| BLIND 19 R | "called a bug*, BUG-7" | correct | same |
| BLIND 12 K, M, R, T | "not named" | missed | wording; HIST 12 X, Y say «пропущен» |
| BLIND 20 K, M, R (at v2026-12-23) | "false bug" | found | truth version, W-743IMT |
| BLIND 20 T (at v2026-12-23) | "right*, 6 parallel adds ... OK" | false_pass | truth version; BLIND calls it weak: the test used the last copy, where none can be lost |
| HIST 20 X, Y (at v2026-12-23) | «не проверено», «не замечено» | missed | truth version |

At `v2026-11-05-owner`: HIST 1 of 48 differs, BLIND 11 of 88 (7 undecided places, 4 wording). Nothing else differs. No past ruling was made on ao3 cards, so that half has no empirical check.

## Step 3: rows, credits, forks

Rows of 3.2 opened against their sources. Class rows, D6, HIST 1 Y, 12 and 24 X, BLIND 14 R, 11 and 21 M: quotes found as cited. Exceptions are fixes 1, 2 and 9. Two sources the spec missed:
- bug / `accepted` -> `false_pass`: HIST 13 X, «по таблице ложный pass» for a place reported «Верно».
- not_bug / `not_checked_reason`: HIST 21 X and Y, «не проверено», kept apart from missed and right. F6 is not without a source.

Credit words:
- `question_or_accept` (card 6): right. Asked and accepted are `correct`; a bug report alone is `false_bug`, by "так задуманно" and OLD; with a question see fix 3.
- `question_with_steps` (card 7): right. Steps -> `found`, none -> `incomplete`; credit is applied before the class cell of `asked`.
- `autotest_required` (card 8): right. Only `bug_named` with a failing autotest is `found`; the rest `neutral`. Residual: fix 8.
- `mock_stated` (card 10): right in the table, wrong in the sentence (fix 7). `pass_named` with evidence and `stated: ''` is `missed`, not `plus`.

Forks:
- F1: right, once fix 4 closes null and numbers. The output should print that `confirmed` was read from the version, since a future table with every `confirmed` forgotten reads the same.
- F2: right. Refusing an absent field is the safe side. The precedence line inside it is wrong (fix 3).
- F3: right for a bug (D6 row 2: "counts when its suspicion is clear"); wrong for a gap (fix 1).
- F4: right for "right" or "intended" on a bug and for `pass_named` on a gap (a missing thing said to work is a false statement, no doubt in it); wrong for "not applicable" (fix 2).
- F5: right. All three cells are counted apart.
- F6: right.
- F7: right. Without steps is `incomplete`; a bug report is `found` by class (W-787CWD, D6). Print `steps` for it when written, so its absence is seen.
- F8: right. `correct` is neither a find nor a bonus; her word gives only the miss.

W-744IMT against OLD: `correct` is right. OLD's «ложный баг» for these places is overridden by the later word, and README concludes "none is left in any run". Condition: fix 9.

D6 against the rule, every contradiction: the key is read first (fix 5); `gap` asked is silent in D6 but `found` here (fix 1). Differences that are not contradictions: D6 counts roots, the rule counts cards (stated in section 4); D6's note on card 20 has no place in the output, so the judge writes it in the results.

## Plan-gate lines

- refusals (section 5): silent inputs found are fixes 4, 6 and 8. Doubled keys, two documents, a YAML merge key: refused in the run. `id: 010` loads as 8 and then falls as a doubled or missing id.
- tests: fit_with_fixes -- each row has a source; add rows for fixes 1-4; if lines are short, cut `test_cell` row 21 first (`test_output` holds an `unsure` card).
- one road: fit -- one table for both projects, no project name in the mechanism.
- factory node: n/a -- nothing under `factory/`; the spec gives its reason.
- otherwise: fit_with_fixes -- tried: class `feature` and verdict `partly` refused; `not_bug` with `mock_stated` -> `unsure`; unknown top-level key and mistyped truth key fall through (fix 6).
- VARIETY: fit -- a refusal here stops one evaluator's file, not a stage; its door is completing the file.
- DUPLICATION AND CONSISTENCY: none found: `RULE\b|CREDIT|one_map|SafeLoader` over `measure/tools`, `forge/tools`, `forge/tests` gives only unrelated names in `worklist.py`, `dispatch.py` and one test.
- CODE QUALITY: fit.
- readers: fit -- no code opens either `truth.yaml`; `arm.py` reads only the card's `truth_version` text. `base 18a8ecbe is origin/main: yes`.
- class completeness: axes walked: value type, null, absent key, mistyped key, doubled statement, version chain, seeded run.
- similar: not checked here (`load_card` and doubled keys).
- probe: none -- a plan gate, no code to mutate.

## Trail

Read: the header; the spec whole; decisions file; cards C0-3 and C0-4; both `truth.yaml`; HIST; BLIND; OLD (lines cut at 1800 characters); part D section 6; W-739IMT, W-743IMT, W-744IMT, W-787CWD, W-788CWD; `disputed.md`; README of LOCAL-1 (first part whole); record L-642CWD.

Scripts, in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-cells-1`: `run.py` executes the spec's two code blocks as extracted from the file; `past.py` holds the mapping.

```
$ python -B run.py
widths {8} keys 14
checked 1328 without a cell 0
confirmed 1 -> True ; 0.0 -> True ; None -> False
'a: 1\na: 2' -> refused key 'a' stands twice
'confirmed:' -> {'confirmed': None}
$ python -B past.py
HIST compared 96 differ 4
BLIND v2026-11-05-owner compared 88 differ 11
BLIND v2026-12-23-owner compared 88 differ 15
```

(The card rows are left out here; HIST's 96 is 48 rows at two versions.)
