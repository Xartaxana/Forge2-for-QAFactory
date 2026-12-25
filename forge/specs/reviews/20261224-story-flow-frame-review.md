# Review of the story flow's frame plan (t-10968CWD)

Plan gate on forge/specs/20261224-story-flow-frame-plan.md at 7bd7a03b. Fixes are proposals; each decision stays the Architect's. "Main" is c6b645a1, "the branch" is w/story-flow at 779925c7. A fix is given by the plan's section or key, not by a line number.

## Verdict

frame plan: blocker -- 11 blocking findings: two options go against the owner's recorded words, three facts under the forks are false, 14 of the 21 record sections have no writer
failure_class: recon (B3, B4, B5), spec (the rest)

1 spine: blocker -- B4, B5, B6, B8
2 what stands: blocker -- B3, B4, B5
3 parts and seams: blocker -- B7, B9
4 ruled forks: blocker -- B1, B2, B3
5 what is missing to start: blocker -- B7, B9, B11
6 success measure: blocker -- B10
one road: blocker -- B1, and N1
factory node: blocker -- B11: no `project differs:`, no `free agent:`, no harness answer
VARIETY: blocker -- B6
otherwise: blocker -- cases tried: a story with no access to the change (F6, B3); free words at an approval stop (B5); a gate state the check cannot judge (B6); a harness with no subagent (N4)
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5's one tool and F2's one reader duplicate nothing; N1 (record against the free request's folder) is open
CODE QUALITY: n/a -- no code in the plan
tests: n/a -- no code and no test in the plan
class completeness: walked -- all 9 provisions, all 10 forks, both questions, all 19 cards, all 21 record sections; for B1 and B2 every fork and question was held against the owner's words on its subject
probe: none -- a plan gate, no new behaviour

## Findings that block the four drafts

**B1. F2 goes against the owner's word W-608LOQ (part S).** Asked whether the free request's stages are rows of the story's tables or a table of their own, she answered: "Описать этапы свободного запроса в отдельной таблице". FACTORY.md section 2 carries it. F2 joins the tables and calls it technical.
The reader also refuses such rows today. `rows/free_stages.go::freeRowProblem` wants `test_page` and `view_page` on the first row, and every `runs_on` word from the first row's list. The leader takes `table[0]` as the planner and the last row as the final stage (`next.go::handOut`, `run.go::stages`).
Fix: keep two tables, with one row form and one reader, and one list of mode words. Otherwise ask her to replace W-608LOQ, and S waits for that answer.

**B2. Question 2 is already answered, and the option taken is the one she refused (part S, card A3).** W-465JGZ, on approving the plan again after a late requirement: "точно не утверждать заново, но все новые требования должны быть подтверждены человеком". Card A3 builds that: no second plan stop, one non-blocking question per stage, an `unconfirmed` mark. The frame takes "a new stop".
Fix: delete question 2 and rule by W-465JGZ and A3.

**B3. F6 rests on a command that does not exist and a comparison that answers another question (part C).** There is no `factory changes` verb in `cmd/factory/main.go::commands`, on main or on the branch. `tools/changes` is an internal package that returns file paths and hashes, never hunks (`git diff --name-only`). It compares the tree with the baseline taken when the request began, so it shows what the agents changed. A8 is about the developer's change under test.
Input -> wrong output: a story whose change is already committed before the start gives an empty list, and the plan gate passes on `no_diff_hunks`. "Declared empty with a reason" cannot be written either: an empty row must have no fields, and its one kind says "no change hunks found", so "no access to the code" has no row.
Fix: the executor reads the change with the project's own git or review tool. State what the gate checks, since FACTORY.md section 3 asks that every changed piece is named. Add the outcome "the change could not be read".

**B4. The exit check cannot pass any stage as it stands, and the frame does not say so (part S).** `exit_check/check.go::Check` always ends in `r.unknown` for X7, because the knowledge list was bound by the launch that left. It is also "ungrouped only", so `tests`, the one grouped stage, is not covered. By spine 4 as written, every stage of every story would end in a question to the person (the X7 row's own `on_unknown` is a default, "knowledge list at exit", which nothing produces now).
Fix: put both facts in "What stands", and give S the source of the knowledge list on the led road and the grouped check.

**B5. "The leader's existing question path" cannot hold an approval stop (spine 6, part S).** Three facts of `free/ask.go`:
- `ask` records a question only while a stage is in flight. A stop stands after the gate.
- Options are written only for a ban, and for the changes question. `wordsOnly` protects only those two, so free words to an approval question would count as its answer. FACTORY.md section 4 says free words never pass a gate.
- `saidQuestion` treats any chosen option outside a changes question as a permission and calls `opened.Add` with the question's glob, empty here.

Fix: state that the path is extended, not reused as is. S names who asks at a stop, the closed options, the two-step first stop (sources, then understanding), and the move for each answer.

**B6. Spine 4 sends to the person what a role must settle first.** RULES.md, Universality across projects: work that code hands to a person goes to the role first; Refusals and doors: the performer settles the problem before it asks. FACTORY.md section 5: all debts at once, a bounded number of returns, then a dead end; in comparison and night nobody is asked.
Fix: "what the check cannot judge goes back to the stage's executor with its door; at the limit it is a dead-end question; in comparison and night it is named; never a pass". Say also which limits hold: the free request gives one return, the story design two returns and two critic rounds.

**B7. Fourteen of the 21 record sections have no writer, and three seams have two.** The table assigns seven sections' fields: `runs`, `evidence`, `expectations`, `diff_hunks`, `reds`, `delivery`, `results`; S has only the header and the list of names. With no owner: `sources`, `understanding`, `requirements`, `questions`, `findings`, `assumptions`, `unknowns`, `exits`, `knowledge_writes`, `checks`, `cases`, `tests`, `links`, `bugs`. The frame notes that `questions` and `exits` have no writer today, but gives them to no part.
- `questions` is a required leaf of `sources` and its section refuses an executor's rows, so stage 1 cannot close. Spine 3 keeps questions in the leader's state, while provision 3 passes everything between stages through the record. One of them must give.
- `bugs`: C fills it from the reds, D needs its severity fields (C3-5, from A35).
- `results`: D writes the fields, they are born at `tests`, and P's "unknown is never green" is a rule about their status.
- `tests` and `evidence`: F7's "line on tests and evidence" is C's, the evidence fields are P's, the `tests` fields nobody's.

Fix: list all 21 sections with one writer each. Proposed: S the stage 1 sections, `questions`, `exits`, `findings`, `knowledge_writes`, `assumptions`, `unknowns`; C `checks`, `cases`, `tests`, `links`, `reds`, `bugs`; P also `results`, since it is the outcome of a run; D `delivery`.

**B8. F7 misreads the Lead's note on A7.** The note of 23.12.2026 says only that *where the mock base lies* needs no mechanism. It goes on: "left to build: the real/substituted side and the answer source on tests and evidence, and their gate check". F7 drops the answer source and the gate check; FACTORY.md section 3 wants every substituted answer to name its source at the exit of stage 4.
Fix: restore both in F7 and in part C.

**B9. Work with no part.**
- **C3-3 (L-278JGZ).** Its note keeps "story rows G1-G6, reasons (A33), red causes". It is open in the same epic and outside the seven groups. S writes the gate rows; nobody has the reasons and the red causes, which C and D need. The plan's groups hold 19 cards, not the twenty of the dispatch and digest; C3-3 is the likely twentieth.
- **What is taken back from the branch.** L-579IMT's note says this design "says what of it is taken back", and architect-queue-5 (item 4) asks for kept, merged or removed per verb. No part owes it.
- **How a story begins.** Architect-queue-5 (item 7) puts the choice between a story and a free request, and the story's skill (L-495LOQ, W-628LOQ), into this design. The frame has no entry command, folder or ticket for a story.
- **The stage briefs.** C4-1 owes a brief with task, reason and pages. The branch's `assignments.yaml` has performer, critic and explore rows in launch wording. S has only "the explore brief", while P, C and D will each add lines to the same rows.
- **Shared files with no writer:** `empty-outcomes.yaml`, `knowledge-keys.yaml` (P the stand, C the substituted side), the craft pages, and the spec part files that hold cards of several parts.

Fix: C3-3, the take-back list, the entry and the brief texts to S; the shared files to one writer each. S then carries most of the work: split it (leading and entry; stops, critic and gates) or it will not fit one draft.

**B10. F9 contradicts the success measure, the order and itself.** F9 runs the first measurement when S and P are built. The measure needs a report with a delivery verdict (D) and bugs from reds (C). The Order puts the run after C and D.
The measure is not checkable as written:
- One run cannot show "one delivery verdict": FACTORY.md section 15 (point 10) means the same verdict in two runs, and section 14 (item 2) sets two factory runs and one free.
- It names no judge, no truth table version, and not the three kinds of defect of W-492PKP.
- It omits "not worse on any row" of the comparison table.
- It does not say who answers the question about the second kind of defect. W-533PKP sends it to the owner, so she must be reachable during the run (L-404PKP).
- The frame gives the factory's cost only. LOCAL-1 has both arms: the free request of 1.1.0 already stood at 5.1 times the price and 6.6 times the time, over the ceiling of five. Six stages and three critics start above it, and no part has a budget.

Fix: choose one. Either the thin nodes of all four parts are built before the first run, as card A27 lists them (no critic, no stops), or F9 names a smaller measure. Write the missing items above into the success paragraph, and give each part the ceiling as a constraint.

**B11. The factory-node answers are missing.** RULES.md (Universality across projects) asks every spec that writes `factory/` for `project differs:` and `free agent:`; the harness answer is also absent. Fix: answer the three for the frame and require them, with `otherwise:` for each choice, in every draft.

## Findings that do not block a draft (fix before the merge)

- N1. F3 keeps a second store without saying it replaces architect-queue-5 (item 3: "the request's folder holds the record"). Provision 3 supports F3; say that it supersedes the ruling, and where the record lies beside the request's folder.
- N2. "What stands" says two craft pages name "the factory's test runner" and "the factory's evidence tool". False since e2f89256 (23.12.2026), in main and in the branch; the same review's Settled section says so. Remove it there and from part P, which would otherwise edit pages already fixed.
- N3. Question 1 is answered in FACTORY.md section 3: after the plan, the tests and the report. What is open is only whether the report critic stays (W-461HOU), and that is measured. Do not ask her again.
- N4. Spine 1 omits the case with no subagent to start: the leader does the step itself and says the critic was not independent (FACTORY.md section 2). Name it in S.
- N5. "Brought up to date with main first" (F10) is work: the branch is 74 commits behind and 4 ahead. Name who does it and when; S builds on it.
- N6. The seams file comes after the drafts, and no step has the designers revise before the critics read. Add that step. Freeze S's row form (names of the stop, critic, group and gate fields) in the frame, or P, C and D will each guess it. Name the four draft files.
- N7. F5: the tool does not run the command, so the exit it records is the executor's word. P must say how that is marked, and carry A14 from C4-4's note (a second timeout asks), which the frame omits.
- N8. C4-2's rework limits, the probe that breaks the test (A22) and the notes that open no round (A34) are in the card's note and in no line of part S. Name them.
- N9. W-783CWD is not in `forge/owner-words.yaml` of this branch; it stands uncommitted in the main checkout. It must land with the plan or before it.

## Forks

- F1, F4, F5 (with N7), F8 fit; F3 is technical (N1). F2 is the owner's and she has ruled (B1). F6, F7, F9: B3, B8, B10.
- F10: the branch is her word (W-748IMT); "until the comparison says it is not worse" is the Architect's addition. It is the safe option and rightly marked until her word; put it on her list, since when a story ships is a product decision.

## Seam and class notes

- All 19 cards sit in exactly one part; none is doubled. S 6, P 3, C 5, D 5.
- The request rule works for parallel drafts once sections have owners (B7), shared files have writers (B9) and the row form is frozen (N6).
- The class of B1 and B2 is "a fork ruled or a question asked without a search of the owner's words". The other forks were searched for the same: no further conflict found.

## Spot-checks

Confirmed in code or data: `next` leads `free-stages.yaml` through T1 to T5 and nothing in `tools/free` calls the record; `runs`, `evidence`, `questions`, `exits` are `writer: tool` with no producer on the branch; the 1.2.0 numbers (one run). `arm.py prepare --seed` exists, but `measure/mybooks` has no seeded defects: somebody must make the three patches.

Refuted: `factory changes` (B3); the two craft tool names (N2); A7's "no mechanism" (B8).

Negatives and their controls:
- Craft tool names: `test runner`, case-insensitive, over `factory/`: 0. Control: `runner` over the same pages: hits in 7. History search by the exact words finds e2f89256.
- `changes` verb: absent from both command tables, read whole; the same read shows `record` and `exit_check` on the branch only.
- Hunks in code: `hunk` over the branch's non-test Go: only transcript chunk code and no hunk list; `exec.Command` in the same search finds `changes.go`.
- W-783CWD: 0 in the worktree's registry, 1 in the main checkout's, same command.

## Trail

- Read whole: the plan, both digests, FACTORY.md, RULES.md, cards-after-one-road-b, architect-queue-5; on the branch `stages.yaml`, `routes.yaml`, `record-schema.yaml`, `empty-outcomes.yaml`, `check.go`, `predicates.go`; on main `changes.go`, `free-stages.yaml`, `gate-rules.yaml`.
- Read in part: BOOT.md, COORDINATOR.md (Owner's words and questions), `next.go`, `ask.go`, `run.go`, `free_stages.go`, `main.go` of both trees, the cards A27, A3 and A8, the READMEs of LOCAL-1 and release 1.2.0; the work-list records of the 19 cards and of every record named above; every owner's word named above.
- Commands: `git rev-list --left-right --count origin/main...origin/w/story-flow` -> `74 4`; `git merge-base --is-ancestor e2f89256` -> true for main and for the branch; `git status --porcelain` of the worktree before writing -> empty.
- Not done: no test run, no probe; the other cards' spec texts (part3, part3b, part8) not read; F5's size not estimated.
