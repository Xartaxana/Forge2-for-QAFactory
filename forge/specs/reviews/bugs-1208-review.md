# Review t-9288: merge-1208 bug fixes (diff 633b68d..3547d37)

critic t-9288; tree /home/user/wt/merge-1208 at 3547d37; the decisions below are proposals, and the Lead decides.

## Verdict lines

- t-9284 (L-138, L-90): blocker -- failure_class: capability. A refused call made with `--worktree-base` still prints the issued id inside every owns line (F1). The builder named this as a snag but did not fix it, and it breaks the dispatch edge "any refusal prints no task id" on the road forge/COORDINATOR.md prescribes (Parallel writers (1)).
- t-9285 (L-56, L-55): blocker -- failure_class: capability. table_rows still reads the first row of a headerless table as its header and skips it, so a one-row headerless table stays green and unread (F5). Both judges skip list-valued text fields (F6).
- t-9286 (L-75): fit -- every edge holds. Unknown type: silent, exit 0. Forge role without an id: warns. Agents folder absent: today's warning.
- t-9287 (L-68): fit -- the base comes from origin/main, resolved before the worktree is made. If it does not resolve, the run goes on as today. The base-only choice is sound (see Seam and class notes).
- 3547d37 (Lead, SOURCES.md header): fit -- refs check is green, and the 17 rows are now parsed and judged.
- tests: fit_with_fixes -- every new row records where its expected value comes from. Fixes: a row for a refusal caused only by a held-owns clash (F2), and the test_refs row that writes the F5 gap into a test (F5).
- one road: none found. Grepped the diff for language, runner and project names: none. The `main` in push_base matches the existing `refs/heads/main` in dispatch.py::in_main.
- factory node: n/a -- the diff does not touch factory/.
- DUPLICATION AND CONSISTENCY: F7 (the carrier exemption and the string-only filter are written twice). Checked the reader, tokenizer and path resolver: words_findings reuses words.read_registry and refs.line_ref_tokens, and words reuses refs.line_ref_tokens, as worklist.py::text_check does. dispatch_line now holds two role tables (note N3).
- CODE QUALITY: F8 (a docstring states a wrong count). No new function is over 60 lines or nested more than 3 deep. The `elif not cols` branch in table_rows becomes dead code once F5 is fixed.
- VARIETY: unknown agent type -> silent, as the spec asks. Unreadable agents folder -> today's warning. Unresolved base -> ci.py prints "not judged". Unknown SOURCES header -> Cannot, except the one-row case, which passes silently (F5, AR-27).
- architecture: the diff touches AR-27 (unknown never passes), AR-9 (refusal names a door) and AR-14 (the store's writer). No commit names an AR-n (F9).
- class completeness: walked these axes. Empty and blank entries, and paths that normalize to the root (F3). Nesting: list fields (F6). Table shape: one row, glued prose, empty cells (F5). Other Agent-keyed hooks: none, positive control below. Other add commands that print an id before refusing: worklist.py::cmd_add prints only after save. Other stores refs check reads: forge/worklist.yaml is already in refs.json scan.
- probe: none -- no runner with `--root` exists in forge 2 (forge/tools has no mutate tool; critic.md says "tool: none yet"). The control re-run is green (Trail).
- ratchets: not read -- `gh run list --branch w/merge-1208` printed nothing, so there is no CI run yet. The diff changes no ratchet file (diff --stat).

## Findings

F1 (t-9284, blocks merge). forge/tools/dispatch.py::prepared, together with owns_forms. Only the line `task: <id>` is replaced. The owns lines shown under `--worktree-base` are `<base>/<task>/<path>`, built before the verdict is known. Witness from a scratch root: `new ... --worktree-base /wt --owns x/a.py /elsewhere/q.py` exits 1 and prints `task: (not issued: refused)`, then `/wt/t-9/x/a.py`. COORDINATOR (1) says the Lead issues ids with `--worktree-base`, so this is the routine road. Fix: on refusal, rebuild the header part of the buffer instead of replacing a string. Keep `head = header(a, task, shown, dod, carry)`. Then on `code or clash` set `out = header(a, "(not issued: refused)", owns_forms(a, "(not issued)", bases)[1], dod, carry) + out[len(head):]`. Add a test row with `--worktree-base` and assert that `t-` is absent.

F2 (tests, fix in this round, does not block merge). forge/tests/test_dispatch_paths.py::test_new_refusal_prints_no_id. The edge lists held owns and missing path. No row covers a refusal caused only by a clash, where code == 0 and clash is set. A mutant that drops `or clash` from the replace condition would survive (reasoned, not run: no runner). Fix: add one row where an owns path is held by an earlier prepared task, and one `owns missing` row.

F3 (t-9284 sibling on the magnitude axis, fix in this round or as a node with an executor; whether whole-repo owns is ever legitimate is the Lead's call). dispatch.py::new tests the raw text (`o.strip()`), but the harm L-138 names comes from the stored form. rel_owns turns `./`, `x/..` and the absolute root path into `.`. `--owns ./` passes the new check and stores `['.']`, which holds every path. Fix: refuse an owns entry whose repo-relative form (`rels`) is `.`, with the same door text. If the Lead wants whole-repo owns, record it as a node instead.

F4 (t-9284, does not block). If check or clash_of raises inside `redirect_stdout`, the buffered diagnostics are lost and only a traceback is shown. Fix: flush the buffer (header replaced) in a `finally`.

F5 (t-9285, blocks merge; AR-27). forge/tools/refs.py::table_rows. The first pipe line after a blank or prose line always becomes `cols = header_cols(cells)`, even when it is a data row. Measured with refs.table_rows on the strings below.
- `TH + "| c.md |<sha>|\n\n| d.md |<sha>|\n"` returns only c.md, so d.md is unread and check is green.
- `"...prose\n| d.md |<sha>|\n"` gives the same result.
- In the two-row case, only the second row is named.

This is exactly the L-55 class ("an unread one is Cannot naming the file and row"). The real SOURCES.md lost its first row this way before 3547d37. Fix: when `not inside` and `header_cols(cells)` is empty, raise `Cannot("%s: first line of a table is no file/sha256 header: %s")`, and delete the dead `elif not cols` branch. The real file stays green, because both of its tables have the `| file | ... | sha256 |` header. In forge/tests/test_refs.py ROWS, the L-55 row that expects "row under a header ... | e.md" should expect `| d.md`.

F6 (t-9285 sibling on the nesting axis, blocks merge). words.py::line_ref_problems and refs.py::words_findings both judge only `isinstance(v, str)`. The store has list fields: `executed_in` holds 241 strings across 373 records, and `rests_on` holds strings too. They contain `path::symbol` locators, which is the field where a `file:line` would most likely be written. Measured: `words.line_ref_problems({"executed_in": ["forge/tools/dispatch.py:575"], "words": "x"})` returns `[]`, and check would stay green. The current store has 0 such tokens (measured), so the fix keeps it green. Fix: see F7.

F7 (t-9285, fix before merge). The rule "every str field except carrier" is copied into words.py::line_ref_problems and refs.py::words_findings. If the rule changes in one copy only, add and check diverge. Fix: one generator in words.py, e.g. `judged_texts(rec)`, yielding (field, text) for each str value and each str item of a list value, with carrier left out. Both callers use it. This closes F6 in one place.

F8 (t-9285, fix before merge, one line). The refs.py::words_findings docstring says "373 records hold `file:line` there". Measured: 373 records hold a carrier, and 169 of those carriers hold a line reference (command in Trail). The builder's note says "150+". Fix: "169 of 373 carriers hold `file:line`" or drop the number.

F9 (all four, does not block; no reader is starved). The commits name no AR-n. The touched invariants are AR-27 (t-9285 L-55, t-9286 fallback, t-9287 no base), AR-9 (the empty-owns refusal door) and AR-14 (words add as the store's one writer). Fix: name them in the fix-round commit or in the merge note.

## Seam and class notes

- Carrier exemption (t-9285), judged as a decision: it is sound for the data. All 169 carrier line references point into frozen sources: 152 into forge/specs/20261125-forge2-light-factory-plan.md, which has a pinned SOURCES row, and 17 into C:/QAFactory/forge-repo, the old forge repository, which README.md (The previous factory) says is FROZEN. A line number into a byte-pinned copy is stable, so the CLAUDE.md "never by a line number" harm (drift) cannot happen there. Its weak point: the exemption covers the whole field, so a future carrier into a living file would pass both judges. Proposal (the Lead decides): keep it, or narrow it to tokens whose file is a frozen SOURCES row or lies outside the repository.
- Base-only choice (t-9287), judged: ci-jobs.json has 12 built rows. No row uses `{head}`. One row uses `{range}` (`secrets`). It stays "not judged here", but pre-push's own `scan` step already scans the pushed range for secrets, so nothing is left unguarded. `{base}` rows (worklist, rates) and FORGE_BASE are now judged. `--base-fallback` is not needed because the sha is resolved directly. Passing `--head` in place would mislabel a push of a ref that is not HEAD. Two notes, no fixes: (a) a stale local origin/main widens the judged range compared with CI's fresh PR base (estimate, not verified); (b) push_base turns a git failure (exit > 1) into "no base" without saying why. ci.py still prints "not judged", so this is no silent pass.
- N3 (t-9286): dispatch_line.py now has load_roles, which is dispatch.ROLES (its docstring: "t-2109 F2: one copy"), and forge_roles, the agent stems. The two differ by `architect`. The dispatch prescribed the stems, so this is failure_class spec if the Lead wants one table. Today an `architect` launch still warns, as it did before.
- Seams: dispatch.py, refs.py, words.py and pre-push are changed by adding code in place, with nothing reordered. 3547d37 adds a header only.

## Spot-checks

- "no other hook keys on subagent_type": `grep -rlni subagent_type forge/hooks .claude/settings.json` finds dispatch_line.py only. Positive control: `grep -c` gives 2 in dispatch_line.py. budget.py has no Agent branch.
- "the current store stays green": `refs.py check` prints `refs: green`.
- "SOURCES.md became Cannot without the header": not re-derived. F5 shows that the first of the 17 rows was unread rather than Cannot.

## Trail

Read: the full diff 633b68d..3547d37. forge/tools/dispatch.py: check, reach, judge, rel_owns, header, owns_forms, clash_of, prepared, new. journal.py: issue, extra_fields. refs.py: line_ref_tokens, header_cols, source_row, table_rows. ci.py: resolve_base, fill, run_all. pre-push: peel, STEP. worklist.py: text_check, cmd_add. Also .claude/settings.json, forge/refs.json scan, forge/ci-jobs.json, and COORDINATOR Parallel writers (1).

Commands, with output tails:
- DoD: 4 files, `229 passed in 5.51s`.
- `pytest forge/tests/test_hooks.py -k "pre_push or prepush or ci"`: `40 passed, 260 deselected in 5.85s`.
- `python -B forge/tools/refs.py check`: `legacy rows not judged against a base` / `refs: green`.
- `git status --porcelain` before any run: empty.
- Store query (words.read_registry plus refs.line_ref_tokens): 373 records, 373 str carriers, 169 with a line reference; executed_in list of 241 str; LIST REF lines: none.
- refs.table_rows probes on the strings in F5: single headerless row -> `[('c.md', ...)]`; glued prose -> `[('c.md', ...)]`; `header_cols(['d.md', sha])` -> `()`.
- words.line_ref_problems on a list field -> `[]`.
- dispatch.main in /tmp/claude-0/s/162320899550/scratchpad/t-9288-1/r with `--worktree-base /wt`: `code 1`, `task: (not issued: refused)`, `/wt/t-9/x/a.py`, `journal prepare: False`.
- `gh run list --branch w/merge-1208 -L 2`: empty.
