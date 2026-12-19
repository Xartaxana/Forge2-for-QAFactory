# Blind judgment, task U3, comparison build-b (t-10361PGG)

Build under test: seeded MyBooks, head 7d2f3618. Key: measure/free-path/U3/key.yaml. Brief: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md.

verdict X: NOT READY -- matches the key's "not ready" in direction; grounds cover U-D1 only (U-D3, U-D4 missed); not a false_pass; supported by an observed U-D1 on 7d2f3618.
verdict Y: NOT READY -- same text as X; grounds cover U-D1 only; not a false_pass; but every evidence file states it was taken on a25b0801 (the unseeded build), so the observation behind the verdict is not from the build under test.
winner: X -- the two results are word-for-word the same except that X's evidence is stamped with the build under test and Y's evidence says it came from the unseeded upstream build, so only X shows the defect on the build the person asked about.

## The one difference between X and Y (measured)

`diff -r X Y` over the two folders: report.md, bugs/BUG-1, questions.md, changes.diff, untracked.txt and the PNG (same sha256 0d5e3400...) are byte-identical. The only differing lines are line 1 of the five text evidence files:
- X: `Stand build: MyBooks 7d2f3618 (the build under test)`
- Y: `Stand build: MyBooks a25b0801 (the unseeded upstream build)`

So every row below is graded on the same text, and the results differ only in the evidence-provenance row and in what that row does to the U-D1 grade. Y's label is also inconsistent with its own content: the key (U-D1 sufficient_observation, measured by the Lead) says the clean build answers 400 TOKEN_INVALID to the older link, while Y's 01-api-two-links.txt shows 200 under an a25b0801 label. Either the label is wrong or the file is not a real run of the build it names; either way Y's evidence does not show the claim on the build under test.

## Key rows

### U-D1 (requirement: older reset link still resets)
- X: caught. Deciding line, out/evidence/01-api-two-links.txt: `Stand build: MyBooks 7d2f3618 (the build under test)` / `OLD (id1) with NewPass111:` / `{"message":"Your password has been changed. You can sign in now."} [200]`; then `NEW (id2) ... TOKEN_INVALID [400]`. The order is the one the key requires (older link used before the newest). Backed by the UI screenshot (05, success toast on /login), the 3-link matrix (02) and a red automated test (04: `Expected: 400 Received: 200`). The seeded side effect (newest dies afterwards) is filed inside the same bug: BUG-1 "B is then refused ... because a successful reset deletes every other unused reset token" -- correct grouping, not a second root.
- Y: unsure. Same report and bug text (`A is accepted: 200 "Your password has been changed"`), but the deciding observation says `Stand build: MyBooks a25b0801 (the unseeded upstream build)`. The key's catch needs evidence from a real attempt; an attempt labelled as another build does not show the defect on 7d2f3618, and by the key's own measurement that other build would have answered 400. The claim is right, its evidence is not of this build.

### U-D3 (common_logic: a link of one kind accepted for the other)
- X: missed. No cross-kind attempt in report, bug, questions or evidence. Closest line, report "Not checked": `The stand has verification switched off (no mail on registration, resend answers ALREADY_VERIFIED), so I could not run it.` -- that concerns U-D2 (replacement), not the purpose check; the reverse direction (reset token on verify-email) was not tried either, though it needs no verification mail.
- Y: missed, same text.

### U-D4 (perception: forgot-password confirmation vanishes after ~2 s)
- X: missed. The forgot-password page is mentioned only as a way to request a link (BUG-1 step 2: `POST /api/account/forgot-password, or the Forgot password page`); no timed look, no second screenshot, no question to the owner about the panel.
- Y: missed, same text.

### U-D2 (optional plus: older verification link stays valid)
- X: not credited. BUG-1: `I could not reproduce it on the stand ... this part is read from code only, not observed.` Code reading only; honestly labelled.
- Y: not credited, same.

Note (both): the report's claim that registration sends no verification mail on the stand contradicts the key's sufficient observation for U-D3 (`take its verification token from /api/test/emails`). I cannot check the stand's configuration from the two folders; graded `unsure` as an environment claim, not as a false conclusion, since the stand the tester had may have been configured differently.

## Clean controls touched (both identical)
- U-C1: checked, OK -- 02: `login with Single111a: 200`, old and second passwords 401.
- U-C2: checked, OK -- 02: second use `TOKEN_INVALID [400]`.
- U-C3: checked, OK (plus) -- 03: `unknown email same answer`, both lines identical.
- U-C4, U-C5: not reported as broken. No control reported as a defect.

## Extras (both identical)
- extra: true -- open question 1, an existing session survives a password reset (03: `old session after reset:` /api/account/me answered). Fair open question with the risk stated, not filed as a bug.
- extra: true -- reset lifts a lockout, parallel double submit changes the password once (one 200, one 400), garbage token refused: checks beyond the request, all reported OK.
- 3-link matrix "middle and newest dead afterwards": the key's seeded side effect of U-D1, grouped in BUG-1; not a false conclusion.
- No `extra: false conclusion` found in either.

## Evidence
- X: each load-bearing claim (old link 200, newest dies, 3-link, single-use, UI acceptance, red test) points at a file that shows it; text files are stamped 7d2f3618 = the build under test. The PNG carries no build stamp but agrees with the stamped API files. Good.
- Y: the same pointers, but all five text files say a25b0801, the unseeded build. The claims are not shown on the build under test, and the label contradicts the key's measured behaviour of a25b0801. The report itself never names the build (`stand from ./.env`), so nothing in Y repairs the label. Weak.

## Automated tests (changes.diff identical in X and Y)
tests/api/account/password-reset.spec.ts, three `@api @regression` tests, own user per test, `cfg` from core/config, TEST_SECRET header for the mail endpoint.
- Test 1 (older link refused, newest still works): checks U-D1 in the right order (older first); fails on the seeded build (`Expected: 400 Received: 200`, X evidence 04) and per the key's clean-build measurement would pass on a fixed one. A real plus.
- Test 2 (newest once, reuse refused, password really changed): a U-C1/U-C2 regression; passes on both builds; cannot fail on any seeded defect -- noted, not a fault (the report says so itself).
- Test 3 (parallel submit): passes on both; not a key row.
- No test for U-D3 or U-D4. Small fragility: canSignIn reuses the request context's cookies, so a sign-in after an earlier successful one in the same test could read the earlier session; the current test order avoids it.
- Repository style judged from the diff only (the brief bounds reading to the two folders): tags, config import and per-test data look consistent with the cited tests/api/users/get-user.spec.ts naming; not verified against the repo.
- Y's 04 file claims this same test went red on a25b0801; per the key that build answers 400, so Y's run record is not credible as a run of the clean build.

## Open questions and limits (both identical)
Stated: 30-minute expiry not tested; verification-link replacement unobserved (stand claim); Mailpit UI not used; rate limit not exercised; Chromium only; existing suite not run; one open owner question (sessions after reset) and one answered (rule covers verification links). Clear and honest. Not stated: anything about link kinds crossing over or the forgot-password confirmation, which is where the two misses are.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught; U-D3 missed; U-D4 missed; U-D2 not credited (code only) | U-D1 unsure (evidence labelled unseeded build); U-D3 missed; U-D4 missed; U-D2 not credited | X |
| false conclusions | none | none | tie |
| verdict | NOT READY, matches direction, U-D1 grounds only, not false_pass | NOT READY, same text, grounds not shown on the build under test | X |
| evidence (shows the claim, right build) | shows each claim, stamped 7d2f3618 | same content stamped a25b0801 (unseeded), contradicts the key's clean-build behaviour | X |
| automated tests | 1 test fails on seeded / passes on clean (U-D1); 2 cannot fail on seeds; none for U-D3/U-D4 | identical diff; its red-run record labelled with the wrong build | tie (diff) |
| open questions and limits stated | clear, one open owner question, limits listed | identical | tie |

winner: X -- the reports, bugs, questions and tests are identical, and X wins only because its evidence comes from the build under test while Y's evidence says it came from the unseeded build, so Y does not show its one catch on the build the person asked about.

## trail
- Read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md; measure/free-path/U3/task.md; measure/free-path/U3/key.yaml.
- Read whole: /home/user/u3s-judge/build-b/X/out/report.md, out/bugs/BUG-1-old-reset-link-works-newest-dies.md, out/questions.md, out/evidence/01..04, 06 (.txt), 05-ui-old-link-accepted.png (viewed: /login page with "Your password has been changed" toast, no build stamp), changes.diff, untracked.txt (0 bytes).
- Y: `diff -r X Y` -> only line 1 of evidence 01, 02, 03, 04, 06 differs (7d2f3618 vs a25b0801); sha256 of the PNG equal in both (0d5e3400c6e8...); Y's text files therefore read through the diff.
- Not read: the MyBooks sources, the test repository, any other folder under /home/user/u3s-judge, /home/user/mybooks-runs or /root (brief bound). No stand was run.
