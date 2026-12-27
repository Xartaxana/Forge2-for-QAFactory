other-vendor review | model: gpt-6.2-sol | reviewed: 397666218f41eac3c5eac54d0915288ffeb794e8 | sessions: 4 | parts not read: none
spec: forge/specs/20261227-story-road-part-A.md

## Part A, the road

report: итоговый ответ, t-11181JHC  
Часть A: blocker, 7 блокирующих замечаний. `failure_class: spec`  
questions: none  
needed beyond the manifest: `forge/FACTORY.md`, `forge/siblings.md`, `forge/TESTING.md`, указанные в следе файлы `factory/tools/`

### Замечания

1. **A §2, валидатор `asks` отвергает первую строку поставки.** A требует «a word that is no identifier» для отказа. B §7 даёт источникам `filled:sources`, `filled:understanding`, `filled:requirements`. `rows/rows.go::identifier` допускает строчные латинские буквы, цифры и подчёркивание. Двоеточие не проходит. Та же коллизия у обоих проверяющих с `filled:findings`.  
   **Замена:** “An ask is an identifier or `filled:<section identifier>`. Validate both forms on stages and checker entries. `storyAsks` reports an unrecognised ask as a package error before the gate can pass.” Проверить обычное имя, `filled:sources`, пустой суффикс и неизвестное имя.

2. **A §§5, 7 и 14, согласие переживает исправление материала.** «The stop stands passed, no second question» действует и когда человек одновременно дал `go_on` и ответил на соседний блокирующий вопрос. Ответ возвращается аналитику, тот меняет требование, затем `openStop` видит прежнее `passed` и пропускает исправленный список в планирование. Тем же путём проходит изменение места выдачи на втором стопе. Это расходится с S8 и причиной двух стопов в плане v4.  
   **Замена:** “Deliver pending replies to the performer before advancing. Reuse `go_on` only while the material shown at that stop still stands. If a reply changes a shown row or resolves a shown form problem, reopen the stop with the delta. If the material still stands, advance on the existing `go_on`.” Проверить замену и снятие строки, ответ без изменений и обрыв после выдачи ответного брифа.

3. **A §§5 и 9, режим без ожидания скрывает текст новой остановки.** «Written and shown, and `asked` carries it» приписывает существующему пути лишний шаг. В `ask.go::asked` ветка `unattended` вызывает `carry`, которая пишет строки. Текст собирает `askText`, а в этом проходе его вызывает `park`, до которого ветка не доходит. На S8 это даёт движение без показа. M §19–20 и C-F1 используют `live`, поэтому операторский проход эту ветку не проверит.  
   **Замена:** “On comparison, night and `without`, show the stop through the shared question renderer when carrying it. Record the carry reason, write no `waiting`, and continue in the same call. An already carried stop is not shown again.” Проверить оба режима и переход `live → without`; обычный перенос вопросов оставить на действующем контракте.

4. **A §§4, 6 и 9, синтетический `Plan` смешивает разные шаги проверки.** `Checks[k].Pages` объединяет страницы по номеру проверяющего, и `checks/<k>.said.md` использует тот же номер. `run.go::stageGroups` ограничивает цикл длиной общего `Plan.Checks`. Допустимый по §2 второй шаг проверки с одним проверяющим после шага с двумя получит лишнюю группу. Даже после ограничения цикла общий файл ответов позволит первому проверяющему второго шага унаследовать ответ на совпадающую страницу. Это обход ключа строки, который требует S2.  
   **Замена:** “Use the current flow row’s checker count and scope each flow checker’s replies by stage and checker. The final hand-out checks replies through `parts` for each contributing row. Free requests retain their plan-based checker count and reply filenames.” Проверить два ряда с разным числом проверяющих и общим моментом по смыслу, но с разными идентификаторами.

5. **A §§6–7, обрыв оставляет возврат без записи для collect.** Сначала пишется `check_return`, затем вызывается `collect.Return`. При обрыве между ними правило 2 требует «hand again, write nothing». Исполнитель получит возврат, а S7 останется без файла. Обратный обрыв, после файла, но до выдачи, требует защиты от дубля. В `run.go::giveBack` тот же разрыв между строкой и файлом. `collect.go::Return` передаёт запись с текущим временем в `writeRow`, так что простой повтор вызова не даёт обещания единственности.  
   **Замена:** “Give each return a stable identity. On re-entry, finish its collect entry before handing the brief. Reuse an existing entry for that identity. Record a collect refusal through the existing `save_note` path.” Одну гарантию применить на обоих путях. Проверить обрывы до файла и после файла, до `stage_start`.

6. **A §§4, 6 и A2, нечитаемая запись смешивает отказ `next` и завершение `stop`.** A2 требует «writes no row», но `next.go::next` вызывает `endWaiting` до `newRunner`. После `go_on` и порчи записи он успеет записать `resumed`, прежде чем новый загрузчик откажет. Соседний путь `free.go::closeList` при читаемом плане превращает `stop` в `without` и вызывает `next`. Для стори это запускает финальный гейт и сохранение, хотя §5 обещает завершение.  
   **Замена:** “Check story record readability before `next` claims an answered wait. On a read error leave the wait intact and print the load and stop commands. At the final list, retain the shared close-as-done path when `planOf` can read its input. If it cannot, take the existing plain stop path without running the gate or saver.” Проверить испорченную запись после `go_on` и читаемый и нечитаемый варианты финального списка.

7. **A §10 и C §10, порядок документации оставляет A3 без владельца своей записи в момент изменения.** C назначает A3 раздел 4, затем переносит его в A2 и говорит, что строки `code.map` идут с узлом, добавившим файл. A3 создаёт `stop.go` до того, как A2 создаёт `story.md`. Та же проверка нужна для N1 и N3, поскольку C назначает их путям ту же страницу. S12 требует, чтобы узел записал свою часть и назвал её в `docs:`.  
   **Замена:** “The first node that maps a path to `story.md` creates the page and writes the section it owns. Give each later node an explicit dependency on the preceding writer of that page. Add each mapping with its file, and run the S12 checks on each affected PR.” Согласовать один порядок в A, B и C.

### Швы и полнота класса

**One road / Q6:** blocker по общему чтению порций и записи возврата. **VARIETY / Q10:** blocker по второму ряду проверки, переносимой остановке и возобновлению с нечитаемой записью. **Factory node:** blocker. Путь через свежего исполнителя предусмотрен для харнесса без продолжения сессии, но ответы `free agent: no` остаются проектной оценкой, а отказ на штатном `filled:sources` уже ломает заявленный путь. **Otherwise:** пройдены неизвестный ask, второй ряд проверяющих, одновременные ответы, повреждение записи и обрыв до и после collect. **Class completeness:** сопоставлены обе дороги таблицы, оба вида возврата, оба стопа, ответный ход и финальный список. Замена текстов F1–F7 перечитана на указанных входах.

### Выборочные сверки и след

A, план v4 и S0–S12 прочитаны целиком. B, C, M и D проверены по связанным фрагментам. В частности, `live` для оператора согласован между S11, C-F1 и M, а D переносит проверку границ индекса в общий путь без гарантии раздельного хранения ответов. Код прослежен по `rows/{rows,free_stages}.go`, `free/{run,next,ask,feed,free,changes}.go` и `collect/collect.go`. В оценке A §10 указано 510 строк кода и 415 тестов. Объём всей ветки по `forge/TESTING.md` не подтверждён.

`probe: none -- проверка спецификации через Read и Grep`. Команды, тесты, состояние git, полный поиск читателей и ветка-источник не проверялись. environment check is outside this role's tools -- a tier with Bash is needed.

## Part B, the record

Часть B: **blocker** — 9 блокирующих замечаний. `failure_class: spec`. При сверке с принятым планом v4 и швами S1–S12 нашлись случаи, где запись сохраняет ложное доказательство, гейт передаёт незавершённый шаг дальше или следующему исполнителю недоступно то, что он должен проверить.

## Замечания

1. **Правка действия сохраняет доказательство другого сценария.** B §4, «follows only while the text at place 2 is the same», сравнивает только `then`. Если в `what` заменить покупку на возврат, сохранив «виден итог», старые `LNK` и `RES` докажут возврат. Два одинаковых текста «виден итог» также переживут перестановку, хотя таблица §8 обещает освободить перемещённый результат. **Замена:** «Связи и результаты наследуются для той же проверки, если её подготовка, действие и проверяемое требование сохраняют смысл результата, а его позиция и текст сохранены. При изменении этих полей исполнитель явно подтверждает применимость прежних доказательств или записывает новые. Простое добавление результата в конец сохраняет прежние позиции». Проверить соседний неизменённый результат, смену действия и перестановку одинаковых текстов.

2. **Свежий красный может превратиться в старый зелёный.** B §4, «the last live row counts», вместе с каскадом `Stale` даёт переход `passed → failed → passed`, если закончить запуск свежего `failed`. Это же происходит для `unknown`, если закончить саму строку результата. Кроме того, правило для `passed` на `cut` принимает любое живое `evidence`. Доказательство от другого запуска формально закрывает условие. **Замена:** «Итог выбирается по последней записи для результата. Если она закончена или потеряла доказательство, итог открыт до новой записи. Доказательство, дополняющее незавершённый запуск, должно ссылаться на этот запуск через `evidence.run`». Ручной результат с самостоятельным доказательством остаётся допустимым. Источник границы между формой и смыслом — B §4 и S5.

3. **Гейт после возврата пропускает тот же пробел.** B §7 формулирует обязательные `results`, `links`, `refs` и `six_results`. A §4 прямо говорит «After a return, leftovers become `debt` rows». В текущем `free/run.go::left` именно так обрабатывается форма вне `PlanForm`. Тестировщик дважды не записал результат, затем критик получил неполную запись. У финального шага тот же дефект позволяет закончить без обязательного результата доставки. **Замена для A/B:** «После единственного возврата нерешённая обязательная проверка записи остаётся препятствием на общем пути выхода. В `live` используется существующий выход для решения человека, в `comparison` и `night` препятствие фиксируется с исходом “не завершено”, без ожидания. Записанная допустимая причина закрывает проверку формы». Проверить также незнакомый `ask` и нечитаемую запись в трёх режимах.

4. **Развязка ссылок оставляет недействительные строки за последним гейтом.** B §4 обещает, что `refs` «holds the next gate», но в B §7 `refs` есть лишь у плана и тестирования. Автор отчёта может закончить своё предположение, на которое ссылается другая живая строка, и пройти T4 с `verdict` и `six_results`. В той же таблице `requirements` считает любую живую строку `checks`, а `needs` требует «every field of one». По этому правилу в одной строке допустимы и `then`, и `not_checked`, с двумя ответами на один вопрос. **Замена:** «На выходе каждого шага общий `refs` проверяет оставшиеся обязательные ссылки. Для взаимоисключающих исходов `checks`, `links`, `cases` и `delivery` форма выбирает один вариант. Частично освобождённый список ожидаемых результатов сохраняет пригодные связи». Так сохраняется предусмотренный §8 случай с одним действующим элементом.

5. **Полномочие на запись проверяется отдельно от публикации.** B §6 получает шаг из `StepOf`, затем `Add`, `Revise` или `Stale` принимает готовый `Writer`. B §4 обещает сериализацию записей в файл, но не связывает её с переходом шага. Старый вызов может прочитать `story_test`, дождаться `story_check` и опубликовать строки от тестировщика. В текущем коде `askingStage` читает переданные строки, а `state.go::claimRows` проверяет условие в блокировке запроса. **Замена:** «Текущий `stage_start` и право на запись проверяются в той же критической секции, что и публикация записи, согласованной с переходами запроса. При смене выдачи партия отклоняется целиком». Отдельно проверить обрыв после переименования до выдачи идентификаторов. B §5 описывает ошибку снятия блокировки, а при обрыве процесс может промолчать. Путь сверки через `load` нужен до повторного `add`.

6. **Запись теряет группы требований.** План v4, ось 11, говорит «группы остаются в записи, тестировщик один». B §1 говорит «groups are gone», §3 не даёт требованиями сохранить принадлежность, S4 также перечисляет `groups` среди снятых. Для одного требования в двух группах следующий исполнитель уже не восстановит область по записи. **Замена для B/S4:** «Принадлежность требований к группам сохраняется в записи и доступна тестировщику и отчёту. Группы не делят выдачу работы». Это правка шва на сверку Лиду.

7. **Замер может остаться без пути до ассерта.** B §6 показывает `--trace` до `TST-4` и `BUG-3`, без места ассерта или ссылки на доказательство ручного результата. M §1 сохраняет этот вывод для слепой оценки, а B §14 разрешает урезать сам `--trace`. При двух ассертах одного теста судья не узнает из такой строки, какой доказывает результат. **Замена:** «В артефакте для M каждая строка трассировки ведёт к месту ассерта, к доказательству ручного результата или к записанной причине. Если сокращается вывод CLI, в том же узле обновляется команда M, сохраняющая эти связи». Проверить два ассерта одного теста и ручной результат.

8. **Законное место результата может быть отвергнуто, а чужой файл — засчитан.** B §§3, 7 и N2 ограничивают пути корнем проекта и засчитывают папку с любым файлом. `factory/RULES.md`, «Delivery and reporting», допускает внешний корень, предоставленный человеком. Папка `docs/bugs` со старым README удовлетворит условию для багов даже без результата этой стори. `paths.Place` возвращает принадлежность корню и оставляет решение вызывающему. **Замена:** «Пути проверяются общим резолвером с учётом разрешённого корня. Если место результата — папка, запись указывает файл результата этой стори в ней или причину отсутствия». Проверить путь без разрешения и папку со старым файлом.

9. **Узлы пропускают работу на общих файлах.** B §11 запускает N1–N4 без владения документацией. S12 требует, чтобы узел записал свою часть `factory/docs/story.md` в той же волне, и разрешает одного писателя страницы за раз. A §10 запускает A1, A5 и N1 вместе, позднее A4 и N4 вместе. **Замена:** «В графе A/B/C явно назначить писателя и раздел `story.md` в каждой волне по S12. До N3 свести правки `gates.go` с D, сохранив его общий читатель файлов и исходы свободного запроса». Отдельно обновить `docs:` в диспетчах этих узлов.

## Швы и полнота класса

`class completeness: blocker` — проверены соседи по записи доказательств, правке и завершению строк, выходу шага, выдаче роли и двум маршрутам общей таблицы.  
`one road: blocker` — общие `targetProblems`, `accountProblems` и проверка вердикта имеют названных потребителей. Для записи нужно закрепить общую границу полномочий, для путей — общий резолвер, для выхода — общий переход при долге.  
`otherwise / VARIETY: blocker` — незнакомый `mode` сохраняется, ручная проверка имеет путь через доказательство. Незнакомый `ask`, разрешённый внешний корень и повторный отказ требуют исходов из замечаний 3 и 8.  
`architecture: blocker` — затронуты AR-9, AR-13/14, AR-19, AR-25–29. Код может проверять принадлежность доказательства запуску, а его достаточность судит критик. В черновике B перечислены правила, но соответствующие AR-ключи не закреплены.  
`factory node: blocker` — путь для неназванного харнесса предусмотрен в A §4. Сценарий с разрешённым местом результата оставляет фабрику хуже свободного агента.

## Проверки и след

Прочитаны целиком B, план v4 и S1–S12. Поиск по A, C, M и D подтвердил потребителей полей, порядок узлов, артефакт замера и соседние правки. Прямым чтением сверены `free/{ask,run,state,gates}.go`, `local/store.go`, `paths/paths.go`, правила фабрики, инварианты рамки и карта соседей. Пары «запуск ↔ доказательство» и «правка ↔ читатель» проверены на приведённых входах статически.

По оценкам таблиц A §10 и B §11 общая ветка несёт **1 460 строк кода и 1 105 строк тестов**. Это сумма оценок, без замера git и без пересчёта после правок. Премисы о прежней ветке и цены тонкого прохода не проверялись. `probe: none` — ревью спеки, доступны Read, Grep и Glob. Код, CI и живые режимы не запускались.

`replacement texts: 1–9 re-read; not re-read: none`

## Part C with M, the texts and the measuring files

C + M: **blocker — 8 блокирующих замечаний.** `failure_class: spec`  
Область вердикта — тексты C, измерение M и их стыки. План v4 принят владельцем и служит критерием проверки.

## Замечания

1. **Первую остановку можно пройти, не увидев исправленных требований.** A §5 говорит: «Blocking questions answered together with `go_on`… the stop stands passed». Если человек одновременно соглашается идти дальше и отвечает на вопрос, меняющий требование, аналитик исправит запись, а планировщик получит версию, которую человек ещё не видел. C §4 обещает показать изменения. **Замена для A §5 и обоих текстов остановки C §4:** «Если ответ на соседний вопрос меняет показанные строки, исполнитель исправляет их, и остановка повторяется с изменениями. Согласие действует на показанную версию. Если показанное осталось прежним, согласие сохраняется». В обоих staged-текстах сохранить общие `shown`, `problems`, `record` и команды для двух видов ответа.

2. **Общий `{REC}` требует закрыть этап до выдачи страниц, нужных для закрытия.** C §§2–3 велит «Before you end run … `--open`», хотя первая реплика тестировщика нужна для выдачи страниц о кейсах и тестах. B §7 уже потребует `cases`, `results` и `links`. При передаче свежему исполнителю A §4 даёт исходный бриф и новую порцию, а исходный бриф снова велит начать с первого обхода. У второго тестировщика это ещё и повторяет инструкцию не читать результаты перед первым взглядом. **Замена для `{REC}` и обоих многочастных брифов:** «На промежуточной порции запиши сделанное и верни короткий ответ. Если ниже есть следующая порция, продолжай с неё по записи и предыдущим ответам. `--open` запускай перед завершением всего этапа или возврата на исправление».

3. **Два допустимых исхода тестирования лишаются пути записи.** C §9 велит строить проверки при отсутствии требований, но B §3 требует `checks.requirements`; строка `none` не формулирует поведение, которое можно проверить. C §2.3 также требует красный тест для каждой причины, хотя `factory/craft/bug.md` прямо допускает доказанный баг без такого теста. **Замена для C §§2.2, 2.3 и 9:** «Если требования не установлены, продолжай исследование, записывай наблюдения в `findings` и укажи предел вердикта. Когда источник или ответ устанавливает требование, добавь его и свяжи с проверкой». Для этого пути B должен разрешить добавление требования на этапе тестирования либо явно оставить его до повторного прохода аналитика. Для бага: «Один баг на подтверждённую причину продукта. Приложи красный тест, когда он возможен, иначе приложи доказательство и объясни, почему теста нет. Причины теста, данных и среды остаются в `reds`».

4. **Критик и автор отчёта получают указания, которые нельзя выполнить по перечисленным данным.** C §2.5 требует открыть доказательство ручного прохода и проверить частичный запуск. B §6 показывает, что `--trace` выдаёт идентификатор результата, а ссылки на доказательство и запуск лежат в `results`. C §2.6 требует вывести список и счётчики тестов из трассы и перечисленных секций. Тест без связи с ожидаемым результатом в трассе не появится, хотя `free_final` в `factory/data/assignments.yaml` требует учесть и упавший существующий тест вне темы запроса. **Замена:** «Критик открывает `results`, `evidence` и `runs` по идентификаторам из трассы. Автор отчёта читает `checks`, `results`, `tests`, `links` и `runs`, сверяет счётчики с последними запусками и оставляет неизвестные числа `null`».

5. **C1 меняет ремесло обеих дорог.** C §10 заменяет `check_group` в общих страницах и обещает сохранить свободный бриф через неизменный golden. В `factory/craft/stand.md` группа задаёт ещё и порядок проверок, который судит критик плана. Golden брифа не проверяет применение этой инструкции из загруженной страницы. Это конфликт S2 и решения S11, требующий решения Лида. **Замена для C1 и S11:** «На общей странице сохраняется правило выполнения проверок с общим изменяемым ресурсом. Представление порядка задаёт действующая форма плана, которую получает исполнитель. При проверке двух маршрутов свободный запрос сохраняет свой `check_group`, а стори передаёт порядок через свою запись».

6. **Четвёртый проход может зачесть ухудшение относительно запроса.** План v4 требует «ни по одной строке». M §1 требует для строк 8 и 10 только `shown`, а строку 9 сверяет только с потолком относительно свободного агента. Например, стори с худшим учётом вопросов выполнит записанный критерий, если список показан. K24 также проверяет цену и пропускает время. **Замена для таблицы, K24 и итоговой строки:** «По каждой строке запиши результат стори, результат `thin4-request-1` и сравнение. Строки 5 и 12 должны быть лучше. Отдельно запиши отношения цены и времени к свободному прогону и проверь оба потолка».

7. **M2 может правильно сложить деньги и неверно приписать их выдачам.** Сейчас `stage_cost.py::user_text` склеивает сообщения, `BRIEF` извлекает только этап, а `stage_times` измеряет интервал до гейта. Три выдачи тестировщику могут ссылаться на разные брифы одного этапа. Повторное упоминание предыдущего файла в сообщении создаёт ложную границу по формулировке M §1 «the user message that names the next one». Сумма всё равно сойдётся. **Замена для M2:** «Сопоставляй выдачу с точным `brief` из `stage_start` и сообщением передачи. Повторные ссылки границы не создают. Сохраняй действующую дедупликацию вызовов. Неоднозначная принадлежность вызова или неизвестные границы времени дают `unmeasured` для соответствующей метрики. Проверяй принадлежность вызовов наряду с суммой».

8. **У измерительного runbook две процедуры ответа на одну остановку.** M добавляет живые остановки, но меняет в старой процедуре только преамбулу и предусловие. Действующий `measure/mybooks/seeded/runbook.md`, раздел `Questions`, предписывает для стори ответы «way (2)» во время прогона и «way (1)» после его завершения. Оператор может отложить блокирующий ответ и оставить прогон ждать. **Замена для M1:** «В разделе `Questions` явно применить к `thin4-*` процедуру четвёртого прохода. Остановки и соседние блокирующие вопросы обслуживаются до следующего `next`. Имена прогонов, повтор при аннулировании и правила завершения в общих разделах относятся к выбранному проходу».

## Швы и полнота класса

`class completeness:` проверены обе остановки, обе многочастные роли, ручной и автоматический исходы, оба потребителя доказательств, общие страницы двух маршрутов и оба порога измерения. `otherwise:` в C §9 седьмой результат обещан как `delivery`, но S4 задаёт шесть ключей. Дополнительный результат следует назвать в отчёте с его местом, сохранив шесть обязательных ключей.

`one road / VARIETY: blocker` — частичная замена общего правила и передача порции свежему исполнителю теряют нужный контекст. `factory node:` формы проекта и путь без живого субагента предусмотрены. Для такого харнесса дефект воспроизводится чтением последовательности из замечания 2.

## Выборочные проверки и след

Сверил C и M целиком с v4 и S1–S12, выборочно прочитал A, B и D, код выдачи, ответов и сохранения в `factory/tools/free`, общие брифы, страницы ремесла и измеритель. Для порядка узлов сверил A3 → A2, совместную посадку A6/C1 и M1 → M2. Для тестового бюджета A6/C1 перечисляют 5 строк кода и 60 строк тестов суммарно по оценкам узлов. Бюджет всей ветки по `forge/TESTING.md` §5 не подтверждён. Слабейший тест C1 — сравнение верхних ключей `save.json`, которое не проверяет доступность данных для их заполнения.

`replacement texts:` 1–8 перечитаны на описанных входах; в замечаниях 3 и 5 требуется согласование соседних частей.  
`probe: none` — доступны Read, Glob и Grep. Команды, историю Git, живые режимы и прежнюю ветку переноса не проверял.

## Part the seams between the parts

**Стыки S1–S12: blocker — 8 блокирующих замечаний.** `failure_class: spec`. Ревью относится к пяти частям спецификации L-698CWD. План v4 использован как критерий соответствия.

## Замечания

1. **S2/S4. Первый шаг и оба проверяющих могут остаться без ворот.** A §2 отказывает любому `asks`, который «is no identifier», а B §7 задаёт `filled:sources` и `filled:findings`. Регулярное выражение `identifier` в `factory/tools/rows/rows.go` допускает буквы, цифры и подчёркивание. Второй разрыв в A §4 и B §12: `predicate` принимает T6, «when the row has asks», но у `story_check` список лежит во вложенной записи проверяющего. Сейчас `run.go::predicate` получает одну строку этапа, а `exitProblems` безусловно вызывает `Gates[pred]`. Буквальная реализация либо откажет T6 проверяющего, либо дойдёт до вызова отсутствующего обработчика. **Замена:** “An ask is an identifier or `filled:<section-id>`. Resolve the effective asks for the active performer, including checker entries, before dispatching the gate. T6 dispatches those asks through `storyAsks`. T4 runs its existing gate first, then the report’s asks.”

2. **S8. Согласие на показанный план переживает изменение плана.** A §5 прямо говорит: «Blocking questions answered together with `go_on` … the stop stands passed, no second question». C §4 просит ответить на соседние вопросы, потому что на них опирается план. Если человек одновременно даёт `go_on` и отвечает на соседний вопрос, что результаты надо положить в другой каталог, планировщик может изменить `delivery` после согласия, а тестирование начнётся без показа нового места. То же касается требования на первой остановке. В текущем `ask.go::asked` открытые вопросы и ответы к передаче разделены, а `answerTurn` возвращает ответы исполнителю. **Замена:** “After taking in answers given beside `go_on`, rerun the gate. If any row shown at that stop was added, replaced or ended, show the changes and ask again. Otherwise the existing `go_on` stands.”

3. **S7. Обрыв теряет событие для collect.** A §6 сначала пишет `check_return`, затем вызывает `collect.Return`. При обрыве между действиями правило 2 снова выдаёт работу и говорит «write nothing». Строка возврата останется, файла для collect не будет. M §1 рассчитывает на него при сборе пакета. В текущем `factory/tools/collect/collect.go::Return` запись файла выполняется отдельным вызовом `writeRow`. **Замена:** “Recovery after `check_return` must account for its collect entry before handing out the return. A cut before the collect write leaves one entry after recovery. A cut after the write leaves the same entry. A collect refusal leaves a `save_note`.” Тот же разрез надо разобрать для `gate_return`, который S7 обещает собирать на обеих дорогах.

4. **S1/S11. В графе работ пропущены зависимости на общей дороге.** S0 говорит про D «closed first», но A §10 ставит D только перед A3. По D пп. 1–6 и 15 изменения идут также в `next.go`, `feed.go`, `run.go`, `state.go` и `gates.go`. Последний файл принадлежит B-N3, который по таблице может идти одновременно с A3. Ещё один разрыв на границе публикации: B-N4 требует тест «from `free start` to a written row», а A §2 публикует маршрут только в A6, который ждёт N4. **Замена:** “D merges before A3, A2 and B-N3. B-N4 exercises `free start` and a record write against a fixture route. A6 exercises the shipped route. C1’s data and A6’s route rows and rule land together.” Это оставляет A1 и B-N1 доступными для параллельной работы.

5. **S12. `docs:` и регистрация путей расходятся с порядком появления страницы.** C §10 говорит, что A3 указывает секцию 4, которую создаст A2, а строки `code.map` идут с узлом, добавляющим файл. `forge/tools/product_docs.py::miss_of` возвращает `docs: names …, not edited`, если коммит называет известную страницу и не меняет её. `changes` собирает все совпавшие строки карты, поэтому более длинный путь не вытесняет `factory/tools/free/`. Касается также `story_gate.go` из B-N3 и `back.go`, который создаёт A2, а наполняет A4. **Замена:** “A2 creates `story.md` with sections 1–4 and registers the story paths already introduced by A3 and B-N3, as well as its own. Earlier nodes carry `docs: none -- story.md is introduced by A2`. Later nodes edit their assigned section and register each new path in the same change. The existing free-request mapping also matches the story files under `factory/tools/free/`.”

6. **S4/S10. Группы требований сняты вопреки плану.** В плане v4, «Что затронуто», ось 11 говорит «группы остаются в записи, тестировщик один». S4 относит groups к «Not taken», B §1 говорит «groups are gone», C §2.7 также их отбрасывает. История с двумя группами требований теряет сведения о группировке, хотя ограничение плана касается числа исполнителей. **Замена в S4, B и C:** “Requirement groups remain in the record. One tester works across them. If the story exceeds the tester’s context, use the existing question road.” B и C должны назвать поле и его читателя до выдачи узла.

7. **S6/S11. У аналитика есть обязательное чтение без гарантированного файла.** C §2.1 велит открыть `%(task)s/pages/impact-analysis.md` при изменении существующего поведения. C §5 выдаёт `story_sources` только `requirements` и `questions-to-person`, а дополнения пишет планировщик на следующем шаге. Ветка с изменением существующего поведения до первой остановки зависит от файла, которого бриф не обеспечивает. **Замена в C §5:** “`sources_start` hands `requirements`, `questions-to-person` and `impact-analysis`. The analyst uses `impact-analysis` when existing behaviour changes.” Пересчитать эту порцию в строке цены C.

8. **S9. Измерение по выдачам не доведено до разделения стадий и общей цены.** M §1 утверждает, что разбиение по этапам «works as it is». В `measure/mybooks/seeded/stage_cost.py::calls_by_owner` транскрипт с брифами двух этапов даёт `Unmeasured` до назначения владельца вызовов. Порядок «сначала разделить, потом назначить» не задан. Кроме того, совпадение суммы с ценой этапа не обнаружит вызовы, оставшиеся вне этапов. **Замена:** “In `--briefs`, split calls at each user message naming the next brief before assigning calls to stages. Reconcile brief totals with stage totals and all stage, leader and unnamed totals with the run total. Print `unmeasured` with the reason where attribution cannot be established.” В M2 проверить и несколько порций одного этапа, и переход между этапами.

## Вердикты по стыкам

- `class completeness: blocker` — разобраны обе дороги таблицы, ворота одиночного исполнителя и проверяющих, обе остановки, два вида возврата и порядок записи общих файлов.
- `one road / Q6 / Q12: blocker` — согласованы общие точки входа для страниц, вопросов и записи. Контракт выбора ворот расходится между данными и общим читателем.
- `VARIETY / factory node: blocker` — A §4 даёт незнакомому харнессу свежего исполнителя с прежней записью. Форматы и места результатов допускают практику проекта. Разрывы остаются в обработке ответа человека и групп требований.
- `otherwise:` в `live` остановка ждёт, в `comparison` и `night` переносится как обычный вопрос. M по решению C-F1 меряет в `live`; `measure/tools/arm.py::answer` возобновляет сессию с файлом ответа.
- `tests / Q5: blocker` — нужны свидетели для перечисленных разрезов; особенно для обрыва между строкой возврата и записью collect.
- `replacement texts: 1–8 re-read; not re-read: none`.

## След

План v4 и файл стыков прочитаны целиком. По A–D и M сверены таблицы краёв, контракты и узлы; по исходникам — `predicate`, `exitProblems`, `gateHanded`, `asked`, `answerTurn`, `collect.Return`, `product_docs.py::changes` и `stage_cost.py::calls_by_owner`. Это статическая проверка. Команды, пробы и тесты не запускались; перенос из `w/story-flow`, состояние git и живой прогон не проверялись.  
`probe: none -- только Read, Glob и Grep`.

## The Lead's marks (27.12.2026, session de7766db; each reread at its source)

32 findings: 27 real, 3 false (B3, C5, S7), 2 taste (B5, S8). 8 of the real repeat another one here (B9, C1, S1 to S6), so 19 distinct; 17 of those our critic had not named (all but A5, known as L-701YTF, and B6, our F9). Fixed in the parts in one round with ours; the shared rulings: seams, S13.

Part A
- A1 real, new: `rows.go::identifier` is `^[a-z][a-z0-9_]*$`, so `filled:sources` was refused. A section 2.
- A2 real, new: consent outlived a change of what was shown. The stop opens again with the change alone. A section 5.
- A3 real as a contradiction of words: `ask.go::asked` writes a `carried` row and prints nothing. The words are corrected (nobody is there to read); no code.
- A4 real: the reader took a second row with checkers, the replies' files are kept by number. Closed by a refusal in the reader, one line. A section 2.
- A5 real, known: L-701YTF holds the same gap of `giveBack`; both kinds close there. Not in this spec: one line of a count is lost, the person loses nothing.
- A6 real, new: `next.go::next` calls `endWaiting` before `newRunner`, so `resumed` was written before the refusal. The order is turned. The half on `stop` at the list is as asked already: `closeList` takes an unread plan for a plain stop.
- A7 real, new: a `docs:` line that names a page the commit does not edit is a miss (`product_docs.py::miss_of`). C section 10.

Part B
- B1 real, new: a changed `what` kept the old proof. B section 4.
- B2 real, new: an ended failure let an older pass count; and a pass on a cut run took any evidence. B section 4.
- B3 false as a defect: one return, then a debt, is the road's rule for every gate but the free planner's, and the plan removed the rounds; where the debt is seen stands now in S13.
- B4 real in part: `refs` was not asked at the report; added, no code. The row with both `then` and `not_checked` is taste: its results are asked either way.
- B5 taste: the old worker's write is refused by the `steps` of the section; what is left is a window between two calls of one process.
- B6 real against the plan as it stood; decided by the Architect the other way, D-151CWD. Our F9.
- B7 real, new: the trace did not lead to the assert. The link's id joins the trace line, and M puts the rows into `trace.txt`.
- B8 real in part, new: a project may keep its tests or results outside its folder; allowed for those four fields. The old file in a folder is false: `cases.path`, `tests.files` and `bugs.file` are each checked by themselves.
- B9 real, repeats A7 and S4.

Part C with M
- C1 repeats A2.
- C2 real, new: `{REC}` ordered the closing check before the last part, and a fresh worker had no line to go on from. C sections 2 and 3.
- C3 real, new, both halves: a check with no requirement had nothing to name; `bug.md` lets a bug stand with no red test.
- C4 real, new: the report was told to count tests and did not load them.
- C5 false: no data or code of the free request names `check_group` (0 hits in `factory/data` and `factory/tools`; the same search over `factory/craft` finds 4), so nothing of its plan changes. The reason now stands in C1.
- C6 real, new: the plan says no row worse; rows 8 and 10 were only `shown`, time was not in K24. M.
- C7 real: repeated names of a brief made false borders. M2.
- C8 real, new: the standing step 7 gives answers after the run. M1.

The seams
- S1 real, repeats A1 and our F3. S2 repeats A2. S3 repeats A5.
- S4 real: D changes `gates.go` and `next.go`, which N3 and A2 change. The order names D before them; the rest is our F7.
- S5 repeats A7; its text is taken.
- S6 repeats B6.
- S7 false: `record.go::craftFiles` writes every page of the index to `pages/` at the start, so the analyst has the file.
- S8 taste: each step has a fresh worker, so no transcript holds briefs of two steps, and `stage_cost.py::split` already compares the sum with the run's price.
