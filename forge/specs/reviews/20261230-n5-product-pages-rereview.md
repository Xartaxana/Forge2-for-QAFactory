# Re-review t-11725QAK: 89537fa60 after the review t-11721QAK

the fix round 89537fa60: fit_with_fixes -- F1 to F9, the left places and C1 are all in; three sentences around them are left false or contradicted (N1 to N3), none blocks

The first critic's texts were read as nobody's: each was held against the code, not against his runs.

## F1 to F9, the left places, C1

| item | state | what shows it |
|---|---|---|
| F1 | fixed; the new wording has a defect of its own, N3 | `flow.go::core`: with `seen > 0` the brief holds file names only; `sendBack` and `handWhole` both build it by `brief` |
| F2 | fixed | one return for both: `run.go::gate` (`!r.returned`); "not measured yet" is kept |
| F3 | fixed | 80 %: `ceiling.go::ceiling` (`t.Max-t.Max/5`), printed after the door by `hand`; answers `go_on`, `stop`: `deadChoices`; count from the last `go_on`: `portionStart`; words to every later step: `withWords`; a new number leaves the stop standing: `agentLed` refuses `next` at `dead_end`, and the text `part_ceiling_end` says so |
| F4 | fixed | a dead end from a gate only by `planLeft`, the free plan's; a story's leftovers go to `debt` in `left` |
| F5 | fixed | `next.go::handCut`: once, no return spent, only for a step with a file of its own; a story's report has one, exit T4 |
| F6 | fixed; a neighbour is left, N2 | `record-schema.yaml`: writers per section, `"writer": "tool"` on `sha256` and `bytes` alone; `story.go::Item`: id, step, checker set by code; `opened.go`: `opened.jsonl` |
| F7 a, b | fixed | `install.md` names both ways; the second reader's `Plan changed:` rows hold what and why |
| F8 a, b | fixed | `feed.go::partText` ("feed: page" only outside a flow), `flow.go::turns` (`checks/<step>.said.md` for a step, `checks/<n>.said.md` for a checker) |
| F9, RULES | fixed, no duty lost | the sections `requirements`, `checks`, `cases`, `links` exist; oracle, P20 and P23 kept; `S2` in RULES.md: 1 before, 0 now |
| F9, FACTORY 2 | fixed; its neighbour in the same paragraph is now wrong, N1 | `flows` and the story rows of `free-stages.yaml` |
| place 1, README, a total | fixed | `page.go`, the word `incomplete` beside the sum |
| place 2, README, a story's results | fixed | the brief of `story_plan`, step 6: `results/` |
| place 3 | is F6 | |
| place 4, free-request.md | fixed | the link `story.md` stands and that page tells of parts |
| C1 | fixed | the words left in `factory/` stand only in free-request.md, true there; no test holds them |

**The diagram of section 5 reads as one flow.** Three events enter it (a cut, a second timeout, the ceiling); each leads into a node of the main line or to an end. `CQ` goes on to `NX` and stops at `STOP`, whose label stands some lines lower, which Mermaid allows. The report's second hand-out after a cut is told in the text only; that is a simplification, not a contradiction. Not rendered.

## Findings

**N1. fix before merge, does not block. `forge/FACTORY.md`, section 2, the paragraph that begins "Маршрут — это строка данных".** The old last sentence told the reader that routes and stages of the story lie on the branch. The replacement (F9) dropped that, and the first sentence now stands alone in the present tense: a route is a row of `routes.yaml`, a stage a row of `stages.yaml`. Neither file is in `factory/data`. `routes.yaml` is not on `origin/w/story-flow` either (removed there by 898cb027e). The paragraph's own end says the steps are rows of `free-stages.yaml`. Input: a builder who looks for a story's step goes to `stages.yaml`; wrong output: no such file. Replace the whole paragraph:

> Маршрут и стадия заданы в данных, в `factory/data/free-stages.yaml`: там и шаги истории, и стадии свободного запроса; на каком маршруте идёт строка, говорит её поле `runs_on`. Дорога одна для всех маршрутов: стадии ведёт агент в чате (положение 9 в `BOOT.md`), командами `factory free`. Код прежнего флоу истории (его запись, таблица стадий `stages.yaml`, проверка выхода) лежит на ветке `w/story-flow` (W-748IMT). В фабрике история построена заново, на дороге свободного запроса: `factory free start --flow story`.

**N2. fix before merge, does not block. `forge/FACTORY.md`, section 6, the line "Три случая, в которых запись ведёт себя особо:".** The new diagram says, rightly, that performers write runs and evidence. The third case under this line still says in the present tense that "инструменты прогона и свидетельств" save the output and write the row, and move it to a folder "не записано". The program has no such tool, folder or state of sending: the verbs of `free` and the record's schema hold none. The old diagram marked runs, probes and outward writes as code's alone; with those nodes gone, nothing says that this is the design and not yet the program. So the section contradicts itself, and the design's meaning is left without its mark. The first case (entry at a later step) is not built either: `free start` has no flag for it. Replace that one line:

> Три случая, в которых запись ведёт себя особо (задуманы, ещё не построены; сейчас история всегда начинается с первого шага, а прогон и свидетельство сохраняет и записывает сам исполнитель):

**N3. fix before merge, does not block. `factory/docs/craft-pages.md`, The briefs, "In a story".** "A step gets the pages of its row ... whole, when it is first handed out" is false for a step in parts. Testing is first handed `stand`, `exploration`, `deep-look`, `manual-pass`; the page `bug` comes with part 4 (`free-stages.yaml`, `core` of `story_test`; `next.go::handPage`). The second tester gets two parts the same way. The paragraph's last sentence points to the parts, so the harm is small. Replace its first three sentences, up to "The check plan step":

> **In a story** no planner runs. A step gets the pages of its row of the stages table, whole: the report step, for one, gets the page `report`. Where the row has several parts, each part brings its own pages. When the step is given back, its brief names the files of the pages it already had instead.

## Seam and class notes

class completeness: axis "a replaced sentence leaves its neighbour in the same paragraph or section false" walked over all changed places; hits N1, N2, N3. Axis "a duty or a design meaning lost" walked over the diff of 67de634c6 and 89537fa60 together: the 80 % warning, the raised number, the waiting question and the independent work that goes on are back; the code-only writing of runs, probes and outward writes is N2.
one road (Q12): fit -- no language, project or case enters a mechanism.
architecture (Q10), VARIETY: fit -- one printed sentence and pages; no producer or reader moves.
otherwise: fit -- no new choice; the case tried, a request whose flow word the package lacks, is still refused with two ways on (`run.go::newRunner`).
project differs / free agent: n/a -- no form, path or limit changes.
DUPLICATION AND CONSISTENCY (Q6): N1, N2; otherwise none found: grepped `routes.yaml`, `stages.yaml`, `said.md`, `results/`, `no fixed flow`, `qa-story`.
CODE QUALITY (Q7): n/a -- no code; one data text shortened.
tests (Q5): n/a -- texts.
hygiene (Q8): fit -- no CR in the changed lines.
probe: none -- a docs-only diff, no new behaviour.
replacement texts: N1, N2, N3 re-read in their places against the code; not re-read: none.

Not findings, named for the reader: the node "Остановлено и названо в отчёте" was there before this round; a request stopped by the person ends with its debts printed, and no report step runs. Section 3 is the Architect's record, not read as part of this round.

not judged: CI -- `gh pr list --head w/t-11716QAK` printed no pull request, so no CI run of this commit was seen; the Lead opens one. F5 and F3 were traced in the code, not run again.

## Spot-checks

- `routes.yaml` is nowhere: `git ls-tree -r origin/w/story-flow -- factory` filtered by "rout" gives none, while the same filter finds `factory/data/stages.yaml` and `exit_check` (positive control); `ls factory/data` holds neither file.
- "no fixed flow" in `factory/`: one hit, free-request.md; the same search over the repository finds the old sentence in specs and past runs (positive control).
- The copy of the first review in 89537fa60 equals the file in the main checkout, line endings aside.

## Trail

- Tree C:/QAFactory/forge2-wt/t-11716QAK at 89537fa60; `git status --porcelain` empty.
- Read: the diffs of 89537fa60 (whole) and 67de634c6 (FACTORY.md); FACTORY.md sections 2 (end), 5, 6, 11, 12; story.md and craft-pages.md whole; RULES.md, TESTING.md; `flow.go`, `next.go`, `run.go`, `feed.go` whole; `ceiling.go` nearly whole; `story_gate.go`, `back.go`, `ask.go`, `opened.go` in part; `record/story.go`, `edit.go`, `storage.go`; `record-schema.yaml`, `free-stages.yaml`; the ceiling, cut and story texts of `assignments.yaml`.
- `python -B forge/tools/product_docs.py blocks`: `blocks: 6 compared, 0 different`, exit 0.
