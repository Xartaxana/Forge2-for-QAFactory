# forge/rule-origins.md -- where the rules of the start files come from

This file holds what only tools read and a person asks for: the origin ids and the pointer-only cases of `CLAUDE.md`, `forge/TESTING.md`, `forge/CLOUD.md`, `forge/siblings.md`, `forge/calibration.md`,
`forge/COORDINATOR.md`, `forge/PRINCIPLES.md` and `.claude/agents/*.md`, and of the skills `.claude/skills/*/SKILL.md`. Readers: `forge/tools/rule_cuts.py` and `forge/tools/carry.py` (the ids),
`forge/tools/words.py` and `forge/tools/refs.py` (the notes); no role reads it at a start. Form: one `## <file>::<heading>` per
section of a rule file, in file order, holding that section's `carry:` and `rows:` lines verbatim, then one line `- "<first
words of the rule>" (case: <note>)` per note moved from it. A new pointer of a rule goes here, under its section's heading. The
text here is no rule text for the cut gate. Whoever cuts, moves or rewords the first words of a rule changes its line here in
the same commit; no code checks that. A line that moved to a page of
`forge/project/` keeps its ids and notes here under the heading it left.
A general file of the forge cites no record and leans on no dated word: a rule there says its reason or names a principle, and
the id goes here. A test's `expected from:` quotes the words; a made-up id has one digit or a number no record holds. (tool:
`words.py check` at the forge's home and `forge_build.py build`, for the id; the dated word: discipline, no detector)
In the notes, dev1.jsonl = C:/QAFactory/forge-repo/logs/journal/dev1.jsonl; FH-<n> = rows of
forge/specs/recon/carry/forge-hooks.*.md; fr: = recon forge-rules, fp: = recon forge-process.

## CLAUDE.md::Worker duties

rows: fr:A30, fp:A28, fr:A6, fp:A25, fr:D10, fr:A1, fp:A7, fr:A29, fr:A4, fp:A10
carry: FR-59, FR-66, FR-68, FR-70, FR-71, FR-76, FR-79, FR-84, FR-86, FR-87, FR-89, FR-235, FR-239, FR-242, FR-243, FR-248, FR-249, FR-250, FR-251, FR-252, FR-5, FR-64, FR-73, FR-4, FR-75, FO-1101, FH-2080
- "One verification run after your" (case: owner 24.11.2026, D-0035 (fr:A30); FH-2072, FH-2080; dev1.jsonl:3655; fr:A1, fp:A7)
- "A wait has a cap" (case: fp:A28; plan record 26.11.2026 01:58; W-95)
- "Every release text is English" (case: dev1.jsonl:3257, critic t-1217)
- "Fix the class: a sibling" (case: W-94, fr:A6)
- "One experiment before machinery: when" (case: owner 27.10.2026, fp:A25)
- "Fork, repeated failure, spike: `.claude/skills/evidence/SKILL.md`." (case: W-573WAS)
- "Size caps: designer draft 40,000" (case: W-96, fr:D10)
- "At a cap warning (a" (case: W-46, W-81, B5)
- "Refer to a document by" (case: RELATED_WORK section 8 item 4; B13)
- "Session start prints now, last" (case: FH-1007, FH-4151)
- "For work on the product, read" (case: plan 8)
- "An optional hand-back line `snag" (case: plan record 25.11.2026 22:20; B11)
- "Write only your dispatch's owns" (case: owner 24.11.2026)
- "A task that does not" (case: S9, dev1.jsonl:5031)
- "A writing or parallel dispatch" (case: FR-239, FR-243)
- "Read the repo freely beyond" (case: FR-242)
- "Never invent missing project state" (case: FR-87, FR-89, FR-251)
- "Engineering over perfection: small verifiable" (case: FR-84, FR-86, FR-252)
- "A negative claim from a" (case: B5, FH-3083)
- "Before applying a cited rule" (case: plan 3.11, B3)
- "A claim needs a measurement" (case: FR-66; seeded scout/T9 T9-1 of 02.12.2026; W-347)
- "A claim about a registry" (case: FR-68)
- "A measured number in a" (case: FR-70)
- "A character-level claim (a slash" (case: FR-71)
- "Locally run only the narrow" (case: FR-248)
- "Roll a probe back by" (case: FR-250, FR-75)
- "A hook that "cannot find"" (case: FR-59)
- "In chat with the owner" (case: FR-76)
- "A backslash is written with" (case: t-2133, t-2135, t-2128; t-9823JGZ, t-9834JGZ)
- "A scratch folder in the" (case: t-2133 and t-2132)

## forge/COORDINATOR.md::forge/COORDINATOR.md -- rules of the Lead and the Architect (the forge)

- "Read at every session start" (case: plan S3)
- "For work on the product, follow" (case: plan 8)

## forge/COORDINATOR.md::Acceptance

carry: FR-1019, FR-1093, FR-1096, FR-1101, FR-1102, FR-1042, FR-1131, FO-1121, FO-25, FR-100, FR-1016, FR-1018, FR-1036, FR-1041, FO-17, FS-145, FS-149
rows: fr:A7, fr:B1, fr:B2, fr:A10, fr:A19, fr:B5
- "A negative claim in a" (case: FH-1042, FH-5016)
- "Acceptance -- the witness run" (case: FH-4045, FH-4046; B18)
- "A builder's or designer's hand-back" (case: P12, B6)
- "A cut worker's hand-back is" (case: W-46, W-81; B5)
- "A task with a UI" (case: old rule 1019)
- "Accepting workers happens in a" (case: old rule 1093)
- "A fix round runs in" (case: old rules 1096, 1101, 1102)
- "Acceptance comes only from a" (case: FH-6111, FH-3055)
- "A test that fails only" (case: FH-2093)
- "No tails: work closes" (case: W-370)
- "A scout digest is accepted" (case: dev1.jsonl:252, dev1.jsonl:274)
- "A builder hand-back is accepted" (case: dev1.jsonl:3655; B18)
- "An independent critic review before" (case: dev1.jsonl:5810)
- "A fix to a role's" (case: dev1.jsonl:635, critic t-240, fix P11-1)
- "The Lead's own acceptance is" (case: dev1.jsonl:339; B18)
- "The CI canon on the" (case: B18)

## forge/COORDINATOR.md::Tiers and roles

carry: FR-253, FR-1004, FR-1006, FR-1009, FR-1056, FR-1135, FR-1060, FR-1061, FR-1141, FR-1142, FR-1143, FR-1144, FR-1134, FR-1140, FR-1138, FR-1145, FR-1146, FR-1010, FR-1139
- "Haiku: scout only." (case: D-0002, W-344)
- "Use the active host's bindings." (case: old rule 253; the cloud session's model: L-696CWD, two probes of 27.12.2026)
- "The Lead does decomposition, specs" (case: old rule 1006)
- "Role is not tier: the" (case: old rule 1135)
- "The Architect's start checklist: the" (case: old rule 1009)
- "STAND-IN: a model ranked above" (case: old rule 1056; owner 17.11.2026)
- "Two coordinator roles, one per" (case: FR-1140; W-607LOQ)
- "Rules name functions (scout, builder," (case: W-607LOQ)
- "A refusal, outage or switch" (case: B11)
- "A session's tier is the" (case: B11)

## forge/COORDINATOR.md::Critic gate

carry: FR-1027, FR-1032, FR-1035, FR-2034, FR-2062, FR-1098, FR-1108
- "Unclear bugs go to a" (case: old rule 1027)
- "TWO-LAYER CRITIC ENTRY: the mechanical" (case: old rule 1032)
- "Money and numeric diffs: the" (case: old rule 1035)
- "A code critic is one" (case: old rule 2062, R13-g)
- "After the fix round of" (case: old rule 2034, PROJECT.md of the old forge, new idea step 6)

## forge/COORDINATOR.md::Escalation and delegation

carry: FR-1045, FR-1047, FR-1049, FR-1054, FR-2025, FR-1051, FR-1050, FR-1055, FR-1053
rows: fr:A13
- "Two failed attempts on one" (case: old rule 1047, returned by the owner 26.11.2026; FH-1038; B18)
- "A task that turns out" (case: old rule 1045, returned by the owner 26.11.2026)
- "A second reject at the" (case: C1-5 t-1986 and C1-2 t-1995, 26.11.2026; t-10555LOQ, t-10557LOQ; D-36, D-84IMT)
- "After two rejects with `failure_class:" (case: owner's question 26.11.2026, why a fifth round when the ceiling is 2, W-189; L-52)
- "Questions go up, work goes" (case: W-83; the old forge's architect queue; old rule 1053; fr:A13; B11)
- "When escalating to the Architect" (case: old rule 1054)
- "A new owner decision opens" (case: old rule 2025)
- "When the Lead itself applies" (case: retro 810d6a4b, t-10954SDF and t-10964SDF)
- "A card that reaches the" (case: t-9574; W-373; W-292, D-181EIN)

## forge/COORDINATOR.md::Delegation and roles

carry: FR-1011, FR-1021, FR-1057, FR-2026, FR-1058, FR-1059, FR-1063, FR-1065, FR-1066, FR-1073, FR-1074, FR-1075, FR-2036, FR-2038, FR-1062, FR-1012, FR-1022, FR-1023, FR-1064, FR-1013, FR-1067, FR-1068, FR-1069, FR-1071, FR-2020, FR-2023, FR-2024
rows: fr:A9, fr:B4, fr:B6, fr:A25, fr:A17, fr:A18, fp:A3, fp:A19
- "Large specs -- a writing" (case: owner 17.11.2026, fr:A9)
- "A designer's draft is accepted" (case: W-97, W-96, fr:B4)
- "The Architect takes the owner's" (case: D-0067 of the old forge, fr:B6)
- "An Architect session is the" (case: owner 02.12.2026, W-301)
- "A new idea: ask the" (case: owner 11.11.2026, fr:A25)
- "A spec that changes the" (case: old rule 2026; dev1.jsonl:5424; docs/FINDINGS.md F-2 of the old forge)
- "When the Lead drafts below" (case: old rule 2024)
- "A claim that a delivery" (case: docs/tasks/specs/reviews/t-354-tests-factory-vs-free.md)
- "Recon goes to a scout" (case: old rules 1011, 1013)
- "A journal `dispatch` line that" (case: old rule 2038)
- "The visible dispatch label (`description`)" (case: W-210, old rule 1059, D-0016)
- "Background execution by default (`run_in_background`)" (case: old rules 1057, 1058)
- "SMALL-WORK BATCHING: a small builder-class" (case: old rules 1063, 1065)
- "Launching or collecting a deterministic" (case: old rule 1066)
- "Fix the class: FIRST apply" (case: old rules 1067-1071, 1073, 1074, 1075; dev1.jsonl:1825; owner 17.11.2026)
- "A step that code takes" (case: the old forge's S0; docs/PROJECT_FULL.md of the old forge, section Package change, item 5)

## forge/COORDINATOR.md::Parallel writers

carry: FR-1039, FR-2071, FR-1121
rows: fr:A11
- "Parallel writers own disjoint paths;" (case: W-84; plan 26.11.2026 about 02:24 item 3; W-248, her words of 13.11 and 16.11.2026 as the old forge recorded them, FH-6049's refusing code not carried; plan record 25.11.2026 23:50 point 4; FH-6064; L-118; B14, B2)
- "A cross-deployment queue item exists" (case: old rule 1039)
- "In the same move as" (case: old rule 2071; L-438PKP)
- "Small merges: a card (or" (case: W-471HOU)
- "A session that writes in" (case: plan S10, B14)

## forge/COORDINATOR.md::Owner's words and questions

carry: FR-93, FR-2005, FR-2006, FR-2043, FR-2044, FR-2045, FR-2068, FR-2074, FR-2078, FR-2079, FR-2080, FR-2054, FR-2057, FR-1080, FR-2076
rows: fr:A8, fr:D4
- "Owner away -- the owner said" (case: W-92, B-forge-7; fr:E6; fr:A8; W-791CWD, W-371, W-389, W-251)
- "Owner present or away, a" (case: owner 26.11.2026, 03.12.2026)
- "Every question to the owner" (case: W-82, B9)
- "The Lead writes a discussion's" (case: plan record 25.11.2026 19:20, B3, B11; W-331)
- "A task, idea, bug or" (case: plan record 25.11.2026 22:20; B11)
- "A question an operator or" (case: old rule 1080; B11)
- "Before leaning on "the owner" (case: old rule 2057)
- "No extra documents: a role" (case: W-93, fr:D4)
- "Purely technical decisions are taken" (case: old rule 2074; W-574MQX)
- "The decision log keeps only" (case: owner 06.10 and 11.11.2026, old rule 93)
- "Plan and spec volume is" (case: S2, W-199, W-226, D-57HOU, W-474HOU)
- "Connectors (Gmail, Calendar, Drive, Docs)" (case: old rule 2043)
- "At about 300K of context" (case: old rules 2044, 2045)
- "Usage limits roll back on" (case: owner 16.11.2026, old rule 2068)
- "A path in a markdown" (case: old rules 2078, 2079, 2080)

## forge/COORDINATOR.md::Journal, sessions and retro

carry: FR-1117, FR-1119, FR-1125, FR-1118, FR-1133, FR-1112, FR-1113, FR-1126, FR-1128, FR-1110, FR-1114, FR-1104, FR-1124, FR-1129, FR-2060, FS-165, FS-31
rows: fr:A15, fr:A26, fr:A28, fp:A26, fr:A24
- "What code can do, code" (case: W-99, W-210, fr:A15)
- "Typed facts: the load-bearing facts" (case: old rules 1117, 1119, 1125; B18)
- "Knowledge lives in repo files" (case: owner 30.10.2026, docs/PROJECT_FULL.md of the old forge, section Teamwork, item 10; B-forge-8)
- "A batch closes by finishing" (case: W-98, fr:A26)
- "The next session recovers from" (case: owner 17.11.2026, 24.11.2026, fr:A28, fp:A26)
- "Before `session_end` the Lead runs" (case: W-82, B9)
- "The Lead makes a stage" (case: old rule 1104)
- "A missed event noticed later" (case: old rule 1124)
- "New journal lines are validated" (case: old rule 1129; spec part9 row (a), FH-2102)
- "`ts` is ISO 8601 UTC" (case: old rule 1118, the old forge's form was local time with no zone)
- "A calibration overdue by more" (case: old rule 1133)
- "On a trigger -- the person's" (case: plan record 25.11.2026 19:20)
- "An `old processes:` row marked" (case: FH-5127; plan record 26.11.2026 01:58 section 1; B17)
- "A `hung?:` row is checked" (case: B17 (f); W-211)

## forge/COORDINATOR.md::Measuring runs

carry: FR-2039, FR-2042, FR-2040
rows: fp:A11
- "A measuring run or a" (case: D-40, GQ6 (b): no committed binary between releases)
- "A measuring run does not" (case: owner 02.10.2026, fp:A11; C0-5)
- "The factory is run in" (case: old rules 2039, 2042, B-014, P8)

## forge/COORDINATOR.md::Cost of a mechanism and carry verdicts

carry: FR-1078, FR-1079, FR-1077, FR-1084, FR-1083, FR-1081
rows: fr:A14
- ""A card or commit that" (case: digest K2, old rule 10 = fr:A14)
- "A mechanism also names where" (case: old rule 1078, returned by the owner 26.11.2026; critic t-9191)
- "A mechanism also names what" (case: old rule 1079, returned by the owner 26.11.2026)
- "A commit to a mechanism" (case: old rule 1081)
- "Carry-ledger verdicts: an inventory performer" (case: plan records 26.11.2026 00:26 and 01:58, B15)

## forge/COORDINATOR.md::Package changes

carry: FR-2008, FR-2009, FR-2010, FR-2018, FR-2055, FR-2072, FR-2017, FR-2011, FR-2016
- "A diff in `factory/` passes" (case: old rules 2008, 2009)
- "A builder task that writes" (case: old rules 2010, 2011; W-315)
- "A dispatch writing `factory/` code" (case: W-418JGZ; retro 428b2ba2, one diff counted 72 by its builder and 54 by its critic against an estimate of 45)
- "A factory CHANGELOG, once the" (case: old rule 2055)

## forge/COORDINATOR.md::Release

carry: FR-254
rows: fp:A16
- "The old repository is frozen" (case: owner, "v novyj", old rule 254)
- "A release copy equals the" (case: B-215 of the old plans/BACKLOG.md, 30.09.2026: a critic found that a copy over the release would keep the split-away test_story_run.py, which would time out in its selftest)

## forge/COORDINATOR.md::Dispatch form

carry: FR-21, FR-23, FR-29, FR-32, FR-33, FR-35, FR-40, FR-41, FR-45, FR-46, FR-48, FR-50, FR-236, FR-237, FR-240, FR-241, FR-244, FR-245, FR-246, FR-1025, FR-38, FR-44
rows: fr:A3, fr:A2, fr:A27
- "A dispatch carries header lines" (case: dev1.jsonl:1855, a builder dispatch the old manifest gate refused for a missing `designer:` line; B15, B18)
- "Outside input (a CLI, a" (case: W-85, W-86, fr:A3)
- "A node is written for" (case: W-91, docs/PROJECT_FULL.md of the old forge, section Teamwork, item 11; B-forge-8)
- "Before sending, the dispatcher runs" (case: old rules 32, 33, 240, 244)
- "A scout dispatch carries an" (case: old rules 21, 23, 29)
- "A DoD is inline, and" (case: old rules 35, 245, 246)
- "A writing dispatch's `given` manifest" (case: old rules 41, 45)
- "Over the designer threshold a" (case: old rules 46, 48, 50; factory/RULES.md, Every choice has an otherwise)
- "A spec says which move" (case: old rules 236, 237)
- "A parallel fan-out declares ownership" (case: old rule 241)
- "A worker returning a DoD-less" (case: old rule 40)
- "A dispatch that asks a" (case: old rules 2018, 2072)
- "A builder dispatch on product" (case: t-11169JHC)
- "A spec names its edges:" (case: dev1.jsonl:1120; t-896)
- "A statement for code that" (case: t-10994AQF)

## forge/TESTING.md::Testing rules of the forge

- "Rule text for workers, each" (case: C1-6, amended by B8)
- "Layers. Three, no fourth: stories" (case: the wall of A1)
- "`expected from:` names where the" (case: B3)
- "`cardfacts.judge`" (case: W-933ZSB)
- "`worklist.named_and_left`" (case: t-11225CWD)

## forge/CLOUD.md::forge/CLOUD.md -- a coordinator's start on a cloud host

- "Read by the Lead or" (case: retros 8de61ba2, 810d6a4b, 0d704ee3, bbaf1360, a97e646a)

## forge/CLOUD.md::Before the start

- "For Lead-class work name the" (case: L-696CWD; pull requests 317, 318 and 332; W-995EIN)
- "A cloud session sees only" (case: L-700VTL, L-684YTF)
- "A cloud session whose setting" (case: W-1001EIN)
- "The app refused a cloud" (case: retro 2cf7c849; W-811CWD; W-998EIN)

## forge/CLOUD.md::Role and acceptance

- "The session reads its role" (case: L-696CWD; retro e4563ded, on branch claude/tender-brown-izhd57)

## forge/CLOUD.md::Work list and pull requests

- "A work-list change travels in" (case: retro 0d704ee3)
- "The host may let a" (case: retros 55f0ecdc, bd3b7f8f and 342d3ce6)
- "A push to a pull" (case: retros de1888d4 and dadaf881)
- "GitHub marks a pull request" (case: retro bd3b7f8f, pull requests 280 and 285)
- "The host refused a cloud" (case: retro 342d3ce6)
- "The host's rules forbid a" (case: retro b5dfe9e5)
- "Join a commit and its" (case: retro b5dfe9e5)
- "A builder's branch that adds" (case: retro 342d3ce6, pull request 269)

## forge/siblings.md::Siblings: the symmetry map

carry: FR-103
- "An axis is born only" (case: plan 3.8)
- "1 one road for one" (case: old SIBLING_MAP axis 34, calibration row 42; dev1.jsonl:4721)

## .claude/agents/builder.md::Builder

rows: fr:A20, fp:A9, fr:C3, fp:A8
carry: FR-19, FO-1004, FO-1007, FO-1010, FO-1011, FO-1015, FO-1019, FO-1022, FO-1023, FO-1025, FO-1027, FO-1032, FO-1042, FO-1046, FO-1049, FO-1050, FO-1052, FO-1059, FO-1061, FO-1064, FO-1069, FO-1060, FO-1031, FO-1036, FO-1018, FO-1055, FO-1076, FO-1077, FO-1078, FR-39, FO-1002, FO-1021, FO-1037, FO-1039, FO-1040, FO-1047, FO-1070, FO-1035, FO-1057
- "FIRST, before any edit: the" (case: measure/runs/forge-roles/builder/20261201-2/result.md; W-256, W-258)
- "Tests are few and strong" (case: W-85, W-86, W-87, W-100, fr:A20, fp:A9; P20; t-10970XKW)
- "Before hand-back, for each new" (case: P12 of the old forge's OWNER_PRINCIPLES; plan catalog "test code: duplicate helpers")
- "The first lines of every" (case: RELATED_WORK section 8 item 4; B13)
- "Add one hand-back line per" (case: B15, outside audit point 1: a row proves a decision exists, not that the content survived)
- "A commit that adds a" (case: B16, digest K2, old rule 10)
- "A file that activates itself" (case: dev1.jsonl:4898)
- "A doc-only witness (a key-presence" (case: docs/tasks/specs/reviews/20261113-stage-critics-removed-plan-critic.md, finding F-15)
- "A wait loop with no" (case: old forge docs/RUNBOOK.md 9.8)
- "A new refusal names how" (case: FR-4, FR-57)
- "A builder changing `factory/` writes" (case: W-418JGZ, the per-card signal that replaced the factory_code ceiling)

## .claude/agents/critic.md::Critic

carry: FR-247, FO-5, FO-7, FO-8, FO-10, FO-11, FO-15, FO-23, FO-31, FO-34, FO-35, FO-36, FO-37, FO-38, FO-53, FO-54, FO-56, FO-98, FO-99, FO-107, FO-114, FO-138, FO-139, FO-140, FO-141, FO-142, FO-143, FO-148, FO-149, FO-154, FO-155, FO-156, FO-157, FO-158, FO-159, FO-160, FO-161, FO-162, FO-163, FO-2120, FO-109, FO-121, FO-122, FO-1, FO-55, FO-57, FO-58, FO-119, FO-123, FR-2033
rows: fr:B3, fr:Q5, fr:A22, fr:Q11, fr:Q12, fr:A21, fp:A20, fr:A23, fp:A21, fr:Q1, fr:Q2, fr:Q3, fr:Q4, fr:Q6, fr:Q7, fr:D9, fr:Q9, fr:D7, fp:A18, fr:Q10, fr:Q13, fr:A5
- "A critic writes only its" (case: FH-3021)
- "The verdict is a file" (case: FH-4020, FH-4023, FH-4031; fr:B3)
- "Tests, on every diff gate" (case: W-85, W-86, fr:Q5)
- "A diff re-implementing a reader" (case: W-88, fr:A22)
- "A diff moving a role's" (case: W-89, P27, D-0060, fr:Q11, fr:A23)
- "One road, on a plan" (case: W-90, P31, fr:Q12; W-317)
- "A factory node, on a" (case: W-315, L-114)
- "Duplication and quality: two standing" (case: owner 06.10.2026)
- "Check the builder's `similar:` and" (case: P12, B6)
- "Fit to the spec: every" (case: dev1.jsonl:4669)
- "The builder's decisions on points" (case: dev1.jsonl:3791)
- "Seams: files other nodes own" (case: docs/tasks/specs/reviews/20261113-cl4-1-topic-code-critic.md, a seam note naming the calls the next node must keep)
- "Class-wide completeness: the defect's sibling" (case: dev1.jsonl:401, a sibling in the same artifact; D-0044)
- "A new function over about" (case: dev1.jsonl:2667, a nesting finding)
- "A diff adding or raising" (case: review t-836 at 4d761605d, in the title of the old SIBLING_MAP axis 18: a raise in the diff that adds the site was green in-tree)
- "Architecture: where the project has" (case: D-0055)
- "Plan gate: edges in both" (case: t-896, 11-16.11.2026)
- "The submitter's load-bearing claims are" (case: dev1.jsonl:1848)

## .claude/agents/critic.md::Test review (Q5)

carry: FO-61, FO-84, FO-85, FO-87, FO-89, FO-90, FO-93, FO-95, FO-144, FO-151, FO-152, FO-153, FO-92

## .claude/agents/critic.md::Mechanical layer and probe

carry: FR-1034, FO-62, FO-63, FO-66, FO-68, FO-72, FO-73, FO-76, FO-145, FO-146, FO-147, FO-75, FO-69

## .claude/agents/critic.md::Final message

carry: FO-41, FO-42, FO-43, FO-44, FO-45, FO-46

## .claude/agents/critic.md::Review form and plan gate

carry: FO-49, FO-125, FO-126, FO-129, FO-164, FO-165, FO-166, FO-167, FO-169, FO-124, FO-168, FO-136
- "A replacement text you hand" (case: retros 810d6a4b, 0d704ee3 and 01ef0c08)
- "On a plan gate a" (case: t-11044BVV, 25.12.2026)
- "On a plan gate, and in" (case: retro 01ef0c08)

## .claude/agents/designer.md::Designer

carry: FO-2055, FO-2056, FO-2004, FO-2028

## .claude/agents/designer.md::Draft form

carry: FO-2011, FO-2019, FO-2057, FO-2058, FO-2059, FO-2060, FO-2017, FO-2015, FR-1086
- "`test:` lines stand strongest first" (case: t-10355MQX)
- "The spec names, for every" (case: P13)
- "A draft of a factory" (case: W-315, W-316, W-662LOQ)

## .claude/agents/designer.md::Forks

carry: FO-2021, FO-2022, FO-2061

## .claude/agents/designer.md::Facts

carry: FO-2026, FO-2027, FO-2062, FO-2063
- "An estimate of a node's" (case: retro 01ef0c08)

## .claude/agents/designer.md::Handoff and final message

carry: FO-2030, FO-2031, FO-2032, FO-2034, FO-2035, FO-2036, FO-2038, FO-2064, FR-247
- "The designer writes nothing but" (case: FH-3021)

## .claude/agents/designer.md::One road

carry: FO-2039, FO-2040, FO-2041, FO-2042, FO-2043, FO-2044, FO-2065, FO-2066

## .claude/agents/designer.md::Readers

carry: FO-2046, FO-2047

## .claude/agents/designer.md::Size and fix rounds

carry: FO-2049, FO-2050, FO-2051, FO-2052, FO-2053, FO-2054

## .claude/agents/scout.md::Scout

carry: FR-238, FO-1032, FO-1088, FO-1095, FO-1098, FO-1102, FO-1104, FO-1082, FO-1111, FO-1084, FO-1092, FO-1081

## forge/PRINCIPLES.md::How this file is read

carry: FR-203
- "Before changing a rule that" (case: W-886ZSB)
- "A `P<n>` cited in" (case: plan record S7)

## forge/PRINCIPLES.md::Principles

carry: FR-209, FR-211, FR-218, FR-219, FR-220, FR-221, FR-222, FR-224, FR-226, FR-227, FR-228, FR-229, FR-231, FR-232, FR-263, FR-264, FR-265
- "P1: Code helps an agent" (case: W-431HOU; owner 09.12.2026)
- "P22: When an agent cannot" (case: W-421HOU; owner 09.12.2026)

## .claude/skills/boot-diet/SKILL.md::The order of moves

carry: FS-7, FS-31
- "A breach never authorizes a" (case: B11)

## .claude/skills/boot-diet/SKILL.md::2. Relevance walk

carry: FS-27, FS-28, FS-42

## .claude/skills/boot-diet/SKILL.md::4. Trimmed and full pairs

carry: FS-22, FS-23
- "Confirm every path a trimmed" (case: B13)

## .claude/skills/boot-diet/SKILL.md::6. Report and commit

carry: FS-32

## .claude/skills/boot-diet/SKILL.md::How rules for agents are written

carry: FS-37, FS-38, FS-39, FS-45, FS-48
- "A retelling of a rule" (case: B13)

## .claude/skills/evidence/SKILL.md::evidence: rules for forks, repeated failures and spikes

- "Each rule is used at" (case: pull request 102; the record of where each rule came from: forge/specs/reports/20261214-adaptive-workflow-comparison.md; W-573WAS)

## .claude/skills/evidence/SKILL.md::At an unresolved fork

- "A product preference, a priority" (case: W-576MQX)

## .claude/skills/idea-goal/SKILL.md::idea-goal: the goal document of a new idea (steps 1-4)

- "The deliverable is ONE file," (case: D-157CWD)

## .claude/skills/idea-goal/SKILL.md::Hard rules

- "Facts are pinned, with their" (case: "CLAUDE.md hygiene pt. 6", a numbering that file no longer has)

## .claude/skills/other-vendor/SKILL.md::other-vendor: a planned review by a critic of another vendor

- "A critic of another vendor" (case: L-687VTL; W-842YTF, W-846YTF, W-853YTF)

## .claude/skills/other-vendor/SKILL.md::Budget

- "The reading order and the" (case: W-798CWD)

## .claude/skills/other-vendor/SKILL.md::State

- "`forge/tools/other_vendor.py` launches the session and" (case: t-11115JHC, L-687VTL)

## .claude/skills/product-docs/SKILL.md::product-docs: a product's description, built and kept true

- "A description goes stale with" (case: W-849DJU, W-852DJU, W-856DJU)

## .claude/skills/product-docs/SKILL.md::C. Upkeep: the page changes with the code

- "`changes` counts landings on main" (case: success number 4 of forge/specs/20261226-product-docs-plan.md)

## .claude/skills/product-docs/SKILL.md::D. The sweep after a change of the idea

- "Who. A scout proposes, a" (case: retro dadaf881)

## .claude/skills/session-handoff/SKILL.md::1. Git, every repo the session touched

carry: FS-138, FS-141

## .claude/skills/session-handoff/SKILL.md::2. Journal closed

carry: FS-143

## .claude/skills/session-handoff/SKILL.md::2a. Accepted work is in the committed HEAD

carry: FS-145, FS-146

## .claude/skills/session-handoff/SKILL.md::2b. Critic-trail candidates

carry: FS-149

## .claude/skills/session-handoff/SKILL.md::3. What only this chat knows

- "Every note this session saved" (case: W-995EIN)

## .claude/skills/session-handoff/SKILL.md::4. Size and the boot chain

- "Every file forge/BOOT.md and the" (case: B13)

## .claude/skills/session-handoff/SKILL.md::5. Background processes

carry: FS-158
- "A process tree of this" (case: docs/RUNBOOK.md 9.8 of the old forge)
- "Run `python -B forge/tools/spend_share.py` in" (case: W-1001EIN)

## .claude/skills/session-handoff/SKILL.md::6. Retro

carry: FS-161

## .claude/skills/session-handoff/SKILL.md::7. Outcome and the last act

carry: FS-163, FS-164, FS-165

## .claude/skills/session-retro/SKILL.md::session-retro: what got in the way, written while the reasons are in context

- "Goal: find what hinders the" (case: owner 17.11.2026)

## .claude/skills/session-retro/SKILL.md::2. Reasons and answers

- "The ending only links. A" (case: L-106; owner 02.12.2026)

## .claude/skills/session-retro/SKILL.md::3. One file

carry: FS-188
- "One file per session, no" (case: P18)

## .claude/skills/session-retro/SKILL.md::4. Say it in chat

carry: FS-191, FS-193

## .claude/skills/session-retro/SKILL.md::5. Nothing is fixed from the entry

carry: FS-194, FS-195

## .claude/skills/session-retro/SKILL.md::6. Commit

carry: FS-196

## .claude/skills/session-retro/SKILL.md::Weekly reduction

carry: FS-204, FS-205, FS-206

## forge/calibration.md::Calibration carry list

carry: FS-48, FS-204
- "2" (case: old check 2)
- "3" (case: old check 3; L-460WAS, L-463WAS; W-373)
- "4" (case: old check 4; FR-1060)
- "5" (case: old check 5; FR-1146)
- "6" (case: old check 6)
- "8" (case: old check 8; FR-1084)
- "13" (case: dev1.jsonl:804)
- "18" (case: old check 18(e); FR-5)
- "24" (case: dev1.jsonl:893)
- "33" (case: old check 33(h); FG7-51)
- "34" (case: old check 34; FR-38)
- "40" (case: dev1.jsonl:179)
- "42" (case: dev1.jsonl:4721)
- "50" (case: dev1.jsonl:1948)
- "51" (case: dev1.jsonl:5754)
- "B1" (case: W-102)
- "B9" (case: plan record 25.11.2026 21:22; owner 25.11.2026)
- "R1" (case: plan record 26.11 ~18:20; S11-7; W-187, W-746IMT)
- "R2" (case: draft t-2037 Q6; S11-7; W-746IMT)
- "K1" (case: theme H1)
- "K2" (case: theme H18; L-95 item 3)
- "K3" (case: theme H20)
- "K4" (case: theme H26)
- "K5" (case: theme H40)
- "K6" (case: old critic_snapshot.py)
- "K8" (case: old fix_round_count.py)
- "K10" (case: old calibration_counts.py; L-95 item 2)
- "K11" (case: old digest_form.py)
- "K12" (case: old canon_clock.py)
- "K13" (case: old wave.py)
- "K15" (case: walk t-9681 item 3, manual review pre-start check 1)
- "K17" (case: t-10313WAS, t-10314WAS, t-10316WAS; W-573WAS, owner 15.12.2026)
- "K20" (case: W-715VHO; owner 23.12.2026)
- "K21" (case: L-76; W-277, owner 23.12.2026)
- "K22" (case: W-853YTF)
- "K24" (case: forge/specs/recon/20261226-product-docs-recon.md F2; forge/specs/recon/20261227-docs-first-pass-notes.md; its numbers and its phase 4: forge/specs/20261226-product-docs-plan.md)
- "K26" (case: W-880CWD; owner 27.12.2026)
- "K27" (case: L-709CWD; ruling of the Architect 28.12.2026)
- "K28" (case: W-998EIN; W-997EIN)
- "PR1" (case: W-574MQX, W-575MQX, W-576MQX, W-579MQX)

## Tools

- .github/workflows/ci.yml::head comment: L-443PGG, W-681LOQ, L-661XHI

- forge/tools/chat_gateway.py::KEY_OK: W-357
- forge/tests/test_chat_gateway.py::KEY: W-357
- forge/tools/calibration.py::priority: D-48HOU
- forge/mechanisms.json::forge/tools/chat_gateway.py: W-355
- forge/tools/codex_arm.py::EMPTY_ONLY: W-822CWD
- forge/tools/codex_arm.py::paused: W-822CWD
- forge/tools/codex_arm.py::keep_marks: D-100CWD
- forge/mechanisms.json::forge/tools/tree_tools.py: t-11033JHC
- forge/mechanisms.json::forge/tools/codex_arm.py: t-11038JHC, W-365, W-784CWD
- forge/hooks/budget.py::shape_of: FH-5128
- forge/hooks/budget.py::inner_of: FH-5131
- forge/tools/archive.py: W-265, W-272
- forge/tools/memory.py: W-265, W-290, W-713VHO, W-715VHO
- forge/tools/refs.py: D-6, W-390
- forge/tools/rule_cuts.py: D-5, D-15
- forge/tools/words.py: D-46HOU, W-101, W-390
- forge/tools/size_ratchet.py: W-226, the owner's word of 02.12.2026
- forge/tools/ci.py and forge/hooks/git/pre-push: the owner's word of 01.12.2026
- forge/hooks/budget.py: W-211, W-364
- forge/hooks/foreign_write.py: D-31, W-253
- forge/batteries.json: W-85, W-86
- forge/tools/band.py: D-7
- forge/tools/dispatch.py: D-4, W-779IMT, W-780IMT, the owner's word of 01.12.2026
- forge/tools/journal.py: D-1, D-4, D-10, W-390, the owner's word of 26.11.2026
- forge/tools/worklist.py: D-1, D-5, D-10, D-43, D-46HOU, D-48HOU, W-469HOU, W-470HOU, W-475JGZ, W-476JGZ, W-477JGZ, W-478JGZ, W-554PKP, W-574MQX, W-575MQX, W-576MQX, W-724IMT, W-727IMT, W-735IMT
- forge/hooks/session_start.py: D-43, W-554PKP, W-650MQX, the owner's word of 27.11.2026 and of 08.12
- forge/hooks/dispatch_line.py: D-4, W-210
- forge/board/board.js: W-718IMT, W-719IMT, W-726IMT, W-735IMT, W-747IMT
- forge/board/digest.py: W-745IQC
- forge/board/serve.py: W-390, W-726IMT
- forge/mechanisms.json::forge/mechanisms.json: W-285
- forge/mechanisms.json::ci:size: W-285
- forge/mechanisms.json::ci:worklist: W-574MQX
- forge/mechanisms.json::forge/hooks/dispatch_line.py: W-210
- forge/mechanisms.json::forge/hooks/session_start.py: D-43
- forge/mechanisms.json::forge/remote.json: W-196
- forge/mechanisms.json::forge/tools/dispatch.py: W-779IMT, W-780IMT
- forge/mechanisms.json::forge/tools/trail.py: W-551PKP, W-553PKP, FO-1121
- forge/mechanisms.json::forge/tools/retro.py: the owner's word of 25.11.2026
- forge/mechanisms.json::forge/tools/size_ratchet.py: W-285
- forge/mechanisms.json::forge/tools/memory.py: W-290, W-713VHO, W-715VHO
- forge/mechanisms.json::forge/tools/archive.py: W-265, W-272, W-277, the owner's word of 23.12.2026
- forge/mechanisms.json::forge/tools/words.py: D-43, D-46HOU, W-390
- forge/mechanisms.json::forge/tools/worklist.py: D-43, D-46HOU, D-48HOU, W-573WAS, W-574MQX, W-575MQX, W-576MQX, W-577MQX, W-579MQX, W-724IMT, W-880CWD, the owner's word of 27.12.2026
- forge/mechanisms.json::settings:dispatch_line.py: W-210
- forge/mechanisms.json::forge/tools/product_docs.py: W-849DJU, W-852DJU, W-856DJU
- forge/mechanisms.json::ci:product-docs: W-849DJU
- forge/mechanisms.json::.claude/skills/product-docs/SKILL.md: W-849DJU, W-852DJU, W-856DJU
