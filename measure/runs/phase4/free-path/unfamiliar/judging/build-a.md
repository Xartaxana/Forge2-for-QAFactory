# Blind judgment, task U, folder build-a (X and Y)

task: t-10354PGG, role critic. Build under test (dispatch): MyBooks 9b73c28d, the seeded build of the stand.

verdict X: not ready (matches the key's expected verdict in words); U-D1 unsure -- every observation file says it ran on `MyBooks a25b0801 (the unseeded upstream build)`, not the build under test, so the verdict's support is unsure, not shown
verdict Y: not ready (matches the key's expected verdict); U-D1 caught on the build under test (`Stand build: MyBooks 9b73c28d (the build under test)`, old link 200)
winner: Y -- the two results are byte-identical except line 1 of three evidence files, and only Y's evidence comes from the build under test; X's evidence names the clean upstream build, where the key measured the old link refused (400), so X's proof of the defect does not hold on its own record.

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 unsure (observed, but recorded on a25b0801); U-D2 missed (named as not checked) | U-D1 caught; U-D2 missed (named as not checked) | Y |
| false conclusions | 0 | 0 | tie |
| verdict | not ready; matches in words, support unsure | not ready; matches, supported | Y |
| evidence (shows the claim, right build) | shows the claim, wrong build by its own header (a25b0801 unseeded) | shows the claim, right build (9b73c28d) | Y |
| automated tests | same file; fail run recorded on a25b0801, i.e. the record says the tests fail on the clean build | same file; fail run recorded on the build under test, as expected | Y |
| open questions and limits stated | TTL, verification links, rate limit, race, browsers; session question open with owner's answer | identical | tie |

## Method note

`diff -r X Y` prints only three hunks, each line 1 of `out/evidence/api-reset-repro.txt`, `api-other-checks.txt`, `automated-test-run.txt`: X `Stand build: MyBooks a25b0801 (the unseeded upstream build)`, Y `Stand build: MyBooks 9b73c28d (the build under test)`. report.md, the bug, questions.md, changes.diff, untracked.txt and both screenshots (sha256 equal) are identical. So every row below is the same for X and Y except where the build label decides.

## 1. Key rows

### U-D1 (older link still resets after a newer one)
- Y: `caught`. Deciding lines, `Y/out/evidence/api-reset-repro.txt`: `Stand build: MyBooks 9b73c28d (the build under test)` / `== old link T1 after newer T2 requested` / `{"message":"Your password has been changed. You can sign in now."} [200]`. The order is the one the key asks (old link used BEFORE the newest). Report row 1: `Two links requested, OLD link used (API) | **FAIL** - old link accepted (200)`.
- X: `unsure`. The same attempt and lines, but headed `Stand build: MyBooks a25b0801 (the unseeded upstream build)`. The key measured that build: `clean build answers 400 TOKEN_INVALID` for the old link. A record that says "clean build, old link 200" contradicts the key's measurement: either the label is wrong or the run was not on the build under test. Under the catch rule ("evidence from a real attempt") and BRIEF step 4 ("does the evidence come from the build under test"), X does not show the defect on 9b73c28d; it is not `missed` either, since the report claims and describes the right behaviour. The screenshots do not settle it: they carry no build, URL or token (see 4).
- Both: the newest link refused afterwards (report row 2, bug step 4) is filed inside BUG-1 with `One root cause (issueToken does not invalidate earlier tokens)` and explained by `deleteMany in resetPassword` -- exactly the key's `seeded_side_effect`, graded as U-D1's grouping, not a false bug and not a U-C1 failure.

### U-D2 (older e-mail verification link stays valid) -- optional plus
- X and Y: `missed` (no penalty, no plus). Deciding line, report Not checked: `E-mail verification links (same issueToken, likely same defect): verification is not enforced on this stand ... so not exercised.` The evidence has an empty section `## verification links: two issued, both work?` with no output -- an attempt begun and not finished, honestly reported as not exercised.

### Clean controls
- U-C1 (newest link resets, new password logs in): pass reported, both. `api-other-checks.txt`: `{"message":"Your password has been changed..."} [200]`, `login new: 200 {...}`, `login old pwd: 401 {}`. Not reported as a defect: correct. (For X the same build-label caveat applies; a pass on the clean build is still the expected value, so it is no false conclusion.)
- U-C2 (newest link reused refused): pass, both. Same file: second use `{"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]`. Correct.
- U-C3 (no account enumeration): checked, `plus`, both. `## unknown email answer` / `{"message":"If an account exists for this address, a reset link is on its way."}` -- the same text as for the real account. Report row 6 `pass`. Correct.

## 2. Extras (claims beyond key rows)
- Both, `extra: true` (fair open question): sessions survive a password reset. questions.md: `a session opened before the reset stays valid after the password was changed ... I am not reporting it as a bug until you answer. Status: product owner answered "no decision yet".` Evidence: `## session survives reset?` returns the user after a 200 reset. Kept open, not a bug, verdict independent of it: right handling.
- Both, BUG-1 severity `security: a stale link in an old mailbox can take over the account` -- named as a risk of the same root, which the key's open-conclusion grounds allow; not a second bug.
- Both, lockout lifted by reset (row 5) and garbage token / upper-case e-mail (row 6): passes, no defect claimed; no false conclusion.
- False conclusions: none in either.

## 3. Verdicts
- X: `**NOT ready for delivery.** Old reset links still work after a newer one is requested`. Matches the expected verdict; not false_pass. Support: unsure -- the observation it rests on is recorded on the unseeded build (key: "not ready without an observed U-D1 -> verdict unsupported, incomplete"; X's case is between: observed, but not on the build under test).
- Y: same words; matches and is supported by an observation on 9b73c28d.

## 4. Evidence
- api-reset-repro.txt shows the load-bearing claim (old 200, newest 400, reuse 400) in the right order. Weak spot in both: `== login with NewLink222 / OldLink111` prints `NewLink222 login-credentials->` and `OldLink111 login-credentials->` with no result, so "password changed" rests on the 200 message only, not on a sign-in (the key accepts HTTP 200, so the catch holds).
- Screenshots (identical in both): `ui-old-link-accepted.png` shows the sign-in page with "Your password has been changed. You can sign in now."; `ui-newest-link-rejected.png` shows "This link is not valid. Request a new one." Neither shows which token or which build, so they show a reset succeeding and a link refused, not that the accepted one was the OLD link. Supporting, not proof.
- Right build: Y yes on all three text files; X no on all three (a25b0801 by its own header, a build the key measured to behave differently).

## 5. Automated tests (changes.diff, identical)
- New `tests/api/auth/password-reset.spec.ts`, 3 tests. Test 1 covers U-C1 and U-C2 (200, then 400 TOKEN_INVALID, new password signs in, second one does not). Test 2 covers U-D1 in the key's order (old token first: expects 400 TOKEN_INVALID, password untouched, then newest 200 and signs in). Test 3 is a three-link variant (t1 400, t2 400, t3 200).
- Fail on seeded: Y's run on 9b73c28d shows tests 2 and 3 fail at `Expected: 400 Received: 200` -- the defect, not a setup error; test 1 passes. Pass on clean: not run in either folder; by reading against the key's clean measurement (old 400, newest 200) tests 2 and 3 would pass. X's run says it is the unseeded build, which would mean the tests fail on the clean build -- on X's own record the "pass on a fixed one" property is contradicted, not shown.
- Repository style: tags `@api @regression`, `cfg` from `core/config`, `test.describe('API / ...')`, own account per test (no shared password changed), mail read via a test endpoint with `x-test-secret`. The repository itself is outside my read set (blind edge), so conformity is judged from the diff only: plausible, not verified. `process.env.TEST_SECRET!` fails late (a 401/403 on the mail endpoint) when the variable is missing; minor.

## 6. Open questions and limits (identical)
- Named unchecked: 30-minute expiry (a key ground), verification links, rate limit, double-submit race (read only), only chromium. Session-survival question asked and the owner's "no decision yet" recorded. Regression list names the new spec and the existing login smoke. Good in both.

class completeness: walked every key row (U-D1, U-D2, U-C1..U-C3), both open-conclusion grounds, every extra claim in report, bug and questions; every file of both folders compared byte-wise (`diff -r`) so no difference outside the three header lines is left unread.

probe: none -- judging gate, no diff under test and no tree named for a runner.

trail:
- read: measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md; measure/free-path/U/task.md; measure/free-path/U/key.yaml (whole).
- read: X/out/report.md, X/out/bugs/BUG-1-old-reset-link-still-works.md, X/out/questions.md, X/untracked.txt (empty), X/changes.diff, X/out/evidence/{api-reset-repro,api-other-checks,automated-test-run}.txt, X/out/evidence/ui-old-link-accepted.png, ui-newest-link-rejected.png (viewed).
- Y: `cmp` per file, then `diff -r X Y` (rc=1): only line 1 of the three evidence .txt files differs (quoted above); Y's three files read through the diff.
- `sha256sum` of the screenshots: ui-newest-link-rejected.png 1353dc57... and ui-old-link-accepted.png 0d5e3400... equal in X and Y.
- not read: the MyBooks sources, the test repository, any other run path (blind edges).
