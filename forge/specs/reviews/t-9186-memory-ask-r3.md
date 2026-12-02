ask.py: fit -- fix 1 is done as written: the two imports of forge_modules sit in a try whose finally restores sys.path; the mutant that drops the finally is killed by the new A3 lines.
recall.py: fit -- fix 2 is done as written: show reads `ask.REGISTRY_KINDS` through a local `import ask`; no tuple literal of the registry kinds is left in ask.py or recall.py besides ask.py:23.
test_ask.py: fit -- fix 3 is done: Case.main passes `embed`, test_main_plain_question builds a store and asserts `meaning 1 hits (model M)`; P3 (`store = None`) and the dropped `embed` are both killed now; the one-row deviation is sound.

Re-review of t-9186 round 3 (reviewed/t-9186-r3) against fixes 1-3 of forge/specs/reviews/t-9186-memory-ask-r2.md. Base: nobase. Only the diff scratchpad/t-9186-r2-r3.diff was judged; unchanged code was not reviewed again.

## Per fix

- Fix 1: fixed: ask.py forge_modules, hunk @@ -35. `import words` / `import worklist` are in `try:`, and `finally: sys.path[:] = before + ([] if path in before else [path])` is the same restore line as before, now run on success and on failure alike. Traced: on success the path is the same as in r2; on an ImportError raised after worklist's own `sys.path.insert(0, HERE)`, the finally drops that insert and the error goes on to load_registries as in r2.
- Fix 2: fixed: recall.py show, hunk @@ -68. `kind in ask.REGISTRY_KINDS`; the local import carries the same reason comment as run's (ask imports recall). A per-call import of a cached module costs a dict lookup; show is called once per printed row.
- Fix 3: fixed: tests/test_ask.py Case.main (`embed=None`, passed to `recall.main(..., embed=embed)`) and test_main_plain_question (`self.vectors(pieces, {1: [1, 0]})`, `embed=EMBED`, the `meaning 1 hits (model M)` assert). Other callers of `self.main` pass no `embed` and keep the r2 behaviour (default None).

## Decision 2: the one vector row

The builder's reason reproduces from the helper: `vectors` inserts `embed_index.vector_key(p[5], p[6][:900])` under `PRIMARY KEY (key, model, head)`. Both pieces have title "" and text "colour", so they share one key and a second row for piece 2 would violate the primary key. One row covers both pieces, because meaning_hits looks a piece's vector up by that key.
Does it kill P3? Yes, by run, not by reading only: with `store = None`, meaning_hits returns `no vector store` and the `meaning 1 hits (model M)` assert fails (probe P3 below, killed). The `1` in the assert also holds the narrowing: with `--who owner` only piece 1 is in the where. Both pieces share the key, so a dropped filter would give 2 hits. The fix line asked for two rows only to give each piece a vector; one row reaches the same state. No finding.

## Logic no fix named

- tests/test_ask.py test_a3_chains_and_the_forge_reader, the new 11 lines (hunk @@ -131): a mock of `builtins.__import__` that inserts at sys.path[0] and raises ImportError on `worklist`, inside `mock.patch.dict(sys.modules)`; it then asserts `sys.path == before`. Fix 1 said "no row needed"; this is added test logic, not product logic. It adds no new function to the product, no branch, no state, no write path. It sits in an existing row, builds no new world, and it is what kills the finally mutant (P5). The sys.modules patch restores the module cache, and `before` holds the forge path already (the row's earlier calls loaded the registries), so the equality is exact. Named, not a finding.
- No product hunk outside fixes 1-3. The comments on the two product hunks are reasons, not logic.

## Notes

class completeness: siblings of the registry-kind literal walked across every .py of the copy (grep below). ask.py:23 is the only tuple of the registry-kind set. ask.py:152-156 and build_index.py:391-411 name one kind each (producers and readers of their own record shape). build_index.py:51 ORDER and embed_index.py:39 EMBED_ORDER order all kinds: that is another meaning, unchanged code, not this diff. The neighbours of fix 1: forge_modules is the only function that edits sys.path in ask.py. Fix 3's twin, the `embed` passing in run -> ask.ask, is now held by test_main_plain_question (P6 killed).
DUPLICATION AND CONSISTENCY: none found: grep `"(word|decision|worklist)"` (-i) over tools/*.py and tests. Positive control: it hits ask.py:23.
CODE QUALITY: none found. forge_modules grew by 2 lines, and its nesting is 2. The test's helper `failing` is 5 lines.
VARIETY: unchanged by this diff. A failed forge import still reaches load_registries' stop, now with sys.path clean.
One road: no language, project or case branch was added. Ratchets: none (outside the repo). CRLF kept: ask.py 349/349, recall.py 294/294, test_ask.py 387/387 (python byte count, CRLF/LF).

## Trail

Read: the r2 verdict (fixes 1-3), scratchpad/t-9186-r2-r3.diff (whole), recall.py (grep: store/embed/VECTORS/main/REGISTRY_KINDS), test_ask.py (helpers EMBED, piece, world, vectors, ask; lines 71-77), and the probe runner scratchpad/t-9186-crit1-tools/mutate.py (head).
Copy: scratchpad/t-9186-c3/tools = the reviewed/t-9186-r3 .py files plus tests/*.py, plus tools/archive.py and tools/tests/test_archive.py. README.md was not copied (it is not .py). The copy is not a git tree, so there is no porcelain status. sha256 before and after the probes, equal: ask.py fe2f6a6b..., recall.py 1a31c6f1....
Control: `C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s .../t-9186-c3/tools/tests -p "test_*.py"`, tail:
```
Ran 77 tests in 10.853s

OK
```
Probes went through mutate.py (`--root` copy, byte-copy restore, sha256 compare), with test_ask.py as the narrow file. That is 3 runs, the cap:
- P3 recall.main: `store = open_index(VECTORS) if plain else None` -> `store = None`: `FAIL: test_main_plain_question` / `Ran 24 tests in 3.866s` / `FAILED (failures=1)` / `outcome: killed`.
- P5 ask.forge_modules, finally removed: `finally:` + restore -> `except ImportError: raise` + the restore on the success path only. Result: `FAIL: test_a3_chains_and_the_forge_reader` / `Ran 24 tests in 3.705s` / `FAILED (failures=1)` / `outcome: killed`.
- P6 recall.run: `args.budget, embed)` -> `args.budget, None)`: `FAIL: test_main_plain_question` / `Ran 24 tests in 12.646s` / `FAILED (failures=1)` / `outcome: killed`.
Nothing touched the real index, the vector store or the archive.

probe: P3, P5, P6 killed (3 of 3).
