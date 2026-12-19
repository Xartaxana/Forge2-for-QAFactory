# Review t-10586LOQ of t-10579LOQ (L-518LOQ, dispatch checks), commit 8c966ea3 on w/t-10579LOQ

verdict: blocker -- 1 blocking finding (F1: an existing test row of form_problems is red); failure_class: capability

## Verdict lines
- item 1 `--changes`: fit -- literal casefold search, owns/given/forge/archive/RECORDS excluded, every edge printed; one non-blocking test gap (F4c)
- item 2 `--input` + forge/batteries.json: blocker -- battery_problems raises on a namespace without `input` (F1); a wrong-typed `rows` crashes `new` (F2); catalogue equals the spec's six kinds row for row
- item 3 `--unknowns`: fit -- both refusals, header line, duty clause, `check` names it for a designer only
- item 4 ci-only: fit -- word-end match, absent id, owns outside factory/; one spec-silent note (S2)
- item 5 words.py tracked walk: fit_with_fixes -- correct on the live tree; re-implements refs.py::tracked (F3)
- forge/mechanisms.json row: fit -- seven keys, size_ratchet exit 0; seam with main (see Seam)
- tests (Q5): fit_with_fixes -- 5 of 5 probes killed; two tables in one new file, two pins on the live catalogue, one surviving-by-reading mutant (F4)
- deviations (a)-(e): fit -- all five accepted (see Deviations)
- no existing valid dispatch newly refused: fit for the argparse road (only the two named refusals reach `new`); the programmatic road is F1
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F3 (refs.py:104 `tracked`); ci_only_lines' DoD-named predicate differs from ci_lines' (S2); changes_texts' scope filter repeats reader_lines' with forge/archive/ added (spec asks it; no fix)
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels; no dead branch; F1 is an incomplete guard (`getattr` checked, then `a.input` read)
- one road: fit -- CI_ONLY names forge's own CI row ids for the factory's Go source, named by the spec (L-105, owner's go 19.12.2026), not a project language reaching a shared mechanism; universality.py scans factory/tools, cmd, hooks, the diff is outside them (run: `not judged here: python 3.13, basis 3.12`, exit 0)
- factory node: n/a -- a forge mechanism, no factory node
- VARIETY: fit_with_fixes -- git unavailable: named walk; catalogue unreadable: one line, nothing refused; ci-jobs unreadable: one line; tree unreadable for --changes: `changes not searched:`; unknown --input kind refused naming the known kinds (the spec's named refusal, carrier spec item 2); a wrong-typed `rows` is a crash (F2)
- architecture: n/a -- the AR-n of the frame are the factory's; the forge-tool unknowns (AR-27's sense, an unreadable tree never an empty set) are all said, not narrowed
- ratchets: no row raised; a new mechanisms.json row (not a ratchet raise)
- class completeness: walked the surface "namespace fields read by form_problems" (unknowns_problems uses getattr: safe; none_named, changes_lines, ci_only_lines read a.changes/a.role directly but are reached only from prepared() after argparse: safe) and "catalogue shape" (top not an object, kind not an object, rows null, rows int, rows str, row not str, cases absent); siblings of item 5's lister: refs.py::tracked (F3, its silent fallback on the work list), factory_build.py:92 and mutate_once.py:126 (single-path ls-files, other purpose)
- probe: 5 runs, 5 killed (dispatch asked one per item; above the role's cap of 3, by the dispatch's word)

## Findings
F1 (blocks merge) forge/tools/dispatch.py:407-410 battery_problems: `data, _ = catalogue(a.root) if getattr(a, "input", None) else (None, None)` guards the read, but the comprehension then evaluates `dict.fromkeys(a.input)` regardless. Input: forge/tests/test_dispatch_line.py:186-188 builds `type("A", (), a)` with no `input` and calls `dispatch.refusal` -> `AttributeError: type object 'A' has no attribute 'input'` at dispatch.py:410. Row `test_new_refusal_and_missing_values_name_both` is red on the branch, green on main's dispatch.py (control below). CI goes red on merge. Fix: iterate `dict.fromkeys(getattr(a, "input", None) or [])`; add forge/tests/test_dispatch_line.py to the fix round's DoD (the dispatch DoD named only the new file, so the changed form_problems' existing row was never run).

F2 (fix before merge, not merge-blocking alone) forge/tools/dispatch.py:420-421 battery_lines: `rows.get(k) or []` iterates whatever `rows` holds. Input `{"money": {"rows": 5, "cases": "c"}}` -> `TypeError: 'int' object is not iterable` inside prepared(): `new --input money` dies with a traceback, a valid dispatch refused (spec item 2 edge: a catalogue that cannot be read refuses nothing). Input `{"money": {"rows": "abc", ...}}` -> `battery: money: a`, `b`, `c`. The live catalogue is right today, but it grows by hand (the tail line invites it) and test_dispatch_checks.py:95 checks only truthiness, so a string `rows` passes CI. Fix: a kind whose rows is not a list of texts prints `battery: catalogue unreadable: <kind>: rows not a list of texts`, and the catalogue row asserts `isinstance(rows, list)` with every row a str. (This is the `generic` battery's own "broken input (wrong type)" row.)

F3 (fix this round, not merge-blocking alone) forge/tools/words.py:262-276 tracked_files + walked_files re-implement forge/tools/refs.py:104-114 `tracked` (git ls-files -z with an os.walk fallback). The builder's `similar:` names refs.py for os.walk only. Fix: one lister both use (e.g. a `tracked(root, tops)` in ratchets.py, which words and refs both import, returning None when git cannot say so each caller says it), or name the convergence as a node with its id. refs.py's own fallback is silent: work list.

F4 (tests, non-blocking) forge/tests/test_dispatch_checks.py: (a) two parameterised tables in one new file, CHANGES (line 43) and UNKNOWNS (line 98): fold the four UNKNOWNS rows into one table or move them to their own file; (b) pins on the live catalogue: line 76 asserts the exact known-kind string and line 94 the exact kind list, so one kind added after a review turns two rows red; the spec's row asks "parses, every kind has non-empty rows and cases": assert the six spec kinds are a subset, and run the refusal against a fixture catalogue; (c) mutant `CHANGE_PATHS = ("factory/",)` (dispatch.py:575) survives by reading: no row has owns only under forge/tools/ and no --changes; add one CHANGES row; (d) F2's wrong-type row.

F5 (non-blocking) hand-back carries no `friction:` line (the dispatch asked `similar:` and `friction:`).

S1 (spec-silent, Lead's call) `--unknowns "latency"` (neither `<property> | <how>` nor `none -- <why>`) passes and prints. The builder's non-goal forbids a third refusal; a printed fact line (`unknowns: <entry>: no `| <how to measure>``) would keep the class-1 point without refusing.
S2 (spec-silent, Lead's call) ci_only_lines (dispatch.py:711-724) counts only the job's own command; a DoD `python -B forge/tools/ci.py --only go-crap` still prints `name it in the DoD` although ci_named (dispatch.py, used by ci_lines) reads that `--only`. The spec says "command", so built as written.

## Deviations
- (a) joined with "; ": accepted; one header line, header() parses one-line values.
- (b) `none` refused unless `none -- <why>` or some entry holds `|`: accepted; a property line means a measuring step exists. Mixed `none` + property passes (S1 territory).
- (c) a given excludes only with a slash or absolute: accepted; the same reading judge() applies (`not a path, not checked`), one road. Consequence: `CLAUDE.md`/`AGENTS.md` given bare still count (seen in the realistic run).
- (d) existing words check rows print the fallback line: accepted; the whole test_words.py is green (in the 287 below); the tracked road is held by the three new rows.
- (e) `ci-only not printed: <why>`: accepted; mirrors ci_lines' `ci jobs not printed:`.

## Seam and class notes
- forge/mechanisms.json: main's 08a7dab8 (after base 4bfe352c) appended a row at the same end; the landing will conflict on the last two lines: keep both rows, comma after the install-smoke row.
- NAMES gained `unknowns` (HEAD regex): the only other reader of dispatch's tables, forge/hooks/dispatch_line.py, takes ROLES only; no hook runs `check` on briefs (grep of forge/hooks and forge/tools: only dispatch.py and tests).
- argparse: `--changes/--input/--unknowns` shadow no abbreviation in use (`--c`, `--ca` were already ambiguous between --card and --carry-skip).

## Spot-checks
- Catalogue vs spec: parsed the spec's six blocks and compared: kinds in order True; rows and cases equal for all six.
- --changes on the real worktree (functions called, no id issued): `ЗНАЧЕНИЕ` -> `2 outside owns and given: forge/FACTORY.md, forge/tests/test_dispatch_checks.py`; positive control `git grep -l` of the three case forms over the same roots: those two plus forge/owner-words.yaml and forge/worklist.yaml (RECORDS, rightly excluded). `reader_lines`/`READ_MAX` -> 0 (git grep -il: only forge/tools/dispatch.py, owned). Search took 0.05 s on 4719 tracked files.
- Item 5 live: old words.py on main: exit 1, `red: factory/bin/linux-amd64/factory:4633: W-608LOQ... malformed id` (git check-ignore: `.gitignore:3:factory/bin/`); new words.py with --root main: exit 0, 1626 citations vs 1630, no other line differs.
- Realistic headers: builder (owns factory/ + forge/tools/dispatch.py, DoD naming go_checks crap): ci-only only for go-cognitive; bare factory builder: `changes: none named` + two ci-only lines; designer `["none"]` refused with the reason line; critic --input money: 5 rows + tail once; designer duties end with the measuring-step clause. `new` itself in the linked worktree is refused by journal.main_root, so the functions were called directly.

## Trail
- Read: both briefs, hand-back, spec, `git diff HEAD~1..HEAD` (6 files), dispatch.py parse/problems/check/related/prepared/main/ci_lines/reader_lines/context_lines/read_text, refs.py:100-125, ratchets.tree_names, ci.load, journal.git_text, universality.py head.
- DoD: `pytest forge/tests/test_dispatch_checks.py -q` -> `21 passed in 0.96s`; `size_ratchet.py` -> exit 0, `mechanism rows: 80 of 130 items answered`.
- Control: `pytest test_words.py -k "tracked or walk_fallback"` -> `3 passed`; `pytest test_dispatch_line.py test_dispatch_paths.py test_words.py test_journal_dispatch.py -q` -> `1 failed, 287 passed` (`FAILED ...test_new_refusal_and_missing_values_name_both`, AttributeError at dispatch.py:410); same row on main's tree -> `1 passed`.
- F2 probe on a scratch catalogue (scratchpad/t-10586LOQ-1/cat): rows 5 -> `CRASH TypeError 'int' object is not iterable`; rows "abc" -> `battery: money: a`; `[1]` -> `catalogue unreadable: not an object of kinds`; `{"money": 3}` -> `no rows`.
- Mutants (mutate_once.py --root /home/user/wt/t-10579LOQ, status clean before and after):
  1. item 1: `(read_text(a.root, n)[0] or "").casefold()` -> without `.casefold()`, test_changes: killed (Cyrillic row failed).
  2. item 2: `if data is not None and k not in data]` -> `... and False]`, test_battery_unknown_kind_refused_naming_known: killed.
  3. item 3: `"unknowns": "designer"}` -> `"unknowns": "nobody"}`, test_check_names_unknowns_missing_for_a_designer_only: killed.
  4. item 4: `re.escape(k) + r"(?![\w-])"` -> `re.escape(k)`, test_ci_only_lines: killed.
  5. item 5: `return None if out is None else sorted(` -> `return None if True else sorted(`, test_words.py::test_tracked_ignored_and_untracked_files_are_not_read: killed.

work list: forge/tools/refs.py:104 `tracked` walks the tree silently when git cannot list (no `.git` or a git failure): an unknown narrowed without a line, the class item 5 fixed in words.py; owner of refs.py to name it, or fold into F3's one lister.
