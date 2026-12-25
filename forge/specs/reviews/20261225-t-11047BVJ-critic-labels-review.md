# Review t-11047BVJ: critic question labels and the plan-gate volume line

Reviewed: `w/t-11047BVJ` at 9639dd66, base 84f85dad, one file, `.claude/agents/critic.md`. Line numbers are of that commit.

verdict: blocker -- F1 (the plan-gate line counts another thing than the rule it cites); 1 blocking, 1 not
failure_class: spec (the builder copied the card's text exactly; the text is the card's)

- labels (change A, B): fit -- all twelve stand on the line of the question the old forge numbered so
- legend line (change C): fit_with_fixes -- F2
- plan-gate line (change D): blocker -- F1
- readers and ceiling: fit -- rule-origins pointers, rule_cuts, size, merge with today's main
- fit to the spec: fit -- the four changes are as written, nothing else changed
- tests: n/a -- rule text has no test (forge/TESTING.md item 1); the key check has a working negative control
- one road: fit -- no language, project or case in the texts
- otherwise: fit_with_fixes -- branch that already holds other code or tests: F1; a question line with no number: F2
- DUPLICATION AND CONSISTENCY: blocker -- F1 (contradicts builder.md and designer.md)
- CODE QUALITY: none found: no code in the diff
- class completeness: axes walked: other readers of the numbers, other statements of the volume rule, other lines of the same question
- probe: none -- a role text, no code (non-goal of the dispatch)

## Findings

**F1, critic.md:85 (change D). Blocks the merge.** Surface: the text of a counting rule. The line sets "the test lines its rows need against the code lines the change adds". The rule it cites counts the branch: "A branch carries no more test lines than code lines". `builder.md:9` says "counted on the whole branch ..., never on your dispatch's own diff alone", and `designer.md:13` says "the branch's code can carry beside its other tests".
Input and wrong output:
- The branch has 60 code and 20 test lines, and the plan adds 10 code and 30 test lines. The branch ends at 70 against 50, so the table fits. By the new line it is 30 against 10, and the critic names rows to cut. That is the loss recorded in `builder.md:9` (t-10970XKW: six green rows dropped while the branch had room).
- The reverse: the branch has 10 code and 30 test lines, and the plan adds 20 and 20. The new line passes it; the branch ends at 30 against 50.

Fix, the whole line:

```
- On a plan gate a `test:` table is counted against forge/TESTING.md item 5, on the whole branch: the test lines its rows need plus those the branch already adds over main, against the code lines the plan needs plus those the branch already adds (a branch not cut yet adds none); the verdict gives both sums, the plan's share as an estimate. A table the branch cannot carry is a finding that names the rows to cut, weakest first. (case: t-11044BVV, 25.12.2026: a table needing 117 test lines for 25 code lines reached the builder)
```

**F2, critic.md:9 (change C). Does not block; fix in the same round.** Two places leave a fresh critic guessing.
- "the plan gate line below" has three candidates: line 26 (`- Plan gate: edges ...`, the first one met, which names no number), line 84 (the right one) and line 85.
- "at a line's end is the number of that standing question" does not say that a question has further lines without a label, or that some lines asking for a verdict line have no number (`A factory node`, line 15; `otherwise:`). Read alone, "Q1 to Q12" looks like the full list of standing questions.

Fix, the whole line:

```
- `(Q<n>)` at a line's end is the number of that standing question, Q1 to Q12. Further lines on the same question carry no label (e.g. the Test review section for Q5, the line `Architecture, as above` for Q10), and a line with no number still gets the verdict line it asks for. The line `Each plan-gate sub-question` (Review form and plan gate) and the Lead's walk of a fix round (forge/COORDINATOR.md, Acceptance) name the questions by these numbers.
```

The card quotes both texts as "exactly", so its blocks C and D change with the file.

replacement texts: F1, F2 re-read in place (a scratch copy of the file; the key check passes on it); not re-read: none

## Seam and class notes

- `forge/COORDINATOR.md` line 21 ("the critic's standing questions Q1-Q12") resolves: each number has one labelled line.
- `critic.md:84` ("Q4, Q6, Q12 and Q10's VARIETY sentence") resolves: lines 21, 12, 14, and the last clause of line 25, marked (VARIETY); line 47 carries more of it.
- The old Q8 also asked for English and size caps. Their absence from line 42 is old and decided (FO-102, W-198), not this diff's.
- The heading `### Test review (Q5)` and the (Q6), (Q7) inside line 41 repeat a label. They name the same questions, so E1 holds as "one rule line ends with it".
- The volume rule on a diff gate ("A branch over the volume rule") already says branch: no sibling of F1 there.

## Spot-checks

The map, new line against the old row in `forge-roles.1.md`:

| label | critic.md | old row | same question |
|---|---|---|---|
| Q1 | 18 | FO-77 | yes |
| Q2 | 19 | FO-78 | yes |
| Q3 | 20 | FO-79 | yes |
| Q4 | 21 | FO-80 | yes |
| Q5 | 11 | FO-83, FO-86, FO-88 | yes |
| Q6 | 12 | FO-97 | yes |
| Q7 | 22 | FO-100 | yes |
| Q8 | 42 | FO-102, FO-157 | yes |
| Q9 | 23 | FO-103 | yes |
| Q10 | 25 | FO-110, FO-111 | yes |
| Q11 | 13 | FO-115, FO-116 | yes |
| Q12 | 14 | FO-118, FO-119 | yes |

- Q13 is the plan gate itself (FO-128, FO-130 to FO-137), so no label is right.
- Nothing else changed: with the labels and the two new lines removed, HEAD equals the base line for line; 0 CR characters.
- `rule-origins.md`: each of its 9 quoted pointers into the Critic section matches exactly one line.
- The case in change D is true: the journal of session 3b22f396 (commit 8bc96841, not on main) holds the reject "25 code lines, 117 test lines" and the builder's return before work.
- Other files naming critic.md (test_seeded, test_chat_gateway, mechanisms, refs, calibration): none quotes a changed line.
- Not judged: CI. The branch is not pushed and has no pull request, so there is no Actions run to read.
- Not proved: that a live critic uses the labels. The card says so itself.

## Trail

Read: the card; the builder's report; the full diff; `forge-roles.1.md` rows of rules 22 and 24; COORDINATOR line 21; TESTING.md; builder.md:9; designer.md:13; rule-origins.md critic sections.

```
critic_labels_check.py            -> critic labels: 12 of 12, ... present; exit 0
critic_labels_check.py --drop Q4  -> Q4: lead lines 1, lines ending with the label 0; exit 1
rule_cuts.py --base 84f85dad      -> cuts: 0 fragments, 0 ids gone, 0 covered; exit 0
size_ratchet.py --base 84f85dad   -> rules_worker: 47945 bytes (ceiling 50000); exit 0
git merge-tree HEAD origin/main   -> no conflict (main now 62150f74)
file with F1 and F2 applied       -> key check exit 0; 19183 bytes against 18779, so rules_worker about 48349 (computed)
```
