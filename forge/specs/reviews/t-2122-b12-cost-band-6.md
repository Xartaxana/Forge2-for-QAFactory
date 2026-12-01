verdict: fit -- 0 blocking. This is the closing round under D-17. N12, N13, N14 and N15 are each done as written. No row and no mutant broke: m1-m8 and s7 were killed, and test_band.py plus test_score.py give 119 passed. The builder's deviation (a null cache_creation counted as bad) is fit.

ff2bffc forge/tools/band.py: fit -- N12 (INSTANT), N13 and N15 (TOP, TTL, split(), counts_ok, usage_tokens)
ff2bffc forge/tests/test_band.py (tests): fit -- N14 row, N13 row, and N12 rows for None and for kept. Each new row kills a mutant: j11 kills s7, j12 kills m8, j22 kills m7. Expected values come from review 5 N12-N14 and the dispatch edges. Volume: 196 test lines against 225 code lines (`grep -c .`)
N12: fixed: band.py INSTANT, offset written as `[+-](?:[01]\d|2[0-3]):[0-5]\d`. test_band.py adds +00:60, +24:00 and +05:75 to the None list, and +01:00 and -23:59 to the kept list. Z is still kept (W1)
N13: fixed: band.py split() returns None for a present cache_creation that is not a dict, and counts_ok returns False on that None. The row `("cache_creation", "x")` is in the one-bad-count list. Absent gives {} and a dict passes through as before (W2)
N14: fixed: test_band.py one-bad-count list, row `("input_tokens", None)` (j11). It kills s7
N15: fixed: band.py TOP and TTL are the one list of the count keys. split() is the one reader of the split, and counts_ok and usage_tokens both use it. The copied line is gone
deviation (null cache_creation counted as bad 1): fit. A null is present and not a dict, so the edge "a present non-dict cache_creation -> bad 1" covers it word for word. "Absent stays as today" does not cover it, because `u.get("cache_creation", {})` still keeps absent and null apart. By the invariant, the reader cannot trust a null split to pick the 5m or the 1h bucket, so the line is counted as bad and not folded. That is the safe direction. Real transcripts hold no null there: in my rerun of scan_cc.py over 253,327 real assistant lines, `cache_creation dict` was 253,327 (W3)
DUPLICATION AND CONSISTENCY: fit. none found: I grepped `cache_creation`, `ephemeral_`, `TOP` and `TTL` in band.py. The only reader of cache_creation is split() (:52-55), and both callers are at :60 and :73. This closes N15
CODE QUALITY: fit. none found: split() is 3 lines, counts_ok is 2 statements, and usage_tokens is 5 lines. Nothing is nested deeper than 1
one road: fit -- no language, project or runner branch was added
VARIETY: fit -- an unknown split (non-dict or null) is now counted as bad, and an unknown offset gives None and is not drawn. Nothing blocks and nothing falls to a silent default
AR-n: fit -- the commit names AR-27 and D-14. Output keys are unchanged. register.js, price.py and rates.yaml are untouched (`git diff --stat f021d37..ff2bffc` shows three files: band.py, test_band.py and the review 5 file)
ratchet rows: none -- nothing under forge/baselines was touched
class completeness: I walked the N12 offset bounds (hour 23 and 24, minute 59, 60 and 75, sign + and -) and the N13 split forms ("x", None, absent, {}, a 1h dict). The silent skips of review 3 are byte for byte the same: the diff leaves untrusted() and fold untouched. Per D-17, no further shape was searched for
probe: 9 runs (m1-m6, s7, m7 and m8), as the DoD names them. That is over the role's cap of 3; the dispatch decides. The builder's mut6.py was run unchanged except that its WT line points at my byte copy, `scratchpad/t-2122-8/tree` (git archive ff2bffc). Each run used mutate_once.py --root <copy> --target forge/tools/band.py --test forge/tests/test_band.py --pytest. Control: test_band.py gave 46 passed on the copy. m1 killed, m2 killed, m3 killed, m4 killed, m5 killed, m6 killed, s7 killed, m7 killed, m8 killed. The copy's sha256 was equal before and after. The worktree's band.py stayed sha256 6010d689... before and after, and the worktree status was empty

## For the work list
- none

## Findings
none

## Seam and class notes
- split()'s docstring has two halves. The second half ("read as no split, a 1h write was folded as 5m") describes the old defect, not today's behaviour. usage_tokens still reads None as "no split", but counts_ok has already made that line bad, so no money comes of it. This is not a finding.
- The builder's `similar:` and `friction:` lines were not handed to me. I judged the one reported deviation as the dispatch stated it.

## Spot-checks
- "N13: counted bad, never folded": W2 shows counts_ok False for "x" and for None. untrusted() at :80 ends in `or not counts_ok(u)`, so fold never reaches usage_tokens for such a line. As a positive control, absent, {} and a 1h dict each give True, and `{ephemeral_1h: 7}` goes to cache_write_1h 7.
- "real transcripts hold no null cache_creation": reproduced by W3. As a positive control, the same scan counted all 253,327 stamps as `ts Z`.
- "m1-m8 and s7 killed" (commit message): reproduced by my own run, which killed all 9.

## Trail
- Read: d-2122n.txt; D-17 (`words.py show D-17`); review 5's verdict lines and N12-N15; `git diff f021d37..ff2bffc -- band.py test_band.py`; the ff2bffc message; band.py :28-30, :52-80; t-2122-7/mut6.py; t-2122-6/scan_cc.py.
- W1: INSTANT.fullmatch gives False for +00:60, +24:00 and +05:75, and True for +23:59, -23:59, Z and +01:00.
- W2: counts_ok gives False for `cache_creation "x"`, False for `cache_creation None`, True when absent, True for `{}`, True for `{ephemeral_1h:7}`, and False for `input_tokens None`.
- W3: `python -B -I t-2122-6/scan_cc.py` printed `{'assistant': 253327, 'ts Z': 253327, 'cache_creation dict': 253327}`.
- `git diff --check f021d37..ff2bffc`: clean. eol: i/lf w/lf on both files. The archive copy is CRLF (autocrlf), and its tests ran green, so it is valid for single-line mutant texts.
- `python -B -m pytest forge/tests/test_band.py forge/tests/test_score.py -q` in the worktree: `119 passed in 9.38s`.
