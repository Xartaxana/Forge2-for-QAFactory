# Review t-11688EZU: node N2, the merge, the docs page, the ao3 depth kit (24fb3b92 against origin/main 3b86647e)

check-selection rule, free request: fit -- the planner gets the answer rows whole and an index of the rest; the plan has actions, `knowledge`, `scope`
check-selection rule, story steps: blocker -- the rule names a plan action that a story has not, and a new depth said in a story has no key row (F1, F2, F3)
merge resolutions: fit -- both sides kept in `assignments.yaml`, `knowledge-keys.yaml`, `golden.json`; E6 (a) stands word for word on the page
factory/docs/knowledge.md: fit_with_fixes -- true for a free request, true for a story once F1 and F2 are in
depth-runbook.md: blocker -- step 2 stops a valid run (F4); step 9 gives the judge a false and unblinded copy (F5, F6); equal conditions are never checked (F7)
the two depth cards: fit -- they differ from their originals only in package, store and name
overall: blocker, failure_class: spec (texts of 25.12 against the story flow of 30.12). Seven findings block, two are fixed before merge.

## Findings

**F1. blocks. In a story the types have no place, and the person does not see them.** `factory/craft/check-selection.md`, Non-functional types, first bullet: "in the text of the plan's action that chooses the checks". A story's plan has no actions, only record rows. If the planner picks `findings` (the likely place), the stop of `story_plan_check` does not show it: its `stop` in `free-stages.yaml` is requirements, checks, assumptions, added_pages, delivery. If it picks `assumptions`, the tester does not load it. Then step 8 of the depth runbook reads "missing" after a paid run although the planner obeyed.
Fix, two texts.
(a) check-selection, OLD `chooses the checks: whoever executes the plan reads it there.` NEW:

    chooses the checks, or in the place your brief names for it: whoever executes the plan reads it there.

(b) `factory/data/assignments.yaml`, performer `story_plan`, after `7. ... a page is paid for on every turn.\n`:

    8. The non-functional types your page on choosing checks has you name stand in one `assumptions` row that begins `Non-functional types:`, since the person sees that section at the stop: each type with its depth and where the depth comes from (their answer, the project's own rule and its place, or by default), and those this story does not touch, with why. Its `why` says that a word of theirs changes a depth. The tester does not load that row, so `what` of each check of such a type names the type and its depth. A requirement in a type put aside, when the request does not ask for the type, gets `not_checked` (it waits for their answer) and an `Open question:` row, which the second reader asks. The knowledge above holds the rows of their answers for the whole project only: `factory knowledge list` prints every row, those of a stand or an area too.\n

The Lead may choose another carrier; it must be shown at the stop and reach the tester.

**F2. blocks. A new depth said in a story is kept beside the old one.** Last bullet of the rule: "their answer becomes a new `depth.<type>` row that replaces the old one". Earlier story steps write no knowledge; the last one, `story_report`, is offered text rows and the `stops` key only. Input: "from now on accessibility by autotests" at the plan stop. Result: a text row, while `depth.accessibility = written test cases` stays live; later requests get both. Section 4 of the depth spec listed this twin as a check to make.
Fix: `assignments.yaml`, performer `story_report`, before "`questions_open`: at most 10," (quotes escaped as in the row):

    When an answer of this request says, for more than this story, how deep a non-functional type is checked or that it is not checked, write a row {"key": "depth.<type>", "value": "<the depth, or not checked in this project>", "source": "answer:%(task_id)s/<n>", "scope": "<project, stand:<name> or area:<name>>"}: it takes the place of the row with that key and scope; a depth for this story only is no row.

**F3. blocks. The rule needs rows a story step is not handed, and does not say so.** `flow.go` (storyPlan, flowSlots) gives each story step a plan with no `Knowledge` and no `Scope`, so `knowledge.Selected` hands over only project rows that cite an answer. Not handed: a statement "not checked" shown at onboarding, a found practice (both `found:` rows), a row of an area or a stand. The pointer's `knowledge.md` holds project rows only. Result: a type the project put aside is planned as "a quick look, by default", and an area's own depth loses. The six type pages carry the warning; this page does not. "Name its row in the plan so that it is handed on" also has no field in a story.
Fix: second bullet, OLD `A rule or practice you found is a fact row; name its row in the plan so that it is handed on.` NEW:

    A rule or practice you found is a fact row; where the plan lists the knowledge rows it rests on, name it there so that it is handed on. The rows handed to you may be a part of the project's knowledge: look in the whole of it, the rows of a stand or an area too, before you call a statement your own find or a depth "by default".

**F4. blocks. The list of expected files is short by one.** `depth-runbook.md`, step 2. The diff of `factory` also holds `docs/knowledge.md` (commit 24fb3b92): 12 files, the runbook names 11 and says of any other "the comparison does not hold". The operator stops, or pays for `main`'s arm again. The kit itself is not compared either, and exit 1 has no reading.
Fix, in place of the paragraph "Expected files, no other ...":

       Exit 1 of `merge-base`: the pass's package is newer than the branch's merge; no run, the branch takes `$base` in first.
       Expected files, no other, 12: eight pages of `factory/craft` (`onboarding`, `check-selection`, the six type pages),
       `data/assignments.yaml`, `data/knowledge-keys.yaml`, `docs/knowledge.md`, `tools/rows/testdata/briefs/golden.json`. Another file:
       the comparison does not hold; the branch is made again from `$base`, or `main`'s arm is run again on the newer commit (its price
       asked first). Then `git diff --stat $base origin/claude/tender-brown-izhd57 -- measure/ao3-wrapper measure/tools/arm.py measure/seeded/arms.yaml`:
       only `depth-runbook.md`, `card-story-depth.yaml`, `onboard/card-depth.yaml`, `outcomes.py`. Another file: the Architect is told.

**F5. blocks. The judge gets "none" for the questions of `ao3-story-1`, and none of its test results, with no error.** Step 9: "If it needs a file the pass keeps in its own `$res`, copy that file". `outcomes.py` does not say what it needs: `questions()` writes `none` when no line has that run, `copy_results()` returns 0. Measured on a `questions.md` holding only the depth run: `none`, `0`. Cards 6 and 7 are credited from `questions-asked.md`, so `main`'s arm loses credit it earned. The same missing files leave the reply writer of step 7 with an empty `$res/questions.md`, so the same question may get other words. The worktree does not hold the pass's folder; no step says where it is.
Fix, a new paragraph at the end of step 3:

       The pass's own files are in the checkout it ran from, not in this worktree. In every window after "Once":

           $root = 'C:/QAFactory/forge2-repo'; $pass = "$root/measure/runs/<the pass's folder>"; $main = 'ao3-story-1'   # 'ao3-story-2' if the first was void

       Once, before the onboarding: `Copy-Item "$pass/questions.md" $res -Force; Copy-Item "$pass/answers", "$pass/tests-$main" $res -Recurse -Force`.
       The replies of the first onboarding are `$root/$m/onboard/answers/reply-<n>.md`. New lines and replies are added after the copied ones.
       Wherever this file says `ao3-story-1`, read `$main`.

And in step 9, in place of "Then `outcomes.py ...` ... say so.":

       Then, letters by a throw, into an empty folder outside the repository:

           python -B $m/outcomes.py --res $res <judge folder> a=$r/<run>/free+factory b=$r/<run>/free+factory

       over `$main` and `ao3-story-depth-1`. Before the judge's dispatch: neither line prints `0 results` for a story that has tests, and
       `questions-asked.md` says `none` only for a run with no product question in `$res/questions.md`. Rows 9 and 10 of `$main` are read
       from `cost.txt` and `trace-$main.txt` of `$pass`.

**F6. blocks. The judge can read which outcome is the changed one.** `outcomes.py`, `RUNS` and `LEFT` know `ao3-(free|request|story)-<n>`. Measured: "run ao3-story-1 done" becomes "run run done"; "run ao3-story-depth-1 done" stays whole and is NOT named in the final list. A full path of the run is named, exit 1.
Fix: in both places (`RUNS`, and the first pattern of `LEFT`) OLD `ao3-(?:free|request|story)` NEW:

    ao3-(?:free|request|story)(?:-depth)?

**F7. blocks. Nothing shows that the two stories ran under equal conditions.** Step 15 of `runbook.md` is not called, and step 7 takes only steps 8 to 14. `arm.py compare` cannot serve: for two factory runs it refuses on `package`. A newer Claude Code on that computer (days lie between the runs), a changed `$m/answers`, prompt or effort would be found after the money, or never.
Fix, in step 7 after the `$run` line:

       After step 9 of `runbook.md` (`prepare`) and before `launch`; output into `$res/checks.txt`:

    $same = @'
    import json, sys
    a, b = (json.load(open(p, encoding="utf-8")) for p in sys.argv[1:])
    x, y = a["fingerprint"], b["fingerprint"]
    print("cells", sorted(k for k in {*x, *y} if x.get(k) != y.get(k)))
    print("other", [k for k in ("harness_exe_version", "harness", "mcp_config", "factory_mode") if a.get(k) != b.get(k)])
    '@
    $same | python -B - "$r/$main/free+factory/prepare.json" "$d/prepare.json"

       Expected: `cells ['knowledge', 'package']` and `other []`. Anything else: no launch, the Architect is told. Another
       `harness_exe_version`: the pass's version of Claude Code is put back and the story prepared again.
       A void run is repeated as `ao3-story-depth-2`.

(In the file the block `$same` starts at column 0 inside a fence, as `$cells` in `runbook.md`: a closing `'@` with spaces before it is a PowerShell error.)

**F8. fix before merge. The preparation check runs `clean.ps1` with no `-Since`.** Step 3 sends to step 5 of `runbook.md`, which sets `$since = ''`. After a pass, a fixture server left by a story or its tests is then "NOT OURS", exit 3. The expected prints there are for three cards.
Fix, step 3, OLD "step 5 prepares `onboard/card-depth.yaml` only, under the name `check-onboard-depth`, removed after." NEW:

    in step 5 `$since` is the `start` of `ao3-story-1` and not empty, and one card is prepared, `$m/onboard/card-depth.yaml`, arm `free+factory`, run `check-onboard-depth`: exit 0, the prompt begins `/qa-factory`; then the folder `$r/check-onboard-depth` is removed.

**F9. fix before merge. Step 8 looks for more than the stop shows.** With F1 the types stand in one line.
Fix, first bullet of step 8:

       - under `assumptions`, one row that begins `Non-functional types:` names the types this project checks, each with its depth and
         where the depth comes from. Not there: `factory record load --task <id> --section findings,checks` in `$w`, read only, says whether it
         was written where the person does not see it, or not at all; the two are different results;

## Questions
Q1 spec fit: blocker -- E6 is on the page word for word, but its executor owed the story twin (F1, F2).
Q2 silent points: fit_with_fixes -- the wildcard key and refusal go the safe way; the silent `none` does not (F5).
Q3 seams: fit -- additive; nothing of the story flow reordered.
Q4 siblings: fit -- `levels`, `test-design`, `impact-analysis` hold no rule on types; `docs/story.md` says nothing now false.
Q5 tests: fit -- texts only, no new behaviour in code. probe: none -- no new code behaviour in the diff.
Q6 duplication: fit -- the order of depths stands on the type pages and here by design; the texts agree but for F3.
Q7 code quality: none found: the diff holds no code.
Q8 CRLF: fit -- `file`: LF, ASCII.
Q9 ratchets: no row added or raised under `forge/`.
Q10 architecture: fit_with_fixes -- the key's producer is there; for a story one reader is starved (F3). VARIETY: fit -- an unknown depth falls to a quick look, said so; nothing stops.
Q11 role judgment in code: fit -- none moved.
Q12 one road: blocker until F1 to F3 -- the rule reaches a free request and not a story. `project differs:` and `free agent:` are in section 1 of the spec; no harness is named.
otherwise: fit_with_fixes -- tried: depth in own words (kept); own type (kept, own experience); type put aside with a requirement (one question; its story road is F1); area depth in a story (lost, F3); two meanings of depth (told apart in the first bullet); no row (quick look, "by default").

class completeness: walked every step that reads the page (free_plan, story_plan, story_plan_check, `choose-checks` in a free request), what each is handed, loads, shows and may save; in the kit, every place that holds a run's name, a `$res` file or a cell of the fingerprint. No leftover.
replacement texts: F1, F2, F3 applied to a scratch copy of `factory`, four test packages ok; F6 run on five inputs (a bare name of each run, a repeat, a path, a slug: all masked); F7's Python run on equal, changed-answers and changed-version records. All nine re-read; not re-read: none. No PowerShell was run: none on this host.

## Spot-checks
- "Localization: the story states no requirement in it" (step 8): true, `story/LOCAL-1.md` read whole.
- The two prices of the runbook and their gap: arithmetic holds; the runs themselves not opened.
- `Non-functional wishes`: 0 hits in `factory`; control: 1 line in `origin/main`'s page.
- Page size: 19,244 to 22,493 bytes, on every plan step's turn; the price of this is what the run measures.

## Trail
Read: the depth spec, sections 1 (in part) and 4 to 7; `check-selection.md`, `depth-runbook.md`, `runbook.md`, `outcomes.py`, `after.ps1`, `clean.ps1`, `breaks/README.md` whole; spec 20261229 sections 1, 6, 8, 10 (in part); `arm.py` prepare, install, compare, run row; `assignments.yaml` rows of free_plan, the story steps, the answer turn, the stop; `free-stages.yaml`, `record-schema.yaml`, `brief.go`, `flow.go`, `stop.go`, `knowledge.go` (index, Selected). Not read: `RULES.md`; the type pages beyond "How deep to go"; staticcheck tail (no Go in the diff).

    go -C factory test ./tools/pages_check ./tools/rows ./tools/knowledge   -> ok, ok, ok
    the same and ./tools/free on the scratch copy with F1-F3                -> ok, ok, ok, ok
    git diff --name-only origin/main 24fb3b92 -- factory                    -> 12 files, docs/knowledge.md among them
    outcomes.scrub("run ao3-story-depth-1 done")                            -> unchanged, not named
    outcomes.questions(<res with the depth run only>, "ao3-story-1")        -> "none"

CI of 24fb3b92 when read: 15 jobs green; `go-race`, `suite`, `release-tree`, `release-tree-core` still running. The Lead reads their end.
