# Prices and token counts of real runs leave the public repository (row F33)

task: t-11746QAK. Brief: forge/specs/20261230-exam-prices-private-brief.md, widened by the Lead's message to the whole of `measure`.
Память: W-931ZSB, W-996EIN, W-997EIN; L-730SKE, L-739ZSB -- found by the Lead (the brief).
`designer:` for every card below: this file. Critic: always (money).

**r1 (the Lead, 30.12.2026), the Architect's rulings** (forge/specs/20261230-retro-sweep-decisions.md, Rulings on the forks of row F33): the goal, the seven invariants and the table of section 1 are taken. A = (2): N5 cuts specs, archive and retro pages by the scout's sorted list; an estimate written before a run and a made-up amount stay; the journals and the two registries stay until the owner answers. B = (1), a job row that also runs before a push. C = (1), a token count per run is never kept. D = (1), the setting file is the consent. E = (1), no branch deleted; every open pull request merges main and passes the job.

**r2 (the Lead, 30.12.2026)**: `forge/specs/reviews/20261230-exam-prices-private-plan-review.md` (blocker, 8 of 14): all fourteen findings taken with their texts. The reuse list of section 3 changes with F2: `cut` walks the object itself with `arm.MONEY`, `arm.drop_money` is not used. N1's tests also hold a file that is not UTF-8 (clean without a hit, named with one), a gateway row, a list of amounts with one unit, a limit reading, and a row never measured (no `figures`). N3's independent command misses the forms F3 names, so its zero is a floor: the hand reading of step 3 closes it.

## 1. Goal and invariants

No tracked file holds an amount of money, a token count or a limit reading of a run that was really made. The full bytes stand in the owner's private repository first.

- I1. Order: sent, fetched back, compared byte for byte, and only then a tracked byte is cut. Any failure before the comparison leaves every tracked file as it was.
- I2. No result is lost: a step's marks, `finished.txt` or `cut.txt` and its exit never depend on the network or on the setting.
- I3. No new priced byte enters a tracked file, with or without the setting.
- I4. Reuse, `--resume`, `score`, the fingerprint, the key digest and the judge head give the same answers as before.
- I5. A second run of the script changes nothing; an interrupted one is finished by the same command.
- I6. The private copy only grows: nothing in it is overwritten or deleted by this tool.
- I7. No line on screen and no tracked file holds the private address, a value of the setting file, or the sum that was found (a hit is named by file, line and kind).

variety: none -- measuring tools of this repository; no factory node, no language, no harness branch.
Class of the checks added: `check` is a data check (code). Whether a page still reads well is judgment (the critic, accepted by the Architect).

### What stays and what goes

| Goes | Stays |
|---|---|
| any amount of money; `price`, `harness_cost`, every key matching `arm.MONEY` (cost, usd, price) | `agree`, `rate_rows` (the dates of the price list), `label` |
| every token count, per run, per call or summed: `tokens`, `usage`, "largest context N tokens" | counts of runs, turns, requests, calls; `wall_s`, `start`, `end` |
| limit readings: `limits` whole (percent used, windows, reset times) | `fingerprint`, `status`, `denials`, marks, reasons |
| `finding`: its text holds both sums, and its name escapes `arm.MONEY` | `price`, `tokens`, `harness_cost` when the value is a text `unmeasured: <why>` |
| `from`, `to`, `currency` where the same object holds `agree`; the `money` object of a recount row | ratios, by the rule below |

A row from which a number was cut gains `"figures": "private"`; a row with none cut does not.

A ratio stays only when its whole is published nowhere: an arm against bare, a run against the free agent, a story against the yardstick's ceilings (BOOT.md states them as multiples of the free agent), one model against another. A share of a published amount goes, since it gives the sum back. A token count never stays, not even alone: `measure/rates.yaml` is public, so count times rate is the sum.

A ceiling or a budget in money that was computed from a run's price is itself such an amount and goes: the bar of row 9 (five times the free run), an exam's budget (runs times a measured price). A stop somebody set as a round figure stays. The bar is written as `five times the free run`.

## 2. What the reading corrected in the brief

1. The `"price"` of `repeats/**/*.out` and `outcome-*/*.txt` is the price of a book in the tested shop (request bodies to `/api/books/...`), not of a run. A Grep for usage keys, `USD` and "N tokens" over `measure/runs/**/*.{out,ts}` gives 0 files; the same pattern over the other kinds gives 157. These files are not touched.
2. `score`, `live` and `due` read no price: `seeded.py` has no price or token field from its score part to its end. It only writes them, in `append` and `score_rows`.
3. `collect_rank.py` reads packs of other projects and refuses a folder inside this checkout. Unchanged.
4. A reader the brief does not name breaks silently: `status.py` of `measure/runs/forge-roles/all-20261202`, which EXAMS.md Part B copies for every exam. It turns a missing price into 0, so on stripped rows its total is 0 and the exam's spending cap never fires. `summarise.py` beside it reads prices too. Both are in N2.
5. A second writer of usage exists: `forge/tools/other_vendor.py` (`publish`) writes `price.json` with `usage` and `limits` into the folder `--out` names. 18 such files stand under `measure/runs` (counted in the Grep listing). Its `calls.jsonl` holds tool events, no usage key.
6. The goal says "no tracked file", the task says `measure`. Real sums stand outside `measure` too: fork A.

## 3. The design in short

One new file, `measure/tools/run_share.py`, and nothing else new. Reused:
- `spend_share.Clone`, `rounds`, `read_setting`, the test that the repository is private, and its cloud branch. A third use names its own branch, folder and `check_held`, as the class says.
- `talk_share.unaddressed`: a refusal without the address.
- `spend_counts.lock` and `folder`; `memory.write_atomic` (it writes text with no newline translation, so a file read with `newline=""` keeps its CRLF).
- `arm.MONEY` for the money keys and `arm.strict_loads` for reading.

The check is the same function as the cut, run dry: a file is clean when cutting it changes nothing. There is no second pattern to drift.

## 4. The script's contract (`measure/tools/run_share.py`)

```
run_share.py strip <path>... [--dry]    send whole, read back, then cut in place; paths under measure/
run_share.py send <file> --as <rel>     send one file from outside the tree; nothing is cut
run_share.py fetch                      refresh the private copy; print its folder on this computer
run_share.py check                      no network: every tracked file under measure/ is clean
```
Exit: 0 done; 1 a sum is left (`check`, or a file `strip` named and left); 3 not sent, nothing cut, one line says why.

**The private side.** Class `Runs(spend_share.Clone)`: `ref` `refs/heads/forge-runs`, `folder` `runs`, lock `runs.lock`. A file stands at its own repository path, so the clone reads as a folder of results and `price.py --run <clone>/measure/runs/...` prices it. If the path already holds other bytes, the new file is written beside it as `<path>.<first 12 hex of its sha256>`. `check_held` accepts only names under `measure/` (and the roots fork A adds).

**`strip`.**
1. List the files (`git ls-files` plus untracked ones under the paths). Compute the cut form of each; keep those that change.
2. None changes: print `nothing to cut`, exit 0, no network.
3. No setting: print that nothing was sent and nothing cut, exit 3.
4. Run the `token_regex` rows of the secret scanner's table over each file; a hit refuses the whole call and names the file.
5. Send all files in one commit through `rounds`. Then call `take()` again, which fetches the branch anew, and compare each file's bytes with the clone's. One difference: exit 3, nothing cut.
6. Before writing each file, compare it with the bytes that were sent; a file changed meanwhile is named and left. Write the cut form.
7. Print, per kind: files read, cut, left.

**`cut(rel, text)`** returns the public text and the hits. It chooses by a named table, never by a guess:

| Kind | Files | Action |
|---|---|---|
| rows | every `*.jsonl` | each line parsed, fields cut by section 1, written as `json.dumps` writes it today |
| objects | every `*.json` | the same at every depth; the indent, the ASCII form, the line ends and the last line feed as found |
| text | `*.md`, `*.txt`, `*.log`, `*.tsv` | a line that is one JSON object is cut as a row; else each amount becomes `[private]` |
| named only | every other kind (`*.py`, `*.ps1`, `*.yaml`, `*.out`) | a hit is named and left; exit 1 |
| kept | the table `KEEP`: path pattern and reason | not read |

An amount in text: a number with `USD`, `EUR`, a dollar sign directly before its digits, or a form of `доллар`; a number (with k, M, thousand, million or the Russian forms) before `tokens` or `токен`; a number after a money or usage key, `"in"`, `"out"`, `"cache_read"`, `"cache_write"` and `"cache_write_1h"` included; a number after the words `input`, `output`, `cached`, `cache read` or `cache write` when it has four digits or more; a numeric cell of a Markdown column whose heading holds `USD`, `price`, `cost`, `tokens`, `input`, `output`, `cached` or `context`. A byte order mark, or a word before the opening brace, does not stop a line from being read as a JSON row; it is kept as found.
On a line where anything was cut, every other number with two or more decimals is cut as well, unless `s`, `%`, `times`, `x` or `раз` follows it; a version, and a date with its year, are no numbers here. So a ratio on such a line is written with `times`, and a day with its year.
For text `check` proves these forms only. The pages without a unit are read by hand (N3, step 3).
A limit reading in text: on a line that holds `weekly`, `five-hour`, `5-hour`, `5h`, `used_percent`, `used share` or `resets`, each number before `%`, each number after `used_percent` or `resets_at`, and each time after `reset`, `resets` or `reset at`.

The keys that go also include `peak_context` and `reset`. `unpriced` and `unpriced_arm` stay: they count runs. So `cut` walks the object itself with `arm.MONEY`; `arm.drop_money` has no exemption below the top level. A key with a number whose name holds `token`, `context`, `usage`, `percent` or `reset` and that section 1 does not name is a hit: named and left.

`KEEP`, each row with its reason:
- `measure/rates.yaml`: the public price list.
- `measure/tests/**`, `measure/tools/**`: made-up numbers and code.
- `measure/seeded/forge/**`: task bytes and keys; an edit would end the reuse of every run (I4). `designer/T4/key.yaml` has one hit: the N1 builder reads it and reports whether it is real.
- `measure/runs/*/repeats/**`, `measure/runs/**/*.ts`, `**/outcome-*/**`, `**/out/evidence/**`: the tested shop's own prices. `20261223-emergency-stop/walk_pages.out` is not among them: it is cut by hand.
- `measure/mybooks/answers/**`, `measure/runs/*/answers/**`, `measure/runs/*/questions.md`, `measure/runs/*/repeats*.md`: the same shop's prices.
- `measure/runs/forge-roles/**/judges/**`, `measure/runs/forge-roles/critic/20261126/set/**`: quotes of a task's made-up numbers.
- lines with `context window`: a model's property, not a reading of a run.
- the stand-ins with made-up usage, by exact path: `codex-probe-20261225/fake_provider.py` and the two `gateway-*/stub.py`.
- single lines, by path and a fragment that holds no real sum: the price stops of the four runbooks. A stop is a limit somebody set, not a run's price.

### States and answers

| State | Answer |
|---|---|
| no setting file | `strip` exit 3, nothing cut; `check` and the exam work |
| setting broken, repository public, privacy unknown | refused by `Clone.check`; exit 3, nothing cut |
| cloud host, repository not attached | the refusal of `spend_share` says to attach it; exit 3. The report is then written without amounts from the start: the output of `summarise.py` and the driver logs stay under the copies root, `result.md` gives ratios, and only files `run_share.py check` calls clean are committed (EXAMS.md 10.5). |
| branch absent | made by the first push |
| branch holds a foreign name | refused by `check_held` |
| two computers push at once | `rounds` fetches and tries again; each file stands at its own path, or beside it if the bytes differ |
| lock held | refused after the wait; exit 3 |
| killed after the push, before or during the cut | the same command: equal bytes are not sent again, read back, the rest is cut |
| file absent, empty or gone between two calls | named; the others go on; exit 1 |
| a row is torn or has a double key | named and left; exit 1 |
| file is not UTF-8 | read with `errors="replace"` for the search only: a hit is named and left, exit 1; no hit, clean. Never written |
| unknown kind holding a sum | named and left; exit 1 |

## 5. Nodes

Order: F31 lands; N1; M1; then N2 and N3 side by side (disjoint owns); N4; N5 only by the answer to fork A. Never more than two write at once.

### N1. The script
- owns: `measure/tools/run_share.py (new)`, `measure/tests/test_run_share.py (new)`, `measure/tests/conftest.py` (N2's step 0: no test sees the real home folder), `forge/project/mechanisms.json` (its row), `forge/project/refs.json` if the refs job asks.
- first step: read `spend_share.py` (class `Clone`, `rounds`) and the stand-in remote of `forge/tests/test_spend_share.py`; use the same stand-in.
- does: section 4 whole, and `prices(copies_root, set)`: `{run id: price}` read from `<copies_root>/forge-roles/<set>/*/runs.jsonl` (N2 writes these files and uses it).
- test, strongest first:
  1. the push fails, the setting is absent, the copy read back differs: each time every tracked byte is as before and the exit is 3 (expected from: I1);
  2. a folder with sums: `check` exits 1 (the positive control); after `strip` it exits 0, a second `strip` changes no byte, and the private copy equals the first bytes (I1, I5);
  3. an unknown kind and a torn row are named and left while the others are cut, exit 1 (section 4);
  4. another computer pushed the same path with other bytes: both stand (I6);
  5. table over `cut`: a row with `finding`, a nested `money`, `limits`, a `price: unmeasured: ...`, a table column, a shop price in an `.out` (section 1). `run_share.cut` needs its line in TESTING.md, Layer-3 functions: the Lead adds it.
- DoD: `python -B -m pytest measure/tests/test_run_share.py -q` green within 10 s; `run_share.py check` on the real tree exits 1 and lists files by kind (counts only in the hand-back); no line holds an address or a sum.
- otherwise: a file kind or field the table does not know is named and left, exit 1.
- estimate: 190 code lines, 120 test lines. No network in tests.

### M1. The measuring step (the header's unknown)
- owns: `forge/specs/recon/20261230-stripped-rows-readers.md (new)`. A builder; needs N1.
- does: in the scratch folder, two copies of the whole bases `measure/runs/forge-roles/all` and `main`, one of each pair passed through `cut` (no network, no tracked byte). On both copies run every reader of section 6 marked "M1" and compare the output bytes. Real folders to name in the report: `all/20261202-6` and one of `main`.
- also: checks that `seeded.reusable` picks the same run ids on both copies, by calling it with a stand-in step; no harness launch.
- DoD: the file holds, per reader, its command and `same` or the differing line with sums left out. **N3 stops until this file is in its `given:`.** A reader that differs, other than as section 6 says, returns to the designer.

### N2. The exam writes no price into the tree
- owns: `measure/tools/seeded.py`, `measure/tests/test_seeded.py`, `measure/seeded/EXAMS.md`, `measure/runs/forge-roles/all-20261202/status.py`, `measure/runs/forge-roles/all-20261202/summarise.py`. After F31, which changes the first and third.
- does:
  0. No test sees the real home folder: `measure/tests/conftest.py` (added to N1's owns) gets an autouse fixture that points `HOME` and `USERPROFILE` at an empty temporary folder. N2 starts only after it stands; its witness: with the fixture, `spend_share.setting_file()` lies under the temporary folder.
  1. `record` writes the full run rows first to `<copies>/runs.jsonl` (`ex.copies`, outside the repository, kept by `cleanup`), then the cut rows to the result folder. `append` cuts through `run_share`'s row function in place of `arm.drop_money(..., keep=MONEY_KEEP)`; `arm.py` and its `MONEY_KEEP` stay for `collected.json`, which never enters the tree.
  2. `score_rows` stops copying `tokens` and `price`; `agree` and `rate_rows` stay. The run row is the one carrier.
  3. `close`, after `finished.txt` or `cut.txt` is written and the trees are cleaned, sends `<copies>/runs.jsonl` as `measure/runs/forge-roles/<set>/<day>/runs.jsonl`. Any refusal or fault prints one line and changes no exit: `prices not sent (<why>): they stand only in <file>; run python -B measure/tools/run_share.py send <file> --as <rel>`. On a cloud host the line adds: `before this session ends, or they are gone`.
  4. A run killed before `close` leaves the full file on the disk; EXAMS.md gives the same `send` command for it.
  5. `status.py` takes prices from `run_share.prices`; its total covers this exam's runs on this computer, and it prints how many measured runs have no figure. With a cap given and launched runs of which not one has a figure it exits 9 and says `cap not judged`; with some figures it judges their sum and prints how many runs have none. `summarise.py` reads the same map.
  6. EXAMS.md: Part B step 2, the measured amounts become ratios with one Sonnet arm run as 1, and the sums are read from the private copy (`run_share.py fetch`); step 6, the cap is this exam's budget, given on the command line and written into no tracked file; steps 10 and 11, `run_share.py strip <report folder>` before the commit; section 6, Price fields, says what a tracked row holds; section 7, the result page gives ratios; section 10.5 gives the `send` line for a cloud host. The full EXAMS.md is sent by `strip` before its amounts are cut.
- test, strongest first:
  1. a step with priced runs and no setting: exit as before, `finished.txt` stands, the tracked rows hold no sum, the full file holds the price, the line names it (I2, I3);
  2. prior rows in the cut form are reused: 0 arm runs launched; and `--resume` takes the finished `new` runs of a cut folder in that form (I4);
  3. existing rows changed, not added: the priced-judge row and the `extra, want` table read the price from the full file and only `agree` and `rate_rows` from the score row.
- DoD: `python -B -m pytest measure/tests/test_seeded.py -q -k "<the touched names>"` green; `HEAD_DIGEST`, `ROLE_DIGEST` and the drop list unchanged (a diff shows no line of them).
- estimate: 45 code lines in `seeded.py`, 15 in the two scripts, 50 test lines, about 12 lines of EXAMS.md.

### N3. The records are cut
- owns: `measure/runs/**` less N2's two scripts, `measure/mybooks/**/*.md`, `measure/ao3-wrapper/runbook.md`, `measure/free-path/**/*.md`.
- given: M1's file. Runs on the owner's computer, where the setting stands; the network step is the Lead's or done with its go-ahead.
- does:
  1. counts before, by kind: `run_share.py check`, and the independent command below;
  2. `run_share.py strip measure/runs`, then the other paths of `owns`;
  3. by hand, with the private copy open: every page the script changed (133 by the critic's prototype), and every page `git grep -l -i -E 'price|cost|paid|cached|usage|цена|стоил|доллар' -- 'measure/**/*.md' 'measure/**/*.txt'` names outside `KEEP`, changed or not (about 197 in all at a2a5fc959; the hand-back gives the number read and the files corrected); there where a conclusion compared two sums, the ratio is written in place of the two `[private]`; a table column that became all `[private]` is removed or turned into a ratio column; one line at the page's head says `Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.`
  4. files named and left (scripts, quotes of records in the memory runs' `judge/` and `answer.md`): each is cut by hand or gets a `KEEP` row with a reason, sent back to N1's owner as one list;
  5. the runbook of `mybooks/seeded` gains `run_share.py strip <run folder>` beside the lines that write `cost.txt` and `checks.txt`.
- DoD: `check` exits 0; the independent command gives 0 files at HEAD outside `KEEP` and more than 0 at the parent commit (the positive control of the same form); a second `strip` prints `nothing to cut`; `python -B forge/tools/carry.py check` and `refs.py`'s job green; counts before and after in the hand-back. No rewriting of history.
- the independent command: `git grep -l -i -E '"(costUSD|total_cost_usd|input_tokens|output_tokens|inputTokens|cache_read|harness_cost|used_percent)"|[0-9] ?USD|[0-9][0-9.,]* ?(k|M|thousand|million)? tokens' <rev> -- measure`
- estimate: no code; data by the script, about 197 pages read by hand. If one builder cannot carry the pages: `decomposable: forge-roles | the story runs | the rest`.
- test: none -- data; N1's tests and `check` cover it.

### N4. The detector (fork B)
- owns: `forge/project/ci-jobs.json` (one row), `forge/project/mechanisms.json` (the row `ci:run-sums`: protects, origin, cost, pays, detector, skip), `forge/project/COORDINATOR.md` (Release, after F13's text lands).
- does: a job row `run-sums`, command `python -B measure/tools/run_share.py check`, `state` built, group `quick-a`, no setup, and local, so the pre-push hook runs it. The red line names the command that repairs it. F13's paragraph gains one sentence: "A folder of results passes `python -B measure/tools/run_share.py strip <folder>` before its first commit; a branch that already holds a commit with sums is rebuilt without it before the push, since the check reads only the last commit." That covers every hand-written result, `other_vendor.py --out` included; the tool itself ships to other projects and stays as it is.
- after N2 and N3, else it is red at birth.
- DoD: `python -B forge/tools/ci.py --local --head HEAD` shows the row green; on a scratch branch with one priced row it is red and names the file.
- estimate: 1 data row, 1 sentence. test: none -- N1's test 2 is the check's own.

### N5. Outside `measure` (starts only on the answer to fork A)
- owns: by the answer; at most `forge/specs/**`, `forge/archive/**`, `logs/retro/**`, plus the root list in `run_share.py`.
- first step: a scout sorts each hit file as real, estimate, limit, made-up or list price, and leaves the list as a file. The builder strips only the files of the class `real`, by name; the check gains no glob over these folders, since plans legitimately speak of prices.

## 6. Readers

| Reader | Reads after | Change |
|---|---|---|
| `seeded.py run`: reuse, `--resume` | fingerprint, status, key, head, judge ids; no price | unchanged; M1, N2 test 2 |
| `seeded.py score`, `--table` | marks and fingerprints | unchanged; M1 |
| `seeded.py due`, `live` | sets.yaml and the journal | unchanged |
| `seeded.py judge` | writes under the copies root | full rows go there as well |
| `arm.py collect`, `recount`, `compare` | the arm's own folder outside the tree; `compare` reads the fingerprint | unchanged; M1 for `compare` on a cut row |
| `agree` | computed in `collect` from both sums before any cut | same value |
| `price.py --run` on a tracked folder | no tokens: `unmeasured: no tokens`, never 0 | unchanged; on the private copy it prices as before; M1 |
| `price.py check`, `ship`, `add-rate` | `measure/rates.yaml` | unchanged |
| `collect_rank.py` | packs outside the checkout | unchanged |
| `stage_cost.py`, `kind_price.py`, `trap_scan.py`, `free-path/road/*.py`, `after.ps1` | the arm's folder outside the tree (estimate for the last three: M1 confirms by reading) | unchanged; their output, once saved as a result, passes `strip` |
| `status.py`, `summarise.py` of `all-20261202` | the full file on this computer | N2 |
| their older copies in other report folders, `adjust.py`, `compare.py`, `usd.py` | records, not run again; `usd.py` finds no price | unchanged |
| `run_exam.py` | run ids, arms, catches | unchanged |
| EXAMS.md, the runbooks | ratios; sums in the private copy | N2, N3 |
| `forge/project/carriers.json` | names the folder `measure/runs`, not a price | unchanged; the job `carry` after N3 |
| `forge/project/refs.json` | paths; no file is renamed | unchanged |
| tests: `test_seeded.py` | see N2 | N2 |
| tests: `test_score.py`, `test_arm_prepare.py`, `test_thin_pass.py`, `test_collect_rank.py`, `test_trap_scan.py`, `test_codex_arm_launch.py`, `fixtures/` | made-up numbers, local rows | unchanged |
| the Go dashboard | `factory/data/rates.yaml` and a project's own journal | unchanged |

Blind spots: a reader that builds a path at run time. The Grep `forge-roles|measure/runs` over `*.{py,go,yml,json}` outside archive, logs, specs and `measure/runs` gives 6 files: `seeded.py`, `test_seeded.py`, `ao3-wrapper/outcomes.py`, `refs.json`, `test_home.py`, `carriers.json`. `outcomes.py` is read in M1. The Lead attaches the readers list for `run_share.py`'s neighbours when N1 is dispatched.

**What a reader without the private repository sees.** Another person or CI: `"figures": "private"` in a row, `[private]` in a text, the ratios, and one line at the page's head. All tools answer. A cloud host whose repository is attached can `fetch`; one without it gets the refusal that says how to attach it.

## 7. Forks

**A. Real sums outside `measure`.** The Lead's counts of files with `USD`: specs 151, archive 29, logs 14, factory 12, elsewhere 11. By kind, from reading samples:
- *Real sums of runs*: the reviews of story runs (`forge/specs/reviews/*thin-pass*-stage2-*`), specs that take a past run's price as their basis (`20261224-story-flow-part-C`, `20261225-judge-role-spec`), the live-check papers, some journal lines and snapshots, and the context fields of `owner-words.yaml` and `worklist.yaml`.
- *Estimates and stops*: most plans and briefs.
- *Made-up or public*: factory tests and rates, the dashboard's reviews, the rate reviews.

Options: (1) leave all of it, with only `measure` cut; (2) N5 for specs, archive and retro pages; journals and registries stay; (3) everything.
Recommended: (2). The owner's words name the prices of runs, not a folder. But a journal is written only by its tool and is the record of what happened, and `owner-words.yaml` holds her own words verbatim. Whether those two fall under her "leave the history" is her question; until she answers they stay, and the hand-back states the count. With (1) or (2) the brief's "no tracked file" is not met in full, and the page of the result says so.

**B. Where the detector stands.** (1) a job row that also runs before a push; (2) a test over the real tree in the `tests` row, which runs on CI only; (3) the text line alone.
Recommended: (1). A pushed branch of this repository is public at once and history is not rewritten, so a check that runs only on CI comes too late. The leak has happened (row F13: three files), which is what COORDINATOR.md, Cost of a mechanism, asks before a new gate.

**C. Is a token count per run ever left?** (1) never; (2) rounded to an order of magnitude.
Recommended: (1). Times the public rate it is the sum, and rounding only blurs it.

**D. Is the setting that sends the counts also the consent to send run rows?** (1) yes; (2) a key of its own, as talks have.
Recommended: (1). Her words order this very move, and the rows hold no conversation.

**E. Other public branches.** Open pull requests and old branches on the remote still hold priced rows. (1) leave them as history, and have every open pull request merge main and pass N4's job; (2) delete merged branches as well.
Recommended: (1). Deleting branches needs the owner's word.

## 8. Small choices closed by the designer
- The whole file is sent, not only the cut fields: one form, and reading back is a byte comparison.
- The full rows of an exam wait under the copies root, where `raw.txt` and `collected.json` already stand; no new store.
- One `[private]` for every amount, so a page says something was there.
- Score rows lose the copied price; nobody reads it.
- `run_share.py` stands in `measure/tools`: it is this project's tool, not the package's.
- `arm.py` is not changed.

## 9. Estimates, with the Lead's commands
- `price.json` files: `git ls-files 'measure/runs/**/price.json'`, piped to a count.
- pages the script changes, 133 by the critic's prototype: `python -B measure/tools/run_share.py strip measure/runs --dry` after N1, the line of the kind text.
- the form of `cost.txt` (one-line rows and stage lines) was seen by Grep only: N1's first step reads one.
- path length in the private clone on Windows: N1 measures the longest path; over 259 signs, `core.longpaths` is set for the clone's calls.
- code lines are the designer's estimates.

## 10. Reading trail
Read whole: the header, the brief, ctx33, price-files, `spend_share.py`, `talk_share.py`, `price.py`, `collect_rank.py`, EXAMS.md, TESTING.md, the two scripts of `all-20261202`; rows F13, F31, F33 and the Architect's rulings of the decision table.
Read in parts: `seeded.py` (head, reuse, resume, record, judge, close; the score part by Grep), `arm.py` (head, `drop_money`, fingerprint to `collect`), `other_vendor.py::publish`, `memory.write_atomic`, BOOT.md, The yardstick.
Not read: the setting file; the exact text of W-931ZSB, W-996EIN and W-997EIN in the registry (their lines are too long for the tool; taken from the brief and row F33).
Grep checks and their controls: usage pattern over `*.{out,ts}` 0 files, over the other kinds 157; odd-named `jsonl` with usage fields: 2, both in `all-20261222` and both matched by `scores*.jsonl`. No shell: nothing was run.
