# Review: a planned depth reaches a second tester and the report (L-768MOB, t-11833MOB)

Reviewed: e90aa6cd4 over 7bfca5b9d. Brief lines are those of `factory/data/assignments.yaml` (AS).

commit e90aa6cd4: blocker -- in a story, a look of a type nobody made now turns a functional requirement from "holds" to "not proven" and weakens the verdict (F1, F2); W-1021MOB forbids it
failure_class: capability

## Findings

**F1. Blocks. AS:403, story tester.** "When a part of what a check asks for was not made (a step, a place, a state, a value, a look of a non-functional type), the rest does not carry it: that part is an expected result of its own, `not run` with why."
- Case, from the record of `ao3-story-depth-2`: CHK-29 (compatibility, a manual check) has `proves` REQ-124 and REQ-86; CHK-30 (performance, a quick look) proves REQ-139 and REQ-5. Rotation is not made, so a third expected result is added under CHK-29. `record/fields.go` (tied) makes each expected result name a requirement of its check. `record/trace.go` (`word`) gives "not proven" as soon as one result has a reason and none is failed with a bug or blocked. REQ-86, which says nothing of rotation, falls from "holds" to "not proven".
- It also covers every functional check: new work in the functional part.
- Fix, in place of the sentence: "A step, a case or a look that a check asks for a non-functional type and that you did not make is not carried by the rest. Where the words of a requirement ask for it, it is an expected result of its own, `not run` with why. Where they do not, take it out of the expected result it was part of, before you write the result, and name it in a `findings` row that begins `Look not made:`, with the type, the look and why; the requirement keeps the result of what was made."
- Its readers: AS:414, question 4, "a `none`, a `not run`:" becomes "a `none`, a `not run`, a row that begins `Look not made:`:". AS:419 is F3.

**F2. Blocks. `craft/report.md:43-46`, the delivery word.** The new line 36 puts every unmade look into the report, but no line says what it does to the word.
- Case: all functional targets are clean, the quick look at performance was not made. One tester reads line 44 ("a main part ... not checked, whole or in part") and writes "ready once you finish". Another reads line 43 ("something that could make the word another one and that none of these four lines ... speaks of") and writes "not decided". The page promises one word for one record.
- Fix, line 46, after "each ordinary part not checked,": "a look of a non-functional type that nobody made, on a main part too, unless the request asks for that type or a requirement's words ask for that look,".
- With it a request for a type alone still gets "once you finish". Whether an unmade look may move the word is the Lead's decision; the page must say one or the other.

**F3. Fix before merge. AS:419, story report.** "the looks made are read from the results of their checks, never from the plan."
- Case 1: the second tester rotates the device and finds it clean. That is a `findings` row, never a result, so the report says "rotation not done" beside a file that shows it.
- Case 2: the plan left a look out with why. It stands only in the `assumptions` row, so a report that reads results alone is silent on it.
- Fix: "The non-functional types are those of the `assumptions` row that begins `Non-functional types:`, which also names the looks left out, with why. A look counts as made only by a result or a finding with its file, a checker's too, never by the plan. Not made are the looks left out there, those `not run`, and those of the rows that begin `Look not made:`."

**F4. Fix before merge. AS:398, 17, 22: a depth includes the lighter ones.** "Open that page ... at the part on the planned depth".
- Case: compatibility at "written test cases". That part of `compatibility.md` gives the form of cases; rotation stands under "A manual check", 320 pixels and the second engine under "A quick look". A second reader who opens the named part passes a plan with no rotation. Choice (b) rests on this line alone. Of the type pages only `performance.md:20` says that depths include each other; `check-selection.md:68` does, but the executor and the free second tester are not handed it.
- Fix AS:398: "Open that page (`%(task)s/pages/<page id>.md`) at the parts on the planned depth and on the lighter ones, which it includes: each look they ask for is in a check or named in that row as left out, with why."
- Fix AS:17, which also says "is both" unclearly and leaves open what happens to a look the plan left out: "Each look the plan gives a non-functional type, and each look its page asks for at the planned depth or a lighter one, stands in `done` with its file or in `not_done` with why (the plan's why, when the plan left it out); a type done in part stands in both lists, never in `done` alone."
- Fix AS:22: with F5.

**F5. Fix before merge. AS:22, free second tester.** "make the looks of the depth that `%(task)s/plan.json` gives the type, and no deeper ones."
- It contradicts the type pages ("A requirement about compatibility that the story states is checked like any other requirement, however deep the look") and `check-selection.md:73`.
- Case: performance at a quick look, and the story states "the list opens within 2 seconds with 1000 items". The executor only walked it. The second tester sees that no measurement was made and is forbidden to make it.
- Fix: "For the page of a non-functional type, make the looks of the depth that `%(task)s/plan.json` gives the type and of the lighter depths, and no deeper ones, but for what a requirement asks."

**F6. Fix before merge. AS:7, planner: two rules for one page.** New: "among the pages of one checker group, beyond the number of pages named below". Kept: "a page that fits neither group by meaning is left out, never packed in to fill a place".
- Case: groups "product" and "tests", and the security page fits neither. The planner obeys the later sentence, the gate refuses the plan, and a planning turn is paid. With six types nothing says how to share them out.
- Fix, in place of "and, when `tests_product` is true, among ... a plan without it there fails.": "and among the pages of one checker group, the nearer by meaning, beyond the number of pages named below; several such pages are shared out between the groups. There a second tester finds what of the depth was left undone; a plan without it there fails."
- Fix, the kept sentence: "a page that fits neither group by meaning is left out, never packed in to fill a place, but for the page of a non-functional type, which always has its group;".

**F7. Fix before merge. `craft/report.md:99` against line 36.** "A section with nothing in it says so in one line ... and is never dropped", while line 36 says "Where the plan names no types, this part is left out."
- Case: a plan with no type gives the empty part the dispatch rules out.
- Fix, line 99: after "is never dropped" add ", but for Non-functional types when the plan names none".

**F8. Fix before merge. `craft/report.md:131` and `:158`, the sample breaks its own rule.** Line 36: "What was not done stands among what was not checked too". The sample's "Not checked, and left with you" has only the reminder email. The unmade case is also impossible in the sample's story: the only email is a reminder that must not come after a cancel, so no email's text tells of the cancel.
- Fix, last cell of line 131: "the admin list by screen reader: the admin machine has none; an admin who uses one may not hear that a booking is cancelled".
- Fix, new item after line 158: "2. The admin list by screen reader (accessibility): the admin machine has none. If it fails, an admin who uses one does not hear that a booking is cancelled. To check: cancel a booking and open the list with a screen reader on. Answer wanted: check it / another machine / accept the risk."

**F9. Fix before merge, small. `free/gates.go:378`.** "checks (1)-(17) and (19)-(28)" is false now: write "(19)-(29)".

## The card's losses

| Loss | Meets a reader who would name it? |
|---|---|
| Request: performance not measured; no other screen size | yes. In that run's `plan.json` the actions name performance, compatibility, accessibility and security, and the checkers held accessibility alone: by reading, the gate refuses this plan for the other three |
| Request: 6 of 11 accessibility cases with no evidence | yes: executor's rule, the page's checker, report line 36 |
| Request: report silent | yes: AS:27 and report line 36 |
| Story: no rotation, the plan never named it | only after F4 |
| Story: one accessibility case | yes: that page's part on written cases asks one per criterion, and the second reader opens it |
| Story: a step left undone counted as checked | yes, at the price of F1 |
| Story: report silent | in part, F3 |

## Choices and edges

- (a) plan gate: sound; the refusal names its door.
- (b) second reader instead of a page for the second tester: acceptable with F4. A look lost after the plan is caught by the critic's reading only.
- (c) one home in `report.md`: kept.
- A type alone: holds. A type with no page: the gate asks nothing, and the plan sentence and report line 36 still name it. No type: F7. A quick look: no deeper look asked. Six types: two checkers, no page with both (check 14); no page count refuses it; F6 for the sharing. Functional part: F1, F2.

## Standing questions

- Fit to the spec (Q1): blocker -- F1, F2.
- Silent points (Q2): fit_with_fixes -- F2, F5.
- Seams (Q3): fit -- additive.
- class completeness: every writer and reader of a check's result walked (planner, executor, free second tester, free final; story planner, second reader, tester, second tester, critic, report); gaps F1, F3, F4, F5.
- Tests (Q5): fit -- both mutants killed. The builder's check would have shown the gate's effect failing: without it two rows get an empty list. The brief texts are shown by a live run only. No duplicate row; 19 test lines.
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- F6, F7; code: `checkerHolds` was extracted and reused; second reader of `TypePages`: none found beyond `typePages` and `typeProblems` (grep `typePages|TypePages` over `factory/tools`).
- CODE QUALITY (Q7): fit_with_fixes -- F9; functions short, nesting 2.
- Hygiene (Q8): fit -- all seven files LF, as `eol=lf` asks.
- Ratchets (Q9): no CI run was attached; not judged.
- Architecture (Q10): fit -- invariants named in words, without AR ids.
- VARIETY: fit -- an unknown type passes the gate and is named by the plan and report.
- Judgment in code (Q11): fit -- presence of a page only.
- One road (Q12): fit -- the type list is data; no project or language named.
- Factory node: fit -- `project differs`, `free agent`, `harness` stand in the commit.
- otherwise: a depth in the project's own words: no part of a page bears its name; `check-selection.md:71` has it followed as worded, and the looks the plan lists carry it. A type of the project's own: kept by name.
- docs: fit -- `free-request.md` matches the code.

Requests to the builder: the `staticcheck` tail and the pull request's CI run.

replacement texts: F1-F9 re-read; not re-read: none. They are untested on a live run. F1 traced on CHK-29: rotation unmade (REQ-86 keeps "holds", the finding reaches critic and report); a step asked by the words of REQ-135 (still `not run`).

## Trail

- Read: the given files, the diff, AS briefs of every role above (392 and 398 in part), `run.go`, `brief.go`, `record/trace.go`, `record/fields.go` at the cited places, the type pages' depth parts, plans r-abf7dbac and r-a9319b90, checks of r-fbf57226.
- Probe (`mutate_once.py --root`, TestCheckPlan; `git status --porcelain` empty before and after; control green both times):
  - `!checkerHolds(p, pg)` to `checkerHolds(p, pg)`: `outcome: killed`, three rows of (29) red.
  - `&& p.TestsProduct` dropped: `outcome: killed`, row "29 the product not tested" red.
- `go test ./tools/rows/`: `-count=1`: `ok factory/tools/rows 2.400s`.
