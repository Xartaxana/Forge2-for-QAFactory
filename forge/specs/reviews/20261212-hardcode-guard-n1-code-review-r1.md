# Hardcode guard N1 -- code re-review r1 (critic t-10234PKP, node L-114)

Reviewed: fix commit eb9186d4 on `w/t-10233PKP` (builder t-10233PKP) over 2423f46c, against r0 `forge/specs/reviews/20261212-hardcode-guard-n1-code-review.md` findings 1-3 and the dispatch edges. Findings 4 and 5 are the Lead's and not judged here; nothing r0 found fit is re-reviewed. Decisions stay the Lead's; this verdict proposes.

## Verdict lines

- N1 fix round: fit -- findings 1-3 fixed, 0 blocking, no new defect in the fix diff
- r0 finding 1 (`forge/mechanisms.json` row `forge/tools/snapshot.py` cost): fit -- fixed; the word diff 2423f46c..eb9186d4 changes only `115` -> `108`; 108 is true (`grep -c '\S'` = 108 at eb9186d4 and at f6803b47; snapshot.py untouched by the branch); mechanisms.json now differs from the base in 3 rows (the owned ones), 68 rows parse as JSON
- r0 finding 2 (`forge/tests/test_budgets.py::test_universality_forms`): fit -- fixed; the row is r0's replacement verbatim (test_budgets.py `test_universality_forms` table, row `{"w": "unit", "default_of": "key:x"}\nsmoke`); passes on the tool, and the named mutant goes red on exactly this row (probe below)
- r0 finding 3 (AR-1 not named): fit -- fixed; eb9186d4 message carries `Invariants kept: AR-1 a code hit's door is a data row (marker counts in factory/data only, K3)`, r0's text verbatim; the line sits in the fix commit, not an amended 2423f46c (r0 allowed either the builder's or the Lead's message) -- a squash merge keeps it only if the Lead's merge message carries both commits' `Invariants kept` lines (seam note, no finding)
- tests (Q5): fit -- one row added, one behaviour (marked hit counts toward the pair), no duplicate: row `K3` (marked line holding both tokens) and row `the line above marks nothing` test other inputs; expected value from spec N1 Delivers (1) / section 2 (file comment `expected from: hardcode guard spec N1 keys K1-K4 and section 2`); in-process, no subprocess; +1 nonblank line
- new defects of the fix diff: none found -- diff is 2 files, 2 insertions, 1 deletion (`git diff --stat 2423f46c eb9186d4`); no other row of mechanisms.json touched (siblings line of the dispatch holds)
- DUPLICATION AND CONSISTENCY: none found: the fix adds no code; the new row checked against the 13 existing rows of the same table (no same-input row)
- CODE QUALITY: none found: no code changed; one test line under 200 characters
- one road (Q12): fit -- the fix adds no branch, list or exit; one scanner unchanged
- factory node (project differs / free agent): fit -- no `factory/` write in the fix diff; r0's answer stands
- VARIETY (Q10): fit -- no new value handling; r0's line stands
- architecture (AR-n): fit -- AR-1 now named (finding 3); the fix touches no producer or reader beyond a test row
- ratchet raises: none -- the fix raises no row; mechanisms.json cost is a correction to the true count, not a ratchet row
- hygiene: fit -- both touched files LF, 0 CR (`grep -c $'\r'`, positive control on `x\r\n` = 1); commit message 0 Cyrillic characters (python `[Ѐ-ӿ]`, positive control 1)
- class completeness: surface of finding 1 = cost fields of mechanisms.json rows the branch rewrote: the 3 rows still differing from the base (universality.py 115, universality-names.json 31, ci:universality interim) were re-measured in r0 and are not touched by the fix; snapshot.py is the only row the fix changes. Surface of finding 2 = paired-rule inputs with a marker: marked+unmarked across lines (new row), both marked on one line (row K3), marker above (row), marker in code (row) -- the mutant `seen` excluding marked hits is now killed; the sibling mutant excluding by `h[4]` (marker text on the line) is killed by the same row by trace (line 1 holds `default_of`). Surface of finding 3 = invariant naming in the branch's messages: AR-1, AR-20, AR-27/28, AR-29 across 2423f46c and eb9186d4
- probe: 1 mutant, killed -- `forge/tools/universality.py` `counted`: `{h[1] for h in hits if h[0] == k}` -> `... if h[0] == k and not h[3]}`; FAIL on `test_universality_forms[files12-1-factory/data/d.yaml:2 (level)-None]` (the new row, an AssertionError, not an import error); unmutated control in the same clone green (42 passed) before; restore by byte copy, sha256 prefix 86aafc3918cc7585 before and after, `cmp` equal, `git status --porcelain` 0 lines. No runner with `--root` exists in forge 2 (tool: none yet); the dispatch named the mutant and the clone, so it ran as one scripted Bash call in a disposable scratch clone, never in the builder's tree (snag in the hand-back)

## Findings

None. Findings 1-3 of r0 are fixed; the fix diff brings no new defect.

## Seam and class notes

- Merge seam: AR-1 is named in eb9186d4 only; if the Lead squashes the branch, the merge message carries both `Invariants kept` lines (2423f46c's AR-20/27/28/29 and eb9186d4's AR-1).
- Open and not judged here (the Lead's, r0 findings 4 and 5): E5 `ci:universality` cost NEW and K8 on the pushed tree / K10; `git ls-remote origin refs/heads/w/t-10233PKP` from the main checkout prints nothing (main -> be4bf5ad), so no CI run of eb9186d4 exists yet.

## Spot-checks

- Builder claim "git diff 2423f46c shows one line changed" in mechanisms.json -> reproduced: word diff `-"115` / `+"108` only.
- Builder claim red-before "1 failed, 41 passed" with `and not h[3]` -> reproduced: `1 failed, 41 passed, 81 deselected`, the failing row is the new one.
- Builder claim "42 passed, 81 deselected" -> reproduced. "raises not judged: no base, exit 0" -> reproduced under python3.12.
- The dispatch's diff file equals `git diff 2423f46c eb9186d4` in the clone up to the abbreviated blob hashes on the `index` lines.

## Trail

- Read: dispatch c-guardfix.prompt; guardfix-report.md; guard-fix.diff; r0 verdict whole; .claude/agents/critic.md; universality.py `marker`, `counted`, `file_scan`, `scan` (eb9186d4); test_budgets.py `test_universality_forms` table and the planted test head.
- Clone: `git clone --branch w/t-10233PKP /home/user/Forge2-for-QAFactory /tmp/claude-0/s/677096537136/scratchpad/t-10234PKP-1/repo` -> HEAD eb9186d, status 0 lines.
- `git diff --stat 2423f46c eb9186d4` -> `forge/mechanisms.json | 2 +-`, `forge/tests/test_budgets.py | 1 +`, `2 files changed, 2 insertions(+), 1 deletion(-)`
- `git diff --stat 2423f46c~1 eb9186d4` -> `forge/mechanisms.json | 6 ++--` (3 rows) among 6 files.
- `grep -c '\S' forge/tools/snapshot.py` -> `108`; `git show f6803b47:forge/tools/snapshot.py | grep -c '\S'` -> `108`.
- `python3 -B -m pytest forge/tests/test_budgets.py -q -k universality -p no:cacheprovider` -> `42 passed, 81 deselected in 1.22s`
- `python3.12 -B forge/tools/universality.py` -> `raises not judged: no base` / `exit 0`
- Mutant run -> `FAILED forge/tests/test_budgets.py::test_universality_forms[files12-1-factory/data/d.yaml:2 (level)-None]` / `E       AssertionError: default: factory/data/d.yaml:1 unit -> key:x` / `1 failed, 41 passed, 81 deselected in 1.17s`; restore `86aafc3918cc7585` == `86aafc3918cc7585`, `restore-equal`, status 0 lines.
- `git log -1 --format=%B eb9186d4` read whole: `Invariants kept: AR-1 ...`, `axis 1: n/a fix round of a reviewed card, no new mechanism`, `tier: builder`.
