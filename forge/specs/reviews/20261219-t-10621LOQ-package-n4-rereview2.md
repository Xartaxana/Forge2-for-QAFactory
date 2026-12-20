# Re-review t-10637LOQ: N4 fix round 3 (t-10621LOQ, d0b2ebdb over 2219abfe) against re-review t-10631LOQ A, B, C

critic t-10637LOQ, 19.12.2026. Given: forge/specs/reviews/20261219-t-10621LOQ-package-n4-rereview.md; the builder hand-back (scratchpad pk-1/pk4c.handback.md); `git diff 2219abfe..d0b2ebdb` (measure/tools/arm.py +9/-4, forge/tests/test_score.py +8/-5). Spec: forge/specs/20261219-package-assembler-n4-draft.md.

## Verdict

- N4 fix round 3 (d0b2ebdb): fit_with_fixes -- 0 blocking; A, B and C fixed; two non-blocking fixes (1, 2) and one proposed node (N-a)
- A (relative card factory, no row): fixed -- `factory_path(card, base)` (arm.py:850-852, realpath of base joined with the card value) is the one resolver for the gate (:907), package_exe (:909) and install_factory (:799). The new row `relative` runs from cwd `t/src` with the card in `t`. My mutants P1 (no join in factory_path) and P2 (install side back to cwd, which was t-10631LOQ's surviving M3) are both killed by `[relative-None]`
- B (six-target row comment): fixed -- test_score.py:618-619 skips the two card-exe lines (install --digest, install --project; arm.py:801 and :809) and asserts that every remaining run ends in `/.light-factory/factory/bin/linux-amd64/factory`, the installed copy. `ran` is non-empty only if an installed copy ran. The control run is green
- C (door on the not-an-executable refusal): fixed in code (arm.py:908 ends in `; door: python -B forge/tools/factory_build.py package <copies_root>/packages/<label>`), with no row (fix 1)
- deviation, the empty check (`card["factory"] and`, :907): fit -- without it `""` joins to the card folder, which passes X_OK and would be refused only later by package_exe, with a different text. The check gives the precise refusal. It is safe-direction, and P3 (check removed) survived as an outcome-equivalent mutant (witness below)
- deviation, resolved paths in messages: fit -- package_exe now prints the realpath it judged (:774). Its second refusal (:784) already printed the resolved `p.parents[2]`, so both texts now name the same path. For a relative card value the resolved path is the only unambiguous one
- tier: answered -- per the hand-back the round ran on the Lead's model (estimate, not verified: I read no transcript). The commit carries `tier: builder`, which is the role and the form dispatch.py MECH_CLAUSE asks. Neither touched path (measure/tools/, forge/tests/) is in dispatch.py::MECHANISM, so no tier gate applies. I reviewed at full depth, as for a builder-class diff
- tests (Q5): fit_with_fixes -- 3 mutants: 2 killed, 1 survived (equivalent in outcome, why below). Expected values come from re-review t-10631LOQ A and B. One row was added to an existing table, with no new file and no duplicate row. The red-before line is in the hand-back (M3 survived on 2219abfe, killed on d0b2ebdb), and my P2 reproduces it. Gap: fix 1
- one road: fit -- the card's `factory:` reaches the arm one way (factory_path -> gate, package_exe, install_factory). No language, project or case branch
- factory node: n/a -- no `factory/` file is touched
- DUPLICATION AND CONSISTENCY: fit -- factory_path is a third card-path resolver beside store_path (:855) and the inline `join(base, ...)` forms (stand_paths :901, prompt_template :741, answers :944, mcp_config :975). Reusing store_path would drop the realpath that Go's EvalSymlinks requires, so not reusing it is correct. The class leftover (cwd-relative card paths) is N-a. grep `\[.factory.\]|get(.factory.)` over measure/tools and forge/tools gives 2 hits, both in the diff (positive control: the same grep finds :852)
- CODE QUALITY: none found -- factory_path runs twice in check_factory, and package_exe runs realpath again on a path that is already resolved. This is idempotent and harmless. No function over 60 lines and no nesting over 3 are added
- VARIETY: fit -- empty, absent, a non-string, `.`, a folder and a missing relative path are all refused with a door (witness). Nothing defaults or passes
- architecture: fit_with_fixes -- the commit names AR-9 (fix C). The empty check touches the "an unknown never passes" invariant (N4 spec section 1, AR-27/AR-28 sentence) and is not named (fix 2, not blocking: no reader is starved)
- similar:/friction: in part -- `similar:` names sources[].path (cwd at the gate, arm_dir at the clone). It misses copies_root and stand.root, which have the same cwd-relative form (N-a)
- class completeness: card-path resolution surface walked -- every card path arm.py reads: factory (base, fixed), knowledge_store / prompt_template / answers_dir / stand.script / mcp_config (base), sources[].path (cwd at the gate :894/:928, arm_dir at the clone :873), copies_root (cwd :941, and then stored in prepare.json), stand.root (cwd :947, passed raw :901), leak_roots (raw :976). This corrects re-review t-10631LOQ A, which said that "every other card path" resolves against the card folder. Battery: below

## Findings

1 (fix before merge, not blocking) forge/tests/test_score.py:567-575, table of test_prepare_refuses_and_leaves_no_clone. No test reaches the `factory is not an executable` refusal. grep `not an executable` over forge/tests gives 0 hits (positive control: `is not an assembled package` gives hits at :600 and :628). Failure scenario: delete `; door: ...` from arm.py:908, or drop the isinstance clause. The suite stays green, so fix C and the battery row "empty or absent input" are unguarded. Fix: add the row `("free+factory", None, {"factory": ""}, "`factory` is not an executable; door:")`. It kills the door removal and P3.

2 (fix before merge, not blocking) commit d0b2ebdb body. It names AR-9 only. The empty check (arm.py:907) is an instance of "an unknown never passes" (AR-27/AR-28). Fix: the merge message names it.

N-a (proposed node, owner: the Lead opens it; outside this round's A/B/C) "a relative card path resolves against the card folder" for sources[].path (arm.py:873, :894, :928), copies_root (:941) and stand.root (:901, :947). Today a relative copies_root writes relative clone paths into prepare.json, and a later launch from another cwd misreads them. A relative sources path is refused as "git clone failed" (safe). Latent: in the 14 cards these fields are all absolute (grep copies_root / root: / path: over measure/*.yaml gives `/home/user/...` only, plus one `copies_root: unknown`, which is refused as unknown).

## Seam and class notes

- The gate (:995) and install (:1016) each call factory_path. There is still a re-resolution, as t-10631LOQ already noted and accepted. There is no chdir in arm.py.
- Equivalent mutant P3: `""` without the check -> package_exe(card folder) -> `card factory: <folder> is not <package>/bin/<os>-<arch>/<name>; door: ...`, exit 2. Only the text changes.
- Battery: magnitude n/a (one path string, no counts). Nesting = link chains, folded by realpath (rows bin/file/parent). Encoding n/a (realpath and os.access on str are byte-agnostic; no file text is read). Empty/absent: refused (witness), no row (fix 1). Broken/wrong type: the isinstance clause refuses, no row (fix 1). Limits n/a. Link in last component / parent: rows file / bin / parent. The `generic` link row in forge/batteries.json is still the Lead's open item (t-10631LOQ D). This brief's battery list does carry it now.
- CRLF and Cyrillic: `git show d0b2ebdb` has Cyrillic False and CRLF 0 (positive control: a Cyrillic word -> True). Both files are LF, as before.

## Spot-checks

- Witness (scratchpad t-10637LOQ-1, a card folder with store.yaml; check_factory called directly at d0b2ebdb): `''` -> REFUSE `factory is not an executable; door: ...`. `'.'` -> REFUSE `card factory: <card folder> is not <package>/bin/...`. `'nope/bin/linux-amd64/factory'` -> REFUSE not an executable, with its door. package_exe(factory_path('')) -> REFUSE `is not <package>/bin/...` (P3's path).
- The world fixture writes project.yaml to tmp_path, so base = t. The relative row chdirs to t/src, where `pkg/...` does not exist, so a cwd-based resolver refuses there (P1, P2 killed).
- Commit body: `C: the `factory` is not an executable refusal names its door (AR-9).` and `tier: builder`.

## Trail

Read: the brief; re-review t-10631LOQ whole; the hand-back; the diff and commit body; arm.py 755-815, 850-920 and the card-field grep; test_score.py 492-540, 590-655; dispatch.py MECH_CLAUSE and MECHANISM; COORDINATOR Cost of a mechanism; N4 spec section 1, the AR line.
Control: `git status --porcelain` empty. Narrow (three tests): `27 passed in 9.71s`.
Probe (`python -B forge/tools/mutate_once.py --root /home/user/wt/t-10621LOQ --target measure/tools/arm.py ...`):
- P1 factory_path `os.path.join(base, card["factory"])` -> `card["factory"]`, test test_package_gate_resolves_links_as_go_does: `1 failed, 3 passed` [relative-None], outcome: killed
- P2 install_factory `exe = factory_path(card, base)` -> `exe = os.path.realpath(card["factory"])`, same test: `1 failed, 3 passed` [relative-None], outcome: killed
- P3 check_factory drop `card["factory"] and`, test test_prepare_refuses_and_leaves_no_clone: `18 passed`, outcome: survived (equivalent in outcome, see Seam; fix 1 makes it killable)
After: `git status --porcelain` empty.
DoD: `241 passed in 30.09s`.
