# Review t-10623LOQ: package assembler N3 (t-10620LOQ, 96842ee2) and N4 (t-10621LOQ, d844fc81), base 5979e65b

critic t-10623LOQ, 19.12.2026. Specs: forge/specs/20261219-package-assembler-draft.md (N3), forge/specs/20261219-package-assembler-n4-draft.md (N4).

## Verdict

- N3 .github/workflows/release.yml: fit -- items 1-3 match as written; every step fails on an empty or missing input (walk below)
- N3 forge/tools/factory_build.py::build_all door: fit -- item 4 string matches byte for byte; the mode problem keeps its own per-target door (`wrong mode; git update-index --chmod=+x`), so committing an artifact that has lost its modes is still covered
- N3 forge/mechanisms.json release.yml row: fit -- item 5 protects/cost/skip match
- N4 measure/tools/arm.py: blocker -- F1: the package gate resolves the card path one way and the executable resolves it another, so a symlink lets a source tree through
- N4 forge/tests/test_score.py: fit_with_fixes -- F2: the six-target row cannot tell which target ran (mutant survived)
- N4 the 14 cards: fit -- 14 `^factory:` lines, 0 containing `/factory/bin/`; labels and comments follow item 6; F8 (a) holds (see Seam)
- tests (Q5): fit_with_fixes -- 3 mutants: 2 killed, 1 survived (F2); every expected value comes from N4 section 3; no duplicate rows; one table, one world; no red-before line was attached (request R1)
- one road: fit -- every package reaches the arm through `package_parts`/`parse_digest` loaded by path; release.yml reaches the package only through `factory_build.py package`; the compare runner's `bin/linux-amd64` is that job's own `runs-on: ubuntu-latest` condition, not an exclusion. F1 is a hole in this road; it is fixed in this round, not left for later
- factory node: n/a -- neither diff writes a `factory/` file
- DUPLICATION AND CONSISTENCY: F4 (non-blocking) -- `factory_build()` is a second by-path loader beside forge/tools/dispatch.py::hook (dispatch.py, `@functools.lru_cache` + `spec_from_file_location`) and journal.py's hio loader; `splitlines()[-1]` and `PACKAGE_PARTS`: none found in measure/tools (grep; control: `splitlines` gives 7 hits in arm.py)
- CODE QUALITY: fit -- all new functions are under 20 lines and nest at most 2 deep; no dead branch; `package_exe` returns None where spec item 3 says `-> p`, but no caller reads a return value (not a finding)
- VARIETY: fit -- a forge measuring tool; on an unknown top-level name the gate refuses with a door, which is the direction section 1 chose; no silent default
- architecture: fit_with_fixes -- F3: the touched AR-9/AR-27/AR-28 (N4) and COORDINATOR Release (N3) are not named in either commit; the frame's AR-9 claim does not hold for three rows (F5)
- class completeness: path-resolution surface walked (symlinked file, symlinked parent, relative path, `..`, deeper nesting, flat path, root-level path); the workflow artifact steps release.yml upload (build), download (compare) and upload (factory-package) walked; readers of the card `factory:` key are arm.py:798, :901, :903 only
- failure_class: spec -- N4 item 3 prescribes `os.path.abspath`; the builder followed it

## Findings

F1 (blocks merge) measure/tools/arm.py:772 and :788, `p = Path(os.path.abspath(exe))`. factory/cmd/factory/main.go::main runs `filepath.EvalSymlinks(os.Executable())` before `packageRoot`, so the tree Go installs is the one at the resolved path. abspath does not resolve links. Input: a package folder holding START.md, craft/, data/, .gitattributes, with `bin -> <source tree>/bin` (a link). Output: `package_exe` returns with no refusal, while Go sees `realpath` = `<source>/bin/linux-amd64/factory` and its root holds `['RULES.md', 'bin', 'go.mod']` (run in the Trail). The same happens when the executable file itself is a link into `factory/bin/`. That is exactly the G3 acceptance the gate exists to stop, and section 1 says the error must go the other way. Surface: path resolution of the card's `factory:`. Neighbours: a relative `factory:` (an earlier problem, same fix): `os.access`/`package_exe` resolve it against the process cwd, but `sh(..., cwd=work)` resolves it against the work clone, so the gate and the run read two files. `..` and deeper nesting are handled: abspath folds `..`, and `pkg/bin/x/sub/factory` is refused by the `bin` test. Fix: resolve once with `os.path.realpath(card["factory"])` in check_factory/install_factory and pass that one path to `package_exe`, `installed_exe` and every `sh` call; add a row to the T1 table (a `bin` link into a folder holding go.mod -> 2 `is not an assembled package`). Battery: add the row "a link in the last component and in a parent (the gate resolves the path as its consumer does)" to forge/batteries.json `generic`. It exists only under `os-error-text` today.

F2 (fix before merge, not blocking) forge/tests/test_score.py:462 (FAKE `install --project`) and the six-target row of `test_prepare_installs_the_card_target_of_a_package` (:597). Every installed target is a copy of FAKE, so the row cannot tell the card's `linux-amd64/factory` from another target. The mutant at arm.py:789, which picks the first sorted bin folder (`darwin-amd64`), survived 5/5. On a real host a wrong target would fail at exec (`cannot start`), which is a refusal and not a silent pass, so this does not block. Fix: in FAKE, copy `$0` only for the first `$FAKE_BINS` entry and write `exit 9` stubs for the others, or log `$0` and assert `bin/linux-amd64/factory` in the six row.

F3 (not blocking) Neither commit names an AR-n. Commit d844fc81 touches AR-9, AR-27 and AR-28 (N4 section 1; arm.py:764 names only AR-27 in a comment). Commit 96842ee2 touches the COORDINATOR Release invariant "the release artifact is re-digested after download". Fix: the hand-back or landing commit names them.

F4 (not blocking, no change asked) arm.py:752-767 `factory_build()` re-implements the by-path loader forge/tools/dispatch.py::hook. Reusing it would mean loading dispatch.py by path first (C9 forbids `sys.path`), which pulls in a whole tool to save 6 lines, so the local loader is the cheaper road. Recorded as duplication, severity none.

F5 (not blocking, against the spec) N4 section 1 says "AR-9: every refusal row of section 3 names a door". Three rows do not: arm.py:765 `cannot load forge/tools/factory_build.py: %s`, :791 `installed package lacks bin/%s/%s`, and :807 `factory install --digest gave no digest: %s`. The code follows the rows as written, so the frame sentence claims more than the rows deliver. Fix in the fix round: append doors (e.g. `; door: rebuild <copies_root>/packages/<label> with factory_build.py package`; for the loader, `; door: restore forge/tools/factory_build.py`).

R1 (request) The builders' mechanical layer (DoD tails, the N4 red-before line, `similar:`/`friction:`) was not attached to this dispatch. I could not check it and I did not execute it for them. Killing power was judged by the probe below instead.

## Seam and class notes

- Workflow steps, failure modes. Build: `shell: bash` = `-eo pipefail`, so a nonzero `package` fails the step, and an empty stdout is caught downstream. Upload: `if-no-files-found: error`, `include-hidden-files: true` (both uploads). Compare (default `bash -e`, no pipefail): `test -s` stops an empty ubuntu digest; `diff -qr` exits 2 on a missing build-windows-latest and names an empty or CRLF windows digest.txt; an empty targets.sha256 makes `sha256sum --check` exit 1; an empty `$f` makes `printf >> "control/"` fail; a missing `$x` fails `chmod`; a nonzero `install --digest` fails the step; `cmp` closes the shape. Quoting: every variable expansion in a shell line is quoted. No step passes on an empty file or a missing artifact.
- Positive control: after N3 the first sorted file is `./digest.txt`, so the appended byte lands there and no longer in a binary. It still proves `sha256sum --check` is not blind. Not a finding.
- Windows leg: `"$RUNNER_TEMP/release"` with a backslash drive path under Git bash, and N1's `stdout.reconfigure(newline="\n")` (factory_build.py:331): estimate, not verified. The Lead's release.yml run measures both (non-goal of this review).
- Seam with the Lead: COORDINATOR Measuring runs at 5979e65b still prescribes `factory_build.py host` (COORDINATOR.md, Measuring runs). The cards now name packages, so item 7 must land with N4 or the two texts contradict.
- F8: the eight worktree cards (U, U3, road x3 -> t-10353PGG; U3/selfcheck -> t-10359PGG; S-before; S-after) name trees that are absent on this host (`ls /home/user/wt`: dash-int, t-10618..t-10621LOQ only) and, per spec section 2, heads before N1. `/home/user/mybooks-runs/packages` is absent as well. `check_factory` refuses every one of them as "not an executable" before any clone. That is the refusal direction F8 (a) chose, and it is no regression, because the old paths were absent too.
- The new test's asserts branch on `frag`/`pre`/`edit`. That is acceptable for one table; the file budget is unchanged (one world).

## Spot-checks

- N1 is in base: factory_build.py:54 `PackageRefused`, :67 `parse_digest`, :80 `package_parts`, :17 `CONFIG`, :303 `package` action.
- Readers of the card `factory:` key: grep `\[.factory.\]|get\(.factory.\)` -i over forge/tools, forge/hooks, forge/tests, measure -> arm.py:798, :901, :903 (positive control: those hits) plus test lines.
- Artifact names: grep -i `factory-bin|factory-package` in the N3 tree outside logs/archive -> release.yml:76 and mechanisms.json only (plus records); the old door text survives only in spec prose (part2), which is a record.
- Cyrillic and CRLF: 0 in both commit messages and the added lines (python regex, control `контроль` -> True); 0 CRLF in both diffs.

## Trail

Read: the brief; both drafts (N3 node, Revision r3, contract; N4 whole); both diffs; release.yml whole (N3 tree); factory_build.py 50-100, 205-242, 258-331; arm.py prepare, arm_places, sh, check_factory; dispatch.py::hook; main.go packageRoot/main; test_score.py diff.
Control: `git status --porcelain` empty in both trees. DoD in t-10621LOQ: `237 passed in 27.81s`.
Probe (all `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10621LOQ --target measure/tools/arm.py --test forge/tests/test_score.py::test_prepare_installs_the_card_target_of_a_package`; control `5 passed` each time):
- M1 `if extra:` -> `if False:`: `1 failed, 4 passed` [gomod row], outcome: killed
- M2 `digest = fb.parse_digest(out)` -> last-line read: `1 failed, 4 passed` [noise row], outcome: killed
- M3 installed_exe picks `sorted(os.listdir(bin))[0]`: `5 passed`, outcome: survived (F2)
After: `git status --porcelain` empty.
F1 witness (scratchpad/t-10623LOQ-1, a pure call, no tree touched): `gate: None`; `realpath: .../src/bin/linux-amd64/factory`; `root Go sees: ['RULES.md', 'bin', 'go.mod']`; control `package_exe(<src exe>)` -> `card factory: .../src is not an assembled ...`.
