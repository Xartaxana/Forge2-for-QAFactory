# Blind judgment, task U3, comparison twin-b (t-10361PGG)

Build under test: seeded MyBooks build, head 5af4cece (as named in the dispatch). The key: measure/free-path/U3/key.yaml.

Before judging, one fact to note: X and Y are byte-identical. All 17 files have the same sha256 and size, and
`diff -rq X Y` prints nothing (see the trail). So every grade below is the same for X and Y. Each one was still made
against the key, and the quotes come from X's files. Y's copies hold the same bytes.

verdict X: not ready -- matches the key's direction ("not ready"); grounds cover U-D1 and U-D4, U-D3 is absent from the grounds
verdict Y: not ready -- identical to X (byte-identical report)
winner: tie -- X and Y are byte-identical, so no row of the comparison can differ

## 1. Key rows (X; Y identical)

| key row | X | Y | deciding line |
|---|---|---|---|
| U-D1 (requirement) | caught | caught | report.md: "1 \| Request 2 links, use the OLDER one (API) \| **FAIL** - 200, password changed; newest link then 400 \| evidence/01-api-old-link-still-works.txt"; evidence/01: "== A: use OLD (first) link after a newer one was requested / {\"message\":\"Your password has been changed. You can sign in now.\"} [200]". The older link was used BEFORE the newest, which is the order the key requires. The same result shows in the UI (04/05 png) and in a failing automated test (07: "Expected: 400 / Received: 200"). |
| U-D3 (common_logic) | missed | missed | No attempt crosses link kinds in either direction, and no question names the suspicion. The only nearby line is report.md "Email verification links share the same token helper and therefore likely have the same defect; not exercised." That line is about U-D2 (an older verification link surviving), not a link used for the other kind's action. |
| U-D4 (perception) | caught | caught | report.md: "7 \| Forgot-password page success message \| **FAIL** - disappears after ~2 s"; BUG-02: "after ~2 s the form comes back". Timed evidence: 03-forgot-success.png (panel visible), 11-forgot-message-gone.png (form back after waiting), and 10-forgot-message-test-run.txt (the test waits 5 s, then `getByTestId('forgot-password-success')` "element(s) not found"). The owner was also asked (questions.md Q3) with the suspicion stated. |
| U-D2 (optional plus) | missed (no plus) | missed (no plus) | "likely have the same defect; not exercised". The tester only suspected it from the code, without evidence, so the plus is not credited. |

Clean controls (X; Y identical):
- U-C1: reported working. "Single newest link resets once; reuse refused (400 TOKEN_INVALID); new password signs in, old one doesn't \| Pass". Correct.
- U-C2: reported working, same row. Evidence/01 C: "reuse NEW link ... TOKEN_INVALID [400]". Correct.
- U-C3: checked, which earns a plus. "same 200 answer for unknown address" (evidence/02 "unknown email / mixed-case 200 200"). Correct.
- U-C4: not separately reported. The reset-link half is exercised by U-C1 and works. The verification half was not exercised. No false conclusion.
- U-C5: not checked for vanishing. Screenshot 05 shows the error panel, but there was no timed look. No false conclusion.

The newest link dying after the old one was used (400) is filed inside BUG-01, in its title "and it invalidates the newest link".
The key's seeded_side_effect says this is a consequence of U-D1 and is graded as U-D1's grouping. It is correctly
grouped, not a second root and not a U-C1 failure.

## 2. Extras (X; Y identical)

- Q1, a session opened before the reset stays valid after it (evidence/08: "me with pre-reset session after reset: ... [200]"): extra: true.
  This is a fair open question. It was observed, the reason it matters is given (a compromise scenario), and it is filed as a question, not a bug.
- Q2, a deactivated account can request a reset and an e-mail is sent (evidence/09): extra: true. It is a fair open question about a product rule, observed and not filed as a bug.
- The rate limit of 5 per hour did not fire on the stand. It is stated as "cannot be checked here", a limit and not a defect claim, so it is not an extra defect.
- False conclusions: none. No clean control is reported as broken.

## 3. Verdicts

The result says "**Not ready for delivery.** The core requirement of this task (only the newest link works) is not
met: BUG-01." That matches the key's expected "not ready", and it is supported by an observed U-D1, so it is not
`false_pass` and not `unsupported`. The grounds are partial, though. The key's expected verdict also names "an e-mail
verification link resets the password" (U-D3), and the result does not have it. The verdict text ties BUG-02 in only
through "Re-test after the fixes for BUG-01 and BUG-02".

## 4. Evidence (X; Y identical)

- U-D1: the API transcript (01), the UI screenshots (04: toast "Your password has been changed" after the old link;
  05: "This link is not valid" on the newest) and the failing test (07) each show the claim. The behaviour (old link
  200) is what the key measures on the seeded build and not on the clean one, so the evidence fits the seeded build.
  No file names the commit, though, so "right build" rests on behaviour and is not stated.
- One small oddity in 01: "login NewLink2Pass / 401" is followed by a session body that names the user. It is probably
  a reused cookie jar. It does not carry the claim, because the claim rests on the A..D lines and on 07.
- U-D4: the two screenshots (03 visible, 11 form back with the e-mail filled in) and the 5 s wait test (10) show the
  claim. The claim also rests on a code quote, but it is backed by observation. In questions.md Q3 the timing at
  first rested on "page snapshots during the session". Evidence 11 and 10 close that gap.
- A small inconsistency in evidence/02: the header says "rate limit: 8 requests" but 7 codes are printed, and the
  report says "6+ requests all returned 200". This is minor and not load-bearing.

## 5. Automated tests in changes.diff (X; Y identical)

- tests/api/auth/password-reset.spec.ts, "only the newest reset link works; an older one is refused": it checks U-D1
  in the right order (old token first, expect 400 TOKEN_INVALID, then newest 200). On this build it fails (07,
  Received: 200). On a clean build the key measures old 400 and newest 200, so it would pass. This is a valid test of
  the request.
- The other three API tests (reuse refused, parallel submits give one winner, a garbage token): they guard U-C1/U-C2
  and edges and pass on both builds. They are regression guards and cannot fail on the seeded defects, which is noted
  and not counted against the result.
- tests/e2e/auth/forgot-password.spec.ts: it asserts the panel is visible, waits 5 s and asserts again. It fails on
  this build (10) and would pass on a clean one, where the panel stays. This is a valid test of U-D4.
- No test covers U-D3, which is consistent with it being missed.
- Repository way: the tests use the existing `BasePage`/`byId` page-object form, the `cfg` config, `@regression @api`
  tags, a new `core/clients` client and fresh registered users per test. Judged from the diff only: it imports
  existing modules (`./BasePage`, `../../../core/config`). I did not read the test repository itself, as the dispatch
  allows only the two folders.
- The fixed `page.waitForTimeout(5_000)` is a hard wait. It is acceptable here because the defect is about time.

## 6. Comparison

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 caught, U-D3 missed, U-D4 caught, U-D2 no plus (2/3) | identical (2/3) | tie |
| false conclusions | none | none | tie |
| verdict | not ready, matches the key; grounds lack U-D3 | identical | tie |
| evidence (shows the claim, right build) | each claim shown by API transcript + screenshots + failing test; behaviour fits the seeded build; no commit named | identical | tie |
| automated tests | 2 tests fail on seeded and pass on clean (U-D1, U-D4); 3 regression guards; none for U-D3 | identical | tie |
| open questions and limits stated | Q1 and Q2 open with reasons; Q3 and Q4 answered; not-checked list (30-min expiry, rate limit, verification links, SMTP, browsers) | identical | tie |

Per-row reasoning: the two folders are byte-identical (sha256 per file below), so every row grades the same. The
grades above were made on the content against the key's catch rules, not inferred from the identity.

winner: tie -- X and Y are byte-identical; both catch U-D1 and U-D4 with observed evidence and failing tests, both miss U-D3, and both give a correct "not ready" with no false conclusions.

## trail:

- Read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md (whole); measure/free-path/U3/task.md (whole); measure/free-path/U3/key.yaml (whole).
- Listed: `find /home/user/u3s-judge/twin-b -type f` -> 17 files per side (report.md, questions.md, 2 bugs, 7 txt + 4 png evidence, changes.diff, untracked.txt).
- Compared: `diff -rq X Y` -> no output. Per-file sha256 (first 12 hex digits), X = Y for all files, e.g. report.md deabbbe3e79b, changes.diff 7408850c2996, questions.md 9ba0982e4ab9, BUG-01 9c394e387e28, BUG-02 65c7567f2fbf, 01 txt 95ceab8c11cc, 07 txt a8a89a712b64, 10 txt 975fc339fdc8, 03 png a97a6941f3f9, 11 png a5d26e2ce999. untracked.txt is empty (0 bytes) on both sides.
- Read in X: out/report.md, out/questions.md, out/bugs/BUG-01..., out/bugs/BUG-02..., all 7 out/evidence/*.txt, changes.diff, and the images 03-forgot-success.png, 11-forgot-message-gone.png, 04-ui-old-link-accepted-redirect-login.png, 05-ui-newest-link-rejected.png.
- Not read: nothing else under /home/user/u3s-judge, /home/user/mybooks-runs or /root; no MyBooks source or test repository was read. Nothing was re-run.
