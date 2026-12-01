verdict: fit_with_fixes -- 0 blocking, 2 fix before merge (N10, N11). N6 is closed: the rates tag is read once before load_state and seals the write, and the round-3 W1 shape now gives next run == cold run. N7 is closed for every row it named. N8 is not closed in full: four forms that fromisoformat reads and Date.parse does not still reach the pane as NaN (N10). dedup_key is a pure move. m1, m2, m3 and s4 were all killed.

340d564 forge/tools/band.py: fit_with_fixes -- N6 closed (rates_tag :142-150, tag at :204, used at :205 and :226). N7 closed as dispatched (:79-84, :106-108). N8 partly closed (N10). Wrong-typed counts are still zeroed silently (N11)
340d564 forge/tests/test_band.py (tests): fit -- the new row test_rates_edit_mid_run_is_never_sealed_as_current kills m1. Table rows j0 to j2 and j4 kill m2 and m3, and the `["usage"]` line is a row. Expected values come from review 3 N6 to N8 and D-7. 188 test lines against 201 code lines (`grep -c .`), so the volume rule holds
N6: closed -- see W1 below
N7: closed -- model 5, model "", model True and usage 5 each give bad 1. `["usage"]` and `"usage"` lines give bad 1. The silent skips stay where dispatched. Siblings are open (N11)
N8: not closed -- N10
dedup_key: fit, a pure move -- the expression is byte-identical to the replaced line (m is always a dict, :77). It returned the same value on 7 cases (no id; a non-str id falling back to requestId; a list id; "" falling back to uuid; a str id; None with a non-str requestId falling back to uuid; a bool id). A repeated non-str id with requestId "r" folded once
DUPLICATION AND CONSISTENCY: none found beyond review 3's declined N9 -- I grepped `fromisoformat` over forge/ and measure/ *.py: band.py:64, words.py:105, worklist.py:64 and price.py:35. The other three are date-only, so no instant parser exists to reuse. price.py:35 uses `DATE.fullmatch` before fromisoformat, which is the guard instant() lacks (N10)
CODE QUALITY: none found -- instant() is 9 lines and dedup_key is 3. fold is 21 lines with nesting at most 2. The builder says complexity 14; I did not re-measure it (CI's ratchet decides). Two missing spaces (band.py:95 `,"model"`, :155 `"sha256":hashlib`) and the respaced parametrize line in test_band.py are style only, not findings
one road: fit -- no language, project or runner branch was added
VARIETY: fit_with_fixes -- an unknown rates state is a rescan. A str count is an unknown that shows as a known 0 (N11)
AR-n: fit -- the commit names AR-27, the invariant N6 serves
ratchet rows: none -- nothing under forge/baselines was touched
class completeness: surface 1 is the rates tag. I walked these cases: an edit before the tag (the tag sees the new state), an edit between bucket calls (W1), a delete mid-run (next tag `none:p`, so a rescan), the price flag (one per process), and money() at the end, which is display only. Surface 2 is the transcript line. I walked model (int, bool, ""), usage (int, null), message (int), `<synthetic>` with a bad usage, type user, the counts (bool, negative, str) and non-object lines with and without the word usage. Open: N11. Surface 3 is the timestamp. I walked 16 forms (W4). Open: N10
probe: 4 runs (m1, m2, m3, and s4, my own), as the DoD asks for four. Each used forge-repo/ai-packages/qa-factory/scripts/tests/mutate_once.py --root C:/QAFactory/forge2-wt/t-2122 --target forge/tools/band.py --test forge/tests/test_band.py --pytest. Control: status was empty and test_band.py gave 25 passed. m1 (the writer recomputes rates_tag at write): killed. m2 (a non-str model skipped uncounted): killed. m3 (instant keeps any str, `str(v)` in place of fromisoformat): killed. s4 (dedup_key drops `isinstance(i, str) and`): killed. sha256 c4f03dbf... was equal before and after each run, and status was empty after

## Findings
N10. Fix before merge, not blocking. band.py:59-67. instant() accepts every form Python 3.12 fromisoformat reads. Some of those forms Date.parse (node v26) reads as NaN, so register.js coolLine prints `NaN:NaN`. That is the N8 defect, and it breaks the dispatch's invariant that "the pane never sees a string Date.parse cannot read". Witness W4: band keeps each of `2026-W48-2`, `20261201T100000Z`, `2026-12-01T10` and `2026-12-01T10:00:00+00`, and Date.parse gives NaN on each. Neighbours on the same surface: a naive `2026-12-01T10:00:00` is kept and Date.parse reads it as local time (09:00Z here), so the countdown is one zone off. A date-only `2026-12-01` is kept as midnight UTC. Neither is an instant. The safe direction holds: `...z` (lower case) and RFC 1123 are dropped to null, so no cool line is drawn.
Smallest fix: in instant(), return v only when `re.fullmatch(r"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:\d\d)", v)` matches and fromisoformat also passes. This is the price.py:35 shape, and re is already imported. Rows go in the same table: `2026-W48-2` -> None and `2026-12-01T10:00:00` -> None. The real `...Z` and `.123Z` stamps stay kept.

N11. Fix before merge, not blocking. band.py:42-51 with :91-94. This is a sibling of N7 on the same surface. A count that is present but wrong-typed is folded as 0, with calls +1 and bad 0. W3: input_tokens `"1500"`, True and -5 each give bad 0, in 0, and model `model-a`. A str count understates the money silently, while a wrong-typed speed or model is counted. The table row j5 (`"input_tokens": "1"`, True, -1 -> folded 0, bad 0) asserts this behaviour, so the D-7/E4 row came from review 2 N4. A second sibling: an assistant line whose `message` is 5 is skipped silently (bad 0), while `usage: 5` is counted. Smallest fix: a count key that is present and not natural() does `e["bad"] += 1; return` in fold, as speed does. A message that is present but not a dict counts the same way. Rows j5 and j6 become bad 1, plus a row for `message 5`. This changes rows that the spec named, so whether to fix it in this round is the Architect's decision. It is not a blocker, because the counts were typed and judged fit in review 3 (E4).

## Seam and class notes
- band.py's output keys are unchanged. register.js is untouched and still reads last_ts through Date.parse (:36).
- A limit of the stat proxy, older than this round (F4), and not an N6 regression: the tag is (mtime_ns, size, flag). Suppose rates goes A to B during run N (cut under B, sealed under tag A), and then before run N+1 it is restored to A with a preserved mtime and size (cp -p, a backup). Then run N+1 trusts buckets cut under B. A cheap hardening for the Architect to weigh: write the state only when `rates_tag(rates) == tag` at write time. This is a proposal, not a finding.
- The budget.py analog stays L-30.

## Spot-checks
- "the same tag seals the write": report :204 computes it once. :205 and :226 are its only uses, and stamp() no longer stats anything. m1 confirms it.
- "fold 14 after dedup_key": not reproduced (no radon here). I counted the branches by reading, and the result is consistent with under 15. estimate, not verified.
- The negative grep `fromisoformat` came with a positive control: it hit band.py:64 itself.

## Trail
- Read: d-2122j.txt, d-2122i.txt, review 3, the diff f173b65..340d564 and its commit message, band.py whole, register.js :25-45, test_band.py :1-60 plus the diff, and t-2122-2/wit.py.
- `git diff --check f173b65..340d564`: clean. eol: i/lf w/lf on both files, unchanged.
- `python -B -m pytest forge/tests/test_band.py forge/tests/test_score.py -q`: `98 passed in 5.04s`
- Control: `python -B -m pytest forge/tests/test_band.py -q`: `25 passed in 4.25s`
- Every mutate_once outcome was killed by a runtime FAIL, not an import error. m1 failed `test_rates_edit_mid_run_is_never_sealed_as_current`. m2 failed `test_transcript_fields_are_typed_in_fold[j0-0-1-None]`. m3 failed `[j4-1-0-None]`. s4 failed `[j8-2-0-2026-12-01T10:00:00Z]`.
- scratchpad/t-2122-4/wit4.py (round-3 wit.py adapted to rates_tag) printed:
  - `W1 round-3 shape (cut, then edit) : during 0.0002 | next 0.002 | cold 0.002` (round 3: next 0.0002)
  - `W1 edit-before-first-bucket : during 0.002 | next 0.002 | cold 0.002`
  - `W2 non-ASCII: trusted True`
  - `W3 model5 | bad 1`, `modelEmpty | bad 1`, `usage5 | bad 1`, `model True | bad 1`, `usageNull | bad 0`, `message5+usage | bad 0`, `synthetic usage5 | bad 0`, `user usage5 | bad 0`, `count True | bad 0 in 0`, `count -5 | bad 0 in 0`, `count '1500' | bad 0 in 0`, `list with usage | bad 1`, `list without usage | bad 0`, `str with usage | bad 1`
  - W4/W5 (node v26 on band's output): `"t" band-> null`, `"2026-12-01T10:00:00.1234567Z" band-> kept | Date.parse 1796119200123`, `"2026-12-01T10:00:00+0000" kept | 1796119200000`, `"2026-12-01 10:00:00Z" kept | 1796119200000`, `"2026-12-01T10:00:00z" band-> null`, `"2026-W48-2" kept | NaN`, `"20261201T100000Z" kept | NaN`, `"2026-12-01T10" kept | NaN`, `"2026-12-01T10:00:00+00" kept | NaN`, `"2026-12-01T10:00:00" kept | 1796115600000`
- Temp worlds lived under t-2122-4 and were removed by the script. The real state and home were never touched.
