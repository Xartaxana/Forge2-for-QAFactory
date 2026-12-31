# Review: craft pages, the seven rulings (a444e6458, L-753QAK)

Commit a444e6458: fit_with_fixes -- six of the seven rulings are carried as ruled; ruling 4 and one edge of ruling 6 need a wording fix (F1, F2), and the walk of the class missed six sentences on the same pages and left one half done (F3 to F9). Nine fixes, all before merge; none is a blocker.

## Findings

Each fix names the old words and gives the full text that takes their place; the rest of the line stands.

**F1, factory/craft/automate.md:32 (ruling 4), before merge.** "where neither the request nor an earlier answer allows changes in that root" says that a request's words can give leave. Every live brief ends with `part_ask`, which says the opposite: "(words in the request allow none), ask with the same command plus --ban write". Input: a free request "write the tests in tests/", no answer in `opened.jsonl`. By the page the executor writes without asking, by its brief it asks first. The second reader's brief does count the request ("neither the request nor an answer named there"). The page cannot side with both, so it should leave this to the brief.
- Old: "where neither the request nor an earlier answer allows changes in that root, leave is a question of its own"
- New: "where leave to change files in that root does not stand yet (your brief says what gives it), leave is a question of its own"
- If the Architect wants the request to count everywhere, the sentence may stay and `part_ask` changes instead (see Needs elsewhere).

**F2, factory/craft/requirements.md:25 (ruling 6), before merge.** "the person's answer accepts the gap or gives the access" promises an answer. In an unattended run `ask` only records the question and `asked` carries it, so none comes.
- Old: "and the person's answer accepts the gap or gives the access. Where the gap stays, it then leaves"
- New: "and the person's answer, where one comes, accepts the gap or gives the access. Where the gap stays, accepted or unanswered, it then leaves"

**F3, factory/craft/automate.md:19, missed, before merge.** "Where the plan holds the list, the person sees it there" is false for a free request, whose plan only its workers read, and for a story whose stop is lifted. The list then reaches the person nowhere, though the story's report brief asks for it ("where they saw no list, the tests stand here").
- Old: "Where the plan holds the list, the person sees it there; where it does not, whoever writes the tests makes it, and it stands in the report."
- New: "Where the plan holds the list and is shown to the person, they see it there; where the plan holds none, whoever writes the tests makes it. A list the person was not shown stands in the report."

**F4, factory/craft/automate.md:15, missed, before merge.** "a struck or unapproved one is not" reads as a gate on every test. On a free request nobody approves tests, so read literally none may be written. The line is about proposed tests for a rule nobody stated.
- Old: "A test the person approved is written; a struck or unapproved one is not."
- New: "Of the tests proposed so, one the person approves is written; one they strike or leave unapproved is not."

**F5, factory/craft/automate.md:35, half done, before merge.** The line was reworded but, unlike line 32, has no condition for leave already given: a person who has allowed the manifest is asked again.
- Old: "When the project's own rule keeps test dependencies in the product manifest, ask once for permission"
- New: "When the project's own rule keeps test dependencies in the product manifest and leave to change it does not stand yet, ask once for permission"

**F6, factory/craft/requirements.md:51, missed, before merge.** "put the question to the owner at the nearest stop": a free request has no stop, and a lifted one asks nothing. This is the fault cured at lines 24, 25 and 41 of the same page.
- Old: "put the question to the owner at the nearest stop;"
- New: "put the question to the owner at the nearest stop, or as a question where no stop lies ahead;"

**F7, factory/craft/requirements.md:35, missed, before merge.** "an environment blocker raised as a stop": no step raises a stop. The only stops are the `stop` rows of `story_sources` and `story_plan_check`; a step can only ask.
- Old: "or an environment blocker raised as a stop."
- New: "or an environment blocker raised as a question to the person."

**F8, factory/craft/requirements.md:22, missed, before merge.** "with no second stop" counts by the old road, which had one stop. The story has a second stop. What is meant still holds: `sources` is not among the sections of that stop.
- Old: "An item found at a later stage is added at that stage with no second stop."
- New: "An item found at a later stage is added at that stage and opens no stop of its own."

**F9, factory/craft/report.md:59, changed sentence, before merge.** "goes with the question on what may be sent out, where the merge request is asked anyway" promises a question that is there only when something could go out. Input: a free request whose results stay in the project. The branch question then has no place.
- Old: "The branch question goes with the question on what may be sent out, where the merge request is asked anyway;"
- New: "The branch question goes with the question on what may be sent out, where the merge request is asked; when nothing is to be sent, it is asked by itself;"

## Verdict per ruling

Each line covers a story's reader (S) and a free request (F).

- Ruling 1, check-selection.md:49: fit -- S: the plan is written before `exploration`, so nothing is asked; F: binds an executor who has looked first.
- Ruling 2, stand.md:24: fit -- S: the tester gets the page after the plan, so the first clause holds; F: the plan is shown to nobody, so the same clause holds.
- Ruling 3, stand.md:15: fit -- the clause is gone and nothing stands in its place; no such default is found in data, for S or F.
- Ruling 4, automate.md:32 and :33: fit_with_fixes -- S: right, the second reader asks for the place beside the plan, and a lifted stop does not silence that question; F: "shown no plan" is right, "the request ... allows" contradicts the brief (F1).
- Ruling 5, requirements.md:28: fit -- S: the reader's own result is what the first stop shows; F: tied to the reader's result, not to a plan.
- Ruling 6, requirements.md:25: fit_with_fixes -- S: the stop does show `read`, which holds each way tried, and no block is promised; F: "else as a question" is right; an unattended run is promised an answer (F2).
- Ruling 7, report.md:30, both places: fit -- S: unchanged in force; F: a green test shown to catch a failure can now be called proven, and one not shown to work stays "reviewed only".

## Verdict per other changed sentence

- automate.md:34, "only on the person's word, in the request or in an answer": fit -- S and F: `part_safety` says the same of what waits for their word; the old named question exists nowhere.
- automate.md:35, the manifest: fit_with_fixes -- S and F: the place of the question is right; F5.
- automate.md:75, "May I create it?": fit -- S and F: the closed answers are `allow` and `deny`, so "Say yes" offered a word that opens nothing.
- check-selection.md:70, "a question to the person": fit -- S and F.
- check-selection.md:86, "where a first look came before the checks": fit -- S and F: matches line 49.
- report.md:19, "the person who gets it": fit -- S and F: neither has a final stop.
- report.md:48, "where it was shown at one, its stop": fit -- S: also with a lifted stop; F: asks nothing.
- report.md:59, the branch question: fit_with_fixes -- S: `questions_open` holds one question on sending when something could go out; F: often none (F9).
- requirements.md:24, "ask the person": fit -- S and F.
- requirements.md:41, "where assumptions are shown (at a stop, where the work has one)": fit -- S: `assumptions` is a section of both stops; F: they are shown in the answer.

## Seam and class notes

class completeness: axes walked: a step or stop named by the old order, a gate or question no code holds, story against free request, lifted stop, unattended run. Neighbours: every hit of stop, approve, gate, first look and default on the five pages. Missed ones are F3, F4, F6, F7, F8. Hits left, true as conditions: check-selection.md:12 ("one critical question, or ... the nearest stop"), :14, :20, :35, :124; report.md:34, :47, :169.

The author's readings, tested against the code
- Agreement to a plan gives no leave: holds. `openPlace` is called only for an option on a question with a glob; `go_on` writes no row.
- `ask --ban write`: holds. It adds `allow` and `deny`, and is refused when nobody is asked.
- `opened.jsonl`: holds. `Allowed` reads it alone, so a request's words open nothing there. The exit check is also silent on the plan's result places (`madeHere`).
- Pages on a returned step: holds. `core` gives the text only while no part was handed out, then file names.

Needs elsewhere (lines, not fixes)
- factory/data/assignments.yaml: `part_ask` ("words in the request allow none") and the `story_plan_check` brief ("neither the request nor an answer named there allows changes") disagree on whether a request gives leave. In a story whose request allows tests, the second reader does not ask and the tester is then told to. This needs the Architect's word.

Standing questions
- Requirements and edges (Q1): fit_with_fixes -- the unattended edge fails in F2, the free request's plan in F3; the partly read source holds.
- Silent points (Q2): fit_with_fixes -- ruling 4 was left to the code; F1.
- Seams (Q3): fit -- 18 lines replaced in place on the five pages, nothing reordered.
- Class (Q4): fit_with_fixes -- F3 to F8.
- Tests (Q5): fit -- none owed for a text. `pages_check` would not have shown a false sentence; it passes on the old text's faults too.
- Duplication (Q6): fit -- none found: old phrases grepped over `factory/craft` and `craft-pages.yaml`; the changed lines have no second source there.
- Code quality (Q7): fit -- none found: the diff holds no code.
- Hygiene (Q8): fit -- no CR and no non-ASCII character in the added lines.
- Ratchets (Q9): fit -- no ratchet row touched.
- Judgment into code (Q11): fit -- none moved.
- One road (Q12): fit -- no language, project or case reaches a shared mechanism; conditions name the work's shape.
- Factory node: fit_with_fixes -- `project differs` and `harness` hold; `free agent` says a free request is no longer sent to a stop it lacks, which requirements.md:51 refutes (F6).
- otherwise: fit_with_fixes -- cases tried: plan never shown (F3), nobody answers (F2), nothing to send (F9), no critic (holds), no practice and no word on parallel groups (no default is claimed, as ruled).
- Architecture (Q10): fit -- no invariant's producer or reader is touched.
- VARIETY: fit -- nothing blocks or defaults silently on an unknown value.
- `docs: none`: fit -- story.md and free-request.md already tell the stops and the permission this way.

probe: none -- texts only, no new behaviour in code.

replacement texts: F1 to F9 re-read in place, for a story's reader, a lifted stop, an unattended run and a free request; not re-read: none.

Verdict: fit_with_fixes -- F1 to F9, no blocker.

## Trail

- Read: the diff whole; the five pages whole, but for the tail of the examples of requirements.md; RULES.md, free-stages.yaml, story.md, free-request.md, flow.go, ask.go, stop.go, the earlier review; assignments.yaml, with a few long rows cut at 2500 characters; changes.go lines 60 to 260; run.go, the gate and `withAsk`; the `sources` row of record-schema.yaml; ROLES.md, critic.
- `go -C factory test -count=1 ./tools/pages_check`: `ok factory/tools/pages_check 0.206s`.
- `grep -rnE "stage's default|walked path|groups of checks" ..` from factory/craft, over md, yaml and go: two hits, stand.md:15 and check-selection.md:49, none with a default. These hits are the control.
- `git log -S'words in the request allow none'`: 8e4b2d2e8, whose old text read "words in the request open none": the meaning is that a request gives no leave.
- `git show a444e6458 | grep -c CR`: 0; added lines outside ASCII: none.
- CI on a444e6458, read once by REST: 13 of 19 check runs succeeded; go-cover, go-race, go-windows, release-tree, release-tree-core and suite were still running; none had failed. The head of pull request 457 was still 5a34969e6, on another branch.
