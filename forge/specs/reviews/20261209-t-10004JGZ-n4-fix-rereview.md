# Re-review t-10006JGZ: N4 fix round, w/t-10004JGZ bbf26c4..dbb1128

This review covers the fix diff only (2 files, +25/-9). It checks the diff against review t-10002JGZ (fixes 1-3, finding 4) and the Lead's ruling in the amended N4 block: "duplicates counted among ids and keys only, a ref is coverage (t-10002JGZ f4)".

## Verdict lines

- fix 1 (owner words through words.read_registry): fit -- fixed. check_coverage.py:36-37 calls `words.read_registry(str(root))` and asserts `wordbook is not None and not werr`. `root` is already a Path by then (line 15), so `str(root)` never becomes "None". read_registry returns the record list (words.py:87), and the loop reads it unchanged. The raw `json` import is gone.
- fix 2 (guard off with no milestone record): fit -- fixed. test_serve.py:103-106 runs a position change on a store with no milestone record and asserts that plan.json changed and `tasks[1]["id"] == "T1"`. Traced: the mutant `if any(...)` -> `if True` raises ValueError there, so the mutant is killed. The milestone store is then written and the existing table runs as before.
- fix 3 (duplicate key, duplicate id, each red alone): fit -- fixed. X9 rows (test_serve.py:166-168): ids differ and X9 is outside `expected`, so only `Keys duplicated in the store` can fire. If check_coverage.py:30-31 is deleted, verify returns, so that mutant is killed. `green + [green[2]]` (:169-171): L-1BB has no key, so only `Duplicate record ID` can fire. If line 22 is deleted, verify returns, so that mutant is killed too.
- finding 4 (ruling: a ref is coverage): fit -- fixed. The new form is `invalid = held>1 or (held==0 and k not in mentioned)`, with `held = ids + keys` and `mentioned` = the ref ids of queue records. This is what the ruling says. Row :162-164 (A1 is a card and also L-1DD's ref) is green. Under the old `lookup != 1` it would count A1 as 2 and go red, so the row kills a revert. The edge "a key held by two records red" is the existing L-1CC row.
- builder deviation (registry written with `words.render([])`): fit -- fix 1 forces it. parse_bytes refuses a file without `schema: words/2` (words.py:88), so the old `json.dumps({"records": []})` would now be red.
- tests (Q5): fit_with_fixes -- one non-blocking fix (finding 1).
- DUPLICATION AND CONSISTENCY: fit -- the diff removes a second registry reader and adds no reader of its own. Grepped `json.loads`, `owner-words.yaml` and `read_registry(` in check_coverage.py: 0, 0 and 1 hits.
- CODE QUALITY: fit -- verify() grows by 0 lines net, nesting is unchanged, and no dead branch was added. `__import__("words")` (test_serve.py:135) relies on the sys.path entry that check_coverage adds. `from worklist import render` relies on the same entry, so this is style, not a bug.
- one road / VARIETY: fit -- no language, project or case branch. An unknown registry state gives a named red, never a pass.
- architecture: fit_with_fixes -- the commit says "axes: not a mechanism" and names no invariant. Fix 1 sits on I2's siblings axis 1 (finding 2). No reader is starved.
- class completeness: siblings axis 1 walked. check_coverage now reads both the store and the registry through their one readers. serve.py::snapshot's raw read is still N5's by name (unchanged by this diff).
- probe: none -- no mutation runner with `--root` exists in forge 2 (critic.md "tool: none yet"). The mutants above were traced by hand, not run.
- hygiene: fit -- `\r` count in the diff is 0.

## Findings

1. forge/tests/test_serve.py:157 -- not blocking, fix before merge advised. The L-1CC row uses `match="duplicated"`, and that text matches both guards. Mutant: delete `held[k] > 1 or` at check_coverage.py:28. Trace: A1 has held 2 and is not 0, so it is not in `invalid`. The keys guard then raises "Keys duplicated in the store: ['A1']", which still matches, so the mutant survives. The clause is the only door for a record id equal to an expected key: non-L ids can exist (worklist.py:320 gives them 0), and `keys` never counts ids. Fix: `match=r"source keys: \['A1'\]"`. This needs no new row.
2. Commit dbb1128 body -- not blocking. It should name I2 (siblings axis 1, the registry reader) instead of "not a mechanism". This can be done when the branch is squashed.

## Seam and class notes

- check_coverage.py: localized, nothing reordered. The 15 unlinked W ids are phase 1a content (non-goal) and are not judged here.

## Spot-checks

- Builder's witness: I re-ran the new verify() on review t-10002JGZ's scratch store, which was imported earlier at bbf26c4. I did not run import-board. Result: the key asserts and the registry read pass, then `Unlinked decision records:` lists 15 W ids (W-459HOU..W-475JGZ). Positive control: the scratch tree's own bbf26c4 verify on the same store gives `Missing or duplicated source keys: ['C4-1', ..., 'A36']`, the 13 keys. The builder's claim reproduces.

## Trail

Read: CLAUDE.md, critic.md, hdr28, n4-fix1.diff whole, review t-10002JGZ, draft N4 block and I1-I9, check_coverage.py 1-60 at dbb1128, words.py 77-108, test_serve.py 1-171, worklist.py is_queued and its id-grammar lines.
Commands (tails):
- `git status --porcelain` in /home/user/wt/t-10004JGZ: empty; HEAD dbb1128.
- `python -B -m pytest forge/tests/test_serve.py -q` -> `7 passed in 0.12s`
- new verify on scratch: `RED Unlinked decision records: {'W-471HOU', ... 'W-467JGZ'}` (15)
- bbf26c4 verify on the same scratch: `RED Missing or duplicated source keys: ['C4-1', 'C4-3', 'C4-6', 'C4-7', 'A1', 'A3', 'A12', 'C3-1', 'C3-2', 'C3-3', 'C3-5', 'C3-8', 'A36']`
- `git diff bbf26c4..dbb1128 | grep -c $'\r'` -> `0`
