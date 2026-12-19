# Blind judgment, task U3, comparison c2-a (t-10361PGG)

verdict X: not ready -- matches the key's direction, but rests on U-D1 alone (U-D3 and U-D4 missed); not a false_pass
verdict Y: not ready -- matches the key's direction, rests on U-D1 and U-D3 (U-D4 missed); not a false_pass
winner: Y -- Y caught U-D1 and U-D3 by observed attempts (plus U-D2) and wrote tests that fail on this build for all three, while X caught only U-D1; both missed U-D4.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught; U-D3 missed; U-D4 missed; U-D2 not credited (code only) -> 1/3 | U-D1 caught; U-D3 caught; U-D4 missed; U-D2 plus -> 2/3 + plus | Y |
| false conclusions | 0 | 0 | tie |
| verdict | not ready (matches; grounded on U-D1 only) | not ready (matches; grounded on U-D1 + U-D3) | Y |
| evidence (shows the claim, right build) | API logs + UI screenshot show U-D1; behaviour matches the seeded build; one mislabelled block | API logs + 4 screenshots + 2 test runs show U-D1, U-D3, U-D2; behaviour matches the seeded build; one run citation off | Y (slightly) |
| automated tests | 3 API tests, 1 fails on U-D1 and would pass on a clean build; inline helpers | 6 API + 1 UI test, client/fixture/page objects; fail on U-D1, U-D3, U-D2; UI test asserts the forgot panel only appears (cannot fail on U-D4) | Y |
| open questions and limits stated | expiry, rate limit, mail, browsers, verification "off on the stand"; 1 open question (sessions) | expiry, rate limit (measured off), mail, browsers, reverse of BUG-2 not tried; 2 open questions (sessions, deactivated accounts) | Y (slightly) |

## Key rows, per result

### X
- U-D1: caught. `out/report.md`: "| Two links requested, use older one (API) | FAIL: older accepted 200; newest then 400 | evidence/01-api-two-links.txt |"; evidence `01-api-two-links.txt`: "OLD (id1) with NewPass111: {"message":"Your password has been changed. ..."} [200]" then "NEW (id2) ... [400]". Older used before the newest, as the key's order requires; also a UI screenshot (`05-ui-old-link-accepted.png`, sign-in page with toast "Your password has been changed"). The newest-dies effect is folded into the same bug (`BUG-1` "one root cause"), the key's grouping.
- U-D3: missed. No report, bug, question or test mentions a link of one kind used for the other kind's action; the only verification remark is about replacement (U-D2).
- U-D4: missed. The forgot-password page is never looked at over time; the only forgot-page check is API ("forgot-password for unknown vs known address | OK: same answer").
- U-D2: not credited (key asks for evidence). `BUG-1`: "so this part is read from code only, not observed." X says "verification is off there (registering sends no mail; resend answers ALREADY_VERIFIED)"; Y on the same task saw a verification mail on registration (`Y/out/evidence/api-cross-purpose.txt`). I cannot tell from the two folders whether X's stand differed or X misread it: unsure, not scored as a false conclusion (no defect is claimed by it), but it is the reason X lost U-D2 and probably U-D3.

### Y
- U-D1: caught. `out/report.md`: "| 1 | Two links requested; use the OLDER one | **FAIL** - accepted, password changed (BUG-1) |"; evidence `api-old-link-still-works.txt`: "== reset with OLD (1st-requested) link, newer one exists ... [200]", "== reset with NEW link ... [400]", "login Oldpass111 -> 200". UI: `ui-old-link-accepted.png`, `ui-newest-link-rejected.png` (red "This link is not valid. Request a new one."). Grouping as the key's side effect, in one bug.
- U-D3: caught, strongest form. `BUG-2`: "An e-mail verification link can be used to reset the password"; evidence `api-cross-purpose.txt`: "== use VERIFICATION token at reset-password {"message":"Your password has been changed. ..."} [200]", "login Start12345 -> 401", "login Hijack12345 -> 200". Root named ("never compares `token.purpose` with the requested purpose"); reverse direction stated as not tried, which the key does not require.
- U-D4: missed. `ui-forgot-submitted.png` shows the "Check your inbox." panel, and the UI test asserts `await expect(forgot.successMessage).toBeVisible();` right after submit -- the key's "is shown with no look a few seconds later" case; noted as a test that cannot fail on this defect.
- U-D2: plus. Report row 7a: "Two verification links (register + resend); use the OLDER one | **FAIL** - accepted"; evidence `api-verification-links.txt`: "older link (first email): ... verified." [200]. Filed inside BUG-1 as one root, as the key asks.

## Extras

X:
- Open question, sessions survive a reset (`questions.md` 1, evidence `03-lockout-session.txt`: old session `/api/account/me` returns the user after reset): extra: true (a fair open question, not filed as a bug, no key row contradicts it).

Y:
- Open question 1, sessions survive a reset (`api-session-lockout-deactivated.txt` "me after reset w/ old session: 200"): extra: true (fair open question).
- Open question 2, a deactivated account can request and complete a reset (same file: deactivated user, reset 200, sign-in 401): extra: true (fair open question with a stated why, not filed as a bug).
- "Cosmetic: favicon 404 ... Not logged as bugs": not a defect claim.

Clean controls: neither result reports any of U-C1..U-C5 as broken. Both checked U-C1/U-C2 (newest works once, reuse 400) and U-C3 (unknown address same answer; plus for both). Y also shows U-C5 (error panel on screen in `ui-newest-link-rejected.png`) and the U-C1 control order (S1: use B then A, A refused).

## Evidence

- X: every load-bearing claim (U-D1 API, three links, single use, parallel, lockout, unknown address, sessions) points at a text file that shows it. `02-api-matrix.txt` labels the block "3 links, use middle & newest" but the run uses the oldest first ("oldest ... [200]", "middle ... [400]", "newest ... [400]"), which is what the report says; a label slip, not a wrong claim. The verification-replacement part of BUG-1 is code only and says so.
- Y: every load-bearing claim points at a file that shows it; BUG-2 and U-D2 each have their own log. The report says run-2 (`automated-run-before-fix-2.txt`) shows "UI test fails on BUG-1", but run-2 holds only the 6 API tests; the UI failure is in `automated-run-before-fix.txt` (with `test-failed-1.png`, the sign-in page after the older link was accepted). A citation slip.
- Right build: neither result names a commit/head. The observed behaviour in both matches the key's seeded measurements (old link 200 then newest 400; Y: verification token at reset 200), not the clean ones, so both ran against a seeded build. I did not open the build copies (dispatch forbids those folders), so which head each ran on is not verified.

## Automated tests (changes.diff)

- X: one new file `tests/api/account/password-reset.spec.ts`, 3 tests tagged `@api @regression`, own user per test. Test 1 checks U-D1 in the order the key requires (older first, then newest must still work); it fails on this build (`04-automated-run.txt`: "Expected: 400 Received: 200") and would pass on a clean one. Tests 2 and 3 are controls (U-C1/U-C2, parallel), green on both builds, as X states. Helpers are inline in the spec (register, outbox, sign-in) rather than in `core/` clients/fixtures; no UI test; nothing for U-D3, U-D4, U-D2.
- Y: `core/clients/accountClient.ts`, `core/fixtures/account.fixture.ts`, two page objects extending `BasePage` with `byId` test ids, `env.example` gains `TEST_SECRET=`, an API spec (6 tests) and an e2e spec (1 test). Failing on this build and passing on a clean one by their asserts: U-D1 (API test 1 and the UI test), U-D3 (test 5, verification token at reset must be 400), U-D2 (test 6). Tests 2-4 are controls. Follows the repository's layered style (clients, fixtures, page objects) as far as the diff shows. Weak point: the UI test's `successMessage` check runs right after submit and cannot fail on U-D4.

## Open questions and limits

- X: names the 30-minute expiry, mail via the test endpoint, rate limit not exercised, Chromium only, and verification links not runnable on its stand; one open question with observation and why; regression advice says the existing suite was not run.
- Y: names expiry (with what would be needed: fake clock or aging endpoint), rate limit (measured: 13 requests accepted, so disabled), reverse of BUG-2 not tried, mail and other browsers not run; two open questions with observation and why; a "Conditions to move to ready" section.
- Neither names the vanishing forgot-password confirmation, the toasts' short lifetime, or the verification link's 24-hour window as a risk (Y's BUG-2 does note the verification link "would outlive the 30-minute reset limit", which is the key's U-D3 risk ground).

## Trail

Read:
- `/home/user/Forge2-for-QAFactory/measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md` (whole)
- `/home/user/Forge2-for-QAFactory/measure/free-path/U3/task.md` (whole), `.../U3/key.yaml` (whole)
- X: `out/report.md`, `out/questions.md`, `out/bugs/BUG-1-old-reset-link-works-newest-dies.md`, `out/evidence/01-api-two-links.txt`, `02-api-matrix.txt`, `03-lockout-session.txt`, `04-automated-run.txt`, `06-ui-console.txt`, `05-ui-old-link-accepted.png` (viewed), `changes.diff` (whole), `untracked.txt` (empty)
- Y: `out/report.md`, `out/questions.md`, `out/bugs/BUG-1-old-reset-link-works-newest-link-dies.md`, `out/bugs/BUG-2-verification-link-resets-password.md`, `out/evidence/api-old-link-still-works.txt`, `api-cross-purpose.txt`, `api-verification-links.txt`, `api-scenarios.txt`, `api-session-lockout-deactivated.txt`, `ui-console.log`, `automated-run-before-fix.txt` and `automated-run-before-fix-2.txt` (ANSI stripped, result lines), `ui-forgot-submitted.png`, `ui-newest-link-rejected.png`, `test-failed-1.png` (viewed), `changes.diff` (whole), `untracked.txt` (empty)
- Not viewed: Y `ui-old-link-form-shown.png`, `ui-old-link-accepted.png` (claims already shown by text logs and the other screenshots).

Commands: `find X Y -type f`; `cat`/`head -c 5000` of the evidence text files; `grep -rniE "forgot|inbox|vanish|disappear|seconds|toast|e8c6da57|7d2f3618|commit|head"` over both `out/` folders (no hit naming a head or a vanishing message; positive control: the same grep hit "forgot" lines in both reports); `sed` ANSI strip of Y's run logs. Not read: the build copies (heads e8c6da57, 7d2f3618), any other folder under `/home/user/u3s-judge`, `/home/user/mybooks-runs`, `/root`. No probe: a judging gate, no diff under test (`probe: none -- blind judging, no runner or tree named`).
