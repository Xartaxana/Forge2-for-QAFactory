<!-- Carrier of a deterministic run (forge/COORDINATOR.md, Delegation and roles: an environment operation). Run by the
Architect, session 3ddd721b, 27.12.2026, on commit f2c469e53 of the main checkout. Script: spike_extract.py in the
session scratch folder L-705ZSB-3 (not kept). The report below is the script's output, verbatim.

Read by the Architect after the run, with three more commands in the copies:
- pytest collection, variant A: 2468 tests collected, 17 test files do not load; 15 of them import a module of
  measure/tools (arm 7 files, calibration 2, tree_tools, trap_scan, score, lens, collect_rank, chat_gateway one each),
  2 open a file that is absent in the copy.
- words.py check, variant B (empty registry): 347 red citations of W-/D- records; by file: forge/mechanisms.json 89,
  forge/rule-origins.md 48, forge/baselines/suppress.json 36, forge/tools/worklist.py 31, forge/calibration.md 21,
  forge/tools/carry.py 20, forge/COORDINATOR.md 19, the rest under 10 each.
- the start hook, variant B: exit 0; it prints forge/BOOT.md, which tells of the factory and links the absent FACTORY.md.
-->

# Spike of L-705ZSB: the forge copied without the project's folders, its start and checks run

Source: `C:/QAFactory/forge2-repo` at its HEAD. Not copied in both variants: `factory/`, `measure/`, `logs/`, `forge/specs/`, `forge/archive/`, the other top-level folders. Each command: its exit code, the count of its output lines, up to eight lines that hold a failure word, and its last three lines.

## Variant A: stores as they are

### session start hook -- exit 0, 65 lines

failure-word lines:
    Why light: in two comparison runs the free agent with one prompt gave a report in minutes, the old factory none in hours; the new factory does no less than the free agent, and more, with better quality and predictability
    A behaviour change of the factory is accepted only by a run on a measured project against the truth table and against the free agent; ordinary tests check tool code only
    4. Gates stand between stages: nothing passes until the necessary is finished or the person authorizes passage, and acting is never hindered; a gate checks the record at stage exit, not the moves
    6. Project knowledge: onboarding looks at the project itself, asks at most ten main things and the rest once when first needed; an answer is remembered
    Stages: 1 sources and understanding; 2 product look and smoke; 3 requirements and check plan (checklist and levels); 4 cases, autotests and manual passes, by requirement groups; 5 red analysis; 6 report and delivery
    hooks: harness 5 of 5 wired; git: hooksPath set, 0 of 2 tracked executable; merge driver: set
    refused here: a journal, take or id-issuing add (worklist.py, words.py) without a session id; an id given to words.py add; a dispatch with an invented task id; a change to a record another session holds (door --take-over); single-writer tools whose root is a linked worktree; in the main checkout: st
    main: ahead/behind unknown (origin/main missing)
last lines:
    landing: git merge <ref>; on a stop: git merge --abort, remove the cause it names, merge again -- a neighbour's branch
    old factory repos: Xartaxana/QAFactory (qa-factory/); Xartaxana/Forge-for-QAFactory (old forge, frozen 25.11.2026, ai-packages/qa-factory/)
    re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md, forge/COORDINATOR.md lines 1-158, up to its last section "Dispatch form", which comes by itself at the first dispatch.py new (Lead, Architect)

### worklist check -- exit 0, 517 lines

failure-word lines:
    L-1: commit not found locally (fatal: Not a valid object name 143160919^{commit})
    L-2: commit not found locally (fatal: Not a valid object name 52b572e^{commit})
    L-3: commit not found locally (fatal: Not a valid object name fa38d6f^{commit})
    L-5: commit not found locally (fatal: Not a valid object name 1192d1ed^{commit})
    L-6: commit not found locally (fatal: Not a valid object name ee3f4be^{commit})
    L-7: commit not found locally (fatal: Not a valid object name 76963e97^{commit})
    L-8: commit not found locally (fatal: Not a valid object name a0b690e^{commit})
    L-9: commit not found locally (fatal: Not a valid object name 08fa16f^{commit})
last lines:
    L-677NCK: commit not found locally (fatal: Not a valid object name 7297f8a5^{commit})
    L-677NVY: commit not found locally (fatal: Not a valid object name 303fde39^{commit})
    no base: owner-value and history rules not judged

### worklist list -- exit 0, 62 lines

failure-word lines:
    2 L-646CWD open task measure release-2.0.0 P1: Story flow against the free request in both test projects (W-793CWD, seams section 12, Q42 to Q46): once the thin cut is built, four runs per project (two story, one free agent, one free request of the same package), the request saying the story's code 
    4 L-471LOQ open task measure release-2.0.0 P2: Owner's debt (W-609LOQ): harder hidden gaps for the requirements-gathering measurement (W-604LOQ). Tasks R1 and R2 (measure/free-path/R1, R2; tracker Xartaxana/TestRepo, issues 1-12) are measured: free agent and chain miss the same class (a requirement 
    5 L-495LOQ open task stages release-2.0.0 P2: W-628LOQ: the story-or-free choice stays a separate node; it is built with the story flow, together with that flow's own skill. Until then every request by the factory's command runs free. Brief: forge/specs/20261217-flow-fit-brief.md (part B, forks F13-
    30 L-87 open idea measure after-2.0.0 P3: Snag of the runner builder t-9167: an exam's result.md is prose, so a re-score after a change of seeded.py cannot be compared with it line by line (the builder and the critic compared old code against new instead). Smallest fix: the run that writes finished.
    32 L-563IMT open task gates after-2.0.0 P3: The address check beyond explicit outward calls (W-685IMT: priority 3, taken up after the story flow is built): an address in any other text of a command, an address a write adds to a file, the search for the project's live site, addresses with no scheme (
    37 L-660JHC open task measure after-2.0.0 P2: Node K of forge/specs/20261225-judge-role-spec.md (part 2, F4 a): walk the 33 files of measure/seeded/forge naming COORDINATOR.md (87 lines) against 828687e6 (holds / edited / moved: architect/T2 T2-1 sizes, T2-2 hunk, architect/T4 FACTS, architect/T1, l
    38 L-661JHC open task measure after-2.0.0 P3: Node R of forge/specs/20261225-judge-role-spec.md: builder/T8 T8-1 key review. A clause for a role whose rules let it decide the fork itself (lead new-80 of 25.12.2026), naming the judge's role section, with a calibration answer; checked by the judge cal
    39 L-685HXU open idea build after-2.0.0 P2: W-845HXU: the factory on a project becomes common to all its testers: rules and knowledge shared, project onboarding once, each tester's work separate, statistics and trends common. Goal document forge/specs/20261226-team-factory-plan.md, v1 by the Archite
last lines:
    57 L-701YTF open bug-factory stages - P3: factory/tools/free: the write-order gaps of run.go::giveBack, doubtOnce and save.go::saveOnce (marks-1 F2, the same point as marks-4 F1). Parts b and c are accepted by an earlier review; part a, a gate return cut before collect.Return, is known to no spec: a
    58 L-703DJU open bug-forge hooks-ci - P3: ratchets.files_of walks with glob.glob(recursive=True), which follows directory links: two links to a parent folder inside a walked folder make every tool that calls it hang (found by the cloud Lead of the docs tool, named in pull request 331; not reproduced
    59 L-705ZSB open idea forge-rules - P2: W-871ZSB: the forge leaves this repository as a standalone framework, version 1.0.0, in Xartaxana/Supervised-Delegation, and serves any idea, not only the test factory. Goal document forge/specs/20261227-forge-standalone-plan.md, v0 by the Architect, step 1: f

### words check -- exit 0, 64 lines

failure-word lines: none
last lines:
    listed: forge/worklist.yaml:384: W-146 scope unknown: for the owner
    listed: forge/worklist.yaml:773: W-113 scope unknown: for the owner
    listed: forge/worklist.yaml:773: W-114 scope unknown: for the owner

### refs check -- exit 2, 2 lines

failure-word lines:
    cannot judge: forge/specs/ and forge/archive hold no card heading: never green on no data
last lines:
    base: none -- refs/remotes/origin/main does not resolve here (no such ref); pass --base <ref> or git fetch origin
    cannot judge: forge/specs/ and forge/archive hold no card heading: never green on no data

### journal open -- exit 0, 1 lines

failure-word lines: none
last lines:
    unknown -- no journal

### dispatch new (scout) -- exit 2, 1 lines

failure-word lines: none
last lines:
    first issue: pass --seed-from <the old forge's logs/journal>

### memory find -- exit 2, 1 lines

failure-word lines:
    refused: memory folder C:\Users\i_mas\AppData\Local\Temp\claude\s\255155151051\scratchpad\L-705ZSB-3\memory-archive is absent: name it by --memory D, env FORGE_MEMORY, or make memory-archive beside the main checkout
last lines:
    refused: memory folder C:\Users\i_mas\AppData\Local\Temp\claude\s\255155151051\scratchpad\L-705ZSB-3\memory-archive is absent: name it by --memory D, env FORGE_MEMORY, or make memory-archive beside the main checkout

### size ratchet -- exit 0, 19 lines

failure-word lines:
    factory_code: absent: 0 (no ceiling: measured only)
    forge_code: 17271 nonblank_lines (no ceiling: measured only)
    plan_spec: absent: 0 (no ceiling: measured only)
    gate_rules: absent: 0 (ceiling 50)
    mechanisms: 106 mechanisms (no ceiling: measured only)
    stage_start_load: not set: first measured run (F9)
last lines:
    raises not judged: no base
    mechanism lines not judged: no base or no budgets.json there
    tests: 17842 lines, product: 18053 lines (ratio 0.99)

### ci local -- exit 1, 1687 lines

failure-word lines:
    forge/hooks/_io.py::refused_lines complexity 3
    forge/hooks/budget.py::failed_role complexity 5
    forge/hooks/foreign_write.py::skip_heredocs complexity 6
    forge/tools/archive.py::Plan.fail complexity 2
    forge/tools/carry.py::deferred complexity 3
    forge/tools/dispatch.py::prepared complexity 20
    forge/tools/factory_build.py::PackageRefused.__init__ complexity 1
    forge/tools/install_smoke.py::Failed.__init__ complexity 1
last lines:
    not built: 0
    failed: universality, suppress, secrets, carry, refs
    secret_scan: cannot judge: factory/data/secret-patterns.yaml: absent; restore secret-patterns.yaml (C1-5)

### pytest collect only -- exit 2, 2681 lines

failure-word lines:
    forge/tests/test_archive.py::test_record_read[rec7-True-False-failed on 2 file(s)]
    forge/tests/test_archive.py::test_record_read[rec10-True-False-the last run failed (OSError: x)]
    forge/tests/test_band.py::test_session_id_battery[sid6-transcript not found]
    forge/tests/test_band.py::test_missing_root_and_damaged_lines
    forge/tests/test_budgets.py::test_raises[9-8-0-1-cannot resolve D-1: kind decision, wants word-None]
    forge/tests/test_budgets.py::test_raises[10-9-0-1-cannot resolve W-2: superseded by W-3-None]
    forge/tests/test_budgets.py::test_raises[11-10-0-1-cannot resolve W-1: not in forge/owner-words.yaml or the registry is unreadable-None]
    forge/tests/test_budgets.py::test_raises[8-4-0-1-cannot resolve W-9-needs]
last lines:
    ERROR forge/tests/test_tree_tools.py
    !!!!!!!!!!!!!!!!!! Interrupted: 17 errors during collection !!!!!!!!!!!!!!!!!!!
    2468 tests collected, 17 errors in 5.92s

## Variant B: empty stores, no FACTORY.md, PRINCIPLES.md, factory-build.json, product-docs.json

### session start hook -- exit 0, 65 lines

failure-word lines:
    Why light: in two comparison runs the free agent with one prompt gave a report in minutes, the old factory none in hours; the new factory does no less than the free agent, and more, with better quality and predictability
    A behaviour change of the factory is accepted only by a run on a measured project against the truth table and against the free agent; ordinary tests check tool code only
    4. Gates stand between stages: nothing passes until the necessary is finished or the person authorizes passage, and acting is never hindered; a gate checks the record at stage exit, not the moves
    6. Project knowledge: onboarding looks at the project itself, asks at most ten main things and the rest once when first needed; an answer is remembered
    Stages: 1 sources and understanding; 2 product look and smoke; 3 requirements and check plan (checklist and levels); 4 cases, autotests and manual passes, by requirement groups; 5 red analysis; 6 report and delivery
    hooks: harness 5 of 5 wired; git: hooksPath set, 0 of 2 tracked executable; merge driver: set
    refused here: a journal, take or id-issuing add (worklist.py, words.py) without a session id; an id given to words.py add; a dispatch with an invented task id; a change to a record another session holds (door --take-over); single-writer tools whose root is a linked worktree; in the main checkout: st
    main: ahead/behind unknown (origin/main missing)
last lines:
    landing: git merge <ref>; on a stop: git merge --abort, remove the cause it names, merge again -- a neighbour's branch
    old factory repos: Xartaxana/QAFactory (qa-factory/); Xartaxana/Forge-for-QAFactory (old forge, frozen 25.11.2026, ai-packages/qa-factory/)
    re-read now, whole, before the first dispatch, accept or commit: forge/BOOT.md, forge/COORDINATOR.md lines 1-158, up to its last section "Dispatch form", which comes by itself at the first dispatch.py new (Lead, Architect)

### worklist check -- exit 1, 2 lines

failure-word lines:
    red: written outside worklist.py (seal mismatch)
last lines:
    red: written outside worklist.py (seal mismatch)
    no base: owner-value and history rules not judged

### worklist list -- exit 0, 0 lines

failure-word lines: none
last lines:

### words check -- exit 1, 350 lines

failure-word lines:
    red: CLAUDE.md:7: W-95 no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: CLAUDE.md:26: W-347 no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: .claude/agents/builder.md:8: W-256 no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: .claude/agents/builder.md:8: W-258 no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: .claude/agents/builder.md:39: W-571PGG no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: .claude/agents/critic.md:15: W-662LOQ no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: .claude/agents/designer.md:18: W-662LOQ no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: .claude/agents/designer.md:41: W-317 no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
last lines:
    red: forge/universality-names.json:34: D-81LOQ no such record (door: cite an id that stands in forge/owner-words.yaml, or ask the Lead to record it; a record that stands on main: git merge origin/main; a record of another branch: name it in words with its branch)
    red: forge/PRINCIPLES.md: absent: no P<n> citation can resolve (plan record S7)
    listed: factory design absent: not judged

### refs check -- exit 2, 2 lines

failure-word lines:
    cannot judge: forge/specs/ and forge/archive hold no card heading: never green on no data
last lines:
    base: none -- refs/remotes/origin/main does not resolve here (no such ref); pass --base <ref> or git fetch origin
    cannot judge: forge/specs/ and forge/archive hold no card heading: never green on no data

### journal open -- exit 0, 1 lines

failure-word lines: none
last lines:
    unknown -- no journal

### dispatch new (scout) -- exit 2, 1 lines

failure-word lines: none
last lines:
    first issue: pass --seed-from <the old forge's logs/journal>

### memory find -- exit 2, 1 lines

failure-word lines:
    refused: memory folder C:\Users\i_mas\AppData\Local\Temp\claude\s\255155151051\scratchpad\L-705ZSB-3\memory-archive is absent: name it by --memory D, env FORGE_MEMORY, or make memory-archive beside the main checkout
last lines:
    refused: memory folder C:\Users\i_mas\AppData\Local\Temp\claude\s\255155151051\scratchpad\L-705ZSB-3\memory-archive is absent: name it by --memory D, env FORGE_MEMORY, or make memory-archive beside the main checkout

### size ratchet -- exit 0, 19 lines

failure-word lines:
    factory_code: absent: 0 (no ceiling: measured only)
    forge_code: 17271 nonblank_lines (no ceiling: measured only)
    plan_spec: absent: 0 (no ceiling: measured only)
    gate_rules: absent: 0 (ceiling 50)
    mechanisms: 104 mechanisms (no ceiling: measured only)
    stage_start_load: not set: first measured run (F9)
last lines:
    raises not judged: no base
    mechanism lines not judged: no base or no budgets.json there
    tests: 17842 lines, product: 18053 lines (ratio 0.99)

### ci local -- exit 1, 1973 lines

failure-word lines:
    forge/hooks/_io.py::refused_lines complexity 3
    forge/hooks/budget.py::failed_role complexity 5
    forge/hooks/foreign_write.py::skip_heredocs complexity 6
    forge/tools/archive.py::Plan.fail complexity 2
    forge/tools/carry.py::deferred complexity 3
    forge/tools/dispatch.py::prepared complexity 20
    forge/tools/factory_build.py::PackageRefused.__init__ complexity 1
    forge/tools/install_smoke.py::Failed.__init__ complexity 1
last lines:
    not built: 0
    failed: universality, suppress, secrets, words, carry, refs
    secret_scan: cannot judge: factory/data/secret-patterns.yaml: absent; restore secret-patterns.yaml (C1-5)

### pytest collect only -- exit 2, 2681 lines

failure-word lines:
    forge/tests/test_archive.py::test_record_read[rec7-True-False-failed on 2 file(s)]
    forge/tests/test_archive.py::test_record_read[rec10-True-False-the last run failed (OSError: x)]
    forge/tests/test_band.py::test_session_id_battery[sid6-transcript not found]
    forge/tests/test_band.py::test_missing_root_and_damaged_lines
    forge/tests/test_budgets.py::test_raises[9-8-0-1-cannot resolve D-1: kind decision, wants word-None]
    forge/tests/test_budgets.py::test_raises[10-9-0-1-cannot resolve W-2: superseded by W-3-None]
    forge/tests/test_budgets.py::test_raises[11-10-0-1-cannot resolve W-1: not in forge/owner-words.yaml or the registry is unreadable-None]
    forge/tests/test_budgets.py::test_raises[8-4-0-1-cannot resolve W-9-needs]
last lines:
    ERROR forge/tests/test_tree_tools.py
    !!!!!!!!!!!!!!!!!! Interrupted: 17 errors during collection !!!!!!!!!!!!!!!!!!!
    2468 tests collected, 17 errors in 4.23s

