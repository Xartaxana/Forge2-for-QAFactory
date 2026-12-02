ask.py: fit_with_fixes -- D2-D5 are done sentence by sentence and every failure path gives the whole answer or nothing, but forge_modules' docstring claims an appended sys.path while worklist.py inserts forge/tools at sys.path[0] on import.
recall.py: fit_with_fixes -- the one command, the removed --sem and the --id/--piece first lines are right; meaning_hits leaves the post-embed numpy steps outside its try (a traceback where D2 asks for words only) and run repeats ask.REGISTRY_KINDS as a literal.
test_ask.py: fit_with_fixes -- 21 rows, 3 of 3 probes killed, AT/BEYOND pairs present; A20's edge-14 part is entered by a find (the claim "nothing else matches" is false), the plain-question path of recall.main has no row, and A21 cannot tell T7's order by finds from order by pieces.
test_index.py: fit -- the five moved rows keep what they proved, through recall.meaning_hits, and t7 now separates `no vector store` from `no finished vector set`.

Review of t-9186 round 1 (reviewed/t-9186-r1) against forge/specs/20261202-memory-ask-spec.md revision 3. Base: nobase (the code is outside git; before = t-9178-r2 overlaid by t-9180).

## Findings

1. ask.py `forge_modules` (lines 30-38): the docstring says forge/tools is "appended (not inserted)". But `import worklist` runs `sys.path.insert(0, HERE)` (forge/tools/worklist.py, module level), so after the first call forge/tools is sys.path[0]. Today the names do not overlap (forge/tools: journal, words, worklist, refs, trim, ...; archive tools: archive, ask, build_index, common, embed_index, recall), so nothing breaks now. But `import embed_index` in meaning_hits runs after load_registries, and from then on it resolves forge/tools first: a forge module named like an archive module would shadow it. Smallest fix: in forge_modules, remember `sys.path` before the two imports, restore it after them and then append `path` once; or fix the docstring and the spec sentence (see S3). Row: in A3 or a new junction row, assert that after `ask.forge_modules()` the tools folder comes before forge/tools in sys.path. Fix before merge, not a blocker.
2. recall.py `meaning_hits` (lines 143-153): the try covers only building and calling `embed`. The normalisation, `np.frombuffer(...).reshape` and `mat @ q` come after it. If embed returns a vector of another length than the stored ones, or the blobs differ in length, you get a ValueError traceback and no answer, where D2/edge 1 asks for words only with a reason. With the default embed (the store's own model) this is unlikely, and you never get a half answer. Smallest fix: move lines 149-153 inside the try, so the reason reads `embedding failed: ValueError`. Row: A19, an embed that returns `[[1.0, 0.0, 0.0]]` -> `ENTRY BY WORDS ONLY: embedding failed: ValueError`. Fix before merge, not a blocker.
3. recall.py `run.first` (line 248) writes `("word", "decision", "worklist")` again, though `ask.REGISTRY_KINDS` (ask.py:23) already holds it and `ask` is imported in the same function. Fix: use `ask.REGISTRY_KINDS`. No row (internal). Fix before merge.
4. test_ask.py A20 (`test_a20_pointers`, lines 301-304): the comment says "nothing else matches". It does: `recall.word_hits` of "what replaced W-1" over this fixture returns piece 2, the registry piece of W-1 (MATCH `"what"* OR "replac"* OR "w-1"`, rows [2]; trail run). So W-1 is reached by T1, not T0, and this part proves nothing about edge 14. Today edge 14 is held only by A12, where W-1 is reached through the question alone. Fix: give the registry piece a text without the id (e.g. "first words", loc W-1 kept, so `--piece 2` still works). Fix before merge.
5. test_ask.py has no row for `recall.main` with a plain question. Only test_index's no-index stop runs it. Untested: `plain` and opening VECTORS read-only (main), passing `args.budget`, `args.new`, `embed` and the WHERE built by run with both `--kind` and `--who` into `ask.ask`, `print(text)` and the exit code. A mutant like `args.budget` -> `6000` in run would survive. The `--sem` rows covered this opening of the store before, so the move lost this door. Fix: one row `self.main("colour", "--who", "owner", "--kind", "chat", "--budget", "N")`: it asserts exit 0, `entry narrowed: who=owner kind=chat` and a `cut:` line with `budget N`, and one call with no registries gives exit 2. Fix before merge.
6. test_ask.py A21 (lines 316-324): Y1 and Z1 are each named by 2 finds and 2 index pieces, so ordering hubs by `h[2]` instead of `h[1]` would pass (traced, not probed: the probe cap was reached). Fix: one more piece naming Z1 that no find holds (Z1: 2 finds, 3 pieces) and a hub named by 1 find and many pieces. The expected order then follows T7's rule only. Fix before merge.
7. README.md, search section: it says the `cut:` line counts what did not fit into `--budget`. By revision 3 it also counts the items beyond the caps of 8, 5 and 5. It also calls `not followed` "too general ids", while files are listed there too. Fix: two short phrases. Fix before merge.
8. The hand-back says recall.py "was LF and stays LF". Both reviewed/t-9178-r2/recall.py (240 of 240 lines) and t-9186-r1/recall.py (278 of 278 lines) end in CRLF. Line endings are kept; only the report claim is wrong. No fix to code.

## Answers to the dispatch

Q1 (W-289), path by path. In main: no index gives `no index` and exit 2. `--stats` prints stats. `--piece N` (N truthy) gets its first line before anything prints; a RegistryError raised inside `first` reaches run's except, which prints the stop text and exits 2. A missing piece gives `no such piece` and exit 1. `--piece 0` is falsy and falls through to the full process or to help. `--id X` prints its verdict line first; a RegistryError means nothing else is printed. A plain question goes to ask.ask. No question gives help and exit 2. In ask.ask: no registries returns the stop text and 2. No word and no meaning returns 2. Every other path calls render once, and recall prints only after ask returns. So an exception inside traverse or render, or after embed (finding 2), gives a traceback on stderr and an empty stdout: no half answer. I found no path that returns finds without the traversal and the verdict. There are two paths where a record is shown without its own verdict, both as the spec reads: S1 and S2.

Q2 (D2-D5): checked sentence by sentence. Keys (title, text) and ranks over keys are `ranks`. The words term is added first, ties go by the chosen piece id, the piece is the greatest date then the lower id, and copies are distinct ids minus one: `fuse`. T0 uses ID_RE, which has non-capturing groups, so findall returns whole ids. T1 is a set per find plus its own loc. T2 is `count(DISTINCT piece) ... target = ? AND ttype = ?`, and a known record is never tested as a hub. T3 is chain plus max score. T4 is the per-kind count and the newest by date DESC, id DESC. T5-T7 sort by (-score, id) and (-finds, id). The chain uses words.superseded, so a string-only `supersedes` and the later replacer come from words.py itself, and A3 compares against resolve_id. Section caps are `int(B*share)`, and `fit` keeps an item while used+len+1 <= cap. The `cut:` counts follow revision 3. Text cuts are 300, 110 and 200 with ` ...`. The header lines appear in D5's order under D5's conditions. No sentence lacks its code.

Q3: edges 1-14 are decided as written. Edge 14 is proven by A12, not A20 (finding 4). The AT/BEYOND pairs: A8 (HUB, HUB+1), A10 (cap, cap-1), A18 (300/301, 110/111, 200/201, list 26/25). Probes: see the trail.

Q4: no name of the archive tools exists in forge/tools today. The sys.path order is finding 1. sys.path does not grow per call: the append is guarded, and worklist's insert runs once at its first import. The tests' registries are JSON files of schema words/2 and worklist/1 in a temp folder, read through the real `words.read_registry` and `worklist.read_store`. Their code is imported from build_index.NEW/forge/tools, the main checkout, and only the data comes from the temp folder. A7's "not JSON" case reaches read_registry's own syntax error.

Q5: t1, t2, t4, t7 and test_prefixes keep their facts. The lost door is main's store opening for a question (finding 5).

Q6: the full answer's blocks and `--piece` apply the rule. The records listed by `--id` through grouped/show, and a registry find whose record was cut by the budget, do not (S1, S2). The README says WHEN (W-290) and claims nothing beyond the code except finding 7.

Q7: ask.py and the new recall code open no file for writing. The index and store are opened `mode=ro`. The forge readers only read and write nothing at import. Text goes to stdout only. Tracebacks carry exception text, not archive text.

## Spec findings (the Architect's decision)

- S1. D1 against edge 12. `--id X` prints "today's output": the pieces that name X include registry pieces of other records (e.g. W-2's piece under `--id W-1`), and their text is shown with no verdict. Edge 12's invariant says "a record is never shown without its verdict". Also, `--id`, `--piece` or `--stats` given together with a question drop the question silently. That is a value the spec left silent. Proposal: `show` appends ` | verdict: <v>` for registry-kind rows, and the parser refuses a question combined with `--id`/`--piece`/`--stats` (exit 2).
- S2. D5's drop rule ("a find is dropped when ... PRINTED above") leaves the registry piece of a record that the section cap cut under `where it was found`, with its text and no verdict. Only `cut: replaced N` marks it. The verdict is already computed (`traverse` builds a block for every reached record). Proposal: `find_item` appends ` | verdict: <v>` to a registry-kind find whose loc is a known record. A row: a budget that cuts one replaced record while its piece is a find.
- S3. D4's sentence "appends ... to sys.path" holds for ask's own line, but importing worklist puts forge/tools first anyway (finding 1). The premise should name it.

## fixes:

1. ask.py `forge_modules` (lines 30-38): restore the sys.path order after importing words/worklist (snapshot, import, restore, append once), or correct the docstring; add an order assert to A3. Not blocking.
2. recall.py `meaning_hits` (lines 149-153): move the normalisation, frombuffer/reshape and the product inside the existing try; add A19's case of a 3-length vector -> `embedding failed: ValueError`. Not blocking.
3. recall.py line 248: use `ask.REGISTRY_KINDS`. Not blocking.
4. test_ask.py A20: the registry piece text must not contain `W-1`; assert W-1 and W-2 printed. Not blocking.
5. test_ask.py: a new row through `recall.main` with a question, `--who`, `--kind` and `--budget` (exit 0, narrowed line, budget in `cut:`), plus the same with `--new` pointing at an empty folder (exit 2, no `==`). Not blocking.
6. test_ask.py A21: make the finds count and the pieces count of the hubs order differently. Not blocking.
7. README.md search section: `cut:` also counts the items over the caps of 8/5/5; `not followed` lists ids and files. Not blocking.
8. S1 and S2, only if the Architect accepts them.

class completeness: walked every printer of a piece or a record (render's five blocks, find_item, record_item, show, grouped, show_piece, verdict_line), every exit of main/run/ask, the twins load_registries <-> verdict_line/traverse and fuse <-> render, and the neighbours of finding 2 in the same function (missing vectors table: also a traceback, same fix scope).
DUPLICATION AND CONSISTENCY: finding 3. Grep `"word", "decision", "worklist"|def (collapse|cut_text|chain|verdict)|.join(x.split())` over the reviewed tree, case-insensitive; positive control: ask.py:23 is hit. Builder's `similar:` checked: verdict/chain reuse words.by_id/superseded, so no second resolver.
CODE QUALITY: none over 60 lines or 3 nesting levels (traverse 165-210, render 264-299, ask 309-339). Findings 1 and 3.
VARIETY: an unknown value never blocks a stage. An unknown id goes to other ids; an unknown state reads `open work (<state>)`; an unknown kind sorts last.
One road: no language, project or case branch in the diff.
ratchets: none touched (outside the repo).

## Trail

Read: the spec (r3), the report, W-289 and W-290 (`words.py show`), ask.py, recall.py, test_ask.py, test_index.py 270-489, the README diff, forge/tools words.py `read_registry`..`resolve_id`, the worklist.py imports and `read_store`, the journal.py imports; build_index ID_RE, NEW and ORDER. Diffs against t-9180 (test_index, embed_index: one sentence, README) and against t-9178-r2 (recall).
Run, a copy in scratchpad/t-9186-crit1 with tools/archive.py added: `venv python -B -m unittest discover -s <copy>/tests -p "test_*.py"` -> `Ran 51 tests in 5.804s / OK` (51 = 21 + 30; the builder's 74 includes test_archive's 23). Control `-p test_ask.py` -> `Ran 21 tests / OK`. The copy is not a git tree, so there is no porcelain status; ask.py sha256 starts e4a15e3d, the same as the reviewed copy before and after the probes.
Probe runner: scratchpad/t-9186-crit1-tools/mutate.py (`--root` copy, byte-copy restore, sha256 compare).
- P1 `fit`: `> cap` -> `>= cap`: killed (A10).
- P2 T3: chain slice `[1:]` -> `[1:1]`: killed (A2, A11, A20; StopIteration in `block`, not an import error).
- P3 edge 5: known record hub-tested: killed (A8, A21).
Witness: `word_hits(con, "what replaced W-1")` over A20's fixture -> `"what"* OR "replac"* OR "w-1"`, rows [2]. Odd tokens `___`, `_-_ 1`, `x_-` -> no MATCH error.
CRLF count: ask.py 339/339, recall.py 278/278, test_ask.py 328/328, test_index.py 488/488, README.md 82/82.
