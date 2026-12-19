# Review t-10603LOQ: package assembler N1 (branch w/t-10600LOQ, head 2b1ddcf3, base 3a764d41)

Spec: forge/specs/20261219-package-assembler-draft.md, node N1 (items 1-13, T1-T4), sections 3 and 5, forks F1 (b), F2 (a), F4 (a), F6 (a), F7 (a); factory/RULES.md.

verdict: fit_with_fixes -- 0 blocking findings, 5 non-blocking fixes (F1-F5), 1 request (R1)

## Verdict lines

- forge/tools/factory_build.py: fit_with_fixes -- items 3-9, 12, 13 as written; refusal detail can split the one refusal line (F2); case-variant reserved part names pass the shape check (F4).
- forge/tests/test_factory_build.py: fit_with_fixes -- T1-T4 present and green; no row for "install --digest exits 0 with not one hex line" (F1); the relative-`<out>` row marked T1 has no row (F5).
- forge/factory-build.json: fit -- `package` key, `suffix`/`exec_bit` on both windows rows; schema unchanged.
- factory/.gitattributes: fit -- two LF lines (od: 41 bytes, `\n` endings), 0 `i/crlf`, START.md now `text: auto`, `eol: lf`.
- forge/mechanisms.json: fit -- two rows, `protects` extended per item 10, detector names the four new tests.
- tests (Q5): fit_with_fixes -- killing power: host_row mutant killed; package_parts exclusion and digest-parse mutants not run (probe cap, runner cannot read a subtests summary: snag below); by reading, the `["bin"]` row would kill the exclusion mutant (code 1 `factory/bin is missing` vs expected 2), and a parse-dropping mutant survives (F1). Expected values come from the spec (each test names its N1 T-item). No duplicate row. Existing file; 9 passed, 27 subtests, 8.61 s.
- deviations (brief): (1) build-failure text without target: accepted -- `build_all` says `<name>: build failed: <detail>` on stderr before the refusal; better than one `<filename>` when several fail; no reader parses `build failed:` (Grep over both draft files: only the section 3 row). (2) exit line is the LAST stderr line: accepted for exit 2 (nothing precedes it, all exit-2 paths raise before `mkdtemp`), but the claim breaks on a multi-line detail (F2). (3) Go detail in brackets: accepted, same F2 caveat. (4) cannot-copy capped at 300: accepted -- `shutil.Error`'s first tuple starts with the source path, within 300 chars for paths under ~280. (5) symlink row asserts only `install`: weak but load-bearing -- `"install"` is also in `str(CalledProcessError)` of any digest failure, yet a `symlinks=False` copy makes the fixture print a digest and exit 0, so the row's code 1 still kills it; real install names the link (spot-check 3); door text: F3. (6) FIFO row guarded by `hasattr(os, "mkfifo")`: accepted. (7) T3 red-before a missing name: a red at name lookup is not a red; I re-measured the assertion's premise on base (spot-check 4): START.md and a craft page `eol: unspecified` -> T3's assertion fails on base. Accepted.
- F7 cost: CONFIG is in `source_hash`, so this diff changes every `-X main.source`; the next `host` rebuilds the local binary and a release ref's tracked binaries would read `different` until rebuilt -- named in F7 (a) "costs a rebuild"; no pinned source hash in forge/tests (Grep `factory\.exe` shape and section 5 premise; `DIGEST1` is N4's).
- one road: fit -- `goos == "windows"` gone from factory_build.py (Grep `goos.{0,6}windows|== "windows"` over forge/tools, tests, hooks, measure/tools: hits only go_checks.py's `check == "windows"` and fixtures; positive control: the same grep hit test_factory_build.py:48); the host found by one reader `host_row`; residual second copies (install_smoke.py `PACKAGE_PARTS`, `parse_digest`, copy loop) are N2's with its DoD Grep.
- factory node: fit -- section 1 carries `project differs:` (factory/.gitattributes, n/a package-internal, with the work_root road) and `free agent: no`; the only `factory/` write is the dotfile.
- VARIETY: fit -- axis 8: a host with no row -> exit 2 with its door (forge build tool, not a project stage); row defaults `suffix` "" and `exec_bit` true live in code by the Lead's F7 (a) call with the spec as carrier (named as a stays-exclusion); no silent default on an unknown host.
- DUPLICATION AND CONSISTENCY: fit -- `parse_digest` is byte-identical to install_smoke.py:33 (AST compare, True), ordered by item 5; install_smoke.py:115-120 copy loop is the second copier until N2; refusal-text builder: one `NO_ROW` constant shared by `host` and `package`, one prefix map in `main`; path resolver: abspath/realpath only in `package` (Grep `copytree` over forge/tools: factory_build.py, go_checks.py (another purpose), install_smoke.py).
- CODE QUALITY: fit_with_fixes -- `package` 38 code lines (243-282), nesting 2, `copy_parts` 14; Lead measured complexity max 13 (main); F2 (`detail` passed raw), F3 ("above" names text that sits in the same line).
- architecture: AR-9 (every refusal names a door: all 22 T2 rows assert `door:`), AR-27/AR-28 (no Go, wrong Go, no row, bad list -> 2): kept. The commit message names no AR-n (R1).
- ratchets: none touched (diff stat: five files, no ratchet data).
- class completeness: walked the shape-check surface (empty, `.`/`..`, separators, duplicates, type, case -> F4), the refusal-text surface (multi-line detail -> F2, cap, door per row -> F3), the digest-run surface (nonzero, empty, junk -> F1), the out-path surface (exists, file parent, missing parent, inside root, relative, space and non-ASCII -> F5 run).
- probe: host_row killed; 2 invalid runs (control unreadable); cap of 3 reached -- see Trail.

## Findings

F1 (fix, non-blocking; forge/tests/test_factory_build.py:38, :243). Section 3 row "`install --digest` exits nonzero or prints not one 64-hex line" (a T2 row by the table's header) has only the nonzero half. The fixture binary prints `"a"*64` or exits 3, no other branch. Input: replace factory_build.py:272's `parse_digest(...)` call with `run(...).stdout.decode().strip()` -> all 9 tests stay green (by reading the fixture; not run, cap) and a junk line would be printed as the digest. Fix: one fixture branch (`FIXTURE_DIGEST_JUNK` -> `echo not-a-digest; exit 0`) and one T2 row -> 1 `expected one 64-digit hex digest`. The spec's T2 list omits it too (failure_class of the gap: spec).

F2 (fix, non-blocking; factory_build.py:258, :273). `detail(exc)` keeps embedded newlines (factory_build.py:24-27 only strips). Input: `go env GOVERSION` failing with two stderr lines `go: a` / `go: b` -> stderr `cannot build here: Go is not the toolchain of factory/go.mod (go: a` then `go: b); door: ...`: the last line no longer starts with the prefix and the one-form contract of section 3 breaks. Same at :273 for a multi-line install stderr. Fix: flatten (`" ".join(detail(exc).split())`) at both sites.

F3 (non-blocking; failure_class spec; factory_build.py:273). Section 3's symlink row prescribes `door: replace the link in factory/<part> by a file`; item 8 gives one generic door; the builder followed item 8. Real output for `craft/link` (spot-check 3 composed with :273): `refused: factory package defect: package unreadable: craft/link: symbolic links and special files are refused; install another approved release (factory install --project <folder> --trust-sha256 <digest>); door: fix what install names above, then rerun` -- install's own door (a person's door) comes first and is wrong for the assembler's user, and "above" points at text in the same line. Proposed: the Lead amends the section 3 row to item 8's text, and the builder words the door `fix what install names, then rerun`; the decision is the Lead's.

F4 (fix, non-blocking; factory_build.py:69). The reserved names are compared case-sensitively. Input: `"package": ["START.md", "Bin"]` on Windows or a default macOS volume -> `factory/Bin` resolves to the git-ignored `factory/bin`; its stale binaries (say a removed target's folder) are copied to `stage/Bin` = `stage/bin`, `build_all` overwrites only the row targets, the stale file ships and is digested. Same for `.GIT`. Fix: compare `p.lower()` against the reserved set; add `["Bin"]` to T2's `bad` list.

F5 (fix, non-blocking; forge/tests/test_factory_build.py:219-232). Section 3's row "`<out>` relative ... works (T1)" has no row; every test passes an absolute path. My real relative run worked (spot-check 2); on Python 3.12 (ci.yml) `mkdtemp` returns an absolute path, so `abspath` at :247 is not load-bearing there and a row would mostly guard older Pythons. Fix: pass `os.path.relpath(second / "pkg2")` in T1's second call, or the Lead drops the "(T1)" mark.

R1 (request). No builder hand-back reached me: the DoD tails, the red-before tail, `similar:`/`friction:`, the RULES pass by heading and the AR-n naming (the commit names none) could not be checked against the diff; the Lead reads them or sends them.

## Seam and class notes

- install_smoke.py:105/122 builds `fb.filename(fb.host_target())` from a bare dict: since F7 (a) a Windows host gets `bin/windows-amd64/factory` with no `.exe` between the N1 and N2 merges. CI runs install-smoke on ubuntu only (ci-jobs.json:9, no runner key), so C12 holds on CI; a hand run on Windows is affected (estimate, not verified on Windows). Owner: N2 item 4.
- install_smoke.py:24, :33 and :115-120 keep the old list, parser and copier -- N2, DoD Grep.
- release.yml:31 calls `build` unchanged; its door string is N3's.
- Snag: forge/tools/mutate_once.py `py_test` summary regex rejects `1 passed, 21 subtests passed in 3.98s` -> any test using `subTest` is unprobeable (control reads `invalid`) -> accept `\d+ subtests \w+` in the summary regex.

## Spot-checks

1. DoD (worktree): `9 passed, 27 subtests passed in 8.61s`; `grep -c i/crlf` -> 0; `git check-attr -a factory/START.md` -> `text: auto`, `eol: lf`. `git ls-files --eol factory`: 201 `i/lf`, 4 `i/none`.
2. Package run (python 3.13.18; Go resolves go1.26.12 inside factory/ by GOTOOLCHAIN auto): `package .../t-10603-1/pkg` exit 0 in 1.5 s, stdout `b00614a1...4f08fa` + one `\n` (od), stderr six `<filename>: built` lines in targets order, `.exe` on both windows rows; tree = .gitattributes, START.md, bin/ (six), craft/, data/; no incoming folder. `pkg/bin/linux-amd64/factory install --digest` from an empty cwd -> the same digest. A relative `"sub pkg"` from `rel ä/` -> exit 0, same digest (two builds byte-stable); again -> `refused: ... exists; door: name a folder that does not exist`, exit 1.
3. A copy of pkg plus `craft/link -> START.md`: real `install --digest` exit 1, stdout empty, stderr the `symbolic links and special files are refused` line (so `detail` gets it).
4. `git check-attr --source 3a764d41 eol text -- factory/START.md factory/craft/bug.md` -> `eol: unspecified`, `text: unspecified` both.
5. Negative greps with controls: listed in the one-road and duplication lines. Stale base: origin/main e0075255 holds 9 commits not in base, none touching the owns or install_smoke.py (`git diff --stat` merge-base..origin/main over them: empty); `base is origin/main: no`.

## Trail

- Read: the brief; draft lines 1-40 index, sections 1, 3, 4 (N1), 5, 6, 7; RULES.md headings and Universality, One action; factory_build.py whole; install_smoke.py:100-125; `git diff 3a764d41..2b1ddcf3` whole; mutate_once.py.
- Probe tree: `git clone --no-hardlinks --branch w/t-10600LOQ` into scratchpad/t-10603-1/tree (head 2b1ddcf3, status empty before and after).
- Mutant 1: `--old '(t["goos"], t["goarch"]) == (pair["goos"], pair["goarch"])' --new 't["goarch"] == pair["goarch"]' --test forge/tests/test_factory_build.py::BuildStory::test_windows_names_from_row_keys` -> control `1 passed in 0.83s`; mutant `AssertionError: Tuples differ: (0, 0) != (2, 2)` at :291, `1 failed in 1.06s`; `outcome: killed`.
- Runs 2 and 3: `--old 'p in ("", ".", "..", ".git", "bin")' --new 'p in ("", ".", "..", ".git")' --test ...::BuildStory::test_package_refusals` -> control `1 passed, 21 subtests passed in 3.98s`, `probe: the selected control test must pass`, `outcome: invalid` (twice; the second run only to read the output). Cap reached; the digest-parse mutant was not run.
- Worktree `git status --porcelain` after all runs: empty.
