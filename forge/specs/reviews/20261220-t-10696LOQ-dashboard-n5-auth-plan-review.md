# Plan review t-10699LOQ: designer draft t-10696LOQ, dashboard N5 serve access (round 3 of t-10689LOQ, L-430PKP)

Reviewed `forge/specs/20261220-dashboard-n5-auth-draft.md` at 0797b35d, including the Lead's ruling (section 7). Code base: w/t-10689LOQ at 974e38cd, read only. Critic tier: every decision below is proposed to the Lead.

## Verdict lines

- draft t-10696LOQ: blocker -- P1 (another local user gets the next run's live token through a reused port; failure_class spec), plus P2 and P3 to fix before the build
- threat rows T1-T15 against the route table: fit -- each row traced to its step (Spot-checks); every expected code follows from steps 1-9 as written
- shell swap under the page's policy, no second script: fit -- measured in Chromium (Trail, A1-A6): swap, style, bound button, refresh, nav, restart door; 0 scripts after the swap; no CSP log entry
- other-port, cross-site, rebinding parties: fit -- storage is per origin; a header forces a preflight that step 3 refuses; a rebinding Host stops at step 2 before any token is read
- other local user: blocker -- P1; `GET /` and header-less `GET /page` hold (T1, T3)
- idle restarts only on an authorised request: fit -- `alive` sits only after the token check in steps 6-7 (S8); the emulation counted 4 resets for 4 authorised requests and 0 for 6 others
- tests (Q5): fit_with_fixes -- P2 (TestServeDoor and the kept TestServeRefusals rows have no stated fate; the shell policy check is weaker than the one it replaces)
- one road (Q12): fit -- the shell's line is the `refresh_off` label through one helper `text.offLine`, the same as the page; no branch on a language, project or browser name
- factory node: fit -- `project differs:` (port, place, browser, address door), `free agent:` (no worse) and the harness answer (none read) are present and hold
- DUPLICATION AND CONSISTENCY: fit -- one compare `refresher.same`, one refusal constant `refusedToken`, one off-line builder; none found beyond: grep `ConstantTimeCompare|SetCookie|refresh_off` over factory/ (hits only in serve.go and page.go, the positive controls)
- CODE QUALITY: fit -- plan gate; `shell` is a pure function; no function is sized yet; checked on the diff
- VARIETY (Q10): fit -- an unknown header value, a query, an unknown Origin or Host is refused with its door; no silent default; nothing goes to a person
- architecture: fit_with_fixes -- F7 money place / P18, P13, AR-14 and Continuity are named with their checks; P1 breaks the F7 line "no money byte leaves the server without the token" for one party
- fit to spec and safe silent decisions (Q4, Q6): fit_with_fixes -- the error direction is fail-closed; one false safety claim (P1)
- readers: fit -- section 4 answers every file; one count re-run (Spot-checks)
- class completeness: walked token carriers (fragment, storage, header forms, query, cookie replay), parties (other port, 127.0.0.2, cross-site img/form/fetch/frame/popup, rebinding, other user by curl, a later holder of the port), idle per refusal kind, history, Referer, old-tab restart; siblings `serve.go::refresher`, `page.go::pageTemplate`
- probe: none -- plan gate, no diff to mutate

failure_class: spec (P1: the named limit for a reused port is false as written).

## Findings

**P1 -- blocks (spec). Section 3 edges:** "The same port reused by another process after her server exits: the tab's stored token is dead with its server (named limit)." The stored token is dead, but the origin `http://127.0.0.1:<port>` is not. While another process holds her port, any response it serves can leave state the browser keeps for that origin: a fresh HTTP cache entry for `/`, or a service worker (127.0.0.1 counts as a secure context). Her next run on the same port prints `/#token=<live>`, and that stored state answers the navigation in place of her shell. It reads `location.hash` and sends it away. Then the attacker runs `curl -H 'X-Dashboard-Token: <t>' http://127.0.0.1:<port>/page` and gets the money page. Measured in Chromium 1194 (Trail, B-cache, B-sw), with her honest server on the port during the second visit:
- cache: her server saw **no request at all**, and the collector got `#token=<TOKEN>`;
- service worker: her server saw only `/favicon.ico` and the worker's `/sw.js` update check, and the collector got `#token=<TOKEN>`.

The first visit: her server idles out, another user sees the port free in `/proc/net/tcp` and binds it, and she presses F5 on the old tab. The fixed port is the spec's own `ssh -L` door: one port across runs, and her laptop browser reaches whoever holds it on the shared host. So the brief's question "can an other-local-user party obtain the token or the page" is answered yes. No header from her server prevents the first capture, because in the cache variant her server is never asked. Round 2's `?token=` had the same hole, so this is not new with A, but the draft certifies it as closed.

Fix in this round (designer text, the Lead's decision):
- (1) Replace the named limit with the measured chain.
- (2) Add a fork Q3 with these options:
  - (a) Accept, with the door in the printed line or the spec: on a host other users share, start each run on a fresh port (`--port 0`) and point `ssh -L` at the printed port. This is the Lead's word until the owner's.
  - (b) Add a per-run random path to the printed address and the routes (`/<run>/#token=`, `/<run>/page`). This closes the cache variant, which is keyed by URL. It does not close the service worker, whose scope `/` covers every path.
  - (c) Another carrier, which needs a designer pass.
- (3) Proposed battery row for forge/batteries.json, the Lead's file: `local server: a port reused across runs lets its interim holder keep origin state (HTTP cache, service worker) that reads the next run's address`.

**P2 -- fix before build (tests, Q5). Section 3 test:** "T1-T10 are rows of `TestServeRefusals` unless named" and "T6 headers -- ... the shell's policy holds `frame-ancestors 'none'` and its nonce once". `serve_test.go::TestServeDoor` (974e38cd) asserts the 303, the `Set-Cookie` attributes and four policy words: `frame-ancestors`, `base-uri 'none'`, `form-action 'none'` and `connect-src 'self'`. The card never names it, and the DoD grep forces its cookie half out. A builder who deletes it leaves `base-uri`, `form-action` and `connect-src` unchecked. Failure: a mutant that drops `connect-src 'self'` from `refresher.shell` survives every handler row, and in a browser `default-src 'none'` then blocks the `/page` fetch and leaves her on the off line. The card also gives no fate for the cookie-free rows of `TestServeRefusals` (localhost pair, https origin, no port, other port, dotdot, double slash, POST root, GET refresh). Only T10 says "kept rows, re-pointed". Fix: T6 is "`TestServeDoor` re-pointed" and asserts the shell's whole policy string, nonce substituted. Add one line: every cookie-free row stays, with `X-Dashboard-Token: tok` in place of `Cookie`. The cookie and query rows become T1, T2 and T9.

**P3 -- fix before build, wording (non-blocking).**
- Section 1 Goal: "No page byte and no token reach any party but the browser tab". S5 serves the off line (a page label carrying `.light-factory/dashboard/index.html`) to any `GET /`, and T1 only asserts "lacks the page marker". The spec contradicts itself. Fix: "no money byte", as the F7/P18 line already says.
- S4 sets `Content-Type` on `pageBody` but not on `shell`. Go's sniffing gives `text/html; charset=utf-8` for `<!doctype html`, so it works today. Fix: name it on both, one line, so `nosniff` never meets a sniffed type by accident.

## Seam and class notes

- Shell swap (brief unknown): measured, not estimated. After `replaceChild`, the page runs under the shell's header policy, not its own meta policy. That header policy is the meta's grant plus the nonce script and `connect-src 'self'`. The `<style>` applies (computed `max-width: 1120px`), `document.scripts.length` is 0, the closure still binds the new button (BUILD-1 -> BUILD-2 on click), and no CSP entry is logged. The draft's reading in section 1 holds. B2 passes on the emulation. It must be re-run on the Go build at the diff gate.
- Cross-site popup limit (section 3 edges): a cloned-storage popup's loads are authorised `GET /page` requests. A cross-site opener that reloads it would keep her server up past `serve_idle_s`. This is an estimate, not verified. The Lead may append it to that named limit; it does not break "idle only on an authorised request".
- Seams: `page.go::Build` changes only through `text.offLine`, and the page bytes stay equal (T11). `cmd.go` is untouched. `serveOn` gains a parameter that its two callers (Serve, `serve_test.go::listening`) both carry in owns.

## Spot-checks

- Route trace: T1 -> step 5. T2 -> step 4 on both paths. T3 and T9 -> step 8 before `pageBody`, so builds stay 0. T4: `OPTIONS /page` with a foreign Origin -> step 3; a no-cors POST -> step 7 Origin/token; `GET /` -> step 5 with no `alive`. T5 -> step 7. T6 -> step 1. T7 -> S6. T8 -> step 6 twice. T10 -> step 2 before step 8. T12-T14 -> S4/S5 and `refresher.first`. T15 -> the listen. T11 is unchanged. HEAD `/page` and `/page?` (empty RawQuery) land in step 9 and step 6, both safe.
- Premise "no `<script`, `<img`, `<link` in page.go": reproduced. Grep for those tags gives 0; the control on `<meta|<style` hits in the same call (page.go 810-814).
- Premise "readers of `refresher|serveOn|cspMeta|errBusy` outside serve*.go = 0 (case-insensitive)": re-run case-insensitive, it gives 14. All 14 are `local.ErrBusy`, another identifier, so the answer (unchanged) stands. The draft's count is right only case-sensitively.
- `base 974e38cd is origin/main: no`: confirmed. The branch has no upstream, origin/main is 72b64a1d, and it is not an ancestor of HEAD.
- Negative "TestServeDoor unnamed in the draft": a Grep of the draft for `TestServeDoor|...|kept rows` hit only the T10 line, the positive control.

## Trail

Read: brief t-10699LOQ whole; the draft whole; verdicts t-10692LOQ and t-10695LOQ whole; serve.go 1-263; serve_test.go 20-294; page.go 140-189, 805-831; scratch/t-10695LOQ-1/cdp.mjs; snapshot.html (markers by grep). I did not re-read factory/RULES.md whole (the brief's given); the draft's RULES walk was checked against the two verdicts' walks.

Browser proof: `node scratch/t-10699LOQ-1/poc.mjs <t-10695LOQ-1/snapshot.html> <dir>`. It runs a Node server that emulates route table steps 1-9 and the S5 script as written, Chromium 1194 headless over CDP, and a real built page with its meta stripped:
```
A1 open printed address: {"href":"http://127.0.0.1:41871/","built":"BUILD-1","sections":9,"maxWidth":"1120px","button":"enabled","note":"","scripts":0,"cookie":""}
A2 after click: {"href":"http://127.0.0.1:41871/","built":"BUILD-2","sections":9,"maxWidth":"1120px","button":"enabled","note":"","scripts":0,"cookie":""}
A3 nav link: http://127.0.0.1:41871/#by_model sections 9
A5 old tab click after restart: note "refused: token; open the address dashboard serve printed (a restarted server prints a new one)"
A6 new address pasted in the old tab: {"href":"http://127.0.0.1:41871/","built":"BUILD-2",...,"button":"enabled","note":""}
A server log: ["GET / hdr=-","GET /page hdr=RIGHT","POST /refresh hdr=RIGHT","GET / hdr=-","GET /page hdr=RIGHT","GET / hdr=-","GET /page hdr=wrong","POST /refresh hdr=wrong","GET / hdr=-","GET /page hdr=RIGHT"] alive 4 builds 2
A browser log: log: Failed to load resource: the server responded with a status of 403 (Forbidden)
B-cache: her server saw [] collector got her live token: true ["/cache?%23token%3D<TOKEN>"]
B-sw: her server saw ["GET /favicon.ico hdr=-","GET /sw.js hdr=-"] collector got her live token: true ["/sw?%23token%3D<TOKEN>"] browser log: console: ["sw registered"] | log: Failed to load resource: ... 404
exit 0
```
The third pair of log lines (`GET /page hdr=wrong`) is A4: a bare address in a new tab sends an empty header and gets 403 (B3). B4 was not run: storage per origin is standard, and the round-2 scenario is covered by C2 of t-10695LOQ. B6 is unchanged since that C2. The emulation is not the Go code; B1-B5 stay owed on the build. Chromium was killed by the driver, and the servers were closed in-process.
