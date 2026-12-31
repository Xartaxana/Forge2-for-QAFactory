# Scout digest t-11813HIC (L-768HIC), verbatim

Task t-11813HIC (scout, L-768HIC). Read-only reading of forge/FACTORY.md against the pairs file. No edits, no journal calls. Verdicts are proposals only. Pair "Now" column taken from the pairs file as read, not re-checked against factory/data or the Go code.

## Places in forge/FACTORY.md by section (one row per place; no line numbers)

| Section | Quote (verbatim, shortened) | Pair | Proposed verdict | Why |
|---|---|---|---|---|
| Состояние (top paragraph) | «Построен каркас форджа — правила и инструменты, которыми фабрику строят» | none | none | Paragraph names no stage, gate, stop or story step. Positive control: the same search tool (Grep, literal Cyrillic) returns hits for these words elsewhere in the file. |
| 1. Что это такое | «например маршрут истории (раздел 3)» | P1 | true today | "маршрут истории" is still a route (`runs_on: story`). |
| 1. Что это такое | «вместо кода запускает каждую стадию» | P1 | true today | Generic stage word, live for the free request. |
| 2. Кто выбирает путь и кто ведёт флоу | «в своей таблице данных (`free-stages.yaml`), не среди стадий истории» | P1 | rewrite | Story steps now sit in `free-stages.yaml` with `runs_on` (the doc's own §3 says so). |
| 2. Кто выбирает путь и кто ведёт флоу | «Флоу сейчас два: `story` — обычная история (шесть стадий 1–6, ворота, остановки» | P1 | rewrite | Six numbered stages are the Was. |
| 2. (same) | «Остаются стадии, страницы ремесла, проверки выхода и шаг критика» | P2 | true today | Critic still stands, at story_check, as critic of the work. |
| 2. (same) | «Только после свободного запроса строим флоу истории» | P1 | rewrite | Story is already built on the free road (`--flow story`). |
| 2. (same) | «В стандартном маршруте истории фабрика регресс находит и передаёт человеку» | P9 | rewrite | Now: plan proposes new autotests as regression; Was: found and handed over. |
| 2. (same) | «Код прежнего флоу истории … лежит на ветке `w/story-flow`» | P1 | true today | Described as old code on a branch; matches Now. |
| 3. Маршрут истории: шесть стадий (heading) | «Маршрут истории: шесть стадий» | P1 | rewrite | Heading names the Was. |
| 3. («Что есть в пакете сегодня») | «История идёт на дороге свободного запроса» | P1 | true today | Matches Now. |
| 3. («Что есть в пакете сегодня») | «решение за вами в разговоре о релизе 2.0.0» | P1 | rewrite | Owner's verdict of 31.12 is given (W-1032EIN, D-182EIN per pairs file); doc still says pending. |
| 3. («Что есть в пакете сегодня») | «Раздел ниже описывает проект до неё» | P1 | true today | Correct label of the old section. |
| 3. (mermaid) | «1. Источники и понимание» | P1 | rewrite | Numbered stage; step `story_sources` is live. |
| 3. (mermaid) | «СТОП: источники и понимание» | P3 | true today | Stop after `story_sources` exists in Now. |
| 3. (mermaid) | «2. Осмотр продукта и смоук» | P1 | rewrite | No own smoke step; first looks sit in `story_test`. |
| 3. (mermaid) | «3. Требования и план проверок» | P1 | rewrite | Numbered; requirements are in `story_sources`. |
| 3. (mermaid) | «критик» after plan | P2 | rewrite | Critic at plan gate is dead; plan is checked by a second reader. |
| 3. (mermaid) | «СТОП: тест-план» | P3 | rewrite | Stop now after `story_plan_check`; no stage-3 test-plan approval. |
| 3. (mermaid) | «4. Кейсы, автотесты, ручные проходы» | P5 | rewrite | Groups and two performers are dead; one tester. |
| 3. (mermaid) | «критик + пробы тестов» | P2 | rewrite | Stage-4 probe is dead; probe now sits at `story_check`. |
| 3. (mermaid) | «5. Разбор красных» | P1 | rewrite | No own red-analysis step; causes sit in `story_test`. |
| 3. (mermaid) | «СТОП: баг или нет» | P3 | rewrite | No stop on bugs. |
| 3. (mermaid) | «6. Отчёт» | P1 | rewrite | Numbered; `story_report`. |
| 3. (mermaid) | «критик» after report | P2 | rewrite | Nobody reviews the report. |
| 3. (mermaid) | «СТОП: перед записью наружу (по умолчанию)» | P3 | rewrite | No stop before MR exists; report asks once on sending. |
| 3. (mermaid) | «Передача результатов» / `delivery` | P1 | rewrite | No own delivery step. |
| 3. (table, stage 1) | «Читает все источники; каждый найденный источник» | P1 | true today | Matches `story_sources`. |
| 3. (table, stage 1) | «Сначала список источников с исходами, затем документ понимания» | P3 | rewrite | One answer per stop now, not a two-part answer. |
| 3. (table, stage 2) | «Поднимает продукт, делает смоук» | P1 | rewrite | No own smoke step. |
| 3. (table, stage 2) | «неглубоко смотрит за пределы требований» | P8 | rewrite | Now: plan names beyond-items; no stage-2 look. |
| 3. (table, stage 2) | «Ничего, если нет критического вопроса» | P3 | rewrite | Critical-question stop is dead; question goes on. |
| 3. (table, stage 3) | «Ожидания, проверки с уровнем, тест-план» | P6 | rewrite | Expectations-as-rows is Was. |
| 3. (table, stage 3) | «Тест-план, «вопросы к команде» и допущения стадий 2–3» | P3 | rewrite | Approval of a stage-3 document is dead. |
| 3. (table, stage 4) | «По группам требований, по два исполнителя на группу» | P5 | rewrite | One tester at `story_test`. |
| 3. (table, stage 4) | «ручные проходы со свидетельствами» | P7 | rewrite | Manual-pass report is not one of the six results. |
| 3. (table, stage 5) | «Причина каждого красного … черновики багов» | P1 | rewrite | Causes and bug drafts sit in `story_test`. |
| 3. (table, stage 5) | «Черновики багов целиком» | P3 | rewrite | Bug stop is dead. |
| 3. (table, stage 6) | «Тест-отчёт: что доказано, что не доказано» | P7 | rewrite | Test report as document replaced by report with one verdict. |
| 3. (table, stage 6) | «одобрение отчёта подтверждает их» | P3 | rewrite | Report-approval stop is dead. |
| 3. (prose) | «Критик стоит на трёх воротах из шести» | P2 | rewrite | Three gates dead; also covers the stage-4 probe sentence. |
| 3. (prose) | «Критик отчёта под вопросом.» | P2 | rewrite | Nobody reviews the report now. |
| 3. (prose) | «Со стадии отчёта назад — только при критической ошибке» | P4 | rewrite | Reopening an early stage by critical question was Was. |
| 3. (prose, bullet) | «Критическая ошибка — та, что меняет цель истории» | P4 | rewrite | Same Was mechanism. |
| 3. (prose, bullet) | «Всё остальное уходит в отчёт» | P4 | true today | Debt line shown at the end, work goes on. |
| 3. (prose, bullet) | «Никто не возвращает ранний этап своей пометкой» | P4 | rewrite | Reopening by critical question is Was. |
| 3. (prose, bullet) | «Ошибку в самом отчёте» (…«свои круги правок») | P2 | rewrite | Report circle of fixes is Was. |
| 3. (prose, bullet) | «Ночью и в сравнении ответ на такой вопрос всегда «оставить»» | P4 | rewrite | Reopening is Was. |
| 3. (prose, bullet) | «Ответы человека на остановке перед отчётом» | P3 | rewrite | Stop before the report is Was. |
| 3. (prose, bullet) | «Документ, изменённый после проверки на стадии 4» | P2 | rewrite | Report critic re-reads is Was. |
| 3. ### Что проверяют ворота | «Ворота проверяют запись истории на выходе стадии» | P4 | true today | Gate checks record presence and links. |
| 3. ### Что проверяют ворота | «у каждого своя «дверь»» | P4 | rewrite | Doors are Was; Now has no door concept. |
| 3. ### Что проверяют ворота | «Почти любой долг можно закрыть и вашим явным словом»; «В сравнении и ночью двери «вашим словом» нет» | P4 | rewrite | A person does not waive a debt (corrected). |
| 3. ### Что проверяют ворота | «Правила своего выхода исполнитель знает до начала работы» | P4 | true today | Gate rules by step's asks. |
| 3. ### (table) «Выход любой стадии» | «В каждом обязательном разделе записи есть строки» | P4 | true today | Presence check, as Now. |
| 3. ### (table) «Выход стадии 1» | «У каждого найденного источника — исход» | P1 | rewrite | Numbered stage; content is story_sources. |
| 3. ### (table) «СТОП «Источники и понимание»» | «сначала по списку источников, потом по пониманию» | P3 | rewrite | Two-part answer is Was. |
| 3. ### (table) «Выход стадии 2» | «Продукт поднят и смоук сделан» | P1 | rewrite | No smoke step. |
| 3. ### (table) «Выход стадии 3» | «У каждого требования — ожидание» | P1 | rewrite | Numbered stage. |
| 3. ### (table) «Критик после стадии 3» | «Тест-план, который вы увидите, — тот же, что прочитал критик» | P2 | rewrite | Critic of plan is dead. |
| 3. ### (table) «СТОП «Тест-план»» | «Ваше утверждение плана отдельным ответом» | P3 | rewrite | Stop is now after `story_plan_check`. |
| 3. ### (table) «Выход стадии 4 (по каждой группе)» | «по каждой группе» | P5 | rewrite | Groups are dead. |
| 3. ### (table) «Критик и пробы после стадии 4» | «критик ломает копию — тест должен покраснеть» | P2 | rewrite | Probe moved to `story_check`. |
| 3. ### (table) «Выход стадии 5» | «Один баг на одну корневую причину» | P1 | rewrite | Numbered stage; the rule itself carries into `story_test`. |
| 3. ### (table) «СТОП «Баг или нет»» | «Ваш ответ по каждому черновику бага» | P3 | rewrite | No stop on bugs. |
| 3. ### (table) «Выход стадии 6» | «открытых долгов ворот нет» | P1 | rewrite | Numbered stage. |
| 3. ### (table) «Критик после стадии 6» | «Отчёт, который вы увидите, — тот же, что прочитал критик» | P2 | rewrite | Nobody reviews the report. |
| 3. ### (table) «СТОП «Перед записью наружу»» | «По умолчанию — перед запросом на слияние кода (MR)» | P3 | rewrite | No stop before MR. |
| 3. ### (table) «СТОП «Перед записью наружу»» | «Совсем эту остановку не снимает никто» | P10 | rewrite | P10 lifts only two keys, the stops `story_sources` and `story_plan_check`. |
| 3. ### (table) «Критический вопрос» | «Это не ворота: вопрос задаётся в любой момент» | P3 | rewrite | "Critical question" is one of five Was stops. |
| 4. Где стоит человек | «Фабрика останавливается для человека только в пяти случаях» | P3 | rewrite | Now has two stops. |
| 4. (table) «Критический вопрос» | «В любой момент, когда без ответа нельзя идти дальше» | P3 | rewrite | Story: question goes on with the rest; waiting is free-path only. |
| 4. (table) «Источники и понимание» | «Сначала по источникам: согласна / изменить. Потом по пониманию» | P3 | rewrite | One answer per stop now. |
| 4. (table) «Тест-план» | ««автоматизируем всё» или «автотестов не пишем»» | P5 | rewrite | No such stop in Now. |
| 4. (table) «Баг или нет» | «По каждому черновику отдельно» | P3 | rewrite | No stop on bugs. |
| 4. (table) «Баг или нет» | «приходит вместе с этим вопросом» (manual-pass report) | P7 | rewrite | Manual-pass report is not a result. |
| 4. (table) «Перед записью наружу» | «По умолчанию после стадии 6» | P3 | rewrite | Stop does not exist in Now. |
| 4. (rules) | «Всё одним сообщением» | P3 | true today | Consistent with Now's open-question list. |
| 4. (rules) | «Блокирующий вопрос показывается сразу» | P3 | rewrite | Story: question goes on; `waiting` is free-path. |
| 4. (rules) | «Вопросы, которые не останавливают работу» | P3 | true today | Matches Now. |
| 4. (rules) | «Явный ответ проходит ворота, свободные слова — никогда» | P4 | rewrite | Explicit answer passing gates is Was (no waiver). |
| 4. (rules) | «третье не задаётся — это тупик» | P4 | rewrite | Dead end in story is gone. |
| 4. (rules) | «Остановку можно снять постоянным словом» | P10 | rewrite | Now lifts only two keys. |
| 4. (rules) | «Серьёзность бага не спрашивается» | P3 | true today | Matches "no stop on bugs". |
| 5. Выход из стадии: отказ, обрыв, тупик (heading and mermaid) | «ОТКАЗ: все долги сразу, у каждого — «дверь»» | P4 | rewrite | Refusal and door are Was. |
| 5. (mermaid) | «Возврат с долгами и ответами человека»; «Остаток записан долгом, работа идёт» | P4 | true today | Return once, then debt line, work goes on. |
| 5. (mermaid) | «Кругов правок уже 2?» | P2 | rewrite | Circle of fixes is Was. |
| 5. (mermaid) | «Критик (там, где он стоит)» | P2 | rewrite | Critic at gates is dead. |
| 5. (mermaid) | «Второй таймаут тестов (ещё не построено)» → «ТУПИК» | P4 | rewrite | No dead end in story. |
| 5. (mermaid) | «ОБРЫВ: шаг остался недоделанным» | P4 | true today | Cut handled by one return. |
| 5. (mermaid) | «Потолок запроса» | P4 | true today | Ceiling still asks. |
| 5. (bullets) | «Отказ — проверка выхода нашла долги» (…«не закрывает стадию») | P4 | rewrite | Stage closure by debt-line is Now. |
| 5. (bullets) | «Пропуск — ответ человека, который снимает один названный долг» | P4 | rewrite | Waiver is dead. |
| 5. (bullets) | «его сначала выдают ещё раз, и один возврат у него остаётся» | P4 | rewrite | Now: re-hand-out is no return. |
| 5. (bullets) | «Задуман и ещё не построен тупик на втором таймауте тестов» | P4 | rewrite | Dead end not in story. |
| 5. (bullets) | «У шага истории отказ ворот к нему не ведёт» | P4 | true today | Return once, debt, work goes on. |
| 5. (bullets) | ««повторить» — ещё один круг сверх порога» (and «идти без этого», «стоп») | P4 | rewrite | Dead-end question is free-plan only. |
| 5. (bullets) | «Замечания критика сами по себе в тупик не ведут» | P2 | rewrite | Findings go to `story_test`, at most 2 returns. |
| 5. (bullets) | «Под документом, который вы уже утвердили, агент исправляет сам» | P3 | rewrite | Approval stop is Was. |
| 5. (bullets) | «Потолок. Когда запрос потратил своё время работы» | P4 | true today | Ceiling still asks. |
| 5. (free-path bullets) | «Стадии свободного запроса» / «Тупик здесь один» | P4 | true today | Free plan's dead end only. |
| 5. (modes table) | «Блокирующий вопрос стадии | Ход ждёт ответа» | P3 | rewrite | Story part; `waiting` is free path. |
| 5. (modes table) | «Тупик | Вопрос человеку» | P4 | rewrite | Story part; dead end is free plan's alone. |
| 5. (modes table) | «Потолок запроса | Вопрос человеку» | P4 | true today | Matches Now. |
| 5. (modes table) | «Пропуски, разрешения на запись наружу | По ответу человека» | P4 | rewrite | Waiver part; the permission part is true today (P3 allow/deny). |
| 6. Запись истории (diagram) | «проверки с ожидаемыми результатами» | P6 | rewrite | "Expectations" is Was; Now lists sections (`targets`, etc.). |
| 6. (intro) | «Запись истории — один файл `record.yaml`» | P6 | true today | Single record file; sections per `record-schema.yaml`. |
| 6. (bullets) | «Документы для человека — понимание, тест-план, отчёт о ручном проходе, тест-отчёт, тело бага» | P7 | rewrite | Manual-pass report and test-plan document are Was. |
| 6. (bullets) | «Свидетельства — сырые выводы прогонов» | P7 | true today | Evidence may have its own folder. |
| 6. (bullets) | «Вопросы и ответы человека — в папке `questions/`» | P7 | true today | `questions` is one of six results. |
| 6. (three cases) | «сейчас история всегда начинается с первого шага» | P1 | true today | Story starts at `story_sources`. |
| 6. (three cases) | «Прямой вход с готовым материалом» | P1 | intent, not built | Entry at a step is not built. |
| 6. (three cases) | «Состояние передачи по каждому адресу» (…«повторить / идти без этого / стоп») | P4 | rewrite | Three-option dead-end form is Was. |
| 6. (three cases) | «Ничего не выбрасывается и не считается закрытой стадией» | P4 | rewrite | Stage-closure wording is Was. |
| 7. Знания проекта | «какие остановки сняты» | P10 | open: L-370JGZ (proposed true today) | Keys change only by the person's own answer; matches P10. |
| 7. Знания проекта | «значения ключей действуют только после того, как вы подтвердили понимание» | P3 | open: L-370JGZ (proposed rewrite) | Understanding confirmation is not one of the two stops in Now. |
| 7. (other bullets) | no further pair words | none | open: L-370JGZ (none) | Read all bullets. |
| 8. Что доступно агенту | «Для флоу действует остановка перед доставкой» | P3 | open: L-370JGZ (proposed rewrite) | No stop before MR in Now. |
| 8. (other bullets) | no further pair words | none | open: L-370JGZ (none) | Read all bullets. |
| 9. Взгляд за пределы требований | «Стадия 2: исполнитель сам неглубоко осматривает продукт» | P8 | rewrite | Stage-2 look is Was. |
| 9. | «Стадия 4: подозрение можно передать на разбор красных» | P8 | rewrite | Stage 4 is Was. |
| 9. | «Стадия 5: аналитик смотрит вокруг каждого красного» | P8 | rewrite | Stage 5 is Was. |
| 9. | «так и должно быть?» (question to person) | P8 | true today | Now: open question goes to the person; variant list not in the package (not checked). |
| 9. | «Смотрели за пределами требований», отдельно для стадии 2 и стадии 5 | P8 | rewrite | Report section per stage is Was. |
| 10. Стенд | «Если для проверки заранее назван другой стенд» | P5 | intent, not built | Owner's second-stand intent; not verified in code. |
| 10. Стенд | «стадия ждёт, остальные идут» | P5 | intent, not built | Concurrent groups are intent. |
| 11. Числа и где они записаны | «Кругов правок после критика | 2» (`fix_rounds_max`) | P2 | rewrite | Two fix rounds are Was. |
| 11. | «Возвратов кейса автору | 2» (`case_returns_max`) | P5 | rewrite | Case-return to author is Was. |
| 11. | «Таймаутов тестов до тупика | 2» (`timeout_runs_max`) | P4 | rewrite | Dead end not in story. |
| 11. | «Параллельных групп на стадии тестов | 2» (`stages.yaml` на ветке `w/story-flow`, `parallel_max`) | P5 | rewrite | Number lives in old branch; Now is one tester. |
| 11. | «Групп проверки в свободном запросе, не больше | 2» | P5 | true today | Free path, not story. |
| 11. | «Потолок одного запроса | 20100 с работы и 110 шагов» | P4 | true today | Ceiling still asks. |
| 12. Карта репозитория | «стадии, маршруты, ворота, вопросы» (`factory/data/`) | P1 | true today | `free-stages.yaml` carries story steps via `runs_on`. Rest of section: none. |
| 13. Что строится и в каком порядке | «Позднее, на маршруте истории, проверяем одну историю с тремя подсаженными дефектами» | P1 | intent, not built | Planned card A27; the route word is live. |
| 13. | «Скрипт ручного прохода остаётся как регрессионная проверка» | P9 | true today | Factory's own check, not product regression. |
| 14. Сверка спеки с этим документом | «на стори в MyBooks и ao3-wrapper» | P1 | true today | Measurement subject. |
| 14. (decision 4 text) | «в документах ещё и критик» | P2 | rewrite | Critic of documents is Was. |
| 15. Критерии успеха | «Список источников показывается человеку в чате, когда понимание уже написано» | P3 | rewrite | Two-part answer is Was. |
| 15. (item 3) | «различает подтверждённое поведение, дефект продукта, ошибку теста» | P7 | true today | Report distinctions; Now has one verdict set. |
| 15. (item 5) | «Отчёт показывает подтверждённые записи и то, что осталось доставить» | P7 | true today | Results with places. |
| 15. (item 6) | «получает обоснованный список затронутых существующих регрессионных тестов» | P9 | rewrite | Now: plan proposes new autotests. |
| 15. (item 7) | «Явное решение позволяет выполнить названное действие или пройти ворота стадии» | P4 | rewrite | Passing gates by explicit answer is Was. |
| 15. (item 9) | «Для сценариев 27–28 ноября вручную показываем» | record | true today | Acceptance record. |
| 15. (item 10) | «дают одинаковый вердикт доставки и набор подтверждённых багов» | P7 | true today | One verdict in report. |
| 15. (item 10) | «на стори по каждой строке таблицы сравнения» | P1 | true today | Matches story measurement. |
| 15. (item 11) | «Ворота, передача контекста между стадиями» | P4 | true today | Gates and stages live. |
| 16. Что проверить до начала кода | «сценарии **27–28 ноября** пройдены вручную» | record | true today | Pairs file: acceptance set is a record, true today. |
| 16. (table «Свобода агента») | «проход ворот по слову человека без потери сведений о пробеле» | P4 | history, keep | Record of 27–28 Nov; but describes a waiver Now removed. Architect's call. |
| 16. (table «Четыре запроса владельца») | «запуск регрессии от источника ожиданий» | P9 | true today | Direct request only, not story. |
| 16. (table «Четыре запроса владельца») | «автоматизация переданных кейсов» | P5 | history, keep | Automator role is Was; record. |
| 16. (table «Цель на этапе проверки») | «У исполнителя есть список кейсов» | P1 | history, keep | Record. |
| 16. (table «Сохранность работы») | «параллельные группы» | P5 | intent, not built | Two groups at once is intent. |
| 16. (table «Параллельные прогоны») | «Ручные и автоматические проверки перекрываются» | P5 | intent, not built | Parallel runs, one stand. |
| 16. (table «Воспроизведение ручных шагов») | «По записи другой исполнитель воспроизводит симптом» | P7 | history, keep | Manual pass is not a Now result; record. |
| 16. (table «Проверка заведённого бага») | «решение тестировщика и подтверждение разрешённой записи» | P7 | true today | Bug results. |
| 16. («Управляемая автономность», Вход) | «Человек может дать другой стенд или отложить проверку» | P5 | intent, not built | Second stand is intent. |
| 16. («Управляемая автономность», Вход) | «один пропуск на воротах стадии по явному ответу» | P4 | rewrite | Waiver is dead. |
| 16. («Управляемая автономность», Что должно получиться) | «задаёт один предметный вопрос, пока доступная работа продолжается» | P3 | true today | Matches Now. |

Sections 1–16 all have rows; section 12 and 14 carry none beyond those listed. Onboarding gate rows (section 3 table "Выход онбординга") carry no pair word and are not listed.

## Trail
- Read in full: `/home/user/Forge2-for-QAFactory/forge/specs/recon/20261231-story-road-docs-sweep-pairs.md` (lines 1–35).
- Read in full: `/home/user/Forge2-for-QAFactory/forge/FACTORY.md` (lines 1–434, read in 14 chunks: 1–35, 35–65, 66–95, 96–125, 126–155, 156–185, 186–219, 220–249, 250–279, 280–308, 309–344, 345–373, 374–400, 401–434).
- Grep (content, `-n`, `output_mode: content`): `^#+ ` on `forge/FACTORY.md` (headings).
- Grep count, regex `стади|критик|остановк|шест|этап|СТОП|смоук|регресс|групп|дверь|тупик|отказ|пропуск|тест-план|красн|наружу|маршрут|баг|тест-отчёт|отчёт о ручн|ручн|параллел|стенд`, file `forge/FACTORY.md`: 142 matching lines.
- Grep `-o -n`, same regex with `\S*` suffixes, file `forge/FACTORY.md`: cross-check of which lines carry pair words.
- Grep `-o -n`, regex `отч[её]т\S*|утвержд\S*|одобр\S*|снят\S*|вопрос\S*|понимани\S*|смотр\S*|пределы\S*|результат\S*|свидетел\S*|форм\S*|ожидан\S*`, file `forge/FACTORY.md`: cross-check for P3, P7, P8 words.
- Positive control: the grep returned literal Cyrillic hits (for example `СТОП`, `шест`, `стадий`, `дверь`), so the tool matches Cyrillic on this file. The searches were case-sensitive (no `-i`), so capitalised forms such as "Критик" at line start were taken from reading, not from grep.
- No edits, no journal calls, no git calls. Verification run: not applicable (no edit made).

## Not done
- The "Now" column is the pairs file as read; I did not re-read `factory/data/free-stages.yaml`, `record-schema.yaml`, `gate-rules.yaml`, `knowledge-keys.yaml`, `assignments.yaml`, `factory/docs/story.md`, `free-request.md`, `factory/tools/free/story_gate.go` or `stop.go`. Those carry the package's real state; verdicts depend on them.
- Branch claims (`w/story-flow`, `stages.yaml`, `parallel_max`) and the owner words W-1032EIN (not on origin/main) are not measured; git was not queried.
- Second-stand mechanism (section 10) and two-groups intent: not checked in code.
- Sections 7 and 8 are marked `open: L-370JGZ`; their verdicts are proposals only.
- Section 16 rows marked `history, keep` vs `rewrite` are a judgement the Architect must make; the pairs file says the acceptance set is a record and true today.
- Onboarding rows and free-path-only lines were checked by scope, not by running the free path.
- Capitalised-only forms were found by reading, not by a case-insensitive search.
