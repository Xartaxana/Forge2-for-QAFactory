# t-11671ZSB: five gaps of the exam tool (L-687VTL), build report

Branch `w/t-11671ZSB`, worktree `C:/QAFactory/forge2-wt/t-11671ZSB`, commit 6c7778f3e. Not pushed.
Files: `measure/tools/seeded.py` (+56 -10), `measure/tests/test_seeded.py` (+55 -1).

## Items

| edge | state | what |
|---|---|---|
| 1 judge ids of the whole chain | DONE | `resume_chain` + `judge_why`; `resume_why` calls the second |
| 2 unreadable link | DONE | gone or no runs.jsonl, empty, not UTF-8, a path, a loop: refused naming `<day>/resumed.txt` |
| 3 chain with no judge row | DONE | taken |
| 4 the door | DONE | the refusal says: set launch.judge_model of arms.yaml to the id; --model does not touch the judge |
| 5 id with no version | DONE | `family_of` |
| 6 doubled modelUsage key | DONE | `probe_models` runs `arm.strict_loads` before `arm.from_json` |
| 7 git without GIT_ variables | DONE | `git()` passes `HIO.genv()` (forge/hooks, reused); it also sets GIT_NO_REPLACE_OBJECTS=1 |
| 8 ignored file in the snapshot | DONE | `git add -A -f` |
| 9 no chain: as before | DONE | existing resume rows pass; the one difference is edge 4's added text |

## Effect claimed, check, unproven

Effect: the five gaps are closed on stand-ins. Least refuting check:
`python -B -m pytest -q -p no:cacheprovider measure/tests/test_seeded.py -k "resume or family or probe or snapshot or git or dated"`.
Unproven: a real harness; the whole test file (CI; the three leak rows were not run); a day folder that is a junction
to outside the set (the name check does not see it).

## Witness

Red before (old `seeded.py` copied in from HEAD, then restored, `cmp` equal), DoD's -k: `11 failed, 28 passed, 386 deselected`.
Failed: the three new PROBES rows, the chain row `[True]`, the five unreadable-chain rows, the git row, the snapshot row.
Green on the old code by construction: the chain row `[False]` (edge 3) and the dated id (edge 5, positive side).
The test `test_a_dated_id_and_a_chain_of_two_judges` replaced the dated-id one after that run (its second half calls
`judge_why`, which the old code does not have).

After the last edit, on 6c7778f3e: the DoD command `38 passed, 387 deselected`, exit 0.
With `or dated` added: `39 passed` (run before the last edit, which only removed a noqa mark from an import line).
`python -B forge/tools/ci.py --local --head HEAD`: exit 0, `ok suppress`, `not built: 0`. Its first run failed on
`suppress` (a new `# noqa: E402` on the hio import); the mark was removed and the commit amended.

Complexity (`crap_ratchet.py --local --list`; limit 20): resume_chain 9, judge_why 7, resume_why 11 (was 13),
family_of 3, git 1, snapshot 3, probe_models 6 (was 5).

## dispatch check

1. Claims: the four places, `arm.from_json` on raw.txt and `arm.strict_loads` as the strict reader: hold (read).
   The three leak rows known red: not checked.
2. Fit, no decision needed: "each row red on the old code" cannot hold for edges 3 and 9, which keep behaviour.
   Edge 4 changes the refusal text a folder with no chain also gets, against edge 9's "byte for byte": edge 4 taken.
   Settled silences: two judge ids in one chain print no door (no one judge_model takes them); a link folder with no
   runs.jsonl is an unreadable link (edge 2).
   Silent and left as it was, for the Lead: the "already resumed" scan reads resumed.txt of every other folder. An
   empty or garbled one there passes in silence, a non-UTF-8 one ends in a traceback.
3. Outside owns: none. `measure/seeded/EXAMS.md` Part B stays true.
4. Mechanism: the dispatch printed no `mechanism:` line. `measure/tools/seeded.py (MECH)`, commit 6c7778f3e.

## similar

- git child that inherits GIT_: `grep -rnE 'subprocess\.(run|Popen|check_output)' measure/tools` -> seeded.py::git
  changed; `arm.py::git` differs: not this dispatch's file, and its callers (lines 932-1203, the prepare road) pass no
  env, so they have the SAME defect: listed, not changed. `arm.py::sh` and `seeded.py::run_check` (a key's command,
  which may call git) also run with the caller's environment: not changed.
- `add -A` that skips ignored files: `grep -rn '"-A"' measure/tools` -> seeded.py::snapshot changed; arm.py 999 and
  1011 (the prepared copy) have no -f: not judged, not this dispatch's file.
- permissive read of harness output: `grep -rn "doc_of(\|from_json(" measure/tools` -> probe changed;
  `seeded.py::denials` differs (advice only, moves no mark); `row_of` differs (reads arm.py's own row).
- family from an id: `grep family_of` -> served_model and same_model (`due`), both take the change. A versionless
  `bound` in sets.yaml now reads "model changed"; the six committed bounds are family names, equal by the first test.
- readers of resumed.txt: `resume_why` (scan, unchanged), `resume_chain` (new), `close` (writer).

## Other

friction: not measured: seeded.py's run is a paid exam, forbidden here.
carry: skipped by the dispatch.
Beyond `given`: `forge/hooks/_io.py`, `forge/hooks/hio.py`, parts of `measure/tools/arm.py`.
No process left running.
