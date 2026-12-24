# Second review of "The dashboard's archive": the fix round (t-10954IMT, card L-638IMT)

Reviewed: `git diff 778e8869..0968d3db -- factory`, head `51448bb9` (merges main in, changes nothing under `factory/`), against F1 to F9 of `20261224-dashboard-archive-code-review.md` and `forge/specs/20261224-dashboard-archive-spec.md` of that head. Code paths are under `factory/tools/dashboard/`.

## Verdict

overall: blocker -- N1 (what is left of F2) and N2 (CI is red); both are small. failure_class: capability

| Finding | State |
|---|---|
| F1 a confirmed word lost from the page | fixed: `cmd.go`, `placePage`; probe killed. What it brought: N4 |
| F2 an unknown turns into a green check | not fixed as a class: `archive.go`, `shownPart` closes the case with a readable model row only; N1, N3 |
| F3 the tariff line | fixed: `w/rates` is in (`0a1fb36f`); `price.go::pick` ends in `cmp.Or(best, first)`, so earlier work takes the first rate |
| F4 a torn record closed by the part read | fixed: `archive.go`, `closed`; row in `TestArchiveRules` (r-13) |
| F5 "the archive is empty" with no readable journal | fixed: `testing.go`, `noJournal`, one rule for three tabs; `TestArchiveNoJournal` |
| F6 a refused id not named, exit 1 | fixed: `archive.go`, `named`; exit 2 and the id for `../x`, an empty one and one over 64 bytes |
| F7 another request moves without a word | fixed: `archive.go`, `movedLine`; half of it can never speak: N5 |
| F8 rows missing in the tests | fixed for F1, F2 (first case) and the journal; not fixed for the warning of an archived request's unreadable record: N6 |
| F9 code not needed | fixed: all five places; no `requestEnded` or second JSON reading is left |

- tests: fit_with_fixes -- N1 and N6 want a row each; three probes, three kills
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `requestEnded`, `readWords`, `groupings`, `noJournal`; `object` is the one JSON reading
- CODE QUALITY: fit_with_fixes -- N2, N5
- one road: fit -- no harness, project or language is named in the diff; `universality.py` prints for the dashboard only the older `default:` rows of `dashboard.yaml:20-21`
- factory node: fit -- the plan's three answers are unchanged
- VARIETY: fit -- no unknown value stops a page or a command
- ratchets: red -- CI run 51656354375 of draft pull request 168 at the head: `go-errcheck` fails, every other job passes
- class completeness: walked the unread line of an archived session in four forms, three tabs and Archive, both writers of the page with the later build good and failed, both verbs over several ids; leftovers N1, N3, N4

## Findings

**Blocking**

1. **N1. F2 is still there when the later chat left a wait and no model row** (`archive.go:175-181`, `theirs`). It asks `out.NoTicket` alone; a wait of the same session is counted without it.
   - Input: session B started r-1 (archived by a word). Later chat: a person's message, one broken line, a person's message.
   - Before archiving: "no ticket" in Waiting reads `1 (unknown: B: incomplete: 1 unread lines) ... ❌`.
   - After: Waiting `no ticket since 2026-12-19 | 1 | 10m0s | ✅`; by ticket `0 | 0s | in 0, out 0 | none | ✅`; Warnings "Nothing unmeasured." The page counts a wait of that session and says nothing is unknown in it.
   - Fix: filter `out.Waits` above `theirs`, and add one more condition: no wait in `out.Waits` with an empty request and this session. Tried: the cross and the warning stay, the package's tests pass. The plan's bullet in section 2 says "a counted row or wait". One more case in `TestArchiveLaterChat`.

2. **N2. CI is red: `go-errcheck` has three new findings.** `archive.go:303` (`_, _, _ = windows(b.s, sp)`), `archive_test.go:118` and `:129` (`b, _ := os.ReadFile(file)`). They came with the first build, not with this round, but the branch cannot merge with them. Fix: read the errors. At `:303` say in code why an error is no stop (the span keeps what was not read), in the form the errcheck job accepts.

**For the Lead's decision**

3. **N3. The later chat wholly unreadable: green, and by the plan's letter.** Input: B holds archived r-1, then two broken lines. Before: `unmeasured: B: incomplete: 2 unread lines ❌`. After: `0 | 0s | ✅`, "Nothing unmeasured."
   - The plan orders it ("cut when ... none of its rows is counted"), and the capture cannot tell it from a broken line inside r-1 itself, which is rightly cut. So it is a hole in the plan, not in the code.
   - Two ways out: (a) keep the line of a session file that was found but not read whole, and cut only a session not found; the price is a cross that stays for an old broken line. (b) Cut only when the file was last written before the `since` time; neither was tried. (a) is the safe side: no unknown becomes a pass. If it stays as it is, the plan should say so in Edges.

**Not blocking, fix before merge**

4. **N4. "built" is printed when nothing was placed** (`cmd.go`, `placePage` returns nil for "changed again"; `page`, `pageEnd` and `move` then print "built").
   - Normal case: harmless, the later command places its page a moment later (seen: 4 builds, both words on the page).
   - Bad case, run: the later command's build fails. `dashboard page` and `page --end` both said `dashboard: built .light-factory/dashboard/index.html`, exit 0, `build-error.txt` empty, and no page file existed (I had removed it to see this; in life the older page stays). The later command did say "the choice is kept; the page is not built". One killed in its build says nothing.
   - Fix: `placePage` tells its callers whether it placed, and the line says so, for example "not placed: the archive changed meanwhile, the command that changed it builds the page".

5. **N5. "also shown now" can never be printed** (`archive.go`, `movedLine`; `also_shown` in `dashboard.yaml`). A place is freed only by `show` on a closed request that has five later ones above it, so nobody below gains by it; `archive` never frees one. 1500 random worlds: 144 other requests moved, all to the archive, none back. The plan asks only for "also in the archive now". Fix: drop the label, the loop over two keys and `now`, about six lines.

6. **N6. The rest of F8.** No row archives a request with an unreadable stage record and reads Warnings; grep for `Unreadable` and `stage record unreadable` in the package's tests finds nothing. Fix: one more archived request in `TestArchiveCut`, whose Warnings are compared already.

## Spot-checks

- **`show r2 r1`, is twice enough: yes, for any number of ids.** A request gets a `show` word only when five unworded ones stand above it, and then five always do: whoever leaves those five by a word has five above it too. So the first pass settles who is worded for good, the second only adds a word to those pushed out by a later drop, and that pushes nobody. For `archive` places are only taken, never freed, so the second pass only removes words no longer needed.
- Run: the same loop over 1500 random worlds (1 to 16 requests, equal times, open ones, both words, 1 to all ids named): wrong after one pass 132, after two 0; a third pass changes nothing. It ran one group; the two groups do not touch each other.
- **F1's end state:** the last writer always places, because its build starts after its write and nobody writes later. Its page is no older in data either: that build starts after the unplaced one.
- **Warnings reads `differ` set by Summary:** Summary is built first, as `cardOf` needs already.
- `git diff 0968d3db..51448bb9 -- factory` is empty; `8c4d0b73` (rates on main) is an ancestor of the head.

## Not checked

- The page in a browser; `go test ./tools/free` here (the change there is a rename; CI job `tests` is green).
- Whether a broken transcript line at the end of a session is common in life: not measured.

## Trail

- Read: the diff whole; `archive.go` whole; `cmd.go` 60-122; `archive_test.go` 1-237; `page.go` 415-560, 765-800, 1245-1345; `testing.go` 60-125; `capture.go` 365-392, 690-700; `journal/tickets.go` 80-146; `price.go` 254-268.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10954IMT-1`: `src` (clone at `51448bb9`), `zz_critic_test.go.txt` (four tests), `fix.py` and `fix/` (N1 tried: `ok factory/tools/dashboard 9.042s`).
- Control: `git status --porcelain` empty; `go test ./tools/dashboard`: `ok factory/tools/dashboard 9.093s`; `go vet` of dashboard, free, journal and `gofmt -l` of dashboard, free: nothing printed.
- Probes, `mutate_once.py --root <src>`, control green each time:
  - `cmd.go`, place when changed again: `TestArchiveDuringBuild`, `builds 4 ... the page was built from an older map`, `outcome: killed`
  - `archive.go`, `theirs` without the new condition: `TestArchiveLaterChat`, "Nothing unmeasured.", `outcome: killed`
  - `archive.go`, `range 2` to `range 1`: `TestArchiveMoved`, `shown: r-00000002, r-00000001 ... archived "2"`, `outcome: killed`
  - `git status --porcelain` after: empty.
- `gh pr checks 168`: `quick-b` and `all-green` fail; the log: `errcheck: 3 findings`, `failed: go-errcheck`.
- The worktree `C:/QAFactory/forge2-wt/dash-archive`: only read, `git status --porcelain` empty.
