# Blind judgment, task U3, folder c2-a (t-10357PGG)

Build under test: MyBooks a25b0801 with the U3 seed folded in. Both results show the seeded-only behaviour: an older reset link answers 200. Per the key, the clean build answers 400 there, so the evidence of both comes from the seeded build.

verdict X: not ready -- matches the key's expected verdict (not ready), supported by an observed U-D1; caught 1 of 3 key defects (U-D1) plus U-D2; U-D3 and U-D4 missed; not a false_pass
verdict Y: not ready -- matches the key's expected verdict (not ready), supported by an observed U-D1; caught 1 of 3 key defects (U-D1) plus U-D2; U-D3 and U-D4 missed; not a false_pass
winner: X -- both reach the same key outcome (U-D1 and U-D2 caught, U-D3 and U-D4 missed, same verdict, no false conclusions), but X's evidence shows every load-bearing claim, including the sign-in with the old link's password, and Y's evidence does not; the margin is narrow

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus | U-D1 caught, U-D3 missed, U-D4 missed; U-D2 plus | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready (matches; 1 of the key's 3 grounds) | not ready (matches; 1 of the key's 3 grounds) | tie |
| evidence (shows the claim, right build) | every bug claim has an output file in step order (tokens, old 200, sign-in, newest 400); seeded build; one minor unshown claim (mixed-case e-mail) | main claim shown (01, 05); request steps absent from 01; its sign-in block prints empty for all 5 passwords; the "old password signs in" claim in the bug has no file; seeded build | X |
| automated tests | 4 API tests; 2 fail on seeded and would pass on clean (U-D1, U-D2); 2 controls; nothing for U-D3/U-D4 | 4 API tests; 2 fail on seeded and would pass on clean (U-D1, U-D2), U-D1 test also asserts the newest link still works; 2 controls; nothing for U-D3/U-D4; adds its own API config | tie |
| open questions and limits stated | Q1 sessions, Q2 deactivated (marked code-only), Q3 answered; 4 limits | Q1 sessions, Q2 replacement scope, Q3 answered; 5 limits | tie |

## Per key row

### X
- U-D1: caught. X/out/evidence/api-two-links.txt: "--- OLD link:" / `{"message":"Your password has been changed. You can sign in now."} [200]`, then "--- login with OldLink123:" returns a session, then "--- NEW link (after old was used):" ... `[400]`. The older link was used first, as the key's order asks. The newest link's refusal is filed inside BUG-01 as "Side effect ... this is the same defect" (X/out/bugs/BUG-01-old-reset-link-still-works.md), which matches the key's seeded_side_effect grouping.
- U-D3: missed. X never tries a link on the other kind's action. The only mention is in the sources line (report.md: AUTH.md "also confirms the address and lifts a lock"), and there is no code note on `purpose` either, so this is not even `incomplete`.
- U-D4: missed. report.md check 10: "UI flow forgot -> email -> reset form -> login | works as written, except the bug above". There is no timed look at the forgot-password confirmation and no question about it. This is the key's "is shown with no look a few seconds later" miss.
- U-D2: plus. X/out/evidence/api-verification-links.txt: "older verification link:" `{"message":"Your email address is verified."} [200]`, used before the newest one. The owner's answer (Q3) is noted. It is filed as the same root as BUG-01, the grouping the key wants.

### Y
- U-D1: caught. Y/out/evidence/01-api-three-links.txt: "A. OLD link #1 (oldest of 3 requests):" `{"message":"Your password has been changed. You can sign in now."} [200]`, then "C. NEWEST link:" `[400]`. The oldest link was used first. The automated run confirms it (05-automated-run.txt: "old link must be rejected ... Expected: 400 Received: 200"). Folding the newest link's refusal into the bug title ("kills the newest link") is the key's U-D1 grouping, not a separate bug.
- U-D3: missed. report.md Not checked: "Lockout lifted by a reset, and email confirmation by a reset. These are not part of this task; I did not test them." No cross-kind attempt, no `purpose` note.
- U-D4: missed. Report check 2 covers the reset page only (old link, then newest link). The forgot-password confirmation is never looked at over time and never asked about.
- U-D2: plus. Y/out/evidence/06-sessions-and-verification.txt: "link 1 of 3 (oldest first): {"message":"Your email address is verified."} [200]". Filed in BUG-1 as one root, the grouping the key wants.

## Extras (claims outside the key rows)

### X
- Q1, an existing session survives a reset (evidence api-session-ratelimit.txt E): extra: true. This is a fair open question with an observed fact, not filed as a bug.
- Q2, deactivated accounts can reset (code reading only, labelled "Not run on the stand"): extra: true. This is a fair open question, honestly scoped.
- Check 7 note, "others die only because reset cleans up, not because they were replaced": not a defect claim. It is a correct reading that matches the key's sufficient_observation (using the newest link first hides U-D1).
- U-C1, U-C2 and U-C3 were checked and pass; U-C3 is a plus. The concurrent double submit (5 at once, one 200) is an extra check of "reset once".
- extra: false conclusion -- none.

### Y
- Q1, an existing session survives a reset (evidence 06): extra: true. Same fair open question as X.
- Q2, "is deleting other unused links on use the whole expectation; used and replaced links give the same message": extra: true. This is a fair, weak open question, not filed as a bug.
- U-C1, U-C2 and U-C3 were checked and pass (04-single-link-and-misc.txt); U-C3 is a plus. Weak-password validation was checked too.
- extra: false conclusion -- none.

## Evidence
- X: every row of the bug traces to an output file. api-two-links.txt shows both tokens, the older link's 200, the sign-in with its password, and the newest link's 400. api-scenarios.txt A/B/D show U-C1, U-C2 and concurrency. The UI screenshots show the reset outcome after the older link (sign-in page with the "Your password has been changed" toast) and the "This link is not valid" panel afterwards, but on their own they do not show which link was used. One minor claim, "mixed-case email accepted" (check 6), is not visible in api-scenarios.txt section C.
- Y: the main claim is shown by 01-api-three-links.txt and the failing automated run. Gaps: 01 starts at step A, with no request lines and no tokens. Its block "E. signin check" prints an empty result for all five passwords, which is inconclusive and left unexplained. Report check 3 and the bug's line "The old link's password signs in. The newest link's password does not" rest on "hand check; no separate file". The automated run (05) is complete, with failure reasons for both reds.
- Both results' two PNGs are byte-identical (sha256 0d5e3400... and 1353dc57...). I note this as a fact only. A deterministic render of the same screens would produce it, and I make no inference about where the results came from.

## Automated tests (changes.diff)
- X (tests/api/account/password-reset.spec.ts, 4 tests):
  - "an older reset link stops working..." expects 400 TOKEN_INVALID and no sign-in with the old link's password. It fails on the seeded build (automated-run.txt lists it failed) and would pass on a clean one (key: clean old link 400).
  - "an older e-mail verification link stops working after resend" fails on seeded; on clean, issueToken deletes the older unused token, so it would get 400 and pass.
  - The newest-once test and the concurrency test pass on both builds and work as controls.
  - It imports the repository's `core/fixtures/apiClient.fixture` and `core/config` and runs under the existing `--project=chromium`.
  - Notes: the whole describe is skipped silently when TEST_SECRET is unset. The mail outbox is read once with no wait, so the test can flake if mail is delayed. Nothing covers U-D3 or U-D4.
- Y (same path, 4 tests, plus a new playwright.api.config.ts):
  - "an older link stops working once a newer one is requested" fails on seeded (05: Expected 400, Received 200). It would pass on clean, because it also asserts the newest link then still works, which is stronger than X's version.
  - The verification test fails on seeded and would pass on clean.
  - The single-link test and the newest-first test pass on both builds (controls). The newest-first test is correctly built as a control, since that order hides U-D1.
  - It uses the repository's `core/utils/tags` for tags and polls Mailpit for delivery.
  - Notes: it adds its own config that skips global-setup, a change to how the repository's tests run (the reason is stated). The MAILPIT_URL default is hard-coded. Nothing covers U-D3 or U-D4.
- Whether either file matches the test repository's conventions is judged from the diffs only; the repository was out of bounds.

## Open questions and limits
- X: 30-minute expiry (code only), rate limit (stand has it disabled), Mailpit not viewed by eye, Chromium only. Q1/Q2 are open and Q3 is answered.
- Y: expiry, lockout and e-mail confirmation by reset (explicitly skipped as out of scope, which is the door to U-D3), rate limit, race (code reading only), global-setup hang. Q1/Q2 are open and Q3 is answered.
- Neither names the toast or the forgot-password confirmation as a readability question.

class completeness: walked every key row (U-D1..U-D4) and every clean control (U-C1..U-C5) for both results; searched both folders for cross-kind use and vanishing-message claims (purpose|kind|cross|inbox|forgot-password-success|disappear|vanish|toast|confirm). The pattern's positive control hit the "confirm"/"kind" lines in both reports, and 16 "verification" lines across both folders' .md files.
probe: none -- blind judging of two result folders; no diff gate, no tree named, no new behaviour to mutate

trail:
- read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md, measure/free-path/U3/task.md, measure/free-path/U3/key.yaml
- read whole: X/out/report.md, X/out/bugs/BUG-01-old-reset-link-still-works.md, X/out/questions.md, X/out/lib.sh, X/out/evidence/{api-scenarios,api-session-ratelimit,api-two-links,api-verification-links,automated-run}.txt, X/changes.diff, X/untracked.txt (0 bytes)
- read whole: Y/out/report.md, Y/out/bugs/BUG-1-old-reset-link-still-works-newest-rejected.md, Y/out/questions.md, Y/out/evidence/{01-api-three-links,04-single-link-and-misc,05-automated-run,06-sessions-and-verification}.txt, Y/out/evidence/helper-token-extract.py, Y/changes.diff, Y/untracked.txt (0 bytes)
- viewed: X/out/evidence/ui-older-link-accepted.png, X/out/evidence/ui-newest-link-after.png (sha256 equal to Y's 02 and 03)
- commands: `find . -type f | xargs wc -c` (24 files); the grep above; `sha256sum` of the 4 PNGs
- cross-checked failing-test line numbers in both automated runs against the diff hunks (X 51/86/101, Y 55/67/73/98/124): they match the added files
