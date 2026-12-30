# Plan review: exam prices leave the public repository (row F33), t-11748QAK

Under review: `forge/specs/20261230-exam-prices-private-spec.md`. Base for every count: origin/main a2a5fc959. No real figure is quoted here.

Plan as a whole: blocker -- the cut and its check call clean what still holds real sums (F2 to F5), `check` can never be green (F1), and a local test run would send to the private repository (F6)
failure_class: spec
N1 the script: blocker -- F1, F2, F3, F4, F7, F9, F10
M1 the measuring step: fit
N2 the exam: blocker -- F6; also F11, F12
N3 the records: blocker -- F5, F8
N4 the detector: fit_with_fixes -- F13, F14
N5 outside `measure`: fit -- fork A is rightly the owner's
Order of events (I1, I5, I6): fit -- see Seam notes

Method: `measure` of origin/main was exported to a scratch folder; section 4's `cut` was prototyped there as I read it and run over all files.

## Findings

**F1. `check` never exits 0.** Blocks the merge. State row "file is not UTF-8 ... named and left; exit 1". Outside KEEP 184 `*.png` and `measure/runs/forge-roles/main-codex-20261225/isolation_probe.log` are not UTF-8. N3's DoD and N4's green row are unreachable. Replace the row (section 4, States) by two:

> | a row is torn or has a double key | named and left; exit 1 |
> | file is not UTF-8 | read with `errors="replace"` for the search only: a hit is named and left, exit 1; no hit, clean. Never written |

**F2. The kinds table misses files a machine wrote.** Blocks. They fall under "named and left", that is by hand:
- `gateway.jsonl` and `gateway-final.jsonl`: 5 files, 7445 rows, 6594 with a `usage` per call. Section 10's "odd-named `jsonl` with usage fields: 2" does not reproduce.
- `row.json` in three memory folders: 41 files; `planonly.json` 2; `variantA*.json` 3.
- `peak_context` (33 of these `row.json`) is a token count that no rule names: once `usd` is cut the file reads clean. The same for `reset` in 5 `paused-*.json`.
- The other way: `unpriced`, `unpriced_arm` (both `summary.json`) are counts of runs, and `arm.MONEY` matches them.
- `main-20261225/summary.json` has CRLF line ends, which "indent, ASCII form and last line feed" would lose.

Replace the two table rows, and add the paragraph under the table:

> | rows | every `*.jsonl` | each line parsed, fields cut by section 1, written as `json.dumps` writes it today |
> | objects | every `*.json` | the same at every depth; the indent, the ASCII form, the line ends and the last line feed as found |
>
> The keys that go also include `peak_context` and `reset`. `unpriced` and `unpriced_arm` stay: they count runs. So `cut` walks the object itself with `arm.MONEY`; `arm.drop_money` has no exemption below the top level. A key with a number whose name holds `token`, `context`, `usage`, `percent` or `reset` and that section 1 does not name is a hit: named and left.

**F3. In text the cut leaves the sums beside the ones it takes, and `check` says clean.** Blocks. After the cut 137 lines on 49 pages hold `[private]` and a bare decimal next to it:
- `20261225-story-thin/checks.txt:10`: seven stage amounts stay, only the total goes; their sum is the total.
- `20261225-story-thin-2/README.md:51`: "from A and B to C and D USD", three of four stay.
- `EXAMS.md:97`: one unit serves a list of models; the rest stay.
- `20261225-traps-1/cost.txt`: `"in"`, `"out"`, `"cache_write_1h"` stay in 11 lines.
- `20261228-story-thin-4/cost.txt:1`: a byte order mark stands before the JSON row, so it is not parsed as a row.

Pages the cut does not touch at all, with real figures: `20261226-story-thin-3/result-ru.md:44` (the unit is a Russian word), `phase4/free-path/two-roads/result.md:16`, `20261227-story-walk-price/turns.txt`, `20261213-transcript-usage-read/notes.md:10`, `codex-probe-20261225/P11.txt:10`, `main-codex-sol-20261226/README.md:27` and `tokens.txt` (headings `input`, `output`). The independent command misses all of these too. Replace the paragraph "An amount in text":

> An amount in text: a number with `USD`, `EUR`, a dollar sign directly before its digits, or a form of `доллар`; a number (with k, M, thousand, million or the Russian forms) before `tokens` or `токен`; a number after a money or usage key, `"in"`, `"out"`, `"cache_read"`, `"cache_write"` and `"cache_write_1h"` included; a number after the words `input`, `output`, `cached`, `cache read` or `cache write` when it has four digits or more; a numeric cell of a Markdown column whose heading holds `USD`, `price`, `cost`, `tokens`, `input`, `output`, `cached` or `context`. A byte order mark, or a word before the opening brace, does not stop a line from being read as a JSON row; it is kept as found.
> On a line where anything was cut, every other number with two or more decimals is cut as well, unless `s`, `%`, `times`, `x` or `раз` follows it; a version, and a date with its year, are no numbers here. So a ratio on such a line is written with `times`, and a day with its year.
> For text `check` proves these forms only. The pages without a unit are read by hand (N3, step 3).

The second rule was run on the copies: 137 lines became 2, and a second pass changed nothing.

**F4. Limit readings in text and logs have no rule.** Blocks: section 1 orders them out. With readings: `limits.log` (3 folders), `void-1.limits.log`, `void-2.limits.log`, two `*.driver.log`; in text P3, P10, P11, P12 and `answers.md` of `codex-probe-20261225`, the README of three codex exams and of `20261226-cross-vendor-critic`. `*.log` is "every other kind", and no pattern makes these a hit. Replace the row `text` and add one sentence:

> | text | `*.md`, `*.txt`, `*.log`, `*.tsv` | a line that is one JSON object is cut as a row; else each amount becomes `[private]` |
>
> A limit reading in text: on a line that holds `weekly`, `five-hour`, `5-hour`, `5h`, `used_percent`, `used share` or `resets`, each number before `%`, each number after `used_percent` or `resets_at`, and each time after `reset`, `resets` or `reset at`.

**F5. A published ceiling gives the sum back.** Blocks N3. `20261228-story-thin-5/README.md:19` (a column heading) and `checks.txt:27` state row 9's bar in money. The bar is five times the free run, and the table keeps each run's multiple of the free run. Bar / 5 x multiple = every price in the table. The heading's number is not cut, and section 1 says ratios to the ceilings stay. Add to section 1's ratio paragraph:

> A ceiling or a budget in money that was computed from a run's price is itself such an amount and goes: the bar of row 9 (five times the free run), an exam's budget (runs times a measured price). A stop somebody set as a round figure stays. The bar is written as `five times the free run`.

**F6. The tests of `seeded.py` would send for real.** Blocks N2. `measure/tests/test_seeded.py:354` and `:423` call `seeded.main(["run", ...])`, which ends in `close`. `spend_counts.home()` is `~/.forge/spend`, and neither this file nor `measure/tests/conftest.py` sets another home. On the owner's computer, where the setting stands, step 3 of N2 pushes made-up rows into her private repository at each test run. Add to N2 `does`, first, and to N1's `test`:

> 0. No test sees the real home folder: `measure/tests/conftest.py` (added to N1's owns) gets an autouse fixture that points `HOME` and `USERPROFILE` at an empty temporary folder. N2 starts only after it stands; its witness: with the fixture, `spend_share.setting_file()` lies under the temporary folder.

**F7. Made-up and shop numbers are cut; one KEEP glob is too wide.** Blocks N1. Cut wrongly: `mybooks/answers/*.md`, the `answers/`, `questions.md` and `repeats*.md` of story-thin-5 and 6 (the shop's shipping threshold); two judge files that quote a task's numbers; the context window Claude Code assumes for an unknown model (4 files). 23 changed pages hold a dollar sign and no other unit: most are shop prices or shell arguments (`$1`, `utf8 $res`). Kept wrongly: `20261223-emergency-stop/walk_pages.out`, a cost page of a real run with its token totals; the claim "0 files" of section 2.1 came from a pattern without `Tokens |`. In `KEEP`, replace the row of the shop's prices and add three:

> - `measure/runs/*/repeats/**`, `measure/runs/**/*.ts`, `**/outcome-*/**`, `**/out/evidence/**`: the tested shop's own prices. `20261223-emergency-stop/walk_pages.out` is not among them: it is cut by hand.
> - `measure/mybooks/answers/**`, `measure/runs/*/answers/**`, `measure/runs/*/questions.md`, `measure/runs/*/repeats*.md`: the same shop's prices.
> - `measure/runs/forge-roles/**/judges/**`, `measure/runs/forge-roles/critic/20261126/set/**`: quotes of a task's made-up numbers.
> - lines with `context window`: a model's property, not a reading of a run.

I searched the kept text paths for `USD`, `EUR` and tokens: only the judge quotes.

**F8. N3's hand work is larger, and its list has a hole.** Blocks N3. My reading changes 133 text pages, not about 60. "Every page the script changed" leaves out the untouched pages of F3. Replace the start of N3 step 3:

> 3. by hand, with the private copy open: every page the script changed (133 by the critic's prototype), and every page `git grep -l -i -E 'price|cost|paid|cached|usage|цена|стоил|доллар' -- 'measure/**/*.md' 'measure/**/*.txt'` names outside `KEEP`, changed or not (about 197 in all at a2a5fc959; the hand-back gives the number read and the files corrected);

**F9. A row that was never measured is marked as cut.** Fix before N1. 1678 rows in 26 files hold `tokens` as `unmeasured: <why>` and no figure in any other field; the plan keeps that text for `price` only and adds `figures`. Replace the last table row of section 1 and the sentence after it:

> | `finding`: its text holds both sums, and its name escapes `arm.MONEY` | `price`, `tokens`, `harness_cost` when the value is a text `unmeasured: <why>` |
>
> A row from which a number was cut gains `"figures": "private"`; a row with none cut does not.

**F10. A cloud host with no private repository cannot hand over its report folder.** Fix before N1. `strip` exits 3 and cuts nothing, the check forbids the commit, the machine goes away. Marks and rows are safe (seeded.py cuts them); `summary.json`, logs and `result.md` are not. Add to the state row "cloud host, repository not attached":

> The report is then written without amounts from the start: the output of `summarise.py` and the driver logs stay under the copies root, `result.md` gives ratios, and only files `run_share.py check` calls clean are committed (EXAMS.md 10.5).

**F11. The cap answer is ambiguous.** Fix before N2. "No figure for any launched run" can mean one missing figure; haiku and codex arm runs never have one, so such an exam would always exit 9. Replace the sentence in N2 step 5:

> With a cap given and launched runs of which not one has a figure it exits 9 and says `cap not judged`; with some figures it judges their sum and prints how many runs have none.

**F12. EXAMS.md, step 6 of N2, would publish the budget.** Fix before N2; it follows from F5. Replace "step 6, the cap is this exam's budget":

> step 6, the cap is this exam's budget, given on the command line and written into no tracked file;

**F13. N4 lacks an owned file.** Fix before N4. `size_ratchet.py` gives each job row an id `ci:<job>` and asks for its mechanism row, as `ci:rates` has. Add to N4's owns: `forge/project/mechanisms.json` (the row `ci:run-sums`: protects, origin, cost, pays, detector, skip).

**F14. The check reads the tip, a push publishes every commit.** Fix before N4. A commit with prices followed by one that strips them passes. Replace N4's sentence for COORDINATOR.md:

> A folder of results passes `python -B measure/tools/run_share.py strip <folder>` before its first commit; a branch that already holds a commit with sums is rebuilt without it before the push, since the check reads only the last commit.

## Seam and class notes

- Surface: the grammar of amounts. Walked: magnitude, one unit for a list, unit in Russian, no unit, table headings, nesting, byte order mark, JSON after a prefix, line ends, binary files, percent and time, derived ceilings.
- class completeness: writers of usage walked: `seeded.py`, `other_vendor.py` (`price.json`; its `calls.jsonl` is clean), the gateway's log (unnamed in the plan, F2), `arm.py recount` and `stage_cost.py` through the runbook, `limits_log.py` (F4). Journals and registries: fork A.
- Kills: before the push nothing changed; after the push, at the read-back or mid-cut, the same command finds equal bytes at the path or at `<path>.<hash>` and goes on. Two computers: placement must be computed inside `send`, after `take`, since `rounds` repeats both. A `cost.txt` appended to after a cut goes beside its first copy.
- Fork E and the history are the owner's; no objection.

## Standing questions

- Fit to the need (Q1): blocker -- F2 to F5.
- Silent points (Q2): F1, F10, F11.
- Seams (Q3): fit; F31 first, `arm.py` untouched.
- Class (Q4): F2, F4.
- Tests (Q5): fit with F6; every row names its source. Volume: N1 120 of 190, N2 50 of 60, together 170 test lines on 250 code lines (the plan's estimates; no branch is cut, so it adds none). The fixes add about 25 code and 15 test lines (estimate). No row to cut.
- Duplication (Q6): none found: `Clone`, `rounds`, `unaddressed`, `lock`, `write_atomic` are reused; grep `def .*(strip|cut|drop)_?` over `measure/tools` and `forge/tools`: 29 hits read by name, only `arm.drop_money` cuts amounts, and F2 says why it is not enough.
- Code quality (Q7): no code yet. Larger than the need: no. `send` is needed for a lost send, `fetch` for the ratios.
- Roles and code (Q11): fit; the check judges data.
- VARIETY (Q10): an unknown kind or key is named, never passed; with F2 this holds for keys too.
- One road (Q12): fit; a measuring tool of this repository, no package file, no language branch.
- Factory node: n/a -- no factory file; `project differs:`, `free agent:` and the harness answer are not owed.
- otherwise: tried: a `.log` with percents (passes silently, F4); a key `peak_context` (passes, F2); a PNG (stops for ever, F1); a cloud host without the repository (no door, F10); a haiku exam under a cap (F11).
- Exclusions that stay: the KEEP table as corrected in F7.

replacement texts: F1 to F14 re-read. Traced: F3's second rule on five made-up lines (a list with one unit, seconds with a version and a date, a stage line, a ratio, plain counts); F2's kinds on a run row, a gateway row, `row.json`, `paused-*.json`, `calls.jsonl`. Not run: F4's rule and F3's first paragraph as a whole.

## Spot-checks

- "`score`, `live`, `due` read no price": holds; in `seeded.py` the last use of `price` or `tokens` as a field is in `score_rows`.
- "6 files build a path to the results": reproduced; the wider search adds `free-path/road/count.py`, `test_score.py`, `arm.py` and `price.py`, which match on `harness_cost` or a comment (control `seeded` over `*.py`: hits).
- `agree`: 27176 values, all `yes`; it gives no sum. `finding`: in no tracked file today.
- All rows of `runs.jsonl` and `scores*.jsonl` are in `json.dumps` form, so an uncut row keeps its bytes.
- Secret patterns: 12 `token_regex` rows over 8616 files, no hit; step 4 will not refuse N3.
- Send size: 384 files, 59 MB, about 5 MB packed. Longest path in the clone here: 179 signs, under 259; that estimate of section 9 is closed.
- `write_atomic` writes with `newline="\n"`: CRLF is kept, as the plan says.

## Trail

Read: the header, spec, brief, rows F13, F31, F33 with the rulings, ctx33 (head), price-files; `spend_share.py`; `talk_share.py` to `send`; parts of `seeded.py`, `arm.py`, `other_vendor.py`, `memory.py`, `ci.py`, `size_ratchet.py`; EXAMS.md by search; the two scripts of `all-20261202`; the pre-push hook's head; TESTING.md item 5; W-931ZSB, W-996EIN, W-997EIN, W-889CWD.
Run in the scratch folder `t-11748QAK-1`: `keys.py`, `scan.py`, `run1.py`, `q2.py` to `q10.py`, `sec.py`. Last outputs: `133 text files change`; `not UTF-8 outside KEEP Counter({'png': 184, 'log': 1})`; `lines before 137 after 2 stable 6440`; `rows never measured but would be marked private 1678 26`.
Not opened: the setting file. Network: one `git fetch origin`.
probe: none -- a plan gate, no new behaviour
