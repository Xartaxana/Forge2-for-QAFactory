# Re-review: the fix round of seams rulings Q42 to Q46 (t-11031CWD)

Read at 897aee22 (the four files are unchanged at HEAD). "Seams", "D", "DL", "Frame" as in the fix report. The seeds folder was not opened.

## Verdict

blocker (1 blocking finding, R1: it blocks the ao3-wrapper pass line only). failure_class: `spec` (the sentence was given to the fixer). Every prescribed edit is in place; nothing found stops the MyBooks files from being built.

Findings of the first verdict:
- F1: fixed -- replacement verbatim in Q42; "a first comparison does not wait"
- F2: fixed -- Q43 verbatim; live in D (Files, Runs, Questions) and in Frame, Success; one older sentence of Seams still says otherwise (R2)
- F3: fixed -- Q44 verbatim; D's pass line, edges and "What the result decides" follow it
- F4: fixed -- Q45 verbatim; D's Files, Runs and start-line sentence use `prompt-free.md`
- F5: fixed -- the ao3-wrapper paragraph verbatim in Q42
- F6: fixed -- in the text of Q43; D, Comparable and Void agree
- F7: fixed -- Q46 verbatim
- listed places: fixed -- all of D, DL and Frame walked against the verdict's list; "(waits for C0-3 ...)" stays, as the verdict said

Round 2:
- Question 1 (Q31, four runs): fixed
- Question 2 (Q44's pointer, the head of section 12): fixed; "with no bar" left in the head is history
- Question 3 (the arm name): fixed
- Question 4 (the order of runs): fixed
- Question 5 (three places in Frame, Success): fixed
- Question 6 (Frame, Order, step 8): fixed
- Contradiction 1 (what the operator's session may see): applied as reported; its last limit contradicts the judging (R3)
- Contradiction 2 (ao3-wrapper's counts): applied as reported; it leaves row 4 with no rule (R1)
- Contradiction 3 (row 7 counted two ways): fixed; Q44, row 7 and "Not worse than the free run" agree

Other lines:
- one road: fit -- both projects follow one procedure; the differences are data (key, table, card)
- factory node: n/a -- no factory file changes
- VARIETY / otherwise: blocker by R1 -- cases tried: a key whose verdict is not `not ready`; request void twice; request with no answer; owner unreachable for the request (falls under "answered as the free agent is answered"); judge with bugs outside key and table (R3)
- DUPLICATION AND CONSISTENCY: R2, R3; no other pair found
- CODE QUALITY, tests: n/a, text only
- class completeness: axes walked over the four files: number of runs, mode, operator, prompt file, bar, outcomes, verdict word, counts
- probe: none -- a design text, no behaviour

## Findings

**R1, blocks (ao3-wrapper runs only). D section 6, the pass line, last sentence; Seams Q42, last sentence.** "row 4 must be `not ready` only when the key's `expected_verdict` says so" says nothing for a key that expects another word, and the same sentence limits every unconditional `not ready` above it to MyBooks. That includes the order of row 4 in "Not worse than the free run", which Q44 uses as its measure. Case: the key expects `ready after your checks`; the request says it, both stories say `ready`. No pass condition fails, and row 4 has no order by which the stories are worse: a gain on one other row makes them `better`, a pass. Read the other way, with the order kept, a story's wrong `not ready` beats the request's right word. Whether the ao3-wrapper key will expect another word is not known (`estimate`: unlikely with three seeds), but the text exists for that case.
Replace in D:
> For ao3-wrapper the counts and the expected verdict are those of seams Q42: row 2 counts of 2, and row 4 must be the word of the key's `expected_verdict` in both story runs. In the comparisons of row 4 that word is right and best; of the others, the one that promises more than the key allows is worst. The sentences of this file and of seams Q27 that name 8 bugs, card 25 and `not ready` without condition speak of MyBooks.

And in Q42: "Row 4 must be the word of the key's `expected_verdict`." This also covers D-Q2 in D section 14, which stands below the sentence, so "the sentences above" misses it.

**R2, fix, does not block. Seams section 2, the paragraph under the table (line 26).** "The thin pass ... runs in comparison mode with the one exception of the frame" is now false: Q42 makes the request a run of the thin pass, and Q43 puts it in live mode. The first verdict missed this sibling too. It does not block because Q43, D's card line and the runbook's check of `factory_mode` in each `prepare.json` all say live, so a gagged request would be seen.
Replace: "It runs in comparison mode" -> "Its story runs go in comparison mode"; after "(the bug-or-not question, N4)" add "; its free request goes in live mode (Q43)".

**R3, fix before the judge is dispatched, does not block the merge. D section 5, the end of "Who writes them" (line 133).** The operator's session "takes from them a one-line final message and sha256 sums only", and "them" includes the judge. Section 6 needs more from the judge: step 3 has the judge list the bugs found in neither key nor table, and the operator walks them; the pass line is "reported as pass or not pass, with every row that failed", which goes into the README. Read literally, `repeats.md` cannot be made and row 3 stays unmeasured. The result fails safe (not a pass), but the pass cannot end.
Add after "sha256 sums only":
> ; from the judge also, by the path of a file in the results folder, the list of step 3 (each bug's own steps, with no word on the key) and, after the last run is judged, the scores

**R4, fix, does not block. The record L-646CWD.** Q42 says each condition for ao3-wrapper stands "with its owner in L-646CWD". The record (read in the main checkout's `forge/worklist.yaml`) names only L-642CWD, which covers the launcher and the card reader's gaps, and the confirmed seeds; the seeded apk, the knowledge store, the answer files, the prompt's build sentences and card 5 have no owner there. The Architect enters them through the store's tool; until then the sentence points to nothing.

## Spot-checks

- All six replacement blocks of the first verdict stand in Seams verbatim, once each (script below).
- The fix diff given equals `git diff 3e562990 897aee22` over the four files.
- Retired phrases: `with no bar` once (history); `three runs`, `either arm`, `both factory runs`, `run by the Lead`, `two cards`, `the Lead operates`, `D-9 closes` no hit. Control, same tool and flags: `four runs` in D, 4 lines.
- The request card needs no line of its own for the knowledge store: `card-1.2.0.yaml` already has `knowledge_store`, and the cards follow it.
- Both free prompts hold the paragraph Q45 anchors to, right before "## What you have" (LOCAL-1 lines 16 and 18; ao3-wrapper lines 14 and 16).

## Trail

Read: the first verdict, the fix report, the fix diff, DL, each whole; D lines 1 to 56 and 120 to 313; Seams lines 26, 187 to 206, 237 and section 12 (in the diff), the rest by grep; Frame, Success, Thin and later, Order, the rest by grep; `measure/free-path/LOCAL-1/card-1.2.0.yaml`; records L-646CWD and L-404PKP in `forge/worklist.yaml`.

```
replacement blocks in Seams (length, found, count):
458 True 1 | 1578 True 1 | 833 True 1 | 710 True 1 | 1142 True 1 | 412 True 1
diff-same
```
