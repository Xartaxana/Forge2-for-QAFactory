# Build report: the token spend page (t-11497ZSB)

Branch `w/t-11497ZSB`, worktree `C:/QAFactory/forge2-wt/t-11497ZSB`, base 89b94ef09, not pushed.

## dispatch check
1. Claims: `band.rows` and the key `journal_tokens` are in the tree: holds. Card line `# card: L-728SKE`: false on origin/main, the record is not in its work list (it is in the main checkout's). The spec's "GOOD gains the key" is not all of `test_project.py`: a null-legal list and a key count changed too (in owns).
2. Parts fit, with one conflict: N6 says `detector: none`, and `size_ratchet.py` counts that as a missing answer; the row now names `test_spend.py` and says nothing tells a wrong figure on real data.
   Silent edges, settled the simplest way: a journal line with `tokens` and no readable time is passed; a rate currency that is not three letters is printed as text; `journal_tokens` false still counts a `tokens` already in a journal, and the card says the key is off.
3. Outside owns: the record L-728SKE must reach origin/main, or `refs` stays red.
4. mechanism: not printed. Paths touched: `forge/tools/{band,spend,project}.py`, `forge/tools/spend.html`, `forge/tools/spend-texts.json`, `forge/mechanisms.json`, `forge/project/project.json`.

## Items
- N1 DONE: 4b45982c0, 2fdaa0f76.
- N2 DONE: 55e22b1fa.
- N3 DONE: 11c99e819.
- N4 DONE: 68c054239, 0edac3059.
- N5 PARTIAL: 616784093, c3f67ad61. No screenshots, no browser console check (left to the Lead).
- N6 DONE: 0ad525835, cc56785ca. Its DoD `ci.py --local` is red on `refs` only.
- N7 DONE: fd3025b20.
- N8: the Lead's.

## Commands
```text
pytest test_spend.py test_project.py            106 passed in 66.23s
pytest test_start_project.py test_band.py test_project_tools.py   152 passed in 52.88s
spend.py --memory <scratch>/real-mem            exit 0, 279 s; page removed, counts not quoted
node --check <script of the built page>         node-ok
headless stub over 6 invented pages             all "ran clean"
diagrams.py check forge/docs/spend.md           1 diagram, all drawn (after diagrams.py fetch)
product_docs.py complete                        tools: 41 items, spend not among the unnamed
universality.py text forge/docs/spend.md        120 lines read, 0 with Cyrillic
ci.py --local --head HEAD (after cc56785ca)     refs: red, 2 findings; failed: refs
```
Both findings: `card line names L-728SKE: not in the work list` (`spend.py`, `test_spend.py`).

## Witness for the pages (invented data)
`C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11497ZSB-1/` holds `demo-data-en.html`, `demo-data-ru.html`, `demo-noprice-*.html`, `demo-empty-*.html`. The stub (`stub.js` there) runs both views and the switches against a fake DOM; it is no browser.

## Deviations
- `cloud(total, main_root)` takes no prices: its rows are priced by `priced`, the same `money` call.
- `shape` is split into `shape` and `tables` for the complexity limit.
- `data.cloud` also holds `journaled`.
- `spend.py` is well over the estimate of 280 lines.

## Sentences of spend.md tried
By test: folder refusals (inside git, ignored, absent), page written only there, counted once, running total, price by day and bucket, label fallback. By stub: no price table, the journal-off note. Read in code only: the memory folder defaults, Codex. Taken from the spec, not verified: that making `memory-archive` switches on conversation copies.

## Tests
Added 228 test lines against 710 Python code lines. No row left out. Not covered by a row: a non-letter currency (JS), a non-dict `meta.json`, a file gone between listing and opening, a price module that refuses.

## Complexity (crap_ratchet --local --list, limit 20)
Highest touched: `spend.py` shape 12, Reader.assistant 12, text_kind 11, grow 11, Reader.count 11; `band.py` report 13, codex 12, money 10.

## Hygiene
- 4b45982c0, 11c99e819 and 68c054239 were committed with a failing test (a pipe hid pytest's exit code); fixed in 2fdaa0f76 and 0edac3059.
- `diagrams.py fetch` downloaded its pinned library into the main repository's `.git/forge/`.
- `git fetch origin` was run in the worktree.

similar: grep `total_token_usage|turn_context|def group_of|def everything|def objects|def local_day` over `forge/tools`, `forge/hooks` -> `budget.py:239` (Codex total for caps), `codex_arm.py` (its own records), `worklist.py:487 group_of`, else the new code; each differs: one number for a cap, a vendor run's records, cards grouped by priority. Positive control: the same search finds the new definitions. Transcript readers `retro.transcript_lines` and `memory.rows` differ: their own filters, no cost.

friction: spend.py: before none (three hand scripts) / after 1 call, 0 refusals

snag: a card id named in a spec may stand only in the local main -> every branch cut from origin/main is red on `refs` -> push the record with the dispatch.
