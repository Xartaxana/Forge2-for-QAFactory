# Plan review of N3 (t-11281ZSB): refs, rule cuts, the probe, the band, the other vendor

n3-refs-mutation-spec: blocker -- three blocking findings, each with its ready text
failure_class: capability

Judged at d062f644e43e. The code of sections 3 to 6 was built on `w/t-11261ZSB` plus the functions of N2, in `scratchpad/t-11281ZSB-1` ("H"), and compared with `scratchpad/t-11281ZSB-2` ("B").

## Findings

**1. Blocks. Section 3.1: `check` breaks the complexity limit.** With the five states `check` has complexity 23 (`crap_ratchet.py::own`; 16 at B, and 16 with the helper below); `crap_limit` is 20. The `crap` job runs on CI only. The draft also does not say what `check` returns for the empty project. Add at the end of 3.1:

> `check` stays under `crap_limit` (20) through one helper, called right after the headings: `if not something_to_judge(root, own, heads, notes): return None, notes`. `main` prints the notes and, when the first value is `None`, returns 0 with no last line.
> ```python
> def something_to_judge(root, own, heads, notes):
>     """False outside the home with no card and no record; notes name what is left out; no card at home is no verdict."""
>     if heads and own["forge_home"]:
>         return True
>     if own["forge_home"]:
>         raise Cannot("forge/specs/ and forge/archive hold no card heading: never green on no data")
>     if not heads and not has_record(root):
>         notes.append("no cards yet: not judged")
>         return False
>     if not heads:
>         notes.append("no cards yet: card ids not judged")
>     if not project.paths(own["code"], "refs"):
>         notes.append("card lines not judged: no code row with the word refs")
>     return True
> ```
> The docstring's "no card headings" becomes "no card headings at home".

**2. Blocks. Sections 3.1 and 5: a `code` row that names one file is passed over.** N2 (4.2, 4.3) makes such a row legal and judged. Here, with `{"path": "scales/weigh.py", "uses": ["refs"]}`, `scales/weigh.py` without a card line gives `refs: green`, exit 0, no note: an unknown becomes a pass. With `mutate-python` the probe answers `--target must be a .py file under scales/weigh.py` for that very file. `rule_cuts.py` takes the row (run: covered, 0). Replace "it stands under a `code` row with the word `refs` (fork F1)" by:

> it stands under, or is, a path of a `code` row with the word `refs` (fork F1): `owes_card` returns true at home, else `not general and project.covers([p + "/**" for p in project.paths(own["code"], "refs")], rel)`; `**` also stands for no part, so a row that names one file holds that file

In section 5, `py_paths`, add:

> the test is `project.covers([d + "/**" for d in dirs], rel)`, so a row that names one file is probed

In S2 add `; a row that names the file scales/weigh.py itself, no card line: 1`. In M1 add `; a row that names one .py file: that file is probed`. `card_dirs` may stay: a `.py` file is a code kind there already.

**3. Blocks. Section 8.1, row `test_home.py`: the imports collide.** That file already binds `world` (from `test_ratchets_root`), `git` and `put` (from `test_hooks`). Importing `World, template, world, head, git` after its assignments turns the rows of `test_refused_only_from_a_foreign_cwd...` red (run: 15 failed, `format() argument after ** must be a mapping, not World`); before them, the moved test gets the wrong `world`. `WRAP`, `wrap` and `FAKE` are not in the list, though only the moved test uses them. The last row mixes both cards, has no test name, and no `-k` filter is sure to select it. Replace the cell by:

> gains the moved rows. The two files are imported as modules (`import test_band`, `import test_other_vendor`), never name by name: `world`, `git` and `put` are taken here. Fixtures by assignment, as the file does: `vendor, template = test_other_vendor.world, test_other_vendor.template`; the moved test is `test_real_sessions(vendor, capfd)`. `WRAP` and the import of `FAKE, wrap` move with it; the folder is that of `ov.adapter(ov.ROOT)[2]`. The rows "bad rate row" and "mixed currency" become `test_band_bad_rate_row_and_mixed_currency`. Card A: `test_code_root_lists` (the literal lists of section 2) and `test_rule_cuts_root_table`: `config_of` takes the real joined table, and `in_set` holds for `forge/calibration.md` and `forge/siblings.md` (W-376: with an invented `CFG` the two rows of `test_kept` no longer guard the real list). Card B: `test_band_and_adapter_of_this_project`: `band.prices(ROOT)` loads a module, `ov.adapter(ov.ROOT)` ends in `codex_arm.py`

Run: the alias form collects and resolves `vendor` to `World`. Both `-k` filters of section 11 then select what they mean.

**4. Does not block. Section 6.1: `load_price` can raise, and refuses a legal module.** A module that calls `sys.exit(3)` while loading ends the band with no output. A module with a dataclass under `from __future__ import annotations` is refused with `AttributeError`. Replace the lines from `spec =` to `exec_module`, and the `except` line:

> ```python
>         spec = importlib.util.spec_from_file_location("project_price_module", path)
>         module = importlib.util.module_from_spec(spec)
>         sys.modules[spec.name] = module  # under a name of its own: a dataclass looks its module up here
>         spec.loader.exec_module(module)
> ```
> `    except (Exception, SystemExit) as exc:`

In "Exit code", "Always 0 with one JSON line." becomes "0 with one JSON line for every state of the two keys and of the module's file; an error other than `ratchets.Refuse` inside a loaded module's own functions stays a traceback, as today (section 12)." In section 14, "does not enter it in `sys.modules`" becomes "enters it in `sys.modules` under the name `project_price_module`".

**5. Does not block. Section 4: with no `rule-code` row the refusal names the wrong cause.** Run with `code: []`: `notes/x.py is no tool or hook file changed in the range`, though the file changed. Add after the `changed` bullet:

> With no folder, `run` prints `rule-to-code not judged: no code row with the word rule-code` before the verdict; the cut stays red.

S4's `code: []` expects that line too.

**6. Does not block. Section 7, row "refs, unjudged cards": the command is not repeatable.** `card_states` sorts a set by number only, so `A6` and `B6` change places between runs of the same code. Print `sorted(refs.card_states('.')[1])`; so printed, B and H are equal.

**7. Does not block. Section 3, first line: the new imports.** With `# noqa: E402`, as their neighbours carry, `suppress_ratchet.py` is red (`refs.py::noqa::x5`). Add: "neither line carries `# noqa`: lint accepts them, and the suppress baseline must not grow".

**8. Does not block. Sections 8 and 11: the test table is over item 5 of TESTING.md.** Nonblank code lines, built: card A 92, card B 86, together 178 (the branch is not cut and adds none). Tests by the draft's estimate: A 75 + 25 = 100, B 75 + 40 = 115, together 215, with 65 moved lines not counted by the ruling. Cut, weakest first: S6 to three faults per tool, as N2's test K (the reader's table stands in `test_project.py::test_load_battery`); the first two cases of S7 (`test_refs.py` has rows for `cards`); in B1 the row "set, null". S6 becomes:

> test: S6 the five tools by three faults: no file; the tool's key of a wrong type; an unknown extra key: the outcomes of the table below; its other rows stand in `test_project.py::test_load_battery`

In section 11 the estimates become A 92, B 86.

**9. Does not block. Section 11, DoD of card A.** `test_refs.py::test_absolute_in_repo_carrier_absent_at_both_names_both` is red on this Windows machine at B as well. Add: "but for that row, red here before the change (a backslash in the temporary path)".

## Seam and class notes

- Edges, all run: file lists of `refs`, `rule_cuts`, `mutate_once` and the adapter equal at B and H; `check` in 21 invented projects gives every row of the table in 3.1; `words_findings` on N6's real functions names each registry at home and the project's only outside; twins: equal 0, deleted 1 in both tools, a row in both halves 2.
- `carry.py late --since` a commit older than N1: output equal at B and H; without the two lines of 3.3 it stops with `project.json: absent`.
- `band.py`: one real session, output byte-equal, price included; start 459 ms at B, 427 at H. Its five importers import; `calibration.py --help` exits 0.
- Names from N2 and N6 exist with these signatures: N2's in its accepted text and scratch build, N6's in its branch.
- Ties: 13 of the 17 rows printed `stale` on the build; the other four stand in `test_band.py` and `test_rule_cuts.py`, whose rewrite I did not do.
- Owns: every file the draft changes is in a card. Commit order holds once finding 3 is applied.

class completeness: axis 1 walked: `settings`, `table`, `paths`, `covers` are the only roads used; siblings of finding 2: `card_dirs`, `owes_card`, `py_paths`, `changed`, `go_paths` (a module is a folder).
similar: confirmed (`git diff --` with an empty list names every file). friction: confirmed; my own search of imports over all `*.py` found the same importers of `band` (control: the known ones came back).

## Standing questions

- Q1 fit to the spec: fit_with_fixes -- 1, 2
- Q2 silent points: fit_with_fixes -- 4, 5
- Q3 seams: fit_with_fixes -- 3; N7's rows 5 and 9 agree with table 3.1
- Q4 class: fit_with_fixes -- 2
- Q5 tests: fit_with_fixes -- 3, 8, 9
- Q6 duplication: none found: grepped readers of the data file and joiners; `clone_ratchet.py` exits 0 on the build
- Q7 quality: fit_with_fixes -- 1; `key_findings` reaches 19 of 20, so no further branch fits there
- Q8, Q9: fit once 7 is applied, no raise
- Q10 invariants I1 to I4: fit; VARIETY: fit, no unknown value goes to a person
- Q11: fit; Q12 one road: fit
- Factory node: not applicable
- F1 (a), F2 (a): followed; exit 2 leaves no scratch folder
- otherwise: fit_with_fixes -- tried: a row naming a file (2), a module that exits or uses a dataclass (4), no `rule-code` row (5), a price file that is no `.py` (tokens, reason), an adapter that is no Python (4), two Go roots (inner one)

replacement texts: 1, 2, 4 run in the scratch build (after them the 21 projects, the probe cases, the band cases, `refs.py check`, `cards`, lint; B and H still equal); 3 its alias form run, the rest re-read; 5 to 9 re-read; not re-read: none
probe: none -- a plan gate

## Trail

- Read: the draft, `project.py`, `project.json`, `TESTING.md`, the readers file, `refs.py`, `rule_cuts.py`, `mutate_once.py`, `band.py`, `other_vendor.py`, `test_rule_cuts.py`, `test_band.py`, `test_mutate_once.py`, N2 section 4; in part the other tools and tests named here, both frame parts, N5, N6, N7.
- Tests on H, fixtures changed as 8.1 says: `test_rule_cuts.py` 82 passed; `test_mutate_once.py` 20 passed; `test_carry.py -k "late or world or status"` 2 passed; `test_log_signature.py -k "rule or cut"` 1 passed; `test_refs.py` 92 passed, 1 failed (finding 9). All ran before the fixes of 1, 2 and 4.
- `lint_ratchet.py`, `clone_ratchet.py`, `vulture_ratchet.py`: exit 0.
- Not run: `crap_ratchet.py` whole (only its count of complexity), `test_band.py` and `test_other_vendor.py` in their new form, a probe in the real tree, `size_ratchet.py` as a gate.
