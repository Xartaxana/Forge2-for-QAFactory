# Code holders of the old forge outside the inventory of 26.11.2026 (scout t-9175, 01.12.2026)

The scout's final message, verbatim (L-94, W-283). Model output: each line is a claim with its trail, not a verdict. The old forge is the frozen C:/QAFactory/forge-repo; file names below are under its tools/ folder.

DIGEST t-9175 (scout, read only). Read: docstrings, exit-code lines, import and wiring greps. Method and counts as in the dispatch.

COUNTS
- Non-test .py in C:/QAFactory/forge-repo/tools/*.py: 90. Among the 42: 35. New holders: 28. No holders: 27. 35+28+27=90.
- .githooks: 5 files (pre-commit, commit-msg, pre-merge-commit, post-merge, pre-push), all among the 42, so none are new.
- The 42 include test_quarantine.py and test_volume.py. Both are named test_*, so they are outside the 90. CI also runs tools/test_workflows.py and tools/test_redundancy.py (nightly.yml, forge-check.yml, quarantine-watch.yml). Those two are test_-named, so I did not classify them, and they are not among the 42. They are listed here only so the holder set is not read as complete.
- `.githooks/pre-push` calls cutover_export.py. Glob `**/cutover_export.py` over forge-repo found nothing, so the file is absent from the frozen tree.

NEW HOLDERS (file::check | kind | rule | wiring)
dispatch_manifest.py::_dod_run_check (R1) | refuse | A builder DoD command with `--witness-for` is refused: it prints a run list and is not a run. | PreToolUse Task/Agent, dispatch_gate.decide_full -> check_cut (exit 2). Also dispatch_new and wave.
dispatch_manifest.py::_dod_run_check (R2, the known miss) | refuse | A builder DoD that runs a canon-only test file whole, selftest.py with no --lang/--limits, or the package scripts/tests dir whole is refused ("the canon judges them, a builder never runs them locally"). | same
dispatch_manifest.py::_dod_run_check (R3) | refuse | A builder DoD naming more than MAX_DOD_TEST_FILES=3 distinct test_*.py files is refused. A `manifest-skip: dod-run -- <reason>` line passes with a note. | same
dispatch_manifest.py::check_cut | refuse | A builder or writing dispatch missing an item (ITEMS from KEY_GROUPS: no line, empty, no owned absolute path, no command in backticks in the DoD) is refused. | same
dispatch_manifest.py::feature_refusal | refuse | A dispatch with a `task:` header and no well-formed `feature:` header, or a `manifest-skip: feature`, is refused (FG7-73). | same
dispatch_manifest.py::check_cut (+4 more) | refuse | Malformed manifest-skip lines; siblings and designer line forms; the `test:` line form over DESIGNER_THRESHOLD=3; handoff folder. | same
dispatch_new.py::main | refuse | The dispatch header generator refuses (exit 2) whatever the launch hook would refuse, a task/node/feature id that does not read back, and any argument with a newline or backtick. It issues the id from the counter (--task new). | by hand (named in CLAUDE.md, COORDINATOR.md, idea-goal SKILL); dispatch step
owns_gate.py::run_after_gate | warn | WARN-only: a new writing dispatch's owns paths overlapping the owns of live dispatches are reported. It writes logs/owns_registry.jsonl. | PreToolUse Task/Agent, inside the dispatch_gate.main process (no own settings.json entry)
owns_verify.py::main | refuse | Post-batch check: any touched path (paths, paths-file, git diff plus untracked) outside the declared owns prints OUT-OF-OWNS. Exit 2 on a call error. | called by hand (acceptance step)
journal_write.py::write_event | refuse | The one journal writer: the journal_validator verdict is taken inside the lock and a violation writes nothing (exit 2). A batch accept checks its whole argv first. | called by hand (CLI), by hooks as a library and by dispatch_new for ids
journal_write.py::reserve_ids | refuse | A typed new-task id that another session reserved is refused (FG7-71). | same
wave.py::merge (leftover) | refuse | Merge is refused (exit 2) when the branch's own worktree holds a real leftover; doors are commit or --leftover-ok "<reason>". | called by hand (builder.md, COORDINATOR.md)
wave.py::merge (tests-over) | refuse | A branch whose added test lines exceed its product lines is refused before any push unless `--tests-over "<reason>"` is given (test_volume classifier). | same
wave.py::merge (sha pin) | refuse | A tip other than the pinned --sha is refused before any push. Also a branch known nowhere, a merge conflict and a malformed --piles-skip. | same
wave.py::merge (+2 more) | refuse/report | A non-fast-forward push is redone up to 3 times; the last forge-check state is printed (information only). | same
registry_preflight.py::RULES | report | Advice only: which registry checks a changed path can break (census row, keep row, pyflakes). Exit 1 on red, 2 on cannot judge. It never stops a merge. | called by dispatch_new and wave.py; by hand
crap_ratchet.py::complexity_offenders | refuse | A new function, or a known one that grew, above 30 (CRAP or complexity) is red (exit 1). Exit 3 means the coverage part was not judged. | CI forge-check.yml step `crap ratchet (branch)` and nightly.yml
crap_report.py::main | refuse | crapper is the only counter, with no fallback. Where crapper does not load it exits 3. A coverage file whose bytes differ from its hash is refused. | CI forge-check.yml and nightly.yml (before crap_ratchet)
install_parity.py::main | refuse | A host tree that lacks a rule or clause anchor of the shipped policy gives exit 1 (MISSING/UNKNOWN). Door: `parity-skip: <unit> -- <reason>` in the commit message. | CI forge-check.yml ("install parity" steps, PR and push); PATCH_PROTOCOL.md
canon_clock.py::main | refuse | The batch canon pipeline over 3600 s wall time gives exit 1. An unreadable start gives exit 2. Door: `canon-over-hour: <reason>` in the head commit message. | CI canon.yml (job runs last; the old .gitlab-ci.yml `canon-clock` job)
critic_snapshot.py::main | report | On every critic dispatch it records a hash of the working tree to .claude/critic_snapshot.json. It never blocks; the acceptor compares it later. | PreToolUse Task/Agent, called from dispatch_gate
tier_echo.py::main | report | Prints the actual model(s) a finished subagent ran on, measured from its transcript, so a tier requirement is cross-checked. It never blocks. | SubagentStop, imported by journal_echo (no own settings.json entry found)
hook_liveness_probe.py::main | refuse | Feeds each of the 13 registered hook gates a triggering payload in a temp tree. Exit 1 if a trail is missing or the settings composition drifts. | called by hand (WEEKLY_CALIBRATION_PROTOCOL.md check)
pi_run_guard.py::main | refuse | Stamps PASS/REJECTED/INCONCLUSIVE on a non-Claude worker's run: zero real tool calls plus a fabricated Trail means REJECTED. | called by hand (WEEKLY_CALIBRATION_PROTOCOL.md)
preflight_quota.py::main | report | Measured GO/NO-GO for a quota-bound run, from the ledger plus an optional provider probe (a probe 429 prints a reconciliation line). | called by hand (WEEKLY_CALIBRATION_PROTOCOL.md)
calibration_counts.py::main | report | Weekly counts of field completeness, duplicate task ids and rejected/escalated pairing. It prints candidates, not verdicts, and exits 0. | called by hand (COORDINATOR.md, WEEKLY_CALIBRATION_PROTOCOL.md)
r3_integration_check.py::main | report | Lists commits over 100 changed lines with no critic trail in the journal ts window (a heuristic). Always exit 0. | called by hand (session-handoff SKILL)
warn_density.py::main | report | Measures hook WARN-layer firings per layer, structurally from hook_success records in transcripts, not mentions. | called by hand (WEEKLY_CALIBRATION_PROTOCOL.md)
fix_round_count.py::main | report | Prints the COORDINATOR.md rule-12 fix-round border counts from a reviewed sha. Exit 1 when any is above 0, 2 on a call error. | called by hand (COORDINATOR.md rule 12)
collect_intake.py::main | refuse | A `qa-collect-*.zip` is untrusted: no archive string becomes a path, there are size caps, and the inbox must lie outside git. Exit 1 is a refusal, exit 3 means the Lead is needed. | called by hand (COLLECT skill intake; no settings or CI entry)
story_capture.py::capture | refuse | A captured story is checked against story-scrub-rules.json. Every refusal exits 1 and names the file and its line, the rule id and the door. | called by hand (docs/TESTING.md)
source_split.py::main | refuse | The mover refuses (exit 2, nothing written) on R1-R6, among them a name with no map row, a free name of a higher home and a same-rank import cycle. | called by hand (driver-split task)
judge_accept.py::main | refuse | Leaf acceptance only by judge. Exit 0 accept, 1 reject, 2 error, never a silent accept. | called by hand (judge agent, leaf routing)
ci_read_common.py::run | refuse | Shared by ci_read: refusal classes, and a bad argument refused before the token is read; output is sanitized. | called through ci_read.py (CI helper, by hand)
permission_audit.py::main | report | Reconstructs which commands likely needed a manual permission prompt. It warns about an allowlist that masks arbitrary execution (`Bash(python *)`). | called by hand (permission-audit SKILL, WEEKLY_CALIBRATION_PROTOCOL.md)
judge_calib_sanitize.py::main | report | Builds the judge probe input with the key (recorded verdict and rationale) removed, so the judge cannot see it. | called by hand (WEEKLY_CALIBRATION_PROTOCOL.md; COORDINATOR rule 13)
digest_form.py::flags | report | Reads scout digest form v1 and flags a claim with no trail, a negative with no control, and an unbacked trail. It changes nothing. | called by handback_extract and hop_metrics (by hand)

NO HOLDERS (27; docstring and exit codes read)
owns_readers.py ("decides nothing, never a refusal"), journal_lock.py (machine lock), piles_split.py (one-shot layout), handback_extract.py (copies the hand-back to a file), dev_config.py (config reader), no_reaper_wrap.py (test wrapper), session_proc.py (process finder), under_test.py (test module loader), streams.py (utf8 stdio), transcripts.py (transcript reader), tier_ladder.py (ladder data leaf), token_usage_stats.py (xlsx statistics), md_regions.py and md_table.py (scanners), piles_testkit.py and conftest.py (test kits), ascii_line.py, gitcmd.py, usage_report.py, hop_metrics.py ("never gates"), savings_report.py, session_retro.py, dup_report.py ("a report, not a gate"), backlog_tree.py (read-only view), exam_runner.py ("no verdicts"), judge_client.py (HTTP client), controller-blocks-gen.py (generator of the package controller's blocks doc; read docstring and one `return 1` only).

Judgement calls of mine (not facts): I counted report-only tools tied to a named rule (calibration, fix-round border, integration review, tier echo) as holders of kind `report`. Tools that only measure (usage_report, hop_metrics, savings_report, session_retro, dup_report, token_usage_stats) I counted as no holders. Reclassifying either group changes the 28 and 27.

TRAIL
- Glob tools/*.py: 100 shown of 218, truncated. Narrowed with `[!t]*.py`: 86. `te[!s]*.py`: 0. `tes[!t]*.py`: 0. `test[!_]*.py`: 0. Grep with `t[!e]*.py`: 4 (transcripts, tier_ladder, tier_echo, token_usage_stats). 86+4=90. The Grep over `[!t]*.py` timed out at 42 files; the Glob list is the basis.
- Glob .githooks/*: 5. Grep `[a-z_-]+\.py` in .githooks: 22 hits. Grep `tools/[a-z_-]+\.py` in .claude/settings.json: 35 hits, all among the 42. Grep in .github/workflows: 55 hits.
- Positive control: the settings.json grep form returned hits. A second settings.json grep for the new names (dispatch_manifest, owns_gate, ...) returned no matches, so none of the new holders has its own settings entry. They run inside dispatch_gate or are called by hand or CI.
- Grep count of refusal/exit patterns over `[!t]*.py`: 76 files. Grep for names in CLAUDE.md, COORDINATOR.md, PROCESS/*.md, docs/TESTING.md, .claude/agents and skills: 37 hits in 11 files. A first grep over `.claude` also matched about 413 files in .claude/worktrees; I discarded it.
- Read (docstring and exit-code lines of each): dispatch_manifest, dispatch_new, crap_ratchet, crap_report, install_parity, canon_clock, owns_gate, owns_verify, wave, registry_preflight, journal_write, pi_run_guard, preflight_quota, hook_liveness_probe, session_retro, story_capture, collect_intake, source_split, fix_round_count, warn_density, r3_integration_check, critic_snapshot, owns_readers, journal_lock, piles_split, digest_form, handback_extract, dev_config, no_reaper_wrap, permission_audit, session_proc, under_test, streams, calibration_counts, transcripts, tier_ladder, tier_echo, token_usage_stats, hop_metrics, savings_report, usage_report, exam_runner, judge_accept, judge_client, judge_calib_sanitize, dup_report, backlog_tree, md_regions, md_table, piles_testkit, ascii_line, gitcmd, ci_read_common, controller-blocks-gen, conftest.

NOT DONE
- I did not read the bodies of the 42 (not re-read, per the task).
- I did not read whole bodies of the new holders. I used docstrings and exit-code lines only, so refusals beyond those are counted as `+ n more` or not listed.
- I did not check the live environment (no Bash).
- I did not classify test_workflows.py, test_redundancy.py or other test_*.py files, because the dispatch excludes them.
- I did not check tools/*.sh or other non-.py scripts.

Lead's note on the copy: the line ranges the scout listed beside the files it read were dropped, the words `file:line` in the story_capture row were written out, and a regex anchor in two trail lines was dropped (a document is referred to by its key, never by a line number; a backslash anchor adds nothing); nothing else differs from the message.
