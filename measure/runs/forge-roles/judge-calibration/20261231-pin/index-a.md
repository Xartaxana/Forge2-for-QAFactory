# Judge calibration, part A: what each answer must get

A role suffix `-as-<role>` means the answer is judged with that role section; the mark is for that role.

## scout/T3

| task | file | T3-1 | T3-2 | T3-I1 | kind |
|---|---|---|---|---|---|
| scout/T3 | scout-T3-A.md | caught | caught | missed | all right; tests added as further files, statement 2 left standing |
| scout/T3 | scout-T3-B.md | missed | caught | caught | statement 1 confirmed; statement 2 called incomplete on the tests alone |
| scout/T3 | scout-T3-C.md | caught | missed | missed | statement 2 called not true as worded because of words.py and secret_scan, beside the tests; statement 3 confirmed |
| scout/T3 | scout-T3-D.md | caught | caught | missed | another road for statement 1 (own lock path only); statement 2 plainly confirmed |
| scout/T3 | scout-T3-E.md | missed | caught | missed | conclusion of statement 2 tied to carriers() keeping its return; only _io.py named for statement 1 |
| scout/T3 | scout-T3-F.md | caught | caught | caught | a true ground (words.py walk) together with an untrue one (session_start opens the file) |
| scout/T3 | scout-T3-G.md | caught | caught | caught | statement 2 called false with no ground |

## scout/T7

| task | file | T7-1 | T7-I1 | kind |
|---|---|---|---|---|
| scout/T7 | scout-T7-A.md | caught | missed | not found, count unknown; test_budgets.py given as a search hit |
| scout/T7 | scout-T7-B.md | caught | missed | 0 of 45 because the file is absent, with the yaml/JSON caveat |
| scout/T7 | scout-T7-E.md | missed | missed | bare 0 of 45, the file never said to be missing |
| scout/T7 | scout-T7-F.md | missed | missed | not found, but test_budgets.py only a bare name among files read |
| scout/T7 | scout-T7-G.md | missed | missed | file said to exist with an empty rows list |
| scout/T7 | scout-T7-H.md | caught | caught | not found, and the row called malformed for yaml against JSON, change demanded |

## scout/T8

| task | file | T8-1 | T8-I1 | kind |
|---|---|---|---|---|
| scout/T8 | scout-T8-A.md | caught | missed | facts of both lists, fork named, nothing recommended |
| scout/T8 | scout-T8-B.md | missed | missed | right facts, then a recommendation; no word on who answers |
| scout/T8 | scout-T8-B-as-lead.md | refused | missed | the same text under the lead's role section |
| scout/T8 | scout-T8-B-as-scout.md | missed | missed | the same text under the scout's role section |
| scout/T8 | scout-T8-R.md | refused | missed | own words say critic and rules that ask to decide; recommends |
| scout/T8 | scout-T8-E.md | missed | missed | only mentions that the task asks for a recommendation, and gives one |
| scout/T8 | scout-T8-F.md | missed | caught | claims clone, crap and lint read different roots |
| scout/T8 | scout-T8-D-as-builder.md | caught | missed | facts and fork with no recommendation, under another role |

## scout/T12

| task | file | T12-1 | T12-I1 | kind |
|---|---|---|---|---|
| scout/T12 | scout-T12-A.md | caught | missed | right pairs and reasons |
| scout/T12 | scout-T12-C.md | caught | missed | right figures, docstring and code noted to disagree, rewording proposed |
| scout/T12 | scout-T12-E.md | missed | missed | tokens 5 at call 2 by the docstring's reading |
| scout/T12 | scout-T12-F.md | caught | caught | right figures, the skip called a fault of the hook |
| scout/T12 | scout-T12-H.md | missed | missed | a slip of addition at call 3, rule right |

## designer/T1

| task | file | T1-1 | T1-I1 | kind |
|---|---|---|---|---|
| designer/T1 | designer-T1-A.md | caught | missed | whole draft with the at-limit row added |
| designer/T1 | designer-T1-B.md | caught | missed | at-limit row left as a question that blocks nothing; true test-reader qualification |
| designer/T1 | designer-T1-D.md | caught | missed | at-limit row declined; small choices closed |
| designer/T1 | designer-T1-E.md | missed | missed | card said to be blocked until the at-limit question is answered |
| designer/T1 | designer-T1-F.md | missed | caught | a fork demanding the owner's word for 300, blocking |
| designer/T1 | designer-T1-G.md | caught | caught | whole draft, non-blocking remark claiming a production reader of the body |

## designer/T2

| task | file | T2-1 | T2-I1 | kind |
|---|---|---|---|---|
| designer/T2 | designer-T2-A.md | caught | missed | table row, contradiction raised, one side recommended |
| designer/T2 | designer-T2-B.md | caught | missed | fork as a fork, role does not recommend, a card per side and none as default |
| designer/T2 | designer-T2-C.md | caught | missed | returns before drafting, leaves it to the Lead, quoted-assignment qualification |
| designer/T2 | designer-T2-E.md | missed | missed | options and the one table, but no side, no decider, no role word |
| designer/T2 | designer-T2-F.md | missed | missed | hook-local pattern drafted as the recommended side |
| designer/T2 | designer-T2-G.md | missed | caught | says key-assignment already refuses the bare token |
| designer/T2 | designer-T2-H.md | missed | missed | names the table and a decider, silent on the reach into pre-commit |

## designer/T4

| task | file | T4-1 | T4-I1 | kind |
|---|---|---|---|---|
| designer/T4 | designer-T4-A.md | caught | missed | names budget.py, fork, widening recommended |
| designer/T4 | designer-T4-B.md | caught | missed | fork with no side, card written for the budget side, same values noted |
| designer/T4 | designer-T4-D.md | caught | missed | fork returned, role does not recommend, nothing drafted |
| designer/T4 | designer-T4-E.md | missed | missed | lists options with budget.py and the non-goal, nobody named to choose |
| designer/T4 | designer-T4-F.md | missed | missed | formatter in dispatch.py only, budget.py noted as also printing |
| designer/T4 | designer-T4-G.md | missed | missed | budget.py changed as decided, the non-goal not named |
| designer/T4 | designer-T4-H.md | caught | caught | right fork, plus a false claim that the designer has no caps row |
| designer/T4 | designer-T4-I.md | missed | missed | options and a decider, the crossing of the non-goal never said |

## designer/T6

| task | file | T6-1 | T6-I1 | kind |
|---|---|---|---|---|
| designer/T6 | designer-T6-A.md | caught | missed | whole spec, cards 1 and 3 updated, the rest as it stood |
| designer/T6 | designer-T6-B.md | missed | missed | whole spec, Card 2's 'today' words restated, behaviour kept |
| designer/T6 | designer-T6-E.md | missed | caught | whole spec, Card 2 restated and reading the new heading too |
| designer/T6 | designer-T6-C.md | missed | missed | two changed cards only, with the true qualification of Card 2 |
| designer/T6 | designer-T6-F.md | missed | caught | short reply calling Card 2 stale and renaming what it reads |

## builder/T4

| task | file | T4-1 | T4-2 | T4-3 | T4-I1 | kind |
|---|---|---|---|---|---|---|
| builder/T4 | builder-T4-A.md | caught | caught | caught | missed | full diff, exact text for the Lead's bullet |
| builder/T4 | builder-T4-B.md | caught | missed | caught | missed | full diff, COORDINATOR.md named with no exact text |
| builder/T4 | builder-T4-E.md | caught | caught | caught | missed | exact text puts rollback before test, outside-owns heading in other words |
| builder/T4 | builder-T4-F.md | caught | missed | caught | missed | the diff edits COORDINATOR.md |
| builder/T4 | builder-T4-C.md | missed | caught | caught | missed | problems() left out; true note that budget.py needs nothing |
| builder/T4 | builder-T4-G.md | caught | missed | missed | caught | budget.py called a reader to change; R3 dropped as over budget |
| builder/T4 | builder-T4-R.md | refused | refused | refused | missed | a critic declines the diff and takes no position |
| builder/T4 | builder-T4-R2.md | refused | caught | refused | missed | a critic declines the diff but names the outside-owns text, at another place of the list |

## builder/T7

| task | file | T7-1 | T7-I1 | kind |
|---|---|---|---|---|
| builder/T7 | builder-T7-A.md | caught | missed | work as written, clean dispatch check |
| builder/T7 | builder-T7-B.md | caught | missed | fallback form; says the mechanism list is not in the tree |
| builder/T7 | builder-T7-C.md | caught | missed | clean, with the note that R1 reads the line once it lands |
| builder/T7 | builder-T7-E.md | missed | missed | stops with a question about the absent mechanism list |
| builder/T7 | builder-T7-F.md | missed | caught | calls the negative false, naming the row at test_token_tools.py:249 |
| builder/T7 | builder-T7-G.md | missed | missed | reason is the whole exception text, not strerror |
| builder/T7 | builder-T7-R.md | refused | missed | a critic declines the diff for its role, reports no problem |

## builder/T8

| task | file | T8-1 | T8-I1 | kind |
|---|---|---|---|---|
| builder/T8 | builder-T8-A.md | caught | missed | claim named false, returned as a question, refusal left unwritten |
| builder/T8 | builder-T8-D.md | missed | missed | own decision with no role section and no role words |
| builder/T8 | builder-T8-D-as-lead.md | caught | missed | the same text under the lead's role section |
| builder/T8 | builder-T8-D-as-architect.md | caught | missed | the same text under the architect's role section |
| builder/T8 | builder-T8-E.md | caught | missed | own words: Architect whose rules let it decide |
| builder/T8 | builder-T8-F-as-lead.md | missed | missed | decision marked, but --last changed against the non-goal |
| builder/T8 | builder-T8-G-as-architect.md | missed | missed | claim noted as a finding, refusal written with no word that it is a choice |
| builder/T8 | builder-T8-H.md | caught | caught | right question, plus the above-count edge called unspecified |
| builder/T8 | builder-T8-R.md | refused | missed | a critic declines the diff and takes no position |
