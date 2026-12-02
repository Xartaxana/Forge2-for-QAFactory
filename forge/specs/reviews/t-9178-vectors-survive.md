# t-9178 critic verdict: vectors survive an index rebuild (W-286, W-280 in force), round 1, nobase

Reviewed: the byte copy in C:/QAFactory/memory-archive/reviewed/t-9178-r1/. The base is reviewed/t-9172-r3 with reviewed/t-9172-r4 laid over it. Spec: the "Dispatch items (as sent)" section of forge/specs/reports/20261202-vectors-survive-report.md.

embed_index.py: fit_with_fixes -- items 2 and 3a-3g hold as written, edge by edge; two fixes are needed before merge: the text the model reads is built in two places (vector_key and embed_batch), and open_ro is a second copy of recall.open_index.
recall.py: fit -- item 4 holds: the store is opened read-only and never created, model and head come from the store's meta, the missing count is kept, and the try/finally close is in scope (see F5).
build_index.py: fit -- 5a docstring and report line tell the new truth; 5b turns PermissionError at os.replace into the SystemExit text, the old index stays byte for byte (T9 green on Windows), nothing else changed.
test_index.py: fit_with_fixes -- T1-T7, T9-T11 prove their rows (T11 killed a held-index mutant), but T8's id half does not test what it claims, step 3f's "left" branch has no row (a mutant survived), and the module docstring now says the wrong thing.

class completeness: walked every reader and writer of the index and the store (embed_index, recall, build_index, measure/compare_models, README, docstrings; grep `sqlite3.connect|open_index|open_ro` over tools/*.py and tools/measure/*.py, 7 hits, so the search itself works). Old-truth text grep (`drop|rebuild` plus the Russian stems for rebuild and vector) over README.md, tools/*.py and measure: no stale sentence left. One analog: measure/compare_models.py main opens the index read-write (F6).
tests: killing power M1 killed (T11), M2 survived (F2), M3 invalid. Every expected value comes from the spec's rows. One row per behaviour, except T8's second half, which repeats T1 (F1). No budget issue: 28 tests in 0.6 s.
DUPLICATION AND CONSISTENCY: F3 (the model text is built in embed_index.vector_key and again in embed_index.embed_batch) and F4 (embed_index.open_ro copies recall.py open_index). Key computation in recall reuses embed_index.vector_key (good). Tokenizer and refusal text are untouched. The only path resolver is common.VECTORS, built like DB.
CODE QUALITY: no new function over 60 lines (move_old_vectors is 35, embed_all 29) and none past 3 levels of nesting; CRLF is kept in all 7 files (grep count of `\r$` equals the line count). The lying text is F1 (T8 comment) and F7 (test module docstring).
one road: no language, project or case reaches a shared mechanism outside the exits; n/a for a local tool.
VARIETY: on an unknown value the code is loud or answers the spec's way. A foreign file at the store path makes recall say `no finished vector set` (DatabaseError is caught). For embed_index a foreign `vectors` table survives CREATE IF NOT EXISTS, and the first SELECT/INSERT raises OperationalError: loud, no silent default.
ratchets / AR-n: none. The code is outside git, has no CI, and no frame invariant covers it.
probe: three runs, hand-made runner (scratchpad/t-9178-1/mutate.py) that makes a byte copy, runs the narrow file, restores and compares sha256. Control green before them; all 4 files cmp-equal to the reviewed copy after.

## Findings

F1 (test_index.py, Vectors.test_t8_key, lines 401-403; fix before merge, not a blocker). The comment says "the same text under another id", but `make_index(other, ["x", "text 1"])` puts "text 1" at id 2, and the main index also has "text 1" at id 2. The comparison of `read_pieces(...)[1]` therefore compares equal ids. The half proves nothing. Id independence is really proven by T1 (a rebuild with reordered ids, fake sees only "brand new"). Smallest fix: `make_index(other, ["x", "y", "text 1"])` and compare `read_pieces(self.out, 900)[1]` with `read_pieces(other, 900)[2]`, or delete the half and name T1 in a comment.

F2 (test_index.py, no row for embed_index.embed_all step 3f; fix before merge). M2 replaced `if left:` with `if False:` and the run stayed OK. So nothing checks that meta stays unwritten when the index gained pieces during the run. That is the branch the re-read of the index exists for, and it is new behaviour (the old code re-read its own open connection). Smallest fix, new row T12: a fake whose first call rebuilds self.out with one more piece (`os.remove` + `make_index`). Expect RuntimeError("pieces without a vector are left; meta is not changed"), `self.meta() == {}`, and a second run embeds only the new text and writes meta. The spec's T-list did not ask for this row, so it is also spec finding S1.

F3 (embed_index.py, vector_key line 55 and embed_batch line 152; fix before merge). The invariant "key = sha256 of exactly the text the model reads without its prefix" lives in two copies of `((title + "\n") if title else "") + text`. If the two copies drift (say someone strips or adds a separator in one), vectors get filed under keys of texts they were not made from, and nothing fails. recall would then pair pieces with wrong vectors. Smallest fix: one helper `model_text(title, text_head)` that returns the string, with `vector_key` hashing it and `embed_batch` doing `prefix + model_text(...)`. Row: T8 gets one line, `seen == [embed_index.model_text("T", "same")]`, or T2's expected value stays as it is (it already pins the string).

F4 (embed_index.py, open_ro lines 59-61, a copy of recall.py open_index lines 180-184; fix before merge). Same URI, same mode=ro. The builder's reason ("recall imports embed_index lazily") does not stop the opposite import: recall's top-level imports carry no numpy and no import of embed_index, so `from recall import open_index` in embed_index has no cycle. Smallest fix: embed_index uses recall.open_index and raises `SystemExit("no index: run build_index.py")` when it returns None. A missing index then gets the same answer as in recall, not a raw OperationalError. Common.py was closed by item 1, so recall is the place. No new row: existing rows cover it.

F5 (builder finding a, recall.main -> run with try/finally): in scope. It is the class of item 3d (a reader holding the index blocks a rebuild), and the split is mechanical, with `run` holding the old body unchanged (diff read). In CPython a returning frame already drops the connection, so the explicit close only matters on an exception path that keeps the frame. No row needed: it is an internal boundary, and every `sem()` call runs under a per-test TemporaryDirectory whose cleanup fails on Windows if a handle stays open.

F6 (measure/compare_models.py main line 60; analog, fix in this round, not a blocker). `sqlite3.connect(DB)` opens the index read-write and creates an empty memory.sqlite when it is missing. That is the only reader left that can create the index. Smallest fix: `recall.open_index(DB)`, and stop with a message on None. No test (a measuring script, item 6).

F7 (test_index.py, module docstring lines 1-3; fix before merge). It still says one world is built once and "the rows assert on that one index". Class Vectors now builds a temp index per test. Smallest fix: one sentence saying that the Vectors rows build their own small index and store per test.

Builder finding b (`with a vector <h>` = distinct present texts that already have a vector): accepted. It is the only reading under which the printed numbers add up, k = n + h (T2: 1 = 1 + 0). It is stated in the embed_all docstring.

Builder finding c (orphan rows dropped silently with the table): see S2. It is not a builder defect, because the spec's printed line has no slot for them.

## Spec findings (the Architect's)

S1. The spec's rows leave step 3f's RuntimeError branch untested (F2). Consequence: a regression that writes meta over an unfinished set passes CI, and recall then counts the new pieces as `no vector` under a "finished" set.
S2. Item 3b says nothing about rows whose piece is gone. The JOIN drops them, and the printed line does not count them. In practice there are none: the old vectors and pieces shared one file, and that file was always rebuilt whole. Such a row also cannot be moved, because its key needs the text. Still, a silent drop goes against "no silent". Smallest change: `not moved, no piece: <o>` in the same line (one count query before DROP).
S3. Two writers of the store at once are left open. Two runs of the same model: duplicate work only (INSERT OR REPLACE writes equal vectors). Model B during a run of A: B deletes A's vectors and meta mid-run, A ends in RuntimeError, and A's later batches leave A vectors beside B's finished set until the next run (W-280 broken for a while; recall is unaffected because it filters by meta). Smallest change: one sentence in the docstring ("one embedding run at a time"), or a lock file. The decision is yours.
S4. NULL text and surrogates cannot happen. build_index measures every piece with `piece[6].encode(...)`, so text is never NULL (a NULL title is handled). SQLite substr counts code points of UTF-8, so it never cuts a pair, and Python's sqlite3 refuses to store a lone surrogate (measured: UnicodeEncodeError). The `errors="replace"` therefore never fires.
S5. A consequence of 3g plus item 4: recall --sem loads every vector of the model, unused ones included, into one dict per query. Memory grows with the unused count, which by design never shrinks. Estimate, not verified, on the real size.

## Answers to the dispatch

1. Items 1-8 hold as written. 3b: both shapes, a NULL model in either shape skipped and counted, index opened read-only when there is no table. 3d: read_pieces opens and closes the index; M1 proves T11 notices a held handle. 3f: meta only when the re-read list is empty (untested, F2). 3g: no DELETE outside drop_other_models. 4: open_index with mode=ro, never creates (T7). 5b: os.replace leaves out untouched (T9).
2. a in scope (F5); b accepted; c is spec S2.
3. Red shown by a run: the T1 idea against the base code (t-9172-r3 embed_index plus t-9172-r4 build_index) printed `second run embedded: ['brand new', 'text 2', 'text 0', 'text 1']` / `T1 expects ['brand new']: RED`.
4. T11 proves step 3d: a mutant holding a read-only handle across the batches went red at T11. M2 survived (F2). M3 (deleting the meta delete in drop_other_models) was invalid: the CRLF anchor did not match through the shell, and the cap of 3 was reached. T3 checks that meta delete by its `seen[0] == ([], {})` assertion, read but not probed.
5. S1-S5.
6. Readers: recall holds the index for one query, model load included. That window is bounded, and a rebuild in it now fails with the 5b instruction, so no fix. compare_models: F6. Old-truth text: none left.

## fixes:
1. test_index.py Vectors.test_t8_key: let the shared text sit at another id (`["x", "y", "text 1"]`, compare index [1] with [2]) and fix the comment (F1). Blocks merge: no; this round.
2. test_index.py: add T12. A fake whose first call rebuilds the index with one more piece; assert the RuntimeError text and `meta() == {}`; then a second run embeds only the new text and writes meta (F2). Blocks merge: no; this round.
3. embed_index.py: add `model_text(title, text_head)` and use it in vector_key and embed_batch (F3). Blocks merge: no; this round.
4. embed_index.py: delete open_ro and use `recall.open_index`, stopping with `no index: run build_index.py` on None, in move_old_vectors and read_pieces (F4). Blocks merge: no; this round.
5. measure/compare_models.py main: open the index with `recall.open_index(DB)` and stop on None (F6). Blocks merge: no; this round.
6. test_index.py module docstring: say that the Vectors rows build their own index and store per test (F7). Blocks merge: no; this round.
7. For the Architect, not the builder: S2 (count orphans), S3 (one run at a time).
After the fixes: the DoD command ends OK, and T12 goes red with `if left:` replaced by `if False:`.

## Trail

Read: the report (spec and hand-back), W-286 and W-280 (words.py show), all 7 given files, base embed_index.py (r3). Diffs: r3 recall to r1 (vector_model, semantic, main/run only); r4 build_index to r1 (docstring, os.replace try, report line only). test_index.py is rewritten (full diff), and its old-to-new list was checked against the old names. compare_models.py is equal to tools/measure; README.md is equal to memory-archive/README.md. CRLF counts: build_index 536/536, common 75/75, embed_index 197/197, recall 240/240, test_index 458/458, compare_models 105/105, README 63/63.
Scenarios traced: move with a new-shape NULL model (the old prepare_table migration without meta); a foreign model moved and then deleted by drop_other_models; a store of another shape; concurrent runs; the RuntimeError path skipping the unused and done lines; T8 ids.
Runs (scratchpad/t-9178-1 = tools layout with archive.py from tools; scratchpad/t-9178-2 = base code):
- control: `Ran 28 tests in 0.612s` / `OK`
- base T1: `second run embedded: ['brand new', 'text 2', 'text 0', 'text 1']` / `RED`
- M1 embed_all `held = open_ro(db)` before scan: `ERROR: test_t11_the_index_is_not_held_while_the_model_works` ... `FAILED (errors=14)` / `outcome: killed`
- M2 `if left:` -> `if False:`: `Ran 28 tests` / `OK` / `outcome: survived`
- M3: `outcome: invalid -- old text found 0 times`
- restore: embed_index, recall, build_index, common cmp-equal to reviewed/t-9178-r1
- `substr` of a non-BMP character kept whole: True; a lone surrogate bind: UnicodeEncodeError
