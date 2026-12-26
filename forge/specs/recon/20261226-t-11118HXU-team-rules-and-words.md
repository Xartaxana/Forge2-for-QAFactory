# Scout digest t-11118HXU: principles, factory rules, frame invariants and owner words that bind a team factory (26.12.2026)

The scout's final message, verbatim, taken from its transcript by a script. The Architect's spot check stands at the end.

DIGEST t-11118HXU (scout, recon). Question: which existing rules constrain a change letting several testers use the light test factory on one project. No edits made, so no verification run was owed. journal.py was not run. Verdict, facts only: the search found no rule that forbids the change; it lists the rules that bind it.

KEY CONVENTIONS: owner words are `W-` keys, kind `word`; decisions are `D-` keys, kind `decision` and never the owner's word. "open: null" means the record marks itself closed. Any other `open` text is read as still open. A "superseded by" line comes from the `supersedes` field of the later record. Quotes are verbatim.

## Topic key (used below)
T1 whose answer or permission it is, and how far it reaches. T2 where the factory writes in the project repo, committed or local. T3 project knowledge and onboarding once. T4 dashboard, statistics, cost, trends. T5 collect (factory problems and lessons). T6 stands, lease, waiting. T7 several people, team, other developer, parallel sessions, two runs.

## A. Principles (forge/PRINCIPLES.md)
- P4 gathered material passed on in YAML so nothing is lost: T5.
- P5 access by an authorized route; a person is asked only for access they CAN give: T1, T6.
- P8 experiments leave no trace in the project (no MR, no tracker comment, no subtask): T2, T7.
- P9 questions to a person in human language: T1.
- P13 a person's word carries the factory through any gate: T1.
- P14 roles get only the tools they need: T2.
- P15 a refusal names a door the refused party has: T1, T6.
- P18 price = sum of spend per agent; money never written into repository files (the report): T2, T4.
- P22 stop and ask one question; investigate first; work that does not depend on the answer goes on: T1, T5, T7.
- P24 a story has ONE run; the list must be right the first time: T7.
- P25 host and gateway settings are the project's given, never edited: T6.
- P27 code owns data, the role owns judgement, the person owns intent at gates: T1, T5.
- P31 one way of working for every project; the same stage reads/writes its material wherever it lives; project knowledge reaches every role one way: T3, T7.
- P32 factory blocks = craft pages plus project knowledge gathered while working (data, rules, environments, accounts, approaches): T3, T6.
- P10 map of the project and its symmetry axes: T7 (weak).
- P11 friction of roles measured: T4 (weak).
Not bearing: P1-P3, P6, P7, P12, P16, P17, P19-P21, P23, P26, P28-P30 (no bearing on the seven topics; checked by title only, see Not done).

## B. Factory rules (factory/RULES.md, headings; 12 in total)
1. Minimal code: "a passage on the person's word keeps the scope of their decision and leaves what is unchecked visible in the report": T1.
2. Refusals and doors: a person's explicit answer passes a ban; free words never pass a ban or a gate; a reason owned by the factory is a `factory_findings` row, never shown in the story report; "a person is never offered an edit of the factory (W-242)": T1, T5.
3. Text shown to a person: every reason reaching a person carries an owner; only product, person, environment reasons are phrased as decisions; everything a person decides at a gate has an executor: T1.
4. Contracts between code and roles: a state the other side can return has a move or refusal: T6.
5. Identity and evidence: every recorded state has a sanctioned way out (state-exits): T6.
6. Delivery and reporting: factory defects never in the story report (W-235); "a bug file stays in the factory's default place under the story's folder, which only the person changes (W-572PGG)"; a tracker the project keeps is an outward write needing permission; paths are relative to the project root; a comparison run leaves no trace (P8): T2, T5, T1.
7. Measurement and money: a story's spend is the sessions its own journal names; "an unknown is never reported as a fact"; friction measured each run: T4, T7.
8. Writing factory code: no bearing on the topics (Go stdlib; data in JSON syntax; one fix to root cause).
9. Universality across projects: every form is a default; precedence is the person's word, then a found project practice, then the factory default; a practice never widens rights (roots, outward writes, secrets, raised ceilings, waived stops, who answers); an unknown axis value is never a silent default; every config key has a default and "a project onboarded on an older version runs without re-onboarding": T1, T2, T3, T6.
10. One action, one way, everywhere: one artifact, one writer (record, knowledge, journal); a fact has one reader: T3, T4, T5.
11. Continuity between stages: resume reuses applicable results and asks the person to confirm an important input when freshness cannot be shown: T3, T7.
12. Changing the factory: every change to factory/ names the invariants it touches: applies to any of the topics that edits factory/ (no direct topic).

## C. Frame spec (forge/specs/20261125-forge2-light-factory-spec.md)
Section 1 layout: `factory/` is the shipped factory; the factory writes its record under `<work_root>/`; documents and evidence go to keys `docs_place` and `evidence_place` (default under the story folder); test code goes where the project keeps tests, the person confirms it as a root of key `repositories`. T2, T3.

Invariants in section 1 "Invariants kept" (each with its trigger):
- AR-7, P1, FR-47: each store has one writer; a run by another road counts with `obtained_by`: T7.
- AR-6, P5: use any sufficient authorized read route: T6.
- AR-8, W-353, W-515PKP: context.py names every craft page; rows past the window go by reference: T3.
- AR-9, P15, FR-1, FR-2: a refusal names the expectation and a door the refused party has: T1.
- AR-10, FR-38; AR-11; AR-12, P11, FR-55 (friction measured each run): T4.
- AR-13, AR-14 (`record.py` one reader/writer; `knowledge.py` ONE writer): T3, T5.
- AR-15 one secret table; AR-16, FR-6..10 every text to the person via `ask.py`: T1.
- AR-18 `exit_check.py` one output shape; AR-20 ratchets only shrink, raises named: T6 (weak).
- AR-21, P4: findings whole, context by code: T5.
- AR-22 W1 walks typed fields; AR-23 every required section has an empty outcome: T3 (weak).
- AR-24, FR-8, FR-9: answers verbatim, with executor: T1.
- AR-25, AR-17, P3, P22: every stage state has a move; the unknown stops with one question (`dead_end`): T1, T7.
- AR-19 one exit check, one handoff form; AR-26, P23 live requirement traceability: no topic.
- AR-27, AR-28, FR-59, P21: an unknown never passes; three outcomes: T1.
- AR-29, P27: code judges shape, joins, presence; meaning by critic or person: T1, T5.
- P13, FR-4: a person's explicit answer to a factory question passes any gate except D1; a person's standing word (key `stops_waived`, source `answer:<qid>` only) waives stops, never G6.P: T1.
- Universality (precedence; practice never widens rights): T1, T3.
- P20, FR-58 expectation never from code: no topic.
- P16, P17, P19, P28, P29 (pyramid; automate what reruns): no topic.
- P24, W-224 (default story pass; a person's request to run regression is the free request): T7.
- P26, P30 (code records evidence): T5 (weak).
- P31: one launcher, one record writer: T7.
- P7, FR-52 (model): no topic.
- P8, FR-53: comparison runs leave no trace: T2, T7.
- P18 + F7 (W-560AMX, W-562AMX): "The factory's files in a project carry tokens and time; money only at display: the terminal and the dashboard page under `<work_root>/dashboard/`, a place the factory keeps out of the project's git by default and never adds to it (F7; W-560AMX, W-561AMX, W-562AMX)"; "the package and that list are git-hidden by C4-14 Delivers 8": T2, T4.
- FR-33, FR-12: no topic.

Section 2 contracts bearing on topics:
- 2a Record: `stops_waived` row; `permissions` row written only by `ask.py` from a trusted live answer, "a directory prefix applies only to a confirmed yellow scope, never a one-use grant"; comparison and night modes refuse `passes` and `permissions` rows; the record and the journal "stay internal"; `variant` (stand variant) absent means "unit `default` for the lease (A29; W-402JGZ)": T1, T2, T6.
- 2a stage state `held` / `at_stop`; a waiver never waits on G6.P; "A new answer revokes the waiver from the next stop on": T1.
- 2b `parallel_max` a default (key); `check_group` by mutable resource: T7.
- 2c reasons: "stand unavailable (attempt)", "person decided not to check" (`said_in`, S1), "not executable here" (`where`): T6, T1.
- 2d question forms: `collect` (C4-9, project scope); `dead_end`; "a person's word on a form" stored; "no document or form has a line, row or byte limit": T5, T1.
- 2e outward = write outside roots of key `repositories` plus any publication; an unknown root is asked once and stored; "in mode: night only those already in the project's knowledge, none opened by the launching model's answer"; "A path grant cannot release data": T1, T2.
- 2f journal `runs/journal.jsonl`, rows `factory/data/dashboard.yaml`; "No carrier -> `unmeasured: <why>`, never 0"; dashboard reads the record; money at display only: T4, T7.
- 2g knowledge `.light-factory/knowledge.yaml` under the project root, ONE writer `knowledge.py`; entries carry `scope` = `project | story:<id>` and optional `area`; "never an overwrite"; a stale row; ADOPTION: a found practice is a link, a person's row is never superseded by a found source ("a found source never supersedes, stales or sets over a person's row"); keys include `work_root`, `repositories`, `docs_place`, `evidence_place`, `parallel_max`, `stand`, `raise_permission`, `who_answers`, `stops_waived`, `accept_target`, `doc_language`, `marathon_minutes`: T1, T2, T3, T6, T7. 2g Onboarding: "superseded 18.12.2026: onboarding is the free request of spec 20261218-project-knowledge N3" (that spec not read).

Section 1 variety walk (named axes, with holder as the spec states it):
- axis 1: commands and `repositories` (key, C3-6).
- axis 2: surface kind (entry|role).
- axis 3: test command, test roots, `test_timeout_s` (key|role).
- axis 4: `readiness` (table|role).
- axis 5: every source route (role; person's standing instructions on where sources live read first).
- axis 6: destination and form per result kind: `accept_target`, `docs_place` (key|table) (T2).
- axis 7: stand keys, raise permission (key|role) (T6).
- axis 8: host profile (table|role) (C4-5). The spec's second "axis 8" is the automated runner (C1-8). The spec numbers two items as axis 8.
- axis 9: stops in stage rows, question forms, key "who answers", key `stops_waived` (table|key) (T1).
- axis 10: person-doc language (key, F4).
- axis 11: stage 4 by requirement group; `check_group`; `parallel_max` (table|role) (T7).
- axis 12: start with functional craft (role).
- axis 13: no request before onboarding: `free start` refuses until the store holds the `onboarded` marker, door `factory free start --onboard` (W-640LOQ) (key) (T3).

## D. Owner words (forge/owner-words.yaml)
Status by the record's own `open` field. "closed" = open null. Searches: section 3 below.

T1 (answer and permission reach)
- W-337 (word, factory, open text): "Такие запреты если и есть, то будут открываться разрешением человека, так как политики могут меняться." — a project's own bans are opened only by the person's permission.
- W-711IMT (word, factory, open text): "конечно если спросили на онбординге, то ещё раз спрашивать не нужно." — a permission given at onboarding holds in later requests.
- W-817CWD (word, both-scope chat record, no open field): "значит не строим. Вполне лигитимно поправить страницы мастерства под свой проект" — a team editing craft pages for its own project is legitimate.
- W-646LOQ (word, open text): "записывать ваши слова дословно как значение этой настройки - надо записывать смысл, а не дословно все слова." — the meaning of her answer is recorded, her answer as its source.
- W-640LOQ (word, both, open text: goal document): her question on scope: "для данного запроса, для данного стенда или для всего проекта, или для его области?" (asked in the words of the record's question) — scope of a permission: request, stand, project, area.
- W-401JGZ (word, factory, open text): "На каждой остановке где мы спрашиваем человека, он может с нами не согласиться и дать новые указания" — the person's disagreement at every stop.
- W-213 (word, factory, no open field): gates "даже гейты между этапами фабрика должна уметь проходить если человек это скажет".
- W-520PKP (word, factory, open text): "Поле «область» в знаниях - ок" — area field on knowledge.
- W-242 (word, factory, open text): person's request to change the factory kept verbatim; the person is never offered an edit (words "да"). Note: open says "not yet written into factory/RULES.md"; factory/RULES.md Refusals and doors now cites W-242.
- W-419HOU / W-420HOU: dead end questions to the person (owner's word W-420HOU: "Да согласна").
- W-789CWD (architect-scope, no open field): "Все текущие вопросы решай сам согласно нашим принципам и идее универсальной лёгкой фабрики." — owner away: decisions on the window of 24.12.2026 left to the Architect (D-92CWD). Scope: the architect's reading does not cover irreversible or outgoing acts (per its open text).

T2 (where the factory writes; committed or local)
- W-561AMX (word, factory, open text): "Страница дашборда не комитится в проект как результат тестирования. Правило про деньги никогда не менялось: они не должны попадать в репозиторий проекта" — corrects W-560AMX's exception: none.
- W-562AMX (word, factory, no open field): "Защита кодом: если рабочая папка вдруг отслеживается git проекта, страница строится без денег и говорит почему. Нет этого не надо. Если пользователь захочет добавить дашборд в гит это уже будет его решением" — no code guard; the user decides.
- W-560AMX (word, factory, open text): "На странице дашборда цены должно быть видно, как было и раньше". Its open text names an exception for the dashboard page; W-561AMX says there is none. Status: superseded in its open text by W-561AMX (no supersedes field).
- W-481XPQ (word, factory, open text: "none for item 3"): "Деньги не идут в репозиторий проектасу пользователя фабрики." — money stays out of the user's project repo (verbatim spelling as recorded).
- W-570PGG (word, factory, open text): "Агент пишет в место по умолчанию, человек может изменить" — docs_place and evidence_place: the agent writes the default place only.
- W-572PGG (word, factory, open text): "относится ко всем документам фабрики. ... Если человек говорит, нет в .md то фабрика сама знает куда этот фаил сложить" — bug reports too; a tracker is asked first.
- W-425JGZ (word, factory, open text): "Скриншоты и не должны попадать в репозиторий." — screenshots stay out of the repo.
- W-605LOQ (word, factory, open text): "Создай отдельный закрытый репозиторий для тикетов" — tickets of the measured task in a separate private repo.
- W-453JGZ (word, factory, open null = closed): document language in the repo: English by default; changed only if the user says so.
- W-432JGZ (word, forge scope, open text): "пусть с расходами, это же скорее метрика чем реальные деньги" — spend is a metric in forge files.

T3 (knowledge and onboarding once)
- W-640LOQ (word, both, open text): "Онбординг никуда не девается. Перед использованием фабрики запускается онбординг" plus her question on structured knowledge with scope and "только общая и постоянная" product facts.
- W-646LOQ (see T1).
- W-652LOQ (word, factory, open text): "Повторный онбординг возможен только если мы выпустили новую версию фабрики которая этого требует" — no repeat onboarding without a new factory version that requires it.
- W-664LOQ (word, factory, open text): "Онбординг повторять нельзя, но новый профиль харнеса запустить нужно" — a new harness on an onboarded project gets its profile without repeating onboarding (open).
- W-711IMT (see T1): the onboarding allow holds later.
- W-393JGZ (word, factory, open text): "Карточка до старта" — onboarding card before factory code starts.
- W-404JGZ (word, factory, open text): "Описать сейчас (Рек.)" — harness profile assembly card drafted before code.
- W-5 (word, unknown scope, open text): "это недоделано. Правильно - это план реализации идеи "знания проекта"".
- W-521PKP (word, factory, open text): "Мы можем добавлять в неё флоу ... Но флоу это 30% работы тестировщика." and "давать знания о проекте накопленные за время работы (данные, правила, энвайроменты, аккаунты, подходы и т.д.)" — P32 source.
- W-402JGZ (word, factory, open text): "у всех проектов есть несколько окружений: тест, дев, стейдж, моки и т.д." — several environments per project.
- W-122-style onboarding answers: none more.

T4 (dashboard, statistics, cost, trends)
- W-19 (word, factory, open text: card C4-6 not built): "сразу цена в разрезе по агенту и по стори (с марафонцами), количество переделок после критика, время выполнения, по стори и по этапам".
- W-236 (word, forge, no open field): "это виджет дашборда который и раньше был".
- W-241 (word, factory, open text): "ок, на старом дашборде уже было продумано как это отображать" — factory problems table on the dashboard.
- W-558AMX (word, factory, open text: (3) still owed): answer "1 - оба" to "who reads it: you, the tester in a project, or both on one page"; "2 - сразу всё не надо, согласна с рекомендацией"; "4 - ок".
- W-560AMX (see T2): "На дашборде тогда нужна кнопка рефреш что бы подтягивать новые данные".
- W-677LOQ (word, factory, open text): "Лист прайс должен иметь только 2 знака после запятой" — dashboard prices shown with 2 decimals.
- W-674LOQ (word, factory, open text: L-548LOQ): "Фабрика отдаёт страницы по одной - ну значит такой механизм фабрики будет при каждом запросе и мы должны уметь его считать" — counts hold for sessions launched several times (T7 too).
- W-764IMT (word, factory, open text): "нет, суммы по тому что отображено, только тренды по всему проекту" — sums over what is shown; trends over the whole project.
- W-765IMT (word, factory, open text: L-440AMX to release 1.3.0): "тренды лучше сейчас".
- W-768IMT (word, factory, no open field): "сюда лучше цену оркестратора, как в старом дашборде" — cost trend shows the orchestrator price.
- W-782IMT (word, factory, no open field): "тренды на прошлом дашборе были графиками, а тут как будет когда будут данные?" (her question).
- W-753IMT (word, factory, open text): "Почему нет тех же метрик что в старом дашборде?" — four cards of the old page come to the Testing page.
- W-770IMT (word, factory, no open field): "Добавь в наши цены текущие цены по АПИ для последних моделей клода, кодекса и джемени." — rate table.
- W-79 superseded by W-176 (identical words): "Есть ли у фабрики метрики её эффективности и как они собираются?" — plan V28: run journal and dashboard.
- W-767IMT, W-769IMT, W-771IMT (archive of dashboard requests; word-level): archive as a second page; no extra column.
- W-432JGZ (see T2).

T5 (collect: factory problems and lessons)
- W-235 (word, forge, open text): "в отчёте по тестированию стори пользователю совершенно не нужны дефекры фабрики. Они могут идти в ретро" — factory defects leave the report. Note: open says "not yet written into the plan and the spec cards", while factory/RULES.md cites W-235.
- W-239 (word, forge, open text): "можно без ретро, но нам всё равно надо разделять результат тестирования стори и проблемы фабрики".
- W-240 (word, forge, open text; the Lead's proposal is in its `asked` field, the owner's words are "ок"): one table of factory problems, collected from story records, with no second store.
- W-241 (see T4): person sees the factory problems table on the dashboard.
- W-242 (see T1, T2).
- W-78 (word, factory, open text: phase 8 collect skill not carded): "Надо ли создавать скилл коллектора/логи или то что он собирает достаточно для анализа поступающих багов?"
- W-778IMT (word, factory, no open field): her question "да ... а если будет что-то что не подходит к этом типам? Оно потеряется или просто добавит новый тип?" — closed kinds of a finding: an unfamiliar kind is kept or lost? (asked: move collect skill L-379JGZ into 2.0.0).
- W-776IMT (word, factory, no open field): "слова человека на дашборд не надо, это же не проблема которую надо видеть" — the person's words are not a dashboard finding kind.
- W-777IMT (word, factory, no open field): "В твоём примере это проблема, но тогда тип не слова человека, а то что репорт повторяется".
- W-236 (see T4): a run journal view "By agent" replaces a retro.

T6 (stands, lease, waiting)
- W-64 and W-161 (word, factory; the `words` field holds her question verbatim: "Фабрика проверяет и запоминает есть ли подходящая среда для проверки? Стенд готов / фабрика может его подготовить / подготовить может только человек / доступна только другая среда."; open text: C3-6 keys stand, raise_permission). W-161 supersedes W-64.
- W-24 (word, unknown scope; open text) and W-127 (supersedes W-24, same words): "вариант а" — factory may raise a stand (raise_permission; default false).
- W-402JGZ (see T3): "окружение задаётся одно на проект - почему одно?" open text: SF-1; "the lease by unit (W-402JGZ)" is cited in D-55HOU.
- W-745IMT (word, factory, no open field; carded for 2.0.0): "если стенд один, то последовательно, а то расследовать сложно. Если стенда два (что редко), то можно параллельно" (T7 too).
- W-417JGZ (word, factory, open text): "Автору тест кейсов стенд не нужен" — the case author needs no stand.
- W-447JGZ (word, factory, open text: live carrier not verified): "она должна спросить в таком случае пользователя, правильная ли версия на стенде, и всё".
- W-337 (see T1): a stand that is production is not entered by the factory.
- W-788CWD (word, factory, no open field): "(Проверить на стенде) проверить если кто-то найдёт там ошибку" — a check placed on the stand.

T7 (several people, team, other developer, parallel sessions, two runs)
- W-745IMT (see T6).
- W-674LOQ (see T4).
- W-587LOQ (word, factory, open text): "А может сработать если мы свободный запрос всё таки разделим на этапы ..." (her proposal of stage order; the second testers in the Lead's report were agents, not people).
- W-588LOQ (word, factory, open text): "1. Да, этап 3 это как твой второй тестировщик 2. Слишком много агентов нельзя, при большой задаче это будет слишком дорого. ... Максимум два агента" — "second tester" is a stage (agent), at most two agents.
- W-417JGZ (see T6): "Это два разных агента, они могут работать параллельно."
- W-12 (word, unknown scope, superseded by W-115, same words): "Работу ведёт один агент-тестировщик" — "у него раздует контекст"; answered by stages in fresh context.
- W-558AMX (see T4), "1 - оба".

Search results for T7 people: no word in factory/both scope addresses several human testers or developers working on one project in parallel. Positive control: the Russian stem тестировщик in factory/both words found W-587LOQ and W-588LOQ (agents, see above); English "tester|developer|team|several" found W-745IMT, W-402JGZ, W-520PKP region only through the English-field search. 

## E. Decisions bearing (kind decision; NOT owner words)
- D-54HOU (architect, open text): free words never become allow, accept, factory_does, a pass or a waiver; claims and leases kept against scouts' proposals (item 6).
- D-55HOU (architect, open text): "Kept whole: the lease by unit (W-402JGZ), unknown marked first at every drop, no green from a run started on a stand of unknown state, the busy road, the other-host rule." — the only place where "lease" appears in the repo's owner-words file besides D-54HOU.
- D-92CWD (architect, open text): the Architect decides the window's points on W-789CWD; "Stays the owner's: ... a release, anything outgoing."
- D-122CWD (architect, text "Decided by the Architect, until the owner's word"): build and stand names only from the product's own interface; "how this project names a build is one of the things asked once and remembered (provision 6)"; an answer after a request has ended is kept in the project's knowledge store.
- D-125CWD (architect, "until the owner's word"): a second instance of the product, a write to a shared stand and a stop of a process are done only on what the agent started itself, or after asking.
- D-128CWD (architect): follows W-817CWD: the package check at free start is dropped; "A changed file of the installed factory is the project's right".
- D-130CWD (architect, "until the owner's word"): the free-fixes decisions stand.

## F. Searches, controls and empty results (per topic)
- T1: Cyrillic "разреш|право|может ли|только для меня" and English "permission|allow|who answers" on factory/both words: records above. Positive control: the same Cyrillic filter matched W-337 and W-711IMT.
- T2: English `\bcommit|gitignore|git` in the owner-words file returned 53 lines; read those cited above; Russian "коммит" control matched W-319 (forge-scope, commit of an edit; not a factory write rule). No owner word on gitignore found in the read set. The frame spec's git statement: "git-hidden by C4-14 Delivers 8" (the package and the rate list) and P18 "out of the project's git by default" for `<work_root>/dashboard/`. The frame spec says NOTHING on whether `.light-factory/knowledge.yaml` or `<work_root>/stories/` is committed or kept local: negative claim in the frame spec, positive control: the spec's git lines matched 3 times with the same filter (lines 56, 141, 157-ish: P18 line, hook note, 2g ADOPTION branch/commit/MR rules).
- T3: Russian "онборд|знани|онбординг|один раз|заново" on factory/both words returned W-640LOQ, W-652LOQ, W-664LOQ, W-711IMT, W-393JGZ, W-404JGZ, W-5 (control matched). English "onboarding_version": the frame spec does not contain it (negative claim); the repo-wide search returned 18 files, the control that the term exists in the repo (e.g., factory/tools/free/onboard_test.go, factory/data/free-stages.yaml). The term is not opened: Not done.
- T4: Russian "дашборд|тренд|стоимост" in factory/both words: 17 control hits for "дашборд" alone; list above.
- T5: Russian "сбор|проблем|урок|collect|ретро" on factory scope: W-235, W-239, W-240, W-241, W-242, W-78, W-778IMT, W-776IMT, W-777IMT.
- T6: Russian "стенд" in owner-words: 14 hits (control). Russian "аренд" in owner-words: 0 hits (negative claim; control "стенд" returns 14). English `\blease` in owner-words: 2 hits (D-54HOU, D-55HOU; control). Frame spec `\blease`: the word appears only in 2a's `variant` clause ("unit `default` for the lease (A29; W-402JGZ)").
- T7: Russian "тестировщик|несколько|команд|параллел|разработчик|пользовател" in factory/both words: 75 hits, most of them the stem "команд" = "command". Not all read (see Not done). English "team|several|tester|developer|colleague|parallel|shared|two runs": hits read: W-745IMT, W-402JGZ, W-520PKP, W-587LOQ, W-588LOQ, W-417JGZ, W-12.
- Frame spec: "several" and "team" have no hit; "parallel" appears in 2b `parallel_max` and axis 11.

## G. Facts the frame spec gives on each topic (for the plan to answer)
- T1: "only the person's own answer ..." is NOT stated in the frame spec as one sentence. The spec states who may write permissions: `ask.py` only, from a trusted live answer; comparison and night refuse them; a `stops_waived` word is `answer:<qid>` only; the per-stop waiver never waits on G6.P.
- T2: outward = writes outside the roots of key `repositories` plus any publication; `docs_place`, `evidence_place` default under the story folder; `<work_root>/dashboard/` git-hidden by default.
- T3: knowledge is one file under the project root, `.light-factory/knowledge.yaml`, read before key `work_root`; onboarding marker `onboarded`; onboarding card C4-12 superseded by spec 20261218-project-knowledge N3.
- T4: dashboard under `<work_root>/dashboard/`; reader `dashboard.py`; "money only at display".
- T5: factory_findings section; `person_words` kind; dashboard view `factory_problems` (C4-9); kinds in `factory-problem-kinds.yaml`.
- T6: keys `stand`, `raise_permission`; reasons "stand unavailable (attempt)", "not executable here"; `variant`, unit lease A29.
- T7: one record per story; `mode: live|comparison|night`; `parallel_max` default; `check_group` for shared mutable resources; the `launch` row counts attempts per stage and group.

## Not done
- Not read: the full 455 factory/both owner-word records; I read about 90 by keyword and line-number hits. The Russian "команд" hits (75 for T7) were not read individually: only "тестировщик" and English terms were read. A complete sweep is not done.
- Not read: forge/FACTORY.md (cited by W-481XPQ and W-648LOQ), spec 20261218-project-knowledge-spec.md (the onboarding and knowledge spec), spec part 3b (C4-14, C4-9, C4-12), spec 20261208-spec-walk-light-plan.md, forge/worklist.yaml, the A29 stand card, and forge/archive.
- Not checked on the merits per principle: P1-P3, P6, P7, P12, P16, P17, P19-P21, P23, P26, P28-P30 were judged by title only; the list in A is by keyword.
- The factory package code (factory/tools, factory/data) was not read by design (dispatch non-goal).
- Status: owner-word `open` fields were read per record; no SUPERSEDES chains were verified beyond the `supersedes` fields seen in the read lines.
- Size: the completeness criterion requires whole lists; the digest is longer than the 2,000-character final-message cap in CLAUDE.md Worker duties. The Lead decides whether to accept it as a dispatch exception.
- Verdict (facts only, no recommendation): nothing read forbids a change that lets several testers share the factory; the constraints listed above bind it. The fork "is `.light-factory/knowledge.yaml` committed" is not decided by any read rule. The conflict on money in the project repo is settled by W-561AMX (no exception), not by W-560AMX.
- Verification run: none, no edits made. journal.py not run.

## The Architect's spot check (26.12.2026)

The trail tool found no section named Trail (the searches stand in section F). Five owner words were read by `python -B forge/tools/words.py show` and `resolve`: W-764IMT, W-561AMX, W-664LOQ, W-817CWD, W-652LOQ are live and their words match the digest's quotes. The digest is longer than the 2,000-character cap of a final message: taken as it is, the dispatch asked for whole lists. Its own Not done stands: about 90 of the 455 factory and both-scope words were read, by keyword.
