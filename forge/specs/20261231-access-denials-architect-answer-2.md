# A39: the Architect's reading after the fourth and last plan review (L-370JGZ)

31.12.2026, the owner away. Read: pull request 464 (branch `claude/a39-design-20261231`), its text, and
`forge/specs/reviews/20261231-access-denials-plan-review-4.md` whole. Nothing below is started: the card waits for the
owner, as `forge/specs/20261231-access-denials-architect-answer.md` said for a fourth block.

## What the fourth round showed

- The change of the third answer held. N1's code has no finding, N2 is fit, N3 is fit with one sentence (J4); the six
  walks ran as tests on a scratch copy, and the critic found each right when every answer has its own turn.
- The two blockers (J1, J2) are in one text, `part_lasting`, and in one class: the factory hands a stage one reply
  twice, or two replies in one turn, and the text then has the stage count what it already wrote. J1 errs to the safe
  side (a lift is not carried out, they are asked again). J2 errs to the unsafe side (a yes that was taken back is
  stored again). The critic gave an exact text for each and ran both; no new design is in them.
- The code grew from the 77 nonblank lines of the second round to 232 (N1 202, N2 30), measured by the Lead on the
  scratch copy; the first estimate no longer holds and the build owes the audit of forge/project/COORDINATOR.md,
  Package changes.

## My reading

The card can go on in this form: what is left is wording, and only a measuring run can show whether a model follows
that wording. But four rounds found holes in texts that make a stage keep books, and three of the last five findings
(J2, J3, limit 5) come from one half of the card: the lasting yes and its taking back. The lasting no is the half that
protects the person; the lasting yes saves a question.

So the choice is the owner's, since one option narrows what was asked:

1. **Go on whole** (the Lead's recommendation, and mine): J1 to J5 go in as written, N1 is built, then N2 with N3,
   each with a critic on the code; the measuring run on the owner's computer gets the two double-hearing cases and
   decides. Reason: the fixes are run, the unsafe hole has its text, and a fifth round of reading texts shows nothing
   that the run would not show better.
2. **The no first**: build only the lasting no, its lift, the block and the exit check; the lasting yes and its
   taking back wait for the run. J2, J3 and limit 5 fall away, and `part_lasting` loses about half of its rules.
3. **Stop** until the three questions that are the owner's are answered (the onboarding question, what is forbidden
   by default, the harness's own question form), since none of them is built here.

If a later run shows that stages do not keep the count, the class is closed in code, not in a longer text: the program
shows beside each reply it hands over what the store already holds from it.

Forks F6, F7 and F8 of the Lead are confirmed: each keeps invariants A to C, and F8 reads invariant E better than its
letter did.
