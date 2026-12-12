# Review t-10237PKP (node L-423PKP): builder t-10236PKP, commit 8e9a51cc on w/t-10236PKP -- words.py binary skip

## Verdict lines
- words.py is_binary + rule_files filter: fit -- the walk now skips the PNGs; the 10 real PNGs that turned CI run 48905211867 red are skipped when planted under forge/visual, and the check exits 0
- tests (test_words.py +5 CHECK rows): fit_with_fixes -- rows 1-2 are red before and green after; row :136 duplicates :118, row :137 cannot tell a skipped file from a judged one, and the upper-case suffix edge has no row (F3, F4)
- class completeness: fit_with_fixes -- universality.py walks every file under factory/ and goes red on a planted PNG (F1); the other walkers are cleared below
- duplication and consistency: fit_with_fixes -- the NUL-in-first-8192-bytes test already exists in dispatch.py read_text, and the two copies disagree on what counts as binary (F2)
- code quality: fit -- is_binary is 10 lines with one nesting level; the name says what it does; no dead branch; every result is read. none found beyond F2: grepped forge/tools and forge/hooks for binary, b"\0" and 8192
- variety / error direction: fit_with_fixes -- a skipped file is never named in the output, so a text file with a binary suffix becomes a silent pass (F5)
- one road: fit -- BINARY_SUFFIXES lists file types, not a language, runner or project; no exclusion of a project
- architecture: fit -- no AR-n is touched (AR-n are the factory frame's invariants; words.py is a forge checker); it has one reader (citation_findings) and no twin
- ratchets: not read -- the branch is not pushed (git ls-remote is empty, gh run list is empty), so no CI run exists; it must be read before merge
- probe: none -- forge 2 has no mutation runner that takes --root (tool: none yet); kill power was traced by hand below
- overall: fit_with_fixes, 0 blocking

## Findings
1. Sibling walker missed (class: a binary under a walked root turns a CI job red). Surface: `ratchets.files_of(root, ["factory/**"])` read through the strict `ratchets.utf8_of`, at forge/tools/universality.py:121-122. Input: the PNG `factory/plant.png`. Output: `new: factory/plant.png cannot parse: UnicodeDecodeError ... 0x89`, exit 1; without the PNG, exit 0 (python3.12, trail). The commit line `axis 1: n/a ... the sibling walker refs.py` misses this. Not blocking the words merge. The Lead either widens the round or sends a sibling builder, and that choice is the Lead's. Replacement: `files_of` callers that read every file skip a binary through one shared predicate (F2).
2. Second binary predicate (forge/tools/words.py:242-251 against forge/tools/dispatch.py:481 `b"\0" not in raw[:8192]`). The two copies disagree: a .pdf with no NUL counts as text in dispatch and as binary in words. Reusing read_text as-is would be wrong, because it refuses non-UTF-8 and words judges it. Replacement: put one `is_binary(root, rel)` in ratchets.py next to raw_of/files_of, and have words, dispatch and universality (F1) call it. This is a fix of this round or a convergence node, and that choice is the Lead's. Not blocking.
3. forge/tests/test_words.py:136 (`b"\xff(case: W-9)"`, not UTF-8, still judged) duplicates test_words.py:118 (`CLAUDE.md` `b"\xff W-9 rule"`). CLAUDE.md now goes through the same is_binary filter, so :118 already kills the "high byte is binary" mutant. Cut :136. Not blocking.
4. forge/tests/test_words.py:137 (empty file -> `0 citations`, exit 0) has no killing power: skipping or judging an empty file prints the same thing. Cut it. Also forge/tests/test_words.py:133: rename `forge/pic.png` to `forge/pic.PNG`. That one row then covers the suffix and the case edge. Traced: dropping `.lower()` at words.py:244 survives every current row. Not blocking.
5. Silent skip (words.py:261). Witness: the text file `forge/visual/textpdf.pdf` holding `(case: W-9998XYZ)` is red on the parent and absent on the fix, with no line naming it. The repo's own reader names what it skips (dispatch.py:549 `readers: N files not read (... binary ...)`), and words.py already has a `listed:` line for "not judged" (factory_design_findings, F2 t-9572). Replacement: one aggregate `listed: N files not judged (binary): <first>` line. Not blocking.

## Edges (dispatch header)
- text file with a binary suffix (.pdf): skipped, as witnessed. Acceptable only with F5's listed line, since rule files are .md and a real PDF's text is compressed anyway.
- NUL past 8 KiB: still judged. Witness: `late.bin` (9000 x bytes, then a NUL and W-9997XYZ) is red on both trees. That is a loud false red, which is the safe direction. Every format in the suffix list except PDF/GIF carries a NUL in its first 16 bytes (the PNG head is `89 50 4e 47 0d 0a 1a 0a 00 00 00 0d`).
- unreadable file: is_binary returns False on OSError, then text_lines returns None and the file yields no lines. That is unchanged from the parent (words.py:361 "an unreadable file holds no rule text"). Traced, not witnessed (the tree runs as root).
- symlink: isfile and open both follow the link, so the target's bytes decide; a dangling link is dropped by isfile as before; os.walk does not descend into linked directories. Traced only.
- suffix case: `rel.lower()` covers it. Witness: `plant2.PNG` is skipped on the fix and red on the parent. There is no row for it (F4).

## Seam and class notes
- rule_files has one caller (citation_findings, words.py:356) and no outside importers (grep for rule_files/is_binary/text_lines in forge/*.py finds only dispatch.py's own context_lines). The change is additive in a filter, with nothing reordered.
- Walkers cleared: refs.py tracked() reads only scan/path_scan globs. Every one is .md, .yaml or a named file (forge/refs.json), and strict() refuses non-UTF-8 loudly. size_ratchet: the budgets.json paths are .md/.py/.go globs. ratchets.py:305 reads python only. journal.py:372 reads .jsonl. carry.py reads ledgers. session_start reads *.md, hooks *.py and dot-less git hook names. principle_findings reads fixed names plus agents *.md. Positive control: the same grep hit refs.py:111 os.walk and universality.py:121.

## Spot-checks
- Red-before claim `2 failed, 104 passed`: reproduced (the new test file run against the parent words.py) with AssertionError on rows 42/43, not an import error.
- "real tree exit 0, output identical": reproduced on the fix clone: 1295 citations, exit 0. No binary is under forge/, factory/ or .claude/agents on origin/main: 0 hits, against 10 hits for the same grep without the root filter. The base is origin/main e359a899: yes.
- CRLF: none in either file, before or after.

## Trail
- Read: words.py:230-261, 327-365; refs.py:100-125 and the forge/refs.json scan keys; ratchets.py:210-240; universality.py:40-41, 115-123; dispatch.py:475-483, 549; test_words.py:112-137; gh run 48905211867 words job: `red: forge/visual/1-agent-builds-route.png:8430: D-3I malformed id ...` and 3 more.
- Fix clone t-10237PKP-1 (8e9a51c): `pytest forge/tests/test_words.py -q` -> `106 passed in 2.36s`; `words.py check` -> `1295 citations`, `14 principle citations`, listed only, exit=0.
- Planted (scratchpad/t-10237PKP-tools/plant.py): plant.png, plant2.PNG and plant3.dat, each a PNG head plus ` W-9999XYZ ` among NULs; textpdf.pdf; late.bin. Fix: `1296 citations`, only `red: forge/visual/late.bin:1: W-9997XYZ no such record`, exit=1. Parent (git archive 426a96e5 into t-10237PKP-2): `1300 citations`, red on late.bin, plant.png:4, plant2.PNG:4, plant3.dat:4 and textpdf.pdf:1, exit=1.
- With late.bin and textpdf.pdf removed and the 10 repo visual/*.png copied into forge/visual: fix `1295 citations`, exit=0. Parent `1330 citations`, 14 red lines (11 from the real PNGs, e.g. `forge/visual/2-team-notices-gap.png:1051: D-81 no such record`, plus the 3 plants), exit=1.
- Parent with the new test file: `2 failed, 104 passed in 1.06s` (FAILED rows `a NUL in the first 8 KiB -> skipped` and `a .png with no NUL -> skipped by suffix`).
- universality (python3.12, fix clone): with factory/plant.png -> `new: factory/plant.png cannot parse: UnicodeDecodeError: 'utf-8' codec can't decode byte 0x89 in position 0`, exit 1; without it -> `raises not judged: no base`, exit 0. On python3.13: `not judged here: python 3.13, basis 3.12`, exit 3.
