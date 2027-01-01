# Review: BOOT.md and the factory principles name today's steps (commit 54f3618fd)

boot-steps: blocker -- P21 now says a gate matches "Left with you" against the record; no gate does (F1)

failure_class: spec. Four findings, one blocks.

## Findings

**F1. P21, blocks.** forge/project/PRINCIPLES.md, P21: "A missing item does not refuse the REPORT: the gate of the report step matches it against the record and hands it back once". "It" is an item of "Left with you".
- The gate is `gateSave` (factory/tools/free/gates.go) plus the asks `verdict`, `six_results`, `refs` (story_gate.go). They read the form of save.json, that a verdict stands, that each delivery place holds a file or a reason, that defects and `bugs` rows agree, and dangling links.
- Failure: a report with no "Left with you" and a check left to the person passes the gate: nothing returned, no debt.
- factory/docs/story.md: "The words of the report are not read by the program". P21 also disagrees with forge/FACTORY.md section 3, gate table, row 6.
- Replace the sentence, up to "A regression not recorded", with:

> A missing item does not refuse the REPORT: no code reads the report's words, its author answers for that section. The gate of the report step checks the form of the answer, that a verdict stands, the place of each result, and that the bugs agree with the record; what is missing there is handed back once, and what is still missing goes on as a debt named under the answer; the verdict is not held by it.

**F2. P17 and P21 lack the tail, does not block; same edit.** The page's own rule (How this page is read): a reworded line names the owner's words at its end, and a line with no tail has the old Russian text as its original. Both changed in meaning, so in doubt the old text would win. Add at the end:
- P17: `(reworded by the owner's word W-1035EIN of 01.01.2027; for this line it decides, not the old carrier)`
- P21: `(reworded by the owner's words W-1035EIN of 01.01.2027 and W-781IMT of 24.12.2026; for this line they decide, not the old carrier)`

W-1035EIN stands only in the main checkout's uncommitted owner-words.yaml (0 hits on origin/main); it must land with or before this.

**F3. BOOT.md provision 4, does not block.** "Gates ...: what is missing is handed back once or twice" reads as a gate returning twice. A gate returns once (`sendBack`, next.go: "the gate's one return"); the two are the check's (`returns: 2`, `returnLeft` in back.go). forge/FACTORY.md sections 1 (point 3), 3 and 5 keep them apart. Replace "what is missing is handed back once or twice" with (+6 bytes; rules_coordinator 63185 of 63187):

> a gate hands back gaps once, the check up to twice

**F4. forge/FACTORY.md section 3, table row 2, does not block; outside this node's owns, for the Lead.** «решает, что проверять, на каком уровне и кому» disagrees with P17 and the owner's word (9), "уровень предлагает планировщик". Replace the cell's text with:

> Планировщик сверяет изменение в коде с требованиями, решает, что проверять и кому: автотестом, руками агента или вами, и предлагает уровень

## Each changed sentence

BOOT.md
- Provision 1: true.
- Provision 3: true.
- Provision 4: both numbers true, attached to the wrong subject (F3). The remainder as a debt: true for a story (`gate`, run.go).
- Provision 5: true (`story_plan_check`, `checkers`).
- Provision 9: true (`flows: ["story"]`, row `free_onboard`); the other four are marked "to come".
- Heading, steps line: true.
- Stops line: true and complete against FACTORY.md section 4. `stop` stands on story_sources and story_plan_check; the questions asked after the check, before a return, fall under "a question work waits for"; the ceilings are time at work and steps handed out. A dead end is the free plan's only.

PRINCIPLES.md
- P17, tester decides HOW; planner proposes level and tests: true (`planned_tests`).
- P17, exit of the testing step: true (`askLinks`: a test or a reason; by-hand checks are exempt).
- P17, "their choice": true.
- P21, four outcomes: true (`verdictWords`).
- P21, missing item: false (F1).
- P21, regression not in the check plan: name only.
- P21, the fourth outcome: agrees with report.md, "not decided".
- P23: true; names only.
- P26: role names fit the one tester. A reader cannot tell that the recorder sentence is a goal: present tense, no mark (no finding, by the dispatch).
- P28: no contradiction with P17: the planner decides autotest or by hand (`mode`), not the level; the tester decides how.
- P33: names only.

## Seam and class notes

- class completeness: gate/check numbers, statements on what code checks (P17, P21, P23), old names, the same claims in FACTORY.md sections 1, 3 to 6, 11; leftover F4, executor the Lead.
- Old names (S1 to S6, automator, strategist, analyst): none in either file (6 lines on origin/main).
- Duplication, code quality, tests: n/a, a text.
- For the Lead: W-1035EIN's `open` says the fourth outcome waits for her word after the answer, and both files land after her yes to the final lines.
- replacement texts: F1, F2, F3, F4 re-read; not re-read: none
- probe: none -- docs only

## Trail

- Read: the whole diff; BOOT.md, FACTORY.md, free-stages.yaml, report.md, story.md, story_gate.go, back.go whole; parts of gates.go, next.go, run.go, stop.go, ask.go, ceiling.go, free-request.md and the story briefs of assignments.yaml; the sweep list, B and C; both owner words.
- `python -B forge/tools/size_ratchet.py`: exit 0; boot_page 6072 of 6104, rules_coordinator 63179 of 63187.
