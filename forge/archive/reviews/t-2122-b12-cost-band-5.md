verdict: fit_with_fixes -- 0 blocking, 4 fix before merge (N12-N15). N10 is closed for all 16 W4 forms and the builder's rows, but one form class is still open: an offset with minutes 60-99 (N12). N11 is closed for every dispatched form. A null count is handled right but no row guards it (N14, own mutant s7 survived). The cache_creation sibling is open (N13). untrusted() is a clean move. All five deviations are fit. m1-m6 were killed and s7 survived.

f021d37 forge/tools/band.py: fit_with_fixes -- N12 (INSTANT :25), N13 (counts_ok :63), N15 (:49 and :63)
f021d37 forge/tests/test_band.py (tests): fit_with_fixes -- N14. Rows j5 to j21 kill m3 to m6. Expected values come from review 4 N10/N11 and D-14. Test lines are 194 and code lines 219 (`grep -c .`), so the volume rule holds
N10: closed except N12 -- see W5 below
N11: closed except N13 and N14 -- see W6 below
untrusted(): fit, a move plus two new checks. Each silent skip gives what it gave before (W6): type user, usage absent, usage null, `<synthetic>` with a bad count, `<synthetic>` with usage 5. A bad model together with a bad count gives one bad, not two. So does a bad speed with a bad count. A bad copy does not use up the dedup key: a bad copy then a good copy with the same id gives bad 1 and folded 4
deviation 1 (7-digit fraction kept, `:61Z` row instead): fit. Python 3.12.10 keeps `.1234567Z` and node v26 reads it (1796119200123). The `:61Z` row (j19) is the one that kills m3. The dispatch's premise was wrong. The builder followed the invariant
deviation 2 (the message-5 row carries `usage` in uuid): fit. A line with type assistant, message 5 and no `"usage"` bytes is dropped by read_line's prefilter, uncounted (W6). That is inside the dispatched invariant, not a hole. Such a line has no usage object and so no money, which is the carried skip "lines without usage". The bad count depends on unrelated bytes, but that comes from the old prefilter and was accepted in review 3
deviation 3 (the two TTL keys checked): fit. It is the N11 class on its nested carrier, and row j10 kills m4
deviation 4 (null message counted as bad): fit. `j.get("message", {})` keeps absent and null apart. Bad is the safe direction: the line is shown, and it holds no money to fold. My scan found no message that is not a dict among 252,905 real assistant lines
deviation 5 (the move, fold about 9): fit. By reading (radon and mccabe are not installed here): fold 9 (7 ifs and 1 `or` at :101, plus 1 `or` at :117, plus base 1), untrusted 7 (a conditional, a 5-operand `or` (+4), one `and`, base 1), counts_ok 4 (a conditional, a for, an if, base 1). estimate, not verified; CI's ratchet decides
DUPLICATION AND CONSISTENCY: N15 -- counts_ok re-lists the six count keys and copies line :49 byte for byte from usage_tokens. I grepped `ephemeral_` and `cache_creation` in forge/ and measure/ *.py. Only band.py hits, and the positive control is :49/:50/:63/:65
CODE QUALITY: N15. Nothing else found: no function is over 60 lines or nested more than 2. `u.get("speed")` is read twice (:71, :106), which is trivial and not a finding
one road: fit -- no language, project or runner branch was added
VARIETY: fit_with_fixes -- an unknown count or message is now counted. A wrong-typed cache_creation still shows as a known "no split" (N13)
AR-n: fit -- the commit names AR-27 and D-14. Output keys are unchanged, and register.js is untouched
ratchet rows: none -- nothing under forge/baselines was touched
class completeness: surface 1 is the timestamp. I walked 33 forms (W5): case, separator, fraction (comma, empty, 1 and 7 digits), the bounds of hour, minute and second, offset hours 19, 23 and 24, offset minutes 59, 60 and 99, -00:00, an offset with seconds, a non-ASCII digit, a trailing space, a trailing newline, year 0000. Open: N12. Surface 2 is the usage counts. I walked str, bool, negative, 1.0, null and absent at the top level, a str and a null TTL count, and cache_creation as "x", 5 and a list. Open: N13, N14
probe: 7 runs (m1-m6 with the builder's texts from t-2122-5/mut.py, and s7, my own), as the DoD asks for seven. That is over the role's cap of 3; the dispatch decides. Each run used mutate_once.py --root C:/QAFactory/forge2-wt/t-2122 --target forge/tools/band.py --test forge/tests/test_band.py --pytest. Control: status was empty and test_band.py gave 40 passed. m1 killed, m2 killed, m3 killed, m4 killed, m5 killed, m6 killed. s7 survived (`natural(d[k]) or d[k] is None`, a null count folded as 0). sha256 4e4d24b98a72 was equal before and after, and status was empty after

## Findings
N12. Fix before merge, not blocking. band.py:25. INSTANT accepts any two digits for the offset minutes, and Python 3.12 fromisoformat reads `+00:60` as +01:00, `+00:99` as +01:39 and `+05:75` as +06:15. Date.parse gives NaN on all three, so the pane draws `NaN:NaN`, which is the N8/N10 defect. Witness W5: `2026-12-01T10:00:00+00:60` comes out of band as kept, and Date.parse gives NaN. Real data has no offsets: all 252,905 stamps end in Z. Smallest fix: write the offset as `[+-](?:[01]\d|2[0-3]):[0-5]\d` in INSTANT, and add `2026-12-01T10:00:00+00:60` to the None row list.

N13. Fix before merge, not blocking. band.py:63 and :49. A cache_creation that is present and not a dict ("x", 5, a list) is read silently as "no TTL split". cache_creation_input_tokens is then folded as a 5m write, which understates a 1h write's money. This is the N11 class on the field that picks the bucket, and speed beside it is counted. Witness W6: `{"input_tokens":1,"cache_creation":"x","cache_creation_input_tokens":7}` gives bad 0 and folded 8. Row j6 hides this: it reads as if it covers "x", but 2.5 is what makes it bad. Real data costs nothing: cache_creation is a dict on all 252,905 lines. Smallest fix: counts_ok returns False when `"cache_creation" in u and not isinstance(u["cache_creation"], dict)`, plus one row `("cache_creation", "x")` in the one-bad-count list.

N14. Fix before merge, not blocking. test_band.py, the one-bad-count list. A null count is present and not natural(). band.py handles it right (W6: `input_tokens: null` gives bad 1, folded 0), but no row guards it. s7 survived: `natural(d[k]) or d[k] is None` passes all 40 rows. Smallest fix: add `("input_tokens", None)` to that list.

N15. Fix before merge, not blocking. band.py:49 and :63-65. This is copy-paste: the cache_creation fallback is the same line twice, and counts_ok re-lists the keys that usage_tokens reads. If a key is added to one and not the other, it folds unchecked. Smallest fix: one module tuple of (carrier, key) pairs, or a `split(u)` helper that returns `(u, cc)`, used by both. The same edit takes N13's check.

## Seam and class notes
- register.js still reads last_ts through Date.parse (:36). The band's output keys are unchanged.
- The builder's report was not handed to me, so I could not check its `similar:` and `friction:` lines. I took the deviations as the dispatch stated them.

## Spot-checks
- "the scan of 252,535 lines found no count that is not natural and no message that is not a dict": reproduced with my own scan_cc.py, now at 252,905 lines. It found no odd `*_tokens`, and every message and cache_creation was a dict. The positive control: the same scan counted all 252,905 stamps as `Z`.
- "fold about 9": my count is 9 (see deviation 5).

## Trail
- Read: d-2122l.txt, d-2122k.txt, review 4, the diff 9e8a9ef..f021d37 and its message, band.py whole, test_band.py :140-200, t-2122-5/mut.py and scan.py, t-2122-4/wit4.py.
- `git diff --check 9e8a9ef..f021d37`: clean. eol: i/lf w/lf on both files.
- `python -B -m pytest forge/tests/test_band.py forge/tests/test_score.py -q`: `113 passed in 7.78s`
- Control: `python -B -m pytest forge/tests/test_band.py -q`: `40 passed in 0.85s`
- The mutant kills were runtime FAILs, none at import. m1 `test_rates_edit_mid_run_is_never_sealed_as_current`, m2 `[j0-0-1-None]`, m3 `[j19-1-0-None]`, m4 `[j7-0-1-None]` and `[j10-0-1-None]`, m5 `[j12..j14-1-0-None]`, m6 `[j11-0-1-None]`. s7: `outcome: survived`.
- W5 (t-2122-6/wit5.py, node v26.13.0, band.instant over 33 forms): every form came out null except `Z`, `.123Z`, `.1234567Z`, `.1Z`, `+01:00`, `-00:00`, `+23:59`, which are all read by Date.parse, and `+00:60`, which is kept with Date.parse NaN. The trailing space, trailing newline, comma, `+24:00`, `T24:00:00Z`, `:60Z`, `+12:30:15` and the non-ASCII digit all came out null.
- W6 (same script): str, bool, -5, 1.0, null, a null cc_input, a str TTL 5m and a null TTL 1h each gave bad 1, folded 0. An absent count gave bad 0, folded 3. cc "x", 5 or a list with cc_input 7 gave bad 0, folded 8. Message null gave bad 1, absent bad 0, and 5 with the usage word bad 1. Usage absent or null, synthetic with a bad count, synthetic with usage 5, user with a bad count and user with message 5 all gave bad 0. A bad model with a bad count gave bad 1, and so did a bad speed with a bad count. Message 5 without the usage word gave bad 0.
- A one-liner with fromisoformat and node for the offsets `+00:60`, `+00:99` and `+05:75`: Python read all three and Date.parse gave NaN. Python refused `+23:60`.
- Temp worlds lived under t-2122-6 and were removed by the script. Real transcripts were only read.
