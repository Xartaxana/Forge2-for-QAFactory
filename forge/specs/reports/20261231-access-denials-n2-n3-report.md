# A39 N2 and N3: builder report (t-11815ZAK, L-370JGZ)

Branch `w/t-11815ZAK` on 5a555b9b, not pushed: 186b0506 (code, tests), 85b035cd (pages), 345cb3d0 (cyclomatic fix), then this report.

## dispatch check
1. "The script applies every fragment, take its N2 and N3 output": **false** for N3 and 2c to 2e. `apply.py.txt` ends at N2's Go; it holds no page text (control: its `# N2` part is there). Pages were put by a scratch script from the spec's texts, each old text counted once. "Three calls of changesShown", "N1 is in the tree": hold.
2. fit. "No deny row: nothing changes" holds for a sound store; a damaged one is settled by its own edge. "Each commit edits its page" against "commits: code; pages": the dispatch's split followed, the code commit says why.
3. none outside owns (see snag).
4. mechanism: not printed; others: none.

## Items
- 2a `opened.go`: DONE (`Denied`, `decides`, `Standing` on an unknown branch).
- 2b `changes.go`: DONE. The switch and its store read moved to `sortChanges` (not in the spec): `exitChanges` was cyclomatic 18 > 15.
- 2c to 2e (`docs/free-request.md`, `docs/story.md`, `README.md`, `START.md`): DONE.
- 3a to 3d (`onboarding.md`, `questions-to-person.md`, `knowledge.md`, `safety.md`): DONE, every old text found once.
- 3e `forge/FACTORY.md`: not mine.
- Test rows 1 and 2: DONE, in `TestOutputsAreNotAsked` and `TestStore`.

## Witness
Red before, row 1 (old code, denied `closed/a.md` among the results):

    changes_test.go:395: cut: made [bugs/BUG-1.md closed/a.md src/a/x_test.go] left [5 (not a string) gone/old.txt notes/deep/x.md src/a/x.go top.md] <nil>
    FAIL factory/tools/free

Row 2 was red only as `undefined: Denied`; on a copy where any later allow lifts a deny it fails: `unknown branch 3 ... denied false`, `unknown branch 5 ... denied false`.

DoD after the last code edit (`gofmt -l .` no path, `go vet` clean):

    ok factory/tools/free 26.626s
    ok factory/tools/opened 0.363s
    ok factory/tools/rows 0.248s
    ok factory/tools/pages_check 0.350s
    ok factory/cmd/factory 0.989s
    staticcheck: 0 findings
    factory: go-cyclomatic: 0 findings; 1417 functions

`ci.py --local --head HEAD` after the last code commit: exit 0 (run twice: the first preceded the cyclomatic fix). go-dead, go-crap, go-cognitive, go-errcheck, go-clone: CI only, not seen.

Lines: nonblank code +45 / -25, `estimate: 30` (the moved loop counts as new). Branch from main, `factory/tools` added lines: test 237, code 258.

## factory/RULES.md, by heading
- Minimal code: without 2b the agent's own plan lifts the person's no.
- Refusals and doors: no new refusal; the question's `keep` settles a denied file.
- Text shown to a person: spec's words only.
- Contracts between code and roles: triggers on the option field, no wording read.
- Identity and evidence, Delivery and reporting, Measurement and money: no new state, verdict or measure.
- Writing factory code: standard library; no block text added.
- Universality: globs are the person's own answers. No git: today's debt line. free agent: no worse; same check on a free request and a story. Craft pages serve any agent.
- One action, one way: one match (`decides`) for `Allowed` and `Denied`.
- Continuity: `lineDenied` reads the line N1 added.
- Changing the factory: P13 (their answer decides); fail closed on an unread store.

## otherwise
- store absent -> as before; unreadable, over 1 MiB or a damaged line -> no result and no allowed place passes.
- unknown option word -> `Read` skips the line, neither allow nor deny; it is then a damaged line, so 2b asks about everything.
- unknown branch -> denies stand, allows do not.
- a changed file outside the project (no `Rel`) -> matches nothing, asked.

## Lines for the Lead
- carry: skipped -- the old card A39 is replaced by the spec of 31.12.2026.
- similar: `grep -rnE '"deny"|== "allow"|\.Option (==|!=)' factory/tools --include=*.go` (tests left out) -> run.go, changes.go testPlaces, ask.go openPlace, banOptions, opened.go; each differs: they filter, word or write rows, only `decides` matches a path. Control: the same search hits `opened.go`.
- friction: n/a -- no tool a role calls.
- Read beyond given: `changes.go`, `opened.go`, their tests, `free.go`, `ask.go`, the pages.
- claim: a plan output in a denied place is asked and marked, and an unread store passes none.
- check: `go test -count=1 -run 'TestOutputsAreNotAsked|TestStore' ./tools/free ./tools/opened`.
- unproven: no live run of a model over these texts; Windows and the CI-only checks.
- snag: with a damaged `opened.jsonl` line the exit check now asks about allowed and plan places, but `free status` (`free.go::openedNote`) still says only "they allow no change", and the question's heading and the pages still say such places are not asked about -> the person reads a list that seems to contradict them -> one sentence in `openedNote` and one in `docs/free-request.md`, by a spec wording.

## Fix round

The review `forge/specs/reviews/20261231-access-denials-n2-n3-code-review.md`, on 780391dd; one commit, c9540501. Each old text was found once. The snag above is closed by F2.

dispatch check: clean. F1 to F7 fit the tree (old texts counted); nothing outside owns; mechanism: not printed; others: `factory/data/assignments.yaml` (c9540501).

- F1 DONE: `tools/free/changes_test.go`, the `allow` row stands on `:any`.
- F2 DONE: `data/assignments.yaml` (`changes_question`, question and stop line), `tools/free/free.go::openedNote`, `docs/free-request.md`.
- F3 DONE: `docs/story.md`, Where results go.
- F4 DONE: `docs/safety.md`, `docs/free-request.md`, Permission.
- F5 DONE: `docs/safety.md`.
- F6 DONE: `tools/knowledge/knowledge_test.go`, the function, its comment and `slices` out; the check ends `TestCommandEndsHerRowOnAnOpenAnswer`.
- F7 DONE: `tools/opened/branch.go`, the comment of `None`.

Runs. F1 on a copy: green with the code; without `skipped > 0 ||` (the line is in `tools/free/changes.go`) red:

    changes_test.go:395: allow before the cut: made [] left [5 (not a string) bugs/BUG-1.md gone/old.txt notes/deep/x.md src/a/x.go src/a/x_test.go top.md] <nil>

DoD after the last edit (`gofmt -l .` no path, `go vet` silent):

    ok factory/tools/free 26.415s
    ok factory/tools/opened 0.344s
    ok factory/tools/rows 0.213s
    ok factory/tools/knowledge 12.417s
    ok factory/tools/pages_check 0.352s
    ok factory/cmd/factory 1.139s
    staticcheck: 0 findings

`ci.py --local --head HEAD` after c9540501: exit 0.

Line counts, corrected. From main (66d4acfc), added lines of `factory/*.go`: test 244, code 261. This card from 5a555b9b, nonblank, `factory/tools` without tests: +48 / -28, `estimate: 30` (this round: 0 new code lines, 3 rewritten).

- factory/RULES.md: texts and one test only; Text shown to a person and A gate does not decide on an unknown are served by F2; no invariant moves.
- similar: n/a -- no code (strings, a comment, pages, tests). One sibling seen, not changed (outside F1 to F7): `docs/story.md`, the evidence paragraph, "New and changed files there are not asked about; a deleted one is" leaves out a place answered `deny`.
- friction: n/a -- no tool a role calls.
- carry: skipped -- a fix round.
- claim: the seven fixes of the review are in as written.
- check: the F1 mutant above, and `go test -count=1 ./tools/free ./tools/opened ./tools/knowledge`.
- unproven: CI-only checks (go-crap for `Changes` among them), Windows, a live model run over the texts.
