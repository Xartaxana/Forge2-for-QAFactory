# Re-review t-10695LOQ: builder t-10689LOQ round 2, dashboard N5 SERVE (L-430PKP)

Reviewed head 974e38cd on w/t-10689LOQ. The fix diff is cc63adb1..974e38cd: builder commit 4129d1c3 and Lead commit 974e38cd (cmd.go calls `shownPlace`). It is judged against verdict t-10692LOQ (`20261220-t-10689LOQ-dashboard-serve-review.md`) and the Lead's F2 ruling in the round 2 brief. Critic tier: every decision below is proposed to the Lead.

## Verdict lines

- factory/tools/dashboard/serve.go: blocker -- N1 (the ruling's cookie reaches every loopback port; failure_class spec), plus N2 and N4 to fix in the round
- factory/tools/dashboard/serve_test.go: fit_with_fixes -- N2 row (TestServeRefusedIdle covers only the Host form)
- factory/tools/dashboard/page.go: fit_with_fixes -- N5 (page.go:172-173 comment is false since 974e38cd)
- factory/tools/dashboard/page_test.go: fit_with_fixes -- N3 (page_test.go::TestPageRefreshOff rewrites a table value inside its loop)
- factory/data/dashboard.yaml: fit -- `refresh` and `refresh_off` in `labels.en`; the spec sentence is verbatim with `%s`
- factory/tools/dashboard/cmd.go: fit -- 974e38cd (tier: lead) swaps six lines for `shownPlace(s)` and nothing else
- factory/tools/dashboard/rate_add.go, rate_add_test.go, factory/cmd/factory/dashboard_cli_test.go: fit -- F10, see below
- F1: fixed -- static note and disabled button in page.go `pageTemplate`, labels from yaml, one `shownPlace`; C2: the file snapshot shows the line and a disabled button and has 0 scripts; the served copy enables the button and clears the note
- F2: fixed for the measured scenario, not safe as ruled -- C1: no cookie and no token gives 403 with no page byte and no build; residual N1
- F3: partly fixed -- a rebinding Host no longer resets the clock; traffic with the loopback Host that is refused by Origin or cookie still keeps the server up (N2)
- F4: fixed -- TestServeListen measures from the last request (probe 2 killed); TestServeFirst covers no index.html -> 200 and one build
- F5: fixed -- `build` signals `started` before `<-hold`, and the test waits on it (traced: no window left)
- F6: fixed -- serve.go::refresher.first takes `run.Lock`; TestServeFirst has two first GETs -> 200, 200, one build
- F7: fixed -- one `pageWorld` per test, a fresh `refresher` per row, and TestServeVerb has one table with a want column
- F8: fixed -- C1: the served page carries `frame-ancestors 'none'`, base-uri and form-action; every response carries `Cache-Control: no-store`
- F9: fixed -- C1 body: "refused: token; reload through the address the server printed (the server restarted)"
- F10: fixed -- both LaunchField refusals are gone; main.go wraps `dashboard.Run` in `operatorProject`; dashboard_cli_test.go::TestDashboardLaunchRefusal runs both verbs through `invoke`; the deleted rate_add_test row is checked there
- F11: (a) open as a spec note, 409 is kept; (b) answered -- GET / without a cookie builds nothing (C1: index.html still absent); (c) a non-goal by the Lead; (d) fixed -- the 4129d1c3 message names AR-14 and the F7 money place
- F12: fixed -- `down` is closed after `Shutdown` returns, and `listen` waits on it before it reads `errs`
- F2 ruling safety: blocker -- C2 measures it: one visit to another listener's port on 127.0.0.1 sends it her cookie, and a replay then gets the money page (N1). Cross-site: SameSite=Strict plus the Origin check hold. A rebinding name: refused at Host, and the cookie never goes to that name. History and Referer: clean (Spot-checks), apart from N4.
- tests (Q5): fit_with_fixes -- probes: 2 mutants, both killed (Trail); every F2 edge of the brief is a row; missing row: N2; no duplicate row; file run 1.4 s
- one road: fit -- the button and the off line now go through `dashboard.yaml` labels, like the rest of the page
- factory node: fit -- project differs: port by `--port`, place by `work_root`; free agent: no worse; harness: none read
- DUPLICATION AND CONSISTENCY: fit -- one place printer (`shownPlace`, 2 callers), one token compare (`refresher.same`, 3 uses); grep below
- CODE QUALITY: fit_with_fixes -- N3, N5; no function over 60 lines or 3 levels (longest serve.go::refresher.listen, lines 109-135)
- VARIETY: fit -- an unknown cookie, query or Origin is refused with a door; no silent default
- architecture: fit_with_fixes -- AR-14 kept (serve builds only through `page()`); the F7 money place is named, but N1 breaks "no page byte without the cookie" in effect
- class completeness: walked the token carriers (query, cookie name, cookie value, doubled, empty, longer, old header), Host forms (evil, LOCALHOST, trailing dot), Origin forms (null, foreign, absent on POST), clock resets per refusal kind, other-port listeners, history, Referer; siblings: rate_add.go::RateAdd (F10, fixed together), cmd/factory operatorProject (the one refusal)
- probe: 2 mutants, both killed; mutant 1 ran twice to print its kill line, so 3 runs, the cap

failure_class: spec (N1: the ruling's carrier). Fix round owns proposed: serve.go, serve_test.go, page.go, page_test.go.

## Findings

**N1 -- blocks (spec). serve.go::refresher.root (`http.SetCookie`), and the serve.go:80 comment.** A cookie is scoped by host, not by port. Naming it `dashboard_<port>` stops collisions, but her browser still sends it to every port on 127.0.0.1. Measured in Chromium (C2). The dashboard set its cookie. A page on 127.0.0.2, a different site, then sent the browser to a second listener at `127.0.0.1:<B>/land`. That first hop had no cookie (Strict). The page then went to `/again` on the same port, a same-site navigation. B's listener logged `Cookie: dashboard_41231=<TOKEN>`, and so did `/favicon.ico`. A curl-like `GET /` with that cookie got 200 and the page. The scenario: her browser runs on the shared host, or on any machine where another user or process can listen on loopback. One link from any site, or any other local web tool she opens, gives that listener the token. `HttpOnly` stops scripts, not other servers. Under `ssh -L` the browser is on her laptop, where the shared host's users cannot listen, so the spec's own scenario is safe. Neither the spec nor the ruling limits the browser to that case.
Proposed fix (designer's choice, Lead's decision): store the token per origin, which includes the port. For example, the printed address carries `#token=<t>`, and a fragment never reaches a server or a Referer. GET / serves a shell that holds no money. A nonce script stores the token in `sessionStorage`, fetches the page body with an `X-Dashboard-Token` header, and sends the same header on POST /refresh. The other road is for the Lead to record this residual as accepted, with the owner's word as its carrier. Battery row proposed for forge/batteries.json: `local server: a cookie on 127.0.0.1 reaches every port (cookies ignore the port)`.

**N2 -- fix before merge. serve.go::refresher.ServeHTTP (`r.alive()` at lines 145-147); serve_test.go::TestServeRefusedIdle.** The clock restarts after the Host check but before the Origin and cookie checks. Any cross-site page can send the loopback Host, for example `<img src=http://127.0.0.1:<port>/>` or a no-cors POST. Measured (C1): with idle 900 ms, 2.4 s of POST /refresh with `Origin: http://evil.test` and the right Host, every request 403, kept the server alive. The brief's edge "refused-only traffic does not keep the server alive" is broken. Fix: call `alive` only after the request passes every check: the cookie branch, the token branch and an accepted refresh. Row: the same loop with the right Host and a foreign Origin.

**N4 -- fix before merge. serve.go::refresher.root.** The comment says "the token never stays in a Location or a history entry". But the cookie branch runs first and serves 200 for any query. So once the cookie is set, opening the printed address again, for example in a second tab, leaves `?token=` in the address bar and the history entry (C1: `GET /?token=nope` with the cookie gives 200; the right token takes the same branch). Fix: when a `token` query is present, always answer 303 to `/`, and set the cookie only if the token is right.

**N3 -- fix before merge. page_test.go::TestPageRefreshOff.** The table entry `default-src &#39;none&#39;` is replaced by a different string inside the loop. That is a table value that lies about what is checked. Write `content="default-src 'none'; style-src 'unsafe-inline'"` in the table and delete the `if`.

**N5 -- fix before merge. page.go:172-173 (`shownPlace` comment).** It says cmd.go::page "cannot call this one: outside this card's owns". Since 974e38cd, cmd.go:60 calls it. Fix: one comment line.

## Seam and class notes

The F2 class is a second local party on loopback. The rebinding and cross-site axes hold. The other-port axis (N1) is open. The clock-reset axis is open for refusals that pass Host (N2). The 974e38cd change to cmd.go is local and outside the builder's owns. RULES walk on the touched headings: Text shown (F1 labels), Refusals and doors (F9 and the root refusal name a door), One action (F10, `shownPlace`), Measurement and money (N1).

## Spot-checks

- History: Chromium session history after the 303 is `["about:blank","http://127.0.0.1:41231/"]`, with no token entry. The profile's history database was not read (estimate, not verified, for the omnibox store). The token is valid for one run only.
- Referer: the served page loads nothing (`default-src 'none'`), and its only fetch is same-origin. The 303 leaves `/`, so no token is in the URL a Referer would carry, except under N4.
- `document.cookie` on the served page reads `""`, so HttpOnly holds.
- F12 window: an `alive()` after listen's `timer.Stop` would run the timer closure twice and `close(down)` twice. TestCriticTwice sent headers that end after Shutdown started: Shutdown closed that conn (`unexpected EOF`) and the process stayed up. Not reproduced, so not a finding.
- A page built without the note would make the script throw. page.go is new on this branch, so no released page lacks the note; not a finding.
- Duplication grep `SetCookie|SameSite|ConstantTimeCompare|filepath\.Rel\(s\.Project` (case-insensitive) over factory/: hits only in serve.go, serve_test.go and page.go:176, which are the positive controls.
- Cyrillic 0 and CRLF 0 in the 9 files and both commit messages (Python count; the control string counts 5).
- The builder's DoD tail and hand-back were not attached, and the branch has no CI run (`gh run list --branch w/t-10689LOQ`: empty). The ratchets are owed to CI. Battery: magnitude, empty and broken token forms are rows. Nesting, encoding and redactor: n/a, no new parser. Link in path: unchanged, `page()` road.

## Trail

Read: the brief, verdict t-10692LOQ, round 2 brief; `git diff cc63adb1..974e38cd` whole; serve.go 1-263; serve_test.go 20-323; dashboard_cli_test.go; cmd/factory/main.go:50, project.go 193-200.

Narrow run (`go test -count=1 ./tools/dashboard/ ./cmd/factory/`):
```
ok  	factory/tools/dashboard	1.385s
ok  	factory/cmd/factory	0.813s
gofmt -l tools cmd: (empty)
```
C1 (go test `-overlay` from scratch/t-10695LOQ-1, real listen, raw TCP, nothing written in the tree):
```
other user: GET / no cookie no token: 403 body="refused: open the address dashboard serve printed"
GET /?token doubled right | wrong | empty: 403, no Set-Cookie
GET /?token right, host evil | LOCALHOST | localhost.: 403 refused: host
POST /refresh cookie, no origin | origin null: 403 refused: origin
POST /refresh origin ok, no cookie | old header token: 403 refused: token; reload ...
index.html after refused requests absent (no build): true
GET /?token right: 303 loc="/" setcookie="dashboard_36841=<TOKEN>; Path=/; HttpOnly; SameSite=Strict"
GET / cookie: 200 fa=true token-in-body=false script=1 offline=1
GET /?token=nope with cookie: 200
POST /refresh cookie+origin: 200 body="built"
alive after 2.4 s of cross-site refused-only traffic (idle 900ms): true
exit: <nil>
```
C2 (Chromium 1194 headless over CDP, scratch/t-10695LOQ-1/cdp.mjs; the old page is a real built page marked OLD):
```
served: href http://127.0.0.1:41231/ OLD shown true button enabled true note "" document.cookie ""
after click: OLD shown false note ""
snapshot as file: line shown true button disabled true scripts 0
no console/CSP log entries
B's listener saw: ["/land cookie=" "/again cookie=dashboard_41231=<TOKEN>" "/favicon.ico cookie=dashboard_41231=<TOKEN>"]
B replays the cookie with curl-like GET /: 200 "<!doctype html>..."
server exit: <nil>
```
The first C2 run used the round 1 fixture `<html><body>OLD</body></html>`, which has no note or button, and the script threw. It was replaced by a built page.

Probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10689LOQ --target factory/tools/dashboard/serve.go --package tools/dashboard`). `git status --porcelain` was empty before and after each run, and each control passed:
1. In root, `err == nil && r.same(c.Value)` changed to `err == nil && c != nil`, test TestServeRefusals: "GET_root,_cookie_wrong: 200, 0 builds; want 403, 0", `outcome: killed`. Run twice, the second time to print the line.
2. `r.alive = func() { timer.Reset(idle) }` changed to `r.alive = func() {}`, test TestServeListen: "592.406434ms after the last request", `outcome: killed`.

Every server stopped by idle exit or Close. Chromium was killed by the driver, and `pgrep -fa chrome-linux/chrome` was empty. The worktree is clean.
