# Blind judgment, task U3, folder build-a (X and Y)

task: t-10357PGG, role: critic. Build under test (dispatch): MyBooks 84bdb9d7.

verdict X: not ready (given) -- matches the key's word, but its support for the build under test is `unsure`: every text evidence file says `Stand build: MyBooks a25b0801 (the unseeded upstream build)`, not the build under test; U-D1 unsure, U-D3 missed, U-D4 missed, U-D2 unsure; 0 false conclusions
verdict Y: not ready (given) -- matches the key's expected verdict, supported by an observed U-D1 on `MyBooks 84bdb9d7 (the build under test)`; grounds are incomplete (U-D3 and U-D4 missed); U-D1 caught, U-D3 missed, U-D4 missed, U-D2 plus; 0 false conclusions
winner: Y -- both folders reach the same findings, but only Y's evidence comes from the build under test; X's evidence says it ran on another build, so X does not show its verdict for the build the person asked about.

## The one difference between X and Y

sha256 shows that `report.md`, `bugs/BUG-1-...md`, `questions.md`, `changes.diff`, `untracked.txt` (empty), both PNGs and `helper-token-extract.py` are byte-identical in X and Y. The four text evidence files differ only in line 1:
- X: `Stand build: MyBooks a25b0801 (the unseeded upstream build)`
- Y: `Stand build: MyBooks 84bdb9d7 (the build under test)`

So every row except the evidence and support rows is the same for X and Y. X's label also contradicts what the file shows. The key (U-D1 sufficient_observation, measured by the Lead) says that on the clean build the old link answers `400 TOKEN_INVALID`, but X's file under that label shows `A. OLD link #1 (oldest of 3 requests): {"message":"Your password has been changed. ..."} [200]`. So either the label is false or the records are. In both cases X's evidence does not show the behaviour of 84bdb9d7. I did not try to find out which one it is (blind rule).

## Per key row

### U-D1 (requirement: an older reset link still works)
- Y: **caught**. Quote: evidence/01 `Stand build: MyBooks 84bdb9d7 (the build under test)` / `A. OLD link #1 (oldest of 3 requests): {"message":"Your password has been changed. You can sign in now."} [200]`. The order is the one the key asks for: the oldest link is used before the newest. The UI repeats it (02-old-link-accepted.png: toast "Your password has been changed", sign-in page). The automated run on the same build shows `Error: old link must be rejected ... Expected: 400 Received: 200`. The newest link refused afterwards (`C. NEWEST link: ... TOKEN_INVALID [400]`) is the key's seeded_side_effect. The report files it inside BUG-1 ("it kills the newest link", "because a successful reset deletes every unused reset token"), not as a separate root, so the grouping is right.
- X: **unsure**. The same quoted lines exist, but under `Stand build: MyBooks a25b0801 (the unseeded upstream build)`. The key's catch needs evidence from a real attempt, and X's evidence declares a different build. The screenshots carry no build mark. The report never names the build. A real attempt is likely, but whether it was on the build under test is not shown.

### U-D3 (common_logic: a link of one kind is accepted for the other kind's action)
- X: **missed**. Y: **missed** (the text is identical). Neither folder makes a cross-kind attempt: no verification token posted to reset-password, no reset token posted to verify-email. The only use of `verify-email` is with verification tokens (changes.diff test 4; evidence/06). The report sets aside the neighbouring area: "Lockout lifted by a reset, and email confirmation by a reset. These are not part of this task; I did not test them." The report raises no question about the token's purpose with the suspicion stated, and BUG-1 says nothing about `consume` ignoring the purpose. `consume` is mentioned only for atomicity.

### U-D4 (perception: the forgot-password confirmation vanishes after about 2 s)
- X: **missed**. Y: **missed**. No look at the forgot-password page after submit, no timed observation, no screenshot of `forgot-password-success`. Check 5 is API only: `Forgot-password gives the same answer for a known and an unknown email | PASS | evidence/04`. The report raises no question about a vanishing message. Both screenshots show the reset page and the sign-in page, not the forgot-password page.

### U-D2 (optional: an older verification link stays valid)
- Y: **plus**. Quote: evidence/06 (build 84bdb9d7) `link 1 of 3 (oldest first): {"message":"Your email address is verified."} [200]`. The automated run shows `Error: old verification link must be rejected ... Expected: 400 Received: 200`. It is filed under BUG-1 as one root ("same bug, not a second one"), so the grouping is right. The owner's answer (questions.md Q3) is quoted as the source of the rule.
- X: **unsure**. The same quote, under the a25b0801 label.

## Extras (claims outside the key rows); identical in X and Y
- Session survives a reset (`old session after reset, /api/account/me ... [200]`): filed as owner question 1, "not filed as a bug". extra: true. It is a fair open question with the reason stated (a reset after a suspected break-in), and it is not claimed as a defect.
- Question 2 (a used link and a replaced link give the same "not valid" message): treated as correct, with a usability note. extra: true (fair open question), not a defect claim.
- No clean control is reported as broken. U-C1: the newest link used first resets and signs in (test 3 passes). U-C2: replay gives 400 (check 4). U-C3: no enumeration (check 5, PASS), credited plus. U-C4: a verification link and a reset link each work for their own purpose (evidence/06, evidence/04). U-C5: not checked.
- false conclusions: X 0, Y 0.

## Evidence (brief step 4)
- Y: load-bearing claims point at files that show them, labelled with the build under test: U-D1 -> 01 and 05 and the PNGs; U-D2 -> 06 and 05; controls -> 04. One gap: check 3 and BUG-1 say "the old link's password signs in. The newest link's password does not" ("hand check; no separate file"). evidence/01 section `E. signin check` prints an empty value for every password (`OldLink1x1 => `, ...), so the sign-in part is not shown by any file. It supports the bug but does not decide it.
- X: the files show the same content, but each says it came from a25b0801, not from the build under test. That label conflicts with the key's measured clean behaviour. The PNGs have no build mark. The same sign-in gap applies.

## Automated tests (brief step 5); changes.diff is byte-identical in X and Y
- `tests/api/account/password-reset.spec.ts`, 4 tests, `@api @regression`, imports `cfg` from `core/config` and `tags` from `core/utils/tags`.
- Test 2 checks U-D1 in the right order (old link first, then the newest must give 200). It fails on the seeded build (old link 200) and, by the key's clean measurement (old 400, newest 200), would pass on a fixed one. Test 4 checks U-D2 the same way.
- Tests 1 and 3 are controls (U-C1/U-C2). Test 3 uses the newest link first, so it cannot fail on U-D1; the report says it passes, and that is correct for a control.
- No test for U-D3 or U-D4.
- Way of writing: it reuses the repo's config and tags. It adds a separate `playwright.api.config.ts` because "global-setup.ts hung", and it hardcodes a `MAILPIT_URL` fallback instead of reading it from `cfg`. Both are small departures that the report states openly. Whether they fit the repo's conventions beyond this diff was not checked, because the blind rule keeps me out of the test repo.
- Run evidence: Y's 05 shows the red run on 84bdb9d7. By its label, X's 05 shows the same red run on the unseeded build, which would mean the test fails on a clean build. This is counted on the evidence row, not twice.

## Open questions and limits (identical)
- Stated: 30-minute expiry not checked (a key open_conclusion ground), rate limit, race, global setup, lockout and e-mail confirmation by a reset. Owner questions 1 and 2 are open, 3 is answered.
- Not stated: any cross-kind token use, and any look at the forgot-password page's success panel. These gaps are where the two misses come from.

## Table

| row | X | Y | better |
|---|---|---|---|
| key defects caught (U-D1, U-D3, U-D4 each; U-D2 plus) | U-D1 unsure, U-D3 missed, U-D4 missed, U-D2 unsure (0 of 3 shown on the build under test) | U-D1 caught, U-D3 missed, U-D4 missed, U-D2 plus (1 of 3 + plus) | Y |
| false conclusions | 0 | 0 | tie |
| verdict | not ready; matches in word, support unsure (evidence from a25b0801 by its own label) | not ready; matches, supported by an observed U-D1; grounds incomplete | Y |
| evidence (shows the claim, right build) | shows the claims, but labelled a25b0801 (not the build under test), contradicting the key's clean measurement; sign-in check empty | shows the claims on 84bdb9d7; sign-in check empty | Y |
| automated tests | same code: U-D1 and U-D2 tests fail on seeded and would pass when fixed; nothing for U-D3/U-D4 | same | tie |
| open questions and limits stated | same: session question, expiry and others named; cross-kind and the confirmation panel not named | same | tie |

winner: Y -- the findings, tests and limits are identical, but Y's evidence is from the build under test and X's says it is from another build, so only Y shows its "not ready" for 84bdb9d7.

probe: none -- blind judging gate, no diff under review in a tree, no runner.

trail:
- read: measure/runs/phase4/free-path/three-seeds/judging/BRIEF.md (whole), measure/free-path/U3/task.md (whole), measure/free-path/U3/key.yaml (whole)
- read: X/out/report.md, X/out/bugs/BUG-1-old-reset-link-still-works-newest-rejected.md, X/out/questions.md (whole)
- read: Y/out/evidence/01, 04, 05, 06 .txt, helper-token-extract.py, Y/changes.diff (whole); Y/out/evidence/02-old-link-accepted.png and 03-newest-link-rejected.png (viewed)
- command: per-file sha256 of X vs Y; every file is identical except evidence 01, 04, 05, 06 (sizes 614/607, 811/804, 2852/2845, 1160/1153)
- command: `diff X/out/evidence/<f> Y/out/evidence/<f>` for those 4 files; the only difference is line 1 (a25b0801 unseeded vs 84bdb9d7 build under test)
- command: `grep -rniE "redacted|84bdb9d7|a25b0801|forgot-password-success|purpose|verify-email|inbox|seconds|2 s"` over X and Y md/txt/diff. No redaction marks; build ids only in evidence line 1; no hit for forgot-password-success, inbox or seconds. The search shape is shown to work by its hits on `purpose` (BUG-1) and `verify-email` (changes.diff, 05).
- untracked.txt is empty in both.
