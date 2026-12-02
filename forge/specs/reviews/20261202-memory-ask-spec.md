# Plan review t-9181: forge/specs/20261202-memory-ask-spec.md

plan: blocker -- the design is sound, but four holes block a builder: `--id`/`--piece` and three meaning failure paths give the caller a partial result with no first-line statement (W-289), the supersedes rule departs from words.py (list form, two replacers) and re-implements two registry readers the repo has, `ask()` cannot reach the index file it must date, and the ranking and budget numbers are open to two readings.

failure_class: spec. Probe: none -- plan gate, no code. Base ee6ebbe1 is origin/main: yes.

## Findings

F1 (blocks; Q1, D1 "Other calls that stay"). `--id W-264` is exactly the traversal-only call the Why section names as the defect. It prints pieces naming the id and no verdict, so an agent asking about a record stops at a half. `--piece N` on a registry piece prints the index copy of the record (state frozen at build time, e.g. a title `L-96 task open`) and no verdict. Replace the `--piece N, --id X, --stats` bullet with:
"- `--stats`: unchanged. `--id X` and `--piece N`: unchanged output after a new first line. For `--id X`, and for `--piece N` whose kind is word, decision or worklist (X = its `loc`), the line is `verdict: <D4 verdict of X>`, or `verdict: none -- X is not a record of the registries`. For any other piece the line is `PART OF THE PROCESS: one piece opened, no verdict`. Unreadable registries: D4's stop. Rows: A18."

F2 (blocks; Q1, D2 "Meaning unavailable"). There are three silent half-entries. (a) The store covers only part of the pieces (W-286: an embedding run takes a day; today `semantic` prints `pieces with no vector of this model`). The new header drops that line. (b) `embed` raises: `fastembed_function` imports fastembed lazily (embed_index.py `fastembed_function`), and a missing model cache or an unknown model name raises at call time. The spec names only three reasons, so the builder either crashes or swallows the error. (c) A store whose finished set matches no piece gives `meaning 0 hits` in lower case. Replace the bullet with:
"- Meaning unavailable: no store file, no finished set, numpy or embed_index not importable, or building or calling the embed function raises (reason `embedding failed: <exception class>`). The entry is words only and the header says so in capitals (D5). Meaning partial: when the finished set has vectors for fewer pieces than the index holds, the header line `MEANING COVERS <v> OF <total> PIECES` is printed (v counted as today's `missing` count is). Neither is a mode the caller picks."
In D5, after the ENTRY BY WORDS ONLY line, add `MEANING COVERS <v> OF <total> PIECES   (when)`, and widen that line's reasons with `| embedding failed: <class>`. In the `entry:` line, when meaning is unavailable, print `meaning unavailable` in place of `meaning <n> hits (model <name>)`.

F3 (blocks; Q2, D3 T3, D4). Against the real registries the spec's rule agrees with `words.resolve_id` on all 323 records (measured, trail). It departs in two places that the writer does not exclude. (a) The list form: `words.superseded` reads only string values, so a list-form record is live to words.py and replaced to ask.py. The writer refuses a list anyway (`common_problems`), so the list form is machinery for data that cannot exist. (b) Two records superseding one: words.py keeps the later record in file order, and the spec is silent. Besides, D4 re-implements two readers the repo has: `words.read_registry(root)` (it checks schema `words/2` and record objects) and `worklist.read_store(root)` (it checks schema `worklist/1` and required fields, and returns `(None, None)` for a missing file). Replace D4's "Registries" bullet and T3's parenthesis with:
"- Registries: `ask.load_registries(new_root)` puts `<new_root>/forge/tools` first on sys.path and calls `words.read_registry(new_root)` and `worklist.read_store(new_root)`. An error, or `(None, None)` from read_store: print `no registries at <path>: the verdict cannot be given <error>`, exit 2, nothing else printed. Records by id as `words.by_id` (a repeated id: the later record). The replacement of R1 is `words.superseded(records)[R1]` (string `supersedes` only; two replacers: the later in file order, as words.py). The chain walks that map."
In T3 delete "`supersedes` may be a string or a list of strings". In edge 4 and A3 replace "`supersedes` as a list" with "a non-string `supersedes` is ignored, as words.py does". The cycle guard stays as a cheap guard: the append-only writer makes a cycle impossible. A cycle record goes under `replaced or closed` with verdict `replaced by <chain>; supersedes cycle at <id>`.

F4 (blocks; Q6, D6). (a) `ask(con, store, question, ...)` gets a connection, but D5 needs the index FILE for `index built` and for the freshness mtime, and sqlite3 does not expose the path. (b) The import direction is unspecified. If recall imports ask at module level and ask imports recall, `from recall import word_hits` fails on a half-initialised module, and run as a script recall is `__main__`. (c) A8 "passes a small hub value", but `ask()` takes no hub. Replace the `ask(...)` item with:
"`ask(con, store, index_path, question, new_root, where, params, budget, embed=None)` -> (text, exit code); KW, KS, E, HUB are module constants of ask.py that tests patch. ask.py imports recall at module level and calls `recall.word_hits`/`recall.meaning_hits`; recall.py imports ask only inside `main`. Order in `main`: index (today's `no index` stop), then registries (D4), then entry."

F5 (blocks; Q4, D2). Ranking has two readings. (a) Does `KW` limit the SQL before or after folding? (b) Folding inside each list can elect different survivors: copies #5 and #9 in the words list, #9 and #12 in the meaning list give survivors #9 and #12, the same text twice in the fused list. That breaks edge 6. Replace the "Duplicates" bullet with:
"- Each list takes its best KW (KS) rows by SQL/cosine. Every row is mapped to its key (title, text). A key's rank in a list is the rank of its first row there, ranks counted over keys (1, 2, ...). Fusion runs over keys. A key's piece is, among its rows in either list, the one with the greatest `date` as a string (empty is oldest; ties: lower piece id). `+N copies`: N = the other distinct piece ids of that key seen in the two lists. `entry: words <n> hits` counts keys. Score: the words term is added first, then the meaning term."
Also: "T1: each find gives each id once (a set of its link targets plus its loc)." T3: "a record's score is the highest of its own T1 score and the scores of the records whose chain reaches it." Ties: "ids order by (prefix D, L, W, other), then the number; T4 newest: greatest date, ties higher piece id; T5/T6 ties by id/name ascending; T7 ties by id ascending." HUB: "named by more than HUB pieces = `count(DISTINCT piece) FROM links WHERE target=? AND ttype=?` > HUB".

F6 (blocks; Q4, D5 budget). The numbers are undefined: cap rounding, what a character is, whether the heading counts, and the `<all>` of finds, which depends on which records got printed. The one-line lists are cut at 0.03 B but missing from the `cut:` line, a silent cut against "Nothing is cut silently". Add to D5:
"- A character is one Python str code point. A section's cap is `int(B * share)`. An item's size is len of its lines joined by `\n` plus one `\n`; the heading is not counted. Sections render in D5's order. A find is dropped from `where it was found` when it is the registry piece of a record PRINTED above it. `<all>` of finds = E finds minus those. A one-line list keeps whole `<id> (<n> ...)` items joined by `, ` while the line stays within `int(B * 0.03)`. The `cut:` line is `cut: live <a>, replaced <b>, finds <c>, other ids <d>, files <e>, hubs <f> (budget ...)`. Text cuts: whitespace collapsed by `" ".join(text.split())`. Field: the first 300 characters, then ` ...` if longer. Title: the first 110, then ` ...`. Snippet: FTS `snippet(fts, 0, '[', ']', ' ... ', 40)` as today, else the first 200 characters, then ` ...`. `--budget` takes an int >= 1; anything else is refused by the parser (exit 2)."

F7 (fix before merge; Q3, D3). Silent edge: the question holds a record id ("what replaced W-264"). If the registry piece ranks below E, the record goes unseen. Add T0: "Every known record id written in the question (build_index.ID_RE) joins RECORDS with a score above every find's (1.0)." Add edge 14 and a row in A18.

F8 (fix before merge; D4, edge 9). An id in a `loc` absent from the registries is printed under the heading `no verdict in this version`, which tells the reader the id is out of scope when in fact it is absent. Edge 9: "-> listed under other ids with `(absent from the registry)`".

F9 (fix before merge; Q2, D4 text). Real data: `open` is on 32 of the 33 decisions, a done L- record carries `answer` (10 of 30), and a dropped one carries `reason` (4 of 4; worklist.py prints it). Replace the text bullet with: "a word -> `words`, `open`; a decision -> `text`, `open`; a work-list record -> `text`, then `answer` (done) or `reason` (dropped); each when present."

F10 (fix before merge; D5 exit codes, Tests note). `--only meaning` returns exit 1 today (test_index.py rows `self.sem()` expect `(1, "no finished vector set")`), and D5 lists only 0 and 2. Add: "`--only words|meaning` keep today's exit codes (0, 1, 2) and need no registries."

F11 (fix before merge; readers, non-goals). The premise "`README.md` describes its calls" is false: C:/QAFactory/memory-archive/README.md names no recall call (grep -i `recall|search|tools/`: 1 hit, the archive.py line). embed_index.py's docstring says "recall --sem trusts them", which turns false when `--sem` goes, yet non-goals freeze the file. Replace the readers' `recall.py` line ending with "`README.md` (C:/QAFactory/memory-archive) has no section on searching: a new one." Add to non-goals: "except the one docstring sentence of embed_index.py naming `recall --sem`, reworded to recall's meaning entry."

F12 (fix before merge; Q7, W-289 asked / W-290). W-289's asked item is "no description of WHEN and how to call the search". The README line covers how. Replace the README reader line with: "`README.md`: when to call (answers to the owner, new ideas, drafting specs -- W-290; a node's dispatch never depends on it), the one command, the answer's parts, the diagnostics line."

F13 (fix before merge; Q5, Tests). These have no row: AT-and-beyond rows for E, HUB AT (A8 is beyond only), the 300/110/200 cuts, the list cut; T4 counts and newest; T5/T6/T7; the `entry narrowed` and `index built` lines; D5 `nothing found`; numpy unavailable; edges 14 and F2. Add, as ONE parameterised table plus junction rows:
"A18 limits, one table: E+1 finds -> 30 shown; a target named by exactly HUB pieces is followed, HUB+1 is not; a field of 300 characters uncut, 301 cut with ` ...` (title 110/111, snippet 200/201); a list of exactly `int(B*0.03)` characters whole, one more cuts one item and counts it.
A19 partial entry: embed raises -> `embedding failed: RuntimeError`; vectors for 2 of 3 pieces -> `MEANING COVERS 2 OF 3 PIECES`; numpy import patched to fail -> `numpy or embed_index not importable`.
A20 pointers: `--id W-1` (replaced) first line `verdict: replaced by W-2`; `--piece` of a chat piece -> the PART line; the question `what replaced W-1` with no other hit -> W-1 and W-2 printed.
A21 header and tails: `entry narrowed: who=owner`, `index built` from the patched mtime, `nothing found by words or by meaning` with a zero `cut:` line; T4 `named in: chat 2` and the newest pointer."
Replace A3 per F3, and add to A9 "copies split across both lists fold into one find".

## Seam and class notes

Entry, traversal and verdict are walked: F2 covers entry, F5/F7 traversal, F1/F3/F9 verdict. Readers: embed_index.py and compare_models.py use only `open_index` (unchanged, verified). `test_index.py` stays testable: the `self.sem()` helper moves to `--only meaning`, and test_prefixes moves with it. As an alternative to `--only` the meaning rows could call `recall.meaning_hits` directly, which would drop every agent-reachable partial mode; that is the Lead's decision. VARIETY: every unknown value (unknown model, unreadable store, absent id) reaches a stated header line after F2/F8, with no silent default.

One road: the verdict reaches the shared registries only through words.py/worklist.py after F3.

Duplication: `load_registries` duplicated `words.read_registry`/`worklist.read_store` (F3). Tokenizer: `fts_query` is reused, correct. Path resolver: `build_index.NEW`, reused.

## Spot-checks

- owner-words.yaml: top keys `schema, records`; 323 records (290 word, 33 decision); `supersedes` on 83, all str, none multi-replaced, none dangling; longest chain 2; no withdrawn/status field (text grep: one `withdrawn` hit, inside D-2's text about F192, not D-2's standing; `words.py resolve D-2` -> live). Spec facts confirmed.
- worklist.yaml: top keys `schema, records, reseals, seal`; states open 57, done 30, held 6, dropped 4, in_work 1 = worklist.py STATES; no supersedes field. Confirmed.
- The spec's index facts (hub counts, links) were not re-measured: the index is private (non-goal).

## fixes:
1. spec D1 Other calls -- F1, blocks
2. spec D2 Meaning unavailable + D5 header -- F2, blocks
3. spec D3 T3, D4 Registries, edge 4, A3 -- F3, blocks
4. spec D6 ask() item -- F4, blocks
5. spec D2 Duplicates/Fusion, D3 ties and HUB -- F5, blocks
6. spec D5 budget bullet -- F6, blocks
7. spec D3 T0, edge 14 -- F7
8. spec edge 9 -- F8
9. spec D4 text bullet -- F9
10. spec D5 exit codes -- F10
11. spec Readers, Non-goals -- F11
12. spec Readers README line -- F12
13. spec Tests A18-A21, A3, A9 -- F13

## Trail

- Read: the spec whole; recall.py whole; build_index.py `registry_pieces`, `link_targets`, ID_RE, fts tokenizer; embed_index.py imports, `fastembed_function`; test_index.py imports and rows that call `recall`; words.py docstring through `resolve_id`/`common_problems`; worklist.py `parse_store`/`read_store`; `words.py show` W-289, W-290, W-286, W-280.
- Registry shape by a python json count (counts above).
- Spec rule vs resolve_id over all 323 ids: `records 323 mismatch 0 replaced 83`. Controls on copies: list form -> `words.superseded sees W-289? False`; two replacers of W-1 -> `words picks W-9998` (the later).
- `import words` from forge/tools: `import ok 1.069`, `read_registry` -> `323 None`.
- Readers grep over memory-archive excluding reviewed/ and venv: build_index.py (comments), embed_index.py (import open_index, docstring --sem), measure/compare_models.py, test_index.py. README grep -i `recall|search|tools/` -> 1 (the control line `tools/archive.py`), no recall call.
- `git rev-parse` HEAD and origin/main -> ee6ebbe1 both.
