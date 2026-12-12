# Hardcode guard N1 -- code review (critic t-10232PKP, node L-114)

Reviewed: commit 2423f46c on `w/t-10231PKP` (builder t-10231PKP) against `forge/specs/20261212-hardcode-guard-spec.md` N1 (Delivers (1)-(6), K1-K10, edges, section 1, section 2, E4-E6) and the plan review fixes r0.1 1-7. Decisions stay the Lead's; every fix is proposed.

## Verdict lines

- N1 build: blocker -- 1 blocking finding (1), 4 non-blocking (2-5); failure_class: capability
- `forge/tools/universality.py`: fit -- Delivers (1)-(3) as written; K1-K5 traced below
- `forge/universality-names.json`: fit -- four kinds with section 2's lists verbatim; basis equals `--basis` (K6); three allow rows of N1's "Current tree"
- `forge/mechanisms.json`: blocker -- row `forge/tools/snapshot.py` edited outside owns, now false (finding 1); E5 applied in the three owned rows, `ci:universality` cost interim (finding 4)
- `factory/RULES.md` (E4), `.claude/agents/critic.md` (E6): fit -- NEW texts verbatim; rules_worker 45424 of 45568 (`cat CLAUDE.md .claude/agents/*.md | wc -c`)
- tests (Q5): fit_with_fixes -- one spec'd behaviour carried by no row (finding 2); in-process runs, no subprocess; expected-from comments name spec N1, section 2, W-540PKP; 42 nonblank test lines added vs 62 code lines (TESTING rule 5 holds)
- keys K1-K9: fit -- K1 rows `TestResultsDir`, `LEFT TO YOU`, `e2e_ui`; K2 lone `unit`, `unit`+`Unit`, `unit`+`smoke`; K3 six rows (key:, entry: unspaced, malformed with hit, malformed no hit, marker above, marker in code); K4 two rows; K5 `test_names_file` row; K6, K9 existing rows; K7 `test_universality_planted`; K8 local exit 0 under 3.12 (CI half open, finding 5)
- K10: not delivered -- no push, no run id (finding 5)
- edges: fit -- two kinds exit 2; paired rule lowercased; `default_of` honoured in data only; code-root marker keeps site with note; empty form list -> `rxs[1] None`, no empty alternation (existing `names()` rows run data files through it); case and camel; longest first; 3.12 pin vs 3.13 box (exit 3 `not judged here`, test rewrites basis python to the local minor); E5 cost (finding 4)
- plan-review fixes r0.1 1-7 in spec and build: fit -- each found in spec text and in code/rows (Spot-checks)
- one road (Q12): fit -- one scanner, one list, one `pattern(words)`, findings through `ratchets.Scan`; templates/craft out by ruled fork F5/section 8, named in the docstring misses
- factory node (project differs / free agent): fit -- spec section 1, N1 "as section 1"; the only `factory/` write is the RULES note, `n/a -- package-internal`
- VARIETY (Q10): fit -- `variety: none` stands; unknown kind exit 2, malformed marker red with its door, unreadable file red, unlisted form green by W-539PKP
- architecture (AR-n): fit_with_fixes -- AR-20, AR-27, AR-28, AR-29, P31 named in the commit; AR-1 touched (section 1) and not named (finding 3)
- role judgment into code (Q11): fit -- code checks marker shape only; the door's truth stays the critic's (E6, docstring)
- DUPLICATION AND CONSISTENCY: none found: Grep `default_of|def pattern|PAIRED =|finditer` over `forge/tools/*.py forge/hooks/*.py` in the clone -> hits only in universality.py for the first three (positive control: same grep finds `finditer` in ci.py, refs.py, words.py, rule_cuts.py); `pattern` re-signatured, not copied; no second printer (`Scan.green` reused)
- CODE QUALITY: fit -- `marker` 6 lines, `counted` 4, `file_scan` 14 (universality.py `file_scan`), nesting at most 2; no dead branch; dense tuple lines 109 and 111 are readable with the docstring
- ratchet raises: fit -- named row by row in the commit: `universality-names.json basis` (kinds 6->10, `paired`, `marker`, roots + `factory/data`), three allow rows (below), each `-- W-540PKP`; no token removed
- exclusions that stay: three allow rows, `factory/data/craft-pages.yaml`, mechanism C1-2 allow door, carrier W-540PKP raise lines: `smoke` (line 34 "run a smoke check"), `unit` (line 46 "unit, API or interface", line 388 "the unit under test"), `where tests go` (line 280, the automate page title); reasons read against the file: true
- class completeness: surface of finding 1 = mechanisms.json fields the builder rewrote; all 4 changed rows walked (3 owned rows' cost/protects/detector re-measured: 115 and 31 true) -> one false row; surface of finding 2 = paired-rule inputs; neighbours walked: case variants (row), allow rows (applied after counting, consistent with "a file holding two distinct tokens"), malformed-marker line (counted, site kept, red finding), marked hits (no row: finding 2)
- probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet); the DoD's planted witness probe is below

## Findings

1. (blocking) `forge/mechanisms.json` row `forge/tools/snapshot.py`, field `cost`: the diff changes `108 nonblank lines of code` to `115`. The row is outside N1's owns (three rows named), and the new number is false: `size_ratchet.nonblank` on `forge/tools/snapshot.py` = 108 at HEAD, and `git show <rev>:forge/tools/snapshot.py | grep -c '\S'` = 108 at f6803b47, HEAD, local `origin/main` and `main`. 115 is universality.py's count, landed in the wrong row. Input: a reader of the cost answers (size_ratchet completeness, the Lead's cost reading) -> a wrong figure. Replacement: restore `108 nonblank lines of code` in that row; the diff of mechanisms.json then touches 3 rows.

2. (non-blocking, fix before merge) `forge/tests/test_budgets.py::test_universality_forms`: Delivers (1) "marked hits count toward the two" has no row. Trace of mutant `seen` excluding marked hits (`and not h[3]`): K3 rows 1-2 mark both tokens on one line (no sites either way), malformed and marker-above rows have no door, the planted test has no marker -> every row passes; the mutant survives. Scenario: a data file with a marked `blocker` row and an unmarked `critical` in prose -> the mutant prints nothing. Replacement row (one line, inside budget): `({D: '{"w": "unit", "default_of": "key:x"}\nsmoke\n'}, 1, "%s:2 (level)" % D, None),  # K2/K3 a marked hit counts toward the pair`.

3. (non-blocking) commit 2423f46c message, "Invariants kept": section 1 lists AR-1 with RULES "Closed variety lives in data" (the data door for a code hit, check K3); the message names AR-20, AR-27/28, AR-29 and P31's "one scanner" but not AR-1. Replacement: the line reads `Invariants kept: AR-1 a code hit's door is a data row (marker counts in factory/data only, K3); AR-20 ...` (builder amend, or the Lead's merge message).

4. (non-blocking, against the spec) E5's `ci:universality` cost NEW holds `<n> s on Actions run <id>`, a number that cannot exist in the build commit (the run follows the push); the spec names no writer for it. The builder wrote an interim true sentence ("its run step time is read by the Lead on the Actions run of the hardcode guard build push (K10) ...") -- not a placeholder, as the report says. Replacement: the Lead writes E5's NEW with K10's number and run id in the acceptance commit; the spec's N1 DoD says so (owner of the spec: the Lead).

5. (non-blocking, DoD open) K8 on the pushed tree and K10 are not delivered: `git ls-remote origin refs/heads/w/t-10231PKP` -> 0 lines (positive control: `refs/heads/main` -> be4bf5ad), so no CI run of 2423f46c exists. Base f6803b47 is not origin/main (be4bf5ad, 4 commits ahead); those commits touch nothing under `factory/` nor the owned files (`git diff --stat` empty); a merge conflicts only in `forge/worklist.yaml` (a store, its driver's). Executor: the builder's push after rebase (spec edges), then K10 number and run id in the hand-back; the Lead reads `all-green`.

## Seam and class notes

- Seam: mechanisms.json rows of other mechanisms are not this node's (finding 1). N2's `skip` fields untouched (correct: N2 owns them). `forge/ci-jobs.json` untouched (manifest-skip).
- C1-8 seam: form roots follow `NAME_ROOTS` (`code = rel.startswith(NAME_ROOTS)`), so `factory/cmd` reaches names and forms alike once added.
- Sibling specs writing `factory/data` (free-path-blocks, knowledge-area, launch-text-form): not on main yet; their later commits meet this guard (spec edges).
- Note, no finding: `marker` tests the substring `default_of`, broader than "the JSON field"; a prose mention in a data file errs red (AR-28 direction); 0 such lines in `factory/data` today (grep -c, only `factory/RULES.md` holds the word).

## Spot-checks

- Builder claims: "41 universality tests pass" -> reproduced (41 passed). "Exit 0 with three allow rows in craft-pages.yaml" -> reproduced under 3.12; the rows live in `forge/universality-names.json` naming that file. "76 to 115 nonblank" -> reproduced at f6803b47 and HEAD; net +39 vs estimate 45. "Basis pins 3.12, box 3.13" -> python3 run prints `not judged here: python 3.13, basis 3.12`, exit 3; ci.yml pins `"3.12"` (lines of `python-version`). "E5 placeholder" -> an interim sentence (finding 4). "Red-before by paired condition -> True in a copy": a feature, no red-before owed; by trace the K2 rows `a = 'unit'` (exit 0 wanted) would go red; not reproduced (no runner).
- r0.1 fixes: 1 section 2 "shape check runs on every factory/data line holding the field, hit or not" + row `{"default_of": "levels"}`; 2 K1 rows; 3 one planted run with exact-set; 4 E8 "the OLD stands in 9 rows' skip"; 5 E9 text present (the Lead's at acceptance); 6 costs 115 and 31 re-measured; 7 `check_names` and `counted` compare lowercased (row `unit`+`Unit`, row `junit`/` Junit `).
- Planted witness (below): unmarked `test-results` in a new `factory/data` file -> exit 1 naming file, line and kind; the same marked `key:result_place` -> exit 0 with a `default:` line; two severity tokens -> both sites.
- Line endings: all six files ASCII, LF, as at base (`file`).

## Trail

- Read: dispatch c-guard.prompt; spec sections 0-8; plan review verdict and findings; diff (6 files); universality.py at HEAD whole; ratchets.py raise and encode lines; size_ratchet.py `nonblank`; TESTING rule 5; budgets.json `rules_worker`; craft-pages.yaml lines 34, 46, 280, 388.
- Clone: `/tmp/claude-0/s/677096537136/scratchpad/t-10232PKP-1/repo`, branch at 2423f46, status clean.
- `python3 -B -m pytest forge/tests/test_budgets.py -q -k universality -p no:cacheprovider` -> `41 passed, 81 deselected in 1.12s`
- `python3.12 -B forge/tools/universality.py` -> `raises not judged: no base` / `exit 0`
- `python3 -B forge/tools/universality.py` -> `not judged here: python 3.13, basis 3.12` / `exit 3`
- `python3.12 -B forge/tools/universality.py --basis` == list `basis` -> `basis equal: True`
- Planted `printf 'results: test-results\n' > factory/data/probe-t10232.yaml` -> `new: factory/data/probe-t10232.yaml::test-results factory/data/probe-t10232.yaml:1 (result_place)` / `raises not judged: no base` / `exit 1`; marked variant -> `default: factory/data/probe-t10232.yaml:1 test-results -> key:result_place` / `exit marked 0`; `blocker`+`Critical` -> two `(severity)` sites, `exit paired 1`; file removed, `git status --porcelain` empty.
- `size_ratchet.nonblank`: snapshot.py 108, universality.py 115; universality-names.json `wc -l` 31.
- `git ls-remote origin refs/heads/w/t-10231PKP | wc -l` -> 0; main -> be4bf5ad; `git merge-tree` vs fetched main -> conflict only `forge/worklist.yaml`.
- Finding 2 replacement checked on the tool: marked `unit` line 1, `smoke` line 2 -> `new: ...probe-t10232.yaml::smoke ...:2 (level)`, `default: ...:1 unit -> key:x`, exit 1; file removed, status clean.
