# Critic, round 2: the fix round of the docs sweep (t-11186ZSW)

Reviewed: commit 1c7f8f51 (`fix-sweep.diff`, equal byte for byte to the commit's diff of `forge/FACTORY.md` and `factory/RULES.md`), at head 5ab49292, against the verdict of round 1, the words and the code.

**Verdict: fit_with_fixes** -- the blocker F1 is closed, and F2, F3, F5 (section 8), F6 and F7 are closed. Two sentences, both taken from round 1's ready texts, say something new that is not true: G1 (section 7) and G2 (section 6). Neither blocks; both are one-line fixes for this round. Blocking: 0.

## Verdict lines

- F1, the outward-write stop: fit -- closed in all three places.
- F2, the red zone: fit -- closed; it now says what `changes.go::madeHere` and section 2 say.
- F3, the spend: fit -- closed; `ceiling.go::portionStart` restarts the count at `go_on`, `free-stages.yaml::ceilings` holds these two.
- F4, the journal: fit_with_fixes -- its five points are answered, but see G2.
- F5, who opens a place: fit_with_fixes -- section 8 is closed; the section 7 sentence brings G1.
- F6, the note before section 15: fit -- items 8, 9 and 10 are exactly the ones the sweep changed.
- F7, the doors in RULES.md: fit -- closed; the doors equal the code's (`ceiling.go::deadChoices`, `free.go::offeredAt`).
- E1, a standing word and one direct request: fit -- the bullet excepts this stop (W-374, D-38); section 3 says one send may go earlier, section 4 says the stop after stage 6 stays all the same (W-400JGZ).
- E2, a ceiling with a step at work: fit -- `next.go::hand` is the only caller of `runner.ceiling`, so the step at work ends and is gated first. A gate's return is a hand-out too, so it also waits for `go_on`; "no new one is handed out" covers it.
- E3, contradictions in the file or with `safety.md`: fit_with_fixes -- G1 against section 8; none found against `safety.md`.
- Owner's verbatim words: fit -- no quote is edited.
- DUPLICATION AND CONSISTENCY: fit -- the red zone repeats section 2 in short form, in agreement with it and with a pointer.
- CODE QUALITY: none found: no code in the diff.
- Tests: n/a -- no behaviour changed.
- One road: fit -- no project, language or harness is named.
- Factory node: n/a -- no node; texts only.
- VARIETY: fit -- nothing new blocks or defaults on an unknown value.
- otherwise: fit_with_fixes -- cases tried: a standing word at the outward stop (stays), a ceiling in night and in comparison (named later in the same rule), a waiting question the person goes on without (missing in the journal list, G2), a red-zone place at the choice of an option (G1).
- class completeness: walked the outward stop (sections 3, 4, 5, 6, 8, 15), what opens a place (2, 7, 8, `safety.md`), ceilings (5, 8, 11, 15, RULES.md), doors (section 5, RULES.md).

## Findings

**G1 (does not block; fix this round). `forge/FACTORY.md`, section 7, bullet «Чужой текст — данные, а не право», last sentence.**
«Закрытое место открывает только ваш выбор варианта, когда агент об этом спрашивает» has no limit on which closed place. Section 8 uses the same word for the red zone: «Агенту закрыты прод, клиентские данные, реальные платежи, ключи, правка кода продукта… Ответ в чате этого не отменяет». Read together: choosing an option opens production, or it does not. The old sentence was narrower (only a ban held by code). In the program the choice opens only a file pattern for tests or project documents (`part_ask`, `--ban write --glob`). Replace the sentence:
«Место, о котором агент обязан спросить до записи, открывает только ваш выбор варианта в ответ на этот вопрос (W-647LOQ); красную зону он не открывает (раздел 8).»

**G2 (does not block; fix this round). `forge/FACTORY.md`, section 6, bullet «Журнал прогона».**
- «Из журнала они узнают только, что шагу передавали» is too strong. The gate also reads there whether the step was already returned (`next.go::gateHanded`, the `returned` field), and which questions were closed without an answer (`carried` rows). `run.go::listClosed` uses the second: after it, a plan with form problems no longer ends in a dead end.
- The list lost an event the old text had («работа без ответа»): the person's choice to go on without answering. The code writes it as `unattended` plus `resumed` with `without` (`free.go::unattendedFirst`, `answerAt`), and after it nobody is asked in this request. «Ваш выбор» now stands only beside the dead end and the ceiling.

Replace «ожидание вашего ответа и вопрос, который поехал дальше без ответа;» with:
«ожидание вашего ответа и чем оно кончилось: ответ получен или вы решили идти дальше без него; вопрос, который поехал дальше без ответа;»
Replace the last sentence with:
«Сам шаг ворота проверяют по файлам, которые он оставил; из журнала они берут, что шагу передавали (например, ваши ответы), возвращали ли его уже и какие вопросы закрыты без ответа.»

replacement texts: G1, G2 re-read in place; not re-read: none

## Seam and class notes

- Section 4 and section 3 say the same thing about the stop in two tables; the words agree: "earlier" for one send, never "removed".
- RULES.md «a debt whose rule allows a pass asks nothing» fits the free request. Section 5 describes a question with «идти без этого» for the story, whose code is not in the shipped factory; section 5 itself says the free stages have fewer exits. No finding.
- The red zone does not say that the check is silent without git or on ignored files. `safety.md` says so, and section 8 calls the check a help, not a guard. No finding.
- F8 concerns the sweep list, a non-goal here; not checked.
- Exclusions that stay: none added.

## Spot-checks

- "The stop is waived nowhere": grep of `наружу|снят|снима|G6.P|постоянн` over FACTORY.md. Positive control: it hits the three fixed places. The other hits (section 5 modes, section 6 delivery, section 7) waive nothing.
- "`ceiling` is looked at in one place": grep `r.ceiling(` over `factory/tools/free/*.go` hits `next.go::hand` and one test.
- Journal kinds: grep of `"kind"` in non-test Go of `factory/tools/free`, plus the `kind` given to `claimRows` and `ceilingKind`: start, unattended, stage_start, gate, gate_return, debt, waiting, carried, resumed, dead_end, stopped, done, ceiling, knowledge_written, knowledge_staled, knowledge_not_written, knowledge_dropped, saved, doubted, save_note. All but `unattended` and the end of a wait have a place in the new list.
- CR bytes in the commit's diff: 0. Neither file changed after 1c7f8f51.

## Trail

- Read: the diff whole; the round 1 verdict; W-374, D-38, W-400JGZ, W-647LOQ, D-87IMT whole, D-150DJU up to its side findings; FACTORY.md sections 2 to 11 and 15 in the parts on stops, zones, ceilings and the journal; `safety.md` whole; `ceiling.go`, `run.go`, `next.go`, `changes.go` whole; `state.go`, `free.go`, `ask.go` in part; `part_ask`, `part_safety`, `part_ask_led`, `part_dead_end` of `assignments.yaml`; the changed rule of RULES.md whole, the rest by grep.
- `python -B forge/tools/refs.py check` -> `refs: green`.
- Not read: the CI run of the branch.

probe: none -- a docs-only diff, no new behaviour
