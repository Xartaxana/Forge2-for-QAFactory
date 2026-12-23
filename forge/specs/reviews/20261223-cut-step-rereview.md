verdict: fit_with_fixes

# t-10888IMT: re-review of the cut step (0322fee5), first review of the bug page (bec72324)

Part 1 is ready. Part 2 needs text fixes before the merge; none blocks.

## Findings

**P1. `bug.md`, severity rule: two steps fit one bug.**
- Input: a cart ordered twice, only by requests under 50 ms apart. "A grave harm ... hardly reach" gives one step down; "a harm a person almost never meets" gives the lowest. The owner ruled major (W-739IMT), and lowest for a small loss that does not come out by hand (W-743IMT). The size of the harm decides; the page does not say so.
- Fix, up to "still reported":
> A grave harm (data, money, access) that everyday actions hardly reach, or that does not come out by hand, goes one step down; a smaller harm of that kind takes the lowest step, and the bug is still reported.

**P2. `bug.md`: where "not by hand" stands.**
- The rule and the critic's line say "first line"; the example says "above the steps"; the default form's first line is `Title:`. A weak model copies the example.
- Fix: the rule and the critic's line (also in `craft-pages.yaml`) say "its title says so"; the example shows `Title: ... (not reproduced by hand)`.

**P3. `bug.md`: faults no hand makes.**
- Input 1: the server is down and the page stays silent. The text leads to "not reproduced by hand" and a low severity, though people meet outages.
- Input 2: a product called by programs: a repeated call is everyday there, yet "a request sent twice" is listed as hardly reached.
- Fix, after "The reason names both.":
> A failure that comes without anybody's doing (an outage, a cut connection) is weighed by how often it comes, not by whether a hand can make it; where the product's user is a program, its calls are the steps, and a retry is everyday use.

**P4. `assignments.yaml`, `free_final`, item 2.**
- Input: a checker showed a fault by two requests. The page says "walk it at a person's pace"; the brief says not to repeat what is shown, and its list of reasons to go to the product lacks this walk. Likely result: an untried "not reproduced by hand".
- Input: the request names its own form. "The way the request asks for defects and by the craft page" gives no order; the page does ("the person's word first").
- Fix: "in the form the request asks for and, within it, by the craft page ... (read it before you write or keep the first one; a person's way to the fault that nobody walked counts as not shown yet)". In `bug.md` add: `not tried by hand: <why>`.

**P5. `bug.md`: counts the owner refused.**
- "0 of 6 ... 4 of 4" stands in the rule, and in the example. She declined to fix "how many times of how many" (W-741IMT).
- Fix, both places: "not reproduced by hand; comes out by two requests in the same instant".

**P6. `bug.md`, two examples show the wrong fault.**
- Two tabs or two managers saving an edited guest list lose the first change at any speed: the second save overwrites it. "0 of 5 by hand" and "in the same second" are then false and teach too low a severity.
- Fix: two customers press Book for the last free hall in the same second, and both bookings are saved.

**P7. `test-design.md`.** True of any product with requests or sign-in; others skip the lines. For two web words write "a product that copes" and "in another tab or on another device".

**P8. `state.go::doorLine`, comment only.** "It ended for certain" is too strong: a second `next` can park a step that still runs. Safe: `next` warns. Write "that step parked; `next` decides".

## Verdict lines

- F1: fixed -- `next.go::hand`, `if r.cut`
- F2: fixed -- `part_cut`
- F3: fixed -- `gate_return`
- F4: fixed -- `state.go::doorLine`; no wrong state found (scenario run)
- F5: fixed -- 5 worlds, two lines gone, `leadOn` calls `inFlight`
- F6: fixed -- `START.md`
- page commit bec72324: fit_with_fixes -- P1-P7
- tests: fit -- both new branches killed
- one road, factory node: fit_with_fixes -- P3, input 2
- VARIETY: fit
- DUPLICATION AND CONSISTENCY: P1, P2; code: none found (`inFlight` is the one test)
- CODE QUALITY: P8
- class completeness: four prints that name a cut step; bug page, its yaml row, `free_final`; 21 craft pages searched for severity
- ratchets: not measured, no pull request

## Answers

- "May": no conflict; a harm a program showed was seen. Severity stands on no other craft page; `red-analysis` agrees.
- Examples: made-up domain, no MyBooks.
- Page copy: every record gets all pages, in 1.1.0 too; with the file gone nothing stops. No bug to write: not read.
- Edges: a second `next` is warned, a third spends the return as decided; cut checker and 1.1.0 row: right.

## Trail

- Probe, `mutate_once.py --root <clone>`, clean before and after, controls green: `doorLine` without the `resumed` condition -> killed, `TestStatusNamesTheStepInFlight`; the warning on an answer turn too -> killed, `TestCutAfterAQuestion`.
- Read: both diffs, `bug.md`, `red-analysis.md`, `next.go`, `state.go`, `ask.go`, `record.go` (parts), W-738..W-743IMT, `truth.yaml`.
- Run in `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10888IMT-2`: `./tools/free -run 'Cut|Status|Parked|Next'` ok 33.4 s; `./tools/rows`, `./tools/pages_check` ok; one throwaway scenario.
- Not run: the whole package, a live agent.
