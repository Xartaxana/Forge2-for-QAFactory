# Scouts of the old-ideas check, 23.12.2026: fifteen digests, verbatim

The outcome and what the Lead re-checked: [20261223-old-ideas-check.md](20261223-old-ideas-check.md). A verdict here is a scout's, not confirmed unless that file says so.

## t-10873VHO, slice s2a

Scout digest for t-10873VHO, slice s2a-owner-words.md (123 rows). Cut note: the file's second heading says "(38)", but only 7 rows (S2-117 to S2-123) are present. I judged the 123 readable rows and treat the slice as cut at that point.

1. Counts (sum 123)
BUILT 70 | SPEC 3 | DROPPED 6 | PART 25 | NOWHERE 7 | OLD-CODE 6 | NOT-AN-IDEA 6 | UNCHECKED 0

2. PART, NOWHERE, UNCHECKED

PART (25):
- S2-006 (P6 cost rule; "Джев" unexplained): P6 is in forge/PRINCIPLES.md; the word Джев is in no file searched.
- S2-034, S2-065, S2-068 (applied standing decision said aloud; silence keeps it in force; report names a gap only where it changes what is left): forge/PRINCIPLES.md::P5 and factory/RULES.md::Delivery and reporting cover reuse and "standing decision"; missing: the said-aloud rule, the silence rule, the gap-only-where-it-changes rule.
- S2-036 (grounding check before tests; refactor over 30% reported, over 50% stop): factory/RULES.md::Continuity between stages covers the goal check; missing: both thresholds and the refactor rule.
- S2-038 (grounding fork under 50% implemented stops; candidate bug with test; any agent can record a problem): factory/RULES.md::Delivery and reporting covers bug rows and factory_findings; missing: the 50% stop.
- S2-039 (collect gathers everything since last collect, code-driven; user adaptations leave a trail): factory/tools/collect/collect.go "stores authorized free-request paths and words locally"; missing: the since-last-collect window and the adaptation trail.
- S2-045 (project without confirmed stand asked once before tests; one word passes S5 and S6): factory/craft/stand.md Craft lines 7 and 12; factory/craft/onboarding.md line 4 "A topic the project cannot show is asked once"; missing: stand as the ask-once topic and the one word passing S5/S6.
- S2-046 (stand gap: config gap recorded once in an environment record; file or machine fault never recorded): factory/craft/stand.md Craft line 8 "An environment problem is a blocker"; missing: the environment record and the one-time rule.
- S2-049 (per-story test-run budget; cosmetic edit keeps its proof): CLAUDE.md::Worker duties "One verification run after your last edit"; missing: the per-story budget statement and the cosmetic-edit rule.
- S2-051 (ticket freshness is one command with one trigger on skill and driver paths): factory/RULES.md Continuity "cannot establish freshness" and factory/craft/report.md "Stale or missing freshness reads unverified"; missing: the single freshness command.
- S2-075 (tests: not everything can be covered; three layers; a case comes from a defect): forge/TESTING.md §2 "Layers. Three, no fourth"; missing: "a case comes from a defect". Wordings: "comes from a defect", "a defect.{0,20}case".
- S2-076 (test files decided by goal; builder knows the test budget in advance): forge/TESTING.md §3 and §5 (placement by the card's test: line, volume rule); missing: the budget given to the builder in advance.
- S2-080 (new-idea order of nine steps): forge/COORDINATOR.md "A new idea: ask the owner about intent first" and the plan-critic line in Critic gate; missing: the full ordered sequence in one place. .claude/skills/idea-goal/SKILL.md not read.
- S2-092 (comparison-run plans and answer files): factory/RULES.md::Delivery "A comparison run leaves no trace"; missing: answer files, which COORDINATOR.md::Measuring runs marks "not built: C0-2, C0-3".
- S2-093 (collect-skill design forks; fix-round recording): factory/tools/collect/collect.go; COORDINATOR.md::Acceptance "A fix round runs in a FRESH worker"; missing: a collect skill (.claude/skills holds boot-diet, evidence, session-retro, idea-goal, session-handoff).
- S2-095 (external-tools research candidates): COORDINATOR.md::Delegation and roles "A survey of an EXTERNAL repository ... is two-pass"; missing: the candidate list (DMtools, Testing Factory, crapper, mocks). docs/RELATED_WORK.md is not in this repo; forge/specs/20261125-forge2-light-factory-spec-part4b-3.md cites it.
- S2-100 and S2-115 (whether P21 stands given D-0025 voiding the 02.10 and 03.10 words): forge/PRINCIPLES.md::P21 is present; missing: any record of the D-0025 provenance question. Searched forge/owner-words.yaml only.
- S2-102 (builder neither runs nor lists mutations): forge/TESTING.md has no mutant text; .claude/agents/critic.md keeps mutant steps (lines 50, 67); missing: the builder rule.
- S2-107 (what "light factory" and "forge2" mean; which of S0-S9 survive): forge/FACTORY.md §1 "Что это такое" gives the definition; missing: stage survival, not checked.
- S2-109 (pyramid levels beyond API, component, e2e): factory/craft/levels.md "check at the lowest level"; missing: the list of levels for a new factory.
- S2-110 (what a new factory asks first at onboarding): factory/craft/onboarding.md Craft (sources, stand keys, scope); missing: reporter proof once per project (see S2-050).
- S2-111 (evidence rules for an autotest verdict beyond manual cases): factory/craft/report.md::"What counts as proven"; factory/craft/manual-pass.md proof rule; missing: autotest evidence.
- S2-116 (whether P1-P31 are carried unchanged or reopened): forge/PRINCIPLES.md header "the owner's principles P1-P32"; missing: the reopen decision.

NOWHERE (7):
- S2-048 (unreadable test report: code tries every reader, then conductor proposes local adaptation, person asked last). Wordings: "every reader", "unreadable report". Searched CLAUDE.md, forge/*.md, forge/*.yaml, factory/**/*.md, .claude/**. Only unrelated "every reader of a file" lines in builder.md and critic.md. The broad grep was capped at 40 lines, so a rerun is advised.
- S2-050 (reporter proof taken once at onboarding per project, profile and command). Wordings: "reporter", "proof" in onboarding. Searched factory/craft/onboarding.md and factory/**; "proof" hits are only in manual-pass, bug and check-selection.
- S2-052 (S5 runs in 3 parallel windows by default; one window byte-equal to serial). Wordings: "parallel windows", "byte-equal". Positive control: "window" matched factory/craft/onboarding.md:23, which excludes "parallel windows" as an old mechanism fact. Nothing else found.
- S2-055 (factory shows what it copes with and what not; project passport). Wordings: "passport", "паспорт", "copes with", "справляется". Searched forge/owner-words.yaml, forge/worklist.yaml, forge/specs/20261125-forge2-light-factory-spec*.md, forge/FACTORY.md, factory/**. No hit.
- S2-112 (30 and 50 percent thresholds as data for new project types). Wordings: "30 percent", "50 percent", "%" across forge/*.md, owner-words.yaml, worklist.yaml, factory/. Only unrelated hits (flows "30%" in PRINCIPLES P32).
- S2-113 (meaning of «Джев» and «Terra»). Wordings: "Джев", "Terra". Searched forge/ and factory/. "Terra" appears only in the replaced P7 phrase and as a name in owner-words.yaml; no definition.
- S2-114 (Testing Factory review candidates K1-K11; mock ideas). Wordings: "Testing Factory|DMtools|crapper", "K1-K11|mock ideas". Searched forge/*.md; only archive "моки" hits and the spec citation of RELATED_WORK.

3. BUILT, SPEC, DROPPED (compact)

BUILT (70):
- S2-001..005 -> forge/PRINCIPLES.md::P1..P5 ("Code helps a role and never hinders or replaces it"; "An LLM agent is not a read source")
- S2-008 -> factory/RULES.md::Delivery and reporting "A comparison run leaves no trace"
- S2-009..031 -> forge/PRINCIPLES.md::P9..P31, one line each (e.g. P16 "as few e2e cases as possible"; P22 "it stops and asks the person one question"; P29 "A red probe for every check"; P30 "in any language")
- S2-032, S2-035, S2-067 -> factory/RULES.md::Refusals and doors "code puts only closed questions to a person"; "any free answer goes verbatim to the performer"
- S2-033 -> PRINCIPLES::P5 "One recorded decision on a class holds"
- S2-037, S2-054 -> PRINCIPLES::P23 "a task may have no AC at all"
- S2-040 -> factory/RULES.md::Universality across projects, One action one way, Continuity between stages (headings)
- S2-041, S2-053 -> PRINCIPLES::P27 "A role's rule is a tester's experience"; "the person owns intent"
- S2-042 -> PRINCIPLES::P30; factory/RULES.md::Universality "Closed variety lives in data"
- S2-044 -> factory/RULES.md::Delivery "rejected, unverified and approved stay three words"
- S2-047 -> factory/craft/test-code.md line 9 "Forms on this page ... are defaults"
- S2-056 -> PRINCIPLES::P32 "A flow is a fixed path built from those blocks"
- S2-057 -> factory/RULES.md::Universality across projects
- S2-058, S2-122, S2-123 -> CLAUDE.md::Worker duties "Fix the class"; COORDINATOR.md::Delegation and roles "name the class and walk its siblings"
- S2-059 -> PRINCIPLES::P27 "The radius of a change ... is the role's judgement"
- S2-060 -> PRINCIPLES::P26 "watches what happens and adapts"
- S2-062, S2-096 -> PRINCIPLES::P16 "'one behaviour per case' is a unit-level rule" (no critic.md "one scenario" rule found)
- S2-063 -> forge/TESTING.md::4 "expected from:" (spec, rule or owner word, never code output)
- S2-066 -> factory/RULES.md::Delivery "reaches the report under its own owner"
- S2-069 -> PRINCIPLES::P20 "shown how it was BEFORE and how it is NOW"
- S2-070 -> CLAUDE.md "One verification run after your last edit"; COORDINATOR.md::Acceptance "A fix round runs in a FRESH worker"; COORDINATOR.md::Critic gate "one per topic"
- S2-071, S2-090 -> CLAUDE.md "full sets run on CI"; forge/TESTING.md::6 "The whole canon runs within one hour"
- S2-074 -> COORDINATOR.md::Journal "What code can do, code does"
- S2-077 -> owner-words W-86 executed_in .claude/agents/builder.md and critic.md::Critic ("не вернуться к куче мутантов")
- S2-081 -> COORDINATOR.md::Owner's words "Owner away ... no blocking question is asked"
- S2-082 -> COORDINATOR.md::Journal "Knowledge lives in repo files, not in a machine's memory"
- S2-083 -> COORDINATOR.md::Tiers and roles "the Architect is the coordinator session on the Fable-level model"
- S2-084 -> PRINCIPLES::P7 "the yardstick is that same model as a free agent"
- S2-088 -> COORDINATOR.md::Parallel writers "The goal is six writing builders"
- S2-091 -> COORDINATOR.md::Dispatch form (headers checked by dispatch.py)
- S2-097 -> PRINCIPLES::P3 (reworded line)
- S2-098 -> PRINCIPLES::P22 "not allowed is the factory standing still"
- S2-099 -> PRINCIPLES::P21 "Delivery has three outcomes, not two"
- S2-101 -> PRINCIPLES::P29 (per-check probe; the per-story D-0018 rule is absent)
- S2-118 -> COORDINATOR.md::Tiers and roles "the coordinator ROLE is routing, not execution"

SPEC (3):
- S2-064, S2-108 -> owner-words W-19 "cost per agent and story with marathoners, rework after critic" (open: card C4-6 not built). Note: the row says no owner word defines dashboard content; W-19 does. factory/tools/dashboard/ exists as built code.
- S2-078 -> owner-words W-21 "строить, но можно не сразу" (dry story is phase 10, not carded)

DROPPED (6):
- S2-007, S2-072, S2-105 -> forge/PRINCIPLES.md::P7 "replaced 'Sonnet or Terra; Haiku nowhere'" (W-399JGZ). Open record W-344 in owner-words.yaml: the scout is bound to Haiku, an exception still open.
- S2-079, S2-089, S2-103 -> owner-words W-103 "пока я один разработчик... так что не нужна" (piles, batches, file zones dropped)

4. OLD-CODE and NOT-AN-IDEA (ids only)
- OLD-CODE: S2-085, S2-086, S2-087, S2-117, S2-119, S2-120
- NOT-AN-IDEA: S2-061, S2-073, S2-094, S2-104, S2-106, S2-121

5. Trail
- Read: brief.md, s2a-owner-words.md; factory/RULES.md; forge/PRINCIPLES.md; forge/TESTING.md; forge/COORDINATOR.md; factory/craft/stand.md (lines 1-30); forge/FACTORY.md (lines 1-25); forge/owner-words.yaml (lines 1, 6, 18, 19, 79, 95, 96, 349, 395, 396).
- Glob: factory/**, forge/*.md, forge/*.yaml, forge/*.json, .claude/**/*.md, CLAUDE.md.
- Grep (content, -o): "passport|freshness|asleep|one scenario|byte-equal|dry story" (forge and factory md); "mutant" (TESTING.md); section headings in COORDINATOR.md and TESTING.md; "Джев|Terra|Testing Factory|DMtools|crapper|percent|cosmetic|live-run|piles" (forge and factory); "паспорт|мутант|Покрыть|справляется|окон|Haiku|Testing Factory" (owner-words.yaml, worklist.yaml, spec part files); "environment record|asked once|comes from a defect|every reader|unreadable report|cosmetic edit" (forge, factory, .claude, CLAUDE.md); "since the last collect" (collect.go); "window|parallel|reporter|proof|freshness" (onboarding.md).

6. Not done
- Not checked: .claude/skills/idea-goal/SKILL.md (S2-080); factory/tools/dashboard source (S2-064, S2-108); worklist.yaml for D-0025 and D-0065 (S2-100, S2-115, S2-089); the full text of factory/craft/levels.md, report.md and onboarding.md (only grep snippets).
- Truncated greps: the broad searches were capped at 40 to 60 lines, so the NOWHERE verdicts rest on targeted searches; a rerun of S2-048 and S2-050 with a larger cap is advised.
- The slice's second section is cut (7 of 38 rows). The seven present were judged.
- No judgement on whether any idea is good; decisions stay with the owner.

## t-10874VHO, slice s2b

Scout digest: slice s2b-owner-words.md (123 rows, S2-124..S2-246). Paths are under C:/QAFactory/forge2-repo/ and written as repo-relative keys.

1. Counts (sum 123)
BUILT 48 · PART 30 · NOWHERE 1 · DROPPED 5 · OLD-CODE 7 · NOT-AN-IDEA 31 · UNCHECKED 1

2. PART, NOWHERE, UNCHECKED (one line each)
- S2-131 (Q24) NOWHERE. Idea: a doctor/smoke check on Codex. Codex host profile exists (factory/data/hosts/codex.yaml), no doctor in it. Wordings: "codex|doctor" over factory/ (files: codex.yaml, host_adapter/transcript_test.go); "doctor|доктор|install check" over CLAUDE.md, forge/*.md, factory/*.md, factory/craft, .claude, factory/data/*.yaml (0 hits; positive control "worklist|dispatch|critic" on the same glob: 314 hits).
- S2-127 (Q16) PART. Idea: put incoming items in the pile now; take nothing now. Has: intake only through forge/tools/worklist.py (forge/COORDINATOR.md::Owner's words and questions). Missing: a "take nothing now" pause. Wording: "кучк", "ставь", "worklist".
- S2-132 (Q26) PART. Idea: one story path on both hosts. Has: codex.yaml and claude-code.yaml host profiles. Missing: a check that the one path runs on both hosts.
- S2-137 (Q38), S2-138 (Q39) PART. Idea: owner decides which release an item goes to; fix in nearest release. Has: forge/worklist.yaml milestones (L-604IMT "The next release"). Missing: batch/release routing. Wording: "релиз", "release".
- S2-141 (Q44) PART. Idea: fewer test runs (done) and carry speed-up items into the release (not done). Has: CLAUDE.md::Worker duties "One verification run after your last edit". Missing: the carry part.
- S2-170 (T1) PART. Idea: a test must not pin a floating measured constant. Has: factory/craft/test-code.md::Craft (date/time literals, line 37). Missing: measured-count pins. forge/TESTING.md has ceilings only.
- S2-171 (T2) PART. Idea: wall-clock assertions flake under load. Has: test-code.md::Craft "Wait for an observable event, never for time". Missing: timing-threshold rule.
- S2-174 (T5) PART. Idea: fixtures rot after code change. Has: factory/craft/test-doubles.md::Keeping a double honest. Missing: stale-fixture rule.
- S2-175 (T6) PART. Idea: tests hold the joins between stages. Has: factory/craft/api-and-contract.md::Contracts between services. Missing: stage-join tests.
- S2-176 (T7) PART. Idea: node witness too narrow, late defects. Has: forge/PRINCIPLES.md P16, factory/craft/levels.md. Missing: witness breadth rule.
- S2-180 (T11) PART. Idea: a known-red seed names its cause. Has: factory/RULES.md::Delivery and reporting "an unrecognised reason is a defect of the classifier". Missing: seed/known-red naming.
- S2-183 (V3) PART. Idea: probe row or frame reader for JVM/TRX. Has: forge/universality-names.json lists kotlin, java, junit, junit.xml as data. Missing: any probe row or reader. Wording: "junit|trx|jvm|kotlin|calc.kt" over repo excluding logs, archive, specs.
- S2-184 (V4) PART. Idea: CI compiles the package on the minimum Python. Has: forge/ci-jobs.json (tests, lint, clone, crap, size, universality). Missing: a min-version row.
- S2-188 (H3) PART. Idea: restarting an open stage needs a question to the person. Has: factory/RULES.md::Writing factory code (missing route row goes agent-led). Missing: the question rule.
- S2-191 (C1) PART. Idea: boot/start-load budget. Has: forge/budgets.json (boot_page 6104 B, rules_coordinator 63187 B). Missing: stage_start_load (RULES: "tool: none yet: not set").
- S2-192 (C2) PART. Idea: prices known. Has: factory/RULES.md::Measurement and money ("an unknown is never reported as a fact"). Missing: a price source; not searched.
- S2-193 (C3) PART. Idea: wall time capped. Has: CLAUDE.md::Worker duties (wait cap 3600 s). Missing: canon and serial-CI time limit.
- S2-201 (F6) PART. Idea: one fixer for red main; registry errors caught before merge. Has: forge/ci-jobs.json ratchet jobs. Missing: one-fixer rule. Wording: "fixer|починщик|red main|main red" over CLAUDE, COORDINATOR, PRINCIPLES, FACTORY, BOOT, .claude, RULES, START (0 hits).
- S2-207 (M-state) PART. Has: RULES.md::Continuity between stages (freshness on resume). Missing: lock rules.
- S2-211 (M-other) PART. Has: RULES.md::Minimal code, One action, one way. Missing: a length rule.
- S2-214 (M-top2) PART. Has: RULES "A validator writes nothing". Missing: a rule that a gate decides from structure.
- S2-215 (M-top3) PART. Has: CLAUDE.md::Worker duties ("cannot find its script: stop"). Missing: a fail-open rule.
- S2-218 (E-os), S2-221 (E-top) PART. Idea: Windows file replace/rename races, and CRLF. Has: .gitattributes header (no line-ending conversion, measured 21.12.2026). Missing: a rename-race rule. Wording: "race condition|file lock|atomic rename|атомарн" (0 hits in docs).
- S2-219 (E-host) PART. Idea: host CLI and harness gaps (empty transcripts, worktree base, permissions). Has: factory/data/hosts/*.yaml, factory/tools/host_adapter. Missing: rules for those gaps.
- S2-222 (ow-1 "это тоже бут-бюджет") PART. Same as C1.
- S2-229 (ow-8 "Когда-нибудь прогоним") PART. Idea: one-off Lead ranking exam. Has: forge/calibration.md (seeded role exams). Missing: a Lead exam.
- S2-231 (ow-10, crapper "внедрить") PART. Has: forge/baselines/crap.json, crap ratchet in ci-jobs.json. Missing: the sha256-pinned wrapper design.
- S2-233 (ow-12 "ошибки реестров ловятся только перед слиянием") PART. Has: separate ratchet jobs in ci-jobs.json. Missing: an early registry check rule.
- S2-236 (ow-15 "Отдельный П1 на потом") PART. Same as V3.
- S2-240 (ow-19) UNCHECKED. Lists 20 owner-word ids without wording; the old pile lines were not opened.

3. BUILT, DROPPED, OLD-CODE, NOT-AN-IDEA (compact)

BUILT (48):
- Compaction and batches: S2-124 -> forge/COORDINATOR.md::Owner's words and questions "Compaction stops nothing". S2-125, S2-128, S2-139 -> forge/COORDINATOR.md::Journal, sessions and retro "closes by finishing the work, not by carrying it over". S2-126 -> COORDINATOR.md::Owner's words and questions "written nowhere but through forge/tools/worklist.py". S2-135 -> COORDINATOR.md::Acceptance "No tails"; CLAUDE.md::Worker duties "Fix the class". S2-136 -> COORDINATOR.md::Critic gate "one critic". S2-140 -> factory/tools/free/state.go::modeOf (night mode); forge/specs/20261221-addresses-r5-amendment.md "One road on every harness and dialect".
- Tests: S2-172 -> factory/craft/test-code.md::Craft "a test that cannot fail is a ritual". S2-173 -> test-code.md::Craft "Masking is a fail in either direction". S2-177 -> forge/TESTING.md item 5 "Volume". S2-178 -> factory/craft/test-doubles.md::Saying what was substituted. S2-179 -> factory/craft/red-analysis.md::The control experiment; forge/PRINCIPLES.md P30.
- Product, people, reports: S2-181 -> factory/RULES.md::Universality across projects "tracker key forms". S2-182 -> RULES.md::Delivery and reporting "not tied to one machine". S2-185 -> RULES.md::Delivery and reporting "lacks what a requirement demands blocks delivery". S2-186 -> RULES.md::Measurement and money "An unknown is never reported as a fact". S2-187 -> RULES.md::Universality across projects "the person's word about a form". S2-190 -> COORDINATOR.md::Cost of a mechanism and carry verdicts.
- Process: S2-194 -> CLAUDE.md::Worker duties "Independent calls go out in one message". S2-195 -> CLAUDE.md::Worker duties "final message 2,000 characters". S2-196 -> COORDINATOR.md::Owner's words and questions (worklist); Acceptance "No tails". S2-197 -> COORDINATOR.md::Dispatch form (edges inline). S2-198 -> CLAUDE.md "A rule stands once". S2-199 -> COORDINATOR.md::Parallel writers (worktrees removed in the merge move). S2-200 -> CLAUDE.md::Worker duties "in a tree shared with another session you change no git state". S2-202 -> CLAUDE.md::Worker duties (hand-back; "never write accept or reject"). S2-203 -> factory/RULES.md::Changing the factory "names ... the invariants it touches"; .claude/agents/critic.md::Architecture.
- Method and mechanics: S2-205 -> COORDINATOR.md::Dispatch form "never typed by hand". S2-206 -> PRINCIPLES.md P15. S2-209 -> RULES.md::Delivery and reporting "three words and one reader". S2-210 -> RULES.md::Writing factory code (generated blocks under a Go test). S2-213 -> RULES.md::One action, one way, everywhere. S2-216 -> CLAUDE.md::Worker duties "Refer to a document by its key" (forge/tools/refs.py exists). S2-217 -> RULES.md::One action, one way "One artifact, one writer".
- Owner words: S2-223 -> RULES.md::Changing the factory. S2-224 -> forge/TESTING.md item 5. S2-226 -> CLAUDE.md::Worker duties "stores are written only through their tools". S2-228 -> forge/hooks/foreign_write.py; CLAUDE.md "Write only your dispatch's owns". S2-230 -> forge/TESTING.md item 5. S2-232 -> COORDINATOR.md::Owner's words and questions (worklist). S2-234 -> COORDINATOR.md::Parallel writers. S2-237 -> COORDINATOR.md::Cost of a mechanism and carry verdicts (carry.py, B15).
- Came-back rows: S2-242..S2-246 -> CLAUDE.md::Worker duties "Fix the class"; COORDINATOR.md::Acceptance "No tails".

DROPPED (5):
- S2-129, S2-130, S2-133 (codex) -> forge/archive/reports/20261125-forge2-ideas-audit.md::1.6 "codex ... | про старый код | не переносятся". This is the audit file, not the plan file named in brief place 5.
- S2-189 (H4), S2-204 (F9) -> forge/archive/20261125-forge2-light-factory-plan.md::5 "отдельной базы знаний нет — страницы ремесла и есть она".

OLD-CODE (7): S2-208 (driver/conductor seam, no driver now), S2-220 (E-cloud), S2-225 (ow-4), S2-227 (ow-6), S2-235 (ow-14 "да"), S2-238 (ow-17), S2-239 (ow-18). The "да" rows answer repairs of the old package's tests (C:/QAFactory/forge-repo/plans/piles/rules-debt/batch-1-phase-2.md:32; plans/piles/package-ci/batch-4-dieta-testov-td-11-td-15.md:35).

NOT-AN-IDEA (31): S2-134, S2-142..S2-154 (trail and per-file counts), S2-155..S2-168 (coverage and letter counts), S2-169 (tally method), S2-212 (tally method), S2-241 (catalogue note).

4. Trail
- Read: scratchpad/ideas/brief.md; scratchpad/ideas/s2b-owner-words.md; factory/RULES.md 41-100; factory/craft/test-code.md 7-42; forge/COORDINATOR.md 150-176; forge/archive/20261125-forge2-light-factory-plan.md 1176-1253; forge/archive/reports/20261125-forge2-ideas-audit.md 51-88; forge/TESTING.md; forge/budgets.json; .gitattributes; the two old pile lines listed above.
- Globs: factory/**/*.md; forge/**/*.{md,yaml,json}; .claude/**/*.md.
- Greps: heading greps over factory/craft, RULES.md, COORDINATOR.md, PRINCIPLES.md; "(compaction|autocompact|компакт)" over forge; "closes by finishing|доделк|переносом" over the repo; "(fixer|починщик|red main|main red)" over the forge docs; the "doctor|доктор|install check|race condition|file lock|atomic rename|атомарн|per-language|frame reader|probe row" set over the doc globs; "codex|doctor" over factory/; "(junit|trx|jvm|kotlin|calc.kt)" excluding logs, archive, specs; "one road|night" over forge/specs/2026122*.md; "dry story|сухая" over spec parts; -o window greps over forge/owner-words.yaml and forge/worklist.yaml; a line grep over plans/piles/forge/batch-7-vhodyashchie-4.md for FG7 ids.

Not done
- Old pile rows were opened only for the "да" rows and the FG7 owner-word rows; other old-pile rows were judged from the slice text.
- Price source (C2), tool state of B15 carry.py, and "autocompact at 1M" (Q10) were not verified.
- Class rows (T, V, H, C, F, M, E) were judged from craft, RULES, COORDINATOR and the plan catalog text, not per old row.
- No live-state claim was made about hooks or CI runs.

## t-10875VHO, slice s3

Digest: s3-package-craft.md (155 rows), where each old idea lives now

1. Counts (155 rows, sum checked)
- BUILT: 76
- PART: 47
- DROPPED: 4
- SPEC: 2
- NOWHERE: 2
- UNCHECKED: 0
- OLD-CODE: 20
- NOT-AN-IDEA: 4
- Total: 155

Ranking for multi-idea rows: NOWHERE, then PART, then DROPPED, then SPEC, then BUILT. OLD-CODE and NOT-AN-IDEA are not counted as ideas. Only S3-034 and S3-049 were split by idea.

2. PART and NOWHERE rows

Package-design:
- S3-003 (13-axis variety map): RULES.md::Universality has the per-node "project differs" question, not the map. Missing: the 13-axis map. Searched "variety|axis|13 axes" in factory/ and forge/.
- S3-005 (artifact language is a project fact, default English): onboarding.md::Craft "Never ask for the documentation language"; questions-to-person.md top paragraph "documents stay in the repository's language". Missing: stored default-English fact and switch on the person's word. Searched "language|doc_language".
- S3-006 (v0 scope functional only, said at S0): onboarding.md::Craft "non-functional kinds of checks" is not asked. Missing: the S0 statement. Searched "non-functional|functional".
- S3-030 (dashboard tabs, feature tree, 47 metrics): factory/data/dashboard.yaml has "tab_testing": "Testing", "tab_cost", "tab_factory". Missing: feature tree and 47-metric count, not verified. Searched tab names.
- S3-031 (metric warnings, active/verifying/resolved lifecycle): dashboard.yaml has "title_warnings": "Warnings". Missing: lifecycle and ack rule. Searched "warning|verifying|resolved|ack".
- S3-032 (hot-cache share warning below 90 %): dashboard.yaml has the "hot_share" label. Missing: 90 % threshold and 200k minimum. Searched "90|cache share".
- S3-033 (obligations as Remaining/Waiting/Ready): dashboard.yaml has "col_waiting": "Waiting". Missing: Remaining and Ready. Searched "Remaining|Ready".
- S3-037 (every rule carries its measured failure): RULES.md carries "(case: ...)" tags. Missing: the rule that a rule without a measured failure is an opinion. Searched "measured failure|case:".
- S3-038 (a fix is proved by live use): RULES.md::Measurement "on a live run" for friction. Missing: the rule that a fix closed by code awaits live proof. Searched "live".
- S3-039 (13-axis walk in plan, spec, critic): RULES.md::Universality node questions. Missing: the walk. Searched as S3-003.
- S3-042 (test-case craft: value table is one case, unit-level only, independent Then before red assert, norms in one question): test-code.md "Several asserts of one behavioural outcome stay together"; red-analysis.md "Independent checks after the red are reordered or split"; requirements.md "in ONE confirmation question". Missing: value-table and unit-level rules. Searched "value table|one behaviour|unit".
- S3-047 (infra failures typed once, retried 5 s/15 s, never a story question): RULES.md::Refusals "never put to a person as a choice". Missing: typed infra failures and timed retries. Searched "retry|timeout|usage limit|rate limit|login".
- S3-048 (same host loop on Claude and Codex; unknown price is null): factory/data/hosts/codex.yaml, factory/tools/host_adapter/adapter.go, factory/tools/dashboard/price.go test cases "no tier guessed". Null-not-zero rule in price.go not read (UNCHECKED sub-claim).
- S3-050 (collection lessons: 404, git is not API, Windows path length): requirements.md::Where the sources are, the 404 line and "never read a hidden unauthorized project as a missing one". Missing: Windows path-length lesson. Searched "path length|long path|MAX_PATH|260" in factory/ and forge/.
- S3-052 (qa-case-designer and critic; critic never rules on count): test-code.md probing; test-case.md self-check. Missing: critic-never-counts rule. Searched "count|critic".
- S3-054 (requirements tester and strategist walk every function): requirements.md "ONE confirmation question". Missing: strategist's walk and oddities record. Searched "every function|oddit".
- S3-055 (automator/critic: blocked_by_env rows, count before unpack, field_absent, refusal test discriminates): test-code.md "extend the existing one"; stand.md blocked area. Missing: count-before-unpack, field_absent, refusal-discriminates. Searched "discriminat|count before|field_absent".
- S3-067 (dashboard release validation, metric ids, four host manifests, price table): factory/tools/dashboard and factory/data/rates.yaml. Missing: metric catalogue and manifests, not checked. Searched "47|manifest".
- S3-077 (not proven on DB, queue, GraphQL, gRPC, mobile, BDD, SSO): craft/api-and-contract.md. Missing: DB, queue, mobile, BDD, SSO. Searched those surfaces, not exhaustive.
- S3-079 (artifact-language key decided, not built; no non-English fixture): onboarding.md (as S3-005). Missing: key and fixture. Searched "language|doc_language".
- S3-081 (where MEANS limits end; which guard refusals the owner accepts): RULES.md::Refusals "never passed by a workaround (a heredoc, a helper script, another tool)". Missing: owner's acceptance. Searched "heredoc|plugin_read|guard" in factory/ and forge worklist/owner-words.
- S3-082 (level vocabulary owner, fork F-L14): craft/levels.md::Craft. Missing: F-L14 not found. Searched "F-L14|vocabular" in factory/, worklist, owner-words.

References:
- S3-094 (five dispositions): automate.md::What to automate. Missing: five-way disposition. Searched "disposition|unverifiable|manual-agent".
- S3-098 (reuse ladder, anti-patterns never automated): test-code.md ladder. Missing: anti-pattern rule. Only ladder terms searched.
- S3-101 (test-code craft): test-code.md "never retries around assertions"; automate.md "A relative result asserts both sides". Missing: refusal test discriminating cause. Searched "discriminat".
- S3-104 (evidence policy: ui, api, cli, no_write, static): manual-pass.md "Evidence follows the kind of obligation". Missing: the five kinds and no_write. Searched "no_write|kind".
- S3-111 (ask only what a person owns, 8 classes): RULES.md::Refusals names "the factory's person-owned table". Missing: the table (not found in factory/data). Searched "person-owned|person_owned".
- S3-112 (question sources quoted, two or more readings each, no default): requirements.md "more than one plausible reading gets a fork". Missing: two-readings rule for questions. Searched "reading".
- S3-113 (understanding at most 40 lines, plan brief at most 15 rows): record-schema.yaml "understanding" section; requirements.md "The understanding, in its default form". Missing: line caps. Searched "understanding|plan brief|40 lines".
- S3-116 (triage vocabulary APP_BUG, TEST_BUG, ENV_ISSUE, FLAKY; confirmation levels): red-analysis.md::Flaky "at least three" reruns; bug.md "the red test or why there is none". Missing: vocabulary and confirmation levels. Searched "APP_BUG|TEST_BUG|ENV_ISSUE|FLAKY".
- S3-117 (bug is a draft until gate B; factory never changes app code): bug.md red-test field; RULES.md::Delivery tracker write offered with a question. Missing: "never changes app code". Searched "app code".
- S3-119 (metric ids T01-T14, A01-A10, C01-C15, F01-F09): dashboard.yaml tabs. Missing: id scheme. Searched "T01|A01|C01|F01".
- S3-121 (unanswered topics become deferred decisions with asked text): onboarding.md::Craft "A topic they cover is `done`". Missing: deferred record. Searched "deferred|asked".
- S3-122 (obligations ledger between stories, trigger event): record-schema.yaml "obligation" type. Missing: between-story ledger and trigger. Searched "obligation|trigger".
- S3-124 (all qa roles: manifesto, witness contract, validators): report.md "Every claim in it has a witness". Missing: manifesto page and per-role validators. Searched "manifesto|witness".
- S3-127 (nine-dimension rubric): test-code.md probing rule. Missing: rubric. Searched "nine|dimension|rubric".
- S3-128 (runner, analyst, reporter, scribe, retro-analyst): manual-pass, red-analysis, bug, report. Missing: retro-analyst. Searched "retro".
- S3-131 (controller internals): RULES.md::Writing idempotency-key replay. Missing: expected_revision and dispatch liveness. Searched "expected_revision|liveness".
- S3-132 (artifact paths, case-version pins): RULES.md "One artifact, one writer"; "a stored path is a hint". Missing: case-version pins. Searched "pin|version".
- S3-138 (ledger states, fact markers, createmeta): report.md witness rule. Missing: fact markers and createmeta. Searched "createmeta|fact marker".
- S3-139 (role charter form, 150-line cap): RULES.md::Writing "added tersely". Missing: charter form and cap. Searched "150|charter".
- S3-149 (how many human gates a light factory keeps): factory/data/stages.yaml. Missing: decided count. Searched "gate".
- S3-150 (default owner-facing language for questions and reports): questions-to-person.md top paragraph. Missing: default for reports. Searched "language".
- S3-151 (starter risk policy): check-selection.md risk words "low, moderate, severe, unknown". Missing: risk policy data row and scale decision. Searched "risk policy|starter".
- S3-152 (probe proof for every test or critical only): test-code.md "Every new or changed test is probed"; check-selection.md critical depth. Missing: depth decision.
- S3-153 (which surfaces and trackers): api-and-contract.md; factory/tools/journal/tickets.go. Missing: decided support list. Searched "tracker|surface".
- S3-154 (cost metrics need baselines; whether money is reported): factory/data/rates.yaml. Missing: decision. See S3-084.

NOWHERE:
- S3-083 (S5 parallel windows and walkers): searched "parallel_windows" and "manual.walkers" in factory/ and forge worklist, owner-words, COORDINATOR, PRINCIPLES. Positive control: same grep matched "heredoc" in RULES.md. Russian wording not searched.
- S3-120 (retro opens with 3-5 lines): searched "retro", "ретро", "what went wrong" in factory/ and forge worklist and owner-words. Only forge's session-retro exists (forge process, not factory).

3. BUILT, SPEC, DROPPED (compact)

BUILT, by place:
- RULES.md::Universality across projects: 001, 002, 004, 041, 085
- RULES.md::Continuity between stages: 007, 008, 016
- RULES.md::Refusals and doors: 018, 019, 024, 025, 026, 051, 063, 134, 135, 136
- RULES.md::Text shown to a person: 020, 021, 023, 109, 110
- RULES.md::Identity and evidence: 010, 061
- RULES.md::Delivery and reporting: 012, 013, 014, 015, 027
- RULES.md::Measurement and money: 017, 028, 029, 036, 118
- RULES.md::Writing factory code: 011, 035, 062
- RULES.md::Contracts between code and roles: 040, 057, 059, 060, 064
- RULES.md::Changing the factory: 065
- requirements.md (sources, register, contradictions, oracle): 009, 044, 045, 053, 088, 089, 090, 091, 092, 123, 125, 126
- check-selection.md::A hypothesis, impact and depth per check: 093, 097
- automate.md (What to automate; How many tests): 043, 095, 099
- levels.md::Craft: 096
- test-code.md::Craft: 086, 102
- test-case.md::Steps and expected results: 100
- manual-pass.md::Craft: 103
- deep-look.md::Craft: 105, 106
- report.md (What counts as proven; Order, words and numbers; Left with you): 087, 107, 108, 155
- questions-to-person.md::Whether to ask: 022
- stand.md::Craft: 046, 114
- test-data.md::Craft: 115

SPEC:
- 078 -> W-503PKP, W-504PKP, W-505PKP (worklist title "Общее для нефункциональных страниц"; doc specs/20261211-nfr-pages-plan.md). Status not read.
- 080 -> W-550CZK, RULES.md::Minimal code "The first thin pass compares a free agent with the same agent". Status not read.

DROPPED:
- 034 -> forge/PRINCIPLES.md::P7 "replaced 'Sonnet or Terra; Haiku nowhere'" (W-399JGZ). Status of W-399JGZ not read. forge/COORDINATOR.md still says "Haiku: scout only" (forge process, not factory).
- 049 -> forge/owner-words.yaml, entry id not read, words "Мы меняли оркестратора на дирежёра из-за цены". The drop is of the orchestrator; rollover itself is not named.
- 084 -> forge/owner-words.yaml, entry id not read, "ROI (C08-C15) not in the first version".
- 133 -> factory/RULES.md::Writing factory code "another available tool with equivalent authorized effects is a valid choice".

4. OLD-CODE and NOT-AN-IDEA (ids only)
- OLD-CODE: 058, 069, 070, 071, 072, 073, 074, 075, 076, 129, 130, 137, 140, 141, 142, 143, 144, 145, 146, 147
- NOT-AN-IDEA: 056, 066, 068, 148

5. Trail
- Read: C:/Users/i_mas/AppData/Local/Temp/claude/s/998340379155/scratchpad/ideas/brief.md; .../ideas/s3-package-craft.md; C:/QAFactory/forge2-repo/factory/RULES.md (full); factory/craft/requirements.md (lines 1-150); factory/data/dashboard.yaml (grep only).
- Globs: factory/**/*, forge/**/*.md.
- Greps in factory/craft and RULES.md: heading pattern `^#{1,4} `; `^## Outcome` context (output omitted); concept patterns for variety, language, non-functional, one behaviour, value table, mask, blocked, retry, witness, inconclusive, hypothesis, focus, critical, discriminat, count before, field_absent, risk, dashboard tabs, Remaining, Ready, 90, verifying, resolved, doc_language, path length, MAX_PATH, rollover, Haiku, usage limit, retro, obligation, understanding, plan brief, person-owned, APP_BUG/TEST_BUG/ENV_ISSUE, red test, app code, heredoc, plugin_read, F-L14, ROI, parallel_windows, manual.walkers, what went wrong.
- Greps in forge: worklist.yaml, owner-words.yaml, COORDINATOR.md, PRINCIPLES.md, FACTORY.md, archive/20261125-forge2-light-factory-plan.md, and forge/ with "rollover|40 requests|70 %|path length|260 char".

6. Not done
- Most craft pages were grepped, not read whole; quotes come from grep output, checked for exact wording.
- Not checked: factory/tools/dashboard/price.go (null-price rule); factory/data/knowledge-keys.yaml in full; factory role texts in factory/data/assignments.yaml read only by grep. The .claude/agents directory holds forge roles only.
- Not checked: forge/specs beyond a file-list match; owner-words entry ids for S3-049 and S3-084; worklist status lines for W-399JGZ, W-550CZK, W-503PKP.
- Russian searches partial for S3-083, S3-120, E5, E6.
- Rows S3-052, S3-054, S3-055 and S3-124 rest on greps only.
- Line numbers deliberately left out of this digest.

## t-10876VHO, slice s4a

Scout digest, task t-10876VHO. Slice: s4a-onboarding-questions.md, 120 rows (S4-001..S4-120). Repo root C:/QAFactory/forge2-repo/; paths below are relative to it. Slice note: the header says questions-v01-v10 (62), but that section holds 41 rows (S4-080..S4-120); onboarding-knowledge (79) is correct; total 120 matches the brief.

1. COUNTS (sum 120)
BUILT 62, PART 36, NOWHERE 5, DROPPED 1, SPEC 1, OLD-CODE 5, NOT-AN-IDEA 10, UNCHECKED 0. Total 120.
Multi-idea rows: the worst real idea counts; machinery parts are not counted as ideas (S4-056, S4-063 are BUILT on their real idea).

2. PART (36), one line each: id, idea, what is there, what is missing
- S4-003: consent before reading is there (forge/FACTORY.md::## 7. Знания проекта); missing a one-screen yes before any write. Rows are saved after the last gate (factory/tools/free/save.go::save).
- S4-005: batches of at most four. Present: one ask, total cap 10 (factory/tools/free/ask.go, "asks at most %d questions in all"). Missing: the four-per-batch cap.
- S4-006: re-onboarding shows the old value as default. Present: "ask nothing already known" (factory/craft/onboarding.md::## Craft). Missing: default display; questions-to-person.md::### Questions about requirements forbids proposed defaults.
- S4-009: case store not inside protected paths. Present: found-or-asked test_cases topic. Missing: the protected-path rule.
- S4-010: conventions inferred and shown for correction. Present: sources and 1-3 samples (onboarding.md::## Craft, autotest_rules). Missing: the shown-for-correction step.
- S4-012: address names its source; sample value never offered. Present: found:<place> source form (factory/tools/knowledge/knowledge.go). Missing: sample-value exclusion.
- S4-013: access proven by one real login recorded as login_probe. Present: sign-in attempts as examples (factory/craft/stand.md::## Craft). Missing: the login record.
- S4-015: ticket route verified; assistant is not a read route. Present: "A retelling by an assistant... is not the original" (factory/craft/requirements.md::### Where the sources are, and how to read them). Missing: write-channel point and direct-API-only rule.
- S4-017: risk areas as one question with "none stands out". Present: areas topic; knowledge-keys.yaml areas absent_means. Missing: "none stands out" as a legitimate answer.
- S4-019: strategy docs, one ask per file or a separate file. Present: delivery topic asks whether strategy docs may be edited; per-glob ban ask (onboarding.md::## Craft). Missing: separate-file option.
- S4-023: stands accumulate; asked per story; announced aloud. Present: knowledge.go::ScopeForm "stand:<n>"; FACTORY.md::## 10. Стенд. Missing: per-story stand question and spoken announcement.
- S4-024: role roster with accounts per stand; role without account is a question. Present: account variable names by role (onboarding.md, stands topic). Missing: roster accumulation and the question.
- S4-026: scope per answer, narrower wins. Present: scope and stale revocation (FACTORY.md::## 7). Missing: narrower-wins rule.
- S4-032: gate approval by a person; no auto-approval; stage change does not stale evidence. Present: FACTORY.md::## 4 and ## 5. Missing: the stage-change rule.
- S4-034: roles think like testers (charters); code gathers, role judges. Present: P27 (forge/PRINCIPLES.md). Missing: charters (grep charter|чартер|think like in forge/: hits only in archive).
- S4-038: where tests live, candidates with counts. Present: permission to write tests asked beside the numbered ask (onboarding.md::## Craft). Missing: candidates with counts. SPEC: forge/specs/20261223-tests-place-at-onboarding.md::What to build (code pending).
- S4-041: declared rules taken with source; inferred shown for correction. Present: declared rules with source (onboarding.md, team_rules). Missing: correction step.
- S4-046: risk areas and impact-class map. Present: areas topic; factory/craft/impact-analysis.md::### Rank and choose what to re-check. Missing: canonical impact table.
- S4-047: tracker candidates found from skills, .mcp.json, CLIs. Present: sources topic. Missing: candidate discovery.
- S4-048: other facts incl. DoD, runtime provenance. Present: product, users, surfaces, sources, delivery topics. Missing: runtime provenance; DoD excluded on purpose (onboarding.md::## Craft).
- S4-051: files written on yes (config, strategy, coverage map, backlog). Present: knowledge rows saved by code after the last gate. Missing: strategy, coverage and backlog files.
- S4-054: command shape (argv, cwd, no absolute interpreter). Present: commands key in knowledge-keys.yaml. Missing: shape rule.
- S4-057: closed set of seven access kinds; never bend an unmodelled scheme. Present: "не угадывается" (FACTORY.md::## 8). Missing: closed set.
- S4-058: stand must carry an address or it is not an environment. Present: stand address field (knowledge-keys.yaml); "say no environment" (stand.md). Missing: rule.
- S4-059: ticket read routes limited to direct API. Same as S4-015.
- S4-074: outcome vs means boundary in discovery. Present: outcome-form topics (onboarding.md). Missing: named boundary.
- S4-079: factory map refresh. Present: FACTORY.md::## 12. Карта репозитория. Missing: an owner decision (none recorded).
- S4-081: critic only for flagged rows. Present: critics at three of six gates (FACTORY.md::## 3). Missing: flag trigger.
- S4-094: implementation_source label (diff, current-code, ungrounded). Present: diff-based analysis (factory/craft/impact-analysis.md::### Read the change as behaviour). Missing: the label.
- S4-095: already deployed: test in place, no baseline rebuild. Present: deployed-state check (impact-analysis.md::### Trace outward). Missing: test-in-place rule.
- S4-096: provisional and pending rows; sides per product part. Present: real/substituted/absent (factory/craft/test-doubles.md::### Saying what was substituted). Missing: pending binding.
- S4-097: stop-then-restart without re-asking. Present: no re-ask (questions-to-person.md::### Whether to ask); free resume (factory/tools/free/free.go::Usage). Missing: "code-only change keeps requirements".
- S4-100: rerun redoes all or only affected rows (open). Present: changed text means one question (requirements.md::### Where the sources are...). Missing: partial-redo rule.
- S4-106: table of five answer branches to rework/recheck scope. Present: OPTION/FIXES/REOPEN/STOP/REMARK classes (questions-to-person.md::### Their words after a question). Missing: per-branch scope table.
- S4-110: plan-size limits. Present: checker-count cap (factory/tools/free/gates.go, "checks holds %d checkers, at most %d"). Missing: size bands.
- S4-119: spec as oracle word; attachments; mockup rule. Present: attachments and named sources (requirements.md). Missing: mockup rule and the spec word.

NOWHERE (5), with wordings searched:
- S4-018: profile report proven by one existing test; cure only if green; "Do it?" per cure. Searched cure|do it\?|remedy in factory/ (positive control: remedy hits stand.md). No match.
- S4-020: strategy docs split test-strategy / framework-rules. Searched strategy|framework.rules|test.strategy|project.profile in factory/ (control: onboarding delivery topic matches). No match.
- S4-033: no development until parallel session ends; push docs to experiment branch. Searched параллельн|parallel session|experiment branch|ветк[ау] эксперимента|push every in CLAUDE.md, forge/COORDINATOR.md, forge/FACTORY.md, forge/BOOT.md, factory/ (control: parallel stage groups hit, a different idea). No match.
- S4-092: option "not built yet": tests from requirements before code, story stops, restarts later. Searched not built|before the code|pre-code in factory/craft/ (control: % hits). Carry-over mention only: forge/archive/20261125-forge2-light-factory-plan.md ("ждёт кода"), no decision.
- S4-093: grounding rule: under 50% stops with a question; 50-100% shows a plan line. Searched 50 ?%|половин|реализован|implemented|percent in factory/ and forge/ (control: implemented hits check-selection.md). Carry-over only in the archive plan.

3. DROPPED (1), SPEC (1)
- S4-029 -> forge/specs/20261218-project-knowledge-plan.md::Ответы владельца 18.12.2026 (W-640LOQ) "знакомство с проектом остаётся и запускается перед использованием фабрики"; free start refuses without onboarding (FACTORY.md::## 7).
- S4-071 -> forge/specs/20261218-project-knowledge-plan.md::Фазы "Знакомство с проектом на дороге свободного запроса"; plan phases 1-5 open, some code present.

4. BUILT (62), compact
- factory/craft/onboarding.md::## Craft: S4-001 "Find each topic in the project before you ask"; S4-007 "Never ask ... non-functional kinds of checks"; S4-008, S4-037 "the app and its tests together or apart"; S4-011 "Access facts are kept by variable NAME only"; S4-014, S4-045 test_data topic; S4-036 "one test, a suite, CI"; S4-039 "where and how they are kept"; S4-042 "linter and formatter"; S4-043, S4-044 "account variable names by role"; S4-025 "anything else, a permission included, is a fact row"; S4-078 "What only some tasks need is left to first need".
- factory/craft/requirements.md::### Techniques for sources: S4-002 "Positive control for every absence".
- factory/craft/requirements.md::### Where the sources are...: S4-098, S4-103 "Changed requirement text: ask one blocking question, at once".
- factory/craft/requirements.md::### The register of requirements: S4-118 "Where one contradicts, quote both sides".
- factory/craft/requirements.md::### Where bugs hide in the sources...: S4-120 "the real rule is often a comment weeks later".
- factory/craft/bug.md::### Form and place: S4-016 "The default place is where the work keeps its results"; S4-090 "the red test or why there is none".
- factory/craft/bug.md::### Verify a filed bug's fix: S4-086, S4-087 "When you verify a filed bug's fix"; S4-089 "The filed ticket's text is the state before the fix".
- factory/craft/bug.md::### Manifestations, links, duplicates, look around: S4-088 "the duplicate search and the look around". S4-091: own craft page (open question answered by the page; no owner word).
- factory/craft/questions-to-person.md: S4-021 "Speak in the story's words" (::### How to ask); S4-027 "shown as unconfirmed" (::### Beyond the requirements, and assumptions); S4-114 "show them how it was BEFORE and how it is NOW" (::### Questions about requirements); S4-116, S4-117 "it is a bug / it should be so / it is intended" (::### Beyond the requirements...); S4-105 "STOP, they say stop" (::### Their words after a question); S4-077 "written in the language the person chats in" (intro).
- factory/craft/stand.md::## Craft: S4-030 "A busy or down stand is a reading at a time, not a fact".
- factory/craft/report.md::### Order, words and numbers: S4-028 "the unknown named, never shown as passed".
- factory/craft/levels.md::## Craft: S4-040 "a boundary no default rung fits is written as other".
- factory/craft/automate.md::### No working test base: S4-076 "build the base before your first test".
- factory/craft/check-selection.md: S4-107, S4-108 "Risk chooses the depth of checking" (::### A hypothesis, impact and depth per check); S4-112 "A check on unchanged or as before" (::### What the expected result may rest on); S4-113 "a value taken from a precedent ... is unknown" (::### Self-check before you finish).
- factory/craft/test-doubles.md::### Saying what was substituted: S4-109 "which side is real, substituted or absent".
- factory/RULES.md::## Continuity between stages: S4-111 "Requirements, not code and not AC"; S4-115 "unresolved: expectation_unconfirmed".
- forge/FACTORY.md: S4-031, S4-080, S4-085 ::## 3. Маршрут истории: шесть стадий (six stages, role per stage); S4-072 ::## 4. Где стоит человек "автоматизируем всё"; S4-101, S4-102 "утверждаю / правки / частично / намерение изменилось / стоп"; S4-104 "По каждому черновику отдельно"; S4-109 ::## 3 "Выход стадии 3"; S4-030 ::## 10. Стенд "стадия ждёт, остальные идут"; S4-026, S4-027 ::## 7. Знания проекта "Устаревшее выводится из оборота"; S4-022 "Знания в свободном запросе"; S4-025 "Число строк не ограничивается"; S4-055 "Пишет его один инструмент".
- forge/PRINCIPLES.md: S4-035 keys P16, P17, P19, P20, P28; S4-063 key P10 (rest of row is machinery); S4-075 header "the owner's principles P1-P32".
- factory/tools/knowledge/knowledge.go::ScopeForm: S4-049 "accepts project, stand:<n> and area:<n>"; S4-073 same scope on stand rows.
- factory/data/knowledge-keys.yaml: S4-028 absent_means.
- factory/tools/free/onboard.go::topicProblems: S4-004 "question %d is no question of this request"; ::gateOnboard: S4-050 "topics must be a non-empty list".
- factory/tools/free/ask.go: S4-022, S4-070 "asks at most %d questions in all".

5. OLD-CODE (5): S4-052, S4-053, S4-060, S4-061, S4-062.
NOT-AN-IDEA (10): S4-064, S4-065, S4-066, S4-067, S4-068, S4-069, S4-082, S4-083, S4-084, S4-099 (old-file contradictions and duplicates).

6. TRAIL
Read: scratchpad brief.md and s4a-onboarding-questions.md; factory/craft/onboarding.md; factory/data/knowledge-keys.yaml; factory/craft/questions-to-person.md; forge/FACTORY.md (§3-5, §7, §8, §10 read; §4-5 in part); forge/specs/20261218-project-knowledge-plan.md; forge/specs/20261223-tests-place-at-onboarding.md (first 32 lines); factory/tools/free/onboard.go (first 80 lines); factory/craft/levels.md (first 14 lines); factory/craft/requirements.md and other craft headings via grep.
Grep (content, case-insensitive): summary/one-screen/explicit yes; four/at most 4/batch; unavailable/positive control/absent; login/sign-in; safe to break/reset/busy/lease; strategy/framework-rules/test-strategy/project-profile; protected/probe/cure/do it?/assistant/absolute path/automation select; parity/as before/precedent/known defect/red_lock/unconfirmed; half/percent/not built/pending/rerun/freshness/stale/restart; not-planned/damage/depth/budget/diff; approve/approval/rework/reopen/partial; charter/argv/interpreter/cwd/in place/deployed; bootstrap/scaffold/framework; pyramid in levels.md; scope terms in factory/tools/knowledge; at most/question cap in factory/tools/free; heading patterns in nine craft files; parallel session/параллельн/experiment branch in CLAUDE.md, COORDINATOR, FACTORY, BOOT, factory/.
Grep with -o windows: forge/worklist.yaml and forge/owner-words.yaml (ids and state only); forge/archive/20261125-forge2-light-factory-plan.md (grounding and "не больше 4" carry-over mentions only).

NOT DONE
- Old-repo paths cited in the slice (SKILL.md, phases/*, plans/*, AQ/*, docs/factory-map/*) are not in this repo and were not opened; verdicts judge each idea from the row's wording and the repo text.
- BUILT rows rest on craft text, not code, except knowledge store scope, the onboarding gate and the ask cap (partly read).
- knowledge.go, ask.go, save.go, gates.go were grepped, not read in full.
- W-640LOQ is quoted from the plan's owner-answers section, not owner-words.yaml.
- Worklist records were searched by id and state only.
- The plan's 18.12 "Что установлено" table is stale: knowledge.go now accepts stand: and area: scopes, and onboard.go exists.
- NOWHERE rows S4-092 and S4-093 appear only as carry-over mentions in the archive plan; counted NOWHERE because the archive does not decide them.
- No tests run; read-only recon, no writes.

## t-10877VHO, slice s4b

Digest: slice s4b-onboarding-questions.md, rows S4-121..S4-240 (120 rows). Repo root C:/QAFactory/forge2-repo; all places below are relative to it. Note: the slice file's headers say (62)/(42)/(57), but its v01-v10 block lists 21 rows; I counted the 120 rows present (21+42+57).

1. Counts (sum 120): BUILT 58 | SPEC 2 | DROPPED 0 | OLD-CODE 3 | NOT-AN-IDEA 1 | PART 45 | NOWHERE 2 | UNCHECKED 9.

2. PART, NOWHERE, UNCHECKED rows (id: idea | there | missing | wordings):
- S4-121 q7o: a later person word that may cancel an earlier decision, question when unsure | factory/craft/questions-to-person.md::Their words after a question ("A doubt between two classes: one follow-up") | late-comment explicit-cancel rule (plan В7 only) | cancel|withdraw|отмен in factory/
- S4-123 q8b: question names addressee; answer "find out from another" | questions-to-person.md::Questions about requirements ("whom the answer concerns") | find-out-from-another answer, owner_role | owner_role|addressee|выяснит|find out from
- S4-124 q8c: not-needed / defer tokens | questions-to-person.md::Whether to ask ("not needed") and price line "goes to the report as open" | "until the report" defer token; not_needed key | not needed|until the report|не нужно
- S4-125 q8d: independent checks continue; a blocker holds its row | questions-to-person.md::Whether to ask ("A question never stops the work") | blocker holding S3 and no automate for the row; requirements.md::Craft says finish the register either way
- S4-129 q9a: per-hunk requirement label (implemented/not_implemented/outside_diff/partial/unknown) | stages.yaml diff_hunks (required), record-schema.yaml:140, check-selection.md::Ground the change | the five-state label vocabulary | hunk|not_implemented|outside_diff|implemented
- S4-130 q9b: refactor share 30 % report, 50 % stop with closed question | impact-analysis.md::Read the change as behaviour (refactoring vs changed outcome) | any share threshold or stop | refactor|рефактор|30 ?%|50 ?%
- S4-133 q9o: thresholds for other project types | RULES.md::Universality ("Every config key has a default") | no threshold key; knowledge-keys.yaml has 4 keys | same as q9b
- S4-131 q9c: blast-radius index (callers, nearby tests, unmeasured) | impact-analysis.md::Trace outward; factory/tools/changes/changes.go (lists changed paths only) | caller/test index and "unmeasured" field | blast|радиус
- S4-137 q10d: linked bug's steps as regression case | requirements.md::Deleted code (deleted code as regression); regression.md::Find the places at risk | linked-bug steps as regression case | deleted|regression
- S4-140 q10o: how a new test joins the regression suite | regression.md::Find the places at risk (no new tests in covered list; "proposes a new regression test") | the join mechanism | regression
- S4-143 q11b: onboarding runs one existing test; cure only if green | automate.md::No working test base ("run one sample test") | onboarding-time probe per profile | abandoned|stub
- S4-148 q13a: stand probed in three lines (liveness, login, keys); blocked_by_env | stand.md::Craft; knowledge-keys.yaml stand observed_fields (liveness, build_identity) | login/keys probe; named blocked state | blocked_by|liveness|health
- S4-151 q13d: test written, hand-over card says where to run | stand.md::Craft ("what it needs from the stand before step 1"); regression.md::Find the places at risk ("may run it elsewhere") | hand-over card naming the other environment | stand
- S4-155 q14c: complex state history; recipe written once and remembered, else ask | test-data.md::States and roles ("by the product's own moves") | stored recipe; ask when none | state
- S4-156 q14d: accounts as roster by role; role without account is a question | onboarding.md::Craft ("account variable names by role"); test-data.md::Craft (what the project cannot show → one question) | roster per role | roster|account
- S4-159 q15b: browser/platform/locale lists, pairs left out | test-design.md::Combinations of options ("combinations of three or more stay unchecked") | growable list of supported browsers, platforms, locales | pairs|browser|platform
- S4-161 q16a: integration readiness per obligation, credential alternatives | stand.md::Craft (remedy, owner); test-doubles.md::Choose: the real side first | per-obligation readiness probe | credential|env_probe
- S4-164 q16d: integration unavailable recorded as environment property | stand.md::Craft ("A blocked area is stopped and reported") | recorded "cannot be checked on this environment" property | environment propert
- S4-166 q17b: project overrides automation default (always/never) | automate.md::What to automate ("never switches automation on or off") | project selection key | automation.selection|selection
- S4-167 q18a: automator looks at the stand when selectors are missing | exploration.md::Craft; test-code.md::Craft ("placeholder locator") | the automator's own stand look | selector|locator
- S4-176 q21a: wait for events, find by role/label | test-data.md::Each check owns its data (isolation) | event-wait and role/label locator rules not located | wait|locator
- S4-178 q21c: sequential only where dependent | red-analysis.md::Independent and dependent checks; stand.md::Craft (check_group) | a plan rule "sequential only where dependent" | sequential|order
- S4-180 q22a: charter with perturbation matrix and tried table | deep-look.md::Craft (mission, box "time or steps") | perturbation matrix as data; tried file | perturb|tried|charter
- S4-181 q22b: standalone exploration route or skill | stages.yaml craft list ("exploration"); assignments.yaml kind "explore" | separate route/skill; routes.yaml not opened | explor
- S4-185 q23b: test error repaired by automator, two rounds, rerun that test | red-analysis.md::After a red (classes of test-file change) | two-round cap; rerun-only-that-test | two rounds|at most two
- S4-186 q23c: case defect back to designer; stricter assert → person | red-analysis.md::The control experiment ("the person decides") | designer rework route (red-analysis.md::Cases found missing says the reverse) | stricter|CASE
- S4-188 q23e: other app version needs commit/MR quote; provenance refusal | red-analysis.md::Read the red ("the wrong version"); red-analysis.md::Control (version marked and skipped) | runtime provenance check | version
- S4-193 q24c: flaky only in shared set or CI | red-analysis.md::Flaky ("a red only in order points to state shared between tests") | CI-only and whole-suite branch | CI|shared
- S4-196 q24f: quarantine recorded as DEBT with re-verify trigger; flaky-rate metric | red-analysis.md::Flaky ("Quarantine is the person's call") | DEBT record, trigger, metric | DEBT-|quarantin
- S4-198 q25b: critic judges about/sides fields | check-selection.md::How checked (choice judged) | about/sides fields | about|sides
- S4-201 q25e: mask compared with mask is no preservation check | test-code.md::Craft (before/after relative result) | reader-based comparison rule | mask
- S4-207 q26e: structured origin field on bug draft; metric T13 | bug.md::Origin (origin rests on named run) | structured field; T13 metric | origin|T13
- S4-208 q27a: qa-collect: two questions, one command, archive | factory/tools/collect/collect.go::Usage ("collect words --file", feedback only) | archive, two questions; spec card C4-9 (worklist, not built) | collect|passport
- S4-216 q27-H: transcripts of stalled runs only | host_adapter/transcript.go; collect.go::Return (transcript mention) | stall-only transcript collection (C4-9) | transcript|stall
- S4-217 q27i: collector options (--since, --extra, --not-asked, --answers-not-split) | collect.go::CheckArgs (refuses other shapes) | all options | collect
- S4-221 q28b: collection code-only, event-driven | RULES.md::Measurement and money | event-driven collector from plan/run/registry | collect
- S4-223 q28d: dashboard tabs Testing, Cost, Factory; feature→story→level tree | factory/data/dashboard.yaml ("tab_testing": "Testing", "tab_cost": "Cost") | tree; Factory tab not verified | tab_
- S4-225 q28f: price source "from the provider" | factory/data/rates.yaml exists (source wording not read) | source statement | rates
- S4-229 q29a: tests delivered via MR, commits by path allowlist | test-data.md::Craft ("reaches its repository only after the person approves"); onboarding.md::Craft (delivery topic) | MR route, commit discipline | git add|commit|merge request in factory/tools: 1 hit (opened/branch.go)
- S4-232 q29d: bugs to tracker via proposal file, executor after gate B | bug.md::Form and place ("A tracker the project keeps is offered") | proposal file, jira/adapter executor | tracker|jira
- S4-234 q29f: read tickets via adapters (file, jira, ado, gitlab, github) | requirements.md::Craft (other authorized route); RULES.md::Refusals and doors ("read in a light form") | adapter list | tracker|jira|gitlab
- S4-236 q29h: CAN WRITE channels (MR, bugs, cases) | bug.md::Form and place; RULES.md::Delivery and reporting (tracker as outward write) | MR, TMS, Jira write channels | MR|TMS
- S4-237 q29i: permission in config (external_writes.*, write_scopes) | onboarding.md::Craft ("whether the factory may write there") | config keys; knowledge-keys.yaml has 4 keys | external_writes
- S4-238 q29j: per-story publish permission with content hash | RULES.md::Delivery and reporting | per-story gate record | publish
- S4-240 q29l: read, write, permission as separate settings | onboarding.md::Craft (delivery topic) | a config shape separating the three | —
- S4-231 q29c: cases to TMS (xray, testrail, zephyr) after gate A | NOWHERE: searched xray|testrail|zephyr|TMS|Azure devops in factory/ (none) and forge/FACTORY.md (one mention of an Azure DevOps case number, §16 acceptance row, not a writer) | — | as stated
- S4-235 q29g: READ side for xray/testrail/zephyr | NOWHERE: same wordings, forge/ included | — | as stated
- UNCHECKED: S4-209 q27-A passport; S4-210 q27-B run progress; S4-211 q27-C money; S4-212 q27-D adaptations; S4-213 q27-E records; S4-214 q27-F retro; S4-215 q27-G dashboard data (collect.go has none of the set names; forge/specs/20261125-forge2-light-factory-spec.md and archive/20261130-collector-card-draft.md matched the set vocabulary, not opened); S4-226 q28g per-story numbers and retro; S4-227 q28h alerts (no search hit yet for ack/alert in the design folder path; the path does not exist).

3. BUILT, SPEC, DROPPED, OLD-CODE, NOT-AN-IDEA:
- BUILT Q: S4-122 questions-to-person.md::Questions about requirements "at least two readings"; S4-126 ::Beyond the requirements "is read as a fix"; S4-127 ::Questions about requirements "silence adopts nothing"; S4-128 ::Whether to ask "A question never stops the work"; S4-132 impact-analysis.md::Evidence and its limits "Name what the search could not see"; S4-134 regression.md::Find the places at risk "holds only checks that already exist"; S4-135 RULES.md::Delivery and reporting "Left with you lists every handed-over item"; S4-136 regression.md::Find the places at risk "real paths and one command"; S4-138 automate.md::What to automate "Each check's reason says"; S4-139 regression.md::Craft "never run it yourself" (on request: regression.md::Run a regression on request); S4-141 regression.md::Craft "never run it yourself"
- BUILT V11-22: S4-142 onboarding.md::Craft "autotest_rules"; S4-144 automate.md::No working test base "proposes a minimal base"; S4-145 questions-to-person.md::Whether to ask "none of them a pass"; S4-146 ::Whether to ask "not needed / here is how to get it"; S4-147 RULES.md::Refusals and doors "a reported gap"; S4-149 stand.md::Craft "never an application-code change"; S4-150 stand.md::Craft "a concrete list of what is needed from whom"; S4-152 onboarding.md::Craft "scope is project, stand:<name>"; S4-153 onboarding.md::Craft "how test data is made"; S4-154 test-data.md::Each check owns its data "creates and verifies its own"; S4-157 impact-analysis.md::Trace outward "reaches existing data"; S4-160 test-design.md::Flags, settings and configurations; S4-162 test-doubles.md::Choose: the real side first; S4-163 test-doubles.md::Saying what was substituted "checked only on a mock"; S4-165 automate.md::What to automate "Automate what runs many times"; S4-168 exploration.md::Craft "One short path per requirement"; S4-169 levels.md (title) "check at the lowest level where the behaviour shows"; S4-170 automate.md::How many tests "Parametrise when setup and action are the same"; S4-171 red-analysis.md::Independent and dependent checks "each can fail alone"; S4-172 same "analysed once"; S4-173 report.md::What counts as proven "not run on this stand, and why"; S4-174 automate.md::How many tests "reuse an existing test unchanged"; S4-175 test-code.md::Craft "never authorizes deleting a test"; S4-177 stand.md::Craft "check_group"; S4-179 test-design.md::Concurrent and repeated actions "Two people saving one record"; S4-182 deep-look.md::Craft "Write the hypothesis before the route"
- BUILT V23-29: S4-184 red-analysis.md::Read the red, then the truth "The product stays the default reading"; S4-187 red-analysis.md::Read the red "An 'environment' dismissal is an answer only after"; S4-189 RULES.md::Delivery and reporting "Every blocking reason names its owner"; S4-190 red-analysis.md::Independent and dependent checks "A runner whose own captures contradict its verdict"; S4-191 red-analysis.md::The control experiment "run the same action once more without the change"; S4-192 red-analysis.md::Flaky "at least three times in all"; S4-194 red-analysis.md::Flaky "list what the runs do not control"; S4-195 red-analysis.md::Flaky "not by one green"; S4-197 check-selection.md::Self-check before you finish "plant the defect of each check's hypothesis"; S4-199 test-code.md::Craft "asserts both sides"; S4-200 red-analysis.md::Root cause and the evidence "an expectation copied from the code"; S4-202 RULES.md::Delivery and reporting "after_checks is never reached while a failure"; S4-203 red-analysis.md::The control experiment (as S4-191); S4-204 bug.md::Origin "rest on a named run"; S4-205 bug.md::Manifestations, links, duplicates "the duplicate search"; S4-206 bug.md::Origin "cannot be established"; S4-222 RULES.md::Measurement and money "An unknown is never reported as a fact"; S4-224 RULES.md::Measurement and money "the sessions its own journal names"; S4-230 bug.md::Form and place "The local file is the bug"; S4-233 bug.md::Form and place "the bug stays in the default place"; S4-239 RULES.md::Delivery and reporting "A comparison run leaves no trace in the project"
- SPEC: S4-220 q28a metrics catalogue T01-T14, A01-A10, C01-C15, F01-F09 → forge/owner-words.yaml V28 answer "the run journal and dashboard of C4-6, not built"; factory/data/craft-pages.yaml:592 "carried by phases of L-440AMX". S4-228 q28i owner word on the dashboard for a new factory → forge/owner-words.yaml V28 answer "сразу цена в разрезе по агенту и по стори" (card C4-6, not built).
- OLD-CODE: S4-183 (carrier contradiction on the S3 critic across old README, SKILL, role file); S4-218 (old escape ledger: shape check, no writer); S4-219 (old collector's first sets missed the history folder).
- NOT-AN-IDEA: S4-158 (default branch: one configuration, no matrix; no action to find).
- DROPPED: none found in the places searched. No decided drop was seen in forge/worklist.yaml or forge/owner-words.yaml for these ideas (searched by a few wordings only).

4. Trail
Read: scratchpad ideas/brief.md; scratchpad ideas/s4b-onboarding-questions.md; factory/RULES.md (full); factory/craft/red-analysis.md (full); factory/craft/questions-to-person.md (1-90); factory/craft/regression.md (1-34); factory/craft/stand.md (1-27); factory/craft/onboarding.md (1-29); factory/craft/exploration.md (1-20); factory/craft/impact-analysis.md (full); factory/craft/automate.md (7-31); factory/craft/test-data.md (11-70); factory/craft/test-doubles.md (35-40, 60-63); forge/FACTORY.md (headings; lines 391-415); forge/archive/20261125-forge2-light-factory-plan.md (lines 1055-1093, the В1–В30 table; used as a map only, not as verdict); factory/data/knowledge-keys.yaml (keys); factory/data/dashboard.yaml (grep); factory/START.md (grep); factory/tools/collect/collect.go (grep headers).
Grep (content, factory/ unless noted; case-insensitive where shown): `^#{1,3} ` in factory/craft and factory/RULES.md; `cancel|withdraw|отмен`; `silence|молчан|not needed|until the report|не нужно`; `owner_role|addressee|выяснит|find out from`; `hunk|not_implemented|outside_diff|implemented|deleted|regression: (yes|no)|в регрессию|blocker`; `refactor|рефактор|30 ?%|50 ?%|blast|радиус`; `merge request|MR|tracker|jira|xray|testrail|zephyr|TMS|external_writes|write_scope|receipt|preview`; `charter|perturb|tried|hypothes|explor`; `xray|testrail|zephyr|azure devops|ADO|TMS` (forge/, count mode, then FACTORY.md -o); `quarantin|карантин|flaky|нестабил`; `blocked_by|liveness|health|pairwise|pairs|automation.selection|roster|framework|bootstrap`; `passport|sets|--since|--extra|--not-asked|escape|history|transcript|stall` (tools/collect); `explor|route|collect|dashboard|Testing|Cost` (data/); `live probe|intended reason|sensitiv|probe`; `proves the mock|mock proves|two rounds|at most two|DEBT-|known-failure`; `"key":"[^"]+"` (knowledge-keys.yaml); worklist.yaml -o `C4-9|C4-6|collect`; owner-words.yaml -o `с чем фабрика|коллектор|дашборд|dashboard`; files matching `паспорт|passport|collect-sets|collect_pack` (forge/).

5. Not done
- Collector set content (S4-209..215) and per-story numbers and alerts (S4-226, S4-227): not opened; the spec and collector card drafts were only matched, not read.
- routes.yaml, bug.md::Origin in full, check-selection.md::How checked, test-code.md and test-case.md (grep only), requirements.md (grep only), free/ask.go, rates.yaml, forge/specs/20261125-forge2-light-factory-spec.md: not opened.
- Russian-language search of forge/worklist.yaml and forge/owner-words.yaml was run for a few topics only (cancel, collect, dashboard, TMS); the brief's two-wording rule for NOWHERE was met in factory/ and forge/FACTORY.md, not for every row in worklist/owner-words.
- The archive plan В1–В30 was used as a map only; its statements were not counted as verdicts.
- No judgment on whether any idea is good, as the brief asks.

## t-10878VHO, slice s5a

**Digest: t-10878VHO, slice s5a-runs-lessons.md (100 rows, S5-001..S5-100)**

**1. Counts** (49 + 22 + 5 + 0 + 2 + 0 + 6 + 16 = 100)
BUILT 49 · PART 22 · SPEC 5 · DROPPED 0 · NOWHERE 2 · UNCHECKED 0 · OLD-CODE 6 · NOT-AN-IDEA 16

The slice file header says "(113)", but the file holds S5-001..S5-100 and I judged those 100 rows. Where a row has several ideas, I gave the worst one. The PART and NOT-AN-IDEA calls are judgement calls.

**2. PART and NOWHERE rows**
- S5-009 (export cases to Azure DevOps or any case manager; cases and autotests not 1:1): not-1:1 is built in `forge/PRINCIPLES.md::Principles` (P17). The export is missing. owner-words (Azure/case-manager record) says "C4-8 not built"; worklist (key C4-8) says dropped. The records conflict. Wordings: Azure, case manager, export.
- S5-016 (one human confirmation for a big action): nearest is `factory/craft/questions-to-person.md::Whether to ask`. The big-action confirmation rule is missing.
- S5-018 (package frozen during a run; defects recorded, not fixed mid-run): `forge/COORDINATOR.md::Measuring runs` has "starts on a fresh package". The no-fix-mid-run rule is missing.
- S5-020 (free arm gets nothing from qa-factory, package, repo): `forge/COORDINATOR.md::Measuring runs` and `factory/RULES.md::Delivery and reporting` ("the run works on a copy"). Free-arm isolation is missing.
- S5-021 (worse row is a finding and a stop; better row gets its cause written): `forge/specs/20261125-forge2-light-factory-spec-part2b.md` (K3 names each worse row). The stop and cause-written rules are missing.
- S5-022 and S5-087 (operator checks every bug and pass by hand, evidence per row): `forge/specs/20261125-forge2-light-factory-spec-part3.md` has a "Checked by hand" report slot. Per-row operator verification is missing.
- S5-027 (hosts are data; floor where a hook point is unproven): `factory/data/hosts/claude-code.yaml` and `codex.yaml` exist. The floor is missing; part3b spec says hook points are re-probed at the next step.
- S5-028 (hook probe forbids only its own marker; reads outcome from disk): re-probe is in part3b. The marker and disk-read method is missing.
- S5-032 (owner's severity rule: minor = rare path): `factory/craft/bug.md::Severity is your call`. The frequency-based minor rule is missing.
- S5-034 (replacing the host prompt by a role file worked on 12 runs): role files in `.claude/agents/*.md` exist. The replace-vs-append method and its result are missing.
- S5-061 (Gradle profile unusable; no cure row): `factory/craft/stand.md::Craft` ("Every block carries its remedy"). A usable test-run profile is missing.
- S5-064 (refused answer gets no receipt; repeated question): `factory/RULES.md::Refusals and doors`. The receipt and answer-window rule is missing.
- S5-071 (critic-stage seam: path plus sha256, restart skeleton): `factory/tools/record/` and `factory/data/record-schema.yaml` exist. Restart skeleton not checked.
- S5-078 (main red; test-start styles unclear): `forge/TESTING.md` ("Pre-push `ci.py` is the early net") covers main red. The test-start style rule is missing.
- S5-082 (idle gaps between sessions unexplained): `factory/RULES.md::Measurement and money` measures friction. Session-gap measurement is missing.
- S5-085 (truth table: bug, gap, owner decides, not bug, not run): `measure/mybooks/truth.yaml` exists. The five-class key was not read.
- S5-088 (stop rule: 8 h ceiling or third stop): as S5-021. Ceiling and third-stop rule are missing.
- S5-090 (table rows a–m): `forge/specs/20261212-comparison-run-spec.md` (keys K1–K6). The a–m row set is not matched.
- S5-091 (ao3 extra rows: mock stated, mobile, onboarding cost; stop at 4th question): `factory/craft/manual-pass.md` covers mock and mobile. The onboarding-cost row and the 4th-question stop are missing.
- S5-092 (reusable measurers, norms.json ratchets): `forge/tools/ratchets.py`, `size_ratchet.py`, `crap_ratchet.py` exist. stage_compare, report_run, scoreboard and norms.json appear only in `forge/archive/recon/` and `forge/calibration.md`.
- S5-094 (plain-agent lane: wall by host counter, tool calls, tokens per card): `factory/tools/dashboard/price.go` exists. Wall by host counter and tool calls per card are missing.

NOWHERE:
- S5-029 (Not in PATH is not "not installed"; exit code fragile on Windows). Searched `exit code|exit-code|exit status|\bPATH\b` over factory/, forge/tools/*.py, forge/*.md, CLAUDE.md, .claude; `not in PATH|installed` over factory/ and part2–4 specs. Hits unrelated.
- S5-038 (ask "why this project" before scouting). Searched `why this project|scout the named project|named project` over factory/, forge/*.md, CLAUDE.md, .claude; Russian `почему проект|разведк|скаут|зачем проект` over owner-words and worklist. Hits unrelated. Positive control: same content-search shape finds "scout" in the same globs.

**3. BUILT, SPEC, DROPPED**
- BUILT:
  - `factory/RULES.md::Writing factory code` "the yardstick is the free agent on that same model": S5-001
  - `forge/PRINCIPLES.md::Principles` P1 "itself decides what is missing and how to fix it": S5-002
  - `factory/craft/red-analysis.md::Look around, then one bug per root cause`: S5-003
  - `factory/craft/bug.md::What makes it a bug` "a suspicion stays a question or an observation": S5-004
  - `factory/RULES.md::Delivery and reporting` "Left with you lists every handed-over item": S5-005
  - `factory/craft/exploration.md::Craft` "where things lie, does it start": S5-006
  - P3 "Commands are launched by code on a stage transition": S5-007
  - P27 "the role owns judgement and outcome": S5-008
  - `factory/craft/onboarding.md::Craft` "Find each topic in the project before you ask": S5-010
  - `CLAUDE.md::Worker duties` "any dispatch with no DoD": S5-011
  - `forge/tools/crap_ratchet.py`, `forge/tools/lint_ratchet.py`: S5-012
  - `factory/craft/stand.md::Craft` "With no stand found, say": S5-014, S5-053
  - `factory/craft/requirements.md::Where the sources are` "Show coverage per source and per change": S5-015, S5-056
  - `forge/COORDINATOR.md::Owner's words and questions` "A task, idea, bug or open owner question": S5-017
  - `forge/COORDINATOR.md::Measuring runs` "never passes it off as the owner's word": S5-019
  - `factory/craft/questions-to-person.md::Questions about requirements` "silence adopts nothing": S5-023
  - `factory/craft/test-doubles.md::Saying what was substituted`, `::Choose: the real side first`: S5-024, S5-025
  - `factory/RULES.md::Continuity between stages` "an unconfirmed one stays": S5-026
  - `factory/craft/manual-pass.md::Craft` "Type as a person types": S5-031
  - `factory/craft/bug.md::What makes it a bug` "the person decides before anything is filed": S5-033
  - `forge/TESTING.md` "Pre-push `ci.py` is the early net": S5-036
  - `CLAUDE.md::Worker duties` "Fix the class": S5-037; "estimate, not verified": S5-040
  - `factory/craft/manual-pass.md::Craft` "executed by agent, no evidence": S5-039
  - `factory/craft/onboarding.md::Craft` "mobile app (platform, driver, app id)": S5-054; "all questions in one ask": S5-057
  - `factory/RULES.md::Refusals and doors` "a refusal never leaves it without a move": S5-058; "a refusal names a command in that role's own permitted set": S5-059; "a person's word without a class is recorded and counted, not refused": S5-066; "nothing is asked of a person for the factory's own defects": S5-067; "the debts named in the report": S5-068; "settles the problem itself before it asks a person": S5-073
  - `factory/RULES.md::Text shown to a person` "code reads back only the offered tokens": S5-060; "a question asked again changes its text": S5-062, S5-065, S5-075; "Everything a person decides at a gate has an executor": S5-076
  - `factory/RULES.md::Delivery and reporting` "rejected, unverified and approved stay three words": S5-063
  - P20 "Code is never the oracle": S5-069
  - `factory/RULES.md::One action, one way, everywhere` "a combined refusal lists every problem": S5-070
  - `factory/RULES.md::Universality across projects` "a new project's value becomes a row": S5-074
  - `.claude/skills/boot-diet/SKILL.md`: S5-079, S5-083
  - `factory/RULES.md::Measurement and money` "two records of the same quantity disagree": S5-089, S5-095
  - `forge/COORDINATOR.md::Measuring runs` "starts on a fresh package": S5-099
- SPEC:
  - S5-013: owner-words goal-document record, "its goal document and work-list record are not opened yet"
  - S5-030: `forge/specs/20261125-forge2-light-factory-spec-part4.md` "`trust_prompts`"
  - S5-084: `forge/specs/20261212-comparison-run-spec.md` "prepared and launched by `arm.py`"
  - S5-086: `forge/specs/20261125-forge2-light-factory-spec-part3b.md` "judged blind by a fresh critic"
  - S5-093: `forge/specs/20261125-forge2-light-factory-spec-part2.md` "answers stop questions only"
- DROPPED: none confirmed (C4-8 worklist record conflicts with owner-words; see S5-009).

**4. OLD-CODE and NOT-AN-IDEA (ids)**
- OLD-CODE: S5-035, S5-055, S5-072, S5-077, S5-080, S5-081
- NOT-AN-IDEA: S5-041–S5-052, S5-096, S5-097, S5-098, S5-100

**5. Trail**
- Read: brief.md and s5a-runs-lessons.md in the scratchpad ideas folder; factory/RULES.md; factory/craft/{manual-pass, onboarding, stand, bug, questions-to-person, requirements, exploration}.md (headed sections); forge/COORDINATOR.md (Owner's words, Journal, Measuring runs, Cost sections); forge/owner-words.yaml (head and windows); .claude/skills/boot-diet/SKILL.md (head).
- Globs: `factory/**`, `forge/**/*.md`, `.claude/**/*.md`, `forge/tools/*`, `measure/**/*.{md,json,py,yaml}`.
- Heading greps: `^#{1,3} ` over factory/craft, factory/RULES.md, CLAUDE.md, forge/COORDINATOR.md.
- Content greps: free agent; Azure/case manager; mock; smoke; exit code/PATH; minor/severity/impossible; focus/typed/walked; conductor/system prompt/append; crap/lint/pyramid; blind/sha256/no-decision-yet/norms.json/stage_compare/scoreboard; trust/installed; main red/pre-push; criteria/judged by; Russian minor/обрыв/мои/не чиним in owner-words and worklist.

**Not done**
- Not opened: forge/FACTORY.md; forge/TESTING.md beyond the matched line; full bodies of owner-words and worklist records (windows only); factory/data/hosts/*.yaml bodies; factory/tools/dashboard; factory/data/record-schema.yaml; measure/mybooks/truth.yaml classes; full comparison spec.
- S5-041–052 and S5-096–100 classed NOT-AN-IDEA from row text, without reading their source notes.
- I did not judge whether any idea is good.

## t-10879VHO, slice s5b

Digest t-10879VHO. Slice: s5b-runs-lessons.md, rows S5-101..S5-200 (100 rows, 13 experiments-retros + 87 run-lessons). Repo C:/QAFactory/forge2-repo. No line numbers used; keys are path::heading or path plus a quoted phrase.

1. COUNTS (sum 100)
BUILT 54 | SPEC 5 | PART 28 | NOWHERE 2 | DROPPED 1 | OLD-CODE 3 | NOT-AN-IDEA 7 | UNCHECKED 0
Worst-of rule used: NOWHERE > UNCHECKED > PART > SPEC > DROPPED > BUILT; OLD-CODE and NOT-AN-IDEA count only when a row has no other idea. Multi-idea rows: S5-131 (DROPPED, OLD-CODE, PART) gives PART; S5-149 (DROPPED, BUILT) gives DROPPED.

2. PART (28), one line per idea, ids grouped
- S5-103 rebuild vs patch ("what is simpler and faster"): there = factory/RULES.md::Minimal code (build order, architecture before code) and an owner word in forge/owner-words.yaml against patching ("заплатками"); missing = the owner's speed/cost comparison and any decision. Searched: rebuild|redesign|проще|заплат|переделк.
- S5-104 what subagent_tokens counts; free tokens not comparable: there = factory/data/dashboard.yaml::col_agents ("Subagents"), factory/tools/dashboard/capture.go (subagent rows, Unmeasured); missing = stated meaning of the subagent count and a comparison rule for free tokens. Searched: subagent|cache_read|quadratic in factory/.
- S5-106 items not hand-checked (Dim mode, swallowed errors) need an autotest: there = forge/specs/20261125-forge2-light-factory-spec-part2.md ("Not hand-checked ... `unknown` with `why`"); missing = the autotest. Searched: Dim mode|swallow.
- S5-107 rows a new factory ratchets against: there = forge/FACTORY.md::11 "Числа и где они записаны" and forge/FACTORY.md::15; missing = the ratchet rows. Searched: ratchet|baseline|norm in forge/ (hits unrelated).
- S5-109 mock phase 1 not built; double answers not from product code: there = factory/craft/test-doubles.md::Where each answer comes from; missing = the mock system (factory/craft/test-doubles.md::The project's mock system is only a heading) and its live proof. Searched: craft headings, mock|double.
- S5-110 new repository for forge2 and eval/test shape for protection: there = this repository (forge2-repo); missing = the eval/test shape. Searched: репозитор in owner-words, new repo in worklist.yaml.
- S5-111 hosts Copilot and Antigravity; hook-twin floor for ~20 guard classes: there = factory/data/hosts/claude-code.yaml, factory/data/hosts/codex.yaml; missing = Copilot and Antigravity host rows and the hook-twin survey. Searched: copilot|antigravity in factory/, forge/*.md, forge/specs.
- S5-113 which obstacles belong to roles and which to forge code: there = forge/COORDINATOR.md::Journal, sessions and retro (retro.py write, a reason per counter); missing = the role/forge split. Session-retro skill not read.
- S5-114, S5-115 context cost = turns x context, quadratic per request: there = factory/RULES.md::Measurement and money ("the turn carries its full context cost"); missing = per-request quadratic accounting and the turns-between-dispatches measure. Searched: quadratic|context cost.
- S5-118 scout fixed prompt and tool-schema size: there = factory/RULES.md::Writing factory code (start-load rule, "tool: none yet"; stage_start_load not set); missing = a measured start-load number.
- S5-119 tests are a small share of wall time: there = forge/FACTORY.md::15 (item 11, "Сравниваем время и расход"); missing = per-phase split (tests vs role turns).
- S5-130 cost levers (critic return by message cheaper than a new round; read-whole): there = CLAUDE.md::Worker duties ("Trim output before it enters your context"); missing = the return-by-message path (SendMessage appears only in forge/specs/20261219-free-road-safety-hook-n1b-draft.md) and the lever list. Searched: sendmessage|resumed turn|fresh turn in factory/, forge/, .claude/.
- S5-131 owner decision (no cheap role model; do not cut turns.window; no precheck rules): model half DROPPED (see 4); turns.window OLD-CODE; "no precheck rules" has no hit, nearest is factory/RULES.md::Minimal code (first question). Searched: turns.window|precheck|pre-check in factory/, forge process files, CLAUDE.md, .claude/.
- S5-135 process tax (docs commits per package commit; backlog rows): there = forge/COORDINATOR.md::Cost of a mechanism and carry verdicts ("what complying costs per use and who pays"); missing = any commit-ratio or backlog-count measure. Searched: process tax|commit ratio|docs commits|backlog rows: no hits.
- S5-136, S5-163 dispatcher defects (silent edge, Lead amendment): there = forge/COORDINATOR.md::Dispatch form ("A silent edge is the dispatcher's defect"); missing = the refusing gate (the text itself says "tool: none yet") and the Lead-amendment class.
- S5-143 analyse fixes for architecturally wrong places, metric per feature: there = CLAUDE.md::Worker duties ("Fix the class"); missing = the architectural analysis and per-feature metric. Searched: fix-of-fix|architecturally wrong|fragil in factory/, forge/, .claude/, CLAUDE.md.
- S5-152, S5-198 stand build identity; identity registry and S0 probe: there = factory/craft/stand.md::Craft ("when identity matters and nothing establishes it, ask"); missing = the three-option message to the person (redeploy / test what is there / stop) and the identity registry and probe. Searched: identity registry|identity probe: no hits.
- S5-160 repeat spend and slowness: there = factory/RULES.md::Writing factory code ("added tersely: every run pays for it"); missing = a repeat-spend check.
- S5-174, S5-189 tokens an agent spends running tests: there = factory/RULES.md::Measurement and money ("Friction with the factory's own code is measured on every run"); missing = a per-role token number for test runs. Searched: per-role|tokens an agent spent in factory/, forge/, .claude/.
- S5-191 paired protocol (12+ pairs, sum(new)/sum(base) <= 0.50): there = forge/specs/20261212-comparison-run-spec.md::7 Forks (Q2, "at least 2 fresh runs per arm"); missing = the 12-pair count and the ratio threshold. Searched: 0.50|12 pairs|sum\(new\); the only "12 pairs" hits are apply-tests in forge/specs/20261212-page-specs-lead-rulings.md (unrelated).
- S5-193 before/after of the rules walk on fix-of-fix rate: there = factory/RULES.md::Measurement and money ("the affected role's code friction on a live run, before and after"); missing = the fix-of-fix base and walk measure.
- S5-194 every ladder rung (3 and 5) has an executor: there = forge/PRINCIPLES.md::Principles P19 (rungs); missing = a per-rung executor check. Searched: B-227|rung in forge/ worklist and FACTORY; B-227 not in worklist.yaml.
- S5-197 name Forge unconfirmed; redesign R-1..R-7 and full run: there = factory/ package and forge/BOOT.md ("what forge 2 builds"); missing = owner name confirmation (no hit in owner-words for a name of Forge) and a redesign record.
- S5-200 golden/driver tests not proven live (FR-33, gate_repair): there = forge/FACTORY.md::15 ("вручную показываем" acceptance before code), PRINCIPLES P19; missing = a live-proof rule for tool tests; FR-33 appears only as a carry id in forge/COORDINATOR.md. Searched: gate_repair|FR-33|live.

3. NOWHERE (2)
- S5-167 most fragile features by fix count (fragility index): searched fragil, fix-of-fix, fix of fix, architecturally wrong in factory/, forge/*.md, forge/specs, .claude/, CLAUDE.md, and the light-factory plan in forge/archive/. Only craft text hits ("fragil" in factory/craft/automate.md and check-selection.md), no index.
- S5-192 cost of sequential S5 on a big story; condition for returning to parallel windows: searched sequential (s5|run|story), parallel windows in forge/*.md, forge/specs, forge/worklist.yaml, the light-factory plan. No measure. Note: parallel windows is DROPPED (forge/specs/20261125-forge2-light-factory-spec-part3b.md, "Dropped (reason)... parallel windows (ruling К)"), which covers the mechanism, not the measurement.

4. DROPPED (1)
- S5-149 "roles on Sonnet or Terra, never Haiku" -> forge/PRINCIPLES.md::Principles P7 "W-399JGZ, which replaced 'Sonnet or Terra; Haiku nowhere'". Second idea BUILT: factory/RULES.md::Writing factory code "a fix that holds only on a stronger model".

5. SPEC (5)
- S5-101 cost of either arm -> forge/FACTORY.md::15 "Польза оправдывает стоимость" ("Для времени и цены ориентир — в пределах двукратного расхода свободного агента"); also forge/specs/20261212-cost-per-ticket-spec.md.
- S5-102 spread of repeated runs -> forge/specs/20261212-comparison-run-spec.md::7 Forks Q2 ("at least 2 fresh runs per arm"); forge/FACTORY.md::15 "Как доказываем успех фабрики" ("Два прогона фабрики ... одинаковый вердикт доставки").
- S5-105 live proof L1-L6 -> forge/FACTORY.md::15 "Как доказываем успех фабрики" ("вручную показываем по действующим спекам"); no L1-L6 naming found.
- S5-112 blind evaluator on ao3 -> forge/specs/20261125-forge2-light-factory-spec-part2b.md ("blind evaluation as LR2-1"); forge/FACTORY.md::15 ("Слепая оценка").
- S5-190 free-agent one-prompt baseline -> forge/FACTORY.md::15 ("Для свободного запроса то же меряет сравнение свободного пути (C4-7)"); arms in forge/specs/20261212-comparison-run-spec.md.

6. BUILT (54), quote and ids
- factory/RULES.md::Measurement and money "judged by the LLM spend it removes": S5-137, S5-168, S5-169, S5-170, S5-171, S5-172, S5-173.
- factory/RULES.md::Measurement and money "Friction with the factory's own code is measured on every run": S5-121, S5-125, S5-175.
- factory/RULES.md::Measurement and money "a count of refusals is not a count of defects": S5-126.
- factory/RULES.md::Measurement and money "A story's spend is the sessions its own journal names": S5-128.
- factory/RULES.md::Measurement and money "the report names the authoritative one, prints the gap": S5-185.
- factory/data/rates.yaml (cache_read rates) and factory/data/dashboard.yaml ("Hot-cache share"): S5-116.
- CLAUDE.md::Worker duties "A claim needs a measurement": S5-129. "A measured number in a norm or report carries its counting carrier": S5-176.
- forge/PRINCIPLES.md::Principles P18 "Equality of two independent sources is the check of our accounting": S5-146, S5-153; P18 "Money is never written into repository files": S5-182.
- factory/RULES.md::Delivery and reporting "the default owner may not be `product`": S5-123.
- factory/RULES.md::Contracts between code and roles "A detector never reads a person's or a role's wording": S5-127.
- CLAUDE.md::Worker duties "Locally run only the narrow test target": S5-124; "full sets run on CI, never on this machine": S5-133; "measure before optimizing": S5-132.
- forge/PRINCIPLES.md::Principles P27 "Code owns data, the role owns judgement": S5-138. Contracts "A script's output shape is as much a contract": S5-139.
- factory/RULES.md::Text shown to a person "a gate is a decision before the last stage": S5-140.
- factory/RULES.md::Writing factory code "is never written through a heredoc" and CLAUDE.md "A backslash is written with Edit or Write": S5-141.
- forge/COORDINATOR.md::Acceptance "No tails" "is fixed in the same round by default": S5-142.
- CLAUDE.md "One experiment before machinery": S5-144. P31 "the same action has one implementation": S5-145. P19 "decided bottom-up through the pyramid": S5-147. P20 "Code is never the oracle", P5 "An LLM agent is not a read source": S5-148.
- P1 "Code helps a role and never hinders or replaces it": S5-150, S5-177. P3 "Commands are launched by code": S5-178 (with Continuity "reuse applicable results").
- factory/RULES.md::Refusals and doors "every ban names its door": S5-151, S5-155.
- P4 "so that nothing is lost": S5-154. P9 "in human language, with no internal names": S5-156. P11 "code that makes a stage dearer is a defect": S5-159.
- factory/RULES.md::One action, one way, everywhere "A change finds its twins": S5-157. Continuity "an unknown never becomes a pass": S5-158.
- factory/RULES.md::Universality across projects "Open variety is a role's judgment": S5-161, S5-180.
- CLAUDE.md "Fix the class": S5-162. factory/RULES.md::Writing factory code "Every fix goes to the root cause": S5-166.
- forge/COORDINATOR.md::Acceptance "A test that fails only under load is a defect of the test": S5-164. factory/RULES.md::Writing factory code "writes line-buffered": S5-165.
- CLAUDE.md "Roll a probe back by a byte copy": S5-179.
- factory/RULES.md::Identity and evidence "Evidence of execution is not evidence of coverage": S5-181.
- CLAUDE.md "valid only after reading through its status line": S5-188.
- forge/COORDINATOR.md::Owner's words and questions "put on her list as a work-list record": S5-195. forge/tools/worklist.py module docstring "fixes the date of view, line, set": S5-196.
- BUILT ids complete: 116, 121, 123, 124, 125, 126, 127, 128, 129, 132, 133, 137, 138, 139, 140, 141, 142, 144, 145, 146, 147, 148, 150, 151, 153, 154, 155, 156, 157, 158, 159, 161, 162, 164, 165, 166, 168-173, 175-182, 185, 188, 195, 196 (prefix S5-).

7. OLD-CODE (3): S5-108 (conductor prompt replace pilot), S5-183 (scribe card vs charter contradiction), S5-199 (judge on/off comparison; the judge service, P6).
NOT-AN-IDEA (7): S5-117, S5-120, S5-122, S5-134, S5-184, S5-186, S5-187.

Trail
- Read: C:/Users/i_mas/AppData/Local/Temp/claude/s/998340379155/scratchpad/ideas/brief.md; .../ideas/s5b-runs-lessons.md; factory/RULES.md; forge/PRINCIPLES.md; forge/COORDINATOR.md (lines 6-14 and the Owner's words to Dispatch form sections); forge/FACTORY.md (section 11 and section 15); factory/craft/stand.md (grep only).
- Glob: factory/**, forge/**/*.md, .claude/**/*.md. Grep headings: factory/craft/*.md, factory/RULES.md, factory/START.md; forge/COORDINATOR.md, PRINCIPLES.md, FACTORY.md, BOOT.md.
- Content greps (-o windows): the terms quoted per row above; owner-words.yaml with Russian terms (проще, заплат, дешев, Haiku, дирижёр, переделк, репозитор, чини, идентичн, назван); worklist.yaml and worklist.py (date, live proof, rebuild, B-227, fragil); archive light-factory plan (fragil|fix-of-fix|sequential|parallel windows|precheck|turns.window|Haiku); comparison-run-spec and cost-per-ticket-spec (heading and keyword greps).
- CLAUDE.md quotes are taken from the CLAUDE.md text in my context, not re-read with the Read tool.

Not done
- Session-retro and evidence skills (.claude/skills/*) not read; S5-113 judged from COORDINATOR only.
- owner-words.yaml and worklist.yaml were searched with -o windows and head limits, not exhaustively; more Russian hits may exist beyond the limits (rebuild, undated rows, name Forge).
- forge/archive/ searched only for 4 terms in the light-factory plan; decided drops for PART rows were not walked in other archive files. Old-forge carriers named in the slice (plans/*.md) are not in this repo and were not searched.
- Craft pages read by heading and by grep only, not in full; factory/tools code read by grep only.
- Spec parts cited by file and quoted sentence; headings not extracted for the forge2-light-factory-spec-part2 and part2b entries.
- No merits judged; verdicts are presence/absence only.

## t-10880VHO, slice s6a

Digest t-10880VHO, slice s6a-piles-gates.md (132 rows: S6-001..S6-089 piles, S6-090..S6-132 frozen backlog). Repo: C:/QAFactory/forge2-repo. Read-only.

1. COUNTS (sum 132)
BUILT 75 | PART 40 | OLD-CODE 9 | NOWHERE 2 | SPEC 2 | DROPPED 0 | NOT-AN-IDEA 4 | UNCHECKED 0
Row verdict = worst of its ideas, order NOWHERE > UNCHECKED > PART > SPEC > DROPPED > OLD-CODE > NOT-AN-IDEA > BUILT. Status, count or record parts of multi-idea rows (c-, p-, d-, e-) are not ideas and were not counted.
Note: the slice header says "frozen-backlog (72)", but the file has 43 rows (S6-090..S6-132); 89+43 = 132 matches the dispatch.

2. PART (40), one line per idea group
- S6-002 stand/device second instance asked once, recorded, never re-asked -> have factory/craft/stand.md::Craft ("Another stand in place of the one a check names"), onboarding.md first need; missing: device rule, never-re-ask for a second instance. Wordings: "other stand|another stand|first need|asked once" (factory), "device" (owner-words).
- S6-008 never promise or try what is known impossible -> have craft/manual-pass.md::Craft ("A step impossible in the product is never worked around"), levels.md "lower level: impossible, <why>"; missing: the do-not-promise rule. Wordings: "impossib|cannot be done|known in advance" (factory).
- S6-009 calling a role only for bureaucracy is too costly -> have COORDINATOR::Cost of a mechanism ("what complying costs per use and who pays"); missing: rule on role calls for procedure. Wordings: "bureaucra|ceremon" (factory), COORDINATOR read in full.
- S6-015 P5 unreachable = default gap, one decision covers its class -> have RULES::Refusals and doors ("unreachable ... is a reported gap"); missing: "one decision covers its class".
- S6-024 page size limit may be exceeded when rules demand -> have RULES::Writing factory code ("a size cap is never the reason a document is split"); missing: the exceed-when-rules clause.
- S6-028 one architecture for no-code and one-side runs -> have FACTORY.md §15 item 9 ("Разные способы засчитываются по одним критериям"); missing: one architecture. Wordings: "no-code|no code|one-side|pre-code|without code" (factory, forge), "без кода|одной стороны" (worklist, owner-words).
- S6-033, S6-041 one catalog row per knowledge fact (key, about, store, ask_when, derive) -> have factory/data/knowledge-keys.yaml (keys with default, absent_means, source_must_be, since); missing: ask_when and derive fields.
- S6-034, S6-042 told-before-work: refusal names its requirement row id -> have RULES::Refusals and doors (door named); missing: requirement row id in refusals. Wording: "row id" (factory).
- S6-036 execution-probes: one runner predicate, config_sha by profile -> have craft/test-code.md::Craft (probe rule, line 13); missing: runner predicate; config_sha is NOWHERE, see S6-087.
- S6-044 probe works in any language, one runner definition -> have craft/test-code.md::Craft probe rule; missing: one runner definition.
- S6-037, S6-045 pre-code: runs without code, one side, as before; assumptions register -> have FACTORY.md §15 item 9 (manual walk before code); spec 20261126-forge2-light-factory-spec-part6.md line 47 (assumptions row, "Допущения показываем на запланированных остановках"); missing: one scheme for no-code and one-side runs.
- S6-085 pre-code PC2-1 open forks -> fork, reported as fork: the pre-code scheme is not in forge2-repo (see S6-037); the forks' text was not searched.
- S6-054 exploratory: qa-explore, coverage matrix, charters -> have craft/exploration.md::Craft ("first look"); missing: coverage matrix, charters. Wordings: "coverage matrix|charter" (factory).
- S6-061 live proofs on unfamiliar and non-Python projects -> have FACTORY.md §15 item 5 ("проверяется на незнакомом маршруте"); missing: non-Python.
- S6-069 speed-cost: S0-S4 twice cheaper and faster -> have RULES::Measurement (LLM spend before and after), FACTORY.md §15 item 11 (within 2x of a free agent); missing: the "twice cheaper than before" target.
- S6-070 stand-and-sources: HTTP errors read correctly, one stand identity, Jira via API -> have RULES::Refusals and doors (read through the tracker's API), craft/api-and-contract.md (HTTP contract); missing: HTTP error reading rule, one stand identity. Wording: "HTTP|status code|Jira" (factory).
- S6-075 onboarding-hooks: guard knows shell bypass and hard links; one test-file definition -> have forge/hooks/foreign_write.py (symlink, junction), RULES::Refusals line 15; missing: hard links and shell bypass (grep of forge/hooks: "hard link|shell bypass" none); one test-file definition.
- S6-082 e01 CLI-only or desktop-only project, recorder cannot reach surface -> have craft/manual-pass.md::Craft ("A missing capability is an environment gap"); missing: owner word (fork).
- S6-083 e02 TR5-5 two roads to observation registry or one -> have P31 and RULES::One action, one way, everywhere; the fork itself is open (fork, no owner word).
- S6-086 e05 default-login question price and text (PK2-7, PK2-8) -> have onboarding.md::Craft ("Ask only what any task of this project will need"); missing: default-login question; fork for owner.
- S6-096 A07 restart of a closed stage needs human word with reasons -> have FACTORY.md §5 (automatic restart twice with answers); missing: human-word rule for a closed-story restart.
- S6-099 A10 toolchain answer probed at onboarding, applied on approval -> have onboarding.md::Craft commands topic (find and record); FACTORY.md §8 says the factory changes no environment setting; missing: propose-and-apply-on-approval.
- S6-100 A11 onboarding asks before pulling any project rule -> have onboarding.md::Craft ("Find each topic in the project before you ask") and FACTORY.md §7 ("Практика проекта принимается, а не копируется", read without asking); missing: confirm-before-pull rule.
- S6-102 A13 critic gets only finished chunks -> have COORDINATOR::Critic gate and Acceptance line 16 (critic on large diffs); missing: the finished-chunks-only rule.
- S6-105, S6-127 A16 and TH16 manual and baseline route first-class, not before comparison run -> have craft/manual-pass.md (page exists), regression.md::Craft (baseline); missing: sequencing "not before comparison run".
- S6-106 A17 baseline before: think through all scenarios, not before release -> have craft/regression.md::Craft ("Sort every red against a named baseline run"); missing: the scenario-planning rule.
- S6-108 A19 unreadable test report not shown to human; code tries all readers -> have RULES::Universality ("test places are project word"); missing: the reader-retry rule.
- S6-110 A21 reinstall deletes technical data, task data stays, retired/<date> -> have factory/tools/install/swap.go (reinstall "this deletes it"); missing: task data kept and retired/<date>. Wording: "retir|reinstall" (factory).
- S6-111 A22 dashboard accumulates, per-agent and per-stage tabs -> have factory/tools/dashboard/page.go (stage table, tabs); missing: per-agent tab and "old artifacts are not a defect".
- S6-113 TH02 hardcoded language/tool moved to data -> have RULES::Universality ("Closed variety lives in data", marked "in part"); missing: the rest of the sites.
- S6-120 TH09 liveness, stale revision, locks, projection staleness -> have RULES::Continuity (producer/reader), FACTORY.md §10 (stand in unknown state); missing: liveness, locks, staleness rule.
- S6-123 TH12 stand identity, login, build version, baseline -> have craft/onboarding.md stands topic (version or build, sign-in by role); missing: stand baseline.
- S6-125 TH14 Windows CRLF, console encoding, 8.3 paths -> have factory/tools/free/ask.go::questionFile (8.3 name fix, line 295); missing: CRLF and console-encoding rule.
- S6-130 M01 live acceptance of Android/iOS adapters, playwright-cli, OS matrix -> have onboarding.md::Craft surfaces (mobile platform, driver, app id); missing: live adapter acceptance, OS matrix.
- S6-131 M02 automation layer not tied to pytest -> have RULES::Universality (tool names partly in data); missing: adapter_id and test_marker data.
- S6-132 M03 check-is-live for non-Python tests, JUnit failure site -> have craft/test-code.md::Craft probe (language-neutral wording); missing: non-Python failure-site reading.

3. NOWHERE (2)
- S6-005 live runs are the last stage like UAT; blockers must not reach them. Searched: "UAT|last stage|live run|blocker" (factory, forge/COORDINATOR.md); "\buat\b|последн.{0,12}этап|живые прогоны" (owner-words.yaml); "UAT|живые прогоны" (forge/archive/20261125-forge2-light-factory-plan.md). Only hit: archive plan line 162, a carry-table row, which is a mention, not a decision.
- S6-087 e06 config_sha by profile; enabling waits for owner word. Searched: "config_sha|config hash|profile projection" (factory/**, forge/*.md, owner-words.yaml, worklist.yaml, archive plan). Only mentions in forge/archive/recon/20261125-forge2-recon-piles.md, forge/specs/20261216-free-stages-plan-amend.md and forge/specs/recon/20261222-t-10785IMT-six-packages-map.md; the two specs were not opened.

4. SPEC (2)
- S6-084 e03 live proofs L1-L6 wait for a stand -> forge/FACTORY.md::10 Стенд "проверка, которой нужен именно занятый стенд, ждёт".
- S6-088 e07 no measurable bar for beating the free agent -> forge/FACTORY.md::15 item 10 "достигает как минимум результата свободного агента".

5. BUILT (75), compact
- forge/PRINCIPLES.md::P<n>: 003 (P7), 010 (P1), 011 (P2), 012 (P22), 047 (P22), 013 (P13), 014 (P15), 016 (P20), 017 (P27), 018 (P31), 019 (P21), 020 (P16/P17), 021 (P26), 022 (P29/P30), 023 (P24), 097 (P17), 098 (P19), 109 (P1-P15).
- factory/RULES.md::Refusals and doors: 001, 091, 094, 118, 124.
- factory/RULES.md::Universality across projects: 004, 031, 039, 077, 081, 107.
- factory/RULES.md::Measurement and money: 030, 035, 114, 117, 121.
- factory/RULES.md::Delivery and reporting: 043, 067, 095, 116.
- factory/RULES.md::Text shown to a person: 055, 072, 115.
- factory/RULES.md::Writing factory code: 006 ("Every fix goes to the root cause"), 068, 079.
- factory/RULES.md::One action, one way, everywhere: 018, 078, 093, 101, 112.
- factory/RULES.md::Minimal code: 032. RULES::Continuity between stages: 104.
- forge/COORDINATOR.md: 007 (Delegation and roles, "Fix the class"), 026 (Parallel writers, "six writing builders"), 029, 060, 064 (Delegation and roles), 074 (Acceptance, batch), 103 (Journal, retro), 119 (Acceptance, load), 126 (Dispatch form), 128 (Acceptance, No tails), 129 (Owner's words).
- factory/craft: 025, 062, 092 (onboarding.md::Craft); 027 (manual-pass.md, "Type as a person types"); 038, 040, 046, 090, 122 (test-code.md, probe); 053 (report.md); 057 (impact-analysis.md); 065 (regression.md); 097 (test-case.md); 098 (levels.md).
- factory/tools: 049 (tools/collect/collect.go), 050 (tools/dashboard/price.go).

6. OLD-CODE (9): 048 (codex branch port), 051 (driver-controller), 052 (driver-hosts), 056 (github move), 058 (hotfix-12586), 059 (kb pages), 063 (package-ci repair; the flaky-test idea is BUILT COORDINATOR Acceptance line 12), 066 (release-next), 073 (rules-debt gate migration; "unknown never passes" is BUILT RULES::Continuity line 101).

7. NOT-AN-IDEA (4): 071 (_template), 076 (folder count), 080 (d04 status lag), 089 (e08, missing mark in an old file).

Caveats: many RULES lines carry "(tool: none yet)", so BUILT means the rule text exists, not that code enforces it. The slice's source paths (plans/piles/..., docs/...) are old-repo paths and do not exist in forge2-repo; verdicts rest on idea-level search. DROPPED = 0: no drop search per row was run.

Trail: Glob factory/**, forge/*, forge/hooks; Grep headings in factory/craft, factory/RULES.md, forge/PRINCIPLES.md, forge/COORDINATOR.md, forge/FACTORY.md; Grep on factory/** for stuck|silent halt|parallel|typed|no-code|one-side|pre-code|impossib|bureaucra|10 core|first need|asked again|answer registry|UAT|last stage|live run|baseline|status code|http|retir|reinstall|CRLF|8.3|config_sha|row id|ask_when; on forge/hooks for symlink|hard link|shell bypass; on owner-words.yaml and worklist.yaml for "без кода|одной стороны|UAT|последнего этап|стенд|device|config_sha"; on forge/archive/20261125-forge2-light-factory-plan.md for UAT|pre-code|config_sha; on forge/specs for "допущ|единой архитектур|assumption register" and "assumptions" in spec-part6. Files read: brief.md, s6a-piles-gates.md, factory/RULES.md (full), forge/COORDINATOR.md (full), forge/FACTORY.md §5, §7, §8, §10, §15 (lines 154-197, 251-300, 367-390), forge/PRINCIPLES.md (grep of P1-P32), factory/craft/manual-pass.md (lines 9-23), factory/craft/onboarding.md (lines 6-27), factory/craft/regression.md (lines 26-33), factory/data/knowledge-keys.yaml (head), forge/archive/20261125-forge2-light-factory-plan.md (lines 150-162), factory/tools/free/ask.go (lines 294-296), forge/owner-words.yaml (targeted windows only).

Not done: per-row drop search in worklist.yaml and owner-words.yaml (DROPPED not established); forge/owner-words.yaml and worklist.yaml were searched by pattern, not read per row; craft pages other than the lines named were not read in full; .claude/agents and .claude/skills were not read; forge/specs/20261125-forge2-light-factory-spec-part*.md were not opened (one assumptions hit in part6 only); the two specs named under S6-087 were not opened; the Go code was grep-only; the old pile README files were not reachable in this repo.

## t-10881VHO, slice s6b

DIGEST t-10881VHO, slice s6b-piles-gates.md (133 rows: S6-133..S6-265). Read-only.

1. COUNTS (sum 133)
BUILT 64 | PART 35 | NOWHERE 12 | DROPPED 7 | OLD-CODE 7 | NOT-AN-IDEA 7 | UNCHECKED 1 | SPEC 0

Mixed rows: one verdict per idea, worst counts; OLD-CODE ideas are excluded from the worst (my convention). Order used: NOWHERE > UNCHECKED > PART > DROPPED > BUILT. Rows marked (heading) were judged from a file heading only, text not opened.

2. PART (id: idea; what is there; what is missing; wordings)
- S6-133 non-pytest run: there = automate.md (pytest named only as example, "never the rule"), RULES.md::Universality; missing = runner-neutral run path (node-id/rootdir is OLD-CODE). Wordings: pytest|runner.
- S6-135 cases export in project's own form after gate B: there = craft/test-case.md::Craft "whose form it takes"; missing = any export step. Wordings: TestRail|Xray|Allure|Zephyr|Qase|экспорт|выгруж (forge).
- S6-139 monorepo + nested red-probe sandbox: there = RULES.md::Delivery "a project may sit in a subfolder of a git repository"; missing = nested red-probe sandbox (craft/regression.md mentions "sandbox", not opened).
- S6-140 ticket key forms beyond Jira; glab/gh-only delivery: there = onboarding.md::Craft `sources` (asks ticket key form), RULES::Universality "tracker key forms"; missing = key-form table (knowledge-keys.yaml has none), delivery limit.
- S6-142 Jira wiki markup on write, attachment policy, VCS auth-loss: there = requirements.md::Where the sources are (reads attachments); missing = write-side markup, attachment policy on write, auth-loss twin. Wordings: wiki markup|attachment|auth.
- S6-144 human manual verification producer: there = data/record-schema.yaml mode enum (manual, person), manual-pass.md (agent walk); missing = writer of human results. Wordings: manual_human|manual-human|run-report.
- S6-145 Codex native context and liveness: there = data/hosts/codex.yaml; missing = any liveness/context field (grep liveness|native|context: none in codex.yaml).
- S6-152 test-path marker list (owner decision): there = RULES::Universality (test-file markers in a data table); missing = the table and its key (knowledge-keys.yaml has keys commands, stand, secret_patterns, areas only).
- S6-153 what may leave in a report: there = knowledge-keys `secret_patterns` (source must be person), data/secret-patterns.yaml; missing = rule for product data beyond secrets.
- S6-154 "waiting" label in Jira: there = RULES::Delivery "a tracker the project keeps is an outward write ... waiting for the person's permission"; missing = label rule.
- S6-158 stage set S0-S9, 12 roles, gates A/B: there = data/stages.yaml (six stages: sources, product, plan, tests, reds, report), five role files in .claude/agents; missing = recorded decision on keeping S0-S9 and 12 roles.
- S6-160 team of 2-3 developers, GitLab version: there = onboarding.md::Craft `delivery`, `team_rules`; missing = team-size and version question.
- S6-162 unfulfillable Then / mixed outcomes in one case: there = report.md::What counts as proven (heading), RULES::Identity and evidence; missing = rule splitting a mixed-outcome case.
- S6-173 weak evidence level, evidence files dropped: there = test-doubles.md::Saying what was substituted ("checked only on a mock"); missing = evidence files travelling with delivery (report.md::Where the work lives, not opened).
- S6-174 obsolete or low-value pins: there = test-code.md::How checked ("sees what a lower test sees, is a finding"); missing = obsolete-pin removal rule.
- S6-179 configured artifact root ignored: there = RULES::Delivery "resolved through the factory's one path resolver"; missing = verified resolver (factory/tools/paths not opened).
- S6-181 login/profile per test adapter (Playwright): there = onboarding.md::Craft `autotest_rules`, `stands` (sign-in scheme by role); missing = capability per test adapter. Wordings: Playwright|adapter (only host_adapter hits).
- S6-182 test-path markers per project: same as S6-152.
- S6-197 gate B "what you approve" line; gate A four documents vs two: there = questions-to-person.md::How to ask (one form); missing = gate-level approval line and document-count rule. Wordings: approve|what you approve|four documents|two documents (gate-rules.yaml: none).
- S6-201 role start load over ceilings: there = RULES::Writing factory code "one number per role, summed in tokens, under one threshold" (tool: none yet, stage_start_load not set); missing = threshold.
- S6-202 extra turns from forms: there = RULES::Measurement "a turn is friction when our code returns a traceback"; missing = measurement tool for forms turns.
- S6-204 extra dispatch from two gate passes: there = RULES::Writing factory code "extra critic iterations are a missing self-check"; missing = pass counter.
- S6-205 cost of calls, test counts, slowest files: there = automate.md::How many tests (count only); missing = wall-time and slowest-file measurement; run-py.cmd cost is OLD-CODE.
- S6-207 pile leftovers without executor, no status command: there = COORDINATOR.md accept note "dropped: <what> -- <why>", worklist owner field; missing = status command, executor per pile.
- S6-211 journal id range for parallel branch: there = COORDINATOR.md collision rule (journal.py open prints it, counts as two tasks); missing = id-range door.
- S6-212 exams after role-file edits: there = CLAUDE.md::Worker duties "One verification run after your last edit"; missing = exam of role files (not opened).
- S6-215 tests red on release base, long functions: there = RULES::Writing factory code "with a case that fails without it"; missing = rule against long functions.
- S6-216 spec contradictions, doc debts: there = RULES::Changing the factory "names ... the invariants it touches"; missing = contradiction check.
- S6-222 generated text / doc drift: there = RULES::Changing the factory "a producer and its readers change in one commit"; missing = drift check.
- S6-245 speed-up items into our release: there = CLAUDE.md::Worker duties "Engineering over perfection"; missing = release list.
- S6-246 screenshots kept out of repo, tester reads them: there = manual-pass.md::Craft (screenshot as evidence); missing = rule keeping evidence out of the repository.
- S6-249 HP1 "first phase": there = data/hosts/*.yaml; missing = phase boundary mapping.
- S6-252 cap raise if it does not fit (TBW): there = CLAUDE.md::Worker duties size caps and "decomposable"; missing = raise path.
- S6-253 and S6-254 start load, cut or raise limits (RC1-14): same as S6-201.

3. NOWHERE (two wordings and files)
- S6-136 build as witness, no commit on red build: "red build|build is red|witness" in factory (none); forge (only CI canon witness, not a build gate).
- S6-137 several stories at once, branch/worktree per story: "several stories|per story|worktree per|parallel stor" in factory (none); forge worktrees are for forge builders only.
- S6-138 preparatory-story mode asked at gate A: "preparatory|preparation story|no implementation|prep story" in factory (none).
- S6-141 CI-triggered run, per-story concurrency, lock, label: "CI-triggered|per-story|concurren|lock" in factory (only app-level concurrency in craft/test-design.md and Go code).
- S6-143 team report skill, weekly analytics, KB publication: "weekly|analytics|knowledge base|publish|team report" in factory (none for weekly or team report).
- S6-146 jev judgments ticket_degenerate, PII: "degenerat|PII|personal data" in factory; PII masking only (test-data.md, manual-pass.md); no degenerate-ticket judgment.
- S6-147 TMS export (TestRail, Xray, Allure, Zephyr, Qase): factory 0 hits; forge worklist MAN-8 (Zephyr read-only, done); archive plan "never asked" is a mention, not a decided drop. Positive control: same grep hits archive/recon.
- S6-151 D-02..D-05 open questions: "typesafe|0.35|cost target" in forge owner-words, worklist, COORDINATOR, PRINCIPLES, FACTORY (none).
- S6-155 owner decision R-2 Q10: "R-2 Q10|R-2" in owner-words, worklist (only AR-27 matches).
- S6-157 past owner decisions D-0025..D-0028: "D-0025|D-0028" in owner-words, worklist (none).
- S6-164 story size XXL and case ceiling: "estimate|story size|XXL" in factory: no size class; levels.md::Craft says "no case ceiling by story size applies" (the ceiling part is DROPPED by that text; the XXL sizing part is NOWHERE; row = NOWHERE).
- S6-244 story estimate problem into next release: "estimate|story size|оценк стори" in factory (impact-analysis "estimate" is change impact, not story sizing).

4. UNCHECKED
- S6-203 test and canon wall time (canon 6.5 h): wall-time wording not searched in factory.

5. BUILT (compact; place "quote")
- S6-134, S6-159 -> craft/onboarding.md::Outcome "before its first request"; craft/questions-to-person.md::Questions about requirements "show them how it was BEFORE and how it is NOW"
- S6-156 -> craft/onboarding.md::Craft `surfaces`, `sources` (asks platform, tracker)
- S6-163 -> RULES.md::Delivery and reporting "a skip because the product lacks what a requirement demands"
- S6-165 -> craft/bug.md::Stale open bugs "The expectation comes from the requirement source"
- S6-166 -> craft/requirements.md::Where bugs hide in the sources "a later comment or developer note is a normative reading"
- S6-167, S6-168 -> craft/check-selection.md::Reuse, norms and disagreement (heading); craft/test-case.md::The start and the preconditions (heading) + stand.md
- S6-169 -> craft/test-design.md::Boundary values "at each edge of the range, three values"
- S6-170 -> craft/levels.md::Craft (heading) "check at the lowest level where the behaviour shows"
- S6-171 -> craft/red-analysis.md::Flaky "The failure is intermittent; its cause is not."; craft/test-doubles.md::Time and randomness
- S6-172 -> craft/test-code.md::Craft "a test that cannot fail is a ritual"; check-selection.md "Think in mutations"
- S6-175 -> craft/api-and-contract.md::Contracts between services "A provider is verified against the contracts"
- S6-176 -> craft/requirements.md::Where the sources are "Read every comment on every page"
- S6-177 -> RULES.md::Universality "a project shape the factory does not know"; automate.md (pytest as example only)
- S6-178 -> RULES.md::Delivery "a project may sit in a subfolder of a git repository"
- S6-180 -> craft/onboarding.md::Craft `stands` "the sign-in scheme and the account variable names by role"
- S6-183 -> data/hosts/claude-code.yaml, data/hosts/codex.yaml; RULES::Universality "Closed variety lives in data"
- S6-184, S6-243, S6-240 -> craft/onboarding.md::Craft "Find each topic in the project before you ask"; topics list (S6-240 "knowledge phases" = topics)
- S6-185, S6-260 -> craft/questions-to-person.md::Whether to ask "An answer they have already given is cited, not asked again"
- S6-186 -> questions-to-person.md::Where their answer acts "Their words stay word for word in the request"
- S6-187, S6-242 -> questions-to-person.md::Their words after a question "The class is recorded once"
- S6-188 -> questions-to-person.md::How to ask "the only place a script name" stands
- S6-189 -> questions-to-person.md::How to ask "nothing of the factory's insides"
- S6-190 -> RULES.md::Delivery "every path named in text a person or a role reads"
- S6-191 -> questions-to-person.md::How to ask "they hear one sentence or one question"
- S6-192 -> RULES.md::Refusals and doors "never put to a person as a choice"
- S6-193 -> questions-to-person.md::Whether to ask "named at the first stop and asked together with the understanding"
- S6-194 -> onboarding.md::Craft "at most 10 in the whole onboarding"
- S6-195 -> questions-to-person.md::How to ask "Never in a question's body"; stand.md::Craft (block with owner and remedy)
- S6-196, S6-251 -> craft/test-data.md::Craft (Accounts and data) "never a global admin"; onboarding.md `stands`
- S6-198 -> questions-to-person.md::Where their answer acts "write that row with their answer as its source"
- S6-199 -> questions-to-person.md::How to ask "A refusal is written for the role that called the tool"
- S6-200, S6-258, S6-182? no (PART) -> onboarding.md::Craft `areas` "the product's parts and risk areas"
- S6-206 -> forge/siblings.md; RULES::One action "the twins on the sibling map"
- S6-208 -> forge/COORDINATOR.md (CI canon) "labelled as the canon, never replacing it"
- S6-209 -> forge/COORDINATOR.md "cut from pushed main or from the local branch"; CLAUDE.md::Worker duties (session start prints worktrees)
- S6-210, S6-239 -> RULES.md::Refusals and doors "has no door files a finding"
- S6-213, S6-217, S6-228 -> RULES.md::One action, one way "a second parser of the same bytes is a defect"
- S6-219 -> RULES.md::Identity and evidence "Every state the factory can record has a sanctioned way out"
- S6-221 -> RULES.md::Continuity between stages "an unknown never becomes a pass at a stage boundary"
- S6-223 -> RULES.md::Contracts "A script's output shape is as much a contract"
- S6-229 -> RULES.md::Continuity "Every field read has a producer"
- S6-231 -> RULES.md::Refusals and doors "a test opens every door a refusal names"
- S6-232 -> RULES.md::Continuity "a gate that cannot read its input"
- S6-234 -> RULES.md::Writing factory code "with a case that fails without it"
- S6-236 -> forge/COORDINATOR.md "fixed in the same round by default"
- S6-238 -> RULES.md::Delivery "A discrepancy with a requirement has a road to a bug report"
- S6-241 -> CLAUDE.md::Worker duties "Independent calls go out in one message"
- S6-247 -> craft/test-design.md::Craft "the plan chooses the examples, depth by risk"
- S6-255 -> questions-to-person.md::How to ask "a closed set of answers"
- S6-257 -> forge/COORDINATOR.md (W-625LOQ) "audits for duplicates, unneeded tests and code"
- S6-261, S6-262 -> CLAUDE.md::Worker duties "a sibling of a defect is fixed in the same round"
- S6-263 -> RULES.md::Writing factory code "with a case that fails without it"

6. DROPPED
- S6-220 (driver/conductor seam), S6-233 (owner "это надо убрать" on the GW1-12 row, inferred to be the same seam) -> D-54HOU (worklist, W-419HOU) "the conductor, five cuts"
- S6-235, S6-237, S6-256 (carry the fix or the unfinished phases to a later batch / pile) -> forge/COORDINATOR.md (batch) "A batch closes by finishing the work, not by carrying it over"
- S6-248 (park in a pile, nothing now) -> forge/COORDINATOR.md accept note "never parked as a new record"
- S6-250 (owner "больше субагентов не запускай", 25.11) -> later owner word in forge/owner-words.yaml, carrier "chat with the Lead, cloud session 81af7cf6, 16.12.2026": "Агент должен запускать субагентов"

7. OLD-CODE (no tester or developer idea missed): S6-214, S6-218, S6-224, S6-225, S6-226, S6-227, S6-230
NOT-AN-IDEA (counts, file facts, trail): S6-148, S6-149, S6-150, S6-161, S6-259, S6-264, S6-265

Note on mixed rows: S6-171, S6-172 (BUILT), S6-164 (NOWHERE), S6-133 (PART), S6-205 (PART) carry OLD-CODE sub-items excluded from the worst.

8. TRAIL
Read: scratchpad/ideas/brief.md; scratchpad/ideas/s6b-piles-gates.md; factory/craft/onboarding.md; factory/craft/questions-to-person.md; factory/RULES.md; factory/data/knowledge-keys.yaml; factory/data/stages.yaml (stage ids/names); factory/craft/levels.md (one line, grep -o window).
Globs: factory/**/*.{md,yaml,py}; forge/**/*.{md,yaml,json}; .claude/**/*.md; forge/*.{yaml,md}; factory/data/*.
Greps (factory, forge, .claude; -i where noted): `^#{1,3} ` headings in factory *.md; pytest|TestRail|Xray|Allure|Zephyr|Qase; TestRail|Xray|Allure|Zephyr|Qase (count, forge and archive); monorepo|subfolder|nested|worktree|concurren|lock|wiki markup|attachment|weekly|analytics|PII|personal data|degenerate|preparatory|screenshot; tracker|key_form|marker|__test__|_tests|fixtures|Playwright|sign-in|admin|risk|area|estimate|size|ceiling (factory/data); кучк|пачк (owner-words, worklist, COORDINATOR, FACTORY, BOOT, calibration); Russian owner quotes via `.{0,80}(...)` windows on forge/owner-words.yaml and forge/worklist.yaml; "approve|what you approve" (gate-rules.yaml, factory); "liveness|witness|red build|degenerat|typesafe|R-2 Q10|D-0025|D-0028|preparatory" (factory, forge); "cut from|from main|id range|Playwright|adapter" (COORDINATOR); "no case ceiling by story size" (levels.md); "story size|sandbox|estimate" (factory).
Positive controls: TestRail grep hit archive/recon files; "R-2" matched AR-27 (search live); "approve" hit 118 lines in factory.

9. NOT DONE
- Not opened: craft/test-case.md, craft/report.md, craft/manual-pass.md, craft/regression.md (sandbox), craft/test-code.md body, factory/tools/paths, .claude/agents exams, forge/TESTING.md, forge/PRINCIPLES.md body (the "finding is a record" carrier is cited by owner-words only), tool files for lock/label/status. BUILT rows S6-167, S6-168, S6-170, S6-173 part, S6-162 part rest on headings only.
- Owner-word record ids not resolved for several owner quotes; cited by carrier string instead.
- S6-203 wall time unchecked.
- No judgment on whether any idea is good; no writes made.

## t-10882VHO, slice s7a

DIGEST s7a-forge-process (129 rows). All paths are under C:/QAFactory/forge2-repo/ unless absolute. Verdict counts were checked against the slice's ID sequence S7-001..S7-129.

1. COUNTS (sum 129)
BUILT 61 | PART 34 | NOWHERE 3 | DROPPED 1 | OLD-CODE 6 | NOT-AN-IDEA 24 | UNCHECKED 0
Slice header note: the work-in-flight header says (75), but the section holds 20 rows (S7-110..S7-129). 99 + 10 + 20 = 129, which matches the brief, so I counted the 20 present.

2. PART (idea partly here; the missing piece is named)
- B1 S7-033 scout: scout.md::Scout has the digest, Trail and no-Bash tools. Missing: golden set, fixed closing line after a judgment refusal. Searched: "golden", "exam", "экзамен" in tiers 1-4.
- B3 S7-035 critic: critic.md::Critic and the Q-list; COORDINATOR.md::Acceptance walks Q1-Q12. Missing: verdict JSON block. critic_verdict_check is DROPPED by owner W-551PKP (forge/worklist.yaml FO-51).
- B5 S7-037 Lead: COORDINATOR.md covers routing, acceptance, journal, cost gates. Missing: the PROJECT.md steps list (PROJECT.md absent).
- B7 S7-039 judge: no .claude judge role file, no rule 13 leaf routing. Exam judging exists in measure/seeded/EXAMS.md (outside the brief's tiers). Searched: "judge", "rule 13", "DELEGATION" in tiers 1-4.
- C1 S7-053 hygiene gate: forge/hooks/foreign_write.py and budget.py exist; CLAUDE.md::Worker duties says stores are written only through their tools, with a warning not a refusal (owner word 24.11.2026). Missing: refusals for cd, shell journal writes, discarding dirty changes.
- C2 S7-054 dispatch: COORDINATOR.md::Dispatch form and forge/tools/dispatch.py. Missing: "DoD names at most 3 test files", "--witness-for" (no hits in tiers 1-4).
- C4 S7-056 journal: journal.py exists; COORDINATOR.md::Journal has append-only and ts Z. Missing: SHAPES table; write-time and pre-commit validation ("tool: none yet").
- C5 S7-057 converging/border: COORDINATOR.md::Escalation and Acceptance have "converging" and "reviewed:<sha>". Missing: rule6_due and the fix-round counter (tool none yet).
- C6 S7-058 background/label: COORDINATOR.md::Dispatch form has the label rule; background is in Delegation and roles. Missing: tier-mismatch warning by transcript (tool none yet).
- C8 S7-060 mechanism commits: COORDINATOR.md::Cost of a mechanism has the axis block and tier line. Missing: commit-msg gate (B16), judgment census.
- C9 S7-061 batch canon: builder.md::Builder "neither starts CI nor waits for it"; COORDINATOR.md::Acceptance has the CI canon. Missing: "--witness-for" block, "never canon files".
- C10 S7-062 DAG/piles: worklist.py take in COORDINATOR.md::Parallel writers. Missing: piles.py, wave.py (forge/calibration.md calls it "old wave.py"), DAG at 5+ events.
- C11 S7-063 git rules: CLAUDE.md::Worker duties (no stash/add/commit in a shared tree). Missing: "mechanism paths stay staged", "regenerate AGENTS.md".
- C12 S7-064 report shape: builder.md 2,000-char cap; critic.md::Final message "at most 4 + N lines"; one-file handoff in COORDINATOR.md::Dispatch form. Missing: critic JSON block.
- C15 S7-067 digest flags: scout.md::Scout has the digest form. trail_unbacked is SPEC only (forge/worklist.yaml::L-4 note, FO-1121 "offered for building", open). zero_case: no hit in tiers 1-4.
- C16 S7-068 and X4 S7-089 exam gate: the exam mechanism is measure/seeded/EXAMS.md plus measure/tools/seeded.py (outside the brief's tiers); forge/calibration.md check-14 row says "an edit between exams is never blocked". Missing: a gate, SCOUT_GOLDEN_SET.md, CRITIC_EXAM.md (absent).
- C18 S7-070 rule 13/judge/DELEGATION/hooks: rule 13, DELEGATION_TABLE.md absent. AGENTS.md:8 "registers Forge hooks" is prose, no 16-hook table.
- D1 S7-071 boot budget: forge/budgets.json has byte ceilings (rules_worker 50000, rules_coordinator 63187, boot_page 6104). Missing: 120 KB total and 10% growth rule, BOOT BUDGET block.
- D2 S7-072 CURRENT_CONTEXT: forge/budgets.json boot_page 6104 bytes covers forge/BOOT.md. Missing: CURRENT_CONTEXT.md and its 10 KB cap.
- D5 S7-075 archive split: COORDINATOR.md::Plan and spec volume "History (old plan, applied drafts, recon" goes to forge/archive/. Missing: PROJECT.md active-only split.
- D6 S7-076 ratchets: forge/tools/{clone,lint,crap,size,vulture,suppress}_ratchet.py exist. Missing: norms.json, told_ratchet, judgment census, known-red ledgers, driver-exits.
- D11 S7-081 caps: forge/caps.json (tokens_warn 250000, tokens_stop 400000, main 300000); COORDINATOR.md "At about 300K of context". Missing: "about 15 main turns per task".
- D12 S7-082 sizes: COORDINATOR.md "up to 4 nodes" and "six writing builders". Missing: batch S/M/L node-size table.
- D13 S7-083 size caps: factory/RULES.md::Writing factory code "is added tersely", and the start-load rule. Missing: selftest --limits, audit A22.
- D14 S7-084 notes: journal.py usage "at most 300 characters". Missing: BACKLOG.md frozen, "no node without a pile".
- Q8 S7-047 hygiene: critic.md "Hygiene on a package diff: CRLF kept". Missing: FR-29/FR-30 texts (no hit in tiers 1-4).
- Q10 S7-049 architecture: critic.md names AR-n and VARIETY. Missing: "one-way rule".
- X1 S7-086 section length: boot-diet/SKILL.md "at most about 40 lines" and calibration.md "a section over 50 lines" both exist, unreconciled.
- X5 S7-090 duplicates: COORDINATOR.md "a role rule has one home"; the negative-claim rule is repeated in CLAUDE.md, COORDINATOR.md, scout.md, critic.md. Missing: the one-home test.
- X6 S7-091 frozen copies: COORDINATOR.md "No extra documents"; PROJECT_FULL absent; AGENTS.md generated (budgets agents_md 1024).
- E4 S7-095 numeric caps: forge/budgets.json and forge/caps.json hold ceilings. Missing: selftest --limits, A22, lint/clone baseline numbers (not opened).
- E7 S7-098 factory scope: forge-only rule in COORDINATOR.md; factory/RULES.md, START.md, craft silent on extra documents and one home.
- S7-108 q11 CRAP: forge/tools/crap_ratchet.py and ci-jobs.json id "crap" exist. Not verified: nightly "crap-measure" job name and --update baseline.

3. NOWHERE (wordings searched)
- E1 S7-092 where a second factory lives: EN "second factory|second forge|two factories" in tiers 1-4 and spec part files; RU "втор(ая|ую|ого) фабрик" in owner-words.yaml, worklist.yaml, FACTORY.md, BOOT.md. No hit.
- E2 S7-093 which hooks stay under "outcomes, not means": EN "outcomes, not means|constraints on outcomes" in tiers 1-4 and spec part files; RU "результат ... средств". No separating rule. Nearest: spec part3b keeps hooks as write guards (not an answer).
- E3 S7-094 replacement for journal-driven calibration: EN "journal-driven|calibration counter|calibration outcome" in spec files and calibration.md (only a K17 counter row); RU "калибров\w* ... журнал|счётчик|исход|результат" in owner-words.yaml and worklist.yaml, no hit. Positive control: "калибров" matches in both files.

4. DROPPED
- D15 S7-085 -> forge/calibration.md check row 10 "dropped: machinery -- size of the machinery" (the growth check).
- Partial drop inside B3 S7-035: forge/worklist.yaml::FO-51 "critic_verdict_check.py ... отсутствует", owner W-551PKP "seven rows dropped (... FO-51 ...)" (forge/owner-words.yaml, W-551PKP).

5. OLD-CODE (defects of the old repo's text; no idea here missed): X2 S7-087 (the clause is also repeated in COORDINATOR.md::Escalation), X3 S7-088 (no judge in forge2 AGENTS.md or rules), q7 S7-104, q8 S7-105, q9 S7-106, q10 S7-107.

6. NOT-AN-IDEA: S7-100..S7-103 (q3-q6: counts and placement facts); S7-110..S7-129 (20 pile status rows). Pile status rows: plans/ is absent here (Glob plans/** empty), so no pile home is checked.

7. BUILT / SPEC / DROPPED, compact (place "quote")
- COORDINATOR.md: A1 ::Acceptance "A builder hand-back is accepted by its witness"; A2 ::Dispatch form "A spec names its edges"; A3 ::Dispatch form "gets an adversarial mini-battery"; A6 ::Delegation and roles "Fix the class: FIRST apply the class"; A7 ::Acceptance "Acceptance comes only from a tier above"; A8 ::Owner's words "Purely technical decisions are taken"; A9 ::Delegation and roles "Large specs ... drafted by a designer in an independent context"; A10 ::Acceptance "A diff over about 100 lines"; A11 ::Parallel writers "own disjoint paths"; A12 ::Escalation "returned to the Lead"; A13 ::Escalation "Two failed attempts on one tier"; A14 ::Cost of a mechanism "A card or commit that adds a mechanism"; A15 ::Journal "What code can do, code does"; A17 ::Delegation "is compared with the role's own reference run"; A18 ::Delegation "its data premise measured on real data"; A19 ::Acceptance "proved only by a live run"; A24 ::Journal "Knowledge lives in repo files"; A25 ::Delegation "ask the owner about intent first"; A26 ::Journal "A batch closes by finishing the work"; A27 ::Dispatch form "written for a weaker model"; A28 ::Journal "recovers from files alone"; B6 ::Delegation "takes the owner's new ideas"; C7 ::Delegation "SMALL-WORK BATCHING"; C13 ::Tiers and roles "a lead_degraded line"; D4 ::Owner's words "No extra documents: a role rule has one home"; E5 ::Tiers and roles "Haiku: scout only."; E6 ::Owner's words "Owner away -- she said so"; "six writing builders" ::Parallel writers.
- CLAUDE.md::Worker duties: A4 "counts only after a positive control of the same shape"; A6 "a sibling of a defect is fixed in the same round"; A29 "are English with no Cyrillic"; A30 "One verification run after your last edit"; A31 "Roll a probe back by a byte copy"; C3 n/a; D10 "Size caps: designer draft 40,000 bytes"; q12 "full sets run on CI, never on this machine".
- builder.md::Builder: A12 "you launch no other agent"; A20 "the expected value is traced to a spec line"; B2 "Work strictly to the spec"; C3 "the Lead places it on the live path at acceptance"; C9 (part only); D8 "test lines never exceed code lines"; A32 "reads factory/RULES.md whole before the edit".
- critic.md: A5 "a claim you could not reproduce is a finding"; A16 "repeats the path and the digest WHOLE" (::Final message); A20 ::Test review (Q5); A22 and Q6 "DUPLICATION AND CONSISTENCY and CODE QUALITY"; Q1 "every requirement, edge and key as written"; Q2 "go the safe way and match the consumers"; Q3 "touched additively and locally"; Q4 "Class-wide completeness: the defect's sibling axes"; Q5 "A probe mutant in load-bearing new behaviour that survives"; Q7/D9 "A new function over about 60 lines or 3 nesting levels"; Q9 "A diff adding or raising a row of a shrink-only ratchet"; Q11 "a diff moving a role's judgment into code"; Q12 "One road, on a plan gate and a diff gate alike"; Q13 ::Review form "Each plan-gate sub-question gets its own verdict line"; C14 "at most 3 mutant runs per verdict" plus forge/tools/mutate_once.py; D7 "an unnamed raise is a blocker"; D8 "(a new file 10 s)".
- designer.md: A9 ::Forks "Each forks-list item carries the options"; A21 ::One road "a shared mechanism by another road"; A16 (part).
- scout.md::Scout: A16 "The digest stands whole in your final message".
- factory/RULES.md: A32 ::Writing factory code "Factory code is Go on the standard library alone"; E8 ::header "Restored from the old forge at sha b01363a15".
- forge/PRINCIPLES.md: A23 ::P27 "Code owns data, the role owns judgement and outcome"; E8 header "The owner's principles P1-P32".
- boot-diet/SKILL.md: D3 "A section is at most about 40 lines".
- .claude/skills/session-handoff/SKILL.md: C17 "## 5. Background processes" and "## 2. Journal closed".
- .claude/skills/idea-goal/SKILL.md: A25 (eight steps).
- journal.py usage line: D14 "at most 300 characters" (part).
- .claude/agents/architect.md exists (B6); not read.
- SPEC: C15 trail_unbacked -> forge/worklist.yaml::L-4 note "FO-1121 trail_unbacked measured by the Lead and offered for building".
- DROPPED: D15 (see section 4).

8. Trail
Read: brief.md and s7a-forge-process.md (both under C:/Users/i_mas/AppData/Local/Temp/claude/s/998340379155/scratchpad/ideas/); forge/COORDINATOR.md; factory/RULES.md; forge/PRINCIPLES.md; .claude/agents/critic.md, scout.md, designer.md, builder.md; CLAUDE.md (Worker duties, from session context).
Greps and globs: Glob "*", "factory/**/*.md", "forge/**/*.md", ".claude/**/*.md", "AGENTS.md", "forge/*.md", "forge/tools/*.py", "forge/hooks/*.py", "measure/**/{seeded.py,EXAMS.md}", "plans/**" (empty), "docs/**" (empty), "PROJECT.md" (absent), "judge.md" (absent). Grep: role-file headings; "Q1..Q13" in .claude/agents; "golden|exam|экзамен"; "witness-for|3 test files|staged|regenerat|SHAPES|DAG|wave.py|piles.py|trail_unbacked|zero_case|critic_verdict"; "judge|rule 13|DELEGATION|hooks table|16 hooks|crap|norms.json|told"; boot numbers ("40 lines", "50 lines", "300K", "250K", "120 KB", "10 KB", "CURRENT_CONTEXT"); forge/worklist.yaml and owner-words.yaml with -o windows for trail_unbacked, W-551PKP, golden/экзамен, лишние документы, калибров; forge/caps.json and forge/budgets.json numbers; forge/ci-jobs.json "crap"; AGENTS.md "hook|judge"; forge/specs/20261125-forge2-light-factory-spec*.md for "second factory|outcomes, not means|journal-driven|hooks guard". Positive controls: "exam" and "калибров" matched in forge/calibration.md and owner-words.yaml; "shapes", "staged" matched in tools and mechanisms.

9. Not done
- Full text of owner-words W-551PKP and worklist L-4 not read; verdict used the quoted record notes.
- Archive (forge/archive/) not read for decided drops; DROPPED is only the tier-2/tier-4 evidence above.
- forge/specs/*.md beyond the 20261125 spec part files not searched for E1-E3.
- Not opened: clone/lint baseline numbers (E4, D6), the nightly crap-measure job (q11), forge/siblings.md axes, forge/BOOT.md body, architect.md body, forge/hooks/*.py bodies (C1 refusal list).
- The 20 pile rows were classified by row type, not by reading each pile's subject.
- The C4 "clone letters" item and Q8 FR-29/FR-30 content were not traced further.

## t-10883VHO, slice s7b

TASK t-10883VHO (scout, slice s7b-forge-process, 129 rows S7-130..S7-258). Read-only. Every row has one verdict; the counts add up to 129.

1. COUNTS
BUILT 35 | SPEC 9 | DROPPED 0 | PART 37 | NOWHERE 7 | UNCHECKED 2 | OLD-CODE 20 | NOT-AN-IDEA 19 | total 129
Multi-idea rows: worst verdict counted (order used: BUILT < SPEC < DROPPED < PART < NOWHERE < UNCHECKED; OLD-CODE and NOT-AN-IDEA are not ideas).

2. PART, NOWHERE, UNCHECKED (grouped by idea)
- Assumptions as a plan step, 12 cards (owner accepted 4 answers): S7-130, S7-151, S7-159, S7-168, S7-178. Here: factory/craft/questions-to-person.md::"Beyond the requirements, and assumptions" (no assumption is held, a question is asked). Missing: the assumptions step and its cards; no assumptions record type in factory/. Wordings: assumption(s) in factory/ and forge/.
- Shared mock set of the project: S7-149, S7-169. Here: factory/craft/test-doubles.md::"The project's mock system" (choice of doubles only). Missing: shared project mock set (spec A7 Mocks, forge/specs/20261125-forge2-light-factory-spec-part4-2.md::A7 Mocks, not built).
- Factory independent of harness, host hooks: S7-155, S7-167. Here: factory/tools/host_adapter/adapter.go; factory/data/hosts/claude-code.yaml. Missing: the hook part of the old host plan (the new package has no hooks by design); cards H1a..H8 not located.
- Codex, Copilot, Antigravity profiles: S7-175. Here: factory/data/hosts/codex.yaml. Missing: Copilot and Antigravity (no hit in factory/ or spec part3b).
- Owner picks models for the product's onboarding: S7-158. Here: forge/COORDINATOR.md::"## Tiers and roles" (owner switches session models). Missing: the per-product model choice.
- Turns merged, journal written by code (token tools): S7-172. Here: CLAUDE.md::Worker duties ("Independent calls go out in one message"); forge/tools/journal.py. Missing: a tool that merges turns (rule only).
- Speed and cost of runs: S7-139. Here: CLAUDE.md::Worker duties (trim output); factory/tools/dashboard/price.go (cost). Missing: speed-cost batch 6 targets not located.
- Quarantine catch: S7-177. Here: .claude/agents/critic.md (quarantined files are the batch canon). Missing: catching quarantined output and routing it.
- Batches and priorities (owner words 18.11): S7-179. Here: forge/COORDINATOR.md (BATCH at a stage boundary); forge/BOOT.md (priority in forge/worklist.yaml). Missing: "one priority per batch", "no node without a batch", "batch taken and frozen from others".
- Test plan form (nine sections, 14 columns, template): S7-185, S7-186. Here: factory/craft/check-selection.md::Examples ("A test plan in the story's words"); factory/craft/levels.md (rung list). Missing: plan template, nine sections, 14-column table.
- check_plan detector: S7-188. Here: factory/craft/check-selection.md::"Self-check before you finish" (self-check lines only). Missing: code validator (no check_plan or plan_check in factory/).
- Requirements register, intent brief, readiness: S7-189. Here: factory/craft/requirements.md::"The register of requirements". Missing: intent-brief and readiness documents.
- Questions for the owner, summary table: S7-191. Here: factory/craft/questions-to-person.md::"How to ask" (one table, OPTION and FIXES). Missing: summary table with details and minor split.
- Person test report: S7-197. Here: factory/craft/report.md::Outcome. Missing: the person-facing test-report document (spec C3-5, pending).
- Manual-pass evidence block in the report: S7-199. Here: factory/craft/manual-pass.md::Outcome. Missing: a "Checked by hand" block; wording "checked by hand" not found in the report page.
- Language rule: S7-204. Here: CLAUDE.md::Worker duties (English for factory/ and release texts). Missing: English for all person-facing text regardless of ticket language (zero "English" hits in factory/RULES.md).
- Findings row kind beyond, nothing_beyond schema: S7-224. Here: factory/craft/exploration.md::Craft (each look is a row). Missing: row kinds and outcomes (spec A24 r2); no "beyond" kind in factory/tools.
- Stage-2 look bound: S7-225. Here: factory/craft/exploration.md::Craft ("inside your stage's caps"). Missing: the caps numbers (spec A1, not built).
- Stage-5 look launch: S7-226. Here: factory/data/assignments.yaml explore row (stage reds). Missing: the launch with its bounds (spec A36, not built).
- Hypothesis and tried table: S7-233. Here: factory/craft/deep-look.md::Craft (hypothesis before the route). Missing: the tried table.
- Charter, tour, heuristic, session: S7-235. Here: factory/craft/deep-look.md::Craft (mission in one sentence; box as time or steps). Missing: charter form; names see S7-250.
- Observation register with kinds and oracles: S7-236, S7-248. Here: factory/craft/exploration.md::Craft (look rows, quoted oracle). Missing: register kinds (spec A24 r2).
- Tried table, hard limit: S7-239. Here: factory/craft/exploration.md::Craft ("says what was tried"). Missing: table form and the hard limit.
- Places with numeric caps (40 places, 10 neighbours, id pattern): S7-241. Here: factory/craft/exploration.md::Craft (four answers: seen fine, asked, not done, handed). Missing: the caps and id pattern.
- Probe budget numbers (12 probes, 3 reproductions, 20 min, verbs): S7-242. Here: factory/craft/red-analysis.md::"When the budget runs out". Missing: the numbers and verb set.
- Explore charter with tried.md: S7-244. Here: factory/craft/deep-look.md::Craft (cells, control, hypothesis). Missing: the tried.md file form.
- Strategist: shared state, diff branches, exploratory charters: S7-247. Here: factory/craft/impact-analysis.md::"Trace outward" (seams). Missing: shared-state and charter items.
- Pile: report delivery: S7-135. Here: factory/craft/report.md::"Where the work lives"; delivery row in factory/data/assignments.yaml. Missing: delivery targets (spec C3-7).
- Pile: thinking roles: S7-142. Here: .claude/agents/ (five roles). Missing: pile topic not opened (see Not done).
- NOWHERE: S7-150 smoke run of a stage on a real model before release. Wordings: "smoke run", "live run", "real model", "smoke test" in factory/, forge/*.md, CLAUDE.md, .claude/. Only the stage-selection "smoke check" exists.
- NOWHERE: S7-174 owner's host-phase order ("may not be needed"). Wordings: host-profile, "не нужны" in forge/owner-words.yaml. Tied to the old hooks plan.
- NOWHERE: S7-176 FG7-132 "implement it". Wordings: "FG7-132" in forge/ (only the archive recon mentions it). FG7-134/135 are covered by S7-163.
- NOWHERE: S7-180 "live runs hold no batch" and "dry history holds the batch". Wordings: "Живые прогоны", "Сухая история" in forge/ (archive plan only). The "closes by finishing" part is BUILT in COORDINATOR.
- NOWHERE: S7-200 person's retro document. Wordings: retro, retrospective, ретро in factory/ (only craft-pages reason strings). Forge-side retro is COORDINATOR "## Journal, sessions and retro".
- NOWHERE: S7-250 named tours, heuristic set, session-based testing. Wordings: tour, heuristic, session-based, charter across factory/, forge/, .claude/ (meaning hits only).
- NOWHERE: S7-252 skill qa-explore and feature map. Wordings: "feature map", "product map", "карта продукта", "карта покрытия", "скилл" in forge2 (archive F115 says recorded as work-list items; no record found).
- UNCHECKED: S7-132 pile proposals (row names no topic; pile README is outside the search set). S7-134 pile release-next (RN2-1..11 not searched).

3. BUILT, SPEC (DROPPED: none)
BUILT:
- S7-131 -> factory/tools/knowledge/knowledge.go "a piece of project knowledge and its provenance"
- S7-133 -> factory/craft/regression.md "find the places at risk and hand them over"
- S7-136 -> CLAUDE.md "Read by every worker at entry"
- S7-137 -> forge/tools/rule_cuts.py (matched by name, not opened)
- S7-138 -> CLAUDE.md "A claim needs a measurement"
- S7-140 -> factory/craft/stand.md "where the checks run, its data and its blocks"
- S7-141 -> factory/craft/test-code.md (title only)
- S7-143 -> CLAUDE.md "returned as questions before any work"
- S7-144 -> factory/RULES.md::"Universality across projects" (heading only)
- S7-145 -> factory/data/gate-rules.yaml; forge/tools/words.py (by name)
- S7-156 -> factory/tools/collect/collect.go "stores authorized free-request paths and words locally"
- S7-161 -> forge/COORDINATOR.md::"Escalation and delegation" "unless the second is converging"
- S7-163 -> forge/tools/crap_ratchet.py (by name)
- S7-171 -> forge/COORDINATOR.md::"Release" "The old repository is frozen since 25.11.2026"
- S7-173 -> CLAUDE.md::preamble "each `rows:` line names the old-forge rules"
- S7-187 -> factory/craft/automate.md::"No working test base" "The approval of the test plan is the one ask"
- S7-190 -> factory/craft/report.md::Outcome "the answer first"
- S7-203 -> factory/RULES.md::"Text shown to a person" (heading only)
- S7-206 -> CLAUDE.md::Worker duties "any dispatch with no DoD, is returned as questions"
- S7-210 -> forge/owner-words.yaml (store); CLAUDE.md::preamble "(case: owner"
- S7-215 -> .claude/agents/critic.md "case: dev1.jsonl:1848" (owner-case markers present)
- S7-223 -> factory/craft/exploration.md::Craft "Look wide and shallow, as a free agent would"
- S7-228 -> factory/craft/exploration.md::"Exploration: the first look"
- S7-230 -> factory/craft/exploration.md::Craft "seen fine (its reason names what you saw"
- S7-231 -> factory/craft/impact-analysis.md::"Trace outward" "The seams where changed code hands data to code it did not change"
- S7-232, S7-245 -> factory/craft/deep-look.md::Craft "A dependency that fails" (four axes with what must hold)
- S7-234 -> factory/craft/exploration.md::Craft "After the requirements are collected"
- S7-237, S7-243 -> factory/craft/manual-pass.md::Craft "Stop at the first deviation"
- S7-238 -> factory/craft/test-design.md::"State transitions and the order of events"; "### Boundary values"
- S7-240 -> factory/craft/red-analysis.md::"Read the red, then the truth" "for each unconfirmed place do what a person would do"
- S7-246 -> factory/craft/test-design.md::"Where bugs hide"; exploration.md first look
- S7-249 -> factory/craft/exploration.md::Craft "Reading the application's code to choose where to look is fine"
- S7-256 -> factory/craft/exploration.md::Outcome "Each look is left as a row made when it was made"
SPEC:
- S7-164 -> forge/specs/20261125-forge2-light-factory-spec-part4b.md::B6 "Change-loop step: similar places and friction"
- S7-193, S7-194, S7-195, S7-198 -> forge/specs/20261125-forge2-light-factory-spec-part3.md::C3-5 "Person documents" (pending reader docs_build: factory/tools/rows/walk_check_test.go pendingReaders)
- S7-227 -> forge/specs/20261125-forge2-light-factory-spec-part4-3.md::A36 "The explore launch"; worklist key A36 stage specified
- S7-229 -> forge/specs/20261125-forge2-light-factory-spec-part3b.md::C4-3 (bug_or_not form)
- S7-251 -> forge/worklist.yaml record L-359JGZ (key A36; ref В22 "Исследовательское тестирование"), stage specified
- S7-255 -> forge/specs/20261125-forge2-light-factory-spec-part5.md::A24 "The look beyond the requirements"

4. OLD-CODE: S7-157, 160, 162, 182, 183, 184, 201, 207, 208, 209, 211, 212, 213, 216, 217, 218, 219, 220, 221, 258
NOT-AN-IDEA: S7-146, 147, 148, 152, 153, 154, 165, 166, 170, 181, 192, 196, 202, 205, 214, 222, 253, 254, 257

Notes: The archive plan (forge/archive/20261125-forge2-light-factory-plan.md, F115 record) lists decided drops "ten axes" (file absent) and roles E4-E5; they match no row's idea, so DROPPED is 0.

5. TRAIL
Read: C:/Users/i_mas/AppData/Local/Temp/claude/s/998340379155/scratchpad/ideas/brief.md; .../ideas/s7b-forge-process.md; factory/craft/exploration.md; factory/craft/deep-look.md; factory/craft/red-analysis.md (lines 1-95); factory/data/assignments.yaml (lines 54-58); forge/archive/20261125-forge2-light-factory-plan.md (lines 2940-2970, 3160-3175); forge/worklist.yaml (lines 359-360); forge/owner-words.yaml (keyed greps only).
Globs: factory/**, forge/*.md, forge/**/*, .claude/**/*.md, forge/specs/20261125-forge2-light-factory-spec*.md, forge/*.yaml.
Greps (content, -o windows): ^#-headings of factory/craft, factory/RULES.md, forge/COORDINATOR.md, spec part headings; perturb, seam, transition, charter|tour|heuristic|session-based|exploratory, hypothes, first look, tried, nothing_beyond, bug_or_not, beyond, places_max, smoke run|live run|real model, assumption(s), converg|quarantin, frozen, Copilot|Antigravity|codex, understanding|test plan|retro|person-docs|docs_build, English in factory/RULES.md, priority, пачк, FG7-132, Живые прогоны, Сухая история, check_plan, model in COORDINATOR.

Not done:
- Pile and status rows (S7-130..145, 149..152, 155..181): their sources (plans/piles, docs/tasks, TEAMWORK.md) live in the old repo, outside this repo and the brief's search order. Ideas were taken from the slug and the row text, and verdicts rest on the new-repo topic, not on the pile READMEs.
- Owner-words and worklist: only keyed greps; record bodies not read beyond the records cited.
- Craft pages read by heading, not in full (regression, stand, test-code, RULES.md); BUILT rows marked "by name" or "heading only" have no opened quote.
- Spec part4-2 A7 Mocks and spec part3 C3-5 not opened in full.
- Whether factory/tools/free/ask.go has a bug_or_not form: not opened (no hit in factory/).
- The two UNCHECKED pile rows were not searched beyond their names.

## t-10884VHO, slice s8

t-10884VHO scout digest. Slice: s8-problems.md, rows S8-001..S8-216 (216 rows, one verdict each, counts add up).

1. COUNTS: BUILT 54 | SPEC 0 | DROPPED 1 | PART 47 | NOWHERE 3 | UNCHECKED 4 | OLD-CODE 13 | NOT-AN-IDEA 94 | total 216.

2. PART / NOWHERE / UNCHECKED (grouped by idea)
- Manual precondition through the real interface, not a shortcut: 001. There: factory/craft/test-case.md::### The start and the preconditions (each precondition names its giver). Missing: no rule that a manual precondition uses the UI; the page's own example makes one "through the API before step 1".
- Test-run wall time and run multiplication (104-140 s wrapper for 5-13 s tests; 27 pytest per window; 5 tests run 31 times): 004, 178, 179, 213. There: CLAUDE.md::Worker duties "Locally run only the narrow test target". Missing: no per-run count or wall budget; RULES.md::## Measurement and money measures friction only.
- Cycle cost and resume: 019 (25 min management, dashboard refresh 2.4 s/commit, --resume 1.95x). There: factory/tools/dashboard (cost capture), RULES.md::## Measurement and money. Missing: refresh latency and resume cost are not measured or capped.
- Manual window calls per case (120 prepare calls vs 30): 184. Missing: no per-case call budget. Role marathons: 180. There: RULES.md::## Continuity between stages (a role gets only the tools its steps name). Missing: no marathon cap (stage_start_load not set).
- Repair loops without cap: 017 (rework 39K for second finding on one line), 018 (report_check/rebuild loop 7 times), 183 (12 repair rounds, --resume). There: factory/data/assignments.yaml ("a finding left open goes to the next critic and the report"), RULES.md::## Refusals and doors (story cap). Missing: no cap on the rework dispatch or the report/rebuild loop; --resume cost absent.
- Stand and login: 009 (proxy shown alive while stand_health down; There: factory/craft/stand.md::## Craft "Tell the stand from the product by a second route"; missing: readiness and health must agree), 096 (form_login stand refused; missing: no form-login route), 099 ("Did not answer" says stand dead when login not tried; There: stand.md::## Examples "Tried:" line; missing: the message rule), 137 (POST /login 405 read as stand not responding; missing: no 405 case).
- Codex host: 010 (tool surface differs, no Bash, npm sandbox; There: factory/data/hosts/codex.yaml, no tool-surface row). 034 (rollouts .jsonl.zst, no decoder; There: codex.yaml "transcript: unknown: no rollout read (N8)"; zst nowhere; spec 20261213-dashboard-cost-capture-spec.md notes the first rollout read as open).
- Windows: 011 (py launcher and long TEMP path break smoke; There: factory/tools/paths/paths.go Windows handling; no smoke check found), 112 (code_repos root case difference as second row; There: paths.go fold handling; not verified for this row).
- Another team's branch carried over: 023. There: CLAUDE.md::Worker duties "in a tree shared with another session you change no git state". Missing: no carry-over procedure.
- Leftovers and tails moved to a new node: 024, 109, 165, 210, 211. There: factory/craft/report.md::### Left with you, open items and assumptions. Missing: no rule against moving a closed node's tails; plan §5 "закрывается доделкой, не переносом" not found in factory.
- Run-notes --block vs skill divergence: 025. Missing: no --block string anywhere in factory/; one-home rule is RULES.md::## One action, one way.
- Return after a fix (recurrence class): 035, 130, 164, 167, 212. There: factory/craft/regression.md::## Craft "every red sorted against a named baseline run". Missing: a comparison run on every behaviour change (grep of forge/specs/20261125-*part4b-3.md found no card).
- Test selection by id only for pytest and playwright; runner-specific: 093. There: knowledge key "commands" (factory/data/knowledge-keys.yaml). Missing: no selection form. Code_repos root containing the project: 094. There: RULES.md::## Delivery and reporting "one project-marker walk". Missing: no code_repos rule.
- Tests pinning source text: 090. There: factory/craft/test-code.md::## Craft (behaviour assertions). Missing: no rule against source-text pins; critic probe for it not found.
- Question text cut or repair_limit ceiling: 103 (no ceiling, no "and N more"; There: questions-to-person.md::### How to ask "Several items of one kind are ONE question"), 104 (6000-char cut loses choice; There: RULES.md::## Text shown to a person; missing: no truncation rule), 143 (brief cut on the fly cuts person's words; missing: same).
- Role page size and start load: 105. There: RULES.md::## Minimal code (line on stage_start_load). Missing: "stage_start_load in forge/budgets.json is not set".
- Dry story and dry world (not in first version; plan §11 "позже"): 140, 158, 169. There: plan archive only. Missing: no spec card, no factory code.
- Manual-pass bug to red automated test: 135. There: factory/craft/bug.md::### Origin. Missing: no path found from manual bug to red test.
- Critic closes without sensitivity probes: 132. There: factory/craft/red-analysis.md::### The control experiment. Missing: no critic rule that forbids closing review without probes (not verified in the critic pages).
- Attachments and read limit: 175 (30 000-byte limit below real attachments). There: factory/tools/local/store.go::ErrReadLimit ("work file exceeds read limit") and RULES.md::## Refusals and doors (attachments read in light form). Missing: the new limit's value and the full-read rule.
- CI time limit and per-row time log: 148. There: dashboard "время по стори" in plan only. Missing: time per row in CI log.
- Hook latency and host classifier: 182. There: RULES.md::## Measurement and money (friction measured). Missing: hook latency cap; the 1.15 s figure not measured.
- Long functions: 215 (part of a structural M node; duplicates are BUILT under 196). Missing: no function-length rule.
- NOWHERE (two wordings searched each): 006 red tests on main without one fixer: "red main|main is red|fixer|починщик" in forge/COORDINATOR.md, CLAUDE.md, and forge/specs/20261125-* (plan §5 row claims it is closed; not found). 106 fixture for refusal sites needs a live probe: "provocation", "sensitivity probe" in factory/ (no hit). 181 factory command takes 40-200 s: "latency|slow|seconds per|wall time|wall clock" in factory/ (only tests and factory/tools/dashboard/cmd.go matched).
- UNCHECKED: 022 (live evidence line "gate A in prose"; grep of factory/data/gate-rules.yaml for gate A empty; not searched further), 097 (secret guard ignores project secret_keys; factory/data/secret-patterns.yaml not opened), 100 (answers row not written after conductor stop; factory/tools/free/answers.go not opened), 172 (grounding live proof on a real copy; not searched).

3. BUILT, SPEC, DROPPED
- DROPPED: 171 -> forge/archive/20261125-forge2-light-factory-plan.md::"5. Каталог проблем" row 17 "потолка числом нет" (no numeric case ceiling; the same row's API-over-e2e and duplicates part is BUILT factory/craft/automate.md::### How many tests; worst verdict kept).
- SPEC: none verified.
- BUILT (id -> place "quote"):
  - Person-question family: 012, 016, 098, 146, 166, 176 -> factory/craft/questions-to-person.md::### Whether to ask "An answer they have already given is cited"; 013 -> ::### Their words after a question "Their free words never become a permission"; 014 -> ::### Where their answer acts "Their words stay word for word"; 015 -> ::### How to ask "Never in a question's body"; 101 -> ::### How to ask "Several items of one kind are ONE question"; 102 -> ::### Questions about requirements "the sources quoted with where each is written"; 144 -> ::### How to ask "At least two options, each leading to a different move".
  - Refusals and gates: 002 -> factory/RULES.md::## Refusals and doors "their free words never pass a ban or a gate"; 020 -> ::## Refusals and doors "routine commands are run by code"; 029 -> ::## Refusals and doors "stops with one question to the person"; 198, 200 -> ::## Refusals and doors "The door a refusal names is one".
  - Silent pass: 026, 124, 195, 214 -> factory/RULES.md::## Continuity between stages "an unknown never becomes a pass at a stage boundary"; 003 -> factory/data/empty-outcomes.yaml "no results recorded".
  - Readers, twins, one way: 027, 199 -> factory/RULES.md::## One action, one way, everywhere "a combined refusal lists every problem"; 028, 122, 123, 196, 197 -> same heading "a fact with a reader function is read only through it"; 126 -> same heading "Detectors and refusals have one output shape"; 159, 168 -> same heading "a problem that recurs at many sites has one survivor"; 125 -> ::## Contracts between code and roles "A script's output shape is as much a contract"; 160 -> ::## Continuity between stages "Every field read has a producer".
  - Findings, owners, facts: 021, 147 -> factory/RULES.md::## Delivery and reporting "reaches the report under its own owner"; 161 -> ::## Measurement and money "When two records of the same quantity disagree"; 031 -> ::## Identity and evidence "resolved through the tool that produces it".
  - Tests and data: 005 -> factory/craft/test-code.md::## Craft "Avoid comparing two empty values"; 091 -> factory/craft/red-analysis.md::### The control experiment; 173 -> factory/craft/test-data.md::### States and roles "parallel each get their own account or data set"; 134 -> factory/RULES.md::## Continuity between stages "an expectation comes from a requirement, never from the implementation"; 092 -> same heading "an unconfirmed one stays".
  - Sources, stand, text: 008 -> factory/RULES.md::## Universality across projects "tracker key forms" (closed variety in one data table); 007 -> factory/data/knowledge-keys.yaml key "commands" "find and record the project command"; 131, 133 -> factory/craft/requirements.md::### Where the sources are, and how to read them; 136 -> factory/craft/exploration.md::# Exploration: the first look; 095 -> factory/RULES.md::## Universality across projects "never takes a default branch silently"; 141, 157, 170 -> factory/RULES.md::## Text shown to a person "Everything a person decides at a gate has an executor"; 142 -> same heading "a free answer goes verbatim to the performer"; 145 -> factory/RULES.md::## Minimal code "The gate boundary".
  - Repeated sub-kind rows (Msub, Mtop; 122-126, 195-200, 214) are listed above.
- OLD-CODE: 030 (guard tokenizer vs shell), 032 (sorted(Path) order Windows vs Linux), 033 (os.chdir into deleted project), 073 (id reuse EP1-14/EP1-47), 107 (told_world double scan), 108 (spec phrase error), 110 (calibration notes, cmd_archive owner), 111 (Lead chore on refusal count), 138 (ticket without heading stops S0), 139 (obligation marker read only from Python), 174 (guard heredoc refusal), 185 (dashboard redraw 2.4 s per commit), 186 (S6 dispatch launches nothing).
- NOT-AN-IDEA (94): 036-072 (headers, file counts, pile counts, sum, sub-kind counts; 062-072 are counts, 073 is OLD-CODE), 074-089 (list pointers, origin counts, owner-quote pointers), 113, 114-121, 127-129, 149-156, 162-163, 177, 187-194, 201-209 (owner quotes), 216 (duplicate row).

4. TRAIL
Read: C:/Users/i_mas/AppData/Local/Temp/claude/s/998340379155/scratchpad/ideas/brief.md; .../ideas/s8-problems.md; forge/archive/20261125-forge2-light-factory-plan.md (lines 216-365, 1176-1325); factory/RULES.md (all); factory/craft/questions-to-person.md (1-90); factory/data/empty-outcomes.yaml; factory/data/hosts/codex.yaml; factory/craft/test-case.md, test-code.md, manual-pass.md, test-data.md, stand.md, report.md, regression.md, red-analysis.md, bug.md (grep windows only).
Grep/Glob: factory/craft/*.md headings (^#{1,3} ), factory/**/* glob, forge/specs/**/*.md glob; patterns: zst|chdir|no_selection_form|Jira|launcher|read limit; repair|rounds? (limit|cap)|relaunch; jira|tracker key|ticket key|key form; health|proxy (stand.md); worktree|working tree (factory); round/repair/attempt in factory/data; windows|TEMP|fold (factory/tools/paths); jsonl|zst|gzip|rollout (factory/tools/host_adapter); rollout|zst in forge/ excluding archive; red main|fixer|починщик in forge/COORDINATOR.md, CLAUDE.md, forge/specs/20261125-*; "--block|leftover|tails|остат" in factory; "provocation|sensitivity probe|source text" in factory; latency|slow|wall time in factory; forge/worklist.yaml and forge/owner-words.yaml with -o windows (positive controls: "merge" shape hit forge/COORDINATOR.md line 92).
Positive controls run: same regex shape with "merge" hit COORDINATOR.md, so the "red/main" empty result is a negative with a control.

Not done
- Spec cards: 838 spec files; only a few grep checks on 20261125-* and comparison/return terms. Plan §5 "closed by" claims were checked only where a factory craft page or RULES line was found; other plan closures are not confirmed in spec cards.
- Not opened: factory/tools/free/answers.go, factory/data/secret-patterns.yaml, factory/tools/dashboard/cmd.go, factory/tools/local/store.go (only grep), Go test files beyond grep hits.
- worklist.yaml and owner-words.yaml searched with a few terms only, not for every row's wording.
- The 22 rows that are counts, headers or quotes were classed NOT-AN-IDEA on their text alone; their referenced nodes were not opened.
- Codex tool surface (010) and Windows (011) verdicts rest on codex.yaml and paths.go headings only.
- Verdicts for rows with the same idea were grouped; no row was skipped.

## t-10885VHO, slice s9a

DIGEST t-10885VHO (scout, slice s9a-backlog.md, 148 rows). Paths are under C:/QAFactory/forge2-repo/. Verdict rule for multi-idea rows: the worst idea counts, ordered UNCHECKED > NOWHERE > PART > BUILT > OLD-CODE.

1. COUNTS (sum 148)
BUILT 35 | SPEC 0 | DROPPED 0 | PART 37 | NOWHERE 13 | UNCHECKED 1 | OLD-CODE 61 | NOT-AN-IDEA 1

2. PART, NOWHERE, UNCHECKED (one line each: id, idea, what is there / what is missing, wordings)
- B-006 manual route S4->S6 with empty automation scope: there is factory/craft/manual-pass.md and factory/data/empty-outcomes.yaml (unread) / no zero-automate preflight.
- B-020 targeted edits of artifact rows or sections: factory/tools/record/edit.go has Add/Revise/Stale under a lock / no section view or manifest-set editor.
- B-021 price of role-to-role form (code-derivable vs judgement fields): RULES.md::Contracts between code and roles, RULES.md::Measurement and money (friction) / no per-form price line.
- B-022 measure effect of cards on all roles: RULES.md::Minimal code (card needs a known-outcome check) / no per-role effect measure.
- B-030 artifact rewrite drops keys, human words lost: forge/PRINCIPLES.md P4 "passed on in YAML, so that nothing is lost"; RULES "One artifact, one writer" / no key-loss check on rewrite.
- B-050 one criterion for answers outside the options: craft/questions-to-person.md::Their words after a question / no critical vs not-critical rule. Wordings: critical|outside the options|free answer.
- B-061 "skipped by our decision" vs "product has no such surface" (blocks delivery): craft/requirements.md "A skip is never your own call" / no "no such surface" wording.
- B-063 word "defer" on gate B changes only the record: craft/stand.md "Only the person's explicit word to defer" / no statement that defer writes only the record.
- B-078 collected material not cited downstream narrows collection: craft/requirements.md "each has one outcome: used, not relevant" / no downstream-citation check.
- B-079 rework cost split by repair cause: forge/PRINCIPLES.md P18 "Rework is the role's spend" / no cause split; no retro page in factory/.
- B-084 dashboard tab per task with spend per agent: factory/data/dashboard.yaml title_by_ticket and sum_by_agent / per-task agent breakdown not seen.
- B-092 run on unfamiliar project without onboarding: craft/onboarding.md "Find each topic in the project before you ask" / no no-onboarding path.
- B-093 build as witness, no commit on red build: onboarding.md key commands.build / no rule that a red build blocks.
- B-096 inventory of existing hooks at onboarding ("no access = unknown"): onboarding.md "A source you could not open is unavailable" / no hooks inventory.
- B-101 selftest and install smoke on macOS/POSIX before release: forge/specs/20261222-first-release-notes.md "only the Windows and Linux amd64 ones have been run by us" / no macOS run step. Wordings: macos|darwin|posix.
- B-103 seeded-defect corpus with measured recall for code critic: measure/seeded/ holds scout exams / none for code critic.
- B-157 commit accepted topics as you go: forge/COORDINATOR.md contains "local commits" (sentence not read) / rule not confirmed.
- B-179 S5 window closes with no terminal results: craft/report.md::What counts as proven "not proven" / no window-level gate.
- B-185 each Then names the broken twin it must catch: craft/check-selection.md "otherwise it cannot fail" / no twin naming.
- B-187 optional --task view for comparison runs: dashboard by-ticket tab / no comparison filter.
- B-188 P16 level and merge wording in role texts: craft/levels.md ("no case ceiling by story size") / unit-merge and designer parameter rules not found.
- B-189 partition registry per new production grammar: craft/test-design.md::Equivalence classes, Boundary values / no per-route registry line.
- B-190 reuse brief from S1 to automator; fit verified by completeness: craft/automate.md::What to automate / no reuse brief.
- B-191 case-to-test many-to-many, extend existing, pick level: craft/automate.md, forge/PRINCIPLES.md P17 / code-critic judging the automator's level not in craft.
- B-202 big change to critic in finished pieces: forge/COORDINATOR.md Critic gate "A diff over about 100 lines" / per-piece witness absent.
- B-217 expected value moved in a data module after a red is not detected: RULES "never re-read the requirement until the test agrees" / no fingerprint of data modules (not searched).
- B-220 onboarding probes a command, proposes, applies on approval: craft/onboarding.md commands keys / no propose-and-apply step.
- B-227 ladder of checks with executor and record per rung: forge/PRINCIPLES.md P19; craft/manual-pass.md "executed by agent, no evidence" / rung 5 (another environment) executor not found.
- B-234 onboarding finds all project rules and asks before taking each: onboarding.md "team_rules" / no per-item confirmation.
- B-236 snapshot provenance (who typed the text): forge/PRINCIPLES.md P5 "preserve their original content and provenance" / no origin field.
- B-238 ticket-read cost tied to task; pending calls closed: P18 and dashboard "no ticket" row / no pending-close rule.
- B-242 model id checked at start: RULES "The factory binds no model" / no start probe.
- B-257 build version on stand is a question, not a block: onboarding.md "the version or build on the stand" / no question path.
- B-269 baseline before the change: P20 "before / now difference is always highlighted"; manual-pass "before the action" capture / no baseline capture before change.
- B-281 baseline identity must be matched by code: same sources as B-269 / no identity match.
- B-283 unknown stand identity must not key a rehearsal as same: RULES Measurement "An unknown is never reported as a fact"; craft/bug.md "The same stand twice is not a second reading" / no identity key rule.
- B-288 manual check producer and handed-to-person record: craft/report.md::Left with you, open items and assumptions / no producer of a manual-human result.
- B-090 UNCHECKED: principle P2 and P31 in forge/PRINCIPLES.md; runner adapter not searched in factory/.
- NOWHERE (13):
  - B-064 prep story with no implementation: wordings "no implementation|before (the|any) (code|implementation)|preparatory" in factory/.
  - B-095 scout scope doc in manifest checked by strategist: "(scope|suite).{0,40}(manifest|test set)" in factory/.
  - B-097 several stories at once, worktree per story: "worktree|two requests|several requests|open requests" in factory/.
  - B-102 release consistency review checklist: "consistency review|release (review|checklist)|four agents" in forge/COORDINATOR, TESTING, BOOT, FACTORY.
  - B-104 live platform acceptance (Android/iOS, OS matrix): "android|iOS" in factory/.
  - B-105 weekly cross-project analytics: "weekly|cross-project|across projects" in factory/.
  - B-229 project report to our team in intake format: "to the factory team|our team|feedback" in factory/.
  - B-237 lists and comments as one line per element: "one line per|line per (comment|item|element)" in factory/ (only unrelated hits).
  - B-239 second run on same story refused by a live lock: "lock|lease|in use by|already running" in factory/tools/free non-test (only ask.go "takes no lock").
  - B-240 attachment size/type policy, image resize: "attachment|image|picture|video|file size" in factory/craft (screenshot only).
  - B-241 Jira wiki markup on write: "jira|markdown|wiki" in factory/ (no Jira wording).
  - B-244 headless run from CI with concurrency key: "concurren|resource_group|headless" in factory/ (test-design only).
  - B-262 auto-update enabled on install: "auto-?update|autoupdate" in repo excluding archive (2 files: measure runbook-win.md, a forge review).

3. BUILT, SPEC, DROPPED (id -> place "quote")
- B-028, B-280 -> factory/RULES.md::Refusals and doors "The class of a refusal says whose fault it is"
- B-029 -> factory/RULES.md::Identity and evidence "An identifier is resolved through the tool that produces it"
- B-045 -> factory/RULES.md::One action, one way, everywhere "A tool that exists for a problem is wired everywhere"
- B-249 -> factory/RULES.md::One action, one way, everywhere "A fact with a reader function is read only through it"
- B-051 -> forge/siblings.md::"Siblings: the symmetry map" (forge map; old design/factory-map.md not present)
- B-062, B-182 -> factory/craft/bug.md::Examples "A test that cannot be written: `no red test: <why>`"
- B-081 -> factory/craft/bug.md::Manifestations, links, duplicates, look around "A bug with several manifestations lists each"
- B-085 -> factory/data/dashboard.yaml::labels.en "By request and stage" (stage rows in factory/tools/dashboard/page.go::stageRows)
- B-094 -> factory/craft/test-case.md::title "in the project's form"
- B-138 -> factory/tools/dashboard/price.go::ParseRates "reads the list form"; factory/data/rates.yaml
- B-141, B-278, B-279, B-282 -> factory/RULES.md::Measurement and money "An unknown is never reported as a fact"
- B-142 -> factory/RULES.md::Contracts between code and roles "A path a role needs is given to it"
- B-145 -> factory/RULES.md::Text shown to a person "Everything a person decides at a gate has an executor" (weaker placement)
- B-152 -> factory/craft/red-analysis.md::Flaky "Under the number in force it is not flaky yet"
- B-154, B-166 -> factory/RULES.md::Refusals and doors "never names a path or tool the refused party cannot reach"
- B-175 -> factory/RULES.md::Contracts between code and roles "a command in that role's own permitted set must emit it"
- B-165 -> forge/PRINCIPLES.md::P13 "the pass is recorded in the findings"
- B-168 -> factory/craft/report.md::What counts as proven "Stale or missing freshness reads"
- B-171 -> factory/craft/report.md::Order, words and numbers "No factory word, internal id or machine state"
- B-178 -> factory/RULES.md::Writing factory code "writes line-buffered"
- B-198 -> factory/tools/dashboard/page_test.go::TestPageViews `(src|href)="[^#]`
- B-221 -> factory/RULES.md::Identity and evidence "Evidence of execution is not evidence of coverage"
- B-246 -> factory/craft/requirements.md::Where the sources are "never recorded as unreachable by probe"
- B-253 -> factory/RULES.md::Continuity between stages "Every required list or field declares its empty outcome"
- B-254 -> factory/craft/onboarding.md::Craft "account variable names by role" (stands key)
- B-261 -> factory/RULES.md::One action, one way, everywhere (heading)
- B-264 -> factory/craft/questions-to-person.md::How to ask "A question never stops the work"
- B-284 -> factory/RULES.md::One action, one way, everywhere "One artifact, one writer"
- B-286 -> factory/RULES.md::Continuity between stages "Every field read has a producer"
- SPEC: none. DROPPED: none found (see Not done).

4. OLD-CODE (61, id list): B-024 B-025 B-027 B-040 B-041 B-042 B-046 B-048 B-070 B-071 B-073 B-074 B-075 B-077 B-080 B-082 B-091 B-106 B-107 B-136 B-137 B-140 B-143 B-153 B-161 B-162 B-164 B-167 B-169 B-170 B-173 B-174 B-176 B-180 B-183 B-200 B-203 B-205 B-214 B-215 B-218 B-219 B-232 B-243 B-247 B-248 B-251 B-252 B-255 B-258 B-265 B-267 B-268 B-270 B-273 B-274 B-275 B-276 B-277 B-285 B-287
NOT-AN-IDEA (1): B-100 (a status fact about the old install and its rollout).

5. TRAIL
Read: brief.md; s9a-backlog.md; factory/data/dashboard.yaml (lines 1-112); forge/PRINCIPLES.md (lines 1-43); factory/RULES.md (grep "^- " and "^## "); forge/specs/20261222-first-release-notes.md (grep); forge/ci-jobs.json (grep); forge/COORDINATOR.md (grep only); factory/tools/record/edit.go (grep "^func|^//"); factory/tools/dashboard/page_test.go (grep "^func Test").
Glob: factory/**/*; forge/**/*.md; .claude/**/*.md; forge/tools/*.py; forge/*.md; *.md at root.
Grep (factory/ unless noted, testdata excluded where stated): flak|re-?run; dashboard; cost|price|budget|spend; attachment|comment|wiki|markup|confluence; defer|postpone; retro; macos|darwin|posix (repo, no archive); auto-?update (repo, no archive); CONTRIBUTING|AGENTS.md; handed.to.person; craft headings "^#{1,3} "; forge/*.md headings; "^\W*P\d+"; lock|lease|concurren|parallel; cache|ttl; compile; image|picture|screenshot|video; jira|tracker; same ticket twice; unavailable|retired|model id; runs-on|macos (forge/ci-jobs.json); no implementation|preparatory; worktree|two requests; pending|external call (factory/tools/dashboard); staged|git show (forge/tools); one line per; provenance|pasted; android|iOS|weekly|headless|to the factory team; scope and test set; count of "B-\d{2,3}" across repo (194 hits in 49 files, mostly forge/archive, not used for mapping); glob measure/seeded.

Not done:
- forge/worklist.yaml and forge/owner-words.yaml: only a few term searches with unreadable long lines; no record read in full; no DROPPED verdict. Owner-word hits for dashboard, retro, flaky, defer, backlog exist but were not opened.
- forge/archive/20261125-forge2-light-factory-plan.md: not searched for decided drops.
- factory/craft pages: headings and grep windows only, not full text. Some heading placements (RULES lines to headings, bug.md, report.md) are inferred from line position.
- Rows cut at the display limit (B-185, B-190, B-191, B-237, B-238, B-246, B-247, B-261, B-264, B-270, B-273 to B-277, B-280): verdicts on the readable part only; BACKLOG.md not opened.
- B-157, B-217, B-281: partial; B-090 UNCHECKED.
- Single search per NOWHERE wording, scoped as stated; positive controls: "concurren" matched factory/craft/test-design.md, "one line per" matched questions-to-person.md, "flak" matched red-analysis.md.
- forge/specs and forge/archive not searched for the ideas beyond the listed files; forge/board, measure/ not searched.
- No live-state claims made.

## t-10886VHO, slice s9b

DIGEST t-10886VHO: s9b-backlog.md slice, 148 rows (B-289 .. B-460), one verdict per row. Repo: C:/QAFactory/forge2-repo.

1. COUNTS (sum 148)
BUILT 6 | SPEC 0 | DROPPED 0 | OLD-CODE 80 | NOT-AN-IDEA 1 | PART 54 | NOWHERE 7 | UNCHECKED 0.
Policy: BUILT = implemented in code, data or a craft page. PART = stated only in RULES.md / CLAUDE.md / forge text, or partly present; the missing piece is named. OLD-CODE = repair of old internals with no idea a tester or forge developer in the new factory needs. Multi-idea rows: worst of NOWHERE > PART > BUILT; OLD-CODE and NOT-AN-IDEA neutral. Rows cut at ~700 chars in the slice were judged from the readable part (no full BACKLOG.md row read).

2. NOWHERE (7), with the wordings searched
- B-128 -> size per ticket type, no ceiling by type. Searched sizing|size cap|ceiling|size in factory/ (RULES.md l.73 "size cap" is unrelated; craft/levels.md "ceiling" is check levels; dashboard/page.go "sizing" unrelated). Missing: any size rule.
- B-322 -> dashboard shows another story's bug. Dashboard shows no bugs at all; \bbugs?\b in factory/tools (non-test) hits only exit_check/trace.go. Missing: a bug view per story.
- B-401 -> journal validator recheck of merged lines. Searched "MERGE_HEAD|merge" in forge/tools/journal.py: only merge-base lines. Missing: merge-line recheck (forge/worklist.yaml notes a merge driver for worklist and owner-words only).
- B-408, B-450 -> HTTP User-Agent, 403/HTML body classified as token refusal. No HTTP client in factory/ (net/http|http.Client|http.NewRequest|User-Agent: none; os/exec only in tools/changes/changes.go and tools/dashboard/end.go). Forge/archive "User-Agent|403|WAF|Cloudflare" hits unrelated. Missing: any HTTP error classification.
- B-413, B-448 -> Windows console code page for Russian output. Searched chcp|codepage|SetConsoleOutputCP|CP_UTF8|cp1251|cp866|console in factory/ and forge/: none relevant. archive/20261125-forge2-light-factory-plan.md l.393 names "кодировка консоли" as a Windows risk (a mention, not a decided drop). Missing: console handling.

3. PART (54), grouped by idea
- Rule stated in RULES.md, no mechanism:
  B-289 owner per reason, deferral only by person's word, closed suffix list (RULES.md::Delivery and reporting l.42; ::Refusals and doors l.15; missing: owner-vocabulary test, suffix list, pending state not searched in code).
  B-290 freshness gate records what it read (RULES.md::Continuity between stages l.97, l.101; missing: the freshness gate).
  B-292 person text shows no script name, only the answer key (RULES.md::Text shown to a person l.21; missing: enforcement; the stale texts are old code).
  B-294 ban not passed by workaround; config approval needs person reference (RULES.md::Refusals and doors l.15; missing: config-approval guard, approval audit).
  B-126, B-342, B-362 refusal names a usable door, never a dead end, command presence not phrase (RULES.md l.11, l.17, l.28; missing: guard code, door texts checked in code).
  B-336, B-343 person's words verbatim, file or stdin route, no truncation (RULES.md l.17; craft/questions-to-person.md l.60; missing: word-file routes, truncation and BOM not checked).
  B-416 performer settles report-read gap before asking a person (RULES.md l.17; missing: report reader and cure route).
  B-129 route per source recorded in S1 (RULES.md l.16, l.101; missing: per-source route record).
  B-398 unknown never reported as fact (RULES.md::Measurement and money l.59; factory/tools/dashboard/price.go and capture.go exist; usage-completeness flag not checked).
  B-361 stand answer carried by case, gate B asks only on change (RULES.md l.101; craft/stand.md; missing: case-keyed carry and re-ask rule).
  B-350 superseded answer says so (RULES.md l.101; missing: card wording).
  B-341 decision words, one bug-count formatter, gate-A repeat (RULES.md l.15, l.89; missing: verdict-paragraph formatter).
  B-355 test-path markers as project data, owner decides (RULES.md l.82; missing: marker table; no marker list in factory/data listing).
  B-405 tracker key form and B-406 delivery command forms in one data table (RULES.md l.82; factory/data/assignments.yaml has a delivery kind only; no key-form regex or table found in factory/).
  B-407 closed variety in data: test-file recognisers, runner codes, stage words (RULES.md l.81, l.82; missing: data table; no test-file recogniser in factory/).
  B-415 test folder is a project word in config, markers are not a gate (RULES.md l.82, l.84; craft/test-data.md "The project's data policy first"; missing: config key).
  B-404 test-run guard knows all runners (forge/tools/dispatch.py warns on wide pytest runs only; CLAUDE.md Worker duties narrow target; missing: multi-runner forms).
  B-458 runner config part of run fingerprint (RULES.md::Measurement and money l.57; missing: fingerprint code, "fingerprint" in factory/ non-test: none).
  B-377 several checks in one red, independent vs dependent (craft/red-analysis.md::Independent and dependent checks inside one red; missing: probe precedence, no probe code).
  B-337, B-373 live probe mutates the test's assertion for any language (craft/check-selection.md l.20 "Think in mutations"; craft/manual-pass.md l.21 positive control mutates; forge/tools/mutate_once.py; forge/worklist.yaml record "shared mutation runner takes Python targets", done 19.12.2026; missing: non-Python assertion probe in factory).
  B-368, B-445 verdict-giving check has a gate-registry row (factory/data/gate-rules.yaml, rows X1, X7, T1, T2 with owner/door/debt; missing: rows for verdict-giving checks; probe words and recovery detector absent).
  B-431, B-459 consumer table with error direction (forge/siblings.md exists; "consumer|direction|error" no match; missing: consumer table).
  B-433, B-434 shell reader and indirection (forge/specs/20261219-free-road-safety-hook-seams.md "Rulings on the shell reader's code review", l.76-82: heredocs, quotes, comments covered; "command string given to another program" is not chased by ruling; missing: eval, python -c, pipe to shell, ssh, which that ruling excludes).
- Code or craft partly present:
  B-315 bug path (craft/bug.md::Form and place l.5 "in the project's bug form and place"; missing: path check).
  B-319 config keys default, env-file priority (RULES.md l.83, l.98; missing: env priority and template key, not checked).
  B-324 secret ref prefix one rule (factory/tools/secret_rows/secret_rows.go:39 varRef; missing: env: prefix check, not verified).
  B-349 hard links bypass guard (factory/tools/local/store.go:326 "avoids writing through an existing hard link"; forge/specs/20261219-free-road-safety-hook-seams.md l.71 junction tests only; missing: hard-link creation as write marker, guard).
  B-437 one git-top reader (factory/tools/paths/paths.go::Find, marker walk; missing: callers and GIT_DIR handling not checked).
  B-439 P18 spend and judge settings (factory/tools/dashboard/price.go, capture.go; RULES.md l.54; missing: judge settings).
  B-409 .gitattributes eol (factory/.gitattributes "* text=auto eol=lf" is present; missing: tree-diff message in factory/tools/install, not checked).
  B-121 digest from the returned role's transcript (factory/tools/host_adapter/transcript.go, card L-430PKP; missing: which file a return digest reads, not verified).
  B-122 reason owners, factory defects apart (RULES.md l.42-44; factory/tools/collect factory_findings collector; missing: owner check in code).
  B-123 skip by product vs by factory decision (RULES.md l.44; missing: requirement-to-plan sync and case link).
  B-124 one report build command (RULES.md l.15, craft/report.md::Where the work lives; missing: report verb, not in factory/cmd/factory file list).
  B-125 scripts refuse unknown flags (Go FlagSet ContinueOnError: factory/cmd/factory/record_cli.go:39, exit_cli.go:43, tools/install/install.go:46; missing: --help and silent-run not checked).
  B-131 exit gate full findings, waiver by block id (craft/questions-to-person.md waiver; craft/report.md l.42; factory/tools/exit_check/result.go not read; missing: block-id waiver).
  B-133 unverifiable goes to a person or back as a gap (craft/automate.md l.12-13; missing: manual-human mapping, charter API surface).
  B-110 unbuilt judgments (craft/test-data.md "never goes into a test"; craft/requirements.md; missing: judge code, PII check).
  B-111 judge calibration (forge/calibration.md; missing: factory-side judge calls and set; calibration.md body not read).
  B-365 words-file route for stand and revoke (factory/tools/free/answers.go exists; route list not checked).
  B-309 duplicate measure (forge/tools/clone_ratchet.py, card C1-3, ratchet; missing: grouped duplicate report artifact).
  B-410 one session-id carrier (factory/data/hosts/claude-code.yaml l.21 session_id_from CLAUDE_CODE_SESSION_ID; missing: SessionStart-written carrier for hand-run commands).
  B-411 onboarding notes on disk, compaction (craft/onboarding.md; factory/tools/local/store.go; missing: per-phase notes; compaction not checked).
  B-414 environment property recorded once (craft/stand.md l.4, l.10: owner; person's word to defer; missing: property record never re-asked).
  B-295 approval-log lock (factory/tools/local/store.go record lock l.325; missing: lock on onboarding approval log).

4. BUILT (6), place and quote
- B-298, B-348, B-370 -> factory/tools/paths/paths.go::Find ("Find walks from the physical working directory"); RULES.md::Delivery and reporting l.49 "one path resolver".
- B-321, B-412 -> factory/tools/paths/paths.go::Find (marker walk); RULES.md::Delivery and reporting l.49 "a project may sit in a subfolder of a git repository".
- B-323 -> factory/tools/exit_check/trace.go::bugs "Reference only live bugs and evidence." (exit check per story).

5. SPEC (0), DROPPED (0), UNCHECKED (0)
No spec or decided-drop record was matched to any row. The worklist.yaml and owner-words.yaml greps (wordings in Russian and English, see Trail) gave no open or dropped record for these ideas.

6. OLD-CODE (80), id list
B-112 B-291 B-293 B-296 B-297 B-300 B-305 B-308 B-310 B-127 B-130 B-132 B-311 B-312 B-316 B-317 B-318 B-320 B-325 B-326 B-327 B-328 B-329 B-330 B-332 B-333 B-334 B-335 B-344 B-345 B-347 B-351 B-357 B-360 B-363 B-366 B-367 B-374 B-378 B-379 B-381 B-382 B-383 B-384 B-385 B-386 B-387 B-388 B-389 B-390 B-393 B-394 B-395 B-397 B-402 B-403 B-421 B-422 B-423 B-424 B-425 B-427 B-428 B-429 B-430 B-435 B-436 B-438 B-440 B-441 B-442 B-443 B-444 B-446 B-447 B-449 B-451 B-452 B-453 B-460

7. NOT-AN-IDEA (1): B-391

8. TRAIL
Read: brief.md; s9b-backlog.md (all 148 rows); factory/RULES.md (full); factory/.gitattributes; factory/data/gate-rules.yaml (l.1-60); factory/data/hosts/claude-code.yaml (grep); craft/stand.md, craft/bug.md, craft/automate.md (grep); forge/specs/20261219-free-road-safety-hook-seams.md (grep l.71, l.76-82); factory/tools/paths/paths.go (grep, header); forge/tools/clone_ratchet.py (header).
Globs: factory/**; forge/*; forge/tools/*.py; .claude/agents/*.md; .claude/skills/*/SKILL.md; forge/worklist.yaml, owner-words.yaml, archive/20261125-forge2-light-factory-plan.md; .githooks/* (none); forge/siblings.md; forge/mechanisms.json; forge/budgets.json; forge/ci-jobs.json.
Grep (headings): factory/RULES.md, factory/craft/*.md, factory/START.md, forge/COORDINATOR.md, FACTORY.md, PRINCIPLES.md, BOOT.md.
Grep (content, -i unless noted): "stand gap|stand_gap|gap"; "(person|human|owner)'?s? words?"; "test.?path|is_test"; "hard ?links?|mklink|st_nlink|os\.link"; "User-Agent|WAF|Cloudflare|403" (factory/ and forge/ process); "cp1251|UTF-?8|encoding|reconfigure|console"; "gitattributes|CRLF|autocrlf|eol="; "session[_ -]?id|CODEX_THREAD|CLAUDE_SESSION"; regexp.(MustCompile|Compile) in factory non-test; "net/http|http.Client|http.NewRequest|os/exec|exec.Command" in factory non-test; "ticket.{0,20}(key|form)|tracker"; "pytest|jest|go test|dotnet test|run_suite" in factory md/yaml/go and forge hooks/tools; "fingerprint|sizing|size cap|ceiling"; "chcp|codepage|SetConsoleOutputCP|CP_UTF8|cp1251|cp866|console"; "waiv|remedy|the fix:|unverifiable|manual-human|words-file|verbatim|truncat"; "ContinueOnError|NewFlagSet|--help|unknown (flag|option)"; "MERGE_HEAD|merge" in forge/tools/journal.py; "digest|transcript|WriteFile|atomic" in factory/tools/free; "\bbugs?\b" in factory/tools non-test; "net/http"-style hits above.
Russian and English on forge/worklist.yaml and forge/owner-words.yaml (-o windows, 80/100 chars): "User-Agent|403|hard ?link|жёстк|кодировк|encoding|CRLF|gitattributes|monorepo|подпапк|ключ тикета|ticket key|merge request|маркер|test.?path|мутац|mutation|judge|суждени|PII|персональн|отпечат|заметк|онбординг"; archive plan: "кодировк|консол|User-Agent|жёстк ссылк|hard link".
Positive controls (same tool, same filters): "os/exec" and "exec.Command" matched (net/http-type query found no HTTP client); "merge-base" matched in journal.py (merge query); "hard link" matched store.go:326; "console" matched forge/tools/archive.py:657 (NOWHERE query for console); "ceiling" matched levels.md:12 (size query); "kodirovk"-stem matched owner-words (Russian query); "bugs" matched exit_check/trace.go (bug query).

Not done
- Full BACKLOG.md rows (plans/BACKLOG.md) were not read; rows cut in the slice were judged on the readable part. Verdicts on tails may change.
- forge/worklist.yaml and owner-words.yaml were searched by windows only, not read whole; archive plan and forge/specs 20261125 parts only keyword-searched.
- Not read: forge/siblings.md, forge/calibration.md, forge/tools/mutate_once.py, clone_ratchet.py body, factory/tools/dashboard/page.go, exit_check/result.go, free/answers.go, host_adapter/transcript.go body, craft pages beyond headings and targeted greps.
- Not searched: compaction hooks; factory/cmd/factory/main.go verb list; "fingerprint" in forge/tools; judge code in forge/ beyond the listed hits.
- PART lines that say "missing" for enforcement are judgments of absence in the searched files only; no runtime checks were run (read-only role).
- No judgment on whether any idea is good (non-goal).

## t-10887VHO, slice s10

DIGEST t-10887VHO (scout, read-only). Slice: s10-candidates.md, 60 findings. Ids are the heading paths of that file, shown without the .md suffix.

1. COUNTS (33 + 17 + 1 + 0 + 1 + 0 + 7 + 1 = 60)
BUILT 33 | PART 17 | SPEC 1 | DROPPED 0 | NOWHERE 1 | UNCHECKED 0 | OLD-CODE 7 | NOT-AN-IDEA 1
Multi-idea findings: the worst idea verdict counts (NOWHERE > PART > SPEC > BUILT; OLD-CODE/NOT-AN-IDEA parts are not ideas).

2. PART, NOWHERE, SPEC rows (one line each)
- PART cost-dashboard/findings/20261027-aktivnost-doctor-ne-zakryta-cena-istorii-polovina and execution-report/findings/20261027-otkrytaya-aktivnost-cherez-granitsu-stadii: idea = price printed as a range with the gap named while two sources disagree (P18). Here: factory/tools/dashboard/price.go::Price "a gap is named in Why, the known part stays" (per-request pricing). Missing: two-source reconciliation and the "from ... to" range. Searched: range|диапазон|from..to|от..до in factory; "P18|price of a task" repo-wide.
- PART driver-controller/findings/20261027-identichnost-dispatcha-teryaetsya-pri-povtornom-ispolzovanii-sessii-agenta: idea = a dispatch keeps its own identity when one agent session serves several dispatches. Here: forge/COORDINATOR.md::Tiers and roles "the journal records each dispatch's model". Missing: nothing on one session carrying several dispatches or a binding that keeps every dispatch. Searched: reuse|identity|session in COORDINATOR and .claude; dispatch..identity and диспетч..идентич|сесси in forge, .claude, owner-words, worklist (only process-session hits; archive recon mentions only).
- PART execution-probes/findings/20261031-desktop-i-mobile-prilozheniya-bez-ruk-i-bez-gotovnosti-stenda: idea = the factory runs and checks desktop and mobile tests. Here: factory/craft/onboarding.md::Craft "surfaces" ("mobile app (platform, driver, app id)"). Missing: no craft route to run desktop or mobile tests or to check a device. Searched: desktop|mobile|appium|winappdriver|xcuitest|espresso in factory/craft and factory; десктоп|мобайл in worklist (plan titles only).
- PART gates-and-words/findings/20261031-trebovanie-v-not-planned-zabor-na-vykhode-s3: idea = a register requirement cannot be parked as not planned without a check. Here: factory/RULES.md::Delivery and reporting "A skip because the product lacks what a requirement demands blocks delivery"; factory/craft/report.md::Order, words and numbers ("skipped by plan"); status not_planned in factory/data/record-schema.yaml. Missing: a plan-stage fence. Searched: not planned|not_planned|skipped by plan in factory and forge; забор|Not planned in owner-words and worklist (no hit).
- PART grounding/findings/20261031-kandidat-defekt-iz-reestra-ne-dohodit-do-avtomatizatora: idea = a candidate defect in the register reaches the automator and gets a planned test. Here: factory/craft/requirements.md::Contradictions "Code and existing tests are observations and candidates only". Missing: any path from a candidate-defect row to the plan. Searched: candidate|candidate-defect|кандидат in factory/craft and forge.
- PART live-run-fvf/findings/20261112-kontrakt-selektorov-nikogda-ne-proveren: idea = profile selectors and the run command are verified before a plan relies on them. Here: factory/craft/onboarding.md::Craft "commands" (whether the run "ends by itself"). Missing: no rehearsal; onboarding Outcome says "You run nothing". Searched: rehears|dry run|run once|verif|selector in factory/craft.
- PART live-run-fvf/findings/20261112-kritik-koda-ne-zapuskaet-proby: idea = every check has a red probe before a review passes. Here: forge/PRINCIPLES.md::P29 "A red probe for every check"; factory/craft/red-analysis.md::"The control experiment". Missing: nothing requires a critic verdict to carry probe runs. Searched: probe|sensitiv in PRINCIPLES and factory/craft.
- PART live-run-fvf/findings/20261112-onbording-ne-umeet-opredelit-kak-voyti-na-stend: idea = onboarding finds how to sign in to a stand. Here: factory/craft/onboarding.md::Craft "stands" ("the sign-in scheme and the account variable names by role"). Missing: no rule to try the framework's sign-in routes before recording the scheme. Searched: sign-in|login|NextAuth in factory/craft; вход на стенд|NextAuth in worklist and owner-words (no hit).
- PART live-run-fvf/findings/20261112-onbording-zapisal-vhod-kodom-nevozmozhen-oshibochno: idea = a sign-in route recorded as impossible is checked by a second route first. Here: factory/craft/stand.md::Craft "Tell the stand from the product by a second route" (applies to a red). Missing: no rule for a negative access fact recorded by onboarding. Searched: second route|verif|negative in factory/craft.
- PART live-run-fvf/findings/20261112-s2-kartochka-i-reestr-stadij-rashodyatsya: idea = a stage's craft text and its role roster agree. Here: factory/RULES.md::Text shown to a person "One packet shown to a person does not contradict itself" (packets only). Missing: any agreement rule for stage texts; factory/data/stages.yaml has no role roster. Searched: roles|role in stages.yaml (none); contradict|disagree in factory.
- PART live-run-fvf/findings/20261113-avtomatoru-ne-dan-hodok-po-stendu: idea = a role gets the tool its work needs. Here: forge/PRINCIPLES.md::P14 "Roles get only the tools they need"; factory/RULES.md::Contracts "a command in that role's own permitted set must emit it". Missing: no check that a stage role has the command its work needs. Searched: walk|walker|tool in factory/craft.
- PART live-run-fvf/findings/20261113-trebovanie-proverki-rol-uznaet-v-moment-otkaza: idea = a role knows the command forms before its first call, not from a refusal. Here: forge/PRINCIPLES.md::P15 "A refusal says what is wrong and what is expected". Missing: no brief or craft line stating the command forms up front. Searched: refus in factory/craft and RULES only; backslash and playwright NOT searched in factory.
- PART onboarding-forge/findings/20261113-skan-zagruzchika-env-tolko-python-ostatok-osi-34: idea = the env file a test runner loads is found for any language. Here: factory/craft/stand.md::Craft "its environment file, secret store or CI variables"; forge/PRINCIPLES.md::P31. Missing: no loader or rule that reads the env file per language. Searched: dotenv|\.env|environment file in factory (secret-patterns.yaml only).
- PART release-next/findings/20261031-qa-explore-dolzhen-nayti-bagi-korziny-mybooks: idea = exploratory testing finds the known cart bugs. Here: factory/craft/exploration.md and deep-look.md (walk as a user). Missing: the goal "all 3 bugs in 2 of 3 runs" ("находит все 3 бага как минимум 2 из 3 раз", owner-words, dated 2026-12-15) has no card in worklist. Searched: 3 бага|все 3|2 из 3|exploratory|исследовательск in worklist and owner-words.
- PART speed-cost/findings/20261027-fb13-kontrakt-otchyota-issledovatelskih-nablyudenij: idea = a report contract for exploratory observations, coverage gaps and open product questions, with a writer. Here: factory/craft/report.md::Order, words and numbers ("what could not be checked"); forge/PRINCIPLES.md::P26. Missing: no artifact, writer or report line for observations without an oracle. Searched: exploratory-findings|наблюден..оракул|FB-13 in forge (archive only).
- PART thinking-roles/findings/20261106-parallelnost-okna-s5-i-hodoki: idea = work windows run in parallel by default. Here: factory/craft/stand.md::Craft "How many groups of checks run at once ... is a knowledge row"; factory/craft/red-analysis.md ("checks run in parallel"). Missing: a default-parallel rule for factory windows. The owner word W-526PKP (forge scope, 2026-12-12, "запускай всё что можешь в параллель") covers forge builders only. Searched: parallel|параллел in factory and owner-words.
- NOWHERE onboarding-hooks/findings/20261113-komponenty-puti-bez-potolka-dliny: idea = every component of a written path has a length ceiling. Searched: MAX_PATH|long path|path length|259|260|too long in factory and forge (none); длин..пути|предел..пути in forge (only a mention in forge/archive/20261125-forge2-light-factory-plan.md, "Windows — длина пути" in an environment list, not a decided drop).
- SPEC live-runs/findings/20261112-plecho-svobodnogo-agenta-v-sravnitelnom-progone: forge/worklist.yaml::L-251JGZ "Снять базовую линию свободного агента" (status open: last transition open to open, dated 2026-12-23, line 590); record 2048 "the free agent was compared more than once" is done. Yardstick also in factory/RULES.md::Writing factory code ("the yardstick is the free agent on that same model").

3. BUILT (place "quote"; ids grouped by idea)
- One writer / one reader / one road: codex/findings/20261013-binding-readers-writers, codex/findings/20261014-receipt-active-readers -> factory/RULES.md::One action, one way, everywhere "One artifact, one writer"; ::Continuity between stages "Every field read has a producer". driver-controller/findings/20261030-doroga-dirizhyora-ne-zapisyvaet-otvety-cheloveka-na-voprosy-gejta -> factory/RULES.md::Text shown to a person "code reads back only the offered tokens". execution-probes/findings/20261028-playwright-junit-otchet-ne-chitaetsya -> factory/RULES.md::Contracts "A path a role needs is given to it". thinking-roles/findings/20261106-kopii-zamka-fajla-v-pakete -> RULES.md::One action "A tool that exists for a problem is wired everywhere". thinking-roles/findings/20261106-novyj-skript-ne-zapisan-v-perechnyah -> RULES.md::One action "a contract change updates the reader, every producer and the test". thinking-roles/findings/20261106-odna-doroga-proby-na-vse-yazyki -> forge/PRINCIPLES.md::P31 "Different working paths for the same thing are a bug". thinking-roles/findings/20261114-f-r0-dve-dorogi-k-odnomu-registru-vopros-vladeltsu -> RULES.md::One action "One artifact, one writer"; P31.
- Gate, question, refusal, answer: gates-and-words/findings/20261009-gate-b-pravka-avtomatizacii-bez-ispolnitelya -> RULES.md::Text shown to a person "Everything a person decides at a gate has an executor". gates-and-words/findings/20261013-fabrika-ne-obeshchaet-nevozmozhnogo -> forge/PRINCIPLES.md::P5 "neither promises nor attempts what is impossible in advance"; factory/craft/questions-to-person.md::Whether to ask "What nobody can open, as the factory established, is a gap". gates-and-words/findings/20261031-otvechennoe-reshenie-klassa-sprashivaetsya-snova-na-sleduyushchem-okne -> questions-to-person.md::Whether to ask "An answer they have already given is cited, not asked again"; P5 "One recorded decision on a class holds". gates-and-words/findings/20261021-s5-finish-prinimaet-avtomatora-bez-raspiski-progona -> RULES.md::Continuity "an unknown never becomes a pass at a stage boundary". release-next/findings/20261102-strateg-sdaet-nezapolnennoe-i-krugi-dorabotki -> same quote; RULES.md::Continuity "Every required list or field declares its empty outcome". live-run-fvf/findings/20261112-dirizher-ne-ispolnil-slovo-vladelca-na-s5 -> forge/PRINCIPLES.md::P13 "A person's word carries the factory through any gate". live-run-fvf/findings/20261112-dirizher-ne-ispolnil-vybrannyj-variant-go-on -> RULES.md::Refusals "an option chosen, or its label alone". live-run-fvf/findings/20261112-pochinka-ne-vopros-cheloveku-dohodit-do-cheloveka -> RULES.md::Refusals "A stage may not require, to close, an artifact nothing". live-run-fvf/findings/20261113-s7-petlya-dirizhera-na-prieme-s6 -> P15 "A refusal says what is wrong and what is expected". live-run-fvf/findings/20261113-zapret-bez-dveri-s5-precheck-slovo-ne-provodit -> RULES.md::Refusals "A ban is never bypassed and never a dead end". release-next/findings/20261102-dirizhyor-pereskazyvaet-paket-gejta-a -> factory/craft/questions-to-person.md::How to ask "a closed set of answers, the price under each option". release-next/findings/20261102-p1-user-path-failures-no-code -> RULES.md::Measurement "An unknown is never reported as a fact". release-next/findings/20261102-p2-otkaz-kazhdogo-zaprosa-potoka -> factory/craft/check-selection.md::Techniques "Every function of the story is walked by a check". release-next/findings/20261102-p3-kritik-kejsov-vycherkivaet-fokus -> check-selection.md::Where bugs hide at planning "the value kept whole and the field still in focus". report-delivery/findings/20261009-ischerpannyy-limit-remonta-nedostatki-ne-v-otchete -> RULES.md::Refusals "at the story cap the current run finishes". speed-cost/findings/20261027-p4-generate-login-failed-vsegda-problema-stenda -> RULES.md::Refusals "The class of a refusal says whose fault it is".
- Numbers and records: execution-report/findings/20261027-18-rashozhdenij-dashboard-retro-i-istochnikov -> RULES.md::Measurement "When two records of the same quantity disagree"; report.md "Each figure is read from one source". forge/findings/20261009-b-331-zakryt-kommentariem -> forge/COORDINATOR.md::Owner's words and questions "decided by the Lead, until the owner's word".
- Evidence and walk: live-run-fvf/findings/20261113-pervyj-vzglyad-ne-dohodit-do-avtomatora -> forge/PRINCIPLES.md::P4 "Gathered material is passed on in YAML". live-run-fvf/findings/20261113-sravnenie-chernoviki-bagov-ne-podtverzhdeny -> P26 "no place stays 'not confirmed'". live-run-fvf/findings/20261113-sravnenie-net-krasnyh-testov-na-bagi -> factory/craft/bug.md::Steps and evidence "The failing test goes with the bug". live-run-fvf/findings/20261113-sravnenie-dokumenty-produkta-ne-prochitany -> factory/craft/requirements.md::Contradictions "what the product itself claims (help text, user or API docs)".
- Forge process: onboarding-forge/findings/20261021-nositeli-roli-odin-vladelec-bez-protivorechij -> COORDINATOR.md::Owner's words "a role rule has one home"; CLAUDE.md (each role's rules in its own agents file). onboarding-forge/findings/20261021-ostatki-pachki-kopyatsya-strokami-bez-ispolnitelya -> COORDINATOR.md::Acceptance "No tails". onboarding-forge/findings/20261026-kanon-vetki-v-ci-i-koroche -> CLAUDE.md::Worker duties "Locally run only the narrow test target the work needs".

4. OLD-CODE (ids only): conductor/findings/20261015-stage-done-stiraet-code-only-s6-stoporit-vhod-v-s7; driver-hosts/findings/20261019-cx1-3-queue-zst-rollouts; execution-report/findings/20261027-stop-pop-istorii-otkryvaet-segment-roditelya; onboarding-hooks/findings/20261030-guard-pre-tool-ssylaetsya-na-udalyonnyj-heredoc-re-nameerror; speed-cost/findings/20261027-host-probe-unverified-bez-nazvannogo-uslovija; thinking-roles/findings/20261106-plecho-b-shvy-pervogo-prohoda; thinking-roles/findings/20261106-testy-pytest-nevidimy-i-sverka-spek.
NOT-AN-IDEA (ids only): github-move/findings/20261105-pervyj-reliz-16-krasnyh-paketnyh-testov-na-main.

5. TRAIL
Read: brief.md; s10-candidates.md (60 headings counted); forge/PRINCIPLES.md (full); factory/RULES.md (full); factory/craft/questions-to-person.md (full); factory/craft/onboarding.md (full); factory/craft/stand.md (full); forge/COORDINATOR.md lines 100-118; factory/tools/dashboard/price.go (grep only); CLAUDE.md (system context).
Globs: factory/**/*, forge/**/*.md, forge/*.{yaml,json,md}, .claude/**/*.md, forge/archive/20261125-forge2-light-factory-plan.md.
Greps (positive controls: each pattern hit a known term in its target, e.g. "Whether to ask", "No tails", "The failing test goes with the bug"): headings of factory/*.md and forge/{COORDINATOR,PRINCIPLES,FACTORY,BOOT}.md; range|from..to|от..до (factory); P18|price; rollout|zst|compressed; junit|report_path; not planned|candidate|desktop|mobile|selector (factory/craft, factory, PRINCIPLES); verif|rehears|walk|parallel|lock; reuse|identity|parallel_windows (COORDINATOR); SendMessage|resume (.claude); dotenv|.env (factory); MAX_PATH|path length (factory, forge); identity/dispatch and Russian session/dispatch forms (forge, .claude, owner-words, worklist); свободн агент / free agent (worklist); 3 бага / 2 из 3 (worklist, owner-words); FB-13 / exploratory (forge).
worklist.yaml and owner-words.yaml were searched with -o short windows; ids were read where a window allowed; L-251JGZ status read from its history line.

6. NOT DONE
- Not opened: any plans/piles/ file (every finding text was readable as shown); no finding was cut at 900 characters that changed a verdict.
- BUILT verdicts rest on the rule or principle wording in the named file. I did not check code enforcement (factory/tools Go code, gate behaviour, stage caps).
- Worklist and owner-words were searched by keyword only, not read record by record; a DROPPED or SPEC record I did not hit by keyword could change a PART or NOWHERE verdict. Only NOWHERE rows got the Russian and English double search in the archive; PART rows got it in worklist and owner-words only.
- Not searched: "backslash" and "playwright" in factory (row 35); "negative" in factory (row 26); the factory Go lock helpers (row 54 rests on RULES wording only).
- OLD-CODE and NOT-AN-IDEA verdicts are my classification; no archive drop search was run for them, which the brief does not require for non-ideas.
- The ids are the heading paths without ".md"; I did not number them.
