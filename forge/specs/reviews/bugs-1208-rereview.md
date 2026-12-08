# Re-review t-9299: fix rounds of t-9284 (072d68c..945c36a) and t-9285 (072d68c..6d444b2) against t-9288's F1-F8

critic t-9299. Trees: /home/user/wt/t-9284 at 945c36a and /home/user/wt/t-9285 at 6d444b2. Both trees were clean (`git status --porcelain` printed nothing). The decisions below are proposals; the Lead decides.

## Verdict lines

- t-9284: accept. F1-F4 are fixed as prescribed, and nothing goes beyond them and the F3 decision.
- t-9285: fit_with_fixes. F5-F8 are fixed, and the carrier narrowing matches the Lead's decision. One fix before merge, which does not block: N1, a dead branch.
- tests: fit. The rows the verdict asked for are present: the F1 row under `--worktree-base`, a held-only row, a missing-path row, the F5 one-row case with the L-55 row corrected, the list-field rows, and the carrier rows (pinned, outside the repo, living file). Each row names where its expected value comes from.
- Lead decision F3 (an owns entry whose repo-relative form is `.` is refused): sound. `hit()` lets `.` match every entry, so a stored `.` would hold the whole repo. The check reads the stored form (`owns_forms(...)[0]`), so `./`, `x/..`, the root path and a nested worktree base are all refused. The refusal reuses the existing door text.
- Lead decision on carrier narrowing: sound for the data. Measured on the live store through the refs road (aliases included): 169 carrier tokens, 169 exempt, 0 judged. 152 go into the pinned plan copy and 17 into C:/QAFactory/forge-repo. The road is the one SOURCES reader (`parse_sources` via `pinned_sources`). An alias form `plan:N` is judged, which is the safe direction.
- one road: none found. No language, runner or project name appears in either diff.
- DUPLICATION AND CONSISTENCY: the F7 duplicate is closed. `judged_texts`/`line_refs` are the one walk, used by both `words.line_ref_problems` and `refs.words_findings`. `pinned_sources` reuses `parse_sources`, with no second table reader. dispatch.py: the new F3 check prints the same text as the L-138 empty-entry check. Writing the two as one check would be tidier, but this is not a finding.
- CODE QUALITY: N1. No new function is over 60 lines or nested more than 3 deep.
- VARIETY: if SOURCES.md is unreadable, `words add` refuses ("cannot judge line references") and `refs check` gives Cannot. Both fail closed (AR-27). A `words add` with no carrier line reference is now also refused while SOURCES.md is broken. This is consistent with AR-27 and is noted, not raised.
- class completeness: walked the carrier token forms: drive path, backslash path, alias, `../`, `..` inside a pinned path, and a range `:1-3` (probe below). Field shapes: the store holds only str, list and None values (measured), so `judged_texts` covers them. Whole-repo owns forms: `./`, `x/..`, the absolute root, a nested worktree base (same `rel_owns` road), and a glob, which `hit()` matches only at equal depth, so it does not cover the whole repo. Sibling store worklist.py::text_check refuses any token in its single-string text, and refs.json scans worklist.yaml as raw text, so it has no list or carrier gap. No sibling was missed.
- probe: none -- forge 2 has no runner with `--root` (tool: none yet). Control re-runs are green (Trail).

## F1-F8

- F1 fixed: dispatch.py::prepared. On `code is None or code or clash`, the header is rebuilt with `header(a, "(not issued: refused)", rels, ...) + out[len(head):]`. It shows `rels` rather than `owns_forms(a, "(not issued)", ...)[1]`, which is equivalent: no id, and repo-relative paths. Test: test_refusal_under_worktree_base_shows_no_id, which asserts that `\bt-\d+` is absent.
- F2 fixed: test_held_owns_only_refusal_shows_no_id covers a refusal from the clash alone, with code 0. Removing `or clash` would show `/wt/t-2/x/a.py`, and the test asserts that `/t-` is absent (reasoned; no runner). The row `(["x/nope.py"], 1, False)` covers a missing path.
- F3 fixed: dispatch.py::new now runs `any(r == "." for r in owns_forms(a, "", bases)[0])` before the lock is taken. Rows cover `./`, `x/..` and ROOT.
- F4 fixed: the `try/finally` flushes the buffer with the id hidden (`code is None` after a raise). Test: test_raise_in_check_keeps_buffer.
- F5 fixed: refs.py::table_rows. A first line with no header now raises `Cannot("...first line of a table is no file/sha256 header...")`, and the dead `elif not cols` branch is gone. The L-55 row now expects `| d.md`, and a one-row row was added. The real SOURCES.md stays green.
- F6 fixed: `judged_texts` yields every str item of a list value. Rows: test_words `executed_in` and test_refs `executed_in`.
- F7 fixed: one generator, words.py::judged_texts, and one filter, `line_refs`, used by both judges.
- F8 fixed: the docstring now reads "169 of 373 carriers hold `file:line`". Re-measured: 169 records.

## New findings

N1 (t-9285, fix before merge, does not block): words.py::carrier_exempt. Both `re.match(r"[A-Za-z]:/", ...)` tests are dead code. FILE_REF's lookbehind starts a token after the drive colon, so a token never carries a drive letter. Probe: `line_ref_tokens('C:/QAFactory/forge-repo/x.md:12')` gives `/QAFactory/forge-repo/x.md:12`, and `'D:/a.md:1-3'` gives `/a.md:1-3`. `os.path.relpath` never returns a drive path either; across drives it raises instead. Fix: keep only the `/` road. `if name.startswith("/"): rel = relpath(name, root) with backslashes turned to slashes; return True if rel == ".." or rel.startswith("../"); else name = rel`. Then the docstring should say "an absolute path not under root". Behaviour is unchanged, and the test rows stay green.

N2 drop-ok: the 17 live carriers already resolve outside the repo on every OS, and these gaps need inputs no record holds today.
- A Windows absolute path into this repository's own checkout passes on Linux CI, where relpath resolves outside root, but is judged on Windows.
- `parse_sources` keys an untracked SOURCES row by its raw cell, so a bare `c.md:5` carrier would pass.
- On Windows, a cwd on a different drive from root makes relpath raise ValueError: words add refuses, and refs check gives a traceback. This is not a silent pass.

N3 drop-ok: the F3 refusal says "holds an empty entry" for `./` or the root path. The text was prescribed by t-9288. The refusal is still correct; only its wording is loose.

F9 (naming the AR-n invariants) was outside this dispatch. 945c36a names AR-9 in a code comment.

## Trail

Read: both diffs in full. dispatch.py: header, owns_forms, rel_owns, prepared, new. refs.py: FILE_REF, NUM, line_ref_tokens, tracked, table_rows, parse_sources. worklist.py: text_check.

- t-9284: `python -B -m pytest forge/tests/test_dispatch_paths.py -q -p no:cacheprovider` printed `78 passed in 3.05s`, which matches the builder's 78.
- t-9285: `python -B -m pytest forge/tests/test_words.py forge/tests/test_refs.py -q -p no:cacheprovider` printed `138 passed in 1.30s`, which matches the builder's 138.
- t-9285: `python -B forge/tools/refs.py check` printed `legacy rows not judged against a base` / `refs: green`.
- t-9285: `python -B forge/tools/words.py check` printed `listed: ... W-146 scope unknown: for the owner` and exited 0.
- Store query (read_registry, all_aliases, pinned_sources, carrier_exempt): `n 373`, `pinned 73`, `tokens 169 exempt 169`, `carrier-records-with-ref 169`, non-str/list values: `[('open', 'NoneType')]`.
- Token probe: alias `plan:1901` gives False; `../x.md:3` gives False; `forge/specs/../specs/<plan>.md:5` gives True; backslash `\QAFactory\x.md:12` gives True.
- `git ls-files | grep -i SOURCES.md` lists only forge/specs/SOURCES.md.
- Red-before (6 rows, t-9284): not re-derived. The new rows fail on the base by construction: the base prints `/wt/t-9/` in owns lines and accepts `./`.
