# Безопасность лёгкой фабрики · стыки спецификаций

12 декабря 2026 г. · [срез 37b4ef1](https://github.com/Xartaxana/Forge2-for-QAFactory/tree/37b4ef1e986054e61798bd65529110b226c33337) · [аудит, № 13 и 14, W-524PKP](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261212-audit-fixes-plan.md). Сверены договорённости в спецификациях. Правая колонка показывает места для изменения при проектировании.

**Одна проверка действия для всех путей.** [Ось 1](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/siblings.md) связывает хук, инструмент и всех писателей одного хранилища. Обычный вопрос в чате обходится без записи стори. Если пользователь выбрал флоу и запуск не подтверждён, агент сохраняет этапы через `--route none --follows <route>`. Право зависит от действия, цели и условий исполнения.

| Источник и ключ | Что закреплено и где расходятся тексты | Что согласовать |
|---|---|---|
| [Свободный путь, Edges](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261212-free-path-blocks-spec.md) · [C4-1 K6](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) · [C3-2 K17, C3-6 K13](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3.md) | `factory context --free` даёт страницы и знания без этапа. Агент может открыть запись `--route none` без `--follows`. Без исполняемого файла остаются страницы. | Входная строка помогает найти материалы. Решение проверяется до эффекта, включая прямой вызов без входной строки. При недостатке подтверждений оставить локальный результат и назвать пропущенное действие. |
| [C4-12 LOOK, ASK, AGAIN, OB.1](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) · [A2 K4, K7](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part4.md) | `test_base` предусматривает запуск теста ещё до вопросов. `stand` смотрит в том числе env-файлы. `test_places` откладывает `repositories` до G3.P. При свободном запросе такого согласования может не случиться. | До подтверждения использовать безопасные метаданные. Отложить запуск неизвестной команды, чтение чувствительных значений и активное обращение к стенду. В существующей пачке ASK предложить границы жёлтой зоны. Сохранить лимит десяти вопросов этапа и повторное использование актуальных ответов. Если меняется порядок утверждения корней, явно изменить A2 и A10. |
| [C4-13 PROBE, REGISTER, K12 · C4-5 K4](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) · [A11, A12, A19](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part4-2.md) | Профиль проверяют до запуска маршрута. PROBE сам запускает процесс до регистрации. `hook_registration.<place>` и запись входной строки спрашиваются отдельно от вопросов этапа. `probe_state` учитывает изменения версии, профиля и регистрации. Возможен `restrict_tools` со значением `unrestricted`. | Применить безопасный минимум и к самой пробе. Считать отдельно доказательства запуска, блокировки действия на конкретном канале и измерения расхода. Проверить смену профиля и устаревшие подтверждения. Повторно использовать `probe_state`, не вводить второй профиль. |
| [A10 K1–K5, K-new](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part4-2.md) · [C3-6 source_must_be](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3.md) · [C4-3 Live decisions](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) | Текст проекта и найденная практика не дают прав. Произвольные слова без стори допустимы как источник знания. Для `hook_registration` предусмотрен специальный вопрос уровня проекта. G3.P связан с конкретными `sets_keys`. | Зафиксировать происхождение и содержание подтверждения жёлтой зоны через общий механизм вопросов. Различать границы проекта, согласие на конкретный эффект и одобрение результата. Файл, доступный агенту на запись, сам по себе не доказывает согласие. |
| [A2 K1–K7, K9](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part4.md) · [C4-15 Rel, C4-5 K2](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) · [план 7а, пп. 1, 7](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261202-factory-security-plan.md) | Самый длинный корень и `test_form` решают вопрос места. K1 разрешает точечное изменение исходника по ответу. W-342 требует отдельный вопрос сразу при удалении или ослаблении старого теста. | Проверить вид действия сверх проверки пути. Явно решить судьбу исключения K1 при запрете правки продукта. Использовать один `Rel` и сопоставление путей. При сомнении сохранить предложение изменения. Семантическое ослабление теста требует оценки и вне флоу. |
| [C3-1 permitted, note_write · C3-3 K21 OUTWARD](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3.md) · [C4-5 K2](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) | В Edges ссылка на A2 K5 для работы без записи ошибочна. K5 описывает обнаружение изменения после запуска. K2 требует стори для внешней записи по разрешению. `exit_check.py --story <id> --outward` проверяет X5 по записи. K21 возвращает успех и при отсутствии строк отправки и записи. | Исправить ссылку. Для исключения с разовым разрешением использовать существующие `permissions`, момент `seq` и атомарный `note_write`. Без записи обычная работа продолжается в подтверждённых границах. X5 обнаруживает расхождения постфактум. Отсутствие записей не доказывает отсутствие эффекта. |
| [План 7а, пп. 3–5](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261202-factory-security-plan.md) · [C4-3, C4-5](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) · [C3-1, C3-7 Receipts](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3.md) | Пункт 4 переносит отправку в шаг после ворот. Действующие карточки допускают раннее `opens: story`. В `delivery` вызов `permitted` для `publish` без `target` принимает разрешение на любую цель. | Зафиксировать одно правило для отправки из чата, флоу и ручного исполнения этапов. До отправки сопоставлять конкретную цель, действие и одобренное содержимое. Проверить подмену цели во всех каналах. Не заводить отдельный отправитель свободного пути. |
| [A1 MEASURES, cut](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part4.md) · [C4-6, C4-13 usage](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) | `tokens` измеряет контекст последнего вызова. Суммарный расход учитывается отдельно. `run_stage.py` следит за дочерними запусками. Свободный диалог может идти за пределами этого наблюдения. | Выделить предел расхода на задание, включая повторы и дочерние вызовы. Различать принудительное ограничение, доступный только по завершении счётчик и `unmeasured`. При отсутствии прогресса остановить повторы и вернуть частичный результат. |
| [C4-9 K10, K14 PATH LINE · C4-10, C4-11](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec-part3b.md) · [N2b g1–g6](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261212-free-path-card-edits-spec.md) | `collect.py path` пишет шаги и `permission_missing` в набор P. `pack` обрабатывает пути, свободные слова и другие данные. Чтение архива после упаковки проверяет остаточные секреты. | Сохранять минимальные идентификаторы. Проверить поля `other:`, ответы и собственно архив на конфиденциальные данные проекта. Решение о внешней отправке отдельно. Повторяющийся пробел служит сигналом для разбора командой, не даёт разрешения. |

### Контроль при проектировании

Одинаковое действие с одинаковыми правами и подтверждённым каналом должно получать одинаковый ответ в чате, под управлением запускающего инструмента и при ведении этапов агентом. Изменить только канал или цель и проверить, что старое подтверждение не открывает новое действие. Для проверки последствий считать реальные вызовы на локальных заменителях, включая случай без записи и без работающего хука. Обычное чтение допустимого материала и подготовка черновика должны оставаться доступны.

### Граница сверки

Прочитаны [правила репозитория](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/CLAUDE.md), карта симметрии, [общие контракты 2a, 2e, 2f, 2g](https://github.com/Xartaxana/Forge2-for-QAFactory/blob/37b4ef1e986054e61798bd65529110b226c33337/forge/specs/20261125-forge2-light-factory-spec.md) и перечисленные выше документы. Поиск по заголовкам карточек, ключам приёмки и полям `permitted`, `--outward`, `--follows`, `probe_state`, `source_must_be`, `permission_missing`. Проверка ограничена указанным срезом. Поведение исполняемого кода, реальных харнесов и других веток не проверялось.

### Воспроизводимая сверка предпосылок

Команды выполнены на локальной выборке из указанного коммита. Для реестров взяты только строки по указанным в плане ID, суффикс `.excerpt` относится к локальной копии. В полном дереве у реестров этот суффикс следует убрать. Значения после команд даны дословно.

```sh
grep -Fo 'P32: The factory is a set of blocks' forge/PRINCIPLES.md | head -n 1
P32: The factory is a set of blocks
grep -Fo 'Это не свободный запрос, а запасной вариант запуска флоу' forge/owner-words.yaml.excerpt | head -n 1
Это не свободный запрос, а запасной вариант запуска флоу
grep -Fo '"id": "L-120", "kind": "idea"' forge/worklist.yaml.excerpt | head -n 1
"id": "L-120", "kind": "idea"
grep -Fo '"id": "L-424PKP", "kind": "idea"' forge/worklist.yaml.excerpt | head -n 1
"id": "L-424PKP", "kind": "idea"
grep -Fo 'P0, до первого свободного запуска' forge/specs/20261212-audit-fixes-plan.md | head -n 1
P0, до первого свободного запуска
grep -Fo 'размер контекста не равен расходу на задачу' forge/specs/20261212-audit-fixes-plan.md | head -n 1
размер контекста не равен расходу на задачу
grep -Fo 'A FREE REQUEST (no route, the main mode, P32) calls no `run_stage.py`' forge/specs/20261212-free-path-blocks-spec.md | head -n 1
A FREE REQUEST (no route, the main mode, P32) calls no `run_stage.py`
grep -Fo 'by roots and permissions alone (A2 K5), no X5' forge/specs/20261212-free-path-blocks-spec.md | head -n 1
by roots and permissions alone (A2 K5), no X5
grep -Fo 'test files, framework, `working|stub|none|other`; one run' forge/specs/20261125-forge2-light-factory-spec-part3b.md | head -n 1
test files, framework, `working|stub|none|other`; one run
grep -Fo '3. PROBE. `probe --profile <id>`' forge/specs/20261125-forge2-light-factory-spec-part3b.md | head -n 1
3. PROBE. `probe --profile <id>`
grep -Fo 'the latest live `publish` row of the story, any target' forge/specs/20261125-forge2-light-factory-spec-part3.md | head -n 1
the latest live `publish` row of the story, any target
grep -Fo 'the delivery launch, or an `opens: story` write of another launch' forge/specs/20261125-forge2-light-factory-spec-part3b.md | head -n 1
the delivery launch, or an `opens: story` write of another launch
grep -Fo 'CONTEXT SIZE: input + cache-write + cache-read tokens of its latest model call' forge/specs/20261125-forge2-light-factory-spec-part4.md | head -n 1
CONTEXT SIZE: input + cache-write + cache-read tokens of its latest model call
grep -Fo 'Порог успеха «не дороже чем на 10%»' forge/specs/20261202-factory-security-plan.md | head -n 1
Порог успеха «не дороже чем на 10%»
grep -Fo 'Factory code is Go on the standard library' forge/specs/20261125-forge2-light-factory-spec.md | head -n 1
Factory code is Go on the standard library
```

### Поиск читателей

Срез 37b4ef1e взят с рабочей ветки. Это не origin/main. Проверка охватывает 13 файлов вне записей из области поиска `forge/tools/dispatch.py` с исключением `RECORDS`. Они перечислены ниже. Команда для каждого буквального образца — `grep -F -h -- "$pattern" <файлы> | wc -l`. Число означает строки, включая строки документации.

`.claude/agents/critic.md` · `.claude/agents/designer.md` · `.claude/skills/idea-goal/SKILL.md` · `AGENTS.md` · `CLAUDE.md` · `factory/RULES.md` · `forge/BOOT.md` · `forge/COORDINATOR.md` · `forge/FACTORY.md` · `forge/PRINCIPLES.md` · `forge/TESTING.md` · `forge/siblings.md` · `forge/tools/dispatch.py`

- `permitted(` — 0
- `--outward` — 0
- `--free` — 0
- `outward_write` — 0
- `opens: story` — 0
- `probe_state` — 0
- `test_base` — 0
- `secret-patterns` — 0
- `collect.py` — 0
- `context.py` — 0
- `ask.py` — 0
- `run_stage.py` — 3
- `host_adapter` — 0
- `factory-security-plan` — 0
- `10%` — 0
- `X5` — 0

Упоминания `run_stage.py` проверены в `factory/RULES.md` и `forge/FACTORY.md`. Команда остаётся общей для запуска этапов, выбор ведущего не даёт прав. Имена с расширением в карточках обозначают подкоманды одной программы на Go. Изменения потребуются в описаниях полномочий, онбординга и способов работы. Нулевые результаты в этой выборке не доказывают отсутствие зависимостей. Поиск по самим карточкам приведён в таблице в начале файла. Перед выдачей участков кода нужен повторный поиск по полному актуальному дереву с учётом путей Go, генерируемых имён, таблиц данных и косвенных читателей.
