verdict: blocker -- 1 blocking finding (N6), 3 fix before merge (N7, N8, N9). Review 2's N1 to N5 are all closed. The D-7 seal holds as a contract: the reader takes no content unless all three match (version, rates stamp and sha256), and writer and reader agree on the canonical form. This round moved the rates stamp from before the scan to the write. A rates edit during a run is therefore stamped as current, and the next run trusts buckets that were cut under the old rates: the price is 10x off and it stays that way (W1). All four mutants were killed. failure_class: capability

e6f60c8 forge/tools/band.py: blocker -- the seal is sound (E1, E2, E3, E8). The stamp's moment regressed (N6). A wrong-typed model is skipped uncounted (N7, the Lead's decision). seal_of is duplicated (N9)
e6f60c8 forge/mods/cost-band/hooks/register.js: fit_with_fixes -- N2 is closed and String() is in place (E5). A timestamp string that is not a date draws `NaN:NaN` (N8)
e6f60c8 part4b-4 card B12 edges and test summary: fit -- E7: two phrases edited in place, nothing reordered
e6f60c8 forge/tests/test_band.py (tests): fit_with_fixes -- the seal rows kill m1, m2 and s4, and the fold table kills m3. Expected values come from D-7, E2-E4 and review 2. The `{"model": 5}` row asserts bad 0, which the Lead's decision makes bad 1 (N7). N6 has no row
E1 SEAL: fit -- one function, stamp(rates, files), at band.py:124-132 serves both writer (:202) and reader (:142). Its sha256 covers the canonical JSON (sort_keys, `,`/`:` separators) of the entries
E2 READER: fit -- load_state (:135-145) returns {} unless the file is JSON, an object whose key set is exactly {v, stamp, sha256, files}, has a dict in files, and matches on v, stamp and sha256. OSError, ValueError (UnicodeDecodeError included) and RecursionError all go to {}. A deep `[`*100000 file is a row
E3: fit -- `def (valid|tally_ok)` has 0 hits in band.py (positive control: 2 hits at 95d9956:35,39). The eight wrong-typed entries of review 2, under a stale hash, each give the cold-run report
E4 transcript typing: fit_with_fixes -- every field fold reads is typed: message and usage as dict, model a non-empty str, speed a str or None, id a non-empty str, counts through natural(), cache_creation a dict, timestamp a str. A model that is not a str is skipped uncounted (N7), and a timestamp string need not be a date (N8)
E5 PANE: fit_with_fixes -- an error after a good run renders beside the old figures (:143). No value band.py can print throws: model is str/None and goes through String(), price is a float (price.compute :210-215), unknown_rate is a list of str, and stdout `null` or `5` is caught. NaN text: N8
E6: fit -- the endswith(':p') clause is cut (positive control: 95d9956 test_band.py:155)
E7: fit -- see the card line above
E8: fit -- the `old` v1 file is one rescan, and the next file holds sha256 (row test_state_file_is_a_cache_never_a_price). There is no migration code
DUPLICATION AND CONSISTENCY: N9 -- band.py:132 re-implements worklist.py:69 seal_of (sha256 of sort_keys JSON with compact separators). natural() repeats the predicate of price.py:165,286 (B4, outside owns, and band runs without price.py, so it cannot import it). Grep `sort_keys=True, separators` and `hashlib.sha256(json.dumps` over forge/ and measure/: 2 hits, band and worklist
CODE QUALITY: none found beyond N6-N9 -- 17 defs. The longest is report (:173-210, 38 lines). Nesting is at most 3 (scan: with/while/for). band.py has 183 nonblank lines at 95d9956 and 183 now (`grep -c .`)
one road: fit -- no language, project or runner branch. The stamp flag reads whether the import happened, not a name
VARIETY: blocker through N6 -- an unknown or doubted state is a rescan, but a rates change during a run passes as known. Unknown model, speed and bucket strings still show tokens and unknown_rate
AR-n: fit -- the commit names AR-27, the invariant the seal serves. N6 is an AR-27 breach (an unknown passes)
ratchet rows: none -- nothing under forge/baselines is touched
class completeness: surface 1, the state file. Walked: not JSON, a list, `{}`, a string, deep nesting, an extra or missing top-level key, a wrong v, a v1 file, a stale sha256, a wrong stamp, non-ASCII paths (W2 round-trips to trusted), int/float/bool forms (json.dumps keeps 1, 1.0 and true distinct), a key order the reader does not see (sort_keys is used on both sides), a torn write (not JSON), and the time of the stamp (N6). Surface 2, the transcript line. Walked: a non-dict line, message, usage, model (non-str, empty), speed, id, the five counts (str, bool, negative, float) and timestamp (non-str, non-date str). Open: N7 and its siblings, and N8. Surface 3, the pane. Walked: exit code, non-JSON, a non-object, an error after data, the model type, and a NaN countdown (N8)
probe: 4 runs (m1, m2, m3, then s4 my own) with forge-repo/ai-packages/qa-factory/scripts/tests/mutate_once.py --root C:/QAFactory/forge2-wt/t-2122 --target forge/tools/band.py --test forge/tests/test_band.py --pytest. That is 4 runs and not 3 because the dispatch DoD asks for four. Control: status empty and 21 passed. m1 (hash skipped): killed. m2 (version skipped): killed. m3 (timestamp untyped): killed. s4 (hash over the keys only, `json.dumps(sorted(files), ...)`): killed. sha256 fdf52956... matched before and after each run, and status was empty after

## Findings
N6. BLOCKING. band.py:181 with :202. At 95d9956 the stamp was computed before the scan (`load_state(state_path, stamp(rates))`) and written back unchanged. Now the writer calls stamp(rates, files) at write time, so the rates file is stat'ed after bucket_of has read it. If rates.yaml changes between load_state and the write, buckets cut under the old rates are sealed under the new stamp. Every later run then trusts them. The window is the whole run, one per 5-second tick.
Witness W1: rates holds a model-a row. A wrapped price.bucket rewrites rates on its first call, adding a `prompt_over 100` row at 10x the rate. Results: the editing run gives 0.0002, the next run (state trusted) gives 0.0002, and a cold run on the same rates gives 0.002. The stale figure persists until the next rates edit.
Smallest fix: compute the rates part once in report, before load_state (e.g. `tag = rates_tag(rates)`), and pass the same tag to load_state and to the writer's stamp. One row: the W1 shape with monkeypatched price.bucket, asserting that the next run equals a cold run.

N7. Fix before merge (Lead's decision). band.py:62. A transcript line whose model is not a str returns from fold uncounted (W3: `model: 5` gives bad_lines 0). The siblings on the same surface behave the same way. `model: ""` gives bad 0. A non-dict `usage: 5` on an assistant line gives bad 0. A JSON non-object line that contains `"usage"` (read_line :90) gives bad 0. A wrong-typed speed is already counted (:65-67), so these are inconsistent with it.
Smallest fix: keep the silent skip for type != assistant, usage absent and `<synthetic>`. Otherwise, when usage is not a dict or model is not a non-empty str, do `e["bad"] += 1; return`. read_line counts a non-dict j. Rows: `({"model": 5}, 0, 1, None)`, plus `model ""` and `usage 5` in the same table.

N8. Fix before merge. register.js:36 with band.py:78. Any str timestamp passes fold, and Date.parse("t") is NaN. The pane then shows `остынет через NaN:NaN` (W4: last_ts "t"; W5 under node).
Smallest fix: `if (!Number.isFinite(left)) return null` after register.js:36. The other option is for fold to keep ts only when it parses as ISO (the D-7 place); the Lead chooses.

N9. Fix before merge. band.py:132 duplicates worklist.py:69 seal_of. Plain reuse means `import worklist`, which also pulls journal and words into a tool that runs every 5 seconds (K7). The clean shape is a one-function shared helper that both import, which touches worklist.py outside these owns. Proposed for the Lead: either measure the import cost and reuse seal_of, or open a node (executor: Lead) for the shared helper. The decision is the Lead's.

## Review 2
N1: closed -- state-side entries are sealed (the `last` row is in the eight). fold types timestamp (:78). The pane coerces with String() (:133).
N2: closed -- register.js:143.
N3: closed by D-7 -- tally_ok is gone, and the all-str totals entry is one of the eight.
N4: closed -- natural() at :37. `isinstance(v, int)` has 1 hit in band.py.
N5: closed -- E6.

## Seam and class notes
- band.py's output keys are unchanged, so register.js reads the same fields.
- The analog on surface 2 outside these owns: forge/hooks/budget.py (L-30) takes the same contract by D-7. It is not a finding here.
- The stamp's moment (N6) belongs to the D-7 contract's own surface. Its sibling is the price-import flag, which is read once per process and so cannot change mid-run.

## Spot-checks
- "a good file never rescans": the row `edited(..., seal=True)["main"]["in"] == 999` would fail under an always-rescan. W2 confirms it on a Cyrillic path.
- "the canonical form agrees": both sides hash the parsed object with the same json.dumps call. json round-trips str, int, bool, None, list and dict losslessly. No float is ever stored, because cache_hit is not saved.
- Negative greps came with positive controls: valid/tally_ok and endswith(':p') hit at 95d9956; seal grep hit worklist.py.

## Trail
- Read: d-2122h.txt, d-2122g.txt, D-7 (words.py show), review 2, band.py whole, register.js whole, test_band.py:1-60 plus the diff, worklist.py:64-72 and its imports, price.py return lines, and t-2122-1/mut.py.
- `git diff --stat 95d9956..e6f60c8`: 4 files, +74 -49. `git diff --check`: clean.
- `python -B -m pytest forge/tests/test_band.py forge/tests/test_score.py -q`: `94 passed in 5.88s`
- Control: `python -B -m pytest forge/tests/test_band.py -q`: `21 passed in 0.54s`
- mutate_once outcomes: m1 `FAILED ...test_state_is_read_only_under_its_seal - Key...` killed. m2 `... - Ass...` killed. m3 `FAILED ...test_transcript_fields_are_typed_in_fold[j1-1-0-None]` killed. s4 `... - Key...` killed. All are runtime failures, not import failures.
- scratchpad/t-2122-2/wit.py printed: `W1 race: during-edit run 0.0002 | next run (trusts state) 0.0002 | cold run on the same rates 0.002`, `W2 non-ASCII: load_state non-empty: True`, `W3 model5 bad_lines 0 in 0`, `W3 modelEmpty bad_lines 0 in 0`, `W3 usage5 bad_lines 0 in 0`, `W3 list line bad_lines 0`, `W4 last_ts t`. Node printed: `W5 pane: остынет через NaN:NaN`. Every probe ran in a temp folder under t-2122-2; the real state and home were never touched.
