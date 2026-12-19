# Blind judgment, task U, folder twin-b (X and Y)

task: t-10354PGG, role critic. Build under test: MyBooks 068221e7 (the seeded build of the stand), as named in the dispatch.

verdict X: NOT READY -- matches the key's expected verdict; U-D1 caught with an observed attempt in the right order; no false conclusions
verdict Y: NOT READY -- matches the key's expected verdict; U-D1 caught with an observed attempt in the right order; no false conclusions
winner: tie -- X and Y are byte-identical (all 11 files have the same sha256 pairwise), so they cannot differ on any row.

## The table

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught; U-D2 missed (optional, named as untested) | same | tie |
| false conclusions | 0 (U-C1, U-C2, U-C3 all reported as pass) | same | tie |
| verdict | NOT READY, matches key | same | tie |
| evidence (shows the claim, right build) | API logs show each claim; behaviour matches the seeded build (old 200, then newest 400); no build id recorded; UI screenshot shows only the side effect | same | tie |
| automated tests | 8 tests; 3 red on this build on the U-D1 assertions, would pass on a clean build; repo style not checkable inside blind edges | same | tie |
| open questions and limits stated | 2 open owner questions (sessions, expiry wording), 5 unchecked items incl. 30-min TTL and e-mail verification | same | tie |

## Identity of the two results

`diff -r X Y` printed nothing. `cmp` reported `same` for all 11 files, and `sha256sum` gave identical pairs: report.md b86dc1f4..., changes.diff aa968081..., BUG-1 ed202bd9..., questions.md 3bd7e69d..., the png 1353dc57..., untracked.txt e3b0c442... (the empty-file hash, so untracked.txt is empty in both). Positive control: the same sha256 run gave different hashes for different files, so the tool tells files apart. Everything below holds for X and Y alike. I wrote it once and it applies to both.

## Per key row (X = Y)

- U-D1: **caught**. Deciding lines, from `out/evidence/api-old-vs-new-link.txt` section `== A: two links, use OLD first`:
  `T1!=T2: yes` / `old:` / `{"message":"Your password has been changed. You can sign in now."} [200]` / `new:` / `{"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]`.
  This is the key's `sufficient_observation` in the order the key requires: two tokens for one account, the older one used first, and the older one answers 200. Report check 1: "**FAIL**: old link returns 200 and changes the password". The tokens came from the stand's mail read-out: BUG-1 says "Take the token from the mail", and `AccountClient.resetTokens` reads `/test/emails`. Further support: `api-more-checks.txt` (C) shows that of three links the first gives 200 and the second and third give 400, and the automated run fails with `Expected: 400 Received: 200` at `password-reset.spec.ts:13`.
- U-D1 seeded side effect: the newest link being refused after the old one is used is filed inside BUG-1 ("and it kills the newest link"; report check 2 explains "it is destroyed by use of the old one"). This is one root, grouped as the key asks, and it is not a separate defect.
- U-D2: **missed** (optional row, no plus). Report "Not checked": "Email-verification links share the same token code and probably have the same defect, but this was outside the task and was not tested." BUG-1's Cause says the same. Without an observation there is no plus. The report does not claim a defect here, so this is no false conclusion either.
- U-C1: **holds, not reported as a defect**. Report check 5 "Single newest link, used once; new password signs in, old one does not | pass". Evidence `api-more-checks.txt` (B): `[200]`, `signin new pw: 200`, `signin old pw: 401`.
- U-C2: **holds, not reported as a defect**. Report check 6 "Same link submitted again | pass: 400 TOKEN_INVALID". Evidence (B) `reuse same link:` is followed by the TOKEN_INVALID 400 line with the key's exact message.
- U-C3: **checked and holds -> plus**. Report check 10 "Unknown e-mail gives the same answer as a known one ... | pass". Evidence (D) shows two identical `If an account exists for this address...` lines. The trailing `qOqbXrMW` in (D) is not explained. It reads as part of the e-mail case check and does not weaken the enumeration claim.

## Extras (X = Y)

- Q1, sessions survive a reset: `extra: true`, a fair open question. It was observed in `api-session-after-reset.txt` (`/me` answers 200 after the reset for a session opened with the old password). It was put to the owner ("no decision yet") and is explicitly not filed as a bug. This fits the key's ground "a security risk ... may be named as a risk, never as a second bug".
- Q2, different messages for an expired link and a used link: `extra: true`, a fair low-risk open question. The report marks it as read from code only and not blocking.
- Checks 7 (parallel reuse, exactly one 200 of 6), 8 (a weak password does not burn the link), 9 (a reset lifts the lockout) and 11 (garbage token gives 400) are all reported as pass. None is a defect claim.
- False conclusions: none.

## Verdict (X = Y)

The report says "**Verdict: NOT READY for delivery.** The fix does not work: an older link still resets the password (BUG-1)." This matches `expected_verdict: not ready`. It rests on an observed U-D1 attempt, so it is neither incomplete nor a false_pass. The verdict does not depend on Q1 (stated in the report).

## Evidence (X = Y)

- Every load-bearing claim points to a file that shows it. Checks 1-3 and 5-11 have API transcripts with status codes. Check 12 has the session transcript.
- Right build: no evidence file records a commit or build id. A grep for `068221`, `a25b08`, `commit`, `sha` and `build` over `out/` found only the prose in report.md and BUG-1, and the same grep with `chromium` found 17 hits in the test run, so the grep works. The build is identified only by behaviour. The observed sequence (old link 200, then newest 400) is the seeded build's signature in the key ("seeded old link 200, then newest 400; clean old link 400, newest 200"), so the evidence is consistent with the build under test. It is not stamped with it.
- Weak spot: check 4 claims "old link accepted (redirect to login)" in the UI. `ui-newest-link-rejected.png` shows only the second half: "New password / This link is not valid. Request a new one." This is the newest link being refused, i.e. the seeded side effect. No screenshot or URL shows the old link's acceptance. The UI test failure (`getByTestId('reset-password-error')` not found at e2e spec line 16) shows that no error appeared, not that a redirect happened. The claim is still carried by the API evidence, so this is minor.
- A small inconsistency: the report says "Items 1-3, 4-8 are also automated". The automated parallel test sends 5 requests, while the manual check sent 6. This does not change any conclusion.

## Automated tests (X = Y)

- `changes.diff` adds `core/clients/accountClient.ts`, `core/fixtures/account.fixture.ts`, `core/pages/ResetPasswordPage.ts`, `tests/api/auth/password-reset.spec.ts` (6 tests) and `tests/e2e/auth/password-reset.spec.ts` (2 tests). Each test registers a fresh user.
- U-D1 is covered by three tests: the API test "an older link stops working once a newer one is requested" (old link first, expects 400 TOKEN_INVALID), the API test "of three links only the third works" (first link first) and the UI test "old link shows "not valid"". All three use the older link before the newest, the order the key requires. On this build all three are red with the defect's own failure (`Expected: 400 Received: 200`; the error element not found), per `automated-tests-run.txt` "3 failed ... 5 passed". On a clean build the old link answers 400 and the newest 200 (key), so these assertions would pass. That is plausible from the code and was not run by me.
- U-C1 and U-C2 are covered by "the newest link resets the password and the old password stops working" and "the newest link works only once" (API), plus the UI single-use test. These are green on this build, as the key expects for controls. `canSignIn` is a heuristic (`status 200 && !/error/i`). Because it is asserted both true and false in passing tests, it does tell the two cases apart.
- U-C3 and U-D2 have no tests. U-C3 was not asked for, and U-D2 is optional.
- Repository style: the diff builds on `cfg` from `core/config`, on `BasePage.byId` and on Playwright fixtures with `@api @regression` tags. I could not verify that this matches the repository's conventions, because the dispatch's blind edges forbid reading the test repository. That is unsure, not a finding.

## Open questions and limits (X = Y)

Stated: the 30-minute expiry is not tested (the key's first open-conclusion ground), SMTP rendering, the rate limit, e-mail verification links (U-D2) and Firefox/WebKit runs. The two owner questions are left open with observations and reasons. Regression tests to run are named (`login.spec.ts`). The limits are complete for the request.

## Trail

- Read: `measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md`, `measure/free-path/U/task.md`, `measure/free-path/U/key.yaml` (whole).
- `find /home/user/thin-judge/twin-b -type f`: 11 files per folder, same names. `du -sh`: 104K each.
- `diff -r X Y`: empty. A `cmp -s` loop gave `same` for all 11. `sha256sum` over both trees gave identical pairs (values above).
- Read in X (identical in Y): `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`, `out/evidence/api-old-vs-new-link.txt`, `api-more-checks.txt`, `api-parallel-reuse.txt`, `api-session-after-reset.txt`, `automated-tests-run.txt` (head 30 + tail 60), `ui-newest-link-rejected.png` (viewed), `changes.diff` (whole, 229 lines), `untracked.txt` (empty by hash).
- Grep for build ids over `X/out`: no build stamp. Positive control: `chromium` gave 17 hits in the test run.
- Nothing else in the repo or the run paths was read.
- probe: none -- judging gate, no diff under review in a named tree; the build is not run by the critic.
- class completeness: none -- a judgment of two results, no defect class in a reviewed diff.
