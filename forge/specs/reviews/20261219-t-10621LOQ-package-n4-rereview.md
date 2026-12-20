# Re-review t-10631LOQ: N4 fix round (t-10621LOQ, 2219abfe over d844fc81) against review t-10623LOQ F1, F2, F5 (F3)

critic t-10631LOQ, 19.12.2026. Given: forge/specs/reviews/20261219-t-10620LOQ-package-n3-n4-review.md; `git diff d844fc81..2219abfe` (measure/tools/arm.py +8/-7, forge/tests/test_score.py +29). Spec: forge/specs/20261219-package-assembler-n4-draft.md.

## Verdict

- N4 fix round (2219abfe): fit_with_fixes -- 0 blocking; F1, F2, F5 fixed in code, F3 fixed; fixes A-D below, none blocks the merge
- F1 (realpath at both gates, one resolved path in install_factory): fixed -- package_exe (arm.py:773), installed_exe (:789) and install_factory (:799) use `os.path.realpath`; the bin link and file link refuse and the parent link passes (new table, M2 killed). In part on two side items: the relative card path is now resolved the same way for the gate and the run, but no row guards it (M3 survived, fix A); the `generic` battery row was not added (fix D, the Lead's file)
- F2 (six-target row tells the card target ran): fixed -- the first-sorted mutant that survived 5/5 in t-10623LOQ is killed now (M1); the row's comment misstates the log (fix B)
- F5 (doors on the three refusals): fixed -- arm.py:765, :792, :808 each end in `; door: ...`. In part as a class: a fourth section-3 refusal row has no door (fix C)
- F3: fixed -- the commit body reads `Touches AR-9, AR-27, AR-28 (F3).`
- tests (Q5): fit_with_fixes -- 3 mutants: 2 killed, 1 survived (fix A). Expected values come from review F1 and N4 section 1/3. One new parametrised table in an existing file, built on the per-test `world`, with no duplicate row. The builder's mechanical layer (DoD tail, red-before line, `similar:`/`friction:`) was not attached (request R1). M2 shows that the new table fails on the old `abspath` code
- one road: fit -- a card's `factory:` reaches the arm one way (check_factory -> package_exe, then install_factory). The gate and the run now read the same resolved file, and Go resolves its own executable the same way (main.go `EvalSymlinks(os.Executable())`, per t-10623LOQ F1)
- factory node: n/a -- no `factory/` file is touched
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the second form that remains is card-path resolution. `factory:` is resolved against the process cwd, while `knowledge_store` and `stand.script` are resolved against the card's folder (arm.py:850-852 `store_path`, :896). Fix A. Otherwise none found: grep `abspath|realpath` over arm.py gives 9 hits, all walked under siblings
- CODE QUALITY: fit_with_fixes -- the test comment at test_score.py:618 is wrong (fix B). `installed_exe` runs realpath again on a path that is already resolved: harmless, not a finding
- VARIETY: fit -- an unknown link shape is resolved and then judged by the same package test; a dangling link or loop fails `os.access` first (arm.py:902), which is a refusal and not a default
- architecture: fit -- AR-9, AR-27 and AR-28 are named in the commit. AR-9 ("every refusal row of section 3 names a door") still has one gap (fix C)
- class completeness: path-resolution surface walked -- link in the last component (file row), in `bin` (bin row), in the package folder (parent row), in the `<os>-<arch>` folder (realpath covers it, reasoned, no row needed: the bin row kills the same mutant), link chains (realpath folds them), dangling link / loop (os.access refuses first), relative path (fix A), `..` (folded). Siblings (every arm.py path gate): see Seam. Refusal-door class: all section-3 rows walked (fix C)

## Findings

A (fix before merge, not blocking) forge/tests/test_score.py, new table `test_package_gate_resolves_links_as_go_does`. arm.py:799 `exe = os.path.realpath(card["factory"])` is the fix for the relative-path neighbour of t-10623LOQ F1, and no row guards it. Mutant M3 (`exe = card["factory"]`) survived. Failure scenario without the line: card `factory: pkg/bin/linux-amd64/factory`, run from the card's folder. The gate (arm.py:902-904) checks `<cwd>/pkg/...`, but `sh([exe, ...], work)` resolves the path against the work clone. Witness in scratchpad/t-10631LOQ-1: `subprocess.run(['a/d/x'], cwd='w')` gives `FileNotFoundError`, and the realpath form gives `ran`. Fix: add a row `("relative", None)` that runs `monkeypatch.chdir(t)` and uses `factory="pkg/bin/linux-amd64/factory"` -> 0 (this kills M3). Neighbour of the same surface: a relative `factory:` resolves against the process cwd, while every other card path resolves against the card folder `base` (store_path arm.py:850-852, stand script :896). All 14 cards are absolute (`^factory:` over measure/: 14, each `/home/user/...`), so nothing measures wrong today. Fix in the same round: check_factory and install_factory (both already take `base`) resolve `os.path.realpath(os.path.join(base, card["factory"]))`. The spec says nothing on relative paths. The safe way is the card folder, as for the other card paths.

B (fix before merge, not blocking) forge/tests/test_score.py:618. The comment `# the first line is the card's own exe; the rest are installed copies` is wrong. install_factory runs the card exe twice (arm.py:801 `install --digest`, :809 `install --project`), so `ran[0]` is also the card exe. The card exe also ends in `/bin/linux-amd64/factory`, so `ran` is never empty and the row does not show that an installed copy ran at all. Fix: `ran = ...splitlines()[2:]`, and assert `ran and all(r.endswith("/.light-factory/factory/bin/linux-amd64/factory") for r in ran)` (the PKG path FAKE writes).

C (fix before merge, not blocking; sibling of F5) measure/tools/arm.py:903 `project card: \`factory\` is not an executable` is a section-3 row ("card names a package not built yet ... as today") and has no door. The AR-9 sentence covers it too. Per F8 the eight worktree cards hit exactly this refusal until the Lead assembles their packages. Fix: append `; door: python -B forge/tools/factory_build.py package <copies_root>/packages/<label>`. This is in N4's owns (`check_factory`). t-10623LOQ walked three rows and missed this fourth. Outside section 3, `factory install refused` (:810) and the three host_adapter refusals carry no door and were there before N4. AR-9 as written in N4 is about section 3, so they are named here and are not findings.

D (not blocking; owner: the Lead) forge/batteries.json `generic` still lacks the row t-10623LOQ F1 asked for: "a link in the last component and in a parent (the gate resolves the path as its consumer does)". It exists only under `os-error-text` (batteries.json line 3, in both the tree and main de9f7c02). This dispatch's own battery list shows it missing (the brief's `generic` rows: magnitude, nesting, encoding, empty, broken, limits). batteries.json is outside N4's owns. The Lead adds the row in this round or opens a node.

R1 (request) The builder's mechanical layer was not attached. I did not execute it on the builder's behalf. Killing power was judged by the probe instead.

## Seam and class notes

- Siblings, every arm.py path gate (realpath or why not): package_exe :773 and installed_exe :789 use realpath (a tree-shape gate whose consumer is Go, which resolves links). install_factory :799 uses realpath (one path for every `sh`). check_factory :902 `os.access` follows links, which is enough for an X_OK check. store_path :852 and check_knowledge :861 copy file bytes, and a link changes nothing about them. stand_script :896 and mcp_config :970 are passed to a consumer as paths, with no shape gate. seed patch :913 is read as bytes. factory_build() :758 uses abspath(__file__): an arm.py reached through a link fails to load and is refused with a door, which is a safe direction. tree_sha hashes "a link by its target". No other gate needs realpath.
- The gate resolves at check time (:990) and install resolves again at :1011, so the path is resolved twice and not "once and passed down" as F1 suggested. A link swapped between the clone steps is the only gap. No tool rewrites a package folder into a link (factory_build.py package writes a real folder). Accepted, and not a finding.
- Section 3 of the N4 spec still prints the three refusal texts without doors. The spec is a record, and the code is now the stronger form.
- The new link test is a second table where F1 asked for a T1 row. The setup (a source tree plus a link) does not fit T1's `pre` hook without growing it. Both tables live in an existing file, and there is no budget finding.
- Battery: magnitude, encoding, quotes, spaces, non-ASCII, a flag given twice: n/a (argv list, no shell, and realpath is byte-agnostic on str). Nesting = link chains: realpath folds them. Empty/absent: `factory: ""` and a dangling link are refused by os.access. Every limit: n/a.

## Spot-checks

- F3: `git log -1 --format=%B 2219abfe` -> `Touches AR-9, AR-27, AR-28 (F3).`
- Cyrillic/CRLF in `git show 2219abfe`: Cyrillic False, CRLF 0 (control: `контроль` -> True).
- Card paths are absolute: grep `^factory:` over measure/ gives 14 lines, all `/home/user/mybooks-runs/packages/...`.
- No chdir in arm.py: grep `chdir` gives 0 hits (control: the same grep for `realpath` gives 3), so cwd is the same at the gate and at install.

## Trail

Read: the brief; review t-10623LOQ whole; the diff whole; arm.py 750-830, 850-910 and `sh` 560-566; test_score.py 455-520 and 585-655; N4 draft section 3 and the 14-card lines; batteries.json line 3.
Control: `git status --porcelain` empty; DoD `240 passed in 33.42s`; narrow `8 passed in 4.96s`.
Probe (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10621LOQ --target measure/tools/arm.py ...`):
- M1 installed_exe `p.parent.name` -> `sorted(os.listdir(<installed bin>))[0]`, test test_prepare_installs_the_card_target_of_a_package: `1 failed, 4 passed` [env0 six-target, test_score.py:619], outcome: killed
- M2 package_exe `realpath` -> `abspath`, test test_package_gate_resolves_links_as_go_does: `2 failed, 1 passed` [bin, file], outcome: killed
- M3 install_factory `exe = os.path.realpath(card["factory"])` -> `exe = card["factory"]`, same test: `3 passed`, outcome: survived (fix A; equivalent only for absolute paths)
After: `git status --porcelain` empty.
