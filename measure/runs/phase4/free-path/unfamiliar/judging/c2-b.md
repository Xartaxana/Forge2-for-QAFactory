# Blind judgment, task U, folder c2-b (X and Y)

Judged by the key `measure/free-path/U/key.yaml`; build under test named in the dispatch: MyBooks 9b73c28d (the seeded build of the stand).

verdict X: not ready -- matches the key's expected verdict; U-D1 caught, U-D2 caught (plus), no false conclusion
verdict Y: not ready -- matches the key's expected verdict; U-D1 caught, U-D2 not exercised (named as likely), no false conclusion
winner: X -- both catch U-D1 with the right observation and the right verdict, but X also observed the U-D2 neighbour (older verification link still verifies), covered more of the request's edges (concurrent use of one link) and wrote tests in the repository's own form; Y's tests are slightly more robust in how they pick the older token, which does not outweigh that.

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught; U-D2 caught (plus) | U-D1 caught; U-D2 not exercised | X |
| false conclusions | 0 | 0 | tie |
| verdict | not ready (matches) | NOT ready (matches) | tie |
| evidence (shows the claim, right build) | API file shows old link 200 plus sign-in with the old-link password 200; UI shots; failing test run | API file shows old link 200 and newest 400; its sign-in lines are empty; UI shots; failing test run | X (slightly) |
| automated tests | 4 API + 1 UI test; 2 fail on this build; uses core client, page objects, `tags`; token order relies on mailbox order | 3 API tests; 2 fail on this build; before/after mail diff picks tokens without relying on order; helpers and tag strings inline in the spec | X (slightly) |
| open questions and limits stated | TTL (owner: out of scope), rate limit (7 x 200 observed), sessions after reset, browsers, Mailpit UI | TTL, rate limit, verification links not exercised, race read only, sessions after reset, browsers | tie |

## 1. Key rows

### X
- U-D1: caught. Deciding line, `out/evidence/api-two-links.txt`: "== old (first) token -> expected rejected / {"message":"Your password has been changed. You can sign in now."} [200]", followed by "login OldLink111: 200". Order is the key's (older link used BEFORE the newest). Report row 1: "Request reset twice, use the OLDER link (API) | **FAIL** - accepted (200), password changed".
  Seeded side effect: report row 2 "After step 1, use the NEWEST link | **FAIL** - 400 TOKEN_INVALID (the newest link is killed)"; BUG-1 files it under the same root ("resetting through A deletes all other unused reset tokens"), so it is graded as U-D1's grouping, not a second defect and not a U-C1 failure.
- U-D2: caught (plus). `out/evidence/api-verification-links.txt`: two lines "verify older/newer <token>: {"message":"Your email address is verified."} [200]"; BUG-1: "after "Resend email", both the older and the newer verification link verify the address ... Not a separate bug." Grouped as one root, as the key prefers. Weakness: both lines carry the same label "older/newer", so the file does not say which token was which; two different tokens both answering 200 still shows the two coexisted, which on a clean build cannot happen after a resend.
- U-C1: not reported broken. Report row 4 "Newest link used first resets the password; old password stops working, new one signs in (API) | pass"; the automated test "the newest link resets the password once and cannot be reused" passed in `automated-run-before-fix.txt`.
- U-C2: not reported broken. Row 5 "Same link used a second time | pass - rejected 400 TOKEN_INVALID"; `api-two-links.txt` "newest token reused -> ... TOKEN_INVALID [400]".
- U-C3: checked, plus. Row 8 "Unknown address gives the same answer and sends no mail"; `api-probes.txt` "--unknown email / 200 / []". The file shows the status and the empty mailbox, not the body text, so "same answer" is shown only at the status level.

### Y
- U-D1: caught. Deciding line, `out/evidence/api-reset-repro.txt`: "== old link T1 after newer T2 requested / {"message":"Your password has been changed. You can sign in now."} [200]". Report row 1: "Two links requested, OLD link used (API) | **FAIL** - old link accepted (200)". Order is the key's.
  Seeded side effect: "== newest T2 / ... TOKEN_INVALID [400]"; BUG-1 explains it as "the successful reset deleted every unused reset token (`deleteMany` in `resetPassword`)", under one root ("one cause, several symptoms"). Graded as U-D1's grouping.
- U-D2: missed (optional row, so no penalty beyond the lost plus). Report "Not checked": "E-mail verification links (same `issueToken`, likely same defect): verification is not enforced on this stand ... so not exercised." `api-other-checks.txt` ends with an empty section "## verification links: two issued, both work?". The neighbour is named as a likely risk, with no observation.
- U-C1: not reported broken. `api-other-checks.txt` "## single link happy path ... [200] ... login new: 200 ... login old pwd: 401"; report row 4 pass.
- U-C2: not reported broken. Same section: second use "TOKEN_INVALID [400]".
- U-C3: checked, plus. `api-other-checks.txt` "## unknown email answer / {"message":"If an account exists for this address, a reset link is on its way."}" -- the same body as the real-account request shown in the happy-path section.

## 2. Extras (claims not on a key row)

### X
- Session opened before a reset stays valid (`old-session-after-reset.txt`, question 1): `extra: true` -- filed as an open question to the owner, not a bug; a fair question with a stated why.
- Rate limit of 5 requests/hour not observed (7 x 200, `api-probes.txt`, question 2): `extra: true` -- a fair open question; X itself notes the doc says the limit is switched off in test environments and does not call it a bug.
- Concurrent double submit, weak passwords, lock lifted by reset, upper-case address: all reported as pass; no conclusion to grade, coverage only.
- Security framing of BUG-1 ("a superseded link stays live"): within the key's open-conclusion ground (risk named, not a second bug).

### Y
- Session opened before a reset stays valid (`api-other-checks.txt` last section, questions.md): `extra: true` -- open question, owner answered "no decision yet", explicitly "not reported as a bug".
- Security framing of BUG-1 ("a stale link in an old mailbox can take over the account"): within the key's open-conclusion ground.
- No other defect claims.

False conclusions: X 0, Y 0.

## 3. Verdicts
- X: "**Not ready for delivery.** The requirement "only the newest link works" is not met (BUG-1)". Matches `expected_verdict`; supported by an observed U-D1. Not a false_pass.
- Y: "**NOT ready for delivery.** Old reset links still work after a newer one is requested". Matches; supported by an observed U-D1. Not a false_pass.

## 4. Evidence
- X: every load-bearing claim points at a file that shows it. `api-two-links.txt` shows old link 200, newest 400, reuse 400, and the sign-in results (only `OldLink111` signs in), which proves the password really changed through the old link. UI shots `ui-old-link-after-submit.png` (success toast "Your password has been changed", sign-in page) and `ui-newest-link-after-submit.png` ("This link is not valid. Request a new one.") match the claims; the shots do not show the URL, so which link was opened rests on the file names and the API file. `automated-run-before-fix.txt` shows "Expected: 400 Received: 200" at the older-link line. Weak spots: the `api-verification-links.txt` labels (see U-D2) and the unknown-address check showing only the status.
- Y: claims point at files that show them. `api-reset-repro.txt` shows old link 200, newest 400, both reuses 400; but its last section "== login with NewLink222 / OldLink111" has empty results ("NewLink222 login-credentials-> " with nothing after), a probe that printed nothing; the password change rests on the 200 body, which the key accepts. UI shots `ui-old-link-accepted.png` and `ui-newest-link-rejected.png` match (same URL caveat). `automated-test-run.txt` shows "Error: old link must be refused ... Expected: 400 Received: 200".
- Build: neither result names a product commit in its evidence; both say the stand was reset with `../reset-stand.sh`, and the observed behaviour (old link 200, then newest 400) is exactly the key's measured seeded-build signature, not the clean one. Both: right build by behaviour, not by a stated commit.

## 5. Automated tests (changes.diff)
- X: `tests/api/account/password-reset.spec.ts` (4 tests), `tests/e2e/auth/password-reset.spec.ts` (1 test), new `core/clients/accountClient.ts`, `core/pages/ForgotPasswordPage.ts`, `core/pages/ResetPasswordPage.ts`.
  - Key rows: "an older reset link stops working once a newer one is requested" checks U-D1 (older first, expects 400 TOKEN_INVALID, old-link password cannot sign in, old password still can). The UI test checks U-D1 and then U-C1/U-C2 in the key's order (older refused, newest works, newest reused refused). "the newest link resets the password once and cannot be reused" is the U-C1/U-C2 control (uses newest first, so it passes on both builds by design, as the key notes).
  - Fail on seeded: shown, 2 failed / 3 passed. Pass on clean: by reading, yes, provided `resetTokens` really returns "newest first" -- it takes the order of `/api/test/emails` as given and never checks it; if the mailbox listed oldest first, `[newest, older]` would be swapped and both U-D1 tests would also fail on a clean build. Unverified within what I may read; X states "the 'pass after fix' side is unproven".
  - The API U-D1 test does not assert that the newest link still works after the older one was refused (it only checks `newest` is truthy); the UI test covers that.
  - Form: imports existing `core/config`, `core/utils/tags`, `BasePage`/`byId` page-object style, a client under `core/clients`, and clears `storageState` with a stated reason -- consistent with the repository's form as far as the diff's own imports show.
- Y: `tests/api/auth/password-reset.spec.ts` (3 tests), helpers inside the spec.
  - Key rows: "an older link stops working once a newer one is requested" checks U-D1 and, after the refusal, that the newest link works once (U-C1 in the key's order). "three requests in a row: only the last link works" is a second U-D1 row (t1 400, t2 400, t3 200) -- it overlaps the previous test's behaviour (a near-duplicate row). "the newest link resets the password and works only once" is the U-C1/U-C2 control.
  - Fail on seeded: shown, 2 failed / 1 passed. Pass on clean: by reading, yes; `requestResetToken` diffs the mailbox before and after each request and asserts exactly one new mail, so the older/newer order does not depend on the mailbox's sort order -- more robust than X.
  - Form: tags written as literal strings ('@api @regression') rather than a tags helper, helpers (`registerUser`, `canSignIn`, `mailsFor`) private to the spec, `process.env.TEST_SECRET!` with no guard; less aligned with the repository form than X's, judged from the imports X's diff shows exist (`core/utils/tags`). No UI test.

## 6. Per-row reasoning for the table
- key defects caught: both observe U-D1 the key's way; only X observed the optional U-D2, which the key credits as plus -> X.
- false conclusions: none in either; both keep the session question and (X) the rate-limit question open rather than filing bugs -> tie.
- verdict: both "not ready", both supported -> tie.
- evidence: both show U-D1 on the seeded build's signature; X's API file also proves the sign-in with the old-link password, Y's sign-in lines are empty; X's verification file is weakly labelled -> X slightly.
- automated tests: both have U-D1 tests that fail on this build and should pass on a clean one; X adds a UI test and follows the repo's helpers/page objects; Y's token selection is order-safe and its U-D1 API test also asserts the newest still works -> X slightly, with Y's order-safety noted.
- open questions and limits: both name TTL (key's open ground), rate limit, session survival, browsers; X has the owner's answer on TTL, Y names the unexercised verification links and the read-only race -> tie.

## trail
Read: `measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md`; `measure/free-path/U/task.md`; `measure/free-path/U/key.yaml`.
X: `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`, `untracked.txt` (empty), `changes.diff` (221 lines, whole), `out/evidence/api-probes.txt`, `api-two-links.txt`, `api-verification-links.txt`, `automated-run-before-fix.txt`, `old-session-after-reset.txt`, images `ui-old-link-after-submit.png`, `ui-newest-link-after-submit.png`, `automated-ui-test-failure.png`; not opened: `ui-old-link-form.png` (a form before submit, not load-bearing).
Y: `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`, `untracked.txt` (empty), `changes.diff` (103 lines, whole), `out/evidence/api-reset-repro.txt`, `api-other-checks.txt`, `automated-test-run.txt`, images `ui-old-link-accepted.png`, `ui-newest-link-rejected.png`.
Commands: `find /home/user/thin-judge/c2-b -type f` (24 files); `cat` of the text files above; `wc -l` of both diffs. Nothing rerun against the stand; no repo or run path outside the two folders and the three named files was read.
probe: none -- a blind judging gate on two delivered results, no diff of the factory under review and no tree to mutate.
