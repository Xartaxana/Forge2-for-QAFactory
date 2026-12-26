# Code review r2: fix round F1-F4 of the exam model-family change, w/t-11115JHC a40f4c9a..76bc254e

Critic, t-11115JHC. Fix diff only (seeded.py +16/-14, test_seeded.py +4/-1), against the r1 verdict forge/specs/reviews/20261226-exam-model-family-code-review.md (F1-F4 the builder's, F5 the Lead's).

## Verdict lines

- F1 (test row, harness exit 1 with opus ids): fit -- the row now reports `{"opus": ["claude-opus-5-6"]}` with status `unmeasured: harness exit 1` and still expects exit 2 and `the probe failed (unmeasured: harness exit 1)`; `probed` writes raw.txt whatever the status (test_seeded.py `::probed`), so the reading gate is exercised; M2 killed
- F2 (fingerprint-less judge row not counted): fit -- one judge row of the cut folder loses `fingerprint` before the resume, the shape `::keep_judge` writes; row (b) keeps its expected text; M3 killed with exactly the text r1 traced (`claude-opus-5-5, none, this step's judge`)
- F3 (shared no-tools launch): fit_with_fixes -- `launch_no_tools` carries the folder/out pair, task.md, the parts and `spec_for(..., "judge_command")` + `call_arm` once; `ask_judge` passes the same arguments as before (jid, "judge", model; label, lot, `keep_judge`, `marks_of` untouched); one leftover copy, F6
- F4 (texts): fit -- `self.trees` and `cleanup` name the model-probe folders; both are true against seeded.py:988 and :1357
- fit to the r1 fixes (Q1): fit -- F1-F4 each answered as written; F5 is the Lead's (commit 76bc254e names no AR-n either; the diff touches no invariant beyond r1's AR-1)
- silent points (Q2): fit -- two order shifts, both harmless: `ask_judge` reads its model before task.md is written (a KeyError on a run row with no fingerprint now leaves no task.md; it raised before too); `probe_models` appends to `ex.trees` before task.md is written (cleanup reads `ex.trees` only after a complete run; a probe failure ends the run first; `judge` never runs cleanup)
- seams (Q3): fit -- only seeded.py and test_seeded.py; no signature of a called function changed; the new helper has two callers (grep, below)
- class completeness (Q4): `class completeness:` the no-tools launch sites walked: `call_arm(` callers -- `::arm_rows` and `::run_once` launch with tools and a tree (not this class), `::ask_judge` and `::probe_models` now through `launch_no_tools`; the folder-path neighbour `os.path.join(ex.copies, ...)` walked (5 hits: :923 helper, :988 probe, :1058 judge out, :1137 `side`, :1154 arm tree) -- :988 is F6; siblings: none named by the dispatch
- tests (Q5): fit -- 2 probes, both killed with green controls; F1 changes a row's input (no new row), F2 adds 3 lines inside r1's headroom; no duplicate row; the expected values come from spec part 8 rows 1-2 as before
- duplication and consistency (Q6): fit_with_fixes -- F6: `probe_models` re-derives the helper's folder path
- code quality (Q7): fit_with_fixes -- F6; `launch_no_tools` 7 lines, one level; its spec result is read by the probe (`arm.from_json(spec, ...)`) and ignored by `ask_judge` (`_`), as the r1 fix asked
- hygiene (Q8): fit -- both files `i/lf w/lf`, as at r1; seeded.py head crlf 0, lf 2150; commit text Cyrillic 0 of 551 chars (control: a Cyrillic word counts 3)
- ratchets (Q9): fit -- no baseline, suppress or ratchet row in the fix diff; CI not read: no PR (dispatch: no push)
- architecture (Q10): fit -- no producer or reader added or removed; the run rows and out folders the judge and the probe write keep their paths
- VARIETY: fit -- no new value read; refusals unchanged
- role judgment (Q11): fit -- no role text touched
- one road (Q12): fit -- the fix makes the no-tools launch one road for both callers; no harness, project or case branch added
- factory node: n/a -- measure/tools is the forge's exam tool, as r1
- otherwise: fit -- tried: a run row with no fingerprint and no `judge_model` (KeyError before and after; only the task.md write moves); put_file raising in the probe (the path sits in `ex.trees` with no folder; the run crashes before cleanup, so no `cleanup failed` line); `--resume` row (a) with the popped judge row (arm-side refusal fires first, the pop is inert); a cut folder whose only judge row loses its fingerprint (not this test's world: the world has at least two judge rows, the control run is green)
- exclusions that stay: none added in this round
- probes: M2 killed, M3 killed (Spot-checks 2)
- replacement texts: F6 re-read; not re-read: none

## Findings

F6 (Q6/Q7; seeded.py:988 against seeded.py:923; fix before merge, not blocking). F3 asked for one place that knows how a no-tools session folder is laid out; `probe_models` still builds `os.path.join(ex.copies, pid)` itself for `ex.trees` while `launch_no_tools` builds the folder it writes. Failure scenario: the helper's folder moves (e.g. under `side(ex, "probe", sid)`) -> the probe's `ex.trees` row names a path never made -> `cleanup` prints `cleanup failed: ...` and the real probe folder stays under copies_root. The builder named this leftover in the hand-back. Fix: the helper returns the folder too, the probe appends what it gets:

```
    return spec, call_arm(spec, folder, out), out, folder
...
    _, jrow, out, _ = launch_no_tools(ex, prompt, jid, "judge", model)
...
    spec, row, out, folder = launch_no_tools(ex, PROBE_TASK.encode("utf-8"), pid, "model", fam)
    ex.trees.append(folder)
```

Traced on each input kind the changed lines reach: a measured or `unmeasured: model (` probe (path appended after the call instead of before; `cleanup` sorts `ex.trees` and runs only after a complete run -> same folders deleted); a limit or failed probe (Limit/Refuse raised -> no cleanup in either order); `judge` (never cleans up -> same); `ask_judge` (folder ignored -> same rows, lot and out). The arm trees keep their append-before-build at :1155 (a half-built tree mid-run); the probe has no such mid-run window. Docstring: `(spec, run row, out folder, session folder)`.

## Seam and class notes

- `launch_no_tools` callers: grep `launch_no_tools\|probe_models` over measure and forge `*.py` -> :938 (`ask_judge`), :989 (`probe_models`), :1011 (`served_model` calls `probe_models`); no test or other tool calls the helper.
- Argument identity checked by reading both sides: before, `ask_judge` called `spec_for(ex, model, jid, "judge", parts, "judge_command")` with `parts` from the same prompt bytes, and `probe_models` `spec_for(ex, fam, pid, "model", parts, "judge_command")`; the helper calls `spec_for(ex, model, sid, who, parts, "judge_command")` with each caller's values. `spec_for`'s endpoint row is read only for `command_key == "command"` (:772), so neither caller can meet an endpoint refusal, as before.

## Spot-checks

1. DoD re-run (worktree, clean tree): 113 passed, 299 deselected -- the builder's count reproduced.
2. Probes through `mutate_once.py --root` (tree clean before each and after; the runner refuses on a red control, :140):
   - M2 `read = status == "measured" or status.startswith("unmeasured: model (")` -> `read = True`, test `test_family_probe_refuses`: killed -- `FAILED ...[opus-extra3-reported3-unmeasured: harness exit 1-None-2-...]`, stdout `model: claude-opus-5-6 (--model opus)` (the mutant resolved and launched); `1 failed, 6 passed`. r1: survived.
   - M3 `r["arm"] == "judge" and r.get("fingerprint", {}).get("model"))` -> `r["arm"] == "judge")`, test `test_resume_refuses_a_folder_of_another_version`: control `2 passed in 3.31s`; mutant `FAILED ...[tail1-extra1-...]`, assertion text `judges ran on claude-opus-5-5, none, this step's judge`; `1 failed, 1 passed`. r1: survived. Both kills are assertion failures, not import or collection errors.
3. Builder's notes verified: the model read before task.md (`ask_judge`, :937-938) and the probe's own `ex.trees` path (:988) -- both read; the first is harmless (Q2), the second is F6.
4. Fix diff touches only the two files (`git diff --name-only`); nothing beyond F1-F4.

## Trail

- Read: CLAUDE.md, .claude/agents/critic.md; the r1 review whole; `git diff a40f4c9a 76bc254e` whole; seeded.py :658-690, :763-775, :921-942, :984-1025, :1135-1137, :1352-1371; test_seeded.py :1746-1800; mutate_once.py :120-175 (prints, control).
- `git status --porcelain` -> (empty) before the DoD, before and after each probe.
- `python -B -m pytest forge/tests/test_seeded.py -q -k "family or run_model or resume or judge or due or data_rows"` -> `113 passed, 299 deselected in 67.69s (0:01:07)`
- `grep -n "os.path.join(ex.copies" measure/tools/seeded.py` -> :923, :988, :1058, :1137 (`side`), :1154; `grep -n "\.trees"` -> :623, :988, :1155, :1357
- `git ls-files --eol` (2 files) -> `i/lf w/lf attr/-text` each; seeded.py at 76bc254e `crlf 0 lf 2150`
- commit text 76bc254e: Cyrillic 0, 551 chars; control: a 3-letter Cyrillic word -> 3
- M2 -> `1 failed, 6 passed in 4.93s`, `outcome: killed`
- M3 -> control `2 passed in 3.31s`; `1 failed, 1 passed in 2.76s`, `outcome: killed` (full output: scratchpad t-11115JHC-1-m3.txt)
