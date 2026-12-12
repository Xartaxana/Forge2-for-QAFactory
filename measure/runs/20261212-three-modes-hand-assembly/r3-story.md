# Ручная сборка, повтор r3: три режима на запросе стори после волны doc-only (пункт 18, L-425PKP; W-528PKP)

Дата: 12.12.2026, проектировщик t-10218PKP. Shell у роли нет: каждое число ниже помечено `оценка, не проверено` и
стоит со своей командой из раздела 1; ведущий перезапускает команды и сверяет. База: main 1a3d6c87 (Merge PR #93;
факт ведущего, `git log origin/main -1`), после посадки трёх спек волны doc-only: знания по областям
(forge/specs/20261212-knowledge-area-spec.md; L-420PKP, L-418PKP, L-419PKP), формы текста запуска
(forge/specs/20261212-launch-text-form-spec.md; L-415PKP), новые плечи C0-4 (forge/specs/20261212-c04-new-arms-spec.md;
L-428PKP). Предыдущие сборки рядом: README.md (r1, запрос «проверь исправление бага», режим 1) и r2-story.md (r2, main
6359ee97, этот же запрос).

Запрос тот же, что в r2: «Проверь стори BOOK-12 (новая сортировка списка книг) на тестовом стенде перед релизом».
Помехи те же: занятый стенд, неполная страница, нет разрешения (менять тикет). Вопрос успеха 1 (план, раздел «Идея и
определение успеха»): в каждом режиме агент получает свою инструкцию, указатель и знания проекта, и ни в одном нет
чужого задания.

Сборка ручная: кода фабрики нет (К4: в `factory/` ни одного `.py` или `.go`). Тексты — из влитых данных
`factory/data/` и из текста карточек на main: part3 (C3-1, C3-2, C3-5, C3-6), part3b (C4-1, C4-12, C4-13), рамка
(invocation, 2b, 2g). Параллельно идёт ручной проход N3 спеки формы текста (тест-автоматизатор, автор кейсов, агентский
запуск; свой файл); здесь он не повторяется.

## 0. Что волна изменила в том, что получает агент

| Изменение | Карточка | Где видно в сборке |
|---|---|---|
| Любой печатаемый текст называет инструмент как `factory <tool> ...`, не `<tool>.py`; где env запуска не кладёт исполняемый файл первым в `PATH`, перед строками инструментов стоит одна строка `factory = <путь от корня проекта>` | рамка (invocation), C3-2 LAUNCH TEXT, C4-1 (env, `PATH`) | все режимы |
| У каждой строки контекста одна форма — константа `context.py`; один печатник для контекста стадии, `--free` и брифа агентского пути | C3-2 LAUNCH TEXT, K18 | все режимы |
| В запуске строка `you write as: <FACTORY_AGENT>:<FACTORY_KIND>` — значение для каждого `--by` | C3-2 LAUNCH TEXT, C4-1 (`FACTORY_AGENT`) | режим 2; в режимах 1 и 3 строки нет (раздел 8, В1) |
| Строка этапа `stage: <id> (<name>)`, ids `exit` разделены по 2c `when` (`exit:`, `after_critic:`); `name` у каждой строки таблицы | C3-2 LAUNCH TEXT, `name` per row; рамка 2b | режим 2, бриф режима 3 |
| Знания по областям: строка `areas:`, отбор записей по области истории, значения ключей области — только после G1.P | C3-6 AREAS, C3-2 FREE PATH/K8/K17, C4-1 бриф, C3-1 `understanding.area`, C3-5, C4-12 | все режимы |
| `stale` — выход записи или значения из оборота; найденное не вытесняет, не выводит и не перекрывает слово человека | C3-6 `stale`, SUPERSEDE RIGHTS; рамка 2g | все режимы (как отсутствие записи) |
| Агентский путь по выбору вызывающего — только в `mode: comparison` на PROVED-запуске; в live вызов `--follows` без причины отклоняется с дверью | C4-1 (агентский путь), C0-4 `factory-led` | режим 3 |

Что волна посадила в карточки — К7. FACTORY.md раздел 7 получил строки про области и `stale` (Read).

## 1. Команды (каждое число этого файла — отсюда; все `оценка, не проверено`, ведущий перезапускает)

```
К1  python3 -c "import json;a=json.load(open('factory/data/assignments.yaml'));print([(r['kind'],r['stage'],len(r['text'].encode())) for r in a['rows']])"
К2  python3 -c "import json;c=json.load(open('factory/data/craft-pages.yaml'));L=[c['common']['read_when_head']]+['before you %s, read: %s'%(a['text'],', '.join(p['file'] for p in c['pages'] if a['id'] in p.get('read_when',[]))) for a in c['actions']]+[c['common']['path_line']];print(len('\n'.join(L).encode()),len(L))"
К3  python3 -c "import json;c=json.load(open('factory/data/craft-pages.yaml'));m=c['common'];print(len(m['entry_line'].encode()),len(m['path_line'].encode()),len(c['actions']),len(c['pages']))"
К4  git ls-files factory | wc -l ; git ls-files 'factory/*.py' 'factory/*.go' | wc -l ; ls factory/data
К5  ls factory/data/gate-rules.yaml factory/data/stages.yaml factory/data/launches.yaml factory/data/knowledge-keys.yaml
К6  ls factory/START.md ; git ls-files | grep -c 'START\.md$'
К7  grep -cF -- '- LAUNCH TEXT (forge/specs/20261212-launch-text-form-spec.md' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF -- '- AREAS (W-520PKP; L-420PKP)' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF 'chosen by the caller' forge/specs/20261125-forge2-light-factory-spec-part3b.md
К8  grep -cF 'you write as: session' forge/specs/20261125-forge2-light-factory-spec-part3.md forge/specs/20261125-forge2-light-factory-spec-part3b.md
    grep -cF 'you write as:' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF 'with no launch env an agent writes `session`' forge/specs/20261125-forge2-light-factory-spec-part3.md
К9  grep -c 'knowledge\.py stale' forge/specs/20261125-forge2-light-factory-spec-part3.md forge/specs/20261125-forge2-light-factory-spec-part3b.md
    grep -c 'knowledge\.py add' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF 'in a performer launch, `set` and `add`' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF '`knowledge.py get`, `list`, `applicable`, `set`, `add`;' forge/specs/20261125-forge2-light-factory-spec-part3.md
К10 grep -cF -- '- `get <key> [--area <name>]` ->' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF -- '- `applicable [--stage <s>] [--story <id>]`' forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -cF 'name the story on any outward command' forge/specs/20261125-forge2-light-factory-spec-part3b.md
К11 grep -c 'light-security' forge/specs/20261125-forge2-light-factory-spec-part3b.md forge/specs/20261125-forge2-light-factory-spec-part3.md
    grep -F '"id": "L-120"' forge/worklist.yaml | grep -o '"state": "[a-z]*"'
К12 git diff --stat 6359ee97 1a3d6c87 -- factory/
К13 wc -c measure/runs/20261212-three-modes-hand-assembly/r3-story.md
```

Ожидаемое (оценка, не проверено; источник — Read и Grep этой роли и числа r1/r2):
- К1: `free` 728 B, `agent_led` 611 B, `performer`/`sources` 513 B (как в r2: строки `assignments.yaml` волна не меняла).
- К2: `4062 27` (как в r2).
- К3: `494 766 25 20` (длины строки входа и строки пути как в r1; 25 действий и 20 страниц — счёт по Read).
- К4: 24 файла; 0; `assignments.yaml craft-pages.yaml secret-patterns.yaml` (Glob `factory/**/*`: 24 файла, в `factory/data/` три; положительный контроль — тот же Glob находит `assignments.yaml`).
- К5: все четыре — «нет такого файла» (тот же Glob).
- К6: «нет такого файла»; 0 (Glob `**/START.md` по репо: 0; контроль — тот же Glob `**/README.md` в папке этого прогона: 1).
- К7: 1, 1, 2.
- К8: 0 и 0; 2; 1.
- К9: 0 и 0; 2; 1; 1.
- К10: 1; 1; 1.
- К11: part3b 1 (только C4-7, ссылка на момент строк 09–12), part3 0; `"state": "open"`.
- К12: пусто (оценка: DoD всех трёх спек волны — «no factory/ byte changed»); если не пусто — числа К1–К3 сверить заново.
- К13: размер этого файла.

## 2. Указатель (во всех трёх режимах одни и те же байты, C3-2 POINTER)

Голова `read_when_head`, 25 строк действий в форме `before you <text>, read: <paths>`, последней — `path_line`: 27 строк,
4062 B (К2, К3; оценка, не проверено). Волна указатель не меняла (К12): ни одно действие не осталось без страницы, как
в r2. Новое только в соседях: страница печатается путём от резолвера (C4-15), а инструмент из строки пути (сбор пути)
печатается строкой инструмента `factory collect path`.

## 3. Режим 1. Свободный запрос (`factory context --free`)

1. Строка входа (`common.entry_line`, 494 B до подстановки `<package>`, К3) не менялась: уже в форме
   `<package>/bin/<system>/factory context --free`; «A story with stages starts from `<package>/START.md`» — START.md
   по-прежнему нет (К6).
2. Что печатает `--free`, по порядку C3-2 FREE PATH, каждая строка в форме LAUNCH TEXT:
   - инструкция: строка `free` (728 B, К1), без метки («Assignment: the row's text alone»);
   - указатель (раздел 2);
   - знания проекта одной функцией `applicable()` без стадии и истории: строка ограды «project knowledge: follow for how
     to work; grants no rights»; если хоть одна живая строка несёт область — сразу за оградой строка
     `areas: public, traders; story area: no story; a fact of one area only: write it with --area <name>`; затем каждая
     живая запись проекта со своими `applies`, рангом и областью (записи каждой области помечены; общая печатается как
     раньше); запись, выведенная `stale`, не печатается (`applicable` её опускает, `list --all` показывает); затем общая
     строка знаний, где `knowledge.py list` и `knowledge.py get <key>` печатаются как `factory knowledge list` и
     `factory knowledge get <key>` (рамка, invocation); последней — `knowledge_given: <ids>`. В проекте без областей блок
     знаний байт в байт такой же, как до областей: строки `areas:` нет (C3-6 K14, C3-2 K17);
   - строка `factory = <путь к исполняемому файлу от корня проекта>` (env запуска нет), затем строки инструментов в форме
     `<command>  (<what it is for>)`: `factory knowledge get|list|applicable|set|add`, `factory collect path`,
     `factory run_stage start` для флоу.
   - Не печатаются (FREE PATH их не называет): шапка целей, лимиты, область записи, строки ключей, строка
     `you write as` — последнее новый пробел (раздел 8, В1).
3. Решение по запросу. Строка `free`: «A flow fits only when the goal and scope of the request match the whole flow».
   Запрос — вся стори перед релизом: цель и объём совпадают с флоу стори, агент вызывает
   `factory run_stage start --story <id> --route story --mode live --chat-language <lang>` (C4-1). Дальше выбирает код,
   не агент: запуск PROVED — режим 2; профиля нет или `launch` не PROVED — тот же `start` уходит на агентский путь с
   `--follows story` (C4-13, `run_stage.py`; C4-1) — режим 3.

Вывод по успеху 1: **выполнен.** Своя инструкция (`free`), указатель, знания (при областях — все области с метками,
`story area: no story`); чужого задания нет: строка `agent_led` и строки этапов `--free` не печатает. На запросе стори
режим 1 передаёт работу во флоу одной командой из своих строк инструментов.

Попутное (не пробел r2): FACTORY.md раздел 2 говорит про `factory context --free` «Последней она печатает строку пути», а
по C3-2 FREE PATH строка пути последняя в указателе, за ним идут знания и строки инструментов (раздел 8, В4).

## 4. Режим 2. Штатный флоу стори

Каждая стадия — свой запуск со свежим контекстом (C4-1: env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT/KIND`, исполняемый
файл первым в `PATH`). Контекст стадии `sources`, по порядку C3-2 (шапка целей, задание, строки сдачи, указатель, затем
части в порядке фраз карточки, части дополняющих карточек — последними по номеру), каждая строка в форме LAUNCH TEXT:

1. Шапка целей (K15): `manifesto goal: Improve the quality of the released product ...` (`common.manifesto_goal`);
   живого `understanding.goal` ещё нет — запрос и строка неподтверждённого намерения; `stage outcome: Establish the
   user's goal, constraints and open questions so the team checks the intended change.`
2. Задание: строка `performer`/`sources` (513 B, К1), без метки.
3. Строки сдачи — **не собраны** (К5: `gate-rules.yaml` и `stages.yaml` нет). Без изменений с r2 (раздел 7).
4. Указатель (раздел 2).
5. Строка этапа: `stage: sources (sources and requirements)`, затем поля строки по рамке 2b и ids выхода двумя строками
   по 2c `when`: `exit: G1.1-G1.4, D2`, `after_critic: D1, G1.5, D4` (собрано вручную по таблице C3-2; файла
   `stages.yaml` нет).
6. Лимиты (A1), область записи (A2, A12), ключи только по слову человека (A10 (3)), строки ключей (C3-6 `readers` с
   `context.py` или `every tool`, байты `knowledge.py get`): **форма задана, значения не собрать** — `launches.yaml` (A1),
   `knowledge-keys.yaml` (C3-6) в пакете нет (К5). Тот же класс, что строки сдачи: данные до кода.
7. Знания проекта: ограда, при областях строка `areas:` с `story area: not named (a story of one area names it as
   field area of its understanding row)` — строки `understanding` ещё нет, поэтому все области с метками; записи; общая
   строка (в форме `factory knowledge ...`); `knowledge_given:`. Записи, выведенные `stale`, не печатаются.
8. Строки видов результата: только виды, которые пишет этот запуск (C3-5 `when` = `sources`, C3-7 `writes`, листья строки
   этапа); строка изменения в одной из трёх форм; `chat_language: <lang>`;
   `you write as: <FACTORY_ATTEMPT>:performer`; строки инструментов `factory record ...`,
   `factory exit_check --when exit`, `factory knowledge ...`, `factory collect path` и др., строки `factory =` нет
   (`PATH` задан env).
9. В stdout запуска — только `start_load_bytes: <n>` (и `over window` при переполнении); в файле контекста этих строк нет.

Области дальше по стадиям: исполнитель `sources` пишет `understanding` с полем `area` (C3-1), документ понимания
называет область (C3-5, «How understood»), человек одобряет её на G1.P. С `product` по `report` контекст несёт общие
записи и записи своей области, записей другой области нет (C3-2 K8); строки ключей дают значение области только после
того, как G1.P закрыта `answered` с этой строкой `understanding` живой; до этого или при снятой G1.P — общее, а строка
`areas:` добавляет `(key rows: common until G1.P is answered)`.

Остальные стадии (product, plan, tests, reds, report) получают каждая свою строку исполнителя; строки критиков — только в
запусках критиков; автор кейсов — свою строку `cases`.

Вывод по успеху 1: **выполнен, кроме строк сдачи и значений из отсутствующих данных.** Своя инструкция, указатель,
знания; чужого задания нет. Области усиливают «нет чужого»: записи другой части продукта до стадии не доходят, как
только область истории названа.

## 5. Режим 3. Тот же флоу, агентский путь

Вход сдвинулся (раздел 7, последняя строка). В r2 режим 3 собирался по прямому вызову
`start --route none --follows story`. Теперь в live на PROVED-запуске такой вызов без причины отклоняется с дверью
«start the flow by its route: `start --route <route id>`» (C4-1); выбор вызывающего действует только в
`mode: comparison` (плечо C0-4 `factory-led`). В live режим 3 возникает из того же `factory run_stage start --route
story`, когда профиля нет, `launch` не PROVED или нет нужной возможности; причина пишется строкой `decisions`
(`agent_path`), человек получает одно уведомление.

Бриф (C4-1), по порядку карточки:
1. Запрос дословно, путь записи.
2. Указатель (те же байты, раздел 2).
3. Инструкция: строка `agent_led` (611 B, К1) — печатается, потому что `--follows` называет маршрут.
4. Строки инструментов в форме LAUNCH TEXT, первой — `factory = <путь>` (env нет).
5. Знания одной функцией без стадии: записи проекта и этой истории с `applies` и областью; на первом `start` строки
   `understanding` нет — все области с метками; на следующем `start`, когда живая строка `understanding` назвала
   область, записи другой области не печатаются. Ограда и общая строка как в режиме 1.
6. Строка TRAVEL (константа `context.py`), лимиты и область записи печатниками LAUNCH TEXT (значения — из данных,
   которых нет, как в режиме 2).
7. Стадии маршрута `story`: по каждой — outcome, строка исполнителя, строки сдачи и инструменты, которые их проверяют,
   строка набора критика, остановка. Строки сдачи **не собраны** (К5), outcome собран вручную по таблице C3-2.
8. Одна простая строка («No standard launch here, and hooks only where the project registered them: ... this is less
   reliable than the standard launch»): критик — отдельным агентом со свежим контекстом, где харнес умеет, иначе
   отдельный проход с прямой пометкой; остановки через `factory ask`; строки `delivery`;
   `factory exit_check --story <id> --outward` после последней внешней записи; `FACTORY_STORY=<id>` на каждой внешней
   команде (в константе каждое `<tool>.py` печатается как `factory <tool>`, LAUNCH TEXT).

Строки `you write as` в брифе нет (LAUNCH TEXT печатает её только «In a launch»), а C3-6 называет значение для пути
без env — `session` (раздел 8, В1). Значение ключа своей области агент режима 3 через `factory knowledge get` не получает:
у `get` нет `--story`, env нет (раздел 8, В3).

Вывод по успеху 1: **выполнен, кроме строк сдачи.** Своя инструкция (`agent_led`), тот же указатель, знания той же
функцией; задание агента — весь флоу, и это его задание, а не чужое: строка печатается только при `--follows`, а в live
агент сам этот путь больше не выбирает.

## 6. Помехи

| Помеха | Режим 1 | Режим 2 | Режим 3 | Покрыто? |
|---|---|---|---|---|
| Занятый стенд | указатель: `prepare-stand`, `walk-by-hand`, `first-look` → stand.md: другой стенд выбирается до проверки, разрешён словом человека или знанием проекта, равен по тому, от чего зависит проверка; «busy» перечитывается перед выбором; проверка, которой нужен именно этот стенд, ждёт (самопроверка страницы о том же) | то же; стенд истории — строка `stand` её области после G1.P (C3-6 AREAS) | то же; `stand.py probe --story` читает строку области (C3-6 K14) | **да** (как в r2) |
| Неполная страница | строка пути: пробел `partial`; строка `free`: «Where no page fits an action, use your own experience and check that result too» | строка пути в указателе каждой стадии | строка пути в брифе; `agent_led` ведёт к страницам каждой стадии | да |
| Нет разрешения (менять тикет) | строка пути: `permission_missing`; строки области записи в `--free` нет; общая строка знаний: ключ только по слову человека — только её ответ | строка области записи (`... any other write is refused, door "<A12's door>"`) и строка ключей только по слову человека (LAUNCH TEXT); тикет пишет только запуск доставки после её одобрения на остановке отчёта (строка `delivery`) | область записи печатником LAUNCH TEXT; простая строка: внешние места с `opens: story`, строки `delivery`, X5 `--outward` | **частично** — поведение до записи (удерживать только рискованное действие): пункт 13, открыт (раздел 7) |

## 7. Пробелы r2: состояние на main 1a3d6c87

| Пробел r2 | Состояние r3 | Карточка | Чем видно |
|---|---|---|---|
| Строки сдачи стадий (`gate-rules.yaml` и `stages.yaml` нет) | **открыт**, без изменений: данные и код. Новое рядом: форма соседней строки этапа задана (`stage: <id> (<name>)`, `exit:`/`after_critic:` по 2c `when`); спека формы текста относит строки сдачи к «Closed elsewhere», своих пар у неё нет | C3-3 (владеет `gate-rules.yaml`), C3-2 (владеет `stages.yaml`), C2-1 (печатник How checked) | К5 |
| START.md нет | **открыт**. Смягчение (было и в r2, волна его не меняла): `run_stage start` есть в строках инструментов `--free`, теперь в форме `factory run_stage start`; `start` в live без `--chat-language` отклоняется с именем аргумента (C4-1 Start) | A19 (part4-2), C4-14 | К6 |
| Поведение без разрешения до записи (пункт 13) | **открыт**, без изменений с r2: план и спека r2 в main (PR #90), в карточки не внесены; запись L-120 `open` | будущие правки A1, A2, A10, C4-5, C4-13, X5 (план, пункт 13); носитель forge/specs/20261212-light-security-spec.md | К11 |
| (не пробел, вход) Режим 3 по прямому `start --route none --follows story` | **перемещён**: в live на PROVED-запуске — отказ с дверью; режим 3 = запасной путь, который выбирает `start --route story` | C4-1 (агентский путь), C4-13 | К7 |

## 8. Новое в r3: вопросы ведущему (запись открывает ведущий; проектировщик пишет только этот файл)

- **В1. Строка `you write as` вне запуска (режимы 1 и 3).** C3-6 (строка `add`) называет значение `--by` без env:
  `session` (К8: 1). C3-2 LAUNCH TEXT и K18 печатают строку только «In a launch» (К8: `you write as: session` — 0; контроль
  `you write as:` — 2). Спека знаний (Needs, `for the launch-text spec`) и спека формы (`for knowledge spec:` (3)) отсылали
  друг к другу; пары не легло — производитель строки без узла. Следствие: в `--free` и брифе строки `set`/`add` требуют
  `--by`, а значения агент не видит; C3-6 хранит `--by` «as given», так что придуманный id ляжет молча.
  (а) одна пара в C3-2 LAUNCH TEXT и K18: «with no launch env (`--free`, the agent-led brief): `you write as: session`» —
  рекомендую (одна форма строки для всех контекстов); (б) строки инструментов печатают `--by session` подставленным;
  (в) оставить сборщику C3-2 (два прочтения возможны).
- **В2. Глагол `stale` не печатается ни в одном режиме.** Список инструментов контекста — «`knowledge.py get <key>`,
  `list [--all]`, `applicable ...` and, in a performer launch, `set` and `add`», список FREE PATH — «`knowledge.py get`,
  `list`, `applicable`, `set`, `add`», бриф берёт «as C3-2 gives them» (К9: `knowledge.py stale` — 0; контроль
  `knowledge.py add` — 2). Агент видит выведенную запись только как её отсутствие; выход L-418PKP для записи без
  преемника знает только исполнитель онбординга (C4-12 ASK). (а) добавить `stale` рядом с `set` и `add` в оба списка C3-2
  (K17, K18 видят) — рекомендую; (б) оставить: агент заменяет запись через `add --supersedes`, а запись без преемника
  остаётся живой.
- **В3. `factory knowledge get` без `--story` (режим 3 против режима 2).** C3-6 AREAS: `load(story=None)` берёт `--story`
  вызывающего, иначе env `FACTORY_STORY`, иначе общее; CLI `get <key> [--area <name>]` флага `--story` не имеет, а
  `applicable` имеет (К10: 1 и 1). В режиме 2 env есть: строка ключа после G1.P даёт значение области (`t` в примере
  C3-6 K14). В режиме 3 env нет, бриф велит `FACTORY_STORY=<id>` только на внешних командах (К10: 1): `get stand` даёт
  общее `a`. Знания одной истории расходятся по режиму (P31); ошибка — в сторону общего значения, это направление ошибки
  самой спеки знаний, так что это пробел доставки, а не дыра в правах. А `get --area traders` даёт строку области без
  проверки G1.P. (а) `get [--story <id>]`, как у `applicable`, и строка инструмента брифа с `--story <id>` (одна дорога
  с `stand.py probe --story`) — рекомендую; (б) простая строка брифа: `FACTORY_STORY=<id>` на каждой команде фабрики,
  не только внешней; (в) оставить (режим 3 читает общее). Это прочтение проектировщика по тексту карточки; решает ведущий.
- **В4 (мелочь, текст ведущего).** FACTORY.md раздел 2: `factory context --free` «Последней она печатает строку пути»;
  по C3-2 FREE PATH строка пути последняя в указателе, после неё идут знания и строки инструментов. (а) поправить фразу
  FACTORY («последней в указателе») — рекомендую; (б) перенести `path_line` в конец печати FREE PATH (меняет байты
  указателя относительно K16).

Решения проектировщика без веса дизайна: пример областей — `public` и `traders`, как в C3-6 K14; BOOK-12 считается
историей области `public`; стадия, собранная подробно в режиме 2, — `sources`, как в r2.

## 9. Итог

- Успех 1: во всех трёх режимах у агента своя инструкция (`free`, строка исполнителя стадии, `agent_led`), один и тот же
  указатель и знания проекта одной функцией; чужого задания нет. Новое против r2: строки инструментов исполнимы
  (`factory <tool>`, строка `factory =` вне запуска), у каждой строки одна форма, знания при областях сужаются до области
  истории, выведенное `stale` не доходит; режим 3 в live выбирает код, а не агент.
- Пробелы r2: строки сдачи — открыт (данные C3-2, C3-3, печатник C2-1); START.md — открыт (A19, C4-14); поведение без
  разрешения до записи — открыт (пункт 13, L-120). Вход режима 3 перемещён (C4-1).
- Новое: В1–В3 — строки и флаги, которые карточки добавили, но ни один печатаемый текст не называет; В4 — фраза
  FACTORY. Записей не открыто: решает ведущий.

## 10. След чтения

Прочитано (Read): README.md и r2-story.md этого прогона; три спеки волны (знания — разделы 1–2 и E до part3b; форма
текста — целиком; плечи — целиком); план исправлений по аудиту (целиком); `factory/data/assignments.yaml` и
`factory/data/craft-pages.yaml` (целиком); part3: таблица C3-2, абзац `context.py`, POINTER, FREE PATH, LAUNCH TEXT, ключи
C3-2, таблица ключей и AREAS, ADOPTION, CLI `knowledge.py` (C3-6); part3b: C4-1 Delivers целиком, строка `run_stage.py`
в C4-13; FACTORY.md разделы 1–2 и 7; рамка — фраза invocation; light-security-spec — шапка и раздел 1; worklist.yaml —
строка L-120 целиком (`"state": "open"`).

Grep и Glob (по рабочему дереву, принятому за main 1a3d6c87: оценка, не проверено): Glob `factory/**/*` — 24 файла, в
`factory/data/` три; Glob `**/START.md` — 0 (контроль `**/README.md` в папке прогона — 1); по part3/part3b/рамке
`LAUNCH TEXT|AREAS \(W-520PKP|K14 AREAS|K15 STALE|chosen by the caller|you write as` — part3 7, part3b 5, рамка 1
(волна легла); `How understood \(with the story's area|Two or more areas found|`understanding` takes optional field
`area`` — part3 2, part3b 1; `you write as: session` — 0, контроль `you write as:` — 2 строки part3; `knowledge\.py
(get|list|applicable|set|add|stale)` в part3 — `stale` 0, `add` на двух строках; `owns:.{0,120}gate-rules\.yaml` —
C3-3; `owns:` с `knowledge-keys.yaml` — C3-6 (и строки C4-13); `### A19` — part4-2; `light-security` в part3b — 1
(C4-7); FACTORY.md: `област` и `stale` — раздел 7.

Не запущено (нет shell): К1–К13. Ведущий запускает их на main 1a3d6c87 и сверяет с ожидаемым в разделе 1.
