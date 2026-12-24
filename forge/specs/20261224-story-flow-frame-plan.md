# The story flow on the led road: the frame of its one design (L-579IMT)

Plan by the Architect, 24.12.2026, v1. The owner's word that starts it: W-783CWD ("нет времени ждать итогов использования. Делаем сейчас"). It replaces the Architect's hold of 23.12.2026 (the design after the trial use of 1.1.0). This file is the frame the designers' parts follow: the spine, the seams between the parts, and the forks already ruled. It is not the spec; each part is drafted by a designer and read by a critic.

## What is designed

One story, from its sources to a report the person can check, led by the chat's agent through `factory free next`: no launcher, no child process, no hook, no second runner (W-688IMT, W-699IMT). The cards' spec texts are rewritten by this design, by the seven groups the Lead settled (forge/specs/reviews/20261223-cards-after-one-road-b.md, Settled by the Lead): (1) led by `factory free next`: C4-1, C4-2, A36; (2) stops and answers: C4-3, A3, A28; (3) a run and its proof: C4-4, A9, A29; (4) what changed, by git: C3-4, A16, A8; (5) where an expected value comes from: C3-8, A7; (6) documents and delivery: C3-5, C3-7, DELIVER; (7) the comparison: C4-7, A27.

Success, measured: one led story on the MyBooks stand reaches a report with one delivery verdict, with three seeded defects found and no false bug, against the free agent on the same story (A27); time and cost at most five times the free agent's, the goal twice (forge/BOOT.md, The yardstick). Until that run the design is a plan, not a result.

## What stands (facts, with their carriers)

- On main the leader exists: `factory/tools/free/next.go::next` leads the stages of `factory/data/free-stages.yaml` and checks each exit by the gates T1 to T5 of `factory/data/gate-rules.yaml`; questions and answers go through `ask.go` and `feed.go`; changes are compared with a baseline by `factory/tools/changes`. Carrier: forge/specs/recon/20261224-t-10961CWD-story-flow-design-recon.md.
- On the branch `w/story-flow` the story's code is kept apart (W-748IMT): the record (`tools/record`, `data/record-schema.yaml`), the route and its six stages (`data/routes.yaml`, `data/stages.yaml`: sources, product, plan, tests, reds, report), the exit check (`tools/exit_check`: presence of the stage's required sections, and the trace between rows). Nothing under `tools/free` calls it; there are two stage tables and two lists of mode words; the sections `runs`, `evidence`, `questions` and `exits` have no writer; no gate table G1 to G6 exists in code or data. Carrier: forge/specs/recon/20261224-t-10964CWD-story-code-on-branch-recon.md.
- No code stands for group 5 (expectation sources) and none for group 7 (the comparison); group 3 has gates over evidence and no producer of a run or of evidence, while two craft pages name "the factory's test runner" and "the factory's evidence tool" (taken from the review, not re-checked).
- Measured on release 1.2.0 (measure/runs/20261223-release-1.2.0/README.md): a full free request took 2314 s and 6.46 USD and gave 8 bugs, five of them with a severity and no reason.

## The spine

1. One leader. `factory free next` leads the story as it leads a free request: it hands the brief of the next stage, the chat's agent gives it to a fresh subagent, the stage ends at its exit gate. The story is a route: a list of stage rows (FACTORY.md, provision 9).
2. One stage table and one reader. The story's six stages become rows the leader's own reader reads, beside the free request's rows; the second table and the second list of mode words go.
3. One record. The story record of `data/record-schema.yaml` is the one file that passes between the stages (provision 3); the executor writes its content through `factory record`, code owns the sections and the links. The leader's own state (briefs, stage starts, questions asked) stays where the free request keeps it.
4. A gate checks the record at stage exit, never the moves (provision 4): the leader's gate step calls the exit check for the story's stage; what the check cannot judge is a question to the person, never a pass.
5. The critic is a datum of a stage row, not a launch by code: where a row names it, the leader hands a critic's brief, as it hands any brief. Three gates of six to start; which three is data (provision 5).
6. A stop is a question: the places where the factory stops for the person (FACTORY.md, Six stages and where the person stands) are a field of the stage row, asked and answered through the leader's existing question path.
7. Inside a stage the executor is a free agent (provision 1): code gives tools it may call and checks what it left, and runs no test and reads no project format itself.

## Parts, writers and seams

Four drafts, one designer each, written in parallel after this frame is reviewed. A shared passage has one writer; the other parts send it a list of what they need, and never edit it.

| part | groups | writer of | sends requests to |
|---|---|---|---|
| S, the spine | 1, 2 | the stage table's row form and its rows for the story; the order of the gate step; the critic and stop fields; the record's header and its list of sections; how the grouped stage (tests) is led; the explore brief | none |
| P, a run and its proof | 3 | the fields of the sections `runs` and `evidence`; the tool that writes them; the stand and build identity; the rule that an unknown result is never green; what the two craft pages say in place of "the factory's test runner" | S: the stage rows that need a run; the gate predicates over runs and evidence |
| C, changes and expectations | 4, 5 | the fields of `expectations`, `diff_hunks`, `reds`; the use of `tools/changes` against the record; the review of a test's expectation after a red; the vocabulary of expectation sources; the knowledge row for a substituted side | S: the gate predicates over these sections |
| D, documents, delivery, the comparison | 6, 7 | the fields of `delivery` and `results`; which document is due when; the default place; the plan of the comparison run and what it counts | S: the gate predicates over delivery and results; P: the evidence a report cites |

Seams ruled here: gate predicates are named by their part (`S.`, `P.`, `C.`, `D.` and a number) and listed in each part; only S writes the gate table's rows. A field a part needs in another part's section is a request in its draft, answered by that section's writer in a seams file (forge/specs/20261224-story-flow-seams.md, written by the Architect from the drafts' requests; all drafts follow it). Every draft names, for each thing it adds, whether it is data, a craft line or code, and for code its estimate of nonblank lines.

## Forks ruled (decided by the Architect, until the owner's word)

- F1. The leader is `factory free next` alone (her words W-688IMT, W-699IMT; no fork left).
- F2. One stage table: the story's rows join the leader's table. The other way, two tables with one reader, keeps a seam for no gain.
- F3. The story keeps its own record; the free request's working files are not turned into a record in this design. A free request stays as it ships.
- F4. No critic is started by code; the critic's brief is handed as a stage's brief is (C4-2's note of 23.12.2026).
- F5. A run and its proof: no test runner is built. The executor runs the project's tests itself; one small tool writes the run and evidence rows (the command, the raw output kept as a file, the exit, the build and the stand it ran on). Code never parses a project's output (FACTORY.md, What "light" means).
- F6. No hunk list by code (A8): the executor names the hunks from what `factory changes` prints, as the craft page already asks; the gate checks that the section is present, or declared empty with a reason.
- F7. A substituted side is a knowledge row and a line on tests and evidence, with no mechanism of its own (the Lead's note of 23.12.2026 on A7).
- F8. Delivery outward is not in this design: the default place is a file for the person, and DELIVER stays an idea behind her word (FACTORY.md section 2).
- F9. The first measurement is the led story with three seeded defects against the free agent (A27), run when the parts S and P are built; the main comparison (C4-7) follows the whole flow.
- F10. Code is built on the branch `w/story-flow`, brought up to date with main first, and stays out of what ships until the comparison says it is not worse than the free agent (W-748IMT).

## Questions that stay hers (asked once, work goes on by the option named)

1. Which three of the six gates get a critic to start: the designers propose from FACTORY.md and the measured runs; the Architect takes the proposal until her word.
2. Whether a late requirement (A3) may reopen the approved test plan without a new stop: by the safest option, a new stop, until her word.

## Order

1. A critic reads this frame as a plan. 2. Four designers draft the parts S, P, C, D in parallel; forks come back as questions. 3. The Architect writes the seams file and rules the forks. 4. A critic per part. 5. Builders, by part, on `w/story-flow`: S first, P beside it, then C and D. 6. The first measurement (F9), run by the Lead on her computer.
