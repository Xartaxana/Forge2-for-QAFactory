# Review t-10256AMX (node L-423PKP), r4 (tier re-review): builder t-10255AMX, 6dc5c365..38d9fcb6 on w/t-10255AMX -- fixes of r3 N1, N2, N3

## Verdict lines
- r3 N1 (dead `import ratchets` in dispatch.context_lines): fit -- the late import is deleted. The `except` comment now reads `Refuse or OSError`. That matches the callee: ratchets.tree_names raises Refuse ("tree unreadable", ratchets.py in tree_names). dispatch.py now has one `import ratchets`, at :41 at module top. Its readers at :440, :441, :481 and :573 all use that name.
- r3 N2 (BE edge without a row): fit -- the new row `factory/u16be.md` = `codecs.BOM_UTF16_BE + "...".encode("utf-16-be")` does not depend on the host's byte order. It is red when the FE FF branch is missing (see Spot-checks).
- r3 N3 (UTF-32 not named): fit_with_fixes -- UTF-32 is now named in the docstring, and the code is unchanged (edge kept). But the new sentence is wrong for UTF-32 BE (F1).
- tests: fit -- there is one new row in the existing CHECK table, built in the same world. Its expected value comes from r3 N2, and it duplicates no row: the u16 row covers the LE BOM on x86, this row covers the BE BOM. The file budget is unchanged.
- class completeness: fit_with_fixes -- this time I walked the UTF-32 surface with both BOMs: LE FF FE 00 00 and BE 00 00 FE FF. r3 N3 named only the LE BOM, and the docstring copied that gap (F1). This fix round executes the residual. No other sibling is open: `import ratchets` appears once in dispatch.py and twice (late, commented) in words.py.
- duplication and consistency: none found -- `grep -n "import ratchets"` over dispatch.py and words.py, and the diff adds no reader or helper.
- code quality: blocker -- F1 (a docstring clause that misstates the path a file takes, the same class as r3 N1). There is no dead branch and no new function.
- no new logic: fit -- the code change is one deleted import line and two comment or docstring lines, plus one test row and `import codecs`.
- variety / error direction: unchanged -- UTF-32 files of either byte order are still silent, as on base. The docstring now names this, and the dispatch keeps it as a docstring-only edge.
- one road: fit -- byte-order marks are an encoding, not a language or project.
- factory node: n/a -- forge tooling only.
- architecture: fit -- no AR-n invariant is touched, and text_lines returns the same shape.
- ratchets: none raised (3 files changed, no ratchet data). CI not read: `git ls-remote origin w/t-10255AMX` prints nothing, so the branch is not pushed.
- probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet). I witnessed the kill of the BE row with a red-before tree instead (Spot-checks).
- overall: blocker, 1 blocking (F1); failure_class: recon (the r3 N3 walk named only the LE BOM)

## Findings
1. F1, fix before merge (code quality, docstring at forge/tools/words.py:233). The new sentence `A UTF-32 file (its BOM begins FF FE) takes the UTF-16 path` holds only for UTF-32 LE. Input: factory/u32be.md = `codecs.BOM_UTF32_BE + "line one\n(case: W-9982XYZ)\n".encode("utf-32-be")`, whose first bytes are `00 00 FE FF`. Its first two bytes are not in the tuple at :236, so the file takes the UTF-8 path. It decodes as valid UTF-8 with interleaved NULs, and its citation is not seen. So the sentence contradicts the docstring's own `any other file as UTF-8` for this file. The conclusion, "not seen", holds for both byte orders. Failure scenario: a maintainer adds UTF-32 support as the docstring describes it, by testing FF FE 00 00 before the UTF-16 check, and BE files stay silent. Fix (one line): `A UTF-32 file is not seen either: LE (BOM FF FE 00 00) takes the UTF-16 path, BE (00 00 FE FF) the UTF-8 path.`

## Seam and class notes
- The dispatch.py change stays inside context_lines and reorders nothing. The comment's narrowing to `Refuse or OSError` is true for tree_names. `except Exception` is unchanged and still catches anything else.
- CRLF: 0 in the diff.

## Spot-checks
- Builder's `358 passed`: reproduced (trail). 357 at r3 plus 1 new row.
- Builder's BE red-before: reproduced in an equivalent form without a hand edit. On the code of aeca3261 a BE-BOM file takes the UTF-8 path, which is exactly what the "drop b"\xfe\xff"" mutant does. The tests of 38d9fcb6 run over that code fail on the u16 row and the u16be row only, inside the run, not at collection.
- UTF-32 plants: u32le.md (FF FE 00 00, W-9981XYZ) and u32be.md (00 00 FE FF, W-9982XYZ). `words.py check` gave `1320 citations` and exit 0, which is the same count as the unplanted tree in r3. Neither ID is printed, so both files are silent.

## Trail
- Read: r3 verdict; `git diff 6dc5c365..38d9fcb6` (3 files, +6/-3); words.py:230-240; `grep -n ratchets forge/tools/dispatch.py` -> :41 import, uses :439-441, :481, :573; ratchets.py tree_names (`raise Refuse("%s: tree unreadable" % rev)`).
- Clone /tmp/claude-0/s/460077150544/scratchpad/t-10256AMX-1/r at 38d9fcb6. `git status --porcelain` was empty before the plants and after their removal.
  - `python3 -B -m pytest -q forge/tests/test_words.py forge/tests/test_budgets.py forge/tests/test_dispatch_paths.py forge/tests/test_dispatch_line.py` -> `358 passed in 14.29s`.
  - With the plants: `python3 -B forge/tools/words.py check` -> `1320 citations`, `14 principle citations`, exit=0, no W-998x line. First bytes: `b'\xff\xfe\x00\x00' b'\x00\x00\xfe\xff'`.
- Red-before tree /tmp/claude-0/s/460077150544/scratchpad/t-10256AMX-1/redb (`git archive aeca3261` plus test_words.py from 38d9fcb6) -> `FAILED ...test_check[records27-...F3 (r2)...]`, `FAILED ...test_check[records28-...N2 (r3)...]`, `2 failed, 103 passed in 1.01s`.
