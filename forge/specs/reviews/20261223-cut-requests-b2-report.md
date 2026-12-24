# t-10897IMT: build report, cut requests B2 (N2, N3)

Commit: `9f1ed945` on `w/t-10897IMT` (one commit, not two: the two nodes share `entry.go` and `journal`). No push, no CI. A `cap_warning` at 250k tokens came after the verification; the work was complete.

## dispatch check:
1. Claims: base holds N1 and L-614IMT -- holds (`part_cut`, `answerGiven`). F13 and F14 -- already in the code (the "debt" row asserts 5 turns and the debt's stage; `part_cut` has the new words); nothing done. Two outside readers of `entry_line` -- holds: `test_score.py` hashes its own `LINE`, `arm.py::parse_register` keys on the closing mark, kept; neither breaks (read, not run).
2. Fit: conflict on size only -- estimate 120, built 344.
3. Outside owns: `forge/mechanisms.json` (below).
4. Mechanism: not printed in the dispatch. `mechanism_paths` over the diff: `factory/data/assignments.yaml` (MECH), `factory/data/craft-pages.yaml` (MECH), `forge/FACTORY.md` (MECHANISM), all in `9f1ed945`.

## Plan items
- N2 DONE: `free/entry.go::openOthers, standsAt, sayHeld, listOpen`; `free/free.go::startLocked` (`--new`), bare `status`; `journal.Requests` returns `[]Request`; `host_adapter/transcript.go::holdsPrinted`; texts, `START.md`, golden. Tests: `TestStartIsHeldByOpenRequests`, `TestOpenListBounds`, `TestOpenListFirstWords`, `TestCutOnboardingHoldsTheNext`, a row of `TestTranscript`.
- N3 DONE: `journal.go::RemindDays, safeRemind`; `commands.go::runRemind`; `entry.go::sayReminder, remindedWithin`. Tests: `TestReminder`, `TestReminderNamesTheWaiting`, `TestRemind`.

## Decided differently
- The waiting block is its own row `part_remind_waiting`: a row's `lines` must be single lines.
- Per the review, no "answer was given" line: that state reads "it waits for the person's answer" and counts as waiting.
- "version 1.0.0 of the factory led it" is now "an earlier version, 1.0.0, led it": `TestNamedVerbsAreShipped` read "factory led" as a command.
- The count line is the review's text verbatim, so one reads "1 more are not finished".

## Tests that flipped
`TestSecondStartRefusedWithItsDoor` and `TestOtherRequestsNeverBlockBeyondTheTable` replaced (no refusal, no three-line tail). The helper `begin` now passes `--new` (tests starting twice in one world were held). `TestStartNeedsOnboarding`, `TestReonboardingOnlyOnANewVersion`: `--new`. `TestRequestsNewestFirst`: type.

## Red before
Tests were written after the code (deviation). Mutation run on a scratch copy (old `holdsPrinted`, no hold, no reminder, no term check): every new test failed except `TestOpenListFirstWords`, which was not in that run.

## Final run (DoD)
`gofmt -l` empty; `go vet ./...` clean; `ok` free, pages_check, rows, cmd/factory (free and cmd cached); FAIL only `TestStoriesAndUnwritable` (journal) and `TestProfileNotRegular` (host_adapter), both "required privilege" symlink reds. `go_checks` cognitive, errcheck, dead: 0; `universality.py`: exit 0. No Cyrillic in the changed code and texts (Grep).

Go lines, nonblank, tests apart: +344 (304 without comment lines), -86; tests +247. Counted with `git diff -U0 -- 'factory/*.go' ':!factory/*_test.go' | grep '^+' | grep -v '^+++' | grep -cvE '^\+\s*$'` (`^-` for removed; `'*_test.go'` for tests). estimate: 120.

New config key: none. The journal event `remind` (`remind`: 1..3650 or `never`, `words`); default 7 days.

Input battery: quotes, non-ASCII, path with a space, empty, twice, absent/null/wrong type/range/duplicate/extra key -- rows of `TestRemind`. `--new` twice: not tested (the shared flag parser).

## Needed from integration
`forge/mechanisms.json`, row `factory/tools/journal`: extend `protects` to "Stable request ids, ticket reassignment, path events and the person's reminder term".

## similar:
- Grep `\[\]rune\(|15:04|local\.ReadText\(|strconv\.Itoa\(n\)|\.Label$` over `factory` without tests (control: hits in `collect.go`, `knowledge.go`) -> `ReadText` reused; `stamp`, `stageLabel` shared with `stepLine`; `knowledge.go` rune cut differs (index line with its own bound); `record/fields.go` number check differs (positive only).
- `journal.Requests`: `openOthers`, `onboardingAsked`, both changed. `openOthers`: `startLocked`, `listOpen`. `otherState`: gone. `holdsPrinted`: `printedFiles` only.
- Texts naming `free start`: `craft-pages.yaml`, `START.md` changed; `ask.go`, `state.go`, `onboard.go`, `record/storage.go`, `part_old_runner` differ (they send to a new start, which now lists what is open).

friction: `factory free start/status`, `journal remind`: not measured: no live run.
carry: L-612IMT -- none.

## Unproven
The two live chats of spec section 8; whether an agent with no command reacts to the new description; Linux CI; the cost of a continued chat (L-615IMT). A request whose first words hold "request <other id> started" would still tie that session.
