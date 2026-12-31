# Review: three small mends of the story (t-11824CWD)

Commit 7c9f089ae.

three mends: blocker -- F1, F2, F3
failure_class: capability

## Findings (all: fix before merge)

**F1, blocks. `assignments.yaml:424`.** "Delete only what you made in this step, or what this brief or the person tells you to delete." Every brief also carries `part_safety` (`:102`): "Free: what this request made or started; files a build or a run makes again". A fresh repair tester clearing build output is allowed by one, barred by the other. Fix: drop the sentence.

**F2, blocks. `:424`.** "refuses a command that ... changes something, nobody brings the same about in another way". The harness refuses a heredoc for its form and names no way: the step may not write its report with the edit tool. Nor is a later step told to look for a refusal. Replace all after "another step's work.":

> When the person or the harness refuses to let you delete, send or change something, no step does it another way until the person allows it, unless the refusal is plainly of the command's form alone or itself names the way. Write what was refused and stays undone with what your step left undone; before you delete or change what an earlier step left, look in that step's account for a refusal.

Same text nine times in `golden.json`.

**F3, blocks. `:387`, `:398`.** "When their answer to that question changes a row". Stop lifted, look asked for: the step puts its own questions beside the look; the person says "go on" to the look, and another answer changes a row. Nothing shows it: the program prints only a path (`stop.go`, `showOn` to `liftStop`). The old words covered this. Also, "In no other case do you ask whether ... as they meant" reads two ways: no receipt question (meant), or none about an unclear answer (wrong). Replace both sentences:

> When their answer to that question, or another given with it, changes a row, show what changed by one more question before you end. Otherwise never ask whether their answers are written down as they meant: a stop that stands shows what changed. What an answer leaves unclear you still ask.

**F4. `report.md:32`, `:68`, `story.md:91`.** "Where the work includes tests": a plan that made everything manual includes none, so the untested main place is silent again. The self-check and the docs have no condition: a request that forbids tests is asked too. Replace:

- `:32`: "- Where tests belong to the work and nobody said otherwise, each main place whose ordinary path no test sees at the place itself is named with the tests, with the reason the work recorded, or that none was recorded." (Last sentence goes.)
- `:68`: "- Where tests belong to the work, is each main place that no test sees named, with the reason?"
- `story.md`: "Where tests belong to the work, the report is told to name each main place that no test sees, with the reason recorded for it, or that there is none."

**F5. `safety.md:107`.** It stands among two points where "the program stops for your answer at both"; here it does not. Move below "Changed files":

> **A refused act.** When you or your harness refuses to let an agent delete, send or change something, the text tells every step not to do it another way until you allow it, unless only the command's form was refused or the refusal names the way. The step writes down what was refused and stays undone. The program neither asks about this nor checks it.

**F6. Commit text.** Names no invariants (RULES.md, Changing the factory) and no `otherwise:`. The aim grew from 585 to 998 characters in 12 briefs, nothing removed. Fix: say both there.

replacement texts: F2 to F5 re-read; not re-read: none. Traced: refused delete, heredoc; stop standing, lifted, with a look; tests wanted, forbidden, all manual.

## Edges

E1: blocker -- F3; no wish to look: nothing false
E2: fit_with_fixes -- receipt question gone; real doubt unclear (F3)
E3: blocker -- F1, F2; reads, builds, a test dropped by the critic's word pass
E4: fit_with_fixes -- `findings` and `work.json` are loaded, but never by the story's planner, late by the second tester (F2)
E5: fit_with_fixes -- missing reason handled, condition not (F4)
E6: blocker -- `part_safety` contradicts it (F1); no harness named, START.md agrees
E7: fit_with_fixes -- golden 9 of 9 word for word; docs F4, F5

## Standing lines

spec (Q1, Q2): blocker -- F1 to F3
seams (Q3): fit
class completeness: all briefs and `questions-to-person.md` walked; "one more question" stands in two briefs
tests (Q5): fit -- golden alone
duplication (Q6): fit_with_fixes -- F1 restates `part_safety`
Q7, Q8, Q9: fit -- no code, CR or ratchet
Q10, VARIETY: fit_with_fixes -- F6
Q11: fit
one road (Q12): fit -- one aim for both roads
project differs / free agent / harness: fit_with_fixes -- the first is untrue until F4
otherwise: fit_with_fixes -- tried: refusal of form (F2), answer beside the look (F3)
probe: none -- texts only, runs barred

## RULES.md pass

Refusals, Text shown to a person, Contracts: kept. Delivery: F4. Writing factory code, Changing the factory: F6. Universality: F2, F4. One action: F1. Continuity: F2. Others untouched.

## Trail

Opened: all given files; ROLES.md; START.md; `brief.go`, `run.go`, `stop.go` in part; run `checks.txt`. Scripts: old against new sentences; aim count. CI not read.
