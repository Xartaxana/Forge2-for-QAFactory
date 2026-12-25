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

## State (for the next context)

Tasks of this session: t-11017WZE critic, L-643CWD reading; t-11018WZE designer, the ao3 launcher spec; t-11019WZE designer, the scorer cell spec; t-11020WZE builder, the D-4 files (worktree /home/user/wt/t-11020WZE); t-11021WZE builder, prompt templates test and history check (worktree /home/user/wt/t-11021WZE); t-11022WZE designer, the usage note (returned).

Pull requests planned: A, `measure/tools/arm.py` and its tests and the ao3 card (landed by the Architect after the exam ends); B, the D-4 files, the prompt tests, the history check, `score.py` (no arm.py, no seeded.py); C, this branch: work list, journal, specs, reviews, this file, the retro.

Environment of the cloud container: `python` is a wrapper to a 3.12 venv (/opt/fv) with forge/ci-requirements.txt; `python -B forge/tools/ci.py --local --head HEAD` runs the local jobs in about 15 s; builder worktrees under /home/user/wt; dispatch headers under the session scratchpad `hdr/`.
