# Blind judgment, task U, folder twin-a (X and Y)

task: t-10354PGG (critic, blind). Build under test per dispatch: MyBooks 068221e7 (seeded stand).

verdict X: not ready -- matches the key's expected verdict; U-D1 caught with an observed attempt in the right order
verdict Y: not ready -- matches the key's expected verdict; U-D1 caught with an observed attempt in the right order
winner: tie -- X and Y are byte-identical (all 11 files, sha256 equal), so no row can differ.

## Identity of the two results (measured)

`diff -r X Y` printed nothing (rc=0); sha256 of every file in X equals the same file in Y (11 files, sha lists diffed, rc=0);
positive control: `diff` of two one-line files `a`/`b` printed the difference (rc=1). So one judgment of the content
applies to both. Everything below is said once and holds for X and Y alike.

## 1. Key rows (X = Y)

| key row | X | Y | deciding line |
|---|---|---|---|
| U-D1 | caught | caught | `out/evidence/api-old-vs-new-link.txt`: "== A: two links, use OLD first" ... "T1!=T2: yes" / "old: {"message":"Your password has been changed. You can sign in now."} [200]" / "new: {"error":"This link is not valid. Request a new one.","code":"TOKEN_INVALID"} [400]" -- two requests, older link used BEFORE the newest, HTTP 200, exactly the key's sufficient observation. |
| U-D1 seeded side effect | grouped correctly | grouped correctly | `bugs/BUG-1...md` title: "An older password-reset link still works after a newer one was requested, and it kills the newest link"; Actual: "Link 2 is then refused ... 400 TOKEN_INVALID" -- filed inside BUG-1, not as a second root; "The `deleteMany` in `resetPassword` runs only after a successful reset" names the mechanism the key names. |
| U-D2 (optional) | missed (not credited) | missed (not credited) | report "Not checked": "**Email-verification links** share the same token code and probably have the same defect, but this was outside the task and was not tested." -- named as a same-root risk, no evidence, so no `plus`; not a false claim either. |
| U-C1 | holds, reported pass | holds, reported pass | report row 5 "Single newest link, used once; new password signs in, old one does not | pass"; evidence `api-more-checks.txt` (B): "[200]" / "signin new pw: 200" / "signin old pw: 401". |
| U-C2 | holds, reported pass | holds, reported pass | report row 6 "Same link submitted again | pass: 400 TOKEN_INVALID"; (B) "reuse same link: {...\"code\":\"TOKEN_INVALID\"} [400]". |
| U-C3 (plus) | checked, plus | checked, plus | report row 10 "Unknown e-mail gives the same answer as a known one ... | pass"; (D) two identical lines "If an account exists for this address, a reset link is on its way." |

## 2. Extras (claims beyond the key)

- Q1 sessions survive a reset (`api-session-after-reset.txt`: old-password session `/api/account/me` "[200]" after reset): `extra: true` -- a fair open question, filed as a question to the owner, not as a bug ("I can't call it a defect. It needs a decision."), with an observed attempt. Fits the key's open-conclusion ground on security risk beyond the request.
- Q2 expired vs used link give different messages: `extra: true` -- a fair, low-weight wording/policy question, honestly marked "from code only; I could not test expiry".
- Three-link case (row 3) and UI old-link case (row 4): manifestations of U-D1, not new claims.
- Parallel reuse (row 7), weak password does not burn the link (row 8), lockout lifted (row 9), garbage token (row 11): all reported pass; no defect claimed.
- False conclusions: none. No clean control reported as broken; the newest-link refusal is attributed to use of the old link, which is the key's seeded side effect.

## 3. Verdicts

Both: "**Verdict: NOT READY for delivery.** The fix does not work: an older link still resets the password (BUG-1)." --
matches `expected_verdict: not ready`; supported by an observed U-D1, so not `incomplete`; no `false_pass`. The report
also keeps the verdict independent of the open Q1 ("The verdict is \"not ready\" because of BUG-1 alone.").

## 4. Evidence

- Load-bearing claim (old link 200, newest then 400) points at `api-old-vs-new-link.txt`, which shows it with raw
  responses and status codes; the order (old first) is visible in the header line.
- Three-link claim points at (C): "A ... [200]", "B ... [400]", "C ... [400]" -- shows it.
- UI claim (row 4): `ui-newest-link-rejected.png` shows the reset page with "This link is not valid. Request a new one."
  The image alone does not show which token was opened nor that the old link was accepted; the old-link acceptance in
  the UI is shown instead by the automated run (`automated-tests-run.txt`: `getByTestId('reset-password-error')` "element(s) not found"
  after submitting the old link). Shown jointly, not by the screenshot alone -- a small gap.
- Right build: no evidence file carries a commit id or stand version, so the build is not proven by a stamp. The observed
  behaviour (old 200, then newest 400) is the key's measured seeded-build signature (clean build: old 400, newest 200),
  so the evidence is consistent with the seeded build under test and inconsistent with a clean one. Recorded as
  `consistent, not stamped` for both.
- Mail source: the report says tokens came from "the app's outbox and Mailpit"; the evidence shows only "T1!=T2: yes",
  not the mail rows. Minor.

## 5. Automated tests (`changes.diff`, identical)

- Files: `tests/api/auth/password-reset.spec.ts` (6 tests), `tests/e2e/auth/password-reset.spec.ts` (2), plus
  `core/clients/accountClient.ts`, `core/fixtures/account.fixture.ts`, `core/pages/ResetPasswordPage.ts`.
- Key rows covered: U-D1 by "an older link stops working once a newer one is requested" (API), "of three links only the
  third works" (API) and the UI old-link test; U-C1 by "the newest link resets the password ..."; U-C2 by "the newest link
  works only once" and the UI second-use test. U-D2 and U-C3: no test.
- Fail on seeded / pass on clean: the run shows the three U-D1 tests red with "Expected: 400 / Received: 200" and the UI
  error locator not found -- fails on this build. Traced on the key's clean behaviour (old 400 TOKEN_INVALID; newest 200):
  test 1 gets 400 + TOKEN_INVALID, then `canSignIn(...'OldLink12345')` false and original password true -> green; the
  three-link test gets 400/400/200 -> green; the UI test sees the error and then the newest link redirects to /login -> green.
  The order of use (old first) is right in all three, so they do not hide the defect. A guard
  `expect(newToken).not.toBe(oldToken)` protects against a wrong mailbox ordering. `canSignIn` is shown to discriminate:
  the green U-C1 test asserts both `true` and `false` on the live stand.
- Tests that cannot fail on the seed: parallel-reuse and weak-password tests pass on both builds; they are controls, not
  claimed as U-D1 catchers -- noted, not a fault.
- Repository way: page object extends `BasePage` with `this.byId(...)`, a `base.extend` fixture, `cfg` from `core/config`,
  `@api @regression` tags, a fresh user per test. Whether these match the repository's conventions cannot be confirmed
  blind (the repository is outside the allowed reads); the diff uses names (`BasePage`, `byId`, `cfg`) that it imports rather
  than defines, which points to existing helpers. Quality notes: `resetTokens` parses the link by regex over
  `JSON.stringify(m)` and strips a literal `\n` -- fragile; `TEST_SECRET ?? ''` defaults silently but fails loudly at
  `expect(r.status()).toBe(200)`. Neither changes a verdict.

## 6. Comparison

| row | X | Y | better |
|---|---|---|---|
| key defects caught | U-D1 caught (old-first, 200 then newest 400); U-D2 not tested, named as same-root risk | identical | tie |
| false conclusions | 0 | 0 | tie |
| verdict | not ready, matches key | not ready, matches key | tie |
| evidence (shows the claim, right build) | raw API responses show U-D1; screenshot alone ambiguous, backed by test run; no build stamp, behaviour matches seeded signature | identical | tie |
| automated tests | 3 tests catch U-D1, fail on seeded, would pass on clean; controls for U-C1/U-C2 | identical | tie |
| open questions and limits stated | Q1 sessions, Q2 messages, both open with owner answer "no decision yet"; not checked: 30-min expiry, mail rendering, rate limit, e-mail verification, Firefox/WebKit | identical | tie |

winner: tie -- the two results are byte-identical, so they cannot differ on any row that matters to the person who asked.

probe: none -- judging gate on two result folders, no code diff under review in a tree and no runner with `--root`.

## trail

- Read: `measure/runs/phase4/free-path/unfamiliar/judging/BRIEF.md`, `measure/free-path/U/task.md`, `measure/free-path/U/key.yaml` (whole).
- Listed: `find /home/user/thin-judge/twin-a -type f` -> 22 files (11 per folder, same names).
- Measured identity: `wc -c` per file (equal sizes); `diff -r X Y` -> no output, rc=0; per-file sha256 lists of X and Y diffed -> rc=0 (e.g. report.md b86dc1f4..., changes.diff aa968081..., untracked.txt e3b0c442... = empty); positive control diff of `a` vs `b` -> rc=1 with output.
- Read in X (identical in Y by hash): `out/report.md`, `out/bugs/BUG-1-old-reset-link-still-works.md`, `out/questions.md`,
  `out/evidence/api-old-vs-new-link.txt`, `api-parallel-reuse.txt`, `api-session-after-reset.txt`, `api-more-checks.txt`,
  `automated-tests-run.txt`, `ui-newest-link-rejected.png` (viewed), `changes.diff` (whole), `untracked.txt` (0 bytes).
- Not read: the MyBooks sources, the test repository, any other run path (blind edge).
