verdict: fit_with_fixes

# t-9281 critic verdict on t-9278 fix round 1 (L-139): `git diff 43d4b4c..bb41d90`

Answers verdict t-9280 (forge/specs/reviews/t-9278-quote-escapes.md). Findings: 1, none blocking.

- measure/tools/seeded.py::fold (ESC_QUOTE): fit -- the unescape now runs on both sides through the one fold (F2 fixed). No new defect found (Q2 below)
- measure/tools/seeded.py::quote_in (comment, lookbehind): fit -- the comment matches the code (F4 fixed)
- measure/tools/seeded.py::JUDGE_HEAD quote sentence: fit -- still one sentence and clear (Q4)
- measure/tools/seeded.py::READER: fit -- ESC_QUOTE.pattern is added, so a pattern change ends reuse
- forge/tests/test_seeded.py::test_quote_in_reads_escaped_quotes: fit -- row 1 now follows the real order and wants False (F1 fixed); the lookbehind rows kill (F3 fixed)
- forge/tests/test_seeded.py::test_the_reader_holds_its_five_functions_and_three_patterns: fit_with_fixes -- N1
- tests: fit_with_fixes -- killing power below; N1 is the one gap
- one road: fit -- no language, project or case branch
- DUPLICATION AND CONSISTENCY: fit -- the inline `re.sub(r'\\(["“”])'...)` of de2098b is gone, and ESC_QUOTE is its one form. Grep of `\\\\(\[\"` over measure, forge/tools and forge/hooks: 1 hit, seeded.py::ESC_QUOTE (the hit is the positive control). fold has no reader besides quote_in (grep `fold(` over *.py)
- CODE QUALITY: fit -- no new function, and no nesting change
- VARIETY: on an unknown escape form (`\\\"`, a JSON-escaped backslash) the reader returns False, so the mark reads unsure. Nothing blocks and nothing gets a silent pass
- hygiene: the base and head blobs are both LF (1765 and 1766 lines, 0 CRLF). The CRLF in the worktree comes from core.autocrlf=true
- class completeness: I walked these. Escapes: `\"`, curly `\“ \”`, `\\"`, `\\\"`, a trailing backslash, an escaped quote before ` -- ` and before an em dash (DASH runs first in parse_marks), FOLD_MARKS next to an escape, and a judge that JSON-escapes backslashes too. Siblings: parse_marks (the raw reason, DASH only, needs no escape fold), fold's only reader quote_in, and READER's twin, the coverage row (N1)
- probe: none -- forge 2 has no runner with `--root` (tool: none yet). I ran scratch replicas below, and the tree was not touched

## Findings

N1. forge/tests/test_seeded.py::test_the_reader_holds_its_five_functions_and_three_patterns -- blocks: no, fix before merge.
READER gained a fourth pattern (`ESC_QUOTE.pattern`), but the coverage row still lists three: MARK, DASH and FOLD_MARKS. Failure scenario: someone drops `+ ESC_QUOTE.pattern` from READER, and every test stays green. A later edit of ESC_QUOTE alone (fold's source names it but does not hold it) then leaves HEAD_DIGEST unchanged. Rows judged under the old escape rule would be reused, which is the class critic t-9255 N5 guards. Fix: add `seeded.ESC_QUOTE.pattern` to `parts` and rename the row to four patterns.

## Answers

1. F1-F4: fixed.
   - F1: row 1 is the real quote against OUT_12 in output order, and wants False. The real T12-judge-1 and -2 settle unsure under 5bd2ed8, de2098b and bb41d90 alike. OUT_12 cuts the filler between the pieces, but each piece is verbatim in the real folded output: "does not block..." at 915, "the report's "red on the old counter" is false" at 1115. So the order and the expected value have a real source.
   - F2: ESC_QUOTE runs in fold. The ESC_OUT row passes, and on that input 5bd2ed8 gives True, de2098b False, bb41d90 True.
   - F3: two rows kill a no-lookbehind replica.
   - F4: the comment is reworded and now true.
2. New defect: none found. The escape fold is a two-character local rewrite, applied by the same function to the fragments and to the output. A fragment that is a verbatim substring of the output therefore still meets it. The one boundary is a fragment that ends in a backslash just before the output's quote, and it fails closed (unsure). Order inside fold is ESC_QUOTE, then DASH, then FOLD_MARKS, and it is the same on both sides; `**value** is \"quoted\"` against `value is \"quoted\"` gives caught.
   - Edge runs (old -> new): `"path = "C:\\" here..."` caught -> caught. `\\\"` both sides caught -> caught. `"said \"stop\" — then..."` unsure -> caught (the lookbehind keeps the quote whole after DASH). `\"dropped\"` against plain `dropped` unsure -> unsure, so no false catch. A JSON-escaped `replace(\"\\\\\"...` unsure -> unsure.
   - Accepted cost, as named in t-9280 F2: a bare-quote quote now meets an output holding `\"` (old False, new True).
3. Settlement change over every judge folder, 5bd2ed8 vs bb41d90, with de2098b alongside: 2188 folders and 5301 marks. By day: 26.11 48, 01.12 562, 02.12 1527, 03.12 51. 1 folder has no out.txt. 51 outputs hold an escaped quote, and parse_marks differs on 0 marks.
   - 02.12: 0 changes.
   - 03.12: 4 changes, all unsure -> caught, all with a judge-escaped quote in the reason (the intended unescape), and all the same as de2098b:
     - architect 20261203T162725464059 T2-judge-1 T2-1
     - architect 20261203T162740355652 T2-judge-1 T2-1 and T2-I1
     - lead 20261203T162931185358 T6-judge-1 T6-I1
   - The output-side fold changes no real row.
   - The positive control for the output path is the ESC_OUT input: it differs between de2098b and bb41d90, so the script would have shown such a change.
4. The head sentence is one sentence: there is no period inside the parenthesis. It is clear, and it states both rulings: the pieces keep the output's order, and the quote marks are not escaped.

## Seam and spot-checks

- Rewritten rows: the old "report says \"red on the old counter\"" row (judge-escaped quote against a bare output) is still checked by the T12 in-order row and the "he wrote \"keep it\"" row. The old order rows are now the two T12 rows (False reversed, True in order).
- Replicas run against the 9 rows. Without the lookbehind, rows 5 and 6 fail. With 5bd2ed8's fold (no escape fold), rows 2, 4, 5 and 8 fail. With de2098b's one-sided unescape, row 3 fails. So each load-bearing piece is killed.
- Cited records: L-139's history at 16:45:19Z holds the Lead's ruling. W-357 is cited in the K1 draft r1 as the Lead's rulings.

## Trail

- `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "quote or judge or settle or digest"` (worktree, no pipe): exit=0; `57 passed, 270 deselected in 22.91s`.
- scratchpad/t-9281-1: `seeded_old.py` = `git show 5bd2ed8:measure/tools/seeded.py` (sha256 467b3a2f, equal to the git blob), `seeded_r0.py` = de2098b, `seeded_new.py` = bb41d90 (7471f9ed, equal to the CRLF-normalised worktree file). The scripts:
  - cmp.py printed `{'folders': 2188, 'out_esc': 51, 'marks': 5301, 'no_out': 1}` and the 4 DIFF lines above
  - ctl.py: the T12 check, the F2 control and the replicas
  - ctl2.py: the T12 offsets
  - edges.py: the edge runs
- Read: the diff; seeded.py::parse_marks, fold, quote_in, checked, settle, READER, JUDGE_HEAD; test_seeded.py::test_quote_in_reads_escaped_quotes and the reader coverage row; L-139 in forge/worklist.yaml.
