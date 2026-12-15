# Plan re-review: L-460WAS draft, round r1 (b2d29174..f893a302)

task: t-10323WAS (critic, plan gate, re-review of t-10322WAS). Reviewed: the fix diff (scratchpad l460-r1.diff), the draft at f893a302 (main checkout), against the first verdict forge/specs/reviews/20261215-l460-plan-review.md.

verdict: fit_with_fixes -- 0 blocking findings; F1-F10 of t-10322WAS all fixed; four new non-blocking findings (N-A..N-D), each to fix before the builder is dispatched; the decisions are the Lead's

F1 absent DoD: fixed -- N2 step 4 reads `(dod or "")` (draft N2 step 4), edge bullet "absent DoD", row T15 (exit 1, `missing: DoD`, `3 of 3`, no prepare line); traced: no span, so `ci_named([])` gives every False and all 3 are listed; `check` returns 1 on `missing: DoD` (dispatch.py::check, `return 1 if bad else 0`)
F2 third count: fixed -- 1.4 bullet 3, N1 step 2 (`critic` vs `none`/`?` attribution), N1 Edges (13 of 16 critic); premise re-run: `Counter({'designer': 26, 'builder': 25, 'critic': 13, 'none': 3})` (designer +1 since t-10322WAS, the window is still written, which the new measuring-time clause covers)
F3 seam on L-461WAS: fixed -- worklist.yaml L-461WAS history note 2026-12-15T16:40:07Z names the --local flag, CI_RUN, CRAP_CLAUSE, crap_ratchet.py and one runs-locally predicate; committed in f893a30; status line read: "state": "open"
F4 duplicate rows: fixed in placement (R3-R7 go into the existing table, new rows R1, R2, R8 only, R10 an index assert on R2) -- but the R4 input no longer matches its target row (N-B)
F5 silent cases: fixed for (a) abbreviation and (b) path in a span -- (c) "misspelt id" is now listed as silent but the new reader prints on it (N-C)
F6 spec line placement: fixed -- `[line] + retry_rule(root) + spec_line(causes)`, R10 "after the last line starting two spaces"
F7 COORDINATOR.md reader: fixed -- section 4 "Read-only dependency added"
F8 test names bound to -k: fixed -- `test_ci_jobs_line`, `test_ci_jobs_no_owns`, `test_spec_quotes_stand_in_coordinator`, R rows in `test_retry_lines_on_reprepare`; T13 cut first -- T16 is not assigned to a function (N-D)
F9 third DoD reader: fixed -- CI_SEG/CI_ONLY gone (grep 0 outside section 10's record), events + positional + CI_TAKES; T1-T16 trace green on the real functions (Spot-checks) -- the interpreter and env drop re-implements foreign_write.parse (N-A), and "the backticked spans" needs "inner text" (N-A)
F10 local predicate: fixed -- section 6 bullet, carried by the same L-461WAS note
tests (Q5): fit_with_fixes -- T15 and T16 are new behaviour rows (no existing `new` row with no `--dod`: the `missing: DoD` rows of test_token_tools.py:289-292 judge `check` form text); N-B, N-D
one road: fit -- unchanged by r1; the shell split now goes through the repo's one shell reader
factory node: fit -- not a factory node; `project differs / free agent: n/a` stands
variety: fit -- an unknown list is one `ci jobs not printed:` line; an absent DoD now lists every job beside `missing: DoD` (no crash, no block, no silent default)
duplication and consistency: fit_with_fixes -- N-A (the head parse of a python run is re-implemented beside foreign_write.parse and retro.py::store_tools)
code quality: fit -- `prepared` 19 before and after the call-site text (measured); a ci_named prototype at the spec's shape measures complexity 17, nesting 3 (note below)
refusal/noqa: fit -- the new text adds no refusal, no `noqa`, no line starting `refus` (grep, control below)
size: fit -- the draft is 39,979 bytes, 21 under 40,000; every fix below must be byte-neutral or paid by a cut (N-C and the duplicate edge bullet free room)
class completeness: walked the DoD readers (wide, envs/env_prefix, the new ci_named, retro.py::store_tools), every 1.4 silent case against the new reader, all five R3-R7 inputs against the existing table rows, the None-DoD neighbours (wide, envs, header), and the T rows against the ticks-kept reading of step 4
probe: none -- plan gate, no diff of code and no runner with --root

## Findings

N-A (non-blocking, fix before merge; draft N2 `ci_named`, line 93, and step 4, line 98; duplication). Two parts.
(1) The drop "leading words matching ENVWORD and the interpreter words `python`, `python3`, `-B`" is a second head parser. The repo has one: foreign_write.parse strips VAR= (ASSIGN), takes the basename, lowercases and drops `.exe`; retro.py::store_tools reads a python run's script as `fw.positional(args[:e], takes=PY_TAKES)` with PY_ENDS. Input `python.exe -I forge/tools/ci.py --only lint` -> the draft's drop leaves `python.exe` first, so no ci.py run is seen and all 3 jobs are listed. The existing road gives head `python`, script `forge/tools/ci.py`, rest `['--only', 'lint']`; the same holds for `X=1 /usr/bin/python3 -B ... check` (measured, trail). The draft's form errs toward printing, so no false silence. It is still a re-implemented reader (critic rule on reuse). Fix: ci_named reads each seg as `c = fw.parse(words, "", False)`, a run when `c.head` is `python*` and the first positional of `c.args` (PY_TAKES/PY_ENDS of retro.py, or the same two tuples named once) ends with `ci.py`. Or section 6 gives the reason to keep the hand drop. The choice is the Lead's.
(2) Step 4 says `spans` = "the backticked spans ... (dispatch.py::TICKS, as `wide` reads them)". TICKS.findall returns the spans WITH their ticks. Read that way, the first word is `` `python `` and the last arg is `` HEAD` ``. Measured on the prototype: T3, T4 and T16 give `3 of 3`, and T5 prints a line where none is expected. `wide` strips them (`span.strip("`")`), so the reference carries it, but only by inference. Fix: "the inner text of each backticked span". The T rows would catch the misreading, so this does not block.

N-B (non-blocking, fix before the builder; R table, line 179, and the sentence at line 173). Row 452 holds `["capability"]` (one cause). The draft maps R4 `capability, capability` onto it with want `retry: 2 earlier`. Added there as written, the row prints `retry: 1 earlier reject(s)` and goes red. The sentence also names the existing rows "(tooling, tooling)" and the R table shows R7 as `None, "?"`, but the rows are `["tooling"]` (454) and `[None, 7]` (456). R5's and R7's strings still hold on those rows. Fix (byte-neutral): R4 causes `capability`, want `retry: 1 earlier`; R5 `tooling`; R7 `None, 7`; the sentence says `(tooling)`.

N-C (non-blocking; draft 1.4, line 42). "a misspelt id `--only Lint` (names no row: the other rows stay listed, `Lint` is not)" sits in the list of cases where N2 errs silent. With the new reader it is not silent. ids = {Lint}, every False, so `lint` is not in ids and is listed: `3 of 3: lint, worklist, pages` (measured). F5(c) was true of the old CI_ONLY regex (`[a-z0-9_-]+` missed `Lint`, so every = True); round r1 changed the reader but kept the claim. Fix: drop the clause. That frees about 100 bytes toward N-A and N-D.

N-D (non-blocking; test rows header, line 122). "T1-T9, T11-T15 in one parametrized `test_ci_jobs_line`" leaves T16 out, so a builder may put it in a function the DoD's `-k ci_jobs` does not select. Fix (byte-neutral): "T11-T16".

## Seam and class notes
- Byte room: 21 bytes. The edge bullet "empty/absent DoD -> every local job is listed" (line 112) now repeats the new "absent DoD" bullet (line 111). Cutting it and N-C pays for N-A's words.
- CRAP headroom: a ci_named written to the spec's shape (one comprehension over spans and events, a drop loop, a last-`--only` loop) measures complexity 17 by crap_ratchet.own. Its CRAP stays under 20 only with coverage of about 78% or more (`c*c*(1-p)**3 + c`, crap_ratchet.py). The T rows cover its branches. With N-A's road, the head drop moves into fw.parse and the number falls. Not a finding: no concrete failure.
- 1.4 abbreviation clause traced true: `--onl lint` -> positional `['lint']`, no `--only` -> every True -> no line (silent, as written).
- A backtick-less DoD is wrapped whole into one span. Its prose is read as a command, but ci.py counts only at a segment head (`run ci.py; then pytest` -> `3 of 3`, measured), so prose still errs toward printing.
- AR naming carried from t-10322WAS: the builder's commit names AR-9, AR-27 and AR-29.

## Spot-checks
- T trace on the real functions: dispatch.foreign_write().events/positional, dispatch.ENVWORD/TICKS, with a ci_named prototype written to the spec and CI_TAKES as the draft gives it. T1 3 of 3; T3 2 of 3 worklist, pages; T4 2 of 3 lint, pages (the last `--only`); T5 no line (ENVWORD and interpreter drop); T6 3 of 3 (`check` first positional); T7 1 of 3 pages (backslash); T8 3 of 3; T15 3 of 3; T16 2 of 3 worklist, pages (quote removed by tokens). Also: `--base main matrix` 3 of 3; `cd forge/tools && python ci.py --only lint` 2 of 3. Every expected value holds.
- CI_TAKES equals ci.py::main's value options (`--list`, `--base`, `--head`, `--base-fallback`, `--only`, `--github-output`). `cmd` is `nargs="?"` with choices matrix/check, and `--only` is a plain store, so the last one wins.
- FOREIGN is built from dispatch.py's own path, not `--root`, so ci_named loads the hook in a tmp-root test (dispatch.py FOREIGN; hook is lru_cached).
- `prepared` complexity: 19 on the current source and on the source with the call-site line replaced (count of the old line: 1); retry_lines 3.
- refusal/noqa grep over the diff's added lines: 3 hits, all words, not new refusals ("no new refusal", `ci.Refuse`, `Refuse` in the readers line); `noqa` 0; lines starting `refus` 0. Control of the same shape: the removed lines give 2, the whole draft 27.
- Stale names: `CI_SEG|CI_ONLY|norm` appear only in section 10's record line; control: `CI_TAKES` 2 hits.

## Trail
- Read: fix diff (whole); first verdict (whole); draft lines 1-60, 78-145, 172-186; foreign_write.py tokens/events/positional/long_opt/parse; dispatch.py value_problems, check, wide, foreign_write, env_prefix, envs, retry_lines, capped, prepared, FOREIGN/hook; ci.py main and load; retro.py store_tools, PY_TAKES, PY_ENDS; test_dispatch_paths.py 451-462; worklist.yaml L-461WAS..L-463WAS.
- `git log --oneline -3` -> f893a30, c12e48f, b2d2917; status: one journal file modified (not mine).
- `wc -c` draft -> 39979.
- N1 command (verbatim from the draft) -> `Counter({'designer': 26, 'builder': 25, 'critic': 13, 'none': 3})` at 2026-12-15T16:43:08Z.
- Prototype trace (python on stdin, no file written): `complexity ci_named: [17]`; ticks-kept column: T3, T4, T5, T16, cd -> `3 of 3`.
- Parse-road control: `python.exe -I forge/tools/ci.py --only lint` -> `python forge/tools/ci.py ['--only', 'lint']`; `X=1 /usr/bin/python3 -B forge/tools/ci.py check` -> `python3 forge/tools/ci.py ['check']`.
- `prepared`: `[3, 19]` and `[3, 19]` (retry_lines, prepared) before and after the call-site text.
