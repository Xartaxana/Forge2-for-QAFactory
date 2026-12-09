# Critic t-9248: t-9244 N1 (dispatch context), commit b665d62 (branch head e5e171b)

Reviewed: `git diff origin/main w/t-9244` (9 files, +308 -11) against plan t-9233 r4 (sections 0-4, 6) and forge/TESTING.md. The branch head e5e171b is an amend of b665d62 with the same tree (`git diff b665d62 e5e171b` prints nothing); only the message differs.

## Verdict lines

- N1 overall: fit_with_fixes -- 0 blocking, 8 fixes for this round (Findings 1-8)
- 3.1 constants: fit -- MECHANISM, READER_ROOTS, RECORDS, HEAD_FORMS, READ_MAX, SHOWN, CUT, RULE, EXIT as written; IMPORT_FORMS dropped by deviation (a)
- 3.2.1 read_text: fit -- gates in order (absent, directory, over 1 MiB, NUL in 8 KiB or not UTF-8), traced
- 3.2.2 mechanism_paths: fit -- one directory rule for both lists, `.` matches all, RECORDS out, ` (size_ratchet.MECH not read)` once
- 3.2.3 head_lines: fit_with_fixes -- Finding 6 (a BOM `.py` reads `not parsed`)
- 3.2.4 invariant_lines: fit
- 3.2.5 reader_lines: fit_with_fixes -- Finding 1 (shared basename missed for a `(new)` or untracked owned path); ledger line dropped by (a)
- 3.2.6 exit_lines: fit -- EXIT over the whole head first, then the RULE exit part; folder first-seen order; cap line per folder
- 3.2.7 context_lines: fit -- title verbatim, order, unresolvable lines, `--root` only off ROOT, quoted values with a space
- 3.2.8 journal.mechanism_line: fit -- second `changed()` call, late import, catch-all; printed after the owns line, exit code unchanged
- 3.2.9 new: fit -- context after refusal and carry_line, before take_lock; no owns, no tree read; bases passed into prepared
- 3.2.10 main context: fit -- no owns, exit 2; writes nothing; docstring usage line plus one sentence
- 4.1 R1: fit_with_fixes -- `1 outside owns` per (a); Finding 2 (owned-path exclusion untested; plan world's e.py absent)
- 4.1 R2: fit -- exits asserted whole, no `plain line`
- 4.1 R3: fit -- whole mechanism line asserted (RECORDS drop and list labels both bite)
- 4.1 R4: fit -- every cap AT and BEYOND; lines AT asserts line 60 present (`zy/two.py: never b`) and no overflow
- 4.1 R5: fit
- 4.1 R6: fit
- 4.1 R7: fit_with_fixes -- Finding 3 (absent owned path, `<root>/../x.py`, directory reason not written; budget allows); ledger row gone per (a)
- 4.1 R8: fit_with_fixes -- Finding 4 (order after `duties:` not asserted), Finding 8 (source of 202)
- 4.1 R9: fit
- 4.1 R10: fit -- stronger than asked (`... origin/main: none` whole)
- 4.2 COORDINATOR readers line: fit -- text verbatim, `(tool: none yet)` gone
- 4.2 COORDINATOR Cost parenthesis: fit -- verbatim
- 4.2 builder.md (2)-(4): fit -- verbatim
- 4.2 builder.md mechanism-path report line: fit -- verbatim, FO-1057 quote untouched
- 4.2 builder.md readers line and FO-1078 proof: fit -- both verbatim
- 4.2 designer.md Readers: fit -- verbatim, FO-2045 quote kept
- 4.2 critic.md unchanged: fit -- untouched; its ledger clause lapses with (a) as section 6 says
- 4.3 commit lines: fit_with_fixes -- axis 1, tier, ratchet-raise, rule-reworded present; Finding 7 (no AR-n named)
- Deviation (a) ledger line and IMPORT_FORMS shed: fit -- section 6's order taken in order; base forge_code about 8197 (8326 less 131 added plus 2 removed nonblank code lines), budget 129, code 131 even packed, so both sheds were needed; R1 expects `1 outside owns` as section 6 says
- Deviation (b) docstrings to trailing def comments: fit -- no tool reads a function docstring (Grep `get_docstring|__doc__`: only module docstrings, and the new head_lines); see Code quality
- Deviation (c) R8 asserts 202: fit -- `reach` counts every PATHS entry (given plus owns, dispatch.py::reach, card B18 (d)); 201 owns plus one given = 202; the plan's 201 was its own slip, the behaviour is unchanged by N1
- Deviation (d) commit lines from rule_cuts: fit -- rule_cuts printed one `reworded (by line)` pair, `cuts: 1 fragments, 0 ids gone, 1 covered`; the commit line quotes it verbatim
- Tests (Q5): fit_with_fixes -- sources named (plan 3.2, 3.3, 4.1, section 6); 111 test lines against 131 code lines (nonblank, added); no duplicate row; killing power: Findings 2-4 (survivors by trace)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- Finding 5 (`cut` is trim.py::cut); `hit` repeats size_ratchet.py::items' inline predicate (size_ratchet.py:65), which the non-goal forbids extracting (node below)
- CODE QUALITY: fit -- no function over 60 lines (context_lines about 22) or over 3 nesting levels; dense one-liners traced correct
- One road (Q12): fit -- one mechanism_paths for new, context and accept; one context_lines; one scope READER_ROOTS less RECORDS named in three rule texts; HEAD_FORMS a data row with a default (AR-1)
- Factory node (W-315): n/a -- forge-only code, no factory path touched
- Architecture (1.3 invariants): fit -- exit codes unchanged (R8, R10); keys outside NAMES and key-shaped, so parse ends any path block (dispatch.py::parse, KEY); no forge module imported at module level (only stdlib ast, fnmatch, itertools); lock taken after the context; Cost meaning MECHANISM = old list plus AGENTS.md
- VARIETY: fit -- unknown suffix `no head form`, unreadable file a reason, unreadable tree `readers not listed`, failed import said; nothing blocks, nothing defaults silently
- Ratchet raise: fit -- budgets.json forge_code 8266 -> 8326 (+60), W-350 (kind word, scope forge, "about 60 lines"), named in the commit
- Hygiene: fit -- blobs LF as on base for every changed path checked; no Cyrillic in added lines or the message
- class completeness: surfaces walked -- input paths (relative, absolute outside, `(new)`, directory, `.`, absent, spaces), encoding (NUL early and late, cp1251, BOM: Finding 6), magnitude (every cap AT/BEYOND, 1 MiB), name collisions (shared basename: Finding 1), output seam (parse KEY, budget.py read_dispatch). Analog outside owns: rule_cuts.py::shown (forge/tools/rule_cuts.py) is a third cut-with-ellipsis copy.
- probe: none -- no runner with `--root` exists (critic.md Mechanical layer and probe, tool: none yet in forge 2); the dispatch's byte-copy mutation in scratchpad/t-9248-1 is "a copy, edit or restore by hand", which that rule forbids; survivors below are by trace, not run

## Findings

1. forge/tools/dispatch.py::reader_lines -- blocks: no, fix this round. Plan 3.2.5: the term is the repo-relative path "when another name shares the basename". The code counts `sum(basename(n) == base for n in names) > 1`, which needs two HEAD names; a `(new)` or untracked owned path is not in `names`. Witness (scratch world, factory/tools/k.py committed, forge/d2.md says `see k.py`): `context --owns "forge/tools/k.py (new)"` printed `readers: forge/tools/k.py: 1 outside owns: forge/d2.md`; the plan wants 0. Fix: `any(os.path.basename(n) == base and n != r for n in names)`, no added line.
2. forge/tests/test_dispatch_paths.py::wa (R1) -- blocks: no, fix this round. forge/tests/test_d.py holds `x`, so no owned file names d.py: dropping `and not any(related(n, r) for r in bare)` in reader_lines leaves R1 green (trace: d.py and test_d.py do not name `d.py`; R5, R6, R7 own no self-naming file; `.` takes the other branch). That exclusion is the T4 shape (an owned test names the file). The plan world's forge/tools/e.py (`import d`) is also absent. Fix: test_d.py `import d  # d.py`, add e.py `import d`; same dict, no added line.
3. forge/tests/test_dispatch_paths.py::test_context_edges (R7) -- blocks: no, fix this round. 3.3 rows marked R7 with no row: absent owned path -> `absent, not read`, `<root>/../x.py` (absolute outside), directory -> `a directory, not read`. A changed reason string survives (trace). With 20 lines of room, `tests not written` cannot cover them. Fix: two param tuples, one in-body absolute row.
4. forge/tests/test_dispatch_paths.py::test_dispatch_new_context (R8) -- blocks: no, fix this round. Plan R8 and 3.2.9: `context:` after `duties:`, before the warnings and the check output. The row checks only that both are present, so moving `print("\n".join(ctx))` above `print(header(...))` survives (trace). Fix: assert `out.index("duties:") < out.index("context: facts")`.
5. forge/tools/dispatch.py::cut -- blocks: no, fix this round. It re-implements forge/tools/trim.py::cut (`ln[:width] + "..." if width and len(ln) > width else ln`): `trim.cut(x.strip(), None if all_ else CUT)` gives the same output, with a late import as the 1.3 invariant asks. The axis-1 line says "one function per fact", and this is a second copy. forge/tools/rule_cuts.py::shown is a third copy outside the owns. A node for the Lead to open: one cut helper for rule_cuts.py::shown, trim.py::cut and dispatch.cut; plus one path-glob predicate for size_ratchet.py::items (size_ratchet.py:65) and dispatch.hit. The non-goal keeps size_ratchet.py and rule_cuts.py out of N1.
6. forge/tools/dispatch.py::head_lines -- blocks: no, fix this round. A `.py` that starts with a UTF-8 BOM decodes with `﻿` kept, and `ast.parse` raises `invalid non-printable character U+FEFF`, so the line reads `invariants: x.py: not parsed: ...` for a module Python runs. Measured: `ast.parse('﻿"""x"""')` -> SyntaxError. Fix: parse `text.lstrip("﻿")`.
7. commit e5e171b -- blocks: no. Plan 1.2 names AR-1 (HEAD_FORMS rows with a default) and AR-27 (tree_names: an unreadable tree is said, never an empty set; honoured by `readers not listed`). The message names neither. Fix: the Lead's merge commit, or the builder's report, names AR-1 and AR-27.
8. forge/tests/test_dispatch_paths.py, the comment above `doc` -- blocks: no. 202 comes from card B18 (d) (dispatch.py::CAP and reach count given plus owns), not from plan 3.2-4.1 (TESTING rule 4). Fix: name B18 (d) in the existing comment.

## Seam and class notes

- N2 seam: N2 quotes builder.md check (4) and the report line as N1 writes them (verbatim here) and runs `context` on an ab6dc5f clone. Finding 1 does not touch T5 (no second carriers_report.py in the tree I read; estimate, not verified at ab6dc5f).
- Accept output gains one line. No reader parses it but the Lead. The full test set is CI's; the branch is not on origin, so there is no CI run to read.
- TESTING rule 2 ("a table ... for a function that does I/O") names layer-3 tables. R4, R7 and R8 are door rows under rule 3, and the accepted plan prescribes them. No finding.
- Code quality, deviation (b): 15 new dispatch.py lines run over 130 characters (21 -> 36 over the whole file). read_text's chained ternary stats the path again. `print(...) if ctx else None` and `monkeypatch.setattr(...) if boom else None` are used as statements. All traced correct, so not findings. Whether packing to land on 8326/8326 is acceptable instead of section 6's "then a question" is the Lead's call.
- Builder's report (its `similar:`, `friction:`, `tests not written:` lines and R1's red-before) is not in my given. Lines not checked: the Lead may attach the report.

## Spot-checks

- Lead's witness: pytest 53 passed, 236 deselected -- reproduced. size_ratchet: rules_worker 45053/45056, rules_coordinator 57318/57344, forge_code 8326/8326, exit 0 -- reproduced. Owns diff is the 9 plan paths -- reproduced (`--stat`).
- No Cyrillic: python scan of added lines and the message, 0 and False; positive control: the same scan on owner-words.yaml's W-351 line -> True.
- Real-tree positive control: `context --owns forge/tools/dispatch.py forge/tests/test_token_tools.py` on t-9244 printed the title at e5e171b1, mechanism, readers (10 named, including forge/COORDINATOR.md and forge/hooks/budget.py), 4 invariants and 15 forge/tools exits in about 1 s. Every line starts with its key.
- Negative "nothing reads a function docstring": Grep `get_docstring|__doc__` over forge/tools, forge/hooks and measure/tools. The positive control is its module-docstring hits (ci.py, ratchets.py and 8 more).

## Trail

- Read: plan t-9233 r4 sections 0-6; TESTING.md whole; the diff whole; dispatch.py parse, rel_owns, entry, reach, related, owns_forms, prepared, new; journal.py changed, git_text, beyond; size_ratchet.py MECH and items; ratchets.py tree_names and utf8_of; trim.py::cut; rule_cuts.py::shown; siblings.md (axis 1 only); owner-words.yaml W-350.
- Ran in t-9244 (status empty before and after): the DoD pytest -> `53 passed, 236 deselected in 30.84s`; `size_ratchet.py --base origin/main` -> the lines above, `exit 0`; `rule_cuts.py --base origin/main` -> `reworded (by line): "which paths you touch are mechanism paths" -> "the mechanism paths you touch: the dispatch's mechanism: line, pasted"`, `cuts: 1 fragments, 0 ids gone, 1 covered`.
- Witness world: scratchpad/t-9248-1/w (own git repo), `context --owns "forge/tools/k.py (new)" forge/tools/absent.py forge/tools forge/tools/d.py` -> `readers: forge/tools/k.py: 1 outside owns: forge/d2.md`, `invariants: forge/tools/absent.py: absent, not read`, `invariants: forge/tools: a directory, not read`.
- Not rerun (CI canon): refs, carry check, crap_ratchet, universality, the full test set.
