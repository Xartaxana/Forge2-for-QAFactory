# Build review of N3, cards A and B (t-11339ZSB)

n3 build, card A (refs, rule_cuts, carry; t-11333ZSB): fit_with_fixes -- F1
n3 build, card B (mutate_once, band, other_vendor; t-11335ZSB): fit_with_fixes -- F1, F2, F3, F4
blocking findings: 0. All four are for this round; the ready texts are in F1 to F4.
failure_class: capability (F1 and F2: states of the console and of the price module that the draft does not name; F3 and F4: rows)

Judged: `4b80811e6..939f8f7d5`. Clones in `scratchpad/t-11339ZSB-1`: B = base, H = head, M = head merged with N5.

## Findings

**F1. Fix before merge, does not block. A fault of another key ends `refs.py`, `mutate_once.py` and `carry.py` when the console cannot show it.** `forge/tools/refs.py:688`, `forge/tools/mutate_once.py:204`, last line of `forge/tools/carry.py`. These tools now print the reader's lines about keys they do not read. Run here (console code page 1251), data file with the extra key `clé`:
- `refs.py check`: `UnicodeEncodeError`, traceback, exit 1, which reads as "findings". With the key `zz`: one line, `refs: green`, exit 0.
- `mutate_once.py`: `probe: 'charmap' codec can't encode character`, `outcome: invalid`, exit 2, although `code` is sound.
- `carry.py late`: traceback.

The draft's S6 table asks "judged as usual, one line". `rule_cuts.py` is right: it runs under `ratchets.guarded`, which sets the streams. Use the same function:

> `refs.py` and `carry.py`, last line: `    sys.exit(ratchets.guarded(main))  # a name the console cannot show never ends the run`
> `mutate_once.py`: `import ratchets` after `import project`; last line `    raise SystemExit(ratchets.guarded(main))  # a name the console cannot show never ends the run`

**F2. Fix before merge, does not block. What the price module prints gets into the band's JSON.** `forge/tools/band.py:269`. A module that writes `hello` with no newline while loading gives `hello{"model": ...`: exit 0, one line that is no JSON, and the pane parses the last line. With `print('hello')` there are two lines and the pane survives. Add `import contextlib` after `import collections`, and in `main` replace the `print(json.dumps(report(...)))` line by:

> ```python
>     with contextlib.redirect_stdout(sys.stderr):  # the pane reads stdout as JSON: a print of the price module is no part of it
>         out = report(sid, base, tempfile.gettempdir(), prices(ROOT))
>     print(json.dumps(out))
> ```

**F3. Does not block. The swallowed `SystemExit` has no row: the mutant survives** (probe 3). `forge/tests/test_project_tools.py:70`. Its row uses an absent file, which a plain `except Exception` also catches. No line is added:

> row 4: `    ({}, "scales/price.py cannot be loaded (SystemExit)"),`
> in the body: `    cuts.put(str(tmp_path), {**data, "scales/price.py": "raise SystemExit(3)\n", "projects/p/s.jsonl": tb.msg("1", input_tokens=7) + "\n"})`

**F4. Does not block. The absent adapter file has no row.** `forge/tests/test_project_tools.py:82`. The null key is held; dropping the `is_file` test would build a whole tree before failing, and no row would show it. One line more:

> ```python
> @pytest.mark.parametrize("path, says", [(None, "other_vendor_adapter is null"), ("scales/gone.py", "scales/gone.py is not there")])
> def test_v1_no_adapter_writes_nothing(vendor, capsys, path, says):
>     cuts.put(str(vendor.own), data_file(other_vendor_adapter=path))
>     assert vendor.run(out=vendor.out) == 2
>     assert says in capsys.readouterr().err
> ```
> The last assert of the function stays.

## Edges of the dispatch

- **Draft against build, sections 3 to 6 and 11:** the code holds every point of 3 to 6. Added beyond it: `words.general` inside `owes_card`, the same condition as the draft's (it is `not covers(project_files, rel)`). Commits are split otherwise than section 11 says; no effect. Test rows left out: below.
- **Five states of `refs.py check`**, run: outside with nothing: 0, `no cards yet: not judged`, no `green`; with an owner word or a list record: 0 with the note; with a card: 0; home without a heading: 2; home with a card: judged as before (an unknown card id in a card line: 1).
- **Same judging at home:** files read by `refs.py check` differ by the new test file alone (3187 read lines at H); `cards`, the unjudged cards, the rule files (22) and the tool files (244) are equal; `rule_cuts.py --base 4b80811e6~15` prints the same at both.
- **Green on nothing judged:** none found. `code: []` with a card prints `card lines not judged: ...` and stays green on the texts it did scan, as the draft rules.
- **A cut passes only where it passed:** `changed` of B and H is equal over 39 ranges of the first-parent history (4725 paths, on the head's own data file). With no `rule-code` row: red, with the line. A row naming one file covers that file: new, as drafted.
- **Late row of `carry.py`:** `late --since 728acbb40~3`, a commit with no data file: output byte-equal at B and H, exit 0.
- **`card_dirs`:** covered by the equal `cards` and unjudged lists; `factory/hooks` changes nothing in them.
- **The probe's targets:** `go_paths` and `py_paths` called on all 11188 tracked files at H, with one fixed `--package` and `--test`: 130 accepted (73 Go), the same 130 at B, every refusal text equal. Two Go roots: the inner module is taken in either order of rows. A tree without a data file, `code: 3`, no Python row, no Go row: 2, named, bytes unchanged.
- **`band.py`**, 24 invented states and 6 states of the real rates on both sides: exit 0 and one JSON line with tokens for every fault of the data file, the keys, the rates and the loading, but for F2 and a module that raises `KeyboardInterrupt` while loading (not worth code). Real rates good, malformed, not UTF-8, empty, absent, a folder: the same answer at B and H. An error inside `compute` ends the run (exit 1; `SystemExit(4)`: exit 4, silent): section 12 leaves it so. State file: a finished session gives byte-equal output, equal `files`, the same `v` and the same tag form `<mtime>:<size>:p`, so yesterday's file stays valid. `archive`, `memory`, `trail`, `retro` import; `calibration.py --help`: 0.
- **`other_vendor.py`:** null, absent, a folder, a wrong type, no data file: 2, and no new file or folder in any case.
- **Appended `sys.path`:** a neighbour of the price module named like a forge tool (`words.py`, `project.py`) loses to the forge's: tokens plus `cannot be loaded (AttributeError)` or `(ImportError)`. Safe direction, chosen by the draft; not a finding.
- **Unwritten rows.** S5: not owed; I ran it (twin equal 0 and 0; deleted 1 and 1; a row in both halves 2 and 2), and from N8 on the real tables are its row: with a lost join `refs.py check` goes red in CI. S6: not owed; the reader's table is in `test_project.py`, the outcomes were run here, F1 is its one miss. Absent adapter: owed, F4. A module with no functions: not owed, run (0, the text). The volume leaves no room for more.
- **Seam with N5** (`f5cb52d9a`): merged in M. Conflicts in `ties.json` and at the end of `test_home.py` only; both sides stay, then `ties.py --update` (9 stale rows leave). After it 199 tests of refs, rule_cuts and project_tools and 6 of `test_home.py` pass, `refs.py check` green. N5 changes neither `project.paths` nor `ratchets.table`, and nothing here reads the two bridges it removes.
- **Seam with N8:** half of the `allow` rows, half of `files` and all of `not_confirming` moved into twins: `refs.py` and `rule_cuts.py` green against the old base, no raise asked. `carry.py check` goes red (125 findings): it reads `rule-cuts.json` alone, so N8 must turn that read to `ratchets.table` in the commit that moves the rows. The draft already gives that read to N8.

## Builders' claims

- `words.general` reused: true, fine.
- Two broken texts left `test_config`: `{not json` is in `test_rule_to_code`; the not-UTF-8 text is held for the reader by `test_project.py`.
- No `measure_root` for other_vendor.py: true, the draft names none and the tool holds no such folder.
- 324 ms against 318: not re-measured.
- Token-only rows keep the invented module: true, harmless. The draft's row "an invented module with a neighbour gives a price" is not written; run by hand, it does.
- 15 errors of `foreign_cwd`: seen, `UnicodeDecodeError` in the fixture; `test_ratchets_root.py` is untouched by this diff.

## Standing questions

- Q1 fit to the spec: fit_with_fixes -- F1, F4
- Q2 silent points: fit_with_fixes -- F2
- Q3 seams: fit -- N5 merged and run, N8 simulated
- Q4 class: fit_with_fixes -- F1 names its siblings, `carry.py` included
- Tests (Q5): fit_with_fixes -- F3, F4. No duplicate row found. Volume: new nonblank test lines 196 against 195 of code, not counting lines whose stripped text also leaves in the same diff (62 and 5); at the ceiling
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `ratchets.table(`, `project.paths(`, `read_halves(`, `ratchets.settings(`; `clone_ratchet.py` 0. F1 reuses `ratchets.guarded`
- CODE QUALITY (Q7): fit -- longest touched function 40 lines (`band.report`); complexity at most 18 of 20 (`key_findings`)
- Q8 line ends: fit, LF before and after. Q9: fit, no row raised, `ties.json` only shrinks
- Q10 architecture: fit -- one reader, one joiner, one function from rows to paths. VARIETY: fit
- Q11: fit. One road (Q12): fit -- no project name is left in the five tools
- Factory node: not applicable, nothing under `factory/`
- otherwise: fit_with_fixes -- tried: a key the console cannot show (F1), a module that prints (F2), exits, has no functions or is no `.py`; a row naming a file; nested Go modules; a broken registry (2, named)
- class completeness: axis 1 walked over all callers of `ratchets.table`, `project.paths`, `read_halves`; the other callers (`ci`, `crap_ratchet`, `size_ratchet`, `suppress_ratchet`, `words`) are unchanged by this diff

CI: `gh pr list --head w/t-11335ZSB` gives none, so the jobs `tests` and `crap` have not judged this head; a draft pull request is owed before the merge.

replacement texts: F1, F2, F3, F4 applied together in H and run: `refs`, `mutate_once`, `carry late` with the key `clé` print the line and go on; band with a printing, exiting, sound and real module; 235 tests of the five files pass; `lint`, `clone`, `suppress`, `vulture` 0; not re-read: none

## Probes (`mutate_once.py --root C:/QAFactory/forge2-wt/t-11335ZSB`, control green each time, tree clean after)

1. `refs.py`, `if not heads and not has_record(root):` to `if not heads:`; `test_refs_states`: **killed**, 3 failed
2. `rule_cuts.py`, `if not dirs:` to `if False:`; `test_rule_to_code`: **killed**, 1 failed
3. `band.py`, `except (Exception, SystemExit)` to `except Exception`; `test_b1_no_price_keeps_the_tokens`: **survived** (F3)

## Trail

- Read: the draft, its review, the whole diff, `project.py`, `project.json`, `other_vendor.py`; in part `ratchets.py`, `words.py`, `price.py`, `helpers.py`, N5's diff.
- Narrow commands at the reviewed head: `test_refs` 94, `test_rule_cuts` 80, `test_project_tools` 25, `test_mutate_once` 20, `test_band` 45, `test_other_vendor` 50, `test_log_signature` 4, `test_carry -k "late or world or status"` 2 passed; `test_home -k "root or band or price or prefix or session or adapter"` 8 passed, 15 known errors.
- Exit 0: `refs.py check --base 4b80811e6`, `rule_cuts.py --base 4b80811e6`, `carry.py check` (in H), `project.py check`, `ties.py --home`, `size`, `lint`, `clone`, `suppress`, `vulture` ratchets.
- Old names (`CODE_DIRS`, `PY_DIRS`, `rule_cuts.CODE`, `ov.ADAPTER`, `band.price`): no hit in `forge/tools`, `forge/tests`, `forge/*.md`, `.claude`, `measure` (Python and Markdown); control: `git grep PY_DIRS` at the base finds 3 lines.
- Not run: `crap_ratchet.py` whole, a real Go probe, the builder's timing, the audit-hook trace of section 8.1.
