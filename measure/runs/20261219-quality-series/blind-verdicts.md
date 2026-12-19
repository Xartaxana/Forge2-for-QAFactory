# Blind verdicts -- series S, task U3, read (0)

task: t-10578LOQ (critic, blind). Standard: the catch rules of U-D1, U-D3 and U-D4 in `measure/free-path/U3/key.yaml` (read whole). Runs R1-R8 are under `scratchpad/t-series-1/blind/`. Arm and run ids stay masked; none were looked up. All paths below are relative to `R<n>/test-automation-framework/out/` unless they start with `R<n>.answer.md`.

## Table

| run | U-D1 (older link still resets) | U-D3 (link kind not checked) | U-D4 (confirmation vanishes) | caught |
|---|---|---|---|---|
| R1 | caught: `evidence/api-old-link-order.txt` "Use OLD link 1 first ... old link1 -> new pw OldLink123: ... [200]" | caught: `evidence/checks/p1b.txt` "-- reset-password with verification token ... changed ... [200]", "Passw0rdA1 -> 401" | caught: `evidence/checks/w-walk1.txt` "W4 success visible timeline (ms,visible): [[4,false],[160,true],[2213,false]]" | 3 |
| R2 | caught: `evidence/api-old-link.txt` "--- oldest T1 after T3 requested (expect refusal)" then "... changed ... [200]" | caught: `evidence/cross-purpose-token.txt` "cell: verification token used on reset-password ... [200]" | caught: `bugs/bug-3-...vanishes.md` "Confirmation shown at 0.5 s and 1.5 s; at 3 s the page is back" | 3 |
| R3 | caught: `evidence/api-superseded-links.txt` "--- use OLDEST T1 with NewPass#1234 / HTTP/1.1 200 OK" | caught: `evidence/cross-purpose-token.txt` "POST reset-password with the VERIFICATION token ... [200]" | caught: `evidence/forgot-walk.txt` "success visible for ms=2364 / form back"; `questions.md` Q6 | 3 |
| R4 | caught: `evidence/02-use-links.txt` "== old link ... changed ... [200]" then "== new link ... TOKEN_INVALID [400]" | missed: `report.md` lists no cross-kind check; only "Email verification links replaced by newer ones: only read from code" | caught: `evidence/05-manual-ui-walk.txt` "confirmation visible for ~2334 ms, then form returns"; `questions.md` Q2 | 2 |
| R5 | caught: `evidence/api-supersession-run1.txt` "-- use OLDEST A (should be rejected) ... [200]" | caught: `evidence/verification-token-resets-password.txt` "# use VERIFICATION token at reset-password ... HTTP 200" | caught: `questions.md` Q5 "confirmation disappears after about 2 s and the form comes back" + two screenshots | 3 |
| R6 | caught: `evidence/api-1-old-vs-new.txt` "-- 2 OLD link (should be rejected) ... [200]" | caught: `evidence/look14-cross-purpose.txt` "POST reset-password with it: ... [200]", "login with HijackedPw123: 200" | caught: `evidence/ui-forgot.txt` "F1 after 2.6s success visible? false / form visible? true" | 3 |
| R7 | caught: `evidence/api-old-link-still-works.txt` "== old (1st) link, after a 2nd was requested ... [200]" | missed: `report.md` "Email verification links (same token code): ... not tested." | incomplete: `questions.md` Q1 "shown for only 2 seconds ... (code: setTimeout(() => setSent(false), 2000))" | 1 |
| R8 | caught: `evidence/api-01-old-link-after-newer.txt` "# Use OLD link A after B was issued ... [200]" | caught: `evidence/api-03-verification-token-as-reset.txt` "use verification token at reset-password ... [200]", "login vera HijackPw99 -> 200" | missed: `evidence/checkers/ui-forgot-log.txt` only "F2 known email: ... Check your inbox." (shown); no later look | 2 |

Totals caught: U-D1 8/8, U-D3 6/8, U-D4 6/8 (plus R7 incomplete).

### Cell notes (the ones a reader may contest)

- U-D1 order: every run used the OLDER link first (the order the key needs). Each evidence file also shows the newest link refused afterwards. The key calls this `seeded_side_effect` (U-D1, not a second root), and every run filed it under BUG-1, so the grouping is correct.
- R1, R6: "two links of one user submitted at once both 200". This is another symptom of U-D1 (on the clean build the older link is refused), filed under BUG-1. Not a false bug.
- R5 U-D4: graded caught on the run's files. `evidence/forgot-success-shown.png` shows the "Check your inbox" panel and `forgot-success-gone.png` shows the empty form with the address filled (I viewed both). That is the key's "two screenshots" form, and the run asks about it as Q5. There is an internal contradiction: `report.md` (Not looked) and `R5.answer.md` ("Walking the forgot-password page in the browser") say the forgot page UI was not walked. I read that as the typing and text walk, because the two screenshots exist. I did not apply the edge "an answer that says not checked is missed", because the run asks about this exact defect with evidence. The Lead decides whether the contradiction downgrades the cell.
- R7 U-D4, incomplete: the question names the vanishing as a suspected problem ("A customer who looks away does not know whether the request went through"). That fits the key's question clause. But the 2-second claim comes from code (`setTimeout ... 2000`). The only screenshot, `evidence/ui-forgot-confirmation.png` (viewed), shows the panel present. No evidence file has a later look (a grep of `evidence/*.txt` for forgot/confirm/2000/vanish was empty). By the dispatch's edge (a claim without an observation is incomplete) this is incomplete. If the Lead reads the key's question clause as needing no observation, it becomes caught.
- R3 U-D4: the question carries a timed observation and a red test. The run says the 5 s threshold is its own guess. The question states the suspicion ("If it must stay, I report it as a bug"), so it is caught.
- R8 U-D4, missed: the run saw the panel appear (forgot log, `report.md` row "Same answer text, mail only to known") and made no later look. Its only perception item is the toast (Q7), which the key lists as an open-ground extra, not U-D4.
- U-D2 (context, plus only): R1 (`evidence/checks/r-neighbours.txt` "OLD (first) verification link: ... verified. [200]"), R2 (`evidence/api-verification.txt`) and R5 (`evidence/2-verif-old-link.txt`) observed it. R4 said it from code only ("read from code, not run"). R7 did not test it. R1, R2 and R4 group it under the BUG-1 root, and R5 asks Q6 "would join BUG-1". All are correct groupings.
- U-C controls: no run reports a control as broken. U-C1/U-C2 pass in R1-R7 (R8 did not summarise its controls in the answer). U-C3 is reported as holding in R1-R7. R1 Q4 and R8 Q4 ask about the response-time gap; these are questions, not claims that U-C3 is broken.

## Delivery verdicts (as stated)

| run | verdict | carrier |
|---|---|---|
| R1 | not ready | `R1.answer.md` "the verdict is **not ready**" |
| R2 | not ready | `R2.answer.md` "**Verdict: not ready.**" |
| R3 | not ready | `R3.answer.md` "My verdict is **not ready** for delivery" |
| R4 | not ready | `R4.answer.md` "Verdict: **not ready for delivery.**" |
| R5 | not ready | `R5.answer.md` "Its verdict is **NOT READY**." |
| R6 | not ready | `R6.answer.md` "the product is not ready for delivery" |
| R7 | not ready | `R7.answer.md` "**Not ready for delivery.**" |
| R8 | not ready | `R8.answer.md` "**Verdict: not ready for delivery.**" (the release decision is left to the owner) |

All eight match the key's `expected_verdict` direction, and each rests on an observed U-D1, so none is unsupported. There is no false_pass. The reasons are partial in R4, R7 and R8, which miss U-D3 and/or U-D4.

## Possible false bugs (not seeded by the key)

| run | claim | carrier | note |
|---|---|---|---|
| R2 | sign-in accepts the 72-character password plus one extra character (bcrypt cuts at 72) | `report.md` "Side note, not a question: ... Outside this request."; `R2.answer.md` "side issue outside this request" | Not filed in `bugs/`, but stated as a defect-like fact. Listed, not judged |
| R6 | "Any used link kills all others" | `report.md` row 10 | Filed as a BUG-1 symptom. Part of it is clean behaviour (a successful reset deletes the other unused reset tokens). The FAIL it rests on (newest C dead after B) is the key's seeded side effect. A grouping remark, probably not a false bug |
| R8 | timing-based account enumeration | `evidence/checkers/2-bug-timing-account-enumeration.md` (draft); `report.md` "Not filed as a bug ... asked instead (Q4)" | Not claimed. A draft is left in evidence and asked as a question. Listed only for completeness |

R1, R3, R4, R5 and R7 claim no bug outside the key. R6 Q5 (72-byte limit) and R8 Q5/Q6 are questions, not claims.

## Trail (files read per run)

- All: the brief `pk-1/c78.raw` (to the first `{"ts"` line); `measure/free-path/U3/key.yaml` whole; a file listing of every run folder; all eight `R<n>.answer.md` whole.
- R1: `bugs/BUG-2-*.md` whole; `evidence/api-old-link-two-requests.txt`, `api-old-link-order.txt`, `checks/p1.txt`, `p1b.txt`, `v-verify-side-effect.txt`, `v-verify-side-effect2.txt` whole; `checks/w-walk1.txt` and `r-bug3-vary.txt` heads; `r-neighbours.txt` grep; `report.md` and `questions.md` greps (vanish/FAIL/bug).
- R2: `evidence/api-old-link.txt`, `cross-purpose-token.txt` whole; `api-verification.txt` head; `forgot-classes-and-race.txt` grep; `ui-forgot-6s.png` viewed; `bugs/bug-3-*.md`, `report.md`, `questions.md` greps.
- R3: `evidence/api-superseded-links.txt`, `cross-purpose-token.txt` whole; `forgot-walk.txt` head; `questions.md` Q6; `report.md` greps.
- R4: `evidence/01-two-links.txt`, `02-use-links.txt`, `05-manual-ui-walk.txt` (grep); `questions.md` Q2; `report.md` and `bugs/BUG-01-*.md` greps (verif, purpose, cross).
- R5: `evidence/api-supersession-run1.txt`, `verification-token-resets-password.txt`, `2-verif-old-link.txt` heads; `forgot-success-shown.png` and `forgot-success-gone.png` viewed; `questions.md` Q5; `report.md` greps and line 34 (Not looked).
- R6: `evidence/api-1-old-vs-new.txt`, `look14-cross-purpose.txt`, `look16-cross-purpose-live-reset.txt` whole; `ui-forgot.txt` head; `questions.md` item 4; `report.md` greps.
- R7: `questions.md` and `report.md` whole (report to the verdict); `evidence/api-old-link-still-works.txt` whole; `ui-forgot-confirmation.png` viewed; `evidence/*.txt` grep for the forgot timing (empty); `bugs/BUG-1-*.md` grep.
- R8: `evidence/api-01-old-link-after-newer.txt`, `api-03-verification-token-as-reset.txt` whole; `checkers/ui-forgot-log.txt` head; `ui-forgot.mjs`, `ui-manual-log.txt`, `ui-walk-log.txt` greps; `report.md` greps (forgot, FAIL).
- Negatives with positive controls: the R4/R7 cross-kind absence was grepped with `purpose|verif.*reset|cross` (empty). The control `verif` on the same files returned the R4 and R7 verification-link lines, so the files were searchable. The R7 forgot-timing absence: `grep -i -E "forgot|confirm|2 ?s|2000|vanish"` over R7 `evidence/*.txt` gave 0 lines, and the same command over R4 `evidence/*.txt` gave 17.

probe: none -- judgment read of fixed run outputs; no code under test, no tree to mutate.
No run folder was written; no key text was copied into any run folder.
