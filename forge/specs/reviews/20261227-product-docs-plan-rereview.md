# Re-review: product documentation plan v3, the fix diff (t-11135DJU, critic, 27.12.2026)

Reviewed: `git diff dcb4e5b5 cfcd7d65 -- forge/specs/20261226-product-docs-plan.md` against F1-F13 of t-11132DJU. Line numbers are of the plan at cfcd7d65.

## Verdict

- fix diff of plan v3: blocker -- eight findings fixed, five partly; N1-N3 block, each a sentence or two
- failure_class: capability
- phases against numbers: blocker -- N1
- otherwise: blocker -- cases tried: one kind of surface comes back empty (passes, N2); a code path missing from the map (not counted, N3)
- probe: none -- a plan gate
- replacement texts: none

## F1 to F13

- F1: partly -- "Идея" number 2, "Файл данных продукта": an empty whole inventory no longer passes, one empty kind does (N2) `urgent`
- F2: partly -- "Фазы": number 2, hand inventory, owner's stop, tool start corrected; the same defect returns with number 6 (N1) `urgent`
- F3: partly -- "Новый продукт", "Нестыковки" 9-10, phase 1: actor, moment, skill edit, mark remover named; its number has a wrong phase (N1) `urgent`
- F4: partly -- "Смена замысла": trigger, verdicts, actors, list file named; place of the pairs and the spec part of the list are not settled (N4) `urgent`
- F5: partly -- number 4, "Поддержка": carrier, writer, denominator named; two counting rules disagree (N3) `urgent`
- F6: fixed -- "Фазы", last paragraph; the correcting note stands in L-325JGZ
- F7: fixed -- numbers 1 and 2, "Первичное описание" step 2, "Файл данных продукта"
- F8: fixed -- "Первичное описание" step 7, phases 0 and 2, "Что затронуто"
- F9: fixed -- "Что установлено"; the corrected row does not render (N6)
- F10: fixed -- "Что затронуто", the `project differs:` paragraph
- F11: fixed -- "Что затронуто", "Файл данных продукта", "Цена", "Решила сама"
- F12: fixed -- number 3, phase 3; phase 4 keeps another measure (N5)
- F13: fixed -- phase 2, "Цена"

## Findings

**N1. Number 6 cannot be reached in phase 1. Blocks, `urgent`.** Line 22 has code answer "ещё не построено" and then count one of
one. That code is the phase 2 tool, but line 142 lets phase 1 wait only for notes and the data file's FORMAT. Fix: phase 1 also
waits for the tool's completeness count, or number 6 moves to the end of phase 2.

**N2. Completeness is judged over the whole inventory, not per kind. Blocks, `urgent`.** Lines 18, 106, 125. Input: a shop whose commands are
listed and whose route list comes back empty because its command broke. Output: 100 %, no route described. Also, a list made
by a role has no place and nobody renews it: a screen added later is not in it, still 100 %. Fix: an empty or failed kind
answers "судить не могу" unless the data file says it has nothing yet; the data file names where the role's list lies;
the author of a change updates it.

**N3. Number 4 has two rules and a blind spot. Blocks, `urgent`.** Line 20 accepts a `docs:` line OR a page edit; line 113 counts as missed
a change with neither a page edit nor `docs: none`. Input: `docs: free-request — new option`, page untouched: good by one,
missed by the other. And a new capability in a folder absent from the "код → страница" map is counted by neither. Fix: one rule
(page edited, or `docs: none` with a reason); product paths absent from the map are printed.

**N4. Two contents of the data file are unsettled. Does not block, `urgent`.**
- Pairs: line 190 moves them into the data file; line 125 does not list them; line 119 names no place.
- Live specs: line 120 builds on D-57HOU, whose set includes "the clean spec" with no path; 370 tracked files stand in `forge/specs`
  outside recon and reviews, so code cannot answer. Say that specs enter only through the `doc` field of open work-list records (64 of 85 have it, 27 files).

**N5. Phase 4 uses other units. Does not block.** Lines 145, 219: "карточек" against commits in number 4; "старше недели" against "в двух списках подряд" in number 3.

**N6. A broken table row. Does not block.** Line 36: unescaped bars inside the code span split the cell; GitHub cuts the row after `free start`.

**N7. README assembly is outside the code limit. Does not block.** Lines 143 and 174 have code assemble it and rewrite links; line 188 leaves it out of the
300-line tool; line 115 gives it to the publisher. Name the code and its limit.

**N8. Phase wording. Does not block.** Line 137 "по порядку" contradicts the parallel tool. No phase row names numbers 3, 4, 5. Line 141 does not
say who takes the interim count of number 2 before the tool exists.

## Answers

1. Yes, all five, in "Цена", second paragraph; together at most one node, an estimate. The links have no size of their own; the pairs' destination contradicts line 125 (N4).
2. Yes: "Вход извне" names the input, who controls it, and that instructions in it are quoted, not followed. Sufficient for a plan.
3. v1: none; lines 3 and 236 are retractions. v2: L-325JGZ and the procedure count are clean. One soft remnant: line 237 joins "фаза 0" and
   "второе число успеха"; add that the number is taken at the end of phase 2.

## Numbers against phases

1: phase 0, Lead. 2: end of phase 2, code. 3: phase 3, scout and Architect. 4: phase 2 tool, read in phase 3. 5: phase 0 list, read in phase 3.
6: phase 1, Lead (N1). Counts agree: six numbers, four procedures, three cloud sessions, nine nodes (10-11 with phase 4), eight scout runs.

class completeness: walked numbers against phases, counting rules against each other, the data file against each section using it, cost against phases.

## Trail

- Read: the diff, the plan whole, the first verdict, the idea-goal skill.
- Confirmed: no `supersedes` in W-419HOU, W-689IMT, W-699IMT (control: `owner-words.yaml` has the field); D-57HOU; FACTORY.md section 12; `verbSources`;
  subcommands in `free.go::Usage`; `factory-build.json` package list; `doc` in `worklist.py`.
- Negative: `git grep -i -E "три процедур|тремя процедур"` on the plan, no hit; control `четыре процедур|четырьмя процедур`, 2 lines.
- Not checked: release README's 78 lines; the count of 77 records; scouts' tokens; what the cloud sessions built.
