verdict: blocker -- the counter is right and its price matches a hand computation on the live session (90.59896113 USD both ways). Two findings block: the pane draws data={} when band.py exits with empty stdout, and band.py crashes on a state entry or transcript field of the wrong type, where the card says "never a crash". Two mutants survived (no row prices a 1h write; no row for the sticky ttl). failure_class: capability

187f5a8 forge/tools/band.py: blocker -- the counting, bucket and money paths fit K1-K5; the type guards at the outside-input surface are missing (finding 2); nesting is over 3 (finding 5); the root named is not the root searched (finding 6); the stamp ignores whether price.py was importable (finding 4)
187f5a8 forge/mods/cost-band (register.js, plugin.json, hooks.json): blocker -- every figure is band.py's and the labels match the card; but the exit code is never read (finding 1)
187f5a8 marketplace.json row: fit -- one added row; the worklist row is unchanged
187f5a8 card B12 owns and test lines: fit_with_fixes -- the edit is localized; three neighbours in the same part are stale (finding 8)
187f5a8 forge/tests/test_band.py (tests): fit_with_fixes -- every row names its source and the hand counts recompute; M1 and M3 survived (finding 3); one duplicate row, one pin on script source, one row that tests price.py rather than the band (finding 7)
K1: fit -- test_tokens_per_bucket_from_fixture: main plus two subagents, repeated id m1, `<synthetic>`, a 1h write. My recount: main in 300, out 30, read 1000, 5m 50, 1h 300; subs in 15, out 3, read 7; cache_hit 1007/1672. Gap: the sticky ttl has no row (M3)
K2: fit -- test_prefix_is_never_a_rate covers both halves (model-a-2026 against a model-a row; a model-b subagent gives no total). The exact match is price.pick's `row_key(r) == key`
K3: fit -- price None gives "price.py not built"; rates absent gives "no measure/rates.yaml"; malformed rates give B4's refusal text. Tokens are kept in all three
K4: fit -- the state file regex row; I also read a live state file: offsets, tokens, bucket ids, seen ids and last; no price, rate or currency
K5: fit -- my own grep (see Spot-checks) is clean beside a positive control on tally.mjs. The test row is a pin (finding 7)
K6: not judged -- owed by the Lead (non-goal)
K7: not judged -- the builder's hand-back was not attached. Consistency only: the first scan of the live session took 322 ms with PR 18's 6 rows, 16 ms incremental. This is not the median of 20 runs
DUPLICATION AND CONSISTENCY: finding 9 (budget.py has a second transcript usage scanner); register.js departs from B11's run() pattern (finding 1)
CODE QUALITY: findings 2, 4, 5, 6. No function is over 60 lines. Complexity (crap_ratchet.own): report 13, fold 12, money 9, scan 7
one road: fit -- no language, project or runner branch. The pane spawns `python -B forge/tools/band.py` relative to the cwd, as B11's pane does (register.tsx SCRIPT). universality.py --base origin/main exit 0; its roots are factory/ only, so forge/ is out of its scope
VARIETY: blocker -- an unknown model, speed or tier shows its tokens and `unknown_rate`: no default, no block. But a wrong-typed field (id, speed, state entry contents) is a traceback, and with finding 1 that becomes a render throw. The card part predates the variety map, so no walk is owed
AR-n: finding 10 -- the commit names none. It touches AR-27/AR-28 (unknown never priced), AR-22 (band.py fields to pane reads) and AR-13/AR-14 (one counter)
builder decisions: ttl from the main session only: fit (carried: tally.mjs keeps `m.last.ttl1h` only). Output shape: fit (I walked every field from producer to reader). bad_lines counts only usage-holding lines: fit (the carried `"usage"` filter never parses other lines, and such a line holds no tokens). The stamp is mtime_ns:size of rates and rescans on change: fit, M2 killed; finding 4 widens it
ratchet rows: none -- no file under forge/baselines is touched. CI: none -- w/t-2122 is not pushed (ls-remote empty); crap is read by hand above
class completeness: surface = outside input of band.py (transcript lines, temp state file). Neighbours walked: count fields (guarded by count), cache_creation (guarded), model (guarded), message (guarded), id (unguarded), speed (unguarded), timestamp (unguarded, display junk only), state top level (guarded), entry key types (guarded), entry contents (unguarded), invalid UTF-8 (caught as ValueError, counted in bad), magnitude over 10^12 (price.py N2 gives a why), empty transcript (money returns {}, last_ts None). Seam neighbours: finding 8
probe: 3 mutants via mutate_once.py --root C:/QAFactory/forge2-wt/t-2122 (byte copy, sha256 compare). Control: test_band.py and test_score.py 87 passed. M1 survived, M2 killed, M3 survived. band.py sha256 b9be45e6... was the same before and after each run; status was clean before and after

## Findings
1. BLOCKING. forge/mods/cost-band/hooks/register.js:57-69. The exit code is never read. When band.py exits non-zero with empty stdout, `JSON.parse('' || '{}')` gives `{}`, so `data = {}` and `error = null`. ui.render then calls `tokensOf(data.main)`, which throws a TypeError on every frame (register.js:22,128). Triggers: any band.py traceback (finding 2); the Windows Store `python` alias (exit 9009, no stdout), where the card wants `cost-band: python не найден`. B11's pane reads `ran.exitCode` (forge/mods/worklist/hooks/register.tsx:27-28). Smallest fix: `if (r.exitCode !== 0) { error = ((r.stderr || '').trim().split('\n').pop() || 'band.py exit ' + r.exitCode).slice(0, 200); return }`, and treat a parsed object with neither `error` nor `main` as an error.
2. BLOCKING. band.py:35-37,63-71. Outside input with the wrong type crashes, against the card edge "state file ... of another schema -> full rescan (never a crash)". I ran each input below; each crashed:
   - a state entry `{"offset":0,"totals":{},...}` gives `KeyError 'in'`;
   - `"seen":[[1]]` gives `TypeError unhashable`;
   - a transcript line with `"id":["x"]` gives `TypeError unhashable`;
   - `"speed":5` gives `TypeError can only concatenate str` (inside price.bucket).
   Fix: valid() also checks that totals and every by_bucket value have exactly the KINDS keys with int values and that seen holds only str. fold takes ident only when it is a str (budget.py line_use does so). A non-str speed counts the line in bad_lines and folds nothing. Add one row: a shape-valid entry with empty totals rescans to the same figures.
3. Fix before merge. forge/tests/test_band.py. M1 survived: pricing the 1h writes also as 5m writes (`"cache_write": t["cache_write_5m"] + t["cache_write_1h"]`) passed 14/14, so no row prices a 1h write against a row that has cache_write_1h (the core of F102 a). Add to test_price_is_the_one_source: `row(w1h=', "cache_write_1h": 2')` with `cache_creation={"ephemeral_1h_input_tokens": 10**6}` gives price 2.0 (expected from the row value). M3 survived: dropping `or e["last"].get("ttl1h") is True` passed, because the fixture's 1h write is on the last main line. Append a later main line with no 1h write to the K1 fixture and keep `ttl_ms == 3600000` (card: "any 1h cache write was seen").
4. Fix before merge. band.py:118-123,170-178. Bucket ids are cached in the state, but the stamp covers only the rates file. When price.py was not importable on the first scan, buckets were stored as bare model ids. Once price.py imports again, a line above a `prompt_over` (e.g. claude-haiku-5-5 over 100000, PR 18) stays priced at the short rate, which is a lower figure shown as known. Fix: `stamp(rates) + (":p" if price else ":-")`.
5. Fix before merge. band.py:95-104 (scan): 4 levels of nesting (with / while / if end<0 / if len<CHUNK). Fix: `if end < 0 and len(buf) < CHUNK: break`, then `if end < 0: e["offset"] += len(buf); continue`.
6. Fix before merge. band.py:166-168. "transcript not found" names `root` (the config dir), not the folder searched, `<root>/projects`. The card edge says "naming the root" and calls the transcript root `.claude/projects`. Fix: return `os.path.join(root, "projects")`, and update test_band.py:135.
7. Fix before merge. test_band.py, weakest first:
   - (a) test_no_price_table_in_the_band greps script source, which makes it a pin and a receipt for K5. Cut it; K5's grep belongs in the hand-back.
   - (b) Lines 117-118 duplicate the fourth item of the loop at line 114 (the same offset-99999 text). Cut them.
   - (c) Lines 98-99 assert price.py's rule that unused rows are not read, not the band's edge "mixed currencies -> B4's refusal shown". Replace them with main model-a USD plus sub model-b EUR, so `no_rates` starts with "refused, mixed currency".
8. Fix before merge (same artifact, B12's part). The owns and test lines now name test_band.py, but these neighbours still say C1-4's table: the deps line "C1-4 (test table)", F103 (b) "the counter tested in C1-4's table", and the part's Tests summary "B12's rows in C1-4's and B4's tables". Fix: drop C1-4 from the deps line; "tested in its own table test_band.py" in F103 and the Tests summary.
9. Not blocking. Proposed node `converge transcript usage readers`, owner the Lead. forge/hooks/budget.py:111-167 (line_use/scan, B5's) is a second incremental scanner of the same transcript usage lines, with different rules: last-id dedup against band's set of 5000 ids, and a torn line silently dropped against counted in bad_lines. The card (F103 b) orders band.py's own counter, and budget.py is outside this node's owns, so the band cannot reuse it in this round.
10. Fix before merge. The fix-round commit names AR-27/AR-28, AR-22 and AR-13/AR-14, as the Architecture row asks.

## Seam and class notes
- marketplace.json: the row is added after the worklist row; nothing is reordered. The card edit touches only the owns and test lines.
- Producer to reader, both ways: band.py emits model, last_ts, ttl_ms, main, sub, agents, cache_hit, bad_lines, price, currency, tariff_from, tariff_to, unknown_rate, no_rates, error, root. register.js reads all of them, and its tokensOf reads exactly band's KINDS. Positive control: grep `data\.` / `d\.` / `parsed\.` in register.js.
- An empty rates file (the header only) shows `unknown_rate` for every model, not `no_rates`. That is consistent with price.py's header ("With no rows every price reads unmeasured: no rate").

## Spot-checks
- Money, empirical: band.report on the live session 0e4776ae... with PR 18's rates.yaml (6 rows) gave 90.59896113 USD, tariff 2026-12-01. I computed it by hand from the by_bucket tokens in the state file times the row values, five kinds over four models: 90.59896113. Equal.
- K5 grep `[0-9]+\.[0-9]+|1\.25|2x|usd|eur|\$|opus|sonnet|haiku|per million|1e6` (case-insensitive) over band.py and forge/mods/cost-band. Hits: plugin.json "0.2.0" (version) and register.js:20 (1e9/1e6 token formatting). Neither is a rate. Positive control, the same grep on tally.mjs: rates at lines 8, 10, 12.
- Duplicate reader search: grep `cache_read_input_tokens|ephemeral_1h|subagents` over *.py/js/tsx/mjs gave budget.py, test_hooks.py, band.py and test_band.py (finding 9).
- Carried rules against tally.mjs: dedup by `m.id ?? requestId ?? uuid`, `<synthetic>` skipped, TTL-split fallback, 16 MiB chunks, SEEN 5000, ttl from main. All match.

## Trail
- Read: d-2122c.txt; band.py (all); test_band.py (all); register.js (all); price.py (all); the B12 card and F102/F103 (part4b-4); tally.mjs, lines 40-185; the old register.js (diff); worklist register.tsx (SCRIPT, run); budget.py, lines 108-169; crap_ratchet.py header.
- `git diff --stat origin/main...187f5a8`: 7 files, +522 -3. `git ls-remote origin refs/heads/w/t-2122`: empty.
- Control: `python -B -m pytest forge/tests/test_band.py forge/tests/test_score.py -q` gave `87 passed in 5.87s`.
- M1: `--old '"cache_write": t["cache_write_5m"],' --new '..._5m"] + t["cache_write_1h"],'` gave `14 passed`, `outcome: survived`.
- M2: `--old ' or s.get("stamp") != want or ' --new ' or '` gave `1 failed ... test_price_is_the_one_source - KeyError: 'un...`, `outcome: killed`. The KeyError is raised in the test body, not at import.
- M3: `--old 't["cache_write_1h"] > 0 or e["last"].get("ttl1h") is True' --new 't["cache_write_1h"] > 0'` gave `14 passed`, `outcome: survived`.
- Crash inputs (scratchpad b12w, band.report in-process): `CRASH KeyError 'in'`, `CRASH TypeError unhashable type: 'list'` (twice), `CRASH TypeError can only concatenate str (not "int") to str`.
- Live: `band.py 0e4776ae...` took 387 ms, then 187 ms (wall, rates header-only); band.report with PR 18 rates took 322 ms, then 16 ms.
