# Critic: the remaining fixes of the docs sweep (t-11184ZSW)

Reviewed: `git diff b94ef4f4 HEAD -- forge/FACTORY.md factory/RULES.md visual forge/specs/recon/20261227-docs-sweep-list.md` at f72c2abb, against D-150DJU and the code.

**Verdict: blocker** -- the new wording of the outward-write stop lets the person's word remove it for good; the owner's word W-374 excepts exactly this stop, and D-150DJU says "moves it", not "lifts it" (F1). `failure_class: capability`. The other findings do not block; all are small text fixes for the same round.

## Verdict lines

- FACTORY.md, sections 3 and 4, the outward-write stop: blocker -- F1.
- FACTORY.md, section 6, the journal: fit_with_fixes -- F4.
- FACTORY.md, section 8, red zone: fit_with_fixes -- F2.
- FACTORY.md, section 8, data and spend: fit_with_fixes -- F3; its secrets sentence and link agree with `factory/docs/safety.md`.
- FACTORY.md, section 15, item 8: fit -- the proposed text word for word; `free-stages.yaml::ceilings` holds these two and no token ceiling.
- FACTORY.md, section 15, item 9: fit -- the probe is gone, W-404JGZ stays.
- FACTORY.md, section 15, item 10: fit -- the anchor resolves, section 1 holds the definition and the yardstick.
- RULES.md, ceilings: fit -- `ceiling.go::ceiling` looks before a hand-out, `deadChoices` gives go_on and stop.
- RULES.md, doors: fit_with_fixes -- F7.
- RULES.md, the guard rule: fit -- the meaning is kept, no guard is named in the file any more.
- visual: fit -- five pictures have the same blobs under the new names (the autopilot one in the archive), all links resolve, no number is drawn in the two renamed pictures opened; the old names stand only in history files and the sweep list.
- docs-sweep-list: fit_with_fixes -- F8; the counts equal the rows.
- E1 true today: fit_with_fixes -- F2, F3, F4.
- E2 owner's words: fit -- no verbatim quote is touched.
- E3 no new demand on projects: fit -- both RULES.md edits bind the factory's own code and tests.
- E4 same-file contradictions: blocker -- F1; also F5, F6.
- E5 rows and commits: fit_with_fixes -- all 14 places are in the commits named; F8.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2 restates section 2 more loosely than section 2 says it.
- CODE QUALITY: none found: no code in the diff.
- Tests: n/a -- no behaviour changed.
- One road: fit -- no project, language or harness is named in a new sentence.
- Factory node: n/a -- no node; rule and idea texts only.
- VARIETY: fit -- nothing new blocks or defaults on an unknown value.
- otherwise: fit -- tried a ceiling in comparison (stops, named later in the same rule), words without a choice at a ceiling (`part_ceiling_end` shows the two words again), an event kind the journal list omits (F4).
- class completeness: walked the outward stop (sections 3, 4, 5, 7, 8), the hook and the ban (2, 7, 8), ceilings (5, 8, 11, 15), doors and guard in RULES.md. Left to L-579IMT: section 5's launch limits.

## Findings

**F1 (blocks). `forge/FACTORY.md`, section 3 table, row «СТОП "Перед записью наружу"»; section 4 table, row «Перед записью наружу»; section 4, bullet «Остановку можно снять постоянным словом».**
The new text says «сдвинуть или снять её может только ваше слово» and «сохраняется, пока вы сами её не сняли». The owner was asked whether her word may waive a stop for good, "any stop but the one before an outward write", and answered «делаем по рекомендации» (W-374). D-38: this stop is never waived, nor is a critical question. W-400JGZ lets a request send something earlier; it does not remove the stop.
Failure: she says «утверждаю и больше здесь не останавливайся» at this stop. By the new text and the bullet, every later outward write goes without asking. The same table row still demands a new decision for each repeat or addressee.
The contradiction the sweep found sat in the bullet, which never named the exception. Fix there:

- Section 3 cell: «По умолчанию — перед запросом на слияние кода (MR) и любой записью наружу (W-400JGZ): ваше утверждение отчёта и по каждому адресу — разрешить / идти без этого. Совсем эту остановку не снимает никто: ни фабрика, ни режим работы, ни постоянное слово «больше здесь не останавливайся» (W-374). По вашей прямой просьбе отдельная отправка может уйти раньше (раздел 4)»
- Section 4 cell, last sentence: «Остановка после стадии 6 остаётся, даже если что-то отправлено раньше»
- Section 4 bullet, after «— для этой остановки.»: «Так снимается любая остановка, кроме критического вопроса и остановки перед записью наружу (W-374, решение D-38).»

**F2 (does not block). `forge/FACTORY.md`, section 8, «Красная зона».**
«О том, что вышло за разрешённое, спрашивает вас» is wider than the code: `changes.go::madeHere` also passes files in places the request's plan names. A plan that names `src/` as an output changes product code and nobody is asked. Section 2 says this correctly. «Держат права самой среды» also reads as a guarantee; they hold only what is set there. Nor can git see production, payments or data. Replace from «До действия» to «оставить или вернуть.»:
«До действия этот запрет могут удержать только права самой среды — то, что в ней закрыто; программа фабрики действий агента не перехватывает (решение D-87IMT). Один раз за запрос, перед закрытием ответа, она сверяет по git, какие файлы проекта изменились, и спрашивает вас о тех, что лежат вне разрешённых вами мест и вне мест, которые план запроса назвал для результатов: оставить или вернуть (раздел 2). Обращений к проду, данным и платежам такая сверка не видит.»

**F3 (does not block). `forge/FACTORY.md`, section 8, «Данные и расход».**
«Два потолка на весь запрос»: the count restarts after «дальше» (`ceiling.go::portionStart`; section 5 says so). «Расход» also suggests tokens, which nothing limits. Replace the sentence:
«Расход запроса сдерживают два потолка: время работы и число выданных шагов. Токены фабрика не ограничивает. После вашего «дальше» счёт начинается заново (разделы 5 и 11).»

**F4 (does not block). `forge/FACTORY.md`, section 6, «Журнал прогона».**
- «Ворота проверяют по файлам записи, а не по журналу» is not whole: `run.go::takenProblems` reads the journal to see whether the step was handed the person's reply, and only then demands `answers`.
- «Файлам записи»: this section has just defined «запись» as the one file `record.yaml`.
- «Новое число потолка» is in the journal only for one request; a project-wide number goes to `ceilings.jsonl`.
- Kinds in code with no place in the list: `save_note` (what could not be saved, shown to the person), `knowledge_staled`, `saved`, `doubted`.
- Ten items in one breath are hard to read. Replace the bullet:
«**Журнал прогона** — одна строка на событие. По нему программа узнаёт, где стоит запрос, а дашборд показывает ход работы. В журнал попадают: начало и конец запроса; каждый выданный шаг, в том числе выданный повторно после обрыва; проверка шага на воротах, его возврат и оставшийся долг; ожидание вашего ответа и вопрос, который поехал дальше без ответа; остановка в тупике или у потолка и ваш выбор; новый потолок для этого запроса; что из знаний проекта записано, выведено из оборота или не принято; что сохранено, а что сохранить не удалось. Сам шаг ворота проверяют по файлам, которые он оставил; из журнала они узнают только, что шагу передавали, например ваши ответы.»

**F5 (does not block). `forge/FACTORY.md`, section 7 «Чужой текст — данные, а не право» and section 8 «Оранжевая зона».**
«Запрет, который держит код» and «в момент запрета» stand beside the new «программа фабрики действий агента не перехватывает». Today the agent asks (`free ask --ban write`) and the choice opens the place. Not quotes of W-647LOQ, so they may be edited:
- Section 7, last sentence: «Закрытое место открывает только ваш выбор варианта, когда агент об этом спрашивает (W-647LOQ).»
- Section 8: «правка разрешается вашим выбором варианта, когда агент об этом спрашивает, только в названной ветке…»; and «…разрешение служит агенту, но место само не открывает (W-647LOQ)».

**F6 (does not block). `forge/FACTORY.md`, the note before section 15.**
It says sections 15 and 16 were carried over «без изменения смысла» as criteria agreed with the owner; item 8 has now lost its token ceiling and item 9 its probe. Add at the end: «Пункты 8–10 раздела 15 приведены к сегодняшней программе 27.12.2026 (решение D-150DJU).»

**F7 (does not block). `factory/RULES.md`, Refusals and doors, the `dead_end` rule.**
The list of doors belongs to "the question carries ... the doors as priced options". A waiting question carries no `without` and no price for it: `part_ask_led` does not name it, only `free status` prints the command. The rule thus states a duty the code does not meet. Replace from "at a dead end `retry`" to "never `retry`":
"at a dead end `retry` or `stop`; at a ceiling of the request the step at work finishes, no new one is handed out, they are asked to go on (`go_on`) or to stop, never `retry`; a debt whose rule allows a pass asks nothing, it is recorded and named and the work goes on; a question that waits is another stop, with doors of its own: the answer, `without` it (what rests on it is named as not done) or `stop`"

**F8 (does not block). `forge/specs/recon/20261227-docs-sweep-list.md`.**
- Row 31 keeps "Proposed text: «Как ведётся флоу…»" and then "Fixed": a reader takes that text as the fix. End it with: "Fixed by D-150DJU in 1572023f: the item left with its picture, now `forge/archive/20261227-visual-6-autopilot-off.png`; the proposed text was not taken."
- The head still calls the pairs "a draft for the Architect's check", and the pairs file opens with "DRAFT"; D-150DJU confirmed them. Say "confirmed by D-150DJU" in both.
- Side finding 1 says the contradiction is settled in 1572023f; it is not until F1 lands. Name the new commit there.

replacement texts: F1, F2, F3, F4, F5, F6, F7, F8 re-read; not re-read: none

## Seam and class notes

- W-374 and W-400JGZ agree once the text says "earlier", not "removed"; no question to the owner is needed. Card C4-3 already carries W-374 and D-38.
- Exclusions that stay: none added.

## Spot-checks

- Counts by script over the 97 table rows: 336 places = 35 fixed, 32 true today, 29 history, 240 open; by change 277, 42, 17. All equal the head. Rows naming D-150DJU as fixed: 14 places (1572023f: 9; cbd5a922: 4; 5b4e3fec: 1), each seen in that commit's diff.
- Event kinds: grep of `"kind": "..."` in non-test Go under `factory/tools`, plus the kinds written through `claimRows` and `endWaiting`.
- `go_on_without`, "guard" as a mechanism, "story cap" in `factory/`: 0 left; control: "guard" does hit `factory/RULES.md` (an empty-list guard) and craft pages.
- CR bytes in the three texts: 0 before and after; `git diff --check` is silent.

## Trail

- Read: D-150DJU, D-87IMT, D-89IMT, D-126CWD, W-400JGZ, W-404JGZ, W-374, D-38, W-647LOQ; FACTORY.md sections 1 to 8, 11 to 15 (section 16 by grep); RULES.md, the changed rules whole, the rest by grep; `free.go`, `run.go`, `ceiling.go`, `changes.go`, `state.go`, `account.go` whole, `ask.go` and `journal.go` in part; `safety.md`, `free-request.md`; the assignment rows cited; the list's table and its diff.
- `python -B forge/tools/refs.py check` -> `refs: green`.
- Not read: the CI run of the branch.

probe: none -- a docs-only diff, no new behaviour
