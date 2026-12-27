# t-11219ZSB: ties of the rule files to this project (scout digest)

Saved verbatim from the scout's hand-back by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The kinds are the scout's reading; the Architect's
spot check and its own reading of three sections stand in the goal document and in the journal's `accept` line.

Tied rule lines in the 17 listed rule files, grouped by file and section heading. Format: section heading | first words of the line | tie | kind. Kind labels: general rule, name inside / this project only / case only.

NOTE: the per-file counts below are the authoritative totals. The grand total is 212 tied of 733 rule lines (general 114, this project only 63, case only 35), untied 521. The per-file numbers sum to exactly these totals.

### CLAUDE.md
- (preamble, before ## Worker duties) | Read by every worker at entry. Each role's rules | C:/QAFactory path, dev1.jsonl, forge-repo, fr:/fp:, FH- (legend of the old forge) | this project only
- ## Worker duties | One verification run after your last edit; its output | gh (GitHub CLI) in body; case: dev1.jsonl, FH-2072, fr:A30 | general rule, name inside
- ## Worker duties | A wait has a cap, at most 3600 s | case: fp:A28 (old forge) | case only
- ## Worker duties | factory/ and every release text are English | factory/ folder; Russian ("forge documents may be Russian") | general rule, name inside
- ## Worker duties | Session start prints now, last, snapshot | case: FH-1007, FH-4151, old forge | case only
- ## Worker duties | For test-factory work, read the factory design | factory (product name) | general rule, name inside
- ## Worker duties | A task that does not fit the ceiling or splits | case: dev1.jsonl | case only
- ## Worker duties | A negative claim from a content search | case: FH-3083; Cyrillic / Russian localisation | case only
- ## Worker duties | Before applying a cited rule, read the cited record's | case: "a factory rule read as a forge rule" | case only
- ## Worker duties | A claim needs a measurement: a negative claim | case: FR-66 (old forge id); Haiku, Sonnet | case only
- ## Worker duties | In chat with the owner write in Russian. | Russian language | general rule, name inside
CLAUDE.md: rule lines 31, tied 11 (general 4, project-only 1, case-only 6), untied 20

### forge/COORDINATOR.md
- (preamble) | For test-factory work, follow the factory design link | factory (product) | general rule, name inside
- ## Acceptance | Acceptance comes only from a tier above or with critic input; | case: FH-6111, FH-3055 | case only
- ## Acceptance | A test that fails only under load is a defect | case: FH-2093, old forge | case only
- ## Acceptance | A scout digest is accepted by its trail: | case: dev1.jsonl | case only
- ## Acceptance | A builder hand-back is accepted by its witness, | case: dev1.jsonl | case only
- ## Acceptance | An independent critic review before acceptance is owed | case: dev1.jsonl | case only
- ## Acceptance | A fix to a role's behaviour is proved only by a live run | case: dev1.jsonl | case only
- ## Acceptance | The Lead's own acceptance is judged from outside: | tool path measure/tools/calibration.py; case: dev1.jsonl | general rule, name inside
- ## Tiers and roles | Two coordinator roles, one per model level | Fable and Opus named models; Russian role names (Архитектор, Лид) | general rule, name inside
- ## Tiers and roles | Haiku: scout only. | named model Haiku | general rule, name inside
- ## Tiers and roles | Use the active host's bindings. In Claude Code, the Lead model is set | Claude Code, Codex named | general rule, name inside
- ## Tiers and roles | The weekly calibration compares the actual model of Lead sessions | tool path measure/tools/calibration.py | general rule, name inside
- ## Escalation and delegation | Two failed attempts on one tier, or an explicit | case: FH-1038, old forge | case only
- ## Escalation and delegation | When escalating to the Architect the Lead tells the owner, in Russian, | Russian | general rule, name inside
- ## Delegation and roles | An Architect session is the dearest one. | body: "tells the owner in Russian" | general rule, name inside
- ## Delegation and roles | A step that code takes over from a role is compared | case: old forge S0 snapshot, docs of the old forge | case only
- ## Delegation and roles | A spec that changes the meaning of a field, condition or gate | case: dev1.jsonl; old forge docs | case only
- ## Delegation and roles | A claim that a delivery form or a policy pays is measured | free-agent arm | general rule, name inside
- ## Delegation and roles | Fix the class: FIRST apply the class to every neighbour | case: dev1.jsonl | case only
- ## Parallel writers | Parallel writers own disjoint paths; a shared file has one writer; | case: FH-6064 | case only
- ## Owner's words and questions | Owner away -- she said so, or the session runs at night: | "she" for the owner; "forge 2 repository"; fr:A8 | general rule, name inside
- ## Owner's words and questions | Owner present or away, a question to her stops only | "her" for the owner | general rule, name inside
- ## Owner's words and questions | Purely technical decisions are taken and executed without a question, | "goes to her as a decision" | general rule, name inside
- ## Owner's words and questions | Connectors (Gmail, Calendar, Drive, Docs) are off in forge sessions | named vendors Gmail, Jira | general rule, name inside
- ## Journal, sessions and retro | What code can do, code does: journal lines | Claude Code PostToolUse hook | general rule, name inside
- ## Journal, sessions and retro | New journal lines are validated at one point, the write, | origin tail: FH-2102 | case only
- ## Journal, sessions and retro | An old processes: row marked parent gone is named | case: FH-5127 | case only
- ## Journal, sessions and retro | A hung?: row is checked before any act: | taskkill /PID ... /T /F (Windows) in body | general rule, name inside
- ## Journal, sessions and retro | ts is ISO 8601 UTC with a trailing Z | "the old forge's local time" in body | general rule, name inside
- ## Measuring runs | A measuring run or a pilot story between releases starts | measuring run; factory_build.py | general rule, name inside
- ## Measuring runs | A measuring run does not stop for the owner: | measuring run; measure/<project>/answers | general rule, name inside
- ## Measuring runs | The factory is run in the target project (now the MyBooks stand), | factory; MyBooks | general rule, name inside
- ## Measuring runs | When a measuring run of the factory ends, its operator reads | measuring run; measure/runs; factory | general rule, name inside
- ## Cost of a mechanism and carry verdicts | Carry-ledger verdicts: an inventory performer writes | "her answer makes the verdict" | general rule, name inside
- ## Package changes | A diff in factory/ passes factory/RULES.md by every heading | factory/RULES.md | general rule, name inside
- ## Package changes | A builder task that writes into factory/ carries factory/RULES.md | factory/RULES.md; free agent | general rule, name inside
- ## Package changes | A dispatch writing factory/ code names the card's estimate | factory/ code; factory_code | general rule, name inside
- ## Package changes | A factory CHANGELOG, once the factory keeps one, | factory | general rule, name inside
- ## Release | The old repository is frozen since 25.11.2026 | "frozen since"; old repository | this project only
- ## Release | A release copy equals the package with deletions mirrored; | factory/RULES.md in parenthesis; case: old plans/BACKLOG.md | general rule, name inside
- ## Dispatch form | A spec names its edges: every limit, every empty or absent input, | case: dev1.jsonl | case only
- ## Dispatch form | Over the designer threshold a dispatch carries `designer:` | factory/ builder and factory/RULES.md (parenthesis) | general rule, name inside
forge/COORDINATOR.md: rule lines 145, tied 42 (general 27, project-only 1, case-only 14), untied 103

### forge/TESTING.md
- (no heading; top level after the title) | 1. What is tested. Tool code only: files under `forge/tools/` | factory/ folders; measure/tools/ | general rule, name inside
- (no heading; top level after the title) | 6. CI canon. The whole canon runs within one hour. | `.github/workflows/ci.yml` (GitHub Actions file) | general rule, name inside
- (no heading; top level after the title) | 7. Pre-push `ci.py` is the early net; Actions is the judge. | GitHub Actions | general rule, name inside
forge/TESTING.md: rule lines 18, tied 3 (general 3, project-only 0, case-only 0), untied 15

### forge/CLOUD.md
- ## What the host lacks | `forge/tools/memory.py find` is refused | Russian label "Память:" | general rule, name inside
- ## What the host lacks | The container's Go is go1.27.5, the factory's is go1.26.12 | Go toolchain; factory | general rule, name inside
- ## What the host lacks | The Architect session on the owner's computer cannot be messaged | machine path C:/QAFactory | general rule, name inside
- ## Work list and pull requests | GitHub cannot merge `forge/worklist.yaml` | GitHub | general rule, name inside
forge/CLOUD.md: rule lines 20, tied 4 (general 4, project-only 0, case-only 0), untied 16

### forge/calibration.md
(table under the title "# Calibration carry list"; rows are named by check id)
- table, check 1 | dropped: machinery -- routing/journal check | recon C (old forge) | this project only
- table, check 2 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2; measure/tools/calibration.py in body | general rule, name inside
- table, check 3 | none yet in forge 2; kept because forge/COORDINATOR.md Escalation | forge 2; measure/tools in body | general rule, name inside
- table, check 4 | none yet in forge 2; kept because forge/COORDINATOR.md Tiers | forge 2; measure/tools in body | general rule, name inside
- table, check 5 | none yet in forge 2; kept because forge/COORDINATOR.md Tiers | forge 2; measure/tools in body | general rule, name inside
- table, check 6 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2; measure/tools in body | general rule, name inside
- table, check 7 | dropped: machinery -- routing check on the coordinator | recon C | this project only
- table, check 8 | none yet in forge 2; kept because forge/COORDINATOR.md Cost of a mechanism | forge 2; measure/tools in body | general rule, name inside
- table, check 9 | dropped: machinery -- the map polices its own maintenance | recon C | this project only
- table, check 10 | dropped: machinery -- size of the machinery | recon C | this project only
- table, check 11 | dropped: machinery -- size of the machinery | recon C | this project only
- table, check 12 | dropped: machinery -- the map polices its own maintenance | recon C | this project only
- table, check 13 | C:/QAFactory/forge-repo/logs/journal/dev1.jsonl (caught-case column) | absolute path, dev1.jsonl; body general | case only
- table, check 14 | dropped: no caught case -- search `grep -ciE 'role-prompt edit|exam run' <journal>` | positive control: journal line 4721 (dev1) | this project only
- table, check 15 | dropped: no caught case -- search `grep -ciE 'recurring critic|repeated critic finding'` | journal line 4721, line 3286 (dev1) | this project only
- table, check 16 | dropped: no caught case -- search `grep -ciE 'two-pass|external recon'` | journal line 4721, 221, 4725 (dev1) | this project only
- table, check 17 | dropped: machinery -- size and cost of the machinery | recon C | this project only
- table, check 18 | 18(a)-(d) dropped: machinery -- economic trend (recon C) | recon C; old check 18(e); measure/tools in body | general rule, name inside
- table, check 19 | dropped: machinery -- hook list and liveness probe | recon C | this project only
- table, check 20 | dropped: machinery -- judge, dormant, not used | recon C | this project only
- table, check 21 | dropped: no caught case -- search `grep -ciE 'not in HEAD|never reached main'` | journal line 4721 (dev1) | this project only
- table, check 22 | dropped: machinery -- ledger and kit snapshot | recon C | this project only
- table, check 23 | dropped: no caught case -- search `grep -ciE 'previous run not closed'` | journal line 4721 (dev1) | this project only
- table, check 24 | C:/QAFactory/forge-repo/logs/journal/dev1.jsonl (caught-case column) | absolute path, dev1.jsonl; body general | case only
- table, check 25 | dropped: no caught case -- search `grep -ciE 'crossover'` | journal line 4721 (dev1) | this project only
- table, check 26 | dropped: machinery -- hand-back and digest form | recon C | this project only
- table, check 27 | dropped: no caught case -- search `grep -ciE 'permission audit found'` | journal line 4721 (dev1) | this project only
- table, check 28 | dropped: machinery -- hand-back and digest form | recon C | this project only
- table, check 29 | dropped: machinery -- kit snapshot, not applicable here | recon C | this project only
- table, check 30 | dropped: no caught case -- search `grep -ciE 'opportunity scan'` | journal line 4721 (dev1) | this project only
- table, check 31 | dropped: machinery -- features and attribution | recon C | this project only
- table, check 32 | dropped: machinery -- compact snapshots | recon C | this project only
- table, check 33 | 33(a)-(g) dropped: machinery -- piles and batches (recon C) | recon C, FG7-51 in origin column; body general | case only
- table, check 34 | none yet in forge 2; kept because forge/COORDINATOR.md Dispatch form | forge 2; FR-38; measure/tools in body | general rule, name inside
- table, check 35 | dropped: the catch lives only in the frozen package | "frozen package"; forge 2 | this project only
- table, check 36 | dropped: no caught case -- search `grep -ciE 'architecture kept|AR-[0-9]+ broken'` | journal line 4721 (dev1) | this project only
- table, check 37 | dropped: machinery -- worktree sweep | recon C | this project only
- table, check 38 | dropped: no caught case -- search `grep -ciE 'asked a person before'` | journal line 4721 (dev1) | this project only
- table, check 39 | dropped: machinery -- remainder executor | recon C | this project only
- table, check 40 | C:/QAFactory/forge-repo/logs/journal/dev1.jsonl (caught-case column) | absolute path, dev1.jsonl; body general | case only
- table, check 41 | dropped: machinery -- the judgment census is old-package machinery | forge 2; old-package | this project only
- table, check 42 | C:/QAFactory/forge-repo/logs/journal/dev1.jsonl (caught-case column) | absolute path, dev1.jsonl; body general | case only
- table, check 43 | dropped: machinery -- no old tests in forge 2 | forge 2; fp:A17 | this project only
- table, check 44 | dropped: no caught case -- search `grep -ciE 'delivered as .yes|non-real side'` | journal line 4721 (dev1) | this project only
- table, check 45 | dropped: machinery -- worktree base mismatch | recon C | this project only
- table, check 46 | dropped: machinery -- task id race, routing ids | recon C | this project only
- table, check 47 | dropped: no caught case -- search `grep -ciE 'scoreboard missing|scoreboard'` | journal line 4721 (dev1) | this project only
- table, check 48 | dropped: machinery -- journal by code, merge road | recon C | this project only
- table, check 49 | dropped: machinery -- Architect tier | recon C | this project only
- table, check 50 | C:/QAFactory/forge-repo/logs/journal/dev1.jsonl (caught-case column) | absolute path, dev1.jsonl; body general | case only
- table, check 51 | C:/QAFactory/forge-repo/logs/journal/dev1.jsonl (caught-case column) | absolute path, dev1.jsonl; body general | case only
- table, check 52 | dropped: machinery -- retro reduction | recon C | this project only
- table, row B9 | owner 25.11 ~21:22 (plan record 25.11.2026 21:22) | `Remove-Item` (Windows PowerShell command) in the weekly reading | general rule, name inside
- table, row R1 | owner's word W-187 (a role's set is re-run | "when she asks for one" (owner pronoun); measure/tools/seeded.py | general rule, name inside
- table, row R2 | none yet in forge 2; kept as a tripwire | forge 2; measure/tools/seeded.py | general rule, name inside
- table, row K1 | none yet in forge 2; kept because CLAUDE.md Worker duties | forge 2 | general rule, name inside
- table, row K2 | none yet in forge 2; kept because .claude/agents/critic.md | forge 2; ~/.claude/projects (Claude Code transcripts) | general rule, name inside
- table, row K3 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2; `gh run list` (GitHub CLI) | general rule, name inside
- table, row K4 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2 | general rule, name inside
- table, row K5 | none yet in forge 2; kept because CLAUDE.md Worker duties | forge 2; measure/tools in body | general rule, name inside
- table, row K6 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2; old critic_snapshot.py; measure/tools in body | general rule, name inside
- table, row K7 | covered by check 4 (old tier_echo.py) | old forge tool name | this project only
- table, row K8 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2; old fix_round_count.py; measure/tools in body | general rule, name inside
- table, row K9 | covered by check 2 (old r3_integration_check.py) | old forge tool name | this project only
- table, row K10 | none yet in forge 2; kept because every row of this file relies | forge 2; old calibration_counts.py | general rule, name inside
- table, row K11 | none yet in forge 2; kept because forge/COORDINATOR.md Acceptance | forge 2; old digest_form.py; measure/tools in body | general rule, name inside
- table, row K12 | none yet in forge 2; kept because forge/TESTING.md rule 6 | forge 2; old canon_clock.py; `gh run list` (GitHub CLI) | general rule, name inside
- table, row K13 | none yet in forge 2; kept because forge/COORDINATOR.md Parallel writers | forge 2; old wave.py | general rule, name inside
- table, row K14 | not kept: no rule today (old pi_run_guard.py) | old forge tool name | this project only
- table, row K16 | L-19 acceptance (t-10029XPQ): the CI runner has no old-forge source root | old-forge source root; C:/QAFactory/forge-repo path in body | this project only
- table, row K18 | n7-13 (17.12.2026): no checker held deep-look | free records; factory; measure/runs in body | general rule, name inside
- table, row K19 | n7-14, n7-15 (17.12.2026): the deep-look checker spent | free records; factory; measure/runs in body | general rule, name inside
- table, row PR1 | owner's words W-574MQX, W-575MQX, W-576MQX, W-579MQX | "her moves" (owner pronoun); measure/tools in body | general rule, name inside
- table, row K20 | owner W-715VHO (23.12.2026): a topic already discussed | Russian label "Память:" and "ничего" | general rule, name inside
- table, row K22 | none yet in forge 2; kept because `.claude/skills/other-vendor/SKILL.md` | forge 2 | general rule, name inside
- table, row K23 | W-843CWD, W-522PKP; none caught yet | "the factory" | general rule, name inside
- table, row K24 | forge/specs/recon/20261226-product-docs-recon.md F2 | measure/runs in body | general rule, name inside
- table, row K25 | W-793CWD; third thin pass, 27.12.2026 | "a free request" (free-agent arm); measure/runs in body | general rule, name inside
- paragraph before the table | One row per old weekly calibration check | C:/QAFactory/forge-repo/.../dev1.jsonl (Journal =) | this project only
- paragraph after the table | Rows K1 to K14 (the owner's word W-285, L-96): what the old forge held | old forge; forge 2 | this project only
- bullet, B9 classes | an accept refused for a `--run` path in the `/c/` form | `/c/` Git Bash path form (Windows) | general rule, name inside
- last line | carry: FS-48, FS-204 | old-forge carry ids | this project only
forge/calibration.md: rule lines 108, tied 82 (general 31, project-only 44, case-only 7), untied 26

### .claude/agents/architect.md
- (body, no heading) | none | case-insensitive tie pattern over architect.md: 1 hit, `fable` in frontmatter `model: fable` (not a rule line). Positive control, same pattern over CLAUDE.md: 41 hits including Haiku, Sonnet, factory | none
.claude/agents/architect.md: rule lines 1, tied 0 (general 0, project-only 0, case-only 0), untied 1

### .claude/agents/scout.md
- (body, no heading) | none | case-insensitive tie pattern over scout.md: 1 hit, `haiku` in frontmatter `model: haiku` (not a rule line). Positive control as above | none
.claude/agents/scout.md: rule lines 9, tied 0 (general 0, project-only 0, case-only 0), untied 9

### .claude/agents/designer.md
- ## Draft form | A spec touching `factory/` names in section 1 | factory/ | general rule, name inside
- ## Draft form | A draft of a factory node answers `project differs:` | factory; free agent | general rule, name inside
- ## Draft form | A draft of a factory node carries an `otherwise:` table | factory/RULES.md | general rule, name inside
- ## Handoff and final message | The designer writes nothing but the one draft file | case: FH-3021 | case only
.claude/agents/designer.md: rule lines 36, tied 4 (general 3, project-only 0, case-only 1), untied 32

### .claude/agents/builder.md
- ## Builder | FIRST, before any edit: the dispatch is input, not truth. | case: measure/runs/forge-roles/builder/... | case only
- ## Builder | Tests are few and strong: the expected value is traced | `_test.go` (Go) in body | general rule, name inside
- ## Builder | A file that activates itself (a hook on the live path, a gate) | case: dev1.jsonl | case only
- ## Builder | A builder changing `factory/` reads `factory/RULES.md` whole | factory/RULES.md | general rule, name inside
- ## Builder | A choice you add or meet in `factory/` that the dispatch's | factory/RULES.md | general rule, name inside
- ## Builder | A builder changing `factory/` writes in its report the card's | factory/; Go code lines (`factory/tools/*.go`) | general rule, name inside
- ## Builder | A builder changing Go code runs `python -B forge/tools/go_checks.py staticcheck` | Go; go_checks; staticcheck | general rule, name inside
.claude/agents/builder.md: rule lines 41, tied 7 (general 5, project-only 0, case-only 2), untied 34

### .claude/agents/critic.md
- ## Critic | A critic writes only its one handoff file | case: FH-3021 | case only
- ## Critic | A factory node, on a plan gate and a diff gate alike | factory; free agent | general rule, name inside
- ## Critic | Fit to the spec: every requirement, edge and key as written | case: dev1.jsonl | case only
- ## Critic | The builder's decisions on points the spec left silent | case: dev1.jsonl | case only
- ## Critic | Plan gate: edges in both worlds, each changed field's meaning | factory/RULES.md in body; case: t-896 | general rule, name inside
- ## Critic | The submitter's load-bearing claims are inputs to verify | case: dev1.jsonl | case only
- ## Critic | Hygiene on a package diff: CRLF kept. | CRLF (Windows line ending) | general rule, name inside
- ## Critic | Every choice in a plan or a diff of the factory | factory/RULES.md | general rule, name inside
- ### Mechanical layer and probe | A diff with Go code: the layer also holds the tail | Go; go_checks; staticcheck | general rule, name inside
- ### Mechanical layer and probe | The ratchets are not the builder's layer; their result is the CI run | GitHub (.github/workflows, `gh workflow run`) | general rule, name inside
- ### Mechanical layer and probe | The probe breaks 1 to 3 load-bearing places of NEW behaviour | Go (`--package <dir under factory/>`); factory/ | general rule, name inside
.claude/agents/critic.md: rule lines 79, tied 11 (general 7, project-only 0, case-only 4), untied 68

### .claude/skills/evidence/SKILL.md
- ## Running a spike | > Какие спайки можно запустить перед этой задачей? | Russian prompt | general rule, name inside
- ## Urgency, release and readiness | Three separate facts. "Fix it now" does not put a card | "by her word" (owner pronoun) | general rule, name inside
- ## Choosing the next card | The queue rank is the list's one order (her values over an agent's). | "her values" (owner pronoun) | general rule, name inside
.claude/skills/evidence/SKILL.md: rule lines 37, tied 3 (general 3, project-only 0, case-only 0), untied 34

### .claude/skills/boot-diet/SKILL.md
- ## The order of moves | carry: FS-7, FS-31 | old-forge carry ids | this project only
- ## 2. Relevance walk | carry: FS-27, FS-28, FS-42 | old-forge carry ids | this project only
- ## 4. Trimmed and full pairs | carry: FS-22, FS-23 | old-forge carry ids | this project only
- ## 6. Report and commit | carry: FS-32 | old-forge carry id | this project only
- ## How rules for agents are written | carry: FS-37, FS-38, FS-39, FS-45, FS-48 | old-forge carry ids | this project only
.claude/skills/boot-diet/SKILL.md: rule lines 24, tied 5 (general 0, project-only 5, case-only 0), untied 19

### .claude/skills/other-vendor/SKILL.md
- (intro, before ## Where it is owed) | Asked by the owner (W-842YTF, W-846YTF) under her condition | "her condition"; Codex | general rule, name inside
- ## What it is not | The other vendor is counted from the critic that gave our verdict. | Codex; Claude Code | general rule, name inside
- ## Budget | Counted in sessions. One session, measured on a 36,000-byte plan | Codex five-hour window | general rule, name inside
- ## Budget | The reading order and the ceiling are the Architect's, until the owner's word | Codex limits; "her word" | general rule, name inside
- ## How one use goes | The session. One session through the exam's adapter `measure/tools/codex_arm.py` | measure/tools; Codex | general rule, name inside
- ## When it is not run | A Lead whose machine has no such harness | Codex signed in on the owner's computer | general rule, name inside
.claude/skills/other-vendor/SKILL.md: rule lines 19, tied 6 (general 6, project-only 0, case-only 0), untied 13

### .claude/skills/session-handoff/SKILL.md
- ## 1. Git, every repo the session touched | In every repo this session touched (forge 2, its worktrees | forge 2 (repo name); "measured project" | general rule, name inside
- ## 2b. Critic-trail candidates | The handoff report lists the session's commits | measure/tools/calibration.py in body | general rule, name inside
- ## 5. Background processes | A cloud card this session proposed and nobody started | "the closing message to her names it" | general rule, name inside
- ## 5. Background processes | A process tree of this session still running is stopped by pid | case: old forge docs/RUNBOOK.md | case only
- ## 1. Git, every repo the session touched | carry: FS-138, FS-141 | old-forge carry ids | this project only
- ## 2. Journal closed | carry: FS-143 | old-forge carry id | this project only
- ## 2a. Accepted work is in the committed HEAD | carry: FS-145, FS-146 | old-forge carry ids | this project only
- ## 2b. Critic-trail candidates | carry: FS-149 | old-forge carry id | this project only
- ## 5. Background processes | carry: FS-158 | old-forge carry id | this project only
- ## 6. Retro | carry: FS-161 | old-forge carry id | this project only
- ## 7. Outcome and the last act | carry: FS-163, FS-164, FS-165 | old-forge carry ids | this project only
.claude/skills/session-handoff/SKILL.md: rule lines 29, tied 11 (general 3, project-only 7, case-only 1), untied 18

### .claude/skills/session-retro/SKILL.md
- (intro, before ## 1. Counts by code) | Goal (the owner's word 17.11.2026): find what hinders the agents | "where the forge or the factory can be optimised" | general rule, name inside
- ## 3. One file | The entry is written in the language of the session's chat, Russian or English. | Russian | general rule, name inside
- ## Weekly reduction | The questions to the owner that the entries left unanswered go to her | "go to her" (owner pronoun) | general rule, name inside
- ## 3. One file | carry: FS-188 | old-forge carry id | this project only
- ## 4. Say it in chat | carry: FS-191, FS-193 | old-forge carry ids | this project only
- ## 5. Nothing is fixed from the entry | carry: FS-194, FS-195 | old-forge carry ids | this project only
- ## 6. Commit | carry: FS-196 | old-forge carry id | this project only
- ## Weekly reduction | carry: FS-204, FS-205, FS-206 | old-forge carry ids | this project only
.claude/skills/session-retro/SKILL.md: rule lines 26, tied 8 (general 3, project-only 5, case-only 0), untied 18

### .claude/skills/idea-goal/SKILL.md
- (intro, before ## When this skill is applied) | The deliverable is ONE file, `forge/specs/...-plan.md`, written in Russian | Russian; "her yes" | general rule, name inside
- ## The eight steps and their documents | 2. Recon | scouts, dispatched by the Architect or Lead | "for other factories the owner named" | general rule, name inside
- ## The eight steps and their documents | 3. Mismatch questions | Architect or Lead | factory/RULES.md; "her dated answers" | general rule, name inside
- ## The eight steps and their documents | 4. Short top-level plan | Architect or Lead | "her yes recorded in it" | general rule, name inside
- ## Workflow | Before the scouts, search the past conversations and registries | "in Russian and in English" | general rule, name inside
- ## Workflow | After her yes: write her dated answers; | "her yes"; "her dated answers" | general rule, name inside
- ## Hard rules | World practice is looked up before the phases are written | "her word", "to her" | general rule, name inside
- ## Hard rules | Questions to the owner carry options: what each gives and costs, | "only what she alone knows" | general rule, name inside
- ## Document template | The document is written in Russian for the owner; only these section names | Russian | general rule, name inside
- ## Document template | fenced template block (# План: <idea name> ...) | Russian headings and `Память:` line | general rule, name inside
- ## Self-check before showing the document | memory searched in both languages: the `Память:` line stands | `Память:` (Russian label) | general rule, name inside
- ## Self-check before showing the document | The file is one, in `forge/specs/`, and reads in plain Russian | Russian | general rule, name inside
.claude/skills/idea-goal/SKILL.md: rule lines 57, tied 12 (general 12, project-only 0, case-only 0), untied 45

### .claude/skills/product-docs/SKILL.md
- ## A. The product is built and has no description | Map and page list (the Lead; the Architect checks) | "a work-list record for her"; "Until she answers" | general rule, name inside
- ## A. The product is built and has no description | Reader test (a fresh agent on the cheapest model) | measure/runs/ (the Lead scores it) | general rule, name inside
- ### How a page is written (under ## A.) | Each sentence rests on a digest, the inventory or code | "a question only the owner can answer goes to her" | general rule, name inside
.claude/skills/product-docs/SKILL.md: rule lines 53, tied 3 (general 3, project-only 0, case-only 0), untied 50

## Totals
212 tied of 733 rule lines: general 114, project-only 63, case-only 35; untied 521. The per-file counts above add to these totals.

## Trail
- Files read whole: CLAUDE.md; forge/COORDINATOR.md (Read in three parts: lines 1-80, 80-159, 158-174); forge/TESTING.md; forge/CLOUD.md; forge/calibration.md; .claude/agents/architect.md, scout.md, designer.md, builder.md, critic.md; .claude/skills/evidence/SKILL.md, boot-diet/SKILL.md, other-vendor/SKILL.md, session-handoff/SKILL.md, session-retro/SKILL.md, idea-goal/SKILL.md, product-docs/SKILL.md.
- Glob `.claude/agents/*.md` (5 files); Glob `.claude/skills/*/SKILL.md` (7); Glob `forge/*.md` (9).
- Grep `.` count on forge/COORDINATOR.md: 159 non-empty lines.
- Grep `factory`, case-insensitive, CLAUDE.md: 4.
- Grep tie pattern (factory|measure/|measuring run|MyBooks|free.agent|QAFactory|\bGo\b|go1\.|GOTOOLCHAIN|staticcheck|taskkill|PowerShell|Windows|dev1|FH-|fr:|fp:|forge-repo|frozen|Russian|Cyrillic|Haiku|Opus|Fable|Sonnet|Codex|Claude Code|forge ?2|forge2|Архитектор|Лид|\.exe), case-sensitive, over the 17 files: 144 occurrences in 13 files; content mode on the rule files and skills.
- Grep `(?i)\b(she|her)\b` over the 17 files: 24 occurrences in 8 files. Grep `(?i)\b(she|her)\b|\bowner\b` over the skills and COORDINATOR/calibration: 115 occurrences in 9 files.
- Grep `\p{Cyrillic}` over the 17 files: 20 occurrences in 5 files (evidence 1, idea-goal 16, CLOUD 1, COORDINATOR 1, calibration 1). Positive control for the Russian tie.
- Grep case-insensitive vendor/OS list (gh|github|gmail|jira|docker|powershell|taskkill|remove-item|crlf|windows|codex|claude|haiku|opus|fable|sonnet|gift|google|anthropic|openai|microsoft) over the 17 files: content mode.
- Grep carry/old-forge ids (\bcarry:|\bFS-\d|\bFR-\d|\bFG\d|\bFH-\d|old forge|old factory|old-forge|dev1|forge-repo) over the 17 files: 69 occurrences in 9 files.
- Negative-claim control for architect.md and scout.md: case-insensitive pattern (?i)factory|measure/|measuring|MyBooks|free.agent|QAFactory|\bgo\b|golang|taskkill|dev1|FH-|\bFS-|\bFR-|forge-repo|frozen|russian|cyrillic|haiku|opus|fable|sonnet|codex|claude code|forge ?2|forge2|\bshe\b|\bher\b|\.exe|windows|powershell|\bgh\b|github|owner. architect.md: 1 hit (`fable`, frontmatter). scout.md: 1 hit (`haiku`, frontmatter). Positive control, same pattern over CLAUDE.md: 41 hits, including Haiku, Sonnet and factory.

## Counting and judgment calls (the Lead decides whether to flip any)
- A rule line is a bullet, a numbered item, a paragraph, a table row (calibration, evidence, idea-goal), a fenced block (idea-goal template) or a standalone `carry:` line. Headings, frontmatter and blank lines are not counted.
- Frontmatter, not counted: architect `model: fable`; scout `model: haiku`; designer and critic `model: opus`; builder `model: sonnet` and `tools: ... PowerShell`.
- "owner" and "owner's word" alone are not a tie (a general governance term). She/her for the owner, "in Russian", and named models or vendors are ties. Owner-only lines were not counted.
- "forge 2" is treated as the repository name (tie). `forge/` and `.claude/` paths, and W-, D-, L-, K-, B-, R-, t- and retro ids, are not ties unless their tail carries an old-forge marker (fr:, fp:, FH-, FS-, FR-, dev1, forge-repo, "frozen since").
- "FR-" ids are read as old-forge carry ids (the CLAUDE.md legend names fr:, fp: and carry:; FR- is not defined there).
- Vendors tied: Codex, Claude Code, Haiku, Sonnet, Opus, Fable, GitHub / gh / GitHub Actions, Gmail, Jira. Git, Python, Docker and bash are not tied.
- Borderline ties: CRLF in critic (a Windows line ending); `.github/workflows/ci.yml` in TESTING item 6 (a GitHub artifact path).
- Calibration rows whose tie is only a "dropped" or "not kept" status are kept as this project only. Rows whose tie sits only in the caught-case column are case only. Rows with a live check and a tie in the status or body are general, name inside.
- Not tied: the Lead, Architect and scout role names; "scratchpad"; card ids such as B5 and S9 used as tool or origin markers.

## Not done
- journal.py was not run (no accept or reject, per duties). Verdict for the Lead to record: map complete for all 17 listed files; the counts above and the judgment calls are the open points.
- No edits were made, so no verification run was owed.
- forge/specs, forge/archive, logs, forge/worklist.yaml and forge/owner-words.yaml were not read (non-goals).
- The single-owner check is limited to she/her and the literal word "owner"; no test of whether a rule holds in another project was run.

decomposable: by file group -- (A) CLAUDE.md and forge/COORDINATOR.md; (B) forge/TESTING.md, forge/CLOUD.md and forge/calibration.md; (C) .claude/agents/*.md; (D) .claude/skills/*/SKILL.md. The full map is delivered whole because the handoff asks for every row. It exceeds the 2,000-character final-message cap in CLAUDE.md Size caps; the split above is the option if the cap must hold.
