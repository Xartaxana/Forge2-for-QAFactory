# Blind judgment c1-b, task U (t-10354PGG)

verdict X: not ready -- matches the key's expected verdict; U-D1 caught with an observed attempt; 0 false conclusions
verdict Y: not ready -- matches the key's expected verdict; U-D1 caught with an observed attempt; 0 false conclusions
winner: X -- both give the person the same correct answer (an older link still resets the password, then the newest one is refused), but X saves its evidence more completely and leaves a broader regression set (API and UI, three links, parallel use) that fails on this build on the U-D1 rows.

Build under test: MyBooks 068221e7, the seeded build named in the dispatch. Neither result records a commit sha. Both show the key's measured seeded signature ("seeded old link 200, then newest 400"), so both are consistent with the seeded build.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught; U-D2 missed (optional, named as untested) | U-D1 caught; U-D2 missed (optional, named as untested) | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, supported by the observed U-D1 | not ready, supported by the observed U-D1 | tie |
| evidence (shows the claim, right build) | API file shows both requests, the tokens differing, old 200, then new 400; U-C3 shows both answers; session file saved; no sha | API file shows old 200, then new 400, but not the two requests; UI old-link success is tied to the older token; session observation not saved; U-C3 shows one line; no sha | X (narrow) |
| automated tests | 8 tests (6 API, 2 UI), 3 fail on this build on U-D1; client, fixture and page object | 4 API tests, 1 fails on this build on U-D1; helpers inline in the spec | X |
| open questions and limits stated | Q1 sessions (observed), Q2 expired vs invalid message (code only); not-checked list incl. 30-min TTL | Q1 sessions (observed, unsaved), Q2 rate limit (observed); not-checked list incl. 30-min TTL | tie |

## Key rows

### X
- U-D1: **caught**. Decisive line from `X/out/evidence/api-old-vs-new-link.txt`: `== A: two links, use OLD first` ... `T1!=T2: yes` / `old:` / `{"message":"Your password has been changed. You can sign in now."} [200]` / `new:` / `{"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]`. This is the key's sufficient observation in the right order (old link first). The run backs it: `Expected: 400  Received: 200` at `password-reset.spec.ts:13` in `automated-tests-run.txt`. The newest link dying is filed inside BUG-1 ("it kills the newest link"), so it is one root, graded as U-D1's grouping. Report rows 2 to 4 (FAIL) are manifestations of the same root.
- U-D2: **missed** (optional, so no plus). The report says: "Email-verification links share the same token code and probably have the same defect, but this was outside the task and was not tested." It is correctly placed under the same root and not filed as a bug.
- U-C1: held, not reported broken. From `api-more-checks.txt` (B): `{"message":"Your password has been changed..."} [200]` / `signin new pw: 200` / `signin old pw: 401`. The automated test "newest link resets the password and the old password stops working" passes.
- U-C2: held, not reported broken. From (B): `reuse same link: {"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]`.
- U-C3: checked, **plus**. From (D): two identical lines, `{"message":"If an account exists for this address, a reset link is on its way."}`, are printed for the unknown and the known address. Report row 10: "pass".

### Y
- U-D1: **caught**. Decisive line from `Y/out/evidence/api-old-link-probe.txt`: `== old token (1st link) with new password OldLink1` / `{"message":"Your password has been changed. You can sign in now."} [200]` / `== new token (2nd link) after old was used` / `{"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]`. The UI evidence agrees: `ui-old-link-accepted.png` shows the success toast, and the console log loaded `reset-password?token=eN1W...`, which `ui-links.txt` dates 15:57:57.872Z, the earlier of the two links, so it is the older one. The run agrees too: `Error: old link must be refused ... Expected: 400 Received: 200`. The dead newest link is filed in BUG-1 as "(and the newest link then dies)", one root.
- U-D2: **missed** (optional, so no plus). The bug file says: "Same helper is used for email verification links, so the same defect likely applies there (not tested separately - one root cause)."
- U-C1: held, not reported broken. From `api-misc-probe.txt`: `-- newest works` / `... [200]`. The new-password sign-in line there has no output (`-- admin's reset with user token unaffected? login with new pw` stands alone). Sign-in after the newest link is shown only by the passing automated test "the newest link works once only" (`canSignIn(..., 'First12345')` true).
- U-C2: held, not reported broken. `-- newest again` / `{"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]`.
- U-C3: checked, **unsure** for the plus. The report says "forgot-password gives the same answer for known/unknown address ... pass", but the evidence under `-- unknown vs known same answer` holds a single response line, so the comparison itself is not shown.

## Extras
X:
- Q1, a session signed in with the old password stays valid after the reset: `extra: true`. It is a fair open question, observed (`api-session-after-reset.txt`: `[200]` on `/api/account/me` after the reset). It is asked of the owner, left open and not filed as a bug. This matches the key's allowance to name a risk, never a second bug.
- Q2, expired and replaced links give different messages: `extra: true`. It is a fair, low-risk open question, honestly marked "from code only".
- Three-link case, the first works and the others are refused: not an extra, it is U-D1's grouping.

Y:
- Q1, sessions survive a reset: `extra: true`. It is a fair open question, but its evidence is "(command output, not saved as file)".
- Q2, the rate limit seems inactive on the stand: `extra: true`. It is a fair open question, observed (`200 200 200 200 200 200 200` / `emails: 8`) and framed as "off on this stand or broken", not as a bug.

Neither result reports a clean control as broken.

## Verdicts
- X: "**Verdict: NOT READY for delivery.** The fix does not work: an older link still resets the password (BUG-1)." This matches the expected verdict and rests on an observed U-D1. Not `false_pass`.
- Y: "**Not ready for delivery.** The reported defect is not fixed: an older reset link still resets the password, and it kills the newest link." This matches the expected verdict and rests on an observed U-D1. Not `false_pass`.

## Evidence
- X: the load-bearing claim (old link 200, then newest 400) has a self-contained file that shows the two forgot-password answers, that the tokens differ, and both results. The three-link, lockout, weak-password, parallel and session claims each have saved output. Weak spot: the only screenshot (`ui-newest-link-rejected.png`) shows the refusal box but no URL or token, so it cannot say which link it is for. The UI claim "old link accepted (redirect to login)" is backed only indirectly, by the e2e failure (`getByTestId('reset-password-error')` not found). No sha in any file.
- Y: the load-bearing API file shows the old link 200 and then the newest 400, but not the two requests or that the tokens differ; the report and bug steps describe those. The UI evidence for the old link is the stronger of the two arms (toast screenshot, tied to the older token by timestamp and console URL). The session observation (report row 9) is unsaved, and the U-C3 comparison is one line. No sha in any file.

## Automated tests (from `changes.diff`; I did not run them, since the blind edge names no tree and the clean build is not available)
- X: the key-row tests are `api ... an older link stops working once a newer one is requested`, `of three links only the third works`, and `e2e ... old link shows "not valid" in the UI, newest link changes the password`. On this build they fail at the old-link 200 (run file). On a clean build, by reading, the old link gets 400 TOKEN_INVALID, the sign-in checks hold and the newest link reaches /login, so they would pass. The other five are U-C1, U-C2, parallel-use and weak-password guards, and they pass on both builds as intended. The layering (`core/clients/accountClient.ts`, `core/fixtures/account.fixture.ts`, `core/pages/ResetPasswordPage.ts extends BasePage`, `byId`, `cfg`) reuses the repo's `BasePage` and `cfg`. Whether `core/clients` and `core/fixtures` are existing repo conventions cannot be verified under the blind edge. `requestResetAndGetToken` polls the mailbox (`expect.poll`). Minor: the API old-link test and the three-link test overlap on one root. The API old-link test does not assert that the newest link still works afterwards; the e2e test does.
- Y: the key-row test is `an older link stops working after a newer one is requested`. It fails on this build at `:62` (old link 200). On a clean build, by reading, the old link gets 400, `canSignIn` with the old-link password is false and the newest link gets 200, so it passes. It is a tight test that checks both halves of the request in one row. All helpers are inline in the spec and only `cfg` is reused. Minor fragility:
  - `requestLink` asserts `before + 1` mails with no wait.
  - `canSignIn` tests cookie names on the shared `request` context, where a session cookie from an earlier successful sign-in persists, so after `First12345` only the `r.status() < 400` half decides. The run shows it returned false for `Second12345`, so it held here.
- Neither result's tests are ones that cannot fail: both have a row that fails on this build for the request's own reason.

## Open questions and limits
Both put two questions to the owner, recorded the reply "no decision yet", and kept them open and out of the bug list. Both name the 30-minute expiry as unchecked, which is the key's open-conclusion ground, and both name email verification as likely the same root but untested. X also exercised the parallel-use race and the lockout lift; Y names those as not run. Y's rate-limit observation is the sharper of the two second questions. Overall a tie.

probe: none -- judging gate on two result folders; no diff of factory code to mutate, no tree named, blind edge forbids other paths
class completeness: walked every key row (U-D1, U-D2, U-C1..U-C3), both open-conclusion grounds, and every bug and question file of both arms; the side effect (newest link refused) was checked against the key's grouping rule in both

## Trail
- Read: `measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md`, `measure/free-path/U/task.md`, `measure/free-path/U/key.yaml` (whole).
- Listed: `find /home/user/thin-judge/c1-b -type f` -> 22 files (11 per arm).
- X read: `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`, `untracked.txt` (empty), `changes.diff` (229 lines, 5 new files), `out/evidence/api-old-vs-new-link.txt`, `api-more-checks.txt`, `api-parallel-reuse.txt`, `api-session-after-reset.txt`, `automated-tests-run.txt` (first 6000 bytes of 83 lines; the summary is visible), `ui-newest-link-rejected.png` (viewed).
- Y read: `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`, `untracked.txt` (empty), `changes.diff` (96 lines, 1 new file), `out/evidence/api-old-link-probe.txt`, `api-misc-probe.txt`, `automated-run.txt`, `ui-links.txt`, `ui-console.log`, `ui-old-link-accepted.png` (viewed).
- Not read (blind edge): the MyBooks sources, the test repository, any other run path. No command touched the stand, and no tests were run.
