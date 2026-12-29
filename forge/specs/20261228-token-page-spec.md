# The token spend page as a forge tool

Draft of t-11474ZSB, 28.12.2026. Frame: `forge/specs/reviews/20261228-architect-token-usage-page.md` (decisions 1 to 8). Added by the owner's word of the same day: the page ships in release 1.0.0 with a description of how spend is counted (N7).

variety: none -- the forge's own accounting; no axis of the product is touched.

**Rulings of the Lead, 28.12.2026, until the owner's word.** F1 (d), F2 (a), F3 (a). The figures of the owner's usage stay out of the mechanism row (against the letter of the frame's decision 6: that row ships). Acceptance runs write with `--memory <a scratch folder>`, never into the owner's own memory folder. The order: after the branch of the accounting spec and before the reading of all pages against the built release (L-721ZSB).

## 1. What is built

One command, `python -B forge/tools/spend.py`, reads every transcript of the computer once and writes one file, `spend.html`, into the private memory folder. The page has the two views it has today. Four working files carry it:

| file | what it is |
|---|---|
| `forge/tools/band.py` (grows) | the reading of transcripts and the call to the price module |
| `forge/tools/spend.py` (new) | the collector: shares, groups, cloud part, writing the page |
| `forge/tools/spend.html` (new) | today's `page.html`, its words taken out |
| `forge/tools/spend-texts.json` (new) | the words: a set `en`, a set `ru` |

A project's own part is one key, `spend`, in `forge/project/project.json`.

**The board cannot be used:** its page is served over http and asks `/api/board`, this one must open from disk with no server; its test ties `texts.json` to the board's own files. Its form of a label file is taken over.

**The scripts today** stand in the folder `token-usage` of the owner's home: `detail.py`, `build2.py`, `page.html`. The builder is local and reads them there as the reference ("carried from" below). They are not copied into the repository.

**Direction of error.** `usage_line.py` and `price.compute` now feed sums the owner reads. What cannot be read is not counted and its number is printed; what has no rate is shown apart, never as zero dollars; what is estimated (the shares by kind) says so. Adversarial inputs: a title, path or agent name with markup; a journal line whose `tokens` is no object; a group pattern that matches everything.

**Classes of the checks (P27).** The refusal of an output folder inside a git tree: safety, held by code. The judge of the key `spend`: shape, data. The label test: xref, data. No check here judges or asks a person.

**Release rule for every node.** Code, comments, printed words, labels and the docs page hold no record or task id (the card line `# card: L-728SKE` of a `.py` file aside), no path of this computer, no group name of this project, no model name. Russian stands in the set `ru` of `spend-texts.json` and in the project's own `project.json`, nowhere else.

**Privacy.** Three things keep the page and the transcripts out of git (the `tokens` of a journal line are in git by the accounting spec, not by this tool):
1. `memory.memory_dir` refuses a folder inside any git work tree, before a transcript is read. Test 1 of N3 holds it.
2. There is no second output: today's `detail.json` is not written.
3. A fixture holds invented data only: sessions `s-1`, models `model-a`, folders `bakery`, titles made up. Never a line cut from a real transcript, not even shortened. The hand-back and the report carry times and "equal / not equal", no token count. A screenshot of the real page and the outputs of `detail.py` and `build2.py` stay in the scratch folder; a screenshot that leaves it shows invented data.

Residuals (no detector): a person who copies the page into the repository by hand; a folder inside git whose `text` is a link to a place outside it, since `memory_dir` looks at `text`.

## 2. Nodes, in order, one builder

The dispatch goes out after the branch of `forge/specs/20261228-session-accounting-spec.md` has landed: both write `band.py`, and N4 reads the `tokens` field of its N3. One branch, one commit per node.

Line numbers are `estimate, not verified`; the Lead's check is `git diff --numstat` per commit.

| node | files | code | test |
|---|---|---|---|
| N0 | done, no file | 0 | 0 |
| N1 | project.py, project.json, test_project.py | 14 | 5 |
| N2 | band.py | 50 | 0 (its rows stand in N3) |
| N3 | spend.py, test_spend.py | 250 | 150 |
| N4 | spend.py: the cloud part | 30 | 25 |
| N5 | spend.html, spend-texts.json | 440 carried, about 110 of them changed; 2 x 115 labels | 25 |
| N6 | mechanisms.json, README.md | 2 rows of data | 0 |
| N7 | forge/docs/spend.md | text | 0 |
| N8 | acceptance, the Lead | 0 | 0 |

`test:` rows stand strongest first. The builder writes them top-down until the test lines reach the code lines (`.py` only: the carried html buys no test lines).

**owns:** `forge/tools/band.py`, `forge/tools/spend.py`, `forge/tools/spend.html`, `forge/tools/spend-texts.json`, `forge/tools/project.py`, `forge/project/project.json`, `forge/mechanisms.json`, `forge/docs/spend.md`, `forge/docs/README.md`, `forge/tests/test_spend.py`, `forge/tests/test_project.py`.

### N0. Measured before the dispatch

By the critic, 29.12.2026, on the owner's computer, files in the disk cache: 4,130 transcripts, 6.1 GB. `detail.py` over everything: 133 s, peak 46 MB. The reading of N2 and N3 without the shares: 30 s, 51 MB. The largest transcript, 242 MB: only the `"usage"` lines 1.5 to 1.7 s, the five types 1.7 to 2.1 s. `price.bucket`: 0.52 ms a call, the median of 1,000, which is over a minute if asked at every reply. So: a full pass per run stays, no state file, and `flat` is built (N2).

### N1. The project's key

**`forge/tools/project.py`**
- `KEYS["spend"] = (_spend, True, "the token spend page: the project groups by session folder")`.
- `_spend = _row(groups=_list(_row(name=_text, folders=_list(_text)), lambda row: [row["name"]]))`.

**`forge/project/project.json`**, before `chat_language`:

```json
"spend": {
  "groups": [
    {"name": "forge 2", "folders": ["*forge2*"]},
    {"name": "старый forge", "folders": ["*forge*"]},
    {"name": "стенды и прогоны фабрики", "folders": ["c--qafactory*"]}
  ]
},
```

The patterns are `detail.py::project_of` as data.

**`forge/tests/test_project.py`**: `GOOD` gains the key with invented groups (a test compares its keys with `KEYS`). Rows in the existing table: a group with no `folders`; a name that stands twice.

Another project: `start_project.py` writes `null` by itself (`data_text`); `install.py` refuses an update of a project without the key and prints the line to add, as for every new key. With `null` the page has no groups and works.

DoD: `python -B -m pytest forge/tests/test_project.py forge/tests/test_start_project.py -q`; `python -B forge/tools/project.py check` green.

### N2. band.py grows

What it gives today against what the page needs, function by function:

| need of the page | `band.py` today | what is done |
|---|---|---|
| every transcript of the computer | `transcripts(sid)`: one session | new `everything` |
| one reply: id, model, usage, damaged lines passed | `message_use`, `usage_tokens` of `usage_line.py`, through `fold` | used as they are |
| the day, agent and folder of a reply | `fold` sums at once and drops them; `rows` (accounting spec, N2) gives role and model only | the collector keeps them itself |
| the bodies of user lines, attachments, titles | not read at all | new `objects` |
| the rate bucket of a reply | a function inside `report` | taken out as `bucket_name` |
| money at the tariff of a day | `money` prices at today's tariff | a parameter `at` |
| Codex sessions | not read | new `codex` |

- `everything(base=None)`, about 9 lines: every `*.jsonl` under `<base or config_base()>/projects`, recursive; a session's own file before the files that begin with `agent-`, older first (so a copied reply is counted where it was first said); a file gone since the listing is left out. Carried from `detail.py`.
- `objects(path, kinds)`, about 14 lines: a generator over the lines of one file, opened as text with `errors="replace"`. A line that begins `{"type":"` with a type outside `kinds` is passed unparsed. A readable object is yielded; for a line cut half way, a line that is no object, or a file that cannot be opened `None` is yielded, so the caller counts it.
- `codex(path)`, about 20 lines: yields `(timestamp, model, tokens)`, the tokens by `KINDS`, for each growth of `total_token_usage`; `in` is the input less the cached part. The model comes from the last `turn_context`, else the text `codex`. Carried from `detail.py`, section Codex.
- `bucket_name(prices, model, speed, prompt)`: the body of `bucket_of` in `report`, moved out; `report` uses `functools.partial(bucket_name, prices)`. No behaviour changes.
- `flat`, a dict in the collector. The first time a (model, speed) is met, `bucket_name` is asked for prompt 0 and for prompt 10**12; when both answers are the same, that answer serves every reply of the pair.
- `money(buckets, prices, at=None)`: `at` (a day `YYYY-MM-DD`) is passed on to both `compute` calls only when given, so the pane and a price module without `at` work as today.
- The docstring's first line says that the spend page reads here too.

Unchanged: `scan`, `fold`, `read_line`, the state file and its `VERSION`, `report`'s output.

DoD: `python -B -m pytest forge/tests/test_band.py forge/tests/test_project_tools.py -q`.

### N3. The collector, `forge/tools/spend.py`

`spend.py [--root D] [--memory D]`: prints the path of the page and one line of counts (files, replies, damaged lines). Exit 0 written, 2 refused with one line on stderr.

**`main`**: `HIO.main_checkout(a.root)` as `memory.py::main` does; `memory.memory_dir(a.memory, main)`; `project.read(root, ("spend", "chat_language"))`; then the collection; then `memory.write_atomic(<folder>/spend.html, text)`, False gives exit 2. Settings, texts and rates are read from `--root`; journals from the main checkout.

**Constants**, carried: the table tool name to kind; the substrings for `peer`, `browser`, `memory`; `ATT`, `SKIP_ATT`; the five context sizes as numbers only; the weight of an image. `TESTS` loses `tlc` and `seeded\.py`: they are one project's tools.

**Functions**, each under the complexity limit of 20:
- `weight(text)`, `body_weight(content)`, `local_day(stamp)`, `text_kind(text, line, first)`, `call_kind(name)`: carried.
- `tool_kind(name, given, rules)`: carried as a table lookup and a few tests. A file is a rule page when its path ends with `/` and one of the globs of `files` in `project.rows(root, "forge/rule-cuts.json")`, which joins the project's half (`fnmatch` on `*/<glob>`): that list replaces `RULE_ENDS`.
- `group_of(path, groups)`: the transcript's folder name under `projects`, lower-cased, against the patterns, lower-cased, in the order written; the first match wins, no match is `None`.
- class `Reader`, one transcript: the context by kind, the tool calls by id, the fixed part, the reply being read. Methods `user`, `attachment`, `assistant`, `close`: the loop of `detail.py`, one branch each. `close` splits into `count` (adds to the totals) and `carry` (the reply's own text enters the context of the next).
- `collect(root, base, prices, groups)`: `band.everything`, a `Reader` for each file, then Codex (the entries of `memory.live_sources()` with host `codex`, through `band.codex`); returns one object of totals.
- `priced(totals, prices)`: one `band.money({bucket: tokens}, prices, at=day)` per row; a result with no `price`, or in another currency than the first one, gives `None`.
- `posts(root)`: `[["lead", <model of .claude/settings.json>], ["architect", <model: of .claude/agents/architect.md>]]`; a missing or empty one is left out, and two equal values give `[]`.
- `page(root, data, language)`: the template with `__DATA__` replaced.

**What is counted.** `message_use(line)`: `SKIP` is passed, `BAD` counts as damaged. An id seen in any file before is not counted again. No id: counted each time. A reply of zero tokens or with no readable day is not counted. The usage of an id is its first line's (all lines of an id are equal, the brief's fact).

**A row** of the page's data keeps today's places: `[day, model, agent, source, input, output, cache write, cache read, replies, dollars or null, group]`. The collector's key also holds the rate bucket, so one unknown tier does not hide the price of the rest.

**The role file.** The share `role` of a worker is taken at each reply: `min(fixed part, weight of .claude/agents/<agent>.md)`, that file read once. This replaces 20 lines of `build2.py`. The shares `role` and `system` move a little against today's page, tokens and dollars do not.

**Memory.** Lines are read one by one; kept are the set of counted ids and, per file, one counter and a dict of call ids.

test (`forge/tests/test_spend.py`, transcripts written into `tmp_path`, `CLAUDE_CONFIG_DIR` and the home variables pointing there, an invented price module with `bucket` and `compute`):
1. Through `main`: `--memory` inside a git work tree, in an ignored folder of it, and absent: each exit 2, a line naming the folder, nothing written, no transcript opened. A good folder: `spend.html` stands there and nowhere else. (Edge 6)
2. One table of replies through `collect` and `priced`, compared with a hand count: an id on three lines and again in a worker's file counted once; a one-hour write priced by its own rate; a fast reply; a prompt above a tier's border; a model with no rate row gives `None`, its tokens kept; two days on two sides of a tariff change priced apart; a cut line, a line with no usage, a line with no model.
3. The sum of the input shares equals the input side of the rows, over a file with a text, a tool result, an attachment, a compaction and a second reply.
4. Groups: first match wins, no match is `None`. Codex: two totals give one difference, with no price `None`.
5. No transcript at all: the page is written, with no row.

DoD: `python -B -m pytest forge/tests/test_spend.py -q`, under 10 s.

### N4. The cloud part

`cloud(main, totals, prices)`, about 30 lines. For each file of `journal.files(main)` whose session has neither a local transcript nor a Codex file (that test is the whole answer to edge 11):

1. **Counted.** Lines whose `tokens` is an object. The field is cumulative (the reading rule of the accounting spec), so, per `role/model` and kind, each value is first cut to the one after it, from the last line back (10, 3, 7 is read as 3, 3, 7; an absent one is 0), and the growth since the previous such line goes to the day of this line. The sum is always the last line's value; `requests` are the replies. The growth becomes ordinary rows with source `cloud`, agent `main` for `coordinator` else the role, group `None`, dollars by `band.money({model: tokens}, prices, at=day)`. The journal knows no speed and no prompt size, so the base rate is used, and the page says so.
2. **Not counted.** No line holds the field: the session's first and last day go into `blank`. The page shows the number of such sessions and adds nothing.

`data["cloud"] = {"sessions": [[first, last]], "blank": [[first, last]]}`.

test:
1. One journal with two `session_spend` lines on two days and a `session_end`: the rows sum to the last line, split over the days. The same journal for a session with a local transcript: no row. `tokens` that is a list: passed.
2. A journal without the field: one entry in `blank`, no row.

DoD: as N3.

### N5. The template and the labels

**`spend.html`** is `page.html` with these changes and no others:
- Every word goes out: static text by `data-t="<key>"` and `data-label="<key>"`, filled once at the start; text in the script by `T(key, {name: value})`, which takes `D.texts[key]`, puts the values in one pass and shows the key itself when there is no label. `<html lang>` and the title are set from the data.
- `MONTHS`, `num`, `int`, `usd` and `pct` use `Intl` with the label `meta.locale`: `notation: 'compact'` for tokens (two digits from a billion up, else one), `style: 'currency'` with `D.currency` (made only when it is not null: `Intl` throws on null and the script would stop), `toLocaleDateString` for a day. So a language needs no unit words. The figures stay; a month's short form or a thin space may differ.
- `agentLabel`: a main session is "coordinating session (Architect)" or "(Lead)" when the model id holds that post's value in `D.posts`, else "coordinating session". The `/fable/` and `/opus/` tests go.
- A `null` in dollars: `usd` sums skip it, and the cost card gets, under its rows, one line per such model: "no price: <tokens>". With no price at all the dollar tile shows a dash and "no price table".
- `rng`, `rngShort`, `usdR` and the range in the ring go. The cloud card has up to two lines: counted (from the rows with source `cloud`), and "sessions without a count: N, not in the total". The tiles add the counted rows; "local" in a tile's note, the Replies tile and the ring's note leave out the rows with source `cloud`. The dispatch line and the line about one model go.
- Out: the two font links and the `claude:search` line. In: one `<meta http-equiv="Content-Security-Policy" content="default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'">`, so the page asks the network for nothing.
- Every value from the data that enters `innerHTML` passes `esc`, as today; the builder checks each `${` in the file. Labels hold no `<`, `&`, `"` or `|`; the `<b>` of the note over the shares is put around the number, not into the label.

**The data block**: `json.dumps(..., ensure_ascii=False)` with every `<` written as the six characters backslash, u, 0, 0, 3, c (built with `chr(92)`). Today's `</` rule leaves `<!--` open.

**`spend-texts.json`**: `{"schema": "spend-texts/1", "en": {...}, "ru": {...}}`. The Russian words are today's, except: no model name, no "фабрика" (the sentence under the projects card goes, the group names say it), "по прайсу дня ответа" for "по сегодняшнему прайсу", and no "Локальные сессии" under the cost and projects cards, where counted cloud rows stand too. `spend.py` gives the page the set `en` with the non-empty texts of the set `chat_language` laid over it: no such set is English, a missing label is the English one.

test:
1. The keys the template asks for equal the keys of `en` and of `ru`, with the same placeholders; `en` holds no Cyrillic; no label holds a forbidden character.
2. A session title, a folder and an agent name that hold `</script><!--<b>`: the data block has no `<`, and read back with `json.loads` gives the same text; the template holds no `://`.
3. Language `de` gives English; a set with a missing and an empty label gives English for these two.

DoD: test file as above; the page opened from disk with the network off, over invented data, over none, and with no rate table: a screenshot of both views in each language, all four switches pressed; the browser's console shows no error.

### N6. Its place among the tools

- `forge/mechanisms.json`: a row `forge/tools/spend.py` with the six answers. protects: the owner's view of where tokens go. origin: an analysis that found a large fixed part in every request; **without its figures**, which are the owner's usage and would ship. cost: one full pass on request. pays: whoever asks for it. detector: none. skip: nothing owes its run.
- `forge/docs/README.md`: after the paragraph about the board, two sentences and the link to `spend.md`. The table "What is kept, and where" gains a row: the spend page, `spend.html` in the memory folder, outside git.
- No CI job, no hook, no row in `forge/ci-jobs.json`.

DoD: `python -B forge/tools/ci.py --local`.

### N7. The page `forge/docs/spend.md`

Written after N5 stands, from the running tool, in the manner of `journal.md` and `board.md`: a first sentence that says what the page answers, short sections, tables, one diagram, commands in `text` blocks. English, plain words, no ids, no names of this project, no figure from the owner's usage: an example is invented and called so.

**How the neighbours are listed.** `journal.md` stands in no list of names. `forge/forge-docs.json` takes `forge/docs/**/*.md` as pages and as live texts, and its `code.map` is empty: **no edit**. `forge/docs/README.md` links each page in its prose: **edited in N6**. `forge/project/first-page.md` links `README.md` only, and `forge/forge-build.json` names no single page but `README.md` in `must`: **no edit**. `forge/CHANGELOG.md` is the Lead's at the raise of `forge/VERSION`: one line for the owner of 1.0.0.

| section | facts it holds |
|---|---|
| (opening) | what the page answers: how many tokens, whose, on what; link to README.md |
| Making the page | the command; it takes minutes, since it reads every conversation on the computer; a second run costs the same; it runs only when asked. The page opens from disk, asks the network for nothing |
| Where it goes, and why never into the repository | `spend.html` in the memory folder: `memory-archive` beside the main checkout, or `--memory`, or `FORGE_MEMORY`. Making `memory-archive`, or setting `FORGE_MEMORY`, also switches on the copies of your conversations (memory.md); for the page alone name any folder outside git by `--memory`. It holds titles of your conversations and your spend. A folder inside any git work tree is refused, an ignored one too, because an ignore line can be changed and a repository can be public |
| Where the numbers come from | transcripts of Claude Code, workers included; Codex sessions; for a session of this project with no transcript here, the `tokens` of its journal. Diagram: transcripts, Codex files, journal, rate table, `project.json` -> `spend.py` -> `spend.html` |
| What is counted once | a reply stands on several lines and may be copied into another conversation: counted at its first appearance, by its message id. A journal's `tokens` is a running total: the last one counts. A session with a transcript here is never taken from its journal |
| What a price is | the project's rate table and price module, by exact model; speed, the size of the prompt, five-minute and one-hour cache writes each at their own rate; the tariff of the reply's day. List prices, not a bill. No row: shown apart with its tokens, never as zero. No table: no dollars. What the module must offer: `bucket(model, speed, prompt_tokens, path)` and `compute(tokens, at=, path=)`, with what they return |
| What is an estimate | the shares by kind of content, by the size of texts; dollars of a cloud session, at the base rate |
| What is not counted | chats outside Claude Code and Codex; cloud sessions, and conversations the host has deleted, unless this project's journal holds their tokens (the number of this project's uncounted sessions is shown); damaged lines (their number is printed) |
| What a project sets | `spend.groups`, `rates`, `price_module`, `chat_language` in `forge/project/project.json`; the order of groups matters; another language is one more set in `forge/tools/spend-texts.json` |
| What each block shows | the first two columns of section 3 below, in the page's own English words |

DoD: `python -B forge/tools/diagrams.py check forge/docs/spend.md` exit 0; `python -B forge/tools/product_docs.py complete --data forge/forge-docs.json` names `spend` among the found; `python -B forge/tools/ci.py --local` green; `python -B forge/tools/universality.py text forge/docs/spend.md` prints 0 with Cyrillic; every sentence that states a behaviour was tried or read in the code by the builder, and the hand-back lists the ones tried. A critic reads the page against the tool.

### N8. Acceptance, the Lead

1. **Reference run.** On one day, one after the other: `detail.py` and `build2.py`, then `spend.py`. An inline script reads the data block of both pages and sums the rows of source Claude Code and Codex over the 30 days that end **yesterday** (today's files still grow): input, output, cache write, cache read, replies exactly; dollars per model to the cent. The critic's prototype of this road was equal in every count, and within a cent per model, for all days before 28.12.2026; so a difference is explained or the work is returned. One is known: a model with no rate row is zero dollars there and `None` here. The figures stay out of the report.
2. **The UI.** A screenshot of both views, the four switches driven, opened from disk with no network.
3. **The release tree.** `forge_build.py build` into a scratch folder: `spend.py`, `spend.html`, `spend-texts.json` and `spend.md` are in it. A project started from it, with no rates and no memory folder: `spend.py` refuses with the door; with `--memory` it writes a page in tokens only.

## 3. The page, block by block

| block | what it shows | today | new form |
|---|---|---|---|
| head and foot | period, sources, when collected | `generated`, `note` | the same; the note is a label |
| tile Tokens | sum of the rows, with or without cache; local and cloud | rows + cloud range | rows, counted cloud ones included |
| tile API prices | dollars | `detail.py::dollars` | `band.money` per row at the reply's day |
| tile Replies, tile Sessions | local replies, sessions, active days | rows, `sessions` | the same |
| Cloud card | what ran elsewhere | requests, dispatches, one model | N4: counted, not counted |
| Agents | ring and list by agent | rows; role by model name in code | rows; role by the project's bindings |
| Models | share by model | rows | the same |
| Cost | dollars by model | rows | the same, and models with no price apart |
| Projects | tokens and dollars by group | `project_of` in code | the key `spend`; "other folders" for no match; a row of source Codex or `cloud` under the source's name |
| By day, Token structure | columns; input, output, cache | rows | the same |
| four tiles of the second view | re-read share, replies over 200k, workers' share and launches, cache written again | rows, `buckets`, `launches`, `misses` | the same, from `Reader.count` |
| What lies in the context | shares by kind and group, two switches | `cats`; the role file split in `build2.py` | `Reader`; the role split per reply |
| Context size, What the model writes | five sizes; seven kinds of output | `buckets`, `outs` | the same |
| Agents: launches | tokens, launches, mean context | rows, `launches` | the same |
| Most expensive sessions | 12 of the period, out of the top 120 | `session_facts` | the same |

## 4. Edges

| edge | answer |
|---|---|
| 1 no transcript, none in the window | the page is written; its blocks say "no spend in this period", as today |
| 2 written twice, cut, no model, no usage | N3, What is counted; cut lines and lines with no model are in the printed count of damaged lines |
| 3 one-hour write, fast, above a tier | the bucket of `price.bucket`; `cache_write_1h` its own rate |
| 4 no rate row; no table; no module | `None`: apart in the cost card; none at all: `band.prices` gives the reason, the tile shows a dash |
| 5 tariff changes in the window | each row at its own day. A day before the first row takes the earliest row (`price.pick`) |
| 6 output path | inside a git tree, ignored or not: refused. Absent: refused, not created. Not writable, or the page held by another program: `write_atomic` tries again, then one line, exit 2; the run is lost. The old page stays whole |
| 7 groups | matches nothing: no row, silent; two match: the first written; none: "other folders" |
| 8 labels | no set: English; missing or empty: the English one; missing in both: the key shows. The file cut: exit 2, its name |
| 9 Codex | absent: no rows, the source is not named; no price: as edge 4 |
| 10 cloud | N4, two cases |
| 11 counted twice | a session with a local transcript or Codex file is never read from its journal |
| 12 a file that grows | read to its end as met; a half last line is one damaged line now and a whole one at the next run. Gone between listing and opening: one damaged line |
| 13 markup | N5: `esc`, the data block without `<`, the content policy |
| 14 gigabytes | one line in memory at a time; time by N0; a second run costs the same |
| 15 no network | nothing is asked for; system fonts |

States of the other inputs. `project.json` broken in a key used here: exit 2 with its text. Rate table unreadable: `money` gives a reason, edge 4. A journal unreadable or with a cut line: that file or line is passed. `rule-cuts.json`, `settings.json` or a role file absent: no rule pages, no post names, no role share; the run goes on.

Two runs at once: each writes its own temporary file, the last rename holds.

## 5. Readers

The brief carried no readers list. Grep over `forge/tools`, `forge/hooks`, `forge/tests`, `forge/board`, `forge/mods`; the Lead adds `dispatch.py context --all --owns <files>`.

| file | pattern, count | readers and answer |
|---|---|---|
| `band.py` | `import band`, `band.(money\|report\|scan\|fold)`, `tools/band.py`: 14 hits, 10 files | the cost pane (`register.js`, `plugin.json`): unchanged, same output. `archive`, `memory`, `calibration`, `retro`, `trail`: unchanged, they use `config_base` and `transcripts`. `test_band`, `test_home`, `test_project_tools`: unchanged, they call `report` |
| `project.py` KEYS | `project.KEYS`: 10 lines, 5 files | `start_project`: writes `null` by itself. `install`: refuses and prints the line to add; both unchanged. `release_manifest`, `test_start_project`: unchanged. `test_project`: changes in N1 |
| `price.py` | not touched | `band.py` passes `at`, a parameter it has |
| `memory.py` | not touched; `memory_dir`, `write_atomic`, `live_sources`: 11 hits, 2 files | gains `spend.py` as a caller. The messages of `write_atomic` begin with `memory:`, left as they are |
| `forge/docs` | links between pages: 16 hits, 5 files | `README.md` changes in N6 |
| new names | `spend.py`, `spend.html`, `spend.md`, `spend-texts`: 2 hits, a record of the work list and an old spec's draft | no reader |

Who else writes the same. The page's words: `spend-texts.json` alone. The page file: `spend.py` alone. `band.py`: the accounting spec's N2, landed first. `project.json`: any session, by hand; the key is new. `README.md`: the Lead of the release; a conflict is one of text.

Blind spots. Transitive: the pane through `report`. Built path or name: `spend.html` is joined in `spend.py` only. Pinned value: the key set in `test_project.py::GOOD`. Short stem: `spend` also names the budget hook's state field (`forge/hooks/budget.py`), no import between them. Prose: README. Stale base: `estimate` that this checkout is `origin/main`; command: `git rev-parse HEAD origin/main`.

Sibling axis 1. `transcript_lines` of `retro.py` and `rows` of `memory.py` are two more readers of transcript lines, each older than this work and with its own filter. They do not count cost. Reported, not touched.

## 6. What can be left out, and the smallest form

| part of today | can it go | form taken |
|---|---|---|
| the reader and rate lookup of `detail.py` | yes, by decision 2 | `band.py`, the price module |
| `detail.json` between two scripts | yes | one process, one output |
| the 45 lines of printed sums in `build2.py` | yes: N8 reads the page's data | two lines printed |
| the limit of files, the progress line | yes | none |
| the estimate, by dispatches and by requests | yes (F1) | such sessions are counted by number |
| the line about one model in the cloud card | yes: a model name in general code | counted cloud rows stand in the Models card |
| unit words, months, number forms | yes | `Intl` |
| the outside fonts | yes | system fonts |
| role file split over days | yes | three lines per reply |
| a window or a cache for the second run | not built | a pass takes minutes (N0) |
| an option for the output file | not built | the folder rule of `memory.py` |
| Codex | no: on the page today | 20 lines |
| shares by kind, sessions, launches, cache written again | no: the second view | carried |

## 7. Forks, small choices, trail

### Forks

- **F1. How much of the old cloud estimate is carried.** (a) By requests, with a correction as data. (d) None: a session with no `tokens` is shown by number. **Ruled: (d).** From the accounting spec on every closed session has `tokens`, so a project that starts today would carry the estimate for nothing.
- **F2. The default folder.** Decision 3 allows "outside the tree or an ignored folder". (a) The memory folder, by the rule `memory.py` has; an ignored folder is refused. No new guard, the owner has the folder, a new project names one with `--memory`. (b) An ignored folder inside the project as the default: works at once in a new project, needs a git question and a line in every project's `.gitignore`. **Recommended: (a).**
- **F3. Dollars at the tariff of which day.** (a) The reply's own day, which edge 5 asks and `price.compute` offers by `at`. (b) Today's tariff for all, as the page says now. The same figures today. **Recommended: (a).**

All three are ruled.

### Small choices, closed here

- The key `spend` holds the groups, null legal; group patterns are matched on the folder name, not on a path.
- The label file stands beside the tool, not in `forge/*.json`, which is counted as a mechanism.
- A cloud reply's source is called `cloud`, so every card of the overview shows it and the second view, which needs a transcript, leaves it out.
- Expected test values come from hand counts, never from a run.

### Contradictions of the brief and the frame

- Decision 1 takes the journal folder from `project.json`. No such key exists, and every tool uses the fixed place through `journal.files`. This draft does so too.
- Decision 6 puts two shares of the owner's input into the mechanism row. That row ships; N6 leaves the figures out.
- Acceptance asks "tokens by kind exactly". It is read as input, output, cache write and read. The shares by kind of content are estimates and move a little (the role split, two test names, the list of rule pages).
- The designer writes "one file" by its role rules; this dispatch names two. Both are written.

### Reading trail

Read whole: the frame, the accounting spec, `detail.py`, `build2.py`, `page.html`, `band.py`, `usage_line.py`, `price.py`, `project.py`, `project.json`, `serve.py`, the board's `index.html`, `TESTING.md`, `siblings.md`, `ROLES.md`, `forge-docs.json`, `forge-build.json`, `budgets.json`, `refs.json`, `rule-cuts.json`, `CHANGELOG.md`, `docs/README.md`, `docs/journal.md`, `docs/board.md`, `docs/session.md`. In part: `retro.py` (transcript readers, counts), `memory.py` (head, folder rule, sources, atomic write), `archive.py` (head), `ties.py`, `forge_build.py`, `product_docs.py`, `diagrams.py` (heads), `test_band.py`, `test_project.py`, `test_serve.py`, `mechanisms.json`, `rates.yaml`.

Measured by this designer, by Grep or Glob: 40 files of `logs/retro` hold the line of requests; no transcript lies deeper than `subagents/` (control: the same tool lists the workers of one session); the bindings are `opus` in `settings.json` and `fable` in `architect.md`; every Claude row of `rates.yaml` stands once per bucket, so F3 changes no figure today.

Not measured, no shell: every line estimate; whether an archived Codex session exists (a Glob found none, without a control); that the release tree takes the new files (read from `forge-build.json`, proved in N8).
