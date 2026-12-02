ask.py: fit -- every ask-side D7 rule is built as written (en last keyword, per-phrasing entry, four-term fuse in the spec order, distinct-key header counts, `--EN FOUND` line, T0 over question + "\n" + en); no logic beyond D7
recall.py: blocker -- the str path of meaning_hits regressed: an embed result with no vector now raises an uncaught IndexError at `lists[0]` (recall.py meaning_hits, the return line), where the accepted t-9186-r3 returned `(None, 'embedding failed: IndexError')`, so the whole command would print a traceback instead of the words-only answer (edge 1; "one phrasing gives D2 unchanged") (finding 1)
test_ask.py: blocker -- two probe mutants survive: recall.main dropping `args.en` from the ask.ask call (the whole revision unwired at the command, all 29 rows green) and the meaning count taken over one list (findings 2, 3)
test_index.py: fit_with_fixes -- B7 proves one read, one embed call, the prefix, the order, the short result and the empty filter; the edited old row still proves `no index` with no file created; it needs the str short-result row that witnesses finding 1 (finding 4)
failure_class: capability (finding 1); spec (findings 2, 3: rows B1 and B4 as written do not ask for them)
class completeness: walked every caller of meaning_hits, word_hits and ask.fuse (ask.ask; test_index.py sem() and B7; test_ask.py A5, A9, B2, B5; measure/entry_rank_probe.py, fuse_rank_probe.py, two_phrasings_probe.py: all call with a str and a 3-argument fuse, still valid) and every reader of the question text in ask.ask (word_hits, meaning_hits, the no-word stop, `question:`, `words:`, traverse T0, the snippets): each handles en. The sibling of finding 1 is the tuple path: guarded by the count check. Residuals: none outside this round.
one road: fit -- the non-Latin branch serves the task's own condition; both phrasings reach the same entry, fuse and traversal; no exclusion added
variety: fit -- an unknown script falls on the refusal side (`unicodedata.name` default '' does not start with LATIN), never a silent single phrasing
duplication and consistency: one second implementation, outside the diff: measure/two_phrasings_probe.py `rrf` re-implements the four-list RRF; it predates the diff, is the measurement the spec quotes with its known divergences, and should stay as the record of that run (no node). `distinct` in ask.ask counts keys over lists where `ranks` counts per list: not a duplicate. grep `def (fuse|ranks|key_of|needs_english|fts_query)` over tools: one definition each
code quality: none blocking found: meaning_hits is now 60 lines (recall.py meaning_hits def to return), nesting 2; ask 40 lines; no dead branch (the `vecs[:len(phrasings)]` slice keeps the old `[0]` for a str with extra vectors); CRLF kept (CRLF = LF in all six files)
tests (Q5): killing power: B1 exact-stdout rows kill a refusal after the index open (traced, probe M2 invalid); B8 kills T0 without en (traced); B7 kills a missing count check (builder's mutant). Gaps: M1, M3 survived. Expected values: B2's 1/61, 1/62 come from the spec. No duplicate row. Budget: 78 test lines for 82 code lines, one world per method
probe: M1 survived, M2 invalid (runner print error after the restore, restore verified byte-equal), M3 survived; control run green beside them

## D7 bullets

- usage `--en`: built: recall.py make_parser and the module docstring; row B1 (parser rows).
- not-English rule: built: recall.needs_english; row B1 (one Cyrillic letter, Greek, café).
- refusals (a)/(b) after S1, before open_index, print + 2: built: recall.main; row B1 (first row with no index file, exact stdout). `--en` with no question or a mode -> parser.error: built; row B1. A question that needs no English, given with `--en`: built, but no row through recall.main (finding 2).
- ask.ask(..., en=None), no language check: built: ask.ask signature; rows B3 (control), B4.
- entry per phrasing, filters on all four: built: ask.ask (word_hits per phrasing, one tuple meaning_hits, the same where/params).
- fuse(w, m, keep, en_rows=None), term order, piece and copies over all lists, snippet words_q then words_en, never meaning: built: ask.fuse; rows B2, B5; one phrasing unchanged: B2's equality row and A5/A9 unedited.
- meaning_hits str|tuple, one read, one call, count mismatch, empty filter: built: recall.meaning_hits; row B7. Str path: finding 1.
- header: `question in English:`, distinct keys, `--EN FOUND NO WORDS` line: built: ask.ask; row B4 for the words count and both `--EN` cases; the meaning count has no row (finding 3).
- no `words:` line beside `--en`: built: `en is None and not matches[0]`; no row (finding 3).
- T0 from question + "\n" + en: built: ask.ask traverse call; row B8.
- budget, E, KW, KS unchanged: built (untouched); A rows unedited.
- docstrings (recall usage + rule, ask.py D1-D7 and edges 1-18): built.
- README search section with 38 against 6: built.
- embed_index MODEL comment (deleted logs, W-288, pointer): built.

## Findings

1. recall.py meaning_hits, str path: an embed result shorter than one vector. Input: `meaning_hits(con, store, "q", "", [], 10, lambda texts: [])` over a finished store. New: `sims_of` is empty, `lists` is empty, the return line `lists[0]` raises IndexError outside the try. Base t-9186-r3: `list(embed(...))[0]` inside the try returned `(None, 'embedding failed: IndexError')`. Reproduced on both copies (trail, empty_embed.py). Through ask.ask it ends the command in a traceback: edge 1's invariant broken on the path D7 says is unchanged. Surface: the embed result's length; neighbours walked: tuple short (count check, B7), tuple long (count check), str long (slice keeps `[0]`, as before), embed raising (A19). blocking: yes. Exact fix: in meaning_hits drop `many and` from the check, so it reads `if len(vecs) != len(phrasings):`, and drop the then-dead slice: `for vec in vecs:`. The reason becomes `embedding failed: ValueError` for both forms (D2 names `<exception class>`, no class fixed). A str call with more vectors than texts is then refused too, which is the safe direction for a broken embed.

2. test_ask.py, B1: no row passes a valid `--en` through recall.main. Probe M1 (recall.main calls `ask.ask(..., embed)` without `args.en`) survives with 29 of 29 green. A Cyrillic question with a Latin `--en` then clears both refusals and enters with one phrasing, the exact loss revision 5 fixes, with no header sign. blocking: yes. Exact fix: add to test_b1_refusals, after `self.world(...)`, a Cyrillic question with `--en "colour"` and a Latin question with `--en "colour"`, each asserting exit 0 and `"question in English: colour"` in the output. The spec's B1 list omits this row: the Lead adds it to B1 (failure_class spec).

3. test_ask.py: the header's meaning count over both meaning lists and the missing `words:` line beside `--en` have no row. Probe M3 (`distinct(meaning_lists[:1])`) survives. A mutant printing `words:` whenever the question has no word (`if not matches[0]`) would also pass, since no row has a wordless question with `--en` (traced: every B row's question holds a word). blocking: yes (fix before merge). Exact fix: in test_b3_the_trials_shape assert `"meaning 4 hits"` in the `en` answer. With KS = 3, meaning_q holds pieces 2, 3, 4 and meaning_en holds 1 first, so the union is 4 keys and one list gives 3. Add one line to the B4 method: `self.assertNotIn("words: no searchable word", self.ask("!!", en="colour")[0])`. With a store absent, ask.ask still enters by words_en, so no exit 2. Spec rows B4/B1 silent on both (failure_class spec).

4. test_index.py: finding 1's witness. blocking: no (it lands with finding 1 in this round). Exact fix: in test_b7_two_phrasings_one_read_one_embed_call, beside the tuple short-result assertion, add `self.assertEqual(self.sem(lambda t: [])[0], None)` (str, no vector -> meaning unavailable). Red on reviewed/t-9218-r1 by the reproduction in the trail.

## Seam and class notes

The edited old row `test_missing_index_leaves_no_file` (a Cyrillic word -> `word`): it proved `no index` and no file created for a plain question. It still proves both, and the case it lost (a Cyrillic question with no index file) is now B1's first row with the refusal text. Nothing is lost. The three probes under measure/ are untouched and valid: str meaning_hits, 3-argument fuse.

## Spot-checks

- Builder claim "83 tests OK": reproduced, 83 OK on my copy.
- Builder claim "count check removed -> B7 fails": consistent by trace (the short tuple returns one list, not None).
- Claim "only one old row edited": the diff shows one changed line in the old rows of test_index.py and only the helper signature in test_ask.py. Positive control: the same diff shows the B rows as additions.
- My copy is byte-equal to C:/QAFactory/memory-archive/tools for all 7 files (cmp), so the review covers the live code. common.py in the copy points DB/VECTORS into the scratch folder, which has no index.

## Trail

Read: the spec D1-D7, edges 1-18, rows A/B, readers; the plan review t-9217; the builder report; the diff t-9186-r3 -> t-9218-r1; recall.py fts_query..main/run; test_ask.py helpers (EMBED, piece, row, Case, main) and TwoPhrasings; test_index.py Vectors helpers and B7; measure/two_phrasings_probe.py; the grep of callers (meaning_hits|word_hits|.fuse(|ask.ask(|fastembed_function, -i): ask.py, recall.py, embed_index.py, the three probes, both test files; the positive control is the definitions in recall.py and embed_index.py.

Scratch: .../scratchpad/t-9218-c1 (tools/ + tools/tests/ from reviewed/t-9218-r1, plus archive.py, test_archive.py, measure/; base/ = t-9186-r3 for the reproduction).

Control: `venv/Scripts/python -B -m unittest discover -s t-9218-c1/tools/tests -p "test_*.py"` -> `Ran 83 tests in 2.458s` / `OK`. Narrow: `-p test_ask.py` -> `Ran 29 tests in 0.723s` / `OK`.

Reproduction of finding 1 (empty_embed.py, Vectors world, sem(lambda texts: [])): base -> `empty result, str: (None, 'embedding failed: IndexError')`; new -> `empty result, str: UNCAUGHT IndexError list index out of range`.

Mutants (mutate.py: byte copy, replace once, test_ask.py, restore, sha256):
- M1 recall.py `args.budget, embed, args.en)` -> `args.budget, embed)`: `Ran 29 tests in 0.688s` / `OK` / `outcome: survived` / `sha256 before/after equal: True`.
- M2 recall.py refusal (a) condition + `and open_index(DB) is not None`: the run completed, the runner's print of the tail failed (UnicodeEncodeError cp1251), so no outcome: invalid. Restore checked: `cmp` with reviewed/t-9218-r1 equal, sha256 695ac4804b405fa4 both. Traced instead: B1's first loop runs before `self.world`, with no index file, and asserts the exact stdout `(2, A)`; the mutant prints `no index: run build_index.py`, so the row fails.
- M3 ask.py `distinct(meaning_lists)` -> `distinct(meaning_lists[:1])`: `Ran 29 tests in 0.602s` / `OK` / `outcome: survived` / `sha256 before/after equal: True`.

Nothing was run against C:/QAFactory/memory-archive/index or the archive.
