Scout digest t-10045PKP, saved verbatim by the Lead.

t-10045PKP scout digest. Read-only; no edits, no journal writes. Final message is over CLAUDE.md's 2,000-character cap because the DoD asks for a 24-row table; kept whole, not cut.

Legend (absolute paths):
- WL = /home/user/Forge2-for-QAFactory/forge/worklist.yaml
- REP = /home/user/Forge2-for-QAFactory/forge/specs/reports/20261128-factory-manual-review.md (the 21 scenarios are rows 9-29 of its first table; the walk numbers them 1-21)
- G1..G4 = /home/user/Forge2-for-QAFactory/forge/archive/reviews/20261210-walk-g1.md .. -g4.md (G1 rows 1-7, G2 rows 8-14, G3 rows 15-21, G4 = report's "next pass" items 1-8, not the 21 rows)
- REM = /home/user/Forge2-for-QAFactory/forge/specs/reviews/20261210-walk-remnants-notes.md
- RMN = /home/user/Forge2-for-QAFactory/forge/archive/20261208-spec-walk-light-plan-remaining.md
- FAC = /home/user/Forge2-for-QAFactory/forge/FACTORY.md
- DKF = /home/user/Forge2-for-QAFactory/forge/archive/do-koda-fabriki.md
- CRM = /home/user/Forge2-for-QAFactory/forge/specs/reports/20261128-factory-craft-roadmap.md
- OW = /home/user/Forge2-for-QAFactory/forge/owner-words.yaml

Mapping: L-254..L-274 = REP rows 9..29 = G1 Row 1..7 (L-254..L-260), G2 Row 8..14 (L-261..L-267), G3 Row 15..21 (L-268..L-274). Matched by content of each worklist note_ru "Вход первого прохода" and the walk row title. Verdict per walk row is "path exists" for all 21 (G1 Verdict; G2 "result now"; G3 Summary).

| Record | Scenario (REP row) | Walk row, verdict | Remnant named by walk | Owed per document |
|---|---|---|---|---|
| L-254 | CI on schedule (9) | G1 R1, better | live control on a project with its own schedule | REP row 9: "В фазе 9 нужен живой контроль" |
| L-255 | unknown combination (10) | G1 R2, better (partial expected) | live pass on second harness | G1 R2 remainder; REP row 10 points to О1 |
| L-256 | long work, caps (11) | G1 R3, same | live cut and transfer per harness; honest-cut measure C2-8/C4-7 | REP row 11: "требуют живого контроля на каждом харнессе" |
| L-257 | one-file permission, gate (12) | G1 R4, better | repeat of the O3 chain | REP row 12: "Повтор этого сценария см. О3" |
| L-258 | known bug, build 42/43 (13) | G1 R5, better | live run of the "bug" route (phase 6, L-362JGZ) | G1 R5; FAC §16 |
| L-259 | no implementation / partial (14) | G1 R6, better | none; "живой контроль на приёмке" | G1 R6 |
| L-260 | sources conflict (15) | G1 R7, better | none by contract; live control | G1 R7 |
| L-261 | Zephyr/Jira delivery (16) | G2 R8, better | live tracker check (phase 7); three publications by manual pass (phase 5) | G2 R8 remainder |
| L-262 | regression by request (17) | G2 R9, same | third test unverified (AR-27/28); W-224 executed_in points to moved files | G2 R9: "перевести носители W-224 на пути в архиве" |
| L-263 | ready cases, partial automation (18) | G2 R10, better | second harness, phase 9 | G2 R10 |
| L-264 | framework missing (19) | G2 R11, better | framework decision stays with the person; W-212 executed_in moved | REP row 19: "Полномочия ... определяет человек" |
| L-265 | resume same story (20) | G2 R12, better | 28.11 question now at next stop; W-225 executed_in moved | G2 R12 |
| L-266 | parallel groups (21) | G2 R13, better | shared test file not named in examples | G2 R13: "Пробела в этом нет" (judged by G3 critic) |
| L-267 | partial stand / stub (22) | G2 R14, better | G2 itself did not trace whether "result by exit code" reaches C3-5 | none in a document |
| L-268 | rare transition (23) | G3 R15, same | no card names "предел вывода" as its own element; evidence.py downgrade (rows 15,16,21) | REP row 23; REM R1; WL L-399XPQ |
| L-269 | changed case, artifact lost (24) | G3 R16, better | evidence.py snapshot after refused write falls to agent_word (C4-4); stage-6 edit is owner word W-459HOU | REP row 24 О4; WL L-399XPQ (architect, open) |
| L-270 | save button no effect (25) | G3 R17, same | W-220 had no key on any card (REM R3 says key added to C2-3) | G3 R17: "Нужен живой контроль" |
| L-271 | message shown 3 s (26) | G3 R18, better | run of seeded set C2-6 (code not written) | G3 R18 |
| L-272 | classes/boundaries (27) | G3 R19, same | A32 L4 lacks two lines (effect check; write-attempt signal/audit); source outside repo | G3 R19: "дописать оба пункта в A32 L4" (REM R2 says applied) |
| L-273 | parametrized autotests (28) | G3 R20, better | live comparative run (C2-7, C4-7) | REP row 28; G3 R20 |
| L-274 | external write failed (29) | G3 R21, better | live pass on second harness; phase-5 publication pass; C4-7 vs free agent | REP row 29; G3 R21 |
| L-275 | hidden project variants, goal/risk check (W215-PILOT) | NONE: no walk row names it | n/a | CRM "Следующая проба W-215": "Сначала вручную пройти варианты по спекам", then live comparison with hidden key; REP: "Живая работа с продуктом и сравнение ... остаются открытыми" |
| L-397 | manual pass of five unlike projects, repeat 27-28 Nov (W-219, W-222) | NONE: not a walk row | n/a | RMN: "ручной проход пяти непохожих проектов (есть только настольный разбор t-9670 с исправлениями), повтор сценариев 27–28 ноября (приёмка по W-219, W-222 открыта)" |
| L-398 | revocation O3, pass again | G1 R4 says revocation tail already in C4-3 | n/a | REP O3: "как доверенно отозвать или заменить разрешение"; RMN: "О3 — согласовать отзыв и пройти сценарий заново". Conflict: G1 says written, L-398 says owner word needed |

Closing condition (what the documents say):
- OW W-219: code does not start until "все наши обсуждённые сегодня сценарии ... проходить в ручную по спекам" (manual pass by specs, then one unified architecture).
- FAC §16: "Условие старта по W-219 и W-222 открыто. Для его закрытия все сценарии 27–28 ноября должны пройти вручную по действующим спекам"; each case needs "вход, достижимый результат, доказательство и остаток".
- DKF: "В решениях W-219 и W-222 указаны условия завершения приёмки. Общей очереди ... до продолжения ... в них нет."
- REP intro: "Приёмка по W-219/W-222 открыта, запусков продукта и внешних записей в этом проходе не было"; results come from "прослеживанием действующих контрактов".
- So the documents set the spec pass as the gate and list live checks as residual in phases 5, 7, 9 or "после старта". No document I read says each scenario record waits for live factory acceptance; the walks themselves are read-only traces (G1, G2 probe lines).
- Discrepancy: FAC §16 says the architecture must explain the result "в другой среде" before code, while G1/G2 defer the second-harness live pass to phase 9.
- Discrepancy: L-240 (done) calls the 10.12 walk "played", while RMN and L-397 say the five-project manual pass and repeat are still owed.

Trail: Grep WL for ids `L-(25[4-9]|26[0-9]|27[0-5]|397|398)JGZ`, `"note_ru"` and `Вход первого прохода[^"]{0,300}` (-o, -n), `L-(25..|39[78])JGZ.*?note_ru`; Read WL lines 241, 255-276, 398-400 and 221; Glob forge/archive/reviews/20261210-walk-*.md, forge/**/*walk*; Grep REP `^#|^\|`; Read REP 1-87; Read G1, G2, G3, G4, REM, RMN, DKF 1-40, FAC 340-370; Read CRM 60-82; Grep CRM and forge/specs/reports/20261128-w215-w211-pilots.md for `скрыт|W-215|W215|hidden`; Grep `W-219|W-222|W-375` over forge/ (non-worklist); Grep `пяти непохож|five unlike|unlike projects` over forge/; Read OW 193-201; Grep OW `W-219|W-222`; Glob forge/**/20261125-forge2-light-factory-plan.md.

Not done: no Bash, so no live-state checks (none claimed). Not opened: forge/specs/drafts/20261210-c4-4-rebind-draft.md (named by WL L-399XPQ), forge/archive/reviews/20261208-spec-walk-five-projects-walk.md (the desk walk behind L-397), the W-215 first-pilot evidence JSON, the spec parts, and the W-212/W-225 executed_in targets beyond the walks' own claims. Not checked: whether the REM R1-R7 edits actually landed in the spec parts; the walks say they did. The 4 "проверки перед стартом" (G4 items) were mapped to L-240..L-243 only in passing, not in this table. Recommendation omitted by design.
