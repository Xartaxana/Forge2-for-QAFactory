# t-9277 critic: refs.json allow rows and two rewrites for the K1 plan (git diff fda84bd..22ff366, w/t-9275)

verdict: fit

## Rows (an allow row keys on file + token and covers every occurrence of the token in that file; each occurrence was read with refs.line_ref_tokens)

draft-2 / forge/tests/test_ratchets.py:53: fit -- quote of seeded text: L9 "its own trail lists forge/tests/test_ratchets.py:53"; the token is in lead/T5/input/digest-q9116.md:15 (the digest trail, which the reason names), 0 key.yaml hits; ab6dc5f test_ratchets.py:53 does hold a budgets.json line (read).
draft-2 / builder.md:8: fit -- quote: L20 quotes the builder/T7 catch substring "(builder.md:8, check (4))" verbatim (grep -o -F: 1 in T7 key.yaml), and L34 lists it as "builder/T7 catch `builder.md:8`".
draft-2 / test_token_tools.py:249: fit -- key text kept: L21 is the plan's replacement T7-1 catch, which keeps the locator the current catch and passage already hold ("the row at forge/tests/test_token_tools.py:249", 3 hits). It is a fact of the export: `git grep -n -i 'cannot read' ab6dc5f -- forge/tests/test_token_tools.py` -> `:249: (["check", "NO-SUCH-FILE"], 2, "cannot read", "Traceback")`.
draft-2 / builder.md:12: fit -- quote and printed output: L31 is the T5-3 catch substring being rewritten (grep -F "carriers_report.py` line (builder.md:12) included": 1). L34 is M12 (ii)'s positive control, which the grep prints.
draft-2 / .claude/agents/builder.md:37: fit -- quote: the builder/T5 new_text prefix `main:.claude/agents/builder.md:37` (L31, L34). origin/main builder.md line 37 is the "report lists every mechanism path" bullet (read), so the key's locator is not stale.
draft-2 / .claude/agents/builder.md:8: fit -- quote: the builder/T7 new_text prefix in L34's expected-hit list. origin/main line 8 is the FIRST bullet (read).
draft-2 / CLAUDE.md:6: fit -- quote: the builder/T7 catch "(CLAUDE.md:6 names trim.py as a pipe step" (1 hit), listed in L34.
draft / builder.md:12: fit -- quote and printed output: L9, L31, L120 are "the stale `(builder.md:12)`" in the T5-3 catch. L54, L132 are M12 (ii)'s printed positive control.
draft / forge/tests/test_ratchets.py:53: fit -- quote: L48 is "its trail line `forge/tests/test_ratchets.py:53`" of digest-q9116.md (same carrier as above).
draft / size_ratchet.py:2: fit -- printed output: L47 "fails `git apply --check` at size_ratchet.py:2, critic t-9267" restates forge/specs/reviews/t-9267-seeded-keys-k1.md finding 3 ("failed `git apply --check` at size_ratchet.py:2"). It is the location of an apply error, not a line to read. The 2 seeded hits (digest-q9116.md:12, lead/T5 key) are an unrelated coincidence.
draft / forge/tools/size_ratchet.py:3: fit -- printed output: L47 `error: patch failed: forge/tools/size_ratchet.py:3`, verbatim in the t-9267 review M5 trail line. 0 seeded hits.
draft / plan:2261-2264: fit -- printed output: L52 is the B9 row as printed (t-9267 trail M10). I reran it: `git show ab6dc5f:forge/calibration.md | grep -n '^| B9 '` -> `60:| B9 | owner 25.11 ~21:22 (plan:2261-2264) | ...`. L132 names the same printed token as a search term in the plan's trail, not as a citation. 0 seeded hits.

## Rewrites
M9 words.py: fit -- "forge/tools/words.py::the `cannot read` line" names the line that held :424 at merge-1203b (920c345, an ancestor of fda84bd): `print("refused: cannot read %s: %s" % (a.file, e.strerror or e))`. grep -n -F "cannot read" words.py: 1 hit, so the pointer is unique.
M9 ratchets.py: fit -- "forge/tools/ratchets.py::the `cannot be read` fallback" names :235 at 920c345: `(exc.strerror or "cannot be read")`. The phrase has 2 hits (235 code, 246 docstring), and "fallback" picks out the code line. Both rewrites keep every claim the old line numbers carried.

## Standing lines
tests: n/a -- data rows and plan text, no behaviour.
probe: none -- no new behaviour; the diff is allow rows and plan prose.
class completeness: walked every line-ref token refs.py finds in both plans (22 occurrences, 12 distinct file+token pairs, each covered by a row above). `refs.py check` judges stale rows across the whole allow list (siblings): green. No uncovered or plain citation is left.
duplication and consistency: none found -- no code. The 12 rows use the one allow-list judge (ratchets.judge_list via allow_key). A duplicate file+token pair would be refused by row_key; the check is green.
code quality: none found -- no code.
one road: fit -- every row goes through the one refs.json allow mechanism with a reason. No new exclusion form.
architecture / variety: no AR-n invariant touched -- the rows are data for the existing reader refs.py check, and no unknown value is defaulted.

## Trail
- git diff fda84bd..22ff366 (refs.json +60, k1-draft.md M9 line); refs.py docstring, line_ref_tokens and allow_key read.
- grep -rn -F "<token>" measure/seeded/forge, counts in the order of the rows: test_ratchets.py:53 1 (digest), builder.md:8 4, test_token_tools.py:249 3, builder.md:12 1, .claude/agents/builder.md:37 2, .claude/agents/builder.md:8 3, CLAUDE.md:6 1, size_ratchet.py:2 2, forge/tools/size_ratchet.py:3 0, plan:2261-2264 0. Positive control for the zero hits: the same command for builder.md:12 -> 1.
- forge/specs/reviews/t-9267-seeded-keys-k1.md finding 3 and trail lines M5 and M10 hold the printed outputs.
- `python -B forge/tools/refs.py check` -> 4 `not judged: outside the repository` lines (COORDINATOR.md), `legacy rows not judged against a base`, `refs: green`, exit=0.
