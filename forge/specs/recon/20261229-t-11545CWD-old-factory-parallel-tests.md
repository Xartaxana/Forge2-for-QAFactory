# Parallel tests in the old factory (t-11545CWD, 29.12.2026)

The scout's final message, word for word.

DIGEST t-11545CWD (scout, read-only; no files edited, no journal.py run, so no verification run applies)

Package and edge
- Read as primary: C:/QAFactory/QAFactory/qa-factory (Claude plugin 0.11.0). Paths below are relative to it.
- Compared: C:/QAFactory/forge-repo/ai-packages/qa-factory. Same CHANGELOG 0.11.0 section and same anchor quotes below (each grep-confirmed present in both). Differences that matter: forge-repo also holds unreleased `changelog.d/` fragments (about nine files beyond README) and a `.codex-plugin` at 0.9.0+codex. Which tree is newer is not judged here.
- Language: no Cyrillic in either package (QAFactory: 0 hits; forge-repo: 0 hits outside evals/CHANGELOG/changelog.d). Control: same class on C:/QAFactory/forge2-repo/forge/owner-words.yaml gives 847 hits. The case-insensitive Russian word list gives 0 in QAFactory (control: 202 hits on owner-words.yaml). Package text is English.
- Held-by key: "text" = rule in a .md/.json/docstring; "code (fn)" = a function that enforces it.

Q1 Accounts
- skills/qa-story/phases/s6.md: "a manual window is up to 3 cases that share one account set". Held by text.
- references/config-keys.json: "Two walkers never sign in as the same account and never walk the same case; a story whose lanes would share either runs them in turn." Held by text.
- scripts/walk_pool.py: "guest#" per lane; "obtain:<role>#<lane n>" makes the lane's own user; "limit_by_role" caps lanes per role. Held by code (assign_lanes, pool_of).
- scripts/walk_pool.py assign_lanes docstring: "no handle is ever given to two lanes that could run at once". Held by code (assign_lanes).
- scripts/config_contract.py DATA_MAY_OPTIONS: "may create, never delete" / "may create and delete" / "only use what exists". Held by code.
- skills/qa-story/phases/s4.md: "The twins card (two accounts the role could mean) is answered by `myself` ... or `accept`". Held by text.

Q2 Data
- references/common-rules.md "## Your own test data": "A test creates and verifies its own deterministic data and cleans it up." Exception only via config test_data.shared_records. Held by text.
- agents/qa-automator.md: "Own data, unique per run, cleaned up, the project's way." ... "a run-unique tag filtered on in every query." Held by text (also references/code-review-rubric.md "Isolation — own data, cleaned up; parallel runs are safe").
- scripts/env_probe.py (around its line 602 and 1068): design hint "every test creates its own data under a run-unique tag". Held by code (env_probe text in code strings).
- skills/qa-onboarding/phases/p2-interview.md: question "Cleanup and reset — who resets or cleans up, and when?" Held by text.
- Cleanup of a walk: scripts/walk_session.py docstring: claims freed "when the case names a teardown, else they stay `dirty`". Held by text (walk_session docstring); allocation in code (walk_pool.assign_entities: records "written `in_use`").

Q3 Browsers, devices, apps
- scripts/walk_session.py docstring: "ONE recorder browser (one persistent context per actor)" per walk server; profiles "state/walks/<W>/sessions/<slug>-<n>/ (browser profiles, deleted at close)". Held by text.
- Walk record keeps "pid, started, port, token". Held by text (walk_session docstring).
- scripts/device_stand.py docstring: "a device is never chosen 'first in the list'". Held by text.
- One-device case: p2-interview.md "the NAME of the variable that holds the device serial (`device.serial_key`; a name, never a serial)" and "a second platform is a second row". Held by text.
- scripts/run_suite.py docstring: headless by default ("HEADLESS=1"). Held by text; not traced in code.

Q4 Files and folders
- scripts/run_suite.py docstring: marker "qa-factory/artifacts/<task>/evidence/<label>-<ts>.running" and log "<label>-<ts>.log". Held by text (code not traced).
- scripts/execution_request.py ~line 232 and scripts/gate_preflight.py ~3884: "`{report_path}` ... the factory reads a run-unique file". Held by code (validator text).
- references/artifact-writers.json: walk attempts "each attempt its next aN, evidence on disk never rewritten". Held by text.
- scripts/artifact_packet.py line 54: "skeleton never overwrites existing work; use a versioned patch". Held by code (artifact_packet).
- scripts/bug_records.py comment: "numbered, so no text overwrites another's". Held by code comment.

Q5 Shared state that cannot be split
- scripts/stand_lease.py docstring: "One run at a time on a stand that cannot take two — a project-level lease on the stand." Holders: "one `exclusive` holder ... or up to `max_shared` `walk` holders ... never both". Held by code (hold, _try_acquire); a holder whose process is gone is dropped.
- scripts/run_suite.py: stand_is_serial and hold_stand, triggered by `run.parallel: false` or `execution.parallel.mode: serial`. Held by code.
- skills/qa-story/phases/s5.md: "On `stand_busy`: wait and re-run; only a person frees a live lease". Held by text.
- s5.md: stand reset "`stand_health.py --reset --reason`" then re-run. Held by text. No DB-reset rule found.
- Order: s6.md "One dispatch runs at a time". Held by text. Lanes sharing an account "run them in turn" in walk_pool assign_lanes. Held by code.

Q6 What may run in parallel, and how many
- scripts/execution_scheduler.py ~line 280: `allow_parallel = mode == "auto" and len(set(ids)) >= threshold`; _workers returns 1 for "below_threshold" and for isolation not "verified". Held by code (_workers).
- scripts/config_contract.py line 46: "min_selected_instances": 8. Held by code (default).
- skills/qa-onboarding/phases/p2-interview.md: "dispatch.parallel_windows ... on a yes record `1`. 'No' or 'not sure' keeps the default of 3"; manual.walkers default 3. Held by text.
- Red only in parallel: scripts/stand_lease.py docstring (incident TP1-15045): "All five failed — four on `Locator.fill: Timeout` in setup", five UI runs started together on a one-account stand. Held by text. Remedy: agents/qa-failure-analyst.md "Isolated reruns before 'flaky', the mechanism named." Held by text. Closed mechanism "isolation" in references/judgments.d/results.json. Held by text; code list scripts/contract.py FLAKY_MECHANISMS (line 2213). Held by code.
- execution_scheduler.py header: "It never retries a job". Held by text.

Q7 Parallel reading (critic with tester)
- No text found that allows or forbids a critic running at the same time as a tester. Search: "(at the same time|at once|same time|side by side|while the|meanwhile)" in skills/qa-story/phases: no hit on critic/tester concurrency.
- Forbidden to test-running roles: references/common-rules.md "## Quiet runs only, through the runner": tests go through run_suite.py; roles tagged qa-automator, qa-code-critic, qa-runner, qa-failure-analyst (not qa-case-critic). Held by text; the stand gate is held by code (hold_stand).
- Not found: text forbidding a critic from touching the stand. Search: critic + (run|touch|execut|stand|test) in agents/ gave only the code-critic lines about verdicts.

Q8 Number of autotests
- references/test-code-patterns.md "Executable shape": "Cases specify coverage; the number of test methods is chosen here." Choice: reuse|extend|parameterize|consolidate|new. Held by text.
- Same section: "Parameterize when setup and action are the same: the data and the expected value ... are the parameter's data." Held by text.
- "Keep several asserts of ONE behavioural outcome together; optimize for maintainability, diagnostic value and execution cost." Held by text.
- agents/qa-automator.md: "Split by the failure you would diagnose, not by the count of Thens". Held by text.
- Asserts not blocking: agents/qa-automator.md "With no non-stopping form a red assert stops its test: move independent Thens before the red one". Held by text; references/code-review-rubric.md item 6 gives the same as cause: mechanical.
- Level: agents/qa-automator.md "The lowest rung that observes the behaviour. API or component first; end-to-end only when nothing lower sees it." Held by text. references/manual-policy-by-level.json: component and unit "refused: not a manual level". Held by data.
- Not written: references/automation-candidacy.md five dispositions (automate, manual-agent, manual-human, skip, unverifiable); "Every disposition carries a non-empty reason". Held by text; plan validator named in text.
- Critic rereads only changes: agents/qa-code-critic.md "never repeating unchanged green execution". Held by text. skills/qa-story/phases/s6.md: "a result stands while the tests, the environment and the deployed version are unchanged". Held by text. scripts/execution_request.py lines ~422 and ~2236: "reused" / "already_run" and not launched. Held by code. scripts/contract.py delta_state (line 1269) and base_slice.unchanged_evidence. Held by code. references/coverage-design.md: "do not rereview every case by default". Held by text.

Trail
- Glob "**/*" on both roots: 2884 (QAFactory) and 3356 (forge-repo) files listed.
- Grep (?i)(parallel|параллел|lease|аренд), both roots: 20 KB output, truncated; used as a scan only.
- Grep [А-Яа-яЁё] on QAFactory/qa-factory (excl. evals, CHANGELOG): 0. Control on forge2-repo/forge/owner-words.yaml: 847. Same on forge-repo (excl. evals, CHANGELOG, changelog.d): 0.
- Grep (?i)(профил|параллел|аккаунт|тест) on QAFactory: 0. Control on owner-words.yaml: 202.
- Grep anchor quotes (Own data..., One dispatch runs at a time, Two walkers never sign in, Two S5 windows..., With parallel false..., one persistent context per actor, A test creates...), both roots: each present; Own data 1, Two walkers 2 (config-keys + templates).
- Grep (?i)(run[- _]id|name prefix|unique tag|run-unique|-<ts>) on QAFactory: 15 shown, relevant lines listed above.
- Grep (?i)(prefix|run id|...) on p2-interview.md only: hits at lines 215-223.
- Grep (?i)(account|test user|pool|credential) on QAFactory: 80 files (truncated).
- Grep (?i)(lease|pool|lock|serial) in scripts: 80 files (truncated).
- Grep (?i)(lane|wave|serial|parallel) in skills: 5 hits (p2-interview 300-307; s7 170).
- Grep (?i)(parallel|concurren|параллельн) in agents: 1 hit (qa-test-strategist.md:36, unrelated).
- Grep (?i)(only what changed|changed since|delta|...) on QAFactory: 40 shown.
- Grep (?i)(own folder|temp folder|overwrit|scratch|per run): 40 shown.
- Grep (?i)(profile|browser context|emulator|serial_key|port) in references: 40 shown.
- Grep (?i)(not written|never write|skip|lowest rung|manifesto) in references: 30 shown.
- Grep (?i)(non-stopping|soft assert|blocked_by_check|one assert) in references: 20 shown.
- Grep (?i)(FLAKY|isolation|shared_state) in judgments.d and agents/qa-failure-analyst.md: hits as cited.
- Grep "reused"|"already_run"|def instance_content_sha|def hold_stand|def _try_acquire|def walk_lanes|def delta_state etc. in scripts: 20 shown.
- Grep def assign_lanes/assign_entities/pool_of/lane_handles, window_files defs, window_file_check in guard_pre_tool.py.
- Read whole: none. Read in part: scripts/stand_lease.py (1-30), scripts/walk_pool.py (1-45, 253-262), scripts/walk_session.py (1-40), scripts/device_stand.py (1-25), scripts/window_files.py (1-20), scripts/run_suite.py (1-50, 1448-1470), scripts/execution_scheduler.py (1-19, 187-211, 274-285), scripts/base_slice.py (124-139, 552-570), scripts/brief_pack.py (2409-2420), scripts/controller.py (629-641), skills/qa-onboarding/phases/p2-interview.md (190-214, 298-308), skills/qa-story/phases/s4.md (176-197), s5.md (262-270), s6.md (1-50, 90-95), agents/qa-automator.md (28-57), agents/qa-code-critic.md (grep only), references/common-rules.md (6-48), references/test-code-patterns.md (1-120), references/walk-charter.md (1-30), references/coverage-design.md (183-192), references/automation-candidacy.md (1-70), references/manual-policy-by-level.json, references/config-keys.json (268-298).
- Not read: evals/, scripts/tests/, forge-repo changelog.d fragments (only grepped), the full bodies of the agents, and any code path beyond the functions named above.

Not done
- Whole-file reads of the agent cards and the code critic rubric; code paths for run_suite marker/log names, the walk claim command, and browser/port handling were taken from docstrings, not traced.
- No live-state check (no processes, leases or stands probed); this is a text and code read only.
- Critic and tester concurrency (Q7): no rule found after the searches listed; not confirmed by any run.
- The Q2 cleanup of shared records was not checked in code.
