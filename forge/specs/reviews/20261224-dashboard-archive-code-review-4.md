# Fourth review of "The dashboard's archive": the third fix round (t-10958IMT, card L-638IMT)

Reviewed: `git diff 2008ae26..d8cb08e2`, against R1 to R4 of `20261224-dashboard-archive-code-review-3.md` and the plan `forge/specs/20261224-dashboard-archive-spec.md` of that head. Code paths are under `factory/tools/`.

## Verdict

overall at `d8cb08e2` (the last word, at `120cf742`, is in "S1 to S3" at the end): blocker -- S1: a page built outside a harness session no longer cuts the lines of deleted sessions. R1 to R4 are fixed. failure_class: capability

| Finding | State |
|---|---|
| R1 `shownPart` over the complexity limit | fixed: `dashboard/archive.go`, `shownSpans`; CI jobs `go-cover` and `go-crap4go` pass at this head |
| R2 files there, none chosen | fixed: `dashboard/capture.go`, `callers`; row 4 of `TestArchiveLaterChat`. The way chosen, a compared word, brings S1 and S2 |
| R3 a person's record with no time | fixed: `dashboard/archive.go`, the `out.Heard` filter; row 5; probe killed |
| R4 row 1 guards nothing | fixed: row 1 is the child with no meta; probe killed |

- tests: fit_with_fixes -- three probes, three kills; no row for S1; S3
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `session not found`, `NotFound`, `.Heard`, `Untimed`; the word now stands once in the code
- CODE QUALITY: fit_with_fixes -- the comment of `NotFound` claims more than is true (S1)
- one road: fit -- no harness is named in the diff
- factory node: blocker -- the harness answer: the cut works only where one harness is recognised (S1); a harness with no place, S2
- VARIETY: fit -- no unknown value stops a page
- otherwise: the word of `Found.Why`: no harness, two harnesses, a harness with no place, a printed id, ambiguous, not found -- S1, S2
- ratchets: no raise in the diff
- class completeness: walked nine words of a search by the harness that builds the page (table below); leftovers S1, S2

## Findings

**Blocking**

1. **S1. In a plain terminal every deleted session of an archived request comes back to the page** (`dashboard/capture.go:199`, `f.Why != hostadapter.NotFound`; cause: `host_adapter/transcript.go:622`, `Transcripts`).
   - With no recognised harness, or with two at once, `Transcripts` joins every profile's word: `claude-code: session not found; codex: session not found`. That is not equal to `NotFound`, so the line is taken for a file that may hold work.
   - Run: session B of r-1 has no file, r-1 is archived, no harness variable set. At `2008ae26`: "Nothing unmeasured.", "no ticket" with the check. At `d8cb08e2`: the line in Warnings, a cross in Waiting and by ticket. Built from inside Claude Code the same project shows the check: one page, two answers.
   - Run, 40 requests with no files, 35 archived: 5 session lines in Warnings before, 40 now.
   - `TestArchiveCut` with the profile variable empty passes at `2008ae26` and fails here ("summary differs").
   - The plan cuts a lost session. Deleted transcripts and a person running `factory dashboard page` are both ordinary.
   - Fix: let `Found` say it as a field, set where the word is made and joined over the profiles; no compared text. Add a row with no harness to a test. Not tried.

**For the Lead's decision, before merge**

2. **S2. The words of a search that never looked: the cross is honest, the lines are noise** (the dispatch's question; same line of code).
   - Run, a harness whose profile has no place, 35 of 40 archived: 40 lines "unknown: not in profile", 35 of them about archived requests; before this round 5. The cell of "no ticket" in Waiting lists all 40.
   - The line says nothing about its session: it repeats one fact about the harness. Any shown request of that harness carries the same line and cross already.
   - The plan does not ask for it: it keeps three forms (not read whole, one of several, no time), and says the line "goes when the harness deletes the file". Here no file was looked for, so it never goes, and the archive never shortens Warnings on that harness.
   - Proposal: keep the line only when a file was found and could not be used (ambiguous, transcripts not read whole, resolves outside the place). Cut "not in profile", "place has no {session}", "printed ids are not searched", "no home folder", as "not found" is cut. The price: with no shown request of that harness, "no ticket" gets the check though its later chats are unknown; that is the price already accepted for "not found".
   - If the Lead keeps the lines, the plan must name these words and drop "it goes when the harness deletes the file" for them.
   - The field of S1, set to "a file was found", settles S1 and S2 together.

**Not blocking, fix before merge**

3. **S3. `TestArchiveCut` does not read the transcripts it is about** (`dashboard/archive_test.go:163-168`; older than this round, seen while running S1).
   - `world` sets the home folder. The second `ratedWorld` (`without`) moves it before either page is built, so the page `with` reads the files of `without`. Logged from the test: `with`: `B session not found`. B's file and the `early` rows of A are never read, so "work under no request before the earliest shown start" is not checked by it.
   - The code is right: with page `a` built before the second world is made, the test passes.
   - Fix: build `a` before `without`.

## Seam and class notes

What the line of an archived session does (B started r-1 only, no other file):

| Word | Built from | `2008ae26` | `d8cb08e2` | Right? |
|---|---|---|---|---|
| not found | Claude Code, Codex | cut | cut | yes |
| not found | no harness; two at once | cut | kept | no, S1 |
| not in profile | a harness with no place | cut | kept | S2 |
| printed id, not searched | Codex | cut | kept | S2 |
| printed id, not found | Claude Code | cut | cut | yes |
| printed id, one profile not found, one not searched | no harness | cut | kept | S2 |
| ambiguous | Claude Code | cut | kept | yes |
| two files in Codex's folder | Claude Code | cut | cut | no: only the active harness's word is told, so the two files are not named even before archiving. Older than this diff; the field of S1, joined over the profiles, mends the cut |
| person's record with no time | Claude Code | mark lost | mark kept | yes |

- The three tabs' marks agree in every form: Warnings, Waiting and by ticket hold the line together or lose it together. The record with no time marks Waiting only, before and after archiving.
- `shownSpans` is the old loop moved: same order, same `since`, same warning lines.
- A session read whole that started archived requests only leaves nothing, as before.

## Not checked

- CI jobs `crap` and `go-windows` had not ended when this was written.
- "No home folder" and "resolves outside the place": by reading, not run.

## Trail

- Read: the diff whole; `dashboard/archive.go` 125-200; `dashboard/capture.go` 165-350, 535-555; `dashboard/page.go` 770-795, 1225-1330; `host_adapter/transcript.go` 555-785; `host_adapter/adapter.go` 206-325; `dashboard/archive_test.go` 1-200; `data/hosts/*.yaml`; the plan, sections 2 to 6 and Edges.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10958IMT-1`: `src` (clone at `d8cb08e2`, control and probes), `exp` (the same head with `zz_critic_test.go`), `old` (`2008ae26` with the same file), `term` (the test world with an empty profile variable); outputs `old.log`, `exp.log`.
- Control in `src`: `git status --porcelain` empty; `ok factory/tools/dashboard 12.414s`; `go vet` and `gofmt -l` of both packages print nothing.
- `MANY` lines, old then new:
  - `prof="" archived=35 session lines in warnings=5`; `prof="newh" archived=35 session lines in warnings=5`
  - `prof="" archived=35 session lines in warnings=40`; `prof="newh" archived=35 session lines in warnings=40`; positive control `prof="claude-code"`: 5 in both
- Probes, `mutate_once.py --root <src> --package tools/dashboard`:
  - `archive.go`, the `out.NoTicket` condition of `theirs` dropped: `TestArchiveLaterChat`, "B: child: unmeasured: unknown: no meta" absent, `outcome: killed`
  - `archive.go`, `all.Untimed[h.File] == 0` dropped: `TestArchiveLaterChat`, "1 records with no time" absent, `outcome: killed`
  - `capture.go`, `Broken` true for every word: `TestArchiveCut`, `outcome: killed`
  - `git status --porcelain` after: empty.
- CI run 51661262031 at `d8cb08e2`: `tests`, `go-cover`, `go-crap4go`, `go-race`, `go-staticcheck`, `quick-a`, `quick-b`, `quick-c`, both builds and both install smokes pass.
- The worktree `C:/QAFactory/forge2-wt/dash-archive`: only read, `git status --porcelain` empty.

## S1 to S3: the last look

Reviewed: `git diff d8cb08e2..120cf742` (three commits: `785c851e` the fix, `f8db9cf8` and `120cf742` the test only).

final verdict: fit_with_fixes -- nothing blocks; T1 to T3 below before merge

| Finding | State |
|---|---|
| S1 deleted sessions come back outside a harness | fixed: `host_adapter/transcript.go`, `Found.Met`, joined in `Transcripts`; `dashboard/capture.go`, `callers`; `TestArchiveCut` under an unknown harness |
| S2 the words of a search that never looked | fixed: the same field; the plan says it |
| S3 `TestArchiveCut` reads the other world's files | fixed: page `a` is built before the second world |

The same forms run again at `785c851e` (the package code of the head is the same):

- Cut: not found under Claude Code, Codex, no harness and two at once; a harness with no place; a printed id under Codex, Claude Code and no harness.
- Kept: ambiguous; two files in Codex's folder seen from Claude Code (cut before); the record with no time.
- 40 requests, 35 archived: 5 session lines in Warnings under Claude Code, no harness and a harness with no place alike (40 before).

Fixes, none blocking:

1. **T1.** `dashboard/archive_test.go`, `TestArchiveCut`: `if host != ""` stands twice, one inside the other. The second `t.Setenv("FACTORY_HOST_PROFILE", host)`, before page `b`, has no such condition, so in the first round `b` is built with the variable empty: under the harness of whoever runs the test, not the one `a` had. It passes only because `b` has no lost session. Fix: one condition, the same at both places.
2. **T2.** `host_adapter/transcript.go:862`, `found`: the word "unknown: children pattern" is given with the main file in hand, and `Met` is not set, so it reads "no file was met". Only a broken pattern in a profile reaches it, and `profile_check_test.go` refuses one in the shipped profiles. Fix: `Met: true`. By reading.
3. **T3.** The plan's new sentence: "a shown request of the same harness carries the same word" is true of a harness with no place, not of a deleted session (a shown request's file may well be there). Fix: say it of the first only.

Trail:

- Control, a fresh clone at `120cf742`: `git status --porcelain` empty, `gofmt -l` prints nothing, `go test ./tools/dashboard -run TestArchive`: `ok 3.672s`. At `785c851e` the whole package: `ok 16.755s`; `go vet` clean.
- `go test ./tools/host_adapter` at `785c851e`: one failure, `TestProfileNotRegular`, "symlink ... A required privilege is not held by the client": this computer's rights, not the diff. CI decides it.
- Probes, `host_adapter/transcript.go`, tests of the dashboard: `met || f.Met` made `f.Met`: `TestArchiveLaterChat`, "B: ambiguous: 2" absent, `outcome: killed`; the joined `Met` made always true: `TestArchiveCut`, "host another: warnings differs", `outcome: killed`. Status after: empty.
- No row holds `Met` of a file that resolves outside the place (`candidates`); seen by reading only.
- CI at `120cf742`: only started when this was written (`list` and both builds pending). Merge waits for it.
