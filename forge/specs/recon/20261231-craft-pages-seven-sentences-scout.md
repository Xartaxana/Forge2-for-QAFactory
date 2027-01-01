# Scout digest t-11790EIN: seven craft sentences of pull request 457 against the story's data (31.12.2026)

The scout's final message, verbatim but for the scratch folder's path, written `<scratchpad>`. The folder read was a copy of `factory/` and `forge/FACTORY.md` of branch claude/craft-pages-20261231. The Architect's rulings follow the digest.

Digest t-11790EIN (read-only; 7 sentences of the craft pages checked against the given folder). No file was edited, so no verification run applies; journal.py was not run. Root below = <scratchpad>/arch-20261230/pr457/

Route the data gives for a story (free-stages.yaml, flows story): story_sources (core sources_start: requirements, questions-to-person; stop: sources, understanding, requirements, assumptions) -> story_plan (plan_start: check-selection, test-design, levels, automate; asks: targets, requirements, added_pages, delivery, refs) -> story_plan_check (plan_check_start: check-selection, test-design; stop: requirements, checks, assumptions, added_pages, delivery) -> story_test (test_start: stand, exploration, deep-look, manual-pass; first_case: test-case, test-data, automate, test-code; first_run: red-analysis; first_bug: bug) -> story_check (second_tester: deep-look, manual-pass; critic: test-case, test-code, automate) -> story_report (report_start: report). Source: <root>factory/data/free-stages.yaml. The stops are the two `stop` lists above, and docs/story.md section "The two stops" says "twice: after the sources, and after the check plan has been read a second time".

---

**1. craft/check-selection.md, "Take the walked path"**
Sentence (<root>factory/craft/check-selection.md, heading "## Craft" > "### Techniques"): "- Take the walked path: steps follow the path the first look at the product walked or an equivalent one, and a step off it says why."
Data: no row of free-stages.yaml story flow runs a first look or smoke before story_plan. The only first-look page is craft-pages.yaml key `exploration` (read_when ["first-look"]), and it reaches the story only in story_test (test_start). craft-pages.yaml action `first-look` = "take a first look at the product or run a smoke check" is not in any story row. docs/story.md section "## The six steps" lists six steps with no first look or smoke; its row "testing (`story_test`)" says "a tester walks and writes the tests".
Readers of check-selection.md in the story: story_plan (plan_start) and story_plan_check (plan_check_start). Both read it before the plan stop (the stop sits on story_plan_check, after its reading). In the free route it is reached only through craft-pages.yaml key `check-selection` (read_when ["choose-checks"]).
Order: the first look (exploration, in story_test) comes after the plan and its stop. The worker's order claim is correct for the data.
Caveat: <root>forge/FACTORY.md section "## 3. Маршрут истории: шесть стадий" draws "Осмотр продукта и смоук" before the plan, but its own line says "Раздел ниже описывает проект до неё", and the package rows have no such step.
Free request (no story): <root>factory/craft/check-selection.md, "### Ground the change", bullet 16: "A free request (a person asks to check something with no story): use the expectation sources the request states, and return the actual observations and the gaps."
True today: NO, as applied to the story route. The sentence presumes a walk made before the steps it governs; in the story the plan is written and stopped before the first look exists. The order fact the worker reports is correct.

**2. craft/stand.md, "each need is checked before the plan goes to the person"**
Sentence (<root>factory/craft/stand.md, heading "## Craft"): "- A case states what it needs from the stand before step 1 (a flag, data, an account, an environment, a service), and each need is checked before the plan goes to the person."
Reader: free-stages.yaml story_test core moment `test_start` lists "stand". No other story row lists stand (story_plan, story_plan_check, story_check, story_report do not). In the free route it is reached only by the planner choosing actions first-look, prepare-stand, walk-by-hand, run-regression (craft-pages.yaml key `stand`, read_when).
Step vs stop: story_test comes after the stop of story_plan_check. So the page reaches the tester after the plan's stop; the plan's author (story_plan) does not get it at all.
True today: NO. The needs check is done by the tester after the plan has gone to the person. The worker's reading is correct.

**3. craft/stand.md, "else the stage's default" (how many groups of checks run at once)**
Sentence (same file, "## Craft"): "- How many groups of checks run at once on the stand is a knowledge row: the project's practice or the person's word, else the stage's default."
Search: Grep (case-insensitive, -n, in <root>factory, non-test files) for `parallel|concurrent|at once|groups_max|parallel_max|per group`, and a second run for `groups_max|parallel_max|stand_wait|one after another|in turn` (case-sensitive). Hits that bear on the question:
- free-stages.yaml, row `free_check`: "groups_max":2 (free-request checking only; runs_on ["work_checked"]). No groups_max on any story row.
- tools/rows/free_stages.go: field `GroupsMax` (line 69), "groups_max must be an integer >= 1" (247), "no row has groups_max, so the planner has no checker limit" (334).
- tools/free/gates.go, func routeSets (comment line 249): "a word of the row with groups_max is grouped (max is that row's bound)".
- docs/free-request.md, row "checking (`free_check`)": "up to 2 checkers, one after another".
- forge/FACTORY.md section "## 11. Числа и где они записаны": "Параллельных групп на стадии тестов | 2 | stages.yaml на ветке w/story-flow, parallel_max". That file is not in the given folder, so I could not read it. stand_wait / stand_wait_s has no hit in the non-test package files.
- Stand-side wording: check-selection.md "### Reuse, norms and disagreement" and stand.md "## Craft" say checks sharing a mutable resource "run one after another" (a serial rule, not a count).
Positive control: the Grep for `groups_max` finds free-stages.yaml and gates.go, so the search works on these files.
True today: YES for the claim that the package data holds no default for groups running at once on the stand. The sentence's "stage's default" does not exist in the package (the only numeric default is groups_max 2 for the free checking stage, which is not the stand). The FACTORY parallel_max 2 is unverified here.

**4. craft/automate.md, "The approval of the test plan is the one ask and writes the root"**
Sentence (<root>factory/craft/automate.md, heading "## Craft" > "### No working test base"): "The approval of the test plan is the one ask and writes the root." Also in the same heading, bullet 2: "inside the one question about the tests root at your first test write".
Readers of automate.md: story_plan (plan_start), story_test (first_case), story_check critic (critic_start); free route via craft-pages.yaml key `automate` (read_when decide-automation, write-test, build-framework). The second reader (story_plan_check) does NOT get automate.md: its pages are check-selection and test-design only.
Where writing into the repository is asked: story_plan asks (free-stages.yaml, story_plan.asks) list targets, requirements, added_pages, delivery, refs, with no root or write item. Both stops (story_sources.stop; story_plan_check.stop) have no root or write item. docs/story.md, section "## The six results": "Writing into your repository still needs your permission, as in a free request." README.md bullet "**Permission to write.**": "A step asks to create and change files matching a pattern, such as test files. You choose `allow` or `deny`." That is a question a step asks itself, not tied to the plan. forge/FACTORY.md section "## 4. Где стоит человек", table row "Тест-план": "утверждение заодно записывает, куда можно писать тесты" (design text, not the package rows).
Search: Grep (case-insensitive) for `tests root|test root|tests folder|repository|write into|writing into|permission|allowed to write|may write` over <root>factory non-test. Positive control: the same pattern matches README.md and docs/story.md (known text).
Worker's claim: the second reader asks for writing apart. The data gives the second reader no write item in its stop; the data does not show it asking.
True today: NO. In the data the plan approval carries no tests-root or write ask; the docs put the permission "as in a free request", which is a step's own question. Whether the plan approval writes the root is not stated by any row.

**5. craft/requirements.md, "Before the test plan is shown ... re-read the task and every source"**
Sentence (<root>factory/craft/requirements.md, heading "## Craft" > "### Where the sources are, and how to read them", bullet 28): "Before the test plan is shown, and when work resumes after a person's answer, re-read the task and every source read or read in part, comments and attachments included ..."
Reader: free-stages.yaml story_sources core moment `sources_start` (pages requirements, questions-to-person). No other story row lists requirements (requirements is in craft-pages.yaml read_when find-requirements and choose-checks, reached only by the planner in a free route). record-schema.yaml section `requirements` lists steps story_sources, story_plan, story_plan_check, story_test, story_report, but that is the record, not the page.
Plan shown: at the stop of story_plan_check (second stop), after story_plan. The story_sources step ends at its own stop (story_sources.stop), before any plan exists.
Unverified: the "when work resumes" half depends on how a returned step gets its pages; I did not read tools/free/next.go or brief.go. docs/story.md "## The two stops" says an answer "go[es] back to the step that stopped, it takes them in", so a return to story_sources exists; whether core pages are re-sent was not checked.
Added pages: record-schema.yaml section `added_pages` (steps story_plan, story_plan_check) could add requirements to a later step. Not found in the rows.
True today: IN PART. The reader's step (story_sources) has ended before the plan is shown; no row reads requirements.md at or after that point except a possible return to story_sources (unverified).

**6. craft/requirements.md, "in the one stop" and "blocks the stage's end until the person accepts the gap"**
Sentences (same file, "### Where the sources are, and how to read them", bullet 25): "A "missing or no access" answer (a 404) is asked with the response shown, in the one stop; ..." and "A source unavailable or partly read blocks the stage's end until the person accepts the gap in their own words; it then leaves an unproven expectation for each requirement it touches, never a silent exclusion."
Stops in the data: two scheduled. free-stages.yaml `story_sources.stop` = [sources, understanding, requirements, assumptions]; `story_plan_check.stop` = [requirements, checks, assumptions, added_pages, delivery]. docs/story.md "## The two stops": "designed to stop for you twice". Only the first stop lists sources; the page does not say which stop "the one stop" means. Scheduled stops are not the critical question, which can stop at any time (forge/FACTORY.md "## 4. Где стоит человек": "Критический вопрос | В любой момент").
Unread source in data: record-schema.yaml section `sources`: needs [["what","where","read"]]; field `read`: "how it was read; or not reached, and each way tried", shown true. This is free text, presence only. gate-rules.yaml key `T6` (story_form, class "presence, xref"): "the next step finds in the record what it stands on, and every expected result has its proof or a reason". No gate row checks a source's outcome or an acceptance.
Search: Grep (case-insensitive) for `(source|critic)` in tools/free/story_gate.go: no matches. Positive control: the same pattern matches docs/story.md lines 30, 32, 34. Grep for `not reached|read in part|accepted gap|accept the gap|gap.*accept|reviewed only|verified by the critic|seen to fail` over <root>factory non-test: hits only in craft pages, data/record-schema.yaml line 5 (the positive control for "not reached") and no Go file.
True today: NO. The data holds two scheduled stops (the worker is right about that). An unread source is recorded as a row with its "read" text; no gate or tool blocks the stage's end until the person accepts it. The "one stop" is not named in the page.

**7. craft/report.md, "not verified by the critic" in the list of what counts as proven**
Passage (<root>factory/craft/report.md, heading "## Craft" > "### What counts as proven"):
- "- Keep three things apart: proven (a test green and shown to catch a failure), reviewed only (a test read but not shown to work, or not verified by the critic), not proven (not run, not run to the end, or no oracle). A green test the critic could not verify is left with the person, never counted as proven."
- "- Beside the count of green tests stands one line, counted from kept outputs: `Seen to fail on a broken product: <n> of <m> green tests written or changed here`, or `not known`."
- "- A reviewed link between a check and a requirement is not verified until fresh execution evidence exists for the build under test. Stale or missing freshness reads "unverified", never green."
The critic condition appears only in the page's "## How checked" section: "Where your work has a critic, it also reads your work against these:".
For a request with no critic: the page's "proven" definition is green plus shown to catch a failure, with no critic condition. The "reviewed only" clause ("or not verified by the critic") has no condition either, so a literal reader can place every green test of a no-critic request there. The page gives no rule for that case.
Data: free-stages.yaml has no critic row. Its checking row `free_check` (runs_on ["work_checked"]) has "checkers", and route "work" has neither checking nor a final row (`free_final` also runs_on ["work_checked"]). docs/free-request.md row "checking (`free_check`)": "up to 2 checkers, one after another". The word "critic" is in story rows only (free-stages.yaml story_check.critic) and in docs/story.md.
Search: Grep (case-insensitive) for `(critic)` in craft/report.md (positive control: it matches the "How checked" line); Grep files for `critic` across <root>factory non-test: 42 files, none under tools/free.
True today: IN PART. The literal reading the worker gives is possible from the text; the page does not say that the critic clause lapses when there is no critic. The proven definition itself does not depend on a critic.

---

Trail
- Glob `**/*` in <root>factory (listing).
- Read: <root>factory/craft/check-selection.md, stand.md, automate.md, requirements.md, report.md; <root>factory/data/free-stages.yaml, craft-pages.yaml, gate-rules.yaml, record-schema.yaml; <root>factory/docs/story.md; <root>factory/tools/free/flow.go (lines 1-150); <root>factory/tools/free/gates.go (lines 240-264); <root>forge/FACTORY.md (whole).
- Grep (content, -n): `(?i)(parallel|concurrent|at once|groups_max|parallel_max|per group)` in factory (head 120); `(?i)(stand|environment).*(default|group)|(default).*(stand|group)` in factory; `(groups_max|parallel_max|stand_wait|one after another|in turn)` in factory non-test; `(?i)(first look|smoke|first-look|walked path|walk)` in data; `(?i)(first look|smoke|walk|exploration)` in docs; `(?i)(smoke|first look|first_look|first-look|walked path|walk_first)` in tools non-test; `(?i)(tests root|test root|tests folder|repository|write into|writing into|permission|allowed to write|may write)` in factory non-test; `(?i)(unavailable|read in part|not read|accept|gap|missing)` in tools/free/story_gate.go; `(?i)(stop|moment|second_look|story_plan_check)` in tools/free/flow.go; `(?i)(critic|critique|reviewer)` in docs/free-request.md; `(?i)(not reached|read in part|accepted gap|accept the gap|gap.*accept|reviewed only|verified by the critic|seen to fail)` in factory non-test; `(?i)\bCore\b|moment` in tools/free non-test; `(?i)(source|critic)` in tools/free/story_gate.go (none) and docs/story.md (control); `(?i)critic` files_with_matches in factory non-test; `(?i)(critic|free_check|checker)` in craft/report.md; `(?i)(critic|free_check|checker)` in craft/report.md.
- Grep files_with_matches `critic` in factory non-test (42 files).

Not done
- tools/free/next.go, brief.go and the record/plan code were not read: whether a returned step gets its core pages again, and how added_pages reach a step (sentence 5, the "resume" half, is therefore unverified).
- tools/free/story_gate.go, tools/rows/*.go and tools/record/*.go were searched by pattern only, not read in full.
- stages.yaml on branch w/story-flow (FACTORY §11 parallel_max) is not in the given folder.
- docs/free-request.md was searched by pattern only; the free-request plan's own stop was not checked.
- The repository's own factory/ was not read (out of scope). No judgement was given on the merits of any sentence; the "true today" lines state only what the files say.
- Not verified: whether a stop answer goes back through a page re-send; whether a free request ever reaches a critic row (none found).

---

## Rulings of the Architect (31.12.2026, the owner away; each stands until the owner's word)

Spot checks by the Architect on the same copy: the pages per story row in data/free-stages.yaml (stand and exploration only in story_test; check-selection in story_plan and story_plan_check; stops on story_sources and story_plan_check); `groups_max` stands once, on `free_check`; automate.md, "No working test base", holds both sentences as quoted.

The rule for all seven: a page is read by a story's step and by a free request alike, so a sentence names its condition and is true for each reader; no duty is added and none is taken away; where the code decides, the code is read first. The wording is the fix round's, with a critic.

1. check-selection.md, the walked path: the sentence binds where a first look at the product has been taken before the checks are chosen; a story's plan is written before it, and there the sentence asks nothing. Conditional wording.
2. stand.md, the needs of a case: the check comes before the first step of the case is taken; "before the plan goes to the person" holds only where the reader stands before the plan. Conditional wording.
3. stand.md, "else the stage's default": the clause names a default no data holds; it is dropped, and nothing is put in its place. The design's number (two groups at once, forge/FACTORY.md section 11) is not in the package: named to the owner, not decided here.
4. automate.md, "The approval of the test plan is the one ask and writes the root": not ruled on the digest alone. The fix round reads how a story grants leave to write (the `delivery` rows shown at the plan's stop; the step's own question on a file pattern) and words the sentence by what the code does. The design (forge/FACTORY.md section 4) says the plan's approval also records where tests may be written: if the package asks apart, that difference is named to the owner.
5. requirements.md, the re-reading: tied to the reader's own result ("before your result is shown to the person, and when work resumes after a person's answer"), after reading in the code whether a returned step gets its pages again.
6. requirements.md, "in the one stop" and the block: the stop is the one on the sources, where the row of an unread source is shown with what was tried; the person's answer there accepts the gap or gives the access. Worded so, with no promise of a block no gate holds.
7. report.md, "not verified by the critic": the clause holds where the work has a critic, as the page's own "How checked" already says.
