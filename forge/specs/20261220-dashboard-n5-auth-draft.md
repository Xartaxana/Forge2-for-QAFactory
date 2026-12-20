# Draft t-10696LOQ: dashboard N5 serve access rule, builder round 3 of t-10689LOQ (L-430PKP)

designer: forge/specs/20261220-dashboard-n5-auth-draft.md
status: draft for Lead acceptance; base w/t-10689LOQ at 974e38cd (read only); given: verdicts t-10692LOQ (`forge/specs/reviews/20261220-t-10689LOQ-dashboard-serve-review.md`) and t-10695LOQ (`forge/specs/reviews/20261220-t-10689LOQ-dashboard-serve-rereview.md`), the round 2 brief, 1b N5 (`forge/specs/20261213-dashboard-cost-capture-spec.md`), `factory/RULES.md`.
manifest-skip: factory/data/dashboard.yaml -- unchanged: the `refresh` and `refresh_off` labels are read as they stand (critic t-10695LOQ: fit).
manifest-skip: cmd.go, dashboard_cli_test.go, rate_add.go -- unchanged: `Serve`'s signature and the launch refusal stay.
manifest-skip: forge/batteries.json -- not this node's owns; Q2.
non-goals (brief): N6, N4b, TLS, a listen address other than 127.0.0.1, F11c.

## 1. Frame

**Goal.** No money byte and no token reach any party but the browser tab she opened from the printed address. The carrier must hold against every threat both verdicts measured (brief `edges:`), and the snapshot file road must stay as it is.

**Why round 2 broke (N1, measured by C2 of t-10695LOQ).** A cookie is scoped by host, not by port. Her browser sends `dashboard_<port>` to every listener on 127.0.0.1, so any other local listener she visits gets the token. A carrier must be scoped per origin (scheme, host and port), and only browser storage and the page's own script are. Cookies and HTTP auth are not (section 2).

**Variety walk** (frame section 1 of 1b):
- axes 1, 2, 3, 4, 5, 6, 7, 8, 8', 9, 11, 12, 13: variety: none -- serve reads no command, surface, root, readiness, source, place form, harness, stand, stop or onboarding value. The place comes through `shownPlace` (unchanged).
- axis 10: held by key -- the shell's one line of text is the `refresh_off` label of `dashboard.yaml` `labels.en`, the same row and the same call as the page's (one helper, change S7). The refusal bodies stay Go text as in rounds 1-2 (critic t-10695LOQ: fit). narrows: none new.

**Invariants touched** (frame section 1, `factory/RULES.md`), each with the change check in the DoD:
- F7 money place / P18 (RULES Measurement and money): no money byte leaves the server without the token -> check: rows T1, T3 (the shell holds no page marker; `/page` without the header gets 403 and no page byte).
- P13 safety refusal (RULES Universality: "a safety refusal stays a refusal"): Host, Origin, header token, query -> check: rows T2-T6, T9, T10.
- AR-14 one writer (RULES One action: one artifact, one writer): serve writes nothing but through `page()`; the shell is never written to disk -> check: row T14 (GET / builds 0; a first `/page` builds once), and the existing grep of `page(` callers.
- RULES Refusals and doors: every token refusal names its door ("open the address dashboard serve printed") -> check: row T5 (body equal to the one constant).
- RULES One action ("a refusal's lines are built once"; "a fact with a reader function is read only through it"): one token text constant, one compare `refresher.same`, one off-line builder `text.offLine` -> check: DoD grep (one `ConstantTimeCompare`; `refresh_off` read at one site).
- RULES Continuity ("a producer and its readers change in one commit"): the printed address is produced by `refresher.listen` and read by `serve_test.go::listening` -> check: T7 in the same commit.
- RULES Writing factory code (standard library only; a regex proved in a test): `html.EscapeString` and `net/http` only; `cspMeta` keeps its proof (T13) -> check: builder report.
- RULES Changing the factory: the commit names these invariants, and the report walks the touched RULES headings (Refusals and doors, Text shown, One action, Measurement and money, Writing factory code, Universality, Continuity).

**Checks this node adds or alters: owner and class.** Every check is owned by data (code). Host: safety (P13), unchanged. Origin: safety, unchanged. Header token on `/page` and `/refresh`: safety (P13), altered (it replaces the cookie). Query refusal: safety, new. Idle restart only after every check passes: safety, altered (N2). The shell's static off line: presence, new.

**Direction of error.** The token check fails closed. Any doubt (no header, two values, a wrong length, a wrong byte) gets 403 with no page byte, no build and no idle restart. A false refusal costs her one re-open of the printed address. A false pass hands the money page to another party. Adversarial inputs: section 3, rows T1-T10 and the battery rows.

**project differs:** port -> `--port` (unchanged); place -> `work_root` through `shownPlace` (unchanged); browser -> any browser with `sessionStorage`, `fetch`, `DOMParser` and `history.replaceState` (all standard). A browser with scripts off sees the shell's static off line, whose door is the snapshot road. Address fixed to 127.0.0.1 -> the spec's non-goal, with `ssh -L` as the door; page look -> n/a, package-internal.
**free agent:** no worse -- a free agent has no refresh server. This adds 0 model tokens and no step to any agent. Harness: none read; the node works on a harness no package file names, because it reads none.

**Unknown of the brief, measured by reading** (whether a fetched page body can replace the shell under the page's own policy without a second script):
- `page.go::pageTemplate` holds no `<script>`, no `<img>`, `<link>` or other loaded resource, and no `style=` attribute. Its only inline item that needs a policy grant is one `<style>` element, and the header policy's `style-src 'unsafe-inline'` grants it. Its nav links are `#id` fragments.
- The template's `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'">` must not reach the shell. Under the HTML standard a CSP meta is applied when it is inserted into `head`. Adopting it would add `default-src 'none'` and block the refresh `fetch` (connect falls back to default-src). `serve.go::cspMeta` already strips it, and change S4 keeps that strip on `/page` (row T13).
- The shell's header policy sets no `require-trusted-types-for`. `DOMParser` and `document.replaceChild` are DOM calls, not loads, so the policy does not police them. Removing the shell's `<script>` element with the old `documentElement` does not stop its running closure, which binds the new button. So no second script is needed.
- Browser behaviour is `estimate, not verified` (no browser in this role's tools). The browser rows B1-B6 (section 3) are the critic's C2 confirmation. If B2 fails, that is a `defect_found` against this draft.

## 2. The carrier: options weighed, choice

| option | per-origin (port) | history / Referer / log | cross-site | cost | verdict |
|---|---|---|---|---|---|
| A. `#token=` fragment -> `sessionStorage` -> `X-Dashboard-Token` header on `fetch` (critic t-10695LOQ N1) | yes: storage is per origin | a fragment goes to no server, log or Referer; the script strips it with `replaceState` | a custom header forces a preflight, which is refused; a no-cors request cannot carry it | a shell, one script, a `/page` route | **chosen** |
| B. token in the path `/<token>/` | yes (no ambient carrier) | in the address bar, session history, every copy of the URL, Referer of any link | holds | smallest | rejected: the brief names URL and history as threats |
| C. HTTP Basic (a pasted password, or `user:token@` in the URL) | auth cache keyed by origin (estimate) | userinfo URLs are handled differently per browser (estimate) | an ambient credential goes with cross-site subresources | a dialog paste per run; unmeasured browser behaviour | rejected |
| D. any cookie (`__Host-`, `Strict`, a per-port name) | no: cookies ignore the port (N1, measured) | -- | -- | -- | rejected by measurement |
| E. keep round 2 and record N1 as an accepted residual | no | -- | -- | the owner's word with its carrier | not recommended: A closes it at a small cost |

A is the simplest option that is safe on every row. `localStorage` instead of `sessionStorage` would let a bare address work in a new tab, but it leaves a dead token in the profile after the run. It buys nothing, since the printed address works in any tab (small choice, closed). Residual of A: her browser profile's history store may keep the typed address with its fragment (estimate, same as any typed URL; the token dies with its server). This goes back as Q1.

## 3. Builder card -- round 3 of t-10689LOQ

**owns** (worktree `/home/user/wt/t-10689LOQ`, branch `w/t-10689LOQ`, one commit):
- `factory/tools/dashboard/serve.go`
- `factory/tools/dashboard/serve_test.go`
- `factory/tools/dashboard/page.go` (the `text.offLine` helper; the `shownPlace` comment, N5)
- `factory/tools/dashboard/page_test.go` (N3)

**Route table after the change** (`serve.go::refresher.ServeHTTP`, in this order):
1. On every response: `X-Content-Type-Options: nosniff`, `Cache-Control: no-store`, `Referrer-Policy: no-referrer` (new).
2. `Host` not in `r.hosts` -> 403 `refused: host` (unchanged).
3. `Origin` present and not `http://` + a host in `r.hosts` -> 403 `refused: origin` (unchanged).
4. A URL with a query (`q.URL.RawQuery != ""`) -> 404 (new: no carrier reads a query; supersedes N4).
5. `GET /` -> the shell: 200, no token check, no build, no `alive`.
6. `GET /page` -> the header token (step 8), else 403 `refusedToken`; then `alive`; then the page body.
7. `POST /refresh` -> no `Origin` gives 403 `refused: origin` (unchanged); then the header token, else 403 `refusedToken`; then `alive`; then `built()` (200 `built`, 409 busy, 500).
8. Header token: `v := q.Header.Values(tokenHeader)`; it passes only when `len(v) == 1 && r.same(v[0])`.
9. Anything else -> 404 (unchanged).

**Changes, file::symbol:**
- S1 `serve.go` (new consts): `tokenHeader = "X-Dashboard-Token"`; `refusedToken = "refused: token; open the address dashboard serve printed (a restarted server prints a new one)"`. These are the one text of both token refusals (F9 door kept, wording fixed: a reload alone no longer helps).
- S2 `serve.go::refresher`: drop the `cookie` field and its comment. Add `off string` (the shell's static line). The `alive` comment says "restarts only after a request passes every check (N2)".
- S3 `serve.go::serveOn`: gains `off string` and stores it. Drop the `cookie:` init. `serve.go::Serve` passes `text(c.Labels["en"]).offLine(s)` from the config it already loads.
- S4 `serve.go::refresher.root` is replaced by:
  - `refresher.shell(w)`, which sets `Content-Type: text/html; charset=utf-8` and the header policy `default-src 'none'; style-src 'unsafe-inline'; script-src 'nonce-<n>'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'` and writes `shell(nonce, r.off)`;
  - `refresher.pageBody(w)` (today's `refresher.page` minus the script injection): `cspMeta`-stripped bytes, `Content-Type: text/html; charset=utf-8`, policy `default-src 'none'; frame-ancestors 'none'`, the first build through `refresher.first` (F6 kept);
  - `refresher.token(q) bool` (step 8).
  `http.SetCookie`, `http.Redirect` and every cookie read go.
- S11 `serve.go::Serve`: when `--port` names a port other than 0, after the address line print the line of the reused-port edge (Q3 (a)). Test: T16 below.
- S5 `serve.go::script` is replaced by `shell(nonce, off string) string`, a pure function. It returns `<!doctype html><html lang="en"><head><meta charset="utf-8"></head><body><p id="refresh-note" class="note">` + `html.EscapeString(off)` + `</p><script nonce="..">..</script></body></html>`. The script, in order:
  - (a) If `location.hash` starts with `#token=`, store the rest in `sessionStorage` key `token` and call `history.replaceState(null,"","/")`.
  - (b) Read the token (empty if absent) and keep the note's text as `off`.
  - (c) Set `onhashchange`: a new `#token=` hash calls `location.reload()`. A plain `#view` hash from the page's nav is ignored.
  - (d) `fetch("/page",{headers:{"X-Dashboard-Token":t}})`. Not ok: write the response text into the note. Ok: parse it with `DOMParser`, then `document.replaceChild(document.adoptNode(d.documentElement), document.documentElement)`. Then take the new `refresh-note` and `refresh`: keep the note text, clear it, enable the button, and on click `fetch("/refresh",{method:"POST",headers:{..same..}})`. On ok `location.reload()`, else write the response text into the note; on a network failure write the kept note text back.
  - (e) A network failure of the first fetch writes `off` back into the shell's note.
- S6 `serve.go::refresher.listen`: prints `dashboard: serving http://<addr>/#token=<t> (stops after .. ; Ctrl-C ends it sooner)`. Its comment says the token is in the printed address's fragment, which never reaches a server.
- S7 `page.go`: new `func (t text) offLine(s local.Store) string { return t.f("refresh_off", s.RedactText(shownPlace(s))) }`; `Build` calls `b.t.offLine(s)` in place of its inline `b.t.f("refresh_off", ..)` (page bytes unchanged). N5: the `shownPlace` comment drops "it cannot call this one: outside this card's owns" and says `cmd.go::page` calls it.
- S8 (N2) `serve.go::refresher.ServeHTTP`: the `r.alive()` call after the Host check goes; `alive` is called only in steps 6 and 7 after the token passes.
- S9 (N3) `page_test.go::TestPageRefreshOff`: the table holds `content="default-src 'none'; style-src 'unsafe-inline'"` and the in-loop `if` goes.
- S10 `serve.go` file comment: the access rule in one line ("the token travels in the printed address's fragment, sessionStorage per origin and one request header; no cookie, no query; review t-10695LOQ N1").

**edges** (each -> its row):
- another local user with curl: `GET /` -> the shell, no money, no token; `GET /page` without the header -> 403, no page byte, no build (T3).
- a replayed `dashboard_<port>` cookie or a stolen round-2 address -> no access (T1, T2).
- another listener on any loopback port or address she visits: it gets no cookie, no Referer and no storage of this origin (T1, T6, B4). The same port reused across runs (measured, plan review t-10699LOQ P1): while another process holds her freed port, what it serves can leave origin state (an HTTP cache entry for `/`, a service worker) that answers her next run's `/#token=` address and sends the live token away; no header of hers prevents it, since in the cache variant her server is never asked. Ruled by Q3 (a): the default `--port 0` gives a fresh port each run; a fixed `--port N` prints a second line `serve: a fixed port reused on a host others share can be taken between runs; use --port 0 there` (S11).
- cross-site page: `<img>`/navigation to `/` -> shell only, `alive` 0 (T4); a no-cors POST cannot carry the header -> 403, `alive` 0 (T4); a CORS request with the header -> preflight `OPTIONS` with a foreign Origin -> 403, `alive` 0 (T4); a frame -> `frame-ancestors 'none'` on the shell (T6). A cross-site popup that clones the tab's session storage (estimate) can show her page in that popup. The opener reads nothing cross-origin and cannot send the header (named limit).
- rebinding name -> 403 host before any token is read, `alive` 0 (T10); the name's own origin holds no storage of hers.
- token in URL query -> 404, no Set-Cookie (T2); in history -> the fragment stripped at load (B1, B3; Q1 for the profile store); in Referer -> fragment never sent, `no-referrer` header (T6); in a log -> printed once, never echoed in a refusal (T7); in a cookie -> none set, ever (T1, T2).
- idle kept alive by refused traffic -> `alive` only after every check (T4 handler rows, T4b real listen).
- a second tab: the printed address works in any number of tabs (the token is not spent); a bare address in a new tab -> the note shows `refusedToken` (T8, B3).
- server restart with an old tab open: Refresh -> `refusedToken`; a reload -> `refusedToken` in the note; pasting the new address into that tab -> a hash change, a reload, the page (T5, B5).
- snapshot opened as a file: unchanged (no script, off line, disabled button) (T11, B6).
- scripts off in her browser -> the shell's static off line (T12).

**test** (strongest first; T1-T10 are rows of `TestServeRefusals` unless named; every handler row asserts code, builds, `alive` count and no `Set-Cookie`; `stood` counts `alive` under its mutex):
- test: T1 the N1 replay -- `GET /` with `Cookie: dashboard_7=tok`, no header -> 200 shell, body lacks the page marker and `tok`, builds 0, alive 0. Red on 974e38cd: 200 with the page.
- test: T2 query token -- `GET /?token=tok` -> 404, no `Set-Cookie`, no `Location`, builds 0, alive 0; also `GET /page?token=tok` with no header -> 404. Red on 974e38cd: 303 with `Set-Cookie`.
- test: T4 idle under cross-site traffic -- handler rows with the right Host: `POST /refresh` with `Origin: http://evil.test` -> 403, alive 0; `GET /` -> 200 shell, alive 0; `OPTIONS /page` with `Origin: http://evil.test` -> 403, alive 0; `POST /refresh` without Origin -> 403, alive 0. Accepted `GET /page` and `POST /refresh` -> alive 1 each. T4b `TestServeRefusedIdle` sends `POST /refresh` with the right Host and `Origin: http://evil.test` (replacing `Host: evil.test`). Red on 974e38cd: alive 1; server kept up (critic C1).
- test: T5 restart -- a refresher with token `tok` given header `old`: `GET /page` and `POST /refresh` (with own Origin) -> 403, body equal to `refusedToken`, builds 0. Red on 974e38cd: refresh body "refused: token; reload through ...".
- test: T3 other local user -- `GET /page` without the header on a world with no index.html -> 403 `refusedToken`, builds 0, index.html still absent. Red on 974e38cd: 404 (by route; the no-cookie `GET /` of 974e38cd also refused).
- test: T6 headers -- `GET /` and `GET /page` (with header): `Referrer-Policy: no-referrer` and `Cache-Control: no-store`; the shell's policy holds `frame-ancestors 'none'`, `base-uri 'none'`, `form-action 'none'`, `connect-src 'self'` and its nonce once (these four words move here from `TestServeDoor`, whose cookie and 303 half goes; the test keeps its name or is merged into T6, none of the four words is lost); both carry `Content-Type: text/html; charset=utf-8`. Red on 974e38cd: no `Referrer-Policy`.
- test: T16 reused-port line -- `serve --port <n>` with n not 0 prints the second line; `--port 0` and no `--port` do not. Red on 974e38cd: no such line.
- test: T7 log -- `listening` parses `serving (http://127.0.0.1:[0-9]+)/#token=([0-9a-f]{64}) `; stdout holds the token once. A row with header `zz-presented-zz` gets a body without that word. Red on 974e38cd: the address holds `/?token=`.
- test: T9 header battery on `GET /page` -> 403, builds 0, alive 0 for each case: absent, empty, the token one byte off, the token minus its last byte, the token plus one byte, the token upper-cased, two header values (both right; built with `Header.Add` in the row), and a 65,536-byte value. The exact token -> 200. Red on 974e38cd: route 404.
- test: T8 second tab -- two `GET /page` with the same header -> 200, 200; the token is not spent. Red on 974e38cd: route 404.
- test: T10 rebinding -- `GET /page` with the right header and Host `evil.test`, `LOCALHOST`, `localhost.` (each with port 7) -> 403 `refused: host`, alive 0. Not red on 974e38cd: the Host check stands there (kept rows, re-pointed).
- test: T13 `TestServePage` re-pointed -- `GET /page` with the header (token `q9z7k3`) -> the page's off line once, no `<script`, no `http-equiv`, no `q9z7k3`; builds 0 on a built world.
- test: T12 `TestServeShell` (new) -- `shell("N", "a<b&c")` holds `a&lt;b&amp;c` in `refresh-note`, exactly one `<script nonce="N">`, no `<table`. `GET /` through the handler: the header policy names the body's nonce.
- test: T14 `TestServeFirst` re-pointed -- `GET /` on a world with no index.html -> builds 0; two concurrent `GET /page` -> 200, 200, one build.
- test: T15 `TestServeListen` and `TestServeBusy` with the header in place of the cookie (no `cookiejar`); `TestServeListen` keeps "rebuilt" and "idle from the last request".
- test: T11 `TestPageRefreshOff` (N3 literal) -- the snapshot holds the off line, the disabled button and the whole meta policy. Not red on 974e38cd: held since F1.

Battery: magnitude -> T9 (empty, one byte off, 65,536 bytes; a value over Go's 1 MiB header cap is answered 431 by `net/http` before the handler: named, no row). Limit at and beyond -> T9 (64 chars passes; 63 and 65 refuse). Empty or absent -> T9. Broken -> T9 (truncated, doubled, wrong case). Encoding -> T12 (an `&` and a `<` in the place). A non-UTF-8 header byte -> 403 by the exact compare; no row: the compare is byte-wise. Nesting: n/a, no nested input is parsed (the fragment is one string). Link in path: n/a, no new path is read (`page()` through `local/store.go::ordinaryPath`, unchanged). Redactor gap: n/a, no redactor added (the `RedactText` calls are unchanged).

**Browser rows** (critic's C2, `scratch/t-10695LOQ-1/cdp.mjs` adapted; no builder row):
- B1: open the printed address -> page shown; `location.href` = base + `/`; `document.cookie` = `""`; button enabled.
- B2: click -> the numbers change; no CSP console entry (proves the swap and the bound button).
- B3: a second tab with the printed address -> page shown, href clean; a bare base in a third tab -> the note shows `refusedToken`.
- B4: the N1 scenario (a 127.0.0.2 page -> `127.0.0.1:<B>/land` -> `/again`) -> B's log holds no token in any line, header or cookie.
- B5: restart on the same `--port`: an old-tab click -> `refusedToken`; the new address pasted into that tab -> page shown.
- B6: the snapshot as a file -> line shown, button disabled, 0 scripts.

**DoD:** `cd /home/user/wt/t-10689LOQ/factory && go test -count=1 ./tools/dashboard/ ./cmd/factory/ 2>&1 | tail -3 && gofmt -l tools cmd && cd /home/user/wt/t-10689LOQ && for c in cognitive crap dead errcheck staticcheck; do python -B forge/tools/go_checks.py $c 2>&1 | grep -v 'type errors' | tail -3; done`. Grep checks with counts in the report:
- `SetCookie|Cookie\(|cookiejar` over `factory/` = 0; control: `ConstantTimeCompare` = 1 (serve.go).
- `"refresh_off"` reads in `factory/tools` = 1 (`text.offLine`).
- `refused: token` literals = 1 (`refusedToken`).
The commit carries `axes: not a mechanism (a server's access rule; no table, key or reader of project data)` and `tier: builder`, and names the invariants of section 1. The hand-back carries a line per N1-N5 (fixed: <where>), the RULES walk, `project differs:`, `free agent:`, `similar:` and `friction:`.

**siblings** (Fix the class): `serve.go::refresher` (root -> shell/pageBody, refresh, alive), `page.go::pageTemplate` (the static note and button: unchanged, read by the shell script by id), `serve_test.go`. There is no other listener, token compare or cookie writer in `factory/` (critic t-10692LOQ grep of `net.Listen|ConstantTimeCompare|...` and t-10695LOQ grep of `SetCookie|SameSite|ConstantTimeCompare`, positive controls in serve.go).

## 4. Readers

The brief attached no readers list. Searched here (Grep, worktree 974e38cd, case-insensitive):
- `factory/tools/dashboard/serve.go`: readers of `refresher|serveOn|cspMeta|errBusy` outside `serve*.go` in `factory/` = 0. `cmd.go` calls `Serve` (signature unchanged) -> unchanged.
- `factory/tools/dashboard/serve_test.go`: no reader -> changes in this card.
- `factory/tools/dashboard/page.go`: `cmd.go::page` calls `shownPlace` -> unchanged. `serve.go` will call `text.offLine` -> changes in this card. The `Build` output is byte-equal (T11, existing page rows).
- `factory/tools/dashboard/page_test.go`: no reader -> changes in this card.
- `factory/data/dashboard.yaml` (read, not changed): `page.go::loadConfig` -> unchanged; the `refresh_off` sentence ("open the printed address there") stays true.
- records: 1b N5 "a per-run random token in its button" (`forge/specs/20261213-dashboard-cost-capture-spec.md`) and draft-b N5 ("1b N5 verbatim") describe the round 1 carrier. Records are not changed by a builder; the Lead's acceptance note names this draft as the carrier for N5 -> unchanged.

Blind spots (critic readers-search line), Grep over `READER_ROOTS` less `RECORDS`:
- pattern `dashboard_[0-9<]|X-Dashboard-Token|refresh-note|/\?token=|#token=|sessionStorage` over `factory/ .claude/ measure/tools/ .github/ forge/tools/ forge/*.md`: 26 hits in 4 files, all owns (page.go 1, page_test.go 1, serve.go 3, serve_test.go 21). The same pattern over `forge/` less `specs/`: 0; control `dashboard` with the same glob: 354 hits. `CLAUDE.md`: 0 (no control needed: the word `dashboard` is absent too, read).
- transitive readers: `cmd/factory/main.go` -> `dashboard.Run` -> `Serve`: signature and stdout line count unchanged; the printed line's address form changes, and its only parser is `serve_test.go::listening` (owns).
- a built name: `"dashboard_" + port`: `"dashboard_"` hits only in serve.go and serve_test.go (15 hits with `\?token=|X-Refresh-Token|cookiejar`).
- a pinned value the plan changes: the printed `/?token=` form, pinned in `serve_test.go::listening` (owns); 2 hits in serve.go, 13 in serve_test.go for the combined pattern.
- short stem: `token` is a common word and owes nothing.
- prose out of scope: the 1b and draft-b N5 lines (records, above).
- stale base: `base 974e38cd is origin/main: no` (the branch has no remote, critic t-10695LOQ `gh run list` empty; environment check is outside this role's tools -- a tier with Bash is needed).

## 5. Forks (questions to the Lead)

- Q1 history residual. Under A the fragment is stripped from the tab's session history at load. The browser profile's own history store may still keep the typed address with `#token=` (estimate, not verified, same as round 2's `?token=`). Options:
  - (a) accept: the store is in her profile, unreadable by other users, and the token dies with its server. Cost 0. Recommended.
  - (b) the printed address carries no token. The shell shows a field and she pastes the token. Cost: a second paste every run and about 10 lines more script.
  - (c) the owner's word on the residual.
- Q2 battery rows, `forge/batteries.json` (the Lead's file, outside these owns). Add the two rows both verdicts proposed: `local server: a second local user or process on loopback (127.0.0.1 is not per-user)` and `local server: a cookie on 127.0.0.1 reaches every port (cookies ignore the port)`. Recommended: yes, in the Lead's acceptance round.

**Small choices closed by the designer:** `sessionStorage` over `localStorage` (no dead token kept on disk). Route `/page` rather than one path with two bodies. A query gives 404 (no carrier reads a query, N4 superseded). The header name `X-Dashboard-Token`. `DOMParser` + `replaceChild` over `document.write`. Refresh success reloads the tab (the shell re-reads storage; one road). The shell's off line comes from the label through one helper. `/page` gets a static policy `default-src 'none'; frame-ancestors 'none'`. 409 busy is kept (F11a).

**Brief contradictions noticed:**
- (1) "a test row per threat, each failing on 974e38cd": the rebinding (T10) and snapshot-as-file (T11) threats are held at 974e38cd. Their rows stay but cannot be red-before; their kill is a mutant (critic probe).
- (2) `owns:` in the brief is empty; section 3 proposes the four files.
- (3) the `unknowns:` line has no measuring form. Measured by reading (section 1), and the browser part is left to B2.

## 6. Trail

Read: the brief whole; verdicts t-10692LOQ and t-10695LOQ whole; the round 2 brief whole; 1b section 1 Frame and N5; `factory/RULES.md` whole; `serve.go` whole; `serve_test.go` (stood, hit, TestServeRefusals head, TestServePage, TestServeBusy, TestServeFirst, TestServeListen, TestServeRefusedIdle); `page.go` (config, loadConfig, text.f, Build, shownPlace, pageTemplate); `page_test.go::TestPageRefreshOff`; `forge/tools/dispatch.py::READER_ROOTS`, `RECORDS`; `.claude/agents/critic.md` readers-search line; draft-b N5 (grep).
Facts added here, measured by Grep (worktree, -i): readers counts in section 4; `refresh` labels at `dashboard.yaml` `labels.en`; no `<script`, `<img`, `<link`, `style="` in `page.go` (Grep 0; control `<style|<meta` = 4: charset, viewport, CSP, style).
Not measured (no shell): byte count and `refs.py check` -- `wc -c forge/specs/20261220-dashboard-n5-auth-draft.md && python -B forge/tools/refs.py check | tail -1` for the Lead.

## 7. Lead's ruling 20.12.2026

Decided by the Lead, until the owner's word (reversible): Q3 (a) after plan review t-10699LOQ P1 (fresh port by default, a printed line for a fixed port; the battery row `local server: a port reused across runs lets its interim holder keep origin state (HTTP cache, service worker) that reads the next run's address` joins the two of Q2); P2, P3 applied by the Lead; Q1 (a), the profile history residual accepted (her profile, the token dies with its server); Q2 yes, the two battery rows go into forge/batteries.json in the Lead's landing round. This draft replaces the N5 access lines of spec 1b and draft-b (round-1 token in the button, round-2 cookie). Plan critic before the build.
