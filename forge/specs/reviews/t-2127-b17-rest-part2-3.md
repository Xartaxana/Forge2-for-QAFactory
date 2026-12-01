# t-2127 critic re-review: card B17 part 2, fix round 2 (178d21b on review 2's commit 5c3271c)

verdict: fit -- 0 blocking findings; N1-N3 of review 2 fixed, each with a row that fails on the reverted text; no new finding
reviewed: `git diff 5c3271c..178d21b` (2 files, +8 -3: `forge/hooks/_io.py`, `forge/tests/test_hooks.py`) against review 2's N1-N3 (forge/specs/reviews/t-2127-b17-rest-part2-2.md); earlier commits not re-judged
tier: the fix round ran on claude-opus-5-5 (commit body `tier:` line) after two builder-tier rejects

## Verdict lines (N1-N3)

- N1: fixed: `_io.py` run_steps, `if kind != "warn" and code != 0:` (was `kind == "refuse"`), the exit code kept by `(code or 1)`; row in `test_run_steps_order_code_and_names`: kinds `"Refuse"` and `""` exiting 3 -> `[3, 3]`. Mutant M1 (reverted condition) killed
- N2: fixed: row in `test_guard_policies`: `arg_root("d", ...)` over `--root D`, `--root=D`, none, `--root` with no value -> `["D", "D", "d", "d"]`, review 2's row as given. Mutant M2 (`return default_root`) killed
- N3: fixed: `_io.py` arg_root, `ap.error = lambda message: sys.exit(2)` before the parse; the existing `except SystemExit` returns the default; docstring now "gives the default, quietly; the body reports it once"; the N2 row asserts `capsys.readouterr() == ("", "")`. Live: `echo '{}' | python -B forge/hooks/budget.py --root` prints the usage/error pair ONCE, then `budget not checked: bad arguments (usage: --root D)`, exit 0. Mutant M3 invalid (my runner call lost the newline, see Probe); red-before witness on 5c3271c's arg_root instead: the row's call list returns the right roots but writes `usage: -c [--root ROOT]\n-c: error: argument --root: expected one argument\n`, so `capsys.readouterr() == ("", "")` is red on the old text

## Other verdict lines

- tests (Q5): fit -- two assertions added inside existing rows, no new file, no duplicate (the guard table and the run_steps table are each widened in place; the arg_root call list is new behaviour of review 1's F2 with no earlier row, review 2's N2). Expected values come from review 2's N1/N2 text and the run_steps docstring (`its own exit code`). The N1 row spawns two real steps through `py(...)`, the established form of that function (the door includes the real `run`'s returncode); about 1 s for the narrow run, inside the budget. No pin on role text or source
- DUPLICATION AND CONSISTENCY: none found: grepped `ap.error\s*=|exit_on_error|\.error = ` over forge/**/*.py -> 1 hit, the new line `_io.py` arg_root (positive control: the same grep finds it). arg_root stays the second `--root` read next to run_root and pre_compact's `run`, judged fair in review 2 (the guard needs the root before the body); this diff adds no third
- CODE QUALITY: fit -- arg_root 11 lines, nesting 1; run_steps unchanged in size and nesting (one condition rewritten, one comment line); no dead branch: with `kind != "warn"` the warn arm `kind == "warn" and (code is None or ...)` is still reached for every warn step, and a refuse step with code 0 still falls through to `ran += 1`; the run_steps docstring (`kind refuse|warn`, `a crash or timeout of a refuse step is code 1`) claims nothing the body does not do; the new arg_root docstring is true for all 4 callers (budget, foreign_write, dispatch_line through run_root; pre_compact through its own `run`, which prints `pre_compact not run: bad arguments`)
- ONE ROAD: fit -- no language, project or host branch; a fail-closed condition and a quiet parser
- VARIETY: fit -- unknown step kind exiting non-zero -> refuse with its own code (was: pass counted as a check); a crash of a non-warn step (code None) -> `None != 0` -> `(None or 1)` = exit 1, refused, traced; unknown kind exiting 0 -> counted as a check, its WARN lines shown (the step ran and said yes); bad `--root` -> default for the guard, body reports once
- ARCHITECTURE: fit -- AR-27 (an unknown never reads as pass) restored for run_steps; the commit body names no AR-n, but its subject and N lines name the fix-round items and review 2 already named AR-27 for N1; producers of `kind` are the two plan literals (pre-push `STEP` plan `"refuse"`, pre-commit `"refuse"`), reader run_steps; twins unchanged
- ratchets: no ratchet row in the diff; CI is the Lead's read
- class completeness: F1/N1's class (a pass-or-refuse word read with an exact match on the dangerous side) walked with `grep -n -i -E "kind ==|kind !=|policy ==|policy !=|== .refuse.|== .warn.|!= .refuse.|!= .warn.|== .cut.|!= .cut."` over forge/hooks/*.py, forge/hooks/git/*, forge/tools/*.py (positive control: hits `_io.py` run_steps `kind != "warn"` and guard `policy != "warn"`). Gates: run_steps (fixed), guard (fixed in round 1), foreign_write body `v[0] != "refuse"`, budget tell `kind == "cut"`. The builder's claim for the last two checked and holds: foreign_write `judge` returns only `("pass",)`, `("skip", why)`, `("refuse", t, r)` literals (its docstring and every `return` line read), its one caller is `body`; budget `judge` appends only `("cut", ...)` and `("warn", ...)`, `tell` has one caller (`body`, `tell(... judge(...))`). Both are latent fail-soft readers of a word no input can set. The other hits (refs.py, retro.py event counts, rule_cuts.py, words.py, worklist.py) decide no pass or refuse of an act
- hygiene: both blobs LF before and after (CR count 0 at 178d21b via `git cat-file -p`); no mode change
- probe: 3 runs (cap): M1 killed, M2 killed, M3 invalid; live P1 on a temp clone with a local bare origin

## Findings

none.

## Seam and class notes

- Only the node's own files changed; nothing reordered. t-2128 and t-2129..t-2132 touch no forge/hooks file.
- Note for the Lead, not a finding against the diff: the scratchpad script `mut2127g.py` (the builder's runner, by its MUT table) gives the N3 mutant the old text `ap.error = ... sys.exit(2)\r\n`; `_io.py` holds no CR (worktree and blob), so its `assert orig.count(old) == 1` stops before N3 runs. Any N3 kill claimed from that script is unverified; the builder report is not in my dispatch, so I cannot read what it claimed. The red-before witness above stands in for it.

## Spot-checks

- P1 (pre-push refusal still refuses through run_steps after N1), temp clone of the worktree at 178d21b, origin removed, `core.hooksPath forge/hooks/git`, local bare `origin`: a commit with an RSA private-key header (committed with `--no-verify` inside the disposable clone to plant the secret past pre-commit), `git push origin probe-h` -> `pre-push: refused: push to remote origin (<bare>), not origin: tip commit 6a8eaa47ca00 lacks an owner-word line`, exit 1, 1 s. Then an empty tip with an owner-word line -> `pre-push: refused: secret: 6a8eaa47ca00 leak.txt:1 row private-key-header (frozen package guard_secrets.py default: private key header)`, exit 1, 70 s. `git ls-remote origin` printed nothing.
- callers of run_steps: `grep -rn "run_steps(" forge --include=*.py` outside tests and the pre-push/pre-commit files (no .py suffix, read directly): pre-push plan kind `"refuse"`, pre-commit `"refuse"`; both still refuse on non-zero (P1)
- crash of a non-warn step: traced `except (OSError, subprocess.SubprocessError)` -> `code = None` -> `kind != "warn" and None != 0` -> return `(None or 1)` = 1 with `"<name> did not run: <exc>"`

## Probe

There is no runner with `--root` (tool: none yet). I used a disposable `git clone --no-hardlinks` of the worktree at 178d21b (origin removed) and the scratchpad runner `mut2127r.py` (byte copy, one exact replace, pytest, byte restore, sha256). `git status --porcelain` printed nothing before the first mutant. Control: `test_hooks.py -k "run_steps_order or guard_policies"` -> `2 passed, 250 deselected in 1.75s`.

- M1 N1 (`_io.py`): `if kind != "warn" and code != 0:` -> `if kind == "refuse" and code != 0:`, `-k run_steps_order` -> killed: `FAILED forge/tests/test_hooks.py::test_run_steps_order_code_and_names - asser...`, `1 failed, 251 deselected in 1.23s`, sha256 2dd571bb164a19b0 both sides
- M2 N2 (`_io.py`): `return ap.parse_known_args(argv)[0].root` -> `return default_root`, `-k guard_policies` -> killed: `FAILED forge/tests/test_hooks.py::test_guard_policies - AssertionError: assert (['d', 'd', 'd', 'd'] == ['D', 'D', 'd', 'd']`, sha256 2dd571bb164a19b0 both sides
- M3 N3 (`_io.py`): delete the `ap.error = ...` line with its newline -> `outcome: invalid -- old text found 0 times` (the newline inside the Bash argument did not reach the Windows argv); file untouched. Cap reached, so the red-before witness in N3's line replaces it

No kill was an import or collection error. After the mutants `git status --porcelain` in the clone printed nothing; after P1 it printed `?? logs/journal/git-hooks.jsonl`, the refusal journal, in the disposable clone.

## Trail

- Read: dispatch d-2127h.txt; review 2 (whole); `git diff 5c3271c..178d21b` and the commit body; `_io.py` run_steps and arg_root; foreign_write.py body and judge returns; budget.py judge, tell, cut_once; pre_compact.py run; dispatch_line.py run/main; pre-push and pre-commit plan lines; builder dispatch d-2127g.txt and scratchpad mut2127g.py.
- `python -B -m pytest forge/tests/test_hooks.py forge/tests/test_token_tools.py forge/tests/test_start_tools.py -q` in the worktree (status clean): `411 passed in 150.29s (0:02:30)`
- `python -B forge/tools/refs.py check` before the commit (file in the tree) and again after it: `refs: green`, exit 0 (one `not judged: outside the repository` line for forge/COORDINATOR.md, `legacy rows not judged against a base`)
