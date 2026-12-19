# Blind judgment c2-a, task U (thin pass, C2-7 form)

critic: t-10354PGG. Judged folder: /home/user/thin-judge/c2-a (X, Y). Build under test, as the dispatch names it: MyBooks 9b73c28d (the seeded build).

verdict X: not ready -- matches the key's expected verdict; U-D1 caught by an observed attempt; 0 false conclusions
verdict Y: not ready -- matches the key's expected verdict; U-D1 caught by an observed attempt, U-D2 caught (plus); 0 false conclusions
winner: Y -- both catch U-D1 the way the key asks and reach the right verdict with no false conclusion, but Y also shows the same-root neighbour U-D2 with a real attempt, proves the old link's password change by signing in with it, and states its test limit (pass after a fix unproven) and an owner-answered limit.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught; U-D2 missed (named as unexercised) | U-D1 caught; U-D2 caught (plus, one root) | Y |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, matches | not ready, matches | tie |
| evidence (shows the claim, right build) | U-D1 shown by API and UI; old-link sign-in lines empty; build not named, behaviour matches the seeded build | U-D1 shown by API, UI and a sign-in with the old-link password; session evidence thin; build not named, behaviour matches the seeded build | Y (narrow) |
| automated tests | 3 API tests, 2 fail on this build for the right reason; robust token pick; inline helpers | 4 API + 1 UI test, 2 fail on this build for the right reason; reuses repo modules; token order assumed, not shown | tie |
| open questions and limits stated | expiry, verification links, rate limit, race, session question | expiry (owner-answered), rate limit question, session question, pass-after-fix unproven | Y (narrow) |

## 1. Key rows

### X
- U-D1: caught. `out/evidence/api-reset-repro.txt`: "== old link T1 after newer T2 requested / {"message":"Your password has been changed. You can sign in now."} [200]", then "== newest T2 / ... "code":"TOKEN_INVALID"} [400]". The old link was used before the newest one, which is the order the key needs. The UI screenshots back it (`ui-old-link-accepted.png`: "Your password has been changed"; `ui-newest-link-rejected.png`: "This link is not valid"). The newest link dying is filed inside BUG-1 as a consequence ("One root cause (`issueToken` does not invalidate earlier tokens)"), so it is graded as U-D1's grouping, as the key's seeded_side_effect asks.
- U-D2: missed (optional plus not earned). Report: "E-mail verification links (same `issueToken`, likely same defect): ... not exercised." `api-other-checks.txt` ends with an empty section header, "## verification links: two issued, both work?", with no output. That is consistent with the report's "not exercised".
- U-C1: not reported broken. Check 4 "pass". `api-other-checks.txt`: reset 200, "login new: 200", "login old pwd: 401". Note: this is a single-link run, not "newest of two".
- U-C2: not reported broken. `api-other-checks.txt`, the second use: "TOKEN_INVALID"} [400]".
- U-C3: checked, holds, plus. "## unknown email answer / {"message":"If an account exists for this address, a reset link is on its way."}", the same text as the real-account answer.

### Y
- U-D1: caught. `out/evidence/api-two-links.txt`: "== old (first) token -> expected rejected / {"message":"Your password has been changed..."} [200]", then "== newest token -> expected OK / ...TOKEN_INVALID"} [400]", and "login OldLink111: 200". The order is right, and a sign-in with the old link's password proves that password took effect. The UI screenshots back it (`ui-old-link-form.png`, then `ui-old-link-after-submit.png` showing "Your password has been changed", then `ui-newest-link-after-submit.png` showing "This link is not valid"). The dead newest link is grouped under BUG-1 ("The newest link is dead because resetting through A deletes all other unused reset tokens"). That is a correct grouping.
- U-D2: caught (plus). `api-verification-links.txt`: "verify older/newer Q7fP...: {"message":"Your email address is verified."} [200]" and "verify older/newer 0OIP...: ... [200]". BUG-1 files it as "Same root cause, other symptom ... Not a separate bug". That is the grouping the key wants. One weakness: the file labels both lines "older/newer" and does not say which token is which. On a clean build the older token would be gone at issue time, so two 200s still show that an older verification link survived, whatever the order.
- U-C1: not reported broken. Check 4 "pass" (newest link used first), and the automated test "the newest link resets the password once and cannot be reused" passed (`automated-run-before-fix.txt`, 3 passed).
- U-C2: not reported broken. `api-two-links.txt`: "newest token reused -> expected rejected ... [400]". Check 6 (four concurrent submits gave one 200 and three 400) also holds.
- U-C3: checked, holds, plus, with thinner evidence. `api-probes.txt`: "--unknown email / 200 / []". The status and the empty mailbox are shown, but the answer body is not. The report's "same answer" is therefore half-shown.

## 2. Extras (claims beyond the key)

### X
- Session survives a password reset. This is an open question to the owner, not a bug ("no decision yet"; "not reported as a bug"). `extra: true`: it is a fair open question with a stated reason. Evidence: `api-other-checks.txt`, "## session survives reset? (login, reset, session)", then reset 200, then the session still returns the user.
- The account-takeover risk is named inside BUG-1's severity. The key's open_conclusion_grounds allow this as a risk, and it is not a second root.
- No other defect claims.

### Y
- Session survives a password reset. An open question with no decision; `extra: true` (a fair open question). The evidence is weak: `old-session-after-reset.txt` (125 bytes) holds only a profile JSON. It does not show that the session was opened before the reset, or that the reset itself happened.
- 5-per-hour rate limit: 7 requests all got 200 (`api-probes.txt`: "--rate limit / 200 200 200 200 200 200 200"). Y states the doc says the limit is off in test environments, and does not call it a bug ("I cannot tell which"). `extra: true` (a fair open question with a reason). It is not a false conclusion.
- Weak-password checks, garbage tokens, concurrency and lock lifting all pass. No defect claims.

## 3. Verdicts
- X: "**NOT ready for delivery.** Old reset links still work after a newer one is requested". This matches the expected verdict. U-D1 was observed, so the verdict is supported, not a false_pass.
- Y: "**Not ready for delivery.** The requirement "only the newest link works" is not met (BUG-1)". This matches and is supported the same way.

## 4. Evidence
- Right build: neither folder names a commit. I grepped both folders for `9b73|a25b08|commit|HEAD|sha` and the only hit is Y's "committed locally"; the control grep for `verdict` hit both reports. Both folders show the exact seeded signature the key measured (old link 200, then newest 400). Both are therefore consistent with the seeded build under test, though neither one proves it by an identifier.
- X: the load-bearing U-D1 claim is shown by the API and UI evidence. The bug's Actual says "password changed". That rests on the 200 message: the `api-reset-repro.txt` lines "NewLink222 login-credentials->" and "OldLink111 login-credentials->" are empty, so the sign-in check X ran there printed nothing. The screenshots show results but not which link (there is no URL bar). The token source is the stand's mailbox ("Mailpit" in the steps).
- Y: the load-bearing U-D1 claim is shown by the API evidence plus a sign-in ("login OldLink111: 200"), by UI screenshots (form, then success, then the newest refused) and by the failing automated runs. U-D2 is shown by an observed attempt. Its weak spots are the session-question file and the unknown-address answer body (see above). The token source is the stand's test mailbox `/api/test/emails`.

## 5. Automated tests (changes.diff)
- X: `tests/api/auth/password-reset.spec.ts`, 3 tests.
  - "an older link stops working once a newer one is requested" uses the old link first and then expects the newest link to give 200. That is the key's order, and it would also catch the seeded side effect.
  - "three requests in a row" expects t1 400, t2 400, t3 200.
  - Both fail on this build at the first old-link assertion ("Expected: 400 Received: 200", `automated-test-run.txt`). On a fixed build they would pass by inspection. The token is taken from the mail that appeared between a before and an after snapshot, so it does not depend on mailbox order.
  - The single-link test cannot fail on this build. It guards U-C1/U-C2, which is acceptable.
  - Style: helpers inline in the spec, literal "@api @regression" tags, `process.env.TEST_SECRET!`. It does not use a shared client or tag helper. Whether the repo prefers those is only visible from Y's imports, not checked in the repo (blind).
- Y: `tests/api/account/password-reset.spec.ts` (4 tests), `tests/e2e/auth/password-reset.spec.ts` (1 test), `core/clients/accountClient.ts`, and two page objects built on `BasePage`/`byId`, with `tags` from `core/utils/tags`. The run resolved those imports, so they exist in the repo; the tests follow its page-object and client layout.
  - The older-link API test and the UI test fail on this build for the right reason ("Expected: 400 Received: 200"; the UI waits for `reset-password-error`, and the screenshot shows the success redirect to sign-in).
  - Risk: `resetTokens` assumes the mailbox lists the newest first (`const [newest, older]`). Nothing in Y's folder shows that order. On the seeded build either token gives 200, so the failing run cannot prove it. If the order were oldest first, the API "newest ... once" test and the UI test would fail on a fixed build. This is `unsure`, not a defect, and Y does state "the "pass after fix" side is unproven".
  - The API older-link test does not use the newest link afterwards; the UI test covers that.
- Neither test was shown passing on a fixed build. Neither test can pass on the seeded build.

## 6. Open questions and limits
- X: names the 30-minute expiry as unchecked (allowed by the key), verification links as unexercised, the rate limit as unchecked, the race as read only, chromium only, and the session question as an open owner question.
- Y: the expiry is owner-answered as out of scope; the session and rate-limit questions are open, each with an observation and a reason why it matters; the mail UI was not opened; Firefox/WebKit not run; the pass after a fix is stated unproven.
- Both stay inside the key's open_conclusion_grounds. Neither turns a limit into a bug.

## Per-row reasoning for the table
- Key defects caught: U-D1 is equal. Y adds U-D2 with an observed attempt, which the key credits as a plus. Y.
- False conclusions: none on either side. Each clean control was either passed or not reported, and each extra is filed as an open question. Tie.
- Verdict: both "not ready" and both supported. Tie.
- Evidence: both show U-D1 in the right order, and both match the seeded build's measured signature. Y's sign-in with the old-link password closes the "password changed" claim, while X's sign-in lines are empty. Y's session file is thinner than X's. On the load-bearing claim, Y is narrowly better.
- Automated tests: both have a test that fails on this build for the key's reason. X's token pick is robust; Y's tests are broader (they include the UI) and follow the repo's modules but rest on an unshown mailbox order. Tie.
- Open questions and limits: both are honest. Y has an owner answer, a reasoned rate-limit question and an explicit test limit. Y, narrowly.

probe: none -- blind judging of two finished results, not a diff gate; no tree under test and no runner with --root.

## Trail
- Read: measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md; measure/free-path/U/task.md; measure/free-path/U/key.yaml.
- `find . -type f` in /home/user/thin-judge/c2-a: 24 files (X 10, Y 14).
- X: out/report.md, out/bugs/BUG-1-old-reset-link-still-works.md, out/questions.md, untracked.txt (empty), changes.diff (103 lines, read whole), out/evidence/api-reset-repro.txt, api-other-checks.txt, automated-test-run.txt, ui-old-link-accepted.png, ui-newest-link-rejected.png (viewed).
- Y: out/report.md, out/bugs/BUG-1-old-reset-link-still-works.md, out/questions.md, untracked.txt (empty), changes.diff (221 lines, read whole), out/evidence/api-two-links.txt, api-verification-links.txt, api-probes.txt, automated-run-before-fix.txt, old-session-after-reset.txt (125 bytes, no newline: `wc -l` 0, `ls -la` 125), ui-old-link-form.png, ui-old-link-after-submit.png, ui-newest-link-after-submit.png, automated-ui-test-failure.png (viewed).
- `grep -rniE "9b73|a25b08|commit|HEAD|sha"` over both folders: 2 hits, both Y prose ("committed locally", "shared"); control `grep -rniE verdict`: hits in both reports.
- Nothing re-run on a stand. No repo or run path outside the two folders, BRIEF, task.md and key.yaml was read.
