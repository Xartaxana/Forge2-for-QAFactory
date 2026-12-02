# t-9178: vectors survive an index rebuild (W-286) -- dispatch items and hand-backs

The code lives outside git, in `C:/QAFactory/memory-archive/tools`; this file is the task's carrier in the repository.
Written by the Architect (session a9e39d3d): the dispatch items as sent, then each builder hand-back verbatim.

## Why

The owner's word W-286, verbatim: "стираться векторы должны только от чужой модели, свои то зачем стирать?" Before this
task the meaning vectors lived in table `vectors` inside index/memory.sqlite, keyed by piece id; build_index.py rebuilds
that file whole, so every rebuild lost every vector. The fix: vectors live in their own file, keyed by the content they
were made from, and survive any rebuild; a run embeds only texts that have no vector yet. W-280 stays: vectors of another
(model, head) are deleted at the start of a run. The same task carries the defect found in t-9172's real run: build_index.py
died with PermissionError at os.replace because another process held the index open.

Header corrections sent with the dispatch: the owner word is W-286 (the printed header says W-281, an id a neighbour
session had taken); the builder writes the seven `given` files in place and no report file.

## Dispatch items (as sent)

1. common.py: add one constant next to `DB`: `VECTORS` = `<ARCHIVE>/index/vectors.sqlite`, built the same way `DB` is. Nothing else in this file.

2. embed_index.py, the store. File `common.VECTORS` (a function argument everywhere, so tests pass a temp path). Tables: `vectors(key TEXT, model TEXT, head INTEGER, v BLOB, PRIMARY KEY (key, model, head))` and `meta(key TEXT PRIMARY KEY, value TEXT)`, created when missing. `vector_key(title, text_head)` = sha256 hex of the UTF-8 bytes (errors="replace") of `((title + "\n") if title else "") + text_head`, i.e. exactly the text given to the model WITHOUT the model's prefix; `text_head` is `substr(text, 1, head)` as read today. Equal embedded text gives one key by design (an empty title with text "a\nb" and title "a" with text "b" share a key and a vector; that is correct, state it in the docstring).

3. embed_index.py, `embed_all(db, store, embed, model=MODEL, head=HEAD, batch=BATCH)`, in this order:
   a. Open the store, create its tables.
   b. Move old vectors: when the index `db` has a table `vectors` (new shape `piece, model, head, v`, or old shape `piece, v` whose model is the index's meta.vector_model and whose head is OLD_HEAD), every row with a known model is joined to its piece, its key computed from that piece's title and `substr(text, 1, <the row's head>)`, and written to the store with INSERT OR IGNORE; rows with a NULL model (old shape with no meta row) are not moved. Then `DROP TABLE vectors` in the index and delete the index's meta rows vector_model and vector_head. Print `vectors moved from the index: <n>; not moved, no model: <m>`. This is the ONLY case in which embed_index writes the index; with no such table the index is opened read-only (the way recall.py opens it). The store's meta is not written by the move; step f writes it.
   c. `drop_other_models` now works on the store: deletes every vector whose (model, head) differs from the present one and the store's meta rows vector_model and vector_head; prints `vectors of another model deleted: <n>` when n > 0 (as today).
   d. Pending: read `(id, title, substr(text, 1, head))` of every piece in today's embedding order (EMBED_ORDER, owner first, id), compute keys, keep the first piece per key, drop keys that have a vector of (model, head) in the store. CLOSE the index connection before the first batch is embedded: an index held open for hours blocks a rebuild on Windows (that is what killed the last real build).
   e. Embed in batches as today (prefix from PREFIXES, normalised float32), `INSERT OR REPLACE INTO vectors(key, model, head, v)`, commit per batch, so a stopped run resumes where it stopped.
   f. After the last batch read the index again (read-only) and recompute the pending list: empty -> write the store's meta vector_model and vector_head; not empty -> `RuntimeError("pieces without a vector are left; meta is not changed")` as today (the index may have been rebuilt meanwhile; the next run finishes it).
   g. Prints: `to embed: <n> (pieces <p>, distinct texts <k>, with a vector <h>)` before the batches; after step f `unused vectors in the store: <u>` = vectors of (model, head) whose key belongs to no present piece. Unused vectors are NEVER deleted (W-286); the line only shows growth. Keep the progress line and the `done:` line. Returns the number of texts embedded.
   `main` calls `embed_all(DB, VECTORS, fastembed_function(MODEL))`. Remove `prepare_table`'s ALTER TABLE road: step b replaces it. Rewrite the module docstring to the new truth (it must no longer say that a rebuild drops the vectors).

4. recall.py, `--sem` and `vector_model`: the model and head come from the STORE's meta. No store file, no meta row, or no numpy import -> today's answers (`no finished vector set`, return 1); recall never creates the store and opens it read-only. With a finished set: read the pieces under the filter `(id, title, substr(text, 1, head))`, compute keys with `embed_index.vector_key`, take the vectors of (model, head) from the store by key; a piece whose key has no vector counts in the existing line `pieces with no vector of this model: <n>`. Everything else in `semantic` (query prefix, best 200, output form) stays. `main` takes the store path the same way it takes the index path (default `common.VECTORS`; follow how tests pass the index today). Update the module docstring lines about `--sem`.

5. build_index.py, three small changes, no change to pieces: (a) the module docstring sentence about a rebuild dropping table `vectors` and the last report line `vectors: rebuild them with embed_index.py` -> say that vectors live in index/vectors.sqlite, survive a rebuild, and embed_index.py embeds only the new pieces; (b) in `build`, a `PermissionError` from `os.replace(tmp, out)` becomes `SystemExit("the index is open in another process: <out>; the new index is left at <tmp>; close the reader and run again")`; the old index stays byte for byte; (c) nothing else.

6. tools/measure/compare_models.py: close the index connection right after the corpus is read (after the `other = ...` query), before any model is loaded. One line; no test (a measuring script).

7. README.md: in the part about the index and vectors say where the vectors live, the two rules (W-286: vectors of the present model survive a rebuild, only texts with no vector are embedded; W-280: vectors of another model or head are deleted at the start of a run), that unused vectors are kept and counted, and the order of commands (archive.py, build_index.py, embed_index.py). README is Russian; keep its language and style.

8. Tests, tools/tests/test_index.py (stdlib unittest, temp folders, a fake `embed` that records the texts it was given). Rows, each its own test:
   T1 survive a rebuild: build, embed, rebuild the index with one more piece, embed again -> the fake got exactly the new distinct texts the second time; `--sem` still finds an old piece.
   T2 duplicates: two pieces with the same title and text head -> the fake got that text once; `pieces with no vector of this model: 0`.
   T3 another model: the store holds vectors of model A, a run with model B deletes them, prints the count, and the store's meta rows are gone until the run finishes.
   T4 interrupted run: a fake that raises on its second batch -> no meta in the store, `--sem` answers `no finished vector set`; the next run embeds only the rest and writes meta.
   T5 move, new shape: an index with `vectors(piece, model, head, v)` of the present model -> rows are in the store under the right keys, the table is gone from the index, the fake is not called for those pieces.
   T6 move, old shape `(piece, v)`: with meta.vector_model -> moved as T5; with no meta row -> not moved, counted in the printed line, embedded anew.
   T7 `--sem` with no store file -> `no finished vector set`, return 1, and no file appears at the store path.
   T8 key: `vector_key("a", "b") == vector_key("", "a\nb")`, and a key does not depend on the piece id.
   T9 (`unittest.skipUnless(os.name == "nt", ...)`): `build` with the `out` file held open by another handle -> SystemExit, `out` bytes unchanged.
   T10 unused vectors: after a rebuild that removes a piece its vector is still in the store and the run prints `unused vectors in the store: 1`.
   T11 the index is not held: during the fake's first call the index file can be replaced (on Windows `os.replace` of a copy over it succeeds) -- this proves step 3d.
   Existing tests that speak of the vectors table, its migration, meta after the last batch, and `--sem` using only the finished model are rewritten to the store, none dropped silently: the hand-back lists each such old test and its new form. Show one red-before for T1 (the test run against the present code or the reasoning why it cannot pass there).

9. Hand-back (the final message, about 500 words, English): what changed per file by function name; the DoD command and its actual output tail; the red-before; the old-test -> new-test list; anything needed beyond `given`; a `similar:` line; a `friction:` line; optional `snag:` lines.

DoD: `C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_index.py` ends with OK

Non-goals: no change to how pieces are cut or to the word search; no change to archive.py or test_archive.py; no model change (MODEL stays); no real embedding run and no run on the real index or archive; no git command.

## Hand-back, round 1 (builder, verbatim)

t-9178 handback (builder). The DoD command ends with OK. Files are in C:/QAFactory/memory-archive (outside git; no git command, real index/archive untouched, no tool run on the real folder).

dispatch check: (1) holds. I found no claim about the code that is false. (2) fit. (3) none. (4) none. The header corrections (W-286, no owns file written) are noted.

DoD output tail (venv python -B -m unittest discover -s tools/tests -p test_index.py):
............................
Ran 28 tests in 3.370s
OK

Changes by function:
- common.py: new constant VECTORS.
- embed_index.py:
  - New: vector_key, open_ro, open_store, move_old_vectors, read_pieces, scan.
  - Rewritten: drop_other_models (now on the store), embed_batch (by key), embed_all(db, store, embed, ...), main, module docstring.
  - Removed: prepare_table (its ALTER road), pending.
  - The index is closed before the first batch.
  - The index is written only in move_old_vectors.
- recall.py:
  - vector_model(store) now returns (model, head) or None.
  - semantic(..., store=None) matches pieces to vectors by key; missing count and output unchanged.
  - A missing store, no meta or no numpy gives `no finished vector set`, return 1.
  - main opens the store read-only (never creates it).
  - Docstring updated.
- build_index.py: docstring, last report line, and `build` turns PermissionError into the SystemExit text from item 5b.
- compare_models.py: `con.close()` after the corpus read.
- README.md: new section "Индекс и векторы смысла".

Red-before for T1: not run. The old code was overwritten, so this is reasoning. The old embed_all(db, embed) had no store argument, so the test fails at the call. Its table lived inside memory.sqlite, and a rebuild loses it, so the fake would be given all 4 texts, not only "brand new".

Old test -> new test:
- test_complete_run_writes_meta -> test_t1 (meta check there) and test_t4 (meta after the resumed run).
- test_model_change_first_deletes... -> test_t3 (also the head change).
- test_stopped_run_leaves_no_finished_vector_set -> test_t4.
- test_same_model_and_head_deletes_nothing -> kept, on the store.
- test_resumed_run_embeds_only_what_is_missing -> test_t4.
- test_no_finished_vector_set -> test_t7 (no store file).
- test_old_table_is_migrated... -> test_t5 and test_t6.
- test_prefixes -> kept, on the store.
- test_kinds_defined_once -> kept.
- test_main_prints_reads_skips_and_vector_note -> the expected string is now "vectors: they live in index/vectors.sqlite and survive a rebuild".
- New: T2, T8, T9 (Windows only), T10, T11. The old class-wide shared-index fixture became a per-test temp folder.

Beyond given: none. I did read the recall.py code path for open_index.

Findings:
- recall.main never closed its connections. In tests that left the index file locked on Windows, so cleanup failed. I added try/finally close in main and moved the body to a new function `run`. This is also a reader-holds-index fix, the same class as T11.
- "with a vector <h>" in the `to embed:` line is the number of distinct texts that already have a vector. The dispatch did not define it; stated in the embed_all docstring.
- In the moved-vectors line, "not moved, no model" counts only rows joined to a present piece. Rows whose piece is gone are dropped silently with the table.

Deviations: none beyond the above.
Config keys: none new.
Mechanism paths: none (the tools are outside git).
tests not written: none.
carry: skipped -- no card, a tool outside the repository, owner word W-286.

similar: grep -rniE "sqlite3\.connect|open_index|open_ro" tools/*.py tools/measure/*.py -> build_index (writer, own tmp file), archive.py (not in scope), compare_models (changed too), recall.open_index (the same read-only open; embed_index.open_ro copies it because recall imports embed_index lazily, so this is a duplicate by design); positive control: same pattern matched in recall.py and embed_index.py.
friction: none.
snag: README and docstrings still say "pieces/s"-style progress was renamed "texts/s" in the progress line -> a person reading old logs sees a different unit -> none needed.

## Critic verdict, round 1

forge/specs/reviews/t-9178-vectors-survive.md: embed_index.py and test_index.py `fit_with_fixes`, recall.py and build_index.py `fit`, no blocker. The Architect's decisions on the spec findings, sent with the fix round: A (S2) `move_old_vectors` counts the rows whose piece is gone and prints `not moved, no piece: <o>` in the same line; B (S3) no lock file, one sentence in the embed_index.py docstring and in README.md: one embedding run at a time.

## Hand-back, fix round 1 (fresh builder, verbatim)

t-9178 fix round 1: all items done. Files are under C:/QAFactory/memory-archive (outside git, edited in place, CRLF kept in all four edited files). I ran no git command and never ran a tool on the real archive.

dispatch check: clean.

Per item:
- fixed (F1): tools/tests/test_index.py::Vectors.test_t8_key. Index `["x","y","text 1"]`, compares piece [1] of the main index with [2] of the other, comment fixed. Also asserts `model_text("T","b") == "T\nb"`.
- fixed (F2): test_index.py::Vectors.test_t12_pieces_added_during_the_run_leave_meta_unwritten (new). The fake rebuilds the index with one extra piece on its first call. Asserts the RuntimeError text and `meta() == {}`. A second run embeds only `["extra"]` and writes meta.
- fixed (F3): tools/embed_index.py::model_text, new. `vector_key` and `embed_batch` both use it.
- fixed (F4): tools/embed_index.py. `open_ro` is deleted and `from recall import open_index` is added at the top. No import cycle appeared, the test run is green. A small wrapper `open_index_or_stop(path)` raises `SystemExit("no index: run build_index.py")` on None. `move_old_vectors` and `read_pieces` call it. The unused `pathlib` import is removed.
- fixed (F6): tools/measure/compare_models.py::main. It uses `recall.open_index(DB)` and stops with the same message on None. The file had no path to tools/, so I added `sys.path.insert(0, ARCHIVE/tools)` and the import after `ARCHIVE`. The unused `sqlite3` import is removed.
- fixed (F7): the test_index.py module docstring now says the Vectors rows build their own small index and store per test.
- fixed (A): embed_index.py::move_old_vectors counts orphan rows with one query before the DROP, and the line is exactly `vectors moved from the index: <n>; not moved, no model: <m>; not moved, no piece: <o>`. The docstring is updated. Tests: `old_vectors` adds a row with piece 99 in both shapes. T5 now expects `no model: 0; not moved, no piece: 1`. T6 expects `no piece: 1` in both of its runs (the second run shows `moved 0; no model: 2; no piece: 1`).
- fixed (B): one sentence in the embed_index.py module docstring and one in README.md (Russian, in the index and vectors section).

T12 red on the mutated copy. The copy is in C:\Users\i_mas\AppData\Local\Temp\claude\57a17d91168f4ad2\a9e39d3d-4e1a-4f81-ba86-594623f31b28\scratchpad\t-9178-fix1, with `if left:` replaced by `if False:`; one match confirmed:
```
FAIL: test_t12_pieces_added_during_the_run_leave_meta_unwritten
  File ".../t-9178-fix1/tests/test_index.py", line 451, in test_t12_...
    with self.assertRaises(RuntimeError) as caught:
AssertionError: RuntimeError not raised
Ran 29 tests in 1.057s
FAILED (failures=1)
```
Only T12 failed.

DoD, one run after my last edit:
`C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p test_index.py`
```
.............................
Ran 29 tests in 0.981s
OK
```
PowerShell showed the dots line as NativeCommandError only because stderr was redirected.

Beyond `given`: nothing needed. I read the verdict, `recall.py` for its imports and `open_index`, and the five given files.

similar: grep `sqlite3.connect|open_index|open_ro` over tools/*.py and tools/measure/*.py was not rerun after the edits (no positive control run). The verdict's earlier walk found the other readers. Of the remaining connects, build_index and the store/index writers in embed_index write by design; archive.py and common.py are untouched by non-goal. None changed beyond the above.

friction: none.

## Critic verdict, round 2, and acceptance

forge/specs/reviews/t-9178-vectors-survive-r2.md: embed_index.py, test_index.py, compare_models.py `fit`, fixes: none. Accepted by the Architect with its own run of the DoD command (29 tests OK, the witness is in the journal's accept line of t-9178); the tools folder was cmp-equal to C:/QAFactory/memory-archive/reviewed/t-9178-r2.

## t-9180: the model and the cut (a follow-up task)

The model comparison (C:/QAFactory/memory-archive/index/model-compare.log and model-compare-2.log, 14 questions over 1192 pieces) chose google/embeddinggemma-300m with a cut of 2000 characters. Changing the two constants by hand broke 6 test rows that leaned on the production HEAD, so the change went to a builder: constants in embed_index.py, `run_embed` in test_index.py pinned to head 900, one row for the independence, one README sentence.

Hand-back (builder, verbatim):

dispatch check: clean
1 fixed: tools/embed_index.py::MODEL = "google/embeddinggemma-300m" and HEAD = 2000, each with its comment. OLD_HEAD stays 900. The "(the model reads about 128 tokens)" parenthesis is gone from the docstring.
2 fixed: tools/tests/test_index.py::Vectors.run_embed now has kw.setdefault("head", 900). I added no model default: every test that reaches embed_all passes its own model, found by reading before editing. New row test_helper_ignores_production_defaults patches HEAD to 7 and MODEL to "other", runs the helper with model="A", and asserts the store holds [("A", 900)]*3. I did not run it red-before. Existing rows unchanged.
3 fixed: README.md::the W-280 line in "Индекс и векторы смысла" now ends with a sentence naming google/embeddinggemma-300m and the first 2000 characters. W-280 already says old vectors are deleted at the start of the next run, so I added no second sentence.
Check: the files are still CRLF (every line ends in CR).
DoD command output tail:
..............................
Ran 30 tests in 3.393s
OK
The production constants (2000, gemma) now differ from the tests' 900, so the green run is the proof that the tests stand on their own values.
similar: grep of embed_all, embed_index. and PREFIXES in test_index.py -> other callers read pieces with an explicit 900 (read_pieces) or reach embed_all only through run_embed; recall.main is called with a fake embed; test_prefixes patches bi.PREFIXES itself. None lean on production defaults.
friction: none.
carry: skipped -- no card.
