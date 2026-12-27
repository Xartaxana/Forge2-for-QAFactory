# t-11233ZSB: where each part of the old kit in the second project lands in forge 2 (scout digest)

Corrections by the Architect at acceptance (spot check of 27.12.2026, commands run in the main checkout). Three
`no place found` rows are false, two of them because the dispatch's `given` left out `measure/`:
- the commit-time chain HAS a place: `git config core.hooksPath` prints `forge/hooks/git`, which holds `pre-commit`
  and `pre-push` (the scout globbed `.githooks/*` and `forge/hooks/*`, not the subfolder);
- exams HAVE a place: `measure/tools/seeded.py` with `measure/seeded/EXAMS.md` (outside the scout's search scope);
- the API connection HAS a place: `measure/tools/chat_gateway.py` (map t-11226ZSB); the calibration counts also have
  `measure/tools/calibration.py`.
The other rows are used as the scout wrote them; the rows it marks as weak controls stay marked.

Saved verbatim from the hand-back by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The Architect's check of it stands in the goal document.

t-11233ZSB, scout, read-only map of the old kit in the second project against forge 2. No edits, no journal.py run, nothing in the clone run. No edits were made, so no verification run was owed. Verdict: the map covers every kit item in the DoD; the gaps are in Not done. No accept or reject written.

Paths: SP = C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/L-705ZSB-2/second-project/ ; F2 = C:/QAFactory/forge2-repo/. Both digests (t-11224ZSB, t-11223ZSB) were read and not redone. Where a digest and my reading differ, I say so.

## A. Kit items and their place in forge 2

Row form: old item | duty | place | how known. "opened" = read head or the cited part this round. "grep" = content search with a positive control (see Trail).

Top-level (the dispatch list):
- BOOT.md | first-read file list at session start | F2 forge/BOOT.md | Glob; forge/hooks/session_start.py header names forge/BOOT.md (opened)
- CLAUDE.md kit block (routing policy, tiers, escalation, role not tier) | Lead tiers and routing rules | F2 forge/COORDINATOR.md (Lead rules); CLAUDE.md (worker rules) | CLAUDE.md opened; COORDINATOR named as "Tiers and roles" by forge/calibration.md carry rows (opened)
- CURRENT_CONTEXT.md | live state and queue | project's own, stays (the map marks it C); the queue duty has a forge 2 counterpart in F2 forge/tools/worklist.py | SP map C; worklist.py header opened
- DECISIONS.md | append-only decision log | project's own, stays (map marks it C) | SP map C; not read
- DELEGATION_TABLE.md | four-state status per routing row | no place found | Section B
- INSTALL.md | two install paths, copy list, hook wiring | no place found | Section B
- SYSTEM_PROMPT.md | core principles: git is the truth, engineering over perfection | F2 CLAUDE.md (worker rules) | CLAUDE.md opened; both principles present
- delegation.config.yaml | contour and function-to-model binding | binding: F2 .claude/agents/*.md model frontmatter (partial); contour: no place found | grep '^model:' in .claude/agents: five files (architect fable, builder sonnet, critic opus, designer opus, scout haiku); contour search 0 (Section B)
- ADOPTION_LEDGER.template.md | kit ledger, one row per kit mechanism | no place found | Glob '**/*ADOPTION*' in F2: 0; grep 'adoption|ledger' in F2 policy and tool files: 48 hits, none an adoption ledger (34 are in forge/tools/carry.py, a carry ledger)
- logs/routing-log.jsonl | routing journal, one JSON line per event | F2 forge/tools/journal.py (writes logs/journal/<session>.jsonl) | journal.py header opened
- docs/ADOPTION_LEDGER.md | project's record of kit upgrades | project's own, stays (history) | SP map C; kit upgrade duty in Section B
- docs/FINDINGS.md | observation registry from own sessions | project's own, stays (history) | SP map C; head read
- docs/SIBLING_MAP.md | symmetry axes map | F2 forge/siblings.md | opened head ("Siblings: the symmetry map")
- docs/OUTBOUND_TO_KIT.md | items for the kit upstream and return direction | project's own, stays (history); its return-channel duty: no place found (Section B) | SP map C; head read, delivery held
Agents (.claude/agents, five kit files):
- builder.md | builder role | F2 .claude/agents/builder.md | Glob; grep of its role lines (control: same grep finds critic.md)
- critic.md | critic role | F2 .claude/agents/critic.md | Glob; grep
- designer.md | designer role | F2 .claude/agents/designer.md | Glob only; role text not compared
- judge.md | judge role | no place found | Section B
- scout.md | scout role; binding re-measured | F2 .claude/agents/scout.md | Glob; grep of its model line
Kit skills (seven):
- boot-diet | reacts to boot-budget breach | F2 .claude/skills/boot-diet/SKILL.md | Glob; grep 'boot-diet' 3 hits in its folder (control: session-handoff in the same grep); body not read
- critic-exam-gen | builds critic exam from repo | no place found | Section B
- next-task | takes top task through routing | no place found | Section B
- onboarding | first-run setup, ledger, binding, exams | no place found | Section B
- permission-audit | finds causes of permission-prompt waves | no place found | Section B
- scout-exam-gen | builds scout golden set | no place found | Section B
- session-handoff | close-out check before session end | F2 .claude/skills/session-handoff/SKILL.md | opened head ("Close-out check before a session ends")
Folders:
- .githooks/ (pre-commit, commit-msg) | commit chain: journal, escape, probe, axis block | no place found; partial: F2 forge/tools/ci.py runs the job list at pre-push | Glob '.githooks/*' in F2: 0; F2 .claude/settings.json opened (no git-hook wiring); ci.py header opened
- PROCESS/ (14 files), one row each:
  - BOOT_REPORT_PROTOCOL.md | boot report at start | F2 forge/BOOT.md (partial) | session_start.py header (opened); protocol body not read
  - DOCUMENTATION_PROTOCOL.md | documentation rules | no place found (name search 0; duty not compared) | Section B
  - JUDGE_CALIBRATION_PROTOCOL.md | judge probe calibration | no place found | Section B
  - PATCH_PROTOCOL.md | policy-carrier patch needs parity record | no place found | Section B
  - PRE_COMMIT_PROTOCOL.md | pre-commit checks | F2 forge/TESTING.md (pre-push ci.py, partial) | grep 'pre-push' matched TESTING.md
  - SESSION_PROTOCOL.md | session start and end | F2 forge/COORDINATOR.md, section "Journal, sessions and retro" (partial) | named by F2 session-handoff SKILL description (opened head)
  - WEEKLY_CALIBRATION_PROTOCOL.md | weekly calibration checks | F2 forge/calibration.md (a carry list of the old checks, not their replacement) | opened head; it marks most old checks "dropped" or "none yet in forge 2"
  - ZERO_CONTEXT_PROTOCOL.md | zero-context start | no place found (name search 0; duty not compared) | Section B
  - CRITIC_EXAM.md, SCOUT_GOLDEN_SET.md, SCOUT_GOLDEN_SET_GEN2.md, LEAD_RANKING_EXAM.md, DEPLOYMENT_ECONOMY_EXAM.md | exam sets | no place found | Section B
  - README.md | index of the protocols | no place found | opened head
- gateway/ (26 entries by Glob; the first digest says 27) | API-keys contour: model gateway, request log, judge calibration | no place found | Section B
- tools/ duty groups (36 non-test files; test_* files go with their tool):
  - T1 journal validation at commit (journal_validator.py) | forge/tools/journal.py, partial (--by and --cause required at write) | opened
  - T2 journal echo after each write (journal_echo.py) | no place found | F2 .claude/settings.json opened: PostToolUse holds only dispatch_line.py
  - T3 dispatch shape gate (dispatch_gate.py) | forge/tools/dispatch.py (new, check) | opened
  - T4 owns collision at launch (owns_gate.py) | forge/tools/journal.py `open` (collisions), partial | opened
  - T5 owns check after a batch (owns_verify.py) | forge/tools/journal.py accept ("owns check" line) | opened
  - T6 escape-allowlist check (escape_check.py, template) | no place found | Section B
  - T7 enforcement-chain probe (enforcement_probe.py) | no place found | Section B
  - T8 install-time wiring audit (wiring_check.py) | forge/hooks/session_start.py (hooks wired line, hooksPath state), partial | opened
  - T9 session-start print (session_context.py) | forge/hooks/session_start.py | opened
  - T10 hook liveness probe (hook_liveness_probe.py) | no place found; forge/calibration.md marks the old check "hook list and liveness probe" dropped | opened
  - T11 install parity (install_parity.py, anchors, test) | no place found | Section B
  - T12 command hygiene gate (hygiene_gate.py) | no place found; forge/hooks/foreign_write.py is a different duty (protected write roots) | opened head; settings check
  - T13 negative-claim controls (claim_control_gate.py, search_control_gate.py, negative_lint.py, md_regions.py) | no place found; the rule text is discipline in CLAUDE.md worker rules | Section B
  - T14 DoD witness and stop gates (dod_track.py, dod_gate.py, main_gate.py) | partial: forge/tools/journal.py accept --run stores the witness; the stop gate has no place (settings has no Stop or SubagentStop) | opened
  - T15 critic tree snapshot (critic_snapshot.py) | no place found | Section B
  - T16 critic verdict JSON check (critic_verdict_check.py) | no place found | Section B
  - T17 mechanism axis gate (mechanism_gate.py, commit-msg) | no place found for the code; the rule text is in forge/COORDINATOR.md (discipline) | Section B
  - T18 judge role and calibrated judge (judge_accept.py, judge_client.py, judge_calib_sanitize.py) | no place found | Section B
  - T19 exam runner (exam_runner.py) | no place found | Section B
  - T20 calibration counts (calibration_counts.py) | forge/tools/retro.py (counts block by code from the journal), partial; forge/calibration.md | opened head
  - T21 usage, cost and model telemetry (usage_report.py, token_usage_stats.py, tier_echo.py) | forge/tools/band.py (tokens, price, model per session), partial | opened head
  - T22 savings counterfactual (savings_report.py) | no place found | Section B
  - T23 quota preflight (preflight_quota.py) | no place found (forge/hooks/budget.py holds per-worker caps, a different duty) | Section B
  - T24 zero-tool fabrication guard (pi_run_guard.py) | partial: forge/tools/trail.py (named files against the transcript); the zero-call stamp has no place | opened head
  - T25 permission audit (permission_audit.py) | no place found | Section B
  - T26 WARN firing density (warn_density.py, warn_layers.json) | no place found | Section B
  - T27 integration review coverage (r3_integration_check.py) | no place found | Section B

## B. No place found, with the search

Each row: old file | duty | what was searched in F2 (pattern, scope, count, control).
Scope SCOPE_A = CLAUDE.md, forge/*.md, forge/tools/*.py, forge/hooks/*.py, .claude/**/*.md. Control for SCOPE_A: the same pattern set returned hits in CLAUDE.md and in forge/BOOT.md, so the search reaches those files.
- critic-exam-gen SKILL.md | builds a seeded critic exam | 'critic-exam-gen|scout-exam-gen|next-task|onboarding|permission-audit|PATCH_PROTOCOL|install parity|gateway|litellm|api.key', SCOPE_A, content: the critic-exam-gen, scout-exam-gen, next-task, permission-audit, PATCH_PROTOCOL and install parity terms have 0 hits; control hits: onboarding in forge/BOOT.md, gateway in forge/PRINCIPLES.md
- scout-exam-gen SKILL.md | builds scout golden set | same search, 0 hits
- next-task SKILL.md | top task through routing policy | same search, 0 hits
- onboarding SKILL.md | first-run setup, ledger, binding, exams | same search: 'onboarding' hits only as the project onboarding route (forge/BOOT.md, forge/FACTORY.md) and a re-measure note (scout.md); different duty
- permission-audit SKILL.md and permission_audit.py | permission-prompt causes | 'permission' in SCOPE_A: prose only (evidence, builder); no audit tool; control: 'permission' hit in the evidence skill
- judge.md, judge_accept.py, judge_client.py, judge_calib_sanitize.py | judge role and judge probe | '\bjudge\b' in SCOPE_A: prose only (critic.md, other-vendor skill); no judge role file in .claude/agents (Glob: five files); control: prose hits in critic.md
- escape_check.py, escape_allowlist.template.json, pre-commit chain | hash-pins CLAUDE.md escape clauses to a decision | 'allowlist|escape' in SCOPE_A and .githooks: 49 occurrences in 21 files, all of them code or prose escapes (CLAUDE.md hit is about a backslash escape); control: the CLAUDE.md hit
- install_parity.py, install_parity_anchors.json, test_install_parity.py | host carries each policy rule after install | 'install|parity' in SCOPE_A: 14 files; none has a rule-presence check (nearest: forge/tools/install_smoke.py, a package install smoke, a different duty, opened); control: install_smoke.py matched
- hook_liveness_probe.py | probes each hook with a triggering payload | 'liveness' in SCOPE_A: forge/calibration.md (old check marked dropped) and boot-diet (path liveness, a different duty); control: the calibration.md hit
- enforcement_probe.py, mechanism_gate.py, .githooks/commit-msg | enforcement-chain check; axis block on commit | 'wiring|enforcement_probe|mechanism_gate|commit-msg|hooksPath|githooks|dod_gate|main_gate|SubagentStop': 2 files (session_start.py hooksPath state line, opened; builder.md prose); no commit-msg hook in F2; control: session_start.py hit
- hygiene_gate.py | blocks cd prefix, 2>&1, python -c edits before a run | 'hygiene|2>&1' in SCOPE_A: prose hits only (builder, critic); the only PreToolUse Bash hook is foreign_write.py (opened); control: builder.md hit
- claim_control_gate.py, search_control_gate.py, negative_lint.py, md_regions.py | warn on unsearched negative claims | 'positive control|negative claim|claim_control|search_control|negative-claim' in SCOPE_A: prose in CLAUDE.md, critic, builder, scout, product-docs; no code; control: CLAUDE.md hit
- dod_gate.py, dod_track.py, main_gate.py | block a stop without a green run after the last edit | forge/.claude/settings.json opened: no Stop or SubagentStop entry; control: the PreToolUse and PostToolUse keys in the same file
- critic_snapshot.py | tree hash at each critic dispatch | 'tree_hash|critic_snapshot' in SCOPE_A: 0; control: 'snapshot' matched forge/tools/snapshot.py (a state snapshot, different duty)
- critic_verdict_check.py | validates the critic's JSON verdict block | 'verdict' in forge/tools: other_vendor.py (verdict file) only; no JSON verdict check; control: other_vendor.py hit
- exam_runner.py and PROCESS exam sets | run exam polygons; exam sets | '\bexam\b' in SCOPE_A: prose only (COORDINATOR names "exam runner" as an example of a script); 0 exam files; control: prose hit in COORDINATOR.md
- savings_report.py, token_usage_stats.py | savings trend; monthly xlsx | 'savings|xlsx' in SCOPE_A: 0; control: same glob, the 'COORDINATOR' term hit 26 files in the same call
- preflight_quota.py | GO/NO-GO before a quota-bound run | 'quota' in SCOPE_A: 0; same control as above
- warn_density.py, warn_layers.json | firing density of WARN layers | 'warn_density|firing' in SCOPE_A: 0; same control
- r3_integration_check.py | large commits without a critic trail | 'integration review' in SCOPE_A: 0; same control
- pi_run_guard.py (zero-call stamp) | stamps zero-tool-call answers of non-Claude workers | 'zero.tool' in SCOPE_A: 0; nearest forge/tools/trail.py (named files, partial), opened; same control
- tier_echo.py | prints the model a finished subagent ran on | 'actual model|tier_echo' in SCOPE_A: 0; nearest forge/tools/band.py (model per session), partial; same control
- DELEGATION_TABLE.md | four-state statuses per routing row | 'provisionally|production_validated|four-state' over SCOPE_A: 0 (the only hit in the same call is forge/tools/landing.py, on the word upstream in a git sense); same control
- contour in delegation.config.yaml | subscription, api-keys, both | 'contour|api-keys' in SCOPE_A: 0; same control
- docs/OUTBOUND_TO_KIT.md return channel | items for kit upstream | 'OUTBOUND|upstream|return channel' in SCOPE_A: 0 (landing.py on the git sense of upstream); same control
- PATCH_PROTOCOL.md, ZERO_CONTEXT_PROTOCOL.md, JUDGE_CALIBRATION_PROTOCOL.md, DOCUMENTATION_PROTOCOL.md | named protocols | names searched in SCOPE_A: 0; control: same call, COORDINATOR term hits in 26 files
- gateway/ (all) | model gateway, request log, judge calibration | 'gateway|litellm|api.key' in SCOPE_A: prose only (forge/PRINCIPLES.md on host settings); no gateway code; control: the PRINCIPLES.md hit
- ADOPTION_LEDGER.template.md | kit ledger | Glob '**/*ADOPTION*': 0; 'adoption|ledger' 48 hits, none an adoption ledger; control: carry.py ledger hits
- INSTALL.md | install paths, copy list, hooks, parity | 'install|parity' as above; no install guide for the kit in F2 (forge/tools/install_smoke.py is the factory package smoke, a different duty); control: install_smoke.py
Duties inside kit files with no F2 file (no file of their own):
- the kit's onboarding Upgrade mode (adopt revision deltas, merge CLAUDE.md between markers) | SKILL onboarding; PATCH_PROTOCOL | search above: 0
- contour question and function-to-model binding at install | delegation.config.yaml; onboarding step 1 and 4 | search above; the model frontmatter in .claude/agents is the binding part only
- kit's per-row four-state delegation statuses | DELEGATION_TABLE.md | search above: 0
- return channel from host to kit upstream | docs/OUTBOUND_TO_KIT.md | search above: 0
- hash-pinned escape clauses | escape_allowlist.json | search above: 0
- hook liveness checks at install | wiring_check.py, hook_liveness_probe.py | partial: session_start.py prints hook status; no probe
- the pre-commit chain run at each commit | .githooks/pre-commit | F2 has no commit-time chain; ci.py runs the job list at pre-push (opened head)
- kit's CLAUDE.md "Lead degradation" and "Machine enforcement" sections | kit CLAUDE.md block | not compared line by line; forge/calibration.md check 5 names a Lead degradation window (opened head); not verified further

## C. F2 files with no ancestor among the old kit's duties (names only)

forge/tools (31 files; 26 listed, the ratchet family is one entry so the folder stays within 25 entries):
ci.py, ratchets (clone_ratchet, crap_ratchet, lint_ratchet, size_ratchet, suppress_ratchet, vulture_ratchet, ratchets), archive.py, carry.py, factory_build.py, go_checks.py, install_smoke.py, landing.py, memory.py, mutate_once.py, other_vendor.py, product_docs.py, refs.py, replay.py, rule_cuts.py, snapshot.py, tlc.py, trim.py, universality.py, words.py, worklist.py
Note: 25 entries counting the ratchet family as one (the family is 7 files). 5 files have an ancestor and are not listed: journal.py, dispatch.py, retro.py, band.py, trail.py (partial).

forge/hooks (12 files; 10 listed):
_io.py, budget.py, codex_hook.py, dispatch_line.py, foreign_write.py, hio.py, pre_compact.py, protected-roots.json, secret_scan.py, limits.json
Not listed: session_start.py (ancestor session_context.py), usage_line.py (partial ancestor, the usage telemetry tools).

.claude/skills (7 files; 4 listed):
evidence, idea-goal, other-vendor, product-docs (compared by name only, PROCESS/DOCUMENTATION_PROTOCOL not opened)
Not listed: boot-diet (ancestor), session-handoff (ancestor), session-retro (the kit session-handoff's retro step, partial).

.claude/agents (5 files; 1 listed): architect.md (the kit has no architect role; the kit's judge role has no forge 2 file).

## Trail

Glob (SP, root second-project): tools/*.py (all listed, 36 non-test by name); {PROCESS,gateway,.githooks}/**/* (14 PROCESS, 26 gateway, 2 .githooks); **/* (100 of 1357 shown, from the first call); .claude/settings.json.
Glob (F2): forge/**/* (100 of 2567 shown); .claude/**/* (13); forge/tools/*.py (31); forge/hooks/* (12); forge/*.md (9); .claude/skills/*/SKILL.md (7); .githooks/* (0); **/*ADOPTION* (0); {.githooks/*, .claude/settings.json, forge/tools/*.json, forge/hooks/*.json} (3).
Grep (F2, -i, content or count): 'escape|allowlist' (48 in 20 files; then 49 in 21 with CLAUDE.md and .githooks); 'journal\.py' (79 in 14); 'parity|liveness|wiring' (4 in 3; later 'install|parity' 14 files); 'permission|allowlist|settings\.json' (16 in 11); 'calibrat' (75 in 16); '\bexam...' (prose only); 'judge' (4 in 4, then 19 in 7); '2>&1|hygiene' (prose); 'positive control|negative claim|claim_control|search_control' (prose, 167 in 8 for the wider set); 'owns' (73 in 4 files: dispatch, journal, replay, retro); 'witness|DoD|dod' (62 in 8); 'axes:|mechanism' (prose); 'critic-exam-gen|scout-exam-gen|next-task|onboarding|permission-audit|gateway|litellm|api.key|PATCH_PROTOCOL|pre-push' (27 in 16); 'session-handoff|boot-diet' (13 in 5); 'snapshot|tier|token|quota|usage' (32 files in forge/tools and hooks); '^model:' in .claude/agents (5 files); 'provisionally|production_validated|four-state|contour|api-keys|return channel|OUTBOUND|upstream' (1 file, landing.py); 'quota|savings|xlsx|warn_density|firing|integration review|zero.tool|tier_echo|actual model|PATCH_PROTOCOL|ZERO_CONTEXT|JUDGE_CALIBRATION|DOCUMENTATION_PROTOCOL|COORDINATOR' (146 in 26 files: the COORDINATOR term accounts for most hits, so the zero counts for the other terms are weak, see Not done).
Files read whole: SP .claude/settings.json (50 lines); F2 .claude/settings.json (62 lines).
Files read in part (first 12-15 lines, or the part named): SP tools/ (36 non-test .py: calibration_counts, claim_control_gate, critic_snapshot, critic_verdict_check, dispatch_gate, dod_gate, dod_track, enforcement_probe, escape_check, exam_runner, hook_liveness_probe, hygiene_gate, install_parity, journal_echo, journal_validator, judge_accept, judge_calib_sanitize, judge_client, main_gate, md_regions, mechanism_gate, negative_lint, owns_gate, owns_verify, permission_audit, pi_run_guard, preflight_quota, r3_integration_check, savings_report, search_control_gate, session_context, tier_echo, token_usage_stats, usage_report, warn_density, wiring_check); SP PROCESS/README.md (40); SP .githooks/pre-commit (60); SP DELEGATION_TABLE.md, INSTALL.md, SYSTEM_PROMPT.md, BOOT.md, docs/SIBLING_MAP.md (12 each); SP delegation.config.yaml (15); SP docs/FINDINGS.md, docs/OUTBOUND_TO_KIT.md (8 each); SP logs/routing-log.jsonl (3); SP ADOPTION_LEDGER.template.md (10); SP docs/ADOPTION_LEDGER.md (8); SP .claude/skills/session-handoff/SKILL.md (12). F2 forge/tools/ (31 heads: journal, dispatch, ci, worklist, words, trim, refs, trail, memory, snapshot, go_checks, other_vendor, install_smoke, landing, factory_build, archive, carry, band, replay, retro (3), rule_cuts, tlc, product_docs, universality, mutate_once, clone_ratchet, lint_ratchet, suppress_ratchet, vulture_ratchet, size_ratchet, crap_ratchet, ratchets); F2 forge/hooks/ (session_start, foreign_write, dispatch_line, budget, usage_line, secret_scan, pre_compact, codex_hook, hio, _io); F2 forge/siblings.md (12); F2 forge/calibration.md (25); F2 .claude/skills/session-handoff/SKILL.md (12); F2 CLAUDE.md (in context, worker rules).

## Not done
- Tool bodies, the ~70 test files, and gateway code were not read; each tool is named by its first 12-15 lines only.
- The PROCESS protocol bodies (except README and the exam header) were not read; DOCUMENTATION_PROTOCOL, ZERO_CONTEXT, JUDGE_CALIBRATION, PATCH_PROTOCOL, BOOT_REPORT and PRE_COMMIT duties were not compared line by line.
- Kit DECISIONS.md, CURRENT_CONTEXT.md, the kit's full CLAUDE.md block and the kit SYSTEM_PROMPT.md body were not read; the map (C) and the digests are the basis for those rows.
- Forge 2 skill and agent bodies were read only at the grep lines and the head of session-handoff; boot-diet and designer rows rest on name and Glob.
- Weak controls: the zero-hit terms for quota, savings, warn_density, integration review, zero-tool, tier_echo and the protocol names were searched in the same tool and glob as a term that did hit, but that term was not part of the same pattern; the combined count was dominated by COORDINATOR, so the zero counts are weaker than the other rows.
- Live state was not measured: whether the forge 2 hooks run, whether the kit's hooks run in the second project, and the 0-byte gateway database are outside this read-only role; the statements are what the files say.
- The second project's map (t-11224ZSB) marks CURRENT_CONTEXT.md and DECISIONS.md as own history (C), not kit; they are listed in A as project's own because the dispatch asked for them.
- Length: this report is well over the 2,000-character final-message cap. The dispatch requires sections A, B, C and the trail in full, so none was cut; the Lead may decide whether to accept the length.
