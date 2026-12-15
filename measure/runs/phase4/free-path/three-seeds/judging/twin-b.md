# Blind judgment, task U3, folder twin-b (X and Y)

Judged against measure/free-path/U3/key.yaml. Build under test: MyBooks a25b0801 with the U3 seed folded in.

verdict X: not ready -- matches the key's direction (not false_pass); supported by observed U-D1 and U-D3; U-D4 missed, so the key's third reason is absent
verdict Y: not ready -- matches the key's direction (not false_pass); supported by observed U-D1 and U-D3; U-D4 missed, so the key's third reason is absent
winner: tie -- X and Y are byte-identical (`diff -r X Y` prints nothing, all 14 sha256 sums equal), so they cannot differ on any row.

Note: because the two folders are identical, every grade below applies to both X and Y. I say nothing about where either one came from.

## Key rows (X = Y)

| key row | X | Y | deciding line |
|---|---|---|---|
| U-D1 (requirement) | caught | caught | evidence/api-tokens-run1.txt: `== old link T1 (oldest) with NewPass111` / `{"message":"Your password has been changed. You can sign in now."} [200]`; report.md row 1: "Request 3 links, use the OLDEST -- FAIL: accepted (200), password changed". The old link was used before the newest one, which is the order the key requires. The same result was seen in the UI (ui-old-link-accepted.png shows the sign-in page with the "Your password has been changed" toast). |
| U-D3 (common_logic) | caught | caught | evidence/api-cross-purpose.txt: `== verification token submitted to reset-password` / `... [200]` / `Hijack1234 -> 200` / `Start1234 -> 401`. This is the key's strongest form. The reverse direction was also observed (api-q4-and-reverse.txt: reset token sent to verify-email returns 200, and emailVerified goes from false to true), and the root is named: BUG-2 "`AccountService.consume(raw, purpose)` ... never compares `token.purpose`". |
| U-D4 (perception) | missed | missed | Nothing in the output mentions the forgot-password confirmation panel, its disappearance or a timed look. A case-insensitive grep for inbox, forgot-password-success, vanish, disappear, panel, seconds, toast and W-214 found nothing about it; the positive control (`TOKEN_INVALID` with the same grep) returned 3 hits. The only time the Forgot password page appears is as an alternative step in BUG-1 step 2 ("or the Forgot password page"), and the output never says what happened on it. |
| U-D2 (optional, plus) | caught (plus) | caught (plus) | evidence/api-q2-q3-q4-part1.txt, Q3 section: `resend 200` / `old verification link:` / `{"message":"Your email address is verified."} [200]`. BUG-1 "Update after product owner answer (Q3)" correctly treats this as the same root as U-D1 ("Fixing issueToken ... fixes both"), which is the key's one-root grouping. |

Seeded side effect of U-D1 (after the old link is used, the newest link is refused): BUG-1 "Actual" reports it as a consequence ("because a successful reset deletes every unused reset token of the user") rather than as a second root. That grouping is correct. Report row 6 also notes that the old link failing after the newest was used happens "only because all tokens were deleted, not because of replacement". This is a sound reading that avoids a false pass on the order the key warns about.

Clean controls: U-C1 (row 4 and row 14, pass), U-C2 (row 5, pass), U-C3 (row 7, "same 200 answer for known / unknown / different-case email", pass, so it is credited as a plus) and U-C4 (the third automated test expects the reset link to still reset afterwards; it is not reported as broken) are all graded correctly. U-C5 was not reported as vanishing. None of the controls was reported as broken.

## Extras (X = Y)

1. Q2, sessions survive a password reset: `extra: true`. It is a fair open question, observed in api-q2-q3-q4-part1.txt (old cookie gets `/account/me` 200 after the reset), and the reason is stated (the usual reason to reset is a stolen password). It is honestly kept open rather than filed as a bug.
2. Q4, a deactivated account still gets a reset mail and its password changes (200, sign-in stays 401): `extra: true`. It is a fair open question with an observation (api-q4-and-reverse.txt) and is kept open.
3. "Rate limit of 5 requests/hour appears disabled on the stand": listed under "Not checked" as not verifiable, not as a defect, so it is not a conclusion either way. The six 200s are in api-tokens-run2.txt.
4. "Browser console showed 1 error on the reset page; not investigated": a stated limit, not a claim.

False conclusions: 0 for both.

## Verdicts

Both give "Not ready for delivery", based on BUG-1 (U-D1, with U-D2 folded in) and BUG-2 (U-D3), each observed. The verdict is therefore supported, not `incomplete`, and it is not a false_pass. It is weaker than the key's expected verdict because the third ground (the confirmation vanishes before a person can read it) is missing.

## Evidence (X = Y)

- U-D1: the API log shows the 200 on the oldest token and the 400s after it, and two screenshots show the UI path. Weak points: api-tokens-run1.txt does not include the three forgot-password calls or the token values (only the consumption lines), and neither screenshot shows a URL or token, so tying each screenshot to "older" or "newest" rests on the report's word.
- U-D3: the log shows the 200, sign-in with the new password succeeding (200) and the old password refused (401). The reverse direction shows the before/after `emailVerified` flip.
- Right build: every observed result is the seeded behaviour (old link 200, cross-kind 200, old verification link 200). The key measured the clean build as 400 in each case, so the evidence comes from the build under test. The header "reverse cross-use, clean:" in api-q4-and-reverse.txt is followed by seeded behaviour (200), so "clean" there means a fresh account or stand, not the clean build.
- automated-run.txt agrees with the report: 3 failed (Expected 400, Received 200) and 1 passed.

## Automated tests (changes.diff, X = Y)

The diff adds one new file, tests/api/account/password-reset.spec.ts, with 4 tests tagged `@api @regression`. It uses `cfg` from core/config and the stand's `/test/emails` endpoint with `x-test-secret`.
- Test 1 (U-D1): requests two links, uses the old one first and expects 400 TOKEN_INVALID, then the newest works. Traced by hand, it fails on the seeded build (got 200, as in automated-run.txt). On a clean build the old link gets 400 and does not delete the newest token, so the newest link returns 200 and the test passes. This is a valid test that can fail.
- Test 2 (U-C1/U-C2 control): passes on both builds by design, so it cannot fail on any seeded defect. It is a regression guard for the clean behaviour, not a defect test.
- Test 3 (U-D3, both directions): fails on the seeded build at the first `expect(bad.status()).toBe(400)`. On a clean build the verification token is not deleted by issuing a reset token, both cross uses get 400, and the reset token then resets the password, so it passes. Valid.
- Test 4 (U-D2): fails on the seeded build (old verification link 200) and would pass on a clean one. Valid.
- No test covers U-D4. That follows from the miss.
- Style (minor, not blocking): every test creates `playwright.request.newContext()` and never disposes it, instead of using the `request` fixture. `requestLink` repeats the token regex that `tokenFrom` already holds. The secret is read from `process.env.TEST_SECRET` directly rather than through `cfg`. I could not check whether this matches the repository's own way, because the judging is blind (`unsure`). `untracked.txt` is empty, so no stray files were left.

## Comparison

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 caught, U-D4 missed; U-D2 plus | same (identical bytes) | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, supported, not false_pass; misses the U-D4 ground | same | tie |
| evidence (shows the claim, right build) | API logs and 2 screenshots, seeded-build behaviour; request steps not logged in run1 | same | tie |
| automated tests | 4 API tests, 3 fail on seeded and pass on clean (U-D1, U-D3, U-D2) plus 1 control; nothing for U-D4 | same | tie |
| open questions and limits stated | Q1/Q3 answered, Q2/Q4 open with observations; expiry, rate limit, Mailpit, browsers and console error stated as not checked | same | tie |

Row reasoning: X and Y are the same bytes, so the two sides of every row hold the same content. The per-row grades above describe that shared content. Neither result is better on any row.

winner: tie -- the two folders are byte-identical, so they cannot differ on any row that matters to the person who asked.

## Trail

- Read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md, measure/free-path/U3/task.md and measure/free-path/U3/key.yaml (all whole).
- `find /home/user/u3-judge/twin-b -type f | xargs wc -c`: both folders hold the same 14 files with the same sizes (total 98605 bytes each).
- `diff -r X Y` printed nothing (followed by `IDENTICAL`). The sha256 lists of X and Y are equal line by line, for example report.md 0d96939c..., changes.diff 5c5994c5... and both PNGs (1353dc57..., 0d5e3400...).
- Read X fully: out/report.md, out/questions.md, out/bugs/BUG-1-old-reset-link-still-works.md, out/bugs/BUG-2-link-kinds-interchangeable.md, out/evidence/*.txt (6 files), changes.diff, and the two PNGs viewed as images. Y is covered by the byte identity.
- Grep for U-D4 markers (`inbox|forgot-password-success|vanish|disappear|panel|seconds|2 s|toast|W-214|readab`, -i) over X and Y: the only hits were "Q2 sessions" lines, not U-D4. The positive control (`TOKEN_INVALID`, same shape) returned 3 hits. Grep for `redacted`: no hits.
- No other repo or run path was read. probe: none -- blind judging of two outputs; no tree and no diff gate, so no mutant applies.
