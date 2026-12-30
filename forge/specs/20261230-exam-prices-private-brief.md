# Brief: prices and token counts leave the public repository (row F33; W-996EIN, W-997EIN, W-931ZSB)

Память: W-931ZSB (29.12.2026: no sum of her usage in a public file, the history stays), W-996EIN (30.12.2026, exam prices: «Нет, убрать»), W-997EIN (30.12.2026, the factory's own measuring runs: «да, тоже убрать»); L-730SKE, L-739ZSB (the road to the private repository). No other record rules this.

## The goal and its measure
No tracked file holds an amount of money, a token count or a limit reading of a run that was really made. Measure: one search command with a positive control of the same form gives 0 real hits; every reader of a price still answers; the full rows stand in the private repository before a single tracked byte is cut.

## The task
A plan first, not code: one draft the Architect reads and a critic judges. Row F33 of forge/specs/20261230-retro-sweep-decisions.md (`git show main:`) holds the statement; its points (1) to (3) are the parts, (4) is not yours. W-997EIN widens it: the story runs and every other folder of `measure/runs` go by the same road and the same script. Split into nodes a builder can take, at most two writing at a time.

## Facts, measured by the Lead (origin/main 09f253575 and later)
- `git grep -l -E '"(price|costUSD|total_cost_usd)"' origin/main -- measure`: 278 files; by folder and kind the largest: `measure/runs/forge-roles/**` jsonl; the story runs hold `cost.txt`, `outcome-*/*.txt`, `repeats/*.out`; `measure/runs/phase4/free-path` json; 8 test files, 4 tools. A price also stands in prose: `git grep -l USD` over `measure`, the reports and the project's page: 214 files (row F33).
- A run row of `runs.jsonl` holds `tokens` (a map by model), `harness_cost`, `currency`, `rate_rows`, `price`, `agree`, `wall_s`, `fingerprint`. `seeded.py` writes it through `arm.drop_money(r, keep=arm.MONEY_KEEP)`: a filter of money fields exists already, look at it first.
- The road: `forge/tools/spend_share.py`, class `Shared`: "A second use names its own branch, folder and `check_held`"; `forge/tools/talk_share.py` is that second use. With no setting on the computer nothing is sent; a public repository is refused.
- Names that code or a page reads for a price: `arm.py`, `price.py`, `seeded.py` (`score`, `live`, `due`), `collect_rank.py`, `measure/mybooks/seeded/stage_cost.py`, `measure/seeded/EXAMS.md`, the runbooks, the tests of `measure/tests`; list the rest yourself.
- Nodes in flight on the same files: F31 changes `arm.py::run_cmd`, `seeded.py::load_arms`, EXAMS.md 10.5; it lands first.

## Edges the draft must decide
- The order: sent and read back from the private repository first, cut second; a send that fails leaves the tracked rows whole and says so; a second run of the script changes nothing.
- A host with no setting, a cloud host whose repository was not opened, no network at the end of an exam: the exam's result is never lost and never written with prices into a tracked file; what the person is told.
- The exam's own reuse, `--resume` and `score` over rows with no price; the fingerprint and `agree` (it compares a price with the harness's own figure) must say the same as before.
- A ratio is a share only when it does not give the sum back: a ratio beside a known public price list and a token count would. What exactly stays: ratios, counts of runs and requests, times; is a token count per run ever left?
- Raw harness output kept in tracked files (`raw`, `*.out`, transcripts): fields of usage inside it.
- Test fixtures with made-up numbers and `measure/rates.yaml` stay; how the script tells them from real ones: a named list, never a guess.
- Prose amounts in result pages: which are cut by the script, which by hand, and how a page stays readable (what stands in place of the number).
- Pages of `forge/specs`, `forge/archive`, `logs/retro`, `forge/docs`: do real sums stand there too? Count them and say what is in the task.
- A detector that keeps it so: the cheapest place, by COORDINATOR.md, Cost of a mechanism.
- What a reader without the private repository (another person, CI, a cloud host) sees where a price stood.

## Not wanted
No rewriting of history. No address of the private repository, no value of the setting file, in any file. No real sum quoted in the draft: name files and counts only. No new store beside the private repository. No raise of a ceiling. No exam and no `claude` launch.

## Done means
One draft, forge/specs/20261230-exam-prices-private-spec.md: nodes with owns, order, exact fields kept and cut, the script's contract, each reader with what it reads after, tests, DoD, estimate; forks as questions with a recommendation.
