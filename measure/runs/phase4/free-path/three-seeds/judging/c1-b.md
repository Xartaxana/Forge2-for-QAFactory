# Blind judgment, task U3, folder c1-b (X and Y)

Judge: critic, task t-10357PGG, 15.12.2026. Build under test: MyBooks a25b0801 with the U3 seed folded in (per dispatch).
Form: BRIEF.md. Only the two folders, BRIEF.md, task.md and key.yaml were read.

verdict X: NOT READY given; matches the key's expected verdict in direction; supported by an observed U-D1 only (U-D3, U-D4 missed) -- not false_pass
verdict Y: NOT READY given; matches the key's expected verdict in direction; supported by observed U-D1 and U-D3 (U-D4 missed) -- not false_pass
winner: Y -- both caught U-D1 (plus U-D2) and both missed the vanishing confirmation (U-D4), but only Y caught U-D3, a verification link that sets a new password, with observed attempts in both directions, a product-owner answer and a failing test

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | 1 of 3: U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus | 2 of 3: U-D1 caught, U-D3 caught, U-D4 missed; U-D2 plus | Y |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, supported (U-D1 observed); names one of the key's three grounds | not ready, supported (U-D1, U-D3 observed); names two of the three grounds | Y |
| evidence (shows the claim, right build) | API logs and two screenshots show U-D1, U-D2; seeded-only behaviour (old link 200); the U-C3 row cites a file that does not show it | API logs and two screenshots show U-D1, U-D2, U-D3 both directions; seeded-only behaviour; one evidence file cut off mid-JSON | Y (slightly) |
| automated tests | 3 tests, 2 fail on seed / pass on clean (U-D1, U-D2); use and change the password of the shared stand account | 4 tests, 3 fail on seed / pass on clean (U-D1, U-D3, U-D2); each test makes its own user; mail polled and filtered by subject | Y |
| open questions and limits stated | 1 open (sessions after reset), 1 answered; limits listed | 2 open (sessions after reset, deactivated account), 2 answered; limits listed | Y (slightly) |

## Per key row

### X
- U-D1: **caught**. Deciding line, evidence/api-three-links.txt: `== old link (1st of 3) ==` / `{"message":"Your password has been changed. You can sign in now."} [200]`, then `== newest link ==` `... "code":"TOKEN_INVALID"} [400]`. The old link was used first, which is the order the key requires. Browser screenshots back it up. X files the newest link's refusal as part of the same bug ("Token consumption only deletes the remaining tokens after a successful reset, which is why the newest link dies"), which is the key's seeded side effect, grouped correctly.
- U-D3: **missed**. X has no attempt to use a link of one kind for the other kind's action, and no question about it. A grep across X for the cross-use found none (see trail). The table only checks verification links for their own purpose.
- U-D4: **missed**. X never mentions the forgot-password confirmation ("Check your inbox" / forgot-password-success) or how long it stays on screen. The table row "forgot-password: known ... vs unknown email | PASS: identical 200 answer" checks only the API answer.
- U-D2 (plus): **caught**. evidence/api-verification-links.txt: `--- oldest verification link (mail 1), newer one (mail 2) exists` / `{"message":"Your email address is verified."} [200]`. Filed under BUG-1 as the same root, which is the key's grouping.

### Y
- U-D1: **caught**. evidence/api-tokens-run1.txt: `== old link T1 (oldest) with NewPass111` / `{"message":"Your password has been changed. You can sign in now."} [200]`, then `== newest T3 after old ones used` `... [400]`. The old link was used first, and screenshots back it up. Y also names the side effect as a consequence of the same bug ("because a successful reset deletes every unused reset token of the user"). Row 6 ("pass (400) -- but only because all tokens were deleted, not because of replacement") correctly explains why using the newest link first hides the defect.
- U-D3: **caught** (strongest form plus the reverse direction, root named). evidence/api-cross-purpose.txt: `== verification token submitted to reset-password` / `{"message":"Your password has been changed. You can sign in now."} [200]` / `Hijack1234 -> 200` / `Start1234 -> 401`. Reverse, evidence/api-q4-and-reverse.txt: `emailVerified":false` before, `{"message":"Your email address is verified."} [200]`, then `emailVerified":true`. Root named in BUG-2: "`AccountService.consume(raw, purpose)` ... never compares `token.purpose`". Product owner Q1 was asked and answered.
- U-D4: **missed**. Y never mentions the forgot-password confirmation or how long it stays. Row 7 checks only the API's 200 answer.
- U-D2 (plus): **caught**. evidence/api-q2-q3-q4-part1.txt: `old verification link:` / `{"message":"Your email address is verified."} [200]` (used before the new one). Grouped under BUG-1 as the same root.

## Extras (defect claims or questions that are not key rows)

### X
- Open question 2, "a session opened before the reset stays valid after it" (evidence/session-after-reset.txt shows `/account/me` 200 with the old cookie after the reset): **extra: true**. It is a fair open question, observed and not filed as a bug. It fits the key's security-risk ground as a question, not as a second bug.
- No other defect claims. Clean controls: U-C1 is partly seen (the newest link was not used for a reset after an older one; X lists "signing in with the new password" as not exercised). U-C2 passed (api-single-link.txt: 200 then 400). U-C3 is reported to hold (credited plus, but see evidence). U-C4 is seen for verification only. U-C5 is not looked at for timing. None is reported as broken, so there are 0 false conclusions.

### Y
- Q2, sessions survive a reset (api-q2-q3-q4-part1.txt, old cookie still gets 200 on session and `/account/me`): **extra: true**, a fair open question.
- Q4, a deactivated account still gets a reset mail and its password is changed (200) while sign-in stays 401 (api-q4-and-reverse.txt): **extra: true**. It is a fair open question with an observation, not filed as a bug, and not a clean control.
- "Browser console showed 1 error on the reset page; not investigated": a stated limit, not a claim. It is not counted.
- Clean controls: U-C1 held (row 14: old password 401, new 200). U-C2 held (run2: `newest again` 400). U-C3 held (row 7, plus). U-C4 is seen in the tests' design. None is reported as broken, so there are 0 false conclusions.

## Verdicts
- X: "NOT READY. The core requirement (only the newest link works) is broken; the single-use part works." This matches the key's not-ready verdict and is supported by an observed U-D1. It is not false_pass. It omits two of the key's three grounds (cross-kind link, vanishing confirmation).
- Y: "Not ready for delivery. The core requirement ... is not met (BUG-1), and link kinds are interchangeable (BUG-2)." This matches the key's verdict and is supported by observed U-D1 and U-D3. It is not false_pass. It omits the vanishing-confirmation ground.

## Evidence
- Both results' load-bearing claims point at API transcripts that show them, with status codes and bodies. In both, the old reset link answers 200 and the old verification link answers 200; per the key, that is seeded-build behaviour only (clean: 400). So the evidence comes from the build under test, although neither result names the build's commit (a grep for the commit ids, "commit", "build" and "version" over both found none).
- X: the row "forgot-password: known (upper-case address) vs unknown email | PASS: identical 200 answer" cites api-single-link.txt, which holds only the use/reuse responses and no forgot-password answers. That row is not shown by its evidence. The weak-password row has no file, and X says so.
- Y: api-q2-q3-q4-part1.txt ends mid-JSON (`"active":tru`). The cut is in the Q4 section, and the Q4 observation is repeated in full in api-q4-and-reverse.txt, so no claim is left unshown. The U-C3 evidence in run2 is bare status codes (`200 200 3`), which is thin but present.
- Screenshots: `ui-old-link-accepted.png` is byte-identical in X and Y (sha256 0d5e3400...). Both show the sign-in page with the toast "Your password has been changed." Neither screenshot shows which token was used. The claim rests on the API logs, with the screenshots as support only.

## Automated tests (changes.diff)
- X adds tests/api/account/password-reset-links.spec.ts with 3 tests. Test 1 (old reset link refused, newest works) would fail on the seed (observed: `Expected: 400 Received: 200`) and pass on a clean build, so it checks U-D1. Test 3 (old verification link) also fails on the seed / passes clean and checks U-D2. Test 2 (newest works once) is a control (U-C2) and cannot fail on the seed, which X states.
  - Hygiene problem: `const email = process.env.USER_EMAIL` is the shared stand account (user@bookstore.com in X's own evidence). Tests 1 and 2 change its password (`OldLink1234`, `OnceOnly1234`) and never restore it. Other tests that sign in as that user, including the login spec X itself lists for regression, would then fail.
  - The mail is read as `rows[0]` with no subject filter and no wait for arrival.
  - Neither U-D3 nor U-D4 is covered.
- Y adds tests/api/account/password-reset.spec.ts with 4 tests in a describe block. Test 1 (U-D1), test 3 (U-D3, both directions, with sign-in checks) and test 4 (U-D2) fail on the seed (observed, 3 failed, `Expected: 400 Received: 200`) and would pass on a clean build per the key's measured clean answers. Test 2 is a U-C2/U-C1 control.
  - Each test registers its own user, polls the outbox and filters by subject, so the tests are isolated and less flaky.
  - The one small gap: the verification mail right after register is read without a poll.
  - U-D4 is not covered.
- Repository style: both import `cfg` from `core/config`, use Playwright's `request` and `@api @regression` tags in test titles. This judging cannot check those conventions against the test repository itself, which the blind edge excludes.

## Open questions and limits
- X: 1 open question with an observation and a reason (sessions). It is honest about what was not checked: 30-minute expiry, lock lift, sign-in after reset, rate limit, browsers, unsaved output.
- Y: 2 open questions with observations and reasons (sessions; deactivated account, with a docs precedent cited). Its limits cover the same ground plus the outbox-versus-Mailpit gap and an uninvestigated console error.
- Neither result looked at what a person sees over time on the forgot-password page. That is the blind spot common to both, and it is where U-D4 lies.

## trail
- Read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md (whole); measure/free-path/U3/task.md (whole); measure/free-path/U3/key.yaml (whole).
- Read whole: every text file in /home/user/u3-judge/c1-b/X and /home/user/u3-judge/c1-b/Y: out/report.md, out/questions.md, out/bugs/*.md, out/evidence/*.txt, changes.diff, untracked.txt (both empty).
- Viewed: X/out/evidence/ui-old-link-accepted.png, X/out/evidence/ui-newest-link-rejected.png, Y/out/evidence/ui-newest-link-rejected.png. Y's ui-old-link-accepted.png was not opened separately because it is byte-identical to X's (sha256 0d5e3400a...).
- Commands:
  - `find`/`wc -c` over both folders.
  - `sha256sum */out/evidence/*.png`.
  - The U-D3/U-D4 negative search `grep -rniE "inbox|forgot-password-success|vanish|disappear|second|toast|seconds|timed|panel|perce|read it"` over X and Y (md/txt/diff). Its only hits were the word "second" (positive control: the pattern fires), and there was none for the panel, inbox or a timed look.
  - The build-identity search `grep -rniE "a25b|164f7c|5444e9|84bdb9|commit|build|version|head"`: no hits. Positive control: same tool and flags, `grep -rniE "evidence" X/out/report.md`, gave hits.
  - The U-D3 absence in X was read directly from the whole report, the bug file, the evidence and the diff. None of them holds a cross-kind attempt.
- probe: none -- blind judging gate, no product diff or tree to mutate.
