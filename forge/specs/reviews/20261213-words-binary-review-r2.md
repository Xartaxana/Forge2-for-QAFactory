# Review t-10252AMX (node L-423PKP), r2: builder t-10251AMX, d3237518..aeca3261 on w/t-10251AMX -- binary suffix only (L-436PKP ruling)

## Verdict lines
- Architect's ruling, skip by binary suffix only: fit -- `ratchets.is_binary(rel)` (ratchets.py:227-228) is `splitext(rel)[1].lower() in BINARY_SUFFIXES`; it does no read and no NUL test. Callers: words.rule_files, universality.scan, dispatch.read_text
- ruling, a NUL file with another suffix stays red: fit -- witnessed. universality: `new: factory/u16.md cannot parse ... 0xff`, exit 1. words: `red: forge/visual/nul.md:1: W-9996XYZ no such record`, exit 1
- ruling, bad.txt rows unchanged: fit -- test_budgets.py `factory/bad.txt` `b"\xff\xfe\x00x"` -> 1 and `b"\xff"` + notes.md -> 1 are context lines of the diff, byte-equal to d3237518
- r1 N2 (import-cycle comment): blocker -- the comment was rewritten, but it is still false (F1); the diff adds a second misleading import comment (F2)
- r1 N3 (one pass per file): fit -- is_binary runs once per file in words.py:249 and universality.py:122. It is pure (a name test), so the two lists cannot disagree. The remaining `not in skipped` is a list scan with no I/O, and k = 0 on the real tree
- r1 N4 (listed text built once): fit -- `ratchets.listed_row` (ratchets.py:231-233) is the only builder; words.py:347 and universality.py:127 call it
- r0 F1 (universality walker): fit -- a planted `factory/plant.PNG` gives `listed: 1 files not judged (binary): factory/plant.PNG`, exit 0
- r0 F2 (one predicate): fit -- none found: a grep of forge/tools/*.py and forge/hooks/*.py for `".png"`, `.jpg`, `.pdf"`, `b"\0"` and 8192 hits only ratchets.py:223 and words.py:40 (WORDS_MAX, unrelated). Control: base dispatch.py held `b"\0"` (1 hit by `git show d3237518:` + grep)
- r0 F3 (duplicate row): fit -- not reintroduced. The new u.md row is a different input class from test_words.py `CLAUDE.md` `b"\xff W-9 rule"`: only u.md kills a NUL guess
- r0 F4 (upper-case suffix, empty-file row): fit -- `forge/pic.PNG` (test_words) and `factory/plant.PNG` (test_budgets); there is no empty-file row
- r0 F5 (silent skip): fit -- words prints `listed: 2 files not judged (binary): forge/visual/textpdf.pdf`, so a text .pdf is skipped and named
- tests: fit_with_fixes -- 7 added test lines against 31 added code lines (rule 5). Sources are legal (the ruling and its edge). The renamed dispatch rows keep their asserts. F4 is not blocking
- class completeness: fit_with_fixes -- all three walkers are on the one predicate; F3, a pre-existing UTF-16 blind spot in the same artifact, needs an executor
- duplication and consistency: fit -- none found beyond r0 F2's grep above. dispatch's `readers: N files not read (absent, binary, not UTF-8 ...)` is a different line with its own meaning, and it predates the node
- code quality: blocker -- F1 and F2: two import comments that misstate the import graph, one of them on a dead import (each is fix before merge, one line)
- variety / error direction: fit_with_fixes -- an unlisted suffix is judged, and a non-UTF-8 file goes loud red in universality. F3 is the one silent pass, and it is pre-existing
- one road: fit -- BINARY_SUFFIXES lists file types, not a language, runner or project
- factory node: n/a -- forge tooling only; nothing under factory/ is touched
- architecture: fit -- no AR-n touched; the walkers keep their single callers; rule_files' tuple return has one caller (words.py:346), checked by a grep of forge/**/*.py for `rule_files`
- ratchets: not read -- the branch is not pushed (`git ls-remote origin w/t-10251AMX main` returns main only), so no CI run exists. Base d3237518 is origin/main: no. It is one local commit ahead (d323751, L-440AMX plan v4); origin/main is 5e9d1cd
- probe: none -- forge 2 has no mutation runner that takes `--root` (tool: none yet). `grep -il "mutat|mutant"` over forge/tools/*.py is empty; the same form for `--root` hits 16 files. Killing power was traced from the rows (F4)
- overall: blocker, 2 blocking (F1, F2); failure_class: capability

## Findings
1. F1, blocks the merge (code quality, lying comment). forge/tools/ratchets.py:21 says `words imports ratchets back, but only inside rule_files (a late import)`. That is false: words.py:345 (`citation_findings`) imports ratchets late too. Failure scenario: a maintainer trusts the comment, treats citation_findings' import as free to hoist, and moves it to the top of words.py. That creates the top-level cycle words <-> ratchets the comment says does not exist. It works today only because both sides use attributes at call time, and a later `from ratchets import ...` in words would break it. This is the r1 N2 edge "import cycle comment honest", not met. Replacement, one line: name both late imports (rule_files, citation_findings) in the comment, or drop words.py:345 by having rule_files hand back the listed row. Which one is the builder's choice.
2. F2, blocks the merge (code quality, dead statement with a misleading comment). forge/tools/dispatch.py:480 `import ratchets  # late: the one binary-suffix predicate`. dispatch.py:41 already imports ratchets at the module top (`import ratchets  # noqa: E402 -- the crap scope`), so this import does nothing, and "late" tells a reader that dispatch cannot import ratchets at the top. Replacement: delete the line and keep its second clause (`a non-UTF-8 file is still "not text"`) as the comment on line 481.
3. F3, does not block (class neighbour in the same artifact, pre-existing). forge/tools/words.py:230-236 `text_lines` decodes as UTF-8 with `replace`. In a UTF-16 file the ASCII ids are spread out by NULs (`W\0-\09...`), so no citation is seen. Input: `factory/u16.md` = `"... (case: W-9998XYZ)\n".encode("utf-16")`. Output: no red for W-9998XYZ, on head and on base d3237518 alike (trail). The docstring "keys are ASCII, so a non-UTF-8 file is still judged" does not hold for UTF-16. The Architect's cause sentence names exactly this blindness. The dispatch edge "UTF-16 text stays judged and red" therefore holds in universality, while words judges the file but stays silent. The diff did not cause this. Executor: the Lead widens this round or opens a node for words.text_lines (read a UTF-16 BOM, or list such a file as not judged). That decision is the Lead's, and the replacement's design is not this critic's to fix (non-goal).
4. F4, does not block (tests, traced survivors). (a) A NUL guess re-added locally in dispatch.read_text (dispatch.py:481) survives every row. The rename bin0.md -> bin0.png in forge/tests/test_dispatch_paths.py:256 removed the only NUL-carrying text-suffix input at that door. A NUL guess put into the shared `ratchets.is_binary` is killed by test_words.py `forge/u.md` and by test_budgets.py `bad.txt` `b"\xff\xfe\x00x"`. The practical difference is small: a UTF-16 or non-UTF-8 file is already `not text, not read` through the decode failure, so only a valid-UTF-8 file that holds a NUL differs. Optional row: keep a `bin0.md` `b"a\0b"` beside bin0.png, with its read outcome taken from the ruling. (b) `* bool(skipped)` turned into an unconditional line survives. That mutant is not load-bearing: its only effect is an empty `listed: ` line, never a verdict or an exit code. The zero-skip edge is witnessed instead (Spot-checks). The Lead decides whether to add (a).

## Edges (dispatch header)
- Upper-case suffix: `factory/plant.PNG` is listed (universality), and the rows `forge/pic.PNG` and `factory/plant.PNG` pass; dropping `.lower()` would turn both red (traced).
- NUL .md and UTF-16 text judged and red: met for the NUL .md (words) and for UTF-16 (universality); words on UTF-16 is F3.
- Text in a .pdf: skipped and named (`forge/visual/textpdf.pdf`, the first in the listed line). On base the same file is red (`textpdf.pdf:1: W-9997XYZ`).
- Zero skipped: the clean tree's words and universality output has 0 `not judged` lines. Positive control: the same grep finds the line with the plants.
- Import cycle comment honest: not met (F1, F2).
- One pass per file and listed text built once: met (r1 N3, N4 above).
- test_dispatch_paths fixtures bin0.png and forge/bin.png: asserts kept (`invariants: bin0.png: not text, not read`; `readers: 3 files not read` = bin.png binary, cp.md not UTF-8, gone.md absent); green. The removed behaviour (a NUL .md is not text) was removed by the ruling, so this is not a finding (see F4a).

## Seam and class notes
- read_text change: a NUL file with a text suffix is now decoded and read. For a .py file, `ast.parse` raises SyntaxError on python 3.12 and 3.13 (measured), which `head_lines` catches (`not parsed: ...`); CI runs 3.12. No crash path.
- Walkers: words.rule_files, universality.scan and dispatch.read_text are on the one predicate. r0/r1 cleared the other walkers, and the diff touches none of them.
- CRLF: 0 in all 7 changed files.

## Spot-checks
- Builder witness `355 passed`: reproduced (the four DoD files). `words.py check` exit 0: reproduced (1320 citations).
- Lead's claim "universality exit 0": reproduced on python3.12, clean tree: `raises not judged: no base`, exit 0.
- `bad.txt` rows unchanged: reproduced from the diff context against d3237518.

## Trail
- Read: r0 and r1 verdicts, forge/TESTING.md, `git diff d3237518..aeca3261` (7 files, +38/-9), the three commit messages; words.py:225-252, 340-360; dispatch.py:470-560; test_budgets.py:180-205; test_words.py around the CHECK harness (:138-141).
- Clone /tmp/claude-0/s/460077150544/scratchpad/t-10252AMX-1/r at aeca3261, `git status --porcelain` empty before the plants and after their removal:
  - `python3 -B -m pytest -q forge/tests/test_words.py forge/tests/test_budgets.py forge/tests/test_dispatch_paths.py forge/tests/test_dispatch_line.py` -> `355 passed in 12.44s`.
  - `python3 -B forge/tools/words.py check` -> `1320 citations`, `14 principle citations`, 55 listed lines, none `not judged`, exit=0.
  - `python3.12 -B forge/tools/universality.py` -> `raises not judged: no base`, exit=0.
  - Planted factory/plant.PNG (PNG head + NULs + ` W-9999XYZ `) and factory/u16.md (UTF-16, `(case: W-9998XYZ)`): universality -> `new: factory/u16.md cannot parse: UnicodeDecodeError: 'utf-8' codec can't decode byte 0xff in position 0: invalid start byte`, `listed: 1 files not judged (binary): factory/plant.PNG`, exit=1. With u16.md moved out: `listed: 1 files not judged (binary): factory/plant.PNG`, exit=0.
  - Added forge/visual/textpdf.pdf (`(case: W-9997XYZ)`) and forge/visual/nul.md (`a\0b (case: W-9996XYZ)`): words -> `1321 citations`, `red: forge/visual/nul.md:1: W-9996XYZ no such record`, `listed: 2 files not judged (binary): forge/visual/textpdf.pdf`, exit=1; no line for W-9998XYZ (F3).
- Base tree /tmp/claude-0/s/460077150544/scratchpad/t-10252AMX-1/base (`git archive d3237518`), same four plants: words -> `1323 citations`, red on nul.md, textpdf.pdf and plant.PNG:3, no line for W-9998XYZ, exit=1; universality -> `cannot parse` on plant.PNG and u16.md.
- `python3 -c 'ast.parse("a\0b")'` on 3.13 and 3.12 -> `SyntaxError source code string cannot contain null bytes`.
