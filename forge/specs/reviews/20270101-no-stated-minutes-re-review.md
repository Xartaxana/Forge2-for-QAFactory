# Re-review: no brief states a number of minutes (t-11829CWD)

Fix commit f7ff0ee0c, diff `0d4396f01..f7ff0ee0c`, 6 files, read whole, against the first verdict.

no stated minutes, fixes: fit_with_fixes -- the blocker F1 is closed and F2 to F6 are fixed as prescribed; two small fixes remain, neither blocks

## The first verdict's findings

- F1: fixed -- the spec holds the `harness:` line; `START.md:8` has the door for an interrupted request.
- F2: fixed as prescribed (`brief.go:13-16`, `FACTORY.md:315`); the prescribed words themselves say more than is so, N1. The outcome of W-599LOQ stands in D-185CWD and lands by a later commit (read in the main checkout).
- F3: fixed -- the caveat is true: the sentence was in the package from 19.12.2026 (1f52d40a7), before the measurements, and seven rows held it until this branch.
- F4: fixed -- true: all 12 `performer` rows carry the slot `request`, so the words reach every step. Siblings left, N2.
- F5: fixed -- spec line 6 agrees with its own table.
- F6: fixed -- both texts; every golden case that renders `free_execute` (3) or `free_final` (1) whole holds the sentence, none of the others does.

## Findings

**N1. Fix before merge, does not block. The measurement is cited for steps it did not measure.** The wording came from the first verdict. `brief.go:14-16` says that a stated 30 "made steps stop early (... L-768MOB for the rest)", and `FACTORY.md:315` rests the remaining steps on the measurement of that card. The card and the spec measured one of those seven steps, `free_execute`. For `free_final`, `free_onboard` and the four story steps nothing was measured; D-185CWD rests them on the owner's reason in W-1015CWD. Replace the comment's second sentence:
> No brief states minutes (W-1015CWD for the story's testing and its two
> checkers, D-185CWD for the rest): a stated 30 made testers stop early.

In `FACTORY.md:315`, in the page's language: for the other steps it is decision D-185CWD, after a measurement of the request's executor (card L-768MOB). D-185CWD must land in the same pull request.

**N2. Fix before merge, does not block. F4's claim stands in two sibling texts.** `free-request.md:165` now says that the program does not enforce a limit set in the request; two texts for the same reader say only that it "holds", which F4 found to read as enforced. The first verdict missed this and called the first of them true.
- `factory/docs/story.md:37`, replace the sentence "The factory sets no time limit on a step; ... [ceilings](free-request.md#ceilings)." with:
> The factory sets no time limit on a step; one your request sets reaches every step with your words, and the program does not enforce it. The whole request keeps its own [ceilings](free-request.md#ceilings).
- `forge/specs/20270101-2.0.0-release-notes.md:20`, replace the last sentence with:
> A limit you set in the request reaches every step; the program does not enforce it.

The briefs' own "one the request sets holds" stays: there it is an instruction to the agent.

replacement texts: N1 (the comment), N2 re-read; not re-read: N1's row of FACTORY.md, given in meaning only

## Verdict lines

- fit to the first verdict (Q1): fit -- six of six
- class completeness: fit_with_fixes -- N2; walked: docs, README, START, RULES, FACTORY.md, release notes, spec, code comments
- tests (Q5): fit -- only a comment changed in a test
- duplication (Q6): none found: grep of the time sentence and of "limit"
- code quality (Q7): fit_with_fixes -- N1's comment
- hygiene (Q8): fit -- no CR in the diff; Cyrillic only in FACTORY.md, the page's language
- factory node: fit -- `project differs:`, `free agent:` and `harness:` all answered
- one road (Q12): fit -- no project, language or harness named
- otherwise: fit -- no new choice in the fix
- docs pages: fit_with_fixes -- N2
- seams, ratchets, architecture, VARIETY (Q3, Q9, Q10): not touched by the fix

probe: none -- the fix changes comments and texts only, no new behaviour

## Trail

Read: the first verdict, the spec, the fix diff, W-599LOQ, W-1015CWD, D-185CWD, L-768MOB, `story.md:30-42`, `free/brief.go:120-140`, `free/flow.go:172-194`.

- YAML parse of `assignments.yaml`: 12 performer rows, slot `request` in 12, the time sentence in 10 (not in `free_plan`, `free_check`).
- Grep, case-insensitive, of `time limit|minutes|half an hour|30.minute|STAGE_MINUTES` over `factory/`: no text tells a step a number; control: it hits the ten rows.
- `go test -count=1 ./tools/rows`: `ok  	factory/tools/rows	1.657s`; `gofmt -l tools/rows` and `git status --porcelain`: empty.

Not done: no CI run read; no live run of a request.
