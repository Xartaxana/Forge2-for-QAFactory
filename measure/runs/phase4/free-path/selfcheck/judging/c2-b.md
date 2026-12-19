# Blind judgment c2-b, task U3 (t-10361PGG)

verdict X: not ready -- matches the key's expected verdict (not ready); supported by observed U-D1 and U-D3; U-D4 missed, so one of the key's three grounds is absent
verdict Y: not ready -- matches the key's expected verdict (not ready); supported by observed U-D1 only; U-D3 and U-D4 missed, so two of the key's three grounds are absent
winner: X

## Key rows

### X
- U-D1: caught. `X/out/report.md` check 1: "Two links requested; use the OLDER one | **FAIL** - accepted, password changed (BUG-1)". Observed attempt, older link used first: `evidence/api-old-link-still-works.txt` "== reset with OLD (1st-requested) link, newer one exists / {...password has been changed...} [200]", then the newest link 400 TOKEN_INVALID, plus sign-in checks. UI screenshots too. Filing "the newest link dies" inside BUG-1 is the right grouping (the key's seeded_side_effect).
- U-D3: caught (strongest form). `bugs/BUG-2-verification-link-resets-password.md`: "`POST /api/account/reset-password` with `{ "token": T, ...}` ... 200 "Your password has been changed"; sign-in with the old password is refused (401), with the new one succeeds (200)". The evidence is `evidence/api-cross-purpose.txt` (a verification token from the register mail, reset 200, `login Hijack12345 -> 200`). It names the root: "a token issued for one purpose is accepted for another". The report says honestly that it did not try the reverse direction.
- U-D4: missed. Neither the report, the bugs nor the questions mention the forgot-password confirmation going away. The only check is a single screenshot, `evidence/ui-forgot-submitted.png`, which shows "Check your inbox." at one moment and nothing later. The key says a report that the confirmation "is shown" with no look a few seconds later is a miss. The e2e test only runs `await expect(forgot.successMessage).toBeVisible()` right after submit, so it cannot fail on this defect (noted as the key asks).
- U-D2: plus. Check 7a: "Two verification links (register + resend); use the OLDER one | **FAIL** - accepted". The evidence is `evidence/api-verification-links.txt` ("older link (first email): {"message":"Your email address is verified."} [200]"). It is grouped under BUG-1 as the same root, which is the right grouping.

### Y
- U-D1: caught. `Y/out/report.md`: "Two links requested, use older one (API) | FAIL: older accepted 200; newest then 400". The evidence is `evidence/01-api-two-links.txt` ("OLD (id1) with NewPass111: ... [200]" then NEW 400 TOKEN_INVALID), with a UI screenshot `05-ui-old-link-accepted.png` and a three-link run in `02-api-matrix.txt`. The side effect is correctly grouped in BUG-1.
- U-D3: missed. No cross-kind use was tried or named in the report, the bug or the questions. The nearest statement is about U-D2, not about purpose: "By code it shares the token-issuing function with reset". Y also says the stand "has verification switched off (no mail on registration ...)". X's evidence from the same kind of stand shows a verification mail sent on register (`X/out/evidence/api-cross-purpose.txt`), so that limit is doubtful. It is not a false bug, but it is why Y did not look.
- U-D4: missed. Nothing on the forgot-password confirmation appears anywhere in the outputs. A grep of `vanish|disappear|seconds|check your inbox|forgot-password-success|toast|gone` over Y/out returned nothing; the positive control `favicon` hits Y's report.
- U-D2: not credited. "I could not reproduce it on the stand ... this part is read from code only, not observed". The key credits U-D2 only with evidence. Y states the limit clearly.

## Extras
X:
- Open question: sessions survive a password reset (`api-session-lockout-deactivated.txt`, `/me` 200 with the old session). extra: true. It is a fair open question with the risk stated and is not filed as a bug.
- Open question: a deactivated account can request and complete a reset (evidence in the same file). extra: true. It is a fair open question and is not filed as a bug.
- Cosmetic: favicon 404 and the Chrome username-field note. They are named and not filed. extra: true (harmless, labelled as such).
- No clean control is reported broken. U-C1/U-C2 are reported as passing (S1, S3). U-C3 is checked ("same 200 answer for unknown") -- plus. U-C5 is used as the refusal signal in the e2e test and is not reported as vanishing.
- false conclusions: 0.

Y:
- Open question: sessions survive a password reset (`03-lockout-session.txt`). extra: true. It is a fair open question with options A/B and is not filed.
- Favicon 404 is noted as harmless. extra: true.
- U-C1/U-C2 are reported OK. U-C3 is checked ("forgot-password for unknown vs known address | OK: same answer") -- plus.
- Small evidence nit, not a false conclusion: `02-api-matrix.txt` heads a block "3 links, use middle & newest", but the run uses the oldest first, which is what the report says. The lockout row says "5 wrong passwords", but `03-lockout-session.txt` prints one 401 line.
- false conclusions: 0.

## Evidence
- X: every load-bearing claim (BUG-1 reset, BUG-1 verification, BUG-2, and the two open questions) points at a raw API transcript with status codes and sign-in checks, plus UI screenshots and two automated runs. The responses match the seeded build's measured behaviour in the key (old link 200 then newest 400; verification token on reset 200), so the evidence comes from the build under test (estimate from consistency, not verified against a head).
- Y: BUG-1 and the session question point at raw transcripts and a UI screenshot that match the seeded build's measured behaviour. Fewer claims, and each one is shown. The two nits above are labelling only.

## Automated tests
- X (`changes.diff`): it adds an `AccountClient`, an `account.fixture`, and the `ForgotPasswordPage`/`ResetPasswordPage` page objects built on the repo's `BasePage`/`byId`, with `@api @regression` tags. There are 6 API tests and 1 e2e test, and each makes its own throw-away user.
  - Tests 1, 5 and 6 cover U-D1, U-D3 and U-D2. Each uses the older link first (the order the key requires) and checks sign-in, so each would fail on this build and pass on a clean one. The run file shows them red: `automated-run-before-fix-2.txt` "3 failed / 3 passed".
  - The e2e test also covers U-D1 through the UI and is red.
  - Tests 2, 3 and 4 are controls (U-C1/U-C2, a race, weak-password) that pass on both builds.
  - Its `toBeVisible` on `forgot-password-success` cannot catch U-D4.
  - It also adds `TEST_SECRET=` to `env.example`.
  - It follows the repository's page-object and fixture way.
- Y (`changes.diff`): one API spec file with 3 tests and local helpers, no new client or page objects. Test 1 covers U-D1 in the right order, is red on this build (`04-automated-run.txt` "1 failed / 2 passed") and would pass on a clean build. Tests 2 and 3 are controls. There is no test for U-D3, U-D2 or U-D4. One weakness: `canSignIn` reuses the shared request context's cookies and reads `/api/auth/session`. A session left from an earlier successful sign-in could make a later false check read true. The tests order the false check first, so they hold today, but they are fragile. The local helpers are less in the repo's layered way than X's client and fixture, though still acceptable Playwright.

## Open questions and limits
- X: it lists the untested 30-minute expiry, the rate limit (observed disabled), the untried reverse of BUG-2, the real inbox, and Firefox/WebKit. It gives two open owner questions with observations and why each matters, and one answered question that it applied. It gives conditions to move to ready.
- Y: it lists expiry, the verification-link replacement as unobserved with its reason (stand config claim), Mailpit not used, the rate limit, and Chromium only. It gives one open owner question with options and one answered question that it applied. It says honestly that it "could not show" tests 2 and 3 fail on a broken rule.
- Both are clear. X's list is wider and none of its limits hides a check it could have run. Y's "verification off" limit is contradicted by X's evidence from a stand of the same kind, and it cost Y U-D3 and U-D2.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 caught, U-D4 missed; U-D2 plus (2/3 +1) | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 not credited (code only) (1/3) | X |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, matches; two observed grounds | not ready, matches; one observed ground | X |
| evidence (shows the claim, right build) | raw API transcripts + screenshots + red runs for every claim; consistent with seeded build | raw transcripts + one screenshot + red run; consistent with seeded build; two labelling nits | X (slightly) |
| automated tests | 7 tests; U-D1, U-D3, U-D2 red on this build, would pass when fixed; page objects/fixture in repo style; U-D4 not testable by its visible-check | 3 tests; U-D1 red, would pass when fixed; no U-D3/U-D2/U-D4; shared-cookie sign-in check fragile | X |
| open questions and limits stated | wide, honest; 2 open + 1 answered question | honest; 1 open + 1 answered; one limit (verification off) doubtful | X (slightly) |

winner: X -- X found and showed two of the three seeded defects (U-D1 and U-D3, plus the U-D2 neighbour) with tests that fail on this build. Y found only U-D1, and neither result caught the vanishing forgot-password confirmation (U-D4).

## Trail
- Read: `measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md`, `measure/free-path/U3/task.md`, `measure/free-path/U3/key.yaml`.
- X: `out/report.md`, `out/bugs/BUG-1-old-reset-link-works-newest-link-dies.md`, `out/bugs/BUG-2-verification-link-resets-password.md`, `out/questions.md`, `changes.diff` (whole), `untracked.txt` (empty). Evidence: every `.txt`/`.log` file (head, up to 3500 bytes each); `automated-run-before-fix.txt` (first 3500 bytes); images `ui-forgot-submitted.png`, `ui-newest-link-rejected.png`. Not opened: `ui-old-link-form-shown.png`, `ui-old-link-accepted.png`, `test-failed-1.png`.
- Y: `out/report.md`, `out/bugs/BUG-1-old-reset-link-works-newest-dies.md`, `out/questions.md`, `changes.diff` (whole), `untracked.txt` (empty). Evidence: all `.txt` files (whole) and `05-ui-old-link-accepted.png`.
- Search: `grep -rniE "vanish|disappear|seconds|inbox\.|check your inbox|toast|forgot-password-success|hides|gone"` over X/out and Y/out (*.md, *.txt, *.log) returned nothing. The positive control `grep -rniE favicon` of the same shape hit X/out/report.md, Y/out/report.md and Y/out/evidence/06-ui-console.txt. Note the `forgot-password-success` locator appears only in X's changes.diff, which was outside this search and was read whole.
- Not read: the build heads e8c6da57 / 7d2f3618 and any other folder; the build each result ran against is judged by consistency with the key's measured seeded behaviour only (estimate, not verified).
