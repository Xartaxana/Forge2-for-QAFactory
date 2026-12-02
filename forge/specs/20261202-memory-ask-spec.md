# Memory search as one unbroken command (W-289, W-290; work-list L-97)

Drafted by the Architect (session a9e39d3d), 02.12.2026; revision 2 after the plan review
forge/specs/reviews/20261202-memory-ask-spec.md (t-9181, `blocker`, 13 fixes, all applied here; one decision of the
Architect on top: the partial searches leave the command line altogether, D1); revision 5 by the Lead after the first
trial on the real index (the section "Revision 5", edges 15-18, rows B1-B9). The code lives outside git, in
`C:/QAFactory/memory-archive/tools` (private text in the archive; the tool stays a trial, L-86).

## Why

The owner's word W-289, verbatim: "ты описывал 3хсупенчатый процесс, где вектора только вход. Надо что бы это был
неразрывный процесс из которого агент не сможет половину "забыть"". The three parts were named to her on 01.12.2026:
entry (by words and by meaning), traversal (from the found place along the links), verdict (the find is live, replaced or
dropped). Today `recall.py` gives them apart: words and meaning are two modes, the traversal is a third call (`--id`), the
verdict does not exist. An agent can find a piece by meaning and stop, never learning that the decision was replaced.

W-290: the command is a tool of the Lead and the Architect on this machine (answers to the owner, new ideas, drafting
specs). A node's dispatch never depends on it. Whether it helps, and what it costs in context, is measured later (L-98);
every number below marked `tunable` is a starting value for that measure.

## Facts measured (02.12.2026, the index rebuilt at 00:46 +01:00)

- `SELECT ttype, count(*), count(DISTINCT target) FROM links GROUP BY ttype` -> file 199058 links to 5791 targets; id 162630 links to 8297 targets.
- `SELECT kind, count(*) FROM pieces GROUP BY kind` -> chat 5521, chat-codex 1701, decision 33, forge2-doc 3457, old-other 1665, old-package 5375, old-piles 4645, old-specs 22391, word 287, worker 7448, worklist 96 (52619 pieces).
- A registry piece: kind `word`, `decision` or `worklist`, `loc` = the record id (`L-96`), `source` = `forge2-repo/forge/worklist.yaml`.
- Targets named in more than 200 pieces: 336 (`B1` 2937, `testing.md` 2562, `AR-13` 2257): hubs, useless to follow.
- Links per linked piece: 9.0 on average, 181 at most.
- `forge/owner-words.yaml`: schema `words/2`; 323 records (290 `word`, 33 `decision`); `supersedes` on 83, always a string (the writer refuses any other form), none replaced twice, longest chain 2. `forge/tools/words.py`: `read_registry(root)` -> (records, error); `by_id(records)`; `superseded(records)` -> map replaced id -> replacing id. The rule of this spec against `words.resolve_id` over all 323 ids: 0 mismatches (plan review trail).
- `forge/worklist.yaml`: schema `worklist/1`; `state`: open 57, done 30, held 6, dropped 4, in_work 1; fields `text`, `answer` (10 of the 30 done), `reason` (4 of the 4 dropped). `forge/tools/worklist.py`: `read_store(root)` -> (data, error), `(None, None)` when the file is absent.
- `fts` columns: `text`, `title`; `recall.fts_query` builds the MATCH string.
- `C:/QAFactory/memory-archive/README.md` has no section on searching; `embed_index.py`'s docstring names `recall --sem`.

## Design

### D1. One command

`recall.py "<question>" [--budget N] [--who W] [--kind K] [--new ROOT]` runs the WHOLE process -- entry, traversal,
verdict -- and prints one answer (D5). It is the only search the command line has.

- The flag `--sem` is removed, and no flag gives a search by words only or by meaning only. The two entry searches
  exist as functions (`recall.word_hits`, `recall.meaning_hits`, D6) for the tests and for a person at a Python prompt.
- `--stats`: unchanged.
- `--id X` and `--piece N`: today's output after a new FIRST line. For `--id X`, and for `--piece N` whose kind is
  word, decision or worklist (X = its `loc`), the line is `verdict: <D4 verdict of X>`, or
  `verdict: none -- X is not a record of the registries`. For any other piece the line is
  `PART OF THE PROCESS: one piece opened, no verdict`. Unreadable registries: D4's stop.

### D2. Entry

- Words: `fts_query(question)`, MATCH ordered by `bm25(fts)`, the best `KW = 50` (tunable) rows.
- Meaning: as `semantic` does today (finished vector set of the store, the question embedded with the model's query
  prefix, cosine), the best `KS = 50` (tunable) rows.
- `--who`, `--kind` narrow BOTH lists (the same WHERE as today) and nothing else; the header says so (D5).
- Keys. Every row of a list is mapped to its key `(title, text)`. A key's rank in a list is the rank of its first row
  there, ranks counted over keys (1, 2, ...). `entry: words <n> hits` and `meaning <n> hits` count keys.
- Fusion runs over keys: `score(key) = sum over the lists that hold it of 1 / (60 + rank)`, the words term added
  first, then the meaning term; sort by score descending, ties by the key's piece id ascending; keep the best
  `E = 30` (tunable): the FINDS.
- A key's piece is, among its rows in either list, the one with the greatest `date` as a string (empty is oldest;
  ties: the lower piece id). `+N copies`: N = the other distinct piece ids of that key seen in the two lists.
- Meaning unavailable: no store file, no finished set, numpy or embed_index not importable, or building or calling
  the embed function raises (reason `embedding failed: <exception class>`). The entry is words only and the header
  says so in capitals (D5). Meaning partial: when the finished set has vectors for fewer pieces than the index holds,
  the header line `MEANING COVERS <v> OF <total> PIECES` is printed (the missing ones counted as `semantic` counts
  `pieces with no vector of this model` today, over the whole index, before `--who`/`--kind`). Neither is a mode the
  caller picks.
- No searchable word in the question: with meaning available the entry is meaning only and the header says
  `words: no searchable word in the question`; with meaning unavailable too: print `no searchable word in the question
  and no meaning search: nothing to enter by`, exit 2.

### D3. Traversal

Registries are loaded first (D4); a KNOWN record is an id present in `owner-words.yaml` or `worklist.yaml`.

- T0 ids in the question. Every known record id written in the question (`build_index.ID_RE`) joins the RECORDS with
  score 1.0 (above every find's).
- T1 ids of the finds. Each find gives each id once: the set of the targets of its `id` links plus its own `loc` when
  its kind is `word`, `decision` or `worklist`. `score(id) = sum of the scores of the finds that give it`.
- T2 hubs. A target is named by `count(DISTINCT piece) FROM links WHERE target = ? AND ttype = ?` pieces. An id that
  is NOT a known record and is named by more than `HUB = 200` (tunable) pieces is not followed. The same rule for
  `file` targets.
- T3 chains. The replacement of R1 is `words.superseded(records)[R1]` (a string `supersedes` only, as words.py; two
  replacers: the later in file order, as words.py). For every known W-/D- record reached by T0 or T1: walk that map
  forward to the id nothing replaces. Every record on the way and the end join the RECORDS, even when no find names
  them. A record's score is the highest of its own T0/T1 score and the scores of the records whose chain reaches it.
  A repeated id stops the walk; that record goes under `replaced or closed` with the verdict
  `replaced by <chain>; supersedes cycle at <id>` (a cheap guard: the append-only writer makes a cycle impossible).
- T4 where a record is named. For every record that will be printed: the number of index pieces naming it, per kind
  (kinds in `build_index.ORDER`), and the newest piece's pointer (`source | loc`, `date`): the greatest date, ties
  the higher piece id.
- T5 other ids. Ids reached by T1 that are not known records and not hubs: the best 8 by score, ties by id ascending.
  An id whose form is W-, D- or L- but which is absent from the registries is printed with `(absent from the registry)`.
- T6 files. `file` targets of the finds, not hubs: the best 5 by score, ties by name ascending.
- T7 hubs seen: the hub ids and files the finds named, the best 5 by the number of finds naming them, ties by id
  ascending, each with its index-wide count.

RECORDS are ordered by score descending; ties by prefix (D, then L, then W), then by the number ascending.

### D4. Verdict

Computed at call time from the repository, never from the index (the index is a copy made at build time).

- Registries: `ask.load_registries(new_root)` appends `<build_index.NEW>/forge/tools` to `sys.path` (the forge's own
  readers; the archive tools have no module of those names) and calls `words.read_registry(new_root)` and
  `worklist.read_store(new_root)`; `new_root` is the argument `--new`, default `build_index.NEW`. An error from either,
  or `(None, None)` from `read_store`: print `no registries at <new_root>: the verdict cannot be given (<error>)`,
  exit 2, nothing else printed. The process is never returned without its verdict part. Records by id as
  `words.by_id` gives them (a repeated id: the later record); the work list's records by their `id` the same way.
- W-/D- record: `live` when `words.superseded` has no entry for it; otherwise `replaced by <id>` and, through a
  longer chain, `replaced by W-5 -> W-9` (the last id is the live end).
- L- record: `open work (<state>)` for open, in_work, held; `done`; `dropped`.
- A record's text is taken from the registry, not the index: a word -> `words`, `open`; a decision -> `text`,
  `open`; a work-list record -> `text`, then `answer` (done) or `reason` (dropped); each field when present.
- Freshness: when either registry file is newer (mtime) than the index file, the header says
  `registries changed after the index was built: run archive.py, build_index.py, embed_index.py`. Not a stop: the
  verdicts are current anyway, only the finds may lack the newest records.
- Ids of the old factory and task ids (FR-, FH-, t-, cards) get no verdict in this version: T5's line is headed
  `no verdict in this version`. Reading the carry ledgers is a follow-up (non-goals).

### D5. The answer

One text on stdout (UTF-8), in this fixed order. `<...>` are values; lines marked (when) appear only then.

```
question: <question>
entry: words <n> hits, meaning <n> hits (model <name>)
entry: words <n> hits, meaning unavailable                                                        (in place of the line above, when)
ENTRY BY WORDS ONLY: <no vector store | no finished vector set | numpy or embed_index not importable -- run with the archive venv | embedding failed: <class>>   (when)
MEANING COVERS <v> OF <total> PIECES                                                              (when)
words: no searchable word in the question                                                         (when)
entry narrowed: who=<W> kind=<K>                                                                  (when; only the given ones)
index built <YYYY-MM-DD HH:MM of the index file's mtime, local time>
registries changed after the index was built: run archive.py, build_index.py, embed_index.py     (when)

== live (<shown> of <all>)
<id> <kind> <date> | <verdict> | named in: <kind n>, <kind n> | newest: <source | loc> <date>
    <field>: <text>
    <next field>: <text>                                                                          (when)

== replaced or closed (<shown> of <all>)
<the same block; the verdict names the replacing chain>

== other ids named by the finds, no verdict in this version
<id> (<finds> finds), ...

== files named by the finds
<file> (<finds> finds), ...

== where it was found (<shown> of <all> finds, best first)
#<piece> <date> <who> <kind> <source | loc> [+N copies]
    [<title>]                                                                                     (when)
    <snippet>

== not followed, named too widely
<id> (<n> pieces), ...

cut: live <a>, replaced <b>, finds <c>, other ids <d>, files <e>, hubs <f> (budget <B> characters; --budget N for more)
```

- `<kind>` of a record: `word`, `decision`, or `worklist`; `<date>` is the record's `date` (a work-list record: the
  first 10 characters of `created`). `named in:` lists only kinds with a count above zero; a record named nowhere
  prints `named in: nothing` and no `newest:` part.
- `live` holds the records whose verdict is `live` or `open work (...)`; `replaced or closed` holds `replaced by`,
  `done`, `dropped`.
- Text cuts. Whitespace is collapsed by `" ".join(text.split())`. A field: the first 300 characters, then ` ...` when
  longer. A title: the first 110, then ` ...`. A snippet: the words list's FTS snippet
  (`snippet(fts, 0, '[', ']', ' ... ', 40)`, as today) when the find's piece is a row of the words list, else the
  first 200 characters of the text, then ` ...` when longer. An empty field prints its name and nothing after it.
- A find is dropped from `where it was found` when it is the registry piece of a record PRINTED above it. `<all>` of
  finds = the E finds minus those.
- Nothing found by either list and no id in the question: after the header print `nothing found by words or by
  meaning`, then the `cut:` line with zeros; exit 0.
- Budget `B` (default 6000, `--budget N`, tunable; an int >= 1, anything else is refused by the parser, exit 2). A
  character is one Python str code point. The header and the `cut:` line are always printed. A section's cap is
  `int(B * share)`: live 0.45, replaced 0.15, finds 0.30. An item's size is the length of its lines joined by `\n`
  plus one `\n`; headings are not counted. An item is printed only while the section's printed size plus the item
  stays within the cap (equal fits); the first item that does not fit ends its section. Each of the three one-line
  lists keeps whole `<id> (<n> ...)` items joined by `, ` while the line stays within `int(B * 0.03)` characters.
  Sections render in the order above. The `cut:` line counts the items not printed per section and per list, zeros
  shown. Nothing is cut silently.
- Exit codes of the full command: 0 an answer was printed; 2 no index, no registries, nothing to enter by, a bad
  argument.

### D6. Where the code goes

- New module `tools/ask.py`: functions that return values; only `recall.main` prints.
  `load_registries(new_root)` -> (words records, work-list records) or raises `RegistryError(message)`;
  `fuse(word_rows, meaning_rows, keep)` -> the finds with their scores, pieces and copy counts (D2);
  `chain(rid, replaced_by)` -> the ids from rid to the live end, and the cycle id or None;
  `verdict(rid, words_by_id, replaced_by, worklist_by_id)` -> text or None for an unknown id;
  `traverse(con, question, finds, registries)` -> records, other ids, files, hubs (D3);
  `render(...)` -> the answer text under the budget;
  `ask(con, store, index_path, question, new_root, where, params, budget, embed=None)` -> (text, exit code).
  `KW`, `KS`, `E`, `HUB` are module constants of ask.py that tests patch. Order inside `ask`: registries (D4), then
  entry, traversal, verdict, render.
- `recall.py`: the entry searches become functions that RETURN and print nothing:
  `word_hits(con, question, where, params, limit)` -> (rows, the MATCH string or None);
  `meaning_hits(con, store, question, where, params, limit, embed)` -> (rows with their cosine, the model name, the
  count of pieces with no vector) or (None, the reason text). `semantic`, `grouped` and the word-search printing of
  `run` are removed with their flags. `main`: the index (today's `no index` stop), then for a plain question
  `ask.ask(...)` with the store opened read-only as today; `--id` and `--piece` get their first line through
  `ask.load_registries` and `ask.verdict`. `recall.open_index` keeps its name and behaviour (embed_index.py and
  measure/compare_models.py import it).
- Imports: ask.py imports recall at module level; recall.py imports ask only inside `main`/`run` (recall runs as
  `__main__`). No module-level import of numpy or embed_index in recall.py or ask.py: the word entry must run on the
  system Python.
- `embed_index.py`: only the one docstring sentence naming `recall --sem` is reworded to "recall's meaning entry".
- `README.md` (C:/QAFactory/memory-archive, Russian): a new section on searching: WHEN to call (answers to the owner,
  new ideas, drafting specs -- W-290; a node's dispatch never depends on it), the one command, the parts of the
  answer and how to read a header line in capitals, `--id` / `--piece` for opening a pointer.

### Readings settled at the build (revision 3, t-9186 round 1, confirmed by the Architect)

- `recall.grouped` and `recall.show` stay: `--id` prints through them (D1 keeps its output). Only `semantic` and the
  word-search printing of `run` are removed.
- In the `cut:` line `other ids`, `files` and `hubs` count every item not printed: those beyond the caps of 8, 5 and 5
  as well as those lost to the budget.
- A cycle verdict reads `replaced by <ids after the record>; supersedes cycle at <id>`. An empty date prints `no date`.
- The heading of a one-line list (other ids, files, not followed) is printed only when the list has items; a list
  whose line fits no item prints its heading and no line.
- A work-list state other than done or dropped reads `open work (<state>)`.

### Decisions after the code review (revision 4, verdict forge/specs/reviews/t-9186-memory-ask.md, S1-S3)

- S1. Edge 12 holds for `--id` too: `recall.show` appends ` | verdict: <v>` to the pointer line of every row whose
  kind is word, decision or worklist and whose `loc` is a known record (`<v>` is D4's verdict; an id absent from the
  registries gets ` | verdict: none`). A question given together with `--id`, `--piece` or `--stats`, or two of these
  three together, is refused by the parser (exit 2): nothing is dropped silently. `--piece 0` is a piece number like
  any other (`is not None`), answered `no such piece`.
- S2. A find under `where it was found` whose kind is word, decision or worklist and whose `loc` is a known record
  (its record block was cut by the section cap) gets ` | verdict: <v>` at the end of its pointer line. Row: a budget
  that cuts one replaced record while its piece is a find.
- S3. D4's sentence about `sys.path`: importing `worklist` inserts forge/tools at `sys.path[0]` by itself. So
  `forge_modules` remembers `sys.path` before the two imports, restores that order after them and appends forge/tools
  once: the archive tools always come first.
- The reason `vector store unreadable: <exception class>` (fix round 1, confirmed): a store that cannot be read (for
  example no `vectors` table) makes meaning unavailable with this reason in the `ENTRY BY WORDS ONLY` line.

### Revision 5: the question in two phrasings (the Lead, 02.12.2026; L-97; journal `defect_found` on t-9186)

Why. The first trial on the real index (vectors of all 48,756 texts built 02.12.2026 13:40) with the owner's measure
question W-278 lost the rule in force. The forge's rules and records are English, her questions and the chats are
Russian: the words entry finds no English rule piece for a Russian question, and the fusion of D2 scores a key found
by one list at most 1/61, below any key found by both lists, so Russian chat pieces that repeat the question's words
push the rule out of the best E.

Facts measured (index rebuilt 02.12.2026 13:36, 52,986 pieces, store 49,121 texts, model google/embeddinggemma-300m).
Probes, read-only on the index and store, in `C:/QAFactory/memory-archive/tools/measure/`:
- `entry_rank_probe.py "<q>" ...`: the question `параллельная запись в журнал двух сессий` -> meaning rank of the
  piece `## Parallel writers` of forge/COORDINATOR.md 23, of the B14 card (spec part5) 5; words rank: not in the
  first 5000 for either. The same question in English -> meaning 2 and 5, words 6 and 11.
- `fuse_rank_probe.py "<q>" ...`: Russian question -> 10 keys in both lists; fused rank of Parallel writers 38 of 85
  (score 0.0123; E = 30, score at rank 30: 0.0130); kept finds by kind: chat 22 of 30. English -> fused rank 2.
- `two_phrasings_probe.py "<ru>" "<en>" ...`: four lists (words and meaning of each phrasing), RRF -> Parallel writers
  at 6 (pair 1: `параллельная запись в журнал двух сессий` / `two sessions write the journal in parallel`) and 2
  (pair 2: `как две сессии одновременно пишут в журнал и выдают номера задач` / `how two sessions write the journal at
  once and issue task ids`), the B14 card at 4 and 1; chat finds kept 10 and 6 of 30 (Russian only: 22 and 20;
  English only: 2 and 0). The probe re-implements the RRF (ties by insertion order, kinds by the lowest piece id, not
  by `ask.fuse`'s rules); ranks 6 and 2 against E = 30 leave the margin. Two pairs on one topic: L-98 measures the rest.

D7. Two phrasings (plan review forge/specs/reviews/20261202-memory-ask-spec-r5.md, t-9217, fixes 1-10 applied).
- `recall.py "<question>" [--en "<the same question in English>"] [--budget N] [--who W] [--kind K] [--new ROOT]`.
- Not English. A text "needs English" when it holds a character `ch` with `ch.isalpha()` whose
  `unicodedata.name(ch, '')` does not start with `LATIN` (Cyrillic, its Supplement, Greek, CJK and so on; accented
  Latin such as `café` does not).
- Refusals, in `recall.main` right after the S1 check and BEFORE the index is opened (so before `no index` and before
  the registries stop); each `print`s its one line on stdout and returns 2, no usage line (not `parser.error`):
  (a) the question needs English and `--en` is None -> `the question is not in English and the forge records are in
  English: give it in English too: --en "<the question in English>"`; (b) `--en` is not None and needs English, or
  `fts_query(en)` returns nothing (`--en ""` included) -> `--en must be the question in English, with words`.
  `--en` with no question, or together with `--id`, `--piece` or `--stats` -> refused by the parser, exit 2 (S1).
  A question that does not need English may come with or without `--en`; given, it is a second phrasing like any other.
- `ask.ask(con, store, index_path, question, new_root, where, params, budget, embed=None, en=None)`: the second
  phrasing is its last keyword; it checks nothing about language (the refusals live in `recall.main`).
- Entry. Per phrasing p (the question first, then `en`): `words_p` = word_hits(p, KW) and `meaning_p` = the meaning
  rows of p (KS). `--who`/`--kind` narrow all four lists.
- `ask.fuse(word_rows, meaning_rows, keep, en_rows=None)`: `en_rows` is None or the pair (words_en rows, meaning_en
  rows). Terms in the order words_q, meaning_q, words_en, meaning_en: `score(key) = sum over the lists that hold it of
  1 / (60 + rank in that list)`, ties by the piece id ascending, the best `keep`. A key's piece (greatest date, ties
  the lower id) and `+N copies` are taken over all the lists given. The snippet comes from words_q, else words_en,
  never from a meaning row (a meaning row's ninth field is its cosine); else D5's text start. Today's calls
  `fuse(w, m, keep)` stay valid and give D2's numbers.
- `recall.meaning_hits` takes `question` as a str (as now, every current caller unchanged) or a tuple of str: for a
  tuple it reads the vectors once, builds the embed function once, embeds all phrasings in ONE call (each with the
  model's query prefix), and returns `(list of row lists, one per phrasing in order, model name, missing count)`. The
  reasons of D2 are unchanged and cover all phrasings. An embed result whose count differs from the number of
  phrasings -> `(None, 'embedding failed: ValueError')`. A tuple call with no piece vector under the filter returns one
  empty list per phrasing. No phrasing ever has meaning while another lacks it.
- Header (D5): right after `question: <q>` the line `question in English: <en>` (when given; collapsed as `question:`
  is). `entry: words <n> hits, meaning <n> hits` counts the distinct keys over all words lists and over all meaning
  lists. When `en` is given and words_en holds no row: the line `--EN FOUND NO WORDS IN THE INDEX: check that it is
  the question in English` (after the entry lines; uncounted like every header line).
- With `--en`, D2's no-word rule cannot fire (`--en` always has a word); a question with no searchable word beside
  `--en` prints no `words:` line.
- T0 (ids named in the question): `traverse` gets `question + "\n" + en`, so an id written in either phrasing is
  answered.
- Budget and `cut:`: D5 as it stands; E, KW, KS and the caps unchanged.
- Docstrings: `recall.py`'s module docstring (the parser's help) gains `[--en "<the question in English>"]` in its
  usage line and the not-English rule in one sentence; ask.py's docstring names D7 and edges 15-18.
- README: the search section says to give `--en` for every question that is not in English, and why (one line with
  the measured ranks: 38 against 6).
- `embed_index.py`: the comment of `MODEL` names the deleted logs (`index/model-compare.log`, W-288); it points to
  `forge2-repo/measure/runs/memory-models/20261202-embedding-models.md` instead. Byte copies under `reviewed/` keep
  their text.

## Non-goals

No change to build_index.py (pieces, links), archive.py, common.py; embed_index.py only as D6 says. No verdict from
the carry ledgers for old-factory ids (follow-up, noted on L-97). No traversal along file links beyond T6's list. No
model call besides the embedding of the question. No wiring into forge tools or rules (W-275: after the exams). No run
against the real index, store or archive by the builder.

## Edges (each with the invariant it protects)

1. Meaning unavailable or partial -> the answer is still whole in traversal and verdict, and its header says so in capitals. Invariant: a missing half is never silent.
2. Registries missing or unreadable -> exit 2, no finds printed. Invariant: no answer without the verdict part.
3. A replaced record found, its replacement not named by any find -> the replacement is printed under `live`. Invariant: a reader of a replaced record always sees what replaced it.
4. A chain of three; a non-string `supersedes` (ignored, as words.py does); two replacers of one record (the later, as words.py); a cycle -> walked, printed, stopped. Invariant: the same answer as words.py for every record, no endless loop.
5. A hub id that is not a known record -> not followed, listed. A known record named in over HUB pieces -> followed. Invariant: registry records are never dropped as hubs.
6. Equal finds, in one list or split across the two -> one find with `+N copies`. Invariant: copies do not push other finds out of the best E, and one text is never shown twice.
7. Budget smaller than the first item of a section -> the section prints its heading with `0 of n`, the `cut:` line counts all. Invariant: the size is bounded and every cut is counted.
8. `--who` / `--kind` -> narrow the entry lists only; records reached by traversal are not filtered. Invariant: a filter never hides a verdict.
9. A find whose `loc` or link names a W-/D-/L- id absent from the present registries -> listed under other ids with `(absent from the registry)`. Invariant: no crash, no invented verdict, no false "out of scope".
10. A record with an empty `words` or `text` -> its block prints the field name with nothing after it. Invariant: no crash.
11. A question with no searchable word -> D2's rule. Invariant: the caller learns why nothing was entered.
12. `--id` / `--piece` -> a first line with the verdict or the `PART OF THE PROCESS` statement. Invariant: a pointer opened is never mistaken for the answer, and a record is never shown without its verdict.
13. The same question twice on the same index and registries -> byte-equal answers. Invariant: the answer is reproducible.
14. The question holds a record id ("what replaced W-264") -> that record and its chain are printed even when no find names them. Invariant: an id asked about is always answered.
15. (rev. 5) A question that needs English without `--en`, an `--en` that needs English, or an `--en` of no searchable word -> exit 2 and the refusal line only, even with no index file; one Cyrillic letter in an otherwise Latin question needs English; `café` does not. Invariant: the English records are never searched by a non-Latin question alone; a Latin `--en` is trusted as English. Residual (accepted for a tool of the Lead, W-290: the refusal guards against forgetting, not against an adversary): a transliterated `--en` or question passes; when its words find nothing the header says so in capitals, when they do find rows it passes silently.
16. (rev. 5) Meaning unavailable with two phrasings -> both words lists still enter, the header says words only, as edge 1. Invariant: a missing half is never silent, and one phrasing never has meaning while the other lacks it.
17. (rev. 5) The same piece found by the words lists of both phrasings, or by both meaning lists -> one find (keys), its score the sum of its terms. Invariant: one text is never shown twice; a key found by more lists ranks higher.
18. (rev. 5) Two phrasings -> the header names both and counts keys once over the words lists and once over the meaning lists; a find's snippet is from the first words list holding its piece; an id written in either phrasing is answered. Invariant: the answer shows what was searched, and an id asked about is always answered.

## Tests

A new file `tools/tests/test_ask.py` (stdlib unittest, temp folders, a hand-made small index with `pieces`, `links`,
`fts`, a hand-made store, two hand-made registry files of the real schemas `words/2` and `worklist/1` with the fields
the forge readers require, a fake embed function). One row per behaviour:

A1 the whole answer: a question whose words hit a chat piece naming W-2 -> W-2 under `live` with its `words`, the chat piece under `where it was found`, sections in D5's order.
A2 replaced record: the only find names W-1, W-2 supersedes W-1 -> W-1 under `replaced or closed` with `replaced by W-2`, W-2 under `live` (edge 3).
A3 chains: a chain of three -> `replaced by W-2 -> W-3`; a non-string `supersedes` is ignored; two replacers -> the later; a cycle -> `supersedes cycle at`, the run ends (edge 4). One more row: for every record of a hand-made registry `ask.verdict` agrees with `words.resolve_id`.
A4 work-list states: open, in_work, held under `live` as `open work (<state>)`; done (with `answer`) and dropped (with `reason`) under `replaced or closed`, the extra field printed.
A5 fusion: a key in both lists outranks a key that is first in one list only (pin the numbers: 1/61 + 1/62 against 1/61); equal scores order by piece id.
A6 words only: no store file -> `ENTRY BY WORDS ONLY: no vector store` and `meaning unavailable`, records and verdicts still printed, exit 0; an unfinished store -> `no finished vector set` (edge 1).
A7 registries: missing -> the message, exit 2, no `==` line printed (edge 2); not JSON -> the same; the work list absent -> the same.
A8 hubs: an unknown id named by exactly HUB pieces is followed (listed under other ids), by HUB + 1 it is under `not followed`; a known record named by HUB + 1 pieces still prints (edge 5). The test patches `ask.HUB`.
A9 duplicates: three pieces with equal title and text -> one find with `+2 copies`, the newest date; copies split across both lists fold into one find (edge 6).
A10 budget: a budget that fits one live record of three -> `== live (1 of 3)` and `cut: live 2, ...`; a budget of 10 -> headings with 0 shown, all counted, header and `cut:` still printed (edge 7); AT the cap exactly an item fits, one character beyond it does not; `--budget 0` and `--budget x` are refused.
A11 filters: `--who owner` drops an agent's piece from the finds, and a record reached through the owner's piece is still printed (edge 8); the header line `entry narrowed: who=owner`.
A12 absent id: a `loc` W-999 not in the registry -> under other ids with `(absent from the registry)` (edge 9); empty `words` (edge 10).
A13 no searchable word: with meaning -> meaning-only entry and the `words:` line; without -> exit 2 (edge 11).
A14 removed flags: `--sem` and `--only` are refused by the parser.
A15 reproducible: two runs give byte-equal text (edge 13).
A16 freshness: a registry file newer than the index -> the `registries changed` line; older -> no such line; `index built` shows the patched mtime.
A17 a registry find is not repeated under `where it was found`, and `<all>` of finds is smaller by it.
A18 limits, one table: E + 1 finds -> E shown before the budget; a field of 300 characters uncut, 301 cut with ` ...` (title 110/111, text snippet 200/201); a one-line list of exactly `int(B * 0.03)` characters whole, one more character cuts one item and counts it in `cut:`.
A19 partial entry: embed raises -> `embedding failed: RuntimeError`; vectors for 2 of 3 pieces -> `MEANING COVERS 2 OF 3 PIECES`; the numpy import patched to fail -> `numpy or embed_index not importable`.
A20 pointers: `--id W-1` (replaced) first line `verdict: replaced by W-2`; `--id X-1` -> `verdict: none -- X-1 is not a record of the registries`; `--piece` of a chat piece -> the PART line; `--piece` of a registry piece -> its verdict line; the question `what replaced W-1` with no other hit -> W-1 and W-2 printed (edges 12, 14).
A21 tails: `nothing found by words or by meaning` with a zero `cut:` line; T4 `named in: chat 2` and the newest pointer; T5, T6, T7 lines with their counts and tie order.

Rows of revision 5 (in `test_ask.py`; the meaning row in `test_index.py`):

B1 refusals (edge 15), one table through `recall.main`: a Cyrillic question without `--en` -> exit 2, the (a) line, no other line; the same with no index file -> still the (a) line, exit 2; `--en` with a Cyrillic letter -> exit 2, the (b) line; `--en "!!"` and `--en ""` -> the (b) line; a Latin question with one Cyrillic letter and no `--en` -> (a); a Greek question without `--en` -> (a); `café` without `--en` -> an answer, exit 0; a Latin question without `--en` -> an answer; `--en x` with no question, and `--en` with `--id`, `--piece`, `--stats` -> refused by the parser, exit 2; a Cyrillic question with a Latin `--en`, and a Latin question with a Latin `--en`, through `recall.main` -> exit 0 and the line `question in English: <en>` (the wiring of `--en` from the command line to `ask.ask`; code review t-9218 finding 2).
B2 fusion over four lists, numbers pinned: a key first in meaning_en only and a key first in words_q only both score 1/61, the lower piece id first; a key at rank 1 in words_en and rank 2 in meaning_q (1/61 + 1/62) outranks a key at rank 1 in words_q only; with one phrasing `ask.fuse` gives A5's numbers unchanged. Rows A1-A21 and the existing test_index.py rows pass unedited: the guard of "one phrasing gives D2 unchanged" for header, entry and render.
B3 the trial's shape: `ask.KS` and `ask.E` patched to 3; a fake embed that maps each phrasing to its own vector (the Russian one nearest the three chat pieces, the English one nearest the rule piece). One English rule piece and three Russian chat pieces holding the Russian question's words. `ask.ask(ru, en=en)` -> the rule piece is among the finds. Control: `ask.ask(ru)` (en None; the refusal lives in recall.main) -> it is not.
B4 header (edge 18): `question in English: <en>` right after `question:`; `entry: words <n> hits` counts distinct keys over both words lists (a key in both counted once); an `--en` matching no row -> the `--EN FOUND NO WORDS IN THE INDEX` line; without `--en` no such line; `meaning <n> hits` counts distinct keys over both meaning lists (B3's world: 4, where one list gives 3); a question with no searchable word beside `--en` prints no `words:` line (code review t-9218 finding 3).
B5 snippet: a find whose piece is a row of words_en only carries the FTS snippet of words_en; a find from meaning lists only carries the text start, never a number.
B6 meaning unavailable with `--en` (no store file) -> `ENTRY BY WORDS ONLY: no vector store`, the finds of both words lists, exit 0 (edge 16).
B7 (test_index.py), with `bi.PREFIXES` patched to give the store's model the prefix `q: ` (as the prefix row there does) and `store.set_trace_callback` recording statements: a tuple of two phrasings -> the fake embed is called once with `['q: <p1>', 'q: <p2>']`, the trace holds one `FROM vectors` statement, and two row lists come back in phrasing order. With `embed=None` and `embed_index.fastembed_function` patched, it is called once. An embed returning one vector for two texts -> `(None, 'embedding failed: ValueError')`. A tuple under a filter that leaves no vector -> two empty lists. With a str, the existing rows pass unedited.
B8 T0 from `--en`: an id named only in the English phrasing is printed with its verdict.
B9 reproducible: two runs with the same two phrasings give byte-equal text.

The existing rows of `test_index.py` that call `--sem` or the word search through `recall.main` move to
`recall.meaning_hits` / `recall.word_hits` or to the full command and keep what they prove; none is dropped silently
(the hand-back lists each old row and its new form).

DoD: `C:/QAFactory/memory-archive/venv/Scripts/python -B -m unittest discover -s C:/QAFactory/memory-archive/tools/tests -p "test_*.py"` ends with OK.

## Readers of the touched files

- `recall.py`: imported by `embed_index.py` (`open_index`), `measure/compare_models.py` (`open_index`), `tests/test_index.py`.
- `ask.py`: new; read by `recall.py` and `tests/test_ask.py`.
- `embed_index.py`: one docstring sentence (D6).
- `README.md`: has no section on searching today; the new one is D6's.
- Revision 5, by `Grep -i "meaning_hits|word_hits|fastembed_function"` over `C:/QAFactory/memory-archive/tools/**/*.py`: 7 files (count by the plan critic t-9217): `ask.py::ask` calls both entry functions; `recall.py` defines them; `embed_index.py::main` calls `fastembed_function`; `tests/test_index.py` calls `meaning_hits` with a str; the three probes under `measure/` call both with a str and `ask.fuse(w, m, keep)`: unchanged, since the str path and the three-argument `fuse` stay. `ask.fuse` is also called by `tests/test_ask.py` (A5, A9).
