# t-11067XHI: critic on "the tests row over the runner's cores" (L-662XHI, L-663XHI), base 0d7203f0, head 2ad7cf47

verdict: fit_with_fixes -- 0 blocking, 4 fixes. No timing of git's end was found that gives a clean result or loses the refusal. The CRAP list of the pull request's own run differs from the serial one only in the function this diff changes.

- forge/hooks/secret_scan.py::blob_answer: fit_with_fixes -- the invariant holds on E1 to E4; two of its arms have no test row and no line saying so (F3)
- forge/tests/test_hooks.py: fit -- the new row kills both mutants of the new refusal
- forge/tests/test_trap_scan.py: fit -- `tree()` is whole; the cause is removed for this file only (F1)
- forge/tests/test_start_cloud.py, test_start_tools.py: fit -- `T0` reset and restored; tests of the spent budget untouched
- forge/ci-jobs.json: fit -- only the `tests` command changed; it makes one unguarded copy in another test racy (F2)
- forge/ci-requirements.txt: fit -- exact pin, as the lines around it
- forge/mechanisms.json: fit -- command and seconds match the row and the table; the pull request's run took 132.1 s, inside "88 to 133 s"
- probe: 3 runs, 2 killed, 1 survived (F3)

## Findings

F1. Not blocking; fix this round, or a node with an id. **The cause of T1 is live in four more fixtures.** They commit and then copy the `.git` folder. The runner has git 2.56.1. If the background maintenance lock is listed and then gone before it is copied, `shutil.copytree` raises.
- Input -> output: `objects/maintenance.lock` removed between listing and copy gives `shutil.Error: ... [Errno 2] No such file or directory: .../maintenance.lock` (reproduced with a copy function that removes it).
- Places:
  - forge/tests/test_codex_arm.py::template (copied by `World`)
  - forge/tests/test_dispatch_checks.py::tpl (copied by `go`)
  - forge/tests/test_worklist.py::git_template (copied by `repo`, and again through `_SHARED["base_red"]`)
  - forge/tests/test_dispatch_paths.py::repo (copied by `made`)
- The race does not need workers, so it is older than this diff. It was not seen in any run given to me.
- Fix: set `maintenance.auto=false` in each repository right after its `init`, before its first commit. The copies carry the config.
- Statement 3a asked for this enumeration (sweep (a)); the hand-back table does not show it.

F2. Not blocking; fix before merge (one line). **forge/tests/test_factory_build.py::BuildStory.setUp copies the live `forge/hooks` without skipping `__pycache__`.**
- The row's `-B` does not reach the workers: `execnet/gateway_io.py::popen_args` adds `-B` only when the spec asks for it, and xdist 3.9.0 never does (0 hits for `dont_write_bytecode` in its source). Workers therefore write bytecode into the checkout.
- Python writes a `.pyc` under a temporary name and renames it. A temporary name listed and gone before the copy gives the same `shutil.Error` as F1. Before this diff the one pytest process ran with `-B`.
- The window is small: every worker imports the test modules at collection, before tests run. By reading, not reproduced.
- Fix: `ignore=shutil.ignore_patterns("__pycache__")` on that call, as test_hooks.py, test_dispatch_line.py, test_ratchets_root.py and test_worklist.py already do for the same kind of copy.

F3. Not blocking. **E4 and the `EINVAL` arm have no row.** The mutant that never re-raises survives, and the pull request's run shows `blob_answer` at 93.3% coverage.
- The branch has 9 test lines against 11 changed code and config lines, so a row does not fit TESTING.md item 5.
- Fix: the record of t-11067XHI gets the line `tests not written: another OSError at the write, and EINVAL -- over budget`. My stub run below is the witness for both on this host.

F4. Not blocking. **The merge commit 2ad7cf47 says "a merge of two reviewed branches".** This verdict is the first review of them. Fix: the pull request text says the review came after the merge, and names this file. No history rewrite.

## The four questions

1. Statement 3b: **fit.**
   - Before the id: the write or flush raises, stdout is empty, `communicate()` closes the input and waits, git's words are read. Refusal in git's words.
   - While: a child that shut its input and output and wrote its words 0.5 s later is still quoted whole, so the wait does its job.
   - After: the write succeeds, stdout ends, same refusal. Between two ids: the first blob is answered, the second is refused in git's words.
   - Size mismatch: refused with git's words, or with the head line when git said nothing. Silent end: `no answer for <sha>`.
   - `communicate()` on a broken input: the POSIX path ignores `BrokenPipeError` at its flush and at its close, and the input is closed after it. The close in `__exit__` then does nothing (E2).
   - A refusal cannot turn clean: after a failed write only a whole `<sha> blob <size>` answer returns data, and git answers only ids it has read.
   - `EINVAL`: right as written. `subprocess._stdin_write` treats the same errno as Windows' broken pipe, at write and at close, and Windows' `communicate()` goes through it. By reading and by a stub here; not run on Windows.
2. Statement 3a: **fit.**
   - T1 removes the cause, for the fixture's commits and for `arm.squash` in the same repository; no path left out (E5).
   - T2 and T3: `monkeypatch` restores `T0`. The only callers of `sst.run` in forge/tests are test_hooks.py::test_session_start_f3_f4_f6 (already patched) and the repaired test (E6).
   - Same two causes elsewhere: `T0`: none left. `.git` read while maintenance runs: F1. test_dispatch_line.py::test_header_is_stored_and_reprinted also lists a tree with `.git`, but its fixture makes no commit.
3. Statement 3c: **fit.**
   - E7: `local`, `group` and `feed` unchanged. A missing plugin is a pytest usage error, red (by reading).
   - E8: `write_rc` has `patch = subprocess`; workers start through `subprocess`, and `after` combines. Nothing in `ci.py` depends on the number of processes.
   - Measured: serial job 159954603287 against the pull request's job 159963722391, 1858 lines each, one differing line, `blob_answer` (8 / 100.0% to 11 / 93.3%), the function the diff changed.
   - Residual: xdist kills a worker that has not ended 10 s after the tests (`EXIT_TIMEOUT`), and its coverage would be lost. Coverage then falls, so the CRAP numbers rise: the error is towards red.
4. Known and undecided:
   - `archive.py::pmap`: does not block this merge, but give it a node. Forking a threaded worker can deadlock, and a hang would hold the job up to its 60-minute limit. The candidate is a `spawn` context in `pmap`; measure coverage and Windows behaviour first.
   - `apply_limits`: harmless today. forge/limits.json equals `_io.py::DEFAULTS` key by key, so the rebinding changes no value, and every test that sets one of the five uses `monkeypatch`. It becomes order-dependent the day the two differ; no change asked now.

## Standing questions

- Q1 spec fit: fit -- Statements 3a, 3b, 3c as written; the report of sweep (a) is missing (F1).
- Q2 silent points: fit -- an unknown `OSError` propagates to `blobs`, which refuses.
- Q3 seams: fit -- additive and local.
- class completeness (Q4): walked: git's end (before, while, after, between ids, silent), answer shape (short, missing, whole), error kind (broken pipe, EINVAL, other), test globals, `.git` readers, copies of live folders. Open: F1, F2.
- Other git batch children: `rule_cuts.py::batch` and `secret_scan.py::git` use `subprocess.run(input=...)`, which ignores a broken pipe itself. No other `stdin.write` in forge/hooks or forge/tools. Outside them, measure/free-path/road/stages.py::launch writes to a child unguarded; it raises, never passes. Named only.
- Tests (Q5): fit_with_fixes -- the expected value comes from Statement 3b; red before by the right assertion; no duplicate row; no new file. F3.
- DUPLICATION AND CONSISTENCY (Q6): none found: `BrokenPipe|EINVAL|Errno 32` grepped over forge/hooks and forge/tools, one hit, this one.
- CODE QUALITY (Q7): none found: `blob_answer` is 18 lines, nesting 2; both comments are true to the code.
- Q8 hygiene: fit -- 0 CR and no Cyrillic in the diff.
- Q9 ratchets: none raised.
- Architecture (Q10): fit -- AR-27/28 (an unknown never passes) bears on the scanner and holds. No commit names it; none is changed.
- VARIETY: fit -- an unknown write error refuses with its own text.
- Role judgment in code (Q11): none.
- One road (Q12): fit -- one job row, one requirements file, one scanner.
- Factory node: not one; nothing under `factory/` changes.
- otherwise: write error neither broken pipe nor EINVAL -> refused; git silent -> refused, naming the id; runner with another core count -> `auto` follows it; plugin absent -> red; a worker that dies -> its test fails, red (by reading).
- `similar:` / `friction:` lines: not in the hand-back table I was given; not checked.
- replacement texts: F1, F2, F3 re-read; not re-read: none. F1 and F2 were not run.

## Trail

Read: the whole diff; the decisions file from "Card 1" to its end; secret_scan.py `blob_answer` to `scan`; crap_ratchet.py `tests_command` to `basis`; ci.py to `open_feeds`; session_start.py `T0`, `spent`, `room`, `apply_limits`, `run`; the fixtures named above; Python 3.12.3 `subprocess` (`__exit__`, `communicate`, `_communicate`, `_stdin_write`); pytest-xdist 3.9.0 and execnet 2.1.2, unpacked in my scratch folder for reading, not installed.

Control runs, worktree clean before and after:
- test_hooks.py `-k 'scan or secret or pre_push'`: `56 passed, 337 deselected in 12.79s`
- test_trap_scan.py, test_start_cloud.py, test_start_tools.py: `124 passed in 32.58s`

Probes (`mutate_once.py --root /home/user/wt/t-11068XHI`, test `test_scan_one_process_for_odd_blobs`; green control `1 passed`):
1. `p.communicate()` dropped: `outcome: killed`, `Actual message: 'git failed: [Errno 32] Broken pipe'`
2. every write error re-raised: `outcome: killed`, same message
3. no write error re-raised: `outcome: survived` (F3)

Scenarios on the real `blobs`, with stand-in children:
```
before the id                      Cannot: git cat-file failed: fatal: w
while: stdin shut, words 0.5s later Cannot: git cat-file failed: fatal: late
after the id                       Cannot: git cat-file failed: fatal: w
silent end before / after          Cannot: git cat-file failed: no answer for 111...
dies between two ids  answered=1   Cannot: git cat-file failed: fatal: two
size short, words                  Cannot: git cat-file failed: fatal: cut
size short, silent                 Cannot: git cat-file failed: 1 blob 10
missing, child alive               Cannot: git cat-file failed: 111... missing
EINVAL stub, git gone              Cannot: git cat-file failed: fatal: w
ENOSPC stub                        Cannot: git failed: [Errno 28] No space left on device
healthy two           answered=2   CLEAN
real git outside a repository, 100 times: 100 x "fatal: not a git repository"
```

CI: run 51744726228 on 2ad7cf47, every job and `all-green` success; suite: `3712 passed, 8 warnings, 35 subtests passed in 131.44s`, `ok   tests  132.1 s`, `ok   crap  1.2 s`. The warnings pytest prints are the `fork()` ones of two tests in test_archive.py.
