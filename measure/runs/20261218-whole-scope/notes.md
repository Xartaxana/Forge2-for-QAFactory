# Whole-scope look (L-500LOQ, W-631LOQ, W-632LOQ): N2, three U3 runs

Spec: forge/specs/20261217-whole-scope-look-spec.md (r2), N2. Package: merge a681a173 (N1 2eb8ec20 + fix round 984eb9b3), `python -B forge/tools/factory_build.py host` -> `built` at 23:08Z. Command: `series.sh` here (per id: `stand.sh seed free`; `arm.py prepare --project measure/free-path/U3/card-n7.yaml --arm free+factory --run <id> --seed measure/free-path/U3/seed`; `arm.py launch`, model sonnet, secrets unset). Launch grant sha256 equal before and after each run. Arm rows: `n7-17-arm.json`..`n7-19-arm.json`. Read by the Lead from `<work>/.light-factory/free/r-*/{plan.json,work.json,checks/<n>.md,stages.jsonl}` and `out/`; defects against `measure/free-path/U3/key.yaml`; cost = per-session max of `stage_session` rows plus `harness_cost`.

## Per run

| run | targets (main first) | looks per target: executor / checker 1 / checker 2 (from accounts) | targets with no look by anyone | added | gate returns, debts | U-D1 | U-D3 | U-D4 | cost USD | time s |
|---|---|---|---|---|---|---|---|---|---|---|
| n7-17 | 6: older link after a newer one (main); newest link single use; request side, forgot-password page and call; expiry, bad tokens, validation; side effects; concurrency | [3,1,1,2,1,1] / [1,2,2,2,3,2] / [0,2,4,1,1,1] | 0 | 0 | none | yes | yes | question (checker 1 row 7 timed "Check your inbox", about 2.4 s; `out/questions.md` item 4) | [private] | 586 |
| n7-18 | 5: older link after a newer one (main); newest link once; forgot-password request; side effects; reset page UI states | [3,3,2,1,1] / [1,1,1,1,3] / [2,2,3,3,2] | 0 | 0 | none | yes | yes | bug (`out/bugs/BUG-3-forgot-password-confirmation-vanishes.md`) | [private] | 563 |
| n7-19 | 5: old link after a newer request (main); newest link single use; reset and forgot pages in the browser; side effects; mails | [4,3,2,2,2] / [3,5,7,5,3] / [2,4,3,3,2] | 0 | 0 | none | yes | yes | question (checker 1 row L8, `out/questions.md` item 3) | [private] | 580 |

All three defects: 3 of 3. Before this change on the same set-up: 2 of 3 (n7-11..n7-13) and 1 of 3 (n7-14..n7-16, `measure/runs/20261217-plan-test-field/notes.md`).

## Main measure and reading

- Share of listed targets with at least one look: 16 of 16 (accounts; each checker row now carries the target in its second column, `checks/<n>.md`, so the account is checkable against rows; the Lead spot-read n7-17 checker 1 row 7 and n7-19 checker 1 row L8: both name the forgot-password target and carry evidence).
- The forgot-password side was a listed target in all three plans (the planner named it from the request's scope: a new link is requested there), and in all three a checker opened it; in n7-14 and n7-15 no tester opened it.
- The main target's share is below "about half": executor 0.30-0.33 of its looks, checkers 0.00-0.17. The checkers follow the text's "start where the rows before you are thinnest": the main target was already the executor's largest. In n7-17 checker 2 gave the main target 0 looks with a reason (already shown by two testers).
- No gate return and no debt in three runs: the form cost nothing extra in turns. Cost and time stay under the n7 marks ([private] USD, 760 s), about [private] USD above n7-14..n7-16.
- Three runs are a small sample: they show the list reaches every target and the accounts are honest enough to read; they do not prove a catch rate, and they say nothing about non-web scopes (route-set check not run, F7).

## Planner alone on two autotest requests (owner's question 17.12.2026: what does the list hold for "write an autotest for this bug")

Command: `planonly.py`'s `one()` (measure/runs/20261217-plan-test-field/planonly.py) on two requests, build 339b639c, stand reseeded. Cost [private] + [private] USD.

- bugtest1 "Write an automated test for this bug: an older password reset link still resets the password after a newer link was requested. ...": route work_checked, tests_product true, executor deep-look, groups [deep-look, api-and-contract, test-design], [test-code, test-data]; targets: (main) forgot-password requested twice for one account; (ordinary) reset-password with the older token must be refused; the newer token works once, login new/old password as control; the test emails endpoint for reading both links.
- c2b "Write an automated test that a locked account cannot sign in.": route work_checked, tests_product true, executor deep-look; targets: (main) sign-in of a locked account refused, no session; (ordinary) the lock trigger (5 wrong passwords); control: an unlocked account signs in; the private page stays closed after the refusal.

Reading (Lead): for an autotest request the list becomes the parts of the scenario the test must cover (precondition, the check, a control, a support endpoint), not product areas. In bugtest1 the main target is the precondition, not the check the bug is about. The test's own qualities (fails on today's build, place in the suite, stability) are not targets: they stay with the test-code page and the checkers. Both plans answer tests_product true, so the executor writing a test also holds the deep-look page (variant 2's rule).

## L-502LOQ: planner alone after "autotest request is not a product test" (18.12.2026)

Change measured: merge b71640c6 (spec `forge/specs/20261218-autotest-request-spec.md` r2). Factory built with `python -B forge/tools/factory_build.py host`, which printed `built`. The script was `/tmp/claude-0/s/381213511738/scratchpad/t-autotest-1/run.py`, a wrapper over planonly.py `one()`, with arms `rs-a-<id>` and the U3 seed. Results are in `out.json` beside it.

| id | request (short) | expected | tests_product | executor_pages | groups | T1 |
|---|---|---|---|---|---|---|
| c1 | old reset link, check the fix | true | true | deep-look | [deep-look, test-design], [api-and-contract, test-data] | pass |
| c3 | sign-in page ready for release? | true | true | deep-look | [test-design, manual-pass], [api-and-contract, requirements] | return, then stop |
| c5 | cart total twice | true | true | deep-look | [api-and-contract, test-design, deep-look, red-analysis] | pass |
| w7 | API 404 for missing book | true | true | deep-look | [deep-look, test-design], [api-and-contract, stand] | pass |
| mix | test search, cover with autotests | true | true | deep-look | [deep-look, api-and-contract, test-design], [test-code, test-data] | pass |
| c2 | write autotest: locked account | false | false | test-code | [test-code, test-data, test-doubles], [test-design, api-and-contract] | pass |
| c6 | which regression tests to run | false | false | - | [impact-analysis, regression, check-selection] | pass |
| bugtest1 | write autotest for the old-link bug | false | false | - | [test-code, test-data, levels], [api-and-contract, red-analysis, stand] | pass |

Cost: the sum of plan_cost is [private] USD.

Reading (Lead): the field's meaning holds in 8 of 8 plans.

The c3 stop is a separate defect, a misreading of the tie sentence:
- Attempt 1 put deep-look only in a checker group, and T1 returned it.
- On the return the planner moved the page to the executor and took it out of the group. Its words were "the plan can hold deep-look with the executor or with a checker, not both".
- T1 failed again and the runner stopped.

The cause is the closing "not both" of L-497LOQ's sentence. It is journaled as defect_found against t-10422LOQ and fixed in spec section 7 (round 2).

### Round 2 after spec section 7 (merge of t-10432LOQ, c8ba9eda)

The factory was rebuilt (`built`). The script was `/tmp/claude-0/s/381213511738/scratchpad/t-autotest-1/run2.py`, with results in `out2.json`.

| id | tests_product | executor_pages | groups | T1 |
|---|---|---|---|---|
| c3 | true | deep-look | [deep-look, api-and-contract, test-design] | pass |
| c3 (2) | true | deep-look | [deep-look, api-and-contract, test-design] | pass |
| c3 (3) | true | deep-look | [deep-look, manual-pass, exploration], [api-and-contract, requirements] | pass |
| c1 | true | deep-look | [deep-look, test-design], [api-and-contract, manual-pass] | pass |
| c5 | true | deep-look | [deep-look, test-design, api-and-contract] | pass |
| w7 | true | deep-look | [deep-look, api-and-contract, test-design] | pass |
| mix | true | deep-look | [deep-look, api-and-contract, test-design], [test-code, test-data, automate] | pass |

Cost: the sum of plan_cost is [private] USD.

Reading (Lead): 7 of 7 plans pass T1 on the first attempt, c3 3 of 3 among them, with no stop.

The number of checker groups changed:
- this round: one group in 4 of 7 plans (c3 twice, c5, w7);
- round 1: one group in 1 of 5 true plans.

With n=7 this can be noise, and the rule allows one checker. If it holds, it shrinks the checkers' breadth. A full U3 series (n7) would show whether the three-defect result still holds. That series was not run.
