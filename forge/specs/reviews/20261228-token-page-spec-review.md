# Review of the token page spec (t-11476ZSB, critic, plan gate, 29.12.2026)

forge/specs/20261228-token-page-spec.md: blocker -- the count is right and proved; the page stops in a project with no rates, one test cannot pass, one rule of the cloud count contradicts itself, three facts of the description page are false
failure_class: spec
The ready texts T1 to T8 close the spec's findings; no redraft is needed. The block F1 is a proposal: the fork is the Lead's.

Per node: N0 done here (T2). N1 fit_with_fixes (3). N2 fit. N3 fit_with_fixes (4). N4 blocker (5; F1 proposed). N5 blocker (1, 2, 6). N6 fit. N7 blocker (7). N8 fit_with_fixes (8, 9).

"Prototype" is the reading road of N2 and N3 written in the scratch folder over the repository's own `band`, `usage_line`, `price` and `memory`. No figure of the owner's usage stands in this file.

## Findings

**1. With no rate table the whole page stops. Blocks N5.** N5 asks `Intl` for `style: 'currency'` with `D.currency`. With no rates the currency is null, and `new Intl.NumberFormat('en', {style: 'currency', currency: null})` throws RangeError (run in Edge). A formatter made at the start ends the script: an empty page in every project that starts from a release, since `price.py` does not ship. Fix: T5.

**2. N5 test 1 of the template cannot pass. Blocks N5.** "the template holds no `http`" against `<meta http-equiv=...>`, which the same node orders. Fix: T5, `://`.

**3. `install.py` does not add `null`. Fix before the dispatch.** `data_faults` refuses the update and prints the line to add. `start_project.py` does write it (`doc = {key: given.get(key, ...)}`). N1 and section 5 say otherwise. Fix: T3.

**4. The rule pages are read from half a table. Fix before the dispatch.** `forge/rule-cuts.json` has a second half in `forge/project/`; `project.rows` is the one joiner (run: it returns the project's row too). A raw read loses the project's rule file from the kind "rules". Fix: T4.

**5. The cloud count breaks its own rule. Blocks N4.** "A smaller value than before gives 0. The sum is always the last line's value": for 10, 3, 7 the growths sum to 14, not 7. A value can fall when a container comes back without its first transcript (not seen, no such journal exists yet). Fix: T6, traced on 10, 3, 7 (3, 0, 4), on a rising pair and on a single line: each sums to the last value.

**6. Words left false by counted cloud rows. Fix before the dispatch.** These rows enter the cost, model and project cards, but the words "Локальные сессии" stay there, and with group `None` the rows show as "other folders", though they are this project's own. Fix: T5.

**7. Three facts of the description page are false of the tool. Blocks N7.**
- The page sends the reader to `memory-archive` and is silent that making it, or setting `FORGE_MEMORY`, switches on the background copy of every conversation (`archive.py::at_session_start`; `forge/docs/memory.md` says "To switch it on, make that folder").
- "Conversations the host has deleted" are not always uncounted: when the project's journal holds `tokens` for one, N4 counts it.
- The journal serves this project alone; a cloud session of another project is not counted, and the outline does not say so.
Fix: T7.

**8. Usage can leave by a screenshot. Fix before the dispatch.** N5 and N8 order screenshots and do not say of what data or where they are kept. The real page shows sums and titles, and this repository's pull requests are public. Fix: T1, T8.

**9. The owner's figures are already in public git. Not the builder's; before the next push of main.** The frame `20261228-architect-token-usage-page.md` holds token and dollar sums (its paragraph on the numbers of 28.12.2026, and decision 6). It stands in commit 75bc05565, on `origin/w/t-11466ZSB` (draft pull request 376); the repository is PUBLIC (`gh repo view`). `origin/main` does not hold it yet; local main does. The accounting spec and the two decisions beside it hold smaller sums on the same branch. Editing the files does not take them out of history. Whether these figures may stand, and whether the branch is rewritten, is the owner's word; the texts for the frame are at the end.

**10. F1: the estimate serves a past, not a project. A proposal against the ruling.**
- A project that starts today gets nothing from it: the accounting spec lands first, so every closed session has `tokens`. It carries the key `cloud_scale` in its data file for good.
- Here: 45 journals have no transcript; 29 have request counts in a retro file, all of the last 30 days, so they leave the 30-day view within a month. 16 are shown by number in either fork.
- What goes: step 2 of N4 and its test, `_scale`, `rng`, `rngShort`, `usdR` and the range in the ring: about 35 lines of Python, 25 of the page, 15 of test (estimate).
- What the owner loses: for a month her 30-day total falls by those 29 sessions, shown as "without a count". Her old scripts still make the old page.
- If (a) stays, N4 step 2 needs one more sentence: "a pair whose dollars are null gives tokens only; a request key with no `/`, or a line `stored_counts` cannot read, is passed". Two stored files give such keys today.

**What else could go.** `posts` and its branch in `agentLabel`, about 10 lines: they name a main session "Architect" or "Lead" by its model, which the Models card already shows. Not proposed as a fix: the owner reads this split today. Everything else in section 6 stands.

## The dispatch's questions

1. Edges. Right as written: 1, 2, 3, 5, 6 (one residual, T1), 7, 8, 9, 11, 12, 14, 15. Corrected: 4 (finding 1), 10 (finding 5), 13 (finding 2: the escape is right, its test is not).
2. The count: **equal**, for all 25 days with data before 28.12.2026: input, output, cache write, cache read, replies, by source, by model, and by day, model and agent; dollars per model within a cent. Conditions: both runs on the same evening, one after the other; the first line of an id against `detail.py`'s largest output gives the same because no two neighbouring lines of one id differ on this computer (control: an invented pair is caught). No line was damaged. One model has no rate row: zero dollars in `detail.py`, `None` in the prototype. The shares by kind were not prototyped.
3. N0, measured (T2). `detail.py` over 4,130 files, 6.1 GB: 133 s, peak 46 MB. Prototype: 30 s, 51 MB. Largest transcript, 242 MB: usage lines 1.5 to 1.7 s, five types 1.7 to 2.1 s. `price.bucket` median 0.52 ms, over the spec's 0.2: `flat` is built; with it the calls left are about 2 s. `band.money` 1.2 ms a row. A full pass stays.
4. Privacy: findings 8 and 9, and one residual run in an invented folder: `memory_dir` looks at `<folder>/text`, so a folder inside git whose `text` is a junction to a place outside is accepted; a plain one is refused.
5. The page under its policy: today's page without the font links and with the `<meta>` line, opened from `file:` in Edge over invented data and over none: both views, all switches, the tooltip and the widths of the bars work, no error, no violation; a title `</script><!--<b>` stays text.
6. Another project: no rates, finding 1; no memory folder, finding 7; `de` gives English; `null` gives no groups.
7. The memory folder: `memory.py` lists `text/` alone, `archive.py` walks its own store folders and names its records, `kept_nowhere` asks only whether the folder stands. `spend.html` meets none of them.
8. The description page: finding 7. The other rows are true of the code read.
9. What can go: finding 10.

## Seam and class notes

- `band.py` has five readers in `forge/tools`; none calls `money` or `report`; `report` and the tests do, and `at` is optional.
- Premises re-run: `at` is a parameter of `price.compute`; every Claude row of `rates.yaml` stands once per bucket, so F3 changes no figure today; no transcript lies deeper than `subagents/`.
- Volume, on a branch not cut yet: 220 test lines against 374 of code (with F1 (d): about 205 against 340). It fits; the estimates are the designer's.

## Verdict lines

- Q1 fit to the frame: fit_with_fixes -- acceptance is reachable, shown by the prototype; findings 1, 2.
- Q2 silent points: fit_with_fixes -- currency null, falling counts (1, 5).
- Q3 seams: fit -- `band.py` grows by additions; the accounting spec lands first.
- Q4 class: fit_with_fixes -- the false-word class walked over labels, cards and docs rows (6, 7).
- Q5 tests: fit_with_fixes -- the `http` row; no duplicate, no row to cut for volume.
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- `rule-cuts.json` read past `project.rows` (4). Another reader of the same shape: none found (`import band`, `memory_dir`, `write_atomic`, `live_sources` over `forge`; control: the known callers are listed).
- Q7 CODE QUALITY: fit -- the loop of `detail.py`, about 90 lines, is split by method; the limit of 20 is named.
- Q8 line ends: fit -- `write_atomic` writes LF; nothing under `factory/`.
- Q9 ratchets: none raised; `forge_code` has no ceiling.
- Q10 architecture, VARIETY: fit_with_fixes -- the one transcript road is kept; an unknown model, tool, attachment or language has a road, an absent currency had none (1).
- Q11 judgment in code: fit -- nothing judges a role.
- Q12 one road: fit_with_fixes -- project words are data; `cloud_scale` serves this project's past alone (10).
- factory node: none -- nothing here is in `factory/`.

class completeness: surface = an absent or falling input of the collector and a word of the page that names a source; walked: no currency, no rates, no rows, no journal field, falling field, missing key, markup, half a table, linked folder. Axis 1 walked: band, price, retro, memory, forge/board.
probe: none -- a plan; no new behaviour stands in a tree.
replacement texts: T1 to T8, F1, frame re-read in place; not re-read: none. T1 to T8 and then F1 were applied by script to a copy of the spec, each old text found exactly once: 37,685 bytes after T1 to T8, 35,572 with F1.

## Ready texts

Each pair: old, then new. `[...]` in an old text means the whole stretch between its two ends. All block the dispatch except T1 and T8.

### T1. Privacy

1. old:
```text
**Privacy.** Three things keep the owner's usage out of git:
```
new:
```text
**Privacy.** Three things keep the page and the transcripts out of git (the `tokens` of a journal line are in git by the accounting spec, not by this tool):
```

2. old:
```text
equal / not equal", no token count.
```
new:
```text
equal / not equal", no token count. A screenshot of the real page and the outputs of `detail.py` and `build2.py` stay in the scratch folder; a screenshot that leaves it shows invented data.
```

3. old:
```text
Residual: a person who copies the page into the repository by hand and commits it is stopped by nothing (no detector).
```
new:
```text
Residuals (no detector): a person who copies the page into the repository by hand; a folder inside git whose `text` is a link to a place outside it, since `memory_dir` looks at `text`.
```

### T2. N0 and its mentions

1. old:
```text
### N0. The measuring step [...] DoD: the file stands with the three measurements and the commands.
```
new:
```text
### N0. Measured before the dispatch

By the critic, 29.12.2026, on the owner's computer, files in the disk cache: 4,130 transcripts, 6.1 GB. `detail.py` over everything: 133 s, peak 46 MB. The reading of N2 and N3 without the shares: 30 s, 51 MB. The largest transcript, 242 MB: only the `"usage"` lines 1.5 to 1.7 s, the five types 1.7 to 2.1 s. `price.bucket`: 0.52 ms a call, the median of 1,000, which is over a minute if asked at every reply. So: a full pass per run stays, no state file, and `flat` is built (N2).
```

2. old:
```text
| N0 | measuring, a report file | 0 | 0 |
```
new:
```text
| N0 | done, no file | 0 | 0 |
```

3. old:
```text
, `forge/tests/test_project.py`, `forge/specs/reports/20261228-token-page-measure.md`.
```
new:
```text
, `forge/tests/test_project.py`.
```

4. old:
```text
- Only if N0 says so: `flat`, a dict in the collector.
```
new:
```text
- `flat`, a dict in the collector.
```

5. old:
```text
| not built | N0 decides |
```
new:
```text
| not built | a pass takes minutes (N0) |
```

6. old:
```text
every line estimate; all of N0; the number of sessions F1 leaves out; whether
```
new:
```text
every line estimate; whether
```

### T3. N1, section 5

1. old:
```text
`start_project.py` writes `null` by itself (`data_text`), an update adds `null` (`install.py`).
```
new:
```text
`start_project.py` writes `null` by itself (`data_text`); `install.py` refuses an update of a project without the key and prints the line to add, as for every new key.
```

2. old:
```text
`start_project`, `install`: write `null` by themselves.
```
new:
```text
`start_project`: writes `null` by itself. `install`: refuses and prints the line to add; both unchanged.
```

### T4. N3, `tool_kind`

1. old:
```text
one of the globs of `files` in `forge/rule-cuts.json` (`fnmatch` on `*/<glob>`)
```
new:
```text
one of the globs of `files` in `project.rows(root, "forge/rule-cuts.json")`, which joins the project's half (`fnmatch` on `*/<glob>`)
```

### T5. N5, section 3

1. old:
```text
`style: 'currency'` with `D.currency`,
```
new:
```text
`style: 'currency'` with `D.currency` (made only when it is not null: `Intl` throws on null and the script would stop),
```

2. old:
```text
the template holds no `http`.
```
new:
```text
the template holds no `://`.
```

3. old:
```text
"по прайсу дня ответа" for "по сегодняшнему прайсу".
```
new:
```text
"по прайсу дня ответа" for "по сегодняшнему прайсу", and no "Локальные сессии" under the cost and projects cards, where counted cloud rows stand too.
```

4. old:
```text
"other folders" for no match; Codex under its own name |
```
new:
```text
"other folders" for no match; a row of source Codex or `cloud` under the source's name |
```

### T6. N4, step 1

1. old:
```text
so walking the file, the growth since the previous such line goes to the day of this line, per `role/model` and kind; a smaller value than before gives 0. The sum is always the last line's value.
```
new:
```text
so, per `role/model` and kind, each value is first cut to the one after it, from the last line back (10, 3, 7 is read as 3, 3, 7; an absent one is 0), and the growth since the previous such line goes to the day of this line. The sum is always the last line's value; `requests` are the replies.
```

### T7. N7

1. old:
```text
or `--memory`, or `FORGE_MEMORY`. It holds
```
new:
```text
or `--memory`, or `FORGE_MEMORY`. Making `memory-archive`, or setting `FORGE_MEMORY`, also switches on the copies of your conversations (memory.md); for the page alone name any folder outside git by `--memory`. It holds
```

2. old:
```text
for a session that ran elsewhere, the `tokens` of its journal.
```
new:
```text
for a session of this project with no transcript here, the `tokens` of its journal.
```

3. old:
```text
conversations the host has deleted; a cloud session whose journal has neither tokens nor request counts (their number is shown);
```
new:
```text
cloud sessions, and conversations the host has deleted, unless this project's journal holds their tokens or its retro file their request counts (the number of this project's uncounted sessions is shown);
```

### T8. N8, N5 DoD

1. old:
```text
A difference is legal only when it is one of these and is shown: [...] an archived Codex session. The figures stay out of the report.
```
new:
```text
The critic's prototype of this road was equal in every count, and within a cent per model, for all days before 28.12.2026; so a difference is explained or the work is returned. One is known: a model with no rate row is zero dollars there and `None` here. The figures stay out of the report.
```

2. old:
```text
the page opened from disk with the network off, a screenshot
```
new:
```text
the page opened from disk with the network off, over invented data, over none, and with no rate table: a screenshot
```

### F1. only if the Lead rules (d); put in after T1 to T8

1. old:
```text
F1 (a), F2 (a), F3 (a).
```
new:
```text
F1 (d), F2 (a), F3 (a).
```

2. old:
```text
, and the correction of the cloud estimate")`.
```
new:
```text
")`.
```

3. old:
```text
, lambda row: [row["name"]]), cloud_scale=_scale)`.
```
new:
```text
, lambda row: [row["name"]]))`.
```

4. old:
```text
- `_scale(v)`: `""` for null [...] low and high`.
```
new:
(nothing: the old text goes)

5. old:
```text
  ],
  "cloud_scale": [1.15, 2.0]
},
```
new:
```text
  ]
},
```

6. old:
```text
as data; `cloud_scale` is `cloud["k"]` of `build2.py` without its middle, which the page never reads (F1).
```
new:
```text
as data.
```

7. old:
```text
Rows in the existing table: `cloud_scale` of `[2, 1]`; a group
```
new:
```text
Rows in the existing table: a group
```

8. old:
```text
has no groups and no correction and works.
```
new:
```text
has no groups and works.
```

9. old:
```text
| N4 | spend.py: the cloud part | 60 | 40 |
```
new:
```text
| N4 | spend.py: the cloud part | 30 | 25 |
```

10. old:
```text
`cloud(main, totals, prices, scale)`, two functions, about 60 lines.
```
new:
```text
`cloud(main, totals, prices)`, about 30 lines.
```

11. old:
```text
journals and retro files from the main checkout.
```
new:
```text
journals from the main checkout.
```

12. old:
```text
 When any line holds the field, step 2 is not taken.
```
new:
(nothing: the old text goes)

13. old:
```text
2. **Estimated.** [...] null being `[1, 1]`.
3. **Not counted.** Neither: the session's
```
new:
```text
2. **Not counted.** No line holds the field: the session's
```

14. old:
```text
{"req": [[day, tokens, dollars, requests]], "scale": [low, high], "sessions": [[first, last]], "blank"
```
new:
```text
{"sessions": [[first, last]], "blank"
```

15. old:
```text
2. A journal without the field and a retro file with requests: the hand-computed estimate; with neither: one entry in `blank`, no row.
```
new:
```text
2. A journal without the field: one entry in `blank`, no row.
```

16. old:
```text
`usd`, `pct` and `rng` use `Intl`
```
new:
```text
`usd` and `pct` use `Intl`
```

17. old:
```text
 `formatRange` for a range (`num(lo)` when the bounds are equal),
```
new:
(nothing: the old text goes)

18. old:
```text
- The cloud card has up to three lines: counted (from the rows with source `cloud`), estimated (a range, the word "estimate" in the line), and "sessions without a count: N, not in the total". The tiles add counted plus the range, as now;
```
new:
```text
- `rng`, `rngShort`, `usdR` and the range in the ring go. The cloud card has up to two lines: counted (from the rows with source `cloud`), and "sessions without a count: N, not in the total". The tiles add the counted rows;
```

19. old:
```text
; a cloud session known only by its request counts, a range with the word "estimate"; dollars
```
new:
```text
; dollars
```

20. old:
```text
 or its retro file their request counts
```
new:
(nothing: the old text goes)

21. old:
```text
`spend.groups`, `spend.cloud_scale`, `rates`
```
new:
```text
`spend.groups`, `rates`
```

22. old:
```text
| rows + cloud range | rows (cloud counted ones included) + estimated range |
```
new:
```text
| rows + cloud range | rows, counted cloud ones included |
```

23. old:
```text
| N4: counted, estimated, not counted |
```
new:
```text
| N4: counted, not counted |
```

24. old:
```text
| 10 cloud | N4, three cases |
```
new:
```text
| 10 cloud | N4, two cases |
```

25. old:
```text
 A retro file absent or cut: case 3 of N4.
```
new:
(nothing: the old text goes)

26. old:
```text
| `retro.py::stored_counts` | not touched; with `TX_REQ` 8 hits, 2 files | gains a caller |
```
new:
(nothing: the old text goes)

27. old:
```text
| the estimate by dispatches, about 40 lines with its quartiles | yes (F1) | such sessions are counted by number |
```
new:
```text
| the estimate, by dispatches and by requests | yes (F1) | such sessions are counted by number |
```

28. old:
```text
| `cloud_scale` | only with the owner's range (F1) | two numbers of data |
```
new:
(nothing: the old text goes)

29. old:
```text
- One key `spend` holds both values, null legal; group
```
new:
```text
- The key `spend` holds the groups, null legal; group
```

30. old:
```text
what is estimated is a range marked "estimate" and never mixed into a counted number.
```
new:
```text
what is estimated (the shares by kind) says so.
```

31. old:
```text
- **F1. How much of the old cloud estimate is carried.** [...] it is a ratio and says no amount.
```
new:
```text
- **F1. How much of the old cloud estimate is carried.** (a) By requests, with a correction as data. (d) None: a session with no `tokens` is shown by number. **Ruled: (d).** From the accounting spec on every closed session has `tokens`, so a project that starts today would carry the estimate for nothing.
```

32. old:
```text
Nothing before N1's `cloud_scale` waits for F1; F2 and F3 are ruled before N3.
```
new:
```text
All three are ruled.
```

### The frame file, if the owner wants her figures out (finding 9)

- The paragraph "The numbers it gave on 28.12.2026 [...] of it." becomes: "The numbers it gave on 28.12.2026 are the owner's usage and stand on her computer only."
- In decision 6, "which found Claude Code's fixed part [...] one-call replies" becomes: "which found a large fixed part in every request".

## Trail

- Read whole: the spec, the frame, `detail.py`, `build2.py`, `band.py`, `price.py`, `usage_line.py`; the accounting spec; the script of `page.html`. In part: `memory.py` (folder rule, sources, atomic write, main), `archive.py` (stores, check, session start), `project.py` (KEYS, load, tables), `install.py::data_faults`, `retro.py::stored_counts`, `rule_cuts.py::in_set`, `docs/README.md`, `docs/memory.md`, `forge-docs.json`, `forge-build.json`, the readers list.
- Run in the scratch folder `t-11476ZSB-1`: `timed.py` over `detail.py` and `proto.py`; `cmp.py`: `equal` for all five counts at 2, 9 and 210 keys, `keys over one cent 0`; `n0.py`; `cloudcount.py`: 45, 29, 16; `ui/mk.py` with `msedge --headless --dump-dom`: `currency null: RangeError`, no error and no violation attribute on either page; the control on invented lines: one differing pair, one damaged count and one cut line, each counted once; `memory_dir` on the junction: accepted, on the plain folder: refused; `fixes.py`.
- `gh repo view --json visibility`: PUBLIC. `git cat-file -e origin/main:<frame>`: absent; the same on `origin/w/t-11466ZSB`: present.
- Not run: the shares by kind, a build of the release tree, the accounting spec's code (not landed), a browser other than Edge.
