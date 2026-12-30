# Review t-11721QAK: the product pages learn the story route (t-11716QAK, 67de634c6)

the nine texts of 67de634c6: blocker -- one new sentence of craft-pages.md is false by a run (F1), and four sentences of FACTORY.md are contradicted or lose a built thing after the change (F2 to F5)

failure_class: capability (F1, F4, F5); spec (F2, F3, F6 to F9: the dispatch did not name these places)

Both claims of the builder against the statement hold. A step that names no place is handed back once and then goes on with a debt. `part_ceiling_near` is read.

## Lines per changed place

| place | verdict | code or run |
|---|---|---|
| README, what runs while stopped | true | `main.go::commands`; run: six commands of the list answer, `record add`, `free next`, `knowledge list`, `host_adapter list`, `dashboard page`, `collect pack` are refused. `install` read in the code, not run |
| RULES, Writing factory code (a flow with no rows) | true, no duty lost | `run.go::newRunner`, `free.go` (`knownFlow`); run: `--flow audit` refused at the start with the known words; a started request whose flow word is not in the package refused at `next` with two ways on. The old duty (the same stages, led by the agent) stands in the line's first sentence, "every harness goes the agent-led way"; "never a free request in its place" is kept |
| RULES, Continuity (first step) | true, no duty lost | `record-schema.yaml`, `story_sources` in `sources` and `requirements`; `free-stages.yaml`, its `asks`. A sibling is left: F9 |
| craft-pages, the table is for an ordinary request and the onboarding | true | `brief.go`, `flow.go::flowSlots` |
| craft-pages, "In a story ... whole" | FALSE for a step given back | F1 |
| craft-pages, added pages and the second stop | true | run: two `added_pages` rows shown at the second stop; the pages came with part 1 of testing and of checker 1 |
| craft-pages, "brief: page" | true, too narrow | F8 |
| craft-pages, the check of the plan, no question about pages, the dead end by mode | true | `run.go::planLeft`, `deadEnd`; run: `live` gives `dead_end`, `comparison` and `night` give `stopped` |
| dashboard, `status --task` | true | `state.go`; run: with `--task` the line `cost: see` for done, stopped and dead end; without it none |
| dashboard, a total with no rate | true | `page.go::money`, read, not run |
| install, how a story starts | true | run: the terminal form starts one |
| collect, a short name | true | `hide.go::nameRule`; run of `collect pack` with user `zq`: `/opt/<user>/x`, `zq/x`, `zq`, `zqsmith` stay as the page says; with `anna`: every whole word replaced, `annasmith` stays |
| knowledge, an unknown scope | true | run with `area:nosuch` in `live` and `night` |
| story, the sentence on what the reader changed cut | loses a meaning | F7 |
| story, the table of six results and the paragraph under it | true | `assignments.yaml`, `story_plan`, step 6; `story_gate.go::askDelivery`; run: three places missing, one return, then a debt, the next step handed |
| story, "changes form and words" | true | the place is now said in the paragraph above |
| FACTORY 5, diagram: one return, then a debt | true for a story | `run.go::gate`, `left`; run |
| FACTORY 5, diagram: cut, dead end | loses a meaning | F3 |
| FACTORY 5, "Обрыв" | true, not for the report | F5 |
| FACTORY 5, "Тупик" | FALSE as written for the plan's gate | F4 |
| FACTORY 6, node "запуски" out | true, the rest of the box is not | F6 |
| FACTORY 16, "после возврата шага" | true | words only |

## Where the change drops an intent of the owner's design

1. The warning at 80 %. Built, for the whole request: `ceiling.go::ceiling` (`t.Max-t.Max/5`); run: "Ceiling of this request, spent so far: steps handed out: 4 of 5". Restore it (F3).
2. The person raises the number when the limit is the cause. Built as `factory free ceiling`; its only sentence now stands under a dead end that no limit causes (F3).
3. A second cut on the same step gives one question (ruling D-56HOU, S4). Dropped with no word that it was ever meant. Today it is a debt. W-699IMT and D-89IMT removed the launches whose cuts were counted, so the new text is right; the Lead names this to the Architect.
4. A refusal after the last return gives one question. Replaced by the plan the owner accepted on 27.12.2026 (seams, S13: what is left open goes on as a debt). Right.
5. A launch error: gone with the launches. Right.
6. "Остальные группы продолжают работу" held for every dead end and now holds for the timeout alone; requirement groups left the story by D-151CWD. F4 keeps the intent without groups.

## Findings

**F1. blocks. `factory/docs/craft-pages.md`, The briefs, "In a story".** "Each step is handed the pages ... whole" is false when a step is given back. Run: the briefs of all four steps returned, and of both checkers returned, hold no page text, only paths (`flow.go::core`, `seen > 0`). Replace the paragraph's first two sentences:

> **In a story** no planner runs. A step gets the pages of its row of the stages table, whole, when it is first handed out: the report step, for one, gets the page `report`. When the gate gives the step back, its brief names the files of these pages instead.

**F2. blocks. `forge/FACTORY.md`, section 5, "Стадии свободного запроса".** "У них выходов меньше, чем у стадий истории (число возвратов для них — новое...)" contradicts the new bullets: a story's step has the same one return, and the free plan has a dead end the story has not. Replace the lead line:

> **Стадии свободного запроса.** Возврат на воротах у них один, как и у шагов истории (это число ещё не измерено). Как стадия кончается или ждёт:

**F3. blocks. `forge/FACTORY.md`, section 5, "Потолок", "повторить", the diagram.** The limit left the diagram and the warning left the text, though both are built; "если причина в лимите, её число поднимает лимит" is left under a dead end no limit causes (`ceiling.go::deadChoices`: at a ceiling `go_on` or `stop`, never `retry`). Three replacements:

> - «повторить» — ещё один круг сверх порога; её слова уходят исполнителю (например: «сделай ещё круг, учти вот это»);

> - **Потолок.** Когда запрос потратил своё время работы или число шагов, он останавливается перед следующим шагом и спрашивает: «дальше / стоп». Когда потрачено 80 %, фабрика при выдаче шага печатает ведущему агенту, сколько уже ушло. «Дальше» продолжает с того же места, и счёт начинается заново. Вместе с «дальше» человек может сказать своими словами, что делать иначе: эти слова дословно получает каждый следующий шаг до конца запроса; сами слова ничего не выбирают, выбор — «дальше» или «стоп». Само число человек тоже может поменять; остановку, которая уже стоит, новое число не снимает, нужно ещё «дальше». Числа в разделе 11.

In the diagram, after the line that begins `TO[`:

```
    CEIL["Потолок запроса:<br/>время работы или число шагов"] --> CQ["Один вопрос:<br/>дальше или стоп"]
    CQ -- "дальше" --> NX
    CQ -- "стоп" --> STOP
```

**F4. blocks. `forge/FACTORY.md`, section 5, "Тупик".** "Отказ ворот к нему не ведёт" has no bound, and the plan's gate of a free request leads there (run: `dead_end` after one return); the page says so itself some lines below. Replace the bullet up to the list of answers:

> - **Тупик** — когда свои выходы исчерпаны. У шага истории отказ ворот к нему не ведёт: шаг возвращают один раз, что осталось, записывается долгом, и работа идёт. Задуман и ещё не построен тупик на втором таймауте тестов на тех же обязательствах; работа, которая от них не зависит, при этом продолжается. Человеку приходит **один вопрос**: что не решено, что пробовали, и варианты:

**F5. fix before merge. `forge/FACTORY.md`, section 5, "Обрыв".** The report has a file of its own: with no `save.json` it is handed out once more first, and its return is still left (`next.go::handCut`; run: briefs 17, 18, 19). Replace the bullet:

> - **Обрыв** — шаг остался недоделанным: например, чат прервался. Всё уже записанное сохраняется. Чего шаг истории не записал, называют ворота и один раз возвращают его; что не сделано и после этого, записывается долгом. Если шаг отчёта не оставил своего файла, его сначала выдают ещё раз, и один возврат у него остаётся. Отдельного лимита на шаг, после которого его обрывают, нет: есть потолок всего запроса (ниже).

**F6. fix before merge (left by the builder). `forge/FACTORY.md`, section 6, "Пишет только код".** Not only the runs: of the four nodes left none is written by code. The tester writes `runs` and `evidence`, the checkers write `findings`; questions and permissions are not in `record.yaml`; no section holds outward writes (`record-schema.yaml`). Code writes the row's number, step and checker, and the size and digest of a run's output (`"writer": "tool"`). The design of probes and outward writes stays in sections 3 and 6. Replace both subgraphs:

```
    subgraph AG["Пишут исполнители шагов"]
        a1["источники, понимание,<br/>требования, допущения"]
        a2["проверки с ожидаемыми<br/>результатами, кейсы, тесты"]
        a3["прогоны, свидетельства,<br/>результаты, красные, баги"]
        a4["находки и замечания<br/>проверяющих"]
        a5["места, куда ложатся<br/>результаты"]
    end
    subgraph CD["Пишет только код"]
        c1["номер строки, шаг<br/>и проверяющий"]
        c2["размер и отпечаток<br/>файла прогона"]
    end
```

Add to the list "Рядом с записью лежат":

> - **Вопросы и ответы человека** — в папке `questions/` запроса; его разрешения писать в проект — в `.light-factory/opened.jsonl`.

In the section's first paragraph, `record.py` is a tool that does not exist: "Пишет в него единственный инструмент, `factory record`;".

**F7. fix before merge. `factory/docs/story.md`.** (a) Starting one: "Nothing else starts a story" is the sentence install.md was mended for; the command line above it and the `qa-story:` form after it both start one. Replace the paragraph:

> In chat, call the command `qa-story` (see [Setting up the chat command](install.md)); where your agent's program has no commands, begin your message with `qa-story:`. A request through `qa-factory` is a free request, whatever it asks for.

(b) The two stops: the cut clause also told the person that the second reader's changes are not pointed out. Still so (run: his row "Plan changed" was not in the stop). After "Your words at the second stop go to that reader." add:

> You see the plan as that reader left it; what was changed in it, and why, stands in the record.

**F8. fix before merge. `factory/docs/craft-pages.md`.** (a) The missing page: run, a later part of the testing step gives "brief: page" too, not only a checker's. End the bullet with:

> when the missing page is the one due to a checker as its second or later page, the message begins "feed: page"; in a story it begins "brief: page".

(b) The files it keeps, the row `checks/<n>.said.md`: a story's step keeps its replies in another file (run: `checks/story_test.said.md`). The row's second cell:

> a checker's replies, page by page; the replies of a story's step are in `checks/<step>.said.md`

**F9. fix before merge. Siblings of row F25.** `factory/RULES.md`, Continuity between stages, still counts by "the S2 register", a stage that does not exist. Replace the line up to "an expectation comes from":

> - Requirements, not code and not AC, are the unit from the first step of the story to delivery (P23): completeness is counted by the `requirements` rows of the record through the checks, the cases, the links and the verdict;

`forge/FACTORY.md`, section 2, "Код флоу истории ... лежит на ветке `w/story-flow`, в выпускаемой фабрике его нет" is false since the story is in the package:

> Код прежнего флоу истории лежит на ветке `w/story-flow` (W-748IMT). В фабрике история построена заново, на дороге свободного запроса: `factory free start --flow story`, её шаги — строки `factory/data/free-stages.yaml`.

Section 3 (six stages, `stages.yaml`, three critics) describes the old flow whole; that is a node of its own for the Lead, not a fix of this round.

## The four places the builder left

1. README, "a model with no rate shows `unmeasured`": true, its own line shows it (`page.go::money`). It leaves out a total. Not blocking:

> - The dashboard is no bill: it shows list price. A model with no rate shows `unmeasured`; a total with such a model in it shows the part that has a price, marked `incomplete`.

2. README, "goes where the request, you or the project say": leaves out a story's default. Fix before merge:

> What the request itself makes (a report, bug files, tests) goes where the request, you or the project say. In a story, a result with no such place goes to `results/` in the request record; in an ordinary request, evidence with no named place goes to `evidence/` there.

3. FACTORY, section 6: false, F6.
4. free-request.md, "A checker receives its craft pages ... one at a time": true on its own page, false for a story, whose rows stand in that page's table. Fix before merge, the whole paragraph:

> In a free request a checker receives its craft pages (written testing know-how) one at a time. After each page the agent writes the checker's reply to a file and passes it with `factory free said --task <id> --checker <n> --page <p> --file <file>`. `next` refuses to go on until the reply is there. How a story hands out its pages is on [the story](story.md).

## The code looks wrong, the page right

**C1. not blocking here; a product row for the Lead.** `free start --flow story` prints "You are carrying a request that follows no fixed flow" (`assignments.yaml`, the text that begins with these words; run). story.md says a fixed route. Smallest fix: "You are carrying a request started with factory free start."

## Seam and class notes

class completeness: axis "true for an ordinary request, false for a story" walked over README, the pages craft-pages, story, free-request, and the changed parts of dashboard, install, collect, knowledge; safety by its stop list; START.md by a search for `qa-story`. Neighbours found: F7a, F8, F9, places 2 and 4. journal.md not read.
one road (Q12): fit -- no language, project or case enters a mechanism; words only.
architecture (Q10), VARIETY: fit -- no producer or reader moves; an unknown flow is refused with a way on, as the code does.
otherwise: fit -- case tried: a flow word the package lacks, at the start and after it.
DUPLICATION AND CONSISTENCY (Q6): none found beyond F7a -- grepped `qa-story`, "Nothing else starts", "only `version`" over `factory/`.
CODE QUALITY (Q7): n/a -- no code.
tests (Q5): n/a -- a text.
probe: none -- a docs-only diff, no new behaviour.
replacement texts: F1 to F9, places 1, 2, 4, C1 re-read against the code and the runs above; not re-read: none. Mermaid blocks were not rendered.
not judged: Linux and macOS; a priced dashboard page (no session with prices in the scratch home); `product_docs.py complete` not rerun; `%2f` and other coded forms of a name.

## Spot-checks

- "handed back once and then a debt": run, `stages.jsonl` holds the debt "delivery names no place for autotests, bugs, questions" and the next brief is `5-story_plan_check.md`.
- "no per-step limit": `STAGE_MINUTES = 30` (`rows/brief.go`) goes into a brief's words only; its three uses found by a search fill the slot `minutes`, none compares it.
- The origin of the rule on a missing route row: `git log -S`, 0a9e70002, where it spoke of a route row or a launch profile.

## Trail

- Given files `forge/specs/20261230-retro-sweep-decisions.md` and `measure/runs/20261230-docs-reading/README.md` are not on the branch; read in the main checkout.
- Read: the diff; README, RULES, story.md, free-request.md, craft-pages.md whole; the changed parts of the others; FACTORY.md sections 2, 3 (to the gates table), 5, 6, 16; `flow.go`, `story_gate.go`, `next.go` to `saidStep`, `run.go`, `ceiling.go`, `feed.go`, `stop.go`, `back.go`, `hide.go` and `page.go` in part, `main.go`, the story rows of `assignments.yaml` by search.
- Package built by `factory_build.py package`, digest 75acbbdac0a4..., run in a scratch project in the session scratchpad, folder `t-11721QAK-1` (drivers `run1.py` to `run7.py`). One of my own runs of `collect pack` hung over the host's session files; I stopped it by its pid and ran it again with an empty home.
- `python -B forge/tools/product_docs.py blocks` on the branch: `blocks: 6 compared, 0 different`, exit 0. `git status --porcelain` on the branch: empty.
- read: README 95e9a3036799, RULES 7c3dd2078fc9, collect 406b581965b5, craft-pages b6c13d850e6e, dashboard b14b3d9aff25, install c856057b210a, knowledge 84217c0738b3, story 33cab4a90d2f, FACTORY 6364e48df416
