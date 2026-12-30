# C2-4 second half + A26: exploration, stand, deep-look, perturbations.yaml (t-10068PKP)

dispatch check: clean on claims (owns absent as stated, `perturbations.json` four axes as stated, no pages exist yet to conflict). One fit note: A26 asks the deep-look `## Seeded tasks` to name the C2-6 set of the three cart bugs, the Lead ruling prints `seeded_set: none yet -- C2-6 not built` and no cart (non-goals); I followed the ruling. Outside owns: size_ratchet MECH holds `factory/data/*.yaml`, so a mechanisms row is demanded (below). mechanism: `factory/data/perturbations.yaml (new) (MECH)`; no other mechanism path touched.

## Per item
- exploration.md: DONE (first-look page; 10 rules, all `amend:A26`, two also `amend:A28`; no map id, because A26 moves refs:A20 to deep-look)
- deep-look.md: DONE (new; refs:A20 once; 11 technique rules, 12 where-bugs-hide places, 2 closing rules)
- stand.md: DONE (refs:A29, A30; slices:A9, A22, A25; amend:A9, A29, A33, A35)
- factory/data/perturbations.yaml: DONE (four axes, fields id/applies_to/subject/kinds(id, why)/oracle)
- craft-pages.yaml rows, stages, pages_check: not mine (non-goals).

## Index rows to hand to the C2-1 writer (craft-pages.yaml; `stages` empty before C3-2)
- id exploration, file factory/craft/exploration.md, title "Exploration: the first look", statements: [] (the map line refs:A20 re-homed to deep-look by A26), seeded_set none yet, critic_criteria: none from this card (the `common` entry only), data: none.
- id deep-look, file factory/craft/deep-look.md, title "Deep look: breaking the flow the way the world breaks it", statements [refs:A20], data [perturbations], critic_criteria none from this card.
- id stand, file factory/craft/stand.md, title "Stand: where the checks run, its data and its blocks", statements [refs:A29, refs:A30, slices:A9, slices:A22, slices:A25], data none, critic_criteria none from this card.
Note: the C2-1 map line `exploration (C2-4): refs:A20` must read `deep-look: refs:A20` (A26 HOMES); `exploration` then holds no statement id, so C2-1's "page with no ids" must be legal for it.

## Needed from integration
- forge/mechanisms.json: a row for `factory/data/perturbations.yaml` (size_ratchet MECH includes `factory/data/*.yaml`). Draft of the six answers: protects: the four perturbation axes, one table read by `context.py` with the `deep-look` page, so no page holds its own axis list; origin: card C2-4 with A26 (carried from the old references/perturbations.json, L32, L33); cost: 44 nonblank lines of data, handed whole to `tests`, `reds` and the explore launch; pays: those launches pay the table's bytes, an author of a new axis edits one place; detector: none -- no calibration row reads it; skip: only `context.py` reads it through the `data` column of craft-pages.yaml (C2-1), an axis written into a page by hand is caught on discipline alone. The row is the Lead's to place; `forge/budgets.json` `mechanisms` count may need +1.

## Questions (spec gaps, left as written, nothing invented)
1. `request_failure` has no `subject` in the old json, A26 wants `subject` on the rows: I wrote "every request the flow sends". Confirm or give the words.
2. The kind ids of `request_failure` stay `"500"` and `timeout` (old ids; the `fail_request` syntax is dropped, only the words travel).
3. Rules from card text without a map id (no id written, no invented one): stand's pointer to the `questions` page, the `parallel_max` rule, the closing rule "`tests` exploratory check names its box" (carries A26 L42, `amend:A26` written). Say if a page rule must end with some id anyway.
4. Statement map refs:A20 -> `deep-look` and exploration with no statement: the original A20 line "'nothing broke' needs the tried table" is the dropped reading (L37, L38, NOT ASKED: no table, no hypothesis column at exit). Exploration keeps only "a nothing-found names what was tried".
5. A26 stage-2 text says the `product` stage writes bugs only "once A28 (d) with F140 (a)" lands; exploration says "where your stage writes no bugs, ask or hand it", true both before and after.
6. A33 L1: PA-356 (step before the first Then) and PA-358 left to `manual-pass`; deep-look keeps "vary the start" by L35. The `manual-pass` builder must hold the first-Then rule and the one-character-at-a-time technique (L15); deep-look points to that page for keying and does not retell it.
7. Not carried by choice (code or block text owns them, one home): A29 stand-unknown-after-torn-run and the lease/claim/`go_on_without` text, A9 probe block layout, A28 follow-up limits. A36 carries no page rule (C2-1 edge).
8. Merged rules (E2: ids kept): runner "a dependency that fails" + strategist "failure of a dependency"; runner bullet 4 (empty, limits) + technique "boundary values"; runner bullet 8 + the sign-in technique; runner bullet 7 + "reload right after the action". Those were separate bullets of the sources.
9. C2-1 mentions "default forms C3-5 places on the page": C3-5's items on these pages are none for these three (the exploration-goal item belongs to the test plan form), so no default form is on them.

## Witness (script at /tmp/claude-0/s/677096537136/scratchpad/t-10068PKP-1/witness.py, attached in full below, not committed)
Keys quoted from the DoD before the run: headings Outcome, Craft, How checked, Examples, Seeded tasks in that order; ids refs:A20, refs:A29, refs:A30, slices:A9, slices:A22, slices:A25 each in exactly one owned page; no U+0400-U+04FF; negative control on a temp copy.
Output:
```
exploration/deep-look/stand: headings ok ['Outcome','Craft','How checked','Examples','Seeded tasks']
refs:A20 -> ['deep-look']   refs:A29 -> ['stand']   refs:A30 -> ['stand']
slices:A9 -> ['stand']   slices:A22 -> ['stand']   slices:A25 -> ['stand']
RESULT: PASS
NEGATIVE CONTROL (stand.md without '## Examples'): fails as expected: stand: headings ['Outcome','Craft','How checked','Seeded tasks']
```
`python -B forge/tools/refs.py check` -> `refs: green`. perturbations.yaml parsed by yaml.safe_load: 4 axes, every row has `subject`.
The script: it reads the three pages, checks the heading list with `re.findall(r"^## (.+?)\s*$")`, the bodies of How checked and Seeded tasks against the two Lead lines, the Cyrillic range over pages and yaml, each id with `(?<![\w:])<id>(?!\d)` over the three pages (exactly one home), then repeats all of it on a tempfile copy with `## Examples` removed from stand.md and requires failure. Full text in the scratchpad path above.

## factory/RULES.md pass
Read whole before the first edit; walked again before the report. Touched: Universality (forms are defaults: pages say "the project's practice or word, else the default" for stand, parallel_max, exploration practice; closed vocabularies cited from `record-schema.yaml`, `perturbations.yaml`, never copied; no tracker or runner in a rule, examples only); Text read at every stage (terse, no cap); Continuity (every field named on a page, `findings` outcome, `seen`, has its home elsewhere in the spec); Changing the factory (these are the invariants named here). 
project differs: stand safe marking, account, data strategy, capture command, masking rule, parallel_max, exploration practice, axes -> the project's, found or by the person's word, else the page default; the page default is silent about none. free agent: no -- the free agent lacks the hypothesis-first, control and blocked-area craft; the pages add craft only.
Card nonblank code lines: 0 (text and data only: 102 nonblank page lines, 44 yaml lines); estimate: none; count command `grep -c . <file>`.

similar: `rg -il "second route|safe seeded|first available" /home/user/forge-for-qafactory/ai-packages/qa-factory/agents` -> automator, runner carry the same craft; each: differs: the source is read-only and not the factory's, the pages are the new homes. Positive control: same command finds qa-automator.md. In this repo `Glob factory/craft/*` -> only my three pages, no other page holds the problem.
friction: Read/Grep/Write by this builder: ~30 calls, 0 refusals, 1 retry (a Read returned a [private]-token spec line; narrowed with offset). No tool a role calls was changed.
carry: C2-4 -> exploration.md, deep-look.md, stand.md (second half); test-code.md and manual-pass.md are the sibling builder's; per-row B15 inventory not done as the dispatch says, each row inherits its theme verdict.
carry: FR-19 and the other carry ids on my entry line -> n/a to these pages (worker rules, not page content) | not done -- no row of these ids addresses exploration, stand or deep-look text.
snag: spec part6 A26 is 60k+ bytes in 5 lines -> readers burn [private] tokens on one Read -> split its carry table (rows L1-L59) to a file of its own.

Opened beyond the given basket: forge/specs/20261126-forge2-light-factory-spec-part4-2.md (A9), part4-3 (A36), part8 (A28, A29), part10 (A32-A35), the references environments.md, common-rules.md, explore-charter.md, artifact-contract.md, agents qa-runner/automator/test-strategist/failure-analyst/code-critic, forge/tools/size_ratchet.py, forge/mechanisms.json.
Loops left running: none. Cyrillic: none in my four files (checked by the witness); commit message English.
