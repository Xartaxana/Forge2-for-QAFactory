# Scout t-11117NVY: parallel-writer defects the retros and the stores record (final message, verbatim)

Saved by the coordinator of session 024e3060 (forge/COORDINATOR.md, Acceptance: a scout's final message is kept verbatim). Record L-677NVY. The measurement file that uses it: `measure/runs/20261226-writers-protocol/README.md`. The owner's words in the quoted fragments stay as written.

t-11117NVY scout report. Question: which parallel-writer defects (classes a to f) do the retros, forge/worklist.yaml and forge/owner-words.yaml record as events that happened?

DIGEST
- Result: 12 case rows. By class: (a) id-collision 1, (b) lost-write 0, (c) double-take 0, (d) merge-loss 6, (e) lock 1, (f) clone-vs-worktree 4. Total 12.
- Fixed per record state: L-78 (f) done, commit d2d6024. L-642XKW (a, number renumber) done. L-513LOQ (d) done, commit 007a28b6, a general ours-merge check. The other 9 rows show no fix, or none stated in the line.
- Not counted as cases: 10 work-list take-overs by a closed or dead holder (procedure use): L-6, L-114, L-127, L-128, L-130, L-169JGZ, L-219HOU, L-249JGZ, L-253JGZ, L-393JGZ. No record shows two sessions holding one record.
- Near-miss, not counted: L-531LOQ (owns check after a Lead rebase, "cut point lost"); L-210JGZ and L-211JGZ (duplicate records from a plan import, no parallel writer named); a cherry-pick dead end (retro a9acf148); measured absence "no lost value in 695 store merges" (L-647AQF, owner-words line 908).
- Other meaning dominates the hits: Go race or go-race CI names, lost context or time or coverage, duplicated code or tests, product concurrency. Design or rule text is counted in the Trail.
- Verdict: not run (no accept or reject). No edits were made, so no verification run was needed. No memory was used.

CASE TABLE (retro stems under logs/retro/; L-n, W-n in forge/worklist.yaml or forge/owner-words.yaml)
| carrier | date | quoted fragment (<=160 chars) | class | fixed? |
|---|---|---|---|---|
| L-78 (work list, line 79) | created 2026-12-01; done 2026-12-08 | "A builder's Bash calls of git checkout and git -C were refused by the hook inside its own scratch clone under the session scratchpad" | f | yes: state done, commit d2d6024 |
| 0d704ee3-5418-5d0f-ac7e-a2ad3f5f6740 | 2026-12-24 | "That K1 (commit 1391e673) never left the owner's computer was found only by measuring main's keys." | f | not stated in the line |
| L-642XKW (line 667) | 2026-12-24 | "foreign_write.py refused git checkout inside a scratch clone under the session scratchpad, naming it the main checkout" | f | state done (close 2026-12-25 03:03Z); the close note names other residual forms (L-650AQF), not a clone exemption |
| 55f0ecdc-88f9-5cbf-9cc8-0b497bc360eb | 2026-12-25 | "крючок принял его за основной checkout"; "Тот же класс, что L-642XKW и L-78" | f | no: L-650AQF dropped, "отказ повторился после этих правок" |
| L-642XKW (line 667, history) | 2026-12-25 02:23Z | "order number moved after L-642CWD: they shared one number (worklist check warning)" | a (order number field, not the id) | yes: renumbered; state done |
| 339087cb-547c-5ccd-9b78-35a53332a327 | session 2026-12-08 to 09 | "молча откатило поле `repeats` в L-395JGZ (общий предок старше land-ветки)" | d | no: only a fix proposal in the line |
| L-513LOQ (line 523) | created 2026-12-19; measured 2026-12-24 | "27 files of main's edits reverted on two of them" | d | yes: state done, commit 007a28b6 |
| 26fa1600-13ca-5175-a88e-96244a352b2c | 2026-12-25 | "грязный файл блокирует слияние main, а потом даёт конфликт (2 конфликта, разобраны вручную" | d | no: "-> no record" |
| 810d6a4b-15f6-5b1a-9345-7ef15fc21d92 | 2026-12-24 | "history lost an entry of the base's" (pre-push refusal, branch behind main) | d (refusal; no store lost) | no record; fixed by merging main into the branch |
| a97e646a-1e1d-592b-938a-3cc08aceeeb3 | 2026-12-24 | "строка worklist красная («history lost an entry of the base's»)"; "дважды PR становился dirty" | d (same mechanism) | as row above |
| bbaf1360-b568-502f-a524-63acd316cef4 | 2026-12-24 | "a branch checked against the old main turns red on `worklist` (history lost an entry of the base's)" | d (same mechanism) | as row above |
| fc15f60e-522d-5aef-86d4-5ea636aa697e | 2026-12-25 | "запись L-120 держит сессия Архитектора (перехват не делал, D19)" | e (held record refused; no take-over made) | no fix; the line calls both refusals rightful |

Note: the d rows for 810d6a4b, a97e646a and bbaf1360 are three sessions with the same refusal text; they are kept as three events.

TRAIL
Searches (all Grep, output count unless noted). Controls are the same call shape with a pattern known to hit.
- logs/retro (glob *.md; 37 files, all .md), -i: collision 0; \brace\b 1; racing 0; lost 4; take-over|takeover|take over 0; merge driver 2; overwr 0; concurren 1; \block 0; busy 0; duplicate 0; clobber 0; reverted 0; diverg 0; cherry-pick 2. Control: retro 111 matches in 35 files.
- logs/retro, no -i, lower then Capitalised: гонк 1 / Гонк 0; коллизи 0 / Коллизи 0; потер 4 / Потер 0; перехват 1 / Перехват 0; драйвер слияни 1 / Драйвер слияни 0; затёр|затер 0 / Затёр|Затер 0; одновременн 0 / Одновременн 0; дубл 1 / Дубл 0. Control: Ретро|ретро 5 matches in 3 files.
- forge/worklist.yaml, -i: collision 0; \brace\b 4; racing 0; lost 16; take-over|takeover|take over 16; merge driver 3; overwr 0; concurren 5; \block 4; busy 2; duplicate 7; clobber 0; reverted 1; diverg 0; cherry-pick 1. Control: "id": "L- 733 (-i and no -i).
- forge/worklist.yaml, no -i: гонк 1 / Гонк 0; коллизи 1 / Коллизи 0; потер 8 / Потер 0; перехват 0 / Перехват 0; драйвер слияни 0 / Драйвер слияни 0; затёр|затер 0 / Затёр|Затер 0; одновременн 3 / Одновременн 1; дубл 10 / Дубл 0.
- forge/owner-words.yaml, -i: collision 0; \brace\b 4; racing 0; lost 17; take-over|takeover|take over 3; merge driver 1; overwr 2; concurren 4; \block 4; busy 5; duplicate 7; clobber 0; reverted 0; diverg 0; cherry-pick 0. Control: "id": "[WD]- 979 (-i and no -i).
- forge/owner-words.yaml, no -i: гонк 2 / Гонк 0; коллизи 0 / Коллизи 0; потер 15 / Потер 0; перехват 0 / Перехват 0; драйвер слияни 0 / Драйвер слияни 0; затёр|затер 0 / Затёр|Затер 0; одновременн 2 / Одновременн 1; дубл 2 / Дубл 0.
- Hit windows: Grep -o -n with 90 to 260 characters of context on the hit lines in each carrier. Work-list ids by Grep "id": "[A-Z]-[0-9A-Z]+" -o -n (offsets 0, 250, 500), mapped to line numbers. Full lines read by Read (offset, limit 1): worklist lines 79, 396, 523, 667, 682. Retro headers and dates by Grep "^# retro|20xx-xx-xx|dd.12.2026".
- Grep on forge/COORDINATOR.md "Parallel writers" (hit at line 84), read lines 84 to 94.
- Other-meaning and design breakdown, by pattern: retro lost 1 other (457aa655, compaction); retro merge driver 1 design (0d704ee3); retro cherry-pick 1 design (0d704ee3), 1 dead end (a9acf148); retro гонк 1 other (342d3ce6, code race); retro потер 3 other (a273aa52, a97e646a, ca8be048); retro дубл 1 other (339087cb, refusal noise); retro \brace\b and concurren 1 each other (457aa655). Worklist lost 16 lines: 13 other, 1 rebase near-miss (531LOQ), 1 case (642XKW), 1 measured absence (647AQF). Worklist take-over 16 lines: 10 legit take-overs, 5 design text (19, 485, 495, 507, 734), 1 other (477). Worklist merge driver 3: design (90 twice, 657). Worklist \block 4: design (47, 90 twice, 160). Worklist busy 2: design walk (400), other (426). Worklist duplicate 7: 5 other, 2 import near-miss (211, 212). Worklist коллизи 1: decision title (90), design. Worklist cherry-pick 1: design limitation (672). Worklist reverted 1: case (523). Words lost 17: 1 measured absence (908), 1 product race (819), 15 other. Words busy 5 and \block 4: design. Words take-over 3: 2 design, 1 other. Words overwr 2: 1 design, 1 product bug. Words duplicate 7, concurren 4, Russian потер 15, гонк 2, одновременн 2, Одновременн 1, дубл 2: other meaning.

Not done
- logs/journal not read (sibling t-11116NVY scope).
- Classification of other-meaning hits is from windows of 30 to 260 characters, not full records. Full reads covered only the records named above.
- No fix state found for K1 (0d704ee3), the d rows without a record (26fa1600, the three refusal rows), or the repeats-field revert in 339087cb (the line proposes a fix only).
- Words lines 908 and worklist 681 (one measurement) were not checked for a decision status.
- Search was limited to the listed patterns; not searched: "same id", "twice", "not lost", "clash", "in_work" pairs.
- No code read (non-goal). No chat memory consulted.
