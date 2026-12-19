# Recon t-10460LOQ: facts the old factory onboarding collected (scout digest, verbatim)

DIGEST t-10460LOQ: facts the OLD factory's onboarding collected, against the NEW topic list (N3 item 9) and factory/data/knowledge-keys.yaml. Facts only; no mechanism. No values copied; secrets named by key name only.

LEGEND. Mode: F = found by reading the project, A = asked of the person, FN = first need only. Verdict: C = covered (topic or key named), P = partial, M = missing. Carriers are paths under /home/user/qafactory/qa-factory/ unless shown.

A. FOUND BY READING (old skills/qa-onboarding/phases/p1-discovery.md; config-keys.json for project_fact)
F1 test framework and layers, confirmed from a real test file | p1 | F | C autotest_rules
F2 run commands: one test, suite, quiet/CI, with <test-file> placeholder (key test_command_templates, project_fact) | p1, config-keys | F | C commands
F3 machine-readable report: reporter and report_path; no report = every run recorded not_executed (keys run.reporter, run.report_path) | p1, p4 step 1, config-keys run_reporter_note | F, then probe-proven (F/A) | M (no topic; no key)
F4 CI gate commands (.github, .gitlab-ci, Jenkinsfile, azure-pipelines) | p1 | F | C commands
F5 declared conventions (README, CONTRIBUTING, CLAUDE.md, AGENTS.md, docs/testing*) with source link | p1 | F | C team_rules
F6 inferred code conventions (assertions, SDK layer, loops in tests, fixture placement, naming): shown as "inferred", NOT asked (p2 topic 6, p3 part 2b) | p1, p2, p3 | F | C autotest_rules
F7 git-history conventions (branch, commit, MR title) | p1; confirmed in p2 topic 5 | F+A | P team_rules (not named)
F8 risk-ranking document (path:line); folder size or churn never counts | p1 risk_ranking | F | P areas (document source not named)
F9 existing case store: dir, id form (TC-001 / <ticket>_TC_001), grouping (keys case_id_form, cases_root) | p1 "case store is a finding" | F | C test_cases; K case_id_form, docs_place
F10 TMS link declared in docs | p1 | F | C test_cases
F11 requirement sources (tracker, wiki, repository, file), status, auth NAMES only | p1; adapters | F | P sources (route only)
F12 tracker tools visible in session (skills, agents, .mcp.json, CLI on PATH) as default answers | p1 | F | P sources
F13 application stack, entry points, endpoints, package manifests | p1, p2b | F | C build
F14 architecture and data: DB/ORM, migrations, compose services, integrations, queues | p1, p2b | F | C build
F15 component and API inventory (opens project-profile) | p2b components_api | F | C build
F16 app-repo vs test-repo split (Single root / Split located / Split not located); app_root, tests_root | p1 | F | C build; K repositories
F17 test-data signals: seed scripts, factories, fixtures creating records, .env.example test accounts | p1 | F | P autotest_rules (lifecycle facts not named)
F18 candidate environments (compose, .env.example, CI matrices, README "run against QA") | p1 | F | C stands
F19 login call sites, key NAMES each reads, env files and the names they hold (values never read) | p1 --access | F | M (stand key observed_fields lack access/login)
F20 keys the code reads that no env file holds -> integrations[] (never asked, OH3-8) | p1 | F | M
F21 account pairs (user/secret key names), is_login flag | p1 account_pairs | F | P stands (credentials_by_role)
F22 frontend candidates (key names holding http(s) addresses), same-origin judgment | p1 | F | M
F23 UI sign-in recipe (manual_capture.login.ui: path, fields, button, landed) from page object | p1 | F | M
F24 runtime provenance (version/build endpoints, image or build IDs) | p1 | F | P stand.build_identity
F25 external-dependency catalogue (executable, version, source, integrity, owner); never installed | p1 | F | M
F26 evidence capability (selectors, reporters, artifact locations, manual capture) | p1 | F | M (partly F3)
F27 Jira direct-access facts: auth_type, base_url, secret/username NAMES, acceptance field IDs (jira-direct-access.md) | p1 | F | P sources
F28 mobile evidence (Appium, WebdriverIO capabilities) | p1 | F | M
F29 stand login UI and frontend API path candidates | p1 | F | M (see A10)

B. ASKED (old p2 interview, batches of 4; p2 quoted)
A1 topic 1: other application repos (names surfaced), local path relative to root, default branch, source ref/SHA | A | P build, K repositories (branch/SHA not named)
A2 topic 1: "no local checkout" accepted as an answer; app repo not located -> asked first | A | M (no absence rule in N3)
A3 topic 1b: case location (confirm found store, or dir/TMS, or none) -> cases_root | A | C test_cases; K docs_place, case_id_form
A4 topic 1c: other places where tests live inside application folders (test_locations) | A | M
A5 topic 2: which stands exist, bring-up command, credentials by role, safe_to_break, authorized preparation actions (environments[]) | A | P stands (name, address, variants, sharing, reset); M bring_up, safe_to_break, preparation actions
A6 topic 2: stand address when none found (asked outright) | A | C stands
A7 topic 2: access scheme (harness_command, local_login, oidc_password, bearer_env, none) + key names, login body fields, unauth_status (environment.access; asked_until_answered) | A | M
A8 topic 2: role of each account pair (never inferred from the name) | A | P stands
A9 topic 2 mobile batch: platforms, Appium driver URL, app id, device serial key NAME, sign-in selector | A | M
A10 topic 2: which variable is the UI address (candidate names), API path for frontend (environment.frontend) | A | M
A11 topic 2: runtime identity per execution profile linked to source | A | M
A12 topic 2b: profile gaps; a missing external tool: prepare it? who is responsible? where may it be installed? | A | M
A13 topic 3 (4 questions): accounts/datasets source; real data and PII + masking rule; cleanup owner; shared records (the only exception to "your own test data"); config test_data | A | P autotest_rules; M explicit PII, cleanup, shared-records
A14 topic 4: main risk areas (named / none / later); area names -> areas | A | C areas (N1 key `areas` not yet in knowledge-keys.yaml)
A15 topic 4-map: impact-class map differs? legacy numeric impact_scale | A | M
A16 topic 5: git pattern; pre_commit_commands (linter, formatter); format_changed (narrow, derived) and format_all (wide); records_policy (with_story|separate|local_only); commands.install (setup command for the lock); parallel-window question (does the build compile the whole test folder? -> dispatch.parallel_windows); manual walkers (manual.walkers) | A | P commands, linter; M records_policy, parallel_windows, walkers, format split
A17 topic 7: version-control host and route (glab, gh, connector, skill) -> adapters.vcs | A | M
A18 topic 7: ticket system; reading route = direct API only (command or mcp, with key/token); ticket key pattern; MR/PR delivery command; status verified by a real probe | A | P sources, K ticket_prefix; M key pattern, delivery command, probe rule
A19 topic 7: test-management system | A | C test_cases
A20 topic 8: bugs channel (markdown|jira) and cases/results channel (markdown|xray|testrail|zephyr); channel method; write-right probe (tracker_write.py) | A | M (bugs channel, write right); P accept_target (result form only)
A21 topic 8: per discovered strategy document: update that exact file or create a factory document (factory_may_edit_strategy, strategy_documents) | A | M (no equivalent in N3)
A22 topic 9: one-sentence definition of done (config dod, project_fact) | A | M (not in N3 item 9; dropped in C4-12 draft)
A23 topic 10: business goal, primary users, requirements source if not in repo | A | C about; sources
A24 p1 inferred conventions: NOT asked (see F6)

C. ASKED LATER OR CONDITIONAL
C1 p2b access contradiction re-asked as a one-item batch (p2b-access) | A | M (covered only if A7 kept)
C2 p4: launch check and per-profile report probe; one "Do it?" to apply a probe-proven cure; explaining question (batches p4-<profile>-<n>; onboarding_probe.py, onboarding_first_reader.py) | A | M
C3 p3 deferred items (DD rows): risk areas not named, impact scale not set, app_repo not located, login failed | derived | M (new list has no deferral; first-need instead)
C4 FIRST NEED, not at onboarding: qa-story asks per story when the app checkout is missing (s1 grounding); environment.access asked until answered; manual accounts and data pools from her words (manual_supply_note; timing not verified) | FN | M

D. CONFIG KEYS THE OLD ONBOARDING WROTE (references/config-keys.json, templates/config.json)
- project_fact true: app_root, protected_app_paths, tests_root, code_repos -> C/P build, K repositories; test_command_templates -> C commands; environment, environments -> P stands; adapters -> P sources, K ticket_prefix, M vcs; pre_commit_commands -> P commands, K linter; dod -> M (A22).
- written by onboarding, not in the list above: test_locations (M, A4); cases_root, case_id_form (C test_cases, K case_id_form); test_data (P, A13); external_writes (M, A20); records_policy (M, A16); factory_may_edit_strategy, strategy_documents (M, A21); impact_scale (M, A15); dispatch.parallel_windows (M, A16); manual.walkers (M, A16); commands.install (P, A16); run.reporter, run.report_path (M, F3); environment.access, login_probe (M, A7); environment.frontend (M, A10); environments[].bring_up, frontend, surface, driver, device, app, device_probe (M); integrations[] (M, F20); manual_capture.login.ui (M, F23); adapters.ticket.direct_api, key_pattern, attachments (P/M, F27, A18); adapters.vcs.delivery_commands (M, A18); secret_file_patterns, secret_content_patterns (defaults, not asked; K secret_patterns person-only covers her word).
- NOT written by onboarding (defaults only, checked in config-keys): execution.runtime_probes (written by runtime_probe.py), journal_path (default), judge, budget, retro, telemetry, guards, stand_health, handoffs, prompts, pipeline, turns.

E. THE NEW TOPIC LIST (N3 item 9, spec part2 read whole): about, build, autotest_rules, test_cases, commands, stands, sources, team_rules, areas. The new knowledge-keys.yaml (read whole, 28 keys): work_root, access_scope, access_denials, verified_targets, commands, linter, repositories, docs_place, evidence_place, parallel_max, test_timeout_s, stand, hook_registration, closed_points, raise_permission, who_answers, stops_waived, accept_target, doc_language, marathon_minutes, publish_commands, case_id_form, secret_patterns, caps, mock_base, change_ref, ticket_prefix. No areas key yet (planned in N1).
Missing from both (the M rows above, consolidated): access scheme and login keys (A7, F19, F21); UI address and frontend API path (A10, F22, F29); UI sign-in recipe (F23); mobile surface (A9, F28); integrations (F20); test locations inside app code (A4); bring_up, safe_to_break, preparation actions (A5); pinned dependency gaps and runtime identity per profile (A11, A12, F25); test-data PII, cleanup, shared records (A13); impact-class map (A15); VCS host (A17); bug channel and write right (A20); strategy-document permission (A21); definition of done (A22); report flag and report_path (F3); parallel-window question (A16); manual walkers (A16); records_policy (A16); key pattern and delivery command (A18); launch and report probe (C2); test-base absence (see G).

F. THIS REPO'S ONBOARDING DRAFTS
F-a forge/archive/20261208-onboarding-card-draft.md (read whole; card C4-12): topic rows -> rules = team_rules (C); test_base = M (no N3 topic; autotest_rules partial; F-OB1 open); commands = C; test_places = P (repositories, build); conventions = C autotest_rules; results = C test_cases, accept_target, docs_place, evidence_place; sources = C; risk = C areas; stand = C stands; test_data = P autotest_rules; users = M (about covers primary users, not a role roster); harness = M (HP-1 domain); doc_language = C key doc_language.
Keys with no topic: work_root, repositories, parallel_max, test_timeout_s, raise_permission, who_answers, stops_waived, marathon_minutes, publish_commands, secret_patterns, caps, mock_base, change_ref -> all C (keys exist). A30 warn keys: named but not listed in the draft; not in knowledge-keys.yaml -> M.
Dropped by the draft: DoD (M), parallel windows (M), strategy-file permission (M), stand access kinds (M), Python install (M), manual walkers (M), mobile surface (M), integrations (M), pre-commit and format (P), product goal (C about), faq.md (n/a), case id form, who answers, stop waivers (C keys). Reasons given in the draft: automate (W-397JGZ), others not stated.
F-b forge/archive/20261208-onboarding-extras-draft.md (read whole; OB-2): no test base or tests root with its own manifest (M; autotest_rules does not say it); pasted secret handling (C secret_patterns, person-only); the commands.test superseding entry (P commands).
F-c forge/specs/recon/20261210-ob1a-old-start-set.md (read whole): six start items of the old plan: (1) repos, test/case locations, run command, conventions -> C/P build, test_cases, commands, team_rules; (2) may the factory write into the app repo -> C repositories (asked at first write); (3) ticket reads and tracker access -> C sources; (4) outward writes -> P publish_commands, accept_target (asked at first outward write); (5) requirements besides the ticket -> C sources; (6) product description and riskiest areas -> C about, areas. Stands and users roster: stands C, roster M.

G. REGISTRY OF FILES (every file whose basename contains "onboard" under /home/user/qafactory, Glob **/*onboard* = 13 files)
Read whole or in part: references/onboarding-notes.json (whole); skills/qa-onboarding/SKILL.md (lines 1-145, whole); phases/p0-preflight.md (whole); phases/p1-discovery.md (whole); phases/p2-interview.md (whole); phases/p2b-rediscovery.md (lines 1-73, whole); phases/p3-summary-gate.md (lines 1-160 of its length; Exit not read); phases/p4-generate.md (lines 1-120; steps 2-9 not read); skills/qa-onboarding/README.md (lines 1-60).
Grep only (mechanism, facts taken from the phase text): scripts/onboard_apply.py (pattern count 101), scripts/onboarding_notes.py (count 87), scripts/onboarding_first_reader.py (head 30 lines: close checks on readiness and one_test argv), scripts/onboarding_probe.py (head 40 lines: probe, cure, person-command table, question keys).
Skipped with reason: scripts/tests/test_onboarding_compaction.py, test_onboarding_markers.py, test_onboarding_first_reader.py, test_onboarding_notes.py, test_onboarding_probe.py, test_env_access_onboarding.py, test_runtime_probe_onboarding.py (tests of the mechanism); scripts/tests/fixtures/synthetic-start-turn/onboarding.jsonl and onboarding.activities.json (transcript fixtures). Folder skills/qa-onboarding/evals/evals.json: grep count 21, not opened (eval cases).

TRAIL
- Glob `**/*onboard*` /home/user/qafactory -> 13 files (listed in G).
- Glob `**/*{onboard,onboarding,init,setup}*` -> 37 entries; the init/setup ones (handoff_init.py, sandbox-setup.json, s0-setup-to-scout.yaml, __init__.py fixture, red-sandbox tests) are not onboarding-named and are skipped.
- Glob `**/qa-onboarding/**` -> 9 files (SKILL.md, README.md, phases p0-p4 and p2b, evals.json).
- Grep -i `onboard` files_with_matches over /home/user/qafactory -> 320 files (the brief says 321; not reconciled). Grep -i count mode over the same root gave CHANGELOG.md 129, config-keys.json 22.
- Grep -i `onboard` over qa-factory/references (head 60; offset 60 head 40 excluding config-keys.json); files_with_matches over {surfaces.json, requirement-source-kinds.json, templates/config.json, environments.md} -> 4 files. Hits read: environments.md lines 9, 70, 114; external-writes.md 26-28, 67; jira-direct-access.md 35, 100; surfaces.json line 8 ("Describe the device stand by running the onboarding again").
- Grep -i `onboard|topic` count in scripts/onboarding_notes.py -> 87; `^\s*("[a-z_]+":|def |QUESTION|TOPIC|topic)` count in onboard_apply.py -> 101; onboarding_probe.py `^(def |class |"""|[A-Z_]+ = )` head 40.
- Positive control for the negative claims: Grep -i `appium|mobile` over skills/qa-onboarding -> 4 hits in 3 files (SKILL.md, p1, p2), so the same tool and filter finds the mobile facts; Grep -i `appium|mobile surface|sign_in_selector` over forge/specs -> 2 files (part3b dropped-list line, recon t-10152PKP), i.e. no mobile topic in the new spec set searched.
- Grep -i `DoD|definition of done` in spec part2 -> 2 hits (node DoD lines, not a topic).
- Grep -i `records_policy|parallel_windows|walkers|impact_scale|test_locations|frontend|access|login` over factory/data/knowledge-keys.yaml -> 2 lines (access_scope, access_denials); control `access` matches the same 2 lines, so the miss on the other words is real.
- Grep -i topic-name pattern over spec part2 -> 1 hit (the N3 item 9 list is single-line).
- Read whole: spec part2 (97 lines), knowledge-keys.yaml, forge/archive/20261208-onboarding-card-draft.md, forge/archive/20261208-onboarding-extras-draft.md, forge/specs/recon/20261210-ob1a-old-start-set.md, forge/specs/recon/20261211-t-10152PKP-project-knowledge.md (first 140 lines, whole file under 80 lines).

NOT DONE
- Part 1 of the knowledge spec (forge/specs/20261218-project-knowledge-spec.md) not read; N1 may add keys (areas, stand fields); verdicts for `areas` and `stand.*` are against N3 item 9 and the current yaml only.
- Scripts onboard_apply.py, onboarding_notes.py, onboarding_probe.py, onboarding_first_reader.py: partial (grep only). Test files and fixtures skipped by reason (G). evals.json not opened.
- templates/config.json, environments.md, external-writes.md, jira-direct-access.md, requirement-source-kinds.json, surfaces.json: grep lines only, not read whole; facts taken from config-keys.json, which was read whole.
- p3 Exit and p4 steps 2-9 not read.
- Old-repo count 320 (brief: 321): not reconciled.
- The final-message cap (CLAUDE.md, 2,000 characters) cannot hold the full table the DoD requires; this digest is delivered whole, and the Lead should decide the cap conflict. It is the Lead's call whether to save it as is.
- Old-mechanism facts (stages, files, gates) are not carried by design; only the facts listed.
- No live state measured (no shell in this role); all counts are from Glob/Grep/Read.
