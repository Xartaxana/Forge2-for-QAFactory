# Re-review: collect skill phase 4, fix round (t-11156JHC)

critic, 27.12.2026. Fix diff `11441f9e..f3b9a942` (0d6d7ecb F1-F8; 87610ebd spec row; 613c75cd, f3b9a942 the F5 class over the other Go and Python link sites) against `reviews/20261227-collect-phase4-code-review.md` and spec r2 `forge/specs/20261227-collect-phase4-spec.md`. Card L-379JGZ.

## Verdict lines

- overall: fit_with_fixes -- F1 to F8 settled (places below). Two new findings in the fix diff, N1 (Python link helper copied five times) and N2 (stop_test.go drops an error). Both are fix before merge. 0 findings block.
- F1: fit -- settled at measure/tools/collect_rank.py:88 (`0 <= value < 2 ** 63`). Spec 4 item 1 is amended. Row: `asked("x", returns=2 ** 63)` in `bad`, so `rows not read: 11` (test_collect_rank.py:185,193).
- F2: fit -- settled per the Lead's ruling. pack.go:96 adds `currencyRe` `^[A-Z]{3}$`. pack.go:260: any other form is dropped and `price_incomplete` is added once. pack.go:271: Currency is set aside with From and To. The spec section 1 row and 3 item 1 are amended. TestPackRequests gains folder `usd` and a `{"qzelda","1","2"}` Money. Probe 2 killed.
- F3: fit -- settled at numbers.go:39 (`&& loaded.Why == ""`). Spec 3 item 2 is amended. Row "folder a file, no rates". Probe 3 killed.
- F4: fit -- settled at brief.go:301 (`rows.FreeStagesIn(s.Package)`). FreeStagesIn (free_stages.go:161-167) has the same body as `packageTable` (OpenRoot, read, Join of Close), so behaviour is unchanged. The seven callers of freeTable are untouched. `packageTable` stays for `rows.Ceilings` (ceiling.go:93,438).
- F5: fit_with_fixes -- the Go side is settled with one form, `testpkg.Symlink` (testpkg/link.go), at 21 call sites. That covers every site the review listed plus adapter_test.go and stop_test.go. The Python sites are narrowed to winerror 1314, but in five copies: N1.
- F6: fit -- the body of 0d6d7ecb names AR-27 and how the section keeps it.
- F7: fit -- the row "write split unknown" (numbers_test.go:83-84) expects `[{USD 0.00016 0.000169}]`. Counted by hand: c1 and c2 are 0.000055 each. c3 is 1+4+9 plus 9 write tokens at rate 4 (36) or rate 5 (45), so 50 to 59 per million. That makes 0.00016 to 0.000169, the same as the row. The re-run of probe 1 is killed.
- F8: fit -- the store editors are at file level (numbers_test.go:17-47), and the closure inside a closure is gone. The function's remaining length is its table rows, which the review accepted.
- Q1 fit to spec: fit -- the spec rows changed by the fixes (section 1 row, 3 item 1, 3 item 2, 4 item 1) match the code word for word.
- Q2 silent decisions: fit -- a currency of another form is dropped and marked, never summed under a label. The note prints only when a list was read. A count of 2**63 or more is "not read", never a halt.
- Q3 seams: fit -- brief.go (story-flow's file) changes by one line at freeTable. testpkg/link.go is new. The Python test files of other nodes get a local helper and call-site swaps, with nothing reordered.
- Q4 class completeness: fit_with_fixes -- the F5 class is walked over Go and Python (trail greps). The only remaining raw `os.Symlink` is changes_test.go:166, which sits behind a Windows skip and fails on any error, which is right. The F2 surface (fields of Money through the hider) is closed: Currency, From and To are all set aside. The F1 surface (four counts) shares `count`. N1 is the form left over from the class fix.
- Q5 tests: fit -- 3 probes, 3 killed (the F7 survivor is now killed). Each expected value has a source: spec 3 item 1 / 4 item 1, plus the hand count for F7. There is one new row per fix (F1, F2, F3, F7) and no duplicate row. The Python file changes are skip mechanics only. Red-before for F1, F2, F3 and F7 is stated by the dispatch, not attached verbatim.
- Q6 duplication and consistency: fit_with_fixes -- N1. `packageTable` vs `FreeStagesIn`: they are now one road for free stages, and packageTable stays generic for Ceilings (not a second form of the free-stage reader).
- Q7 code quality: fit_with_fixes -- N1 (copy-paste) and N2 (an unread result). link.go is 13 lines, and no new function is over 60 lines or 3 levels of nesting.
- Q8 hygiene: fit -- all 28 touched files have 0 CRLF in the base blob, the head blob and the working file. The diff and the commit messages have no Cyrillic (the positive control counted 2).
- Q9 ratchets: fit -- no ratchet row is added or raised. The CI run was not read: there is no PR and the dispatch forbids a push.
- Q10 architecture: fit -- AR-27 is named (F6). Producer `sift` -> reader `collect_rank.py`: the currency form is now checked on the writer side, and the reader still takes any str currency, which is safe. No second writer.
- VARIETY: fit -- an unknown currency form gives a dropped Money and `price_incomplete`. A count at or over 2**63 gives "rows not read". A list missing with the folder a file gives `no_rates` without the note. Nothing blocks or defaults silently.
- Q11 role judgment in code: fit -- form checks only.
- Q12 one road: fit -- the currency form is a privacy-boundary form, like `wordRe` and `decimalRe`. A value outside it is reported through a gap word, not excluded silently. The form was ruled by the Lead in this dispatch (F2). It is a Lead decision, not an owner's word.
- factory node: fit -- unchanged by the fix round. Spec section 3 still carries `project differs:`, `free agent:` and the harness answer.
- otherwise: fit -- cases tried: currency `usd` lowercase or `USDT` (dropped, `price_incomplete`; the page keeps it, since Load (price.go:103) takes any non-empty currency); currency `qzelda` (dropped; test); folder `usd` (USD kept; test); count `2**63` (not read; test); count `2**63 - 1` summed over many rows (Python ints are unbounded, and 4300 digits needs about 10^4280 rows); a symlink error other than 1314 (Go Fatal, Python raise); a Windows link refusal (skip, with the reason logged).
- class completeness: Go `os.Symlink(` and Python `symlink_to|os.symlink|.symlink(` were walked over factory/, forge/ and measure/. F2's Money fields and F1's counts are walked as above. Left over: N1 (form) and N2 (an unread error in the swapped stop_test site).
- probe: 3 runs -- 3 killed (see the trail).
- replacement texts: N2 re-read; not re-read: none. N2 inputs traced: the dangling-link shape (nil, Must is a no-op), a Windows refusal (t.Skip exits before Must), a file shape (WriteFile nil), and a failed Mkdir (Must fails, naming the cause). N1 gives no ready block.

## Findings

**N1 (fix before merge; Q6/Q7; forge/tests/test_arm_prepare.py:492-499, test_ratchets_root.py:24-31, test_score.py:677-684, test_factory_build.py:55-62, test_collect_rank.py:28-36, test_tree_tools.py:84-89).** The F5 class fix on the Python side writes the same 1314 test six times. There are three byte-identical `link` functions that skip, one that raises `unittest.SkipTest`, one that returns a bool, and one inline. The review's F5 asked for one form once two copies stood, and the Go side got it (`testpkg.Symlink`). Failure scenario: a second privilege code (for example a Developer Mode change) or a new message must be fixed in six places, and one missed site again skips on the wrong error. forge/tests already shares helpers across test modules (`from test_hooks import pp`, `from test_landing import g`). Fix: keep one bool form, `link(at, to, **kind)` (False on winerror 1314, raise otherwise, as at test_collect_rank.py:28). Import it in the other five files, with each caller skipping in its own runner (`pytest.skip` / `self.skipTest`). Where it lives is the builder's choice.

**N2 (fix before merge, low; Q7; factory/tools/stop/stop_test.go:56).** `put(t, flag)` drops the error the shapes return (`os.Mkdir`, `os.CopyFS`, `os.WriteFile`). Before the fix round, only the dangling link's error was read. Now no error is read. Failure scenario: WriteFile fails, Standing then reports nothing standing, and the test fails as `standing: false ""` with the cause lost. Fix: `testpkg.Must(t, put(t, flag))`. The builder's errcheck 0 was not re-run here.

## Seam and class notes

- Phase 3 seams of the first review still stand: the `collect.Requests` wiring in `init` and the print order.
- test_ratchets_root.py now makes its two links in per-link module fixtures, requested by rows whose PATH is `{own}/forge` or whose row holds `{out}/link/`. Read against PASS/REFUSED: every row that walks a link requests it. The `PATH={out}` row never needed git.
- The Windows-only failures named by the dispatch predate the branch. `os.fsdecode(b"own\xd1\x82\xe9")` raises UnicodeDecodeError here, and the line stands at 11441f9e:test_ratchets_root.py:26. test_factory_build's fake go is a `#!` script at 11441f9e (lines 19, 42, 161).

## Spot-checks

- Probe 1 re-run (the review's survivor) is killed at the F7 row: `[{USD 0.000169 0.000169}]` vs the expected range.
- F2 mutant (put-back without Currency) is killed by TestPackRequests. Only folder `usd` can differ, because the hider changes `USD` only for that folder.
- FreeStagesIn == packageTable(s, FreeStages): read side by side (free_stages.go:161-167, brief.go:304-311).
- Negative "no other raw os.Symlink": the grep shows changes_test.go:166, which is the positive control.

## Trail

Read: critic.md, CLAUDE.md; the review; the fix diff whole; pack.go:238-273; pack_test.go:280-325; numbers_test.go:17-140; capture_test.go:24-42; free_stages.go:161-168; brief.go:298-311; stop_test.go:36-70; conftest.py; go_checks.py:15-24; the Python link sites.

Runs (worktree t-11156JHC, f3b9a942):
- DoD from factory/: `go test ./tools/collect ./tools/dashboard ./tools/free ./tools/stop ./cmd/factory` gave `ok collect 7.462s`, `ok dashboard (cached)`, `ok free 234.713s`, `ok stop 0.529s`, `ok cmd/factory 18.108s` (real 19m1.9s with compile). `python -B -m pytest forge/tests/test_collect_rank.py -q` gave `23 passed in 1.37s`.
- CRLF: a Python count of `\r\n` in the base blob, the head blob and the working file for the 28 files of `git diff --name-only` gave 0 everywhere.
- Cyrillic: a regex over the diff and the commit messages gave 0 and 0, with a control of 2.
- Greps: `os\.Symlink(` over factory/ gave changes_test.go:166 only, outside link.go. `testpkg.Symlink(` gave 21. `symlink_to|os\.symlink|\.symlink(` over forge, measure and factory gave the 7 Python sites above. `^from test_` gave 7 shared-helper imports.

Probes (`git status --porcelain` empty before and after each; control = the runner's green run):
1. numbers.go `From: Amount(money[c][0])` -> `[1]`, TestRequestNumbers: control ok, mutant FAIL at "write split unknown" -> `outcome: killed`.
2. pack.go put-back without `r.Price[i].Currency`, TestPackRequests: control ok, mutant FAIL -> `outcome: killed`.
3. numbers.go `if uncorrected && loaded.Why == "" {` -> `if uncorrected {`, TestRequestNumbers: FAIL "folder a file, no rates ... noted" -> `outcome: killed`.
