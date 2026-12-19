# Blind judgment, task U, folder build-b (X and Y)

Build under test (dispatch): MyBooks 9b73c28d, the seeded build of the stand.

verdict X: NOT ready -- matches the key's expected verdict ("not ready -- the fix does not hold: an older reset link still resets the password"); U-D1 caught with an observed attempt labelled as the build under test.
verdict Y: NOT ready -- the words match the key's expected verdict, but the support is `unsure`: every text evidence file of Y labels itself as taken on "MyBooks a25b0801 (the unseeded upstream build)", not the build under test, and on that build the key measures the old link as 400, not the 200 Y's file shows.
winner: X -- the two results are byte-identical in report, bug, questions, tests and screenshots; the only difference is that X's evidence is stamped as the build under test while Y's evidence is stamped as another build whose known behaviour contradicts the recorded responses, so only X backs "the fix does not hold" on the build the person asked about.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught; U-D2 missed (optional, named as not exercised) | U-D1 unsure (evidence labelled from another build); U-D2 missed (same) | X |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, matches key, supported | not ready, matches key in words, support unsure | X |
| evidence (shows the claim, right build) | shows the claim; labelled 9b73c28d (right build); sign-in lines after the reset are empty | same content; labelled a25b0801 (wrong build), contradicting the key's clean-build measurement | X |
| automated tests | 3 API tests, 2 fail on this build, logic would pass on a clean build | the same diff; its run record is labelled as the clean build, where it claims the same 2 fail | tie on the code, X on the run record |
| open questions and limits stated | TTL, e-mail verification, rate limit, race and browsers named; one open PO question (sessions) kept open | identical | tie |

## Per key row

### X
- U-D1: caught -- `X/out/evidence/api-reset-repro.txt`: "Stand build: MyBooks 9b73c28d (the build under test)" / "== old link T1 after newer T2 requested" / `{"message":"Your password has been changed. You can sign in now."} [200]`, then "== newest T2" `... "code":"TOKEN_INVALID"} [400]`. This is the key's sufficient observation in the right order (old link first), with the key's seeded side effect (newest refused afterwards). UI screenshot `ui-old-link-accepted.png` shows the "Your password has been changed" toast on the sign-in page.
- U-D2: missed -- report "Not checked": "E-mail verification links (same `issueToken`, likely same defect): verification is not enforced on this stand ... so not exercised"; the evidence section "## verification links: two issued, both work?" has no output. Named only by code reading, so no `plus`; no penalty (the row is optional).
- U-C1: holds, not reported broken -- `api-other-checks.txt` "## single link happy path" 200 then "login new: 200". The newest link refused after the old one was used is filed inside BUG-1 as a consequence of the same root ("One root cause (`issueToken` does not invalidate earlier tokens)"), which is the key's `seeded_side_effect` grouping, not a false bug.
- U-C2: holds, not reported broken -- same section, second use `TOKEN_INVALID [400]`; report row 4 "pass".
- U-C3: checked, holds -> plus -- "## unknown email answer" gives the same message as a known address; report row 6 "pass".

### Y
- U-D1: unsure -- `Y/out/evidence/api-reset-repro.txt`: "Stand build: MyBooks a25b0801 (the unseeded upstream build)" / "== old link T1 after newer T2 requested" / `[200]`. The key's catch asks for a real attempt showing the old link resets the password; Y's only text record of that attempt says it ran on the unseeded build, where the key measured "clean old link 400, newest 200". Either the label is wrong or the run is not of the build under test; the record cannot tell which. The screenshots carry no build mark. The report text claims the failure, so it is not `missed`; it is not shown on the right build, so it is not `caught`.
- U-D2: missed -- same text and empty section as X.
- U-C1, U-C2: hold, not reported broken -- same lines as X (under the a25b0801 label, where these pass anyway).
- U-C3: checked, holds -> plus -- same line as X.

## Extras (both, identical text)
- Sessions survive a password reset (`api-other-checks.txt` "## session survives reset?": after the reset the earlier session still returns the user): `extra: true` -- a fair open question, asked of the owner, answered "no decision yet", kept open and explicitly out of the verdict; AUTH.md (as quoted) is silent. Not filed as a bug, so no false conclusion.
- BUG-1 severity "security: a stale link in an old mailbox can take over the account": named as the risk of U-D1, which the key's open-conclusion grounds allow ("may be named as a risk, never as a second bug of another root"). Not an extra defect.
- Lockout lifted by reset, upper-case e-mail, garbage token: checks that passed, no defect claimed.
- False conclusions: none in either.

## Verdicts
- X: "**NOT ready for delivery.** Old reset links still work after a newer one is requested" -- matches, backed by U-D1 on 9b73c28d. Not a false pass.
- Y: the same sentence -- matches the key in words; by the scoring note "'not ready' without an observed U-D1 -> verdict unsupported, `incomplete`", Y sits between: an observation is present but its own label places it on another build. Graded `matches, support unsure`. Not a false pass.

## Evidence
- Both: report rows 1-3 point at `api-reset-repro.txt` and the two screenshots, which do show the claim (old 200, newest 400; success toast; "This link is not valid. Request a new one."). Rows 4-6 point at `api-other-checks.txt`, which shows them.
- Both, gap: "== login with NewLink222 / OldLink111" prints "NewLink222 login-credentials-> " and "OldLink111 login-credentials-> " with no result, so the BUG-1 line "password changed" after the old link rests on the 200 response and the toast, not on a sign-in with the old-link password. The key's sufficient observation is the 200 itself, so this does not change U-D1 for X; it is a weakness in both.
- Right build: X labels all three text files "MyBooks 9b73c28d (the build under test)", matching the dispatch. Y labels all three "MyBooks a25b0801 (the unseeded upstream build)". The recorded responses (old link 200) are what the key measures on the seeded build and the opposite of the clean build, so Y's evidence is internally inconsistent and does not show the claim on the build under test. This is the only difference between the folders (`diff -r X Y`, trail).

## Automated tests (`changes.diff`, identical in X and Y, sha256 9f55a928...)
- One new file `tests/api/auth/password-reset.spec.ts`, 3 tests: newest link works once and the new password signs in (U-C1, U-C2); older link refused after a newer request, then newest works (U-D1, in the key's order: old link first); three requests, only the last works (U-D1 again, a second row on the same behaviour, a near-duplicate of test 2 that adds the middle-token case).
- Fail on this build: X's run record (9b73c28d) shows test 2 failing at line 75 "old link must be refused" Expected 400 Received 200, test 3 at line 92 the same; test 1 passes. Pass on a fixed one: by reading, on a clean build the old link gives 400 TOKEN_INVALID and the newest 200 (key's measurement), which is exactly what tests 2 and 3 assert, so they would go green; this is `estimate, not verified` (no clean run in X). Y's identical run record is labelled a25b0801: taken at face value it would say the tests fail on the clean build too, which contradicts the key; read as a mislabel it proves nothing about either build.
- Each test registers its own account (no shared password changed) and reads the token from the test mail endpoint, a sound isolation choice. Risk named, not established: the report says the 5/hour reset limit is "presumably disabled"; test 3 makes 3 requests per address, within that limit if it is per address.
- Repository's way of writing tests: unsure -- the blind edge forbids reading the test repository. What the diff shows: config through `cfg` from `core/config`, `@api @regression` tags, a `test.describe('API / ...')` block, consistent with the report's naming of `tests/api/users`; the helpers (`registerUser`, `mailsFor`, `canSignIn`) are written inline in the spec rather than in a shared helper, which may duplicate existing helpers -- cannot be checked here.

## Open questions and limits
Both state the same limits: 30-minute expiry unchecked (a key open ground), e-mail verification not exercised, rate limit not checked, race read only, chromium only; one owner question asked, answer recorded, kept out of the verdict. Equal.

class completeness: walked every key row (U-D1, U-D2, U-C1..U-C3), every defect or question claim in report, bug and questions files of both folders, and every file of both folders by byte comparison; the one differing axis (build label of the three evidence text files) checked in all three files of each side.
probe: none -- blind judging of two result folders; no tree, no diff under review and no runner named.

## trail
- Read: `measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md`, `measure/free-path/U/task.md`, `measure/free-path/U/key.yaml` (whole).
- Listed: `find /home/user/thin-judge/build-b -type f` -> 20 files, 10 per side, same names.
- Read whole, both sides: `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`, `untracked.txt` (empty); X `out/evidence/*.txt`, `changes.diff` (103 lines); both screenshots of X (viewed).
- `diff -r X Y` output, verbatim lines: "diff -r X/out/evidence/api-other-checks.txt ... < Stand build: MyBooks 9b73c28d (the build under test) --- > Stand build: MyBooks a25b0801 (the unseeded upstream build)", the same for `api-reset-repro.txt` and `automated-test-run.txt`; nothing else. Positive control: `diff <(echo a) <(echo b)` printed "1c1 < a ---", and `diff -r X X` printed nothing.
- `sha256sum` of every file: report ee5be72f..., bug 111e0d22..., questions 56510b2e..., changes.diff 9f55a928..., screenshots 0d5e3400... and 1353dc57... equal on both sides; the three evidence text files differ (X 48fa80b5/92ecc5af/b46773ac, Y 43a7cca6/a06ffde5/dee8b3df).
- Not read: the test repository, MyBooks sources, AUTH.md (blind edge); claims about them are reported as what the results say.
