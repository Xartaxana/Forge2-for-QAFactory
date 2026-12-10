Scout digest t-10047PKP, saved verbatim by the Lead.

Digest t-10047PKP (scout, read-only). Root for all paths: /home/user/Forge2-for-QAFactory/. Records read by Grep/Read of single JSON lines in forge/worklist.yaml (the file was not read whole). No edits, no journal.py calls.

SUMMARY: All ten ids found. Factory code is not built: factory/ holds only RULES.md and data/secret-patterns.yaml (Glob factory/**). Owed parts split between owner's word (L-46, L-114 in part, L-63 in part), owner's machine (L-63), another record (L-114 "forge memory", L-169JGZ on L-171JGZ), factory code (L-10, L-150, L-154), and nothing (L-193JGZ, L-391JGZ spec apply).

L-8 (hung processes, task, P1, open, milestone precode)
(1) Docs: forge/specs/20261201-w211-hung-process-draft.md (in specs, not archived); forge/specs/20261201-w211-n0-amendment.md; forge/specs/reports/20261128-forge-lead-handoff.md (FH-5115..FH-5131 proposed carry); forge/specs/reports/20261128-w215-w211-pilots.md; forge/specs/recon/carry/forge-hooks.5.md (FH-5115..FH-5131 rows); archived reviews forge/archive/reviews/t-2136-w211-plan.md, t-2136-w211-plan-2.md, t-9117-w211-hung-calls.md, t-9117-w211-hung-calls-r2.md.
(2) Built: forge/hooks/budget.py: hung_lines(), claim() (stamps hung_at, no lock file), kids_of(), shape_of(); codex row "codex/nt" (1 hit). forge/hooks/limits.json: hung_after_s 3600, hung_check_period_s 420. forge/hooks/session_start.py: old-process print (B17 (d), 7200 s, "parent gone" rows), clear_marks of "hung_orphans". forge/hooks/_io.py: CMD_MAX (FH-5131). forge/COORDINATOR.md: duty line on hung? rows (tool B17 (f)). forge/tests/test_hooks.py mentions hung (not run).
(3) Owed (record history 01.12): "design accepted and merged: PR 24 (fe0ca68) ... builder N0/N1 after B14 merges; forks Q1-Q6 at L-46".
(4) Waits: owner's word on Q1-Q6 (L-46) and owner's machine for the Codex row (L-63). Not factory code.

L-10 (verify goal delivery and By agent dashboard, task, open, feature manual, precode)
(1) Docs: the record itself; forge/specs/20261125-forge2-light-factory-spec-part3b.md (C4-6 "Run journal, dashboard (2f)" with the "By agent" group; resume goal-change text is in the same file); forge/specs/reports/20261128-factory-manual-review.md (section "Проверки перед стартом реализации"); forge/archive/20261125-forge2-light-factory-plan.md ("Ручная приёмка до кода включает ...").
(2) Built: none. No factory code exists for a live run.
(3) Owed (record text): "walk the received stage prompt and the supplied-case example by hand; for the live witness check C3-2, including resume after a goal change, and trace per-launch usage and turns in C4-6; repeat on the second harness in phase 9." Record note: "Живая проверка расходов относится к следующему этапу."
(4) Waits: factory code (not built), which waits for the BOOT condition below; second harness in phase 9.

L-114 (fixed things guard, bug-factory, in_work, for owner, precode)
(1) Docs: inventory in forge/archive/recon/20261202-t-9211-fixed-things-frame-c0-c3.md, 20261202-t-9212-fixed-things-c4-a1-a23.md, 20261202-t-9213-fixed-things-a24-a27.md, 20261202-t-9214-fixed-things-a28-a35-rules.md (record names forge/specs/recon/, moved to archive); forge/specs/reports/20261203-requirements-completeness-legacy.md; universality reviews forge/archive/reviews/20261202-p31-universal.md, -r2. Owner words W-305, W-318, W-325, W-352, W-353, W-359, W-360 in forge/owner-words.yaml.
(2) Built: forge/tools/universality.py (C1-2 scanner, names from forge/universality-names.json; header: "Names: every name ... in factory/tools and factory/hooks"). No closed-key-list or test-write guard found in code (factory/ has no tools).
(3) Owed (record text): "A guard is owed." Owner word W-318 (02.12): "the guards are built after the forge memory is built". W-325: the walk of ~60 cards "waits for the forge memory to be built".
(4) Waits: another record ("forge memory", feature memory, whose search archive lives outside git in C:/QAFactory/memory-archive per those records, i.e. owner's machine) plus owner's agreement on forge/FACTORY.md (open per record history 09.12).

L-169JGZ (onboarding card before factory code, task, P1, in_work, for lead)
(1) Docs: forge/archive/20261208-onboarding-card-draft.md; reviews forge/archive/reviews/20261208-onboarding-card-review.md, -rereview.md, -rereview2.md, -rereview3.md; forge/archive/20261208-onboarding-extras-draft.md with its reviews; forge/archive/20261208-unknown-harness-profile-draft.md with forge/archive/reviews/20261208-unknown-harness-profile-rereview3.md. Spec home: forge/specs/20261125-forge2-light-factory-spec-part3b.md (C4-12).
(2) Built: none in code. Record says OB-1 and OB-2 applied to spec at commit b7e6165 (not re-verified).
(3) Owed (record history 09.12): "stays in_work: the owner's manual spec review before code (plan 8); OB-1a is L-171JGZ". Title: "agreed with the owner before code".
(4) Waits: owner (manual spec review), and another record L-171JGZ (OB-1a). Owner word W-404JGZ says HP-1 drafted "before code".

L-391JGZ (stops, build, open, idea, key SF-1)
(1) Docs (archived by name): forge/archive/20261208-stops-free-words-draft.md (titled SF-1, revisions r3, r4 appended); reviews forge/archive/reviews/20261208-stops-free-words-review.md, -rereview.md (t-9795JGZ, blocker), -rereview2.md (t-9799JGZ, blocker M1), -rereview3.md (t-9803JGZ, fit_with_fixes, 0 blocking). Owner words W-395JGZ, W-401JGZ, W-402JGZ, W-405JGZ, W-409JGZ in forge/owner-words.yaml. Scout on it: forge/archive/recon/20261208-t-9815JGZ-scout-st12.md ("SF-1 in work").
(2) Built: no spec apply confirmed. Review forge/archive/reviews/20261209-rewalk2-scenarios-1.md (F1): "Four accepted SF-1 passages never reached the spec": SF2 (G1.5 row), SF6, SF9a, SF11b; their text lives only in the draft. Whether a later round applied them: not verified.
(3) Owed: record text "схема первой остановки по слову владельца и отрицательные ответы на тест-плане (t-9777JGZ)"; owner word W-405JGZ: "the spec writes no road per possible answer of the person"; W-401JGZ: "node SF-1 widened".
(4) Waits: nothing from the owner (words recorded 08.12); owed part is the Lead's apply of the spec passages (spec work, no factory code). Draft r3 note: "GK-1 lands first".

L-150 (one fields_present reading, task, open, for lead)
(1) Docs: critic review forge/archive/reviews/20261208-spec-walk-p2-4-apply-1-review.md (record path forge/specs/reviews/ is moved); spec forge/specs/20261126-forge2-light-factory-spec-part10.md (fields_present row names "node L-150"); forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-3 fields_present).
(2) Built: none (no factory code).
(3) Owed (record text): "Factory code node, outside the spec walk round: code waits for the common architecture (plan 8)."
(4) Waits: factory code, which waits for the BOOT condition (common architecture; owner's word).

L-154 (Go follow-ups, idea, open, for lead)
(1) Docs: forge/archive/reviews/20261208-architect-queue.md (record path moved); forge/archive/20261208-go-followups-draft.md, -brief.md, -cards-draft.md; forge/archive/reviews/20261208-go-followups-review.md, -rereview.md. Owner words W-386..W-389, D-40, D-44 in forge/owner-words.yaml.
(2) Built: forge/budgets.json factory_code row has "ceiling": null (W-389). No Go code in factory/.
(3) Owed (record text): "Seven follow-ups ... waits: the first factory code node." Items: spec frame, build and delivery, Go quality checks, critic line, factory_code ceiling replacement (see L-193JGZ), Codex host profile, pilot node.
(4) Waits: the first factory code node (BOOT condition); W-394JGZ (owner word, 08.12): "architecture section 12 Q3 closed (a): coding starts".

L-46 (question for owner, open, related L-8)
(1) Docs: forge/archive/reviews/t-2136-w211-plan.md, t-2136-w211-plan-2.md; the W-211 draft (L-8).
(2) Built, apparently: hung_after_s 3600 (limits.json), claim() without lock (budget.py, Q6), COORDINATOR hung? duty line, once-per-session orphan print (Q5). Q1 synchronous listing matches hung_lines() (inferred, not checked line by line).
(3) Owed: record text "decided by the Lead, until the owner's word". Question: "Оставить выбранный способ обнаружения зависших вызовов?" (when: decision).
(4) Waits: owner's word (W-211). Not the owner's machine.

L-63 (verify Codex hung detection, idea, open, for lead)
(1) Docs: forge/specs/20261201-w211-hung-process-draft.md (node N4); forge/archive/reviews/t-9117-w211-hung-calls.md, -r2.
(2) Built: codex row in forge/hooks/budget.py (codex/nt, 1 hit). No Codex measurement recorded.
(3) Owed: "Needs the owner to open the Codex session; until then the Codex row is an estimate."
(4) Waits: owner's machine (Codex session opened by the owner).

L-193JGZ (per-card code signal, P2, open, idea)
(1) Docs: owner word W-418JGZ in forge/owner-words.yaml; estimate source forge/archive/20261209-slimming-pass-draft.md, forge/archive/20261209-slimming-pass-2-rulings.md, forge/archive/pass3-drafts/20261209-slimming-pass-3-rulings.md; reviews forge/archive/reviews/20261209-slimming-pass-review.md, -rereview.md.
(2) Built: W-389 part only (forge/budgets.json factory_code ceiling null). Not built: .claude/agents/builder.md has no "nonblank" text (Grep: no match; same tool matched that file on a wider pattern, so the search shape works).
(3) Owed (record text): "Where it lives: builder role file and dispatch form; the factory_code row stays measured, no ceiling (W-389)."
(4) Waits: nothing from the owner; the builder-file text is a forge edit; signal applies to factory builder reports, which need factory code.

BOOT / FACTORY / specs: sentences stating a condition before factory code starts
- forge/BOOT.md, section "Decisions and state": "Factory coding waits for every scenario to pass a manual spec review and for a common architecture to be agreed". Waits: owner (manual review) and architecture agreement.
- forge/specs/20261125-forge2-light-factory-spec.md, phase-0 row ("forge 2 skeleton"): "factory code waits for C1-3, C1-6 and plan 8". Waits: cards C1-3, C1-6 (built status not checked); "plan 8" not resolved to one section; forge/archive/reports/20261208-myphly-coverage.md says "Код фабрики ещё не начат (BOOT, plan 8)", suggesting it means the BOOT condition.
- forge/FACTORY.md, acceptance section: "Пройти сценарий вручную по спекам до кода, затем измерить в C2-8 и повторить перед релизом в C4-7." Waits: manual walk (Lead/owner).
- forge/specs/reports/20261128-factory-manual-review.md (under reports, not top level): "До старта кода для каждой записать вход, ожидаемый результат, свидетельство и открытые пробелы" and "До старта кода вручную проверить ключ сравнения на двух контрольных парах". Waits: manual run.
- Related, not in specs: worklist record L-7 "Factory code waits for the manual scenario review (W-219)"; forge/specs/reviews/20261210-walk-remnants-notes.md: "the 28.11 scenarios pass by hand before code (W-219)".
- Not conditions (listed only): forge/specs/20261209-one-work-tracker-plan.md uses "до кода" as a milestone label; forge/specs/reports/20261128-w215-pilot-evidence.json uses "до кода" inside a quote.

Trail. Greps: worklist.yaml for ids "L-(8|10|114|169JGZ|391JGZ|150|193JGZ|154|46|63)" and "wl-18|wl-24"; "before factory code|factory coding waits|before the factory code start|precode|до кода" over forge, forge/BOOT.md, forge/FACTORY.md, forge/specs; "factory code|code waits|manual spec review|common architecture" in BOOT/FACTORY; "FH-51(15|31)", "W-211|w211|L-8\b"; "t-9777JGZ|SF-1|L-391JGZ"; "t-9778JGZ|t-9785JGZ|L-169JGZ|W-393JGZ|C4-12"; "hung|hung_after|codex/nt|catcher" in forge/hooks; "W-418JGZ|nonblank|factory_code"; "stops-free-words|SF-1"; "by agent|goal or overall scope changes|By agent"; "памят|memory" in worklist; "fields_present". Globs: forge/**/*{9777,stop,onboard,w211,codex,goal,dashboard,architect-queue,go-follow,fixed,fields,...}*, factory/**, .claude/agents/*.md, forge/specs/*.md. Files read: forge/worklist.yaml (single lines for the ten ids and L-7, L-141, L-113, L-171JGZ header), forge/owner-words.yaml (W-211, W-305, W-318, W-325, W-352/353, W-386..389, W-393JGZ..W-409JGZ, W-418JGZ), forge/BOOT.md (lines 44-50), forge/specs/20261208 stops draft header, forge/archive/reviews/20261208-stops-free-words-rereview*.md, forge/archive/reviews/20261209-rewalk2-scenarios-1.md (F1 lines 24-36), forge/specs/reports/20261128-factory-manual-review.md (31-42), forge/archive/reports/20261208-myphly-coverage.md (grep), forge/archive/20261125-forge2-light-factory-plan.md (grep), forge/hooks/budget.py, forge/hooks/limits.json, forge/hooks/session_start.py (grep), forge/budgets.json (grep), forge/tools/universality.py (header), forge/specs/reports/20261128-w215-w211-pilots.md (head), .claude/agents/builder.md (grep).

Not done: (a) spec apply status of OB-1/OB-2 (b7e6165) and of the four SF-1 passages after 09.12 was not verified; (b) whether tests in forge/tests/test_hooks.py pass was not run (no test runs by rule); (c) "plan 8" not resolved to a single section; (d) C1-3 and C1-6 built status not checked; (e) "forge memory" status and its owner-machine location are taken from worklist text, not measured; (f) per-Q check of L-46 against the code was inferred, not verified; (g) the handoff path forge/specs/reports/20261128-forge-lead-handoff.md was used only for its FH-5115..FH-5131 reference, not read whole. Length: this digest exceeds the 2,000-character final-message cap in CLAUDE.md Size caps, because the dispatch DoD requires ten records with four parts each plus the condition list; a cut would drop required records, so I hand it back whole and flag it here.
