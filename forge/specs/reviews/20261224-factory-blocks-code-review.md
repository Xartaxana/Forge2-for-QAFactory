verdict: fit_with_fixes

# Code review: the three blocks of the Factory page, with the stores' and the trends' last fixes (t-10985IMT)

Reviewed at 62789c08 of `w/blocks`: the page (`8178396a..HEAD`), the stores' fixes (`c22b521f..36145a26`), the trends' fixes (`8fc58c12..93dbfad6`). "Run" means run in a clone; the worktree was only read. Paths are under `factory/tools/`. Nothing here blocks; B1 to B5 and K1 to K3 are fixes of this round. The seven code fixes were tried together in a copy: the whole `dashboard`, `knowledge` and `collect` packages and the savers' tests of `free` are green.

## Verdict lines

- page, code against the spec: fit_with_fixes -- B1 to B4
- stores, the last fixes: fit_with_fixes -- K1 to K3, all in the new `moved` and `webPage`
- trends, the last fixes: fit -- T1, T2 and T3 of the third review are closed
- tests: fit_with_fixes -- one probe of three killed; B5
- one road: fit -- no language, project or runner name; three blocks, one ring function, one template loop
- factory node: fit -- the spec's `project differs:`, `free agent:` and harness answers hold for the diff
- otherwise: fit_with_fixes -- B3; the cases tried are listed below
- VARIETY: fit -- nothing stops a stage; an unfamiliar kind or need is shown under its own word
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- B4, B5; none found otherwise: grepped the dashboard for a second ring, cut, age or ticket lookup
- CODE QUALITY: fit -- the longest new function has 34 lines, at most 3 levels; no dead label is left
- architecture: fit -- AR-27, AR-28 are named in the commits; B1 is their edge
- ratchets: no row added or raised; `universality.py` prints only `default:` rows this diff did not add
- class completeness: axes walked: empty, absent, unreadable, wrong type, size, markup, letter case, time, order, archive, the other blocks and tabs, width

failure_class: capability

## Findings, the page

**B1, fix before merge. With an unread record, All says that there are no problems.** `dashboard/blocks.go:273`.
Input: two requests, both with a torn `stages.jsonl`. The All tab: the panel on top and both tables say "No problems recorded", the title "0 recorded", while the five cards of the same block say "unknown". The request's own tab says "unknown" everywhere. By the code, one torn record among clean ones does the same. An unknown is shown as none. The old tables had these words too; the panel and the title are new, and they are what is read first.
Fix: drop `&& !onAll` from the case. Dashboard tests stay green.

**B2, fix before merge. A request's tab says "Archived requests are counted here." when they are not.** `dashboard/blocks.go:218`.
Input: a finding of LOCAL-1 and one of LOCAL-2, LOCAL-1 archived. LOCAL-2's tab shows its one finding under that line. Fix: add the note only when `request == ""`.

**B3, fix before merge. A long word of a need fills its cell.** `dashboard/blocks.go:87`.
Input: a need whose kind is 1139 characters long. The store takes up to 2000 bytes, and all of it stands in the Kind cell; What and Until then are cut at 200. A finding's kind is cut at 40 by its command, but a file written by hand is not (999 shown). Fix: pass the word through `cut`, then set the tone.

**B4, fix before merge. A finding's id, day and age break in two lines.** `dashboard/blocks.go:185` and `:104`.
Input: a finding whose text fills the What column, window 1100 wide. The page shows "F-" over "1", "2026-12-" over "01", "2" over "wk". The page has the tone `whole` for this, and the need's id uses it (`:248`). Fix: that tone on the `F-<n>` cell and on both cells of `dayAge`. Picture taken again: one line each.

**B5, fix before merge. Tests.**
- Probe 1 survived: with the case `len(open) == 0 && len(unread) > 0` never taken, `TestBlockPage` is green. The block then says "None met on this version" beside a file that could not be read. Add "unknown" and "!None met on this version" to the row "another version" (`blocks_test.go:95`), whose world has the torn file already.
- One row stands twice: the archive note is asserted at `archive_test.go:188` and at `blocks_test.go:92`. Drop the first and use its place for B2's negative.
- `factory_test.go`, `spelt`: the expected lines are rewritten by a replace, so the table no longer says what the page shows. Write the new words in the table and drop the helper (7 lines).

## Findings, the stores

**K1, fix before merge. A key whose value changed leaves the old line at project.** `knowledge/knowledge.go:638`, `moved`.
Input: `commands.run` = "npm start" at `stand:phone`, not known yet; then `stand.name` = phone; then `commands.run` = "npm run dev" at `stand:phone`. The key is stored, and "stand phone: commands.run: npm start" stays a live project row that contradicts it. This is the case S4 of the third review named; only an unchanged value is cleaned.
Fix: for a key row, end the project row that begins with the place and the key, whatever its value.

**K2, fix before merge. A need that moves to its place loses its date.** `knowledge/knowledge.go:598`, `moved`.
Input: a need of 2026-11-01 kept at project for an unknown stand; the stand becomes known; the need is written again. Its `at` is now the day of the move, so Since and Age start from zero and the row jumps to the top of block 2. Fix: a need takes the `at` of the row it ends.

**K3, fix before merge. Two spellings of a file address into the records still pass as a page.** `knowledge/knowledge.go:420`, `webPage`.
Input: `page:see file:///c/p/.light-factory/x` and `page:view-source:file:///c/p/.light-factory/x`, both accepted. A name before the address is a form the spec allows, so the first is a likely one. Fix: compare the end of the scheme with `file`, not the whole. "Team wiki https://..." is still taken.

One row to add: probe 2 survived. With `answerRule` dropped from `moved`, `TestOneScopeRoad` is green, though a `found:` source would then end a row of the person's answer. The code is right (run: their row stays). Add the row to `TestOneScopeRoad`; it can hold K1 and K2 too.

## The third review's findings

| Finding | State | How decided |
|---|---|---|
| S1 | closed | CI run 51674108854 on 36145a26: success |
| S2 | closed | the gate measures the joined text; blank text is not joined; row in `TestNeedSaved` |
| S3 | closed as listed; K3 | the three spellings are refused |
| S4 | closed for an equal value; K1, K2 | run |
| S5, S6 | closed | rows in `TestOneScopeRoad`, `TestNeedSaved` |
| T1, T2 | closed | `TestTrendsUnknownEmpty`, two worlds; probe 3 killed |
| T3 | closed | one constant; the comment is right |

T1's price: while the journal has any word of complaint, no empty week is kept. That is the safe side.

## The spec, line by line

- Section 2: equality of versions, the closed fold, "none on this version", return to an older version, joining by kind and folded text inside one version, "and N more" with ids in the hover: hold. The writer and the page read the version from the same store (`cmd/factory/project.go:52`).
- Section 4: titles, centres, columns, empty words, ids with a torn file keeping its place, newest first, 200 rows and "5 more, not listed" in both tables (205 open and 205 older run), hover at most 2000, card and ring numbers: hold, except B1, B3, B4. A request's tab has two blocks and two panels. Unreadable file, folder and store: named, never "nothing". No journal: the note stands in block 3 alone.
- Section 5: the two stores are read whole, the ticket comes from the whole capture, an archived finding stands on All: hold, except B2.
- Section 7, page part: the seams hold; the trends stand between the cards and the tables of block 3.
- Section 8, page part: test lines 5 to 8 have their rows; every edge decided above. "No record at all" with no journal file gives "unknown" in block 3, as section 4 says.

## otherwise: cases tried

- a kind of blanks, none, other letters, 999 characters, markup: other or its known colour, escaped (B3 for the length)
- a time that does not read: unknown twice, last; a time in the future: its day, 0 wk, first
- a request nobody knows: its id; none: "outside a request"
- a folder named like a finding file, a file in the folder's place, a folder in the place of `knowledge.yaml`: named with a cause
- a page source with no scheme, with a program's own scheme, with a name in front: K3

## Size

Code lines without comments and blanks: 277 added, 63 removed, so 214 net; `blocks.go` holds 240. What can go without losing a line of the spec is small:
- `faults`: a file's name carries the time of its writing, so the first row met is the newest. Filling the row once, without the comparison, is 3 lines less (tried, green).
- `spelt` and the doubled archive row in the tests: about 10 lines.
- The sort in `needsBlock` looks spare today, but K2 makes it needed. Keep it.

The rest answers lines of the spec: the estimate of 190 was low, the code is not padded.

## Seam and class notes

- `w/findings` has moved to f8e56902 (merges only, no new store code). K1 to K3 belong there and come here by a merge.
- `w/blocks` has no pull request and no CI run. It needs a draft one before the merge; the ratchets were not judged here.
- The deleted `TestFindingThroughTheExecutable`: its behaviour is still checked in halves, the writer in `collect_test.go:361`, the readers in `TestBlockPage`.

## Trail

- Read: `blocks.go`, `blocks_test.go`, the three diffs whole; `page.go`, `testing.go`, `factory.go`, `trends.go`, `collect.go`, `knowledge.go`, `save.go` around them; the spec whole; the third review; `factory/RULES.md` to Contracts, and Writing factory code to Continuity.
- Control in a clean clone at 62789c08: `go test ./tools/dashboard -run 'Block|Factory|Trends'` ok 5.4 s; `./tools/knowledge ./tools/collect` ok; `./tools/free -run 'TestNeedSaved|Save'` ok 10.7 s; `go vet` of the three changed packages clean.
- Probes, `mutate_once.py --root <clone>`, `git status` empty before and after each:
  - 1, `blocks.go`, the unread case never taken, `TestBlockPage`: `outcome: survived` (B5)
  - 2, `knowledge.go::moved`, `answerRule` dropped, `TestOneScopeRoad`: `outcome: survived`
  - 3, `trends.go::costWeeks`, the journal term dropped, `TestTrendsUnknownEmpty`: `outcome: killed` (trends_test.go:249)
- Own tests and pictures (headless Edge, 1100 and 500 wide): the session scratchpad, `t-10985IMT-1`; `zz` holds the tests on the reviewed head, `fix` the trial fixes.
- CI: stores 36145a26 success; trends 93dbfad6 success (run 51674020425).
- Not done: the full `free` package; the trial fixes on CI.
