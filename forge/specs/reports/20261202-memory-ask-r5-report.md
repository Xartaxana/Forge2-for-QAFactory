# t-9218: the single memory command, spec revision 5 (two phrasings) -- reports

Spec: forge/specs/20261202-memory-ask-spec.md, section "Revision 5", edges 15-18, rows B1-B9; plan review
forge/specs/reviews/20261202-memory-ask-spec-r5.md (t-9217, fit_with_fixes, 10 fixes applied by the Lead). The code
lives outside git in C:/QAFactory/memory-archive/tools; the base of the review is the byte copy
C:/QAFactory/memory-archive/reviewed/t-9186-r3 (the accepted state of t-9186), the built state is reviewed/t-9218-r1.

## Hand-back, round 1 (builder, verbatim)

report path: forge/specs/reports/20261202-memory-ask-r5-report.md (the Lead appends this text). Result: all D7 bullets and rows B1-B9 done; DoD run OK, 83 tests (77 before + 6 new test methods).

dispatch check: (1) claims: the "7 files" reader count holds (my search listed the 7 files plus embed_index.py itself); the three probes call word_hits/meaning_hits with a str and fuse(w, m, keep), all still valid. (2) CONFLICT, small: "existing test_index.py rows pass unedited" vs B1 "Cyrillic question with no index file -> the (a) line". The old row test_missing_index_leaves_no_file called recall.main(["слово"]) and expected `no index`; under D7 that is refused first. I changed one token in it, "слово" -> "word", and it still proves `no index`, no file created. That is the only old row edited; none dropped. Please confirm. (3) outside owns: none. (4) mechanism paths: none (outside git; no tool, hook, gate).

D7 bullets:
- CLI `--en`: done, recall.py make_parser.
- needs-English test (isalpha and name not LATIN): done, recall.needs_english.
- Refusals (a)/(b) in recall.main after S1, before the index opens, print + return 2: done. `--en` with no question or with --id/--piece/--stats goes to parser.error (exit 2).
- ask.ask(..., en=None) last keyword, no language check: done.
- Entry per phrasing, four lists, filters on all: done.
- ask.fuse(w, m, keep, en_rows=None): done. Terms in order words_q, meaning_q, words_en, meaning_en. Snippet from the first words list holding the piece, never a meaning row.
- meaning_hits str|tuple: done. One vector read, one embed call, a count mismatch gives (None, 'embedding failed: ValueError'), empty filter gives one empty list per phrasing.
- Header lines (`question in English:`, distinct-key counts, `--EN FOUND NO WORDS IN THE INDEX`; no `words:` line with --en): done, ask.ask.
- T0 gets question + "\n" + en: done.
- Docstrings (recall usage line and rule; ask.py names D1-D7 and edges 1-18), README search section (Russian, 38 against 6), embed_index MODEL comment (names the deleted logs, W-288, points to measure/runs/memory-models/20261202-embedding-models.md): done.

Rows: B1-B6, B8, B9 done in tests/test_ask.py (class TwoPhrasings; B4, B6, B8, B9 share one method). B7 done in tests/test_index.py. B5 is tested at the fuse level.

Deviations: none beyond the one old row above. Added tests are 78 lines against 82 added code lines, so nothing is over budget.

Red-before: against a scratch copy with the old recall.py and ask.py, B1 fails and B2, B3, B4/B6/B8/B9, B5 and B7 error. The old A rows also error there, because the test helper now passes `en`; that is noise. Mutants, on copies only: the snippet taken from meaning rows -> B5 and A18 fail. The count check in meaning_hits removed -> B7 fails.

CRLF byte counts, CRLF = LF after the edit; all were pure CRLF before and the edits went through a bytes-level script: recall.py 325, ask.py 366, embed_index.py 207, test_ask.py 443, test_index.py 510, README.md 84.

similar: grep -rniE "meaning_hits|word_hits|\.fuse\(|ask\.ask\(|fastembed_function" tools --include=*.py -l -> 8 files (positive control: it lists recall.py and ask.py, the definitions). Each: ask.py changed; recall.py changed; embed_index.py reused (fastembed_function unchanged, one comment); the three measure probes reused (str path and 3-arg fuse unchanged); the two test files changed. Question-reader walk in ask.ask: word_hits, meaning_hits, `question:` line, no-word stop, `words:` line, traverse T0, snippets: each changed too for en.

friction: tools a role calls (recall.py) before/after: n/a, not measured. Python scripts for CRLF-safe edits: 0 refusals.

needed beyond the manifest: the three probes under measure/ (the caller walk) and tests/test_ask.py helpers; nothing else.

Loose end: scratch folder C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/a9e39d3d-4e1a-4f81-ba86-594623f31b28/scratchpad/t-9218-b1 holds the patch scripts, old copies and mutants. No process left running.

DoD tail (verbatim):
Ran 83 tests in 3.425s

OK

## The Lead's note on round 1

The one old row edited (`test_missing_index_leaves_no_file`, "слово" -> "word") is confirmed: edge 15 puts the refusal before the index opens, so a Cyrillic question can no longer reach `no index`; the row keeps what it proves.

## Critic verdict, round 1

forge/specs/reviews/t-9218-memory-ask-r5.md: ask.py fit, recall.py blocker, test_ask.py blocker, test_index.py fit_with_fixes; three blocking findings (the str path of meaning_hits raising outside the try; `--en` unwired at recall.main surviving all rows; the meaning count of one list surviving), one witness row. Rows B1 and B4 of the spec gained the two missing cases (failure_class spec).

## Hand-back, fix round 1 (builder, verbatim)

t-9218 fix round r5: all four fixes applied, DoD OK.

dispatch check: clean.

Per fix:
1. fixed: C:/QAFactory/memory-archive/tools/recall.py `meaning_hits`. The check is `if len(vecs) != len(phrasings):` and the loop is `for vec in vecs:`.
2. fixed: tests/test_ask.py, test_b1_refusals. "вопрос" and "café", each with `--en colour` through `self.main` (recall.main), assert exit 0 and `question in English: colour`.
3. fixed: tests/test_ask.py. B3 asserts `meaning 4 hits` in the `en` answer. B4 asserts `self.ask("!!", en="colour")` has no `words: no searchable word`.
4. fixed: tests/test_index.py, test_b7. Added `self.assertEqual(self.sem(lambda t: [])[0], None)`.

Deviations: none.

Red-before evidence (scratch copies, never the real files), all in C:/Users/i_mas/AppData/Local/Temp/claude/57a17d91168f4ad2/a9e39d3d-4e1a-4f81-ba86-594623f31b28/scratchpad/t-9218-b2:
- red4 (old recall.py + new tests): ERROR test_b7_two_phrasings_one_read_one_embed_call (errors=1).
- m1 (recall.main passes `None` instead of `args.en`): FAIL test_b1_refusals.
- m3 (`distinct(meaning_lists[:1])` in ask.py): FAIL test_b3_the_trials_shape.
- m4 (extra, the words: line without `en is None`): FAIL test_b4_header_b6_words_only_b8_t0_b9_reproducible.
- Each run had 83 tests, one failure.
- Fix 1's other half (`many and` dropped, so the tuple check is unconditional) is covered by the red4 row. The `vecs[:len(phrasings)]` slice is dead after the check and was dropped.

CRLF counts (bytes / CRLF / LF), before then after. Edits were done by a python byte replace that keeps CRLF, not the Edit tool.
- recall.py: 17002/325/325, then 16976/325/325.
- test_ask.py: 27538/443/443, then 28165/450/450.
- test_index.py: 28687/510/510, then 28822/511/511.
- Every line is CRLF; no bare LF.

similar:
- `Grep "args\.en|ask\.ask\(" recall.py` -> 1 call site (recall.py:315). Every argument is passed: con, store, DB, args.query, args.new, where, params, args.budget, embed, args.en. The same grep also hit lines 250-256, the `--en` refusals, so the positive control holds. Reused, no change.
- Tuple path of meaning_hits: `Grep "many|len\(vecs\)|for vec in vecs" recall.py` -> only the count check and the loop were affected, both changed. `many` stays at lines 158, 161 and 185 (return shape), which is correct. The tuple path with fewer vectors than phrasings is covered by the existing B7 row (`lambda t: [[1.0, 0.0]]`). The str path with no vector is the new B7 row.

friction: Bash `rm -rf $S/$d` was refused by the safety check (a variable expansion in the target). I dropped the rm because the scratch directories were new. 1 refusal, 0 other.

needed beyond the manifest:
- ask.py (read-only): where "meaning %d hits" and the words: line are built, for the mutants.
- test_ask.py `world`/`main` helpers.
- Copies of tools/ in scratch for the mutants.
- No edits beyond recall.py, test_ask.py and test_index.py.

Not run: no git command, no real index or archive. I left no process running. The one scratch edit script, apply.py, sits in the scratch folder.

DoD run, verbatim tail (`C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p "test_*.py"`, last 4 lines):
----------------------------------------------------------------------
Ran 83 tests in 2.256s

OK


## Critic re-review and the accept

forge/specs/reviews/t-9218-memory-ask-r5-r2.md: ask.py, recall.py, test_ask.py, test_index.py all `fit`, no fixes left; mutants M1 (`--en` not passed by recall.main), M3 (the meaning count over one list) and M4 (the old count check) killed on the critic's copy. Accepted by the Lead (`basis: critic`): the live files equal reviewed/t-9218-r2 by `cmp`; the witness run of the DoD command is stored in the `accept` line of the journal (`Ran 83 tests`, `OK`).

Trial on the real index (read-only, on the round-1 code; round 2 changed only the no-vector path): the owner's question W-278 without `--en` -> the refusal line, exit 2; with `--en "two sessions write the journal in parallel"` -> the B14 card (both copies) among the finds and the `## Parallel writers` piece of forge/COORDINATOR.md reached (it brings W-84 and W-248 under `live`); the first two `live` records are still L-86 and W-278, the records of the measure itself.
