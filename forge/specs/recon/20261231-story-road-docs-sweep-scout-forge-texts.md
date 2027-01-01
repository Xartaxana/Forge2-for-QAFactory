# Scout digest t-11814HIC (L-768HIC), verbatim

Scout digest, task t-11814HIC, node L-768HIC. Question: which sentences of the given files still describe the OLD story (pairs "Was") or contradict the "Now". Proposed verdicts only; forks are marked as forks. Root: /home/user/Forge2-for-QAFactory. The Now column was taken from the pairs file; I spot-checked it in factory/ (see Trail). No file was edited.

ROWS (file | heading | verbatim quote | pair | proposed verdict | why)

1. /home/user/Forge2-for-QAFactory/forge/BOOT.md | Six stages and where the person stands | "Stages: 1 sources and understanding; 2 product look and smoke;" | P1 | rewrite | Six-stage list is dead; the story has six steps (story_sources, story_plan, story_plan_check, story_test, story_check, story_report); no smoke or red-analysis step.
2. same | Six stages and where the person stands | "The factory stops for the person only at: a critical question;" | P3 | rewrite | Was five stops; Now two stops (after story_sources, after story_plan_check), other person touches are one-answer questions or permissions; no stop on bugs or before an MR.
3. same | The nine provisions, 4 | "nothing passes until the necessary is finished or the person authorizes passage" | P4 | rewrite | Now the gate checks presence and links; leftovers are handed back once, then a debt line and work goes on; a person does not waive a debt.
4. same | The nine provisions, 5 | "three gates of six to start" | P2 | rewrite | Now: a second reader in one pass at the plan (no rounds), a critic only at story_check, nobody reads the report.
5. same | The nine provisions, 1 | "A flow's work goes in stages" | P1 | true today | "stage" is live for a story step and the free request; not the six-stage list.
6. same | The nine provisions, 2 | "the critic judges by that same page" | P2 | true today | a critic still judges at story_check.
7. same | The nine provisions, 3 | "everything passed between stages goes through it" | P6 | true today | record-schema.yaml keeps known sections written by named steps.
8. same | The nine provisions, 7 | "asked once, in plain words, only after the executor tried" | P3 | true today | Now asks are one answer each, and a step question lets the rest go on.
9. same | The nine provisions, 9 | "a route is a list of stages" | P1 | true today | the route word is live (story rows runs_on: story in free-stages.yaml); stages.yaml as the route is dead but not quoted here.
10. same | What we build and why (quoted block) | "В свободном запросе агент сам собирает последовательность действий" | remain (owner's verbatim words) | history, keep | verbatim owner words; kept by the pairs' remain list.
11. same | The yardstick | "success: no false bug and one delivery verdict" | P7 | true today | Now report gives one verdict (four values).
12. same | Decisions and state | "Factory code start conditions are closed" | remain (acceptance set of 27-28 Nov, FACTORY.md section 16) | true today | a record of what was walked by hand.
13. /home/user/Forge2-for-QAFactory/visual/README.md | intro paragraph | "Флоу — закреплённая дорожка из этих кубиков" | P1 (маршрут/флоу) | true today | flow definition; the story stays a route of the free request (`factory free start --flow story`).
14. same | item 5 "Как фабрика закрепляет флоу" | "проверенные маршруты (стори, баг) становятся флоу" | P1 | FORK: true today or rewrite | Now keeps story as a named route (`--flow story`); the pairs say the story "stays on the road of the free request" but do not say whether it is still a fixed flow. Lead to decide.
15. /home/user/Forge2-for-QAFactory/forge/project/PRINCIPLES.md | preface, How this page is read | "a place, a case or a piece of work is also a stage or a gate" | P1 | true today | stage and gate words live.
16. same | Principles, P3 | "Stages are started by the agent; predictable routine is still better given to code." | P1 | true today | English paraphrase (tail names W-859TFE, W-860TFE); stage word live.
17. same | Principles, P13 | "A person's word carries the factory through any gate" | P4 | FORK: rewrite or true today (owner principle; Lead takes it to the owner) | Now P4: a person does not waive a debt at the story exit; P13 says a person's word carries through any gate.
18. same | Principles, P17 | "Code at the S5 exit checks completeness only" | P1, P5 | rewrite | S5 is an old stage id; "the automator" is a Was role (P5 Now: one tester at story_test); craft/test-case.md still uses the word, outside the given files.
19. same | Principles, P20 | "until the answer the expectation stays open" | P3 | true today | question goes to the person, rest goes on.
20. same | Principles, P21 | "Delivery has three outcomes, not two" | P7 | rewrite | Now report has four values: ready, ready after your checks, not ready, not decided (matched in factory/craft/report.md); also "S3 plan" in the clause is the old stage id; key delivery_ready not found in factory/data.
21. same | Principles, P23 | "the S2 register, the S3 plan, the S4 cases, the Then binding in S5" | P1 | rewrite | old stage ids (story_plan, story_test); the principle (completeness by requirements) stays.
22. same | Principles, P24 | "the factory FINDS regression and hands it to the person, but never runs it itself" | P9 | true today (note) | Now: no step runs the whole regression; plan proposes new autotests; "hands it to the person" is not stated by the Now. Lead to confirm.
23. same | Principles, P26 | "For the S6 exploratory charter the Playwright MCP browser is allowed" | P1 | rewrite | S6 is an old stage id; exploration is a separate craft page. The "analyst" who walks suspicious places is not rewritten: factory/docs/story.md names a requirements analyst.
24. same | Principles, P28 | "The strategist (S3) decides for each plan row" | P1 | rewrite | S3 is an old stage id; no "strategist" word in factory/ (count 0); the Now plan step is story_plan.
25. same | Principles, P31 | "the factory's stages describe it" | P1 | true today | live stage word.
26. same | Principles, P33 | "the person decides at gates what only the person knows" | P4 | true today | gates remain (story_gate.go); consistent with the two stops.
27. same | Principles, P34 | "the consequences of each option for the story" | none | true today | generic.
28. /home/user/Forge2-for-QAFactory/forge/project/COORDINATOR.md | Measuring runs | "A measuring run does not stop for the owner" | P3 | FORK: true today or rewrite | a factory measuring run is not the product story; if such a run is a story run, its absence of stops contradicts the Now's two stops. Lead decides. The "pilot story" line in the same section is a forge measuring run: left out.
29. /home/user/Forge2-for-QAFactory/forge/specs/20261211-nfr-pages-plan.md | Что установлено (table) | "knowledge.py, ask.py, stages.yaml не построены" | P1 | true today, with a conflict note | Glob now finds only factory/data/free-stages.yaml for *stages*.yaml, so the 11.12 measurement holds; but pair P1 Was says the route lived in stages.yaml. Lead to reconcile.
30. same | Что меняется | "Суждение остаётся за исполнителем стадии" | P1 | true today | стадия is live for a story step.
31. same | Чего план сознательно не делает | "исполнитель стадии работает как свободный агент" | P1 | true today | live.
32. same | Что затронуто, axis 11 | "группы стадии 4" | P5, P1 | rewrite | Was: groups of stage 4 with two performers; Now: one tester at story_test; two groups at once are intent, not built.
33. same | Чего план сознательно не делает | "Не строит код онбординга и стадий" | P1 | rewrite | dated 11.12 present tense; Now has factory/data/free-stages.yaml and story gate code.
34. same | Решила сама | "стадия плана выбирает проверки по типам и глубинам" and "на первом взгляде (стадия 2) нефункциональных проверок нет" | P1 | rewrite | Now: plan is story_plan; first looks sit inside story_test, not a stage 2.
35. same | Нестыковки и вопросы до дизайна, item 2 | "остаётся только суждение критика" | P2 | true today | a critic judges at story_check.
36. same | Что затронуто, axis 9 | "новых остановок нет" | P3 | true today | "new" stops; the Now's two stops predate this plan.

NONE (search and positive control)
- /home/user/Forge2-for-QAFactory/README.md: none. Count-mode, -i, pattern of 25 stage/route/story terms (стад, stage, шест, six, этап, смоук, маршрут, route, стоп, stop, групп, group, регресс, тест-план, тестировщ, аналитик, автоматиз, параллел, флоу, flow, story, стори): 3 hits, all forge's evidence-skill mention ("Это не стадия и не маршрут"). Control: same pattern on forge/BOOT.md gives 12.
- /home/user/Forge2-for-QAFactory/CLAUDE.md: none. Same pattern: 4 hits, all forge worker rules (dispatch, critic, wait, hook). Control: 12 on BOOT.
- /home/user/Forge2-for-QAFactory/forge/PRINCIPLES.md: none. Same pattern: 1 hit (P22 "stops", forge rule). Control: 12.
- /home/user/Forge2-for-QAFactory/forge/COORDINATOR.md: none. Same pattern: 25 hits, all forge's own critics, card stages, CI gates, calibration: excluded by the brief. Control: 12.
- /home/user/Forge2-for-QAFactory/forge/project/PAGES.md: none. Same pattern: 1 hit ("its six success numbers", product-docs plan). Control: 12.
- /home/user/Forge2-for-QAFactory/forge/project/ROLES.md: none. Same pattern: 3 hits, forge role rules for factory nodes and a VARIETY rule ("when it stops a stage"), generic. Control: 12.
- /home/user/Forge2-for-QAFactory/.claude/agents/architect.md, designer.md, scout.md: none (0 hits). builder.md (3 hits) and critic.md (5 hits): forge roles; critic.md's "story" is the CI canon row, not the product story. Control: 12.
- /home/user/Forge2-for-QAFactory/forge/specs/20261229-board-conditions-spec.md: none. Same pattern: 1 hit (the card's stored `stage`, forge board). Control: 12.

Excluded by the brief (forge's own): critics at forge gates, card stages, CI "story" canon, calibration, dispatch and worker rules, board columns.

Trail
Read whole: the pairs file; README.md; visual/README.md; forge/BOOT.md; forge/PRINCIPLES.md; forge/project/PRINCIPLES.md; forge/COORDINATOR.md; forge/project/COORDINATOR.md; forge/project/PAGES.md; forge/project/ROLES.md; .claude/agents/{architect,designer,builder,critic,scout}.md (via Glob .claude/agents/*); forge/specs/20261211-nfr-pages-plan.md; forge/specs/20261229-board-conditions-spec.md; CLAUDE.md (at entry).
Grep (-i, Unicode): (?i)stor(y|ies)|стори|истори|story over forge/project, .claude/agents, forge/COORDINATOR.md, CLAUDE.md, forge/specs/20261229-board-conditions-spec.md, visual/README.md (control: visual hit line 17); (?i)шест|six|стади|stage|этап|автоматиз|automat|analyst|аналитик|смоук|smoke|регресс|regress|критик|critic|тест-план|test plan|групп|group|стоп|stop|остановк|отказ|обрыв|тупик|dead end over forge/project/PRINCIPLES.md and forge/BOOT.md (control: BOOT hits); the 25-term pattern in count mode over README.md, CLAUDE.md, forge/project/PAGES.md, forge/project/ROLES.md, forge/board, forge/specs/20261229-board-conditions-spec.md, forge/BOOT.md (control 12), forge/PRINCIPLES.md, forge/COORDINATOR.md, forge/project/COORDINATOR.md, .claude/agents; content mode on README.md, CLAUDE.md, forge/project/ROLES.md, forge/project/PAGES.md.
Grep on factory/ (files): story_plan_check|not decided|ready after your checks|parallel_max|fix_rounds_max (18 files); content on factory/data for the same plus delivery_ready (story_plan_check hits found, delivery_ready none); count and content (analyst|automator|strategist|автоматизатор|аналитик|стратег) over factory (hits in craft/exploration.md, craft/test-case.md, data/assignments.yaml, docs/story.md; no strategist); count (tester|тестировщик) over factory/data.
Grep on forge/owner-words.yaml: W-860TFE|W-859TFE|W-431HOU|W-1032EIN|W-521PKP (matched lines only, words not read).
Glob: factory/**/*stages*.yaml (-> factory/data/free-stages.yaml only).
Spot-checked factory/data: record-schema.yaml (story step lists), free-stages.yaml (story_plan_check, runs_on story), knowledge-keys.yaml (stops: after sources and after check plan), assignments.yaml (stage story_plan_check), factory/docs/story.md (requirements analyst, story_sources row).

Not done
- Pictures referenced by visual/README.md (1-9 png) not read; their text may hold story words.
- factory/ taken from the pairs file except the spot checks above; craft-pages.yaml stage ties (NFR claim of 11.12) not re-measured; check-selection and manual-pass pages (named in the NFR plan, no pair word) not read.
- Owner words W-859TFE, W-860TFE, W-431HOU, W-521PKP, W-1032EIN: only their ids were matched in owner-words.yaml; their text was not read. No project principle line quotes owner words in quote marks, so none is classed history, keep on that test.
- Fork on the stages.yaml route: pair P1 Was vs the 11.12 measurement (row 29) left for the Lead.
- BOOT provision 1 claim "the chat's agent hands each brief to a fresh subagent" not verified (no pair).
- BOOT provisions 6 and 8 (onboarding ten questions, code as tools) carry no pair word; left out.
- No edit made; no journal written; no verification run owed.
