# Story nodes after the thin pass: decided by the Lead, until the owner's word

Cloud session bd3b7f8f (the coordinator of one track, on the Architect's model), 25.12.2026. The owner is away. Every item below is a reversible technical choice, taken by the recommended or the safest option, and can be undone by one word. For the Architect to confirm or overturn: work-list record `--for architect` (named at the end of this file).

Task: build nodes 1 to 4 that follow the thin pass of the story flow (decisions D-122CWD and D-123CWD, records L-662CWD, L-664CWD, L-665CWD) on a branch cut from `w/story-flow` with `main` merged in, as pull requests into `w/story-flow`.

## The branch and the pull requests

1. **The work branch is the session's branch, pushed as `w/story-failed-rows`.** The start hook refuses a switch of branch and a hard reset in the main checkout, and the stores are written only there. So `origin/w/story-flow` (3e4cb47a) was merged into the session branch standing at `origin/main` (b5327136): the tree equals "story-flow with main merged", the first parent is main's. The pull requests go into `w/story-flow`, never into `main`.
2. **Two topics, two pull requests.** Part T (nodes 1 to 3: the build fields, the targets with their account, a look on the page) is one spec, one builder dispatch and one code critic, since all three write `factory/data/assignments.yaml` and the story's golden file. The late answer (node 4) is its own spec, builder and critic.
3. **Commit trailers** name no model: `Co-Authored-By: Claude <noreply@anthropic.com>` and the session link. This is for the coordinator's own commits. A builder signs with the line its own host gave it, as the repository's duties line for builders says and as the branch's history does; so the builders' commits of this track carry their host's line (the code review of part T raised it as fix 4; dropped for this reason, and two such commits were already pushed).
4. **Word W-814CWD is not in `forge/owner-words.yaml`** at the heads fetched at the session's start (`words.py show W-814CWD`: no such record). The owner's words are quoted in the briefs from the session's task; the record is the Architect session's to land.

## Part T (nodes 1 to 3): forks ruled before the draft

They stand in `forge/specs/20261225-story-flow-part-T-brief.md` as T1 to T10. In short: node 1 is text only, no gate (T1); the question how the project names a build goes the road a story stage already has, with no new knowledge key (T2); the report says an unknown build once (T3); the story uses the free route's own list form, brief block and account form, never a copy (T4); `sources` writes the list, `product` and `plan` close an account (T5); what a person sees gets a look on the page by the free route's two tied pages, read from the one place (T6); no new critic, gate or stop, a check at an exit only where it is the free route's own check called for the story (T7); the sibling session's zone is not touched (T8); no node makes a stage wait for a person (T9); rulings Q51 and Q62 and stages 4 to 6 stay out (T10).

## Part T: forks the designer returned (draft `forge/specs/20261225-story-flow-part-T.md`, section 8)

| fork | taken | why, and the way back |
|---|---|---|
| F-a, where the list and the accounts live | a fenced `targets` block in the `text` of one `findings` row per stage | no schema change; the free route's exact forms and readers. Way back: a section `targets` of the record, if the repeated pass shows the weaker model failing to write JSON inside a JSON string |
| F-b, the account check at the exits | the free route's own checks are called: `targetProblems` at `sources`, `accountProblems` at `product` and `plan`. A list problem is a form problem; a missed account is a debt (changed by the plan review's fix 3) | "exactly as the free route's plan does": the free route refuses a plan with no list, and a record with no account costs one return and then stands as a `debt` row while the request goes on. So a missed list costs one return and a second miss ends the story as any gate problem does; a missed account costs one return and then a `debt` row, and no story is stopped by an account. Seams R1 kept the free route's debt away from a story for the report's exit; this debt is of the exits of stages 1 to 3 and is the same row kind, written by the same `debt` function. Way back: the same lines shown under "Seen, not owed" with no return |
| F-c, how `plan` learns that a person sees a behaviour | the planner's own judgment, by the words of the free planner's `person_sees` | no code, no second form of the list |
| F-d, the exact words of an unknown build | `build` reads `unknown: <what of its interface was tried>`, `build_from` reads `the product names no build` | D-122CWD writes the bare word `unknown`; the record refuses it (`factory/tools/record/proof.go::placeShape`, pinned by its test) and asks for what was tried. The decision's phrase stands whole in `build_from`. Way back: one condition in `placeShape` |
| F-e, a product the stage started itself from its own work folder | NOT taken: the text stays with D-122CWD's "only what the product itself answers" | the designer recommends a clause that lets such a stage name its work folder's commit. On the thin pass's stand the stage's clone and the stand's copy differ (the stand carries an uncommitted patch), so a weaker model could write its own commit as the stand's build: a false fact is worse than `unknown`. For the Architect: whether a later node adds the clause for a library or a local start |
| F-f, a target no stage looked at, in the answer | taken: one sentence in the report stage's brief names it among what was not checked | the free route names its unlooked targets at the end (`state.go::notLooked`, the row `part_unmade`); the same for a story is the one mechanism of T4. This widens T10 by one sentence |

## Part T: the plan review (`forge/specs/reviews/20261225-story-flow-part-T-plan.md`, blocker, 12 fixes)

All twelve are entered into the spec as revision r1 by the Lead; no repeat critic pass: the one change of behaviour (fix 3, above) makes the story's outcome equal to the free route's, which the brief already asked for (T4), and the code critic reads the whole. Fix 2 adds to the builder's files the free briefs' golden file and `amend-rows.txt` under `factory/tools/rows/testdata/briefs/` (slots only, no wanted text changes) and `factory/tools/free/run.go` (about 10 lines: `exitProblems`, `left`, `overGate`). None of them is in the sibling session's zone as the task names it (`factory/tools/free` is shared ground: the safety block, the change check and the free report are not touched).

## The late answer (node 4): forks ruled before the draft

They stand in `forge/specs/20261225-late-answer-brief.md` as A1 to A9: the door is `free said`, no new verb or store (A1); one row through the knowledge store's writer, verbatim, scope `project` (A2); nothing reopens and nothing handed changes (A3); the print says where it was kept (A4); no late answer is refused for want of a number (A5); the refusals stay and write nothing (A6); a second late answer is kept too (A7); the sibling session's zone is not touched (A8).

## The late answer: what the designer changed against the brief, and the forks it returned (draft `forge/specs/20261225-late-answer-spec.md`)

| item | taken | why, and the way back |
|---|---|---|
| X1, the writer | a small `knowledge.AddLate` beside `Add`, through the same inner write; its source form `late-answer:<request>` is refused from the command line and from a stage | `Add` takes no source that fits an answer given after the end |
| X2, secrets | the row's text is masked first, then the store's own check runs | the store refuses a secret, it does not mask one |
| X4, the leading agent's rule | two sentences of `common.command_text` in `factory/data/craft-pages.yaml` change | today that text sends an answer after the end to a new request, so the door would never be used |
| X5, the old append | `said --question <n>` on an ended request no longer appends to the request's folder | D-122CWD: the record does not change; one write, so no half state. Lost: `free status` of the ended request does not show the late answer; the store does |
| F-a, a question with no number | `--asked <file>` with the question's words | works for every question, also one that stood only in the report's own file or in the chat |
| F-b, where the agent learns the door | the end print, the refusal on an ended request, the two sentences of X4 | the least set that reaches an agent who never saw the question numbered |
| F-c, an offered word after the end | kept as its token with the question; it opens and undoes nothing | nothing is lost, and nothing is granted for a request that is over |
| F-d, a text over 2000 bytes | refused with a door: the same command once per part | 2000 bytes is the store's limit on one row; each part stays verbatim. Way back: a larger row for late answers |
| F-e, who gets the row whole | every planner sees its index line; a stage gets it whole when the plan names it | a raw late answer of up to 4 KB in every brief of every later request is too dear |
| plan review fix 1, the file with the question's words | no new file name: the door names `.light-factory/request.md` | the review (`forge/specs/reviews/20261225-late-answer-plan.md`, blocker) found that a new file `asked.md` holds raw words and is not ignored by git, and that the installer keeps an ignore file that exists, so projects installed earlier would never get the line. `request.md` is ignored in every installed project already, as raw words on their way in. Way back: an own file with an ignore line, plus an installer update that adds a missing line to a kept ignore file (a choice about a file the person may have edited: the Architect's or the owner's) |
| plan review fixes 2 to 10 | entered into the spec as revision r1 by the Lead; no repeat critic pass | text only, no change of architecture (COORDINATOR, Critic gate) |

## Node 5: ruling Q51 as a warning (added to the track on 25.12.2026)

The Architect's session passed node 5 by message, citing the owner's word W-818CWD and its decision D-129CWD; neither is on `origin/main` (ad75c787), and the message changed two "do not" lines of this session's task. So the node was not started on the message: the owner was asked in this chat and confirmed it ("да", 25.12.2026). Pull request 256 and its branch `w/story-flow-q51` are changed by this track on that word; ruling Q62 is not built and its record L-658EEQ is left for the Architect to close with D-129CWD.

| item | taken | why, and the way back |
|---|---|---|
| who drafts | the coordinator, as a narrow node (`forge/specs/20261225-story-flow-part-Q51w.md`), read by a plan critic | one behaviour, about 10 code lines over judging that pull request 256 built |
| what follows a stale or missing row at the report | one return, then one `debt` row per line still standing, and the story ends `done` | the road part T opens for an account (a leftover that becomes a debt); no new row kind. Seams R1 kept every debt away from a story's report: W-818CWD overrides it for this one. Way back: the lines back into the form problems |
| how the taken report names the groups | the return's line asks the step to name them among what is not proven, and each `debt` row is a `debt:` line the leading agent already passes to the person; nothing reads the answer's text | W-818CWD: the second report is taken. Way back: a check of the answer's text, which would be a refusal again |
| how the record shows the warning | the `gate_return` row of stage `report` (fired) and the `debt` rows of stage `report` (still stood when taken), in the request's rows | no new field or file |
| where it is built and merged | on this track's branch over part T with `origin/w/story-flow-q51` merged in; after nodes 1 to 4 are in `w/story-flow` the result is pushed to `w/story-flow-q51`, so pull request 256 shows Q51 as rebuilt and nothing else | keeps the diff of 256 readable |
| the plan review of node 5 (`forge/specs/reviews/20261225-story-flow-part-Q51w-plan.md`, blocker, nine fixes) | all nine entered as revision r1 by the coordinator, the review's code blocks built as written; no repeat plan critic | the fixes are the critic's own code, tried by it in a scratch copy, and the code critic reads the built whole. Three things grew past "about 10 lines": the report's branch must pass the leftovers on; one return per line also after an answer or a retry; the gate row says `went_on`, which the record's `exits` row repeats (about 45 code lines) |
| a return that meets a full ceiling | the ceiling's own stop stands (a question in live, `stopped` in comparison) | any return on either route meets the same ceiling, and its reason names the ceiling, not the line. Way back: take the report without the return when a ceiling is full (about 8 lines, a second reader of the ceilings) |
| the two points of D-129CWD marked by the Architect as its own (the taken report names the groups; the rebuilt Q51 joins the repeated pass) | built as the decision says | reversible by the owner's word; recorded on `origin/main` f5b1885c |
| the code review of part T (`forge/specs/reviews/20261225-story-flow-part-T-code.md`, fit_with_fixes, four fixes) | fixes 1 and 3 in a fix round with a re-review; fix 2 (the record's `exits` row says `stopped` after a missed account) moved into node 5 as N5-8, since node 5's `went_on` closes it; fix 4 dropped (item 3 above) | fix 2 blocks part T only if node 5 were dropped, and the owner confirmed node 5. So part T and node 5 go into `w/story-flow` together, before the package of the repeated pass is built |

## After part T was accepted (25.12.2026, evening)

| item | taken | why, and the way back |
|---|---|---|
| two red tests of `factory/cmd/factory` found after part T's merge (`TestRecordCLI`, `TestBriefCommandsParse`) | a builder fix of the two walks (t-11090JOR, test rows only), accepted by the witness run with no critic | the dispatcher's miss: part T's narrow test target left that package out; found by the local `go_checks.py crap` run before any push, so CI never saw it; journaled as `defect_found` on t-11082JOR. From then on the CI-only Go checks (`cognitive`, `errcheck`, `dead`, `crap`) are run locally before a push of factory code |
| pull request 280 | closed by the host as merged when pull request 285 was merged (both stood on the head 0cf6e5ef); its text says so; nodes 1 to 3 come in pull request 290 from the same branch | two requests on one head: the host's rule, not a choice. Nothing but 285's content came in through 280 |
| `origin/main` merged into the track's branch before node 5's review (f7add755) | merged early, not only at the end | node 5's comments cite W-818CWD and D-129CWD, which stand on main only, and `words.py check` is red without them; the merge had no conflict and changes no file under `factory/` |
| the seam with pull request 283 (one home for the build rule, the story under the same change check, the safety block in the story's briefs) | built by this track after 283 is on main, as its last node, with a critic on the seam | D-131CWD (a decision of the Architect, until the owner's word, resting on W-789CWD, W-790CWD, W-821CWD) lifts the task's line "do not touch the change check" for the story's joining it, and only for that. The owner was asked in this session's chat (`ask_owner` slug `seam-with-pr283`) and is away (W-821CWD). Way back: the seam is its own pull request into `w/story-flow`; reverting it leaves nodes 1 to 5 whole |

## The seam with pull request 283 (part S, by D-131CWD)

| item | taken | why, and the way back |
|---|---|---|
| who drafts | a designer (`forge/specs/20261225-story-flow-part-S.md`), on the coordinator's brief; a plan critic reads it | four items over several files, and the change check takes a more consequential role |
| where a story names its own outputs | from its record: the paths its live rows of cases, tests, bugs, evidence and runs name, and the report's file of `save.json`; no block, no new field | the brief's first preference, measured by the designer in `record-schema.yaml`. Way back: a named block in a `findings` row |
| F1, the report and `part_build` | the report gets none | D-131CWD: "the story's stages that meet the product". Way back: render it there too, about 1,050 characters |
| F2, evidence outside the work root | a result, not asked about | D-131CWD names evidence. Way back: only below the work root |
| F3, product code named in `tests.files` | against the draft: the brief says "never product code", so such an edit is asked about | the free plan's `outputs` says the same; one clause. Way back: drop the clause |
| F4, a document no row names | asked about once | no second place that names outputs |
| F5, the word "plan" in the change question | one slot of one word (`plan` or `record`), the free route's bytes equal | a story has no plan that names outputs |
| the merge of main with 283 | made by the coordinator by the draft's table (commit 2a032cb8); five story tests red on it, fixed by the seam's builder | the reds are the foretold class: the safety block in every story brief, the no-git debt at the last exit |
| F2 ruled again after the plan review (B1) | evidence inside the request's folder is never asked about; a copy of evidence outside it is asked about once | the first ruling passed any file an `evidence` row names, a product file among them. Way back: the first ruling |
| the plan review (blocker, cause recon, four fixes B1 to B4 with texts, N1 to N3) | all entered as revision r1 by the coordinator (spec section 13); no repeat plan critic | the fixes are the critic's own texts, played in a scratch copy |
| `run.go::gate` over the complexity bound after the merge | the coordinator wrote the helper `beforeRow` on the builder's branch (the builder's own text, outside its owns); read by the code critic as part of the reviewed head | the merge was the coordinator's, so was its defect; no behaviour changes |
| the code review (blocker, cause spec, F1 to F3) | a fix round by the builder and a re-review (`-code-r2.md`, fit); entered as revision r2 (spec section 14) | F1: revision r1 gave B4's words to the brief of `tests` alone, the brief of `reds` orders the same row |
| `origin/main` moved again before the pull request (5b78f093, the CI speed work) | merged once more, so `w/story-flow` holds main as of that commit | no factory code in it but one test file |

## The end of the track

| item | taken | why, and the way back |
|---|---|---|
| the pull requests into `w/story-flow` | 285 (node 4), 290 (nodes 1 to 3), 256 (node 5, its own branch moved forward by a fast-forward push, 4d33942c..ff378268), 293 (the seam, with main) | 280 was closed by the host as merged with 285 (the same head); its text says so |
| the seam of the late answer with the safety block | left open as L-669JOR for the safety track | another node's zone (`part_safety`'s text); the sentence to add is in the late answer's code review |
| a message to the Architect's session | not sent: the host asks for the owner's trust card for this session, and the owner is away | the Architect reads the state from the pull requests and the work-list record |
| builders' commits | carry the attribution lines their own session's host gave them | the dispatch's duty line; the coordinator's own commits carry no model name |
