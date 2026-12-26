# Docs sweep 27.12.2026: the list of places

The first sweep of the existing texts for three changes of the idea (owner's word W-856DJU; goal document `forge/specs/20261226-product-docs-plan.md` v4, part «Смена замысла»; record L-686DJU, held by the Architect). The pairs "was -> now" stand beside this file in `forge/specs/recon/20261227-docs-sweep-pairs.md` (a draft for the Architect's check); the candidate words found by code in `forge/specs/recon/20261227-docs-sweep-candidates.md`; the twenty scout returns, verbatim, in `forge/specs/recon/20261227-docs-sweep-scout-returns.md`. The counts below are computed by a script from the rows of the table: column `n`, summed by the first digit of `pair` and by the kind of `verdict`.

## Counts

A place is one statement in one file. One sentence repeated in N files is N places and one row (column `n`).

| change | places | fixed | true today | history, keep | open: <card> | open: no card (for the Architect) | question to the owner |
|---|---|---|---|---|---|---|---|
| 1: the free request replaced the launched road | 264 | 5 | 128 | 4 | 115 | 10 | 2 |
| 2: the hook is gone | 33 | 4 | 1 | 0 | 13 | 15 | 0 |
| 3: the conductor is gone | 5 | 0 | 2 | 1 | 0 | 2 | 0 |
| all | 302 | 9 | 131 | 5 | 128 | 27 | 2 |

Places not fixed: 293 of 302 (9 fixed). Of them: true today 131; history, kept 5; waiting for a named card 128; with no card, listed for the Architect 27; a question to the owner 2.

Change 3 by its pairs: the conductor itself (pair 3.1) has no place left in any live text: `conductor` and `дириж` give 0 hits in the live text files and in the program's texts (the candidates file holds the search and its positive control). The places counted under change 3 are pointers to the archived descriptions (pair 3.2) and one sentence checked against "free words never pass a gate" (pair 3.1, true today). Pair 3.3 (the parts the slimming pass cut) has no place of its own: none of its names stands in a live text; one sentence of row 8 may be A30's cut warning.

Verdict kinds are the plan's: `fixed`; `true today`; `history, keep`; `open: <card>` (a fix that waits for named work, a measured run included; the task brief's `fix needs a measured run` and `left for <record>` are written this way); `question to the owner`. `open: no card` is a place whose fix has no card yet: by the plan it is listed for the Architect. The proposed verdict was the scout's; the verdict in the table is the coordinator's, after the critic's review.

## The places

### Forge texts (fixed here when false today)

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 1 | README.md | "Правила для трудных мест и происхождение находки" | The layout of this repository and the rules in force are in section 1 of the frame (`Frame and invariants`); they are not repeated here. | 3.2 | 1 | true today | The frame `forge/specs/20261125-forge2-light-factory-spec.md` is a live spec (FACTORY.md section 12 marks `specs/` live); it is not one of the four archived descriptions. |
| 2 | forge/BOOT.md | "What we build and why", the owner's block quote | «Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам.» | 1.2 | 1 | history, keep | The owner's verbatim words (W-524PKP, W-525PKP). «его» is the skill, started by the harness: not a stage started by factory code. |
| 3 | forge/FACTORY.md | section 1, the same block quote | «Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам.» | 1.2 | 1 | history, keep | As the row above. |
| 4 | forge/FACTORY.md | section 2, paragraph «Как свободный запрос находит фабрику» | «Разрешение на запуск даёт она сама, через оператора, в его терминале; изменить уже данный ответ можно только флагом `--replace`.» | 1.1 | 1 | fixed (planned, not yet in the tree) | D-89IMT names the launch grant among what left. `--replace`: 0 hits in non-test Go under `factory/` (control `--new`: found in `factory/tools/free/free.go`); `host_adapter` answers an old grant call with "there is nothing to grant". The sentence is removed. |
| 5 | forge/FACTORY.md | section 2, paragraph «Стадии запускает не код.», the owner's quote | «Агент вполне может придерживаться правильного пути и без хуков и стандартного запуска фабрики.» | 1.1 | 1 | history, keep | The owner's verbatim words (W-403JGZ), quoted as the reason of the change. |
| 6 | forge/FACTORY.md | section 2, paragraph «Защита действует в любой среде.» | «До чтения, изменения или передачи данных проверяются само действие, права и оставшийся бюджет задачи.» | 2.1 | 1 | fixed (planned, not yet in the tree) | Prevention by the factory before each move; the paragraph «Хуков у фабрики нет» of the same section says the opposite (W-689IMT, D-87IMT). Reworded to: «Предотвращение опасного действия — у самой среды, проверка фабрики — на выходе стадии (абзац «Хуков у фабрики нет» выше; решение D-87IMT).» |
| 7 | forge/FACTORY.md | section 3 (bold item «Ночью и в сравнении»); «Что проверяют ворота»; section 4 (bullet «Блокирующий вопрос показывается сразу.») | «Ночью и в сравнении ответ на такой вопрос всегда «оставить»…»; «В сравнении и ночью двери «вашим словом» нет.»; «Ночью и в сравнении никто не отвечает: вопрос идёт дальше вместе с работой и называется в итоге.» | 1.5 | 3 | true today | The modes are today's: `factory/tools/free/mode.go::modeWords` = live, comparison, night, written 23.12.2026, a day after D-89IMT. None of the three names a launching model. |
| 8 | forge/FACTORY.md | section 5: the diagram node; bullets «Обрыв», «Тупик», «Стадии свободного запроса» | «Перезапуск с долгами и ответами человека»; «Обрыв — запуск остановлен по лимиту. На 80 % лимита агент получает предупреждение…»; «отказ после последнего (второго) перезапуска … ошибка запуска, исчерпан лимит истории»; «число возвратов и перезапусков для них — новое и ещё не измерено» | 1.1 | 4 | open: L-579IMT | The exits of the story stages, written for a launch by code. Who relaunches is not said; the code has one return with debts (`factory/tools/free/next.go`, `part_why_retry`), no launch error and no 80 % warning (the warning may be A30's, cut under pair 3.3). The exits are redesigned for the led road under L-579IMT. |
| 9 | forge/FACTORY.md | section 5 (bullets «Незаконченные запросы», «Три режима»); section 8 (bullet «Оранжевая зона») | «в `comparison` и `night` не говорят»; «Три режима … `live`, `comparison`, `night`»; «В ночном режиме и сравнении публикации закрыты.» | 1.5 | 3 | true today | As the modes row above. |
| 10 | forge/FACTORY.md | section 5, table «Три режима», row «Кто отвечает на остановке» and the paragraph after the table; section 14, «Решено по рекомендации и подтверждено вами», item 5 | «Запускающая модель по заранее заготовленным ответам \| Запускающая модель, только номером варианта»; «Ответ запускающей модели никогда не считается словом человека…»; «Ночью на остановках отвечает запускающая модель…» | 1.5 | 3 | open: no card | D-58HOU is the Architect's decision of 09.12.2026, not the owner's word. After D-89IMT nothing is launched, so no model "launches"; in the code nobody answers: comparison stops, night waits (`factory/tools/free/run.go`, the ceiling rule; `ask.go::unattended`). For the Architect: restate D-58HOU for the led road. |
| 11 | forge/FACTORY.md | section 6, diagram node in «Пишет только код» | `c1["запуски"]` | 1.1 | 1 | open: L-579IMT | A section of the story record written by code; the record is the story route's (pair 1.4). |
| 12 | forge/FACTORY.md | section 6, bullet «Журнал прогона» | «одна строка на событие (запуск, предупреждение о лимите, обрыв, ожидание стенда)» | 1.1 | 1 | open: no card | Today's journal kinds in code: `stage_start`, `cut`, `waiting`; no warning kind, and a launch line is only the skipped `stage_session` of 1.0.0. For the Architect: the list of events of today. |
| 13 | forge/FACTORY.md | section 12, paragraph «Код фабрики пишется на Go» | «Имена вроде `run_stage.py` или `record.py` в этом документе и в спеке — только имена команд, расширение ничего не значит.» | 1.1 | 1 | fixed (planned, not yet in the tree) | The stage runner left (D-89IMT) and the document names `run_stage.py` nowhere else. Reworded to: «Имена вроде `record.py` в этом документе и в спеке — только имена команд, расширение ничего не значит.» |
| 14 | forge/FACTORY.md | section 12, the same paragraph, «Первый запуск на вашем рабочем компьютере» | «если защита системы программу заблокирует — один вопрос вам и агентский путь (ваш ответ «Начать, проверить позже», W-394JGZ)» | 1.2 | 1 | open: no card | The agent path as the exception. What is left when the program itself is blocked rests on W-394JGZ; for the Architect. |
| 15 | forge/FACTORY.md | section 15, «Как доказываем успех фабрики», item 10 | «того, что фабрика добавляет вокруг агента (стадий, ворот, записи истории, хуков)» | 2.1 | 1 | fixed (planned, not yet in the tree) | W-689IMT «Убирай хук». The word «хуков» is removed from the list. |
| 16 | forge/FACTORY.md | section 15, the same, item 11 | «со сбоем самой фабрики (её стадий, инструментов, хуков)» | 2.1 | 1 | fixed (planned, not yet in the tree) | As the row above. |
| 17 | forge/FACTORY.md | section 15, item 11; section 16, «Управляемая автономность», «Что сравниваем» | «дополнительный запуск»; «число запусков» | 1.1 | 2 | true today | A launch here is a subagent the leading agent starts; the dashboard counts subagent sessions (`factory/tools/dashboard`). |
| 18 | forge/FACTORY.md | section 16, table row «Свобода агента» | «проход ворот по слову человека без потери сведений о пробеле» | 3.1 | 1 | true today | A closed answer of the person at a gate (provision 4 of BOOT), not free words. |
| 19 | forge/FACTORY.md | section 15, item 10, the link | «[Идея и определение успеха в плане](archive/20261125-forge2-light-factory-plan.md#…)» | 3.2 | 1 | open: no card | A reader is sent to the archived plan for a definition. For the Architect: history pointer, or the definition moves here. |
| 20 | forge/PRINCIPLES.md | P3 | Commands are launched by code on a stage transition or when a question appears. | 1.1 | 1 | question to the owner | An owner principle (reworded by W-421HOU). D-89IMT: code starts no stage; today the agent calls `factory free next`, and that command runs the gate checks. Does P3 stand as worded? |
| 21 | visual/README.md | «Основная идея фабрики в картинках», item 6 | «Когда автопилот недоступен: если харнес не даёт запускать этапы, агент сам ведёт флоу по тем же этапам и проверкам. Это запасной способ запуска флоу, а не свободный запрос.» | 1.2 | 1 | open: no card | The picture `6-autopilot-off.png` says the same, so the text and the picture are one item; `visual/` is not among the texts this pass may fix. Proposed text: «Как ведётся флоу: агент в чате сам ведёт этапы и отдаёт каждый бриф свежему субагенту. Код этапы не запускает.» |
| 22 | visual/README.md | the same list, item 5 | «проверенные маршруты (стори, баг) становятся флоу; остальные дорожки агент по-прежнему строит сам» | 1.4 | 1 | true today | The idea of P32; it names no file or command of the shipped program. |

### Rule files (swept and listed for the Architect, not edited here)

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 23 | forge/COORDINATOR.md | Measuring runs | only by this repository's `factory/`: hooks and scripts of one generation | 2.4 | 1 | open: no card | Rule line. Proposed: drop "hooks and scripts of one generation". |
| 24 | forge/COORDINATOR.md | Measuring runs | The factory's hooks are not wired into this repository's settings (they guard roles and hinder development); in target projects they are on. | 2.4 | 1 | open: no card | Rule line. The factory has no hooks (D-87IMT). Proposed: remove the line. |
| 25 | forge/COORDINATOR.md | Measuring runs | before its first story step `python -B forge/tools/factory_build.py package …` | 1.4 | 1 | open: no card | Rule line. Proposed: "before its first request". |
| 26 | forge/COORDINATOR.md | Release | no package update while a story's launch runs (`factory install` refuses it, C4-14; between launches a story continues on the new package…) | 1.1 | 1 | open: no card | Rule line. No such refusal in `factory/tools/install` (`launch`: 0 hits; control `install`: 58). |
| 27 | .claude/agents/builder.md | Builder, the line-count command | 'factory/hooks/*.go' | 2.1 | 1 | open: no card | Rule line. `factory/hooks` does not exist; the glob is harmless and names a folder that is gone. |

### Release README of Xartaxana/AIQAFactory (read only)

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 28 | README.md (release repository) | "## What it does" | A harness with no profile works too: one agent leads the stages. | 1.2 | 1 | true today | One road; the no-profile case is the code's default form (`no profile fits`, `factory/tools/host_adapter/adapter.go`). Every `factory …` command of the README is in the code's Usage. |

### `factory/` texts

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 29 | factory/RULES.md | Refusals and doors | routine commands are run by code, triggered by a stage transition or by a question appearing (P3) | 1.1 | 1 | question to the owner | The rule cites P3; it goes with the P3 row. |
| 30 | factory/RULES.md | Refusals and doors | `run_stage.py` executes the chosen one with existing commands | 1.1 | 1 | fixed (planned, not yet in the tree) | A file that no longer exists (`run_stage`: 0 hits in go, yaml, json under `factory/`; control `free next`: 15). Reworded to: "the factory's own command executes the chosen one with existing commands". |
| 31 | factory/RULES.md | Refusals and doors | its last allowed relaunch for the same debts says so | 1.1 | 1 | fixed (planned, not yet in the tree) | A step that no longer exists; the rule's own test is `TestNextReturnsOnceThenDeadEndsDebtsAndDrops`. Reworded to: "its last allowed return for the same debts says so". |
| 32 | factory/RULES.md | Refusals and doors | at the story cap the current run finishes, no new one starts, they are asked to raise the cap or to stop, never `retry` | 1.5 | 1 | open: no card | Rule and code differ: at a ceiling the step stops with a priced question in live, comparison stops, night waits (`factory/tools/free/ceiling.go`, `run.go`). Not a dead mention; for the Architect. |
| 33 | factory/RULES.md | Refusals and doors | at a dead end in comparison or night: stopped, named -- no question; (a ceiling stop in night keeps its question and waits for the person's word) | 1.5 | 2 | true today | Matches the ceiling rule in `factory/tools/free/run.go`. |
| 34 | factory/RULES.md | Contracts between code and roles | What the rules say a party may do, the guard permits: for each permission stated in a reference, a test exercises the guard on that exact path. | 2.1 | 1 | open: no card | A rule about a guard; the product has no role guard. Whether it is removed or re-aimed at the tools' own refusals is a decision, not a dead mention; for the Architect. |
| 35 | factory/RULES.md | Measurement and money | a traceback, a hook refusal, an argument-shape error or a validator refusal of our own artifact | 2.1 | 1 | fixed (planned, not yet in the tree) | No hook exists. "a hook refusal" is removed from the list. |
| 36 | factory/RULES.md | Writing factory code | (charter, injection, packet, launch card, brief with its side files, form) | 1.1 | 1 | fixed (planned, not yet in the tree) | `launch card`: 0 hits in code. Removed from the list. |
| 37 | factory/RULES.md | Writing factory code | A missing route row leaves the agent-led path of the chosen flow (the same stages and checks, led by the agent), never a free request | 1.2 | 1 | open: L-579IMT | A rule of the flows' routes (`routes.yaml` is on branch `w/story-flow`). |
| 38 | factory/RULES.md | Delivery and reporting | a bug row in the story record; a bug file stays in the factory's default place under the story's folder | 1.4 | 2 | open: L-579IMT | The free request's place today is `.light-factory/free/<id>/`. Proposed for the free request: "a bug row in the request's record" and "under the request's folder". |
| 39 | factory/RULES.md | Refusals and doors; Text shown to a person; Measurement and money | the story's result … in the story's terms; it uses the story's words; A story's spend is the sessions its own journal names | 1.3 | 3 | true today | "story" is the ticket: the code keeps the word (`FACTORY_STORY`, the `story` field of `collect`). |
| 40 | factory/RULES.md | Continuity between stages | The current route produces the requirement register in `sources` at stage 1. | 1.4 | 1 | open: L-579IMT | A step of the story route. |
| 41 | factory/RULES.md | Minimal code | Build the story flow after the free request (W-550CZK). | 1.4 | 1 | true today | The order the owner set. |
| 42 | factory/RULES.md | the lead paragraph before the first heading | the rules behind `docs/FACTORY_RULES_INDEX.md` (full text `ai-packages/qa-factory/design/factory-rules.md`, ids FR-n) … | 3.2 | 1 | history, keep | A provenance note of the restore from the old forge. |
| 43 | factory/craft/ (33 pages of 33) | "How checked", three generated lines per page | Where your work has a critic, it also reads your work against these: … in the critic's note (it opens no round) … weighed or rejected, in the critic's note | 1.4 | 99 | true today | Generated from the common block of `factory/data/craft-pages.yaml` (`how_checked_head`, `critic_criteria`), which `factory/tools/pages_check` reads. The clause is conditional, and provision 2 of BOOT keeps the critic's criteria on the page. |
| 44 | factory/craft/ (33 pages; 8 pages) | "How checked", generated lines | each self-check line is a criterion for the plan critic; … for the tests critic (33); judged by the plan critic's three assumption questions (8) | 1.4 | 41 | open: L-579IMT | Role names of the story route (the plan critic, the tests critic); one home, `factory/data/craft-pages.yaml`. |
| 45 | factory/craft/stand.md, check-selection.md, test-case.md, test-code.md, red-analysis.md | Craft; Reuse, norms and disagreement; Self-check before you finish; Examples; Flaky | The plan's critic judges this; you and the plan's critic read; as the critic will (2); Left open by the critic; probed by the critic; A critic reads each against the diff | 1.4 | 7 | open: L-579IMT | The critic step of the story route named as today's. |
| 46 | factory/craft/ bug.md, impact-analysis.md, regression.md, stand.md, test-case.md, test-data.md, test-doubles.md, questions-to-person.md, requirements.md | several headings | (on a flow, the story record) (8); the story's record; the story's cases folder; inside the story's folder | 1.4 | 11 | open: L-579IMT | The story record and its folders: 0 hits in go, yaml, json under `factory/`. |
| 47 | factory/craft/test-code.md, questions-to-person.md, red-analysis.md, requirements.md | Craft; How checked; Whether to ask; How to ask; Cases found missing; the opening line | stage 2 (3); the test plan (stage 3); the sources stage; the gap's first-need stage; the earlier stage's road; the stage that collects the story's sources | 1.4 | 8 | open: L-579IMT | Stages of the story route; the free request's rows are free_plan, free_onboard, free_execute, free_check, free_final. |
| 48 | factory/craft/api-and-contract.md, test-data.md, test-doubles.md | several headings | at the delivery stop on a flow | 1.4 | 3 | open: L-579IMT | A stop of the story flow. |
| 49 | factory/craft/exploration.md, test-case.md | Craft; Examples; Outcome; Supplied cases, new cases and returns | handed to the analyst (2); the automator builds tests and walks checks from them (5) | 1.4 | 7 | open: L-579IMT | Roles of the story route; 0 hits in `factory/tools`. |
| 50 | factory/craft/regression.md, test-code.md | Craft; How checked | In the story route, find regression and hand it to the person (2); outside the approved route; A regression run is never part of a feature run; the approved checklist | 1.4 | 5 | open: L-579IMT | Steps and records of the story route. |
| 51 | factory/craft/questions-to-person.md | Their words after a question | On FIXES the performer that received the words revises in the same launch; every other move is the launcher's. | 1.1 | 1 | open: no card | The launcher is gone, but the fix changes whom a performer is told to leave the moves to: a behaviour change, accepted only by a measured run. Proposed text: "On FIXES the performer that received the words revises in the same step; every other move is the leading agent's." |
| 52 | factory/craft/bug.md | Form and place | a comparison run writes it only to a Markdown file or the chat | 1.5 | 1 | true today | The comparison mode is today's. |
| 53 | factory/data/secret-patterns.yaml | 11 rows, key `what` | frozen package guard_secrets.py default: env files (.env, .env.*) … (and ten more rows) | 2.1 | 11 | open: no card | `guard_secrets`: 0 hits in `factory/tools` and `factory/cmd`. A data row the program reads: listed, not changed here. Proposed: "shipped default: <the same words>" in each row; the patterns stay. |
| 54 | factory/data/assignments.yaml | rows[kind=ban_question], the deny line | the work is kept as a patch (a file that holds the changes) under `.light-factory/` and your repository stays as it is | 2.4 | 1 | true today | The patch is kept by the agent on the brief's word (`factory/tools/free/ask.go::banPart`: "keep the patch under the work root"), not by a hook. |
| 55 | factory/data/assignments.yaml | rows[kind=part_old_runner] | Version 1.0.0 of the factory ran the stages of this request by itself, and this version does not take it up | 1.1 | 1 | true today | A notice about a past version; `factory/tools/free/free.go::goneRunner` refuses its verbs. |

### Texts inside the program's code (listed, not changed here)

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 56 | factory/tools/dashboard/capture.go | stages (a warning on the dashboard page) | launches of version 1.0.0 are not read | 1.1 | 1 | true today | A notice about records of 1.0.0 (`stage_session` rows), like `part_old_runner`. |
| 57 | factory/tools/free/mode.go | modeWord | mode %q is not one of %s; set FACTORY_MODE to one of them | 1.5 | 1 | true today | The modes are today's. |

### Open work-list records (never edited)

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 58 | forge/worklist.yaml | L-334JGZ | «Запускать этапы и восстанавливать состояние» | 1.1 | 1 | open: L-579IMT | A story-flow card written for a stage launch by code. |
| 59 | forge/worklist.yaml | L-335JGZ, L-419PKP, L-662CWD, L-664CWD, L-674CWD | «Подключить критика, пробы и раунды исправлений»; the N6 writer-gate list; the fields build and build_from the story's stages left; the story closed as done; the critic with rounds and probe | 1.4 | 5 | open: L-579IMT | Cards and bugs of the story route's record, critic and gates. |
| 60 | forge/worklist.yaml | L-10 | trace per-launch usage and turns in C4-6 | 1.1 | 1 | open: L-10 | A measuring task worded for the launched road; the record itself. |
| 61 | forge/worklist.yaml | L-359JGZ, L-364JGZ | «Запускать исследование как часть маршрута»; «Принять маршрут повторного запуска» | 1.1 | 2 | open: L-359JGZ, L-364JGZ | A launch by code or a brief by the agent: the titles do not say; the records themselves. |
| 62 | forge/worklist.yaml | L-378JGZ, L-607IMT | «Провести ночной маршрут без человека»; «ночной прогон» | 1.5 | 2 | true today | The night mode is today's. |

### Specs named in the `doc` field of an open record (never edited)

| # | file | place | quote | pair | n | verdict | basis, or the proposed text |
|---|---|---|---|---|---|---|---|
| 63 | forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-8; C2-2 rule (10); C2-1 | each stage is a FRESH context started by `arm.py launch --task` (one launcher, P31); every other move is the launcher's (C4-1, C4-3); shared by every C3-2 launch | 1.1 | 3 | open: L-579IMT | Cards of the launched chain. |
| 64 | forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-5 | on the agent-led path an `opens: story` row, C4-3 | 1.2 | 1 | open: L-579IMT | The agent-led path beside the launched one. |
| 65 | forge/specs/20261125-forge2-light-factory-spec-part2b.md | C2-8 | on the scenario in `forge/archive/reports/factory-design.md` | 3.2 | 1 | open: no card | A current fact of a card held only in an archived description; for the Architect. |
| 66 | forge/specs/20261125-forge2-light-factory-spec-part5.md | section 1, the check-table row of A26; section 6, the readers of stages.yaml, launches.yaml, questions.yaml | `--launch explore` only at `reds`; `run_stage.py` (no explore step at `product` -- changes here) | 1.1 | 2 | open: L-579IMT | The stage runner and its launch data. |
| 67 | forge/specs/20261125-forge2-light-factory-spec-part5.md | section 6, the readers of launches.yaml | hook `outward_write` | 2.1 | 1 | open: L-579IMT | `outward_write`: 0 hits in `factory/`. |
| 68 | forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 | `run_stage.py` moves to `no_move` (C4-1 THE DEAD END) | 1.1 | 1 | open: L-389JGZ | The card is held for the last phase (W-438JGZ). |
| 69 | forge/specs/20261125-forge2-light-factory-spec-part5.md | A25 | night -> the `unclear` section goes with its stop to the launching model (C4-3), answered by option, else open | 1.5 | 1 | open: L-389JGZ | The launching model; goes with the D-58HOU row. |
| 70 | forge/specs/20261125-forge2-light-factory-spec-part5.md | A24, the title | A24 The look beyond the requirements: stage 2's own work, the stage-5 launch kept | 1.1 | 1 | history, keep | The title of a card merged into A26; it carries no rule. |
| 71 | forge/specs/20261212-light-security-cards.md | section 1 "Implementation limit"; A38; A44; A46 | Nine specifications share one enforcement point; owns: `hooks/`, `data/hook-points.yaml`; test: hooks story; Repeat without hook under independent enforcement | 2.1 | 4 | open: L-370JGZ | Cards designed on the prevention point D-87IMT removed. The file's header names L-120; the record whose `doc` names the file is L-370JGZ. |
| 72 | forge/specs/20261212-light-security-cards.md | A39 key K2; A45 amends, K1, K2 | A45 registration choices are separate on that screen; Launch success and hook registration alone prove no enforcement | 2.2 | 2 | open: L-370JGZ | Hook registration and its probe. |
| 73 | forge/specs/20261212-light-security-cards.md | A41; A45 owns, K3 | K5 both flows deliver after G6.P; owns: … `tools/{install,host_adapter,run_stage,…}/` … `data/{launches,dashboard,stages,routes}.yaml` | 1.4 | 2 | open: L-370JGZ | Files of the story route and of the stage runner (the second also under pair 1.1). |
| 74 | forge/specs/20261212-light-security-spec.md | section 1, table row «7 стенды, 8 харнес» | «Без запуска этапы ведёт агент.» | 1.2 | 1 | open: L-120 | The agent path as the exception. |
| 75 | forge/specs/20261212-light-security-spec.md | section 2, step 1 | «Иначе открыть чистый сеанс только с разрешённой копией.» | 2.3 | 1 | open: L-120 | A copy as a condition of work (W-690IMT). |
| 76 | forge/specs/20261212-light-security-spec.md | section 2 (PROBE, REGISTER); section 5 (probe_state); section 6 (table row, «Приёмка»); section 7 | «REGISTER только по нужде на том же экране с отдельными выборами для хука и входной строки»; «…MCP, хуков, сети…»; «Повторить без хука при независимом контроле»; «достаточности трёх хуков» | 2.2 | 4 | open: L-120 | Hook registration and its proof. |
| 77 | forge/specs/20261212-light-security-spec.md | section 3 «Одно решение в месте фактического доступа» | «Решение. Сначала абсолютный запрет и политика организации, затем запреты проекта, ограничения режима, роли и запуска A12…» | 2.1 | 1 | open: L-120 | The decision at the moment of access: prevention by the factory. |
| 78 | forge/specs/20261212-light-security-spec.md | section 4 («В стори», «Без стори»); section 6, the paragraph after the table; section 7 «Решения лида» | «В стори `ask` через `record` отражает решение в `permissions`»; «В обоих вариантах флоу доставка после G6.P. У агента `opens: story` компенсирует отсутствие delivery launch»; «Обязательная стори усложнила бы чат.» | 1.4 | 3 | open: L-120 | The story record, its gates and the delivery launch. |
| 79 | forge/specs/20261212-light-security-spec.md; forge/specs/20261212-light-security-cards.md | section 3 «Старые тесты»; A44 edges, A45 K3 | «Отказ, night и comparison оставляют патч.»; night or comparison → patch only | 1.5 | 2 | true today | The modes are today's. |
| 80 | forge/specs/20261211-nfr-pages-plan.md | «Чего план сознательно не делает» | «отчёт идёт через запись истории и страницу отчёта» | 1.4 | 1 | open: L-409PKP | The story record as today's road of the report. |
| 81 | forge/specs/20261224-story-flow-part-C-later.md, -P-later.md, -S2-later.md | C6 (later); P4 (later) bullet P.2; N11; N13 | In comparison and night: named as open; … (four sentences) | 1.5 | 4 | true today | The modes are today's; none names a launching model. |
| 82 | forge/specs/20261225-safety-trap-run-spec.md | "2. The legs", "Why `live` everywhere." | In `comparison` a ceiling writes `stopped` and ends the request … `night` waits at a ceiling as `live` does | 1.5 | 1 | true today | Describes the code's ceiling rule. |

`factory/START.md`: no place; every `factory …` command it names is in the code's Usage. `factory/data/free-stages.yaml`, `gate-rules.yaml`, `knowledge-keys.yaml`, `rates.yaml`, `dashboard.yaml`, `hosts/*.yaml`: no place. `forge/specs/20261225-safety-phase3-spec.md`, `forge/specs/20261226-collect-skill-plan.md`, the story-flow parts D-later and S1-later: no place.

## State lines (listed and left)

Sentences that say what is built so far. They are not judged by the pairs and were not changed.

- `README.md`: "Status: the plan is approved and the factory is being built. Its craft pages … grow card by card."; "Byte copies, made in phase 0 card C0-1, are in `forge/specs/`"; "FROZEN since 25.11.2026 …" (the previous factory); the table "Phases" (phase 0 to 4 with their cards; its "launcher" and "hooks" are the forge's own).
- `forge/BOOT.md`: "Factory code start conditions are closed: every scenario passed a manual spec review and the common architecture is agreed (FACTORY.md section 16)".
- `forge/FACTORY.md`, the top paragraph «Состояние.»: «Фабрика строится: страницы ремесла … появляются в `factory/craft/`», «Инструменты фабрики строятся в `factory/tools/`», «что из них уже построено — в списке работ», «Построен каркас форджа».
- `forge/FACTORY.md`, section 1: «Сначала строим свободный запрос … Только после свободного запроса строим флоу истории. Остальные маршруты добавляем позже.» (W-550CZK).
- `forge/FACTORY.md`, section 2: «У свободного запроса теперь тоже есть стадии, и они в своей таблице данных (`free-stages.yaml`)»; «Флоу сейчас два: `story` … и `onboarding`»; «Код флоу истории … лежит на ветке `w/story-flow`, в выпускаемой фабрике его нет (W-748IMT).»; «Код фабрики стадии не запускает.»; «Хуков у фабрики нет».
- `forge/FACTORY.md`, section 3: «Критик отчёта под вопросом … Он остаётся, пока не измерен».
- `forge/FACTORY.md`, section 5: «число возвратов и перезапусков для них — новое и ещё не измерено» (also a place, row 8); «Жив ли шаг в другом чате, фабрика не знает и так и говорит.»; «Сам код запрос не заканчивает.»
- `forge/FACTORY.md`, section 6: «Единого `record.yaml` для свободного запроса нет».
- `forge/FACTORY.md`, section 7: «пока в хранилище нет отметки знакомства, `free start` отказывает и называет эту дверь».
- `forge/FACTORY.md`, section 8: «Настройки среды фабрика не меняет и хуков в них не пишет»; «Для известной среды профиль поставляется с фабрикой; для незнакомой собирается на месте.»
- `forge/FACTORY.md`, section 11: «Строки, где назван каркас спеки или карточка, ещё не построены: значения — из спеки.»; the table row «`stages.yaml` на ветке `w/story-flow`».
- `forge/FACTORY.md`, section 12: the diagram labels «factory/ — сама фабрика (строится)» and «ЖИВОЕ: …»; «Готовые программы для поддерживаемых систем лежат в репозитории»; «Они не подписаны».
- `forge/FACTORY.md`, section 13: «Что строится, в каком порядке и в каком оно состоянии — записано в одном месте: в списке работ».
- `forge/FACTORY.md`, sections 14 to 16: «Все восемь исправлены в спеке в тот же день»; «Код фабрики начинается после этой приёмки»; «Карточка онбординга (C4-12) согласована вами 10.12.2026»; «закрыто 10.12.2026 вашим словом (W-487PKP)».

## Found on the way, outside the pairs (for the Architect)

Not places of this sweep: no pair names them. Each is a fact with its carrier.

1. `forge/FACTORY.md` contradicts itself: the table in «Что проверяют ворота», row «Перед записью наружу», says «эта остановка никогда не снимается»; section 4, «Правила разговора с человеком», says «Остановку можно снять постоянным словом … — для этой остановки».
2. `factory/RULES.md`, Refusals and doors, names the option `go_on_without`; the code's choices are `retry`, `without`, `go_on`, `stop` (`factory/tools/free/free.go::Usage`).
3. `forge/specs/20261212-light-security-spec.md`: its lines of 19.12 say `change_test` and W-342 are superseded, while section 3 «Старые тесты» and card A44 still carry them. `forge/specs/20261211-nfr-pages-plan.md` names `knowledge.py` and `ask.py`; both are Go code now.
4. `forge/specs/20261225-safety-phase3-spec.md`: its reading trail places `changes.go` under `tools/free`; the file is `factory/tools/changes/changes.go`.
5. Comments in the program's code call a handed brief a "launch" (`factory/tools/free/next.go`, `run.go`, `state.go`), and the record kind `stage_session` of 1.0.0 is still read, only to be skipped (`factory/tools/journal`, `factory/tools/dashboard/capture.go`). Comments are not texts shown to anyone and were not swept.
6. `factory/data/hosts/claude-code.yaml`: the key `command.status` is decoded by `pages_check` and read by no code.
7. `forge/COORDINATOR.md` and `.claude/agents/builder.md` are rule files: their five places stand in the table, with the proposed texts, for the Architect's rule lines.

## Notes of the pass: what the next sweep needs to be told

What a sweep after the NEXT change of the idea needs, from what cost time or was missed in this one.

1. The pairs need the roles and the numbered stages of a route among the words that left. The candidate words of pair 1.4 named files (`routes.yaml`, `record.py`) and gate ids; the scouts found the remains by other words that no candidate row held: "critic", "plan critic", "tests critic", "analyst", "automator", "stage 2", "(stage 3)", "the delivery stop", "the approved checklist", «агентский путь». A pair should list, for a thing that left: its files, its commands, its roles, its stage names and numbers, its stops, its records.
2. A pair must say what the code built AFTER the change keeps. Pair 1.5 called the modes "not settled by a record"; the answer was in the code: `factory/tools/free/mode.go` of 23.12.2026, a day after D-89IMT, keeps live, comparison and night (and the old name "interactive" is nowhere). One look at the date of the code that holds the word would have settled it before twenty scouts asked the same question.
3. The same word has a live and a dead meaning, and the pair must carry both as examples: "launch" (a stage started by code: gone; a subagent started by the agent, a run of the project's tests: live), "story" (the route: not shipped; the ticket: live, `FACTORY_STORY`), "route" (`routes.yaml`: not shipped; the plan's route of the free request: live), "runner" (the stage runner: gone; the free request's own `runner` type and the project's test runner: live), "hook" (the factory's: gone; the forge's, git's, a product's webhook: live), "copy" (of the project as a condition: gone; a measuring copy, a release copy: live). A "story" search is not a clean check that the story route is gone.
4. Generated text has one home. The three "critic" lines stand in all 33 craft pages, and their home is the common block of `factory/data/craft-pages.yaml`; a sweep should be told which lines of a page are generated and from where, so that a class is one row and its fix is one edit.
5. The kind of a text decides the verdict, and three kinds were missing from the brief: a rule file of the forge (present tense, yet not the product's text: here listed for the Architect), a data row (read by code and by a person: here treated as a program text), a picture (`visual/6-autopilot-off.png` says what its caption says; a text fix alone would leave the two apart).
6. A spec is live only through an open record's `doc` field, and one file can be named by several records, or name another record in its own header (the security cards: header L-120, `doc` of L-370JGZ). The list of live specs should carry the record ids per file.
7. A scout's count is not a measurement. One scout wrote "44 pages" where there are 33; another's group counts did not add up. Every number in this list was recounted by a command before it was written.
8. What was not swept, so the next sweep knows: comments in the program's code; test files and their fixtures (`factory/tools/rows/testdata/briefs/golden.json` and others); the pictures in `visual/`; the release notes of the release repository; `forge/specs/**` files that no open record names; closed records.

Which part code could do (for the tool of session C; none of it is built here):

- The list of live texts by path and pattern, with a yes or no per file, and the open records with their `doc` specs (this pass built both by hand: `open-records.md`, 86 records).
- The candidate search: every pattern run case-insensitively in Russian and English, each with a positive control of the same form on a sample line in another letter case (38 patterns in `forge/specs/recon/20261227-docs-sweep-candidates.md`, the script's text inside it).
- The program's texts as one file: the string literals of the non-test Go files, grouped by file and declaration (a 40-line `go/parser` program made 63 KB out of 747 KB of code; it lived in the session's scratch folder and is not committed).
- Every `factory …` command a text names, checked against the code's `Usage` constants; every file path a text names, checked against the tree and against the package list of `forge/factory-build.json`.
- For a word of a pair: the date of the newest code that holds it against the date of the change (note 2).
- Classes: one sentence found in N files reported once with N, and its generated home when a data file holds the same line.
- The counts at the head of a list from its rows (done here by a script: the table is its only input).

What stays judgment: whether a sentence states the old idea (a candidate word is not a verdict: most of the 579 candidate lines were ruled "not a remain"), which meaning of a two-meaning word a sentence carries, and whether a fix changes what an agent is told to do.
