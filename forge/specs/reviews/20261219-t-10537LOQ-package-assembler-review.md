# Review: package assembler draft (t-10537LOQ), plan gate -- critic t-10540LOQ

Spec: forge/specs/20261219-package-assembler-draft.md at 5be83157, judged under the Lead's calls F1 (b), F2 (a), F3 (a), F4 (a), F5 (a), F6 (a). Decisions stay the Lead's.

## Verdict lines

- spec (whole): blocker -- 3 blocking findings (F1 N3, F2 N2, F3 N4); failure_class: recon (F2, F3: readers missed) and capability (F1)
- N1 assembler: fit_with_fixes -- the contract holds the digest, deletions-mirrored and one-home checks; T1 asserts a success that cannot happen on a real tree (F4); small fixes F7, F8, F10, F11
- N2 install smoke through N1: blocker -- on F3 = a the new ci-jobs row turns forge/tests/test_ratchets.py::test_ci_real_list_local_false_set red, and that file is outside owns and DoD (F2); T1 pins script source (F6)
- N3 release.yml: blocker -- `diff -qr` over `digest.txt` goes red on the Windows leg (CRLF from Python's stdout, F1); mechanisms `cost` goes stale (F9)
- N4 measuring arm: blocker -- `installed_exe` refuses the fixture card of forge/tests/test_score.py (exe `tmp_path/factory`, not under `bin/`), so every free+factory prepare row there goes red; that file is outside owns, readers and DoD (F3); new test file for an internal helper; red-before is a missing-symbol red (F5)
- Lead check, digest = `install --digest` on that tree: fit -- one computer (the stage's host executable), taken on the stage after the last byte, rename-invariant (tree.go rows use relative names); N2 item 3 re-reads it on the renamed tree through `expect`
- Lead check, deletions mirrored: fit -- `<out>` must not exist, built fresh, `os.rename` of a complete stage; N1 T1 deletes a page and repackages
- Lead check, one home for package parts: fit_with_fixes -- key `package`, one reader `package_parts`, PACKAGE_PARTS deleted in N2 item 1 (only code hit: install_smoke.py:24,115); the `hasattr` pin goes (F6)
- Lead check, each node fits one builder, names test and red-before: fit_with_fixes -- sizes fit; N4 red-before is not behavioural (F5); N3 red-before is an estimate, acceptable for a workflow
- Lead check, N4 compares nothing beyond the installed tree: fit_with_fixes -- of the fingerprint fields (arm.py::draft_print: mode, model, prompt, answers, truth_version, seed, source_commits, skills, path, package, entry_line, command, knowledge) only `package` moves; the card's `factory:` path is in no field; F5's cost line must say a compare across the change needs `--allow package` (F12)
- Lead check, reader counts: answered below (Seam notes): both counts are right under their own definitions
- one road (Q12): fit_with_fixes -- the package list is a data row, digest one carrier, `filename()` builds every path; two residuals need a node, not a "Similar" line (F13)
- factory node (`project differs:` / `free agent:`): fit -- N1 is the only `factory/` writer; both answers present, `n/a -- package-internal` with the road for a project that tracks the subtree; free agent: no
- VARIETY (Q10): fit -- a forge build tool; a host with no row is exit 2 with a door, not a factory stage block, no silent default
- architecture / AR-n: fit_with_fixes -- invariants named by text (Frame layout, C4-14, COORDINATOR Release, RULES lines) but no AR-n id; AR-9 (refusal names a door) is touched and two edge rows lack a door (F10); AR-27/AR-28 (unknown never passes) kept by exit 2
- tests (Q5): fit_with_fixes -- F4, F5, F6, F7
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- parse_digest moves (one parser in forge/tools); arm.py:757 stays a second parser of the same output (F13)
- CODE QUALITY: none found: plan gate, no code; `package()` held under 40 lines by the spec
- readers / blind spots: blocker -- covered by F2, F3
- class completeness: walked the "test that pins a real carrier the node changes" axis for every node's touched data (ci-jobs.json ids, arm card fixture, mechanisms rows, release.yml paths); two hits (F2, F3); none for factory-build.json (test_budgets reads key `out` only, test_factory_build copies the config and overrides `targets`)
- probe: none -- plan gate, no diff

## Findings

F1 (blocks N3; capability) .github/workflows/release.yml per N3 items 2-3. The Windows leg runs `python -B forge/tools/factory_build.py package ... > "$RUNNER_TEMP/release/digest.txt"`. N1 item 9 prints with `print(digest)`. CPython on Windows opens sys.stdout with newline translation, so `\n` is written as `\r\n`; the redirect keeps those bytes. Input: equal packages. Wrong output: `diff -qr build-ubuntu-latest build-windows-latest` reports `digest.txt differ` and compare is red. Without it, the digest is equal anyway. Fix: N1 item 9 fixes the stdout bytes on every system, e.g. `sys.stdout.reconfigure(newline="\n")` before the print. That keeps the contract "one line" byte-exact, and a person's shell gets the same bytes. Alternatively N3 compares `tr -d '\r'` values. Pick one in the spec. Surface: Python text stdout read byte-wise; neighbours: stderr not compared, Go `Fprintln` is LF, `parse_digest` strips (N2 unaffected).

F2 (blocks N2; recon) forge/tests/test_ratchets.py::test_ci_real_list_local_false_set pins the exact local-false id set and `[(r["id"], r["runner"]) ...] == [("go-windows", "windows-latest")]`. N2 item 6 (F3 = a) adds `install-smoke-windows` with `local: false, runner: windows-latest`, so both asserts go red on CI. The readers line "`install_smoke|install-smoke` (-i): 8 files; 4 in scope" misses it. The same shape in scope finds 5 (trail). Fix: N2 owns test_ratchets.py (the two pinned lists), and the DoD runs `python -B -m pytest forge/tests/test_ratchets.py -q -p no:cacheprovider -k ci_real_list` plus `python -B forge/tools/ci.py check` (named; not "as the builder finds it").

F3 (blocks N4; recon) forge/tests/test_score.py:503-522: the prepare world's card has `"factory": str(exe)` with `exe = tmp_path / "factory"`. N4 item 1 refuses an exe not under `<pkg>/bin/<t>/`, so every positive free+factory prepare row goes red (e.g. the rows asserting `copies/r1/free+factory/...` at test_score.py:597-664, 674, 706, 919). The readers line for arm.py names test_arm_prepare.py, which does not reach install_factory (grep `install_factory|free+factory|host_adapter` over forge/tests: test_score.py only). The DoD runs test_arm_prepare.py only. Fix: N4 owns test_score.py. The fixture exe moves to `tmp_path/pkg/bin/linux-amd64/factory`, the FAKE's `install --project` copies six `bin/<t>/factory`, and the N4 row lives in that world (one door: `prepare`). DoD: `python -B -m pytest forge/tests/test_score.py -q -p no:cacheprovider -k prepare` (the builder confirms the -k selects the prepare rows).

F4 (fix before N1 dispatch; spec self-contradiction) Section 3, symlink edge row vs N1 T1. The edge says a link is copied as a link and "install then refuses it". The real `install --digest` refuses it: tree.go::node "symbolic links and special files are refused", reached from Run -> tree. The digest step then exits nonzero, so the real result is exit 1 with `<out>` absent. T1 puts `craft/link` in the success fixture and asserts exit 0 and `out/craft/link.is_symlink()`. That passes only because the fixture binary ignores links, so T1 asserts an outcome no real tree can reach. Fix: drop the link from T1. Add a T2 row: link in a part -> 1, `<out>` absent, no incoming dir. The fixture binary exits 3 when cwd holds a link, the same way it refuses on START.md.

F5 (fix before N4 dispatch; tests) forge/tests/test_arm_install.py (new) tests `installed_exe`, an internal helper no door exposes. Its red-before "AttributeError (`installed_exe` absent)" is a missing-symbol red, the import-red family. Fix (with F3): one row in test_score.py's prepare world. The fake installs six executables and the card exe is `<pkg>/bin/linux-amd64/factory`. Base: exit 2 with "installed package holds 6 factory executables, one expected" (arm.py:766), a behavioural red. Then the refusal rows `<pkg>/factory` and missing installed file in the same table. No new file.

F6 (fix before N2 dispatch; tests) N2 T1 asserts `not hasattr(s, "PACKAGE_PARTS")`, a pin on script source. The behaviour (main stages through `fb.package`, one call) is already asserted by the fake. The one-home check belongs to the diff gate's grep. Fix: drop the assertion and the Frame's "Change check: N2 T1 asserts PACKAGE_PARTS is gone"; name the grep instead.

F7 (non-blocking; tests) N1 T1 asserts `stdout == "a" * 64 + "\n"`. The test harness `BuildStory.call` (test_factory_build.py) sends stdout and stderr into one StringIO and patches `sys.argv` to `[script, action]`. Fix: the spec says `call` gains separate streams and an argv list. T3 runs one `git check-attr --stdin -z eol text` call, not one subprocess per path.

F8 (non-blocking) N1 item 8 names `missing -> 1` for the copy, but not `shutil.Error`/`OSError` from copytree (FIFO, unreadable). Uncaught, main's outer handler turns them into `cannot judge`, exit 2, against the edge table's 1. Fix: item 8 names the conversion. The edge list's shape rows (`.`, `.git`, backslash, duplicate, not a list) join T2's table as rows (battery, W-85).

F9 (fix before N3 merge) forge/mechanisms.json row `.github/workflows/release.yml` `cost` says "Two cross-builds per pull request touching Go paths". After N3 item 1, every `factory/**` change triggers 2 legs x 6 builds. N3 item 5 rewrites `protects` and `skip` only. Fix: item 5 restates `cost`. N3 item 4's door says "bin/ of its factory-package artifact", but the artifact now holds `package/bin/`.

F10 (non-blocking; AR-9) Section 3 contract: exit 1 is `refused: <what>; door: <act>`, but rows "build failed" and "install --digest exits nonzero" name no door. Fix: a door each (e.g. `door: fix the build error above, then rerun`). Frame "Invariants touched" also names AR-9 and AR-27/AR-28 by id.

F11 (non-blocking) N1 DoD real run into `<scratchpad>/t-<task>-1/pkg`: C4 refuses a missing parent. The DoD creates `t-<task>-1` first.

F12 (non-blocking) F5 cost line: after N4 the `package` cell is the tree_sha of an installed package with six executables instead of `factory/` whole. Every run before N4 and every run after it differ on `package`, so `arm.py compare` across the change needs `--allow package`. The owner should see this in F5.

F13 (proposed nodes; one road residuals; the Lead opens them under L-393JGZ) (a) measure/tools/arm.py:757 parses `install --digest` by "last nonblank line". It accepts noise and a non-hex digest: test_score.py FAKE prints `noise` then `DIGEST1`. That makes a second parser of the output whose reader N1 moves into factory_build.py::parse_digest. N4 already edits install_factory and (F3) test_score.py's FAKE, so fold it into N4 (64-hex line; the measure pile's import road named), or open a node with an id. (b) factory_build.py::filename branches on `goos == "windows"`. `go env GOEXE` per target is Go's own carrier. Open a node or record the owner's keep. `arm.py::tree_sha` is not a residual: a fingerprint of the whole installed folder (receipt and links included), not the install digest.

## Seam and class notes

Reader counts. `python -B forge/tools/dispatch.py context --all --owns <the six files>` prints factory_build.py 17, factory-build.json 9, release.yml 6, "outside owns". The command's owns include release.yml, install_smoke.py, factory_build.py and .gitattributes, so those files drop out. The designer's 19 = 17 + release.yml + install_smoke.py, its 11 = 9 + release.yml + factory_build.py, its 6 = 6. My rg recount over READER_ROOTS less RECORDS: factory_build 20 files incl. itself, factory-build.json 11, release.yml 7 incl. itself. So the Lead is right by the command's definition, and so is the designer counting every reader besides the file itself. The designer's reason "dispatch.py drops related names" is wrong: it drops owned files. The factory-build.json list names 12 because it adds the root .gitattributes, which is outside READER_ROOTS. Both sides miss a reader. dispatch.py misses test_install_smoke.py (import form `from forge.tools import install_smoke`). The designer misses test_ratchets.py (F2) and test_score.py (F3, which dispatch.py lists among arm.py's 111).

Seams: N1..N3 share factory_build.py and mechanisms.json by row, so the order is sequential (C7). N3 edits one string in build_all after N1 and must keep N1's `bins`/`say` parameters.

Windows rename (estimate, not verified): `os.rename(stage, out)` right after factory.exe ran from the stage can fail on an antivirus handle; it maps to exit 1, never a false accept.

Stale base: base 5be83157 is origin/main: no. origin/main is e0075255; the shared tree's HEAD moved to e8c91a11 during the review. `git diff --name-only $(git merge-base HEAD origin/main) origin/main` touches none of the spec's files (filtered grep empty). Positive control: the same filter over 5be83157..origin/main lists factory_build.py and install_smoke.py.

## Spot-checks

- `git check-attr eol text -- factory/START.md factory/craft/api-and-contract.md factory/data/assignments.yaml` -> START.md and the craft page `unspecified`, data `eol: lf`: the Facts premise reproduces.
- `git ls-files --eol -- factory`: 197 `i/lf w/lf`, 4 `i/none` (json testdata), 0 `i/crlf`. N1's renormalize is a no-op today, and `* text=auto` changes no indexed byte.
- install refuses in a launch: local/caller.go::InLaunch -> FreeTicket reads FACTORY_STORY; project.go::installPackage checks it before Run. Confirmed.
- swap.go::stageCopy: `copied != digest || got != digest` -> refuse. The Direction-of-error claim holds.
- Runtime reads of the package (non-test Go): only `data/...` and `craft/...` (pages_check.go, adapter.go, keys.go, due.go, project.go). The list START.md, craft, data, .gitattributes covers them.
- `factory-build/1`: only forge/factory-build.json (rg; control: the same rg finds `factory-build.json` in universality.py:118).
- PACKAGE_PARTS: code hits install_smoke.py:24 and :115 only.

## Trail

Read: the draft, factory_build.py, install_smoke.py, factory-build.json, release.yml, tree.go, install.go, test_factory_build.py (whole); arm.py fingerprint/compare/tree_sha/install_factory/check_factory/prepared_fields; test_score.py prepare world; test_ratchets.py ci rows; RULES.md Delivery..Changing; COORDINATOR Release, Package changes, Measuring runs; ci.yml setup steps; ci.py header; frame spec AR list.
Commands (output summarized above, verbatim where quoted): `dispatch.py context --all --owns ...` (readers lines 3-8); `rg -il <stem>` x4 over READER_ROOTS; `rg -n -i "install_smoke|install-smoke" forge/tests/test_ratchets.py` -> line 549; `grep -rn "install_factory|..."`; `git check-attr`; `git ls-files --eol`; `git rev-parse`, `merge-base`, `rev-list --count` (ahead 995, behind 9).
Needed beyond the manifest: forge/tests/test_score.py, forge/tests/test_ratchets.py, forge/tests/test_factory_build.py, forge/tools/dispatch.py, forge/tools/ci.py, .github/workflows/ci.yml, factory/tools/install/swap.go, factory/tools/local/caller.go, factory/cmd/factory/{main,project}.go.
