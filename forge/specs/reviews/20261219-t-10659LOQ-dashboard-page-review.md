# Review t-10659LOQ: N4 PAGE (w/t-10656LOQ, `git diff 5a8705cb..HEAD`, da538166 547ae5b4 1b520e83)

## Verdict lines
- page.go / cmd.go (N4 PAGE): blocker -- 4 blocking findings (F1-F4), failure_class capability. F1 is seam S1. F2 is a money leak.
- knowledge.Value (keys.go): fit_with_fixes -- F8a (a clone of the runGet prologue).
- dashboard.yaml + mechanisms rows: fit_with_fixes -- F10, F12a.
- rows/package.go bindings (Lead's rows) and walk_test.go: fit -- additive. The walk is green (trail).
- Tests (Q5): fit_with_fixes -- 2 of 2 valid mutants killed (1 invalid). The load-bearing S1 row is missing. TestPagePlace pins the unsafe no-VCS default (F2). See Tests.
- UI (the two screenshots): fit_with_fixes -- F6.
- One road: blocker -- `vcs_marker` serves `.git` only. Any other project (no `.git` at the marker folder) gets nothing and no word (F2).
- Factory node: blocker -- `project differs:` and `free agent:` are given. The harness answer is missing (F13).
- VARIETY: blocker -- an unmeasured unit becomes a known total (F1). A missing limit key is a silent 0 (F9b).
- Architecture: blocker -- AR-27/AR-28 ("an unknown is never reported as a fact", draft section 1) is touched but not named in any commit. Its reader is starved: F1 is the producer `Captured.Unmeasured` with no reader on any total.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F8.
- CODE QUALITY: fit_with_fixes -- F9. No function is over 60 lines or 3 nesting levels (byAgent page.go:332-365 and byTicket 296-321 are each at 3).
- class completeness: the surface is "a sum word over Captured". Walked: tokens(), price(), the summary agree verdict, byTicket, byAgent launches (exact match only: Request "" misses), composition, byModel/byDay, the wait view and warnings. Unmeasured reaches only the launches row and warnings. Every other sum misses it (F1). Battery row proposed under F1.
- probe: 3 runs on mutate_once.py (Probe).

## Findings
F1 (blocks; seam S1, battery "a sum with one part unknown"): `Captured.Unmeasured` is read only at page.go:351 (launches, exact Request+Stage+Session match) and page.go:448 (warnings). price() at page.go:196-201, tokens() at 203-215 and the agree verdict at 276-284 look only at rows and the rate loader.
- Witness (scratch copy, my test over pageWorld plus `start(... "D", "r-00000002", "QA-2")`, session D has no transcript): By ticket shows `QA-2 | 0 | 0s | in 0, out 0, cache_read 0, cache_write 0, cache_write_1h 0 | none`. Warnings say `D: session not found`, so unknown tokens show as known zeros. The same run shows `r-00000001 C: child: unmeasured: file absent` while r-00000001's total names only the rate gap.
- The builder's own 1160 shot shows the same thing: Summary says `agree` and `$0.0023`, while Warnings list a killed launch and an absent child file.
- Fix: an incomplete mark per request, ticket, agent, session and summary group. A row counts when `u.Request == request`, or when `u.Request == ""` and `u.Session` is a session that labelled rows to the request or started its span. The money word then carries `incomplete: <why>`, tokens carry unknown, and the summary says `not compared`. Add a test row with an absent child and an unfound session.
- Battery row to add to forge/batteries.json `money`: "a part with no row at all (an unmeasured session, launch or child) still marks every sum it belongs to as incomplete".

F2 (blocks; money leaving the work folder, draft-b section 5): `place` writes `.gitignore` only when `<project>/.git` exists (page.go:62-64). The project is the folder holding `.light-factory` (paths.go:24-45), which can sit below the git top level, e.g. `install --project <subfolder>`. There the page holding `$` figures is not ignored and can be committed. install's `.gitignore` ignores only `/factory/` and the install files (install/swap.go:246-256), and install writes its `.gitignore` with no VCS check. 1b N4 Delivers writes `*` "in the same move" as the folder. The silent point did not go the safe way, and page_test.go:152-159 pins the unsafe form. Fix: always write the `.gitignore` when place makes the folder, and drop `vcs_marker`.

F3 (blocks, the spec as written; the reading is the Lead's to confirm): 1b section 2 TIME says "gap to the previous record of the same file, capped at `active_gap_s`", and the ticket's time is the union over its rows. gaps() at page.go:230-237 adds 0 active time for a gap over 120 s, and sums per file instead of a union. Witness (same run): c3 10:00:09, c4 10:20:00. The page shows active 7s and `Waiting 19m51s`. As written, c4 adds 120 s of active time.

F4 (blocks; the spec's error direction): 1b section 2 says "a form with no human flag -> `human wait: unmeasured`". The page instead shows model-idle gaps under the view `human_wait` (page.go:217-241, 425-434). The summary row `Waiting` (page.go:265) carries no qualifier, so a guessed figure stands as a measure. The transcript read holds `Humans` (capture.go:256), but Captured does not hand them over. Fix: show `unmeasured: <why>` now. Proposed node for the Lead to open: "capture hands each row's preceding person message time to the page" (owner: the Lead; executor: a builder on capture.go).

F5 (fix in this round or the Lead's recorded cut): undeclared cuts from 1b N4 Delivers ("minus stage rows and turns" only):
- hot-cache share (composition, page.go:394-405)
- the tariff date: `Total.Dates` has no production reader (grep: price.go only); 1b closed choice "tariff date named"
- summary cards one per ticket
- completeness per row
- the Testing/Factory placeholders
- pill tabs, donut and the old palette.
The hand-back names none of them.

F6 (fix before merge; UI): the tail sub-line is one `<td>` with no colspan (page.go:315, template page.go:478). It packs into the Ticket column: 3 lines at 1160, 9 at 390. `min-width:520px` on every table (page.go:469) clips one- and two-column tables at 390: the Warnings text is cut at "sessio", and the Summary tokens at "cache_read". The tall, empty-looking By ticket rows at 390 come from the off-screen Tokens cell wrapping, and List price sits off-screen. The hand-back says the shots were not re-read after 547ae5b4.

F7 (fix before merge; battery magnitude): money() uses `FloatString(4)` (page.go:176-178), so a known 0.00004 shows as `$0.0000`. capture.go:662 formats the same Total-class value as `USD 0.00003`. Both forms appear on one page (second sum column).

F8 (fix before merge; duplication):
- (a) keys.go:250-262 copies cli.go:187-199 runGet (loadRules, lookup, `errors.New("unknown key")`, read). Extract one helper that both call.
- (b) `cmpOr` (page.go:387-392) re-implements `cmp.Or`, which capture.go:291 uses.
- (c) F7's two money formatters.
- (d) `loadConfig` runs twice per build (cmd.go:34, page.go:116).
- (e) `journal.Accounting` runs twice per build (page.go:126 and inside Capture). The reuse road is to expose Stages on Captured.
- Positive control: grep `func cmpOr|cmp.Or` over tools/dashboard hits both.

F9 (fix before merge; quality):
- (a) the comment at page.go:245 names `summaryRow` on func `cells` (a lying name).
- (b) `Limits` is a free map (page.go:29, 227), so an absent `active_gap_s` is a silent 0 and every gap counts as waiting. loadConfig should refuse a missing limit.
- (c) page.go:160 prints the set value unredacted, while page.go:156 and `get` redact.

F10 (fix before merge; a check sentence claims more than its body): the nine `view:` rows in forge/mechanisms.json say page_test "fails when the view is absent or shows a wrong figure". page_test.go:73-77 checks presence by id only.

F11 (fix before merge; the os.Root deviation, seam for N5/N6): the link guard sits only in `page()` through place (page.go:53-56). `Build` is exported and loads `<work>/dashboard/rates.yaml` through `os.OpenRoot(dir)` (price.go:158), which follows a linked folder. Today the only door, page(), calls place first, so the guard holds. Fix: Build (or Load's caller) refuses a non-directory `dashboard` itself, as the spec placed it.

F12 (spec class, failure_class spec; for the Lead, not the builder):
- (a) dashboard.yaml `line_cap_bytes` has no reader and is a second home of claude-code.yaml:151, which transcript.go:76 reads.
- (b) the harness-cost column is dropped, as draft-b's list says. That leaves `Captured.Best` (capture.go:51, commented "N4's harness-cost column") as a producer with no reader.
- (c) `Value(value, set, err)` offers no road to `absent_means`. The label copies "English, printed", and page_test.go:191-195 re-reads knowledge-keys.yaml by regex.
- Proposed node: "N4 spec seams a-c" (owner: the Lead). Options: Value returns the row's absent_means; drop `line_cap_bytes` here; decide Best's reader or drop it.

F13 (blocks by rule, a one-line fix): the hand-back has no harness answer, no siblings answer (the dispatch's siblings line), no battery walk (the dispatch's battery lines) and no AR-n naming.

## Builder deviations judged
- labels and limits at top level: fit. Only `rows` ids are `view:` items. DecodeJSON took the struct, and the walk and tests are green.
- human wait as idle gaps: not fit (F4).
- no harness cost column: fit to draft-b's list. The residual is F12b.
- absent_means as a label: fit_with_fixes, spec-caused (F12c).
- os.Root met by Lstat in place: fit_with_fixes (F11).
- the MyBooks-size run left to N8: fit (draft-b N4 edges say "(N8)").

## Tests (Q5)
- Killing power: 2 of 2 valid mutants killed (escaping, place-of-write). The place-guard mutant was invalid (compile).
- Missing rows, weakest gap first: F1's unmeasured unit (load-bearing); the money battery `a missing rate` and the magnitude row (F7).
- page_test.go:152-159 asserts F2's unsafe default.
- `pageWorld` is built 8 times in one new file (the rule allows one world per file). The test-file timing is about 0.6 s, well under the cap.
- Cut candidate, weakest first: the in-test control grep (page_test.go:127, 138). The changed-outside count already decides the row.
- No duplicate rows found (grep `func TestPage` over the package).
- Red-before line: read. It holds (usage exit 2; `unknown reader "dashboard"`).

## Seam and class notes
- S1 (above) is F1. N5/N6 must call place before Build until F11 is fixed.
- The Lead's 1b520e83 is additive and alphabetical, and the rates.yaml half closes N7b's gap.
- main.go, walk_test.go, knowledge-keys.yaml and keys.go: additive and local, nothing reordered.

## Spot-checks
- The "no old snapshots" claim was not reproduced either way. `git ls-files | grep -i 'dashboard.*png'` gave 0. That proves nothing about the old forge's C: tree (`estimate, not verified`).
- Cyrillic: 0 in page.go, cmd.go, dashboard.yaml, page_test.go and the 3 commit bodies (control "Вид" gives 3).
- CRLF: 0 in the touched files.
- CI: the branch is not pushed (no `gh run`), so the ratchets and the clone output are unread. universality.py is "not judged here: python 3.13" (CI judges it).

## Probe
Before the first mutant, `git status --porcelain` printed nothing. The control is the DoD run below (dashboard ok). The runner also ran its own control PASS.
- M1 page.go `"html/template"` -> `"text/template"`, TestPageViews: killed (page_test.go:80, 84 FAIL lines).
- M2 page.go `case err == nil && !info.IsDir():` -> `case err == nil && false:`, TestPageNotBuilt: invalid (`declared and not used: info`).
- M3 cmd.go: index.html written plus `page.html` at the work root, TestPagePlace: killed (`changed outside the folder: .../.light-factory/page.html`).
- After the probe, status printed nothing. By trace: removing place's guard alone survives the write (store.go:102-124 ordinaryPath refuses links), but not the read in F11.

## Trail
- Read: both briefs and the hand-back; draft-b N4, sections 5 and 7; the draft's section 1 lines; 1b N4 Delivers and section 2 TIME; review t-10654LOQ S1.
- Code: page.go (whole); cmd.go; page_test.go; capture.go 20-402 and 465-530; price.go 157-205 and 365-395; store.go 95-260; paths.go 24-55; project.go 59-84 and 131-166; swap.go 246-256; cli.go 187-199; the keys.go diff; mechanisms diff; both PNGs.
- Witness: a scratch copy at /tmp/claude-0/s/381213511738/scratchpad/t-10659LOQ-1, test TestWitnessS1, output quoted in F1/F3.
- DoD (`cd factory && go test -count=1 ./tools/dashboard/ ./tools/knowledge/ ./tools/rows/ ./cmd/factory/ | tail -4 && rows walk --pilot`):
```
ok  	factory/tools/dashboard	0.609s
ok  	factory/tools/knowledge	0.729s
ok  	factory/tools/rows	0.828s
ok  	factory/cmd/factory	1.255s
walk exit 0
```
