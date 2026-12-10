# Re-review: forge/FACTORY.md after the fix of the agreement verdict (critic t-10038XPQ, node L-253JGZ, 10.12.2026)

Object: `git diff cf6a9e69..777f97cc -- forge/FACTORY.md` (round 1 f2d3ed0b: F1-F5, F7, F9, F10; round 2 777f97cc: F6, F8 by W-480XPQ "1 а / 2 а"). Verdict under fix: `forge/specs/reviews/20261210-arch-agreement.md` (blocker, F1-F10). Read against `forge/owner-words.yaml`, the cards in `forge/specs/`, `forge/BOOT.md` (the nine provisions). Lead decisions taken as decided: D-58HOU shown as the Architect's (record `decided_by: architect`, read); the decisions list names both C4-7 and C0-5 (both read: C0-5 "two free runs per project (F6 (a))", C4-7 "arm `factory` two runs per project and arm `free` one run per project (F6 (a))").

- F1 (outward write, W-400JGZ): fixed -- section 4 row «Перед записью наружу» (one write at the end by default; her early request asked once, quoting her, live until revoked; C4-5, C4-3), section 8 «Запись наружу» (same, her words verbatim), section 3 diagram and gate row «(по умолчанию)»; the 08.12 F4 residue fixed in section 8 «Продуктовый код только читается» (a write outside the roots asked once at first need, only that write waits)
- F2 (agent-led path, W-403JGZ): fixed -- section 2 splits «Свободный запрос» from «Агентский путь» (same stages, craft pages, exit checks and critic step by its own discipline; lower reliability said once); section 5 «Тупик» reworded the same way; the critic sentence matches C4-1 Delivers ("where your harness can start a separate agent ... else a separate pass ... the critic was not independent")
- F3 (start condition, W-404JGZ, W-398JGZ, W-408JGZ): fixed -- section 15 item 9 names C4-13; section 8 «Незнакомая среда» walks C4-13's steps (match, assemble with no question and `unknown` not guessed, probe bound to profile, version and registration, one register question, `leave` -> checks at each step's end, not asked again; launch unproven -> agent-led path); one wording nit, N2
- F4 (routes, Go): fixed -- section 2 last paragraph (bug, pre-code, rerun, exploration later as data rows, W-392JGZ; matches BOOT provision 9); section 12 Go paragraph (W-386, W-387 items 2-5, W-394JGZ; matches frame "Tool names and data syntax (D-40)")
- F5 (lease): fixed -- section 10 (several environments, W-402JGZ, A9; one lease per environment; build variants with no own address share one, matching A29 LEASE UNIT)
- F6 (gate checks, W-406JGZ, W-411JGZ): fixed -- section 3 «Что проверяют ворота» (one row per exit, critic and stop; stage 5 row carries one bug per root cause with all inputs and the "−1, 0, абв" example, C2-5); the form is her answer W-480XPQ 1 (а); one wording finding inside it, N1
- F7 (smaller answers): fixed -- section 7 «Что исполнитель знает до начала работы» (W-407JGZ, C2-1, C3-2), «Ваши новые указания агент записывает сам» (W-405JGZ), «Язык документов» (W-453JGZ, W-381, A6); section 4 rows «Тест-план» (W-397JGZ) and «Баг или нет» (W-396JGZ)
- F8 (decisions without her word): fixed -- head paragraph pointer; section 5 «Три режима» last paragraph (the Architect, D-58HOU, can be revoked); section 14 «Решено без вашего слова — можно отменить», five items F5, F6, F7, F13, D-58HOU, each with who decided and its card; matches W-480XPQ 2 (а) and its `open` ("her confirmation ... once the line is in FACTORY.md")
- F9 (O1, O2, O4): fixed -- section 6 «Три случая»: direct entry (C4-1 `--stage`), delivery state per destination with the five states and "unknown -> check before re-send, none where it cannot check" (C3-1, C4-1 text), result kept when its row is refused, `unrecorded/` with its door (C4-4)
- F10 (shorthand listed there): fixed -- «hunk» gone (section 3 «каждый изменённый кусок кода»), «ended: debts» now «закончен с долгами» (section 5), «строка данных каркаса спеки» defined in section 11's head, «дверь» defined in section 5 at its use with a forward pointer from section 3, section 16 rows rewritten in plain words; the class still has leftovers, N3
- contradictions with her words (owner-words.yaml): none found -- each W-id the diff cites read in the registry (W-381, W-386, W-387, W-392JGZ..W-398JGZ, W-400JGZ, W-402JGZ..W-408JGZ, W-410JGZ, W-411JGZ, W-453JGZ, W-480XPQ, D-58HOU); quotes byte-compared for W-400JGZ, W-403JGZ
- contradictions with cards: fit_with_fixes -- none reverses a card; N1 claims more than C4-2, N2 says less than C4-13
- contradictions with BOOT's nine provisions: none found -- provisions 4 (exit check of the record; her word passes except the D1 sameness check, frame 2c "never `passes`"), 5 (critic on three gates), 8 (hooks do not know the harness), 9 (routes) read against sections 2, 3, 8
- plain Russian for the owner: fit_with_fixes -- N3 (красный/зелёный, страницы ремесла, каркас спеки / ось 8, долг undefined at first use); «MR» is not a leftover: defined at its first use in section 3
- one road: n/a -- an owner-facing description; it adds no mechanism
- factory node: n/a -- not a node
- VARIETY: fit -- the new text keeps unknowns open: profile fields `unknown` with attempts, never guessed (section 8 step 2); delivery `неизвестно` checked before a re-send, none where it cannot check (section 6); a stand in an unknown state is never green (section 10)
- class completeness: walked the surface "statement vs carrier" over every row of the new gate-check table (C3-3 predicates X7, D1, D3, G3.5/A8, G4.6/A7, G5.4/A16, G6.4/A3, OB.1/C4-12, G3.C isolation K13/A29), every item of section 14's list, section 8 steps 1-5 against C4-13 Delivers, section 6's three cases; the surface "shorthand at first use" over sections 1-14 by a term list (below)
- probe: none -- a docs-only gate on an owner document; no code, no new behaviour
- overall: fit_with_fixes -- 0 blocking findings, 3 non-blocking (N1-N3); all ten findings of the verdict fixed

## Findings

**N1 (non-blocking, fix before handing to the owner).** Section 3 «Что проверяют ворота», row «Критик и пробы после стадии 4»: «каждый прогон по команде, которую агент составил сам, критик повторяет». C4-2: "for a run with `command_from: agent` the critic, before its probes, re-runs one test it picks on the intact tree (`run_tests.py run --rerun-of <run-id>`)"; K7 "one re-run row (`rerun_of`) before the probes". The sentence claims the whole run is repeated; the card repeats one picked test. It is the second half of 08.12 F3, which the old text fixed and this row brings back. Input -> wrong reading: she reads that a 40-test run costs the critic a second 40-test run, and judges the cost of the critic (W-461HOU) on that. Fix: «из каждого прогона по команде, которую агент составил сам, критик повторяет один выбранный им тест на нетронутом коде».

**N2 (non-blocking).** Section 8 «Незнакомая среда», step 1: «Перед первой работой в проекте — любым маршрутом, онбординг тоже — сессия смотрит, есть ли профиль её среды и проверен ли он». C4-13 Delivers: THE PROFILE STEP runs "after the version line (A19), before any `run_stage.py start`, every route alike", and MATCH sends a current profile straight to step 4; `probe_state` re-reads the bindings at every `start`, `next`, `resume`. "Before the first work" reads as a one-time step; step 3's "проба повторяется" then has no moment at which it is seen. Fix: «Перед каждым запуском — любым маршрутом, онбординг тоже — сессия смотрит, есть ли профиль её среды и действует ли его проверка; в первый раз собирает профиль, дальше только сверяет».

**N3 (non-blocking, plain Russian; the class of the old F10).** Shorthand undefined at first use, located:
- «красный / зелёный» (a failed / passed test run): first in section 3, the diagram «Разбор красных» and the stage table row «5. Разбор красных» («Причина каждого красного»); «зелёный» first in section 3 «Со стадии отчёта назад», bullet «Всё остальное уходит в отчёт» («зелёный на другой сборке»); never defined. Fix: at the first use, «красный — упавший тест или проверка, зелёный — прошедший».
- «страницы ремесла»: first in the head paragraph «Состояние на сегодня», then section 2 «Агентский путь», section 5 «Тупик»; never defined (section 12's diagram only names the folder). Fix: at the first use, «страница ремесла — инструкция для исполнителя стадии: как делать работу и по чему её проверят (BOOT, положение 2)».
- «каркас спеки, ось 8» (section 2 «Агентский путь») and «строка данных каркаса спеки» (section 4 «Повторный вопрос»): defined only in section 11's head paragraph, after both uses; «ось 8» never. Fix: move section 11's definition to the first use in section 2 or drop «ось 8» from the owner's text.
- «долг»: first in section 3 «Всё остальное уходит в отчёт» («Долг раннего этапа»), explained only by use in section 5 «Отказ». Fix: one clause at the first use, «долг — то, что запись ещё должна показать, чтобы стадия закрылась».
- «MR»: confirmed not a leftover -- its first use is section 3 «Что проверяют ворота», row «СТОП «Перед записью наружу»»: «перед запросом на слияние кода (MR)»; the uses in sections 4 and 8 come after it.

## Seam and class notes

- The diff also rewrites sections 15 and 16 for plain words (стори -> история, харнесс -> среда, дифф -> код автотестов, CI, параметризация, рефакторинг, паритет, слепая оценка defined); section 15's lead line "перенесены без изменения смысла" still holds: each changed row read old against new, no criterion changed meaning; item 9 gains C4-13 (F3).
- Section 14 item 1's «спорные строки — после вашего подтверждения» compresses C0-3's rule (a card `confirmed` only with her words or a hand check; unconfirmed -> scored neutral); not a contradiction.
- Section 6's delivery question (повторить / идти без этого / стоп) lives in the `delivery_blocked` cause of the questions card (part3b), which the paragraph does not cite; a citation gap only.

## Spot-checks

- Only D1 has no "your word" door: `grep -c -i "never \`passes\`"` over the spec parts -> frame 1 hit (D1 presence, "never `passes`"); positive control of the same shape `grep -o -i "no \`passes\` door"` -> part3b two lines, both D1 ("a pass naming D1 (no `passes` door, frame 2c)"). Holds.
- Comparison and night offer no pass: part3b C4-1 edges "mode `comparison|night`: no pass or outward permission". Holds.
- Agent-led critic sentence: part3b C4-1 Delivers, quoted above. Holds.
- Lease per environment: part8 A29 "LEASE UNIT (W-402JGZ): ... per unit `<name>/<variant>`; a variant with its own address is its own unit, one with none (build variants on one stand) and the key are `<name>/default`". Holds.
- Re-run wording: part3b C4-2 "re-runs one test it picks on the intact tree" (N1).
- Forks: C0-3 heading "(F5)", FREEZE "precedes any craft page or seeded set"; C4-6 "Money only on stdout from `--rates` at display (F7)". Hold.
- D-58HOU: registry `"decided_by": "architect"`, its text (1) matches section 5 «Три режима» and section 14 item 5.

## Trail

- Read: the verdict under fix whole; the dispatch header; `git diff cf6a9e69..777f97cc -- forge/FACTORY.md` (28 hunks, by `-U0` hunk list and the changed lines of sections 15-16); `forge/FACTORY.md` sections 1-14 whole after the fix, section 15 item 9, section 16 changed rows; BOOT "The nine provisions"; frame "Tool names and data syntax (D-40)"; part3b C4-13 Delivers whole; C4-1 Delivers/edges and C4-2 re-run lines by grep; part8 A29 LEASE UNIT; part2 C0-3, C0-5; 08.12 review F3 (archive).
- Owner records: a JSON read of `forge/owner-words.yaml` for the 21 ids listed in the verdict line above.
- Shorthand term list run over FACTORY.md (`grep -n -o -i`): hunk 0, ended 0, гейт 0, ADO 0, QA 0 (positive control in the same run: MR 3, красн 3+, ремесл 3+, каркас 3+, so the tool fires).
- Repo: `git status --porcelain` before the work -> only the session journal (another writer); no git state changed by this review.
- DoD (`python -B forge/tools/refs.py check && python -B forge/tools/words.py check`), run once after the write:

```
forge/COORDINATOR.md:135: not judged: outside the repository: /PID
forge/COORDINATOR.md:135: not judged: outside the repository: /T
forge/COORDINATOR.md:135: not judged: outside the repository: /F
legacy rows not judged against a base
refs: green
1087 citations
14 principle citations
listed: factory/RULES.md:12: W-242 scope mismatch (record scope: forge), named by the lead: for the owner
listed: factory/RULES.md:43: W-235 scope mismatch (record scope: forge), named by the lead: for the owner
listed: factory/RULES.md:44: W-235 scope mismatch (record scope: forge), named by the lead: for the owner
(exit codes: refs=0 words=0; 49 `listed:` lines in all, 32 of them forge/worklist.yaml, none naming FACTORY.md; the last three shown)
```

Note on the Lead's mechanical layer: the words check does not print "only the pre-existing listed line"; it prints 49 `listed:` lines (never red by its docstring), factory/RULES.md:44 among them; none touches forge/FACTORY.md, so the verdict does not move. The first combined run's exit was masked by a pipe; the two commands were run once more into a scratch file to read each exit code.
