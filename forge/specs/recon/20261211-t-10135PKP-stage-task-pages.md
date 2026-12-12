# Recon t-10135PKP: what each launch is told (task, goal, pages, when to read)

Scout digest saved verbatim by the Lead (COORDINATOR Acceptance, scout digest). Lead's spot-checks under the digest.

---

DIGEST t-10135PKP (scout, read only; no journal.py run; no writes)

Scope note: the C3-2 table has 7 stage rows (sources, product, plan, tests, reds, report, onboard), not 8. Launch kinds found: performer (per stage row), cases, critic, fix_round, explore (A36 launch row at reds), delivery (report, at G6.P), plus the agent-led path (C4-1 route none). Keys below are card ids and file keys, no line numbers.

CARRIERS (built vs spec)
- factory/data/craft-pages.yaml: 15 rows (requirements, questions-to-person, report, check-selection, test-design, levels, automate, regression, test-code, manual-pass, exploration, deep-look, stand, red-analysis, bug). Row fields: id, file, title, stages (value [] on all 15), statements, critic_criteria, seeded_set (null on all 15). Also not_carried (8 rows: id, reason) and common (rule, manifesto_goal, critic_criteria). No test-case row, no onboarding row, no host-profile row.
- factory/craft/*.md: 15 pages. Glob: test-case.md, onboarding.md, host-profile.md ABSENT. Each page has sections Outcome, Craft, How checked, Examples; "Not generated yet" appears in 15/15 pages (positive control: "craft" matches 17 files in factory/).
- factory/data: only craft-pages.yaml and secret-patterns.yaml. stages.yaml, launches.yaml, knowledge-keys.yaml, person-docs.yaml: ABSENT. No file in factory/ contains craft_ref, launches.yaml or stages.yaml (Grep; positive control matched "craft" elsewhere).

CRAFT SETS PER STAGE (C3-2 table as amended in part3 and A26 in part6, A28 in part8)
- sources: requirements, questions-to-person, test-design. craft_ref: none.
- product: stand, exploration, questions-to-person. craft_ref: bug, red-analysis.
- plan: requirements, check-selection, test-design, levels, automate, regression, questions-to-person, stand.
- tests: test-case (ABSENT), test-design, test-code, manual-pass, exploration, red-analysis, automate, questions-to-person, stand; plus deep-look (A26, not in the C3-2 table cell). craft_ref: bug.
- reds: CONFLICT. C3-2 table: red-analysis, bug, test-design, test-case (ABSENT), questions-to-person, stand, manual-pass. A26 craft-set line: red-analysis, bug, exploration, deep-look. bug kept whole in craft (A28).
- report: report.
- onboard: onboarding (ABSENT; C4-12 names it).
- explore launch row (A26 craft-set line, part6): exploration, deep-look, test-design, red-analysis, questions-to-person, manual-pass.
- cases (case author, tests): the stage's craft set whole (C3-2 two-performers paragraph), so includes absent test-case.
- critic: stage's own craft set (C4-2 "same as the performer, F12"); G3 = plan set, G4 = tests set, G6 = report set.
- fix_round: its stage's performer row (A12 tools row, C4-1).
- delivery: the report stage; craft = report (C4-1 at_stop names the report performer). No explicit statement for the delivery launch.

Q1 TASK, GOAL, WHY, WHAT IS PRINTED (per launch kind)
- performer (each stage): task = the stage row outcome, printed (C3-2 context list; part3 "Start of the actual agent prompt"). Goal header = manifesto_goal + live understanding.goal with row id + stage outcome; with no live goal, the request and the unconfirmed-intent line (C3-2, K15). Why: only the outcome sentence; no separate why field. Example quote (tests): "Deliver the requested tests and observations for the assigned scope, so results and gaps can be checked independently." The automator's split (automate auto checks, walk manual, return defective case to author; C3-2 "Two performers" paragraph) is described in the spec but not in the context.py part list (confirms walk gap 3).
- onboard: task = craft page onboarding (absent) which C4-12 spells out as LOOK, ASK, ANSWER, AGAIN; goal header = manifesto_goal + onboard outcome ("Learn how this project builds, tests and accepts work from the project itself..."); reads none.
- cases (case author, tests): task = C3-2 "Two performers" paragraph (land supplied cases, then write one full case per check of mode auto/manual/person with no live cases row; writes, never runs). Prints: goal header, stage craft set, no group cases block. Its "own assignment" text is not defined anywhere: C3-2 goal paragraph says "For a critic or other scoped launch, use its own assignment"; grep "assignment" in part3..part10 finds no definition. Relaunch block names open returns (C4-1 open).
- critic (C4-2, G3/G4/G6): task = answer each How checked criterion and judge findings; why = craft critic_criteria (common entry + page). Prints: stage craft pages whole, How checked, leaves rows, at G4 the group's checks and approved checklist, assumptions, requirements, case files (path + sha256 check line), travelling findings, document and facts (G3/G6), manual_pass_report (G4). Its "own assignment" text: not defined (same gap).
- fix_round (C4-1 in_critic/fix_round): task = the findings with their sections, verbatim, in the relaunch block (cause, round n of fix_rounds_max, open debts with doors). Goal header: C3-2 says the header is printed "including a fix, resume or fresh launch" (same as performer). Travelling findings named in the block.
- explore (A36): task = write each look as findings kind beyond (outcome matched|asked|not_done) and questions via ask.py, then return. Goal row = the reds performer's findings row about plan:exploration (A26 line; A36 "under the reds performer's goal row"). CONFLICT/GAP: A36's listed reads for the explore context are sources, understanding, requirements, questions, runs, evidence, knowledge stand; findings (the goal row) is not in that list. Its header: "its own assignment" undefined. Caps: 600 s, 100000 context tokens, 30 turns (A1 explore row, A36 Delivers).
- delivery (C4-1 at_stop; C3-7; C3-4): task stated in C4-1 at_stop (one report-performer launch, kind delivery, writes each approved item at its destination under a live publish row, returns exit_check --when exit) and C3-7 (cases uploaded or copied as written, no content written). Prints: the block line "deliver: approved by <qid>, items <ids>, permissions <PRM ids>" (C4-1). No task sentence in the C3-2 context list. Goal header: not stated for this launch. Snapshot via world.py snapshot --group delivery --copies (C3-4).
- agent-led (C4-1 start --route none): brief = request verbatim; record path; craft page index (one line per craft-pages row: its file and title; bug row title names verifying a filed bug's fix); tool command lines (knowledge.py among them); common knowledge line; TRAVEL line; applicable caps and write scope; per stage of the followed route from stages.yaml (outcome, craft page, exit rules and tools, critic page, stop); one plain line ("No standard launch here ... this is less reliable than the standard launch"). Goal: C3-2 says "The agent-led path carries the same brief" (goal header), but C4-1's itemised list names no goal line. Why: the outcome per stage only.

Q2 PAGES WHOLE vs NAMED, AND WHEN
- sources: whole requirements, questions-to-person, test-design. Named: none.
- product: whole stand, exploration, questions-to-person. Named (craft_ref pointers): bug ("read it before your first bugs row or before verifying a filed bug's fix"); red-analysis ("read it before you cut a breach down for a bug draft"). A28: the two pointer lines cost about 210 B (estimate in spec).
- plan: whole as the plan set. Named: none. No plan-did-not-run line (plan is the entry).
- tests: whole as the tests set; named: bug (craft_ref pointer, same wording as product); plan-did-not-run line when plan has no exits row (C3-2 context, AR-10): "pages factory/craft/requirements.md, check-selection.md, levels.md, test-design.md, automate.md -- read them before your first such row" (named, not loaded; the last two are already whole here).
- reds: whole as the reds set (C3-2 table or A26; see conflict); bug whole (A28). Named: the same plan-did-not-run line when plan has no exits row.
- report: whole report; same plan-did-not-run line when plan has no exits row.
- onboard: whole onboarding (absent).
- explore: whole as the explore row set.
- cases/critic/fix_round: as their stage set (cases also gets the bug pointer, since craft_ref is per stage).
- agent-led: NO page whole. Index lines (file + title) for all craft-pages rows plus the per-stage craft page names. No craft_ref pointer is printed by the brief text.

Q3 craft-pages.yaml FIELDS AND READERS (as the spec states them)
- Fields in the file: id, file, title, stages, statements, critic_criteria, seeded_set; not_carried (id, reason); common (rule, manifesto_goal, critic_criteria).
- pages_check.py (C2-1): page <-> row both ways; sections present; each mapped id in exactly one row's statements or not_carried; prints common; writes How checked from gate-rules.yaml (stated as "generated", not yet run: the 15 placeholders).
- context.py (C3-2): hands craft pages whole; prints craft_ref pointer lines; the title is not printed by context.py.
- rows.py W1 (C3-2): each craft id has its page.
- C4-1 agent-led brief: reads file and title for the index.
- carry.py (part6 and part10): advice page ids.
- stages field: C2-1 says "(empty allowed before C3-2)"; no spec sentence names a reader that fills it; the stage-to-page mapping is in stages.yaml craft/craft_ref (not built).
- seeded_set: null on all 15 rows, while A26 says red-analysis has seeded_set red-grouping and deep-look has a seeded run (C2-6, not built).
- common.rule: no context part in the specs names it (C3-2 names manifesto_goal and the critic criteria only). Grep "common ... rule" in part3..part10 finds no context use.

Q4 BYTES (non-empty lines measured by Grep count "."; bytes NOT measured here: Lead to run wc -c factory/craft/*.md per set)
- automate 34, bug 74, check-selection 79, deep-look 46, exploration 26, levels 19, manual-pass 36, questions-to-person 60, red-analysis 88, regression 23, report 44, requirements 107, stand 32, test-code 65, test-design 96; test-case 0, onboarding 0 (absent).
- sources set: 263 lines. product: 118. plan: 450. tests: 483. reds (C3-2 cell): 386 (red-analysis 88, bug 74, test-design 96, questions-to-person 60, stand 32, manual-pass 36). reds (A26 set): 234. explore: 352. report: 44. onboard: 0. delivery (report set): 44.
- Plus pointer lines and named-only lists (not loaded): plan-did-not-run list at tests/reds/report (requirements 107, check-selection 79, levels 19 as named-only at tests; test-design 96 and automate 34 named).
- Not measured: bytes of any set. The prompt.md walk counted lines with "^" (e.g. test-design 130, bug 103); this count is "." (non-empty), so the two counts differ by carrier.

Q5 PLACES A PAGE IS SAID TO BE READ ON NEED (not at start)
- bug: craft_ref pointer at product and tests, "read it before your first bugs row or before verifying a filed bug's fix" (A28; C3-2 context).
- red-analysis: craft_ref pointer at product, "read it before you cut a breach down for a bug draft" (A28).
- requirements, check-selection, levels, test-design, automate: plan-did-not-run line, "read them before your first such row" (C3-2 context; AR-10).
- requirements page itself, when work resumes after a person's answer: "re-read the task and every source ..." (requirements.md). The C3-2 resume line anchors on "re-read the sources" (part3b and part10 cite it); the literal anchor is NOT in requirements.md (grep: no match; the wording differs).
- case files: read at will (AR-8, C3-2).
- agent-led: the index lines are the only page guidance; the agent chooses what to read.
- A28: a performer that drafts reads bug on need (one Read); pointer rather than whole chosen by the Lead (CHOICE in A28).
- Page bodies name other pages in passing without a timing (e.g. deep-look: "the test-design page says what one is"; bug: "on the red-analysis page"). Not a read-timing rule.
- No page or index line states, at the page level, when to read it (the craft-pages.yaml row has no when field).

GAPS AND CONFLICTS (facts only)
1. test-case and onboarding pages absent: tests, reds, cases and onboard cannot be launched with their craft set (C3-2 edge: a stage whose craft set holds a missing page is not launchable; part10 E5).
2. reds craft set differs between C3-2 table and A26 line.
3. C3-2 tests cell omits deep-look; A26 adds it.
4. "own assignment" for critic, cases, explore: undefined in any spec.
5. explore reads exclude findings, while its goal row is a findings row.
6. delivery: no task sentence in the context list; block line only.
7. agent-led: C4-1 list has no goal line; C3-2 says it carries the same brief.
8. craft_ref pointer text vs requirements.md wording (anchor mismatch, above).
9. craft-pages stages column empty; the reader of stage mapping is stages.yaml (not built).
10. seeded_set red-grouping absent from yaml.
11. How checked: placeholder in 15/15 pages (generation by pages_check --write-how-checked is spec, not built).
12. pointer-sets-spec (20261211, "for Lead acceptance"): its NEW craft cells are already present in part3 (product, reds, plan rows) and part6 (A26 line). Acceptance status NOT verified (estimate, not verified).

Trail
- Grep: "craft-pages|craft_ref|plan-did-not-run|C3-2|C4-1|A1" (count, forge/specs); "^#+.*(C3-2|C4-1|...)" (headings); "C3-2" in part3b; "context.py" in part3; "fix_round", "agent-led" (files); "craft-pages\.yaml" (part files); read-timing phrases (part files); "pages_check|page index"; "test-case" (2026112[56] part files); "explore launch row|goal row" in part6; "delivery launch|delivering performer" in part3; "assignment" in part3..part10; "re-read the sources" (spec and craft); "common ... rule"; "Not generated yet" and "^## " in factory/craft; "craft" positive control in factory/; "." line counts in factory/craft; Glob factory/craft, factory/data, **/*.{yaml,...} in factory/data.
- Read: forge/specs/20261125-forge2-light-factory-spec-part3.md (C3-2 table and the context paragraphs, and C3-3 K13..K14 context lines); part3b (C4-1 Launch and move list, C4-2, C4-5 stage_context, C4-12 Delivers); part4 (A1); part4-2 (A10 heading, A12); part4-3 (A36); part6 (A26 craft-set and EXIT lines); part8 (A28 Delivers); 20261211-pointer-sets-spec.md (header and edits p3-1..p3-5, p6-1); factory/data/craft-pages.yaml (full); measure/runs/20261211-l10-tests-stage-prompt/prompt.md (full, as the hand walk to check gaps against); factory/craft/report.md (headings); factory/craft/requirements.md (line 28 match).

Not done
- Bytes per page and per set: not measured (no shell). Lead to run wc -c on the sets listed in Q4.
- Full read of part3 C3-5, C3-6, C3-7 and part4-3 beyond A36; part5, part7, part9 and part10 only by grep. A33, A35 and A37 bodies not read.
- Full read of the 15 craft pages: only line counts, headings and a read-timing grep.
- Acceptance status of 20261211-pointer-sets-spec.md and test-design-page-spec.md: not verified.
- Digest length exceeds the 2,000-character worker cap by design: the DoD asks for completeness per launch kind and per question; the Lead may split it if the cap binds.

---

## Lead's spot-checks (11.12.2026)

- Q1 "own assignment" undefined: confirmed; the phrase occurs only in part3 C3-2 (goal paragraph, K15 key, test row), never defined.
- Q2/gap 2 reds sets: confirmed as an amendment, not a conflict: A26 line in part6 reads "`reds` = red-analysis, bug, exploration (the stage-5 road: F90), deep-look"; it adds exploration and deep-look to the C3-2 cell, so the effective reds set is the union.
- Q4 bytes, measured by the Lead (`os.path.getsize` over the current sets): sources 47432, product 24077, plan 88528, tests 99770 (+ absent test-case), reds 84068 (union, + absent test-case), explore 67512, report 9835, onboard 0 (page absent); questions-to-person 13689.
- Gap 12: the pointer-sets spec is accepted and built (L-412PKP done, ed897f4).
