# Third review of "The dashboard's archive": the second fix round (t-10955IMT, card L-638IMT)

Reviewed: `git diff 51448bb9..479a61df`, against N1 to N6 of `20261224-dashboard-archive-code-review-2.md` and `forge/specs/20261224-dashboard-archive-spec.md` of that head. Code paths are under `factory/tools/dashboard/`. During the review the branch moved to `2008ae26` (main merged in); it changes no file of the dashboard.

## Verdict

overall: blocker -- R1: CI is red by this round's own line; one small move of code mends it. N1 to N6 are fixed. failure_class: capability

| Finding | State |
|---|---|
| N1 a wait counted, its unread line cut | fixed: `archive.go`, `shownPart` (`!u.Broken`); row 2 of `TestArchiveLaterChat`; probe killed |
| N2 `go-errcheck` red | fixed: `capture.go`, `readRecord`; `testpkg.Ok` in `archive_test.go`; CI job `quick-b` passes |
| N3 the later chat wholly unreadable | fixed: `capture.go`, `callerUnit` sets `Broken`; row 3 of `TestArchiveLaterChat`; the plan says it. Neighbours left: R2, R3 |
| N4 "built" with nothing placed | fixed: `cmd.go`, `placePage` ends only with a placed page or an error; probe killed |
| N5 "also shown now" | fixed: label, loop and `now` are gone; no reader of `also_shown` is left |
| N6 no row for the warning of an archived unreadable record | fixed: `TestArchiveCut`, `r-3`; probe killed |

- tests: fit_with_fixes -- three probes, three kills; R4
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `StageRows`, `windows(`, `readRecord`, `also_shown`; `readRecord` is the one reading of a span's record, `windows` uses it
- CODE QUALITY: blocker -- R1
- one road: fit -- no harness, project or language is named in the diff
- factory node: fit -- the plan's three answers are unchanged
- VARIETY: fit -- no unknown value stops a page or a command: six damaged forms of `archive.json` give one build and a page each
- ratchets: red -- `go-crap`: `new: tools/dashboard/archive.go::shownPart cyclomatic 16 > 15`
- class completeness: walked the unmeasured line of an archived session in ten forms (table below), both writers of the page, `archive.json` in six forms; leftovers R2, R3

## Findings

**Blocking**

1. **R1. CI is red: `shownPart` is over the complexity limit** (`archive.go`, `shownPart`; the added `&& !u.Broken` is the 16th branch, the limit is 15). Job `go-cover`, step `go-crap`, fails at `479a61df` and again at `2008ae26`. The run before this round failed on `go-errcheck` alone. Fix: move the loop over the spans (shown ones, `since`, the unreadable lines) into its own function; that also leaves room for R2 and R3. A raised limit is not needed.

**For the Lead's decision: the same class as N3, not blocking**

2. **R2. A session whose files are there, but none was chosen, still turns green** (`capture.go:199`, `callers`: the line is made without `Broken`). Way (a) said "cut only a session not found"; the plan's new sentence covers only a file "found and not read whole", so these fall between the two.
   - Ambiguous, run: `B.jsonl` lies in two project folders, one with a later chat; r-1 of B is archived. Before: `B: ambiguous: 2`, Waiting and by ticket with a cross. After: `0 | 0s | (check)`, "Nothing unmeasured."
   - A printed id, run: session `printed:r-00000001`, one transcript with a broken line. Before: `unknown: 1 transcripts not read whole: X.jsonl` with a cross; after: the check, the line is gone.
   - How common: 0 of 336 session files on this computer stand in two folders; printed ids were not counted.
   - Fix: keep the line for every reason except "no file found". `callers` cannot tell that today but by the text `session not found`, so `Found` should carry it as a field, not a compared string. If it stays as it is, Edges of the plan should name both cases.

3. **R3. A person's message with no time: the mark in Waiting is lost** (`archive.go`, the `out.Heard` filter).
   - Input, run: B holds r-1 and then a person's record without `timestamp`; r-1 is archived. Before: Waiting, "no ticket": `0 (unknown: 1 records with no time) ... (cross)`. After: `0 | 0s | (check)`.
   - The plan's letter cuts the `Heard` file here, so this is the plan's hole, as N3 was. Model requests with no time are kept already.
   - Fix: do not cut a `Heard` file whose `Untimed` count is above 0. Not tried.

**Not blocking, fix before merge**

4. **R4. The first row of `TestArchiveLaterChat` no longer guards what it was written for** (`archive_test.go`, `TestArchiveLaterChat`). All three rows now pass through `Broken` alone, so the condition of F2 (`theirs` asks `out.NoTicket`) has no row. By reading; the three allowed probes were spent elsewhere.
   - The condition is still needed. Run: B has r-1 and a later chat read whole, and a child file with no `.meta.json`. After archiving, `B: child: unmeasured: unknown: no meta` stays with the counted row, and it stays only by that condition.
   - Fix: turn row 1 into that case. Its line shows in `warnings` and `by_ticket`, not in `human_wait`.

## Seam and class notes

What an archived session's line does now (B started r-1 only; "kept" means the cross and the warning are there before and after):

| Form of B's file | After archiving | Right? |
|---|---|---|
| wholly unreadable | kept | yes |
| read in part, with a later chat | kept | yes |
| cannot be opened (reading denied) | kept | yes |
| not found | cut | yes, by the plan |
| ambiguous | cut | R2 |
| printed id, a transcript not read whole | cut | R2 |
| child not read whole, started in r-1 | cut with r-1 | yes: its line carries r-1 |
| child with no meta, no later chat | cut | yes: a later chat that started it would have a counted row |
| child with no meta, later chat read | kept | yes |
| person's record with no time | cut | R3 |

- The marks agree in Waiting, by ticket and Warnings in every form above, but for R3, where only Waiting had one.
- **Can `placePage` loop with no new word given? No.** The comparison is of the error text and the bytes, and both are the same on each reading. Run with `archive.json` as broken JSON, a folder, over the size limit, a junction, a file whose reading is denied, and none: one build each, no error, the page placed; the first five say "archive.json cannot be used". Each further build needs a change of the file.
- A lock left by a killed command ends the loop with the error that names the lock (`placePage` returns on `err`), as before.
- The price of way (a), as decided: the cross of an old broken line stays until the harness deletes the file. The plan says so.

## Not checked

- CI jobs `tests`, `crap`, `go-race`, `go-windows` had not ended when this was written.
- A child of a harness with `root` in its profile that is given work again: its unread line carries its first request, so it goes with that request though later rows of the child may be counted. By reading `byOwnTime`; the request was the line's only owner before this card too.
- The page in a browser.

## Trail

- Read: the diff whole; `archive.go` 1-365; `cmd.go` 60-122; `capture.go` 175-540, 695-725; `page.go` 490-560, 775-790, 905-925, 1000-1115, 1250-1330; `factory.go` 195-225; `host_adapter/transcript.go` 275-330, 557-900; `local/store.go` 225-360; `archive_test.go` 110-215.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10955IMT-1`: `src` (clone at `479a61df`, for the control and the probes), `exp` (clone with `zz_critic_test.go`, `zz_critic2_test.go`: the forms above and the loop).
- Control in `src`: `git status --porcelain` empty; `go test ./tools/dashboard`: `ok factory/tools/dashboard 13.739s`; `go vet` and `gofmt -l` of the package: nothing printed.
- Probes, `mutate_once.py --root <src>`, control green each time:
  - `archive.go`, `!u.Broken` dropped: `TestArchiveLaterChat`, "Nothing unmeasured.", `outcome: killed`
  - `archive.go`, the unreadable record's warning not cut: `TestArchiveCut`, `warnings differs: r-00000003: stage record unreadable`, `outcome: killed`
  - `cmd.go`, no second build: `TestArchiveDuringBuild`, `builds 2 ... the page was built from an older map`, `outcome: killed`
  - `git status --porcelain` after: empty.
- CI run 51658738365 (`479a61df`), job 159682592904: `go-crap: 1 findings`, `new: tools/dashboard/archive.go::shownPart cyclomatic 16 > 15`, `failed: go-crap`. Run 51658920492 (`2008ae26`): `go-crap: 1 findings`, `failed: go-crap`.
- The worktree `C:/QAFactory/forge2-wt/dash-archive`: only read, `git status --porcelain` empty.
