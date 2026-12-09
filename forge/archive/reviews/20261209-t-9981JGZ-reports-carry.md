# Scout t-9981JGZ: readers of forge/specs/reports and forge/specs/recon/carry (final message, verbatim)

Lead's check 09.12.2026: the two archive-candidates have no live reader (grep outside archive and logs: the spec part4 and part4b source lines and the SOURCES row for ideas-audit only, no hit for myphly-coverage); both moved to forge/archive/reports, the two source lines rewritten. The carry ledgers stay (forge/tools/carry.py::DIR). Since the scout ran, this digest itself moved to forge/archive/reviews in the same move (rule of L-218HOU).

---

L-217HOU scout (t-9981JGZ), read-only, no edits. Table covers all 40 files. Folders: R = /home/user/Forge2-for-QAFactory/forge/specs/reports/, C = /home/user/Forge2-for-QAFactory/forge/specs/recon/carry/. Status: live = a tool or rule reads it; pending = an open record (worklist state open/in_work, plan.json state planned/specified) names it; history = only done records, journal, archive or owner-words citations.

| file | status | readers | recommendation | what a move breaks |
|---|---|---|---|---|
| R 20261125-forge2-ideas-audit.md | history | spec part4 and part4b source line; SOURCES.md; owner-words word records (ids not read); reviews/20261209-fold3-G4-review.md | archive-candidate | source lines in spec part4/4b and SOURCES.md go stale; no tool path |
| R 20261128-forge-lead-handoff.md | pending | worklist L-4 (open), L-8 (open); spec w211 draft (reading list); plan.json L-3 ref | keep | L-4 and L-8 pointers; w211 draft list |
| R 20261202-vectors-survive-report.md | history | journal a9e39d3d only; cited by memory-index-fix report | zone W-375 (memory, by name; head not read) | no tool path |
| R 20261201-memory-index-fix-report.md | history | journal a9e39d3d only | zone W-375 (memory: head names build_index, recall, embed_index) | no tool path |
| R t-9171-archive-fix-report.md | history | journal a9e39d3d only | zone W-375 (memory: head names archive.py) | no tool path |
| R 20261128-w215-pilot-evidence.json | pending (linked) | link in 20261128-w215-w211-pilots.md | keep with its md | the md link |
| R 20261203-requirements-completeness-legacy.md | pending | worklist L-114 (in_work, proposal 9); spec part10 (P/I numbers); do-koda-fabriki.md; owner-words W-359/W-360 | keep | L-114 pointer, spec part10 |
| R t-9202-set-steps.md | history | journal 4a36c8e4 only | zone W-375 (exam/seeded steps) | no tool path |
| R 20261128-w215-w211-pilots.md | pending (cited by pending report) | 20261128-factory-manual-review.md, craft-roadmap, lead-handoff, w211 draft, pilot-evidence json | keep | links from pending reports |
| R 20261128-factory-craft-roadmap.md | pending | plan.json W215-PILOT (planned); FACTORY.md; reviews/20261209-t-9980JGZ-work-carriers.md | keep | plan ref, FACTORY.md link |
| R 20261127-forge2-preimplementation-audit.md | pending | plan.json refs on O3 (done), C2-8 and A28 (specified) | keep | plan refs |
| R 20261202-memory-ask-report.md | history | journal a9e39d3d only | zone W-375 (memory) | no tool path |
| R 20261202-memory-ask-r5-report.md | history | journal a9e39d3d only | zone W-375 (memory) | no tool path |
| R 20261128-factory-manual-review.md | pending | FACTORY.md (live factory doc, acceptance links); plan.json MAN-3, MAN-11, MAN-18, MAN-21 (planned); do-koda-fabriki.md; spec-walk-light-plan.md | keep | FACTORY.md links, plan refs |
| R 20261208-calibration-1.md | pending | calibration.md (live rule file, B9 reading pointer); worklist L-147 (open), L-148 (open, extends this report) | keep | calibration.md pointer, L-148 |
| R 20261128-legacy-factory-scenarios.md | pending | plan.json MAN rows (planned); owner-words 196-199; spec part10; craft-roadmap; requirements-completeness | keep | plan refs |
| R 20261208-myphly-coverage.md | history | none outside forge/archive (grep); journal 339087cb and snapshot 20261208T190515Z only | archive-candidate | journal/snapshot text only |
| C forge-hooks.1.md | live (state open) | tools/carry.py::DIR listing; CLAUDE.md FH legend; FH-1007 | keep | FH legend resolves to nothing; carry.py check; FH-1007 |
| C forge-hooks.2.md | live (open) | carry.py listing; CLAUDE.md FH-2072, FH-2080 | keep | FH-2072, FH-2080 |
| C forge-hooks.3.md | live (open) | carry.py listing; CLAUDE.md FH-3083; .claude/agents/designer.md FH-3021 | keep | FH-3083, FH-3021 |
| C forge-hooks.4.md | live (open) | carry.py listing; CLAUDE.md FH-4151; .claude/agents/critic.md FH-4020/4023/4031 | keep | FH-4151, FH-4020 and siblings |
| C forge-hooks.5.md | live + pending (open) | carry.py listing; worklist L-8 (open, FH-5115..FH-5131); spec w211 draft | keep | L-8 rows, w211 draft |
| C forge-hooks.6.md | live (open) | carry.py listing only | keep | carry.py check; FH legend |
| C forge-hooks-themes.md | live (open) | tools/carry.py::themes_of (reads DIR/<carrier>-themes.md) | keep | themes_of red "no themes file" |
| C forge-roles.1.md | live (inventoried) | carry.py listing; FO-5..FO-163 ids cited in .claude/agents/critic.md; test_seeded.py label strings (text only) | keep | agent carry ids "in no ledger" |
| C forge-roles.2.md | live (inventoried) | CLAUDE.md carry ids FO-1032, FO-1081..FO-1111 (rows); .claude/agents/scout.md, builder.md | keep | CLAUDE carry line; carry.py check |
| C forge-roles.3.md | live (inventoried) | carry.py listing; FO-2xxx ids in .claude/agents/designer.md; spec exam-set-designer (named) | keep | designer.md carry ids |
| C forge-rules.1.md | live (inventoried) | CLAUDE.md carry FR-59, FR-238 (rows); .claude/agents/scout.md | keep | CLAUDE carry line |
| C forge-rules.2.md | live (inventoried) | FR-1xxx ids cited in .claude/agents (e.g. designer.md FR-1086, critic.md FR-1034) | keep | agent carry ids |
| C forge-rules.3.md | live (inventoried) | FR-2xxx id in .claude/agents/critic.md (FR-2033) | keep | agent carry ids |
| C forge-skills.1.md | live (inventoried) | calibration.md names FS-48, FS-204 (rows here); worklist L-212 (done) | keep | calibration carry list |
| C package-agents.1.md | live (open) | carry.py listing; spec part10 (read only there) | keep | carry.py check |
| C package-agents.2.md | live (open) | carry.py listing | keep | carry.py check |
| C package-agents.3.md | live (open) | carry.py listing | keep | carry.py check |
| C package-agents.4.md | live (open) | carry.py listing | keep | carry.py check |
| C package-agents.5.md | live (open) | carry.py listing | keep | carry.py check |
| C package-agents.6.md | live (open) | carry.py listing | keep | carry.py check |
| C package-agents-themes.md | live (open) | tools/carry.py::themes_of (carrier package-agents) | keep | themes_of |
| C topic-person-questions.md | live (by name) | tools/carry.py::NOT_LEDGERS (comment: D-11 NO MOVE); test_carry.py fixture names | keep | NOT_LEDGERS strings, fixture |
| C topic-person-questions-assessment.md | live (by name) | carry.py::NOT_LEDGERS; plan.json L-14 source (no state field); owner-words W-234, W-236 executed_in | keep | NOT_LEDGERS, plan L-14 source |

Counts: reports 9 keep, 2 archive-candidate, 6 zone W-375 (memory 4, exam/seeded 1 by name, plus the pilot link kept). Carry 23 keep. No carry ledger is archive-candidate: carry.py lists every ledger in DIR, and each inventoried ledger is named by id from a rule file.

Key facts for the move:
- tools/carry.py::DIR = forge/specs/recon/carry; ledgers are every .md except *-themes.md and NOT_LEDGERS (is_ledger). A missing folder raises Cannot ("ledger folder absent"). Moving ledgers breaks carry.py check (rule-file carry ids "in no ledger") and the CI carry row.
- CLAUDE.md legend "FH-<n> = rows of forge/specs/recon/carry/forge-hooks.*.md" resolves by that glob to six sheets. Moving them makes every FH id in CLAUDE.md case lines and the L-8 rows unresolved; the legend then points to nothing. The "fr:" and "fp:" legend keys: fr maps to forge-rules, but no forge-process file exists in C; where fp lives was not resolved.
- No tool opens forge/specs/reports/ (grep over forge/tools, forge/hooks, forge/tests, .claude, forge/*.json, forge/board, measure/tools: no hit). Positive control: the same shape hit carry.py and test_carry.py for the carry path.
- refs.py scans only top-level forge/specs/*.md (HEAD_FILE excludes subfolders); neither folder is scanned.
- test_carry.py builds temp worlds; its only real-path use is the D constant in expected strings (read by grep, not fully).
- forge/specs/SOURCES.md names "forge-rules.md", which is not a file in C (only .1/.2/.3 exist). Stale name, noted.

Trail: Glob forge/specs/reports/* and forge/specs/recon/carry/*. Read forge/tools/carry.py (30-90), forge/worklist.yaml (lines 4-6, 108-149, 212-220; L-217HOU state open, P2), forge/carriers.json, heads of t-9171-archive-fix-report.md, 20261201-memory-index-fix-report.md, t-9202-set-steps.md, 20261128-w215-w211-pilots.md, 20261128-w215-pilot-evidence.json, 20261208-myphly-coverage.md. Grep: carry.py (DIR|glob|listdir|NOT_LEDGERS|themes); forge/tests (recon/carry|specs/reports|forge-hooks); worklist.yaml (specs/reports|recon/carry|stems); each of the 17 report basenames and the carry stems over repo excluding archive, logs, measure (content -o); the code-folder shape over forge/tools, hooks, tests, .claude, *.json, board, measure/tools, factory; state/prefix/carrier heads of C; ledger id checks (FR-59, FR-238, FO-1088, FH-2080 and 13 CLAUDE carry ids) in C; .claude/agents id grep (FO/FR/FS/PA/FH); FS-48|FS-204 in calibration.md and C; myphly in repo (positive control hits archive); refs.py and tools/refs.py for specs|reports|recon|carry; FACTORY, BOOT, COORDINATOR, calibration.md, rule-cuts.json, ci-jobs.json for the stems; dispatch.py, pre-push, session_start.py, seeded.py for carry/ledger/path tokens.

Verification run: none owed (no edits; read-only). No journal.py call, no accept or reject.

Not done:
- Final message is over the 2,000-character worker cap: the dispatch demands a 40-row table, so the table is delivered whole; the cap conflict is the Lead's call.
- Full read of CLAUDE.md, COORDINATOR.md, BOOT.md and test_carry.py: grep only, plus the CLAUDE.md copy in context.
- Which ledger holds each FO/FR id range: inferred from ids measured (FO-29..83 in roles.1 per measure summary, FO-1xxx roles.2, FO-2xxx roles.3); not measured row by row. The conditional "keep" holds on the cited ids.
- .claude/agents carry lines per rule file: the id census was done for the agents dir, not for every rule file in rule-cuts.json.
- Memory classification of vectors-survive and memory-ask reports is by name; their heads were not read.
- L-206JGZ (register closed as complete) not read. Owner-words word ids (lines 40, 132, 196-199, 363-365) not read. Journal contents not read (hits only).
- plan.json states read from grep output, not from a full read.
- measure/ read by name and grep hits only.
