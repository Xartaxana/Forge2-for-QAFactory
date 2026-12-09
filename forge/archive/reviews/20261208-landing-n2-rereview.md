N2 fix round (dee6ae3..7a4cc09, w/t-9761JGZ): blocker -- findings 1, 3, 4, 5, 10 of t-9762JGZ fixed, 2 fixed in its refused half; the new finding-4 row stubs the helper it claims to guard, so probe M3 (writable stops testing the seal) survived 113/113 (A); base_check returns a str or a tuple where its module answers (value, why) (C). blocking findings: 2 (A, C). failure_class: capability.

# Landing N2 re-review -- critic t-9763JGZ

scope: `git diff dee6ae3..7a4cc09` (2 files: forge/tools/worklist.py, forge/tests/test_worklist.py), commits afff379 (builder fix round) and 7a4cc09 (the Lead's cmd_check split), judged against review forge/specs/reviews/20261208-landing-n2-n3-code-review.md findings 1-5 and 10. N3 is out of scope.

tests: blocker -- M1 killed, M2 killed, M3 survived (A); the kept-by-count half of finding 2 goes through a shortcut (B); expected values come from the card and D-48HOU; no duplicate row; the file stays one module world, 113 rows in 8.45 s.
class completeness: walked -- group members addressed by literal or position (`merge_group` `w` and `name != "state"`, `merge_sources` `rest` keys, the `merge3` both-sources post-check: no live defect, all three name the same two groups GROUPS holds); every `seal_of` caller (render, `sealed`, `merge3`'s merged seal: one predicate is left); both `contained` readers; the five `read_store` callers (four in worklist.py plus session_start.py) keep strict False.
one road: fit -- no new store, driver, config or door; `SEAL_ERR` is one text with three users.
factory node: n/a -- a forge tool, no factory file touched.
DUPLICATION AND CONSISTENCY: fix before merge -- the seal predicate now stands once (`sealed`; grep `seal_of\(data|seal mismatch|\.get\("seal"\)` over forge/*.py: tools hit only `sealed` and the `SEAL_ERR` constant, the grep's own control). Second form: `base_check` (C).
CODE QUALITY: fix before merge -- (C); no new function over 60 lines or 3 nesting levels (`base_check` is 7 lines, `sealed` 2).
VARIETY: fit -- an unknown git answer on the merge walk is still `cannot judge` with exit 2, now guarded by a row (`test_check_base_cannot_judge`); a broken store still refuses the write with its line named.
architecture: AR-13, AR-14 named in afff379 (finding 10 fixed for N2); the diff touches AR-13 (the seal: one predicate, the producer `render`, readers `sealed_store`/`writable`/`cmd_check` walked) and AR-14 (base judgement: `base_check` producer, `cmd_check` reader).
ratchet rows: none in the diff. The complexity claim in 7a4cc09 ("back under 20") is the crap ratchet's on CI; the branch is not pushed (`git ls-remote origin refs/heads/w/t-9761JGZ`: empty), so it was not read. exclusions that stay: none.
probe: M1 killed, M2 killed, M3 survived (runner with --root on a scratch export, see Trail).

## Findings

A. blocking -- forge/tests/test_worklist.py:806 `test_writable_uses_the_one_seal_reader` stubs `wl.sealed_store` with a function that returns the seal error whatever `strict` says. So the row checks only that `writable` calls a helper by that name. It does not check that a hand-edited store refuses a write. M3 (`read_store(root, True)` -> `read_store(root)` in `writable`, forge/tools/worklist.py:195) left all 113 rows green. What breaks: a store edited by hand with a stale seal takes an `add`, and `save` writes `render(...)`, which computes a fresh seal (worklist.py:83, :206). The hand edit is then sealed with no review, which breaks writable's own invariant ("no unreviewed edit"). The gap was there at dee6ae3 too: no row writes on a stale-seal store (grep `after the Lead reads` in forge/tests gives only this row). But this round rewrote that exact path and added a row that claims to guard it. Fix: replace the stub with a door row: `box.add("one")`, `edit(box, lambda d: d["records"][0].update(text="by hand"), reseal=False)`, then `add` -> exit 2, the `reseal --reason` text in out, store bytes unchanged. That row is cheaper (no monkeypatch), kills M3 and survives a later move to `sealed(data)` inside `writable`, which was the other form finding 4 allowed.
B. not blocking, fix this round -- forge/tests/test_worklist.py:767: the "one added is kept" half of finding 2 runs `merge3(hh(1), hh(1), hh(2))`. Ours equals the base there, so `merge_appended` returns theirs at worklist.py:887 before the count loop. Traced: with `spare[k] -= 1` dropped, a duplicate theirs adds while ours also changed is lost, and no row fails (the row at :750 has distinct entries, and the new rows take the shortcut or the refusal). Fix: make ours change too: `merge3(hh(1), D(R("L-1", history=[h("x"), h("y")])), hh(2))` -> history `[x, y, x]`.
C. fix before merge -- forge/tools/worklist.py:776 `base_check` (7a4cc09) returns the cannot-judge reason as a bare str and the judgement as a 2-tuple, and `cmd_check` (:811) tells them apart with `isinstance(found, str)`. Every other fallible reader in the same file answers `(value, why)`: `git_list`, `merge_losses`, `store_loss`, `sealed_store`, `read_store`. A caller written in the file's own form, `red, info = base_check(...)`, raises ValueError on a reason of any length except 2 and silently splits a 2-character reason. Fix: `return [], [], why` / `return red, info, None`, and in `cmd_check` `red2, info2, why = base_check(...)`. Outputs and exit codes stay as they are.
D. not blocking -- forge/tests/test_worklist.py:687: the row-4 assertion tests `"conflict:"`, the id and `"state"` each against the whole output, not against one line. Today only the driver's line carries the id and "state" (DOOR and git's CONFLICT line hold neither; DOOR read in words.py), so it holds. The scoped form costs nothing: `any(l.startswith("conflict:") and x in l and "state" in l for l in out.splitlines())`.

## Earlier findings, one by one

- 1 fixed -- `merge_group` takes the owner member by name (`fs.index("owner_source." + name)`). The release twin row is at :762-764, and M1 (`w = 1`, the old position) is killed by it. Priority is unchanged (index 1 either way). The proposed class guard (`base_problems` against each side) was not taken; it was marked as the Lead's word and stays the Lead's.
- 2 partly fixed -- the refused half (`hh(2), hh(2), hh(1)` and the repeats row) kills the earlier set mutant by trace: `{x} <= {x}` passes and the row expects a problem. The kept half is B.
- 3 fixed -- (a) clash row (merge3 with two bodies -> `clash, two different records`); (b) `test_check_base_cannot_judge`: git fails on `rev-list` -> exit 2 `cannot judge: boom`, and the only `rev-list` on that path is `merge_losses`'s (git_list uses rev-parse, ls-tree and show); (c) base with a bad seal -> merged `[]`, and flipping `merge_bytes`'s base to strict yields `base: ... seal mismatch`, which kills it by trace; (d) the row-4 driver line is asserted (D).
- 4 fixed in code (one `sealed` predicate, three users); its row is A.
- 5 fixed -- `stopped` returns the merge's completed process, as its docstring now says.
- 10 fixed for N2 (AR-13, AR-14 in afff379).

## Builder deviations and the Lead's split

- `SEAL_ERR` constant: fit. All three texts are byte-equal to dee6ae3's (sealed_store `<name>: written outside ...`, writable `... (seal mismatch): after the Lead reads the diff, ...`, check `red: written outside ...`).
- `read_store(root, strict=False)`: fit. The default keeps the other five callers as they were. `writable` picks its text with `err.endswith(SEAL_ERR)`, so the text decides the branch. No `parse_store` or OSError text ends that way (parse_store read), so this is a note, not a finding. `data, err = read_store(root)` plus `if data and not sealed(data)` would have needed neither the parameter nor the suffix test.
- `stopped` returns the merge process: fit (F5).
- F4 red-before traced by reading: my own trace agrees. At dee6ae3 `writable` did not call `sealed_store`, so the stub had no effect and `add` exited 0. That red is about the stub, though, not the behaviour (A).
- `base_check` keeps outputs and exit codes: traced line by line against dee6ae3. The same `why or why2` test, the same `born` info appended after the existing info, the same red order (the seal line, then base problems, then losses), and exit 2 with the same text. The rows `test_check_base_red`, `test_check_without_base_and_born`, `test_git_error_is_unknown_never_absent` and `test_check_base_cannot_judge` are green. The form is C.
- No new logic beyond the fixes: `return rows, data or {...}` is equal to the old `data is None` branch (parse_store's data is never an empty dict).

## Seam and class notes

- The N2 DoD selection `-k "merge or git_list"` does not select two of the new rows (`test_check_base_cannot_judge`, `test_writable_uses_the_one_seal_reader`): 12 selected of 113. I ran them by name (2 passed) and ran the whole file (113 passed). This is for the Lead's next DoD line, not a builder finding.
- Group-literal sibling (class note): a third GROUPS entry with an owner member would need edits in `merge_group`, `merge_sources` `rest` and the `merge3` post-check. No current input fails, so this is not a finding. One derived tuple of owned groups would bring the three together; that is the Lead's call.

## Spot-checks

- One predicate: forge/tools grep `seal_of\(` -> render :83, `sealed` :112, merge3 :991; control: the same grep finds the test sites :92, :683, :750.
- Real config untouched: `git config --get-all merge.forge-store.driver` in w/t-9761JGZ -> rc 1 after all runs; `git status --porcelain` empty before and after.

## Trail

- Read: review t-9762JGZ whole; `git diff dee6ae3..7a4cc09`; both commit bodies; worklist.py `parse_store`, `sealed`..`read_store`, `writable`, `save`, `git_list`, `unborn`, `base_check`, `cmd_check`, `merge_appended`..`merge3`, `merge_bytes`, `driver`, `store_loss`, `merge_losses`; words.py `DOOR`, `ABORT_ANY`; test_worklist.py `edit`, `repo`, `test_check_base_red`, `stopped`, the states row, `test_merge3_both_sides_and_rules`, the two new rows.
- N2 DoD in /home/user/wt/t-9761JGZ, FORGE_SESSION=t-9763JGZ-critic, `-p no:cacheprovider`: `12 passed, 101 deselected in 7.61s`; `worklist.py check` -> `no base: owner-value and history rules not judged` rc 0; `words.py check` rc 0; `refs.py check` -> `refs: green`; `check --base dee6ae3` -> `green` rc 0; the two new rows `2 passed, 111 deselected in 0.37s`; whole file `113 passed in 8.45s`.
- Mechanical layer: no builder tails attached verbatim; the dispatch's test line had me run the DoD (above).
- Probe: `git archive 7a4cc09` into scratchpad/t-9763JGZ-1/tree, then git init plus one commit; `git status --porcelain` empty; control `113 passed in 8.33s`. Runner scratchpad/t-9763JGZ-1/mut.py (--root, byte copy, apply, pytest on the whole of forge/tests/test_worklist.py, restore, sha256):
  - M1 release tie-break `w = fs.index(...) if name != "state" else 0` -> `w = 1`: `FAILED test_merge3_both_sides_and_rules - KeyError` at :764 (the row's own read of `owner_source`, in the body, not at collection), `outcome: killed sha256 ok`.
  - M2 seal predicate `sealed` -> `return True`: `FAILED test_check_base_red[seal] - assert (0 == 1)`, `outcome: killed sha256 ok`.
  - M3 writable `read_store(root, True)` -> `read_store(root)`: `113 passed in 8.28s`, `outcome: survived sha256 ok`.
  - Tree `git status --porcelain` empty after all three.
