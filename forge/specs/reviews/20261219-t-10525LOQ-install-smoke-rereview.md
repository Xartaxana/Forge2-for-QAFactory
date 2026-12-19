re-review t-10531LOQ (critic) of t-10525LOQ fix round 2: `git diff 97d0638a..8df060da` on w/t-10525LOQ (/home/user/wt/t-10525LOQ, head 8df060da), checked against F1-F7 of forge/specs/reviews/20261219-t-10525LOQ-install-smoke-review.md. Non-goals: G1 and a Windows row (later nodes).

## Verdict lines

- F1 (stub tells built from installed; rows installed-version, installed-binary, install wrong state): fit -- the runner keys on `args[0]` under the project (test_install_smoke.py:24-36). New rows: installed-version "other" (:50), installed-binary via `write=False` (:58-61), install state `replaced` (:48). Probe P2 (old M1) killed. The trace for the `replaced` row: it would fail as installed-binary, not install, if the state check were dropped.
- F2 (FACTORY_* dropped, HOME inside temp): fit -- `monkeypatch.setenv("FACTORY_STORY", "1")`, then assert it is absent and that USERPROFILE == HOME == safe copy (test_install_smoke.py:64-68). Probe P3 (old M2) killed.
- F3 (host_target, version_line in factory_build.py, host reuses them): fit -- the moved lines are verbatim (factory_build.py host_target/version_line/host). host() keeps its except set and its exit codes. test_factory_build.py is not in the diff and the whole file passes: 5 passed, 6 subtests. install_smoke uses `fb.filename(target)` whole (install_smoke.py:120) and `fb.version_line` (:128).
- F4 (parse_install reads line 1 of install's stdout): fit_with_fixes -- parse_install (install_smoke.py:39-44) matches the producer `install: %s %s at %s/%s` (factory/tools/install/state.go:32). It requires `new` and the version, and P comes from the line (:91). The hard-coded `.light-factory` is gone from code: only the docstring keeps it. R1 is a non-blocking fix.
- F5 (OSError named per step): fit -- `step()` maps OSError to `Failed(name, ...)` (install_smoke.py:65-68). The PermissionError row (:51) guards it. The trace: without the except, PermissionError escapes `pytest.raises(s.Failed)` and the row is red.
- F6 (docstring): fit -- install_smoke.py:5-8 now says HOME is inside the temp tree and that GOCACHE under the real home is not redirected. Measured: after the run, factory/bin and ~/.light-factory are absent and /tmp/install-smoke-* is gone. Round 1 measured GOCACHE = /root/.cache/go-build. factory/go.mod has 0 `require` lines, so there are no module downloads to name.
- F7 (dead code): fit -- the old `stub()` with the no-op slice is deleted. The replacement has no dead expression.
- forge/tests/test_install_smoke.py: fit_with_fixes -- R1.
- forge/tools/install_smoke.py: fit
- forge/tools/factory_build.py: fit
- tests (Q5): fit_with_fixes -- killing power 2/3. P2 and P3 killed. P1 survived, and it sits in new load-bearing behaviour (R1). Expected values are sourced: V and OUT are literals shaped on state.go:32. No duplicate row. No subprocess. One world helper and one param table (6 rows), plus a separate junction row for `write=False`. The file has 68 lines.
- DUPLICATION AND CONSISTENCY: none found: I grepped `version_line|host_target|factory source ` over forge/tools/*.py and forge/tests/*.py. Only factory_build.py:112-125 and install_smoke.py:103,128 hit. The positive control is the same grep finding the definitions. The `"factory source "` hits in test_factory_build.py:38,144 are sh stub fixtures, not readers. `light-factory` in install_smoke.py hits only the docstring (:7).
- CODE QUALITY: none found: smoke() is 36 lines (install_smoke.py:62-97). Nesting is at most 2 in smoke() and 3 in main(). There is no dead branch and no unread result. The second `s.clean_env` call in test_install_smoke.py:68 is redundant but not wrong.
- one road: fit -- no branch on a language, project or OS name was added. Windows naming goes through fb.filename.
- factory node: n/a -- forge/tools CI tool, unchanged from round 1.
- VARIETY: fit -- an unknown first line of install output -> a named `FAIL install` with the line quoted (no silent default). An OSError at any step -> a named FAIL. A short `go env` output still ends in IndexError, red and not silent. That was unchanged and already accepted in round 1.
- Architecture: the diff adds a reader of the C4-14 Delivers 9 output line. The producer is state.go:32, unchanged. The producer's own door is factory/tools/install/install_test.go:66 (`HasPrefix(got, "install: "+state+" "+testVersion)`). No producer was removed and no reader is starved. The commit names no AR-n, and I found none touched (same scope as round 1).
- ratchets: no CI run (`git ls-remote origin w/t-10525LOQ` and `gh run list --branch w/t-10525LOQ` are empty). No ratchet row was touched: the diff stat shows 3 files and no budgets.json.
- class completeness: walked all 5 steps (version, digest, install, installed-binary, installed-version), each with a row now. I walked the parse_install fields (state, version, path): the version field has no row (R1). The path field is tied through the stub's written file. I walked host() and its callers, and the mechanisms.json row install_smoke detector: "step failures named by a stubbed runner" now holds for 5 of 5 steps, and "four process runs" is still accurate.
- probe: 3 mutants, 2 killed, 1 survived, controls green (below).
- verdict: fit_with_fixes -- 0 blocking findings. F1-F7 are resolved. R1 is a non-blocking fix.

## Findings

R1 (fix in this round, does not block merge): test_install_smoke.py:46-51 has no row for "install line state `new` with another version". Probe P1 dropped ` or found.group(2) != version` (install_smoke.py:42) and the mutant survived. Input: install prints `install: new factory source other at .light-factory/factory` while the copy says V. Wrong output: smoke stays green, so the version field of the contract line that sessions and arm.py parse is not guarded by the smoke. F4 asked for that check. It is a second guard, since install_test.go:66 checks the field at the producer, so this does not block. Fix: one row in the same table, `("install", {"install --project": (0, "install: new other at .light-factory/factory\n", "")})`.

## Seam and class notes

- The diff touches only the 3 files of this node. factory_build.py gains two functions above host(), additively, and nothing is reordered. CRLF: 0 CR in all three files. Cyrillic: 0 in the three files and in the commit message.
- The builder report's `similar:` / `friction:` lines were not checked: only the commit message was attached. The builder's claim "new rows not run red on the old code" is not a finding. These are test-gap rows, and their killing power is shown by P2 and P3 on the commit.

## Spot-checks

- Producer format: state.go:32 `"install: %s %s at %s/%s\n"`, with marker relative (`.light-factory`). The real run printed `ok install` and then `ok installed-version`, so `Path(project, where, bin/<target>/factory)` resolves on a real install.
- host unchanged: the whole of test_factory_build.py passes (5 passed, 6 subtests passed in 3.42s).

## Probe

Before P1, `git status --porcelain` was empty in /home/user/wt/t-10525LOQ. Runner: `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10525LOQ --target forge/tools/install_smoke.py ...`. Each control ran green in the same run.
- P1 ` or found.group(2) != version:` -> `:`, test `::test_failure_names_the_step`: control 6 passed, mutant 6 passed, outcome: survived.
- P2 `    if again != version:` -> `    if False:`, same test: control green, mutant `FAILED ...[installed-version-row4]` (DID NOT RAISE Failed), outcome: killed.
- P3 `if not k.startswith("FACTORY_")}` -> `if True}`, test `::test_session_factory_env_is_dropped_and_home_is_inside`: mutant AssertionError at :67, outcome: killed.
After the probes, the sha256 of install_smoke.py is f0fa0d36... both in the tree and from `git show HEAD:`, and status is empty.

## Trail

- Read: the brief c34; the round-1 review (whole); `git diff 97d0638a..8df060da` and the commit message; the current install_smoke.py (whole) and test_install_smoke.py (whole); factory_build.py:1-40, 100-175; factory/tools/install/state.go:25-50; factory/go.mod.
- `python -B -m pytest forge/tests/test_install_smoke.py forge/tests/test_factory_build.py -q -k 'smoke or host'` -> `11 passed, 3 deselected in 2.07s`.
- `python -B -m pytest forge/tests/test_factory_build.py -q` -> `5 passed, 6 subtests passed in 3.42s`.
- `python -B forge/tools/install_smoke.py` -> `ok build: linux-amd64` / `ok version: factory source 6cbf0c02...` / `ok digest: d2a25356...` / `ok install: /tmp/install-smoke-xr0srp2p/project` / `ok installed-version: factory source 6cbf0c02...` / `install smoke green`, exit 0. After the run, `ls -d /tmp/install-smoke-* factory/bin ~/.light-factory` printed "No such file" for all three.
- grep `'install: '` in factory/ *_test.go -> install_test.go, knowledge_test.go. The pattern `install: %s|install: new|install: replaced` hits state.go:32 and install_test.go:66.
- grep `light-factory` in install_smoke.py -> only :7 (positive control: words.py:30 matches with the same grep).
- Cyrillic count via python regex [U+0400-U+04FF]: 0 in all files and in the commit message (positive control in the verification run).
