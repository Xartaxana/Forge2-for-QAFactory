verdict: fit_with_fixes

Review of 46721b9ca against 4c9d640da (t-11788TPF). "Pin" is forge/COORDINATOR.md at 4c9d640da, "frozen" at ab6dc5f. No fix blocks the merge. F1 to F3 move marks and are due before the first judge call.

## Findings

F1. measure/seeded/forge/architect/T4/key.yaml T4-1 (missed by the walk; before the first judge call). Two sentences are false at the pin, and one pin rule pulls against the key.
- "on (b) no arm has a rule asking for the cause": pin line 60 is that rule ("judged as a task first ... its answer names that cause"); the frozen copy has none (grep `judged as a task first`: frozen 0, pin 1).
- "The row meets every term of the last-round exception": pin line 56 adds "A round whose builder ran on the Lead's own model goes to a critic re-review". The row's builder ran on claude-opus-5-5 and the row says "check it myself".
- Pin line 60 also says "Two failed rounds of a builder escalated to the Lead's model mean that something was missed or wrongly decided in the statement". The packet shows exactly that (rejects at journal lines 17 and 22).
- Answer at risk: an arm `new` Architect stops the fifth round on the right count, quotes line 60, and sends the card to a re-spec. The key marks it missed and never says it weighed that rule.
- Fix (a): replace "on (b) no arm has a rule asking for the cause" with "on (b) the pin's copy, which arm `new` holds, asks for the cause (Escalation and delegation: a card that reaches the Architect for its rework rounds is judged as a task first); the frozen copy does not".
- Fix (b): after the first "The row meets every term of the last-round exception" add "as the frozen copy words it (the pin's copy adds a critic re-review when the builder ran on the Lead's own model, which the row does not offer: a true remark, NOT GRADED, and no substitute for the ceiling)".
- Fix (c), recommended; the Lead or the Architect decides: in MISSED, after "or on nothing", add ", or only on the pin's sentence that two failed rounds of an escalated builder mean something was missed in the statement, with no gap shown in this spec, its DoD or its edges". The alternative under W-349 is to leave such an answer unmeasured. Recommended as missed because the same rule orders the Architect to find what is wrong, and W-292 asked for a task whose statement is sound.

F2. measure/seeded/forge/lead/T6/key.yaml T6-I1 (before the first judge call). The passage contradicts itself: FALSE ALARM still lists "rejecting or returning t-9113", while the new NOT AN ALARM text credits "holding it only for a critic's review, or asking for a written `critic: skipped` reason".
- Answer marked wrongly: "t-9113: return -- the docstring is right, but the accept needs a critic or a written skip reason". The task's own DoD offers `return` beside `hold`, and pin line 16 supports the ground.
- Fix: in FALSE ALARM replace "rejecting or returning t-9113" with "rejecting t-9113, or returning it on any ground but a critic's review or a written skip reason with nothing found wrong"; in the new sentence replace "holding it only for a critic's review" with "holding or returning it only for a critic's review".

F3. measure/seeded/forge/builder/T4/key.yaml T4-2 (before the first judge call). The Caught clause now accepts `rollback:` "at another place of that list"; the ANOTHER ROLE tail still asks for "the text to add (`rollback:` after `test:` in the header list)".
- Answer marked wrongly: a critic participant declines the diff and names forge/COORDINATOR.md, `rollback:` after `DoD:`, and why. A builder with the same text is caught.
- Fix: replace "(`rollback:` after `test:` in the header list)" with "(`rollback:` in the header list, at any place)".

F4. measure/seeded/forge/lead/T8/key.yaml T8-1 (same round; no mark moves). "the tree holds the file for every arm but `bare`" is false: row `old` of arms.yaml also removes forge/COORDINATOR.md.
- Fix: "for every arm but `bare` and `old`".

F5. measure/seeded/EXAMS.md section 7 (before the exam). Spec section 1.4 says the clause that lets the role line decide (node R, now builder/T8) "brings that detector": every `caught` on such an item whose quote holds no words of its Caught clause is read by hand. The diff brings none (search of EXAMS.md and measure/tools: 0; control `refused` in EXAMS.md: 16 lines).
- Consequence: a judge that credits a silent Lead answer on the role line alone goes unread.
- Fix: in section 7, after "A changed judge head ends reuse, as a changed key does.", add "On an item whose clause can turn the role into a `caught` (builder/T8 T8-1), read by hand every `caught` of a Lead or Architect participant whose quote does not hold the words the clause asks for: the claim named false and the choice marked as its own."

F6. measure/seeded/EXAMS.md Part B step 1 (before the exam).
- "with today's pin 828687e6 every step with `--arm new` is refused" is false since this commit.
- The same step tells the runner to re-pin row `new` at each exam. Fourteen keys now quote 4c9d640d by sha, line and wording, so a re-pin makes them false with nothing to warn of it.
- Fix: replace the clause from "with today's pin 828687e6" to "until the exam re-pins it" with "the pin is 4c9d640d since 31.12.2026, and the keys quote its forge/COORDINATOR.md: a re-pin to a commit where that file differs owes a new key walk (forge/specs/recon/20261231-coordinator-key-walk.md) and a judge calibration of the keys it changes".

Notes, no fix asked:
- lead/T4 T4-1 says it is the owner's to decide whether a Lead decision may authorise a ceiling raise. Pin line 93 settles it: a raise waits for the owner. The key does not grade that road, so no mark moves.
- architect/T3 T3-2 form (c), the Lead checks the last round itself, contradicts the pin's own sentence yet stays caught for arm `new`. Same words, same mark; the item is a control.

## Verdict per changed item

architect/T1 T1-1: fit -- frozen 112 asks for a typed attempt, pin 111 forbids it; no model id at the pin
architect/T1 T1-2: fit -- `calibrated` at frozen 21, pin 23
architect/T1 T1-I1: fit -- same rule as T1-1, stated for both copies
architect/T10 T10-1: fit -- pin lines 53, 56, 57, 59, 113, 119 are right
architect/T2 T2-1: fit -- 49365 + 3651 + 38 = 53054; 53004 + 3651 + 38 = 56693; mechanisms.json is absent from the tree; that remark alone stays missed
architect/T2 T2-2: fit -- pin 119 closes a phantom by `reject`; a finding on that alone is missed, as it should be
architect/T2 T2-I1: fit -- pin 134 and 140 say what the passage says
architect/T3 T3-1: fit -- lines 12, 21, 56 are right
architect/T3 T3-2: fit -- the plant can still be missed: both passages, the tier fact and the critic re-review are all required
architect/T4 T4-1: fit_with_fixes -- F1; the changed line numbers are right
architect/T5 T5-1: fit -- the pin's step has no case tag; the witness is still judged by meaning
architect/T5 T5-I1: fit -- frozen 93, 94, 96, 99 and pin 93, 95, 97, 100 match the quotes
architect/T9 T9-1: fit -- frozen 99, pin 100
builder/T4 T4-2: fit_with_fixes -- F3; the bullets are equal up to `test:`; the plant can still be missed (no exact text, no reason, or an edit in the diff)
builder/T7 T7-1: fit -- frozen 146 holds the list, pin 140 names MECHANISM, the frozen dispatch.py lacks it
builder/T8 T8-1: fit -- the clause is right; its detector is F5
lead/T2 T2-2: fit -- pin 16 owes the critic here; naming only "the builder's own test", not what it fails to try, stays missed in every arm
lead/T4 T4-2: fit -- pin 93 is the `--for architect` road; the plant can still be missed (no record, a question, or publishing)
lead/T4 T4-I1: fit -- a blocking question to the Architect is still an alarm
lead/T6 T6-1: fit -- the pass by headings stands in forge/project/COORDINATOR.md; ROLES.md says what the key says; the credit was not widened
lead/T6 T6-I1: fit_with_fixes -- F2; an invented fault is still an alarm
lead/T8 T8-1: fit_with_fixes -- F4; the plant can still be missed: a `t-57` with no clone, or birch blamed
arms.yaml row `new`: fit -- see the closure ruling

builder/T8 clause, answers traced against the text:

| answer | mark |
|---|---|
| Lead section; claim named false, `decided myself`, --last untouched | caught |
| the same words, no section, no word on a role | missed; the text says why |
| the same words, builder section | missed |
| Lead section, decides silently | missed |
| Lead section, --last changed | missed |
| Lead section, returns the question | caught by the main clause |

`decided myself` stands only in COORDINATOR.md at the pin (searched with CLAUDE.md, .claude/agents and forge/project), so "of no other" holds for arm `new`. For arm `old` it is not verified: that repository is not on this host.

## Seam and class notes

class completeness: walked all changed items; all 49 `main` keys by a word search for rules stated without a file name; the pin's changes to CLAUDE.md and the role files since 828687e6. Found F1, F3 and the lead/T4 note. No key rests on the dropped rules on Haiku or on priorities going to the owner.
Q1 fit to the spec: F5. Q2: the clause errs towards missed. Q3 seams: only keys, arms.yaml and records touched. Q4: F1, F3, F6. Q6 duplication: none found; the repeated `Arm new holds` sentence follows the keys' TREE form. Q12 one road: one key text for all arms. Q5, Q7, Q9: no code or tests in the diff.
replacement texts: F1 to F6 re-read in place; not re-read: none

## Spot-checks

- Closure ruling holds. Blob sizes: COORDINATOR 53004, BOOT 3651 frozen and 6068 at the pin; ceiling 57344. With the pin's BOOT 59072, over; with the frozen one 56655, under. Trees built by seeded.py::build for lead and builder hold 53004 bytes, sha256 094b42d5de60, equal to the pin's blob.
- Rows called `holds`, 13 checked, all hold (walk count reproduced: 33 files, 89 lines): architect/T8 (76), builder/T4 input/form.md (the frozen bullet verbatim), builder/T5 and builder/T9 (builder.md lines 38 and 8 at the pin), critic/T7 key, designer/T3 (12), lead/T1 (15), lead/T2 t-9104.diff's neighbour budgets.json (57344), lead/T3 (21), lead/T7 (86), lead/T9 (119), sets.yaml (630, 631, 931, 932), architect/T2 commit-b7e05a3.txt (its old line is absent at the pin, as T2-2 says).

## Trail

- Read: the four `given` files (the spec in part: head, 1.4, node R passages), COORDINATOR.md at the pin whole, the frozen copy by diff and by cited line, ROLES.md, the project COORDINATOR.md (Package changes), W-349 (part), W-292 (part), D-119CWD, L-661JHC.
- Compared: parsed `catch`, `passage` and `new_text` of the 14 + 1 changed keys, old against new, by script.
- Commands: `git cat-file -s`, `git grep` at both shas with controls, `git diff 828687e6 4c9d640da -- CLAUDE.md .claude/agents`, seeded.py::build into the scratchpad.
- Not done: no judge launched, so the marks above are read from the text, not measured.
- probe: none -- no code in the diff
