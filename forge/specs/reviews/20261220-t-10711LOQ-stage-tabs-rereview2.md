# Re-review t-10717LOQ of builder t-10711LOQ, fix round 2 (diff 9830886d..7447fab6)

verdict: fit_with_fixes
blocking: 0

## Earlier findings (rereview t-10715LOQ)

- finding 1 (blocking, nesting in page.go::stageRows): done. The new method `(*stageRow).add` (page.go, right after `named`) holds the four statements of the old inner loop body word for word: `launches++`, `g = g.with(g)`, and `addOnce` when `v != ""`. stageRows calls `row.add(g, v)` and then `named(&row.subs, r.session).add(g, v)`. That is the same order and the same receivers as the old `for _, x := range []*stageRow{row, named(...)}`, so the behaviour is unchanged. stageRows now nests 2 deep (for runs / for launches) and add nests 1 deep. stageTable is still at the cap of 3 (for rows / for subs / if); the round added a statement there, not a level.
- finding 2 (non-blocking, the session id was cut by bytes): done. stageTable now cuts on `[]rune(s.name)`, `string(rn[:min(8, len(rn))])`. An ASCII id gives the same bytes as before, so the output is byte-identical except where a multibyte character sits in the first 8 bytes (edge 1 holds). The new TestStageTabs clause kills the old byte cut (probe 2 below), so this has now been checked; the builder had not shown it.

## Verdict lines

- tests: fit_with_fixes. The new world kills the byte cut through `agent 1 (Sé123456)`. The `utf8.ValidString` clause next to it cannot fail in this world (fix 1). No duplicate row. No new file. The extra buildPage costs 0.03 s.
- DUPLICATION AND CONSISTENCY: fit. `add` replaces the inline loop body and has no second copy. none found: grep `launches++` in factory/tools/dashboard/page.go gives 1 hit, inside `add`. The other `addOnce(` hits are on why, keys and files lists, not on stage rows. The rune cut is the only id cut in stageTable.
- CODE QUALITY: fit. `add` is 7 lines. Nesting is within the cap (see finding 1). gofmt -l and go vet print nothing.
- one road / factory node / VARIETY: unchanged by this round. An id of any script is cut by characters, blocks no stage, and is never defaulted.
- seams: fit. Both edits are local to page.go and nothing is reordered. The Sum still excludes the sub-rows: in probe 2's output QA-1 has sub-rows with 1 + 1 launches, a stage row with 2, and Sum launches 2 (edge 2 holds).
- class completeness: other cuts of a session id in page.go were checked: grep `\[:min(` gives 2 hits: the rune cut, and `names[:min(len(names), 10)]`, which caps a list and does not cut an id. The axis was empty/short input: `min(8, len(rn))` covers ids shorter than 8 (S2 renders `agent 2 (S2)`).

## Findings

1. (non-blocking, tests) page_test.go::TestStageTabs, the `mb` world clause (`!utf8.ValidString(sec)`). With id `Sé1234567890` the 8th byte boundary lies between `5` and `6`, not inside `é`. So the old byte cut gives `Sé12345`, which is valid UTF-8. Only the `Contains` half kills, and the ValidString half can never fail here. The comment says the clause guards a mid-rune cut, and it does not. Fix: put the multibyte character across byte 8, for example `S123456é90` (the rune cut gives `S123456é`; the byte cut gives `S123456` plus a lone 0xC3, so both halves fail on the old code). Or drop the ValidString half and its import.

## Spot-checks

- Builder claim, "rune-cut test fails on the old byte cut": reproduced (probe 2: killed). The control run was green in the same tree.
- Builder claim, "nesting within the cap": read stageRows and add (page.go, `add` through `merged(by)`). Confirmed.
- CI: 7447fab6 is not pushed (`git branch -r --contains 7447fab6` prints nothing), so there is no ratchet run to read.

## probes (forge/tools/mutate_once.py --root /home/user/wt/t-10711LOQ --target factory/tools/dashboard/page.go --package tools/dashboard --test TestStageTabs; each control PASS)

1. `string(rn[:min(8, len(rn))])` -> `s.name[:min(8, len(s.name))]`. Mutant `page.go:850:5: declared and not used: rn`, build failed. outcome: invalid.
2. `string(rn[:min(8, len(rn))])` -> `s.name[:min(8+0*len(rn), len(s.name))]` (the old byte cut, with rn kept in use). Mutant FAIL page_test.go:787 `multibyte session id not cut at 8 characters`, and the rendered sub-row reads `agent 1 (Sé12345)`. outcome: killed.

Before the probes, `git status --porcelain` printed nothing. After them it printed 0 lines, and the sha256 of page.go is 300c60fd...9dfdf, the same as `git show HEAD:factory/tools/dashboard/page.go | sha256sum`. No hand copy, checkout or restore was used.

## Trail

- Read: the earlier verdict in full; the diff 9830886d..7447fab6 in full; page.go from the stageRow type through stageTable's Sum line (the struct, named, add, stageRows, canon, stageTable).
- Ran: the two mutate_once runs above; `gofmt -l tools/dashboard` and `go vet ./tools/dashboard/` (both empty); `git branch -r --contains 7447fab6` (empty).
- The DoD test command's output is in the hand-back.
