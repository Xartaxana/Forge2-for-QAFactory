# t-9178 critic verdict, round 2 (re-review, nobase): the fix diff reviewed/t-9178-r1 -> reviewed/t-9178-r2

Carried: the round-1 verdict forge/specs/reviews/t-9178-vectors-survive.md (fixes 1-6) and the Architect's decisions A (S2) and B (S3). Read: the fix diff, and the whole r2 embed_index.py, test_index.py (Vectors class), compare_models.py (head and main), recall.py (imports, semantic, open_index, main).

embed_index.py: fit -- model_text is the one builder of the model's text, open_ro is gone in favour of recall.open_index behind a two-line stop, decision A's count is a true partition of the old table, and decision B's sentence is in the docstring.
test_index.py: fit -- T12 kills the `if left:` -> `if False:` mutant, T8 now compares "text 1" at id 2 against id 3, decision A's `no piece: 1` is pinned in both shapes, and the module docstring tells the truth.
compare_models.py: fit -- main opens the index through recall.open_index (read-only, never creates) and stops on None; the sys.path line is what lets a script in measure/ import from tools/.

## Per fix

1. fixed: test_index.py Vectors.test_t8_key, `make_index(other, ["x", "y", "text 1"])`, compares read_pieces(self.out)[1] (id 2) with read_pieces(other)[2] (id 3); all pieces are kind chat, who owner, so the order is by id and the ids differ. Comment corrected.
2. fixed: test_index.py test_t12_pieces_added_during_the_run_leave_meta_unwritten: the fake rebuilds the index with "extra" on its first call; asserts the RuntimeError text, `meta() == {}`, then a second run sees only `["extra"]` and writes meta A/900. Probe P1 killed (below).
3. fixed: embed_index.py model_text; vector_key hashes it, embed_batch prefixes it; T8 pins `model_text("T", "b") == "T\nb"`, and T2 still pins the string the model reads.
4. fixed: embed_index.py open_index_or_stop (recall.open_index, SystemExit "no index: run build_index.py" on None) used in move_old_vectors and read_pieces; open_ro and `import pathlib` deleted.
5. fixed: measure/compare_models.py main, `open_index(DB)` and SystemExit on None; `import sqlite3` deleted (no other use).
6. fixed: test_index.py module docstring, one world for WholeIndex, own index and store per test for Vectors.
A. fixed: embed_index.py move_old_vectors counts `piece NOT IN (SELECT id FROM pieces)` before DROP and prints exactly `vectors moved from the index: <n>; not moved, no model: <m>; not moved, no piece: <o>`; orphan rows are never moved (the JOIN excludes them); T5 (new shape) and T6 second half (old shape, no meta) pin `no piece: 1`. Probe P2 killed both.
B. fixed: embed_index.py module docstring ("Run one embedding run at a time ...") and README.md, one Russian bullet beside the W-280 lines; no lock file.

## Question 2: logic no fix asked for

- open_index_or_stop: inside fix 4, which asked for recall.open_index plus that exact stop at two call sites; the wrapper is the shared form of those two sites, not new logic.
- `from recall import open_index` at embed_index top level: inside fix 4. No cycle: recall's top level imports only stdlib, build_index and common (grep of `^(import|from)` over recall.py), and `import embed_index` stays lazy inside recall.semantic. Load cost measured with `-X importtime`: recall adds about 20 ms warm (pathlib, which r1 already imported); numpy stays the heavy part; fastembed is not loaded (`'fastembed' in sys.modules` False). The semantic rows (T1, T4, T7) pass, so the lazy import still works.
- compare_models `sys.path.insert(0, ARCHIVE/tools)` + top-level `from recall import open_index`: inside fix 5. ARCHIVE is three dirnames up from tools/measure/compare_models.py, so ARCHIVE/tools is the tools folder; without it a script started from measure/ cannot import recall. No test needed (a measuring script, item 6 of the first verdict).
- Nothing else in the diff carries logic.

## Question 4: is decision A's count a partition

Yes. Both old shapes have `piece INTEGER PRIMARY KEY` (r3 embed_index and the r3/r4 tests), and pieces has `id INTEGER PRIMARY KEY` (build_index create_tables): piece is never NULL and both sides are unique, so `JOIN ON p.id = v.piece` keeps exactly the rows with `piece IN pieces`, each once. moved = joined rows with model and head set; nulls = joined rows with either NULL; orphans = the rest. A NULL-model row whose piece is gone is counted once, as `no piece` -- T6's second half is exactly that case (no meta, row 99: `no model: 2; no piece: 1`). Not a finding: `moved` counts rows offered to INSERT OR IGNORE, so two old rows with equal text count 2 while the store gains 1 key; that is r1 code the first verdict read, and the row's vector is in the store either way.

## Findings

None.

## Seam and class notes

class completeness: walked the three call sites of the "no index" answer (recall.main prints it and returns 2, pinned by a WholeIndex row; embed_index and compare_models raise SystemExit) and every opener of the index (grep `sqlite3.connect|open_index|open_ro` over the r2 files: open_ro 0 hits, the read-write connect in move_old_vectors is the documented one writer); docstring and README for the new count and the one-run sentence. No sibling left.
DUPLICATION AND CONSISTENCY: the open-or-stop pair exists at three sites with the same message; recall's form differs on purpose (CLI exit code 2, pinned), and the other two are what fixes 4 and 5 asked for. model_text removes the round-1 copy. none else found: `grep -rnF '(title + "'` over r2 *.py, 1 hit (model_text); positive control on r1, 2 hits (vector_key, embed_batch).
CODE QUALITY: no function over 60 lines (move_old_vectors 36), no nesting past 3; CRLF kept: embed_index 207/207, test_index 478/478, compare_models 108/108, README 64/64.
one road: n/a, a local tool. VARIETY: unchanged from round 1; a missing index now stops with an instruction instead of a raw OperationalError.
probe: two runs by hand in my copy (edit by a python byte replace, restore by re-copying the r2 file, `cmp` equal after each); control green before them.

## fixes: none

## Trail

Copy: scratchpad/t-9178-rr1 = reviewed/t-9178-r2 + tools/archive.py; `diff -rq` against r2 at the end: `Only in t-9178-rr1: archive.py`.
- control: `Ran 29 tests in 4.948s` / `OK`
- P1 `if left:` -> `if False:` (1 replaced): `FAIL: test_t12_pieces_added_during_the_run_leave_meta_unwritten` / `AssertionError: RuntimeError not raised` / `FAILED (failures=1)` -> killed; restored, cmp equal
- P2 orphan query `WHERE piece NOT IN (...)` -> `WHERE piece IN (...) AND 0`: `FAIL: test_t5...` and `FAIL: test_t6...` (`no piece: 0` printed) / `FAILED (failures=2)` -> killed; restored, cmp equal
- importtime: `recall` cumulative 20050 us warm (303011 cold, all in pathlib/urllib); numpy 3837502 us
