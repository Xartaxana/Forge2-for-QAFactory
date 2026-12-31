# Draft, part A: sections 3, 4 and 9 of forge/FACTORY.md (L-768HIC, t-11816HIC)

Память: not searched: cloud host

designer: this file is the draft; it waits for the Lead's acceptance. variety: none -- a text. Node count: one file changed, no code.

Each text below replaces its whole section, from its heading to the line before the next `## ` heading.

<!-- text: section 3 -->
## 3. Маршрут истории: шесть шагов

История проверяет одну доработку целиком: собирает требования, составляет план проверок, тестирует и даёт отчёт с одним вердиктом. По отчёту вы решаете, выпускать ли её. Шаги всегда одни и те же и идут по очереди. Запускает историю команда `qa-story` в чате (в программе — `factory free start --flow story`). Шаги записаны в `factory/data/free-stages.yaml`, задания исполнителям — в `factory/data/assignments.yaml`.

```mermaid
flowchart TD
    S1["1. Источники и понимание<br/>story_sources"] --> P1{{"ОСТАНОВКА:<br/>о том ли история"}}
    P1 --> S2["2. План проверок<br/>story_plan"]
    S2 --> S3["3. Второе чтение плана<br/>story_plan_check"]
    S3 --> P2{{"ОСТАНОВКА:<br/>те ли это проверки"}}
    P2 --> S4["4. Тестирование<br/>story_test"]
    S4 --> S5["5. Проверка<br/>story_check:<br/>второй тестировщик, затем критик"]
    S5 -- "есть что исправить,<br/>не больше двух возвратов" --> S4
    S5 -- "возвращать нечего<br/>или возвраты кончились" --> S6["6. Отчёт<br/>story_report"]
```

| Шаг | Кто работает и что делает | Что остаётся в записи | Что видите вы |
|---|---|---|---|
| 1. Источники и понимание | Аналитик требований читает все источники, которые запрос называет или подразумевает. Продукт он не запускает | Что прочитано, а что нет; зачем нужна история; требования, по одному факту в строке; допущения; что в источниках есть, но в требования не взято, и почему | Первую остановку |
| 2. План проверок | Планировщик сверяет изменение в коде с требованиями и решает, что проверять, на каком уровне и кому: автотестом, руками агента или вами | Части продукта, которые надо осмотреть, главные отмечены; проверки с ожидаемыми результатами; предложенные автотесты; место для каждого результата | Ничего, если нет вопроса: план сначала читает второй читатель |
| 3. Второе чтение плана | Второй читатель плана, который его не писал, сверяет требования с источниками, а план — с кодом, и сам исправляет найденное за один проход | Исправленный план; каждая правка с причиной; что он открывал, а что нет | Вторую остановку: план уже после исправлений |
| 4. Тестирование | Один тестировщик поднимает стенд, осматривает продукт, пишет кейсы и автотесты, запускает их и разбирает падения. Одна причина — один баг, сколько бы вводов её ни показывали (W-406JGZ) | Прогоны, свидетельства, кейсы, тесты, результат каждой проверки, причины падений, баги | Ничего, если нет вопроса |
| 5. Проверка | Сначала второй тестировщик сам ищет в продукте пропущенное. Затем критик судит работу по записи и файлам: доказано ли то, что заявлено, и нет ли лишних тестов. В копиях самых важных тестов он подменяет ответ продукта неверным и смотрит, упадёт ли тест | Находки; те, что надо исправить, помечены на возврат | Вопросы, ответ на которые может изменить результат, одним сообщением |
| 6. Отчёт | Автор отчёта сводит всё вместе и выносит один вердикт | Файлы требований, вопросов и отчёта. В отчёте — баги, что не проверено и почему, открытые вопросы и список старой функциональности, которую стоит перепроверить из-за этой доработки | Отчёт и список открытых вопросов |

Вердиктов четыре: готово, готово после ваших проверок, не готово, не решено. Вердикт говорит только о тестировании: выпускать ли доработку, решаете вы.

После возврата исправляет шаг тестирования. Первое исправление читает критик, второе не читает никто, и отчёт говорит об этом прямо (раздел 5). Сам отчёт никто не проверяет.

Регрессию по списку из отчёта ни один шаг сам не запускает: список для вас.

Замысел, не построено: две группы тестирования одновременно, если у проекта есть второй стенд (ваше слово от 31.12.2026). При двух стендах могли бы идти одновременно и двое проверяющих; на одном стенде они идут по очереди (W-745IMT, L-619IMT).

### Что проверяют ворота

В конце каждого шага программа смотрит на запись истории, а не на то, как агент работал: есть ли нужные строки и ссылаются ли они друг на друга. Верно ли написанное, она не судит; для этого есть второй читатель плана, второй тестировщик, критик и вы. Чего не хватает, шаг один раз получает назад общим списком. Что не появилось и после этого, записывается долгом, и работа идёт дальше (раздел 5). Что спрашивают ворота каждого шага, записано там же, в `factory/data/free-stages.yaml`.

| Шаг | Что должно быть в записи |
|---|---|
| 1. Источники и понимание | Источники, понимание и требования. Если чего-то нет, строка говорит, почему |
| 2. План проверок | Части продукта, хотя бы одна главная. У каждого требования — проверка или причина, почему её нет. У каждого из шести результатов (требования, кейсы, автотесты, баги, вопросы, отчёт) — место или причина, почему его не будет |
| 3. Второе чтение плана | То же, что у плана, и строка, которой читатель закрывает чтение: что открыл, а что нет |
| 4. Тестирование | У каждого ожидаемого результата — исход. Если проверка не ручная — тест, который его доказывает, или причина, почему такого нет. У каждого падения — причина. У каждой проверки — кейс или причина. О каждой части продукта сказано, смотрели ли её. На каждую возвращённую находку есть ответ |
| 5. Второй тестировщик | Находки, хотя бы одна строка, и отчёт о каждой части продукта: смотрел или почему нет |
| 5. Критик | Строка, которой он закрывает чтение: что открыл, а что нет |
| 6. Отчёт | Файл отчёта и вердикт. В каждом названном месте лежит файл, или сказано, почему его нет. Баги в итоге и баги в записи — одни и те же |
<!-- /text -->

<!-- text: section 4 -->
## 4. Где стоит человек

У истории две плановые остановки: после источников и после второго чтения плана. Остальные вопросы приходят, только когда для них есть повод.

| Когда | О чём спрашивают | Что можно ответить |
|---|---|---|
| Перед началом, если есть незаконченные запросы | Это новая работа или продолжение одной из них. Агент спрашивает, когда не уверен сам | Начать новую или продолжить прежнюю |
| Остановка после источников | О том ли история: что прочитано, что оставлено за рамками, требования и допущения | «Согласна» или своими словами, что не так |
| Остановка после второго чтения плана | Те ли это проверки: что станет автотестом, что пройдут руками, что посмотреть вам, что не проверят и почему, куда лягут результаты | «Согласна» или своими словами: добавить, убрать, автоматизировать, положить в другое место. Можно и «автоматизируем всё» или «автотестов не пишем» (W-397JGZ) |
| На любом шаге | То, чего нет ни в источниках, ни в ваших прежних ответах. Например, баг это или так задумано | Один из предложенных вариантов, своими словами или «дальше без ответа» |
| Вместе с планом, если результаты лягут в ваш репозиторий, а разрешения ещё нет | Можно ли писать в названное место. Если место понадобится позже, спросит тот шаг, которому оно нужно | Разрешить или нет |
| После проверки, до возврата или отчёта | Оставшиеся вопросы, ответ на которые может изменить результат, одним сообщением | Как на любой вопрос |
| У потолка запроса | Потрачено время работы или число шагов (раздел 5) | Дальше или стоп |
| В конце, если изменились файлы, о которых не договаривались | Что делать с этими изменениями | Оставить или вернуть. Возвращаете вы сами: программа ничего не откатывает |
| После отчёта | Список открытых вопросов. Среди них один вопрос об отправке: отправлять ли готовое, что и куда | Ответить на все или на часть, ответить позже или закрыть без ответа |

Отдельной остановки на багах нет: они приходят с отчётом, а спорное поведение — вопросом.

Правила разговора:

- **На остановке вы видите краткое изложение.** Агент пишет его на вашем языке и старается уложиться в один экран. Полный список лежит рядом, в файле `questions/<номер>.txt` в папке запроса. «Согласна» относится ко всему списку, а не только к изложению.
- **Вопросы шага приходят вместе с остановкой**, одним сообщением.
- **Ваши слова возвращаются тому шагу, который остановился.** Он исправляет список, вам показывают, что изменилось, и работа идёт дальше, не дожидаясь второго согласия.
- **Сказать можно в любой момент.** Ваши слова получает шаг, который сейчас работает. Требование, добавленное, когда уже пишется отчёт, автор отчёта один раз смотрит на продукте, а в списке открытых вопросов предлагает проверить его полностью.
- **Сначала агент ищет ответ сам**: в вашем запросе, в прежних ответах, в документах. Задав вопрос, шаг доделывает всё, что от ответа не зависит, и запрос ждёт вас.
- **«Дальше без ответа» действует до конца запроса.** Ни шаги, ни вторая остановка больше не спросят; потолок спросит всё равно. Что зависело от ответа, остаётся несделанным и так и названо.
- **Разрешение писать в репозиторий даёт только ответ на прямой вопрос о нём.** Другие слова разрешением не считаются. Оно действует для названных файлов в текущей ветке, в следующих запросах тоже.
- **Наружу само ничего не уходит.** По умолчанию об отправке спрашивают один раз, в конце; в запросе можно попросить иначе (W-400JGZ). После вашего «да» тестировщик отправляет то, что вы назвали, и туда, куда вы назвали; если не может, говорит, что отправить надо вам.
- **После ответа на открытые вопросы отчёт обновляется.** Тестировщик вносит то, что изменили ваши ответы, автор переписывает отчёт. На что вы не ответили, остаётся открытым, и второй раз об этом не спрашивают.
- **Любую из двух остановок можно снять насовсем.** Скажите об этом в любом ответе, и следующие истории пойдут без неё; список всё равно ляжет в папку запроса. Вернуть остановку тоже можно словами. Вопросы шагов, потолок и вопрос об отправке так не снимаются.
- **Серьёзность бага у вас не спрашивают**: её ставит тот, кто пишет баг, и называет причину.

Ночью и в сравнении не спрашивают никого (раздел 5).
<!-- /text -->

<!-- text: section 9 -->
## 9. Взгляд за пределы требований

Баг может прятаться там, где требования молчат. Поэтому за их пределы в истории смотрят трое.

- **Планировщик** сверяет изменение в коде с требованиями в обе стороны. Чего просили, а в коде нет, — «не построено». Что изменили, хотя никто не просил, — «сверх истории»; для таких мест появляется проверка, что они работают как прежде. Всё это одним вопросом приходит к вам рядом с планом: так задумано, вернуть или проверить как есть.
- **Тестировщик** сначала смотрит на продукт глазами пользователя и только потом пишет кейсы. Он обходит все части продукта из плана, главным достаётся около половины осмотра. Этот список — минимум, а не предел.
- **Второй тестировщик** сначала смотрит сам, не читая результатов первого, чтобы они не направляли его взгляд. Потом ищет то, чего не посмотрел никто.

О каждой части продукта в записи сказано, сколько раз её смотрели или почему не смотрели. «Ничего не нашёл» тоже записывают, вместе с тем, что пробовали.

Если ни один источник не говорит, баг это или нет, вас спрашивают и предлагают варианты ответа. Без ответа вопрос остаётся в отчёте открытым.

«Не построено» и «сверх истории» стоят в отчёте отдельной частью. Если изменение в коде прочитать не удалось, отчёт говорит, что построенное с задуманным не сверяли.
<!-- /text -->

## Basis

Short names: FS = `factory/data/free-stages.yaml`; AS/x = row `x` of `factory/data/assignments.yaml` (AS/x.n = its numbered item); RS = `factory/data/record-schema.yaml`; ST = `factory/docs/story.md`; FR = `factory/docs/free-request.md`; SG = `factory/tools/free/story_gate.go`.

| Place in the text | Rests on |
|---|---|
| 3, opening | ST, What a story is; Starting one; FS, rows with `runs_on` story |
| 3, diagram | FS: order of rows, `stop` of `story_sources` and `story_plan_check`, `back`, `returns` 2, the order of `checkers` |
| 3, step 1 | AS/story_sources.1 to 4; RS `sources`, `understanding`, `requirements`, `assumptions` |
| 3, step 2 | AS/story_plan.2, 3, 5, 6; RS `targets`, `checks` (`mode`: auto, manual, person), `delivery` |
| 3, step 3 | AS/story_plan_check.1 to 3, 6; ST, The second reading (table of steps) and The two stops ("You see the plan as that reader left it") |
| 3, step 4 | AS/story_test, moments first_case, first_run, first_bug; one cause one bug: AS/story_test, "one cause is one bug" |
| 3, step 5 | AS/second_tester.1, 2, 4; AS/critic, questions 2, 3 and 5 and its closing paragraph; ST, The check |
| 3, step 6 and the verdict words | AS/story_report.2, 3, 5; `factory/craft/report.md`, Regression to run because of this task; ST, What it does not do |
| 3, after a return; the report unchecked | `factory/tools/free/back.go::checkReturn`; ST, The check; FS: `story_report` is the last row and has no checkers |
| 3, regression | `factory/craft/report.md`, same section ("a list for later runs"); pair P9 as corrected |
| 3, the intent | brief, ruling 3; W-745IMT; L-619IMT |
| 3, gates, opening | ST, The record and its links (last paragraph); FR, What each gate checks |
| 3, gates, step 1 | FS `asks` of `story_sources`; SG `askFilled` |
| 3, gates, steps 2 and 3 | FS `asks`; SG `askRequirements`, `askDelivery`, `askClosed`; `factory/tools/free/gates.go::targetProblems` (one main target); RS `delivery.doc` (six words) |
| 3, gates, step 4 | FS `asks`; SG `askResults`, `askLinks`, `askReds`, `askCases`, `askAccount`, `askAnswers` |
| 3, gates, step 5 | FS `asks` of each checker; SG `askFilled`, `askAccount`, `askClosed` |
| 3, gates, step 6 | FS `asks`; SG `askVerdict`, `askSixResults`; FR, gate T4 |
| 4, start | FR, A held start; Where the program stops for you |
| 4, two stops | AS/part_stop of `story_sources` and of `story_plan_check`; FS `stop` |
| 4, question of a step | AS/part_ask; AS/story_test, part one; FR, Questions |
| 4, permission | AS/story_plan_check.5 (`--ban write`); FR, Permission |
| 4, after the check | AS/critic, closing paragraph; AS/part_check_again.5; ST, The check |
| 4, ceiling | FS `ceilings`; FR, Ceilings |
| 4, changed files | FR, Changed files, and the row `keep`, `undo` |
| 4, list at the end; sending | AS/part_ask_list; AS/story_report.4 |
| 4, no stop on bugs | FS: `story_test` has no `stop` |
| 4, digest; one message | ST, The two stops; `factory/tools/free/stop.go::listBeside` |
| 4, words at a stop | ST, The two stops; `stop.go::showOn` (a repeat waits for nobody) |
| 4, words at any time | ST, The two stops; AS/part_said_midwork; AS/story_report.1 |
| 4, look first; what waits | AS/part_ask; `factory/tools/free/ask.go::asked` |
| 4, on without an answer | ST, The two stops; FR, Questions |
| 4, permission is its own answer | FR ("take only the offered answers"; Permission); AS/part_answer_words |
| 4, nothing goes out | ST, What it does not do; AS/part_answer_list of `story_test`; W-400JGZ by ruling 5 |
| 4, after the answers | ST, The check (last paragraph); AS/part_final_again of `story_report` |
| 4, a lifted stop | `factory/data/knowledge-keys.yaml`, `stops`; ST, The two stops |
| 4, severity | `factory/craft/bug.md` ("Severity is your call, with the reason") |
| 9, planner | AS/story_plan.3; the question beside the plan: AS/story_plan_check.5 |
| 9, tester | AS/story_test, part one |
| 9, second tester | AS/second_tester.1, 2 |
| 9, account, "nothing found" | SG `askAccount`; RS `findings`; AS/second_tester.5 |
| 9, bug or not | AS/story_test, part one; AS/story_report.5 (`questions_open`) |
| 9, in the report | AS/story_report.3 |

## Forks

The text is written by the recommendation of each.

1. **The gate row on the onboarding** (old table of gates). No ruling covers it and it is no step of a story. (a) Leave it out: gate T5 stands in `factory/docs/free-request.md`. (b) Move it to section 7, which another session owns. Recommended: (a).
2. **Severity of a bug.** The old text says it is asked nowhere and required nowhere; RS `bugs` needs `severity`. (a) Say who sets it and that you are not asked. (b) Drop the line. Recommended: (a).
3. **"Free words never pass a gate, one more question follows."** At a stop the package does otherwise: words go to the step, and the work goes on after the change is shown. (a) Say what the package does and keep the strict rule only for a permission. (b) Drop the subject. Recommended: (a). The old rule was the design's; if the owner wants it at the stops, that is a change of the package and a node of its own.
4. **The start with unfinished requests** in the table of section 4: it is met by a free request too. (a) Keep the row, since the section promises every place. (b) Leave it to section 5. Recommended: (a).

## Small choices closed

- Names not fixed by the brief: «аналитик требований» (`requirements analyst`), «планировщик» (`test planner`); «части продукта» for `targets`.
- «Согласна» stands for `go_on`: the old section used that word for this answer.
- Section 4 speaks of the story; section 9 of the story alone, as before.
- Time limits of steps are not told in section 3; they belong with the ceilings in section 5 or the numbers of section 11 (part B).
- The two smaller gate asks, pages added to a later step and references to ended rows, are left out of the table: form, of no use to this reader.

## Readers

- `forge/BOOT.md`, `README.md`: link to sections 1 and 16 only; unchanged.
- `forge/project/project.json` (`product_design`): the whole file; unchanged.
- Inside `forge/FACTORY.md`, places that point here: sections 1 and 2 («раздел 3», «шесть стадий 1–6») and 11 («в разделах 4 и 10») change in part B. In section 11 the mention of section 4 must go: the new section 4 names no number of the spec. Section 8 says «остановка перед доставкой (§3, W-400JGZ)»: no such stop exists; the section is another session's, so it goes to L-370JGZ.
- Seam with part B: section 5 must hold the return on a gate, the debt, the return after the check, the ceiling and the modes, for sections 3 and 4 send the reader there.

## Not established

- How long a story takes and what it costs: `factory/docs/story.md` says it is not measured. Left out.
- That a request can order an earlier send: the package gives the request's words to every step, but no file names such a send as a case. The sentence rests on W-400JGZ by ruling 5.
- The number of the owner's word of 31.12.2026: not on origin/main by the brief; cited by date.

## Trail

- Read whole: the brief, the pairs file (row P9 again after its correction), `forge/FACTORY.md`, `factory/docs/story.md`, `factory/docs/free-request.md`, `free-stages.yaml`, `record-schema.yaml`, `knowledge-keys.yaml`, `gate-rules.yaml`, `story_gate.go`, `stop.go`, `back.go`, `factory/craft/report.md`.
- Read in part: `assignments.yaml` (`part_onboard_words` to `part_knowledge`, and every row from `story_sources` to the end); `gates.go::targetProblems`, `run.go::problems`, `ask.go::asked`; `factory/docs/knowledge.md` (lines on `stops`); `factory/craft/bug.md` (lines on severity); `owner-words.yaml` W-397JGZ, W-400JGZ, W-406JGZ, W-745IMT; `worklist.yaml` L-619IMT (its beginning).
- The brief names the kinds `story_check` for both checkers; in `assignments.yaml` their rows have the stages `second_tester` and `critic`.
- Mermaid was not rendered: this role has no shell.
