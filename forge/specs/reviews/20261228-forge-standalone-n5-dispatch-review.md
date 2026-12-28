# Review: node draft of N5, dispatch and its neighbours read the project's keys (plan gate, t-11268ZSB)

Reviewed: `forge/specs/20261228-forge-standalone-n5-dispatch-spec.md` at 79d1e09de535. The frame, F1 (a) and F2 (a) are taken as given.

**node draft N5: blocker -- the design holds when built, but one import as drafted turns a test outside the owns red, and the before/after comparison cannot show the behaviour it is there to prove; all are text fixes**
failure_class: spec
blocking: 2 (fixes 1 and 2)

How it was checked: I built sections 2 to 6 in a scratch clone, with N2's functions written from its draft, compared the base tool with the build on two copies of one clone, and ran the tests with no data file in the fixtures and with this repository's file standing in.

## Findings

1. **Section 4, snapshot.py. Blocks. An import at the top of `snapshot.py` breaks `test_hooks.py::test_pre_compact_writes`.** That test copies `snapshot.py` alone into its fixture (line 677). With `import project` at the top it is red; with the import inside `carrier_rows` the eight `pre_compact` tests pass (both run). `test_hooks.py` is in neither N5-A's owns nor its DoD.
   - Section 4, after "keeps its signature and both outcomes": "`import project` stands inside `carrier_rows`: `test_hooks.py::test_pre_compact_writes` copies `snapshot.py` alone. The check that the file is there stays first: `project.rows` raises for an absent table."
   - N5-A, DoD gains: "`python -B -m pytest forge/tests/test_hooks.py -q -k "compact or snapshot"`".

2. **Section 9, the two copies and item 2. Blocks: it shows a false loss, and one call shows nothing.** B is a copy of the base commit, so its `forge/ci-jobs.json` has no `in_dod`. Run: all five `ci-only:` lines were gone in the calls with `factory/tools/x.go`. The third call names the path the second has just prepared, so both trees refuse it (`held:`, exit 1).
   - "then a byte copy `<scratch>/B`" becomes "then a byte copy `<scratch>/B`, into which the branch's `forge/ci-jobs.json` is copied (the marks of F1 are data of the root, not of the tool)".
   - Item 2 gains: "Each call names a path of its own (`x1.go`, `x2.go`, ...): a prepared task holds its path. `--card` takes a card that `carry.py rows --card` answers. The time in the `prepare` line differs. Expected in the calls that own `factory/...`: the five `ci-only:` lines in both outputs."

3. **Card N5-B, DoD. Does not block. The `-k` of `test_token_tools.py` skips four tests that run `dispatch.py new`** and went red in the build without a data file: `test_accept_prints_owns_line`, `test_journal_first_issue`, `test_journal_odd_files`, `test_owns_of_a_worktree_builder` (14 rows). Section 8.3 also calls the journal tests "not N5's".
   - The filter becomes `-k "dispatch or mechanism or carry or prepare or new or owns or first_issue or odd_files"`.
   - 8.3: "The journal, trim, ..." becomes "The journal tests that run no `dispatch.py new`, the trim, ...".

4. **Section 5 is not complete. Does not block.** It leaves out two texts.
   - `ci.load` says `<full path>: absent or unreadable`, `ci.jobs` says `forge/ci-jobs.json: absent`; `session_start.py` prints `carrier_rows`' error in two lines. Rows to add:
   - "| `ci jobs not printed:`, `ci-only not printed:` | the cause in the words of `project.py`, the path relative |"
   - "| start print, `carriers checklist:` and `dirty hand files:` on a broken table | the cause after `malformed:` in `project.py`'s words |"

5. **Section 3.4, `inside_only`. Does not block; left open it changes behaviour.** Today owning the folder `factory` gives no `ci-only:` line (run); 3.3's "equals or lies under" would give one. "the helper is called with `inside_only=True`" becomes "the helper is called with `inside_only=True`: true only for a path that begins with `<product_root>/` after ` (new)` is cut; the folder itself does not count, as today".

6. **Section 3.3, the measuring folder. Does not block.** Only the row equal to `measure_root` is excepted. With product `app` and runs in `app/runs`, each file of a run counts as a reader through the wider path. The three bullets' last two become:
   - "`name` equals or lies under `product_root` or a path of `code`; but a name under `measure_root` counts only when a path longer than `measure_root` covers it (here `measure/tools`, `measure/tests`), since runs are data."
   - Run on this repository's file list: no file lost, added only `measure/tests/**`; `app/runs/r1/a.md` no, `app/runs/tools/t.py` yes.

7. **Section 3.8, a code block. Does not block.** A line `## x` inside a code block ends the section: my page printed the opening fence, and the rule after the block was lost with no word. Add a bullet: "The printed lines hold an odd number of fence lines (`FENCE`): a last line `  (a code block stands open here: read "## <role>" in forge/project/ROLES.md)`." T3 gains this row in place of "heading twice".

8. **Card N5-B, owns. Does not block.** "the test file N2 leaves for `ci.py::check_fields`" is no path, and `dispatch.py` refuses it. It is `forge/tests/test_ratchets.py` (the row `local` at line 676; N2 keeps it there). F1 (a), after "in the form of `local`", gains: "the refusal text and the module docstring of `ci.py` name `in_dod` too".

9. **Section 2, comments. Does not block; two ties rows of `dispatch.py` would stay.** The row does not name two comments that hold a name: `crap4go` in `ci_only_lines` (the only `go-gates` hit left) and `factory/tools/free` in `docs_lines`. It gains: "`a key may be the prefix of its sibling: the word must end there` (`ci_only_lines`); `t-11169JHC changed product code and no page` (`docs_lines`)".

10. **Section 8.1, `gitted`. Does not block.** A line for the Lead to pass on is no owner, and N4 lands before both cards. "The Lead passes this line to N4's builder." becomes "N5-B's first commit makes this edit in `gitted`: N4 has landed by then."

11. **Section 11, volume. Does not block.** Added lines, counted as `builder.md` counts (`git diff --numstat`), measured on my build; tests by the draft's estimate:
    - N5-A: code 32 (memory 19, product_docs 10, snapshot 3); tests about 50.
    - N5-B: code about 121 (`dispatch.py` 114, not 75); tests about 106, plus about 39 lines that only change a name.
    - The three rows the draft gives up are about 8 lines, short of either gap. "the rows that then fall away are ..." becomes: "the rows that then fall away, weakest first. N5-A: T10 same carrier in both (held by `test_project.py`), T9 `--data`, T7 `FORGE_MEMORY` naming an absent folder (`test_refusals` holds the branch by `--memory`), T7 file absent. N5-B: T1 `code: null` and `product_root: 5` (the same `Broken` as a removed key), T8 `check`, T3 folder at the path. Lines that only change a name are reported apart; whether they count is the Lead's to rule before the launch."

12. **Section 14, `--card`. Does not block.** With `carry_ledgers: null` the requirement line is untrue, and the comment over the list says each line is what the code does. Section 5 gains the row: "| the same | `- a builder needs --test, at least one --owns, and, where the project keeps carry ledgers, --card <id> or --carry-skip "<reason>"` |". Section 14: "stays: a given flag is still legal" becomes "names that condition; a given flag is still legal".

13. **Section 4, memory.py. Does not block.** The draft does not say whose `forge_home` is read. Add: "`forge_home` is read from `--root`, as the registries are; the default path stays beside the main checkout."

14. **Card N5-B, complexity. Does not block.** `prepared` stands at 20 and the limit is 20; `header` 19, `reader_lines` 18. Add: "`prepared` takes the role section inside its present list of lines, with no new branch."

15. **Card N5-A, DoD `-k carrier`.** Does not block. The moved row has no name, and a filter that matches nothing is red. 8.3: "The row `real` moves to `test_home.py`" gains "as `test_carriers_table_prints_every_row`".

## The edges of the dispatch

- Corrections of the brief: true. `project.py::_fault` keeps missing and `null` apart; `dispatch.py` has no such check; `retro.py` holds none of the eight name patterns (control: `dispatch.py` hits). Item 4 too: one hit.
- Texts: fixes 2, 4, 5. `form`, `new --help`, designer, critic and `context --all` over the five tools (25,685 bytes) differ only as section 5 says.
- Keys: missing, `null`, wrong type -> exit 2 beside the unknown role in one print; an extra key -> one line, work goes on.
- `docs_data: null`, no archive: built. `find` outside the home exit 0 for a miss, no folder made; at home, by variable, `contents`: refused as today. A hit was not run.
- Role section: 6000 bytes whole, 6001 cut, first line over, Cyrillic, twice, not UTF-8, folder: as drafted; fix 7.
- `in_dod`: the five marked rows are `CI_ONLY`'s five; only `ci.py::check_fields` refuses an unknown field.
- `mechanism_paths` with two arguments: both callers go on; without a data file the tail is printed.
- `replay.py`: without the fix 5 of 10 traces red ("project.json: absent"); with it only `nosession`, which is red at the base here too.
- Seams: `project.paths(code, *words)`, `FORGE_MECH`, `mech_globs(code)`, `ci.jobs(root=None, rev=None)`, both bridges, `data_file(**changes)`, and N6's four calls stand in the drafts as used.
- With the data file standing in, 645 tests passed and 3 failed: the two `ci-only` tests section 8.3 changes, and `test_header_is_stored_and_reprinted`, red at the base here too (locked file); N5-B's DoD runs it.
- New rows can fail (read, not run); a key left out of `KEYS_OF` fails T2 to T8.
- Ties: nine rows leave after fix 9. None comes in.
- Not run: the CI job, `blocks`, items 5 to 7 of section 9, hook timing.

## Verdict lines

- Q1 fit to the spec: fixes 4, 5.
- Q2 silent decisions: fixes 5, 13.
- Q3 seams: fixes 1, 10.
- Q4 class completeness: surface "a scratch repository or fixture that lacks the data file"; walked `replay.py` and the tests in the trail; fixes 1, 3.
- Q5 tests: fixes 3, 7, 11, 15.
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `ci-jobs.json|ci.load|LIST_REL`, `carrier_rows|carriers.json`; one reader, one joiner.
- Q7 CODE QUALITY: fix 14.
- Q8: n/a, no diff. Q9: ties only shrink.
- Q10 architecture: I2, I3, I4, I7 hold in the build; VARIETY: only a broken key stops a stage, and names its door.
- Q11: none.
- Q12 one road: fit.
- factory node: n/a.
- otherwise: `chat_language` `de` general form; heading `## owner` not printed; file at the archive's path refused; runs inside the product: fix 6; code block in the page: fix 7.
- probe: none -- plan gate, no diff.
- replacement texts: 1 to 15 re-read; not re-read: none. Tried on input: 1, 3, 6, 7.

## Trail

Read whole: the draft, `dispatch.py`, `project.py`, `project.json`, the readers file. In part: frame part 2 (3.1 to 3.4), N2 (4.1 to 4.5), the other tools, the tests named above. By search only: frame part 1, the rest of N2, N4, N6.
Run in `scratchpad/t-11268ZSB-1`, `-2`, `-3`, `-A`, `-B`: `t-11268ZSB-cmp.py`, `t-11268ZSB-unit.py`; pytest on the dispatch, token, start, journal, log, trace and calibration tests with no data file ("290 failed, 480 passed"), and on the dispatch, token (less trim and session rows), memory and docs tests with it ("3 failed, 645 passed"); the base run was green to 56 percent, then cut at 900 s; `crap_ratchet.py --local --list`; `git grep` for the tools' names: no reader beyond section 10.
