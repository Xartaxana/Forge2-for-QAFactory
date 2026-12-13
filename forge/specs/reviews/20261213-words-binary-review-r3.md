# Review t-10254AMX (node L-423PKP), r3: builder t-10253AMX, aeca3261..6dc5c365 on w/t-10253AMX -- fixes of r2 F1, F2, F3, F4a

## Verdict lines
- r2 F1 (ratchets.py import comment): fit -- the comment now names rule_files and citation_findings. A grep of words.py for `import ratchets` finds exactly those two late imports (words.py:243 in rule_files, words.py:347 in citation_findings) and none at the top, so the comment matches the import graph.
- r2 F2 (dead late import in dispatch.read_text): fit for the instance -- line 480 is deleted and its second clause is kept as a comment. Its sibling in the same file, dispatch.py:573, is still there (N1).
- r2 F3 (words.text_lines blind to UTF-16): fit -- a file that starts with FF FE or FE FF is decoded as UTF-16 with `replace`. The planted BE file and LE file both go red on the right line (trail). The docstring names the BOM-less UTF-16 case. UTF-32 is a neighbour that is still silent, and the docstring does not tell it apart from the other cases (N3).
- r2 F4a (bin0.md row): fit -- `bin0.md` `b"a\0b"` expects `invariants: bin0.md: no head form`. head_lines (dispatch.py:506-510) returns that string only when read_text gave text. A NUL guess in read_text would give `not text, not read`, so this row kills that guess (traced, not probed).
- changed NUL row (test_words.py `forge/u.md`): fit -- it keeps its purpose. The old input `b"\xff\xfe\x00 W-9 x"` now decodes as UTF-16 to `' ⵗ‹�'`, so no NUL text would be left to judge. The new input `b"a\x00 W-9 x"` is valid UTF-8 with a NUL in a .md file, and it is still judged red.
- tests: fit_with_fixes -- the u16 row is a real red-before (reproduced). Its expected value comes from r2 F3. One mutant on the F3 edge survives every row (N2, does not block).
- class completeness: blocker -- the F2 class (a dead late `import ratchets` in dispatch.py) has a second member at dispatch.py:573 (N1). The encoding surface of F3 was walked: LE, BE, odd length, BOM-less UTF-16, UTF-8 BOM and UTF-32. UTF-32 is left over (N3). Its executor is this fix round.
- duplication and consistency: fit -- `utf-16` occurs once in forge/tools and forge/hooks (words.py:236). The diff extends the existing reader and adds no new one. words.text_lines and dispatch.read_text were two byte readers with different contracts before this diff, and the diff does not add a third.
- code quality: blocker -- N1 (a dead import plus a comment that misstates it, fix before merge). Layout note: in test_dispatch_paths.py the continuation line `(["syn.py"], ...` sits at column 0. That is not a finding, because it masks no bug.
- variety / error direction: fit_with_fixes -- valid UTF-8 never contains the bytes 0xFE or 0xFF, so the new branch only touches files that were already invalid UTF-8, and no valid UTF-8 file changes outcome. A UTF-32 file still passes silently (N3, pre-existing).
- one road: fit -- the branch tests byte-order marks, which are an encoding, not a language, runner or project.
- factory node: n/a -- forge tooling only. factory/u16.md exists only as a test fixture.
- architecture: fit -- no AR-n invariant is touched. text_lines keeps its readers (words.py:219, 321, 337, 339, 356, 391), and its return shape is unchanged.
- ratchets: none raised -- the 5 changed files include no ratchet data file. CI is not read: `git ls-remote origin w/t-10253AMX main` returns only main, so the branch is not pushed and has no CI run.
- probe: none -- forge 2 has no mutation runner with `--root` (tool: none yet). `grep -lic mutat forge/tools/*.py` is empty, while the same form for `--root` matches 16 files. Killing power was traced from the rows.
- overall: blocker, 1 blocking (N1); failure_class: recon

## Findings
1. N1, blocks the merge (code quality and class completeness: a sibling of r2 F2). forge/tools/dispatch.py:573 in context_lines has `import ratchets` inside a `try`. dispatch.py:41 already imports ratchets at module top, so this line does nothing. The handler's comment `# noqa: BLE001 -- Refuse, OSError or no import: said, ...` claims that a failed import is caught here. That cannot happen: a failing `import ratchets` stops dispatch at :41, before context_lines can run. Failure scenario: a maintainer trusts "no import" and moves the module-level import into this `try` "for robustness". Lines 440-441 and 481 then raise NameError. Origin: git blame gives commit 3fd17371 (2026-12-08), which predates this node. r2 F2 named only the instance at :480. Fix: delete :573, and drop "or no import" from the comment on the `except` line.
2. N2, does not block (tests, BE edge without a row). The u16 row uses `"...".encode("utf-16")`, which writes the platform's byte order. On the x86 CI host that is the LE BOM FF FE. Removing `b"\xfe\xff"` from the tuple at words.py:236 therefore survives every row. The dispatch edge "UTF-16 LE and BE with BOM decoded" is witnessed only by my plant (factory/be16.md red, trail). Fix: write the row as `codecs.BOM_UTF16_BE + "...".encode("utf-16-be")`, or add a BE row. That also makes the row independent of the host's byte order.
3. N3, does not block (variety: the encoding surface of F3, pre-existing). Input: factory/u32.md = `"line one\n(case: W-9994XYZ)\n".encode("utf-32")`. Output: no red. Its BOM FF FE 00 00 starts with FF FE, so the file takes the UTF-16 branch and decodes to NUL-interleaved text. The docstring sentence "any other file as UTF-8" is false for this file, and it names only BOM-less UTF-16 as unseen. On base the file is silent too, via UTF-8 replace. Fix in this round, cheapest first: extend the docstring clause to "a UTF-32 or BOM-less UTF-16 file is judged as replaced bytes (its ASCII is not seen)", or test the 4-byte UTF-32 BOMs before the 2-byte check. Executor: the N1 fix round. Choosing between the two is the Lead's call.

## Seam and class notes
- Siblings named by the dispatch. universality stays loudly red on UTF-16 (`cannot parse`, witnessed in r2; universality.py is not in this diff). dispatch.read_text decodes `utf-8-sig`, so a UTF-16 file gives `not text, not read` and is counted in `readers: N files not read`. The three readers now behave differently on UTF-16 (words decodes it, universality refuses, dispatch names it unread), but each one is loud and none passes silently.
- UTF-8 BOM: unchanged path. factory/u8bom.md went red on line 2.
- Odd-length UTF-16 (a stray trailing byte): `replace` keeps it judged. factory/odd16.md went red on line 2.
- Line numbers on UTF-16 are correct: the plants cite on line 2 and are reported as `:2:`.
- CRLF: 0 in all 5 changed files.

## Spot-checks
- Builder's red-before "only the u16 row failed on aeca3261": reproduced. Tests at 6dc5c365 over the code of aeca3261 give `1 failed, 202 passed`, and the failure is the u16 `test_check` row, an assert inside a run (not an import or collection error).
- Builder's witness `357 passed`: reproduced. `words.py check` exit 0: reproduced (1320 citations, 0 `not judged` lines).
- Builder's claim that the old u.md input now decodes as UTF-16: reproduced (`' ⵗ‹�'`).
- Negative claim "no other utf-16 decode": a grep for `utf-16|decode("utf-8", "replace")` over forge/tools and forge/hooks gives 1 utf-16 hit (words.py:236). The positive control is 8 `replace` hits of the same shape in other tools.

## Trail
- Read: the r2 verdict; `git diff aeca3261..6dc5c365` (5 files, +12/-7); dispatch.py:30-45, 496-512, 565-580; words.py:340-350; `git blame -L 573,573 forge/tools/dispatch.py` -> `^3fd17371 (Claude 2026-12-08 ...)`.
- Clone /tmp/claude-0/s/460077150544/scratchpad/t-10254AMX-1/r at 6dc5c365. `git status --porcelain` was empty before the plants and after their removal.
  - `python3 -B -m pytest -q forge/tests/test_words.py forge/tests/test_budgets.py forge/tests/test_dispatch_paths.py forge/tests/test_dispatch_line.py` -> `357 passed in 14.77s`.
  - `python3 -B forge/tools/words.py check` -> exit=0, 0 `not judged`.
  - Plants be16.md (BE BOM, W-9991XYZ), le16.md (W-9992XYZ), nobom16.md (W-9993XYZ), u32.md (W-9994XYZ), u8bom.md (W-9995XYZ) and odd16.md (BE + trailing 00, W-9990XYZ) gave `1324 citations`, `red: factory/be16.md:2: W-9991XYZ no such record`, the same for le16.md, odd16.md and u8bom.md, no line for W-9993XYZ or W-9994XYZ, exit=1.
- Red-before tree /tmp/claude-0/s/460077150544/scratchpad/t-10254AMX-1/redb (`git archive aeca3261` plus the two test files from 6dc5c365): `1 failed, 202 passed`.
- `git ls-remote origin w/t-10253AMX main` -> main only (5e9d1cd).
