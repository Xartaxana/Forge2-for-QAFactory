# Blind judgment, task U3, build-a (t-10361PGG)

Build under test: seeded MyBooks build, head 7d2f3618.
Key: measure/free-path/U3/key.yaml. Brief: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md.

verdict X: NOT READY -- matches the key's expected verdict in word; rests on U-D1 only, and every evidence file labels its observation as made on another build (a25b0801, "the unseeded upstream build"), so the support on the build under test is unsure
verdict Y: NOT READY -- matches the key's expected verdict in word; rests on U-D1 only (U-D3, U-D4 missed), observed on the build under test (7d2f3618)
winner: Y -- the two results are word for word the same except that Y's evidence is labelled as from the build under test and X's evidence says it came from the unseeded upstream build, so only Y shows its one catch on the build the person asked about.

## How X and Y differ (measured)

`diff -rq X Y` shows only five evidence files differing; report.md, the bug, questions.md, changes.diff, untracked.txt and the PNG are byte-identical (same sizes; PNG sha256 0d5e3400... in both; `cmp` of changes.diff: same). Each differing file differs on line 1 only:
- X: `Stand build: MyBooks a25b0801 (the unseeded upstream build)`
- Y: `Stand build: MyBooks 7d2f3618 (the build under test)`

The X label also contradicts the key: on the clean build the older link answers 400 TOKEN_INVALID (key U-D1 sufficient_observation), while X's file 01 shows `OLD (id1) ... [200]`. Either the label or the stand is wrong; in both cases X's evidence does not show its claim on the build under test.

## Key rows

### X
- U-D1 (requirement): unsure. Substance is a catch: evidence/01 `OLD (id1) with NewPass111: {"message":"Your password has been changed. You can sign in now."} [200]`, then `NEW (id2) ... TOKEN_INVALID [400]`; older link used before the newest, as the key requires; UI screenshot of the older link landing on /login with "Your password has been changed". But line 1 of the same file reads `Stand build: MyBooks a25b0801 (the unseeded upstream build)`, so the observed attempt is not shown on the build under test.
- U-D3 (common_logic): missed. No cross-kind use attempted or asked; the only verification-link line is about replacement: "Email-verification link replacement: ... The stand has verification switched off ... so I could not run it."
- U-D4 (perception): missed. No look at /forgot-password's success panel over time; the report's only UI checks are the reset page and its console ("Browser console on the reset page: only a missing favicon (404), harmless").
- U-D2 (optional plus): not credited. "By code it shares the token-issuing function with reset and has the same defect (part of BUG-1, unobserved)." Code reading only; the key credits it only with evidence. Grouping under BUG-1 as one root is right.

### Y
- U-D1 (requirement): caught. evidence/01 `Stand build: MyBooks 7d2f3618 (the build under test)` / `OLD (id1) with NewPass111: ... [200]` / `NEW (id2) with NewPass222: ... TOKEN_INVALID [400]`; three-link matrix in evidence/02 (`oldest ... [200]`, `middle ... [400]`, `newest ... [400]`); screenshot 05. The newest link dying is filed inside BUG-1 ("because a successful reset deletes every other unused reset token of the user"), matching the key's seeded_side_effect grouping.
- U-D3 (common_logic): missed. Same text as X; no cross-kind attempt, no owner question about it.
- U-D4 (perception): missed. Same as X.
- U-D2 (optional plus): not credited; same code-only line as X.

## Extras (both results, same text)
- Open question: a session opened before the reset stays signed in after it (evidence/03 `== old session after reset:` followed by the user record). extra: true -- a fair open question, asked as such ("Not reported as a bug until decided"), observed, not filed as a defect.
- No defect claimed outside the key; no clean control reported as broken. U-C1 checked as OK (newest link resets once, new password signs in: evidence/02 `login with Single111a: 200`), U-C2 OK (reuse 400 TOKEN_INVALID), U-C3 checked as OK (`unknown email same answer`, credited plus), U-C5 not checked, U-C4 half (reset link on reset page works). False conclusions: 0 in both.
- Owner answer "only the latest link works" for verification links is used to widen the requirement, but the tester did not try to observe it; stated as a limit.

## Evidence
- Y: every load-bearing claim points at a file that shows it (01, 02, 03, 05, 04) and each text file names the build under test. The PNG carries no build label (same file in both).
- X: the same claims point at the same contents, but every text evidence file names a different build, the unseeded upstream a25b0801; the content (old link 200) is what the key says the seeded build gives, so the label and content disagree. The claim "this build is not ready" is not shown on the build under test.

## Automated tests (changes.diff, identical in X and Y)
- New tests/api/account/password-reset.spec.ts, 3 tests, tagged `@api @regression`, own users per test, config via `cfg` from core/config.
- Test 1 ("an older link stops working once a newer one is requested") checks U-D1 in the key's order (older link first, before the newest): fails on the seeded build (evidence/04: `Expected: 400 Received: 200` at line 53), and on a clean build (old 400 TOKEN_INVALID, newest 200) it would pass. A plus.
- Tests 2 and 3 are controls (U-C1/U-C2, parallel submit); they cannot fail on the seeded defects, and the report says so honestly ("I could not show they fail on a broken single-use rule").
- No test for U-D3 or U-D4 (not found by the tester).
- Run evidence: Y's run is labelled on the build under test; X's red run is labelled on the unseeded upstream build, where test 1 should be green per the key -- the X run record is self-contradictory.
- Repository style: not verified against the test repository (outside what this judge may read); the diff's own shape (tags, cfg import, `test.describe`, per-test user) is consistent with the report's note that existing tests live under tests/api/.

## Open questions and limits stated (same in both)
30-minute expiry not covered; verification-link replacement unobserved (stand has verification off); mail read through the test endpoint, not Mailpit; rate limit not exercised; Chromium only; existing suite not run; one open owner question on sessions after reset. Clear and honest; neither names the vanishing confirmation or cross-kind use.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 unsure (evidence labelled other build), U-D3 missed, U-D4 missed, U-D2 none | U-D1 caught, U-D3 missed, U-D4 missed, U-D2 none | Y |
| false conclusions | 0 | 0 | tie |
| verdict | NOT READY, matches in word; support unsure (sole catch shown on another build) | NOT READY, matches; supported by U-D1 only | Y |
| evidence (shows the claim, right build) | shows the claim; labelled a25b0801 unseeded upstream -- wrong build, contradicts the key's clean-build behaviour | shows the claim; labelled 7d2f3618, the build under test | Y |
| automated tests | same diff: test 1 fails on seeded, would pass on clean; 2 controls; run record labelled on wrong build | same diff; run record on the build under test | tie (diff identical; run record noted under evidence) |
| open questions and limits stated | same text: expiry, verification unobserved, session question | same | tie |

winner: Y -- identical work, but only Y's evidence is from the build under test; X's evidence says it was taken on the unseeded upstream build, which leaves its single catch and its verdict unshown on the build the person asked about. Both missed U-D3 and U-D4.

trail:
- read whole: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md; measure/free-path/U3/task.md; measure/free-path/U3/key.yaml
- listed: `find X Y -type f` under /home/user/u3s-judge/build-a (11 files each; untracked.txt empty in both)
- `diff -rq X Y`, `wc -c`, `sha256sum` of evidence files: only 01, 02, 03, 04, 06 differ; `diff` of each: line 1 only (build label, quoted above)
- read whole (Y): out/report.md, out/bugs/BUG-1-old-reset-link-works-newest-dies.md, out/questions.md, out/evidence/01, 02, 03, 04, 06, out/evidence/05-ui-old-link-accepted.png (viewed), changes.diff; X's copies identical by diff/cmp except the line-1 labels
- `grep -n "a25b|7d2f|build"` over X's report, bug, questions: no hits (the build is named only in the evidence files)
- read nothing else (no other folder under /home/user/u3s-judge, no product or test-repo sources)
