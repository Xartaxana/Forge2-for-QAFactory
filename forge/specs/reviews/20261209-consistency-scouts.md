# Consistency of the factory documentation: ten scouts, 09.12.2026

Asked by the owner (chat with the Architect): are the factory documents consistent with each other and with the light-factory ideas?
Scouts t-9884HOU..t-9893HOU, read-only, over the Lead's branch at 77c8596..d1f6f1e. Yardstick: forge/BOOT.md and forge/specs/20261209-slimming-pass-2-rulings.md.
Rows are the scouts' findings as reported, not re-read by the Architect unless marked `checked`. Certainty is the scout's.
NOT read by any scout: spec parts 6, 7, 9, 10; part 8 only A28-A30; part3b cards C4-4, C4-6..C4-8, C4-10..C4-13, C4-15 (searched only).

Answer in one line: no. The live spec is close after pass 2 (few leftovers); the plan, the overview and the header pointers are not.

## 1. Leftovers of what the rulings removed (class A)
- plan, "1. nine provisions" item 9: the conductor "stays" (capital letter; the Architect's L-201JGZ search missed it: grep -i does not fold Cyrillic). sure
- plan, 1a "who checks what": "the conductor does not check". sure
- plan 1a after rule 10, C3-3 gate-rules row G1.P..G6.P: comparison/night "the launching model answers" vs "stopped, named". likely
- plan 1g item 6, overview "caps" note, factory-design "light harness" para 3: drift signs. sure/likely
- plan item 1 of "1", B3: a big stage is cut into groups with helpers (group split). likely
- plan v1.10 F19: probes of several test functions in one run (shared probe runs). sure
- part3b C4-12 "keys with no topic": A30's warn keys. likely
- part3b C4-3 (`env_missing`, `outward_permission`, `outward_unpermitted`: "no ways owed"), part4-2 A21 ("a refusal names the ways owed"), part5 A24 K3 (`--reason` with no `--tried` refused): the ways-out check. likely
- part5 A24 edges: "the 2nd and 3rd cut rungs are A1's"; A24/A25 edges: "night -> waits for the night-mode card". sure/likely
- part8 A28 (a): `stopped: unsettled after 2 follow-ups` with no dead_end question. likely
- architecture report 2.5: "tries its ways first (A28)"; 3 "common": "no more than twice; then the person decides" never names dead_end. likely
- factory/RULES.md "Refusals and doors": "the orchestrator's", "tells the orchestrator to ask a person". likely
- C3-6 `stops_waived`: any answer row with speaker person counts, vs "free words never become a waiver". likely

## 2. Two statements that disagree (class B)
- second or third break: rulings 1 (b) and the frame 2a say "a third break of one work"; C4-1 THE DEAD END and A29 (a) say a second; D-56HOU and seam S4 rule the second. Frame 2a and the rulings file are stale. sure
- frame 2d "no form is filled by code" vs frame 2a "`dead_end` (filled by code)". sure
- frame 2a dead_end text (debts by plain name, refusal verbatim) vs frame 3 row D3 (stop message cites only ids). likely
- frame 8 "37 cards" vs frame 4 table of 45 rows. sure
- frame: `person_words` finding row of rulings 1 (a) appears nowhere in the frame. sure (omission)
- C2-2 rule (10) "its move is the launcher's" vs frame 2a "FIXES -> it revises in the same launch". likely
- C2-8 spike launches counted via `arm.py` vs frame 2a `launches` writers (run_stage.py, critic.py). likely
- C2-3: "the one root question" is none of the six question forms; K6 `outward_permission` entry vs record section `permissions`. likely/sure
- C3-6 "project differs" vs its own key table: `who_answers`, `doc_language` (person only) and `work_root` (one question vs no question). sure
- C3-2 stop ids (no G2.P) vs C3-3 gate-rules row listing G2.P. likely
- C4-3 DISAGREEMENT ("dead_end in every mode") vs C4-3 Delivers ("comparison|night never asked"). likely
- A2 F71 (a) `knowledge.py set ... --value --source answer:<approve qid>` vs A10 r3 M6 (refused whatever --value). sure
- architecture report: gap 14 "cards do not say" vs C4-8 CASE IDS IN TESTS; "three starts" vs A19's four; onboarding phase 6 vs live step 0; MyPHLY vs TMNAS in one section. sure
- overview "four question forms" vs RULES "one question form" with more kinds; overview "price kept in measure files" vs P18 "money is never written into repository files". likely
- factory-design and the plan: "runs regression on a direct request" vs P24 "never runs it itself". likely
- part4b B1/F82/B13 byte ceilings (4096, 20480, 12288) vs forge/budgets.json (5120, 60416, 45056). sure
- plan: dated records disagreeing with each other (repo push, C1-1 phase, cleanup counts): history, goes with the archive.

## 3. Against the light-factory ideas (class C)
Fixed templates and limits ("no fixed templates or line limits"):
- overview gate table: "a person's document is at most 40 lines", "every mandatory section has a line or 'empty: reason'", templates/ folder. sure/likely
- plan 1v: report "at most five points"; v1.10 F17 a mandatory "agent's assumptions" section. sure/likely
- C2-1 K3 "a missing section -> exit 1" for craft pages; C2-2 (8), (9) three price lines, three worked pairs. sure/likely
- A21 LINE FORM (owner's word W-407JGZ: keep, not a finding to cut). RULES "capped per file" for injected documents. likely
Refusals of a move instead of a check at stage exit:
- C4-3: a question with fewer than two options refused; notice with an option refused; batch over questions_max refused. likely
- frame 2c `when: at ask`. A7 K2, A9: `record.py add` refuses (A4 withdrew the same kind). A25 K5 third rewrite refused. likely
- C4-1 `before: performer` precondition (case author before the performer). likely
Not replaceable by the project ("every form is a default"):
- C4-3, C4-1, C4-2 "project differs": question forms, route order, critic gates "one for all". likely
Extra stops for the person (the five stops):
- plan W-216 and factory-design: a question at a significant scope mismatch; plan 1d: every late requirement confirmed by the person; plan B3: "under half implemented -> a question"; plan 1v manual-pass report she must look at; architecture report onboarding step 4 marked as a wait. likely (each may be read as "critical question": to rule)
- PRINCIPLES P13 "a person's word carries the factory through any gate" vs free words never a pass; P1 "does not stop the factory" vs `stopped`. owner's text: to ask.
- BOOT provision 9 names six routes; the spec has story and onboarding, the rest "phase 6". likely

## 4. Pointers to nothing (class D)
- headers of the frame, part2, part2b, part3, part3b, part4: `docs/tasks/specs/...` (the tree is forge/specs). sure
- `architecture.md` section A forms (frame 1, part4 1); `tools/owns_readers.py` (part4-3, part5); `docs/OWNER_PRINCIPLES.md`, `docs/RELATED_WORK.md` (part4b, 4b-3, 4b-4); "CLAUDE.md rule 11" (part3 tests); card "C8" (C3-2); RULES `(tool: C4-15, factory/tools/paths/)` without "none yet"; plan: CURRENT_CONTEXT.md, SIBLING_MAP.md, agent_budget.py, hooks_carrier.py and line-number references. sure/likely
- BOOT cites plan "1е.1".."1е.5" with a Cyrillic letter in the key.

## 5. Measured consistent
Six stages, five stops, three critic gates (G3, G4, G6) agree across BOOT, overview, part3, part3b; dead_end's three options and the story cap agree in frame 2a, C4-1, RULES, overview; C4-14 is the three-move swap; no conductor text in frame bodies, part2, part2b, part3b, part4*, part5; 14 spot-checks of the architecture report against cards match.
