# Review t-10692LOQ: builder t-10689LOQ, dashboard N5 SERVE (L-430PKP)

Reviewed head cc63adb1 on w/t-10689LOQ, diff f037e145..cc63adb1 (cmd.go, serve.go, serve_test.go). Critic tier; every decision below is proposed to the Lead.

## Verdict lines

- factory/tools/dashboard/serve.go: blocker -- F2 (GET / hands the 0600 page and the token to any local user; failure_class spec), plus F3, F6, F8, F9, F10, F12 to fix in the round
- factory/tools/dashboard/serve_test.go: fit_with_fixes -- F4 (two probe survivors), F5 (a hang window), F7 (world per row)
- factory/tools/dashboard/cmd.go: fit -- the serve row is additive and local; the old usage text has no other reader (grep below)
- node N5 as delivered: blocker -- F1, the spec's snapshot line and its test row are absent (failure_class spec: page.go and dashboard.yaml were outside the owns)
- tests (Q5): fit_with_fixes -- 3 probes, 2 survived in load-bearing new behaviour (F4); every expected value traces to the 1b N5 line; no duplicate row; file budget kept (0.68 s)
- one road: fit_with_fixes -- the page's own text goes through `dashboard.yaml` labels; the refresh line and button label do not (F1)
- factory node: fit_with_fixes -- project differs: port by `--port`, place by `work_root`, address fixed by the spec's non-goal with the `ssh -L` door; free agent: no worse (a free agent has no refresh server); harness: no harness is read, it works on an unnamed one; residual: a free session is not refused (F11c, proposed node)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F10 (launch refusal twice, two texts), F1 (the printed place two ways)
- CODE QUALITY: fit_with_fixes -- no function over 60 lines or 3 levels (longest `refresher.page`, serve.go 190-222); F12 an unread result
- VARIETY: fit -- an unknown Host, Origin or port word is refused as a safety or request refusal (allowed); a missing `serve_idle_s` refuses, never a silent default
- architecture: fit_with_fixes -- AR-14 one writer kept (serve builds only through `page()`, which calls `place`); the F7 money place is widened by F2; the commit names no invariant (F11d)
- class completeness: walked: Host forms (case, trailing dot, rebinding name, 0.0.0.0, absolute-form), Origin forms (foreign, null, https, with a path, absent per method), token forms (absent, wrong, longer, in the query), paths (`/../x`, `/%2e%2e/x`, `//x`, `/?a=1`, HEAD), preflight both origins, idle under refused traffic, two first GETs; siblings: rate_add.go::RateAdd (same refusal shape, F10), page.go::place (serve writes only through page()), cmd/factory/project.go::operatorProject (the outer refusal)
- probe: 3 runs -- 1 killed, 2 survived (Trail)

failure_class: spec (F1, F2). Fix round owns proposed: serve.go, serve_test.go, page.go, page_test.go, data/dashboard.yaml.

## Findings

**F1 -- blocks (spec). serve.go::RefreshOff, serve.go::snippet, page.go::pageTemplate.** The spec (1b N5): "The snapshot (N4) has no token: on `file:` or a failed fetch its button shows 'Refresh is off here...'", test "the snapshot opened as a file -> the line shown". Measured in Chromium (Trail C2): the built index.html opened as `file://` shows no line and no button. The line lives only in the served copy's script. Two more defects ride on the same text. It is English in Go while every other page string is a `dashboard.yaml` `labels.en` row (frame axis 10). And it prints `s.Work` absolute, while `cmd.go::page` prints the place relative to the project root (RULES Delivery: a printed path is relative to the project root). Exact shape of the fix:
- `data/dashboard.yaml` `labels.en`: `"refresh": "Refresh"` and `"refresh_off"` holding the spec sentence verbatim with `%s` for the place.
- `page.go`: `Page` gains the two strings. `Build` fills `refresh_off` with the work root as `cmd.go::page` prints its place, through one helper both call. `pageTemplate` ends the body with a static `<p id="refresh-note" class="note">{{.RefreshOff}}</p><button id="refresh" disabled>{{.Refresh}}</button>`. There is no script, so the snapshot's meta policy `default-src 'none'` stays and the line shows on `file:`.
- `serve.go`: `RefreshOff` and the `<p>`/`<button>` text leave `snippet`. The served copy injects only the nonce script carrying the token. On load it reads `off` from the note, clears the note and enables the button. On a failed fetch it puts `off` back.
- Row: the page fixture's index.html holds the label text with the place and a disabled button, and no `<script`. The served copy holds the note once and the nonce script.

**F2 -- blocks (spec). serve.go::refresher.ServeHTTP (GET / branch).** The Store writes index.html 0600 in a 0700 folder (local/store.go::fresh, ::access), so another user cannot read it from disk. 127.0.0.1 is not per-user. On a shared host, the spec's own `ssh -L` scenario, user B runs `ss -ltn` and sees the port, then `curl http://127.0.0.1:<port>/`. The Host passes and the GET carries no Origin, so B gets 200 with the full money page and the token (Trail C1, Host `127.0.0.1:<port>`, no Origin: 200 with the button and token). B can then POST refreshes. The diff builds the spec verbatim, which leaves GET / open. Proposed node N5c serve-auth (owner: the Lead of L-430PKP, designer pass): no page bytes go to a request without the token, and the token reaches her browser only through the printed address. The designer picks the carrier, for example a fragment read by a shell page. Battery row proposed for forge/batteries.json: `local server: a second local user or process on loopback (127.0.0.1 is not per-user)`.

**F3 -- fix before merge. serve.go::refresher.listen.** `timer.Reset(idle)` runs before the Host check, so every refused request counts as use. Measured (C1): with idle 900 ms, 2.4 s of refused-only traffic (`Host: evil.test`) kept the server up. A rebinding page that retries keeps her server alive past `serve_idle_s` forever. Fix: reset only after the Host check passes.

**F4 -- fix before merge. serve_test.go::TestServeListen.** Probe 1 (drop `timer.Reset`) survived, because the test measures from `start`, not from the last request. Assert `time.Since(last request) >= idle`; that is one line and adds no sleep. Probe 2 (GET / never builds when no page stands) survived, because every world pre-builds the page. Add a row: no index.html, GET / -> 200 and one build.

**F5 -- fix before merge. serve_test.go::TestServeBusy.** The test's own `r.run.TryLock()`/`Unlock()` can hold the lock at the instant the first goroutine calls `TryLock`. The first then answers 409 and the loop never sees the lock held. After 5 s, `second` builds and blocks on `<-hold` before `close(hold)`, and the test hangs to the go test timeout. Fix: `build` sends on a `started` channel before `<-hold`, and the test waits on it.

**F6 -- fix before merge. serve.go::refresher.page.** Two first GETs with no page: the second gets `TryLock` false and answers 500 "busy: a refresh is running". A first visit in two tabs shows an error page. Fix: the first-build path takes `r.run.Lock()`, then reads.

**F7 -- fix before merge. serve_test.go::stood, ::TestServeVerb.** The file builds its world per row (18 `pageWorld`+`buildPage` in TestServeRefusals) and holds three parameterised lists: the refusal table plus two argument lists in TestServeVerb. Fix: one world per test with a fresh `refresher` per row, and one argument table with a want-error column. No row is cut.

**F8 -- fix before merge. serve.go::refresher.page.** The header policy lacks `frame-ancestors 'none'`, `base-uri 'none'` and `form-action 'none'`; `default-src` covers none of them. A foreign page can frame her dashboard: the framed GET carries no Origin and passes. The token page has no `Cache-Control: no-store`. Fix: one header line.

**F9 -- fix before merge. serve.go::refresher.refresh** (RULES Refusals and doors). She restarts with the same `--port` and clicks Refresh in the old tab. The note shows "refused: token" and offers no move. Fix: "refused: token; reload the page (the server restarted)". 409 busy and 403 host/origin reach no person of hers.

**F10 -- fix before merge. serve.go::Serve vs cmd/factory/project.go::operatorProject.** main.go wraps `dashboard.Run` in `operatorProject`, which refuses `LaunchField() != ""` first with `errLaunched` ("run this command from your terminal outside a factory launch"). Through the binary, `Serve`'s own refusal is never reached, yet TestServeVerb pins its text. That is one refusal with two texts (RULES One action: a refusal's lines are built once). The sibling is rate_add.go::RateAdd. The dispatch prescribed this pattern, so the class needs the Lead: keep one refusal and test it on the road a person meets.

**F11 -- spec findings, non-blocking for this diff.**
- (a) Busy sits under "Refused (403...)" but has its own word. The builder chose 409. The spec should name the code.
- (b) GET / builds when no page stands. The spec is silent, and the build runs on any loopback GET, a cross-site `<img>` included. It is harmless only because a build is idempotent. The spec should state it.
- (c) `LaunchField` catches factory launches only. A free session with a non-empty `FACTORY_STORY` is not refused (operatorProject F-f), so an agent there blocks its shell up to `serve_idle_s`. This is against the spec's "(a server never blocks an agent's shell)". Proposed node N5d free-session-serve (owner: the Lead of L-430PKP). A harness-free test is stdin not a terminal (`os.Stdin.Stat()` char device, standard library).
- (d) RULES Changing the factory: the commit names no invariant, and the builder's RULES pass is not done. This review walks it (Seam notes). The fix round's report carries it.

**F12 -- fix before merge. serve.go::refresher.listen.** `srv.Serve` returns `ErrServerClosed` as soon as `Shutdown` starts. `listen` reads `r.errs` before the timer's `Shutdown` returns, so that error is dropped: the result is effectively unread. Fix: the timer closure signals done, and `listen` waits on it before reading.

## Seam and class notes

RULES walk by touched heading: Minimal code -- success 8; Refusals and doors -- F9, F10, doors `--port 0` and "terminal" given; Text shown -- F1; Contracts -- two stdout lines, no parser, every `page()` state answered; Delivery -- F1 path; Measurement and money -- F2; Writing factory code -- standard library, `cspMeta`/`portMask` proved by rows on the real page, `dashboard` in main.go's table; Universality -- factory node line; One action -- F1, F10; Continuity -- `serve_idle_s` produced by data/dashboard.yaml (3600), missing refuses; Changing the factory -- F11d.

cmd.go is touched additively: the Usage suffix, a case and a switch arm, nothing reordered. N6's row follows the same switch.

## Spot-checks

- Builder claim "serve_idle_s already in dashboard.yaml": confirmed (grep: data/dashboard.yaml `"serve_idle_s": 3600`). knowledge-keys.yaml is untouched (diff stat).
- Claim "token never logged": C1 stdout has no token, the on-disk page has no token, and no refusal body echoes one.
- Claim "script not proven in a browser": now proven (C2). In Chromium under the header policy, Refresh rebuilt the page without a restart. The click's effect is the positive control that the nonce script ran. No CSP log entry.
- Absolute-form `GET http://127.0.0.1:<port>/` with `Host: evil.test`: 200 (Go takes the URL host); no browser sends that form to an origin server, not a rebinding road.
- Negative "no other port parser, listener or CSP writer in factory/": grep of `65535|net.Listen|ConstantTimeCompare|EADDRINUSE|Content-Security-Policy` outside serve.go and tests found only page.go:799, the positive control.
- Cyrillic: 0 in the three files; the control string gave 5. CRLF: 0.
- Battery: magnitude, broken and limit rows are covered by TestServeVerb (`65535/65536`, `-1`, `+1`, word, bare `--port`). A link in the path is refused by local/store.go::ordinaryPath, the same reader as page(). Nesting, encoding and the redactor gap: n/a, serve adds no parser or redactor. Missed edge: F2's battery row.

## Trail

Read: briefs, hand-back, 1b N4/N5 and sections 1, 6; draft-b N5 rows; RULES.md whole; the diff; page.go 15-140, 785-830; cmd.go; rate_add.go 110-120; local/caller.go::LaunchField; local/store.go 150-330; cmd/factory/project.go 24, 165-200.

DoD rerun:
```
ok  factory/tools/dashboard 1.023s
ok  factory/cmd/factory     0.686s
gofmt -l: (empty)
cognitive: 2 findings   (both lines are "gocognit: warning: some packages have type errors", no function named)
go-crap: 0 findings; dead: 0 findings; errcheck: 0 findings; staticcheck: 0 findings
```
CI: the branch has no remote and no run (`gh run list --branch w/t-10689LOQ`: empty). The ratchets are unread, owed to CI.

C1, adversarial requests on a real listen (port 0, raw TCP, go test `-overlay` from the scratch folder, nothing written in the tree). Host forms 403 "refused: host"; Origin forms 403 "refused: origin"; token forms 403 "refused: token"; foreign preflight 403, same-origin preflight 404 with no `Access-Control-Allow-Origin`; `GET /refresh`, `/../x`, `/%2e%2e/x`, `//x`, `/?a=1`, HEAD 404; page still OLD after them; valid refresh 200 "built", page changed; exit `<nil>`, "serve stopped, idle for 900ms".

C2, Chromium 1194 headless over CDP:
```
served: OLD shown true button true
after click: OLD shown false note ""
snapshot as file: line shown false button present false
no console/CSP log entries
```
Every server stopped by idle exit; no Chromium left (pgrep empty).

Probes (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10689LOQ --target factory/tools/dashboard/serve.go --package tools/dashboard`). `git status --porcelain` was empty before each probe, and each control run passed:
1. `timer.Reset(idle)` removed, test TestServeListen: control PASS, mutant PASS, `outcome: survived` (F4).
2. `if errors.Is(err, fs.ErrNotExist)` changed to `if false && ...`, test TestServeListen: mutant PASS, `outcome: survived` (F4).
3. `if q.Header.Get("Origin") == ""` changed to `if false`, test TestServeRefusals/post_without_origin: "200, 1 builds; want 403, 0", `outcome: killed`.

Tree clean after all probes.
