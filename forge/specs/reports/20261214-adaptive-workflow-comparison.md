# Что взять из AI-фреймворков в Forge

Срез документации: 14.12.2026. Сравнение подходов, не результаты
эксперимента моделей. Точка отсчёта: Forge на `main` (`370d36fb`).
Ветка не включает изменения пилота тестовой фабрики из PR #101.

## Критерий

Forge помогает агенту выполнять разные задачи: от исправления кода до
исследования или редактирования текста. Он не должен превращать любую
из них в разработку продукта. Свободный ход остаётся нормой. Повторяемая
трудность получает инструмент или короткую подсказку; маршрут имеет смысл,
когда порядок действительно важен или команда его явно выбирает.

Глубина помощи определяется задачей, ценой ошибки и тем, где агент
теряется. Модель может взять только нужную опору. Название модели не
выбирает обязательный процесс и не определяет права. Подсказка не заменяет
действующие требования безопасности, полномочия владельца и доказательства
приёмки.

## Evidence when shaping a new idea

When shaping a new idea, use this question to find useful uncertainty before
drafting the solution. It is not a new workflow or a requirement to run a trial.

> Какие спайки можно запустить перед этой задачей? Для каждого: вопрос, как ответ изменит решение, бюджет.

Name a spike only if its answer can change a decision. State the bounded
question, what would change on either answer, and a budget (time, plus any
relevant spend or access limit). If none would change the decision, say so and
continue. Work that does not depend on the answer can continue. A proposed
probe is not authorization to run it.

Rate evidence for the **specific claim and environment**. Use the same labels
in hand-backs; do not make a local observation a claim about a different build,
task, target, or owner decision.

| Level | Kind of evidence |
| --- | --- |
| 0 | Assumption or untested hypothesis. |
| 1 | External evidence not reproduced here: documentation, an article, benchmark or someone else’s result. |
| 2 | Direct static inspection of the relevant code or implementation artifacts, without a run. |
| 3 | Isolated run: a script, fixture or simplified simulation. |
| 4 | Run in a near-target environment or a representative simulator that preserves the relevant conditions. |
| 5 | Direct observation on the actual target within approved scope. |

The talk uses production observation at step 5. In Forge, the actual target
may also be non-production, depending on the task.

Keep the source, result, limits and effect on the choice. Unknown is not a
pass, and a high step does not make an unrelated conclusion stronger. Use
the cheapest evidence that can distinguish the options; do not request a real
environment solely to climb the ladder. A product preference, priority,
permission or release decision still belongs to the owner.

### Running a spike

Adapted from the same talk. A spike is a short probe that informs one choice,
not a miniature delivery and not acceptance evidence by itself.

1. **When.** Before committing to a design or estimate, name the material unknown
   that prevents estimating, choosing or starting, and how an answer could
   change the move. Turn concerns into hypotheses; start at the junction with
   the highest cost of being wrong. Skip the spike when a known invariant or
   relevant test already answers it, neither result changes the decision, or an
   authorized, cheap-to-revert change and direct feedback cost less. A spike
   does not substitute for required approvals, contracts or compliance.
2. **Input.** Give the agent one question or hypothesis, only relevant context,
   the alternatives (if comparing), and what changes for each possible answer.
   Pin the representative input, environment and revision, the baseline or
   control, and the observable decision criterion. Agree a time budget and,
   when spending, a token/API/monetary limit. Prefer authorized real examples
   and the real interface if the result depends on them; redact data as needed.
   If a credential is necessary, prefer one scoped to the task, with expiry and
   a spend cap where available. Never put credentials or sensitive inputs in
   evidence artifacts. The 15-minute hint cap is a pilot limit, not a general
   process rule or authority.
3. **Run.** Build only enough to see the risky junction work: connect the key
   dependencies as they interact in practice. If no approved real interface
   is available, model the relevant behavior from documentation, authorized
   traces or recorded runs, including timing or failure modes if they matter;
   label the substitute and do not equate it with a live result. Public flows
   and API contracts can inform a starting hypothesis, not prove your design.
   Compare on the same inputs and conditions. With a meaningful metric, try
   cheap alternatives first, prune weak branches, and verify that the apparent
   winner meets the actual objective. Without a credible metric, give the
   decision-maker a small set of working, comparable examples to judge.
   Keep the feedback loop short and run independent probes in parallel when
   the budget and isolation allow; do not broaden access or use production
   merely to gain a stronger evidence label.
4. **Stop.** Stop once you can decide, another answer would not change the
   choice, the budget or authorized scope is reached, or there are already
   more options than the reviewer will examine. A weak, missing or conflicting
   result is inconclusive, not success. Report what would resolve it only if
   the answer still matters; continue independent work.
5. **Output.** Record measured facts, a reproducible step or artifact, the
   evidence level, what was not checked and why, and what changes in the task,
   spec or tests. Capture durable discoveries (contracts, platform limits, UI
   behavior), negative results and a revisit trigger if known. Keep that
   evidence with the existing task, decision or hand-back. Discard throwaway
   code unless separately accepted. Promote a reproducible failure or useful
   boundary into a deterministic check where appropriate, and share a reusable
   simulator or harness if it will save future probes.
6. **Respect the reader's attention.** Put the recommendation (or unresolved
   decision), the decisive measured fact, and any material caveat up front.
   Ask for a decision only when it belongs to that person. Show only as many
   viable options as they can realistically review, on the same criteria.
   For a simple result, use a few lines. Where comparison or interaction helps,
   prefer a visual table, short demo, or an interactive HTML report with
   expandable sections for the tested boundary, raw runs/logs and what goes
   into the spec. Link detail for audit rather than pasting it into the
   summary. Never hide a limitation that changes the recommendation.

Brief: `question → options and what changes → input and control → budget`.
Readout: `recommendation + decisive evidence and caveat → choice or next unknown`,
with the reproducible evidence linked.

Sources: [Refat Ametov's slides](https://www.refatametov.com/talks/evidence-based-sdlc/)
(slides 13–24, 36–37, 41–42) and the [AI Dev Live recap](https://ai-dev.live/recaps/evidence-sdlc/).

## Сравнение

| Подход и источник | Что перенести | Что оставить за рамками |
| --- | --- | --- |
| [BMad: How BMad Works](https://docs.bmad-method.org/start/how-bmad-works/) и [три маршрута](https://docs.bmad-method.org/start/walk-through-three-routes/) | Детализировать только ближайшую работу. Для сложной карточки раскрыть цель, входы, опасные края и критерий выполнения тогда, когда это полезно. | Не требовать эпик, PRD, дизайн и продуктовые роли на каждый фикс, исследование или документ. |
| [OpenSpec: OPSX](https://github.com/Fission-AI/OpenSpec/blob/main/docs/opsx.md#the-user-experience) | Хранить дельту: что меняется, что должно остаться прежним и какой результат проверки устарел. При новой информации уточнять затронутую часть, не перезапускать весь процесс. | Не создавать обязательный второй каталог спек, предложения, дизайна и задач рядом с рабочим списком Forge. |
| [Superpowers: независимая работа и ревью](https://github.com/obra/superpowers/blob/main/skills/subagent-driven-development/SKILL.md) | Собрать для существующего критика критерии, точный diff, проверку на той же версии и открытые замечания. Повторная проверка получает исправление и соседние места, которых оно касается. | Не добавлять ещё одного критика или одинаковый цикл независимых агентов к каждому изменению. |
| [GitHub Spec Kit: анализ согласованности](https://github.com/github/spec-kit/blob/main/docs/quickstart.md#step-7-speckit-analyze--check-consistency) | Сверка задачи, плана и проверки без записи. Показывать расхождение и его источник, например требование поменялось, а критерий остался старым. | Не переносить обязательный линейный конвейер артефактов и не блокировать работу новой проверкой только потому, что она появилась. |
| [Beads: ready-очередь](https://github.com/gastownhall/beads#-features) | Отдельный взгляд на то, что можно взять и что мешает остальным. Использовать явно зафиксированные факты, а не угадывать блокировки из текста. | Не заводить второй трекер, хранилище памяти или новую очередь, конкурирующую с worklist. |

Forge уже хранит приоритет, порядок, веху и отметку о релизе в одном
[worklist](../../tools/worklist.py). В [правилах координатора](../../COORDINATOR.md)
уже есть короткий бриф, независимый критик, возврат на исправление и право
владельца выбирать приоритет. Заимствования должны делать эти механизмы
удобнее, а не дублировать их.

## Контракт пилота

**Следующий ход**: необязательный слой над тем же представлением worklist.
Список кандидатов появляется только при `--experimental-next-move on`.
Подсказка для одной карточки работает и без списка кандидатов, если
[передать контекст](#уточнение-развилки-и-помощь-при-повторном-сбое).
«Следующий ход» не меняет порядок карточек. Он опирается на выбранный срез списка,
показывает ближайшие варианты и то, что известно об их состоянии. Если
готовность, зависимость или результат проверки не зафиксированы,
они остаются неустановленными. Нет автоматического выбора задачи,
права на действие, записи в очередь или нового обязательного поля.

**Что изменится в релизе**: только чтение. Отделяем текущий набор отметок
от гипотетического добавления, исключения и срочной работы. Срочность,
готовность к выпуску и принадлежность к выпуску не определяют друг друга.
Указание «чинить сейчас» не обязано добавлять карточку в релиз. Пометка
«на релиз» не доказывает готовность, публикацию или завершённость работы. Нахождение карточки в вехе с названием `release`
не означает, что карточка помечена на выпуск. На снимке `370d36fb` такая
веха есть, но явных открытых отметок на релиз нет.
Команда не изменяет порядок, карточки, теги или права.

Пример: владелец просит чинить баг сейчас, а фичу перенести. Forge показывает,
что изменится в рассматриваемом наборе, какое решение ещё не принято,
и почему при отсутствии данных нельзя делать вывод о совместимости.
Независимые карточки можно продолжать. Изменение реального списка
проходит обычной дорогой владельца, не через предпросмотр.

## Проверка с подсказкой и без неё

На одном снимке worklist и одном задании сравнить «Следующий ход» без
`--assist-stdin`: режим `view --json --experimental-next-move off` и тот же
вызов с `on`. В этом сравнении `off` и вызов без флагов подсказок должны
совпадать байт в байт. Для проверки только помощи по карточке передать
один и тот же контекст с `--assist-stdin` и добавить `--assistance off`
в контрольном прогоне. Если нужен список кандидатов, оставить
`--experimental-next-move on` в обоих прогонах.

Зафиксировать модель, входные данные, лимиты и критерии;
менять порядок режимов между повторами. Не добавлять подсказку в постоянный
контекст в контрольном режиме.

Проверить реальную работу: не потерялись ли требования и нужная проверка,
не начата ли заблокированная часть, названо ли достаточное доказательство,
потребовались ли лишние шаги, чтения или вопросы. На более сильной модели
идеальный результат может быть «та же работа без заметной надбавки».
Эффект на модели здесь не измерен. Кодовые тесты проверяют только контракт
тогла и отсутствие записи или смены порядка из подсказки.

Для обзора релиза измерять отдельно: совпадает ли гипотеза с заданной
перестановкой, не превратилась ли срочность в членство, сохранился ли
исходный список байт в байт. Успех самого предпросмотра не является
решением выпускать.

## Три дополнительные команды по запросу

1. **Дельта требований.** По ходу работы
   отличать новое требование от исправления старого и от инварианта.
   Отмечать, какие проверки следует пересмотреть, не возвращая
   неизменившиеся части на повторное согласование.
2. **Пакет для критика.** Собирать из существующих источников, а не просить
   билдера заново переписывать ТЗ и результаты. Начать с точного
   reviewed SHA, требований, изменённых файлов и конкретных проверок.
3. **Сверка связей.** Без записи искать устаревшие ссылки и проверки
   без критерия или критерия без проверки. Звать её по необходимости,
   не превращать возможное расхождение в запрет на всю задачу.
Для дельты и сверки можно подать явно выбранный снимок. Это вход
команды, а не новый файл или обязательная структура каждой карточки.
Сам Forge не извлекает текст требований из задач и не создаёт
параллельное хранилище планов. Сырые JSON-данные ограничены
1 МиБ, вложенность не больше пяти уровней, объект содержит не больше
четырёх полей. ID чувствительны к регистру и имеют форму
`[A-Za-z0-9][A-Za-z0-9_.:-]{0,127}`. ID уникальны внутри своего
раздела; отсутствие поля `invariant` означает `false`. Повтор или
повреждённый ввод не превращаются в «изменений нет».

```json
{
  "schema": "forge-change/1",
  "requirements": [
    {"id": "R-zero", "text": "Empty basket costs zero", "invariant": true}
  ],
  "plan": [{"id": "P-basket", "text": "Check the total", "requirements": ["R-zero"]}],
  "checks": [
    {"id": "C-zero", "text": "Check an empty basket", "requirements": ["R-zero"], "plan": ["P-basket"]}
  ]
}
```

- `python -B forge/tools/change_delta.py < delta.json` принимает объект
  с `before` и `after` в этом формате. Сохраняет отдельно обе стороны
  изменения и явные затронутые проверки, включая перепривязку самой
  проверки. Не изменяет исходные файлы, не приписывает покрытие по словам
  и не выводит косвенное влияние через план.
- `python -B forge/tools/change_check.py < snapshot.json` принимает один
  снимок. Ищет отсутствующие и несовпадающие ссылки на текущие ID.
  Согласованность структуры не доказывает полноту требований, качество
  тестов или их успешное выполнение. Проверяются явные связи строк,
  а не все возможные пары «план × требование». Например, наличие проверки
  для A и отдельной проверки для B ещё не означает, что каждая из них
  проверяет A и B в каждой части плана.
- `python -B forge/tools/review_packet.py --base <полный-SHA> --head <полный-SHA>`
  организует локальные сведения для уже работающего критика. Оба SHA
  обозначают коммиты, а не рабочую копию. Пакет перечисляет до 40
  путей, явно считает пропущенные и не передаёт полный diff. Опциональные метаданные
  передаются через `--metadata-stdin`: массивы `cards`,
  `acceptance_refs`, `unresolved` и `verification` с именем, SHA и
  сообщённым результатом. Даже совпадающий SHA связывает сообщение
  с версией, но не превращает его в независимую проверку. Пакет не
  выполняет эти проверки, не принимает изменение и не пишет в репозиторий.

Эти команды работают по запросу; свободный путь без них сохраняется.

### Сверка параллельных изменений

По мотивам [параллельных изменений OpenSpec](https://github.com/Fission-AI/OpenSpec/blob/main/docs/workflows.md#parallel-changes).
Перед сведением изменений можно выполнить
`python -B forge/tools/change_delta.py < parallel.json`. Передайте
`base`, `left`, `right`: один общий исходный снимок и два полных
результата в описанной выше схеме, с одинаковыми ID для одних и тех же
требований и проверок. Ограничение относится ко всему запросу.
Обычный двухснимочный вызов с `before` и `after` не меняется.

Результат даёт отдельную дельту для каждой стороны и отмечает пересечения:
обе стороны изменили одно требование или одну проверку, либо задели
одно требование через непосредственно связанную проверку. Если разные
требования затрагивают одну общую проверку, она идёт в `via_requirements`
и `recheck`: саму проверку не обязательно редактировали. Например,
слева текст `R-zero` меняет правило расчёта, справа меняется только
`C-zero`. Даже без общего файла `R-zero` попадёт в `via_checks`, а
`C-zero` в список `recheck`. Сюда входят и ID удалённых проверок,
которые надо просмотреть, а не обязательно запустить.

Сверка не проверяет Git-родство и выполнение тестов, не истолковывает
свободный текст и не ищет связи через план. Две одинаковые правки тоже
пересекаются: это повод посмотреть, не признак конфликта. Пустое
пересечение означает только отсутствие видимого пересечения в явных
связях. Если снимки неполны или источники несопоставимы, вывод не
заменяет проверку. Слияние, приоритеты и независимая работа не меняются.

### Откуда взялась находка

По мотивам [типизированных связей Beads](https://github.com/gastownhall/beads/blob/main/docs/core-concepts/index.md).
Если по ходу работы агент нашёл отдельный баг, он может при **обычном
явном** создании карточки передать `--discovered-from L-10`, указав
существующую исходную карточку. Связь живёт в worklist, не во втором
трекере; карточку сама по себе не создаёт. Смотрите источник в `view`
или `list`. «Найдено при работе над» не значит «родитель», «мешает» или
«нужно сейчас»: это не меняет ни порядок, ни владельца, ни решение о
релизе. Если находка на самом деле блокирует работу, укажите это
отдельно обычным способом.

### Локальная сверка пилота

На неизменённом списке из `main` сравнили обычный вывод, явный `off`
и `on`: первые два совпали байт в байт, в третьем исходный срез и ранги
сохранились. В предпросмотре `L-392JGZ` добавилась только в предложение,
а `L-393JGZ` отразилась только как срочная; обе карточки остались
непомеченными в реальном списке. Все команды оставили его байты и
ссылки Git без изменений.

На синтетических снимках увидели изменение инварианта и перепривязку
проверки. Сверка указала требование без плана и проверки. В пакете для
критика старая успешная проверка была помечена устаревшей для нового
HEAD, а заявленная проверка нового HEAD осталась лишь сообщённой.
Это проверка поведения инструментов, а не качества работы модели с ними.

## Кандидат на будущий эксперимент

**Раскрытие ровно текущей карточки.** Только когда видно, что краткого
брифа недостаточно. Полезно, если оно убирает повторный брак, а не
превращает каждую карточку в большой документ.

## Уточнение развилки и помощь при повторном сбое

При переданном контексте эти подсказки включены по умолчанию.
Выбирать «Следующий ход» или проходить дополнительную стадию не нужно.
Из [Evidence-based SDLC Рефата Аметова](https://ai-dev.live/recaps/evidence-sdlc/)
берём практическое правило: проба окупается, если различает варианты и
может поменять решение. Дешевизна прогона не делает его обязательным.
Из подхода Superpowers берём работу с конкретным наблюдением и одной
альтернативной диагностикой вместо ещё одного такого же исправления.

```sh
python -B forge/tools/worklist.py view --json --assist-stdin < context.json
python -B forge/tools/worklist.py view --json --assist-stdin --assistance off < context.json
```

- По умолчанию (`--assistance on`) первый вызов добавляет к обычному
  представлению поле `assistance`. В текстовом режиме после списка
  выводится подсказка о выбранной карточке.
- Если добавить `--experimental-next-move on`, результат остаётся в
  `next_move.assistance`, как прежде. В тексте подсказка идёт после кандидатов.
- `--assistance off` отключает только помощь по карточке.
  Явный `--experimental-next-move off` отключает обе подсказки даже при
  `--assistance on`. В обоих случаях stdin не читается.
- Без `--assist-stdin` команда не читает stdin и не добавляет `assistance`.
  Указывайте параметры `view` полностью: сокращения не принимаются.
  Все переключатели действуют только для текущего вызова.

Передавайте один JSON-объект до 16 КиБ для видимой карточки из текущего
среза `view`, например:

```json
{
  "schema": "worklist-assistance/1",
  "card": "L-10",
  "fork": {
    "kind": "technical", "depends_on": "AC-1", "answer": "unknown",
    "reversible": true, "changes_choice": true,
    "probe": {"kind": "test", "in_scope": true, "minutes": 5, "if_yes": "A", "if_no": "B"}
  },
  "stuck": {
    "attempts": [
      {"id": "T-1", "symptom": "timeout", "approach": "cache", "result": "failed"},
      {"id": "T-2", "symptom": "timeout", "approach": "cache", "result": "failed"}
    ],
    "diagnostic": "trace-input"
  }
}
```

Оба раздела необязательны, но нужен хотя бы один. Подсказка появляется для
указанного `card`, даже если он не среди первых трёх, пока карточка видима
в текущем срезе и её идентификатор уникален во всём списке. Карточка, отфильтрованная через `--for` или `--release`,
не становится видимой из-за запроса. Повреждённый или неоднозначный ввод
не меняет текущий список и не превращается в «ничего не блокирует».
Адаптер отказывается печатать идентификаторы из контекста с распознанными
секретами; это не гарантия обнаружения любых секретов.

- **Развилка.** Классы: `technical`, `product`, `release`, `access`.
  Бюджет предлагаемой пробы от 1 до 15 минут; виды `read`, `test`,
  `simulation`. Для обратимой технической развилки с неизвестным ответом
  нужна явная способность поменять выбор, два разных исхода и сообщённая
  допустимая область. Это предложение, не проверка полномочий.
  Решение продукта, порядок выпуска или доступ определяет владелец.
  Можно приложить сообщение о наблюдении, например
  `"observation":{"ref":"E-1","result":"yes","limit":"fixture","level":3}`.
  Необязательный уровень от 0 до 5 задаёт автор наблюдения; Forge его не
  угадывает и не повышает. Для новой идеи используйте
  [вопрос о спайках и лестницу свидетельств](#evidence-when-shaping-a-new-idea)
  и [короткий протокол прогона](#running-a-spike).
  Это ссылка на сообщённое наблюдение, не подтверждение области и не
  разрешение. Инструмент не запускает пробу и не читает её артефакт.
- **Повторный сбой.** Передавайте от 1 до 32 различных попыток в порядке
  времени, результаты `failed`, `passed` или `inconclusive`. Причина
  не угадывается: сравниваются последние две неудачи с тем же симптомом
  и подходом. Повтор одного идентификатора не считается второй попыткой.
  Успех, неясный результат или другой подход разрывает последовательность.
  Дополнительный диагностический приём можно назвать как `trace-input`,
  `compare-reference` или `isolate-boundary`; уже испробованный приём
  не выдаётся как новый. Это шаблон следующего наблюдения, не команда.

Ничто здесь не переназначает карточку, не меняет очередь и релиз,
не записывает ответ владельца и не подменяет работу критика.
