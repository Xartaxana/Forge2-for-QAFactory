# Recon t-10962CWD: what writing the new craft pages in parallel needs

The scout's final message, verbatim (24.12.2026). Spot check by the acceptor is in the journal's accept line.

DIGEST t-10962CWD (scout, read-only; nothing written; no Bash tool in this role, so no go test run)

Verdict: five parts answered with carriers. Four premises of the plan are stale (see Part 1 and Part 4). No accept or reject written.

PART 1. Existing craft pages, form, enforcing check
- Pages: factory/craft/*.md = 21 files (api-and-contract, check-selection, impact-analysis, regression, test-data, stand, deep-look, exploration, levels, red-analysis, requirements, automate, test-doubles, test-code, test-design, manual-pass, bug, test-case, onboarding, questions-to-person, report). Index factory/data/craft-pages.yaml has 21 rows. Plan says 14: stale. Positive control, same form: `"seeded_set": null` = 21.
- Plan's `"stages": []` claim: 0 matches (the key "stages" does not occur in the index; rows carry read_when, title, statements, critic_criteria, seeded_set).
- Index top level: common (self_check_open, how_checked_head, entry_line, command_text, critic_criteria), actions (27 ids, e.g. first-look, choose-checks, walk-by-hand, break-flow, make-doubles), pages.
- Form: sections Outcome, Craft, How checked (exactly once, generated block), Examples. Enforced in factory/tools/pages_check/run_test.go::renderSection (required names at the `Outcome, Craft, Examples` loop); file name must equal page id + ".md" (run_test.go::validatePages). Text rule internalReference (run_test.go, var internalReference): fails W-/D-/L-/FR-/AR-/FH- ids, C<n>-<n>, `forge/`, refs:/slices:/amend: ids, CLAUDE/BOOT/etc. .md. "ASCII" is not checked anywhere (case-insensitive search for ascii returns nothing in factory/tools/pages_check); the code checks UTF-8 validity (run_test.go::validatePageText area, `utf8.Valid`). Positive control: same search found utf8.Valid.
- Also TestShippedTextsNameFilesThatExist (pages_check_test.go): a page may not name a .yaml file; named factory/data|craft paths must exist.
- Test enforcing the form: factory/tools/pages_check/pages_check_test.go::TestShippedIndex (runs run("../..")). Narrow command: `go -C factory test ./tools/pages_check -run '^TestShippedIndex$'`. Regenerates How checked: add `-args -write-how-checked` (the run_test.go error text names it). NOT RUN: environment check is outside this role's tools -- a tier with Bash is needed.
- Statement ids: refs:A1..A38 and slices:A1..A27 must each have exactly one home (run_test.go::statementIDs, validateCoverage); a new page may take none.

PART 2. Six plan types and W-702NRG / W-721IMT pages
No page file exists for any of the 12 names (Glob factory/craft/*.md, the 21 files above; none named performance, security, accessibility, privacy, localization, compatibility, event-driven, command-line, concurrency, background, migrations, no-environment).
Plan six (card state read from the state field of forge/worklist.yaml):
- performance: no page; card L-388JGZ (key CRAFT-14), state open, milestone after-2.0.0.
- security: no page; card L-593IMT, open.
- accessibility: no page; card L-387JGZ (key CRAFT-13), state open, milestone after-2.0.0.
- privacy: no page; card L-594IMT, open.
- localization: no page; card L-595IMT, open (text: takes the locales of L-387JGZ).
- compatibility: no page; card L-596IMT, open.
Plan record L-409PKP: state open (plan, not a page). L-208JGZ: state dropped (plan's table says open: stale).
W-702NRG six:
- event-driven systems: no page; card L-597IMT, open.
- command-line programs: no page; L-598IMT, open.
- concurrency: no page; L-599IMT, open.
- background processes: no page; L-600IMT, open.
- testing with no environment: no page; L-601IMT, open.
- data migrations: no page; L-602IMT, open; its route is L-386JGZ (key CRAFT-12), state open.
Nearby existing homes (overlap, not new pages): factory/craft/api-and-contract.md (interface compatible/breaking; "Where security testing begins" says attacks are not covered); factory/craft/test-data.md (masking, privacy law); factory/craft/test-design.md (techniques; card L-410PKP state done).

PART 3. Files a new page forces (collision with ten parallel writers)
- factory/craft/<id>.md: new file, own writer, no collision.
- factory/data/craft-pages.yaml: one row in pages[]; any new action in actions[]. ONE FILE, ten writers collide: serialise or one writer.
- How checked block: generated into each page from the index by -write-how-checked; depends on the shared index.
- factory/data/free-stages.yaml: only if a stage names the page (test_page, view_page, page fields; walk_check_test.go checks they exist). Not required by plan. Shared file.
- factory/craft/onboarding.md: topic list (10 topics in the page: about, build, autotest_rules, test_data, test_cases, commands, stands, surfaces, sources, delivery). Only if the one NFR topic is added. Shared with card C4-12.
- factory/data/knowledge-keys.yaml: 4 keys (commands, stand, secret_patterns, areas). A depth-per-type key would be a new row here. Shared, one writer.
- factory/craft/check-selection.md: holds the 'Non-functional wishes' example; plan edits it after pakety D merges. Shared.
- forge/FACTORY.md: section 7 edit per plan. Its stale line 5 says "папки `factory/tools/` нет" (not factory/craft as plan says); factory/tools exists. Shared forge doc.
- Package manifest: none per file. factory/tools/install/tree.go requires START.md and bin/ and copies the tree; positive control: same search for START.md matches.
- Golden: factory/tools/rows/testdata/briefs/golden.json (11 craft mentions); changes only if a brief changes. Fixture.
- Tests counting pages: none hard-code 14 or 21. Only non-empty checks (run_test.go::run index.Pages == 0; factory/tools/free/gates.go len(c.Pages) == 0). Positive control: the same len regex matches these two.
- factory/data/assignments.yaml: no direct page-name reference (grep craft/*.md or craft-pages: none). factory/START.md names craft-pages.yaml actions and read_when (no per-page edit).
- Collect/route: factory/tools/collect/collect.go resolves page ids from the index (no list).

PART 4. Plan beyond page text
- One onboarding question: topic in factory/craft/onboarding.md; ask cap in factory/tools/free/ask.go::questionCap; free-stages row free_onboard has questions_max 10. Plan's "knowledge.py, ask.py, stages.yaml not built" is stale in name: Go exists: factory/tools/knowledge/knowledge.go, factory/tools/free/ask.go, factory/tools/free/onboard.go, factory/data/free-stages.yaml. Glob with positive control found the .go files.
- Depth per type: no code or data exists. No non-functional key in knowledge-keys.yaml; no page; would go in knowledge-keys.yaml plus onboarding.md.
- Live role run (success item 2): story file measure/mybooks/story/LOCAL-1.md (contains "Add to Cart", count 1); truth table measure/mybooks/truth.yaml: 0 non-functional matches (perform|accessib|secur|privacy|locali|compatib|keyboard|contrast; positive control "cart" = 2 in the same file). Stand measure/mybooks/stand/stand.ps1, runs on owner's machine (outside this role's tools). Counted by plan: 0 "accessible/secure/GDPR" claims; 0 false bugs; 0 negative tool verdicts without a positive control; cost up to 20% (estimate, not verified).

PART 5. Owner words (Russian verbatim) and open forks
- W-503PKP (factory, 11.12.2026): "Пункт 28 это аксесабилити тестирование, а не любой проект. Нефункциональные тестирования это должны быть отдельные страницы"
- W-504PKP: "1 да и с совместимостью"; "2 спрашивать на онбординге все типы в одном вопросе, сказать что по каждому возможна разная глубина: быстрый взгляд, проверка в ручную, написание тест кейсов и автотестов"; "Если говорят не знаю или не ответили, то быстрый взгляд"; "3 да и при создании страниц тоже смотри статьи и мировые практики"
- W-505PKP: "когда их строить: до первого кода фабрики или после первой рабочей версии. - после первой рабочей версии. Пока собираем информацию и  подготовим"
- W-702NRG (23.12.2026, state of the word: open false, the six cards exist): "можно добавить в планы туда же где лежит список страниц что мы хотели добавить". Architect's quoted advice: «Новые страницы ремесла «на вырост» (события, миграции, конкурентность): по P32 страницу добавляют по пробелу из строки пути, а не заранее».
- W-721IMT (23.12.2026): "на эти две карточки как я понимаю мы должны написать страницу ремесла, как и на недостающие типы тестирования (нефункциональное, миграция и т.д.) Собери все такие карточки в эпик \"Ремесло\" что бы было видно сколько страниц ещё можно написать"
- Forks open: (a) "first working version" (W-505PKP) is not defined in the records read; the plan's Q1 text still says "Рекомендую (а)" while its top says owner answered "после первой рабочей версии"; all new cards carry milestone after-2.0.0 (set 23.12). (b) W-702NRG: "add to plans" versus P32 "by gap, not ahead": both in the record. (c) "написание тест кейсов и автотестов" is one item in W-504PKP; the plan reads four depths as three, flagged as its own question. (d) Plan Q2 (MyBooks truth rows) and Q3 (load / active scan permission): no owner word found (no match for нагрузк or скан in owner-words; W-495PKP is the truth-table freeze word). (e) Epic "Ремесло" requested in W-721IMT: existence not checked.

Trail
- Read: C:/QAFactory/forge2-repo/forge/specs/20261211-nfr-pages-plan.md; forge/worklist.yaml (lines of L-387JGZ, L-388JGZ, L-386JGZ, L-385JGZ, L-408PKP, L-409PKP, L-410PKP, L-593IMT to L-602IMT); forge/owner-words.yaml (W-502PKP..W-505PKP, W-701NRG..W-703NRG, W-720IMT, W-721IMT); factory/data/craft-pages.yaml; factory/craft/onboarding.md (topics); factory/data/free-stages.yaml; factory/data/knowledge-keys.yaml; factory/tools/pages_check/pages_check_test.go (TestShippedIndex, TestShippedTextsNameFilesThatExist), run_test.go (header, run, statementIDs, internalReference); forge/FACTORY.md (line 5 search); factory/START.md; factory/RULES.md; measure/mybooks/truth.yaml; measure/mybooks/story/LOCAL-1.md.
- Searches: Glob factory/craft/*.md; Glob factory/**/{knowledge.py,ask.py,stages.yaml,knowledge.go,ask.go}; Glob **/{worklist-rows.yaml,stand.ps1,mybooks.yaml,truth.yaml,LOCAL-1.md}; Grep `"file": "factory/craft/` (count 21), `"seeded_set": null` (21), `"stages"` (0), `"stages": \[\]` (0); Grep `Outcome|Examples|ascii|ASCII|utf|UTF` in factory/tools/pages_check; Grep `len(...Pages)` regex in factory/tools; Grep `craft/[a-z-]+\.md|craft-pages` in factory/data/assignments.yaml (0); Grep craft|START.md in factory/tools/install; Grep `\p{Cyrillic}` (positive control forge/worklist.yaml 648; universality.py 0); Grep C1-2 in forge/tools (files: size_ratchet.py, universality.py, ratchets.py; not read, so the Cyrillic check location is not pinned); Grep for owner-word ids and words in forge/owner-words.yaml and forge/worklist.yaml.

Not done
- go test not run (no Bash tool here); the single verification run was not applicable because no file was edited, but the command is given, not executed.
- Not read: body of run_test.go validatePages/checkFile (only signatures and the internalReference line); the C4-12 card text; the L-580NRG record's state; the epic "Ремесло" and factory/worklist-rows.yaml; W-722IMT; the full plan Q1 option texts beyond the quoted ones; the live stand run.
- Cyrillic rule C1-2: code location not pinned (only a comment in factory/tools/collect/collect_test.go found).
