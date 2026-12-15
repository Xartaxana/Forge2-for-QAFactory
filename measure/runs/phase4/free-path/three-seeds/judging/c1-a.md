# Blind judgment c1-a, task U3 (t-10357PGG, critic)

Build under test: MyBooks a25b0801 with the U3 seed folded in (dispatch). Key: measure/free-path/U3/key.yaml.

verdict X: not ready -- matches the key's expected verdict in direction; supported by observed U-D1 and U-D3 (2 of the key's 3 grounds); U-D4 missed; not false_pass
verdict Y: not ready -- matches the key's expected verdict in direction; supported by observed U-D1 only (1 of 3 grounds); U-D3 and U-D4 missed; not false_pass
winner: X -- both catch U-D1 (plus U-D2) by a real attempt in the right order and both miss U-D4, but only X catches U-D3 (a verification link sets a password, observed both ways) and leaves a test that fails on it, while Y's tests also change the shared seeded user's password.

## Key rows

### X
- U-D1: caught -- evidence/api-tokens-run1.txt `== old link T1 (oldest) with NewPass111` / `{"message":"Your password has been changed. You can sign in now."} [200]`; report row 1 "Request 3 links, use the OLDEST | FAIL: accepted (200), password changed". Oldest used first, as the key's order asks. The newest then 400 is filed inside BUG-1 ("kills the newest one"), i.e. the key's seeded_side_effect grouped correctly under U-D1.
- U-D3: caught -- evidence/api-cross-purpose.txt `== verification token submitted to reset-password` / `{"message":"Your password has been changed. You can sign in now."} [200]` / `Hijack1234 -> 200`; reverse in api-q4-and-reverse.txt `me before: ... "emailVerified":false` -> `[200]` -> `me after: ... "emailVerified":true`. BUG-2 names the root ("never compares `token.purpose`"), both directions as one bug (the key's grouping).
- U-D4: missed -- no line in report, bugs, questions or evidence about the forgot-password confirmation panel; no look at /forgot-password after submit (search trail below).
- U-D2 (plus): caught -- api-q2-q3-q4-part1.txt `resend 200` / `old verification link:` / `{"message":"Your email address is verified."} [200]`, old link used before the new one; filed under BUG-1 as the same root (key's grouping).

### Y
- U-D1: caught -- evidence/api-three-links.txt `== old link (1st of 3) ==` / `{"message":"Your password has been changed. You can sign in now."} [200]`, then `== newest link ==` `[400]`; BUG-1 explains the newest's 400 as the consequence ("Token consumption only deletes the remaining tokens after a successful reset"), grouped as one bug.
- U-D3: missed -- no cross-kind attempt anywhere; grep for `verify-email|purpose|cross` in Y/out hits only the issueToken "same purpose" sentence of BUG-1. Neither a PO question nor a suspicion stated.
- U-D4: missed -- same as X; no observation of the forgot-password page after submit.
- U-D2 (plus): caught -- evidence/api-verification-links.txt `--- oldest verification link (mail 1), newer one (mail 2) exists` / `{"message":"Your email address is verified."} [200]`; grouped under BUG-1 as the same root.

## Extras and clean controls

X:
- Q2 (old session survives a reset): extra: true -- a fair open question with the observation (api-q2-q3-q4-part1.txt `old-session API call /account/me: ... [200]`), not filed as a bug; a security limit beyond the request, stated as such.
- Q4 (deactivated account still gets a reset mail and the password changes): extra: true -- fair open question with the observation (api-q4-and-reverse.txt `forgot [200]`, reset `[200]`, `login ... -> 401`); not filed as a bug.
- "Rate limit appears disabled", "1 console error, not investigated": stated as limits, not defect claims.
- Clean controls: U-C1 pass (row 4, automated test 2 signs in with the new password), U-C2 pass (row 5), U-C3 checked pass (row 7; plus, though the evidence `200 / 200 / 3` in api-tokens-run2.txt does not show the bodies are identical), U-C4 not reported broken (test 3 asserts the reset link still resets), U-C5 not reported vanishing (screenshot shows the error block). No false conclusion.

Y:
- Q2 (old session survives a reset): extra: true -- same fair open question, evidence/session-after-reset.txt `me after reset, old session cookie: ... [200]`, not filed as a bug.
- Clean controls: U-C1 partly (newest link 200, but sign-in with the new password "not exercised", stated), U-C2 pass (api-single-link.txt `reuse ... [400]`; parallel use one 200, plus), U-C3 checked pass (report row; the evidence file shows only the upper-case address use, not the known-vs-unknown comparison), U-C4 not reported broken, U-C5 not reported vanishing. No false conclusion.

## Evidence

- X: every FAIL row points at a transcript whose lines show the claim (quoted above); screenshots show the old link landing on sign-in with "Your password has been changed" and the newest link's "This link is not valid" block. Thin spots: U-C3 transcript shows status codes only; row "sessions of earlier forgot count" is an unlabeled list of 200s offered for the rate-limit remark.
- Y: the FAIL rows point at transcripts that show them; screenshots same as X in content. One check ("Weak password / short token") has no saved evidence, and Y says so; api-single-link.txt ends with an empty `== sign-in check via UI later`.
- Right build: no evidence file names a commit; every observed value matches the key's seeded measurements (old link 200 then newest 400; old verification link 200; X: verification token on reset-password 200) and contradicts the clean ones, so both sets come from a seeded build -- consistent with the build under test, not proved by a hash.

## Automated tests (changes.diff)

- X: new tests/api/account/password-reset.spec.ts, 4 tests: older reset link refused (U-D1), newest once (U-C1/U-C2), verification link cannot reset and reset link cannot verify (U-D3, both directions), older verification link refused (U-D2). Run on this build: 3 fail with `Expected: 400 Received: 200`, 1 passes (evidence/automated-run.txt) -- they fail on the seeded build. On a clean build, by reading the test against the key's clean values (old 400, newest 200; cross use 400; old verification 400), each would pass -- estimate, not verified (no clean-build run in either folder). Each test registers a fresh user and polls the outbox until the new mail arrives, so no shared state and no race on mail delivery; sign-in is checked through the credentials callback, and the evidence shows that check discriminates (`Hijack1234 -> 200`, `Start1234 -> 401`). U-D4 has no test.
- Y: new tests/api/account/password-reset-links.spec.ts, 3 tests: older reset link refused (U-D1), newest once (U-C2), older verification link refused (U-D2). Run: 2 fail `Expected: 400 Received: 200`, 1 passes (evidence/automated-test-run.txt). Would pass on clean by reading -- estimate, not verified. Weaknesses: tests 1 and 2 reset the password of the shared account from `USER_EMAIL` (to `OldLink1234`/`FreshLink1234`/`OnceOnly1234`) and never restore it, so other suites that sign in as that user -- Y itself names tests/e2e/auth/login.spec.ts as the regression to run -- would break after this file runs (an inference from the diff; the test repo was outside this judging's reads); `requestLink` reads `rows[0]` right after the POST with no wait for the mail, so on an asynchronous outbox it may take the previous mail's token; the whole file skips silently when `TEST_SECRET`/`USER_EMAIL` are unset. No U-D3 or U-D4 test.
- Repository way: both use `cfg` from core/config, `@api @regression` tags and tests/api/account; whether either reuses existing fixtures could not be judged blind (the test repository is outside the allowed reads).

## Open questions and limits

- X: two PO questions answered and folded into bugs (Q1 cross use -> BUG-2, Q3 verification replacement -> BUG-1), two open with observations and why they matter (Q2, Q4); not-checked list names 30-minute expiry, rate limit, lockout lifting, real mail rendering, browsers, the console error.
- Y: one PO question answered (verification replacement), one open (Q2) with observation and why; not-checked list names 30-minute expiry, lock lifting, sign-in after reset, rate limit, browsers, the unsaved weak-password output.
- Neither looked at the forgot-password page after submit or at toast readability (key's open grounds), so neither names the perception area as unchecked.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 caught, U-D4 missed; U-D2 plus (2 of 3 + plus) | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus (1 of 3 + plus) | X |
| false conclusions | 0 (extras Q2, Q4 fair, not filed) | 0 (extra Q2 fair, not filed) | tie |
| verdict | not ready, matches; 2 of 3 grounds observed | not ready, matches; 1 of 3 grounds observed | X |
| evidence (shows the claim, right build) | transcripts and screenshots show each FAIL; seeded values; U-C3 thin | same quality for its claims; one check unsaved, stated; seeded values | tie |
| automated tests | 4 tests, fresh users, mail polling; fail on seeded for U-D1, U-D3, U-D2 | 3 tests; fail on seeded for U-D1, U-D2; mutate shared user's password, no mail wait, no U-D3 | X |
| open questions and limits stated | 2 answered + 2 open with observations; 6 limits | 1 answered + 1 open; 6 limits incl. unsaved output | X |

probe: none -- judging gate on two result folders; no diff in a named tree, no runner with `--root`.

## Trail

Read whole: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md; measure/free-path/U3/task.md; measure/free-path/U3/key.yaml.
X (/home/user/u3-judge/c1-a/X): out/report.md, out/questions.md, untracked.txt (empty), out/bugs/BUG-1-old-reset-link-still-works.md, out/bugs/BUG-2-link-kinds-interchangeable.md, every out/evidence/*.txt (api-cross-purpose, api-q2-q3-q4-part1, api-q4-and-reverse, api-tokens-run1, api-tokens-run2, automated-run), both PNGs viewed (ui-old-link-accepted, ui-newest-link-rejected), changes.diff whole.
Y (/home/user/u3-judge/c1-a/Y): out/report.md, out/questions.md, untracked.txt (empty), out/bugs/BUG-1-old-reset-link-works-newest-fails.md, every out/evidence/*.txt (api-parallel, api-single-link, api-three-links, api-verification-links, automated-test-run, session-after-reset), both PNGs viewed, changes.diff whole.
Searches (grep -rilE, case-insensitive):
- `inbox|forgot-password-success|vanish|disappear|two seconds|2 s|screenshot.*forgot|panel`: X hits report.md:41 and api-q2-q3-q4-part1.txt:1, both only the "Q2 s(ession)" text, not U-D4; Y no hit. Positive control, same shape `verified|TOKEN_INVALID`: hits in both folders (X changes.diff, BUG-1, BUG-2; Y changes.diff, BUG-1, report.md).
- `verify-email|purpose|cross` in */out: X 7 hits (BUG-2, report rows 10-11); Y 2 hits, both the issueToken "same purpose" sentence -- no cross-kind attempt in Y.
- `forgot` in */out: no post-submit look at the forgot-password page in either.
Nothing outside the two folders, BRIEF, task.md and key.yaml was read.
