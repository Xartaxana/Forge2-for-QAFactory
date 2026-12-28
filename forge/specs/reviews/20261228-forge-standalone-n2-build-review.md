# Review: build of node N2, the ratchets and ci.py read the project's rows (diff gate, t-11318ZSB)

Reviewed: `ba8fb8afad82..f3c72238b`, branch `w/t-11306ZSB`, both cards (t-11298ZSB, t-11306ZSB).

**node N2 build: fit_with_fixes -- the tools judge the same files and items as before and no fault passes silently; two probes survive, one mechanism row names a test that is gone, and the `narrowed:` line has no reader**
blocking: 0; apply all six before the merge

## Findings

1. **`forge/tests/test_code_key.py:148-162`. Does not block. No test holds that the base's items are read by the base's own rows.** Probe 1 survived: `items` with the tree's rows for every revision stays green. Failure: a branch adds a `mechanism` row for a folder that already holds tools; the files count as old gaps, exit 0.
   - Line 148: `    less = data_file(code=CODE[1:] + [{"path": "oven", "uses": ["mechanism"]}], counted_rows=[])`
   - Line 150: `        ("old", {"forge/budgets.json": budgets(y={"paths": globs}), "forge/mechanisms.json": '{"rows": []}', "oven/a.py": "a\n"}),`
   - After line 162: `    assert "new: mechanism::oven/a.py" in out, out  # the base is read by its own rows: a widened code owes the files it adds`

2. **`forge/tests/test_code_key.py:110-112`. Does not block. No test holds that `tests_command(root)` takes the token from its `root`.** Probe 3 survived: `ci.fill(cmd, None, None)` without `root`, because the test sets `ci.ROOT` to the same folder. Failure: `crap_ratchet.py --root D` runs this repository's test folders in D. Replace the three lines by:
   ```python
       other = str(tmp_path / "other")  # a --root that is not ci.ROOT: the token is read from the root that was named
       tr.put(other, {**data_file(code=[]), "forge/ci-jobs.json": json.dumps([job("tests", command=crap.PYTEST + "{tests}")])})
       with pytest.raises(crap.NotJudged, match="no value"):
           crap.tests_command(other)
   ```

3. **`forge/tests/test_code_key.py:139-142`. Does not block. The `not judged:` line of `size_ratchet.py` has no test**, though section 5 of the draft ("no row with a word") gives it to test U.
   - Line 139 becomes:
     ```python
         rows = budgets(x={"uses": "go", "ceiling": 1}, y={"uses": "ratchet"}, z={"uses": "suppress-go"})
         tr.put(str(tmp_path), {**data_file(code=CODE[:-1]), "forge/budgets.json": rows,
     ```
   - After line 142: `    assert "not judged: no code row with the word suppress-go\n" in out, out`

4. **`forge/tests/test_code_key.py:15-16`. Does not block. `pytest.importorskip` on the forge's own two modules skips the whole file, green, when one is missing.** `importorskip` is for a library that may be absent. Delete both lines; after `import test_ratchets as tr` add:
   ```python
   import suppress_ratchet as suppress  # after test_ratchets, which puts the tools on sys.path
   import vulture_ratchet as vulture
   ```

5. **Texts and one needless import. Does not block.**
   - `forge/mechanisms.json:95`, row `ci:suppress`, `detector`: the branch renamed the test it names. Replace `test_suppress_stale_and_factory_requires_word` by `test_suppress_stale_and_bakery_requires_word`.
   - `forge/tools/ratchets.py:529`, docstring of `Spec`: the three new arguments are not told. Replace `--list; False: the flag is not registered, so it is a usage error, t-1997 X3)."""` by:
     ```
     --list; False: the flag is not registered, so it is a usage error, t-1997 X3), uses (the words of the key `code` whose
     folders it judges), keys (more keys of the project data file it reads), shape(code) -> scope, for globs of its own."""
     ```
   - `forge/tools/crap_ratchet.py:78-79`, `limit_of`, repeats `ratchets.table`. Write `doc = ratchets.table(root, rel)` and `except ratchets.Refuse as exc:`, and delete `import project` (line 27).

6. **`forge/tools/size_ratchet.py`, `narrowed`. Does not block. The line is printed and nobody is told to read it.** Fork F2 (a) rests on the critic reading it; no text of `.claude`, `COORDINATOR.md`, `calibration.md` or the N10a draft says so, while `boundary:` has its line there. Proposed: node N10a (under L-708ZSB, its coordinator the owner), in its text of `critic.md`, since the row `size` runs in every project:
   `- The CI row size: read its narrowed: lines; a folder or a word that the change does not explain is a finding.`

## Verdict lines

- requirements of sections 4 and 5 (Q1): fit -- each read against the code of both cards; findings 1-3 are gaps of tests, not of behaviour.
- same files and items (section 7): fit -- base and head in two worktrees of one clone. `judged:` lists: lint 119 and 120, suppress 369 and 370, the one extra file `test_code_key.py`; clone, vulture, crap 59 and 59, equal. Basis of all five equal. Items 160 and 161, the extra one `forge/project/project.json`. Size `read:` one extra file, the same. Coverage folders equal but for the temporary path; `tests_command` equal. Exits equal.
- faults by name: fit -- `code` null, file absent, file broken, `counted_rows` null: exit 2 with the key or the cause; `code: []`: `not judged:` in all six tools, `{tests}` has no value, exit 3. A `counted_rows` emptied against its base is said by `narrowed:`.
- a raise judged at both revisions: fit -- probe 2 killed; a literal base row equals the word's globs; a widened, renamed or reordered `code` reads "scan narrowed" (errs red, as literal paths do today).
- `narrowed:`: fit_with_fixes -- finding 6. False prints: none for a reorder, an added row, or a base with no or a broken data file (the base's fault is said instead). Missing: a changed `prefix` prints nothing, but its rows go red as new items; `product_root` set to null prints nothing, as the draft rules.
- token: fit -- one function, `ci.tests_value`, one caller, `fill`. Equal to the old command byte for byte (`cmp`, on this repository's rows). A space, `'`, `;`, `&`, a bracket: quoted; `"`, `$`, a backtick, `%`: refused by name.
- the tests can fail (Q5): fit_with_fixes -- findings 1-4.
- weakened or deleted assertions: fit -- three tests moved to `test_home.py`; `test_go_packages` 3/1.00 to 2/0.67 and "null is no table" are the draft's; the rest are renames.
- volume: fit -- nonblank lines: tests +285, less 118 replaced or moved, is 167; code +216 (135 net). With replaced lines counted, tests are over: it holds only under the dispatch's rule.
- duplicate rows: fit -- rows 1 and 2 of `test_product_marker_needs_a_word` (line 78) repeat `test_quality_ratchets.py:58` and `:97`; the draft orders them and they are the contrast of the `None` row. No fix.
- silent points (Q2): fit -- none found that passes an unknown. The builder's `similar:` and `friction:` lines were not in the dispatch: not checked.
- seams (Q3): fit -- `dispatch.py` untouched; both bridges give the old values (`ROOTS` the same five, same order).
- class (Q4): fit -- axis 1: one reader, one function from rows to paths, one place for the token.
- DUPLICATION (Q6): fit_with_fixes -- finding 5, `limit_of`. Grepped `project.read|rows|paths`, `ROOTS|MECH|EXTRA|GATES|VIEWS|GO_ROOTS|PRODUCT`: no second list left; `clone` green.
- CODE QUALITY (Q7): fit -- highest complexity of a touched function 18 (`conclude`), limit 20; none over 60 lines.
- hygiene (Q8): fit -- no package file. Ratchet raises (Q9): none; `ties.json` loses its 13 rows, `ties.py --home` 0.
- frame invariants, VARIETY (Q10): fit -- nothing blocks on an unknown value except by name.
- roles (Q11): fit -- no judgment moved into code.
- one road (Q12): fit -- no project name left in the eight tools; the F1 bridges end with N5.
- otherwise: fit -- tried: a word with no row in a budget row (said); an unknown, null or list `uses` (2); a file as a `code` path (judged); a Go word (Go files); a broken base (said); a path with a leading `-` or `{base}` in it passes through.
- merge with local main b0cb4990c: fit -- no conflict; lint, clone, suppress, vulture, size, ties, universality, `ci.py check` 0. On 0dffc65a1 `ci.py --local` was 0 too.

class completeness: axis 1 walked; neighbours of finding 1: every `rows_at` caller; of 2: every caller of `fill`; of 5: every name of a renamed or moved test outside `forge/specs`.

replacement texts: 1-6 re-read; 1-4 and `limit_of` built together in the scratch clone: `test_code_key` 35 passed, `test_ratchets -k "crap or tests_command"` 38 passed, lint and refs 0. That 1 and 2 now kill the surviving mutants is traced, not run (three probes are the cap). Not re-read: none.

## Spot-checks

- `test_handoff_drive_case_and_relative[rep.md-REP.md-False-False]` is red on ba8fb8afad82 too: 1 failed, 3 passed.
- `test_code_key.py`: 35 passed in 10.7 to 16.6 s here, nearly all of it git in two tests; under 10 s on CI: `estimate, not verified`.
- Reader of `narrowed`: none in roles, rules, N10 drafts; control: `boundary` is found in the N10a texts.
- Not run: anything under coverage and `test_ci_real_feed` (Linux; the branch has no CI run yet).

## Probes

`mutate_once.py --root C:/QAFactory/forge2-wt/t-11306ZSB`, each with its green control. Tree clean before and after.
1. `size_ratchet.items`: `rows_at(root, rev)` to the tree's rows; `test_a_budget_row_against_its_base`: **survived**.
2. `size_ratchet.run`: `was["code"]` to `now["code"]`; the same test: **killed** ("scan narrowed" missing).
3. `crap_ratchet.tests_command`: `root` dropped from `ci.fill`; `test_the_token_is_read_only_for_a_row_that_runs`: **survived**.

## Trail

Read: the draft, its review, the diff, `project.py`, `project.json`, `TESTING.md`, `siblings.md` whole; `ci.py`, `ratchets.py`, `size_ratchet.py`, `mutate_once.py` in part.
Run, in `scratchpad/t-11318ZSB-1`: `sec7.sh` on B and H, `edge.py` on invented repositories, trial merges in M; there `test_code_key`, `test_dispatch_checks`, `test_dispatch_paths`, `test_universality`, `test_ties`, `test_quality_ratchets`, `test_project`, `test_calibration`: 465 passed; `test_hooks -k pre_push` 48 passed; `test_home` (the moved and list tests) 6 passed; after the second merge the two dispatch files and `test_go_checks`: 337 passed.
