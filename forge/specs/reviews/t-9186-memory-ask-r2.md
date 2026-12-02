ask.py: fit_with_fixes -- S2, S3 and fix 1 are done as written; one small gap: forge_modules does not restore sys.path when the worklist import fails after worklist.py's own insert.
recall.py: fit_with_fixes -- S1 (row verdicts, mode refusal, --piece 0), fix 2, fix 3 and the vectors-table reason are right; the new `show` writes the registry-kind tuple as a literal again, the same duplicate that fix 3 removed.
test_ask.py: fit_with_fixes -- fixes 4 and 6 and the S1/S2 rows kill their mutants (3 of 4 killed), but test_main_plain_question runs with no vector store, so main's store opening and the passing of `embed` are still untested (probe P3 survived).

Re-review of t-9186 round 2 (reviewed/t-9186-r2) against verdict forge/specs/reviews/t-9186-memory-ask.md and spec revision 4 (S1-S3). Base: nobase. Only the diff t-9186-r1 -> r2 was judged.

## Per fix and decision

- Fix 1: fixed: ask.py forge_modules (snapshot, import, `sys.path[:] = before + [path]`); A3 now asserts that TOOLS comes before forge/tools.
- Fix 2: fixed: recall.py meaning_hits. ids, frombuffer/reshape, the norm and the product are now inside the try. A19's case `[[1.0, 0.0, 0.0]]` against stored 2-length vectors reaches `mat @ q` and gives `embedding failed: ValueError`.
- Fix 3: fixed at run.first (`ask.REGISTRY_KINDS`). But the round added the same literal again in `show`: finding 2.
- Fix 4: fixed: A20's registry piece is now "first words". `what`/`replac`/`w-1` match no piece, so only T0 reaches W-1.
- Fix 5: partly fixed. The fix line's two calls are there: test_main_plain_question, and the `--new` with no registries in A20 (exit 2, no `==`). Finding 5 also named main's opening of VECTORS and the passing of `embed`. Both are still open: finding 3.
- Fix 6: fixed: A21 now has Y1 (2 finds, 2 pieces), Z1 (2, 3) and A1 (1, 4). Ordering by pieces would give A1, Z1, Y1 (probe P4 killed).
- Fix 7: fixed: README.md search section (both phrases).
- S1: fixed: recall.py show/grouped/run (row verdicts), main (refusal before open_index), run `args.piece is not None`.
- S2: fixed: ask.py find_item(find, verdicts), render builds `verdicts` over every reached record.
- S3: fixed: as fix 1. The docstring now states worklist's insert.

## Q2: logic no fix named

- `registry_maps` plus `verdict_line(rid, maps)`: inside S1. They load the registries once, for the first line and every row's verdict. The behaviour is unchanged: the RegistryError still comes before any print (for `--piece` it is raised in `first`, before show_piece prints). A20 and the S1 row cover it. No decision needed.
- `vector store unreadable`: spec revision 4 confirms it. It catches `sqlite3.DatabaseError` (OperationalError is a subclass), and A19's last case covers it. No decision needed.
- `args.id is not None`: inside S1. Side effect: `--id ""` now takes the id path (`verdict: none -- ...`). Before, it fell through to the help. Harmless and consistent. Named here.
- TOOLS constant in test_ask: only there for the A3 assert.

## Q3-Q6 answers

- S1 traced. A word/decision row gives `ask.verdict` -> `live` / `replaced by ...`. A worklist row gives `open work (<state>)`/done/dropped. An absent loc gives None -> ` | verdict: none`. A chat row gets no tail. `show` has a single caller (grouped <- run), and that caller always passes `verdict_of`. Refusal: modes are computed right after parse_args, and `parser.error` exits 2 before open_index or any stdout. That holds for question+each mode and for any pair. An empty question `""` with a mode passes, and nothing is dropped. `--piece 0` gives `no such piece`, exit 1.
- S2. Every registry find with a known loc reaches `records`, because traverse adds `row[4]` and T1 takes it. So: printed -> dropped by `kept`; cut -> tail (P2 killed). An absent loc (W-999) gets no tail on the find. It is listed under other ids with `(absent from the registry)`. That matches edge 9 (no invented verdict) and S2's "known record" wording. Note: the `--id` printer shows ` | verdict: none` for the same row. Both forms are as the spec says, so this is not a finding.
- Fix 2. `except Exception` catches every failure of the moved lines. A programming error there (NameError, typo) would turn into `embedding failed: NameError`. But the rows that assert meaning hits (A6/A19 `MEANING COVERS`, test_index t-rows through meaning_hits) would then fail. So the broad except hides nothing that the tests miss. The lines after the try (argsort, the row fetch) run on a 1-D `sims` for every vector the store can hold.
- Fix 1. Second call: `before` already holds the appended path and worklist is cached (no insert), so the order stays as it was. Recall run from another working directory: Python puts the script's folder (the archive tools) at sys.path[0] anyway, so the tools stay first. Gap: finding 1.

## Findings

1. ask.py forge_modules, the imports in the middle of the function: there is no try/finally. worklist.py runs `sys.path.insert(0, HERE)` and then `import journal`. If that import fails, the ImportError leaves the function. load_registries turns it into the stop, but forge/tools stays at sys.path[0] for the rest of the process (a Python prompt, a test run). Smallest fix: `try: import words; import worklist` / `finally: sys.path[:] = ...`. No row needed (internal; the CLI exits 2). Fix before merge, not blocking.
2. recall.py show (the `tail =` line): `("word", "decision", "worklist")` is written again, though ask.py:23 REGISTRY_KINDS holds it. Fix 3 removed this same literal in the same file. Smallest fix: `import ask` locally in show (as verdict_line does) and use `ask.REGISTRY_KINDS`. No row. Fix before merge, not blocking.
3. test_ask.py test_main_plain_question: `world()` builds no store, and `self.main` passes no `embed`. In main, `store = open_index(VECTORS) if plain else None` -> `store = None` survives (P3). Dropping `embed` from run's ask.ask call would survive too. Finding 5 of round 1 named both doors. Smallest fix: in that row call `self.vectors(pieces, {1: [1, 0], 2: [1, 0]})`, and let `Case.main` take `embed` and pass it to `recall.main(..., embed=EMBED)`. Then assert `meaning 1 hits (model M)` in the text. Fix before merge, not blocking.

## fixes:

1. ask.py forge_modules: wrap `import words` / `import worklist` in try/finally, with the sys.path restore in the finally. Not blocking.
2. recall.py show: replace the literal kind tuple with `ask.REGISTRY_KINDS` (a local `import ask`). Not blocking.
3. tests/test_ask.py: `Case.main(self, *argv, embed=None)` passes `embed` to recall.main. test_main_plain_question builds a store (`self.vectors`), calls main with `embed=EMBED` and asserts `meaning 1 hits (model M)` (the owner piece only, with `--who owner`). Not blocking.

class completeness: walked every printer of a piece or a record: render's live/replaced blocks (verdict in record_item), find_item (S2), the one-line lists (ids only, absent marked), show/grouped (S1), show_piece (first line), verdict_line. Also the twins registry_maps <-> verdict_line/the grouped lambda, forge_modules <-> load_registries/maps/ask's freshness check, and the neighbours of fix 2 in meaning_hits (the vectors query: now caught; the pieces query runs on the index, not the store).
DUPLICATION AND CONSISTENCY: finding 2. Grep `\bshow\(|grouped\(|"word", "decision", "worklist"|verdict_line\(|registry_maps\(` (-i) over the copy. Positive control: ask.py:23 is hit.
CODE QUALITY: no function over 60 lines or over 3 nesting levels was added. Finding 1.
VARIETY: an unknown loc gives ` | verdict: none` (--id) or the absent marker (the full answer). An unreadable store gives words only with its reason. Nothing blocks or gets a silent default.
One road: no language, project or case branch. Ratchets: none (outside the repo). CRLF kept: ask.py 347/347, recall.py 293/293, test_ask.py 373/373, README.md 82/82.

## Trail

Read: the round-1 verdict, spec revision 4 and its edges, the r1->r2 diff, the whole of r2 recall.py and ask.py, test_ask.py (helpers and A19), forge/tools/worklist.py (the imports and its insert).
Copy: scratchpad/t-9186-rr1 = reviewed/t-9186-r2 plus tools/archive.py. The copy is not a git tree, so there is no porcelain status. Hashes before and after the probes: ask.py 9ff7de6e..., recall.py 2b488dc0... (equal).
Control: `discover -p "test_*.py"` -> `Ran 54 tests in 6.364s / OK`; `-p test_ask.py` -> `Ran 24 tests in 4.320s / OK`.
Probes via scratchpad/t-9186-crit1-tools/mutate.py (`--root` copy, byte-copy restore, sha256 compare), narrow file test_ask.py. That is 4 runs: the dispatch asked for 4, above the role cap of 3.
- P1 recall.show: tail dropped -> killed (test_s1_pointers_carry_verdicts_and_modes_exclude).
- P2 ask.render: `verdicts = {}` -> killed (test_s2_cut_record_keeps_its_verdict_on_the_find).
- P3 recall.main: `store = None` -> survived (test_main_plain_question has no store): finding 3.
- P4 ask.traverse: hubs sorted by `-h[2]` -> killed (test_a21_tails).
