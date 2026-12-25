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

## State (for the next context)

Tasks of this session: t-11017WZE critic, L-643CWD reading; t-11018WZE designer, the ao3 launcher spec; t-11019WZE designer, the scorer cell spec; t-11020WZE builder, the D-4 files (worktree /home/user/wt/t-11020WZE); t-11021WZE builder, prompt templates test and history check (worktree /home/user/wt/t-11021WZE); t-11022WZE designer, the usage note (returned).

Pull requests planned: A, `measure/tools/arm.py` and its tests and the ao3 card (landed by the Architect after the exam ends); B, the D-4 files, the prompt tests, the history check, `score.py` (no arm.py, no seeded.py); C, this branch: work list, journal, specs, reviews, this file, the retro.

Environment of the cloud container: `python` is a wrapper to a 3.12 venv (/opt/fv) with forge/ci-requirements.txt; `python -B forge/tools/ci.py --local --head HEAD` runs the local jobs in about 15 s; builder worktrees under /home/user/wt; dispatch headers under the session scratchpad `hdr/`.
