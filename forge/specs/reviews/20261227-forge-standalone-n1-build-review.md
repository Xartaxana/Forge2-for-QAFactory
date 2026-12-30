# Review: build of N1, the project data file, its reader and the ties check (code gate, t-11247ZSB)

Reviewed: branch `w/t-11245ZSB`, head 5aa2c174d541, builder t-11245ZSB, against `forge/specs/20261227-forge-standalone-n1-data-file-spec.md`.

**build N1: fit_with_fixes -- the code does what the spec says on every edge I ran; one mutant survived, one path form is misread, two small simplifications**
blocking: 0. All five fixes go in before the merge, in one short round.
Not seen by this review: a CI run. The branch is not on the remote and has no pull request, so CRAP and Linux are unproven until CI runs.

## Findings

1. **`forge/tests/test_project.py::test_check_lists_every_fault_and_lost_path` (lines 173-184), `test_read_stops_only_on_its_key` (93), `test_rows_joins_a_split_table` (133). Three behaviours of the spec have no row. Not blocking; fix before merge.**
   - *A lost glob.* The mutant "`project.py::_there` answers True for every glob" survived. Failure: `project_files` keeps `forge/gone/**` after a move and `check` stays green. Add after line 177:
     `assert "key project_files: not there: forge/specs/*.md" in out`
   - *A twin that cannot be read.* Section 4 asks for a row per outcome; this one is missing ("cannot be read" in the builder's list). It matters: if `_bytes` ever took such a file for absent, `rows` would return the general half alone, silently. Add:
     ```python
     def test_a_twin_that_cannot_be_read_is_not_absent(tmp_path):
         put(tmp_path, M, {"rows": []})
         put(tmp_path, "forge/project/mechanisms.json/x", b"")  # a folder in the file's place
         with pytest.raises(project.Broken, match="forge/project/mechanisms.json: cannot be read"):
             project.rows(str(tmp_path), M)
     ```
   - *`read` with no data file.* Only `load` is tested on it. Without `p.key is None` in `read`, a tool would get a `KeyError` instead of the cause and the door. Add as the first lines of `test_read_stops_only_on_its_key`:
     ```python
     with pytest.raises(project.Broken, match="absent"):
         project.read(str(tmp_path), ("schema",))
     ```
2. **`forge/tools/project.py::covers` (420) and `_there` (425). A folder name with square brackets is misread. Not blocking; fix before merge.** `docs/[id]/page.md` is a legal path by section 3.2 and an ordinary folder name in some web projects. `fnmatch` reads `[id]` as "one letter, i or d". Run: with `forge/pages/[id]/a.md` listed in `project_files`, `project.py check` finds the path, yet `ties.py` prints `new: forge/pages/[id]/a.md::crumb`, exit 1. The builder followed section 3.3 literally, so the gap is the spec's: 3.2 names only `*` and `?` as wildcards.
   - In `covers`: `_match(pattern.replace("[", "[[]").split("/"), rel.split("/"))`.
   - In `_there`: `glob.iglob(path.replace("[", "[[]"), ...)`.
   - Test: `assert project.covers(["docs/[id]/**"], "docs/[id]/p.md")`, false today.
   - Spec 3.3, one sentence: "`[` is an ordinary character".
3. **`forge/tools/project.py::ON_DISK` (267-268). A second hand-written list of keys. Not blocking; fix before merge.** It repeats the 11 keys whose judge is `_path`. A path key added later to `KEYS` alone would never be checked on disk, and no test would say so. Replace with
   `ON_DISK = {key: _one for key, (judge, _, _) in KEYS.items() if judge is _path}`; the three list keys stay as they are. The result equals today's.
4. **`forge/tools/project.py::_by_use` (229). A Python tuple reaches the printed problem. Not blocking; fix before merge.** `uses: ["refs", "refs"]` on path `a` prints `row 1: ('a', 'refs') stands twice`. Return `["%s with the word %s" % (row["path"], word) for word in row["uses"]]`; the line becomes `row 1: a with the word refs stands twice`.
5. **`forge/tools/project.py::TABLES` (341-343). One table row is written in two notations**, a literal inside `dict(...)` plus keyword arguments. Not blocking; fix before merge. Write all nine parts of `forge/refs.json` as one literal, like the other five tables.

After the round, correct the line count in the `cost` of the row `forge/tools/project.py` in `forge/mechanisms.json`.

replacement texts: 1, 2, 3, 4 re-read; not re-read: none. Fix 5 gives a direction, no text. Run or traced: fix 1, all three conditions hold on today's code and the glob line fails under the surviving mutant; fix 2 on seven pattern and path pairs, three `_there` cases and the real list (0 of 11,073 tracked files change side); fix 3 gives an equal dict; fix 4 traced on a repeated word in one row and on two equal rows (`row 2`, as the test expects).

## Questions of the dispatch

- **364 nonblank lines against 230 estimated: the estimate was low, the file is not padded.** The judges and the `KEYS` table take 118 of them, because sections 3.1 and 3.2 ask for 23 keys and a separate text per fault. Duplicate or unneeded: only fixes 3 and 5, a few lines. The pairs hook, `_no_constant` and `_git` (about 20 lines) repeat `ratchets.one_object`, `ratchets.no_constant` and `journal.git_text`; the spec orders it, since those modules will import this one.
- **Tests left out.** "Cannot be read": needed, fix 1. `--basis`: not needed; the driver owns the flag, and by hand it gave exit 0 and one JSON object. A table half of exactly 1,048,576 bytes: not needed; the same comparison in `_bytes` is tested at 262,144 and 262,145, and by hand the exact size is read and one byte more refused.
- **Silent edges closed by the builder.** All three stand. A changed `names` row as JSON on the `boundary:` line shows both versions. With no base the driver still prints `raises not judged: no base`, so the run is not silent. `--root ""` meaning this repository is what `ratchets.root_of` does, and `check` prints the full path it judged.
- **Red-before by collection error.** Accepted: N1 repairs no defect, so no red-before line is owed. The probes below answer instead.

## Verdict lines

- Q1 fit to the spec: fit_with_fixes -- `project.json` equals section 3.4 character for character; order, null, on-disk and `means` of `KEYS`, and the words of `uses`, equal the spec's tables. Fix 4.
- Q2 silent points: fit_with_fixes -- all err red; fix 2 is the one that misleads.
- Q3 seams: fit -- rows added at the end; only `files` of `rule-cuts.json` is reordered, as ordered.
- Q4 class completeness: fit_with_fixes -- see the line below.
- Q5 tests: fit_with_fixes -- fix 1. Expected values come from the spec. 257 nonblank test lines against 475 of code, so the added rows fit. No row to cut: the null rows of the battery overlap the loop over `KEYS`, but the spec's battery asks for them. `test_ties.py` took 9.16 s of its 10 s in the builder's run: put new rows in `test_project.py`.
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- fix 3. One reader, one joiner, the list-tool driver and `update_with_record` reused; no import was possible where code repeats. `rule_cuts.in_set`, `size_ratchet.glob` and `refs.glob_match` know no `**`. `clone_ratchet.py` exit 0.
- Q7 CODE QUALITY: fit_with_fixes -- fix 5. Longest function `rows`, 26 lines; none over 3 nesting levels; no dead branch.
- Q8 hygiene: fit -- LF, no BOM; no package file.
- Q9 ratchets: fit -- one raise, `rule-cuts.json` `files`, 11 to 12 globs, W-887ZSB in the commit. `ties.json` is born with 196 rows in 93 files, each `recorded by D-162ZSB`; none is a file of this node.
- Q10 architecture: fit -- frame I1 to I4 hold; no invariant of `factory/RULES.md` is touched. VARIETY: fit -- no factory stage reads this.
- Q11 judgment in code: fit -- shape, presence and joins only.
- Q12 one road: fit -- neither tool names the project; its names stand in the data file. No `default:` marker or allow row is added.
- factory node: not applicable -- nothing under `factory/` changes.
- otherwise: fit_with_fixes -- tried: a bracketed folder (fix 2), an unknown key and word (named), an unknown `kind` (named), a seventh table (`Broken`), a folder in the data file's place (cause and door), an unknown revision (named, never born), a key the base lacks (one line; traced, not run).
- builder's `axis 1` lines: fit -- they match the diff.
- merge with today's main (292f49be1): fit -- in a second copy `ties.py --home` stays exit 0, so the baseline needs no refresh yet.

class completeness: axis 1 walked (reader, joiner, driver, git runner, matcher). Neighbours of fix 2: `covers`, `_there`, `ratchets.files_of` (reads fixed globs of tools, not project paths). Neighbours of fix 1: every outcome of section 4 and every on-disk kind against its row.

## Probes

DoD probe, on the copy: a line holding a name was added to `forge/tools/trim.py`, a general file with no baseline row. `ties.py --home` gave exit 1 for the word and for the quoted folder; restored by byte copy, exit 0.

| Mutant (`mutate_once.py`, control green each time) | Outcome |
| --- | --- |
| `_join`: same key in both halves no longer refused | killed, 2 rows |
| `sites_of`: the `# project lines` stop removed | killed |
| `_there`: every glob counts as there | **survived**, fix 1 |

My role allows three mutant runs per verdict, so the other four branches the dispatch lists were traced to the row that fails, not run:
- a missing key: `test_every_key_is_named_when_missing_or_null`, line 108;
- the nullable table: line 110, against a list written by hand;
- the folder match: `test_ties.py` lines 61-63, both directions;
- the `--home` branch: `test_ties.py` line 73.

## Trail

Read whole: the spec, the plan review, `project.py`, `ties.py`, both test files, the diffs of the three data files, `TESTING.md` (to line 47), `siblings.md`, `mutate_once.py`. In part: `ratchets.py` (all but its last lines), `suppress_ratchet.py`. The nine changed files in the copy were compared byte by byte with the worktree: same.

Run in `<scratchpad>/t-11247ZSB-1` (`clone`, `merge`, `edge.py`, `fix.py`):

```
pytest test_project.py test_ties.py: 86 passed in 10.73s
project.py check: project: green, 23 keys   exit 0
ties.py --home --base 37364ee04: born: ... holds no forge/project/project.json   exit 0
DoD probe: new: forge/tools/trim.py::factory forge/tools/trim.py:111: factory   exit 1
           new: forge/tools/trim.py::measure forge/tools/trim.py:111: measure   exit 1
           after restore   exit 0
edge.py: project.json text == spec 3.4: True ; KEYS order True, null/means diff [], ondisk diff [] ; USES equal True
         exact limit -> {'rows': []} ; limit+1 -> Broken ... over 1048576 bytes
         covers docs/[id]/** docs/[id]/p.md False ; there docs/[id]/p.md True
         rows on the six real tables equals each file: True
fix.py:  fix1 folder twin -> Broken forge/project/mechanisms.json: cannot be read (Permission denied)
         fix2 real list differs on 0 of 11073 ; fix3 equal True
paths of project.json, exact letter case against git ls-files: missing []
size_ratchet: 111 of 159 items answered ; clone_ratchet exit 0
pytest test_ratchets.py -k ci: 113 passed, 1 skipped
gh run list, gh pr list, git ls-remote for the branch: empty
worktree at the end: clean, 5aa2c174d541
```

One command of mine held `git add -A` for a scratch repository; the guard refused it and it was rerun with files named. Not run: the full test set, CI, CRAP, anything on Linux.

## Fix round, checked by the Architect (border rule of Acceptance)

Base: the reviewed head 5aa2c174d541, an ancestor of the fix commit 63c9e6431f7c (one commit, three files: `forge/tools/project.py` +7 -8, `forge/tests/test_project.py` +14, `forge/mechanisms.json` one number). Border 0: no new function, branch, state or write path in the tools; two new test functions, both prescribed.

- fix 1: fixed -- `test_project.py`: the `absent` lines open `test_read_stops_only_on_its_key`; `test_a_twin_that_cannot_be_read_is_not_absent` as the review words it; the glob line in `test_check_lists_every_fault_and_lost_path`. The builder reran the surviving mutant: killed.
- fix 2: fixed -- `project.py::covers` and `_there`, both by `replace("[", "[[]")`; `test_a_bracket_is_an_ordinary_character` was red before the change. The sentence stands in section 3.3 of the spec.
- fix 3: fixed -- `ON_DISK` is built from `KEYS` by `judge is _path`.
- fix 4: fixed -- `_by_use` returns `<path> with the word <word>`.
- fix 5: fixed -- the `forge/refs.json` row of `TABLES` is one literal.
- the `cost` line: fixed -- 363 nonblank lines.

- Q1 fit to the spec: holds; fix 4 changes a printed text only.
- Q2 silent points: fix 2 closes the one that misled.
- Q3 seams: untouched.
- Q4 class completeness: `[` is escaped in both readers of a listed path; `ratchets.files_of` reads the tools' own globs, as the review says.
- Q5 tests: 86 -> 88 rows, each expected value from the review's text.
- Q6 duplication: one list of path keys fewer.
- Q7 code quality: the row in one notation.
- Q8 hygiene: no new file.
- Q9 ratchets: none raised; the baseline is not touched.
- Q10 architecture, Q11 judgment in code, Q12 one road: no line of the fix diff bears on them.

Dropped: a committed row for `[` in `_there` -- the verdict asked only for the `covers` row; a miss there is a loud "not there", never a silent pass; the builder's probe is in its hand-back.

Witness (stored in the accept line of t-11245ZSB, tree clean, head 63c9e6431f7c): `88 passed`, `project: green, 23 keys`, `ties.py --home` exit 0. Not proven: the full test set, CRAP and Linux -- no CI run exists until the branch is pushed.

CI canon, read by the Architect on 28.12.2026: node N1 reached the remote main with pull request 343 (a neighbour session's landing of local main, merge c586180ea). `gh run view 52181926385 --json jobs`: `list`, `suite`, `quick-a` (it holds the rows `project` and `ties`), `quick-b`, `quick-c`, `go-cover`, `go-crap4go`, `go-staticcheck`, `go-windows`, `install-smoke`, `tlc` -- each `success`. The full test set and Linux are proven by that run.
