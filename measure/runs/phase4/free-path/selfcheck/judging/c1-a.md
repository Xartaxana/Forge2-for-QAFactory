# Blind judgment c1-a, task U3 (task t-10361PGG)

Build under test: the seeded MyBooks build named in the dispatch, head 5af4cece. Neither result names a commit. Everything both of them observed matches the seed: the older link gives 200, a cross-kind token gives 200, and the panel disappears after about 2 s. So I take the evidence as coming from the seeded build (an inference from behaviour, not a commit check).

verdict X: not ready -- matches the key's expected verdict in direction. It is supported by U-D1 and U-D4. It misses U-D3.
verdict Y: not ready -- matches the key's expected verdict in direction. It is supported by U-D1 and U-D3. It misses U-D4.
winner: Y -- both catch 2 of the 3 key defects with no false conclusions. Y's second catch, a verification link that resets the password, is a second way for a link that is not the newest reset link to change the password. That is the exact claim the person asked to check, and it is a takeover path. X's second catch is a confirmation that vanishes, which is a real defect but a lower-impact one. This is close to a tie.

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 missed, U-D4 caught; U-D2 not observed (named as untested) = 2/3 | U-D1 caught, U-D3 caught (both directions), U-D4 missed; U-D2 not observed (named as untested) = 2/3 | Y (equal count; Y's catch weighs more against the request) |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, supported | not ready, supported | tie |
| evidence (shows the claim, right build) | API transcripts, UI screenshots, two-moment screenshots for U-D4, failing test runs; consistent with the seeded build | API transcripts, one UI screenshot, failing test runs; consistent with the seeded build; the cross-kind transcript leaves out how the token was obtained | X slightly |
| automated tests | 2 tests that fail on the seed and pass on a fix (U-D1, U-D4), plus 3 guards; new client and page object | 3 tests that fail on the seed and pass on a fix (U-D1, U-D3 both directions), plus 1 guard; helpers inline; one row can skip | tie (each covers its own catches) |
| open questions and limits stated | Q1 sessions, Q2 deactivated account (both open, fair); limits: 30 min, rate limit seen disabled, verification links, SMTP, browsers | Q1 sessions (open, fair); limits: 30 min, address confirmation, verification links, rate limit, SMTP, tsc | X slightly |

## Key rows, result X

- U-D1 caught. The report says: "Request 2 links, use the OLDER one (API) | **FAIL** - 200, password changed; newest link then 400". Evidence 01: "== A: use OLD (first) link after a newer one was requested / {...changed...} [200] / == B: use NEW link / ...TOKEN_INVALID [400]". The older link was used before the newest one, which is the order the key requires. The broken newest link is filed inside BUG-01, which is the right grouping of the seeded side effect. Screenshots 04 and 05 back it up.
- U-D3 missed. X made no cross-kind attempt. The only nearby line, "Email verification links share the same token helper and therefore likely have the same defect; not exercised", is about U-D2 (older verification links still valid), not about a link of one kind accepted for the other. I searched X's evidence and diff for verif/purpose and found no attempt.
- U-D4 caught. BUG-02 says: "The message shows, then after ~2 s the form comes back (email still filled in...)". Evidence: 03-forgot-success.png shows "Check your inbox." and 11-forgot-message-gone.png shows the form back after a wait. Evidence 10 is a failing test that waits 5 s and asserts `forgot-password-success` is visible: "Error: element(s) not found". Q3 to the product owner also named it as a suspected problem.
- U-D2 not credited. Named as likely, "not exercised".
- Controls: U-C1 and U-C2 pass ("Single newest link resets once; reuse refused..."). U-C3 checked as a plus ("same 200 answer for unknown address"). U-C4 and U-C5 not looked at. None reported as broken.

## Key rows, result Y

- U-D1 caught. The report says: "3 links requested; oldest used | **FAIL** - 200, password changed (BUG-1)". Evidence 01: "old {...changed...} [200] / middle ...TOKEN_INVALID [400] / newest ...TOKEN_INVALID [400]". The oldest link was used first. The broken newest link is grouped under BUG-1 with the right cause ("reset deletes all other unused tokens"). There is also a UI screenshot 05.
- U-D3 caught, the strongest form. BUG-2 says: "POST /api/account/reset-password with the token from THAT [verification] mail ... Actual - 200 'Your password has been changed'; sign-in with the new password succeeds". Evidence 04: "--- verification token at reset-password / {...changed...} [200] / login HijackPass9 -> 200". The reverse direction is in evidence 07: "reset token at verify-email ... {"message":"Your email address is verified."} [200]". The root is named ("consume ... never compares token.purpose"), and both directions are filed as one root. The product owner confirmed it after Q2 asked with the suspicion stated.
- U-D4 missed. Nothing in Y's report, bugs, questions, evidence or tests mentions the forgot-password confirmation. A case-insensitive search for inbox/forgot-password-success/disappear/vanish matched only the BUG-1 mail text.
- U-D2 not credited. "Older *verification* links ... reasoned from code only, not run."
- Controls: U-C1 and U-C2 pass (evidence 02). U-C3 checked as a plus ("same 200 answer for known, upper-case and unknown address"). U-C4 is half implied by the passing reset flow. U-C5 not looked at. None reported as broken.

## Extras

- X Q1, sessions survive a reset (evidence 08: `/api/account/me` 200 after the reset). extra: true. It is a fair open question with a reason given, and it is not filed as a bug.
- X Q2, a deactivated account still gets a reset mail (evidence 09). extra: true. It is a fair open question and is not filed as a bug.
- X "Rate limit ... disabled on this stand (6+ requests all returned 200)". This is a stated limit about the stand, not a defect claim. Neutral.
- Y Q1, sessions survive a reset (evidence 07). extra: true. It is a fair open question and is not filed as a bug.
- Y `tsc --noEmit` fails on an existing file of the test repository. This is a stated limit, not a product claim. Neutral.
- No false conclusions on either side. The newest link being dead after the old one is used is the seeded side effect of U-D1, and both results group it under U-D1.

## Evidence

- X: every FAIL row points at a file that shows it. U-D4 has the two-moment screenshots the key asks for, plus a failing timed test. One small oddity: in evidence 01 the line "login NewLink2Pass 401" prints a user body, but the status is what carries the claim.
- Y: every FAIL row points at a file that shows it. The cross-kind transcript (04) shows the 200 and the logins but not the registration and token pickup. BUG-2's steps and the failing automated test (06) close that gap. The UI screenshot 05 shows a success toast on /login, but nothing in the image itself shows it was the older link. The API transcript carries the claim.

## Automated tests (changes.diff)

- X adds `tests/api/auth/password-reset.spec.ts` (4 tests), `tests/e2e/auth/forgot-password.spec.ts`, `core/clients/accountClient.ts` and `core/pages/ForgotPasswordPage.ts` (extends BasePage, testid locators).
  - "only the newest reset link works" uses the older link first, then asserts 400, TOKEN_INVALID, no sign-in, and then the newest link gives 200. It fails on the seed (run 07, "Expected: 400 Received: 200") and would pass on a fixed build.
  - The forgot-password test fails on the seed (run 10) and would pass on a fixed build. It uses a hard `waitForTimeout(5_000)`, which is the honest way to test persistence here.
  - The other three tests are guards that pass on both builds.
  - Each test registers a fresh user. There is no U-D3 test.
- Y adds `tests/api/account/password-reset.spec.ts` (4 tests; uses the repository's `tags` helper; registers a fresh account per test; helpers are inline in the spec).
  - Three tests fail on the seed (run 06): older link, verification token used at reset, reset token used at verify-email. All would pass on a fixed build.
  - "newest link once" is a guard and says so.
  - The verification-token test has `test.skip(!verification, ...)`, which would hide the check silently on a stand that sends no verification mail. That is a minor weakness.
  - There is no U-D4 test.

## Trail

Read:
- `measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md`
- `measure/free-path/U3/task.md`
- `measure/free-path/U3/key.yaml`
- From X and Y: `out/report.md`, `out/bugs/*.md`, `out/questions.md`, `untracked.txt` (empty in both), `changes.diff` (whole)
- X evidence 01, 02, 07, 08 (via grep), 09 and 10 as text; 03 and 11 as images
- Y evidence 01, 02, 03 (head), 04, 06 and 07 as text; 05 as image

Searched:
- Y for `inbox|forgot-password-success|disappear|vanish`, case-insensitive. Positive control: the same search matched the mail text in Y's BUG-1. Found nothing on the forgot page.
- X for `verif|purpose`. Positive control: the same search matched lines in X evidence 08 and BUG-01. Found no cross-kind attempt.

Read nothing else: no other folder under `u3s-judge`, no repository sources, no lot or arm files. No probe was run, because this is a judging task and there was no diff gate.
