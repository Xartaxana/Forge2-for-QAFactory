# t-9186: memory search as one unbroken command -- hand-backs

Spec: forge/specs/20261202-memory-ask-spec.md (revision 2 after the plan review t-9181; revision 3 adds the builder's
settled readings, section "Readings settled at the build"). The code lives outside git, in
`C:/QAFactory/memory-archive/tools`; this file is the task's carrier in the repository. Written by the Architect
(session a9e39d3d): each builder hand-back verbatim.

## Hand-back, round 1 (builder, verbatim)

report path: none, owns file is saved by you from this message. t-9186 DONE as the spec reads; 2 spec ambiguities settled and listed below.

dispatch check: (1) claims about code/tools: holds (words.read_registry/by_id/superseded, worklist.read_store, recall.open_index and the test_index `--sem` rows found by search). (2) fit. (3) none. (4) none (a trial tool outside the repository).

D1-D6, all under C:/QAFactory/memory-archive/tools:
- D1 recall.py::make_parser, main, run, verdict_line, show_piece. `--sem` removed. `--budget` (budget_arg, an int >= 1, else parser exit 2) and `--new` added. `--id` and `--piece` get the first line.
- D2 ask.py::ranks, fuse (keys, 1/(60+rank), copies, newest piece) and ask (header, entry-unavailable reasons, MEANING COVERS, narrowed line).
- D3 ask.py::traverse (T0-T7, whole lists) and record_block.
- D4 ask.py::load_registries, maps, chain, verdict, forge_modules, RegistryError. Freshness line in ask.
- D5 ask.py::render, fit, one_line, record_item, find_item.
- D6 recall.py::word_hits, meaning_hits (they return, nothing printed). The embed_index.py docstring sentence reworded. README.md has a new Russian section on search.

DoD output tail (venv python, discover):
Ran 74 tests in 16.217s
OK
test_ask.py has 21 rows (A1-A21), 328 lines against ask.py's 339 code lines. All A-rows written, none dropped for budget.

Red-before: on a copy in scratchpad/t-9186-1, `verdict` patched to return `live` at once. A2 (`test_a2_replaced_record_and_its_replacement`) then failed with StopIteration, because the `replaced or closed` block is missing. The real file was not touched.

Old test_index.py row -> new form. Every row below now calls `recall.meaning_hits` through the helper `Vectors.sem`; the `--sem` flag is gone.
- t1 (`vectors 4 of 4 pieces`) -> `(len(rows), name, missing) == (4, "A", 0)`.
- t2 (`no vector ...: 0`) -> `missing == 0`.
- t4 (`1, no finished vector set`) -> `(None, "no finished vector set")`.
- t7 (no store file) -> `(None, "no vector store")`. The reason is now told apart from `no finished vector set`, and no file is created.
- test_prefixes -> same seen-texts check, plus the model name is "P".
- Unchanged: test_unknown_kind_refused, test_missing_index_leaves_no_file (the `recall.main(["слово"])` call still gives `no index`).

Spec ambiguities settled:
1. D6 says `grouped` is removed, but D1 keeps today's `--id` output, and that output is printed by `grouped` and `show`. I kept both for `--id`. Please confirm.
2. In the `cut:` line, `other ids`, `files` and `hubs` count everything not printed. That includes items beyond the caps of 8, 5 and 5, not only items lost to the budget.

Smaller choices:
- A cycle verdict reads `replaced by <ids after the record>; supersedes cycle at <id>`.
- An empty date prints `no date`.
- A list section heading (other ids, files, not followed) is printed only when the list has items.
- A section whose line fits no item prints its heading and no line.
- A work-list state other than done or dropped reads `open work (<state>)`.
- I also changed README's old line "Поиска: он ещё не решён (L-13)" to point at the new section. D6 did not name this line.

Line endings: recall.py was LF on disk from the start and stays LF. The new files ask.py and test_ask.py are CRLF. test_index.py, embed_index.py and README.md kept their CRLF.

Needed beyond `given`: build_index.py (ID_RE, ORDER, NEW, create_tables, finish_tables), embed_index.py (vector_key, fastembed_function) and journal.py's import line. No outside edits are needed.

similar: Grep `def (verdict|chain|resolve_id|superseded)` and `class RegistryError` in memory-archive/tools and forge/tools -> forge words.py::resolve_id and superseded. each: differs: the forge function reads the file at each call and gives no chain text. ask.verdict reuses words.by_id and superseded and adds the chain text, and A3 checks that it agrees with words.resolve_id. The same grep also matched the old copies under memory-archive/reviewed/t-9168 and t-9172-r1 (untouched, read-only archives). I made no positive control of the same shape.

friction: none (the one grep over the whole memory-archive tree timed out because it scanned the archive; narrowed afterwards).

snag: a Bash heredoc python script turned an escaped backslash-n into a real newline in recall.py (a syntax error). Fixed with Edit -> a lost run -> use Edit for backslash text, as the rule says.

carry: skipped (no card, as the dispatch says).

Left running: none.

## Critic verdict, round 1

forge/specs/reviews/t-9186-memory-ask.md: ask.py, recall.py, test_ask.py `fit_with_fixes`, test_index.py `fit`, no blocker; no path found that returns finds without the traversal and the verdict. Fixes 1-7 to the builder; the spec findings S1-S3 accepted by the Architect and written into the spec as revision 4.

## Hand-back, fix round 1 (fresh builder, verbatim)

t-9186 fix round 1: all items done, DoD OK. I edited only the four files you listed under C:/QAFactory/memory-archive (tools/ask.py, tools/recall.py, tools/tests/test_ask.py, README.md). No git command, and no run on real paths.

dispatch check: clean

Per item:
- fix 1: fixed: ask.py::forge_modules. It remembers sys.path, imports, restores that order and appends forge/tools once. The docstring is corrected. The A3 assert is added: TOOLS index < forge/tools index in sys.path.
- fix 2: fixed: recall.py::meaning_hits. The normalisation, frombuffer/reshape and the product are inside the try. A missing `vectors` table gives the new reason `vector store unreadable: OperationalError`. A19 has both rows: the 3-length vector gives `embedding failed: ValueError`, and the meta-only store gives the OperationalError line.
- fix 3: fixed: recall.py::run, `first` now uses `ask.REGISTRY_KINDS`.
- fix 4: fixed: test_ask.py::test_a20_pointers. The registry piece text is "first words", so only T0 reaches W-1. The comment is corrected.
- fix 5: fixed: test_ask.py, new `test_main_plain_question`. It runs `--who owner --kind chat --budget 700`, with exit 0, the narrowed line and `budget 700` in `cut:`. A20 gained a plain question with `--new` at an empty folder, giving exit 2 and no `==`.
- fix 6: fixed: test_ask.py::test_a21_tails. Y1 has 2 finds and 2 pieces, Z1 2 finds and 3 pieces, A1 1 find and 4 pieces. The expected order is `Y1, Z1, A1`.
- fix 7: fixed: README.md, the two phrases. `cut:` now also counts the items beyond the caps of 8, 5 and 5, and `not followed` is described as ids and files.
- S1: fixed: recall.py::show, grouped, run and main.
  - show appends ` | verdict: <v>` or ` | verdict: none` to registry-kind rows.
  - Registries are loaded once per `--id`. I added `registry_maps`, and `verdict_line` now takes the maps.
  - main refuses a question with `--id`, `--piece` or `--stats`, and any two of the three (exit 2). `--piece 0` is now a piece number and answers `no such piece`.
  - Rows in `test_s1_pointers_carry_verdicts_and_modes_exclude`.
- S2: fixed: ask.py::find_item and render. render passes `verdicts` built from the printed records. Row: `test_s2_cut_record_keeps_its_verdict_on_the_find`.

Red-before for S2, on a copy in scratchpad/t-9186-fix1. There I replaced the verdict condition in `find_item` with `False`:
```
FAIL: test_s2_cut_record_keeps_its_verdict_on_the_find
AssertionError: False is not true
Ran 24 tests ... FAILED (failures=1)
```
The real file was not touched.

DoD, run once after the last edit:
`C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p "test_*.py"`
```
Ran 77 tests in 10.690s
OK
```
That is 74 before plus 3 new rows.

Beyond `given`: nothing needed, but I read forge2-repo's spec section "revision 4".

Findings:
- The Edit tool converted recall.py from CRLF to LF. I restored CRLF by byte copy; it is now 293 of 293 lines. ask.py, test_ask.py and README.md kept their CRLF.
- The reason text `vector store unreadable: <ExcName>` is new and not in the spec. I chose it so the missing-table case does not read as "embedding failed". Please confirm or rename.

similar: the other printers of a record are `ask.render` (record blocks, already carry the verdict), `ask.record_item` (same), `ask.find_item` (now carries it, S2), `recall.show` (now carries it, S1), `recall.grouped` (passes it through), `recall.show_piece` (first line is the verdict or the PART line, unchanged) and `recall.verdict_line` (one id, a verdict by definition). Control search: `grep "def show|def grouped|def find_item|def record_item|def verdict_line"` found all of them.

friction: the Edit tool silently dropped CRLF in recall.py, one extra call. The bash `grep -c $'\r'` showed 0 for every file, so I used a python byte count instead.

carry: skipped -- no card.

## Critic verdict, round 2

forge/specs/reviews/t-9186-memory-ask-r2.md: all three files `fit_with_fixes`, nothing blocking; fixes 1, 3, 4, 6, 7 and S1-S3 done, fix 5 partly (probe P3 survived); three small fixes. Second reject at the builder tier (converging, void: nobase), so fix round 2 went to a builder one tier up.

## Hand-back, fix round 2 (builder one tier up, verbatim)

t-9186 fix round 2, builder hand-back. You append this to forge/specs/reports/20261202-memory-ask-report.md; I did not write that file.

All three fixes are done as the verdict words them, and the DoD run ends OK.

- fixed: tools/ask.py::forge_modules. The two imports now sit inside try/finally, and sys.path is restored in the finally. The new test is in test_a3_chains_and_the_forge_reader: a patched `__import__` makes the worklist import insert a path at 0 and then raise ImportError. After the failed call, sys.path equals sys.path before it.
- fixed: tools/recall.py::show. It does a local `import ask` and uses `ask.REGISTRY_KINDS`.
- fixed: tools/tests/test_ask.py::Case.main and test_main_plain_question. `main` takes `embed=None` and passes it to `recall.main`. The row builds a store with `self.vectors` and asserts `meaning 1 hits (model M)`.
  - Deviation: the store gets one row, `{1: [1, 0]}`, not the verdict's `{1:..., 2:...}`. Both pieces have the same title and text, so they share one vector key. A second insert would break the store's primary key. The row filters with `--who owner`, so only the owner piece counts and the assert still holds.

Red runs on copies in scratchpad/t-9186-b2/copy1..3 (script: scratchpad/t-9186-b2/mutate.py). The real files were never mutated.
- Mutant 1, `store = None` in main (the critic's P3): `AssertionError: 'meaning 1 hits (model M)' not found in '...ENTRY BY WORDS ONLY: no vector store...'` then `FAILED (failures=1)`.
- Mutant 2, run passes `None` instead of `embed`: same assert, text `ENTRY BY WORDS ONLY: embedding failed: ValueError`, then `FAILED (failures=1)`. This run loaded the local fastembed model (11 s). No archive, index or store was touched.
- Mutant 3, no finally in forge_modules: test_a3 `FAILED (failures=1)` with a 930-character sys.path diff. This is fix 1's red-before row.

DoD: `C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p "test_*.py"` gave `Ran 77 tests in 16.501s` and `OK`. The critic counted 54 tests, so the folder seems to have gained test files since then (estimate, not verified).

CRLF line ends, before and after the edits: ask.py 347/347 -> 349/349, recall.py 293/293 -> 294/294, test_ask.py 373/373 -> 387/387. No bare LF in any of the three.

similar: Grep -i of the quoted kinds and `word, decision, worklist` over ask.py and recall.py. Positive control: ask.py's REGISTRY_KINDS definition is hit. No other literal of the three-kind tuple is left. These hits stay:
- ask.py record_block, lines 152, 153 and 156: one kind each, used as a record's kind label, not a check against the registry kinds.
- recall.py: the docstring of show, which is prose.

friction: none.
dispatch check: clean. Needed beyond given: none. Nothing left running.

## Critic verdict, round 3, and the accept

forge/specs/reviews/t-9186-memory-ask-r3.md: ask.py, recall.py and test_ask.py all `fit`, no fixes left; the one-row deviation of fix 3 judged sound; probes P3, P5 and P6 killed on the critic's copy. Accepted by the Architect (`basis: critic`): the live files equal reviewed/t-9186-r3 by `cmp`, and the witness run of the DoD command is stored in the `accept` line of the journal (`Ran 77 tests`, `OK`).

First trial on the real index, words only (no vector store yet), the owner's question about two sessions writing the journal in parallel: the answer's first lines said `ENTRY BY WORDS ONLY: no vector store`; the finds held the old factory's journal script with a lock (14.11.2026), but the rule in force (W-84) was not in the answer: it is written in English and the question in Russian. To be repeated after the vector run.
