# Review t-10702LOQ: builder round 3 of t-10689LOQ (dashboard N5 serve access), diff 974e38cd..3560ce36

critic: t-10702LOQ; diff `git -C /home/user/wt/t-10689LOQ diff 974e38cd 3560ce36` (serve.go +164/-, serve_test.go +285/-); card: draft t-10696LOQ section 3 and section 7; earlier verdicts t-10695LOQ (N1-N5) and t-10699LOQ (P1-P3); builder brief r3 (page.go, page_test.go held; S7 offLine in serve.go; N3, N5 the Lead's landing edits).

## Verdict lines

- N1 (cookie reaches every port): fit -- no cookie is set or read (grep `SetCookie|Cookie\(|cookiejar` over factory/ = 0, control `ConstantTimeCompare` = 1); B4 in Chromium: listener B logged no Cookie header and no token; `document.cookie` = "" (B1).
- N2 (idle kept up by refused traffic): fit -- `alive` is called only inside `refresher.passed`, after Host, Origin, query and token; handler rows assert alive 0 on every refusal and on `GET /`; T4b uses the right Host with `Origin: http://evil.test`; probe 1 killed.
- N4 (`?token=` left in history): fit -- superseded as the card says: any query is 404 before a route (T2 rows); B1/B3/B5 href = base + `/`, no `#token=` in the tab's history entries.
- P1 (reused port): fit -- `fixedPort` printed right after the address for `--port N`, N not 0 (T16; B5's server 1 stdout held it, 3 lines).
- P2 (TestServeDoor fate, shell policy): fit -- TestServeDoor asserts both whole policies, nonce substituted; the cookie-free rows (localhost pair, https origin, no port, other port, dotdot, double slash, POST root, GET refresh) stay with the header in place of the cookie.
- P3 (wording, Content-Type): fit -- the draft's Goal says "no money byte"; `Content-Type: text/html; charset=utf-8` is set on `shell` and `pageBody` and asserted in TestServeDoor.
- deviation `token(q)` -> `passed(w, q)` (refusal and alive at one site): fit -- one refusal writer and one alive site serve steps 6 and 7 alike; the order of step 7 (Origin, token, alive, built) is kept; the name is true for its bool and the comment names the write.
- deviation `serveOn` gains `fixed bool`: fit -- `listen` writes the address and the fixed-port line in one write, so line 2 is the address's neighbour; `Serve` cannot print after `serveOn` (it blocks until idle). Both callers (Serve, `listening`) are in owns.
- deviation T1 token `q9z7k3`: fit -- the card's `tok` is a substring of the shell's `sessionStorage.setItem("token"` and would fail the "lacks tok" clause on every shell; T13 already used `q9z7k3`.
- deviation T8 inside TestServeFirst: fit -- the two concurrent `/page` requests prove "not spent" only up to a race; the deterministic check of the same behaviour is TestServeListen (`GET /page`, `POST /refresh`, `GET /page`, one token, each 200: serve_test.go::TestServeListen).
- deviation T16 on a package copy, idle 1 s: fit -- it goes through `Run`, so the `port != 0` mapping in `Serve` is under test; three runs in parallel cost about 1 s.
- tests (Q5): fit -- every T row of the card is present; two probes killed; ratio judged below (no cut owed).
- duplication and consistency: fit -- `"refresh_off"` is read at page.go:155 (`Build`, inline) and serve.go:92 (`text.offLine`): the second reader is the Lead's sanctioned split of this round (brief: count 2), converging in the Lead's landing edit; none other found: grep of `ConstantTimeCompare` (1), `refused: token` (1), `Referrer-Policy` (1 setter).
- code quality: fit -- none found: no new function over 60 lines or 3 levels (awk over serve.go and serve_test.go: only TestServeRefusals at 60 lines, a 32-row table), no dead branch, no unread result (`note` receives every write error).
- one road / universality: fit -- no language, project or harness branch; the shell's line comes from the `refresh_off` label through one helper.
- factory node: fit -- the draft carries `project differs:`, `free agent:` and the harness answer (reads none).
- architecture and VARIETY: fit -- the commit names F7/P18, P13, AR-14, Refusals and doors, One action, Continuity, Writing factory code; the printed address (producer `refresher.listen`) and its reader `serve_test.go::listening` change in one commit; an unknown header value fails closed by design (a safety refusal, P13), no silent default.
- B1: fit -- page shown, href clean, cookie "", button enabled, history `[about:blank, base/]`.
- B2: fit -- click rebuilt the page (marker OLD gone, 9 sections); 0 CSP console entries; the page's `<style>` applies under the shell policy (max-width 1120px), 0 scripts after the swap.
- B3: fit -- tab 2 with the printed address: page, href clean; bare tab 3: note = `refusedToken` (plus the newline of `http.Error`), 0 sections.
- B4: fit -- listener B logged `/land` and `/again`, no Cookie header, no token in any line or header (checked on the raw lines).
- B5: fit -- server 1 idled out, server 2 on the same port with a new token; old-tab click: note = `refusedToken`; the new address pasted into that tab: page shown, href clean, button enabled.
- B6: fit -- snapshot as a file: off line shown, button disabled, 0 scripts.
- whole: fit -- blocking count 0; failure_class: none (not a blocker).

## Findings

None blocking and none to fix before merge. The ratio and the probes are below.

Test-to-code ratio (serve_test.go 378 lines vs serve.go 297 by `wc -l` at 3560ce36; the brief's 358 vs 273 is another count). The volume follows from the card: 16 T rows, 9 of them T9 battery cases, and the 8 kept rows P2 asked for. Duplicate or weak parts, named weakest first, none an edge row, none owed a cut (each is one clause inside a row, about 2 lines in all):
- serve_test.go::TestServeDoor, the clause `strings.Contains(..., "OFF&lt;&amp;")`: duplicates TestServeShell's escape check (T12) through the handler. It can go.
- serve_test.go::TestServePage, the clause `strings.Contains(body, tk)`: the page is never written with the token (the server holds it in memory only). This clause is weak.
- Edge rows that are duplicates in behaviour but stay (an edge row is never cut): "T1 round 2 cookie replayed on the shell" and "T4 cross-site image of the shell". Both are `GET /` with no header, and the handler never reads the Cookie. "T7 a presented word is not echoed" is the same path as "T5 old run's token, page", and the leak loop already checks every row's presented value for an echo.

## Seam and class notes

- Landing seam (the Lead's own edit): draft section 3 S7 still says `offLine` goes in page.go, but it lives in serve.go:92. At landing, `Build` calls `b.t.offLine(s)`. A second `offLine` in page.go would not compile, and leaving the inline call keeps two `refresh_off` readers.
- T16 has a small race: it closes its probe listener, and three `Run`s start in parallel. If the `--port 0` run happens to get the freed port before the fixed run binds it, the fixed run fails with "port taken". This is an estimate, not verified, and it needs the kernel to hand back that exact port. It is not a finding.
- Siblings walked: `refresher.shell`, `pageBody`, `refresh`, `passed`, `alive` (one call site), `first`; `page.go::pageTemplate` ids `refresh-note` and `refresh` (read by the shell after the swap, B2 and B5 confirm).
- Battery: magnitude, limit at and beyond, empty, broken -> T9 (6-char token: 5 and 7 refuse, 6 passes, 65,536 bytes refuse); encoding -> T12; nesting, link in path, redactor gap -> n/a as the draft names. No missed edge, so no row is proposed for forge/batteries.json.

## Spot-checks

- Route order traced: Host -> Origin -> query 404 -> `/` shell -> `/page` passed+pageBody -> `/refresh` Origin, passed, built -> 404. T2 on `/page?token=` stops at the query step before any token read.
- Claim "9 mutants all killed": `scratchpad/t-10689LOQ-3/mut.py` holds 8 mutants, not 9 (alive after Host, no Referrer-Policy, no query refusal, no connect-src, two values pass, no fixed line, page without token, echo presented). The count in the hand-back is off by one. Their outcomes were not re-run here.
- Claim "the shell's script never ran in a browser": now run, B1-B6 above.
- Negative greps carry their controls: the cookie grep is 0 against `ConstantTimeCompare` = 1 with the same tool. The Cyrillic count in serve.go, serve_test.go and the commit message is 0, against a control string of 2. CRLF count is 0 in both files (LF kept).
- CI: the branch has no upstream (`git rev-parse @{u}`: "no upstream configured"), so there is no CI run to read. The go_checks ratchets are CI's and were not re-run.

## Trail

Read: brief t-10702LOQ; draft t-10696LOQ whole; verdict t-10695LOQ (N1-N5); plan review t-10699LOQ (P1-P3, seam notes, spot-checks); builder brief r3; the serve.go diff; serve_test.go whole at 3560ce36; page_test.go `pageWorld`, `buildPage`; cmd/factory/project.go `operatorProject`; cmd/factory/dashboard_cli_test.go; dashboard.yaml `serve_idle_s`, `refresh_off`; mut.py and msg.txt; the round 2 cdp.mjs and zz_browser_test.go; forge/tools/mutate_once.py arguments. Not read: factory/RULES.md, whose headings were taken from the commit and the draft.

Runs:
- worktree clean at 3560ce36. `cd factory && go test -count=1 ./tools/dashboard/ 2>&1 | tail -3` -> `ok factory/tools/dashboard 2.272s`. `gofmt -l tools cmd` -> empty.
- scratch copy `scratchpad/t-10702LOQ-1` (git archive of HEAD, own git, base commit), sha256 of serve.go equal to the worktree's (242c4cdef279...). Binary built there: `go build -o t-10702LOQ-1/factory-bin ./cmd/factory` -> ok. The browser rows did not run the binary: a binary run needs an approved project fixture. They ran the same verb through `Run(s, ["serve","--port",P])` from a scratch test (`zz_critic_r3_test.go`, pageWorld fixture, package data copy with `serve_idle_s` 6). That is the whole serve path less cmd/factory's unchanged `operatorProject` wrapper.
- Browser: `t-10702LOQ-2/b.cjs`, Playwright 1.56 `launchServer`, Chromium 1194 headless, browser pid 28678 ("alive after close: false"). The servers lived inside the go test process: server 1 and server 2 both exited idle (`<nil>`), and B, the foreign site and the control listener were closed. Test: `--- PASS: TestCriticR3Browser (18.37s)`. Console entries: two `Failed to load resource: 403` (tab 3 bare, tab 2 old click), the expected refusals, with no CSP entries and no page errors. Raw output lines: see B1-B6 above; tokens printed only as `<TOKEN>`.

Probes (forge/tools/mutate_once.py, `--root scratchpad/t-10702LOQ-1 --package tools/dashboard`, 3 runs, porcelain empty before each counted run):
- run 0: invalid -- the tree was dirty (untracked `factory-bin`). The binary was then excluded through `.git/info/exclude`.
- probe 1 (N2): `alive` called before the token compare in `passed`; test TestServeRefusals. Control `ok`. The mutant phase gave 14 assertion FAILs (refusal rows alive 1, passing rows alive 2), with no build error. The `outcome:` line itself was cut by my output filter, so I count this as killed from the FAIL lines. Restore checked: status empty, sha256 242c4cdef279... equal.
- probe 2 (header battery): compare on `strings.ToLower(v)`; test TestServeRefusals. Control `ok`. FAIL `T9_upper-cased`, `outcome: killed`. After it, status was empty and the sha256 was equal.
- not probed (budget spent): a token spent after the first pass, against TestServeFirst's concurrent T8. Its deterministic killer is TestServeListen (reasoned, not run).
