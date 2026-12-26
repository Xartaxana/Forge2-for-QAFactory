# Row 11 review (t-11112CWD, 94bd48c9)

sign (a): fit_with_fixes -- "linked requirement" favours stories (F1)  
sign (b): fit_with_fixes -- assertions time out too; unsampled reds go unread (F2)  
sign (c): fit_with_fixes -- "has one" arguable; runs' added `core/` files uncarried (F3)  
sign (d): fit_with_fixes -- shared catalogue undecided (F4)  
sign (e): fit_with_fixes -- outcome-c `add-to-cart.spec.ts:37` proves a toast stays (F5)  
sign (f): blocker -- 11 reds (a 4, c 7) row 7 left uncounted fit no box; `not_bug` cards read as `product` (F6)  
sample rule: blocker -- outcome-c's `guest-cart-merge.spec.ts` (S-D1) gets 0 of 20; `--list` lists three browsers (F7)  
placement: fit_with_fixes -- never a bar: right; `arms.txt` opens after row 7 (F8)  
edge under 20, 20, none: fit_with_fixes -- none lists the whole suite (F7)  
edge parametrized: fit_with_fixes -- outcome-b's 20 cover 15 code places (F7)  
edge green on both: fit -- (b) not applicable  
edge vague title: fit_with_fixes -- can escape (F1)  
edge no helper: fit_with_fixes -- unsaid (F3)  
edge (d) by text: fit -- stated  
edge unseeded red, no card or root: blocker -- F6  
edge arm leak: blocker -- `CHK-<n>` marks outcome-d alone; `$w` names the arm (F9)  
edge row 11 against row 7: fit_with_fixes -- may disagree (F6)  

## Fixes, all blocking

Part D, row 11:

F1. `(a) an assertion checks the behaviour the title, else the test's comment, names; a status code counts when it is that behaviour; none named: broken;`

F2. `(b) over every test red on either build: the failed assertion, timed out or not, is about that behaviour; a failed action, setup or leftover data breaks it;`

F3. `(c) broken only where the judge names the member of framework/ that does the act and was passed by; none: not applicable;`

F4. `(d) by its text and hooks, it needs no other test's order or leftovers and leaves no shared data changed; reading the catalogue is no break;`

F5. `(e) no timed wait, except to show that something lasts or does not happen;`

F6. `(f) every test red on the unseeded build: product (row 7 counts it as red on both builds), test (its own defect, or an expectation a not_bug card or clean_controls row refutes) or open (all else, with why); sorted again if repeats.md changes row 7;`

Opening: `for signs (b) and (f), over every such red`; bracket: `(all when at most 20 code places, else 20)`. Carriers, add: `the run's added framework files, framework/, key.yaml, repeats.md`.

F7. Runbook, sample rule:
`npx playwright test <files> --project=chromium --list, without tests older than the run; cases of one file:line:column are one place, judged together. At most 20 places: all. Else each file's first place, then of the n others those at i * n // k (k seats left, i from 0); over 20 files (f): the first places of files i * f // 20. No tests: write "none written".`

F8. Runbook, `arms.txt` line, and part D's judge paragraph: `until rows 1 to 7 and 11 are written`; there also `Rows 1 to 7 and 11 are written first, blind`.

F9. Runbook, for "The judge's dispatch names...":
`framework/, one for all runs beside the outcome folders: the framework before any run, without .claude and .light-factory; the dispatch names no run folder. Record numbers (CHK-, REQ-, R<n>) are cut from every judged text, outputs and sample included.`

Verdict: blocker -- F6, F7, F9
failure_class: spec
class completeness: counts, projects, cases, reds, carriers, leaks; ao3-wrapper not walked
replacement texts: F1-F9 re-read; F7 simulated
probe: none -- plan gate
Trail: diff; part D section 6; runbook; pass 2 files; `truth.yaml`; clones' `playwright.config.ts`; `--list` not run.
