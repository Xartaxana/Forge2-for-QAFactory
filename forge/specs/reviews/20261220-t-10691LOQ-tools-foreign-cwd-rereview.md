# Re-review t-10698LOQ: builder t-10691LOQ round 3, measuring tools refuse a foreign cwd (L-538LOQ)

Reviewed head dc5e539e on w/t-10691LOQ. The fix diff is fd3174bd..dc5e539e: ratchets.py, go_checks.py, refs.py, install_smoke.py, factory_build.py, measure/tools/price.py, batteries.json and test_ratchets_root.py. It is judged against verdict t-10693LOQ. I am the critic tier, so every fix below is a proposal and the decision is the Lead's. The builder's claims were read only in the Lead's copy (t-10698LOQ-handback.md). The full hand-back was not read.

## Verdict lines

- F1: fixed -- ratchets.py::checked_root asks git through journal.git_text, so GIT_* is dropped and the answer is decoded as UTF-8 with replacement. Measured: an own `т-repo` checkout under LC_ALL=C PYTHONUTF8=0 PYTHONCOERCECLOCALE=0 gives `cannot judge: forge/budgets.json` with exit 2 and no Traceback. GIT_DIR inherited with a subfolder cwd passes. The new rows fail at fd3174bd.
- F2: fixed -- root_of passes `bool(args.root)`. The row `size_ratchet.py --root=` from a foreign cwd is refused, and the same row fails at fd3174bd.
- F3: fixed -- every row the verdict named is there: suppress and vulture with `--update --record W-1`, the symlink, GIT_DIR, `--root=`, and the non-ASCII checkout under both locales. There is one module-scoped world, and the unread monkeypatch is gone. Red-before reproduced: `7 failed, 28 passed`.
- F4: fixed -- go_checks.run and refs.main call `ratchets.root_of(a)`.
- F5: fixed in the Lead's ruled scope -- install_smoke and factory_build `build|host|check` are refused on the script road, and price `check` is refused in dispatch. The carry/words/worklist/landing check modes are the dispatch's non-goal. batteries.json gains `git-child` and `child-output`. The per-tool lines for seeded, band, arm and chat_gateway are in the hand-back, which I did not read.
- forge/tools/ratchets.py: fit_with_fixes -- N1: the refusal's door names `forge/tools/<tool>`, which is wrong for price.
- forge/tools/go_checks.py, refs.py: fit -- one-line calls to root_of.
- forge/tools/install_smoke.py, factory_build.py, measure/tools/price.py: fit -- each makes one checked_root call before any read of ROOT.
- forge/batteries.json: fit -- valid JSON with 8 kinds, the same `rows`/`cases` shape, reachable through `dispatch.py new --input <kind>` (dispatch.py::battery_problems).
- forge/tests/test_ratchets_root.py: fit_with_fixes -- N2: the `host` and `build` refusals have no row, and a probe survived.
- tests (Q5): fit_with_fixes -- N2. Expected values come from the dispatch edges (the file's comment). There is one table and one world. No duplicate rows: the two install_smoke PASS rows are no-git and git-without-Go, and the two price PASS rows are own subfolder and no repo. 35 rows ran in 2.29 s, under the 10 s budget for a new file.
- deviation `U+FFFD in top` / `ValueError` pass: fit -- this is the brief's edge "git output undecodable in the locale -> passes". The limit is named in the Seam notes.
- deviation `__main__` placement (install_smoke, factory_build): fit -- see the Seam notes.
- snag crap_ratchet.write_rc: real and reproduced. This round reaches it only through its new PASS rows (cwd `forge`, `measure`), and it shields them by dropping COVERAGE_PROCESS_CONFIG, so the crap job is not made red. The builder's proposed fix (absolute `source` paths) does not work: measured, it still gives `No source for code: 'board/answers.py'`. A fix that works is in reach but outside this round's owns: P1 below.
- one road: fit -- one refusal (ratchets.checked_root) for every tool. No language, project or harness name is in the diff.
- factory node: n/a -- forge tools only, nothing under factory/.
- DUPLICATION AND CONSISTENCY: fit -- the F1 runner copy and the F4 default copies are gone. Grep: `checked_root(` outside tests gives 5 hits: the def plus 4 call sites (ratchets.root_of, install_smoke, factory_build, price). `subprocess.run(["git", "rev-parse"` in forge/tools and measure/tools gives 0 hits. The positive control, `git_text(` in the same scope, gives a hit in ratchets.py:98.
- CODE QUALITY: fit -- checked_root is 17 lines with nesting 2, and its docstring claims no more than the body does. The new crap is 7.8 by the builder's 3.12 venv against a limit of 20 (complexity 7 is in the builder's crap.txt; I did not re-measure the figure).
- VARIETY: fit -- an undecodable or unencodable git answer gives a pass, not a Traceback (exit 1). The control row is measured below.
- architecture: fit_with_fixes -- the exit invariant holds: the refusal exits 2, and the F1 exit-1 crash is gone. N3 (does not block): the commit still names no AR-n.
- ratchet rows: none -- no ratchet list or budget is touched.
- class completeness: fit -- F1(b)'s GIT_* siblings outside owns go to proposed node P2 (forge/hooks/session_start.py::git_run, forge/tools/mutate_once.py::git). forge/hooks/secret_scan.py::git already scrubs (HIO.genv).
- probe: 3 runs -- 2 killed, 1 survived (Trail T5).

Overall: fit_with_fixes, 0 blocking. N1 and N2 are fixes before merge.

## Findings

**N1 -- fix before merge. forge/tools/ratchets.py:103 (checked_root's refusal text).** Input: `measure/tools/price.py check --base HEAD` from a cwd in another checkout. Output (measured): `refused: ... run python -B forge/tools/<tool> from inside <top>`. price lives under measure/tools, so the door names a path that does not exist. This round made it reachable by sending price through checked_root. Fix: say `run this tool from inside %s`, or name `os.path.relpath(os.path.abspath(sys.argv[0]), ROOT)`.

**N2 -- fix before merge. forge/tests/test_ratchets_root.py:13 (REFUSED) against factory_build.py:332.** Probe P-b dropped `["host"]` from the argv tuple: `35 passed`, outcome survived. `build` is the same: only `check` has a row. The Lead's ruling names all three modes, and a `build` from a foreign cwd writes this copy's binaries silently, which is the L-538LOQ class. Fix: add the rows `factory_build.py host` and `factory_build.py build` to REFUSED with env `{"PATH": "{own}/forge"}` (git, no Go). A broken refusal then fails with `cannot judge` and cannot build. Each row costs about 0.08 s.

**N3 -- does not block. The commit dc5e539e.** It says `axis 1: covered` but names no AR-n. The round sets a pass on an undecodable or unencodable toplevel. AR-27/AR-28 ("an unknown never passes", cited by landing.py's exits) reads the other way. The brief ruled pass, consistent with "no git / outside a repo passes" since round 1. Fix: name the invariant and the ruling in the hand-back or the merge commit. Whether AR-27/AR-28 should apply here is the Lead's decision.

**Proposed nodes (the Lead opens the ids):**
- P1, crap_ratchet.py::write_rc. `relative_files = True` records a measured child's files relative to the child's cwd. Any test child whose cwd is a subfolder of ROOT then breaks `coverage json` with `No source for code`. Measured in a 3-file model with the builder's venv (coverage 7.17.5): cwd=forge with relative `source` fails, absolute `source` also fails, cwd=ROOT works, and `relative_files = False` works with cwd=forge. read_cov already maps absolute keys (crap_ratchet.py::cov_key). Why relative_files was set is unknown (estimate, not verified: no Windows or combine-across-trees run measured). When P1 lands, the `measured` toggle in test_ratchets_root.py::run goes with it.
- P2, GIT_* inherited: session_start.py::git_run and mutate_once.py::git run git with the full environment. They were reported by the builder and confirmed by reading. Reach is low: neither runs inside a git hook.

## Seam and class notes

- The limit of the F1 pass, measured. A foreign checkout at a non-ASCII path, under a Python forced to ASCII (C locale with PYTHONCOERCECLOCALE=0 and PYTHONUTF8=0), is not refused. The tool exits 0 and measures its own copy. The same cwd under UTF-8 is refused (exit 2). A path holding a byte that is not UTF-8 passes under every locale (U+FFFD). Python 3.7+ coerces the C locale by default and Windows uses a UTF-8 fs encoding, so both cases need an explicit opt-out or a non-UTF-8 path. Closing the gap needs a bytes-level comparison, and journal has no bytes runner, so it would be a second runner. Leaving it is the right call.
- `__main__` placement: `from forge.tools import ratchets` cannot import `ci`/`words`, which is the builder's claim and matches ratchets.py:21-22 (top-level `import ci`, `import words`). The in-process roads (test_factory_build.py and test_install_smoke.py call main(); arm.py loads factory_build by path and does not call main) skip the refusal and pass their own mocked roots. The CLI roads are guarded: the ci-jobs rows `install-smoke`, `install-smoke-windows` and `factory-build`. release.yml runs `package`, which is not one of the ruled modes. install-smoke-windows now imports ratchets, ci, words and journal on Windows. journal picks msvcrt/fcntl (journal.py:31-36). Not measured on Windows.
- checked_root compares with ratchets.ROOT (abspath); factory_build.ROOT is resolve(). The value is only returned, and the comparison realpaths both sides.
- Hygiene: all touched files are i/lf w/lf, and the diff has 0 Cyrillic characters (control: 8 of 8 counted in `контроль`). The test builds its paths with `chr(0x442)`.

## Spot-checks

- "red-before on fd3174bd: 7 failed, 28 passed": reproduced (T3). The 7 failures are install_smoke, factory_build and price refused, `--root=`, GIT_DIR, and own under both locales.
- "Five probes, all killed": I did not re-run them. My P-a (ValueError) and P-c (U+FFFD) killed. The verdict's old M1 (suppress update path) and M2 (realpath) now have rows: REFUSED holds `--update --record W-1` for suppress and vulture, and PASS holds `{out}/link/...`.
- "git_text alone crashed in realpath under LC_ALL=C": consistent. Under that locale, the own row `{own}` has non-ASCII bytes, and with `except OSError` P-a fails exactly that row (T5).
- ci.py runs with cwd=ROOT and is never refused: `size` and `rates` are ok, and the wt's ci.py run from the main cwd passes `refs` (T4).
- Branch not pushed: `git ls-remote origin refs/heads/w/t-10691LOQ` printed nothing. The control `refs/heads/main` gives 72b64a1d. There is no CI run, so the ratchets (crap included) are unread. The base fd3174bd chain sits on ed70127a, not origin/main 72b64a1d.

## Trail

Read: the brief, verdict t-10693LOQ, the r3 brief, the Lead's copy of the claims; `git diff fd3174bd..dc5e539e`; test_ratchets_root.py at both heads; ratchets.py:88-110; journal.py::git_rc, git_text; crap_ratchet.py::write_rc, run_coverage, read_cov; dispatch.py::catalogue, battery_problems; factory_build/install_smoke/price imports and callers; session_start.py::git_run; secret_scan.py::git; the builder's crap.txt.

T1 `git worktree add --detach .../t-10698LOQ-1/wt dc5e539e` and `.../base fd3174bd`; porcelain is empty in wt. Both were removed at the end (`git worktree list | grep -c t-10698LOQ` -> 0). The builder's tree was untouched: porcelain 0, HEAD dc5e539e.
T2 (wt) `python -B -m pytest -q -p no:cacheprovider --durations=3 forge/tests/test_ratchets_root.py` -> `35 passed in 2.29s`, slowest 0.08 s.
T3 (base, the r3 test copied by `git show dc5e539e:...`) -> `7 failed, 28 passed in 3.39s`. One of them shows `UnicodeDecodeError ... 'ascii' codec can't decode byte 0xd1` in the fd3174bd checked_root.
T4 (wt) `ci.py --local --only size --head HEAD` -> `ok   size` exit=0; `--only rates` -> `rates: append-only holds`, `ok   rates` exit=0. From the main cwd, the wt's ci.py `--only refs` -> `ok   refs` exit=0.
Hand row, a copy of the wt's forge/tools at `.../t-10698LOQ-1/т-repo` plus `git init`: own cwd and own/forge, C locale -> `cannot judge: forge/budgets.json: absent or unreadable` exit=2 (twice); own/forge UTF-8 -> the same, exit=2; own/forge with GIT_DIR=wt/.git -> the same, exit=2; wt's size_ratchet from т-repo/forge, C locale -> `tests: 25239 lines ...` exit=0 (the limit); the same under UTF-8 -> `refused: ... the cwd is in .../т-repo` exit=2; wt price check from т-repo -> the refusal with the door `forge/tools/<tool>` exit=2 (N1); wt factory_build host -> refused exit=2.
T5 probes, `python -B forge/tools/mutate_once.py --root .../t-10698LOQ-1/wt --test forge/tests/test_ratchets_root.py::test_refused_only_from_a_foreign_cwd_naming_both_roots`, porcelain 0 before and after each, control green in T2:
- P-a ratchets.py `except (OSError, ValueError):` -> `except OSError:`: `1 failed, 34 passed` (an AssertionError on `{own}...-env34`), outcome: killed.
- P-b factory_build.py `(["build"], ["host"], ["check"])` -> `(["build"], ["check"])`: `35 passed`, outcome: survived (N2).
- P-c ratchets.py `norm(top) == norm(ROOT) or chr(0xFFFD) in top:` -> `norm(top) == norm(ROOT):`: `1 failed, 34 passed` (`{own}...-env33`), outcome: killed.
T6 snag model in `.../t-10698LOQ-1/cov` (R/forge/{tools,board}, one test spawning a child; rc as write_rc; builder's venv coverage 7.17.5): relative source with cwd=forge -> `No source for code: 'board/answers.py'`; cwd=. -> `Wrote JSON report`, files `forge/board/answers.py, forge/tools/tool.py`; absolute source with cwd=forge -> `No source for code`; `relative_files = False` with cwd=forge -> `Wrote JSON report`, the same two files.
Greps: `rev-parse.*show-toplevel` readers in forge/tools and forge/hooks (5: mutate_once, ratchets, _io, session_start, secret_scan); GIT_* scrub in secret_scan (HIO.genv) and none in mutate_once or session_start::git_run; `batteries` in test_dispatch_checks (no pin of the kind set); commit body (no AR-n).
probe: 3 runs -- 2 killed, 1 survived.
