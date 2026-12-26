# Scout digest t-11124DJU: where a per-change documentation answer and a documentation check would attach in forge

The scout's final message, verbatim (session 2cf7c849, 26.12.2026, for forge/specs/20261226-product-docs-plan.md).
Acceptor's note: item a6 is a list by first heading, bodies unread; the dispatcher's pattern was too wide. The plan's
intersections were read by the Architect, not taken from a6.

Scout digest t-11124DJU (recon only; facts, no verdict on the merits; no edits, no verification run needed; journal.py not run).

a1. forge/tools/dispatch.py
- Not found: `project differs`, `free agent`, `differs` (grep `project differs|free agent|differs|free.agent|otherwise`, -i, content; positive control: the `otherwise` alternative hit ~20 lines in the same file).
- Nothing in forge/tools/, forge/hooks/ or forge/ source checks `project differs:` / `free agent:` (grep `project differs|free agent|free_agent|project_differs` over forge/, files_with_matches; hits are only specs and docs: forge/COORDINATOR.md, forge/BOOT.md, forge/PRINCIPLES.md).
- `--otherwise`: `otherwise_problems` (each `;`-separated entry must match `<choice> -> <what happens>` or `none -- <why>`; a miss gives a `missing: otherwise -- ...` line); `problems` dispatches name "otherwise" to it; `check` runs `problems` over all header names, prints them, returns 1 if any, 2 for an unknown role; `new` calls `check` on the built header inside `prepared`; on non-zero it prints the header with `(not issued: refused)` and returns before `journal.write`. So a miss is a refusal: no task id, no prepare line.
- Triggers (`otherwise_problems`): every `designer` dispatch; a `builder` whose owns include `.` or a path related to `factory`. Other roles are not checked.
- `form_problems` checks only that `--otherwise` holds no newline, not its content.
- Printed fact line: `rows.append("otherwise: " + ...)` in header-building code (inferred to be `header`; not read in full).
- Rule source cited by the role files: factory/RULES.md "Universality across projects" and "Every choice has an otherwise" (heading match only; body not read).

a2. forge/calibration.md
- Verbatim part of row K3 (under 300 chars): "weekly reading: `gh run list --limit 100 --json attempt,conclusion,headSha`; a run with attempt above 1, or one sha red and then green, needs a fix commit of the test or a work-list record; none is a finding (tool: none yet)"
- Counts: numbered checks 1 to 52, all present in the table; K rows K1 to K21 (21); also B1, B9, R1, R2, PR1 (5).
- Document read against code: not found as a rule. Closest: K16 reads a carry ledger against old-forge headings (`carry.py check --source-root`). Others read documents against documents (33(h): CLAUDE.md, forge/COORDINATOR.md, forge/BOOT.md against each other) or plans against request.md (K18, K19).
- Trail: Read forge/calibration.md; Grep `against` (content, -o; count); Grep `against|README|FACTORY|documentation|doc` (count 25).

a3. forge/ci-jobs.json and forge/mechanisms.json
- ci-jobs row keys: id, command, card, state, local (opt.), group (opt.), setup, runner (opt.), feed (opt.; sub-keys row, before, run, after, command).
- 33 job ids in file order: tests, lint, clone, crap, size, universality, install-smoke, factory-build, go-fmt, go-vet, go-test, go-mod, go-dead, go-crap, go-crap4go, go-cognitive, go-staticcheck, go-errcheck, go-clone, go-race, go-fuzz, go-windows, install-smoke-windows, suppress, vulture, secrets, words, rule-cuts, worklist, carry, refs, landing, rates.
- mechanisms.json row keys (top-level key `rows`): id, protects, origin, cost, pays, detector, skip.
- Trail: Read forge/ci-jobs.json; Read forge/mechanisms.json.

a4. forge/siblings.md
- One axis: 1, "one road for one action (old SIBLING_MAP axis 34)": every place doing the same action (hook and its tool, script and its copy, a writer and a second writer of one store). Caught case: logs/journal/dev1.jsonl line 4721 (hook loaded its own copy; verdict split). Ends with "carry: FR-103".
- Trail: Read forge/siblings.md.

a5. .claude/agents/critic.md and builder.md
- Not found: any line saying a text is updated together with a code change. Trail: Grep `documentation|README|FACTORY\.md|update together|together with` (-i) on .claude/agents: no matches. Positive control, same tool and dir: `documentation|README|FACTORY|CHANGELOG|doc` returned hits.
- Lines that speak of docs or FACTORY (none is a documentation-update duty):
  - builder.md, doc-only witness: "A doc-only witness (a key-presence run) quotes its keys verbatim from the DoD before the run ..."
  - builder.md, "(old forge docs/RUNBOOK.md 9.8)" in the wait-loop rule.
  - builder.md: "A builder changing `factory/` reads `factory/RULES.md` whole before the edit and again before the report."
  - critic.md: "a docs-only or plan gate" (probe line); "prose out of scope (docs, plans)" (readers search).
  - critic.md, factory node verdict: "it carries its `project differs:` and `free agent:` answers as factory/RULES.md (Universality across projects) asks".
- Trail: Grep `\w*doc\w*|\w*README\w*|\w*FACTORY\w*|\w*text\w*` (-o, content) on .claude/agents.

a6. Top-level forge/specs/ files dated 20261218 or later naming FACTORY.md, README, START.md, CHANGELOG, "documents for the person", `project differs:` or `free agent:`
- Method: Grep pattern `FACTORY\.md|README|START\.md|CHANGELOG|[Dd]ocuments for the person|project differs:|free agent:`, path forge/specs, glob `/2026121[89]*.md,/202612[2-3]*.md` (anchored, so subfolders excluded): 111 files. Subject = first heading (Grep `^# `), glossed in English; bodies not read.
1. 20261226-team-factory-plan.md: plan, factory for a team of testers (v3)
2. 20261226-exam-model-family-spec.md: seeded.py model families, exact served id
3. 20261224-story-flow-part-D.md: story flow part D, documents, delivery, comparison
4. 20261225-mask-doors-lead-decisions.md: mask doors, coordinator decisions
5. 20261225-mask-doors-brief.md: mask doors, pair reading, "reply used" print
6. 20261225-ci-go-speed-lead-decisions.md: CI go-windows and go-race faster, decisions
7. 20261225-safety-trap-run-spec.md: trap run of the safety assessment
8. 20261225-forge-fixes-traps-draft.md: draft J, trap run before phase 5
9. 20261225-free-fixes-lead-decisions.md: free request fixes, track decisions
10. 20261225-free-fixes-spec.md: free request fixes, safety block, keep-or-undo, build under test
11. 20261225-free-fixes-brief.md: brief to designer, free request fixes
12. 20261225-safety-design-lead-decisions.md: safety phases 1, 2, 5, decisions
13. 20261225-story-flow-build-decisions.md: story flow build decisions, steps 2 to 4
14. 20261225-story-flow-part-Q62.md: story flow Q62, way out of ruling Q51's refusal
15. 20261225-tools-round4-lead-decisions.md: tools round 4, decisions
16. 20261225-safety-phase3-spec.md: safety phase 3, common block, release test
17. 20261225-mask-line-after-brief.md: knowledge.Redacted learns a token on the line after its word
18. 20261224-story-flow-seams.md: story flow seams and fork rulings
19. 20261225-safety-phase3-brief.md: brief to designer, safety phase 3
20. 20261225-score-cells-spec.md: cell rule of the scorer, score.py cells
21. 20261225-ao3-launcher-spec.md: launcher for ao3-wrapper, rootless stand
22. 20261225-safety-package-check-spec.md: safety phase 2, package check, secret-file rows
23. 20261225-factory-safety-assessment-plan.md: plan, factory on projects safely (v2)
24. 20261225-safety-design-brief.md: brief of two designers, safety phases 1, 2, 5
25. 20261225-emergency-stop-followups-lead-decisions.md: emergency stop follow-ups, decisions
26. 20261225-ceiling-words-spec.md: the person's own words at a ceiling stop
27. 20261225-ceiling-words-brief.md: brief to designer, ceiling words
28. 20261224-story-flow-part-D-later.md: story flow part D, later nodes
29. 20261224-story-flow-frame-plan.md: story flow frame of its one design
30. 20261224-story-flow-part-S2-later.md: story flow part S2, nodes N5 to N13
31. 20261224-story-flow-part-S2.md: story flow part S2, gates, stops, critic
32. 20261224-story-flow-part-S1.md: story flow part S1, leading and entry
33. 20261224-story-flow-part-S1-later.md: story flow part S1, later nodes
34. 20261224-story-flow-part-P-later.md: story flow part P, nodes P4, P5
35. 20261224-story-flow-part-P.md: story flow part P, a run and its proof
36. 20261224-story-flow-part-C.md: story flow part C, changes and expectations
37. 20261224-story-flow-part-C-later.md: story flow part C, nodes C3 to C8
38. 20261224-calibration-rows-draft.md: six calibration rows reworded
39. 20261224-nfr-depth-onboarding-spec.md: non-functional depth, asked once at onboarding
40. 20261224-emergency-stop-r4-brief.md: emergency stop phase 1, brief for r4
41. 20261224-emergency-stop-spec-r4-n1.md: emergency stop r4 part A, node N1 stop flag
42. 20261224-emergency-stop-spec-r4-n23.md: emergency stop r4, nodes N2, N3, ceiling
43. 20261224-craft-pages-brief.md: brief, twelve craft pages, one form
44. 20261223-emergency-stop-spec.md: emergency stop phase 1, stop flag, ceiling
45. 20261224-factory-blocks-spec.md: Factory page, three blocks
46. 20261224-dashboard-trends-spec.md: dashboard trends
47. 20261224-dashboard-archive-spec.md: dashboard archive
48. 20261224-rates-spec.md: prices of latest models, older work
49. 20261224-factory-page-spec.md: Factory page of the dashboard
50. 20261224-codex-price-spec.md: price of a request run in Codex
51. 20261224-testing-page-2-spec.md: Testing page after the owner's review
52. 20261224-rule-texts-readers.md: readers of the rule-text draft (no heading; subject from name)
53. 20261224-rule-texts-draft.md: texts of five rule changes, draft
54. 20261224-rule-texts-brief.md: brief, texts of five rule changes
55. 20261223-continuing-chat-money-spec.md: money of a chat continuing with a request
56. 20261223-testing-page-spec.md: Testing page on free requests
57. 20261223-story-code-out-spec.md: story flow code leaves the shipped factory
58. 20261223-open-questions-draft.md: open questions shown before a request closes
59. 20261223-cut-requests-draft.md: a request cut or on a pause
60. 20261223-open-questions-brief.md: brief, open questions before close
61. 20261222-1.1.0-release-notes.md: Light test factory 1.1.0 release notes
62. 20261223-tests-place-at-onboarding.md: tests' place asked once, at onboarding
63. 20261223-memory-measure-hard-plan.md: second memory measurement, hard questions
64. 20261223-review-fixes-spec.md: fixes after outside review of 1.0.0
65. 20261223-page-on-one-road.md: dashboard and spend on one road (two headings)
66. 20261223-review-fixes-spec-readers.md: readers of files the review fixes touch
67. 20261222-launched-road-out-draft.md: launched road leaves the factory, draft
68. 20261222-launched-road-out-brief.md: brief, launched road leaves the factory
69. 20261222-first-release-notes.md: first release notes and publishing steps
70. 20261222-night-decisions.md: Lead's decisions, night of 22.12
71. 20261222-first-release-node-order.md: nodes before first release, order, state, seams
72. 20261222-digest-and-selfcheck-out-rulings.md: rulings on digest and self-check draft
73. 20261222-safety-exit-check-rulings.md: rulings on safety exit-check draft
74. 20261222-duplicates-merge-draft.md: near-duplicate pairs merged
75. 20261222-knowledge-fix-draft.md: project knowledge does what the idea says
76. 20261222-digest-and-selfcheck-out-draft.md: digest check leaves; self-check verbs leave
77. 20261222-safety-exit-check-draft-readers.md: readers of safety exit-check draft
78. 20261222-safety-exit-check-draft.md: hook line leaves, one exit check by git
79. 20261221-release1-safety-scope.md: first release safety set, narrowed
80. 20261222-safety-code-review.md: safety code judged by the owner's goal
81. 20261222-release1-codex-row-draft.md: second measured harness (Codex) for safety hook
82. 20261221-release1-address-check-draft.md: release 1, simple address check
83. 20261221-addresses-r5-amendment.md: addresses and outgoing text, r5 amendment
84. 20261221-addresses-r5-brief.md: brief, addresses r5
85. 20261220-dashboard-n5-auth-draft.md: dashboard N5, serve access rule
86. 20261220-dashboard-requests-style.md: dashboard requests and stages
87. 20261220-dashboard-stage-tabs.md: dashboard stage table, tab per request
88. 20261219-release-addresses-outgoing-draft.md: release minimum, verified addresses, outgoing text
89. 20261220-ci-groups-draft.md: CI groups of short rows, push on main, release, tags
90. 20261220-dashboard-n4b-draft.md: dashboard free cut, node N4b
91. 20261219-package-assembler-draft.md: package assembler draft
92. 20261219-package-assembler-n4-draft.md: package assembler part N4
93. 20261219-priority-required.md: priority required on every live queue card
94. 20261219-knowledge-answer-rows-draft.md: a rule from one answer stored once
95. 20261219-knowledge-nh-draft.md: NH, last stage gone "without" keeps answers' rows
96. 20261219-free-road-safety-hook-profile-b-draft.md: hook slice part PF-B
97. 20261219-free-road-safety-hook-profile-draft.md: hook slice part PF, profiles
98. 20261219-free-road-safety-draft.md: free road safety for first release
99. 20261219-free-road-safety-hook-draft.md: free road safety, hook slice
100. 20261219-free-road-safety-hook-n1b-draft.md: hook slice part N1b
101. 20261219-dashboard-free-cut-draft.md: free-request cut of spec 1b
102. 20261219-free-request-quality-draft.md: quality of a free request, open keys as nodes
103. 20261218-runner-ways-out-spec.md: the free runner's ways out
104. 20261218-visual-elements-spec.md: planner field for what a person sees
105. 20261218-walk-the-way-spec.md: a manual pass walks the way a person goes
106. 20261219-dashboard-free-cut-draft-b.md: part B of the free-request cut
107. 20261218-project-knowledge-plan.md: plan, project knowledge with scope and onboarding
108. 20261218-project-knowledge-spec-part2.md: spec part B, project knowledge
109. 20261218-project-knowledge-spec.md: project knowledge, scope, answers remembered, onboarding
110. 20261218-killed-spend-brief.md: brief, spend of a killed launch
111. 20261218-killed-spend-spec.md: spec, spend of a killed launch

Facts for the Lead (no judgment):
- Existing attach points by name: dispatch.py `otherwise_problems` and `check` (refuse `new` on a bad `--otherwise`; designers and factory-owning builders only); calibration.md K16 (the only row reading a document citation against source); the ci-jobs.json job list.
- Absent: code checks for `project differs:` or `free agent:`; a check reading a documentation file against code; a critic or builder duty naming a documentation update.
- Fork, not closed: whether a per-change documentation answer is a dispatch header line (as `--otherwise` is), a calibration row, or a ci-jobs row is for the Lead.

Verdict: none (recon only).

decomposable: a6 is 111 rows and this digest exceeds the 2,000-character final-message cap in CLAUDE.md Worker duties; the Lead can split a6 by file-name prefix (20261218-19, 20261220-22, 20261223-26) or accept the full list here.

Not done:
- Bodies of the 111 a6 files not read; subjects are headings (one file has none).
- dispatch.py `header` and `prepared` not read in full; the `otherwise:` fact line's function is inferred.
- factory/RULES.md body not read (heading only); forge/COORDINATOR.md, BOOT.md, PRINCIPLES.md listed, not read.
- critic.md and builder.md searched, not read whole.
- logs/, forge/archive, measure/ not read (non-goals).

Trail:
- Read: forge/tools/dispatch.py (ranges around otherwise_problems, problems, check, form_problems, prepared, new, main), forge/calibration.md, forge/ci-jobs.json, forge/mechanisms.json, forge/siblings.md; tool-result files holding the a6 greps.
- Grep (-i unless noted): dispatch.py `project differs|free agent|differs|free.agent|otherwise`; `problems\(|sys\.exit|refus|print\(`; `check\(|def cmd_|def new|return 1|return 2|exit\(`. forge/ (files) `project differs|free agent|free_agent|project_differs`. .claude/agents `documentation|README|FACTORY\.md|update together|together with`; `documentation|README|FACTORY|CHANGELOG|doc`; `update|together|alongside|same commit|with the code|text|docs|document|guide`; `\w*doc\w*|\w*README\w*|\w*FACTORY\w*|\w*text\w*` (-o). calibration.md `against` (-o, content and count); `against|README|FACTORY|documentation|doc` (count). factory/ `project differs|free agent:|Universality across projects|Every choice has an otherwise`. forge/specs glob `/2026121[89]*.md,/202612[2-3]*.md`: `FACTORY\.md|README|START\.md|CHANGELOG|[Dd]ocuments for the person|project differs:|free agent:` (files_with_matches, count) and `^# ` (content). Glob `forge/specs/202612{18,19,2,3}*`.
- Positive controls: `otherwise` alternative (dispatch.py); `doc` alternative (.claude/agents); `against` (25 hits, calibration.md); anchored glob returned 111 top-level files.
