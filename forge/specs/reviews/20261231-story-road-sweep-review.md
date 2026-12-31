# Review: the sweep after the verdict on the story (t-11818HIC)

forge/FACTORY.md: blocker -- the diagram of section 3 draws a check the package does not run (F1); six majors beside it. Every fix is a few words, given below.
failure_class: capability
the list and the pairs: fit_with_fixes -- F10, F11
proposals for forge/BOOT.md (B): fit_with_fixes -- F9
proposals for forge/project/PRINCIPLES.md (C): fit_with_fixes -- F8

## Findings

`FM` is forge/FACTORY.md. F1 to F8 block the merge (F8 blocks only putting part C to the owner); the rest are fixed in the same round.

**F1, blocker. FM:78, section 3, diagram.** The only way out of «4. Тестирование» is `S4 --> S5`, so a second repair is checked again. Package: after the second return `checkReturn` (`factory/tools/free/back.go`: `mended`, `returnLeft` false) hands nobody, and the report follows; `factory/docs/story.md` and FM's own prose (section 3, section 5) say the same. Replace `S4 --> S5[...]` with:

```
    S4 -- "первый раз и после<br/>первого исправления" --> S5["5. Проверка<br/>story_check:<br/>второй тестировщик, затем критик"]
    S4 -- "после второго<br/>исправления" --> S6
```

**F2, major. FM:118-128, section 4, table.** Places where the person is asked are missing.
- Acts that need the person's word (`assignments.yaml`, `part_safety`, put into every brief). Add after the row on permission to write:
  `| Перед действием, которое нельзя отменить или которое затронет других, если без него работу не закончить | Можно ли его сделать: например, удалить чужой файл, писать на общий стенд, поставить программу на компьютер. Если вы разрешили это в запросе, не спросят | Разрешить или нет, своими словами |`
- The onboarding, without which no story starts (`story.md`, Starting one). Add as the first row:
  `| Перед самым первым запросом в проекте | Знакомство с проектом: до десяти вопросов одним сообщением (раздел 7) | Своими словами |`
- The final list also holds the checks left to the person and the risks to accept (`story_report`, `questions_open`), and the question on sending only when something could go out. Replace the middle cell of «После отчёта»:
  «Список открытых вопросов. В нём же ваши проверки, результата которых ещё нет, риски, которые вы принимаете или нет, и, если есть что отправить, один вопрос: отправлять ли, что и куда»

**F3, major. FM:139, section 4, «Дальше без ответа».** The text names only the steps and the second stop. Package: after `without` the final list is not asked at all (`ask.go`, `openList` returns when `unattended`), so the question on sending is not either, and changed files are not asked about (`free-request.md`, Questions). The person loses them unwarned. Replace the first two sentences:
«**«Дальше без ответа» действует до конца запроса.** Больше не спросят ни шаги, ни вторая остановка; не будет и вопроса об изменённых файлах, и списка вопросов в конце, а с ним вопроса об отправке. Открытые вопросы останутся в отчёте. Потолок спросит всё равно.»

**F4, major. FM:132-144, section 4.** Nowhere does the section say that the person can end the story; `factory free resume --choice stop` works at any point, a stop included (`free-request.md`; `story.md`, The two stops). Add a rule:
«- **Остановить запрос можно в любой момент**, в том числе вместо ответа на вопрос или на остановке. Всё сделанное сохраняется.»

**F5, major. FM:357, section 13.** «На маршруте истории (прогоны: MyBooks, ao3-wrapper) проверяем одну историю с тремя подсаженными дефектами». The ao3 run had no planted defects: its README counts "the two known bugs"; three seeds are MyBooks alone. Replace the opening up to the first full stop:
«**На маршруте истории** проверяем одну историю с тремя подсаженными дефектами ([прогон на MyBooks](../measure/runs/20261229-story-thin-6/README.md)); на втором проекте дефектов не подсаживали ([прогон на ao3-wrapper](../measure/runs/20261230-ao3-1/README.md)).»

**F6, major. Three places disagree on what the owner confirmed.** Section 14 says that all five decisions were confirmed on 10.12.2026 (W-484PKP). The head (FM:9) still asks to confirm them, and section 5 (FM:197) says «без вашего слова». Item 5 (FM:377) was reworded and now stands as confirmed in words the owner never saw: the confirmed text had the launching model answer the stops at night. (The head and section 5 are old text; the clash is with the document as it stands.)
- FM:9: «Пять решений приняты по рекомендации, и 10.12.2026 вы их подтвердили. Их список — в разделе 14; любое можно отменить.»
- FM:197, last sentence: «Для ночного режима это решил Архитектор (решение D-58HOU), и вы это подтвердили; отменить можно и сейчас — список в разделе 14.»
- FM:377, after «(раздел 5, «Три режима»)»: «. Вы подтверждали это, когда на остановках ночью отвечала запускающая модель; сейчас ночью не отвечает никто, а запреты те же»

**F7, major. FM:298 and FM:328, sections 10 and 11.** The lease of a stand and the 1800 s wait cite D-139CWD. That decision lists what waits for a measured case and names "ready cases", but neither a lease nor a wait; I found no open record on them in `forge/worklist.yaml` (control: the same search finds L-619IMT). An intent with no live record. Proposed: the Lead opens one record for the lease and names it here. Until then:
- FM:298, last sentence: «Вернёмся к этому после релиза 2.0.0, если замер покажет нужду; отдельного решения об этом пока нет.»
- FM:328, last clause: «ждёт замера, отдельного решения пока нет»
- FM:234 (ready material) may keep D-139CWD, which does name it.

**F8, major. List part C.**
- C3 is false: the level is chosen by the plan, not by the tester (`assignments.yaml`, `story_plan`: "what is checked, at what level, by whom"; page `levels` belongs to `plan_start`). Replace the whole sentence of P17: "The test planner picks the pyramid level and proposes the tests; the tester extends existing tests, parameterises and merges checks; the goal is everything checked at the least cost and nothing missed." C4 then reads "The code critic judges their choice". This moves a choice between roles, so tell the owner so.
- C6 lands between the third outcome and "names each such item", which then points at the wrong outcome. Leave that place as it is and add at the end of P21: "The fourth -- "not decided" (W-781IMT): no main part was checked, or the record holds something that could change the word and no other outcome names it; the report says what it is and what would settle it."
- Missing rows. P33 is called `true today` but says "the strategist" twice, while C10 renames that role in P28: "the test planner reads as hints", "the test planner's conclusion with a reason". P26 names "the analyst" three times, a role that left: "the tester". P26 also says that a factory tool records the evidence of each step, and P21 that code "refuses" the report. No such recorder is in `factory/tools`, and a gate returns once and then writes a debt. Both go to the owner as questions, with no wording from here.

**F9, minor. List B7.** "leave to write" omits the acts of F2, and B7 alone also breaks `boot_page` (6105 of 6104), which the list does not say. Write "a permission" for "leave to write": 223 bytes, +35; the seven together then take 4 bytes less than today, and alone B7 is over `rules_coordinator` by 34.

**F10, major by the dispatch's edge. FM:400, section 15 item 8, on no row of the list.** «К пониманию задачи возвращаемся при смене цели или всего объёма» is pair P4 (an early stage reopened). Package: later words go to the step at work, and no passed step is reopened (`story.md`, The two stops). These are the owner's agreed criteria: add a row with the verdict `question to the owner` and this proposal:
«Новое слово человека о цели или объёме получает шаг, который сейчас работает; пройденные шаги заново не начинаются.»

**F11, minor. Rows of the list.**
- A80, A87, A110: the basis "waiting is free-path only" is false. A story's question also parks the request once the step has done the rest (`ask.go`, `asked`). FM is right; the basis should read "a story waits too, after the step has done what does not rest on the answer".
- A102: `fixed`, but the quoted sentence stands unchanged and is right: `true today`.
- A142: the basis is empty: "the factory is built; «(строится)» left the diagram".

**F12, minor. Small places of FM.**
- FM:109, gate of testing: two asks are missing (`requirements`; a blocked result). Add: «У каждого требования — проверка или причина. У заблокированного результата назван провал, который его держит.»
- FM:140 against section 8: a permission given at onboarding holds on every branch. Add: «Разрешение, данное при знакомстве с проектом, действует во всех ветках.»
- FM:271, «смотрят трое»: the second reader also adds missed «не построено» and «сверх истории» (`story_plan_check`, step 2). Add after the list: «Второй читатель плана проверяет, не пропустил ли планировщик такие места, и дописывает их.»
- FM:57: the step is `free_onboard`, not `onboard`.

## Seam and class notes

class completeness: axis 1 walked over sections 3, 4, 5, 6, 9, 11 against each other and against 7, 8, 14; clashes are F1, F6 and FM:140. Sections 7 and 8 are byte-equal to origin/main, and their stale places stand in A123 to A125.
free request: no true fact lost. The one bullet that left the free part of section 5 (the look beyond the requirements) spoke of the old story.
duplication (Q6): none found beyond F6 (sections compared by reading). One road (Q12): fit, no project or harness reaches a shared rule. Code quality (Q7), CRLF: no code in the diff.
probe: none -- a text, no new behaviour.
replacement texts: F1 to F12 re-read in place; not re-read: none. The F1 block was traced on no return, one return and two returns; it was not rendered.

## Spot-checks

- Section 6, the table of who writes what: every row equals `record-schema.yaml`; "own findings only" and "adds" hold in `record/edit.go`, `own`.
- Section 11: each number was found at the place it names (30, 8 MiB, 7 days, 50, 10, 2, 110, 20100, 14400); the 80 % stands in `ceiling.go` as `t.Max-t.Max/5`.
- Section 5: a story step that left nothing goes to its gate, only the report is handed out again (`next.go`, `handCut`; `gates.go`, `ownFile`): right.
- W-400JGZ (the request may order a sending earlier): held by `part_safety`, "in this request".
- Part B: all seven byte counts re-measured and equal, each "now" text found in the file; the total of -2 and the overruns 25, 7 and 36 are right.
- Part C: all eleven "now" quotes found.
- List sample: A7, A13, A26, A38, A60, A76, A80, A87, A97, A102, A110, A119, A136, A139, A142, A148, A159, A168, D3 (README only), E1, E4, F4, F5, G1; wrong ones are in F11.
- Own search, Russian and English words of the pairs over live files, `LC_ALL=C.UTF-8`, control «ШЕСТЬ» with -i gives 3 lines in FM: outside specs, archive and logs only BOOT, PRINCIPLES, the word registers, the work list and old measurement files answer.

## Not checked

Rows of the list outside the sample; that comparing stored inputs on a resume (section 15 item 8) is in the package; that links and Mermaid render; documents of part E beyond the states of their cards; pull request 462 itself.

## Trail

Read whole: FM, both pages of `factory/docs`, `free-stages.yaml`, `record-schema.yaml`, `knowledge-keys.yaml`, `gate-rules.yaml`, the seven story briefs and both stops in `assignments.yaml`, `story_gate.go`, `stop.go`, `back.go`, `stand.md`, the pairs, the brief, the list. In part: `next.go`, `ask.go`, `changes.go`, `run.go`, `edit.go`, `fields.go`, `report.md`, `forge/BOOT.md`, `forge/project/PRINCIPLES.md`, both run READMEs, the registers by id. Not opened: the two drafts, the product-docs skill. `git diff origin/main..HEAD -- factory` is empty, so the package judged is the one on main.
