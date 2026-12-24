# Review of the diff "The dashboard's archive" (t-10948IMT, card L-638IMT, build t-10944IMT)

Reviewed: `git diff fe442c6a..w/dash-archive`, head `6d7c662b534f442ff2d9f9c4e3f017993323e34b`, against `forge/specs/20261224-dashboard-archive-spec.md` of that head. Code paths are under `factory/tools/`.

## Verdict

overall: blocker -- F1, F2 and F3 block; each is closed by one or two lines or by the order of merges. failure_class: spec (F1 and F2 follow the letter of the plan, F3 is a line the plan orders)

- 1 which requests are shown: fit_with_fixes -- F4, F7
- 2 one page and a list of names: blocker -- F2, F3; also F5
- 3 tables and notes that grow: fit -- both caps stand; no test, see Tests
- 4 the person's word: blocker -- F1; also F6, F7
- 5 no boxes on the page: fit -- the Archive tab has no control but the tab itself
- 6 the build inside its cap: fit -- 500 sessions, 805 folders: 83.3 s before, 5.1 s after
- tests: fit_with_fixes -- F8
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F9
- CODE QUALITY: fit_with_fixes -- F9; no new function over 60 lines or 3 levels
- one road: fit -- no harness, project or language is named; `universality.py` prints no new site from this diff
- factory node: fit -- `project differs:`, `harness:` and `free agent:` are answered in the plan
- VARIETY: fit -- an unknown word, key, damaged file or record never stops the page
- ratchets: not judged -- the branch has no pull request, so no CI run exists; `ci.txt` of the builder shows `refs` red
- class completeness: walked three tabs and Archive, both writers of the page, all sites of "closed" (`StateClosed`, `closed`, `state`) and "tested the product" (`tested`); leftovers are F2 and F5

## Findings

**Blocking**

1. **F1. The page can lose a person's word that the command has just confirmed** (`dashboard/cmd.go:88-104`). The second build is placed without asking whether the map changed again.
   - Run: a page build starts; `archive r-1` lands during it; it builds again; `archive r-2` lands during that, places its page and prints `moved to the archive: r-00000002; built ...`; then the older second build is placed over it.
   - Result: map on disk `r-1, r-2`; the page lists only r-1. The plan's edge says "the page that stays was built from the map on disk", but its section 4 says "at most once more, then place it": the two contradict each other.
   - Fix: when the map changed again, do not place. Whoever changed it builds after its own write. In the lock `if words() != used { return nil }`, after it `if placed || again || err != nil { return err }`. Tried: the page lists both. The plan's sentence changes with it.

2. **F2. An unknown turns into a green check** (`dashboard/archive.go`, `theirs` in `shownPart`). The unmeasured line of a session that started only archived requests is cut, while the chat of the same session after the earliest shown start is still counted.
   - Run: session B holds archived r-1, then later chat and one broken line. Before archiving, "no ticket" reads `1 (unknown: B: incomplete: 1 unread lines) ... ❌`. After: `no ticket since 2026-12-19 | 1 | 5s | in 1, out 2 | <$0.01 | ✅`, Warnings "Nothing unmeasured."
   - Fix: `theirs` is false while `out.NoTicket` still holds a row of that session (one condition; `NoTicket` is already filtered above it). Tried: the cross and the warning stay. The plan's bullet in section 2 gets the same words.

3. **F3. The tariff line is false until the prices branch is in** (`data/dashboard.yaml`, `tariff`). It says "work before the first date is priced by it". On this branch `price.go::pick` refuses a row dated after the work.
   - Run: rate dated 2026-09-05, work from 2026-08-28: `$3.70 (incomplete: no rate for m1)` stands directly above that sentence.
   - `w/rates` changes `price.go` but not this label. Fix: merge `w/rates` first, or move this one label to it.

**Not blocking, fix before merge**

4. **F4. A torn record is closed by the part that was read** (`archive.go`, `closed`). Record `done`, then a broken line, no end in the journal: the request goes to the archive, though what followed `done` is unknown and the page's own state word is "cannot be read: line 2". The plan says a request of unknown state is shown. Fix: for `unread(sp)` ask `JournalEnd` alone, else `StateClosed`. Tried: it stays shown.

5. **F5. "The archive is empty" when the journal cannot be read** (`archive.go`, `archiveTab`). With `journal.jsonl` unreadable and words standing in `archive.json`, Testing and Factory say "request journal unreadable", Archive says it is empty. Fix: with no request in the whole capture and a journal note, show that note there.

6. **F6. A refused id is not named, and the exit is 1** (`archive.go`, `named`). `dashboard show ../x` prints "refused: name the number with - in place of '/'"; `show ""` prints "refused: name a number". With several ids nobody knows which one. The plan wants exit 2 and the id. Fix: wrap the error of `ResolveTicket` as `local.Usage` with `%q` of the argument.

7. **F7. `show` can send another request away without a word.** Six closed; `show r-1`; r-1 goes on and closes again, now the latest. A second `show r-1` drops its entry, r-1 takes a place, and r-2 goes to the archive. The line says only "shown: r-00000001". This is the plan's own rule (a held one takes no place; an entry the rules agree with is dropped), so the decision is the Lead's: accept it as rare, or let the line name what else moved.

8. **F8. Behaviour with no row in the tests.**
   - The warning of an archived request's unreadable record: no row archives such a request and reads Warnings (`TestArchiveRules` archives a torn one and reads only the list). By hand it works.
   - The builder's own two gaps: the unreadable journal (this is where F5 is) and the 200 caps. One row for the journal is worth writing with F5; the caps reuse `rest`, which has its row in the Factory tests, and need none.
   - F1 and F2 need a row each. `TestArchiveDuringBuild` can take F1 as one more step, `TestArchiveCut` F2 as one more line in B.jsonl.

9. **F9. Code that is not needed** (W-688IMT). About 35 lines can go, nothing is lost:
   - `page.go`: type `way` and `groupings` (about 20 lines) exist only so that Warnings computes the three sums a second time. Summary already has the verdict and is built first, as `cardOf` relies on already: keep the old loop there, set one flag, read it in `warnings`.
   - `archive.go::readWords` repeats the reading of a JSON object that `testing.go::read` has (bounded read, not JSON, not an object). One helper by path serves both, and the reason in the warning becomes exact.
   - `cmd.go`: `words` renders a parsed map into a string to compare it; comparing the bytes of the file needs no parsing.
   - `free/state.go`: `var requestEnded = journal.StateClosed` is a second name of one rule; call the rule.
   - `factory.go`: a `tbl` is made only to carry notes through `rest`; let `rest` take and return notes.
   - The rest of the +492 is asked for by the plan: the split, the list by month, the two commands, the listing. No second page builder and no second reader of a ticket were added.

## Spot-checks

- **Sums against a hand count** (generator's own numbers, not the page's code):
  - 500 requests, one session each, #480 open: by hand 11 requests, 69 model requests, 12,804,765 tokens, $12.80, waiting 11h25m15s; the page says the same.
  - 30 requests in one session, #20 open: by hand 59 model requests, 6,609,417 tokens, waiting 120h47m45s; the page says the same, and "no ticket" 19 waits, 98h56m20s, is right too, so the wait across the edge is cut as planned.
  - Everything archived: 27 chat rows, $16.20, "Free requests 0"; right by "all of it when none is shown".
- **Which are shown:** five latest that tested, five of the rest, the open one; right in all three worlds.
- **Lost sessions:** the archived one's line is gone, the shown one's stays.
- **Damaged records:** archived ones say nothing, shown r-500 is named in Warnings and on Factory.
- **`archive.json`** as `[`, `[]`, `null`, empty: page built, first warning, command refuses, file untouched. Unknown key or word: named, kept, passed over.
- **No journal, empty journal:** page built, no false count on Testing and Factory.
- **Commands at once:** three `archive`, one `page --end`, then a fourth: all four words in the file and on the page. F1 needs a finer overlap than this.
- **Size and time:** `index.html` 118 KB (2.1 MB before); empty home folder: 8.0 and 8.5 s before, 8.4 and 6.4 s after.
- `Listing`: `Glob` with the session named already matched names one by one, so matching afterwards gives the same files.

## Not checked

- The page in a browser: I read its HTML; the builder's picture was not opened.
- probe: none -- my three runner calls named the package folder wrongly (`factory/tools/...` where it is taken under `factory/`), all three ended `outcome: invalid` before any mutant ran, and three is the limit. Killing power above is by reading, not by a kill.

## Trail

- Read: `archive.go`, `archive_test.go`, `factory.go` whole; `capture.go` 25-860, `page.go` 340-800 and 1000-1350, `testing.go` 1-260, `cmd.go`; `transcript.go` by diff; `journal/account.go`, `journal.go` Accounting, `tickets.go` resolve; `local/store.go` Locked.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10948IMT-1`: `gen.py`, `gen1.py` (worlds), `expect.py` (hand count), `look.py`, `g.py` (page reader), `run.sh`; `src/tools/dashboard/zz_critic_test.go` (F1, F2, F4, F7); `fix.py` and `fix/` (the fixes tried).
- `go test ./tools/dashboard -run TestCritic -v` on the head: `builds 4 map on disk map[r-00000001:archive r-00000002:archive] page lists r-2: false`; `archived: 1 2` (F4); `[show r-00000001] archived: 2 map map[]` (F7).
- The same on `fix/`: `page lists r-2: true`; `archived: 2`; "no ticket" with its cross. Then `ok factory/tools/dashboard 13.837s`.
- `go vet` of the four packages: clean. `go test ./tools/dashboard ./tools/host_adapter ./tools/free` in the worktree at the head: dashboard ok (cached), `ok factory/tools/free 376.518s`, host_adapter fails in `TestProfileNotRegular` alone (`A required privilege is not held by the client`: a symlink on this machine, as the dispatch says).
- `git status --porcelain` of the worktree: empty before and after.
