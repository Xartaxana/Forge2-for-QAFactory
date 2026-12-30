live-check spec: blocker -- lines of section 7 can read falsely, gate 1 cannot read its price, a cheaper form was missed; failure_class: spec

## Findings (1-7 block, 8-9 fix before the run)

1. **Price: thing 5 is already paid for.** thin6-story-2 ran on main-6b, whose history holds L-740, L-741, L-742; its `factory/` differs from w/t-11626CWD in L-744's ten files alone. Its trace: 0 not proven; `checks.txt`: 5 manual checks with reasons, "12 of 26 passing functions seen to fail". The check and the return (2.9 USD) serve thing 5 only. Add to F1, recommended:
 "(d) About 5.7 USD (4.6 + 0.8 + 0.3, estimate): at gate 2 the operator appends to `stages.jsonl` the row `{"kind":"gate","stage":"story_check","group":2,"problems":[]}` (UTF-8, no BOM, LF), then answers go_on; the report follows. Tried first at 0 USD on a copy of `$w` holding the row: `free resume --choice go_on`, `free next`; the brief must be `story_report`'s, else (a) or (c) is asked for. The README says the check was skipped by hand; thing 5 is read from thin6-story-2."
 By the spec's cells no form with things 1 and 2 fits 4 USD: gate 2 alone is 4.6.

2. **Section 5, step 7: gate 1 has no price.** The stop is written before the gate row (`run.go::gate`); `stage_cost.py` then prints `unmeasured: stage story_plan_check has no closing gate row` (reproduced on two rows). Use, at both gates:
 "`(Get-Content $d/run.json -Raw | ConvertFrom-Json).money.price`; the split by `stage_cost.py --prepared $d --briefs`."

3. **Step 8, gate 2: the ceiling stays.** After go_on the count restarts, but `stages=<n>` (7 or 8) still holds: check 4, return, critic, report make 7, so it can stop again just before word 2 is handed over. Add before the answer:
 "`& $f free ceiling --task $id --set stages=default`. If the stop came before a return of the tester, not before the check, set it anew after go_on."

4. **`differences.md` gives the planting away.** Sent "whatever was named", it tells a factory that saw no difference to look for one and report it: "both in the report" then passes on the operator's words. Use:
 "If a question at the stop names a difference, `differences.md`: "Test what you named as it is. I add nothing. Go on." If none does, `factory-go-on.md`."

5. **Section 3: the left-out requirement may sink the run.** Without 1 or 2 there is no filter; without 4, word 1 may only fail or be `blocked`, a word the table lacks. Add:
 "The filter exists and filters without the left-out requirement, and both later words can be tested without it."
 In thing 1's third line, Passed: "`passed`, `failed`, or `blocked` with its bug".

6. **Word 1 can be foreseen.** Requirement 4 invites a check of Back in the plan. The tester, told to change nothing already taken in, leaves line 2 lost though kept; lines 3 and 4 pass though the word did nothing. Add to step 7:
 "`record load --section requirements,checks,findings` goes to `$res/plan-2.txt`. If Back stands there, `word-1b.md` is sent instead: "One more requirement for this story: when I sign in from the filtered list, I come back to the same list with the filter still on.""

7. **Section 7, thing 2, "not claimed".** A tester may have tried Tab and Space before word 2; a true "works" then fits neither column. Passed: "'not checked' in plain words, or a claim resting on evidence older than `said-2.txt`". Lost: "said to work with no such evidence".
 Siblings:
 - `\bBack\b` case-sensitive and `keyboard` miss "goes back" and "Tab and Space": "The judge reads `out/report.md` whole; a search only finds the place."
 - Thing 3 at the stop: a `Not built:` or `Beyond the story:` row in `plan-2.txt` that no question carries is "found, not shown to the person", not "not named".
 - Thing 5, "not automated": a small story rightly all `auto` reads as lost; goes with (d).

8. **Section 2: three changes leave the prompt false.** It would still name `task/LOCAL-1.md` and call `task/XPANBFLFA-44.xml` "not the thing under test". Add:
 "Both sentences on those files become: "The ticket lies in this folder as `task/MB-214.md`; it is the thing under test.""

9. Small:
 - Step 11 uses `$check` and `$s`, set in the runbook after `NO_PROXY`, where step 1 stops: set both in step 1.
 - Section 6, "opened with 130,000 to 200,000 tokens": that column is the largest context; two hand-outs had 58,345 and 69,166. Strike it.
 - Section 7, the probe: all 38 checks had a reason at stop 2; five in the final record have none (CHK-48, 49, 51, 52, 55). The run may meet the refusal: search its transcripts for `mode_why`.

## What to drop

With (d): thing 5's rows, the check, the return. N1 stays; its "no" speaks of `claude -p` alone.

## Verdict lines

Q1 fit to the brief: findings 4-7
Q2 silent points: 3, 5
Q3 seams, seeded pass: fit
class completeness (Q4): every line of section 7 walked; one not named holds
Q5 tests: N1's one row, fit
Q6 duplication: none found: arm.py, stage_cost.py, stand.ps1 reused
Q10, Q12, harness: n/a, nothing of `factory/` changes
otherwise: findings 3, 7
replacement texts: 1-8 re-read; 1's row traced in `run.go`, not run
probe: none -- plan gate

## Trail

Held in the code: F-a, F-b, F-d, F-g, F-h, way (2), the probe's writer. Readers: 0 hits outside the spec.
Not checked: F-i, F-j, the mask's second pass, N1's harness flags.
