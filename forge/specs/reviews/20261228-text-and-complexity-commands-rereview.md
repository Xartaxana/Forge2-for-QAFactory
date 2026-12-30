# Re-review: the fixes F1 to F3 of the build review (t-11307CWD)

Judged: only commit 204f13379 on w/t-11299CWD, against findings 1 to 3 of `20261228-text-and-complexity-commands-build-review.md` (part A, t-11304CWD) and F20, F21 of the amended spec.

## Verdict lines

- F1 (the critic's time for a probe): closed -- `git show 204f13379 -- .claude/agents/critic.md`; the numbers are walked below
- F2 (the blocker line): closed -- `journal.BLOCKER.search(<note>)` over 32 notes and all live returns, below
- F3 (a row sees the control's zero limit): closed -- `mutate_once.py --target forge/tools/go_checks.py --old "write_budgets(folder, rows), SEEDED" --new "budgets, SEEDED" --test forge/tests/test_go_checks.py::test_checks` -> `assert 15 == 0`, 4 failed, `outcome: killed`; the same mutant survived before

## Findings, numbered

None.

replacement texts: none

## F1, the edges

- Runner's times: `TEST_LIMIT_S + 30` = 330 s for each run. A control of at most 4 minutes plus a mutant cut at its limit: 240 + 330 = 570 s, under 600. A longer control: up to 660 s, sent to the background.
- Host's largest foreground time: 600000 ms by the Bash tool's own description ("max 600000 for a foreground command"). The rule asks for exactly that.
- A background run is not cut by the timeout given with it. Measured: a 20 s script started in the background with timeout 5000 ran to its end, exit code 0. So `600000 ms, in the background` does not cut a 660 s run.
- A critic that waits: this worker got the notice of the end while it was at work. Another act of the critic during the run is safe for the tree: the runner refuses a tree that is dirty at its start or changed during the control (`review_paths`, `probe`, by reading).
- The critic knows the control's time before the choice: the next line of the rule asks for a green run of the same file first.
- The runner does stop by itself. In a scratch repository, limit shortened to 6 s, a mutant that loops inside the test ended at 7.4 s, one that loops in a child process with captured output at 8.5 s; both `outcome: invalid`, `git status --porcelain` empty after each. The Go road was run so in the first review and is unchanged.
- Codex: `.codex/agents/critic.toml` sends the role to the body of `.claude/agents/critic.md`; there is no second text to change. How a Codex tool waits was not measured.
- Size: `wc -c CLAUDE.md .claude/agents/*.md` gives 49,979 of 50,000.

## F2, the notes

- Line: `unfit, 2 blockers`, `unfit, 7 blockers`, `verdict: Blocker`. No line: `non-blocker`, `non-blockers`, `blocker: none`, `blockers: 0; 3 fixes`, `no blocker`, `0 blockers`, `blocking`.
- A denial and a real count in one note give the line: `no blocker in part A; part B: 2 blockers`, `blocker: none in A, blocker in B`, `F1 non-blocker, F2 blocker`, `0 blockers left of 3 blockers`.
- Denials in other words still give it (`without blockers`, `blockers 0`, `blockers: none (2 fixes)`). In the live journals, 2091 returns of every role, 434 match; a search of those for such denials finds one, t-9667 `all blockers fixed`, known to the first review. The line refuses nothing, so an extra one is the safe side.

## Seam and class notes (standing questions)

- Fit to the spec (Q1), silent points (Q2): fit -- F20 names the reader and its number; F21's words match the pattern. `blocker: 0 tests for F1` prints the line, as the first review intended.
- Seams (Q3), hygiene (Q8): fit -- four files, the lines of the three fixes only; no package file.
- class completeness: fit -- sibling: other places that tell a role how long to wait for a probe. `git grep -nIE "300000 ms|600000|control plus mutant|killed from outside|(timeout|minutes).{0,80}\b(probe|mutant)"` outside archive, logs, measure, factory and docs: of the texts a role works by, only `critic.md` speaks of the runner's time (it is also the positive control); the other hits are cache lifetimes, the factory's host probe, a run's waiting ceiling, and past reviews and the decision table, which order nothing. The row of `mutate_once.py` in `forge/mechanisms.json` names no number.
- Tests (Q5): fit -- probe killed; the two journal rows replace two rows and keep `10 blocker` and `0 blocker` in the plural; no new row.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `300000`, `600000`, `background` over the roles, the rules, the hooks and forge/tools.
- CODE QUALITY (Q7): none found: one pattern and one assertion read.
- Ratchets (Q9): fit -- none raised.
- Architecture (Q10): fit -- no AR-n touched. VARIETY: fit -- nothing is refused.
- Role judgment in code (Q11), One road (Q12): fit -- no judgment moved, no project or language named. Factory node: not applicable.
- otherwise: fit -- control over 4 minutes -> background; a mutant whose child never ends -> cut by the runner; a denial the pattern does not know -> an extra line, no work lost.
- Commit's `axis 1: covered`: agrees with the diff.

## Trail

- Read: the first review whole; the commit whole; `mutate_once.py` whole; spec section 5 (lines of F20, F21); `.codex/agents/*.toml` (by search).
- Control in t-11299CWD: `test_go_checks.py`, `test_mutate_once.py`: 95 passed; `test_journal_dispatch.py -k blocker`: 5 passed.
- Probe: one run, killed; `git status --porcelain` empty after it, head 204f13379.
- Not run: ratchets and `go_checks.py staticcheck` (the Lead's witness). The CI run of the branch was not looked up.

fit
