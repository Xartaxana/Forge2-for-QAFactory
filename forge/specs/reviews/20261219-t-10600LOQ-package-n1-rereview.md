# Re-review t-10605LOQ: package assembler N1 fix round (branch w/t-10600LOQ, 2b1ddcf3..a544a2ce)

Scope: the fix diff only (4 files, +46 -11), against the first verdict forge/specs/reviews/20261219-t-10600LOQ-package-n1-review.md (F1-F5, the mutate_once snag). Spec: forge/specs/20261219-package-assembler-draft.md section 3.

verdict: fit_with_fixes -- 0 blocking findings, 7 non-blocking fixes (G1-G7)

## Verdict lines

- F1 (junk digest row): fixed -- fixture branch `FIXTURE_DIGEST_JUNK` (echo not-a-digest; exit 0) and a T2 row -> 1 `expected one 64-digit hex digest`; the digest-parse mutant is killed by exactly that row (Trail, mutant 2).
- F2 (flat): fixed -- `flat(exc)` = `" ".join(detail(exc).split())` at both sites (factory_build.py:263, :278); it keeps every non-blank token in order and only collapses whitespace runs, so every detail word stays; row `FIXTURE_GO_FAIL` -> 2 with `go: a go: b` and the last-line prefix assert kills a revert at :263 (by trace). The :278 site has no killing row (G2). Sibling raw texts in the same refusal form remain (G1).
- F3 (one door per install failure): fixed -- :278 cuts install's own `; install another approved release (...)` and picks one door: the section 3 symlink door when install's text says `symbolic links and special files are refused`, else `fix what install names, then rerun`. Real run (spot-check 1): exactly one `door:`, install's door gone. No `door:` text in factory/tools/install/*.go or local/refusal.go (Grep; positive control: the same grep hit record/fields.go:146), so the split leaves one door on every install text. The spec row still says `... names above, then rerun` (G5).
- F4 (case-folded parts): fixed for case -- `p.lower()` against the reserved set; rows `["Bin"]`, `[".GIT"]` added; mutant 1 killed by `["bin"]` and `["Bin"]`. Sibling axes of the same surface left open (G3).
- F5 (relative out row): fixed in part -- T1's second call now passes `os.path.relpath(second / "pkg2")`; the row asserts exit 0 and an absence only, so it does not show the tree landed there (G4).
- snag (mutate_once py_test): fixed -- the new summary regex is a strict superset of the old one (only an optional `subtests ` before the word), so a plain summary is judged as before (old rows green: 28 passed); counts are summed per word. Summing vs the old overwrite gives the same outcome on every summary pytest prints (it prints no zero count, and every decision is `>= 1` / nonzero) -- an equivalent change, needs no row. Real pytest 9.1.1 summaries judged in this review: `1 passed, 25 subtests passed`, `2 failed, 1 passed, 23 subtests passed`, `19 failed, 7 subtests passed` (all three -> control pass / outcome killed). Siblings: `py_test` has no caller outside mutate_once.py, and no other pytest-summary reader exists in forge/tools, forge/hooks, measure/tools, .github (Grep `"(passed|failed)"|[0-9]+? (passed|failed)|subtests`, positive control: hits mutate_once.py:72-83).
- tests (Q5): fit_with_fixes -- killing power: package_parts exclusion mutant killed, digest-parse mutant killed (the two the first review could not run); the door-choice branch and the :278 `flat`/split have no third run (cap), by trace the symlink row's `replace the link` text kills a dropped branch, but nothing kills a reverted split or flat at :278 (G2). Expected values: spec section 3 rows and the first verdict. No duplicate row (new rows: junk, go-fail, Bin, .GIT, relative, door count, subtests summary). The new mutate_once row's failing summary form `1 subtests failed` is not what pytest 9.1.1 prints (it counts failed subtests under `failed`, Trail mutant 1), but the regex judges both forms; not a finding.
- one road: fit -- no language/project/case branch added; the door choice reads install's own text (data shape), one road for every host.
- factory node: fit -- no `factory/` write in the fix diff.
- VARIETY: fit -- an unknown install text falls to the generic door, still exit 1 with one door; no silent default, no hand-off.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `flat` is new; the same idiom stands inline at size_ratchet.py:91 and journal.py:506 (no shared helper to reuse; not a finding). factory_build.py:278-279 is a second reader of the Go texts tree.go:25 and local/refusal.go:27, and the test fixture (test_factory_build.py:41) holds a third copy, so a Go wording drift keeps the fixture green (G6). Refusal-text builder: one `PackageRefused` -> `main` prefix map, unchanged. Path resolver: unchanged.
- CODE QUALITY: fit -- `package` 41 lines (248-288), nesting 2; `flat` 2 lines; no dead branch; names true.
- architecture: AR-9 (every refusal names a door) touched by the door choice and kept (one door per refusal, real run); the fix commit names no AR-n (G7). AR-27/AR-28 untouched.
- ratchets: none touched (diff stat: 4 files, no ratchet data).
- hygiene: the diff and the commit message hold 0 Cyrillic (python count; positive control on a Cyrillic word: 8); both tools ASCII.
- class completeness: walked F2's surface (raw text inside a one-line refusal: install stderr, go stderr, OSError str, shutil.Error str, user-typed `<out>` -> G1), F4's surface (name aliasing on the host fs: case, trailing dot/space, duplicate under case-fold -> G3), F3's surface (install texts with and without own door, unknown text -> generic door, special files reach copy_parts first), the summary-regex surface (plain, subtests passed, subtests failed under `failed`, mixed).
- probe: 2 killed (exclusion, digest parse) plus 1 rerun of mutant 2 to read its outcome line (cap of 3 reached); worktree clean before and after.

## Findings

G1 (fix, non-blocking; forge/tools/factory_build.py:252, :254, :257, :269, :284). F2's sibling in the same artifact: `str(out)` / `str(out.parent)` enter the one-line refusal raw. Input (run, spot-check 2): an existing `<out>` named `nl<LF>x` -> stderr `refused: .../nl` then `x exists; door: name a folder that does not exist`, so the last line does not start with `refused:` and section 3's one-form contract breaks the same way F2 did. OSError/shutil.Error strings are safe (they repr the filenames). Fix: escape CR/LF in the path once (e.g. `.replace("\n", "\\n")`), never `flat` (it would mis-name the path).

G2 (fix, non-blocking; forge/tests/test_factory_build.py:41, :245). No row kills a revert of `flat` or of the `; install another approved release` split at factory_build.py:278: the fixture's link stderr is one line, and `count("door: ") == 1` cannot see install's door (it carries no `door:`). Trace: revert the split -> err holds `...refused; install another approved release (x); door: replace the link...` -> all asserts pass. Fix: give the fixture's link stderr a second line and assert `"install another approved release" not in result.err` on that row.

G3 (fix, non-blocking; forge/tools/factory_build.py:74, :76). F4's sibling axes on the same surface: (a) Win32 drops a trailing dot or space from a name, so `["bin."]` or `["bin "]` reaches `factory/bin` on Windows, the defect F4 named (estimate, not verified on Windows); (b) the duplicate check is case-sensitive, so `["data", "Data"]` on a case-insensitive volume exits 1 `cannot copy factory/Data` (copytree onto an existing dir) instead of 2 `holds a duplicate` (estimate, not verified). Fix: normalise once, `p.lower().rstrip(". ")`, and use it for both the reserved and the duplicate check; rows `["bin."]`, `["data", "Data"]`.

G4 (fix, non-blocking; forge/tests/test_factory_build.py:233). The relative row asserts exit 0 and that `pkg2/craft/a.md` is absent; the absence also holds when no `second/pkg2` exists. Trace: mutant `out = Path(os.path.abspath(os.path.basename(out)))` packages into `<cwd>/pkg2`, exits 0, row green. Fix: also assert `(second / "pkg2/START.md").is_file()`.

G5 (fix, non-blocking; forge/specs/20261219-package-assembler-draft.md section 3, row "`install --digest` exits nonzero or prints not one 64-hex line"). The row's door still reads `fix what install names above, then rerun`; the code now prints `fix what install names, then rerun` (F3's proposal). Owner: the Lead (spec text); the decision is the Lead's.

G6 (fix, non-blocking; forge/tools/factory_build.py:278-279, forge/tests/test_factory_build.py:41). The Python side matches two Go texts (factory/tools/install/tree.go:25, factory/tools/local/refusal.go:27) and the fixture copies them, so a Go rewording keeps every row green while the real symlink refusal falls to the generic door and keeps install's door. Error direction is safe (still exit 1, a door). Fix: a row on the real binary in N2's install_smoke (node N2, owner the Lead), or a comment naming both Go carriers beside :278.

G7 (fix, non-blocking; commit a544a2ce message). AR-9 is touched (door choice) and not named; the first verdict's R1 asked the same. Fix: name AR-9 in the next commit of the node.

## Seam and class notes

- Rows in test_package_refusals share one `out`; one leaked package turns every later row red (mutant 2: 19 failed from one defect). The first SUBFAILED is the right one; diagnostic noise, not a finding.
- Special files other than links never reach install: copy_parts refuses a FIFO (row `data/f`), so the symlink door's wording fits every input that reaches the branch today.
- `host()` (factory_build.py:185) and `main` (:310) print `detail(exc)` raw, but that is the build/host output, not section 3's package one-line contract; untouched by N1.

## Spot-checks

1. Real package from the scratch clone with `factory/craft/zz-link -> ../START.md` (Go via GOTOOLCHAIN auto): six `built` lines, then `refused: factory package defect: package unreadable: craft/zz-link: symbolic links and special files are refused; door: replace the link in factory/<part> by a file`, exit 1; no `pkg`, no `.pkg.incoming-*` left (ls -a). Link removed after.
2. `factory_build.py package "$PWD/"$'nl\nx'` (existing folder) -> `cat -A`: `refused: .../nl$` / `x exists; door: name a folder that does not exist$`, exit 1 (G1). An earlier try with `$(printf '\n')` made `nlx` (command substitution strips the LF) and proved nothing; rerun with `$'...'`.
3. DoD (worktree, head a544a2ce): `28 passed, 31 subtests passed in 20.20s`.

## Trail

- Read: the brief; the first verdict whole; `git diff 2b1ddcf3..a544a2ce` whole; factory_build.py:1-40, 60-90, 168-320; test_factory_build.py:95-115, 214-236; mutate_once.py:55-95; factory/tools/install/tree.go:1-60, install.go:95-110, local/refusal.go:15-35; spec rows by Grep (draft lines with `replace the link`, `fix what install`, `relative`).
- Greps: `symbolic links and special files|install another approved release|door:` over factory/*.go (non-test); pytest-summary readers (above); `" ".join(...split())` over forge/tools, hooks, measure/tools.
- Probe tree: `git clone -q --no-hardlinks --branch w/t-10600LOQ` into scratchpad/t-10605-1/tree, head a544a2ce, status empty; control `test_package_refusals` -> `1 passed, 25 subtests passed in 5.12s`.
- Mutant 1: `--old 'p.lower() in ("", ".", "..", ".git", "bin")' --new 'p.lower() in ("", ".", "..", ".git")' --test forge/tests/test_factory_build.py::BuildStory::test_package_refusals` -> control `1 passed, 25 subtests passed in 4.72s`; mutant `AssertionError: 1 != 2 : refused: factory/bin is missing` and `... factory/Bin is missing`, `2 failed, 1 passed, 23 subtests passed in 4.84s`; `outcome: killed`.
- Mutant 2: `--old 'digest = parse_digest(run(' --new 'digest = str(run('` same test -> control `1 passed, 25 subtests passed in 4.74s`; first SUBFAILED `text='expected one 64-digit hex digest'` (`AssertionError: 0 != 1 : linux-amd64/factory: built`), `19 failed, 7 subtests passed in 4.63s`; `outcome: killed` (run twice: the first output was cut by `head` before the outcome line).
- `git status --porcelain` empty in the clone after each run and in /home/user/wt/t-10600LOQ before and after.
