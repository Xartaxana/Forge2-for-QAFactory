# Re-review of the story flow's seams file (t-10990CWD)

Plan gate on the fix diff 36d4ac56..a50d8f2b of `forge/specs/20261224-story-flow-seams.md`, against the review of t-10989CWD. Code read at `origin/w/story-flow` 70f772a5 (`factory/tools` and `factory/data` unchanged since ea908674). Wording below is a proposal; the ruling is the Architect's.

## Verdicts

seams file: blocker -- one blocking finding, F1; 16 of 17 findings are met, B6 is met in part
failure_class: spec
1 contradictions: blocker -- F1: section 4 and section 6 still give the edits of build step 1 to other parts
2 added rulings: fit_with_fixes -- nothing unasked but section 8; the fork table, section 4 and section 6 agree with it; F5
3 build steps 1 and 2: blocker -- step 1 passes only once F1 is fixed; step 2 lacks one function by name (F2)
one road: fit -- one gate, one brief maker, one saver; no project, language or case name enters
factory node: fit -- no fix removes a `project differs:`, `free agent:` or harness answer
otherwise: fit_with_fixes -- tried: a story with no `verdict` (a problem), a stopped request (refused), a failed T4 (dead end), `retry` after a dead end in group two (F3)
VARIETY: fit -- no fix blocks on an unknown project value
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `inFlight` is reused; F1 and F6 say one thing in two ways
CODE QUALITY: n/a -- a plan
Tests: n/a -- a plan; the tests step 1 breaks are in F1
class completeness: walked for B6 -- writers table, part lists, drafts, every test that calls `record.Init`; for B4 and B7 -- dead end, its row, retry; for N5 -- each cost said to be unpriced
probe: none -- a plan gate, no new behaviour

## The first review, finding by finding

- B1 fixed: R1, first bullet; section 6, S1 item 1.
- B2 fixed: R1, second and third bullets; section 4 (`save.go`, `state.go`, `brief.go`, `gates.go`, `main.go`, `verbs_test.go`); S1 items 3, 8, 10; S2 item 1.
- B3 fixed: R3, second paragraph; S1 item 3.
- B4 fixed: R1, fourth bullet; S2 item 1.
- B5 fixed: R6; section 4, `tools/record/`; S1 item 8; S2 item 2.
- B6 not fixed in full: the build order is rewritten as asked, but the writers table and the part lists were not brought along (F1).
- B7 fixed: R3, third paragraph; S2 item 1 strikes the edge. A gap beside it: F3.
- B8 fixed: A1; section 8, item 4. See F5.
- N1 fixed: all five lines: D item 1, S1 item 9, S2 item 2 (N10), P item 1, R11.
- N2 fixed: R4 names `inFlight`, `askingStage` and the stopped request.
- N3 fixed: R10; S1 item 8; P item 1.
- N4 fixed: fork row D-F1; section 8, item 4.
- N5 fixed otherwise: the sums are right (2900/410 = 7.1, 3050/410 = 7.4; 8.0/1.1 = 7.3, 8.7/1.1 = 7.9), but the added words "which no draft priced" are false (F4).
- N6 fixed: R8, both rows.
- N7 fixed: R1.
- N8 fixed: R6; P item 1.
- N9 fixed: R11; S1 item 9.

## Findings

**F1, blocking. Build step 1 is S1's, but section 4 and section 6 give its edits to others or to nobody.** Surface: who writes what in step 1.
- Section 4, row `tools/exit_check/check.go ... trace.go`: the writer is S2, and "P's builder makes the one-word change in `trace.go::resultGap` with P2", which is step 4. Section 4, step 1, has S1's builder make that change and the schema word of `check.go`.
- Section 6 says each list is complete and an unnamed point stands. P's request 7 (P makes the change with P2) therefore stands. S1's list names neither file, nor the fixtures of `exit_check`.
- Failure: S1 follows its list; from step 1 to step 4 each row with `result` gets the false finding "Name a live obligation, its variant and a status", and `Check` answers unreadable for `record/2`. That is B6 again.
- Same surface: step 1 names the fixtures of `record` and `exit_check` only. `record.Init` is also called in `cmd/factory/record_cli_test.go` and `tickets_test.go`; `project_test.go` calls `record pause` and seeds a record. With the new `Init` the package's tests do not compile.

Fix:
- Section 4, the row: "S1 at step 1 (the schema word in `check.go`, the one word in `trace.go::resultGap`, the fixtures); then S2, with S1-1's empty `required` in `check.go::Check` inside the one change of step 2".
- Section 4, step 1: "all fixtures of `record`, `exit_check` and `cmd/factory` that open a record".
- S1's list, a new item: "Build step 1 also holds the edits of `tools/exit_check` and the fixtures section 4 names."
- P's list, item 2: "Request 7 goes: S1 makes the change at step 1."

**F2, fix in the same round, not blocking. The rest of S1-5 has no step.** `story_brief.go` moved to step 2; its slot `leaves` calls `rows.SectionForm` (S1-5, `rows/schema.go`), which is not on the branch. Step 4 now holds only "the parts' brief lines". Neither step names `SectionForm`, the edits of the `performer` texts or the golden. Write in step 2: "`story_brief.go` with `part_story` and `rows/schema.go::SectionForm`"; in step 4: "the rest of S1-5: the performer texts, the parts' lines, the golden".
Beside it: N4 (step 3) adds the flag `--bug`, and `ask`'s flags stand in `free/free.go::subcommands`. Section 4 lets S2 into that file only for the later `offeredAt`. Add "S2's N4 (`--bug`) at step 3".

**F3, not blocking. A dead end in a group does not remember its group.** R3 stops the request there, and in live mode the person may answer `retry`. `run.go::deadEnd` writes a row with the stage and no group, and `next.go::lead` restarts at `pos{i, 0}`, "a stage with no group". No draft says what `leadStory` does. The thin pass runs in comparison mode and does not meet it. Add to R3: "The `dead_end` row keeps the group, and `retry` hands that group again"; and to S1's list, item 3.

**F4, not blocking. Section 7: "the second return, the deep look and D's documents, which no draft priced" is false.** S1, section 8: the deep look 460 to 700 s, 1.3 to 2 USD. S2, section 8: the second return "the same again", 150 s and 0.4 USD. D, section 11: 230 s to 470 s and 0.6 to 1.1 USD with the later nodes, so about 240 s and 0.5 USD more. Put these figures in place of the clause.

**F5, not blocking. Section 8 does not name the provision that item 4 touches.** Item 3 keeps lever (b) hers because it changes provision 1. BOOT, provision 4: "a gate checks the record at stage exit"; by R1 the last gate does not. The registry's note on W-789CWD excludes a change of a provision from what was handed over. The ruling is taken as given; add to item 4 "(provision 4 read this way: told to her with the forecast)", so that she can undo it knowingly. Also, "so the thin pass does not differ" holds for the two checks of the stage 6 row only: FACTORY.md's row for the exit of any stage asks rows in each required section, and `report` now requires none. Say "does not differ in these two".

**F6, not blocking. D's list, item 1, places one line twice.** "The change not compared with the plan" is thin in its second sentence and "marked later" in the third. Strike it from the third.

## Seam and class notes

- Section 8 against the rest: item 1 agrees with step 5 and D item 3; item 2 with F-S1-1 and S1 item 7; item 3 with section 7; item 4 with F-S1-3, F-S1-4, S2 fork 2, PF-2 and D-F1.
- Rulings beyond the asked text: the free debt and `done` "do not apply to a story" (R1) and S1 item 10 only spell out B4 and B2.
- Step 2 needs nothing of N2: the groups test holds with live rows. A stub that writes an empty marker in one group and rows in the other passes only after step 3 (`liveSet`), so S1-4's stub should write live rows.
- The dead-end text of S2 may come later: `part_dead_end` on the branch renders for any stage.

## Spot-checks

- Step 1, schema: `knowledge_writes` occurs in `factory/` only in `record-schema.yaml` and `stages.yaml`; `empty-outcomes.yaml` has no row for it. Removing both lets `checkHomes` and `emptyRows` pass. Control: the same grep finds both places.
- Section 6 holds 0 hits for `resultGap`, `trace.go`, `check.go`, `exit_check`; controls in the same count: `R1` 20, `walkFree` 1.
- `SectionForm`: 0 hits on the branch under `factory/`; the drafts' grep finds it in S1-5.
- FACTORY.md, exit of stage 6: a result or a reason per obligation, and each late requirement confirmed or marked. S2.10 and S2.11 belong to N6, a later node: section 8's claim holds for these two.
- The fix diff equals `git diff 36d4ac56 a50d8f2b` of the file.

Not checked: nothing was built or run; the size of the added code.

## Trail

- Read whole: the fix diff, the first review, the seams file, the drafts S1 and S2.
- By grep and line ranges: the drafts P (section 6, P6), C, D (sections 11 and 14); the frame's Success and spine 4; BOOT's provisions; FACTORY.md section 3; W-789CWD and D-92CWD in `forge/owner-words.yaml`. RULES.md was not opened.
- By `git show origin/w/story-flow:factory/...`: whole `tools/rows/schema.go`, `tools/exit_check/check.go`, `tools/record/mode.go`, `cmd/factory/exit_cli.go`, `data/{stages,empty-outcomes}.yaml`; in part `tools/free/{run,next,ask,state}.go`, `tools/exit_check/trace.go`, `cmd/factory/{verbs,project,record_cli}_test.go`, `data/{gate-rules,assignments}.yaml`.
- `git grep` on the branch: `knowledge_writes|no_knowledge`, `record\.(Init|Add|Load)\(` over tests, `SectionForm`, the function names of B2, B3 and B5.
- No test, probe or build was run.
