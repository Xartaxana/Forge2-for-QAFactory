# The project's own rules for the coordinator

Read whole with forge/COORDINATOR.md.

## Measuring runs
- A measuring run or a pilot story between releases starts on a fresh package: before its first request `python -B forge/tools/factory_build.py package <its card's package folder>` is run in the run's tree (a non-zero exit: no run) and its digest line stands in the hand-back (C1-8).
- A measuring run does not stop for the owner: the operator answers from the ticket and the project's `measure/<project>/answers/` files (not built: C0-2, C0-3), takes the most conservative reading, marks it as its own answer, never passes it off as the owner's word, and gives the same answer to every later run.
- The factory is run in the target project (now the MyBooks stand), never in this repository, and only by this repository's `factory/`. A comparison run leaves no traces in the project.
- When a measuring run of the factory ends, its operator reads calibration rows K18 and K19 over the free records of all its projects and writes one line `K18: ...` and one line `K19: ...` into the run's `measure/runs/<date>-<run>/README.md`, made when absent, zeros included. (discipline; detector: the weekly reading of those rows)

## Cost of a mechanism and carry verdicts
- Carry-ledger verdicts: an inventory performer writes `carried`, `carried-differently`, `not-found`, and `dropped` only as a copy of a drop already in the spec (`decider: spec <key>`); the Lead opens every spec line such a row cites; a spec that states the opposite of the old thing is `not-found`, `note: opposite: <spec key>`, for the Architect; the Architect or the Lead writes `dropped` and `waits-owner`; her answer makes the verdict (`decider: owner W-<n>`). (tool: B15 `carry.py`; its CI row is `carry` in forge/project/ci-jobs.json)

## Package changes
- A diff in `factory/` passes `factory/RULES.md` by every heading it touches: an inapplicable heading is one line, an applicable rule one line of fact; the builder writes the pass in the report, the critic checks the answers and, by sampling, the negative claims. Edits to plans, specs and other forge documents pass without it.
- A builder task that writes into `factory/` carries `factory/RULES.md` whole in its `given`; a summary or index is a reminder for the coordinator, never a replacement of the rule text for whoever writes code; a critic task (diff or plan) touching `factory/` carries `factory/RULES.md` and the frame spec in its `given`; a designer task drafting a factory node carries `factory/RULES.md`, and a card or a dispatch writing `factory/` carries its `project differs:` and `free agent:` answers (factory/RULES.md, Universality across projects).
- A dispatch writing `factory/` code names the card's estimate of nonblank code lines (`estimate: <n>`: D-52HOU gives C4-1 1,600, C4-3 1,100, C3-1 900, C4-5 800; another card: the Lead's own, counted as designer.md says, or `none`); the lines written are the nonblank ones the branch adds in the files the `factory_code` row of `forge/project/budgets.json` counts, removed lines not subtracted (W-571PGG; command: ROLES.md); over 2x the estimate, before accept, a critic or the Lead audits for duplicates, unneeded tests and code, cut in a fix round, never a question to the owner (W-625LOQ); `factory_code` is measured, no ceiling (W-389). (discipline; detector: the builder's report line, lines written against `estimate:`)
- A factory CHANGELOG, once the factory keeps one, is kept as fragments, one file per change, so parallel writers never edit one file. (discipline; no detector)

## Release
- The old repository is frozen since 25.11.2026 and is not pushed any more.
- A release copy equals the package with deletions mirrored; the release fingerprint is checked last; no package update while a request's step runs (discipline; no detector; between steps a request continues on the new package, factory/RULES.md Universality across projects).
- Public repo: no sum of the owner's spend (tokens, money, limit readings) in a file, commit or PR; shares and request counts may (W-931ZSB; measure/: CI `run-sums`).
