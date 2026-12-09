# Scout t-9978JGZ: status of 22 files at the top of forge/specs (final message, saved by the Lead 09.12.2026)

Accepted by trail: the question is covered (22 rows); spot-check "stops_waived" over the 18 live parts by lines (`cat ... | grep -c`) gives 35, as the digest says; trail line "Read heads (limit 20-30) of all 22" matches the transcript's reads.

Scout digest t-9978JGZ: status and namers for the 22 files under forge/specs/ (listing question, no shell, no edits, so no verification run is owed; refs.py was not run, see Not done).

Edge rule as the dispatch gives it: keep when a live rule file or an open record names the file by path; otherwise archive-candidate; forks are shown as forks with facts only. No live rule file (BOOT, COORDINATOR, CLAUDE.md, FACTORY.md, .claude/**) names any of the 22 (exact-name grep, zero there).

| file | status | namers (outside archive, reviews, logs) | edge result and facts |
|---|---|---|---|
| 20261126-forge2-amended-by-map.md | pending: input of the phase-5 amended-by pass (p2-4-apply brief; plan's amended-by paragraph) | spec-walk-light-plan (plan, in_work L-114); SOURCES.md pinned row | keep. Fork: archive also needs the SOURCES row changed |
| 20261201-c04-collect-draft.md | applied in code: arm.py::collect, seeded.py::collected; status line still "draft for Lead acceptance" | owner-words D-20 (open, path); board plan.json node C0-4 refs (in_work) | keep (open D-20, L-6). Archive after L-6 closes and C0-4 refs are re-pointed |
| 20261201-w211-hung-process-draft.md | pending: L-8 open (builder N0/N1); L-63 open | worklist L-8, L-63 (open, path); owner-words D-27 (open, path); board node L-8; forge/tests/test_hooks.py comment | keep (open L-8, L-63) |
| 20261201-w211-n0-amendment.md | pending: amends section 3 of the row above; forge/hooks/budget.py holds 2 `cmd.exe` lines (not compared to the amendment text) | board plan.json node L-8 only | fork: named only by a board node of open L-8; keep with the row above or archive with it |
| 20261202-factory-security-plan.md | pending: no spec yet (W-343, phase 7a) | worklist L-120 (open, path in history); owner-words W-333 (open, path); board SEC-1..SEC-RUN (planned); spec-walk-light-plan | keep (open L-120, W-333) |
| 20261208-go-followups-brief.md | applied: its output is in draft r2 and part2 C1-8, C1-9 | go-followups-draft only | archive-candidate |
| 20261208-go-followups-cards-draft.md | applied in part2 (C1-8, C1-9 headings; G32 line, `factory_build.py host`, 1 hit) | go-followups-draft; owner-words D-44 (open, path in basis) | keep (open D-44). Fork: D-44 open still lists the last round and apply, while part2 already holds them |
| 20261208-go-followups-draft.md | as the row above; own status revision r2 | owner-words D-44 (open, path); cards draft; brief | keep (open D-44) |
| 20261208-ins1-install-entry-draft.md | applied: part3b::C4-14 heading and body (START.md hits); its DN4 clause applied to part2 C0-4; C4-14 install build open | worklist L-178JGZ (open, path); part3b::C4-14 body | keep (open L-178JGZ) |
| 20261208-onboarding-card-draft.md | applied at b7e6165 (L-169JGZ history; questions_max hits in frame and parts 3, 3b) | part3b, OB-1 amends line "Passages: section 3 of ...onboarding-card-draft.md" (spec part); L-169JGZ names OB-1 by label only | archive-candidate. Archiving leaves that part3b pointer dangling: rewrite it first |
| 20261208-parallel-sessions-ids-draft.md | status line "nothing here is applied". Zero hits in the 18 live parts for WID_RE, DID_RE, session-unique, "N4 The id clause". The token WID_RE is in forge/tools/worklist.py. L-89 done says the ids N1, N2, N4, N5 landed | owner-words W-390 (open, path); owner-words D-43 (open, path); worklist L-89 (done) | keep (open W-390, D-43). Fork: L-89 says done, the W-390 and D-43 open fields do not |
| 20261208-spec-walk-light-plan.md | live: plan v6 | worklist L-114 (in_work, path); owner-words W-374, D-38 (executed_in); the plan names p1a and the amended-by map | keep (in_work L-114) |
| 20261208-spec-walk-p1-seams.md | applied: stops_waived 35 hits and docs_place 26 hits in the 18 parts; D-38 executed_in cites its S1, open empty | owner-words D-38 (closed); p1a, p1b, p1c cite it as brief | archive-candidate |
| 20261208-spec-walk-p1a-result-forms-draft.md | applied: its own line "APPLIED in C3-5, C3-7"; 'project differs:' 8 hits in part3 | spec-walk-light-plan (names it) | archive-candidate |
| 20261208-spec-walk-p1b-knowledge-adoption-draft.md | applied: its own line "applied by ADOPTION (2.1)"; docs_place and stops_waived hits | none outside itself | archive-candidate |
| 20261208-spec-walk-p1c-levels-frame-pages-draft.md | applied: frame has the `^| X7 ` row (X6 control in the same count) | none outside itself | archive-candidate |
| 20261208-spec-walk-p2-4-apply.md | applied: part10::A37 heading; part3b::C4-9, C4-10, C4-11 headings; part2 C1-8, C1-9 | none live (exact name: zero hits outside archive and reviews) | archive-candidate. Its "check_coverage.py drops hard-coded ids" item is not verified (control failed) |
| 20261208-spec-walk-prestart-gaps-part2-draft.md | applied: approved_plan_seq 13 hits in frame, parts 3, 3b, 4 (Q14 part held) | worklist L-155 (open, path); prestart-gaps-seams | keep (open L-155) |
| 20261208-spec-walk-prestart-gaps-seams.md | pending: D-42 open (r3 of part 1 and 1b not written). R7 applied: stated_build 7 hits | owner-words D-42 (open, path in basis) | keep (open D-42) |
| 20261208-unknown-harness-profile-draft.md | applied: part3b::C4-13 heading and body; its own line "Record, not live text" | worklist L-178JGZ (open, names "HP-1 draft at commit 6b4566fad350", label and commit, not path); two pointers in part3b::C4-13 body | keep. Fork: archive needs those two pointers rewritten |
| SOURCES.md | live: read by refs.py::parse_sources; pinned copies table | forge/tests/test_refs.py; README.md; forge/refs.json | keep (live reader) |
| do-koda-fabriki.md | live: README links it as the place for mandatory dependencies; status block dated 4 Dec | README.md only | keep (owner's document, judged by its reader; not archived on a guess) |

Forks for the Lead: (1) W-390 and D-43 open fields vs L-89 done. (2) D-44 open vs C1-8/C1-9 already in part2. (3) three part3b pointers name drafts by path (onboarding, unknown-harness, ins1). (4) amended-by-map's SOURCES pin.

Spot-check suggestion: grep -c "stops_waived" over the 2026112[56] parts should give 35.

Trail:
- Glob forge/specs/*: all 22 present.
- Grep forge/worklist.yaml, the 22 stems without .md, -o: hits on records L-8, L-55, L-63, L-89, L-114, L-120, L-150, L-155, L-178JGZ (L-150's hit is a review name, not the draft). Control: 213 state fields.
- Grep repo, glob !{forge/archive/**,forge/specs/reviews/**,logs/**}, exact names with .md, -o: namers as listed. Control: README.md hits for do-koda and SOURCES.
- Grep forge/archive, same stems: hits exist (control).
- Grep the 18 parts (2026112[56]-forge2-light-factory-spec*.md), count: "project differs:" nonzero; `^| X7 |^| X6 ` 2 (frame); approved_plan_seq 13; stated_build 7; docs_place 26; stops_waived 35; questions_max 6; heading grep ^### (A37|C1-8|C1-9|C4-9|C4-10|C4-11|C4-13|C4-14): listed above; WID_RE|DID_RE|session-unique|N4 The id clause|the landing of a neighbour: 0 (same glob control as above); HP-P24: 0 (not claimed: draft ids are not carried into parts).
- Grep forge/tools and forge/hooks for WID_RE, DID_RE, cmd\.exe: worklist.py and the draft; budget.py 2.
- Grep measure/tools for def collect, add_parser(.collect, "collect": arm.py collect, seeded.py collected.
- Grep forge/board/check_coverage.py for A37|C4-9|C4-10|C4-11: 0; control C1-: 0, so no positive control, not claimed.
- Grep forge/tools/refs.py for exists|isfile|absent|not found|missing: hits (control).
- Read heads (limit 20-30) of all 22; worklist state fields for L-6, L-8, L-55, L-89, L-114, L-120, L-150, L-154, L-155, L-169JGZ, L-170JGZ, L-174JGZ, L-178JGZ; owner-words D-20, D-27, D-38, D-42, D-43, D-44, W-333, W-374, W-390; board plan.json nodes C0-4, L-8; part3b amends lines of OB-1 and C4-13.

Not done:
- No shell: refs.py check and pytest not run; whether refs.py or board checks fail when a pinned copy or board ref moves is not measured (environment check outside this role's tools).
- "applied" rests on phrase hits, not a passage-by-passage Old/New check; the 18 parts were not read whole.
- check_coverage.py item not verified (control failed); HP-P24 zero not claimed.
- Merits of archive vs keep are not judged; the forks are reported as forks.
- Size: the 22-row table and trail exceed CLAUDE.md's 2,000-character final-message cap; I kept the table whole as the handoff asks.
