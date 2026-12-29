# Build report: N3, the private repository (t-11580ZSB, L-739ZSB)

Commit c680ca33f on w/t-11580ZSB (worktree C:/QAFactory/forge2-wt/t-11580ZSB). Not pushed, no verdict given.

## Items
- DONE: `spend_share.py`, the command, the 12 lines of "What a person sees", `at_session_start`.
- DONE: `journal.git_rc` (env, tree ended at the time-out), `child.run_child` (`err=`), new `child.end` that `feed` and `journal.waited` share.
- DONE: `spend-devices.md`, the links in `README.md` and `spend.md`, the `TESTING.md` line, the `mechanisms.json` row.
- PARTIAL: tests. Every table line is reached and `answer` has its table. Not written or not met: see "Not tested" and the 10 s limit.
- Nothing of N4 to N6; `spend.py` and `spend_counts.py` unchanged.

## dispatch check: not clean (one false claim, two conflicts; no work was held back for them)
1. Claims.
   - "The button (N4) already calls spend_share.py through child.run_child": false on this branch. A grep for `run_child` over `forge` finds `codex_arm.py` and `diagrams.py` (the control) and nothing in `forge/board`. The output was built to the contract as stated.
   - Other callers of `git_rc` unaffected by a last keyword: holds (`cardfacts`, `journal`, `page_merge`, `words`; replaced in three test files; `test_project` calls it).
   - Base 34c124623 holds N1 and N2: holds.
2. Fit.
   - conflict: the spec's "10 s in all" for the test file (also TESTING.md item 5) against its own rows. One git start costs about 0.12 s here (10 x `git --version`: 1.2 s), a send about 15 calls. The file runs about 46 s; the slowest row (six sends over one clone) 22 s under load. No row was dropped, since the DoD asks for every table line.
   - conflict: "a repository above the home stays untouched" against "a home inside git is refused". That one test sets N1's guard aside (`spend_counts.folder` replaced), so the `--git-dir` calls are judged alone.
   - silent, settled by the simplest choice (please overrule where wrong):
     - `last-run.json` is written only under `share.lock` (states table), so "another run holds", a bad setting and an unusable home leave it as it was.
     - Page refused and not shared: exit 2.
     - No setting with `--page`: no "not shared" line.
     - Any failure of the round's `ls-remote` gives "git cannot open"; a failed `fetch` counts as a fault of the clone.
     - A `device.json` of this name that cannot be read: the name is taken.
     - With no branch `shared/` is always removed and made anew (the spec: when it holds a commit or a file).
     - Start line with an empty `why`: no parentheses.
     - `<n>` in `sent: <n> files` counts counts files, not `device.json`.
     - A local git call in the clone has a 120 s time-out (spec silent; 30 s could cut a first `add`).
3. Needed outside owns: none.
4. Mechanism: the dispatch printed no `mechanism:` line. Paths touched, all in c680ca33f: `forge/tools/spend_share.py`, `forge/tools/journal.py`, `forge/tools/child.py`, `forge/TESTING.md`, `forge/mechanisms.json`.

## Findings and deviations
- `git_rc`'s words for a time-out are the whole command cut at 200 characters, so on a long path "timed out" is lost (seen in a test run). Left as it was for other callers; `spend_share.said` turns it into "git gave no answer in time".
- `journal.py` imports `child` only at a time-out: test trees copy `journal.py` with `words.py` alone.
- `git_rc` now starts git in its own session off Windows (needed to end the tree); on `KeyboardInterrupt` it kills git itself.
- Red before: the runner of 34c124623 with time-out 1 s and `alias.wait=!sleep 8` returned after 8.2 s; the new row asks for under 6 s and passes.
- Size: `spend_share.py` 340 lines (291 nonblank) against an estimate of 195; tests 306 against 180; page 87 against 90. The extra is the 12 refusal texts, the setting's checks, the start line, and sending only bytes judged sound (`copy_own`).
- Tests on the branch from origin/main: 632 lines added against 974 code lines.
- Analog not changed: `mutate_once.py` runs `git` by `subprocess.run` with a time-out of 5 s (same Windows wait), a local call of a factory probe.

## Not tested, unproven
- The environment of `visible` (no global config, `HOME`, `credential.helper=`), so edge 17's stored login, `.netrc` and header: a path repository asks no login. The Lead's live try is the witness, also for the real `could not read Username`.
- Edges 3, 12, 14, 18 have no row of their own.
- Limits with one side only or none: 120 s per network call, the 600 s of all rounds (only a wait of 0 for the lock), the 200 characters of the start line.
- Linux (`killpg`), a real host, a real login.
- Tests not run: `test_hooks`, `test_words`, `test_cardfacts`, `test_diagrams` (other readers of `git_rc` and `run_child`).
- For the merge with the second review of N1: used from `spend_counts` are `home`, `folder`, `lock`, `load`, `DEVICE`, `device_name`, `own_files`, `sound`, `tomorrow`, `shared`; from `spend`, `count` and `main`.

## Verification (after the last edit)
- `pytest test_spend_share.py test_journal_dispatch.py test_page_merge.py`: `261 passed in 437.88s`.
- `python -B forge/tools/ci.py --local --head HEAD`: exit 0 (full log: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11580ZSB-1/ci.log).
- Earlier run with `test_dispatch_line.py`, `test_codex_arm.py`, `test_project.py` added: 495 passed, 1 failed (the time-out row's own wording, fixed; the code under it unchanged since).
- HOME, USERPROFILE and git's global config were a scratch folder in every run of the program and its tests. No loop or process left running.

## Complexity (limit 20)
`spend_share.py`: read_setting 9; Clone.git, Clone.send, main, rounds 7; Clone.take, at_session_start, copy_own, same_place 6; the rest 4 or less. `journal.git_rc` 7, `waited` 3; `child.end` 3, `feed` 2, `run_child` 2.

## Role lines
- carry: L-739ZSB -> none.
- similar: `grep -rnE "taskkill|killpg" forge/tools forge/hooks` -> child.py only; each: changed too (`journal` shares `child.end`).
- similar: `grep -rnE "subprocess\.run\(\[\"git\"|\[\"git\", " forge/tools` -> git calls of ci, carry, codex_arm, landing, mutate_once and others; `spend_share` reuses `git_rc`; `mutate_once` named above.
- similar: `grep -rnE "rmtree|onexc|onerror"` -> the others ignore errors; `drop` differs: read-only git objects must go.
- similar: `grep -rnE "copyfile|shutil\.copy|os\.replace"` -> none copies only changed sound files; `copy_own` reuses `own_files` and `sound`; whole files by `memory.write_atomic`.
- similar: `grep -rnE "token_hex|utcnow|timezone\.utc"` -> other stamps cut at seconds; `utc_now` differs: two sends in one second must differ. No other `token_hex`.
- similar: `grep -rnE "https://\[|insteadOf"` -> `models.UPSTREAM` differs (another address form). Setting: `spend_counts.load` and `DEVICE` reused; `spend_counts.setting` differs (device only, never refuses).
- friction: n/a -- no role calls the tool until N5.
- New config keys: `setting.json` `repository` (no default; the https address the counts go to) and `device` (default: the system's computer name; this computer's folder). `repository` is new; `device` was read by N1.
- Read beyond given: `spend_counts` test helpers, `test_spend.py`, `test_project.py`, `dispatch.py` (mechanism lists), `archive.py` and `session_start.py` (the start line's form), `_io.py`.
- snag: a git-driven test file cannot meet 10 s on this machine -> the limit is broken or rows are cut -> the Lead rules on the limit for this file.
