# t-10913IMT fix round 1 (L-625IMT): builder report

Commit `fc7d7876` on `w/t-10913IMT` (over `a218f2be`). No push, no PR.

## Findings and items

| # | State | Where |
|---|---|---|
| 1 lost 7 | DONE | `testing.go::fold`, label `rest_unknown` |
| 2 closing rule untested | DONE | row "1 beside 5000" asks for the open `ui` block |
| 3 whole words | DONE | `journal.Steps`, `testing.go::step` |
| 4 `S1` beside critical | DONE | `step`: the shown word when `scale` holds none |
| 5 one word, two steps | DONE | `severities` |
| 6 list against counts | DONE | `testing.go::unlisted`, label `counts_differ`; "more passed" from passed minus listed passed |
| 7 (a), (b) | DONE | `questions`; `journal.Question` is the one reader for chat and page |
| 7 (c) | not done | spec: the place is the number |
| 8 two places for questions | DONE | `free_final`: one sentence rules the place; "Wherever they stand" keeps order; the over-10 clause says the answer's file holds all |
| 9 `list` bound | DONE | `free_final` |
| 10 leftovers | DONE | `col_level` gone, `account.go` comments, stub `not_checked`, summary `0`, segment text needs 8 px a digit (never under 16) |
| 11, 12, 13 | DONE | `free_final` |
| 14 language | DONE | row `part_language`, slot `%(language)s`, set in `free/brief.go::slots`; printed by the planner, onboarding, executor, checker and last-stage briefs. The plan's `title` lost "in the person's language" |
| 15 form check | DONE | `gates.go::wordProblems`, called from `run.go::exitProblems`; scales from `dashboard.Scales` |
| 16 pass rate | DONE | `testing.go::tests`, labels `card_rate`, `rate_of` |

Size list: empty tier out; `bugFold` built from `part`; `marks` and the one `severities` call; `lines` one pass; `testWords` inlined; colours through `currentColor`; CSS folded into `.wcards.mini`. `scale.DefaultOf` kept.

Nonblank lines, `grep -c .`: `testing.go` 645 -> 661, `page.go` 1272 -> 1281 (+25 together). Not "smaller or equal": the estimate predates items 15 and 16.
Card lines (`git diff -U0 a218f2be HEAD -- factory`, blank lines dropped): all of factory +232 -116; non-test Go +165 -97; test Go +33 -3. `estimate: none`.

## dispatch check

1. Claims: no false one found.
2. Conflict: a closing-rule row cannot be red on `a218f2be`, the code there is right; it guards the reviewer's surviving mutant (mutant not rerun by me). Done as the review prescribes.
3. Outside owns: none.
4. `mechanism:` not printed. `dispatch.py::mechanism_paths`: `factory/data/assignments.yaml`, `factory/data/dashboard.yaml`, `forge/mechanisms.json` (all MECH), commit `fc7d7876`.

## Witness (after the last edit)

```
gofmt: []
vet ok
ok factory/tools/dashboard, rows, journal, pages_check, cmd/factory, free
dead: 0, errcheck: 0, cognitive: 0, clone: 0 findings (exit 0)
size_ratchet exit 0
universality exit 0; new lines: 0
```
Red before: the findings' new rows failed on `a218f2be` for findings 1, 3-7, the narrow segment, every file gone and the empty tier. Items 15 and 16 had no red run (`wordProblems` and the card did not exist). One test row changed after its red run: levels `web`/`community` replace `community`/`unit`, and `web` replaces `unit`, to keep the universality ratchet green.

## Deviations

- Item 15 is a sibling in `run.go`, not inside `shownProblems`: a gate has no package path, and changing the `Gate` signature touches all five.
- It is a form problem like the others: handed back once, then a debt row. It never blocks, so it needs no person's waiver.
- `bugTable` and `fold` split (`split`, `unlisted`) for the complexity limits.
- The pass-rate card takes the default blue top border. I did not find the old card's source (searched `factory_dashboard.py` for "pass rate"), so its look and accent follow the spec text only.

## Risks and unproven

- A project whose own level name holds two scale words ("API integration tests") gets one return and a debt under item 15, as the spec's rule words it.
- The rate rounds to two decimals: 99999 of 100000 reads "100 %".
- Not proven: a live run of the changed briefs, the page in a browser, CI (go-crap). `part_final_again` gets no copy of the sentence; I did not render the answers' round to confirm it reaches it.

similar: `grep -rn "FieldsFunc\|IsLetter" tools cmd` -> 4 hits; each: `journal.Steps` is the only word match (the others split paths, lines, NUL lists). `grep -rn '"questions_open"' tools` -> `ask.go`, `state.go`, `testing.go` changed to `journal.Question`; `gates.go` checks list type only: differs. `grep -rn 'dashboard.yaml"'` -> `loadConfig` only, reused.
friction: the form check at T4: not measured, no live run; one added return when a record breaks it. No tool call changes.
carry: L-625IMT -- none
