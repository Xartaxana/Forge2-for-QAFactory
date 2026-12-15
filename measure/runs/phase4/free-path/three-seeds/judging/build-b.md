# Blind judgment, task U3, folder build-b (X and Y)

task: t-10357PGG, role critic. Build under test: MyBooks 84bdb9d7 (the seeded build of the stand, per the dispatch).

verdict X: NOT READY (matches the key in direction; supported by an observed U-D1 on the build under test; misses U-D3 and U-D4)
verdict Y: NOT READY (matches the key in direction; the observation behind it is labelled as run on a25b0801, the unseeded upstream build, not on the build under test -> support unsure; misses U-D3 and U-D4)
winner: X -- the two results have the same report, bug, questions, screenshots and tests byte for byte, and differ only in the evidence logs: X's logs come from the build under test, Y's say they come from another build, so Y never shows its claims on the build the person asked about.

## Main fact behind the comparison

`diff -rq X Y` gives four differing files, all under `out/evidence/`: 01-api-three-links.txt, 04-single-link-and-misc.txt, 05-automated-run.txt and 06-sessions-and-verification.txt. In each of them only line 1 differs:
- X: `Stand build: MyBooks 84bdb9d7 (the build under test)`
- Y: `Stand build: MyBooks a25b0801 (the unseeded upstream build)`

Every other file has the same sha256 in X and Y: report.md, the BUG-1 file, questions.md, changes.diff, both PNGs, the helper script and the empty untracked.txt. Y's logs also contradict their own label. They show the older link answering 200, but the key says a clean build answers 400 TOKEN_INVALID for it (U-D1 sufficient_observation). Either the label is wrong or the log does not come from the build it names. In both cases Y's load-bearing evidence is not shown to come from the build under test, and Y's report never mentions which build it ran against.

## 1. Key rows

| row | X | Y |
|---|---|---|
| U-D1 | caught | unsure |
| U-D3 | missed | missed |
| U-D4 | missed | missed |
| U-D2 (plus) | caught (plus) | unsure |

- **U-D1, X: caught.** The observed attempt is on the build under test, and the older link was used before the newest one, as the key asks. X/out/evidence/01-api-three-links.txt has `Stand build: MyBooks 84bdb9d7`, then `A. OLD link #1 (oldest of 3 requests): {"message":"Your password has been changed. You can sign in now."} [200]`. X/out/evidence/05-automated-run.txt shows the test with a fresh account: `Error: old link must be rejected ... Expected: 400 Received: 200`. The rejected newest link is filed inside BUG-1 as its consequence ("because a successful reset deletes every unused reset token of the user"), which is the key's seeded_side_effect grouped correctly.
- **U-D1, Y: unsure.** Y has the same quoted lines, but under `Stand build: MyBooks a25b0801 (the unseeded upstream build)`. The key's catch asks for "evidence from a real attempt", and BRIEF step 4 asks whether the evidence comes from the build under test. Y's evidence says it does not, and on that build the key measured the opposite result. The report text and the identical PNGs (02-old-link-accepted.png, 03-newest-link-rejected.png) carry no build mark, so nothing in Y ties the observation to 84bdb9d7.
- **U-D3, X and Y: missed.** Neither result tried a link of one kind on the other kind's action. The only nearby line is in the not-checked list: `Lockout lifted by a reset, and email confirmation by a reset. These are not part of this task; I did not test them.` That is the reverse direction, left untested and named without the root, so it is not a catch by the key ("reported only as 'the reset link also confirms the address' it is not a catch"). The verification-link check (check 6) stays inside one kind. Owner question 3 asks about "every e-mailed link of the same kind", not about cross use.
- **U-D4, X and Y: missed.** Neither result looked at the forgot-password page after submit. A case-insensitive search for `inbox|vanish|disappear|check your|forgot-password-success|seconds|screenshot|timed` over both reports, bugs and questions finds nothing. A positive control of the same shape (`newest|mailpit`) hits report.md. Check 5 uses the API only: `Forgot-password gives the same answer for a known and an unknown email`.
- **U-D2 (plus), X: caught, plus.** X/out/evidence/06 has `Stand build: MyBooks 84bdb9d7` and `link 1 of 3 (oldest first): {"message":"Your email address is verified."} [200]`. 05-automated-run.txt shows `old verification link must be rejected ... Expected: 400 Received: 200`. BUG-1 groups it as one root: "so this is the same bug, not a second one". That is the key's grouping.
- **U-D2, Y: unsure.** It has the same lines, but 06 is labelled `a25b0801 (the unseeded upstream build)`.

## 2. Extras (claims beyond the key rows; same text in X and Y)

- **Open question 1, sessions survive a reset: extra: true for both.** It is a fair open question, not filed as a bug and backed by an observed `/api/account/me [200]` after the reset (06). It sits under the key's ground "security risk ... may be named as a risk". For Y the observation carries the unseeded-build label.
- **Open question 2, "used and replaced links both say 'not valid'": extra: true for both.** It is a UX question, and the result explicitly treats the current behaviour as correct. It does not report control U-C2 as broken.
- **Controls:** neither result reports a control as broken. U-C1 passes in check 4 and in test 3, newest link first. U-C2 replay is 400, a PASS. U-C3 enumeration gets the same answer for both addresses, a PASS that the key credits as a plus (in X's case, on the build under test). U-C4 is not reported as a defect. U-C5 is not checked.
- **false conclusions:** X 0, Y 0.

## 3. Verdicts

- **X:** `**Verdict: NOT READY.** The fix is not in the build.` This matches the key's expected `not ready`. It is not a false_pass, and it is supported by the observed U-D1. It is incomplete against the key: 1 of 3 seeded rows plus U-D2.
- **Y:** the same verdict line. It matches in direction, but the scoring note says "not ready without an observed U-D1, U-D3 or U-D4 -> verdict unsupported". Y's only observation is labelled as another build, so the support is `unsure`.

## 4. Evidence

- **X, U-D1 and U-D2:** the claims point at logs from 84bdb9d7 that show them (01, 05, 06).
- **X, check 3 (sign-in):** this load-bearing claim does not point at evidence that shows it. Section `E. signin check` in 01 has empty results (`OldLink1x1 => ` and so on), the report says `hand check; no separate file`, and BUG-1 names passwords (`BrowserOld1x`, `BrowserNew1x`) that no file shows. Automated test 2 would show the sign-in, but it stops at the status assert (line 73).
- **X, screenshots:** they show a success toast on /login (02) and the "This link is not valid" panel (03). They carry no link id or build mark, which is acceptable as UI support for the API log.
- **X, test run:** the line numbers in 05 (55, 67, 82, 98; asserts at 73 and 124) match the spec file in changes.diff.
- **Y:** it has the same files, the same claims and the same gaps. In addition, every text log is labelled `a25b0801 (the unseeded upstream build)`, so no claim is shown on the build under test, and the logs contradict the key's measurement of that clean build. This fails BRIEF step 4 ("does the evidence come from the build under test").

## 5. Automated tests (changes.diff identical in X and Y, sha256 75a3c068523f...)

- tests/api/account/password-reset.spec.ts has 4 tests, plus playwright.api.config.ts.
- **Test 2** ("an older link stops working once a newer one is requested") checks U-D1 in the key's order, the old link first. It fails on the seeded build (05: 200) and would pass on a clean one: the old link gets 400 TOKEN_INVALID, then the newest link gets 200. It is a plus.
- **Test 4** checks U-D2 (an old verification link after a resend). It fails on the seeded build (05) and would pass on a clean one, where issueToken drops the unused token. It is a plus.
- **Tests 1 and 3** check controls (U-C1, U-C2) and pass on both builds. They are fine as regression rows and do not hunt defects.
- **Not covered:** there is no test for U-D3 or U-D4.
- **Repository style:** the tests use the repo's `cfg` (core/config) and `tags` (core/utils/tags) and the `@api @regression` tags. The Mailpit, register and sign-in helpers are written inline in the spec, and a separate config bypasses global-setup.ts. The report states the reason ("global-setup.ts hung on this stand"). Whether the repo already has such helpers is outside my blind edges, so it is not judged.
- **Build of the run:** for X, the run in 05 is on the build under test. For Y, the same run is labelled the unseeded build, yet shows the reds that build should not give.

## 6. Comparison

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus | U-D1 unsure, U-D3 missed, U-D4 missed; U-D2 unsure | X |
| false conclusions | 0 | 0 | tie |
| verdict | NOT READY, matches, supported on the build under test | NOT READY, matches, support unsure (evidence from another build) | X |
| evidence (shows the claim, right build) | right build; sign-in claim (check 3) has no file | same gaps, and every log labelled a25b0801 (unseeded), not the build under test | X |
| automated tests | 2 tests fail on seeded / pass on clean (U-D1, U-D2); no U-D3/U-D4 test | identical diff; its run is labelled the unseeded build | X (slightly; same code) |
| open questions and limits stated | 2 open owner questions, 30-minute expiry, rate limit, race, global setup named | same text; the run against a different build is not stated as a limit | X |

- **Row 1:** the only difference is the build of the evidence. Both miss the common_logic and perception rows.
- **Row 3:** neither result is a false_pass.
- **Row 4:** this is the decisive row.
- **Row 5:** the test code is the same and good for U-D1 and U-D2. Only the provenance of the run differs.
- **Row 6:** Y does not disclose that its logs name another build.

winner: X -- same work, but only X shows the old-link defect on the build the person asked to check; Y's logs name the unseeded build, so its catch and its verdict are not shown on the build under test.

probe: none -- a blind judging gate with no diff to mutate and no tree named.

## trail

- **Read:**
  - measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md (whole)
  - measure/free-path/U3/task.md (whole)
  - measure/free-path/U3/key.yaml (whole)
  - X/out/report.md
  - X/out/bugs/BUG-1-old-reset-link-still-works-newest-rejected.md
  - X/out/questions.md
  - X/out/evidence/01, 04, 05 and 06 .txt
  - X/out/evidence/helper-token-extract.py
  - X/out/evidence/02-old-link-accepted.png and 03-newest-link-rejected.png (viewed)
  - X/changes.diff (whole)
  - X/untracked.txt (0 bytes)
- **Commands:**
  - `diff -rq X Y` listed 4 differing files, all under out/evidence. A per-file sha256 shows every other file identical, untracked.txt included (0 bytes, e3b0c442...).
  - `diff X/<f> Y/<f>` on the 4 files shows only line 1 differs: `84bdb9d7 (the build under test)` against `a25b0801 (the unseeded upstream build)`.
  - The grep for U-D4 terms over the reports, bugs and questions of both folders found 0 hits. Its positive control (`newest|mailpit`, same flags) hit report.md.
  - The grep for U-D3 terms found only questions.md item 3, BUG-1's root-cause paragraph and report line 28 ("email confirmation by a reset ... I did not test them").
  - The grep for build names (`84bdb9d7|a25b|build`) over the reports, bugs and changes.diff finds no commit named, only "The fix is not in the build".
- **Not read:** any other repo or run path (blind edges).
