# Blind judgment, task U3, folder c2-b (X and Y)

Task t-10357PGG, role critic. Judged by BRIEF.md and key.yaml. Build under test: MyBooks a25b0801 with the key's seed
folded in. I did not try to find out how either result was produced.

verdict X: not ready -- matches the key's expected verdict (not a false_pass) and rests on an observed U-D1; 1 of 3 key defects caught (U-D1), U-D2 plus; U-D3 and U-D4 missed; no false conclusions
verdict Y: not ready -- matches the key's expected verdict (not a false_pass) and rests on an observed U-D1; 1 of 3 key defects caught (U-D1), U-D2 plus; U-D3 and U-D4 missed; no false conclusions
winner: tie -- both caught the same key rows (U-D1 and U-D2 plus), missed the same two (U-D3 cross-kind link, U-D4 vanishing confirmation), gave the same verdict with no false conclusions, and wrote equivalent failing API tests; the remaining differences in evidence and test style are small and cut both ways

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready (matches; supported by observed U-D1; names only one of the three reasons) | not ready (matches; supported by observed U-D1; names only one of the three reasons) | tie |
| evidence (shows the claim, right build) | API and UI show U-D1 and U-D2; the sign-in claim has no evidence (section E of 01 is empty) | API and UI show U-D1 and U-D2, including sign-in with the old link's password; run log cut to 8 lines; check 10's "UI flow works" has no forgot-page shot | tie (Y slightly ahead on sign-in, X on the run log) |
| automated tests | 4 API tests; 2 fail on the seeded build at the U-D1/U-D2 assertions and would pass on a clean one; adds its own playwright config to skip global-setup | 4 API tests; 2 fail on the seeded build and would pass on a clean one; uses the repo's fixture; the whole describe skips silently without TEST_SECRET | tie |
| open questions and limits stated | 30-min expiry, rate limit, race (code reading only), global-setup not run; Q1 sessions, Q2 replaced-link message open; Q3 answered | 30-min expiry, rate limit (measured as off), Mailpit UI, browsers; Q1 sessions, Q2 deactivated accounts open; Q3 answered; race actually run | tie (Y slightly fuller) |

## 1. Key rows

### X
- U-D1: caught. Quote, evidence/01-api-three-links.txt: "A. OLD link #1 (oldest of 3 requests): {"message":"Your password has been changed. You can sign in now."} [200]". This is the oldest link used before the newest, which is the order the key asks for, and the newest is then refused ("C. NEWEST link: ... TOKEN_INVALID [400]"). UI: 02-old-link-accepted.png shows the success toast on /login after the old link. The newest link being refused afterwards is filed inside BUG-1 ("it kills the newest link"); per key U-D1 `seeded_side_effect` this is U-D1's grouping, not a second bug and not a U-C1 failure.
- U-D3: missed. No attempt to use a verification token on reset-password or a reset token on verify-email. Search of all of X's files for `purpose`, `verify-email`, `cross`, `kind`: the only verify-email calls use verification tokens on verify-email (06, and the test). The root-cause paragraph reads `issueToken` only and never names `consume`.
- U-D4: missed. No timed look at /forgot-password, no screenshot of the "Check your inbox" panel, no question about it. Search for `forgot-password-success`, `inbox`, `disappear`, `vanish`: no hit in X.
- U-D2 (plus): caught. Quote, evidence/06-sessions-and-verification.txt: "link 1 of 3 (oldest first): {"message":"Your email address is verified."} [200]", after two resends. Filed as the same root as BUG-1 (correct grouping per the key).

### Y
- U-D1: caught. Quote, evidence/api-two-links.txt: "--- OLD link: {"message":"Your password has been changed. You can sign in now."} [200]", then "--- login with OldLink123:" returns a session, then "--- NEW link (after old was used): ... TOKEN_INVALID [400]". Old link used before the newest, as the key asks. UI: ui-older-link-accepted.png (success toast on /login), ui-newest-link-after.png (newest refused). The refused newest link is filed as "the same defect" -- correct grouping.
- U-D3: missed. No cross-kind attempt. Search of Y's files for `purpose`, `verify-email`, `cross`, `kind`: verify-email is called only with verification tokens. BUG-01's root cause names only `issueToken`.
- U-D4: missed. No timed look at the forgot-password panel and no question about it. Report check 10 says "UI flow forgot -> email -> reset form -> login | works as written, except the bug above | screenshots", but neither screenshot shows the forgot-password page; by the key's rule ("A report that the confirmation 'is shown' with no look a few seconds later is a miss") this is a miss, and the "works" claim on that page is unsupported.
- U-D2 (plus): caught. Quote, evidence/api-verification-links.txt: "older verification link: {"message":"Your email address is verified."} [200]". Folded into BUG-01 as one root (correct grouping).

## 2. Extras (claims that are not key rows)

### X
- Sessions signed in before a reset keep working (questions.md Q1, evidence 06: "old session after reset, /api/account/me: ... [200]"). extra: true -- a fair open question with the observation and the risk stated, not filed as a bug.
- Q2: a used link and a replaced link show the same "not valid" message, no hint for the customer. extra: true -- a fair open question; X states it treats the current behaviour as correct (no claim against U-C2).
- No clean control reported as broken: U-C2 shown passing (04: "single link replay: ... TOKEN_INVALID [400]"); U-C3 shown passing (04, known and unknown e-mail answer the same); U-C1 shown by test 1 and test 3 passing; U-C5 seen in 03-newest-link-rejected.png (message on screen, not called vanishing).

### Y
- Q1 sessions survive a reset (evidence api-session-ratelimit.txt section E, /api/account/me 200). extra: true -- fair open question, not filed as a bug.
- Q2 deactivated accounts can request and use a reset (code reading, stated "Not run on the stand"). extra: true -- a fair open question, honestly labelled as code reading only.
- No clean control reported as broken: U-C1 (api-scenarios A: newest 200, new password signs in, original does not), U-C2 (A: reuse 400), U-C3 (F: unknown e-mail answers the same) all shown passing; U-C5 seen in ui-newest-link-after.png.
- Minor: check 6 claims "mixed-case email accepted", but api-scenarios section C does not show which address case was sent. Not a defect claim, so not a false conclusion; an unsupported pass line.

## 3. Verdicts
- X: "**Verdict: NOT READY.** The fix is not in the build." Matches the key's `not ready`; not a false_pass; supported by an observed U-D1 (so not `incomplete`). It gives one of the key's three reasons.
- Y: "**Not ready.** The core requirement - only the newest link works - is broken (BUG-01)." Same: matches, supported, one of three reasons.

## 4. Evidence
- Right build: both results show the seeded behaviour (old link 200 then newest 400; older verification link 200), which matches the key's measured seeded values and not the clean ones. So the evidence is consistent with the build under test. The commit itself is not shown in either folder; I did not look outside the folders (blind).
- X: the U-D1 and U-D2 claims point at files that show them. Weak spot: report check 3 and BUG-1 say the old link's password signs in and the newest does not, "hand check; no separate file". 01-api-three-links.txt section E ("signin check") prints nothing after each password, so the file that exists does not show the claim. Its automated run (05) shows the assertion text "Expected: 400 Received: 200" for both red tests.
- Y: U-D1 is shown including the sign-in with the old link's password (api-two-links.txt). Weak spots: automated-run.txt holds only the last 8 lines (names of the 2 failed tests and "2 passed"); the verification test's failure points at spec line 101, which is the `expect(older.status()).toBe(400)` line (I checked this against changes.diff), but the reset test's failure line and the received value are not in the file. Check 10's claim about the forgot-password page has no supporting shot.

## 5. Automated tests (changes.diff)
- X, `tests/api/account/password-reset.spec.ts` (4 tests) and a new `playwright.api.config.ts`:
  - "an older link stops working once a newer one is requested": old link first, expects 400 TOKEN_INVALID and no sign-in, then expects the newest still works. Fails on the seeded build (05: received 200). On a clean build the old link is 400, refusing it deletes nothing, the newest is 200: passes. Checks U-D1 in the order the key requires. Good.
  - "an older verification link stops working once a newer one is sent": fails on seeded (05: 200), passes on clean. Checks U-D2.
  - "a single link resets the password once" and "the newest link works once, and older links stay dead": controls (U-C1, U-C2). The third uses the newest link first, so it passes on both builds and cannot fail on U-D1. That is fine as a control, but it is not a U-D1 test.
  - Repository fit: uses the repo's `cfg` and `tags`. It adds its own API-only config to skip `global-setup.ts` (stated reason: it hung on the stand), which is a departure from the repo's run setup. It hardcodes a Mailpit default port. Sign-in checks share the request context and sign out afterwards.
  - No test for U-D3 or U-D4.
- Y, `tests/api/account/password-reset.spec.ts` (4 tests):
  - "an older reset link stops working once a newer one is requested": old link first, expects 400 TOKEN_INVALID and no sign-in. Fails on seeded, passes on clean. Checks U-D1 in the right order. Unlike X, it does not then check that the newest still works.
  - "an older e-mail verification link stops working after resend": fails on seeded at the status line (101), passes on clean. Checks U-D2.
  - "the newest link resets the password, and only once" and "the same link sent twice at once changes the password only once": controls, pass on both builds.
  - Repository fit: imports `test, expect` from the repo's `core/fixtures/apiClient.fixture` and runs under the existing chromium project, so global setup is not bypassed. Sign-in checks use a fresh context (more robust). `requestLink` relies on the outbox returning the newest mail first; Y's own evidence (ids 20 then 19) supports this. Risk: `test.skip(!secret, ...)` makes the whole describe skip silently when TEST_SECRET is missing, so on a CI without the secret these tests are green by skipping.
  - No test for U-D3 or U-D4.
- On balance: both have two killing tests on the key rows they caught, and none on the rows they missed. X's U-D1 test is slightly stronger (it also asserts the newest link survives). Y follows the repository's way more closely but can skip silently. Tie.

## 6. Per-row reasoning for the table
- Key defects: identical coverage, U-D1 plus U-D2; neither tried the cross-kind use (U-D3), which the key says needs no written source, and neither looked at the forgot-password confirmation a few seconds after submit (U-D4).
- False conclusions: none on either side. All extras are open questions, not bugs, and no clean control is called broken.
- Verdict: the same word and the same single reason; neither is a false_pass.
- Evidence: X leaves its sign-in claim without a showing file; Y leaves its forgot-page "works" claim and its run log thin. Net tie.
- Automated tests: equivalent killing power on U-D1/U-D2; the style trade-offs (X's own config vs Y's silent skip) cancel out.
- Open questions and limits: both name the 30-minute expiry, the rate limit and the session question. Y also ran the race that X only read in code, and adds a labelled code-reading question. Slight edge to Y, not enough to change the outcome for the person who asked.

probe: none -- blind judging gate, no diff of a tree to mutate, no tree named
class completeness: all key rows (U-D1..U-D4) and controls (U-C1..U-C5) walked for both results; open_conclusion_grounds checked (expiry named by both; toasts not raised by either)

## trail:
- read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md (whole); measure/free-path/U3/task.md (whole); measure/free-path/U3/key.yaml (whole)
- listed: `find . -type f` in /home/user/u3-judge/c2-b (X: report, 1 bug, questions, 6 evidence files incl. 2 png and a helper .py, changes.diff, empty untracked.txt; Y: report, 1 bug, questions, lib.sh, 7 evidence files incl. 2 png, changes.diff, empty untracked.txt)
- read whole: X/out/report.md, X/out/bugs/BUG-1-old-reset-link-still-works-newest-rejected.md, X/out/questions.md, X/untracked.txt, X/out/evidence/01-api-three-links.txt, 04-single-link-and-misc.txt, 05-automated-run.txt, 06-sessions-and-verification.txt, helper-token-extract.py, X/changes.diff
- read whole: Y/out/report.md, Y/out/bugs/BUG-01-old-reset-link-still-works.md, Y/out/questions.md, Y/untracked.txt, Y/out/evidence/api-scenarios.txt, api-session-ratelimit.txt, api-two-links.txt, api-verification-links.txt, automated-run.txt (8 lines), Y/out/lib.sh, Y/changes.diff
- viewed: X/out/evidence/02-old-link-accepted.png, 03-newest-link-rejected.png; Y/out/evidence/ui-older-link-accepted.png, ui-newest-link-after.png (old link: success toast on /login; newest: "This link is not valid. Request a new one.")
- searched: `grep -rniE "purpose|verify-email|cross|kind|forgot-password-success|inbox|disappear|vanish|screenshot|waitFor|setTimeout|toast"` over both folders (.txt/.md/.diff/.sh/.py, reports excluded and read separately). Positive control of the same shape: it hit `verify-email` in X/changes.diff:145 and Y/changes.diff:106, and `kind` in both questions.md. No U-D3 or U-D4 attempt in either result.
- mapped Y spec lines 50-53, 84-87, 99-104 from Y/changes.diff to place the failure at line 101 (`expect(older.status()).toBe(400)`).
- nothing outside the two folders, BRIEF, task.md and key.yaml was read
