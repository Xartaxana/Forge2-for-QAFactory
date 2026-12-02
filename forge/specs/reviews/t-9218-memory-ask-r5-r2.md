ask.py: fit -- unchanged in this round (diff shows no ask.py hunk); its header meaning count over both lists is now witnessed by B3 (M3 killed)
recall.py: fit -- fix 1 applied as written: the count check covers the str path (`if len(vecs) != len(phrasings):`) and the dead slice is gone (`for vec in vecs:`); the str no-vector case now returns `(None, 'embedding failed: ValueError')` (mutant restoring `many and` killed by test_index.py B7)
test_ask.py: fit -- fixes 2 and 3 applied as written: B1 passes `--en colour` through recall.main for a Cyrillic and a Latin question (M1 killed); B3 asserts `meaning 4 hits` (M3 killed); B4 asserts no `words:` line for a wordless question with `--en` (traced, see spot-checks)
test_index.py: fit -- fix 4 applied as written: B7 asserts `self.sem(lambda t: [])[0]` is None beside the tuple short-result row; red on the old line (third mutant, IndexError at the return line)
class completeness: walked the tuple path of meaning_hits (count check unchanged, now shared by both forms: tuple short and long, str short and long all give ValueError inside the try) and every recall.main argument passed to ask.ask (args.query, args.new, where/params, args.budget, embed, args.en): each has a row through recall.main (test_ask.py test_main_plain_question for who/kind narrowed, budget 700, embed meaning 1 hits; registry rows for --new; B1 for --en); residuals: none
one road: fit -- the diff adds no branch; the str and tuple forms now pass one and the same count check
variety: fit -- an embed result of any wrong length on either form is the stated refusal, never a traceback or a silent single phrasing
duplication and consistency: none found: the diff adds no function, reader or helper (grep of `def ` over the four hunks: none); the new rows reuse the existing helpers main, ask and sem
code quality: none found: meaning_hits keeps its length and nesting (recall.py line count 325 CRLF = 325 LF in r1 and r2); no dead branch left (`many` is still read at the empty-rows return and the final return); CRLF kept in all three changed files (crlf.txt)
tests (Q5): killing power: M1, M3 and the str short-result mutant all killed; expected values: `meaning 4 hits` derived in finding 3 from KS = 3 and the four vectors of B3, confirmed by M3's output showing 3 under one list; no duplicate row; budget: +8 test lines, no new world, no new method
probe: M1 killed, M3 killed, M4 (str short result on the old line) killed; control run green beside them; restore sha256 equal on all three
failure_class: n/a (no blocker)

## Per fix

1. fixed: recall.py meaning_hits, the count check line and the vecs loop (the one recall.py hunk); exactly the text finding 1 asked for.
2. fixed: test_ask.py test_b1_refusals, a loop over a Cyrillic question and `café` with `--en colour`, asserting exit 0 and `question in English: colour`; placed after the existing post-world loop, still after `self.world(...)` as asked. `café` is the Latin question (B1's own row shows it exits 0 with no `--en`).
3. fixed: test_ask.py test_b3_the_trials_shape (`meaning 4 hits`; the answer is bound to `text` once so it is asserted twice) and test_b4 (`assertNotIn("words: no searchable word", self.ask("!!", en="colour")[0])`).
4. fixed: test_index.py test_b7_two_phrasings_one_read_one_embed_call, the str no-vector row beside the tuple short-result row.

Hunks no fix asks for: none. The only non-assert edit is test_b3 binding the answer to `text` before two asserts (needed by fix 3, no logic). The comment on the recall.py check line still speaks of a short result read with zip; it now also guards the str form and a long result. It claims less than the body checks, never more, so this is not a finding.

## Spot-checks

- Fix 3b is not vacuous: in ask.ask, `"!!"` gives a falsy match for the question and a truthy one for `colour`, so `not any(matches)` is false and the header is built (ask.py, the no-word stop and the `en is None and not matches[0]` line). A mutant `if not matches[0]` would add the line and fail the row. Traced, not probed (3-mutant cap).
- The live code equals the reviewed state: cmp of reviewed/t-9218-r2 against memory-archive/tools for ask.py, recall.py, common.py, embed_index.py, build_index.py, test_ask.py and test_index.py: all equal.
- Test count: 83, the same as round 1. Positive control: the new assertions went into existing methods (the diff shows no `def test_`).
- Line deltas match the diff: test_ask.py 443 -> 450 (+4 +2 +1), test_index.py 510 -> 511, recall.py 325 -> 325.

## Trail

Read: the first verdict (t-9218-memory-ask-r5.md), the diff t-9218-r1-r2.diff, recall.py meaning_hits and run, ask.py ask, test_ask.py helpers world/ask/main, test_main_plain_question and TwoPhrasings, and the grep of every `main(` call in both test files.

Scratch: .../scratchpad/t-9218-c2 (tools/ + tools/tests/ from reviewed/t-9218-r2, plus archive.py, test_archive.py, measure/). common.py resolves the index paths to t-9218-c2/index, which does not exist. Runner: a copy of t-9218-c1/mutate.py (byte copy, one replace, narrow test file, restore, sha256). Every output went to a UTF-8 file (PYTHONIOENCODING=utf-8, redirected) and was read back.

Control (full): `venv/Scripts/python -B -m unittest discover -s t-9218-c2/tools/tests -p "test_*.py"` -> `Ran 83 tests in 1.939s` / `OK` / exit 0. Narrow: `-p test_ask.py` -> `Ran 29 tests in 0.623s` / `OK`; `-p test_index.py` -> `Ran 31 tests in 0.570s` / `OK`.

Before the first mutant: cmp of ask.py and recall.py in the copy against r2: equal (pre.txt); after the third: equal.

- M1 recall.py `args.budget, embed, args.en)` -> `args.budget, embed)`, test_ask.py: `FAIL: test_b1_refusals` at line 401 (`'question in English: colour' not found`) / `Ran 29 tests in 1.253s` / `FAILED (failures=1)` / `outcome: killed` / `sha256 before/after equal: True`.
- M3 ask.py `distinct(meaning_lists), meaning[1]` -> `distinct(meaning_lists[:1]), meaning[1]`, test_ask.py: `FAIL: test_b3_the_trials_shape` at line 427 (header shows `meaning 3 hits`) / `Ran 29 tests in 0.699s` / `FAILED (failures=1)` / `outcome: killed` / `sha256 before/after equal: True`.
- M4 recall.py `        if len(vecs) != len(phrasings):` -> `        if many and len(vecs) != len(phrasings):`, test_index.py: `ERROR: test_b7_two_phrasings_one_read_one_embed_call`, `IndexError: list index out of range` at recall.py `return (lists if many else lists[0])` (a runtime error, not import or collection) / `Ran 31 tests in 0.574s` / `FAILED (errors=1)` / `outcome: killed` / `sha256 before/after equal: True`.

Nothing was run against C:/QAFactory/memory-archive/index or the archive.
