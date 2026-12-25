# Review of the story flow's seams file (t-10989CWD)

Plan gate on `forge/specs/20261224-story-flow-seams.md` at 36d4ac56. Code read at `origin/w/story-flow` ea908674. Nothing here is a decision: the replacement wording is a proposal, the ruling is the Architect's.

## Verdicts

seams file: blocker -- eight blocking findings (B1 to B8); most follow from R1's "0 lines of code" and from build step 1
failure_class: spec
1 completeness: fit_with_fixes -- every fork is ruled; five request lines have no answer (N1), two are answered and contradicted (B4, B7)
2a R1, T4 on `report`: blocker -- the predicate runs, what stands around it does not (B1 to B4)
2b R4, step in flight: fit_with_fixes -- the state exists and holds in an answer turn and after a cut (N2)
2c R6 and section 4, functions: blocker -- the named functions exist; two that N2 must change are not named (B5)
2d R10, paths: fit_with_fixes -- N3
2e build order: blocker -- step 1 cannot pass its tests (B6)
3 owner's words and provisions: blocker -- B8; N4; the other named risks hold
4 writers: blocker -- files with no writer (B2); no file has two writers in one step
5 lists of section 6: blocker -- the changes of B1 to B7 stand in no list
6 cost: fit_with_fixes -- the sum is right within rounding, the later part is short (N5)
one road: fit -- R1, R3 and R7 lead a story by the free request's code; no project or language value enters
factory node: fit -- the drafts carry `project differs:`, `free agent:` and the harness answer; no ruling removes one
otherwise: fit_with_fixes -- tried: a third group (all led), an unknown `ended` word (kept), a check with no group (`all`), a failed gate at `report` (no single answer, B4), a dead end in one group (B7)
VARIETY: fit -- no ruling blocks on an unknown project value
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the step in flight already has a reader, `free/state.go::inFlight` (N2)
CODE QUALITY: n/a -- a plan
Tests: n/a -- a plan; the tests it breaks are in B1 and B6
class completeness: walked for R1 -- table reader, walk test, gate, leftovers, open list, saver, journal end, end print, status; for R6 -- write, reload, stale, leaves; for the build order -- schema, stages, fixtures, readers
probe: none -- a plan gate, no new behaviour

## Findings, blocking

**B1. The shipped reader refuses the row R1 describes.** R1: "The stage requires nothing in the record." `rows.go::Leaves.addTo` returns "missing required or optional leaves" when `required` is empty, and `record/contract.go::loadContract` reads through it, so every `factory record` call would fail. `exit_check/check.go::Check` also reads an empty list as "Cannot resolve the stage". And `rows/walk_check_test.go::walkFree` refuses R1 by name: "free-form rule %s is bound on a story stage" and "exit %s is bound in both tables".
Add to R1: "This is not free of code: S1-1 lets the last stage of a route have an empty `required`, and changes `walkFree` so that a story's last stage may share a free form." Add both to S1's list, item 1.

**B2. "The same saver of knowledge ... 0 lines of code" is false, and its files have no writer.**
- `save.go::save` calls `ran`, which reads `r.plan.Route`; `planFacts` and `pathLine` read `r.plan` too. A story has no plan, so this is a nil dereference. `gather` and `ran` walk the free table.
- The same saver closes the request in the journal (`journal.PathEnd`). S1-4's end writes only `done`: the story's knowledge is never saved and its request stays open. D-1's thin test ("its `knowledge` rows reach the store") cannot pass.
- `gates.go::wordProblems` demands a `verdict` only when `plan.json` has `tests_product: true`. A story without a verdict passes T4 in silence, and the thin pass scores the verdict (row 4).
- `state.go` (`stepLine`, `stageLabel`, `gateFinds`) looks stages up in the free table; `gateFinds` errors on a story's stage.

Replace "and 0 lines of code" in R1 by: "The gate function is reused as it is. S1-4 also gives the story its end: the savers run from `save.json` alone with no plan (`save.go`), the path line and the journal's end are written, and `status` finds a story's stages (`state.go`). S2 makes the missing `verdict` a problem for a story (`gates.go::wordProblems`)." Section 4 gains `save.go`, `state.go`, `brief.go` (S1-4), `gates.go` (S2, N1), `cmd/factory/main.go` and `verbs_test.go` (S1; the idle allow rows for `record` and `exit_check` must go once a text names the verbs). The S1 estimate rises.

**B3. R3's one gate function reaches plan-only helpers nobody owns.** `gate` calls `giveBack`, then `sendBack`, then `lastPage(k)`, which reads `r.plan.Checks[k-1]`: a return in group 1 of `tests` dereferences a nil plan. `sendBack` and `answerTurn` build the free brief (`run.go::brief`, `slots`), while a story's brief is S1's `story_brief.go`. `openList` calls `lastOnRoute`, which answers no without a plan, so in live mode a story's open questions are never asked at the end. `reopened` and `listPart` compare with the free table's last stage, so D-1's "a story uses it unchanged" fails for late answers. S1's own list of helpers names none of `gate`, `problems`, `predicate`, `left`, `openList`, `lastPage`, `brief`, `listPart`.
Add to R3: "S1-4 also takes over `brief`, `lastPage`, `openList`/`lastOnRoute`, `listPart` and `reopened` for a story: one brief maker chosen by the leader's stage, no read of the plan, the last stage taken from the table being led. S2's N4 adds its replies to that one maker, for both roads."

**B4. What a failed T4 does at `report` is said in two ways.** `run.go::left` writes a debt for every form but the plan's, and the request then ends `done`. S2's N1 makes only its own story problems a dead end; D-1's test wants "a dead end, never closed". Input: a story returned once and still with no `save.json`. Result today: `done` with no report.
Add to R1: "A problem T4 still finds after the return is a dead end for a story (live: the question; comparison and night: `stopped`, named), as at its other stages." Add it to S2's list, item 1.

**B5. Rows written by `AddTool` are refused at the next load.** `record/history.go::checkItem` demands `By == localAuthor` and `ObtainedBy == "agent_word"`, and refuses any group; `fields.go::writerDoor` refuses a `writer: tool` row, and `body` calls it on load as well as on write. So one `questions` row makes the whole record unreadable. `body` also refuses a section the stage does not leave, and S1-1 takes `exits` out of every stage's leaves, so no `exits` row can be written.
In section 4, N2's cell becomes: "`edit.go::AddTool`, `fields.go::writerDoor` and `body`, `history.go::checkItem` (a tool's author and provenance) and `liveSet`". Add to R6: "`questions` and `exits` are admitted at every stage of the route, whatever its leaves say." Add to S1-2: `checkItem` admits a group.

**B6. Build step 1 cannot pass its own tests, and step 2 lacks a brief.**
- Schema without `knowledge_writes` while `stages.yaml` (step 2) still lists it at `product`: `schema.go::checkHomes` answers "missing section knowledge_writes", and the package does not load.
- `results.status` becomes `result` in step 1; `trace.go::resultGap` reads `status` until P2 in step 4, so every result carries a false finding in between.
- `exit_check/check.go` accepts only `record/1`, and its tests call `record.Init` with the old arguments: they do not compile after S1-2.
- R4's command reads a `stage_start` row and its group, and only S1-3 and S1-4 (step 2) write those.
- S1-4's test of six briefs needs `story_brief.go`, which is step 4.

Replace steps 1 and 2 by: "1. S1-2 with S1-6: the record in the request's folder, the library with explicit arguments, the schema, the leaves of `stages.yaml` that name a removed section, `resultGap`'s one word, the schema word in `exit_check/check.go`, and all fixtures of `record` and `exit_check`. The verbs keep explicit stage and group until step 2. 2. S1-1, S1-3, S1-4 with N1, N3, the verbs by R4, `exit check`, and `story_brief.go` with `part_story`, as one change." Step 4 keeps the parts' lines. Name the fixtures' writer per step: S1, C1 and P2 all edit `record_test.go`.

**B7. A dead end in one group: S1 and S2 contradict each other in thin nodes.** S2's N1: "At `tests` a dead end holds its own group; the others are handed first." S1-4: group two only after group one's gate row; and after `dead_end` or `stopped` the leader hands nothing (`next.go::agentLed`, `errStop`). R4 allows one step in flight.
Add to R3: "In the thin pass a dead end in a group stops the request there and names the groups not led; the others are handed first only with N12." Strike the edge from N1 in S2's list.

**B8. R1 moves checks FACTORY.md puts at the exit of stage 6, and the owner's list does not say so.** FACTORY.md section 3, exit of stage 6: every requirement has a result or a reason, every late requirement is confirmed or marked. BOOT, provision 4: a gate checks the record at stage exit. After R1 the last gate reads no record; a requirement she refuses after `reds` can stand in the report with no gate to see it. A1 can amend the frame, not her provision. Provision 3 holds: no later stage reads `save.json`.
Add to section 8, item 4: "the last gate of a story checks the report's file and not the record; the record is checked for the last time after the reds (R1)."

## Findings, not blocking, to fix in the same round

**N1. Digest lines with no answer.**
- D to C and S1: rows with `origin: existing` must reach `save.json::existing` (W-649LOQ). Add to D's list, item 1, as thin: C1 writes them in the thin pass. "The change not compared with the plan" is thin too, since N3 is.
- D to S1: the default file of a due document in the briefs (later). Add to S1's list.
- P to S2: the timeout question with `holds` naming the checks. P.2 reads it and `free ask` cannot write it. Add to S2's N10.
- P to S1: P6 says "no change"; R9 has P add `stops_waived` with N10. Add to P's list.
- S2 to S1: R11 names a writer only for the `--bug` and dead-end lines. Add: "the texts of the critic, the fix round, `stop_question` and the late question are S2's."

**N2. R4.** Name the reader: "`free/state.go::inFlight`, refused where `askingStage` refuses". After `resume --choice stop` on a running step no gate row follows, so R4's wording alone would let a stopped request still take rows.

**N3. R10.**
- `checkPath` today cuts `stories/<id>/` and reads through the store, whose root is the work folder. A project-relative path must be converted for `attachDigest` and `Store.Digest`: add this to S1-2 and P2.
- Keep `availablePath`: without it a `cases.path` may name `record.yaml`, whose digest changes at every write.
- `sources.path` is also of type `path` and is missing from the list.

**N4. D-F1 narrows the frame.** The frame's Success sends every bug-or-not question to her verbatim; D-F1 (a) sends her recorded word first. Name it in section 1, or in section 8, item 4.

**N5. Section 7.** By the drafts' figures: 2860 to 3070 s, 8.0 to 8.7 USD, so 7.0 to 7.5 times in time and 7.3 to 7.9 in price: write "seven to eight times". S2's 150 s is counted only in the upper bound. Nothing is counted twice; D's report is rightly inside the six steps. The later part leaves out the case author per group (460 s, 1.3 USD), a fix round (250 s, 0.7), the second return, case returns (500 s, 1.4), the deep look and D's documents.

**N6. R8 against R1.** C.4 and P.1 to P.4 stand at "every stage", but `report` has the single gate T4 and no row family. Write "every stage with a G gate".

**N7. R1.** "It may add `bugs` and `findings`" reads as the whole list; S2's N11 writes a late requirement at `report`. Write "also `bugs`; its other optional leaves stay, except `delivery` rows in the thin pass".

**N8. R6.** `results` has no `writer: tool` on the branch; only `runs` and `evidence` lose it. P's list, item 1, says "three sections".

**N9. R11.** S1-5's own sentences on the developer's change, results and reds repeat the lines of C2 and P3. Add to S1's list: "where a part's line says the same, S1's sentence goes".

## Seam and class notes

- Provision 5: the thin pass without critics is as FACTORY.md section 3 and A27 describe it. F-S1-3 departs from sections 3 and 11 (two groups at once) and is on her list. R7 fits section 7: the text goes through the free saver, once B2 is fixed.
- A run over the ceiling: BOOT forbids accepting a change over five times, not measuring one; it is on her list (item 3). Holds.
- Collisions 1 to 17 are each ruled; collision 17's files are all in the table. The missing ones are those of B2 and B5.

## Spot-checks

- `gateSave` reads `save.json` only: no plan, no `work.json`, no stage id. Its neighbour `wordProblems` reads `plan.json` for one thing (B2).
- An answer turn and a cut step each write a new `stage_start` with the stage and group (`answerTurn`, `handCut`, `hand`), so R4 holds there.
- Present where the table says: `attachDigest`, `checkDigest`, `fileShape` (files.go); `checkContent`, `checkPath` (fields.go); `liveSet`, `primaryRef` (history.go); `Add` (edit.go).
- Digest of the drafts: the five drafts were read whole and its lines on them held where a ruling touches them.

Not checked: nothing was built or run; that FACTORY.md's words quote the owner exactly; the size of the code B2 and B3 add; whether release 1.2.0's basis run and LOCAL-1 are the same task.

## Trail

- Read whole: the seams file, the frame, the digest, the drafts S1, S2, P, C, D, BOOT.md, FACTORY.md, RULES.md.
- By `git show origin/w/story-flow:factory/...`: whole `tools/free/{run,save}.go`, `tools/record/{fields,edit,history,files,storage,story,contract}.go`, `tools/exit_check/{check,trace}.go`, `tools/rows/schema.go`, `tools/pages_check/due.go`, `tools/paths/paths.go`, `cmd/factory/{record_cli,exit_cli}.go`, `data/{gate-rules,free-stages,stages,record-schema,empty-outcomes}.yaml`; in part `tools/free/{gates,next,ask,state}.go`, `tools/rows/rows.go`, `tools/rows/walk_check_test.go`, `cmd/factory/verbs_test.go`, `exit_check/check_test.go`.
- `git grep` for `r\.table\[len|r\.plan\b|openList|openEntries|plan\.json|work\.json` over `tools/free` without tests: hits in ask, brief, feed, gates, next, run, save and state, the carrier of B2 and B3.
- No test, probe or build was run.
