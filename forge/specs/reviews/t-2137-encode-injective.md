# t-2137 critic verdict: ratchets.encode injective (t-2128 H3) at 6fd305a

diff 1e605c6..6fd305a (ratchets.py +10 -3, test_ratchets.py +7): fit_with_fixes -- 0 blocking findings, 3 fixes for this round (F1 class residual, F2 test row, F3 commit naming)
injectivity of encode: fit -- `encode = space(re.sub("%", "%25", text))` is the escape-the-escape-char-first scheme, so it can be decoded: `%25` -> `%` and `%20` -> the whitespace class, read left to right. 7 distinct inputs (`a b`, `a%20b`, `a%b`, `a%25b`, `a%2520b`, `a  b`, `a%20%20b`) give 7 distinct outputs. One known non-injectivity stays, as N23 always had it: every whitespace character maps to `%20` (`a\tb` == `a b`). It is outside H3 and harmless, because a site's whitespace kind carries no meaning
callers walk (raw text -> encode, built id -> space): fit_with_fixes -- every `encode` caller passes raw text (crap_ratchet.py:59, lint_ratchet.py:53, rule_cuts.py:207 and 279, size_ratchet.py:65, 79 and 89), so nothing is escaped twice. The space-only callers that get a built id or a constant are fine: ratchets.py:173 for list-row keys, 334, 456, size_ratchet.py:110 and 151. Four space-only callers still get RAW text, so their output stays non-injective (F1)
stored ids unchanged: fit -- 0 json/yaml/yml files under forge/, factory/ or .claude/ hold `%`. Positive control: the same grep over `*.py` gives 34 files. forge/baselines does not exist in this tree, so no crap or lint row is stored. 0 tracked paths hold `%` or a space. universality-names.json has 39 names (none with whitespace) and 0 allow rows
finding of raw text with a literal %: fit_with_fixes -- this is where the output collides (F1). `finding("x.md::a b")` and `finding("x.md::a%20b")` both print `new: x.md::a%20b d`. A raw `x.md::50% rule` prints `50%%20rule` through finding, while rule_cuts' `paired:` line prints the same place as `50%25%20rule`. So one tool prints one place in two forms
tests: fit_with_fixes -- the new table kills the dropped `%` escape (M1) and the str.replace swap (M3, at the size_ratchet door). M2 survived: putting `label` back on `encode` breaks no row (F2). The second assert is the same constant line in all 4 parameter rows
DUPLICATION AND CONSISTENCY: fit -- no second encoder. I grepped `%20|%25|quote\(|urllib` (case-insensitive) over forge/*.py: the only encoder is ratchets.py `encode`/`space`. Positive control: the same grep hits ratchets.py:47 and :53. `space` reuses the old body; it is not a copy
CODE QUALITY: fit_with_fixes -- both new functions are 1 line with no nesting. Both docstrings match the bodies, and the re.sub comment is verified by M3. One finding: the test assert that does not use the row's parameter (F2)
one road: fit -- no language, runner or project branch; one helper for every list tool
VARIETY: fit -- a non-string id still raises TypeError, which `ids` maps to exit 2 (row 21). M3 (str.replace raises AttributeError, which escapes) was killed at `test_mechanism_lines[21-2-...]`
architecture: fit_with_fixes -- the diff touches AR-20 (raises named: a colliding id hides a raise key) and AR-27 (an unknown never passes: H3 was a new item passing unseen). The 6fd305a message names neither (F3). Producer `encode` and its readers were walked both ways: `items(HEAD) - items(base)` both use encode; `covers`/`owed` print through `finding` -> `space`, so the printed id equals the item. Positive control: M1 turns 4 rows red
ratchet rows: no raise. forge_code goes 6043 -> 6048 (+5 nonblank lines from this diff: numstat +10 -3 in ratchets.py, minus 2 blank lines), ceiling 6000 unchanged. Red already before this diff, waiting on L-31; not a finding
class completeness: the id surface (encoding), walked over every `encode`, `space`, `label` and `finding` caller in forge/tools, plus the raise-key producer `names_removed`. Neighbours: whitespace kind (above), empty string (row ""), non-string (M3), double escape (M2). Residuals are F1, fixed in this round
probe: 3 runs (M1 killed, M2 survived, M3 killed), sha256 equal after each run, `git status --porcelain` empty before and after; control run green (325 passed)

## Findings

F1 (fix in this round; blocks the merge: no -- label/finding output is byte-identical to the base, because the old `encode` == the new `space`, so nothing regressed. The rest of H3's own surface ("every other ratchet's printed label") is still non-injective). Four sites pass RAW text to the space-only helpers. One more builds a raw raise key:
- ratchets.py:58 `label`, tuple branch (universality's raw `(file, token)` keys). Witness: `raised(...)` with two allow rows added, `("a b.md","x")` and `("a%20b.md","x")`, returns ONE key `{'a%20b.md::x': ...}`. So one `ratchet-raise` line covers two new rows (AR-20), and their `new:`/`stale:` lines print the same. Fix: `"::".join(map(encode, key)) if isinstance(key, tuple) else space(key)`.
- ratchets.py:450 `finding(where, "cannot parse: ...")`: `where` is a raw path. Fix: `finding(encode(where), ...)`.
- universality.py:69: the Cyrillic identity `"%s::cyrillic" % rel` is built raw and printed at ratchets.py:452 through `space`. Fix: build it with `ratchets.encode(rel)` (F1 of N23: encoded where built).
- rule_cuts.py:300 `ratchets.finding(place, ...)`: a raw place, while :207 and :279 print `encode(place)`. Fix: `ratchets.finding(ratchets.encode(place), ...)`. Carry ids hold no `%` or whitespace, so their output is unchanged.
- universality.py:87 `names_removed` returns the raw word as a raise key. A removed multi-word name `test rail` prints the door `ratchet-raise: universality-names.json test rail -- ...`, and RAISE_RE (`(\S+) (\S+) -- (\S+)`) cannot parse that door. A line naming `test%20rail` fails `k == key`, so the raise can never be made (it fails closed, but the door is dead). This is the same surface, pre-existing, and has no live instance (0 multi-word names). Fix: `{ratchets.encode(word): ...}`. universality.py and rule_cuts.py are outside this node's two files, so the Lead widens the round or sends a sibling builder (named with their files).
- One row: `ratchets.label(("a b", "x")) != ratchets.label(("a%20b", "x"))`, beside the encode table.

F2 (fix in this round; blocks the merge: no) test_ratchets.py:164. The `finding(encode("a%20b"))` assert ignores the row's parameter, so it runs identically 4 times. And no row kills M2 (`label` back on `encode`). M2 is not an equivalent mutant: a crap site built for `a%b.py` is `a%25b.py::f`. Under M2 its `new:` line prints `a%2525b.py::f`, and `raised` keys it `a%2525b.py::f`, so a `ratchet-raise: crap.json a%25b.py::f -- W-1` line that names the stored id never matches. Smallest fix: replace line 164 with `assert ratchets.label(want) == want and ratchets.finding(want, "d") == "new: %s d" % want`. It depends on the row, keeps the finding check, and kills M2 (under M2, `label("a%2520b")` is `a%252520b`).

F3 (fix in this round; blocks the merge: no) commit 6fd305a: the message names no AR-n, though the change is to AR-20 and AR-27 behaviour. Fix: the fix-round commit names `AR-20, AR-27`. Its `mechanism: forge/tools/ratchets.py` line names an existing file, so size_ratchet prints `ignored: mechanism line ... names no new item`. That is harmless, but the line carries nothing.

## Seam and class notes
- ratchets.py is the shared module of every list tool. The change is additive: one new helper, and `label`/`finding` behave as at the base. Only `encode` output changes, and only for a text holding `%`; no stored id holds one (measured above).
- A hand-written row id holding a bare `%` (e.g. `50%.py::f`) now goes stale beside the new site `50%25.py::f`. The two print differently, so the encoded form can be copied. This is unlike the X5 whitespace case that `ident` refuses, and needs no guard.
- Line endings: committed blobs of both files are LF at the base and the head (0 CR); the CRLF in the worktree is autocrlf. The form is kept.
- Siblings: the dispatch states B14 parts do not touch ratchets.py. I did not verify this independently.

## Spot-checks
- Builder's witness "325 passed": reproduced (control run below).
- "forge_code 6048": `size_ratchet.py --root . --base 1e605c6` printed `forge_code: 6048 nonblank_lines (ceiling 6000)`. This is consistent with +5 nonblank lines.
- "re.sub so a non-string id still raises TypeError": `encode(5)` raises TypeError (witness), and M3 was killed at row 21.
- "label and finding never escape a built id twice": `finding(encode("x.md::50% rule"))` printed `new: x.md::50%25%20rule d`. Positive control for the opposite: a raw text prints `50%%20rule`.
- Commit message: ASCII, no Cyrillic (script check: `cyrillic: False`).

## Probes
Runner: scratchpad t2137c-probe/mutate.py `--root C:/QAFactory/forge2-wt/t-2137` (byte copy, mutate, pytest, restore, sha256 compare). Control: the DoD set was green in the same tree before the first mutant, and `git status --porcelain` printed nothing.
- M1 ratchets.py `return space(re.sub("%", "%25", text))` -> `return space(text)`, test_ratchets.py: killed, `FAILED ...test_encode_injective[a%20b-a%2520b]`, `4 failed, 148 passed in 7.99s`; sha256 54ffae72957b289a == 54ffae72957b289a.
- M2 ratchets.py `return space("::".join(key) ...)` -> `return encode("::".join(key) ...)`, test_ratchets.py: survived, `152 passed in 8.90s`; sha256 equal (F2).
- M3 ratchets.py `re.sub("%", "%25", text)` -> `text.replace("%", "%25")`, test_budgets.py `-k test_mechanism_lines`: killed, `FAILED forge/tests/test_budgets.py::test_mechanism_lines[21-2-gate-rules.yaml: each row needs]`, `1 failed, 20 passed, 78 deselected in 32.56s`; sha256 equal.

## Trail
- Read: dispatch d-2137c; t-2128 review 4 (H3); `git diff 1e605c6 6fd305a` and the 6fd305a message; ratchets.py `judge_raises`, `judge_list`..`conclude`, `ident`; size_ratchet.py `items`..`judge_row`; crap_ratchet.py `function_rows`; lint_ratchet.py `ident_of`; rule_cuts.py `cuts_of`..`cover`; universality.py `key_of`..`SPEC`.
- Grep `\b(encode|label|finding|space)\(` over forge/*.py: 7 encode sites, 4 label sites and 8 finding sites in forge/tools, as walked above.
- Witness (pure calls, tree untouched): `label(('a b.md','x'))` and `label(('a%20b.md','x'))` -> `a%20b.md::x` both; `raised(...)` -> one key for 2 added rows.
- Stored-data grep: `grep -rlI --include=*.json --include=*.yaml --include=*.yml '%' forge factory .claude` -> 0; control `--include=*.py` -> 34.
- DoD, `python -B -m pytest forge/tests/test_ratchets.py forge/tests/test_budgets.py forge/tests/test_rule_cuts.py -q`: `325 passed in 58.72s`.
