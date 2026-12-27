# Review: node draft of N1, the project data file (plan gate, t-11244ZSB)

Reviewed: `forge/specs/20261227-forge-standalone-n1-data-file-spec.md` at 0c08f228946f. Frame parts 1 and 2 taken as given.

**node draft N1: fit_with_fixes -- the design holds when run; nine text fixes go in before the builder's dispatch, none needs a new design**
failure_class: spec (two statements the code contradicts, one missing outcome, small gaps)
blocking: 0

How it was checked: I wrote a scratch `project.py` (read and `covers` only) and a full `ties.py` by the draft, in a scratch clone, and ran the real tools over them.

## Findings

Fixes 1 to 4 matter most: a builder following the draft literally meets a contradiction or has to guess.

1. **Section 8, `test_ties.py` row 3; section 11, note for N14. Not blocking; fix before dispatch.** "The name removed is `stale`, 1, and `--update` drops the row" is false when it was the only row. `ratchets.judge_list` refuses first. Run: one file, one row, name removed: `cannot judge: scanner found nothing (1 rows)`, exit 2, and `--update` gives the same. With a second file still holding a row: `stale: CLAUDE.md::crumb`, exit 1, then `updated: 1 stale`. N14 meets the same exit 2 on the last tie.
   - Row 3 becomes: "baseline, two general files that each hold the name: `--update --record` writes one row per file, a name on two lines included, then green; the name removed from one file is `stale`, 1, and `--update` drops that row; a changed pattern is 2 with the basis door".
   - Add to the N14 note: "once the last tie is gone `ties.py` exits 2 until `ties.json` is deleted: do both in one commit".
   - Add to the fixtures paragraph: "`project_files` of the fixture holds `forge/baselines/**`, and `FORGE_BASE` and `GIT_*` are cleared". Without the first, the baseline's own `names` are a tie (my run recorded the baseline file itself). Without the second, the CI job `tests` passes its base and the fixture answers `base ...: not a commit here`, exit 2 (the case is recorded in `test_carry.py::clean_env`).
2. **Section 4, outcome table. Not blocking; fix before dispatch.** `refs.json` joins nine lists and a twin holds "only what joins", so a twin with one list is the normal case. No row says what a missing list means. Add: "a joined list the twin lacks | the general list as it is" and "a joined list the twin holds and the general half lacks | `Broken` naming the general file and the list".
3. **Sections 2 and 3.2, `load` never raises. Not blocking; fix before dispatch.** `re.compile("a{99999999999999}")` raises `OverflowError` and deep nesting raises `RecursionError`; neither is `re.error`. Add to "Name row": "`re.error`, `OverflowError` and `RecursionError` are each a fault of `names`".
4. **Section 2, errors at a commit. Not blocking; fix before dispatch.** Three statements do not fit together:
   - `load` "never raises", yet a failed git command "is `Broken`". Say: "`load` turns a `Broken` of the byte reader into a problem with key `None`".
   - A problem's text starts with `REL` and carries the door "restore it from git" at any revision. A fault that only the base holds is then printed as if the working file had it. Say: "with a `rev` the text starts `<first 12 characters of rev>:<REL>: ` and carries no door".
   - Section 9 gives a git fault exit 2; step 6 of `main` prints `boundary not compared` and goes on. Say in section 9: "except in the comparison of the boundary, which is printed and never judged".
5. **Section 3.4, `names`. Not blocking.** `factory` catches `satisfactory`, `default_factory` (dataclasses) and `row_factory` (sqlite3); `qafactory` catches `hi_mask` through `i_mas`. None stands in a general file today. By the draft's own reason for `tmp_path_factory`, such a hit could never leave. Values, as they stand in the JSON:
   - `"(?i:(?<!qa)(?<!qa-)(?<!tmp_path_)(?<!default_)(?<!row_)(?<!satis)factor(?:y|ies)|фабри[кч])"`
   - `"(?i:qa-?factory|xartaxana|(?<![a-z0-9])i_mas(?![a-z0-9]))"`
   
   Run on all 184 general files: the same 593 and 37 lines are hit, none lost, none gained. Section 3.5's note should name the new exclusions.
6. **Section 5, output. Not blocking.** `project.py` cannot use `ratchets.guarded`, so a character the console cannot encode ends in a traceback. Here a pipe is cp1251; printing a CJK path gave `UnicodeEncodeError`. Add to `main`: "sets `errors="backslashreplace"` on stdout and stderr first, as `ratchets.guarded` does".
7. **Section 7, mechanism row of `ties.py`. Not blocking.** The detector says "the critic reads the `boundary:` lines", but no rule tells the critic to. Grep `boundary` in `.claude/agents/critic.md`: one hit, about internal boundaries. Either drop that half of the detector, or add under "For other nodes": "N10: a line in `critic.md`: read the `boundary:` lines of the CI row `ties`". The first half keeps the row answered.
8. **Section 8, `test_ties.py`. Not blocking.** "A small git repository per row" builds the world many times, which the test review counts as a finding. Make it one repository per file, with each row writing and adding its own files; only the base row needs commits.
9. **Section 9, row 1. Not blocking.** An unknown key is "kept", while section 2 says `data` holds only sound keys. Say: "an unknown key is named, left in the file and out of `data`".

Note for the draft's list "For other nodes": **N4**: `git/pre-push` uses `"measure"` as a step name in its tables `DOORS` and `STEP`. The folder pattern catches it as a quoted string, so N4 renames the step or its row never leaves the baseline.

replacement texts: 1, 2, 3, 4, 5, 6, 7, 9 re-read; not re-read: none. Fix 5 was run on the general files and on 13 words. Fix 1's row was run on the prototype. Fix 2 was traced on a twin absent, a twin with one list, and a general half lacking a list.

## Verdict lines

- Q1 fit to the frame: fit_with_fixes -- all 14 edges marked N1 and all 11 battery rows have an outcome and a test row; fixes 1 and 2.
- Q2 silent points: fit_with_fixes -- they err red; fixes 3, 4, 6 and 9 close the open ones.
- Q3 seams: fit -- rows are added at the end; only `files` of `rule-cuts.json` is reordered, as the frame asks, with its raise line. `ratchets.py` and `suppress_ratchet.py` need no change.
- Q4 class completeness: fit -- see the line below.
- Q5 tests: fit_with_fixes -- fixes 1 and 8. Volume, `estimate`: 225 test lines (plan) + 0 (branch) against 330 code lines (plan) + 0 (branch); nothing to cut.
- Q6 duplication and consistency: fit -- one reader, one joiner, the existing driver. The pairs hook, `parse_constant` and git runner repeat `ratchets.one_object`, `ratchets.no_constant` and `journal.git_rc`, because those modules will import `project.py`; the frame orders that. `covers` has no equal: `rule_cuts.in_set`, `size_ratchet.glob` and `refs.glob_match` know no `**`.
- Q7 code quality: fit -- nothing forces a function over 60 lines or 3 levels; the prototype `ties.py` stayed under both.
- Q8 hygiene: fit -- LF and no BOM are stated; no package file changes.
- Q9 ratchets: fit -- one raise: `rule-cuts.json` `files`, 11 to 12 globs, W-887ZSB (live, kind `word`). `ties.json` is born under D-162ZSB, so no raise is judged.
- Q10 architecture: fit -- frame I1 to I4 hold; no `factory/RULES.md` invariant is touched. VARIETY: fit -- no factory stage reads this; a language with no word in `uses` is simply not listed, and nothing stops.
- Q11 judgment in code: fit -- shape, presence and joins only; the boundary's rightness stays a role's (fix 7 gives it a reader).
- Q12 one road: fit -- the project's names stand in the data file; the general code holds none. No exclusion of a project or language was found in the shared code.
- factory node: not applicable -- no line under `factory/` changes.
- otherwise: fit_with_fixes -- cases tried: unknown key (fix 9); unknown word of `uses` (named, its readers stop); a name not listed (passes unseen, said); a new file (general until listed); a tracked file outside the roots (`visual/`, 10 files, not judged, as said); a seventh table (`Broken`); a twin with some lists only (fix 2); a git fault at the base (fix 4); the last tie removed (fix 1).
- premises: fit -- those re-run hold, except the stale row of fix 1.
- readers: fit -- every line answered. The open blind spot "stale base" is closed: origin/main fe897cb74 is an ancestor of the reviewed commit.
- owns: fit -- enough for the build; the overlaps with other nodes are the ordered ones of the frame.

class completeness: axis 1 walked (reader, joiner, driver, git runner, glob matcher). Neighbours walked: every pattern in `names`; every `code` word against its constant; other exception kinds in `load`; text at a commit beside text in the tree; the last-row case for both the test and N14.

probe: none -- a plan gate, no code in the diff.

## Spot-checks

| Claim | Result |
| --- | --- |
| Each `names` pattern finds its target | Matches and files: factory 847 in 62, measure 210 in 47, mybooks 57 in 9, ao3 37 in 5, qafactory 54 in 15, forge-2 64 in 19, go-gates 359 in 13, old-forge 210 in 26 |
| Words not to catch | `tmp_path_factory`, `QAFactory` (by `factory`), `refactor`, `cargo-test`, `ao30`, `forge 20`, `F246`: not caught. Caught wrongly: fix 5 |
| `code` equals today's constants | Same list and order: `ratchet`, `dead-code`, `mutate-python`, `forge-lines`, `suppress`, lint's roots. Same files: `refs`, `rule-code`, `go`, `mechanism` (82), `product-lines`, `test-lines`. Only `factory/hooks/` is dropped and it holds no file. `mutate-go` and `counted_rows` match |
| Texts of `project.json` | `board_areas`, `other_repos`, `protected_roots` equal their sources |
| Paths on disk | All there except `forge/project/**`, which this node creates |
| General files are UTF-8 | 184 of 184, no BOM, none binary |
| Baseline size (section 13: not measured) | 196 rows in 93 files, 843 lines, 21,712 bytes; `ties.py --home` takes 2.0 s |
| The driver fits unchanged | Yes: `Spec`, `entry`, `base_of`, `guarded`, `update_with_record` take and return what the draft says |
| Two CI rows, five mechanism rows | `ci.py check` 0; `size_ratchet.py` 0, 107 of 155 items answered before, 111 of 159 after, `project.json` printed as `ignored` |
| New order of `files` | Without the raise line `rule_cuts.py` is 1 on `files` alone; with it 0, no cut |

## Trail

Read whole: the draft, both frame parts, `ratchets.py`, `suppress_ratchet.py`, `rule_cuts.py`, `vulture_ratchet.py`, `lint_ratchet.py`, `size_ratchet.py`, `TESTING.md`, `siblings.md`, `budgets.json`, `rule-cuts.json`, `batteries.json`, `.gitattributes`, `.gitignore`. In part: `ci.py` (from line 28 to the head of `check`), `ci-jobs.json` (lines cut at 330 characters), `refs.py`, `mutate_once.py`, `dispatch.py`, `journal.py` (`git_rc`, `git_text`), `foreign_write.py::load_roots`, `session_start.py::OLD_REPOS`, `board.js`, `refs.json`, `mechanisms.json`, records W-887ZSB and D-162ZSB, the patterns of maps t-11217ZSB and t-11219ZSB.

Run in `<scratchpad>/t-11244ZSB-1` (`scan.py`, `cmp.py`, `pats.py`, `drive.py`, `edit.py`, clone `c`):

```
scan.py: tracked 11066 general 184 ... rows 196 files 93
cmp.py: order ratchet True | dead True | mutpy True ; mech True 82 ; suppress True ; board texts missing [] ; repos True roots True
rule_cuts.py (no line): new: forge/rule-cuts.json::files key changed needs `ratchet-raise: rule-cuts.json files -- <W-n | D-n>`   exit 1
rule_cuts.py (with the line): cuts: 0 fragments, 0 ids gone, 0 covered   exit 0
ci.py check: ok   not_built did not grow and no built row is gone   exit 0
size_ratchet.py: mechanism rows: 111 of 159 items answered   exit 0
refs.py check: refs: green   exit 0
clone_ratchet.py, suppress_ratchet.py, vulture_ratchet.py: exit 0
lint_ratchet.py: exit 1, one unused import of my prototype
ties.py --update --record D-162ZSB: updated: 196 rows recorded   exit 0 ; ties.py --home: exit 0
drive.py: cannot judge: scanner found nothing (1 rows)   exit 2
pats.py: factory 593 593 lost [] gained [] ; qafactory 37 37 lost [] gained []
pytest test_rule_cuts test_ratchets test_carry test_budgets -x: 1 failed, 570 passed, 2 skipped
pytest test_log_signature test_dispatch_checks: 68 passed
```

The one failure, `test_budgets.py::test_raises[14-13-0-1-value 3 > ceiling 1-door:]`, is not N1's: it fails the same way in the main checkout without the change (`value 4 > ceiling 1`). With `-x` the rows of `test_budgets.py` after it did not run in the clone.

Not run: `rows` and the battery table (no code exists), `crap_ratchet.py`, the CI set. One `git fetch origin` ran in the main checkout to answer the stale-base question; it moves remote refs only.
