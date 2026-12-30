# Re-review t-11051JHC: harness resolution fix round (L-653CWD), `git diff d193aa3b 6a8cca17`, tree 5e34f11d

verdict: fit_with_fixes -- 0 blocking, 1 fix before merge (N1)

F1 measure/tools/arm.py::resolve_exe: fit -- fixed as prescribed
F2 forge/tests/test_score.py::world: fit -- fixed as prescribed
F3 forge/tests/test_arm_prepare.py, test_free_road.py, test_score.py: fit -- unsqueezed; one row cut whole
F4 arm.py::road_argv, ::check_harness, stages.py, lens.py: fit_with_fixes -- N1
F5 arm.py::compare_cli: fit -- suffix added; no row reaches it (risk below)
F6 measure/runs/20261223-local-1/README.md: fit -- carrier named and reproduced
tests: fit -- probes 1 and 3 killed, probe 2 invalid; volume 82 test vs 85 code
one road: fit -- resolve_exe no longer reads WINDOWS
factory node: n/a -- nothing under factory/
duplication and consistency: fit -- the argv filter now has 1 copy (3 at d193aa3b); one start-check helper
code quality: fit_with_fixes -- N1
otherwise: harness[0] not found at prepare -> bare name, version "", looked up at each start (the docstring says so); recorded path gone -> Refuse before any run file; old record -> resolved now; one side unversioned -> 0 plus the suffix; both unversioned -> 0, no suffix (seam note)
variety: an unknown version passes compare with a note; nothing blocks and nothing gets a silent value
class completeness: walked: callers of road_argv, check_harness, launch_exe and resolve_exe; every copy of the `--settings` filter; the road.py sibling
sibling ruling: the drop leaves no row that misreads; it leaves an unrecorded variable (Seam notes)
probe: 3 runs (1 killed, 2 invalid, 3 killed)
replacement texts: N1 re-read; not re-read: none

## Findings

N1 (fix before merge, does not block) arm.py::road_argv docstring names its callers as "(stages.py run and lead, lens.py, road.py's check)". road.py imports nothing from arm. road.py::independent_check starts a bare `claude`, the sibling the Lead dropped. Scenario: someone auditing the check reads this docstring and concludes the checker starts the recorded install, the opposite of what it does. Fix: delete ", road.py's check". The sentence becomes "argv of a road launcher (stages.py run and lead, lens.py): the card's harness on the file prepare recorded, ...". I re-read it in place; it names exactly the 3 callers grep finds.

## Per item

F1. `found = shutil.which(name)`. With WINDOWS False:
- The record is the absolute first PATH hit, and the version is read from that file.
- launch_exe returns the record, and harness_argv starts it.
- check_harness runs before write_reset and makedirs in launch_prepared, and inside segment's harness_argv in answer.
- `Refuse(Exception)` passes `except OSError`, so it leaves before the raw file is opened, and main returns 2.

My scratch test passed. It checks: an absolute record; a launch, then a gone-install answer returns 2; a second arm's launch returns 2; both folders are sha256-identical before and after; no harness/ is created. This is traced for POSIX, not run there: the path has no OS branch left. The test's `WINDOWS False` is what makes a returned gate fail on any host (probe 1). The launch_exe docstring is now true.

F2. The `bin/claude` stub is written with `#!/bin/sh`, "\n" line ends and 755, so POSIX which finds it. On Windows I measured `shutil.which('claude')` with both stubs in one folder: it gives `bin\claude.CMD` (Python 3.12.10), so Windows behaviour is unchanged.

F3. I counted (AST) tuple, IfExp and BoolOp statements in forge/tests:

| commit | count |
|---|---|
| base 21ce3c4a | 34 |
| e8cb753b | 40 |
| 6a8cca17 | 34 |

No line holds two statements. Volume by merge-base numstat: tests 41+32+9 = 82, code 61+12+12 = 85. The `lead` site (AgentRunner.launch) was cut whole. The commit names the cut, and the row ran green at e8cb753b (`6 passed`, first review). Risk: a revert of AgentRunner.launch to the bare list turns nothing red.

F4. road_argv holds the one filter and is used by Runner.run, AgentRunner.launch and lens. check_harness is called by launch_prepared, stages.main, lens.main and launch_exe. No result is discarded. `"harness_exe" in rec` differs from `rec.get(...) is None` only for a None value, and launch_fields never writes None.

F5. My scratch compare runs:
- One side versioned: the suffix names the unversioned row, in either order.
- `""` counts as unknown.
- Both unversioned, or both equal: no suffix.
- All runs exit 0.

No test reaches the suffix. A grep for "version unknown" in forge/tests hits only test_score.py:320 (the seeded status). The positive control "tool list unknown" hits :1073-1075. Risk: if an edit drops or garbles the suffix, nothing turns red. Only the text is lost, because the elif above fixes the exit code. But that text alone tells a reader that a new row against a LOCAL-1 row compares an unknown version, which is the card's point. One row fits in the 3 spare lines only with a version cell in test_compare_reads_the_tool_lists. The commit does not list the row as not written, and I did not see the builder's report.

F6. The carrier is `claude_code_version` in `C:/QAFactory/mybooks-runs/story-*/*/harness/raw-*.jsonl`. Reproduced: 21 files, all `2.1.322`. The 2.1.357 rests on `claude --version` and L-653CWD; I did not rerun it (no live run).

The fix diff adds no logic beyond F1-F5. Its only other changes are test comments and `errors="replace"` on a raw read.

## Seam and class notes

- The sibling. The check row has cost, turns and verdicts but no version. count.py:69 copies the cost, and nothing compares check_rows (grep). On Windows the Stop hook's bare `claude`, started with no shell, finds only an `.exe`. That is L-653CWD's own measured split: 2.1.357 against the arm's 2.1.322. So the checker can run another install than the arm, nothing records which, and two check-arm runs that `compare` calls comparable may differ in their checker. The cheapest standard-library carrier is for the check row to record `claude --version`. The ruling and any node are the Lead's.
- Both rows unversioned print no suffix, while tools_verdict names both sides. "Compares as today" covers that case, and changing it would rewrite 5 expected strings. This is not a finding.

## Spot-checks

- `git diff --stat 6a8cca17 5e34f11d -- forge/tests measure`: empty.
- Witness: `9 passed, 89 deselected`. `-k compare` selects no compare row in these files (collect-only: 4 road, 3 prompt, 2 install).

## Trail

- Read: the first review; the diff; arm.py launch_fields, resolve_exe..road_argv, harness_argv, segment, launch_prepared, answer, compare_cli; road.py independent_check; count.py; test_score world, armrun and the tool-list table; D-108CWD (forge/owner-words.yaml); the commit message.
- `git grep` of the helper names at 6a8cca17: the callers above. `git grep 'x != "--settings"'`: 1 hit now, 3 at d193aa3b.
- `git status --porcelain`: empty before, between and after the probes.
- Probe 1: `mutate_once.py --root C:/QAFactory/forge2-wt/t-11047JHC --target measure/tools/arm.py --old '    found = shutil.which(name)' --new '    found = WINDOWS and shutil.which(name)' --test forge/tests/test_arm_prepare.py::test_one_install_is_launched_and_recorded`. Result: `2 failed` (the record is `"fakeharness"`, version "The system cannot find message text ..."), `outcome: killed`.
- Probe 2: `--old '        if code == 0 and len(unknown) == 1:' --new '        if False:' --test forge/tests/test_arm_prepare.py::test_compare_refuses_two_harness_versions`. Result: `ERROR: not found`, `outcome: invalid` (no such test).
- Probe 3: `--old '    if exe is not None and os.path.isabs(exe) and not os.path.isfile(exe):' --new '    if False:'`, same test as probe 1. Result: `assert (0 == 2)` twice, `outcome: killed`.
- Scratch (scratchpad/t-11051JHC-1):
  - test_gone_scratch.py: `1 passed in 5.47s`
  - squeeze.py: `34 / 40 / 34`
  - which: `bin\claude.CMD`
  - f5/: five compare runs, all `exit 0`
  - `ls .../raw-*.jsonl | wc -l`: 21; grep: `21 "claude_code_version":"2.1.322"`
