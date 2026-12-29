other-vendor review | model: gpt-6.2-sol | reviewed: c9ed7b860b863fe01661b15b42cac290cd874399 | sessions: 1 | parts not read: none
spec: forge/specs/20261229-spend-all-devices-draft.md

## Part the draft

unfit

Блокирующие дефекты спецификации. Вердикт по плану и черновику дан ниже, файл handoff не записан.

1. **Отправка может уйти в публичный репозиторий.** N3, шаги 5–8 и F5. Проверка отключает глобальную конфигурацию, а отправка её использует. Если глобальное правило Git перенаправляет только push, проверка и fetch обращаются к приватному репозиторию, а первый push может создать ветку в пустом публичном репозитории, куда у пользователя есть право записи. Между проверкой и повторной отправкой также может смениться видимость. **Текст:** «Проверка, fetch и push используют один подтверждённый адрес с одинаковой изоляцией маршрутизации. Отправка разрешена только при подтверждённой приватности фактического назначения. Если провайдер не гарантирует её на момент записи, явно оговорить окно риска до включения отправки».

2. **В коммит попадает содержимое рабочей папки помимо подсчётов.** N3, шаги 7 и 9. В `shared/<device>/` остался непротоколированный файл с названием разговора. `reset --hard` оставляет его, если он не мешает восстановлению отслеживаемых путей. Затем `add -A` включает его в коммит. Удаление одной `.git` при восстановлении оставляет тот же файл. **Текст:** «Каждая попытка строит коммит от полученной вершины из проверенного снимка файлов подсчётов и `device.json`. Восстановление начинается с чистого временного дерева».

3. **Схема пропускает слова разговора.** §2, S3 и тест N1. `spend.Reader.assistant` берёт имя агента из `attributionAgent` или метаданных. Слово `MarkerWord` проходит заданный фильтр и попадает в `rows` или `launches`. Модель и текстовый идентификатор корзины тоже принимаются по форме. **Текст:** «Выгрузка использует фиксированные категории агентов, проверенные идентификаторы моделей и тарифов и непрозрачный ключ сессии. Разрешённые имена папок проектов перечисляются отдельно как метаданные по F1. Тест проверяет маркер, проходящий старый фильтр, во всех строковых полях».

4. **Кэш может удвоить расход после удаления файла.** N1, шаги 4–8. Разговор A сохранил ответ из рабочего транскрипта. После удаления этого транскрипта A перечитывается, свежий набор ID теряет ответ, но шаг 7 сохраняет старую сумму. Если в том же проходе перечитать форк B, он добавит тот же ответ. **Текст:** «Сумма и принадлежащие ей ID публикуются одной версией. Сохраняемые вклады резервируют ID до пересчёта зависимых разговоров. Проверить удаление рабочего файла и изменение форка в одном проходе».

5. **Выбор большей суммы теряет уникальные ответы.** N1, шаг 9, края 1 и 14, S1. После копирования обе машины продолжают одну сессию. Каждая добавляет свой ответ, затем меньшая копия отбрасывается вместе с её уникальным расходом. Кроме того, если локально A владеет общим ответом, а чужая более полная копия B включает этот ответ, выбор файлов по отдельности оставит его в обоих. **Текст:** «Гарантия S1 для агрегатов действует для непересекающихся сессий и копий с подтверждённым вложением вкладов. Для остальных пересечений показать неполноту результата либо согласовать формат, позволяющий объединять вклады».

6. **Частичный файл скрывает расход журнала.** N1, шаг 11 и край 12. Журнал уже содержит итог закрытой облачной сессии, затем появляется файл с её началом. `cloud()` пропускает журнал целиком по совпадению имени. Запись состояния без подсчитанных ответов тоже подавляет журнал. **Текст:** «Подавлять журнал только после подтверждения соответствия сессии и полноты выбранного снимка. Пустая запись состояния журнал не подавляет».

7. **Одна машина получает чужие или исторические числа.** §2, таблица состояний, N1, край 2, F2. После удаления настройки прежний `shared/` остаётся кандидатом по шагу 9. Даже без обмена удалённый транскрипт остаётся в итогах по шагу 7, хотя прежний `collect()` больше его не видел. **Текст:** «Без действующей настройки читать только локальные вклады с доступными источниками. Для ручного импорта задать отдельный явный вход. Привязать снимок обмена и статус отправки к репозиторию».

8. **Отправка и страница видят незавершённые поколения.** N1, шаги 11 и 13, N3, шаги 6–7. После `count()` начинается копирование, одновременно другая сессия обновляет `own/`. Отправитель может взять часть файлов до обновления и часть после. Читатель `shared/` может попасть в середину `reset --hard`. Атомарная замена одного файла этого не исправляет. **Текст:** «Кнопка, закрытие и ручная страница работают с опубликованными целыми поколениями. При тайм-ауте использовать последний завершённый снимок и показывать его возраст».

9. **Допустимое имя ломает обмен между ОС.** §2 и N3, шаг 4 и край 13. Linux публикует устройство `CON`, разрешённое шаблоном, затем Windows не может материализовать этот путь. Имена, различающиеся только регистром, конфликтуют на регистронезависимом томе. Два компьютера с одним именем могут также перезаписать один файл сессии менее полной копией. **Текст:** «Путь строится из стабильного переносимого идентификатора устройства, отображаемое имя хранится отдельно. Ключ файла включает хост и ключ сессии».

10. **Закрытие может ждать дольше кнопки и пропустить расход.** N3, шаги 2, 6–8, N4, шаг 1, N5, шаг 1 и край 5. Два ожидания блокировок и четыре сетевых раунда расходуют 1800 секунд ещё до завершения остальных операций. Закрытие ждёт последнюю строку без общего дедлайна. Даже успешная отправка предшествует ретро и последним ответам, так что S2 нарушается, если устройство больше не запускается. **Текст:** «Задать единый монотонный дедлайн, ограничивать им каждое ожидание и завершать дерево дочерних процессов. Назвать точку отсечения транскрипта и измерять S2 по ней либо отправлять после финальной записи хоста».

11. **Выбор тарифов зависит от проекта, запустившего сбор.** N1, шаги 6 и 12, F4, §9. Проект A сохраняет корзину для быстрого режима, а B оценивает её своей таблицей. Совпадающее имя корзины может означать другой тариф, отсутствующее оставляет строку без цены. Плюс `spend.priced` округляет каждую итоговую строку, поэтому сумма отдельно округлённых страниц может отличаться и при общей таблице. **Текст:** «Гарантия S1 относится к токенам. Для денежного итога задать совместимость схем тарифов и округлять после суммирования по одной таблице».

12. **Облачная поставка заканчивается замером.** План, фаза 4, и N6. Даже успешный пробный push оставляет сбор, настройку и отправку облачных подсчётов без исполнителя. **Текст:** «После N6 отдельный узел реализует и проверяет облачное закрытие по S2. До него заявленный результат ограничен устройствами и существующим путём журнала». Оценку роста из §2 оставить оценкой. Переезд при 1 ГБ убрать из обязательной поставки, пока замер не обоснует такой порог.

class completeness: пройдены связанные пути отправки, повторов и восстановления, ручной страницы, кнопки, закрытия и журнала.  
not checked: живой Git и провайдер, Windows/Linux, облако, исходная база поиска читателей и бюджет тестов. Команды и пробы не запускались.  
Открыты: `forge/specs/20261229-spend-all-devices-{plan,draft}.md`, `forge/specs/recon/20261229-spend-all-devices-facts.md`, `forge/tools/{spend,band,memory,journal}.py`, `forge/board/serve.py`, `forge/hooks/{session_start,usage_line}.py`, `forge/docs/spend.md`, `.claude/skills/session-handoff/SKILL.md`, `.claude/agents/critic.md`, `forge/{BOOT,COORDINATOR,siblings}.md`, `forge/project/ROLES.md`.

## Marks of the Lead (29.12.2026)

Checked at the draft (c9ed7b860), at `forge/tools/spend.py`, and for 1 and 2 by a run on scratch repositories.

1. real -- run: with `pushInsteadOf` in the global setting `git push <private>` made the branch in the other repository and none in the private one. Fix: the address git would fetch from and push to, after the person's rewriting rules, must be the setting's own, else refuse. The window between the test and the push is a named limit already (N3 edge 3).
2. real -- run: a stray file in the device's folder survives `reset --hard` and is staged by `add -A`. Fix: `clean -ffdx` after the reset, and only sound counts files are copied.
3. real in part -- names of agents and models are metadata the plan sends knowingly, no words of a conversation. But the ordered test (a marker word in an agent's name is in no file) would fail on any one-word marker. Fix: the test's row, and the docs name the agents' names among what is sent.
4. real -- by reading N1 items 5 and 7: the kept old sum loses its reply ids when its conversation is read again. Fix: such a conversation is read first and its old ids stay taken.
5. real in part -- the continued copy is the named limit of N1 edge 1. The second case (a fork whose original is on one computer only) is named nowhere. Fix: it joins the limits.
6. false for a state entry without replies: `Reader.__init__` puts a conversation into `local` before reading, so it is as today. The partial file: real, and only a cloud session's own file can bring it. Fix: a line in N6.
7. real in part -- item 9 reads `shared/` whatever the setting says. Fix: with no setting file it is not read. A deleted conversation staying counted is fork F2, ruled.
8. real, small -- a page made beside a `reset --hard` can miss files for that one page. Fix: `shared/` is read under its lock. `own/` is copied with no second lock (two locks at once could wait for each other): each file is whole, and the next send brings the rest.
9. real -- a device named `con` or two names that differ by case cannot stand on Windows; and edge 13 says "nothing is lost", untrue for one conversation on two computers of one name. Fix: the name in lower case, the reserved names refused, one name on two computers refused.
10. real in part -- the waits add up to more than the board's limit. Fix: one deadline for the whole run. The replies after the send are N5 edge 5.
11. taste -- S1 speaks of tokens; a bucket another project's table does not know has no price (N1 item 12). Fix: one word, money within rounding.
12. taste -- the cloud node after the measuring step is the brief's own order. Fix: a line that names it.

Real: 1, 2, 4, 7, 8, 9 and parts of 3, 5, 6, 10. They entered one fix round with our critic's, who named 1 and the case half of 9 on its own.
