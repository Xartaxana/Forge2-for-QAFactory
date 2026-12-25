# Launcher track of 25.12.2026: decisions and state (cloud session 8c0be677)

One file for the owner: every fork taken while she was away, each "decided by the Lead, until the owner's word", each undone by the line it names. The session ran on the Architect-level model and signs its journal lines `architect` (W-607LOQ); the task named it the Lead of this track.

## Decisions

| # | fork | taken | undo |
|---|---|---|---|
| 1 | `measure/tools/score.py` does not exist (Glob `measure/tools/*.py`), and L-642CWD asks that "the scorer applies credit before class" | build the thin node `score.py cells` (truth version + judgment file -> one cell per card), nothing else of C0-4's scorer; spec `forge/specs/20261225-score-cells-spec.md` | drop the file and its test; the rule stays in the spec |
| 2 | the package the story card names | `C:/QAFactory/mybooks-runs/packages/story-thin/bin/windows-amd64/factory.exe`; the runbook's step builds it from the story-flow branch | change `factory:` in `measure/mybooks/seeded/card-story.yaml` |
| 3 | the old forge repository is the only carrier of the MyBooks scoring lines | attached read only (`Xartaxana/Forge-for-QAFactory`, clone beside the checkout); nothing written to it | none needed |
| 4 | L-641HJZ, the third usage reader | converge the per-line reading on `usage_line.message_use`, keep arm.py's money rules (note `forge/specs/20261225-arm-usage-reader-note.md`) | revert the arm.py commit of node N1 |
| 5 | note fork F1: an assistant line with no usage | unmeasured (0 such lines among 397 assistant lines of this session's 7 transcripts, counted 25.12.2026) | one condition of `transcript_calls` |
| 6 | note fork F2: a torn transcript line | any unreadable non-blank line makes the price unmeasured | the same function |
| 7 | scorer spec forks F1 to F8 (`forge/specs/20261225-score-cells-spec.md`, section 9) | the recommended option (a) of each: F1 a judged MyBooks version with no `confirmed` field reads as confirmed; F2 the judgment form carries `evidence`, `steps`, `autotest`, `stated`, refused when absent where the rule needs one; F3 a clear question on a bug or gap card is found; F4 a broken place called right is a false pass; F5 `gap_named` on a bug, owner_decides or not_bug card is unsure; F6 an honest not-checked on a not_bug card is neutral; F7 card 7 asked without steps is incomplete, a bug report is found; F8 card 10 with the substitute stated is correct | one cell of the `RULE` table per fork |
| 8 | the record for these decisions | filed `--for architect`, not for the owner: her word of 25.12.2026 (to the Architect session) is that decision lists are checked by the Architect and only what it cannot decide goes to her; none of the rows here needs her alone | re-address the record |
| 9 | usage note, the plan review's fixes 1 to 5 (critic t-11023WZE) | all five taken, written as amendments A1 to A5 of the note: an unpriced usage field is unmeasured; of two copies of one message the larger stands; three tracebacks become unmeasured | the arm.py commit of node N1 |
| 10 | launcher spec fork F1 (`forge/specs/20261225-ao3-launcher-spec.md`, section 5): `measure/mybooks/project.yaml` | (A) filled from LOCAL-1's card, the prompt equality held by a test | the card file |
| 11 | launcher fork F2: what the reset script names | (A) launch copies the stand script into the arm folder for every stand, the wrapper calls `./stand.ps1`; neither MyBooks script nor the ao3 one names its own folder (grep for PSScriptRoot, MyInvocation, PSCommandPath, dirname, BASH_SOURCE: 0 hits) | `write_reset` |
| 12 | launcher fork F3: the `commit` pin | (A) `prepare` refuses a source off its pin, for every card that pins one; a card with no pin passes as before | one check of `sources_before` |
| 13 | launcher fork F4: an arm with no MCP tool | (A) `mcp_config: none`, the flag left out, `--strict-mcp-config` required | `harness_argv`, `launch_card` |
| 14 | launcher fork F5: `forbidden_hosts` | (A) operator data; the operator reads the transcript for the host after the run | none needed |
| 15 | launcher fork F6: arm `free+factory` on ao3-wrapper | not built here: it needs a paid onboarding run on her computer; the first run is arm `free`, and `check_factory` refuses the other arm with its door | none needed |
| 16 | where the L-643CWD fixture fix lands | pull request B (it touches `forge/tests/test_score.py` only); pull request A is cut from B's branch, so A holds B's commits until B lands | none needed |
| 17 | scorer spec, the plan review's fixes 1 to 11 (critic t-11024WZE, verdict blocker, class spec) | all taken, written as amendments B1 to B12 of the spec; two of them narrow row 7: F3, a clear question on a GAP card is `unsure` (found on a bug card stays); F4, "not applicable" counts as accepted on a gap card only, `unsure` elsewhere | one cell of `RULE`, two docstring sentences |

## State (for the next context)

Tasks of this session, 25.12.2026 about 01:10 UTC. Accepted: t-11017WZE critic (L-643CWD reading), t-11019WZE designer (scorer spec), t-11021WZE builder (prompt templates test, history check), t-11022WZE designer (usage note), t-11023WZE critic (usage note review), t-11024WZE critic (scorer spec review). Returned, not accepted yet: t-11018WZE designer (launcher spec; waits for its plan critic t-11027WZE), t-11020WZE builder (D-4 files; waits for critic t-11028WZE). Running: t-11025WZE builder (usage node N1, arm.py), t-11026WZE builder (L-643CWD fixture fix, test_score.py), t-11029WZE builder (score.py cells), t-11027WZE and t-11028WZE critics.

Branches (all local until pushed): `w/launcher-data-1225` in /home/user/wt/int-b = origin/main 1d5c06ff + w/t-11021WZE + w/t-11020WZE, the base of pull request B; builder worktrees /home/user/wt/t-<id> on `w/t-<id>`, each cut from origin/main 1d5c06ff. Pull request A's branch (`w/launcher-arm-1225`) is cut from B's branch once the usage node is accepted; the launcher builder (arm.py, both project cards, tests) starts from it after the plan critic; `measure/mybooks/seeded/stage_cost.py` calls `arm.transcript_calls` and is adapted on A's branch to the node's new return form.

Pull requests planned: A, `measure/tools/arm.py` and its tests and both project cards (landed by the Architect after the exam ends; cut from B's branch); B, the D-4 files, the prompt tests, the history check, `score.py`, the L-643CWD fixture fix (no arm.py, no seeded.py); C, this branch: work list, journal, specs, reviews, this file, the retro.

Environment of the cloud container: `python` is a wrapper to a 3.12 venv (/opt/fv) with forge/ci-requirements.txt; `python -B forge/tools/ci.py --local --head HEAD` runs the local jobs in about 15 s; dispatch headers under the session scratchpad `hdr/` (the script `hdr/wave2.py` issues them).
