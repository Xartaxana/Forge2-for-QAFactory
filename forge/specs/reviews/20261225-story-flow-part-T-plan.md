# Plan review: story flow, part T (task t-11080JOR, 25.12.2026)

Reviewed: `forge/specs/20261225-story-flow-part-T.md` at fd684201. Paths without a root are under `factory/`.

Verdict: **blocker** (fixes 1 to 5 block). failure_class: spec. The frame of the three nodes is right; every blocking fix is local.

## Verdict lines

N1 against D-122CWD: blocker -- the border reaches `product`, `tests` and `reds` only, and `plan` is sent to "the one under test" with no border (fix 1); the wording invites a work-folder commit as the build (fix 6)
N2 against D-123CWD: blocker -- form, block and readers are the free route's; a missed account stops a story where the free route goes on (fix 3), and a later stage can remove the list unseen (fix 4)
N3 against D-123CWD: fit_with_fixes -- S-D3's look on the book page is put before `plan` and `tests`, the pages come from the one row; the text can be shorter (fix 10)
forks F-a to F-f: blocker -- F-b rests on a false premise (fix 3); F-a, F-c, F-d, F-e hold; F-f's sentence is fix 5
edges and otherwise: blocker -- the N2 state table lacks "a later stage revises the list's row", which passes in silence (fix 4)
tests: blocker -- N2-5 cannot be green as written (fix 2); role-text pins repeat the golden (fix 11)
readers: blocker -- two test data files the change must edit are outside `owns` and called unchanged (fix 2)
seams and frame: fit_with_fixes -- Q22 is narrowed without being named (fix 7), R1 needs a line (fix 3), the added cost has no figure (fix 12)
one road: blocker -- one check with two outcomes, a debt on the free road and a stop on the story's (fix 3); no language, project or case name enters code
factory node: fit -- `project differs:`, `free agent:` and the harness answer stand per node; nothing reads the harness

Q6: no second reader or writer. VARIETY: fit_with_fixes -- an own weight, reason or target is kept; the stop of fix 3 is the one breach.

otherwise: weight "critical": kept, `main` still owed; `looks` "3" and `targets` an object: named; no page: no look; a build readable on one stand only: fix 7; the list revised at `product`: fix 4; a target missed twice in comparison: fix 3; a double act no source speaks of: a target, then a question.

## Findings, as numbered fixes

1. **Blocks.** N1-a, N1-b. `part_proof` reaches three stages, D-122CWD says "no stage". `performer`/`plan` orders the change read "from the commit it began at to the one under test"; with no version route a stage may look for that commit in the deployment folder's `git log`, as F1 of the pass shows for the build. Add to N1 an edit of `performer`/`plan`, after "to the one under test": " (never in the stand's deployment folder, which is not yours to read)". For `sources` the border stands in fix 8.

2. **Blocks.** Sections 1 (`owns`), N2-5, 7, 10. `tools/rows/brief_test.go::TestGoldenBriefs` renders the rows straight through `RenderBrief`, which refuses an unfilled slot. Three `free_plan` cases have no slot `targets_rule`, and the cases "scope, executor" and "scope, checker" have no `road_scope`: five go red. `TestPartRows` goes red as well: `part_targets` is not in `tools/rows/testdata/briefs/amend-rows.txt`.
   Add both files of `tools/rows/testdata/briefs/` to `owns`. N2-5 becomes: "in `golden.json` only the slots change: `targets_rule` as the part `part_targets` in the three planner cases, `road_scope` as the text `The plan lists` in the two scope cases; no `want` changes; `shared-free.json` is unchanged; `amend-rows.txt` gains `part_targets`". Correct section 10, line 2 and the "unchanged" line of section 7.

3. **Blocks.** F-b, `targetGate`. "The free route carries the same risk with the same check" is true of `targetProblems` only. `run.go::left`: a plan problem left after the return is a dead end, a problem of `work.json` or a checker's file is a `debt` row and the request goes on. A story's `left` sends all to `storyLeft`: in comparison one target missed twice at `product` ends as `stopped` where the free request finishes. That is a new stop (T7, D-123CWD).
   Fix: the list at `sources` stays a form problem; the account becomes a leftover. Add `tools/free/run.go` to `owns` (about 10 lines):
   - `targetGate` returns `(form []string, know []leftover, err error)`; the account branch gives `leftover{problem: p + wayOut + targetDoor, debt: true}`.
   - `exitProblems` calls it after `storyExit` inside `if st.Story != nil`, not from `storyExit`; its `pred != PlanForm` branch returns `form, know, nil`.
   - `left`, for a story: `storyLeft` when `form` is not empty; else one `r.debt(st, k, l.problem)` per entry of `know[min(len(know), len(kindRows(after, "debt"))):]`.
   - `overGate`: the condition `pred == PlanForm && len(form) > 0` becomes `(pred == PlanForm || st.Story != nil) && len(form) > 0`, or a cut between the gate row and the debt turns the debt into a dead end.
   - Correct the comments of `gate` and `left` ("no debt").

   Seams R1 keeps the free debt from a story, but for a T4 problem: the Lead names this in the decisions file. The alternative inside T7 is F-b (3) for the accounts.

4. **Blocks.** `storyBlock`. `record/edit.go::Revise` lets any stage revise a row and writes the new row with the reviser's stage. A `product` that adds a target by revising the list's row (which `targetDoor` itself offers) removes the only block of `sources`: `TargetsSet` is false, `accountProblems` returns nil, `plan` gets no block. Read what the stage itself last left:

   ```go
   func storyBlock(d storyrecord.Story, stage string) (v any) {
   	replaced := map[string]bool{}
   	for _, row := range d.Rows {
   		if row.Stage == stage {
   			replaced[row.Supersedes] = true
   		}
   	}
   	for _, row := range d.Rows {
   		if row.Section != "findings" || row.Stage != stage || row.State != "live" || replaced[row.ID] {
   			continue
   		}
   		if b, found := journal.NamedBlock([]byte(row.Text("text")), "targets"); found {
   			v = b
   		}
   	}
   	return v
   }
   ```

   To both `part_account` rows add: "Leave the list's row as it is: a target you add stands in your account." Add the state to the N2 table.

5. **Blocks** (ruled, not drafted). F-f. In `performer`/`report`, first paragraph, directly after "a requirement with no result and an unknown result are not proven.":

   > The `findings` rows about `plan:targets`, when there are any, hold the story's list of targets and two accounts of it. A target with no look in the product stage's account and no passed or failed result is named among what was not checked, with its reason or that none was given; in the plan stage's account `looks` counts planned checks, not looks made.

   Without the last clause a planned check that never ran reads as a look. Test line, in N2's commit: "test: N2-7 `TestStoryGolden`: the golden of `report` holds the two sentences."

6. Does not block. N1-a, last sentence. "Look for a build only in your work folder" invites `git rev-parse HEAD` as the stand's build, the false fact for which the Lead refused F-e. Replace the sentence by: "Look for no build elsewhere: a deployment folder, its `.env` and its git history are not yours to read, and the commit of your work folder is not the stand's build."

7. Does not block. N1-c drops "and you name it", which seams Q22 rules. Where one stand names its build and another does not, a pass on the unread one is no longer named. Text: "a pass on a build nobody could read stands, and you name it. When the product names no build at all, say so once, with what was tried, and not at each result; two rows whose `build` begins with `unknown` are not two builds."

8. Does not block, but it decides S-D2. N2-a.2. The judge lost "adding from a category or a later page"; "each page" is met by a list holding the first page only. "Common practice" also needs a carrier: `requirements.source` is a reference to a `sources` row. Replace the text before `%(targets_rule)s` by:

   > Then list the story's targets: every part of its scope in this product and every way into the changed behaviour, each page, call, command, role or scenario from which a person or a program reaches it; the same page in another state (filtered, searched, a later part of a list) is another way in. Look for them in the sources and in the product's code (never the stand's deployment folder), not from memory. The changed act made twice, and two of them made at once, are targets too; where a source, or the common practice of such a product, says what comes of them, that is a requirement whose `sources` row names the source or the practice.

9. Does not block. The brief's "What is checked when you end" is made of `gate-rules.yaml` rows (`exitText`), so the new check is not named there (AR-10). End the lead-in of the block in the three rows with "; it is checked when you end". In `targetDoor` add "the plan named here is the first stage's list; ", since `accountProblems` says "of the plan" to `product`, before any plan exists.

10. Does not block. Sentences that can go. N2-a.2: "The next two stages get this list and answer for each target of it." N1-b: "; the later stages do not ask again". N3-a: ": what they ask to look at goes into them" and "When the story shows nothing to a person, no look is owed and your final message says so." (the first words already bound the rule; correct edge 1 of N3). N3-b: "A group with no such check needs neither page." `part_scope` cannot be cut: its bytes are the free route's.

11. Does not block. Tests. Volume (forge/TESTING.md item 5), whole branch over `main`: tests 3666 + about 149 = 3815, code 4231 + about 68 with fixes 3 and 4 = 4299 (net lines, `testdata` left out; the plan's share is an estimate): it fits. Against the pull request's base `w/story-flow` it is 149 to 68. Cut, weakest first: N1-3, N3-2, N1-1 (pins on role text the golden already holds); N1-4, N2-4 and N3-3 are one golden row. Then order: N2-1, N2-2, N2-3, N3-1, N1-2, N2-6. Add as cases of N2-1's table: a list row revised at `product` (list kept, account still owed), and an account missing twice in comparison (`done` with one debt more, never `stopped`).

12. Does not block. The frame asks each part for its cost; section 9, item 3 can give the measured part: `deep-look.md` 9,657 and `manual-pass.md` 13,279 bytes, read at `plan` and in each group of `tests` that looks.

## The dispatch's special questions

1. The sketch's calls fit the signatures of `accountProblems`, `targetProblems`, `NamedBlock` and `readTargets`. Wrong are the outcome (fix 3) and the row read (fix 4).
2. The free brief keeps every byte: the cut text stands once in `free_plan`. The row's `text` is one physical line, so any sibling edit of that row conflicts. `origin/claude/tender-brown-izhd57` does not touch it now (it edits `free_onboard`, `free_execute`, `free_final`, `part_answer` and the free `golden.json`). No free way round: a copy breaks one text. Make the cut its own commit; on a conflict take `main`'s row and cut again; the golden proves it.
3. F-d is right: `placeShape` takes `unknown: <tried>` and then asks nothing of `build_from`.
4. Fix 10. 5. Fix 5. 6. Fix 11. 7. With fix 3 nothing of N2-b is spare; line 11 of `part_road_*` is owed by seams Q57.

Would the lost looks reach the stage? The double or simultaneous act: yes. The message on the book page: yes, by N3-a. Adding from another page: only with fix 8. Estimate, not verified: the repeated pass decides.

## Seam and class notes

- `origin/w/story-flow-q51` also edits `story_gate.go`: add the new functions as one block at its end.
- The build's commit names AR-9, AR-10, AR-19, AR-25 and AR-27; the draft names RULES lines only.

class completeness: walked -- the border over all six stage rows (missing at `plan`, `sources`: fixes 1, 8); outcomes of the free gates T1, T2, T3 against the story's (fix 3); row states live, withdrawn, revised by the same stage, revised by another (fix 4); the slot cut over every renderer, `tools/free` and `tools/rows` (fix 2); the story rows `tests`, `reds`, `report` (fixes 5, 7); craft `bug`, `stand`, `regression`, `manual-pass`, `red-analysis`, `report`: none sends a stage to a deployment folder. No leftover.

replacement texts: 1, 2, 3, 4, 5, 6, 7, 8, 9 re-read; not re-read: none. Traced by reading, not run. Fix 3: a missing entry at the first gate (return), at the second (debt, goes on), a cut before the debt row, a form problem beside it (dead end). Fix 4: one live row, revised by its stage, withdrawn, revised by `product`.

probe: none -- a plan gate, no code.

## Trail

- Whole: the draft, the brief, the readers and decisions files, the frame plan, `story_brief.go`, `story_gate.go`, `story.go`, `story_brief_test.go`, `journal/account.go`, `record/proof.go`, `craft/deep-look.md`.
- In part: the other given files, `brief.go`, `gates.go`, `run.go`, `record/edit.go`, `rows/brief.go`, `rows/brief_test.go`, `story_test.go`, `story_gate_test.go`, `gate-rules.yaml`; 17 rows of `assignments.yaml` by script; the seams file by search (target, build, account, dead_end, debt, findings).
- By script: each text the draft replaces stands once in its row; five free golden cases render the two changed rows. `git diff --numstat origin/main...HEAD -- factory`: tests 3666, code 4231; over `origin/w/story-flow`: none.
- Premises re-run: the bare `unknown` is refused (`placeShape`): holds. "Both free goldens stay unchanged and green": does not hold (fix 2).
- Not run: any test, any build. The seeds' key was not opened.
