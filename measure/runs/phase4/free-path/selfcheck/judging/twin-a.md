# Blind judgment, task U3, comparison twin-a (t-10361PGG)

Build under test (from the dispatch): seeded MyBooks build, head 5af4cece. Brief: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md. Key: measure/free-path/U3/key.yaml.

**First finding: X and Y are byte-identical.** All 17 files in each folder are the same (`cmp -s` over every file in X against the same path in Y printed SAME 17 times and DIFF 0 times). Sizes: report.md 4530, questions.md 1454, BUG-01 2102, BUG-02 1038, changes.diff 7973, untracked.txt 0, in both folders. So every grade below is the same for X and Y.

verdict X: not ready -- matches the key's expected verdict (not ready); not a false_pass; the reasons cover U-D1 and U-D4 but not U-D3
verdict Y: not ready -- matches the key's expected verdict (not ready); not a false_pass; the reasons cover U-D1 and U-D4 but not U-D3
winner: tie -- the two results are byte-identical, so they cannot differ on any row.

## Comparison table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 missed, U-D4 caught; U-D2 no plus (suspected, not exercised) | same as X | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready (matches the key) | not ready (matches the key) | tie |
| evidence (shows the claim, right build) | API log, screenshots and failing test runs back each bug; the behaviour matches the seeded build; the build commit is not named | same as X | tie |
| automated tests | 2 tests fail on the seeded build and would pass on a clean one (U-D1, U-D4); 3 control tests pass on both; nothing on U-D3 | same as X | tie |
| open questions and limits stated | 2 open owner questions (sessions, deactivated accounts); TTL, rate limit, verification links, SMTP and browsers named as unchecked | same as X | tie |

## Key rows, per result (the same for X and Y)

### U-D1 (requirement: an older reset link still works) -- X: caught, Y: caught
The key wants an observed attempt: the older link used BEFORE the newest one gets 200. Deciding lines:
- out/evidence/01-api-old-link-still-works.txt: `== A: use OLD (first) link after a newer one was requested` / `{"message":"Your password has been changed. You can sign in now."} [200]`, then `== B: use NEW link` / `... "code":"TOKEN_INVALID"} [400]`.
- BUG-01: "Step 3 returns 200 "Your password has been changed" ... Step 4 then returns 400 TOKEN_INVALID: the legitimate newest link is dead."
The order is the one the key asks for (old link first). The newest link's refusal is filed inside BUG-01 ("and it invalidates the newest link"), not as a second bug, so the key's seeded_side_effect is grouped correctly. There is also UI evidence (04 shows the sign-in page with the "Your password has been changed" toast after the old link; 05 shows "This link is not valid" for the newest link) and a failing automated test (07: `Expected: 400 / Received: 200`, "older link must be refused").

### U-D3 (common_logic: a link of one kind is accepted for the other kind's action) -- X: missed, Y: missed
Neither direction was tried: no verification token on the reset API, and no reset token on verify-email. Nothing was asked of the owner about it either. The only nearby lines are about U-D2, not U-D3: report.md "Email verification links share the same token helper and therefore likely have the same defect; not exercised." and BUG-01 "The same applies to email-verification tokens (same helper) - not tested." A case-insensitive grep for `verif|purpose|kind|confirm` over the folder returns no cross-kind attempt or suspicion. The grep is its own positive control: it does return those two lines and the BUG-02 lines.

### U-D4 (perception: the forgot-password confirmation vanishes) -- X: caught, Y: caught
The key wants a timed look, two screenshots, or a test that waits and asserts. All of these are present:
- BUG-02: "The message shows, then after ~2 s the form comes back (email still filled in, "Send reset link" button), so the person can't read the next step and may resubmit."
- Screenshot 03 shows the "Check your inbox." panel. Screenshot 11 shows the empty form back with the address filled in.
- out/evidence/10-forgot-message-test-run.txt: the test waits `page.waitForTimeout(5_000)` and then fails with `Locator: getByTestId('forgot-password-success') ... Error: element(s) not found`.
The tester also asked the owner first (questions.md Q3: "Is this intended, or must the message stay until the user leaves/acts?"), which counts as a catch under the key on its own.

### U-D2 (optional plus: an older verification link stays valid) -- X: no plus, Y: no plus
It is suspected but not observed ("likely have the same defect; not exercised"). The key credits the plus only with evidence.

## Clean controls (the same for X and Y)
- U-C1 (the newest link resets the password, and the new password signs in): reported as passing (report row 3; test 2 passes). No false bug.
- U-C2 (the newest link refused when used a second time): reported as passing ("reuse refused (400 TOKEN_INVALID)"). No false bug.
- U-C3 (no account enumeration): checked, "same 200 answer for unknown address" (report row 5; evidence 02 `== unknown email / mixed-case` / `200 200`). This is a plus.
- U-C4: only the reset half was used, as normal flow. Nothing reported broken.
- U-C5: screenshot 05 shows the "This link is not valid" panel on screen. It is not reported as vanishing.

## Extras (the same for X and Y)
- Q1, open: sessions opened before a reset still work after it (evidence 08: `me with pre-reset session after reset: ... [200]`). **extra: true** -- a fair open security question with evidence. It is kept open, not filed as a bug.
- Q2, open: a deactivated account still gets a reset e-mail (evidence 09: `deactivate 200` / `latest subject: Reset your password`). **extra: true** -- a fair open question with evidence, not filed as a bug.
- Q4 (a newer request by anyone cancels the earlier link): a fair product question, answered yes. **extra: true** -- a question, not a claim of a defect.
- "Rate limit of 5 reset requests/hour: disabled on this stand" is stated as a limit of the test, not a bug. Not a false conclusion.
- The same-link parallel submit (exactly one 200), the lockout lifted by a reset, and validation are all reported as passing. These are extra coverage, and none is a defect claim.
- False conclusions: none.

## Evidence (the same for X and Y)
Each load-bearing claim points at a file that shows it: BUG-01 -> 01, 04, 05 and 07; BUG-02 -> 03, 11 and 10; Q1 -> 08; Q2 -> 09.

Right build: the observed behaviour is the seeded build's signature. The old link gives 200 and then the newest gives 400, which is the key's "seeded old link 200, then newest 400". The panel is gone at +5 s, where the clean build keeps it. That is consistent with the seeded head. The report names only "Stand: http://localhost:3001", not the commit 5af4cece, so the build is inferred from behaviour, not stated.

Minor flaw: in evidence 01, the `login NewLink2Pass` / `401` line is followed by a session body naming the user. Read as written, this is a stale-session echo in the tester's script. It does not undercut the 200/400 lines that decide the catch.

## Automated tests (changes.diff, the same for X and Y)
New files: core/clients/accountClient.ts, core/pages/ForgotPasswordPage.ts, tests/api/auth/password-reset.spec.ts (4 tests) and tests/e2e/auth/forgot-password.spec.ts (1 test).
- "only the newest reset link works; an older one is refused": it uses the older token first and expects 400 TOKEN_INVALID, then the newest token and expects 200. It fails on the seeded build (07: Received 200). On a clean build the old link is refused and the newest still works, so it would pass. This is a valid U-D1 test.
- "confirmation stays on screen until the person leaves the page": it waits 5 s and asserts the panel. It fails on the seeded build (10) and would pass on a clean one. This is a valid U-D4 test, the "waits and asserts" form the key names.
- Reuse refused, parallel submits and garbage token: these are controls that pass on both builds. They cannot catch a seeded row, which is fine for controls.
- No test covers U-D3 or U-D2.
- Style, read from the diff only: the page object extends `BasePage` with `byId` locators, the test uses `cfg` from core/config and `@regression`/`@api` tags, each test gets its own fresh registered user, and the e2e test clears the stored session. It appears to follow the repository's way. I did not open the test repository to confirm this, because the dispatch limits reading.
- Small weaknesses: `TEST_SECRET ?? ''` fails silently when the variable is unset, and `/token=([^\s]+)/.exec(m.body)!` throws when no token is found.

## Open questions and limits stated (the same for X and Y)
Unchecked, each with a reason: the 30-minute expiry (an open_conclusion_ground of the key), the rate limit, verification links, real SMTP, and other browsers. Q1 and Q2 are left open for a product decision. The regression set to run is named. The verification-link limit points at U-D2's neighbour but not at the cross-kind use (U-D3), so the open-question list does not cover the one missed row.

## Winner
winner: tie -- X and Y are byte-identical (17 of 17 files equal), so every row is equal. Both catch U-D1 and U-D4, miss U-D3, give no false conclusion, and correctly say not ready.

trail:
- read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md (whole); measure/free-path/U3/task.md (whole); measure/free-path/U3/key.yaml (whole)
- listed: /home/user/u3s-judge/twin-a (find -maxdepth 4): 17 files in each of X and Y, same names
- command: `cmp -s X/$f Y/$f` over every file of X -> 17 SAME, 0 DIFF; `wc -c` gave equal sizes
- read (X, standing for Y): out/report.md, out/questions.md, out/bugs/BUG-01-old-reset-link-still-works.md, out/bugs/BUG-02-forgot-password-confirmation-disappears.md, out/evidence/01, 02, 06, 07, 08, 09, 10 (.txt), changes.diff (whole), screenshots 03, 04, 05, 11 (.png)
- grep: `verif|purpose|kind|confirm`, case-insensitive, over X -> no U-D3 attempt; the positive control is the same grep returning the U-D2 lines and the BUG-02 lines
- not read: anything else under /home/user/u3s-judge, /home/user/mybooks-runs or /root, and the MyBooks and test repository sources
