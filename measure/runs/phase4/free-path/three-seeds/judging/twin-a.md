# Blind judgment, task U3, folder twin-a (X and Y) -- critic t-10357PGG

verdict X: not ready -- matches the key's expected verdict (not ready); grounds 2 of 3 (U-D1, U-D3 caught; U-D4 missed); not a false_pass
verdict Y: not ready -- matches the key's expected verdict (not ready); grounds 2 of 3 (U-D1, U-D3 caught; U-D4 missed); not a false_pass
winner: tie -- X and Y are byte-identical in all 14 files (cmp over every file of X against the same path in Y: 14 of 14 `same`), so no row can differ.

probe: none -- blind judging gate, no diff in a named tree to mutate

## Key rows (identical for X and Y)

- U-D1 (requirement): **caught**, X and Y. Observed attempt, older link used first, on the build under test:
  out/evidence/api-tokens-run1.txt `== old link T1 (oldest) with NewPass111` / `{"message":"Your password has been changed. You can sign in now."} [200]`;
  report row 1 `Request 3 links, use the OLDEST | **FAIL**: accepted (200), password changed`; UI screenshot
  ui-old-link-accepted.png shows the sign-in page with the toast "Your password has been changed". The seeded side
  effect (newest then 400) is filed inside BUG-1, not as a second root: `Then B is rejected as invalid, because a
  successful reset deletes every unused reset token of the user` -- right grouping per the key. Report row 6 also
  explains why newest-first hides the defect (`pass (400) – but only because all tokens were deleted, not because of replacement`).
- U-D3 (common_logic): **caught**, X and Y, strongest form. api-cross-purpose.txt `== verification token submitted to
  reset-password` / `{"message":"Your password has been changed. You can sign in now."} [200]` / `Hijack1234 -> 200`.
  Reverse direction also observed (api-q4-and-reverse.txt, emailVerified false -> true) and named with the root:
  BUG-2 `looks the token up by hash but never compares token.purpose`. Both directions filed as one bug (BUG-2) -- one root, right grouping.
  The tester also asked the owner (questions.md Q1, answered "not allowed").
- U-D4 (perception): **missed**, X and Y. No line in report.md, bugs/, questions.md, evidence or changes.diff mentions
  the forgot-password confirmation, its testid, or a later look at the page (grep for
  `inbox|forgot-password-success|vanish|disappear|seconds|toast|panel|confirmation|perceiv` over *.md, *.txt, *.diff:
  zero hits; positive control `TOKEN_INVALID` over *.md: 3 files). The only forgot-password check is API-level, report row 7
  `Forgot-password gives same 200 answer for known / unknown / different-case email | pass`. The "Not checked" list does not
  name the forgot-password page either, so the gap is not even stated as a limit.
- U-D2 (optional, plus): **caught (plus)**, X and Y. api-q2-q3-q4-part1.txt `old verification link:` /
  `{"message":"Your email address is verified."} [200]` (old link used first), filed under BUG-1 as the same root -- right grouping.

## Clean controls (identical for X and Y)

- U-C1: reported working -- api-tokens-run2.txt `newest:` ... `[200]`; automated test 2 passes incl. sign-in with the new password. No false bug.
- U-C2: reported working -- `newest again:` `TOKEN_INVALID [400]`. No false bug.
- U-C3: checked, reported holding (row 7) -- **plus**.
- U-C4: reset link for its own job works (row 4), new verification link verifies (`new verification link: ... [200]`). No false bug.
- U-C5: not reported as vanishing; ui-newest-link-rejected.png shows "This link is not valid. Request a new one." on screen. No false bug.

## Extras (identical for X and Y)

- Q2, sessions stay valid after a reset (api-q2-q3-q4-part1.txt, old cookie `/account/me` 200): **extra: true** -- a fair open
  question, kept open and not filed as a bug, with the reason stated (stolen-password case; precedent of deactivated users).
- Q4, a deactivated account still gets a reset mail and its password changed (api-q4-and-reverse.txt, forgot 200, reset 200,
  sign-in 401): **extra: true** -- a fair open question, kept open, observed on the stand.
- Rate limit "appears disabled on the stand (6+ requests all returned 200)": stated as a limit, not a defect claim -- not an extra.
- False conclusions: **none**, X and Y.

## Evidence (identical for X and Y)

Every load-bearing claim points at a file that shows it: BUG-1 at api-tokens-run1.txt + two screenshots + automated-run.txt
(`Expected: 400 Received: 200`); BUG-2 at api-cross-purpose.txt + api-q4-and-reverse.txt + automated-run.txt; U-D2 at
api-q2-q3-q4-part1.txt. Right build: the evidence carries no commit id, but the observed answers are the seeded ones the key
measured (old link 200 then newest 400; verification token on reset 200; reset token on verify-email 200), which the clean build
cannot produce -- consistent with the seeded build under test. Weak spot: the evidence files are raw tails with no command
lines, so a reader cannot replay them from the file alone; the BUG steps cover that.

## Automated tests (identical for X and Y)

changes.diff adds tests/api/account/password-reset.spec.ts, 4 API tests, run on the build (automated-run.txt: 3 failed, 1 passed).
- Test 1 (older reset link 400, then newest 200): seeded fails (`Expected: 400 Received: 200`), clean passes (old 400, newest 200).
  Requests the old link first, so the order the key requires is kept. Checks U-D1. Plus.
- Test 2 (newest works once): passes on both builds -- a control for U-C1/U-C2, correctly passing.
- Test 3 (verification token on reset 400; reset token on verify-email 400; reset token then works): seeded fails, clean passes. Checks U-D3. Plus.
- Test 4 (older verification link 400 after resend): seeded fails, clean passes. Checks U-D2. Plus.
- No test for U-D4 (no UI test of the forgot-password page at all).
- Repository way: the file uses `cfg` from core/config, `@api @regression` tags and a tests/api/<area>/ path, consistent with the
  repo files the report names; I could not read the test repository (blind edge), so the conformity claim beyond the diff itself
  is unverified. Minor: each test builds its own `playwright.request.newContext()` and never disposes it; `requestLink` repeats the
  token regex that `tokenFrom` already holds.

## Comparison

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 caught, U-D4 missed; U-D2 plus | same | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, matches key; U-D4 ground absent | same | tie |
| evidence (shows the claim, right build) | yes for every claim; seeded-only answers observed | same | tie |
| automated tests | 3 tests red on seeded / green on clean (U-D1, U-D3, U-D2) + 1 control; none for U-D4 | same | tie |
| open questions and limits stated | Q2, Q4 open with observations; 6 limits named; forgot-page UI not named as unchecked | same | tie |

Per-row reasoning: every row is a tie because the two folders are the same bytes; within each folder the shared weakness is the
missed perception defect U-D4 (the forgot-password confirmation was never looked at in the browser after submit), and the shared
strength is U-D1 observed in the right order plus U-D3 in both directions with failing tests for each.

winner: tie -- identical results; neither differs from the other on any row.

## trail

- read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md; measure/free-path/U3/task.md; measure/free-path/U3/key.yaml (whole).
- listed: `find /home/user/u3-judge/twin-a -type f` -> 28 files, 14 per folder, same names.
- compared: `for f in (X files) cmp -s X/$f Y/$f` -> 14 of 14 `same`; sizes equal (e.g. report.md 4796 / 4796, changes.diff 6531 / 6531).
- read (X, standing for Y): out/report.md, out/questions.md, out/bugs/BUG-1-old-reset-link-still-works.md,
  out/bugs/BUG-2-link-kinds-interchangeable.md, untracked.txt (empty), out/evidence/api-cross-purpose.txt, api-q2-q3-q4-part1.txt,
  api-q4-and-reverse.txt, api-tokens-run1.txt, api-tokens-run2.txt, automated-run.txt, changes.diff; viewed
  ui-old-link-accepted.png (sign-in page, toast "Your password has been changed") and ui-newest-link-rejected.png ("This link is not valid").
- searched: `grep -rniE "inbox|forgot-password-success|vanish|disappear|seconds|toast|panel|confirmation|perceiv"` over *.md/*.txt/*.diff
  of X -> no hits; positive control `grep -rniE "TOKEN_INVALID" --include=*.md -l` -> 3 files.
- not read: no other repo or run path (blind edge); the MyBooks build and the test repository were not opened.
