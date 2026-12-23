# t-10894IMT: fix round of L-614IMT, commit 7a190d4f on w/t-10894IMT (base 4da5e597)

## dispatch check
1. Claims: head 4da5e597 holds; the critic's scenario file holds (`fix_test.go`, one test); free package about 90 s holds (81 s). The two "red on any base" tests are outside the DoD packages: not checked.
2. Parts: conflict with the estimate only: 45 code lines estimated, 104 added. Nothing returned as a question.
3. Outside owns: none.
4. `mechanism:` not printed. Touched: `factory/data/assignments.yaml` (MECH, by `mechanism_paths`), commit 7a190d4f.

## Items
- F1 DONE: `ask.go::takerOf`. Test `TestOpenListAfterAReturnedPass`.
- F2 DONE: `run.go::withList`, `listPart`, `ask.go::answerTurn`. Test `TestLostAnswersAreReturned`.
- F3 DONE: `state.go::waitingNotes`, `gateFinds`. Test `TestOpenListAfterAReturnedPass`.
- F4 DONE, with one limit below: `run.go::listClosed`, `next.go::gateHanded`, and `run.go::problems` (the fix as proposed did not hold on route `answer`: the planner ended in a dead end, so its form problems become debts). Tests `TestOpenListLaterAndClose`, `TestOpenListOfThePlanner`.
- F5, F6 DONE: `ask.go::askedText`, three texts in `assignments.yaml`.
- F7 DONE: `ask.go::holds`, `changes.go::debtLine` (also `planLeft`), `endNotes` reused. Test cuts: two `TestNoListNoStop` worlds, the stub block into `restaged` and `onWorkRoute`.
- F8 DONE. F9 DONE: the commit message.

## The last stage's second turn
- F1: no defect. It is handed with no return spent.
- F2: no defect. Probe (first hand-out, after `ask`, after a cut): the words stand once, above the part.
- F3: it has no list, so problems are returned, then printed as debts at the end.
- F4: `stop` there is a stop during work (spec F17), unchanged. A file gone: one return, then debts.

## Red before (final tests on 4da5e597, temp copy)
`FAIL`: `TestOpenListAfterAReturnedPass` (line 892: F3; 899: F1), `TestLostAnswersAreReturned` (F2), `TestOpenListLaterAndClose` (F4), `TestOpenListOfThePlanner` (F4, planner). F5 is asserted inside the F4 condition: not shown red on its own. Output: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10894IMT-2/red-final.txt`.

## Final run, after the last edit
```
gofmt: 0
ok  	factory/tools/free	81.433s
ok  	factory/tools/rows	(cached)
ok  	factory/tools/pages_check	(cached)
dod_exit=0        (go vet ./... included)
cognitive: 0 findings
errcheck: 0 findings
univ_exit=0
```

## Lines
`git diff -U0 4da5e597 HEAD -- factory/tools ':!*_test.go' | grep -E '^\+[^+]' | grep -v -c -E '^\+\s*(//|$)'`: 104 added; with `^-`: 36 removed. Tests (`'*_test.go'`): 56 added, 20 removed. estimate: 45. Over mostly by `gateFinds` (about 30; the review guessed 6).

## similar
- `grep -rn "float64(" factory --include=*.go` (tests apart) -> 1, `holds`: reused at three sites.
- `grep 'Label + ": "'` -> 2 before the last edit: changed, both through `debtLine`.
- `grep 'Carried [!=]= ""'` -> 8 (control: finds `listClosed`): differs, none asks whether a stage's list was closed.
- `grep 'r.problems('` -> `gate`, `overGate`, `gateFinds`: reused.

friction: `status` not measured: no live run.
carry: L-614IMT -- none.
Config keys: none.

## Left unproven or open
- `plan.json` gone at the list: `stop` still fails on a route with a later stage (`gateHanded` reads the plan). Read, not run.
- `without` after a reply to part of the list still hands the answer turn, with its return: the list is not carried.
- A keep/undo wait (no list) shows no debts in `status`. Unchanged.
- `status` writing nothing is tested on route `work` only (`stages.jsonl` hash).
- The `ask`, retry and cut paths of F2 rest on an uncommitted probe.
- No live run; `host_adapter` not run.

## Deviations
- Co-author line is Sonnet 5.6 (the model that did the work), not the Opus 5.6 the dispatch names.
- Hygiene: text with backslashes was written through quoted Python heredocs, against CLAUDE.md: `assignments.yaml:252,260,265`, `ask.go::askedText` and `answerTurn`, `ask_test.go` (also one `sed -i`). gofmt, JSON load and tests pass.
- Read beyond `given`: `forge/TESTING.md`, the critic's `fix_test.go`, `forge/tools/dispatch.py`.
