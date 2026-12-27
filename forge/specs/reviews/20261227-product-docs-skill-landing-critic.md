# Review: the landing as the unit, in the skill and in K24 (t-11188ZSW)

Reviewed: `cd49483a`. "SKILL" is `.claude/skills/product-docs/SKILL.md`; "N3" is section 6.4 of `n3-spec.md`, cases a to e.

## Verdict

- SKILL C step 3: fit_with_fixes -- agrees with the plan, with N3 and, by its "until" clause, with today's tool; F3
- calibration K24 (a): blocker -- F1 false under today's tool, F2 excuses real misses under both tools
- failure_class: capability
- E1 true under both tools: SKILL yes; K24 no -- F1
- E2 page corrected in the fix round: SKILL fit (N3 cases b and c read the landing's files); K24 under today's tool calls it a finding -- F1
- E3 first weekly reading, mixed landing: blocker -- F2
- Siblings: `builder.md`, `critic.md` (`docs:` lines), COORDINATOR Dispatch form and the mechanisms row of `product_docs.py`: fit; mechanisms row of the skill: F4; the plan's phase 4 row: F5
- Q1 fit to the task: blocker -- F1, F2
- Q2 silent points: F3, "landing" is not defined
- Q3 seams: fit -- two sentences, local
- Q4 class completeness: all five `docs:` carriers and both mechanisms rows walked: F4, F5
- Q5 tests: n/a -- text only
- Q6 DUPLICATION AND CONSISTENCY: fit -- K24 leaves the rule to the skill; the F1 text points there instead of repeating it
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit
- Q9 ratchet raises: none
- Q10 architecture and VARIETY: fit -- no AR-n touched; the count stops nothing
- Q11 role's judgment in code: fit
- Q12 one road: fit -- no product, language or project named
- otherwise: tried at "good / miss": a named page unedited while an owed page is edited (F3); at "commits without the line": a miss with no such commit (F2); at "landing": a branch with no merge commit (F3)
- class completeness: Q4 above
- replacement texts: F1 to F5 re-read; not re-read: none
- probe: none -- text only, no new behaviour

## Findings

**F1, blocks. `forge/calibration.md`, K24 (a): "its last line is number 4 ... each `miss:` line is a finding".** Today's tool counts commits. Input: a landing whose first commit changes `factory/tools/free/` with `docs: factory/docs/free-request.md -- x` and whose second, after the critic, edits that page. The plan calls it good. Today's tool prints `miss: ... not edited` and `good 0 of 1`; K24 makes that a finding and a number 4 of 0 %, which also feeds the gate question of (e). The skill has an "until" clause; the row that uses the number has none.

**F2, blocks. K24 (a): "a miss whose commits without the line were all written before that merge ... is no finding".** Two wrong exemptions, under both tools:
- A new commit says `docs: free-request.md -- x` and nobody edits the page. No commit lacks the line, so "all" holds over nothing and a real miss leaves number 4.
- An older commit has no line, a newer one carries that false line. Only the older one lacks a line, so the newer one's miss is excused.

"The line" is also unclear: N3 lists under a miss the commits with no `docs: none -- why`, not those with no `docs:` line.

Replacement for F1 and F2, from "(a)" up to "exit 2 (a shallow clone, say)":

> (a) `python -B forge/tools/product_docs.py changes --since <date of the last calibration>`: once the tool's docstring says landings, its last line is number 4 (goal 100 %) and each `miss:` line is a finding; while it says commits, the reading gives no number 4 and says so, and a `miss:` line is a finding only when the landing that holds the commit is a miss by procedure C, step 3 of the skill; each `not in the map` folder gets a map row or a written reason; the first reading takes `--since <the merge commit that brought the docs: line into main>`; at any reading a miss is named, is no finding and is left out of number 4 when it has commits at fault and all of them were written before that merge; at fault is a commit whose `docs:` line names a page the landing does not edit, and a commit on mapped code that lacks a `docs: none` with a reason;

Traced: old bare + new `docs: none -- why` -> left out; old bare + new bare -> finding; old bare + new false line -> finding; new false line alone -> finding; new `docs: none` with no reason -> finding; a miss with no commit to name (N3 case e) -> finding; the F1 landing under today's tool -> no finding, no number. It errs loudly in one rare case: an old false line beside a newer commit that edited its own page.

**F3, does not block, fix in this round. SKILL C step 3 (lines 105 to 110).**
- "Landing" is not defined. N3 takes one commit of main's first-parent line with all it brought. A branch pushed with no merge commit therefore has its code commit and its page commit in two landings, and the first is a miss. COORDINATOR (Acceptance) speaks of a fast-forward, so an author can meet this.
- "Good when a page ... is edited" and "a line that names a page the landing does not edit is a miss" both hold for a landing that edits one owed page and names another. Both tools answer miss; the text does not say which wins.
- N3 case a makes a bare file name that fits two pages a miss. Naming the path is right under both tools.

Replacement for the whole step:

> 3. The unit of the count is one landing on main, not one commit (success number 4 of the plan): a commit of main's
>    first-parent line with every commit it brought. In a branch pushed to main with no merge commit, each commit of that
>    line is a landing of its own. Until the docstring of the tool says landings, `changes` still judges each commit apart.
>    `docs:` begins a line and names a page by its path; a space stands on each side of the dash, or the words after it
>    are read as page names. A landing that changes mapped code is a miss when a `docs:` line in it names a page the
>    landing does not edit. Otherwise it is good when a page the map names for that code is edited inside it, or when
>    every commit of it on such code says `docs: none` with a reason; else it is a miss. An edited page with no line and a
>    `none` that is not true count as good: the critic sees those two.

**F4, does not block, fix in this round. `forge/mechanisms.json`, row `.claude/skills/product-docs/SKILL.md`, `skip`: "`changes` counts the commits that missed the line".** False once N3 lands, and N3's section 6A.5 rewrites only the rows of the tool and of the data file, so nobody would correct it. Replacement, true under both tools:

> `changes` counts the product changes that missed their page or line

**F5, does not block. `forge/specs/20261226-product-docs-plan.md`, table row "4. Запрет кодом": "или числа 4 ниже 90 % коммитов".** It contradicts the new unit of number 4 in the same file. K24 (e), "number 4 under 90 %", is right. The plan is the Architect's text: proposed for the Architect's next edit under card L-686DJU. Replacement:

> или числа 4 ниже 90 %

## Seam and class notes

- The skill's "until the docstring says landings" works as a switch: N3's docstring (6A.3) reads "landings since S whose code has its page edited", today's reads "commits merged since S".
- `builder.md` asks for a line in every commit on product code and lets a commit say `docs: none -- <why it edits none>`; that is good by N3 case c or d. `critic.md` finds "a commit with no line", which covers what the skill leaves to the critic.
- Mechanisms row of `product_docs.py`: "commits that edited a page of their code are counted" is true today; N3's 6A.5 replaces it.

## Spot-checks

- Today's tool judges by commit: `history` passes `--no-merges`, `miss_of` takes one commit's message and files. `forge/tests/test_product_docs.py`, row "first that holds decides", pins `named: docs: names docs/p.md, not edited`.
- `changes --since 2026-12-26 --ref HEAD`: seven `miss:` lines, `good 0 of 7`, exit 0; three of the seven are fix-round commits of one card.
- "Landing" has no definition in the skill: `grep -i landing` finds step 3 alone (the control: it does find step 3).
- No sample repository was run: the write guard refused the setup command. F1 and F2 rest on the code, the test rows above and the N3 text.

## Trail

Read: the diff; SKILL procedures B (steps 2 to 5) and C; plan, success number 4 and the phase table; `product_docs.py` docstring and lines 380 to 467; `n3-spec.md` 6.4, 6A.2 to 6A.6; K24; mechanisms rows 151 to 154; the `docs:` lines of `builder.md`, `critic.md` and COORDINATOR; `test_product_docs.py` lines 86 to 170. Run: `changes` as above; `python -B forge/tools/refs.py check` -> `refs: green`.
