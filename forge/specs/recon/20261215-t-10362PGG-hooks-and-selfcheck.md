# Scout digest t-10362PGG (verbatim hand-back), 15.12.2026

Lead spot check: adapter.go register refusal line found; arm.py has no hook or settings write; measured by script 20 pages, 72 items, 61 ending with '?', 8744 bytes between the markers (the scout's byte column is its estimate).

t-10362PGG scout report. Tree: /home/user/wt/t-10359PGG/factory. Read only, nothing written. This role has no Bash tool, so no wc, ls or byte counts were measured; bytes in the table are estimates.

TRAIL (case-insensitive, hit counts; each negative has a positive control)
- Glob `**/*` under factory/: craft/ holds 20 .md files, the same 20 the table lists (ls not runnable).
- Grep `hook` over factory/: 49 hits, 12 files. Control `\bhook` in factory/RULES.md: 1. `hook` in factory/START.md: 0 (control `profile` in START.md: 2).
- Grep `settings\.json|json_merge|RegistrationPlace|registration_place|HookTable|"hooks"|hooks:|Stop\b|SessionEnd|PreTool|PostTool` in factory/**/*.go: only tools/host_adapter/adapter.go, its tests, and cmd/tools prose; "Stop" hits are stage/record stops (tools/rows/rows.go, tools/record/pause.go).
- Grep `\.claude|\.codex|AGENTS\.md|CLAUDE\.md|func register|WriteFile|os\.Create` in factory/tools/*.go: non-test hit only tools/host_adapter/adapter.go::register (line 498); the rest are test files.
- Grep `exec\.Command|os/exec|exec\.Cmd` in factory/*.go: 0. Control `os\.ReadFile|os\.Open`: 52.
- Grep `outward_write|\bsecrets\b|restrict_tools|\busage\b|agent_path` (factory, excluding bin/): hits only in data/ and tests (data/knowledge-keys.yaml line 23 lists outward_write as reader; data/secret-patterns.yaml line 6).
- Grep in bin/linux-amd64/factory: `settings\.json|PreToolUse|SessionEnd|SessionStart|PostToolUse` = 0 (control `registration_place|hook-points` = 7).
- Grep `hook|settings` in measure/tools/arm.py: 1 hit, line 139 `object_pairs_hook`. Control `register|...|CLAUDE\.md|entry place`: 9.
- Grep `"stop": "[a-z_]+"` in data/stages.yaml: 6, all "none". Control `"stop"|stop` in data/: hits in stages, assignments, knowledge-keys.
- Grep `How checked|how_checked` over factory: 58 hits across 27 files, none in data/gate-rules.yaml, tools/exit_check, or data/stages.yaml (control: 58 hits).
- Read in full: data/hook-points.yaml, data/hosts/claude-code.yaml, data/hosts/codex.yaml, measure/tools/arm.py, tools/pages_check/selfcheck.go, tools/pages_check/pages_check.go, data/craft-pages.yaml.
- Read in part: tools/host_adapter/adapter.go 315-435 and 505-631; tools/context/context.go 218-245.
- Grep `-A 14` of the exact open-marker line over craft/: 20 hits, one per page; the window shows each page's close line, so the self-check block of each page is complete in it. Output saved to the tool-results file under /root/.claude/projects/-home-user-Forge2-for-QAFactory/b7dfdfe3-b108-5178-ba39-b0463a85689d/tool-results/toolu_011oJKyJdSXUBonhKvMqbifg.txt
- Grep `You are the [a-z ]+critic|How checked` in data/assignments.yaml: lines 48 (plan critic), 53 (tests critic), 58 (report critic).

QUESTION A (hooks)
1. The points (data/hook-points.yaml::points, 6 rows): outward_write (hook, refuse, closed, required, floor X5); secrets (hook, refuse, closed, required, X5); observe (hook, observe, open, optional, X3); launch (capability, observe, closed, required, agent_path); usage (capability, observe, open, optional, unmeasured); restrict_tools (capability, refuse, closed, optional, independent_enforcement).
2. Trigger event: none. The file has no event, command or script field for any point. Declared only: no Go code runs a hook (exec.Command 0). tools/host_adapter/adapter.go::state (lines 388-390) writes every point as UNPROVEN with a reason, and channels as UNPROVEN (unprovenChannels). adapter.go::Proven says "true is unreachable by design". HookTable (adapter.go:589) only validates the table's shape; it is read by state (line 377) and tools/rows/package.go:82.
3. Stop-like event: none. No point, host profile or Go file names a turn-end, session-end or handover event. The only stop words are the stage `stop` column (all "none" in stages.yaml), the person's manual story stop (tools/record/pause.go), and the gate-phase label "stop" in tools/pages_check/due.go::gatePhases. The binary has none of the Claude hook event names.
4. Reaching a target project: data/hosts/claude-code.yaml gives registration_place ".claude/settings.json", registration_form "json_merge", entry_place "CLAUDE.md", launch "unknown: safe isolated launch not configured". codex.yaml gives registration "unknown: no verified hook registration" and entry AGENTS.md. adapter.go::register refuses --write ("registration refused: verified person consent is unavailable; use --print"). --print (adapter.go:523) prints "hooks: UNPROVEN; registration unavailable until independently proved; profile registration place: <place>" and the entry line. No json_merge writer exists in code (json_merge appears only in the struct and test fixtures). What is written into a project: the package folder via install (tools/install/swap.go::install and createIgnore, not read in full), the local host-probe.json receipt (adapter.go::probe, which "can never grant authority", line 387), and the entry line into the profile's entry place. Knowledge key hook_registration (data/knowledge-keys.yaml line 15) defaults to "none" and asks the person.
5. arm.py: arm.py::install_factory (lines 687-726) runs install --digest, install --project --trust-sha256, host_adapter probe, host_adapter register --print (print only), then writes the entry line into the entry place (line 712) and runs knowledge add and context --free. It does not write .claude/settings.json or any hook. The launch path (harness_argv, harness_env, segment, write_reset) only runs the card's harness command and writes reset-stand.sh. Grep `hook|settings` finds no registration. Not checked: the source project's own tracked .claude files, which the clone (clone_sources, git clone) would carry; the project card and project.yaml were not in this tree.

QUESTION B (self-check)
1. Form: each page's How checked section holds the common open line, bullets (`- `), then the close line. Quote, exploration.md::How checked:
"Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:" / "- Is each look a row made when it was made, not written up afterwards?" / "- Is every place you opened answered, and does a look that found nothing say what was tried?" / "- Did you say whether it starts, whether the feature is there, whether it is grossly broken, and what is visible that nobody asked about?" / "A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked."
   Open and close strings: craft-pages.yaml::common.self_check_open and self_check_close. The generated block after the close line (HowCheckedHead plus common and page critic_criteria) is written by pages_check, not by hand.
2. Rules enforced (selfcheck.go::selfCheckBounds, selfCheckEnd, renderSection; pages_check.go::validatePages, checkFile, validateRenderInput):
- open and close each appear exactly once as whole lines; close after open ("missing or out-of-order self-check lines", "duplicate self-check opening/closing").
- at least one line matching `^[-*] +` between them ("self-check has no bullet").
- one "How checked" heading, exactly once.
- after close: only blank lines and "- " lines until the next heading; the generated block must match or "generated How checked is stale; run factory pages_check --write-how-checked".
- internalReference regex over the whole page source (ids such as refs:A, slices:A, W-, D-, L-, FR-, C<n>-<n>, CLAUDE.md, forge/, X1-X7, D1-4, W1, and the doors pattern); a match fails the page.
- common lines non-empty and single-line.
NOT enforced anywhere: question form (no "?" test in pages_check or context; the "?" hits are regex syntax and tests), item count (one bullet minimum only), size (no byte cap), wording (beyond the internalReference match).
3. Readers: (a) pages_check selfcheck.go::SelfCheckQuestions, the one reader: bullets between the markers, marker stripped. (b) tools/context/context.go::selfCheckBlock (line 226) prints common.self_check_entry (context.go line 114 and 227) and one line per page, "id: q1 | q2 ...", or "self-check unavailable -- <why>"; it never refuses. (c) critics: assignments.yaml lines 48, 53, 58 say to answer each "How checked criterion" of the page; craft-pages.yaml::common.critic_criteria line 19 says each self-check line is a criterion for the plan critic or the tests critic. (d) gates: none (see the How checked grep). (e) tests: selfcheck_test.go (TestRegenerateSelfCheck), pages_check_test.go (TestSelfCheckQuestions, line 382), context_test.go (TestFreeSelfCheckBlock line 87, TestSelfCheckUnavailableAndRequired line 106).
4. Table (items = bullets between the markers; "question" = bullets whose whole text is a question; bytes = estimate, not verified, eyeball character count, ±15%):

| page id | file | items | question form | bytes (est.) |
| api-and-contract | craft/api-and-contract.md | 4 | 3 | ~830 |
| automate | craft/automate.md | 4 | 4 | ~660 |
| bug | craft/bug.md | 4 | 4 | ~845 |
| check-selection | craft/check-selection.md | 2 | 0 | ~780 |
| deep-look | craft/deep-look.md | 3 | 3 | ~610 |
| exploration | craft/exploration.md | 3 | 3 | ~590 |
| impact-analysis | craft/impact-analysis.md | 3 | 1 | ~555 |
| levels | craft/levels.md | 4 | 4 | ~595 |
| manual-pass | craft/manual-pass.md | 4 | 4 | ~665 |
| questions-to-person | craft/questions-to-person.md | 4 | 4 | ~615 |
| red-analysis | craft/red-analysis.md | 4 | 4 | ~690 |
| regression | craft/regression.md | 3 | 3 | ~690 |
| report | craft/report.md | 4 | 4 | ~745 |
| requirements | craft/requirements.md | 4 | 3 | ~800 |
| stand | craft/stand.md | 4 | 4 | ~890 |
| test-case | craft/test-case.md | 2 | 0 | ~440 |
| test-code | craft/test-code.md | 4 | 4 | ~755 |
| test-data | craft/test-data.md | 4 | 4 | ~815 |
| test-design | craft/test-design.md | 4 | 4 | ~615 |
| test-doubles | craft/test-doubles.md | 4 | 3 | ~710 |
Totals: 20 pages, 72 items, 63 in question form.

5. Action-form items (not questions): test-case (both items: "Ask each question under Self-check before you finish, above." and "Read each case as someone who has only the case: ..."), check-selection (first item is "Ask each question under Self-check ..." plus a question; second is "Enough for a check: ... Weak: ..."), impact-analysis (first item "Ask each question under Self-check before you finish, above."; second "Enough evidence for a place: ... Weak: ..."), and one descriptor item each in api-and-contract ("Weak: ..."), requirements ("Enough: ... Weak: ...") and test-doubles ("Change one answer of the double: ..."). So yes: test-case and check-selection have no pure question items; impact-analysis has one.

NOT DONE
- Byte counts: no byte tool in this role; figures are estimates. Environment check is outside this role's tools -- a tier with Bash is needed (wc -c, ls).
- Live hook behaviour, whether any host runs a hook: outside this role's tools; the answers are what the files say.
- Full read of install/swap.go, tools/local/store.go, cmd/factory, and the source project's .claude folder; the factory binary was checked by string grep only.
- Full reads of the 20 pages beyond their self-check windows (craft-body content not read).
