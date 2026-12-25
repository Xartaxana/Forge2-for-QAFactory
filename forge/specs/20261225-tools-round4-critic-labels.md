# Round 4 card: the critic's standing questions carry their numbers; the plan gate counts a test table

Written by the coordinator of tools round 4 (25.12.2026) below the designer threshold: one file, exact texts. A role
text: a critic reads the diff before acceptance.

## Why

1. `forge/COORDINATOR.md` (Acceptance, the border of a fix round) tells the Lead to walk a fix diff "by the critic's
   standing questions Q1-Q12", and `.claude/agents/critic.md` (Review form and plan gate) says the plan gate "also
   answers Q4, Q6, Q12 and Q10's VARIETY sentence". No file of this repository says which line is which question:
   the numbers are the old forge's (rule 22 of its critic file; `forge/rule-origins.md` keeps them as `fr:Q<n>`).
   Met by the safety track's coordinator on 25.12.2026 (retro fc15f60e, Q1 item 3: the walk was done by the verdict's
   lines instead). The map, from `forge/specs/recon/carry/forge-roles.1.md` (rows "Rule 22 Q<n>"):
   Q1 fit to the spec, Q2 decisions on silent points, Q3 seams, Q4 class-wide completeness, Q5 tests, Q6 duplication
   and consistency, Q7 code quality, Q8 hygiene of a package diff, Q9 a shrink-only ratchet's rows, Q10 architecture
   (with VARIETY), Q11 judgment moved into code, Q12 one road. Q13 was the plan gate itself and gets no label.
2. A designer's `test:` table is counted against the volume rule (`forge/TESTING.md` item 5) by nobody before the
   builder: in tools round 3 a table needing 117 test lines for 25 code lines passed the draft's acceptance and the
   plan review, and the builder returned the dispatch (retro 3b22f396, reject; decision D3 of round 3). The designer's
   own file already holds the rule; the plan gate is where an independent reader meets the table.

## The change: `.claude/agents/critic.md` only

A. Append the label, a space and `(Q<n>)`, as the LAST characters of each of these twelve lines (after the line's
   last character, a `(case: ...)` included; nothing else on the line changes; the line's first words stay, because
   `forge/rule-origins.md` points to rules by their first words):

   | label | the line begins |
   |---|---|
   | (Q1) | `- Fit to the spec:` |
   | (Q2) | `- The builder's decisions on points the spec left silent` |
   | (Q3) | `- Seams:` |
   | (Q4) | `- Class-wide completeness:` |
   | (Q5) | `- Tests, on every diff gate` |
   | (Q6) | `- A diff re-implementing a reader` |
   | (Q7) | `- A new function over about 60 lines` |
   | (Q8) | `- Hygiene on a package diff:` |
   | (Q9) | `- A diff adding or raising a row of a shrink-only ratchet` |
   | (Q10) | `- Architecture: which invariants` |
   | (Q11) | `- A diff moving a role's judgment into code` |
   | (Q12) | `- One road, on a plan gate and a diff gate alike` |

B. In the line that begins `- Duplication and quality:` the words `DUPLICATION AND CONSISTENCY and CODE QUALITY`
   become `DUPLICATION AND CONSISTENCY (Q6) and CODE QUALITY (Q7)`.

C. A new line, placed directly under the `## Critic` heading's first line (the line that begins `- A critic writes
   only its one handoff file`), exactly:

   ```
   - `(Q<n>)` at a line's end is the number of that standing question, Q1 to Q12. Further lines on the same question carry no label (e.g. the Test review section for Q5, the line `Architecture, as above` for Q10), and a line with no number still gets the verdict line it asks for. The line `Each plan-gate sub-question` (Review form and plan gate) and the Lead's walk of a fix round (forge/COORDINATOR.md, Acceptance) name the questions by these numbers.
   ```

D. A new line in the section `### Review form and plan gate`, directly after the line that begins `- Each plan-gate
   sub-question gets its own verdict line`, exactly:

   ```
   - On a plan gate a `test:` table is counted against forge/TESTING.md item 5, on the whole branch: the test lines its rows need plus those the branch already adds over main, against the code lines the plan needs plus those the branch already adds (a branch not cut yet adds none); the verdict gives both sums, the plan's share as an estimate. A table the branch cannot carry is a finding that names the rows to cut, weakest first. (case: t-11044BVV, 25.12.2026: a table needing 117 test lines for 25 code lines reached the builder)
   ```

Revision 2 (25.12.2026): the texts of C and D are the replacement texts of the critic's review
`forge/specs/reviews/20261225-t-11047BVJ-critic-labels-review.md` (verdict blocker, failure_class spec: F1, the first
text of D counted the plan's own lines, while `forge/TESTING.md` item 5 counts the whole branch; F2, the first text of
C named "the plan gate line below" with three candidates).

## Edges

- E1 each label stands once and on its own line: the key check below counts it.
- E2 the first words of every rule line stay byte for byte (`forge/rule-origins.md` and `forge/tools/rule_cuts.py`
  read them).
- E3 the worker rule files stay under their byte ceiling: `python -B forge/tools/size_ratchet.py` prints
  `rules_worker` below 50000 (47293 before the card, measured by that command on main 84f85dad).
- E4 no other line of the file changes; no other file changes.

## Key check (the DoD's script, with its negative control)

`python -B /tmp/claude-0/s/382749249781/scratchpad/r4-probes/critic_labels_check.py` exits 0 and prints the present
line; the same with `--drop Q4` exits 1 and names Q4. The script is not committed as a test (rule text has no test:
`forge/TESTING.md` item 1).

## Not verified by this card

A role text is proved by a live run of the role (COORDINATOR, Acceptance): until a plan-gate critic launched with
this text answers by the labels, the change is coded, not verified.
