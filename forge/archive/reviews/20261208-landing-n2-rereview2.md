N2 second re-review (7a4cc09..7322b77, w/t-9761JGZ): fit -- A, B, C, D of t-9763JGZ all fixed as proposed; probe M3 killed by the new door row, probe B killed by the changed row; check --base keeps its outputs and exit codes. blocking findings: 0.

# Landing N2 second re-review -- critic t-9767JGZ

scope: bounded per Architect L-165JGZ: `git diff 7a4cc09..7322b77` (commit 7322b77, 2 files: forge/tools/worklist.py +8/-8, forge/tests/test_worklist.py +8/-5), probes M3 and B only. Judged against review forge/specs/reviews/20261208-landing-n2-rereview.md findings A-D. Nothing else re-read.

tier: builder fix round (7322b77 says `tier: builder`); re-review tier critic.
tests: fit -- M3 killed, B killed. The new row `test_writable_refuses_a_stale_seal` is a door row with no monkeypatch, in the module's one `box` world. Its expected values (exit 2, writable's own reseal text, bytes unchanged) come from `writable`'s refusal and the invariant in its docstring. The changed count row's expected `[x, y, x]` comes from D-48HOU ("one added is kept") and the `merge_appended` docstring ("theirs' entries ours lacks by count"). No duplicate row: grep `after the Lead reads` in forge/tests hits only this row, and the earlier critic's grep agrees. The file has 113 rows, as before (one row renamed, none added), and runs in 9.46 s.
class completeness: none -- bounded re-review, siblings: none by the dispatch. One class check stays inside the diff: `base_check` has one caller (grep `base_check` over forge/*.py: the definition and worklist.py `cmd_check` only).
one road: fit -- no new store, door, config or text; the reseal text is still the one `SEAL_ERR` form.
factory node: n/a -- a forge tool, no factory file touched.
DUPLICATION AND CONSISTENCY: fit -- `base_check` now answers in the file's `(value..., why)` form like `git_list`, `merge_losses`, `sealed_store` and `read_store`. none found: grep `isinstance\(found` and `base_check` over forge/tools (one caller, which unpacks three).
CODE QUALITY: fit -- `base_check` is 8 lines, `cmd_check`'s base block 7. No new function, no dead branch, no unread result (`red2`, `info2` and `why` are each read).
VARIETY: fit -- an unknown git answer on --base is still `cannot judge: <why>`, exit 2, with no silent default (measured: `check --base nosuchref123` -> `cannot judge: cannot read ref nosuchref123`, rc 2).
architecture: AR-13 (the seal: `writable` reader, now guarded by a door row) and AR-14 (base judgement: `base_check` producer, `cmd_check` reader) are touched as in t-9763JGZ. Producer and reader changed together in one commit. 7322b77 does not name the AR-n again, but afff379 on the same branch names both and the landing carries all three commits, so this is not a finding.
ratchet rows: none in the diff. exclusions that stay: none.
probe: M3 killed, B killed (runner with --root on a git-archive export of 7322b77; see Trail).

## Findings

None blocking, none for this round.

Out of scope (for the work list, not this round): none found.

## Earlier findings, one by one

- A fixed -- forge/tests/test_worklist.py `test_writable_refuses_a_stale_seal` (was `test_writable_uses_the_one_seal_reader`). The stub is gone. The row hand-edits the store with `edit(..., reseal=False)`, which writes `"0" * 64` over the seal, then calls `add` and asserts exit 2, the reseal text and byte-equal store contents. Probe M3 (`read_store(root, True)` -> `read_store(root)` in `writable`): `FAILED test_writable_refuses_a_stale_seal` at :813, the `code == 2` assertion in the body. Killed. The row would also survive a later move to `sealed(data)` inside `writable`, because it tests behaviour, not a helper name.
- B fixed -- :767 now runs `merge3(hh(1), D(R("L-1", history=[h("x"), h("y")])), hh(2))` -> `[x, y, x]`. Traced: base [x] is contained in both sides; `t != b` and `o != b`, so the count loop runs: spare {x:1, y:1}, theirs x uses the spare, theirs second x is appended. Probe B (`spare[k] -= 1` -> `pass`): `FAILED test_merge3_both_sides_and_rules` at :767, the result was `[x, y]`. Killed.
- C fixed -- worklist.py `base_check` returns `[], [], why or why2` / `red, info, None`, and `cmd_check` unpacks `red2, info2, why` and tests `if why:`. Outputs and exit codes, traced: the old code returned the str only when `why or why2` was truthy, so `isinstance(found, str)` and `if why` take the same branch on every input. The same text is printed (`"cannot judge: " + why`) with the same `return 2`, and red and info are appended in the same order. Measured: `check --base dee6ae3` -> `green` rc 0; `check --base nosuchref123` -> `cannot judge: ...` rc 2; `check` -> `no base: ...` rc 0. Rows `test_check_base_red`, `test_check_without_base_and_born`, `test_git_error_is_unknown_never_absent` and `test_check_base_cannot_judge` pass (8 selected, 8 passed).
- D fixed -- :688 now asserts `any(l.startswith("conflict:") and x in l and "state" in l for l in ...splitlines())`, the scoped form proposed, on one line. Green in the whole-file run.

## Seam and class notes

- The `edit` helper (test_worklist.py, `reseal=False`) is reused, not copied: the row adds no new world builder.
- Only test rows and `base_check`/`cmd_check` changed in the diff; no other caller of `base_check` exists to update.

## Spot-checks

- Real config untouched: `git config --get-all merge.forge-store.driver` in /home/user/wt/t-9761JGZ -> rc 1 after all runs. `git status --porcelain` there was empty before and after.
- Scratch tree `git status --porcelain` was empty before the first mutant and after both.

## Trail

- Read: review t-9763JGZ whole; `git diff 7a4cc09..7322b77`; the 7322b77 body; worklist.py `writable`, `merge_appended`; test_worklist.py `edit`; grep of `base_check`, `sealed_store`, `read_store(` callers over forge/*.py.
- Whole file in /home/user/wt/t-9761JGZ, FORGE_SESSION=t-9767JGZ-critic, `-p no:cacheprovider`: `113 passed in 9.46s`. `-k "check_base or check_without_base or git_error_is_unknown"`: `8 passed, 105 deselected in 0.98s`.
- Probe: `git archive 7322b77` into scratchpad/t-9767JGZ-1/tree, then git init plus one commit; `git status --porcelain` empty; control `113 passed in 9.08s`. The runner is scratchpad/t-9767JGZ-1/mut.py, a copy of t-9763JGZ's: --root, byte copy, apply, pytest `-x` on the whole of forge/tests/test_worklist.py, restore, sha256 compare.
  - M3 `data, err = read_store(root, True)` -> `data, err = read_store(root)`: `FAILED ...::test_writable_refuses_a_stale_seal`, `1 failed, 112 passed in 8.96s`, `outcome: killed sha256 ok`.
  - B `spare[k] -= 1` -> `pass`: `FAILED ...::test_merge3_both_sides_and_rules`, `assert [... 'note': 'y'}] == [... 'note': 'x'}]` at :767, `1 failed, 108 passed in 8.38s` (-x stops at the first failure), `outcome: killed sha256 ok`.
- Mechanical layer: no builder tails attached verbatim. The dispatch's test line had me run the whole file and the probes (above).
