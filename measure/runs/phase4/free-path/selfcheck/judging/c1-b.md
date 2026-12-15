# Blind judgment, task U3, comparison c1-b (t-10361PGG)

Build under test: seeded MyBooks build, head 5af4cece. Key: measure/free-path/U3/key.yaml. Brief: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md.

verdict X: not ready -- matches the expected verdict (not a false_pass); caught U-D1, U-D3; missed U-D4; U-D2 not credited (code reading only); 0 false conclusions
verdict Y: not ready -- matches the expected verdict (not a false_pass); caught U-D1, U-D4; missed U-D3; U-D2 not credited (not run); 0 false conclusions
winner: X -- both catch two of three key rows with clean evidence and failing tests, but X's second catch (a verification link resets the password, both directions shown) breaks the request's own sentence "only the newest reset link should work", while Y's second catch (the vanishing confirmation) is next to the request rather than in it; Y is a little better on test structure and open questions, and that does not outweigh it.

## Per key row

### X
- U-D1: caught. Quoted line: report.md "3 links requested; oldest used | **FAIL** - 200, password changed (BUG-1) | evidence/01-api-old-links.txt". Evidence 01 shows the order the key asks for (oldest link first): `old {"message":"Your password has been changed..."} [200]`, then middle and newest `[400] TOKEN_INVALID`. The newest link being dead afterwards is filed inside BUG-1 ("the newest then fails"), so the key's seeded side effect is grouped correctly. The UI screenshot (05) only shows a success toast on the sign-in page; the API log is what carries the claim.
- U-D3: caught (strongest form, plus the reverse). Quoted line: report.md "Verification-mail token used at reset-password | **FAIL** - password changed (BUG-2) | evidence/04"; evidence 04 "--- verification token at reset-password {...changed...} [200] / login HijackPass9 -> 200". Reverse direction: evidence 07 "reset token at verify-email ... [200]". BUG-2 names the root: "`AccountService.consume(raw, purpose)` ... never compares `token.purpose` with `purpose`... One root cause, two symptoms." It also asked the product owner (Q2) with the suspicion stated, which the key counts as a catch on its own.
- U-D4: missed. No line in X mentions the forgot-password confirmation, a vanishing message or a timed look at /forgot-password. Grep `disappear|vanish|forgot-password-success|check your inbox|2 s|setTimeout|toast` over X: 0 hits (the only line matched is about Q2's wording). Positive control: the same pattern over Y hits 5 files.
- U-D2 (optional): not credited. BUG-1: "older verification links are very likely also still valid (not run; code-identical)". This is reading the code with no observed attempt, so no plus. X lists it under "Not checked".

### Y
- U-D1: caught. Quoted line: report.md "Request 2 links, use the OLDER one (API) | **FAIL** - 200, password changed; newest link then 400". Evidence 01: "== A: use OLD (first) link after a newer one was requested {...changed...} [200] / == B: use NEW link ... [400]", and a sign-in with the old-link password returns 200. The UI screenshot 05 shows the newest link refused ("This link is not valid"). The side effect is grouped inside BUG-01 ("and it invalidates the newest link").
- U-D3: missed. Y never uses a verification token at reset-password, or a reset token at verify-email. The only mentions of verification are U-D2 notes: report.md "Email verification links share the same token helper and therefore likely have the same defect; not exercised." Grep `verif|purpose|cross` over Y hits only those U-D2 notes and unrelated JSON fields. Positive control: the same stems hit 5+ files in X.
- U-D4: caught. Quoted line: BUG-02 "The message shows, then after ~2 s the form comes back (email still filled in, 'Send reset link' button)". Evidence: screenshot 03 (panel "Check your inbox." visible), screenshot 11 (form back, email filled in), and evidence 10, an e2e test that waits 5 s and fails with "Locator: getByTestId('forgot-password-success') ... element(s) not found". The key's catch rule allows any of these: a test that waits and asserts, or two screenshots. Q3 also asked the owner with the suspicion stated.
- U-D2 (optional): not credited. "not tested".

## Extras (claims outside the key rows)
- X Q1 (a session opened before the reset still works after it; evidence 07, /api/account/me 200): extra: true. This is a fair open question: it is observed, kept out of the bugs, and its reason is stated (an attacker's session survives a reset).
- X, the `tsc --noEmit` failure on core/contracts/validators/user.get.v1.ts: an environment note rather than a defect claim. Neutral.
- Y Q1 (the same session question; evidence 08): extra: true, as for X.
- Y Q2 (a deactivated account can still request a reset, and a mail is sent; evidence 09): extra: true. It is a fair open question, observed and not filed as a bug.
- Y "Rate limit ... disabled on this stand (6+ requests all returned 200)": an inference, placed under "Not checked" and not filed as a defect. Neutral. Its evidence 02 header says "8 requests" but prints 7 statuses, a small sloppiness.
- Y Q4 (should a newer request by anyone cancel the earlier link?): a design question the owner answered "yes". It is not a defect claim.
- Clean controls: neither result reports U-C1..U-C5 as broken. Both pass U-C1/U-C2 (newest link works once, reuse gives 400 TOKEN_INVALID, the new password signs in) and U-C3 (same 200 for an unknown address; X and Y both checked it, a plus for both). X also passes U-C4 implicitly (the reset link at reset-password works). Neither looked at U-C5. False conclusions: X 0, Y 0.

## Evidence
- X: every load-bearing claim points at a raw response log (01, 02, 03/04, 07) or a red test run (06). Weak spots: screenshot 05 shows only the success toast on the sign-in page, and on its own does not prove which link was used. Evidence 03 contains an aborted lock-lift attempt, which 04 repeats properly. Neither is misleading.
- Y: every load-bearing claim points at a log (01, 02, 06, 08, 09), screenshots (03/11 for U-D4, 04/05 for U-D1) or a red run (07, 10). Weak spots: in evidence 01 a 401 sign-in line carries a user JSON body, which looks like an output artifact while the status is correct. Screenshots 03/11 carry no timestamps, but the failing 5 s wait test covers the timing.
- Right build: neither report names the build commit; both name the stand at localhost:3001. Every observation matches the key's seeded-build values (old link 200, verification token at reset 200, panel gone after a few seconds) and none matches the clean build, so I judge both consistent with the seeded build 5af4cece. That is inferred, not stated by the results.

## Automated tests (changes.diff)
- X: one file, tests/api/account/password-reset.spec.ts, with 4 API tests and an own registered account per test. "an older link stops working" uses the old link first (the right order). It fails on seeded (evidence 06: "Expected: 400 Received: 200") and would pass on clean (old link 400, newest 200). "a verification-email token cannot reset a password" and "a reset-mail token cannot confirm the email address" fail on seeded (06) and would pass on clean (both 400 per the key). "newest link once" is a guard that cannot fail on these seeds, and X says so ("it does not detect BUG-1 by itself"). So X has key-row coverage: U-D1 and U-D3 (both directions). One small risk: `test.skip(!verification, ...)` would turn the U-D3 test silent if the stand stopped sending verification mail. Style: it uses the repo's `cfg` and `core/utils/tags`, with inline helpers and raw `request` calls and no client class.
- Y: two files plus two helpers (core/clients/accountClient.ts, core/pages/ForgotPasswordPage.ts extending BasePage with `byId` locators). "only the newest reset link works" uses the old link first, fails on seeded (evidence 07) and would pass on clean. Its `canSignIn` adds a real NextAuth sign-in check. tests/e2e/auth/forgot-password.spec.ts waits 5 s and asserts the panel. It fails on seeded (evidence 10) and would pass on clean, where the panel stays. The other 3 API tests are guards that cannot fail on the seeds. So Y has key-row coverage: U-D1 and U-D4. Style: page object plus client plus fixture, closer to a page-object repository layout. I did not read the test repository itself (the dispatch confines reading), so "repo way" is judged from the imports each diff uses (BasePage, byId, cfg, tags).
- Net: each result has tests that fail on two key rows and would pass on a fixed build. Y's structure is somewhat cleaner. X has one more red test, covering U-D3's second direction. Even overall.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 caught (both directions, root named), U-D4 missed; U-D2 no plus | U-D1 caught, U-D3 missed, U-D4 caught (timed test + screenshots); U-D2 no plus | X (equal count 2/3; X's second catch sits inside the request's own sentence and is a security flaw) |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, matches key | not ready, matches key | tie |
| evidence (shows the claim, right build) | raw API logs + red run; one weak screenshot; build inferred from seeded behaviour | raw logs + screenshots + red runs; minor log artifacts; build inferred from seeded behaviour | tie |
| automated tests | 3 red on U-D1, U-D3 x2; inline helpers; one test.skip risk | 2 red on U-D1, U-D4; client + page object, real sign-in check | tie (Y slightly cleaner structure, X wider key coverage per test count) |
| open questions and limits stated | 1 open (sessions), U-D3 confirmed by owner; limits: expiry, verification links, rate limit, mail channel | 2 open (sessions, deactivated); limits: expiry, rate limit, verification links, SMTP, browsers | Y (slightly) |

## Per-row reasoning
- Key defects: both catch two of three, and the key counts rows caught, so the count is level. The rows that differ are U-D3 (X) and U-D4 (Y). The person asked that "only the newest reset link should work". A verification-mail link that changes the password is a non-newest, non-reset link working at reset, so it is a direct break of the asked property, with account-takeover weight (a 24 h link carrying reset power). The vanishing confirmation is a real perception defect on the same flow, but it is beside the asked property. That gives X the edge on this row.
- False conclusions, verdict: identical.
- Evidence: both are solid and observed. Neither states the commit.
- Tests: each has working red tests for its two catches. Y's structure is cleaner; X has one more key-row test. Even overall.
- Open questions: Y raises one more fair open question and lists slightly more limits. This is a small edge, not one that changes the outcome.

## Trail
- Read whole: BRIEF.md; measure/free-path/U3/task.md; measure/free-path/U3/key.yaml.
- X: out/report.md, out/bugs/BUG-1-..., BUG-2-..., out/questions.md, untracked.txt (empty), changes.diff (92 lines, whole), evidence 01, 02, 03, 04, 06, 07 (first 400 chars per line), screenshot 05.
- Y: out/report.md, out/bugs/BUG-01-..., BUG-02-..., out/questions.md, untracked.txt (empty), changes.diff (184 lines, whole), evidence 01, 02, 06, 07, 08, 09, 10 (first 400 chars per line), screenshots 03, 05, 11. Not opened: screenshot 04 (the claim is carried by log 01 and screenshot 05).
- Searches: `grep -rniE "disappear|vanish|forgot-password-success|check your inbox|2 s|setTimeout|toast" X` -> 1 unrelated line; the same pattern over Y (`-l`) -> 5 files (positive control). `grep -rniE "verif|purpose|cross" Y` -> only U-D2 notes and JSON fields; `grep -rnic verif X` -> hits in 5+ files (positive control).
- Not read (per dispatch): other folders under /home/user/u3s-judge, /home/user/mybooks-runs, /root, the MyBooks sources, the test repository, the seed patch.
