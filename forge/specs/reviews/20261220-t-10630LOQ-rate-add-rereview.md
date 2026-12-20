# Re-review t-10684LOQ: N3b fix round (t-10630LOQ, e9d4a6f0 on w/t-10630LOQ, diff 5be82b8a..e9d4a6f0), answers review t-10633LOQ F1-F6

## Verdict lines
- rate_add.go: fit_with_fixes -- F1, F2, F3 and F5 are fixed. R2 and R3 remain (fix before merge, not blocking).
- cmd.go: fit -- the `rate add` row sits in CheckArgs and Run, the refusal is local.Usage (exit 2, form tail), and the Usage const holds the row.
- rate_add_test.go: blocker -- R1: the universality CI job stays red on this file (Cyrillic and a harness name). I missed this in round 1.
- tests (Q5): fit_with_fixes -- M3 is now killed, and so are two new mutants. R5 lists a duplicate row, a second table and a 103-line function.
- F1 (second `.gitignore` writer, born before lock): fixed -- `place` is called under the lock (rate_add.go:158) and is the only writer. The `born` read is gone. M4 kills a lock inside the folder.
- F2 (row with no rates): fixed -- `needed` holds the four kinds and the source. M5 killed. R3: model, currency and tariff-date are still left to a later exit-1 refusal.
- F3 (hand-built usage refusals): fixed -- the code calls local.Usage, has a `RateUsage` const, and CheckArgs has the row. The pair parser is L-537LOQ (non-goal).
- F4 (M3 survived, git per case, dup re-run per row, battery rows): fixed -- M3 is killed, git runs only in success rows, the re-run is in the first row only, and the 12/13-digit, BOM and CRLF rows are present.
- F5 (hasFlag, unreadable door): fixed, with R2 -- the door text is also used on a read error, where it points at a line that does not exist.
- F6 (AR-14 unnamed; project differs/free agent): fixed for AR-14 (the commit names it). The hand-back is not in my manifest. The spec line (draft-b, `project differs:` ... `free agent: no`) carries both answers.
- edge "dashboard-rates lock against `the folder is the one place the dashboard writes` and AR-14": fit -- see the Seam notes.
- edge "two runs on a fresh root": fit -- the runs are serialised by the lock. `again` (rate_add_test.go:129-143) runs a second, next-day row on the same fresh root and gets no OS refusal.
- edge "M3 rerun": killed (Trail).
- one road: fit -- `place` is the one folder and `.gitignore` writer, local.Usage the one usage refusal, ParseRates the one reader, Store.Locked the one lock. The fourth pair parser is node L-537LOQ.
- factory node (`project differs:` / `free agent:` / harness): fit -- the spec line answers both. Rate add reads no host or profile, so it works on a harness no package file names.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R4 (cmpOr re-implements cmp.Or), R3 (`needed` is narrower than price.py's required set), R5a (a duplicate test row).
- CODE QUALITY: fit_with_fixes -- R5c: TestRateAdd at rate_add_test.go:17-119 is 103 lines. No product function is over 60 lines or 3 nesting levels (longest: rateOpts rate_add.go:41-62).
- VARIETY: fit -- an unknown flag, a missing kind, a bad value or a linked folder is refused and named, and nothing is written. Nothing defaults silently.
- architecture: fit -- AR-14 is touched and named in the commit. Its producer (`place`) and readers (folderState, Build, Load) were walked: page and rate add call the same `place`. No second writer.
- failure_class: capability (R1, together with my round-1 recon miss).
- class completeness: callers of `place` (cmd.go:44 page, rate_add.go:158 addRow); every Locked name under the work root (requests/journal, host-probe, launch-grant, story-<id>, the knowledge file, free-<id>-rows, free-start, dashboard-rates: no collision); the refusal builders (local.Usage); the `needed` set against price.py add-rate's required flags; universality tokens in the node's files; the battery rows.
- probe: M3 killed, M4 killed, M5 killed (Trail). Each had a green control run and a clean tree before and after.

## Findings
**R1 (blocks merge; universality CI red; failure_class capability).** rate_add_test.go:18 and :29 use `claude-x`, a token of the `harness` row in forge/universality-names.json. Lines :43-44 hold `ЕВР`, which is Cyrillic, and C1-2 checks every file of `factory/`. CI run 50637450708 (round-1 head 3082d36d) has `universality` red with `new: factory/tools/dashboard/rate_add_test.go::cyrillic` (:35, :36) and `::claude` (:16, :18). The same keys turn the `tests` job's test_universality_planted and the `crap` job red. Both tokens are still present at e9d4a6f0 (my scan of factory/**: 1 file, rate_add_test.go; control forge/BOOT.md: hit). This confirms the Lead's fact. These are fixture values, not doors, so they get no allow row. Fix: use a non-harness model id (e.g. `m-x`) at :18 and :29. Build the non-ASCII currency from runes, as collect_test.go:439-440 does. My round-1 review missed both (a class miss of mine). The other red keys of that run (transcript.go go-dead, price.go:160 errcheck, the planted files) are not in this diff.

**R2 (fix before merge, not blocking; a refusal claims more than it checks).** rate_add.go:146-147 sends a read error to `unreadable` (:165-167). Its door, "fix or remove that line of <file>", fits only the parse error (:150-151). Input: `<work_root>/dashboard` is a regular file. Then s.Read returns ENOTDIR, which is not ErrNotExist, and the output is `her rates file is unreadable, nothing written: not a directory; fix or remove that line of .../dashboard/rates.yaml` (traced, not run). An unreadable-mode rates.yaml gets the same text. Nothing is written, so the error goes the safe way, but the door names a line that does not exist. For the same state, page says `dashboard is a link or not a folder` through folderState (page.go:56-69, "the one look ... for place and Build alike"). Fix: call folderState before the Read in addRow, or give the read branch a text that names the file with no line. Battery row to add (generic link row): "a file or link where the folder belongs -> refused naming the folder, nothing written". page_test.go:323-342 covers this only for page.

**R3 (fix before merge, not blocking; consistency with F2/F3).** rate_add.go:38 `needed` leaves out model, currency and tariff-date. price.py add-rate requires all three (price.py:369-370), and the form at rate_add.go:31 shows them as required. Input: the `good` argv without `--model`. CheckArgs passes (main.go:50 runs it before the project opens). RateAdd then refuses with `not a rate row: rate row lacks model or currency` (price.go:102): exit 1, no `use factory` form. Nothing is written. Fix: put all seven in `needed` and add a row `no model`.

**R4 (fix before merge; duplication).** rate_add_test.go:121-126 `cmpOr` re-implements the standard `cmp.Or` (go 1.26 in factory/go.mod). The repo already uses it at host_adapter/grant.go:121 and free/next.go:88. Reuse it.

**R5 (fix before merge; tests Q5), weakest first.**
- (a) Duplicate row. The same-row half of `again` (rate_add_test.go:131-136) and the row "duplicate in her file" (:62) check the same behaviour: refused, file byte-equal. Both kill M3. Cut `again`'s same-row half and keep its next-day half, which is the "two runs on a fresh root" edge.
- (b) Second parameterised table. TestRateAddVerbTable (:145-152) is a second table in the file. Fold its four argv into the main table (an `args` field that holds the whole argv) or keep one junction row.
- (c) TestRateAdd :17-119 is 103 lines. Move the case body (:65-117) into a helper, as `again` already is.

## Seam and class notes
- The dashboard-rates lock. Store.Locked's `access` runs MkdirAll on the lock's parent (store.go:243-245), so a lock inside `dashboard/` would make the folder before `place` looks at it. M4 confirms this: the four fresh-root success rows fail with `.gitignore ""`. Taking `place` before an in-folder lock would bring back F1(a), because two runs on a fresh root would both see the folder absent and the second Create would hit O_EXCL. The work-root lock is therefore the sound choice. It matches the existing locks host-probe (adapter.go:520), launch-grant (grant.go:167) and free-start (free.go:142). It holds a pid and a time, no money. It is removed on release, and a stale one is named with its delete door (ErrBusy). The spec row "money leaving the work folder | the dashboard writes nothing outside its place" is about money, and the lock is the Store's one lock writer, not a dashboard file. Under AR-14 the folder and its `.gitignore` keep one writer, `place`. So this is not a finding, and rate_add.go:21 states the reason.
- `place` against a concurrent `page` (not this diff): page calls `place` without a lock. A page run and a rate add on a fresh root at the same instant can both see the folder absent. One Create then fails with "file exists", and that run refuses and writes nothing. This is page.go's (non-goal), it goes the safe way, and it is not a residual of this node.
- CRLF: cmd.go, rate_add.go and rate_add_test.go have 0 CR, LF like the package.
- Exclusions that stay: none.

## Spot-checks
- Builder: "Store.Locked makes dashboard/ before place runs". Confirmed by store.go:243-245 (MkdirAll of path.Dir(name) on write) and by M4.
- Builder: "M3 probe not rerun". I reran it here: killed by "duplicate in her file" (rate_add_test.go:95).
- Lead fact on Cyrillic: reproduced. The factory/** scan for U+0400-U+04FF gives 1 file (rate_add_test.go), the positive control forge/BOOT.md is a hit, and the file at base 5be82b8a also holds it. CI run 50637450708 shows the key.
- Negative "no Locked name collides with dashboard-rates": the grep of `.Locked(` over factory (non-test) gives 9 sites with names listed. The positive control is the same grep, which finds rate_add.go:133 itself.

## Trail
- Read: the brief; review 20261219-t-10630LOQ-dashboard-rate-add-review.md; the full diff 5be82b8a..e9d4a6f0 and the commit message; rate_add.go whole; cmd.go whole; page.go:20-79; store.go:223-363; refusal.go:1-30; price.go:100-160 (grep); price.py:55-85, 252-281, 364-373; universality.py:85-112; universality-names.json:20-30; draft-b lines for N3b, N4 and the section 5 rows (grep); page_test.go:323-342 (grep).
- `git status --porcelain`: empty before and after every probe.
- `go test -count=1 ./tools/dashboard/` -> `ok  factory/tools/dashboard 0.309s`.
- `gh run view 50637450708 --json headSha,jobs` -> head 3082d36d, failed: crap, tests, universality, go-errcheck, go-dead, rule-cuts, refs, secrets, all-green. The log-failed grep is quoted in R1.
- Probes, each `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10630LOQ --target factory/tools/dashboard/rate_add.go --package tools/dashboard --test TestRateAdd`:
  - M3: `return fmt.Errorf("a row for %s with tariff_date` -> `_ = s.Append(ratesFile, []byte(line)); return fmt.Errorf(...`. Result: `--- FAIL: TestRateAdd/duplicate_in_her_file`, file holds two rows -> `outcome: killed`.
  - M4: `rateLock  = "dashboard-rates"` -> `"dashboard/rates"`. Control `ok factory/tools/dashboard 0.047s`. Result: `rate_add_test.go:106: .gitignore ""` in 4 success rows -> `outcome: killed`.
  - M5: `needed` without `"cache-write"`. Control `ok ... 0.118s`. Result: `--- FAIL: TestRateAdd/no_cache-write`, row written with no cache_write -> `outcome: killed`.
