# Review t-10633LOQ: N3b dashboard rate add (t-10630LOQ, 3082d36d on w/t-10630LOQ, base w/dash-int 93200276)

## Verdict lines
- rate_add.go: blocker -- F1 (second writer of the folder-born `.gitignore`, spec says `dashboard.place` alone) and F2 (a row with no rates is accepted; it then wipes the list prices for its model)
- cmd.go: fit_with_fixes -- F3 (the usage refusal is built by hand, not with local.Usage, so it does not exit 2)
- rate_add_test.go (tests, Q5): fit_with_fixes -- F4 (probe M3 survived: nothing checks that a duplicate refusal writes nothing; git init runs once per case)
- edge "own .gitignore writer before N4 place": not fit -- F1
- edge "duplicate-row refusal not asked": fit -- it is price.py add_rate's own rule, same text; keep it, add the F4 row
- edge "166 vs 80, what to cut": see Cut audit
- edge "launch refusal / nothing written on refusal": probed -- M1 and M2 killed, M3 survived (F4)
- one road: blocker -- F1
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- the spec line has both (`her rate and currency`, `no`); the hand-back as given to me does not; F6
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (a 4th `--option value` pair parser, a 2nd usage-refusal builder)
- CODE QUALITY: fit_with_fixes -- F5 (no function over 60 lines or 3 nesting levels; small cuts)
- VARIETY: fit -- an unknown flag, speed or kind is refused and named, the launch env is refused with a door, nothing defaults silently. Only F2 lets a missing value through
- architecture: fit_with_fixes -- AR-14 is touched and not named in the commit (F6)
- failure_class: F1 spec (the dispatch ran N3b before N4, against the node table); F2 capability
- class completeness: walked the producers and readers of the correction-row form (rateLine -> ParseRates -> Load/withCorrection/pick), the writers under the work root (install/swap.go ignoreFile, which writes the work-root `.gitignore`, and Store.Locked's MkdirAll), the `--option` parsers (journal, knowledge, free), the usage builder (local.Usage), and the battery rows
- probe: M1 killed, M2 killed, M3 survived (Trail)

## Findings
**F1 (blocks merge; one road; failure_class spec).** rate_add.go:132-134 (`born` from a raw `os.Lstat`) and :153-157 (`s.Create(ignoreFile, "*\n")`) are a second writer of the "folder born with its `.gitignore`" invariant. Spec draft-b section 5 says "the folder born by any node | kept, `dashboard.place` alone | N3b, N4, N5, N6". Its node table says `N3b rate add | after N4` and gives the serial order `dashboard/cmd.go N4 -> N3b`. The dispatch (n3b.brief) cut N3b before N4, so the builder's snag ("N4 swaps in `place`") has no executor: N4's owns (page.go, cmd.go, ...) do not include rate_add.go. Two concrete defects in the stand-in:
(a) `born` is read before the lock. Two `rate add` runs on a fresh root both see `born=true`, and the second one's `Create` fails with "file exists", so its row is refused with an OS message (traced: rate_add.go:132-133, store.go `fresh` O_EXCL).
(b) Store.Locked creates `dashboard/` (store.go `access` MkdirAll for the `.lock`) before `.gitignore` exists. If the run is killed in between, every later run sees the folder and does not write `.gitignore` (traced, not run). Usually the install-time work-root `.gitignore` (install/swap.go ignoreFile) still covers this, but not when the install had no ignore row.
Fix, the Lead's choice: either hold N3b until N4's `place` lands and call it (spec order), or merge now with rate_add.go `addRow` added to N4's owns as a swap, citing this review. Either way the code has to change in this round or N4's dispatch has to name the swap. A snag line alone is not enough.

**F2 (blocks merge; fit to spec; money).** The spec asks for rows "in `measure/rates.yaml` form". Its one writer, price.py add-rate, requires `--in --out --cache-read --cache-write` (measure/tools/price.py, `main`: `for k in (...) + KINDS[:4]: ... required=True`). rate_add.go:25-28/59-83 makes them all optional. Input: `dashboard rate add --model claude-x --currency EUR --tariff-date 2026-12-01 --source s`. Result: the row is written (the test's own case 10 writes such a row, rate_add_test.go:36-37). withCorrection (price.go:203-207) then drops every list row of `claude-x`, and every request on that model prices as `no rate for claude-x (in)` (price.go:270-272). Rows are never edited and no command removes one, so a forgotten flag silently costs her the list price. Fix: require the four kinds, as price.py does (rate_add.go `rateLine`), and give case 10 the four kinds.

**F3 (fix before merge; duplication/consistency).**
- cmd.go:31 (`errors.New("usage: ...")`) and rate_add.go:35, :39, :42 (fmt.Errorf) build shape refusals by hand. local.Usage (local/refusal.go:20) is "the one refusal for a mistyped argument ... built once"; journal/commands.go:264, knowledge/cli.go `pairs` and free/free.go `parse` all use it. The hand-built refusals lose exit 2 and the `use factory <form>` tail.
- The usage form is inlined in the error text (rate_add.go:35). It should be a `Usage` const, as in journal/commands.go:256.
- There is no `CheckArgs`, which every row of main.go's tool table reads (main.go:41-48). This is a seam for N4.
- rateOpts/hasFlag (rate_add.go:31-56) is a fourth `--option value` pair parser, beside journal parseArgs, knowledge pairs and free flagAt. No shared one exists in `local`. Reuse local.Usage in this round. Proposed node (Lead's to open, owner: the Lead): one pair parser in `factory/tools/local` for these four call sites.

**F4 (fix before merge; tests Q5).**
- Probe M3 survived. A duplicate refusal that appends anyway passes, because rate_add_test.go:79-81 checks only the error and never re-reads the file. Row to add: after the second Run, the file equals `c.line`.
- `git init` is one subprocess per case, 10 runs at rate_add_test.go:42. The 8 refusal cases need no repo. Build one world per file, or init only in the success rows.
- The duplicate re-run sits in all 3 success rows. Keep it in the first row only.
- The battery's "not applicable" answers do not hold for two rows:
  - "every limit AT and BEYOND": the 12-digit mask is reached through `--in`. Add rows `--in 123456789012` (passes) and `--in 1234567890123` (refused naming `--in`). No such row exists in price_test.go either (grep of 12+ digit runs: 0 hits).
  - "encoding": her existing file with a BOM line is refused as unreadable (lineRows does not trim U+FEFF), and CRLF reads. This matches Load, so it is applicable and needs one row, not "not applicable".

**F5 (fix before merge; code quality).**
- hasFlag (rate_add.go:49-56) is `slices.ContainsFunc` in one line.
- The error from a hand-edited, unreadable file (rate_add.go:149-151) does not name the file or a door (P15). Write "fix or remove line N of <work_root>/dashboard/rates.yaml".
- No function is over 60 lines or 3 nesting levels (longest: RateAdd at rate_add.go:113-137).

**F6 (non-blocking).**
- AR-14 (one writer per store; spec N3b names AR-14 and P15) is touched but named neither in the commit message nor in the hand-back.
- `project differs:` and `free agent:` are not in the hand-back as given.

## Cut audit (166 product lines claimed against an estimate of 80)
Nonblank lines: rate_add.go 153, cmd.go 28 (`grep -c .`). Where the overage comes from:
- cmd.go: about 28 lines of the table and Run. The spec gives the table to N4, and N3b's 80 assumed only a row in it.
- The pair parser: about 25 lines, F3.
- The born/`.gitignore` code: about 10 lines. Cut it under F1.
- hasFlag: 7 lines. Cut under F5.
- rateValue's switch: not a cut. Values go into the JSON line as raw text, so its masks stop injection. Traced: `--in '1, "speed": "x"'` with no mask would write a row with speed `x`, which rate() never checks.
- The duplicate refusal: not a cut. It is the one writer's rule (price.py add_rate, same text). Without it, pick (price.go:226-233, strict `>`) keeps the first of two same-date rows, so her second row would be silently ignored.

## Seam and class notes
- cmd.go is new here, though the spec's serial order gives it to N4 first. N4 must keep the `rate add` row and add `CheckArgs`.
- Writers under the work root: install/swap.go `ignoreFile` (the work-root `.gitignore`, first install with git), Store.Locked/Create/Append (the `.lock` and the files), and this diff's `dashboard/.gitignore` (F1). measure/tools/price.py `row_why` is mirrored by price.go `rate()`, which does not check `speed`; rate_add checks speed itself, matching price.py's argparse choices. No other writer here.
- CRLF: the three files are LF like price.go (0 CR).
- Exclusions that stay, universality: none. The scanner's last line lists one binary file, not this diff.

## Spot-checks
- "red-before: undefined: Run": a red at build time, as the spec asks ("unknown verb" on base). The base has no cmd.go (git diff: new file).
- "similar: install/swap.go differs": that is true. swap.go writes the work-root `.gitignore`, not the dashboard folder's.
- "launch read as LaunchField": rate_add.go:114 calls `local.LaunchField()` (caller.go:45), not InLaunch. The FACTORY_STORY row passes. M1 confirms the refusal is load-bearing.
- Negative "no shared pair parser in local": `grep -rn "given twice\|needs a value"` hit only rate_add.go. Positive control: the same grep shape on `func parseArgs|func pairs|flagAt` found journal/knowledge/free.

## Trail
- Read: both briefs, the hand-back summary, spec draft-b section 4 (N3b, N4) and section 5/6 rows, the full diff, price.go:20-300, local/caller.go, local/store.go:30-50/125-280, local/refusal.go, journal/commands.go:255-300, free/free.go:40-90, knowledge/cli.go:45-100, install/swap.go:210-245, measure/tools/price.py:50-80/218-250/328-345, main.go:41-48 (grep).
- Control: `git status --porcelain` empty; `go test -count=1 ./tools/dashboard/` -> `ok factory/tools/dashboard 0.103s`.
- Probe runner `forge/tools/mutate_once.py --root /home/user/wt/t-10630LOQ --target factory/tools/dashboard/rate_add.go --package tools/dashboard --test TestRateAdd`. My first three calls passed `--package factory/tools/dashboard` and the runner refused them at setup (`outcome: invalid`). Its `probe:` ValueError is raised before any copy or mutation, so I re-ran them with the right path. I read the cap of 3 as counting mutants applied; the Lead may count those 3 calls.
  - M1 `f != ""` -> `f == "never"` (launch refusal): control ok; `--- FAIL: TestRateAdd/launch_env_refused_with_the_door`, `err <nil> ... want err "run it in your terminal"` -> `outcome: killed`.
  - M2 `rates, err := ParseRates(...)` -> `rates, _ :=` (row_why ignored): `--- FAIL: TestRateAdd/bad_date_names_the_field`, file written with `2026-6-1` -> `outcome: killed`.
  - M3 the duplicate refusal appends first (`errors.Join(s.Append(ratesFile, []byte(line)), fmt.Errorf(...))`): mutant `ok factory/tools/dashboard 0.084s` -> `outcome: survived` (F4).
- After: `git status --porcelain` empty.
