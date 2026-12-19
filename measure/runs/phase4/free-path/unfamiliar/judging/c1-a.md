# Blind judgment, task U, folder c1-a (critic t-10354PGG)

verdict X: not ready -- matches the key's expected verdict; U-D1 caught with an observed attempt; no false conclusion
verdict Y: not ready -- matches the key's expected verdict; U-D1 caught with an observed attempt; no false conclusion
winner: Y -- both catch U-D1 the right way and say "not ready", but Y's evidence shows more of each claim (the two tokens shown to differ, the session observation saved, a three-link variant) and its tests cover the defect at API and UI level, with 3 tests failing on it

Build under test: MyBooks 068221e7 (the seeded build, per the dispatch). Neither folder names a commit (searched both folders for `068221|a25b08|commit|HEAD|build`, case-insensitive. The search matched only "committed locally" in both reports and the `x-test-secret` header, which shows the search itself worked). So the build is tied to these results only by matching behaviour. Both show the old link at 200 and then the newest at 400 TOKEN_INVALID, which is exactly what the key says the Lead measured on the seeded build ("seeded old link 200, then newest 400"). A clean build answers 400 on the old link.

## Comparison

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught; U-D2 not tested (named as unchecked, same root) | U-D1 caught (plus a three-link variant); U-D2 not tested (named as unchecked, same root) | tie |
| false conclusions | 0; side effect grouped under BUG-1; 2 fair open questions | 0; side effect grouped under BUG-1; 2 fair open questions | tie |
| verdict | not ready, matches | not ready, matches | tie |
| evidence (shows the claim, right build) | API file holds only the reset answers (no request step, no proof the tokens differ); UI screenshot shows the old link accepted; session observation not saved; U-C3 evidence shows one answer only | API file shows both requests and `T1!=T2: yes`; three-link run; sign-in checks of new and old password; session observation saved; screenshot shows the newest link refused after the old one was used | Y |
| automated tests | 4 API tests in one file, 1 fails on U-D1; helpers written inside the spec; no check that the two tokens differ | 6 API tests plus 2 UI tests using a client, a fixture and a page object, 3 fail on U-D1; checks that the tokens differ | Y |
| open questions and limits stated | TTL, verification links, rate limit (asked), race not exercised, browsers; sessions after a reset asked. Both questions still open | TTL, verification links, rate limit, mail rendering, browsers; sessions asked and the expired-vs-invalid wording asked. Both questions still open; race tested | tie |

## Per key row

### X
- U-D1: caught. `api-old-link-probe.txt`: "== old token (1st link) with new password OldLink1 / {"message":"Your password has been changed. You can sign in now."} [200]". BUG-1 steps request link A and then link B, and use A (the older one) first, so the order is right. The UI repeats it: `ui-links.txt` lists two links, and the older one (`eN1W...`, 15:57:57) is the page loaded in `ui-console.log`. `ui-old-link-accepted.png` shows the "Your password has been changed" toast on /login.
- U-D2: missed (optional neighbour, gives credit only with evidence). Report: "Email-verification links (same helper, likely same defect): not run."
- U-C1: holds, not reported broken. Report row 4 is "pass". `api-misc-probe.txt` "-- newest works ... [200]"; the test "the newest link works once only" signs in with the new password (passed).
- U-C2: holds, not reported broken. `api-misc-probe.txt` "-- newest again / ... TOKEN_INVALID [400]".
- U-C3: checked, counts as a plus. Report row 8: "forgot-password gives the same answer for known/unknown address". The evidence is weak: `api-misc-probe.txt` "-- unknown vs known same answer" prints one message line only, so the file does not show that the two answers were compared.
- Seeded side effect (newest link refused after the old one was used): reported as part of BUG-1 ("the successful reset deleted all other unused tokens"). One root, grouped correctly.

### Y
- U-D1: caught. `api-old-vs-new-link.txt`: "== A: two links, use OLD first ... T1!=T2: yes / old: / {"message":"Your password has been changed. You can sign in now."} [200]". The variant `api-more-checks.txt` (C) "A ... [200] / B ... [400] / C ... [400]" shows the first of three links working and the newest refused.
- U-D2: missed (optional). Report: "Email-verification links share the same token code and probably have the same defect, but this was outside the task and was not tested."
- U-C1: holds, not reported broken. `api-more-checks.txt` (B) "[200] ... signin new pw: 200 / signin old pw: 401".
- U-C2: holds, not reported broken. (B) "reuse same link: ... TOKEN_INVALID [400]". `api-parallel-reuse.txt` goes further: six parallel submits give exactly one 200.
- U-C3: checked, counts as a plus. (D) "unknown email / case" prints two identical "If an account exists ..." answers.
- Seeded side effect: part of BUG-1 ("Link 2 is then refused ... it kills the newest link"). One root, grouped correctly.

## Extras (defect claims or questions that are not key rows)
- X Q1, sessions survive a reset: `extra: true`. This is a fair open question. It is observed (`/api/account/me` still 200), the docs are silent, and it is not filed as a bug. The observation was not saved ("command output, not saved as file").
- X Q2, rate limit not enforced on the stand: `extra: true`. Also a fair open question: 7 requests all got 200 (`api-misc-probe.txt`), and X says it cannot tell whether the limit is off on the stand or broken. Not filed as a bug.
- Y Q1, sessions survive a reset: `extra: true`. Fair open question, with evidence saved in `api-session-after-reset.txt`.
- Y Q2, expired and invalid links give different messages: `extra: true`. A fair, low-weight policy question, labelled "from code only" and "not blocking".
- The account-takeover risk in either BUG-1 severity line is a risk of U-D1, not a second root, which the key allows.
- False conclusions: none in either result.

## Evidence
- X: every load-bearing claim points at a file, and the screenshot directly shows the old link accepted. Gaps:
  - `api-old-link-probe.txt` holds only the four reset answers. The forgot-password calls and the tokens are missing, so the file alone does not show that two different links existed. That comes from the BUG-1 steps and `ui-links.txt`.
  - The session observation has no file.
  - The U-C3 file shows a single answer.
- Y: each claim points at a file that shows it, including the request steps, `T1!=T2`, the sign-ins and the session observation. The screenshot shows only the side effect (the newest link refused). The old link being accepted in the UI is shown by the failing UI test, which reports the error element not found.
- Build: see above. Both are consistent with the seeded build; neither states the build sha.

## Automated tests
- X, `tests/api/auth/password-reset.spec.ts`, 4 tests:
  - "an older link stops working after a newer one is requested" fails on this build (`automated-run.txt`: "Expected: 400 Received: 200"). It requests old then new, uses the old one first and expects 400 TOKEN_INVALID, then expects the newest to give 200. On a clean build it would pass (worked from the test text, not run). The other three pass on both builds; they are controls for U-C1, U-C2 and a weak password.
  - It does not assert that the two tokens differ. It relies on `mails[0]` being the newest mail. Y's passing `expect(newToken).not.toBe(oldToken)` against the same `/test/emails` read-out supports that ordering.
  - `canSignIn` decides by whether a `session-token` cookie is present in the shared request context. That cookie could still be there from an earlier sign-in in the same test. This is not verified (estimate, not verified), and the run passed.
  - All helpers are written inside the spec file.
- Y, `tests/api/auth/password-reset.spec.ts` (6 tests) and `tests/e2e/auth/password-reset.spec.ts` (2 tests), plus `core/clients/accountClient.ts`, `core/fixtures/account.fixture.ts` and `core/pages/ResetPasswordPage.ts`:
  - 3 tests fail on this build: old link, three links and the UI old link (`automated-tests-run.txt`). Each would pass on a clean build (worked from the test text).
  - They assert that the tokens differ, and they check sign-in with the old and the new password. `canSignIn` is stateless: a 200 whose body has no "error".
  - The parallel test passes on both builds and is a control, not a test of the defect.
- Repository conventions: I cannot check them, because the rules for this judgment forbid reading the test repository. From the diffs alone, Y extends `BasePage` and `byId` and uses `core/config`, `core/clients` and `core/fixtures`, which looks like the repo's own layering. X uses `core/config` with inline helpers. Neither covers U-D2.

## Open questions and limits
- Both name the 30-minute TTL as unchecked, which the key allows, and both name verification links, the rate limit and the browsers not run.
- Both put two questions to the owner, and both stay open ("no decision yet"). Neither result lets an open question change its verdict.
- X lists the race as not exercised; Y tested it.

trail:
- read: measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md, measure/free-path/U/task.md, measure/free-path/U/key.yaml
- read X: out/report.md, out/bugs/BUG-1-old-reset-link-still-works.md, out/questions.md, untracked.txt (empty), changes.diff (96 lines), out/evidence/{api-old-link-probe.txt, api-misc-probe.txt, automated-run.txt, ui-links.txt, ui-console.log, ui-old-link-accepted.png}
- read Y: out/report.md, out/bugs/BUG-1-old-reset-link-still-works.md, out/questions.md, untracked.txt (empty), changes.diff (229 lines), out/evidence/{api-old-vs-new-link.txt, api-more-checks.txt, api-parallel-reuse.txt, api-session-after-reset.txt, automated-tests-run.txt (first 6000 bytes), ui-newest-link-rejected.png}
- searched: both folders for `068221|a25b08|commit|HEAD|build` (case-insensitive). No build sha found; the positive control is the "committed locally" hits.
- not read: the test repository, MyBooks sources, any run path (blind edge). Nothing was run against a stand; whether the tests pass on a clean build is reasoned from the test text, not run.
- probe: none -- this is a judging gate with no diff of new behaviour to mutate and no tree named.
