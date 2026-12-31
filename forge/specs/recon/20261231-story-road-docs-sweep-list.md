# The sweep after the verdict on the story: list of places (31.12.2026)

Record L-768HIC, procedure D of `.claude/skills/product-docs/SKILL.md`, step 3. Pairs: `20261231-story-road-docs-sweep-pairs.md`. The places
come from three scouts (their digests stand beside this file, `-scout-factory-md`, `-scout-forge-texts`, `-scout-specs`), the two designers
and the Lead's own search; the verdicts are the Lead's. A quote is the text before the sweep. Verdicts: `fixed`, `true today`,
`history, keep`, `open: <card>`, `question to the owner`.

## A. forge/FACTORY.md

### Head and Состояние

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A1 | title lines | «Написан 09.12.2026 по чистой спеке» with no word on the package | P1 | fixed | says the story's sections were written anew on 31.12.2026 by the package |
| A2 | text | «Фабрика строится»; «Всё ниже, кроме страниц и данных, — то, что говорит спека» | P1 | fixed | the free request, onboarding and the story are built; an intent is called an intent |
| A3 | text | «Несколько решений принято без вашего слова … подтвердите его целиком» |  | fixed | the owner confirmed all five on 10.12.2026 (W-484PKP); found by the critic, with the same words in section 5 |

### 1. Что это такое

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A4 | text | «например маршрут истории (раздел 3)» | P1 | true today | "маршрут истории" is still a route (`runs_on: story`). |
| A5 | text | «вместо кода запускает каждую стадию» | P1 | true today | Generic stage word, live for the free request. |
| A6 | items 1, 2 | «Стадии со свежим контекстом»; «между стадиями» | P1 | fixed | steps |
| A7 | item 3 | «пока необходимое не сделано или человек не разрешил пройти, стадия не закрыта» | P4 | fixed | one return, then a debt |

### 2. Кто выбирает путь и кто ведёт флоу

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A8 | text | «в своей таблице данных (`free-stages.yaml`), не среди стадий истории» | P1 | fixed | Story steps now sit in `free-stages.yaml` with `runs_on` (the doc's own §3 says so). |
| A9 | text | «Флоу сейчас два: `story` — обычная история (шесть стадий 1–6, ворота, остановки» | P1 | fixed | Six numbered stages are the Was. |
| A10 | (same) | «Остаются стадии, страницы ремесла, проверки выхода и шаг критика» | P2 | true today | Critic still stands, at story_check, as critic of the work. |
| A11 | (same) | «Только после свободного запроса строим флоу истории» | P1 | fixed | Story is already built on the free road (`--flow story`). |
| A12 | (same) | «В стандартном маршруте истории фабрика регресс находит и передаёт человеку» | P9 | true today | P9 as corrected: the report lists the regression, nobody runs it |
| A13 | (same) | «Код прежнего флоу истории … лежит на ветке `w/story-flow`» | P1 | true today | Described as old code on a branch; matches Now. |
| A14 | text | «Подходящий флоу агент запускает из чата, только если цель и объём просьбы совпадают» | P1 | fixed | a story starts by `qa-story` alone (factory/docs/story.md, Starting one); found by the designer |
| A15 | quote of W-627LOQ | «дальше фабрика решает флоу стори это или свободный запрос» | P1 | history, keep | the owner's words, verbatim; the sentence after them says that today the person chooses by the command |
| A16 | table, row Флоу | «или агент из чата, когда цель и объём совпадают со всем флоу» | P1 | fixed | as above |
| A17 | Стадии запускает не код | «критик — тот же агент, отдельным проходом по странице критика»; «общая часть спеки — её «каркас»» | P2 | fixed | the leading agent does the step and says it was not independent |
| A18 | Флоу сейчас два | «одна стадия `onboard`» | P1 | fixed | the row is `free_onboard` |

### 3. Маршрут истории: шесть шагов

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A19 | Маршрут истории: шесть стадий (heading) | «Маршрут истории: шесть стадий» | P1 | fixed | Heading names the Was. |
| A20 | («Что есть в пакете сегодня») | «История идёт на дороге свободного запроса» | P1 | true today | kept in substance, the section is written anew |
| A21 | («Что есть в пакете сегодня») | «решение за вами в разговоре о релизе 2.0.0» | P1 | fixed | Owner's verdict of 31.12 is given (W-1032EIN, D-182EIN per pairs file); doc still says pending. |
| A22 | («Что есть в пакете сегодня») | «Раздел ниже описывает проект до неё» | P1 | true today | kept in substance, the section is written anew |
| A23 | (mermaid) | «1. Источники и понимание» | P1 | fixed | Numbered stage; step `story_sources` is live. |
| A24 | (mermaid) | «СТОП: источники и понимание» | P3 | true today | kept in substance, the section is written anew |
| A25 | (mermaid) | «2. Осмотр продукта и смоук» | P1 | fixed | No own smoke step; first looks sit in `story_test`. |
| A26 | (mermaid) | «3. Требования и план проверок» | P1 | fixed | Numbered; requirements are in `story_sources`. |
| A27 | (mermaid) | «критик» after plan | P2 | fixed | Critic at plan gate is dead; plan is checked by a second reader. |
| A28 | (mermaid) | «СТОП: тест-план» | P3 | fixed | Stop now after `story_plan_check`; no stage-3 test-plan approval. |
| A29 | (mermaid) | «4. Кейсы, автотесты, ручные проходы» | P5 | fixed | Groups and two performers are dead; one tester. |
| A30 | (mermaid) | «критик + пробы тестов» | P2 | fixed | Stage-4 probe is dead; probe now sits at `story_check`. |
| A31 | (mermaid) | «5. Разбор красных» | P1 | fixed | No own red-analysis step; causes sit in `story_test`. |
| A32 | (mermaid) | «СТОП: баг или нет» | P3 | fixed | No stop on bugs. |
| A33 | (mermaid) | «6. Отчёт» | P1 | fixed | Numbered; `story_report`. |
| A34 | (mermaid) | «критик» after report | P2 | fixed | Nobody reviews the report. |
| A35 | (mermaid) | «СТОП: перед записью наружу (по умолчанию)» | P3 | fixed | No stop before MR exists; report asks once on sending. |
| A36 | (mermaid) | «Передача результатов» / `delivery` | P1 | fixed | No own delivery step. |
| A37 | (table, stage 1) | «Читает все источники; каждый найденный источник» | P1 | true today | kept in substance, the section is written anew |
| A38 | (table, stage 1) | «Сначала список источников с исходами, затем документ понимания» | P3 | fixed | One answer per stop now, not a two-part answer. |
| A39 | (table, stage 2) | «Поднимает продукт, делает смоук» | P1 | fixed | No own smoke step. |
| A40 | (table, stage 2) | «неглубоко смотрит за пределы требований» | P8 | fixed | Now: plan names beyond-items; no stage-2 look. |
| A41 | (table, stage 2) | «Ничего, если нет критического вопроса» | P3 | fixed | Critical-question stop is dead; question goes on. |
| A42 | (table, stage 3) | «Ожидания, проверки с уровнем, тест-план» | P6 | fixed | Expectations-as-rows is Was. |
| A43 | (table, stage 3) | «Тест-план, «вопросы к команде» и допущения стадий 2–3» | P3 | fixed | Approval of a stage-3 document is dead. |
| A44 | (table, stage 4) | «По группам требований, по два исполнителя на группу» | P5 | fixed | One tester at `story_test`. |
| A45 | (table, stage 4) | «ручные проходы со свидетельствами» | P7 | fixed | Manual-pass report is not one of the six results. |
| A46 | (table, stage 5) | «Причина каждого красного … черновики багов» | P1 | fixed | Causes and bug drafts sit in `story_test`. |
| A47 | (table, stage 5) | «Черновики багов целиком» | P3 | fixed | Bug stop is dead. |
| A48 | (table, stage 6) | «Тест-отчёт: что доказано, что не доказано» | P7 | fixed | Test report as document replaced by report with one verdict. |
| A49 | (table, stage 6) | «одобрение отчёта подтверждает их» | P3 | fixed | Report-approval stop is dead. |
| A50 | (prose) | «Критик стоит на трёх воротах из шести» | P2 | fixed | Three gates dead; also covers the stage-4 probe sentence. |
| A51 | (prose) | «Критик отчёта под вопросом.» | P2 | fixed | Nobody reviews the report now. |
| A52 | (prose) | «Со стадии отчёта назад — только при критической ошибке» | P4 | fixed | Reopening an early stage by critical question was Was. |
| A53 | (prose, bullet) | «Критическая ошибка — та, что меняет цель истории» | P4 | fixed | Same Was mechanism. |
| A54 | (prose, bullet) | «Всё остальное уходит в отчёт» | P4 | true today | kept in substance, the section is written anew |
| A55 | (prose, bullet) | «Никто не возвращает ранний этап своей пометкой» | P4 | fixed | Reopening by critical question is Was. |
| A56 | (prose, bullet) | «Ошибку в самом отчёте» (…«свои круги правок») | P2 | fixed | Report circle of fixes is Was. |
| A57 | (prose, bullet) | «Ночью и в сравнении ответ на такой вопрос всегда «оставить»» | P4 | fixed | Reopening is Was. |
| A58 | (prose, bullet) | «Ответы человека на остановке перед отчётом» | P3 | fixed | Stop before the report is Was. |
| A59 | (prose, bullet) | «Документ, изменённый после проверки на стадии 4» | P2 | fixed | Report critic re-reads is Was. |
| A60 | ### Что проверяют ворота | «Ворота проверяют запись истории на выходе стадии» | P4 | true today | kept in substance, the section is written anew |
| A61 | ### Что проверяют ворота | «у каждого своя «дверь»» | P4 | fixed | Doors are Was; Now has no door concept. |
| A62 | ### Что проверяют ворота | «Почти любой долг можно закрыть и вашим явным словом»; «В сравнении и ночью двери «вашим словом» нет» | P4 | fixed | A person does not waive a debt (corrected). |
| A63 | ### Что проверяют ворота | «Правила своего выхода исполнитель знает до начала работы» | P4 | true today | kept in substance, the section is written anew |
| A64 | ### (table) «Выход любой стадии» | «В каждом обязательном разделе записи есть строки» | P4 | true today | kept in substance, the section is written anew |
| A65 | ### (table) «Выход стадии 1» | «У каждого найденного источника — исход» | P1 | fixed | Numbered stage; content is story_sources. |
| A66 | ### (table) «СТОП «Источники и понимание»» | «сначала по списку источников, потом по пониманию» | P3 | fixed | Two-part answer is Was. |
| A67 | ### (table) «Выход стадии 2» | «Продукт поднят и смоук сделан» | P1 | fixed | No smoke step. |
| A68 | ### (table) «Выход стадии 3» | «У каждого требования — ожидание» | P1 | fixed | Numbered stage. |
| A69 | ### (table) «Критик после стадии 3» | «Тест-план, который вы увидите, — тот же, что прочитал критик» | P2 | fixed | Critic of plan is dead. |
| A70 | ### (table) «СТОП «Тест-план»» | «Ваше утверждение плана отдельным ответом» | P3 | fixed | Stop is now after `story_plan_check`. |
| A71 | ### (table) «Выход стадии 4 (по каждой группе)» | «по каждой группе» | P5 | fixed | Groups are dead. |
| A72 | ### (table) «Критик и пробы после стадии 4» | «критик ломает копию — тест должен покраснеть» | P2 | fixed | Probe moved to `story_check`. |
| A73 | ### (table) «Выход стадии 5» | «Один баг на одну корневую причину» | P1 | fixed | Numbered stage; the rule itself carries into `story_test`. |
| A74 | ### (table) «СТОП «Баг или нет»» | «Ваш ответ по каждому черновику бага» | P3 | fixed | No stop on bugs. |
| A75 | ### (table) «Выход стадии 6» | «открытых долгов ворот нет» | P1 | fixed | Numbered stage. |
| A76 | ### (table) «Критик после стадии 6» | «Отчёт, который вы увидите, — тот же, что прочитал критик» | P2 | fixed | Nobody reviews the report. |
| A77 | ### (table) «СТОП «Перед записью наружу»» | «По умолчанию — перед запросом на слияние кода (MR)» | P3 | fixed | No stop before MR. |
| A78 | ### (table) «СТОП «Перед записью наружу»» | «Совсем эту остановку не снимает никто» | P10 | fixed | P10 lifts only two keys, the stops `story_sources` and `story_plan_check`. |
| A79 | ### (table) «Критический вопрос» | «Это не ворота: вопрос задаётся в любой момент» | P3 | fixed | "Critical question" is one of five Was stops. |
| A80 | table of gates, onboarding row | «Выход онбординга» | P1 | fixed | left the table of the story's gates; its home is factory/docs/free-request.md |

### 4. Где стоит человек

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A81 | text | «Фабрика останавливается для человека только в пяти случаях» | P3 | fixed | Now has two stops. |
| A82 | (table) «Критический вопрос» | «В любой момент, когда без ответа нельзя идти дальше» | P3 | fixed | a story waits too, after the step has done what does not rest on the answer; said so |
| A83 | (table) «Источники и понимание» | «Сначала по источникам: согласна / изменить. Потом по пониманию» | P3 | fixed | One answer per stop now. |
| A84 | (table) «Тест-план» | ««автоматизируем всё» или «автотестов не пишем»» | P5 | fixed | No such stop in Now. |
| A85 | (table) «Баг или нет» | «По каждому черновику отдельно» | P3 | fixed | No stop on bugs. |
| A86 | (table) «Баг или нет» | «приходит вместе с этим вопросом» (manual-pass report) | P7 | fixed | Manual-pass report is not a result. |
| A87 | (table) «Перед записью наружу» | «По умолчанию после стадии 6» | P3 | fixed | Stop does not exist in Now. |
| A88 | (rules) | «Всё одним сообщением» | P3 | true today | kept in substance, the section is written anew |
| A89 | (rules) | «Блокирующий вопрос показывается сразу» | P3 | fixed | a story waits too, after the step has done what does not rest on the answer; said so |
| A90 | (rules) | «Вопросы, которые не останавливают работу» | P3 | true today | kept in substance, the section is written anew |
| A91 | (rules) | «Явный ответ проходит ворота, свободные слова — никогда» | P4 | fixed | Explicit answer passing gates is Was (no waiver). |
| A92 | (rules) | «третье не задаётся — это тупик» | P4 | fixed | Dead end in story is gone. |
| A93 | (rules) | «Остановку можно снять постоянным словом» | P10 | fixed | Now lifts only two keys. |
| A94 | (rules) | «Серьёзность бага не спрашивается» | P3 | true today | kept in substance, the section is written anew |

### 5. Выход из шага: возврат, долг, обрыв, потолок

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A95 | Выход из стадии: отказ, обрыв, тупик (heading and mermaid) | «ОТКАЗ: все долги сразу, у каждого — «дверь»» | P4 | fixed | Refusal and door are Was. |
| A96 | (mermaid) | «Возврат с долгами и ответами человека»; «Остаток записан долгом, работа идёт» | P4 | true today | kept in substance, the section is written anew |
| A97 | (mermaid) | «Кругов правок уже 2?» | P2 | fixed | Circle of fixes is Was. |
| A98 | (mermaid) | «Критик (там, где он стоит)» | P2 | fixed | Critic at gates is dead. |
| A99 | (mermaid) | «Второй таймаут тестов (ещё не построено)» → «ТУПИК» | P4 | fixed | No dead end in story. |
| A100 | (mermaid) | «ОБРЫВ: шаг остался недоделанным» | P4 | true today | kept in substance, the section is written anew |
| A101 | (mermaid) | «Потолок запроса» | P4 | true today | kept in substance, the section is written anew |
| A102 | (bullets) | «Отказ — проверка выхода нашла долги» (…«не закрывает стадию») | P4 | fixed | Stage closure by debt-line is Now. |
| A103 | (bullets) | «Пропуск — ответ человека, который снимает один названный долг» | P4 | fixed | Waiver is dead. |
| A104 | (bullets) | «его сначала выдают ещё раз, и один возврат у него остаётся» | P4 | true today | kept word for word: the second hand-out of a step that left nothing is no return |
| A105 | (bullets) | «Задуман и ещё не построен тупик на втором таймауте тестов» | P4 | fixed | Dead end not in story. |
| A106 | (bullets) | «У шага истории отказ ворот к нему не ведёт» | P4 | true today | kept in substance, the section is written anew |
| A107 | (bullets) | ««повторить» — ещё один круг сверх порога» (and «идти без этого», «стоп») | P4 | fixed | Dead-end question is free-plan only. |
| A108 | (bullets) | «Замечания критика сами по себе в тупик не ведут» | P2 | fixed | Findings go to `story_test`, at most 2 returns. |
| A109 | (bullets) | «Под документом, который вы уже утвердили, агент исправляет сам» | P3 | fixed | Approval stop is Was. |
| A110 | (bullets) | «Потолок. Когда запрос потратил своё время работы» | P4 | true today | kept in substance, the section is written anew |
| A111 | (free-path bullets) | «Стадии свободного запроса» / «Тупик здесь один» | P4 | true today | kept in substance, the section is written anew |
| A112 | (modes table) | «Блокирующий вопрос стадии / Ход ждёт ответа» | P3 | fixed | a story waits too, after the step has done what does not rest on the answer; said so |
| A113 | (modes table) | «Тупик / Вопрос человеку» | P4 | fixed | Story part; dead end is free plan's alone. |
| A114 | (modes table) | «Потолок запроса / Вопрос человеку» | P4 | true today | kept in substance, the section is written anew |
| A115 | (modes table) | «Пропуски, разрешения на запись наружу / По ответу человека» | P4 | fixed | Waiver part; the permission part is true today (P3 allow/deny). |

### 6. Запись истории: кто что пишет

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A116 | Запись истории (diagram) | «проверки с ожидаемыми результатами» | P6 | fixed | "Expectations" is Was; Now lists sections (`targets`, etc.). |
| A117 | (intro) | «Запись истории — один файл `record.yaml`» | P6 | true today | kept in substance, the section is written anew |
| A118 | (bullets) | «Документы для человека — понимание, тест-план, отчёт о ручном проходе, тест-отчёт, тело бага» | P7 | fixed | Manual-pass report and test-plan document are Was. |
| A119 | (bullets) | «Свидетельства — сырые выводы прогонов» | P7 | true today | kept in substance, the section is written anew |
| A120 | (bullets) | «Вопросы и ответы человека — в папке `questions/`» | P7 | true today | kept in substance, the section is written anew |
| A121 | (three cases) | «сейчас история всегда начинается с первого шага» | P1 | true today | kept in substance, the section is written anew |
| A122 | (three cases) | «Прямой вход с готовым материалом» | P1 | fixed | said as an intent, not built, with D-139CWD as its carrier |
| A123 | (three cases) | «Состояние передачи по каждому адресу» (…«повторить / идти без этого / стоп») | P4 | fixed | said as an intent, not built; carrier L-368JGZ |
| A124 | (three cases) | «Ничего не выбрасывается и не считается закрытой стадией» | P4 | fixed | the intent of tools that record a run by themselves left with the old road |

### 7. Знания проекта

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A125 | text | «какие остановки сняты» | P10 | open: L-370JGZ | true today (P10); the section is that card's |
| A126 | text | «значения ключей действуют только после того, как вы подтвердили понимание» | P3 | open: L-370JGZ | stale: understanding is no approval of its own, the stop shows it with the sources and requirements (P3) |

### 8. Что доступно агенту

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A127 | text | «Для флоу действует остановка перед доставкой» | P3 | open: L-370JGZ | stale: the story has no stop before delivery; the open questions at the end hold the one question on sending (P3) |

### 9. Взгляд за пределы требований

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A128 | text | «Стадия 2: исполнитель сам неглубоко осматривает продукт» | P8 | fixed | Stage-2 look is Was. |
| A129 | text | «Стадия 4: подозрение можно передать на разбор красных» | P8 | fixed | Stage 4 is Was. |
| A130 | text | «Стадия 5: аналитик смотрит вокруг каждого красного» | P8 | fixed | Stage 5 is Was. |
| A131 | text | «так и должно быть?» (question to person) | P8 | true today | kept in substance, the section is written anew |
| A132 | text | «Смотрели за пределами требований», отдельно для стадии 2 и стадии 5 | P8 | fixed | Report section per stage is Was. |

### 10. Стенд

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A133 | text | «Если для проверки заранее назван другой стенд» | P5 | fixed | the choice of another stand is a rule for the agent (factory/craft/stand.md), said so |
| A134 | text | «стадия ждёт, остальные идут» | P5 | fixed | the wait for a stand is an intent, not built (L-769HIC) |

### 11. Числа и где они записаны

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A135 | text | «Кругов правок после критика / 2» (`fix_rounds_max`) | P2 | fixed | Two fix rounds are Was. |
| A136 | text | «Возвратов кейса автору / 2» (`case_returns_max`) | P5 | fixed | Case-return to author is Was. |
| A137 | text | «Таймаутов тестов до тупика / 2» (`timeout_runs_max`) | P4 | fixed | Dead end not in story. |
| A138 | text | «Параллельных групп на стадии тестов / 2» (`stages.yaml` на ветке `w/story-flow`, `parallel_max`) | P5 | fixed | the row stays as an intent: two at once where the project has a second stand; carrier: the owner's word of 31.12.2026 |
| A139 | text | «Групп проверки в свободном запросе, не больше / 2» | P5 | true today | kept in substance, the section is written anew |
| A140 | text | «Потолок одного запроса / 20100 с работы и 110 шагов» | P4 | true today | kept in substance, the section is written anew |
| A141 | rows | `follow_up_max`; the 1800 s run timeout | P4 | fixed | no such number in the package; both left with the old road |
| A142 | row on the wait for a stand | `stand_wait_s`, 1800 s | P5 | fixed | among the intents (L-769HIC, opened in this round) |

### 12. Карта репозитория

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A143 | text | «стадии, маршруты, ворота, вопросы» (`factory/data/`) | P1 | true today | `free-stages.yaml` carries story steps via `runs_on`. Rest of section: none. |
| A144 | diagram | «сама фабрика (строится)» | P1 | fixed | the factory is built; «(строится)» left the diagram |

### 13. Что строится и в каком порядке

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A145 | text | «Позднее, на маршруте истории, проверяем одну историю с тремя подсаженными дефектами» | P1 | fixed | "later" left, the two runs are linked |
| A146 | text | «Скрипт ручного прохода остаётся как регрессионная проверка» | P9 | fixed | an intent, not built: card A25 is held (L-389JGZ) |
| A147 | На маршруте истории | three planted defects said of both projects | P1 | fixed | they are of MyBooks alone; found by the critic |

### 14. Сверка спеки с этим документом

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A148 | text | «на стори в MyBooks и ao3-wrapper» | P1 | true today | Measurement subject. |
| A149 | (decision 4 text) | «в документах ещё и критик» | P2 | fixed | Critic of documents is Was. |
| A150 | head | «Картина выше соответствует исправленному тексту» (of the spec) | P1 | fixed | the story is checked against the package |
| A151 | item 5 | «Ночью на остановках отвечает запускающая модель» | P3 | fixed | at night nobody is asked; writing goes only where the person allowed it. The owner confirmed this item (W-484PKP): told in the pull request |

### 15. Критерии успеха

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A152 | text | «Список источников показывается человеку в чате, когда понимание уже написано» | P3 | fixed | Two-part answer is Was. |
| A153 | (item 3) | «различает подтверждённое поведение, дефект продукта, ошибку теста» | P7 | true today | Report distinctions; Now has one verdict set. |
| A154 | (item 5) | «Отчёт показывает подтверждённые записи и то, что осталось доставить» | P7 | true today | Results with places. |
| A155 | (item 6) | «получает обоснованный список затронутых существующих регрессионных тестов» | P9 | true today | P9 as corrected |
| A156 | (item 7) | «Явное решение позволяет выполнить названное действие или пройти ворота стадии» | P4 | fixed | Passing gates by explicit answer is Was. |
| A157 | (item 9) | «Для сценариев 27–28 ноября вручную показываем» | record | true today | Acceptance record. |
| A158 | (item 10) | «дают одинаковый вердикт доставки и набор подтверждённых багов» | P7 | true today | One verdict in report. |
| A159 | (item 10) | «на стори по каждой строке таблицы сравнения» | P1 | true today | Matches story measurement. |
| A160 | (item 11) | «Ворота, передача контекста между стадиями» | P4 | true today | Gates and stages live. |
| A161 | item 8 | «К пониманию задачи возвращаемся при смене цели или всего объёма» | P4 | question to the owner | no passed step is opened again (factory/docs/story.md, The two stops). Proposed: «Новое слово человека о цели или объёме получает шаг, который сейчас работает; пройденные шаги заново не начинаются.» |

### 16. Что проверить до начала кода

| # | Place | Quote | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| A162 | text | «сценарии **27–28 ноября** пройдены вручную» | record | true today | Pairs file: acceptance set is a record, true today. |
| A163 | (table «Свобода агента») | «проход ворот по слову человека без потери сведений о пробеле» | P4 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A164 | (table «Четыре запроса владельца») | «запуск регрессии от источника ожиданий» | P9 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A165 | (table «Четыре запроса владельца») | «автоматизация переданных кейсов» | P5 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A166 | (table «Цель на этапе проверки») | «У исполнителя есть список кейсов» | P1 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A167 | (table «Сохранность работы») | «параллельные группы» | P5 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A168 | (table «Параллельные прогоны») | «Ручные и автоматические проверки перекрываются» | P5 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A169 | (table «Воспроизведение ручных шагов») | «По записи другой исполнитель воспроизводит симптом» | P7 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A170 | (table «Проверка заведённого бага») | «решение тестировщика и подтверждение разрешённой записи» | P7 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A171 | («Управляемая автономность», Вход) | «Человек может дать другой стенд или отложить проверку» | P5 | history, keep | the acceptance set of 27-28 November: what was walked by hand |
| A172 | («Управляемая автономность», Вход) | «один пропуск на воротах стадии по явному ответу» | P4 | fixed | Waiver is dead. |
| A173 | («Управляемая автономность», Что должно получиться) | «задаёт один предметный вопрос, пока доступная работа продолжается» | P3 | history, keep | the acceptance set of 27-28 November: what was walked by hand |

## B. forge/BOOT.md: question to the owner

The file is not changed. Verdict of every row: `question to the owner`. Bytes are UTF-8 with no line end. The seven rows together take
4 bytes less than today (`boot_page`: 6068 of 6104 now, 6064 with all seven; `rules_coordinator`: 63186 of 63187 now, 63182), so all fit
taken together; B3, B4 and B7 do not fit `rules_coordinator` alone: they are over by 25, 7 and 34 bytes unless B6 goes with them.

| # | Place | Pair | Now in the file | Proposed | Bytes now | Bytes proposed | Change |
|---|---|---|---|---|---|---|---|
| B1 | provision 1 | P1 | 1. A flow's work goes in stages: each has a fresh context and its own craft page, one story record passes between them, the chat's agent hands each brief to a fresh subagent, and inside a stage the executor acts as a free agent | 1. A flow's work goes in steps: each has a fresh context and its own craft pages, one story record passes between them, the chat's agent hands each brief to a fresh subagent, and inside a step the executor acts as a free agent | 227 | 226 | -1 |
| B2 | provision 4 (added by the Lead) | P4 | 4. Gates stand between stages: nothing passes until the necessary is finished or the person authorizes passage, and acting is never hindered; a gate checks the record at stage exit, not the moves | 4. Gates stand between steps: what is missing is handed back once, what is still missing goes on as a named debt, and acting is never hindered; a gate checks the record at step exit, not the moves | 195 | 196 | +1 |
| B3 | provision 5 | P2 | 5. The critic is part of a gate only where judgment is needed: three gates of six to start, and its placement is data changed by measurement | 5. Judgment stands beside a gate only where it is needed: a second reader of the plan, then a second tester and a critic; the placement is data changed by measurement | 140 | 166 | +26 |
| B4 | provision 9 | P1 | 9. Routes are data rows led by the chat's agent: story, bug, pre-code, rerun, exploration, onboarding; a route is a list of stages | 9. Routes are data rows led by the chat's agent: story, onboarding; to come: bug, pre-code, rerun, exploration; a route is a list of steps | 130 | 138 | +8 |
| B5 | heading | P1 | ## Six stages and where the person stands | ## Six steps and where the person stands | 41 | 40 | -1 |
| B6 | stages line | P1 | Stages: 1 sources and understanding; 2 product look and smoke; 3 requirements and check plan (checklist and levels); 4 cases, autotests and manual passes, by requirement groups; 5 red analysis; 6 report and delivery | Steps: 1 sources, understanding, requirements; 2 check plan; 3 its second reading; 4 testing, bugs; 5 checking: second tester, critic; 6 report | 215 | 143 | -72 |
| B7 | stops line | P3 | The factory stops for the person only at: a critical question; the sources list and understanding; the test plan (checklist and test levels); bug or not; before an MR and any outward write | The story stops for the person twice: after the sources; after the plan's second reading. Also: a question work waits for, a permission, files changed without it, a ceiling, open questions at the end, sending out among them | 188 | 223 | +35 |

Provisions 2, 3, 6, 7 and 8, the yardstick and the owner's words at the head: `true today`.

## C. forge/project/PRINCIPLES.md: question to the owner

The English lines render the owner's principles; the principles hold, the lines name stages and roles that left. Not changed; verdict of
every row: `question to the owner`.

| # | Line | Pair | Now in the file | Proposed |
|---|---|---|---|---|
| C1 | P17 | P1, P5 | Code at the S5 exit checks completeness only | Code at the exit of the testing step checks completeness only |
| C2 | P17 | P5 | the automator decides HOW | the tester decides HOW |
| C3 | P17 | P5 | The automator picks the pyramid level, extends existing tests, parameterises and merges checks; the goal is everything checked at the least cost and nothing missed. | The test planner picks the pyramid level and proposes the tests; the tester extends existing tests, parameterises and merges checks; the goal is everything checked at the least cost and nothing missed. |
| C4 | P17 | P5 | The code critic judges the automator's choice | The code critic judges their choice |
| C5 | P21 | P7 | Delivery has three outcomes, not two | Delivery has four outcomes, not two |
| C6 | P21 | P7 | the end of the line: nothing is said of a fourth outcome | The fourth -- "not decided" (W-781IMT): no main part was checked, or the record holds something that could change the word and no other outcome names it; the report says what it is and what would settle it. |
| C7 | P21 | P1 | a regression not recorded in the S3 plan | a regression not recorded in the check plan |
| C8 | P23 | P1 | (the S2 register, the S3 plan, the S4 cases, the Then binding in S5, the delivery verdict) | (the requirements, the check plan, the cases, the binding of each expected result to its test, the delivery verdict) |
| C9 | P26 | P1 | For the S6 exploratory charter | For the exploratory charter |
| C10 | P28 | P1 | The strategist (S3) decides | The test planner decides |
| C11 | P28 | P5 | the automator (S5) still decides HOW | the tester still decides HOW |
| C12 | P33 | P1 | the strategist reads as hints | the test planner reads as hints |
| C13 | P33 | P1 | the strategist's conclusion with a reason | the test planner's conclusion with a reason |
| C14 | P26 | P1 | each such observation goes to the analyst | each such observation goes to the tester |
| C15 | P26 | P1 | The analyst walks every suspicious unconfirmed place | The tester walks every suspicious unconfirmed place |
| C16 | P26 | P1 | the analyst walks it by hand | the tester walks it by hand |

C3 moves the choice of the level from one role, the automator, to another, the test planner, as the package has it.

Two sentences are more than a name, and no wording is proposed here; the verdict is the same, `question to the owner`: P26 says that each step
of a manual case is done by a factory tool that records the evidence itself (the package has no such recorder: the tester saves the evidence); P21 says that
code refuses a report with a missing item (a gate returns it once, then writes a debt).

`true today`: P3, P20, P31, P34; P24 (the report lists the regression, no step runs it, P9 as corrected); P13 (a story's gate holds
nobody: what is missing goes on as a debt, so no word is needed to pass; the word at a stop is recorded).

## D. The other live forge texts of the inventory

| # | File | Place | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| D1 | visual/README.md | «Флоу — закреплённая дорожка из этих кубиков»; «проверенные маршруты (стори, баг) становятся флоу» | P1 | true today | the story is a flow of the free request's road; the bug route is said as one to come |
| D2 | forge/project/COORDINATOR.md | "A measuring run does not stop for the owner" | P3 | true today | the mode `comparison`: the stops ask nobody |
| D3 | README.md, CLAUDE.md, forge/PRINCIPLES.md, forge/COORDINATOR.md, forge/project/PAGES.md, forge/project/ROLES.md, .claude/agents/*.md | none | | true today | their stages, critics and stops are the forge's own (scout, with a control on forge/BOOT.md) |

## E. Documents that open records name

A spec is corrected by the work that builds from it; the verdict names the record that leads there.

| # | Document | Place | Pair | Verdict | Basis |
|---|---|---|---|---|---|
| E1 | forge/specs/20261125-forge2-light-factory-spec-part5.md | A24, A26: the look at stage 2, `explore` at `reds`, "Looked at beyond" by groups | P1, P8 | history, keep | both cards are dropped (L-356JGZ, L-317JGZ) |
| E2 | same | A25: G4.2, the dead end after rewrites, `bug_or_not`, groups, obligations and `expectations` rows, test-report facts, regression handed over by the stages, the gate critics | P2, P3, P4, P5, P6, P7, P9 | open: L-389JGZ | the card is held until release 2.0.0 and needs a new spec on the road of the free request; said in its record in this round |
| E3 | forge/specs/20261211-nfr-pages-plan.md | «группы стадии 4», «Не строит код онбординга и стадий», «на первом взгляде (стадия 2)», «стадия 4 их выполняет» | P1, P5 | open: L-409PKP | the idea's own plan, not started |
| E4 | forge/specs/20261212-light-security-cards.md | A41, A45: stages, gates, the dead end, `launches.yaml`, `routes.yaml`, one decision per MR or bug | P1, P2, P3, P4 | history, keep | both cards are withdrawn (forge/FACTORY.md section 2; SEC-8 is L-376JGZ, dropped) |
| E5 | same | the frame line: "Keep D1, mandatory G6.P and critical questions." | P3 | open: L-370JGZ | the one live card of the file |
| E6 | forge/specs/20261212-light-security-spec.md | §1 «D1, G6.P и critical без изменений», «ожидания»; §3 the orange row; §6 `--route none`, «доставка после G6.P» | P1, P3, P4, P6 | open: L-120 | the idea's record; the package asks once, at the end, whether to send |
| E7 | forge/specs/20261225-safety-phase3-spec.md, forge/specs/20261225-safety-trap-run-spec.md, forge/specs/20261229-board-conditions-spec.md | none | | true today | written for the free request's road; the board's `stage` is the forge's own |

## F. Open records of forge/worklist.yaml

Read: every record in `open`, `held` or `in_work`, searched by the words of the pairs in both languages, then by its text.

| # | Record | Pair | Verdict | Basis |
|---|---|---|---|---|
| F1 | L-698CWD (the story rebuilt on the free request's road) | P1 | true today | the verdict on the try is given; its note names what still holds it open |
| F2 | L-697CWD: "why stage 4 does not merge ... why its critic passed it" | P1, P2 | history, keep | the finding of a run on the old road; its note tells today's state |
| F3 | L-389JGZ (A25) | P2 to P7, P9 | open: L-389JGZ | E2; a note added |
| F4 | L-368JGZ (delivery to several places), L-619IMT (two checkers at once) | P3, P5 | true today | intents, named as such in sections 3, 6 and 11 |
| F5 | L-361JGZ to L-366JGZ, L-378JGZ, L-383JGZ, L-384JGZ, L-386JGZ, L-390JGZ | P1 | true today | routes and checks to come; no text of theirs names a stage of the old story |
| F6 | L-646CWD, L-731CWD, L-748CWD, L-761CWD, L-765EIN, L-767CWD | | true today | written about the story of today |

## G. Package texts met on the way

No file under `factory/` is edited here.

| # | Place | Pair | Verdict | Basis |
|---|---|---|---|---|
| G1 | the craft pages and `factory/data/craft-pages.yaml`: "the plan critic", "the case author's page", "the automator", "stage 2" | P1, P2, P5 | open: L-753QAK | pull request 462, not merged |
| G2 | `factory/RULES.md`: `dead_end` as the one question of a state no code has a move for | P4 | true today | the free plan and the ceiling use it; a story's gate never comes to it |
| G3 | `factory/docs/`, `factory/README.md`, `factory/data/assignments.yaml` | | true today | "dead end" there is the free request's |

## The change and the records it replaces

By the owner's words of 31.12.2026 no open card is cancelled: the cards of the old road were closed on 27.12.2026. The one that still
rests on it is L-389JGZ (F3).
