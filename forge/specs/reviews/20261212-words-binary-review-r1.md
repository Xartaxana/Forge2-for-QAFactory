# Review t-10239PKP (node L-423PKP), r1: builder t-10238PKP, commit 9dc0324b on w/t-10238PKP against 8e9a51cc -- one is_binary predicate

## Verdict lines
- r0 F1 (universality walker): fit -- fixed; a planted PNG under factory/ is now `listed`, exit 0 (was `cannot parse`, exit 1); see N1 for the edge the fix opened
- r0 F2 (second predicate): fit -- fixed; `ratchets.is_binary` is the one copy, and words.rule_files, universality.scan and dispatch.read_text call it. A grep for `b"\0"`, 8192, is_binary and BINARY_SUFFIXES in forge/tools and forge/hooks finds no other copy
- r0 F3 (duplicate row :136): fit -- fixed; cut. The non-UTF-8-judged behaviour is still checked at forge/tests/test_words.py:118 (`CLAUDE.md` `b"\xff W-9 rule"`)
- r0 F4 (empty-file row, upper-case suffix): fit -- fixed; the empty row is cut and the row is now `forge/pic.PNG` (test_words.py:134). Dropping `.lower()` is killed there and by test_budgets.py:199
- r0 F5 (silent skip): fit -- fixed; words and universality each print `listed: N files not judged (binary): <first>`, witnessed (13 skipped, first named)
- N1 universality, UTF-16 text under factory/: blocker -- a guard input that was red is now green; the test input that covered it was edited (failure_class: spec)
- code quality: blocker -- N2 a lying import comment, N3 is_binary run twice per file (each is fix before merge, small)
- duplication and consistency: fit_with_fixes -- N4: the listed-line text is built twice (words.py:345, universality.py:127)
- tests: fit_with_fixes -- the red-before is real (AssertionError on the new universality row against the 8e9a51c tools). The 8191/8192 boundary rows have killing power. N5 lists the table rows that duplicate door rows (not blocking)
- class completeness: fit -- every walker r0 named is either on the one predicate or cleared. The re-grep of `os.walk` and `errors="replace"` over forge/tools and forge/hooks finds only words.py:242, refs.py:111 and journal.py:372 (.jsonl), plus single-file readers that r0 had already cleared. Positive control: words.py:242 is hit
- variety / error direction: fit_with_fixes -- a skip is now named, never silent. N1 is the one unknown that became a pass
- one road: fit -- BINARY_SUFFIXES is a file-type list, not a language or project name
- architecture: fit -- no AR-n touched; read_text, rule_files and scan keep their callers; the import cycle is broken by the late import in rule_files (works: words.py check runs, exit 0)
- ratchets: not read -- the branch is not pushed (`git ls-remote origin w/t-10238PKP` is empty; the control `main` -> e359a899; gh run list is empty)
- probe: none -- forge 2 has no mutation runner that takes --root (tool: none yet); killing power traced from the rows
- overall: blocker, 3 blocking (N1, N2, N3); failure_class: spec for N1, capability for N2 and N3

## New findings
1. N1, blocking. Surface: universality.scan (universality.py:122-123) skips every NUL-carrying file under factory/. Input: `factory/u16.md` = `"pytest and QAFactory rule\n".encode("utf-16")` (bytes `ff fe 70 00 79 00`). Parent 8e9a51c: `new: factory/u16.md cannot parse: UnicodeDecodeError ... 0xff`, exit 1. Fix: `listed: 1 files not judged (binary): factory/u16.md`, exit 0. The hardcode guard no longer reads a UTF-16 text file. Windows PowerShell 5 `>` writes exactly that encoding, so this is a real input, not a contrived one. The old row test_budgets.py:198 (`b"\xff\xfe\x00x"`, a UTF-16 BOM plus a NUL; t-1998 F2, Lead Q3: a broken file is red, exit 1) pinned this case. The builder changed its input to `b"\xff\xfex"` instead of keeping the red. Dispatch edge "the bad.txt row keeps its purpose": only partly. Non-UTF-8 without a NUL is still red; the NUL-carrying broken text lost its red. Replacement, one of two, the Lead's choice: (a) in universality a NUL file whose suffix is not in BINARY_SUFFIXES stays `cannot parse`, red, and the old bytes return as a row; or (b) the Lead records the narrowing of t-1998 F2 as a decision and keeps a row that asserts the listed line for the UTF-16 file. The r0 replacement prescribed the NUL test for universality without this edge, hence failure_class spec.
2. N2, fix before merge. forge/tools/ratchets.py:21 says `import words  # ... words imports journal only, so no cycle`. That is false now, because words.rule_files imports ratchets (words.py:246). A reader who moves that late import to the top gets the cycle the comment denies. Replacement: name the cycle and the late import in that comment.
3. N3, fix before merge. forge/tools/words.py:248 calls `ratchets.is_binary` twice per rule file, in two comprehensions. That is two opens and two 8 KiB reads for each of the roughly 300 files, and the two lists could disagree if a file changes between the passes. Replacement: one pass, e.g. `flags = {p: ratchets.is_binary(root, p) for p in found}`. universality.py:123 uses `f not in skipped` (a list scan per file). The same single-pass shape fixes it too.
4. N4, fix before merge (duplication). The text `"%d files not judged (binary): %s" % (len(skipped), skipped[0])` is built at words.py:345 and again at universality.py:127. Replacement: one builder next to is_binary in ratchets.py, which both call.
5. N5, not blocking (tests). forge/tests/test_ratchets.py:23-31 is a table on an internal helper that does I/O. TESTING rule 2 refuses a table for an unlisted function that does I/O, and the Layer-3 list is `none yet`. The door rows already cover its classes: `a.dat` duplicates test_words.py:133, and `a.PNG` duplicates test_words.py:134 and test_budgets.py:199. Rows to cut, weakest first: the `absent.md` assert repeated in all 7 rows (:31), Cyrillic (the same no-NUL class as `\xff` for this predicate), `a.pdf` (the same suffix class as `a.PNG`), `a.PNG`, `a.dat`. Keep: the 8191/8192 NUL boundary pair (it kills `read(8191)` and `read(8193)`), best as two rows at the words CHECK door. The neighbour test_text_file_offset_and_bom has the same shape and predates this node, so the Lead decides.

## Edges (dispatch header)
- import cycle words <-> ratchets: handled by the late import (words.py:246), witnessed. The comment at ratchets.py:21 now lies (N2).
- bad.txt row: keeps the non-UTF-8 purpose and drops the UTF-16/NUL case (N1).
- TESTING rule 5, measured with `git diff --numstat 426a96e HEAD` (node) and `8e9a51cc HEAD` (round). Node: tests +17/-1, code +28/-5. Round: tests +15/-5, code +28/-20. Added test lines stay below added code lines in both. Net for the round alone, tests +10 exceeds code +8, because the round moved 15 lines of code. The branch holds the rule.
- NUL at byte 8191 vs 8192: index 8191 is skipped, index 8192 is judged (a loud red, the safe side). Witnessed through words.py check and test_ratchets.py:26.

## Spot-checks
- Diff file = `git diff 8e9a51cc 9dc0324` in the clone, except for abbreviated index hashes. CRLF: 0 in all 7 files.
- Builder claim "words.py check output identical; universality exit 0": reproduced. Clean tree: 1295 citations, exit 0. universality: `raises not judged: no base`, exit 0.
- Red-before (universality row): reproduced, AssertionError, not an import error.

## Trail
- Read: r0 verdict, builder report, fix diff, TESTING.md, commit message 9dc0324; ratchets.py:18-23, 226-240; words.py:240-248, 340-346; universality.py:119-127; dispatch.py:470-483, 565-575; test_words.py:112-135; test_budgets.py:195-200; test_ratchets.py:20-31.
- Clone scratchpad/t-10239PKP-1/r at 9dc0324, `git status --porcelain` empty before and after the plants:
  - `python -B -m pytest -q forge/tests/test_words.py forge/tests/test_budgets.py` -> `228 passed in 6.79s`.
  - `python -B -m pytest -q forge/tests/test_ratchets.py -k is_binary` -> `7 passed, 181 deselected in 0.20s`.
  - `python3.12 -B forge/tools/universality.py`, clean -> `raises not judged: no base`, exit 0. With factory/plant.png (PNG head + ` W-9999XYZ `) -> `listed: 1 files not judged (binary): factory/plant.png`, `raises not judged: no base`.
  - The 10 repo visual/*.png plus textpdf.pdf, n8191.bin and n8192.bin planted under forge/visual (with plant.png): `words.py check` -> `1296 citations`, `red: forge/visual/n8192.bin:1: W-9996XYZ no such record`, `listed: 13 files not judged (binary): forge/visual/1-agent-builds-route.png`, exit 1.
  - factory/u16.md (UTF-16): fix -> `listed: 1 files not judged (binary): factory/u16.md`, exit 0.
- Parent tree scratchpad/t-10239PKP-2 (git archive 8e9a51c):
  - factory/u16.md -> `new: factory/u16.md cannot parse: UnicodeDecodeError: 'utf-8' codec can't decode byte 0xff in position 0`, exit 1.
  - The new test_budgets.py run against the parent tools (`-k universality`) -> `1 failed, 42 passed`, `FAILED ...test_universality[files17-...-listed: 1 files not judged (binary): factory/plant.PNG-cannot parse]`, AssertionError at test_budgets.py:205.
