verdict: blocker -- 9 of the 10 findings of review 1 are closed (F9 is L-30 by the dispatch). M1 and M3 are now killed. The live session prices from main's six rows: 100.65417373 USD. One new finding blocks: valid() still trusts the contents of `last`, so a state entry with `"last": {"model": 5}` gives `model: 5`, and register.js throws on every frame (seen under node). That is the F2 class, which the card edge covers: "of another schema -> full rescan (never a crash)". The F2-guard mutant M4 survived. failure_class: capability

6453f4b forge/tools/band.py: blocker -- F2, F4, F5 and F6 are closed; `last` is left unchecked (finding N1); the int predicate is copied (finding N4)
6453f4b forge/mods/cost-band/hooks/register.js: fit_with_fixes -- F1 is closed (the exit code is read and an object without main/sub is an error); an error after a good run is hidden behind stale figures (finding N2)
6453f4b part4b-4 card B12 deps, F103 (b), Tests summary: fit -- F8 is closed; `c1-4` now has 0 hits in the part (case-insensitive), against 3 in af2ffd6
6453f4b forge/tests/test_band.py (tests): fit_with_fixes -- F3 and F7 are closed and every new row names its source; M4 survived (finding N3); the stamp row pins an internal string (finding N5)
F1: closed -- register.js reads `r.exitCode !== 0` and takes stderr's last line or `band.py exit <n>`; a parsed object without main or sub becomes `band.py: no figures`. Witness under node, with a stub band.py that exits 1 and prints nothing: `/cost-band json` gives `{"data": null, "error": "band.py exit 1"}`, and the frame shows `cost-band: band.py exit 1`, not a throw
F2: closed for the four inputs of review 1 -- tally_ok covers totals and by_bucket, seen holds only str, ident is taken only when it is a non-empty str, and a non-str speed is counted in bad and not folded; test_wrong_typed_input_is_never_a_crash has a row for each. Left open: the `last` neighbour of the same entry (N1), and the value half of tally_ok, which no row reaches (N3)
F3: closed -- M1 killed (`assert 3.25 =...`, test_price_is_the_one_source) and M3 killed (test_tokens_per_bucket_from_fixture); both expected values come from the row value and the card text
F4: closed -- stamp() appends `:p` or `:-`. I traced test_stamp_follows_price_import: without the flag, the cached bare bucket `model-a` has no row once both rows carry prompt_over 100, so the run gives unknown_rate and the row kills that mutant
F5: closed -- scan is with / while / if at 3 levels; with / while / for is also 3
F6: closed -- `root` is `<root>/projects`, and test_band.py asserts it
F7: closed -- (a) the source-grep row is cut; (b) the duplicate offset-99999 lines are cut; (c) the mixed-currency row now asserts `refused, mixed currency` with sub on model-b in EUR
F8: closed -- see the card line above
F9: not a finding (dispatch) -- L-30 is in the main checkout's worklist.yaml with state open (grepped through the state field)
F10: closed -- the commit names AR-13, AR-14, AR-22, AR-27 and AR-28, each with its reason
DUPLICATION AND CONSISTENCY: N4 -- the tally_ok predicate copies count()'s `isinstance(v, int) and not isinstance(v, bool) and v >= 0`. Grepped `isinstance\(v, int\)` in band.py: 2 hits; same shape over forge/tools/*.py: band.py only. The pane follows B11's exitCode pattern (register.tsx run). L-30 stays the node for budget.py
CODE QUALITY: N1, N4. No function is over 60 lines and none is over 3 levels deep. crap_ratchet.own: fold 14, report 13, valid 9, money 9, scan 8, tally_ok 6, all at or under the limit of 20 when fully covered; CI is not run (branch not pushed)
one road: fit -- no language, project or runner branch was added; the stamp flag reads whether the import happened, not a name
VARIETY: blocker through N1 -- an unknown model, bucket or speed string still shows tokens and unknown_rate. A wrong-typed `last.model` from the state reaches the pane as a number, and the pane stops drawing. The part predates the variety map, so no walk is owed
AR-n: fit -- named in the commit; the producer-to-reader walk is in the Seam notes
ratchet rows: none -- no file under forge/baselines is touched
class completeness: surface 1 = band.py's state entry. I walked offset, totals, by_bucket, seen, last.model, last.ts, last.ttl1h, calls and bad (wit.py). Open: last.* (N1) and offset=True (N1). calls=-3 changes no output. Surface 2 = the transcript fields. I walked id, speed, model, counts, cache_creation and timestamp; timestamp is still unguarded (N1). Surface 3 = how the pane reads band.py's result. I walked exit code (closed), non-JSON stdout (caught by the outer catch), missing main/sub (closed), an error after good data (N2), and wrong-typed fields (N1)
probe: 3 mutants with mutate_once.py --root C:/QAFactory/forge2-wt/t-2122 on forge/tools/band.py against forge/tests/test_band.py. Control: status empty, then 88 passed. M1 killed, M3 killed, M4 (F2 guard) survived. band.py sha256 0be85a61... was the same before and after each run, and status was empty after

## Findings
N1. BLOCKING. forge/tools/band.py:39-43 (valid) and :83 (fold, `last`). valid() checks only that `last` is a dict. Its values go straight to the output. Witness (wit.py, band.report on a saved state with one field changed):
- `last.model = 5` gives `model=5`. register.js:133 then throws `(data.model ?? "?").replace is not a function` on every frame (harness case D).
- `last.ttl1h = "no"` gives `ttl=3600000`, a wrong 1h countdown.
- `last.ts = [1]` gives `last_ts=[1]`. Node reads Date.parse([1]) as 2000-12-31, so the pane shows a false red `кэш остыл`. The transcript side of the same field, `j.get("timestamp")` in fold, is still unguarded.
- `offset = True` passes the `>= 0` check and rescans from byte 1. The first line is cut, so bad_lines becomes 1 where it should be 0.

Smallest fix: valid() adds `not isinstance(e["offset"], bool)`, `isinstance(e["last"].get("model", ""), str)`, `e["last"].get("ttl1h", False) in (True, False)` (with `is True`/`is False`) and `isinstance(e["last"].get("ts"), (str, type(None)))`. fold takes `ts` only when it is a str, else None. Add a `("last", {"model": 5, "ts": [1], "ttl1h": "no"})` item to the loop of test_wrong_typed_input_is_never_a_crash.

N2. Fix before merge. register.js:63-76 with :126. Each error path sets `error` but leaves `data` alone, and render draws `error` only when `data === null`. Once a run has succeeded, any later failure stays invisible. The pane keeps showing the old tokens and price, which only grow, so the stale price is lower than the real one and looks current. Witness (harness case C): a good run, then a stub that exits 1 with a stderr line. `error` is set, yet the frame still reads `x · сессия 25 · ... · кэш —`. Smallest fix: when `data !== null && error`, render appends a yellow `' · cost-band: ' + error` Text to `top`.

N3. Fix before merge. forge/tests/test_band.py, test_wrong_typed_input_is_never_a_crash. M4, which drops tally_ok's value check (`set(t) == set(KINDS) and all(...)` becomes `set(t) == set(KINDS)`), survived with 15 passed. The by_bucket item `{"b": {"in": "x"}}` already fails the key-set check, so no row reaches the value check. Yet the value check is load-bearing: wit.py `totals all-str` rescans with the real code, and under M4 `add()` would raise TypeError. Smallest fix: make that item `{"b": dict.fromkeys(band.KINDS, "x")}`. `("totals", {})` keeps covering the key-set half.

N4. Fix before merge. band.py:36 and :47. tally_ok repeats count()'s predicate word for word. Smallest fix: `def natural(v): return isinstance(v, int) and not isinstance(v, bool) and v >= 0`, with `count(v) = v if natural(v) else 0` and tally_ok using `all(natural(v) ...)`.

N5. Fix before merge. test_band.py, test_stamp_follows_price_import, the clause `and band.stamp(r).endswith(":p")`. It pins the format of an internal string. The first clause already kills the no-flag mutant (traced under F4), so cut the second clause.

## Seam and class notes
- The spec edit touches three phrases of B12's own part and nothing else; nothing is reordered.
- Producer to reader: band.py's output keys are unchanged by the fix. register.js reads them as in review 1, and `root` now carries `<root>/projects` into `транскрипт не найден в <root>`.
- On the Windows Store alias (exit 9009, a message on stderr), the band now shows that message, cut to 200 characters, instead of throwing. That is informative. The card's `python не найден` remains the text for a failed spawn, which is a separate path.
- Base: `1ddad1f is origin/main: no` (origin/main is 750ed8f). In band.py, price.py and rates.yaml, the only difference from origin/main is measure/rates.yaml (+6 rows, PR 18), and the live price below uses those rows.

## Spot-checks
- Live, on main's rates.yaml: band.report on session 0e4776ae... gave 100.65417373 USD, tariff 2026-12-01..2026-12-01, agents 33, ttl 3600000, bad_lines 0, in 389 ms and then 14 ms. Review 1 gave 90.59896113 earlier in the same session.
- The claim "band.py never crashes on wrong-typed input" (commit subject): reproduced for the four inputs of review 1 and for totals all-str. It is false for the pane through `last` (N1).
- A negative with its positive control: `grep -ic "c1-4"` on part4b-4 gives 0 at 6453f4b and 3 at af2ffd6.

## Trail
- Read: d-2122d.txt; review 1; `git diff af2ffd6..6453f4b` (4 files, +74 -30); band.py (all); register.js (all); test_band.py (helpers and the changed rows); price.py bucket and pick; the commit message.
- `python -B -m pytest forge/tests/test_band.py forge/tests/test_score.py -q`: `88 passed in 2.57s`.
- M1 `--old '"cache_write": t["cache_write_5m"],' --new '..._5m"] + t["cache_write_1h"],'`: `1 failed, 14 passed ... test_price_is_the_one_source - assert 3.25 =...`, `outcome: killed`.
- M3 `--old 't["cache_write_1h"] > 0 or e["last"].get("ttl1h") is True' --new 't["cache_write_1h"] > 0'`: `1 failed, 14 passed ... test_tokens_per_bucket_from_fixture - Assert...`, `outcome: killed`.
- M4 `--old 'set(t) == set(KINDS) and all(isinstance(v, int) and not isinstance(v, bool) and v >= 0 for v in t.values())' --new 'set(t) == set(KINDS)'`: `15 passed`, `outcome: survived`.
- wit.py (scratchpad b12r2): `totals all-str -> same`; `last.model int -> DIFFERENT model=5`; `last.ts list -> DIFFERENT ... last_ts=[1]`; `last.ttl1h str -> DIFFERENT ... ttl=3600000`; `offset True -> DIFFERENT` (bad_lines); `calls -3 -> same`.
- harness.mjs (node v26.13.0, register.js copied as .mjs, $.process.run spawns the stub tree): `A exit 1, empty stdout: json -> { "data": null, "error": "band.py exit 1" }`; `A frame -> "cost-band: band.py exit 1"`; `C frame -> "x · сессия 25 · ..."` with error set; `D model 5 -> RENDER THROW (data.model ?? "?").replace is not a function`. `node -e Date.parse([1])` gives `2000-12-31T23:00:00.000Z`.
- crap_ratchet.own over band.py: fold 14, report 13, valid 9, money 9, scan 8.
