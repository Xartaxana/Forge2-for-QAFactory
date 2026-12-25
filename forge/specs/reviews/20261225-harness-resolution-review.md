# Review t-11049JHC: harness resolution (L-653CWD), branch w/t-11047JHC at e8cb753b

verdict: blocker -- failure_class: capability -- 4 blocking findings (F1-F4), 2 non-blocking (F5, F6)

measure/tools/arm.py: blocker -- F1 (on POSIX the record is a bare name: PATH is read again at launch and the gone refusal never fires), F4
measure/free-path/road/stages.py, lens.py: fit_with_fixes -- F4 (the same refusal block and argv filter copied)
forge/tests/test_score.py: blocker -- F2 (on Linux with claude installed, the world fixture's prepare starts the machine's claude)
forge/tests/test_arm_prepare.py, forge/tests/test_free_road.py: fit_with_fixes -- F3 (squeezed under the volume rule)
measure/runs/20261223-local-1/README.md: fit_with_fixes -- F6 (the versions have no carrier)
tests: fit_with_fixes -- 3 probes killed, controls green; the cut compare rows ran green in my scratch run; F3
one road: blocker -- F1: an OS branch (`WINDOWS and shutil.which`) decides whether the recorded path is a path
factory node: n/a -- the diff touches measure/ tooling, nothing under factory/
duplication and consistency: F4; also F5 (unknown version vs the tool list's `unknown` marker)
code quality: F1 (the launch_exe docstring is wrong in the bare-name branch), F4 (unread results used as checks)
otherwise: harness[0] not found at prepare -> bare name kept, version "", launch resolves again (F1); version command fails -> "" -> compared as today (spec); old record -> resolved now (spec); install gone between stages of a road run -> arm.Refuse escapes Runner.run as a traceback (at base it was FileNotFoundError: not a regression, seam note)
variety: an unknown version is "" and passes compare as the spec says; nothing blocks and nothing gets a silent value except F1's bare name
class completeness: walked: every reader of harness_exe (launch_prepared, answer/segment, recount/run_row, stages Runner.run, AgentRunner.launch, stages.main, lens.main, compare_cli) and every harness launcher in measure/ and forge/tools (grep in the Trail). Sibling outside owns: measure/free-path/road/road.py::independent_check starts a bare `claude` (with ROAD_CHECK set) and ignores harness_exe. Same class, inside the road. Proposed node for the Lead to open (owner: Lead).
probe: 3 runs, 3 killed (Trail)
replacement texts: none

## Findings

F1 (blocks) measure/tools/arm.py::resolve_exe, ::launch_exe. `found = WINDOWS and shutil.which(name)` returns the bare name on POSIX. My scratch trace with WINDOWS=False shows the version is read with argv `['claude', '--version']`, harness_exe is recorded as `claude`, and launch_exe returns `claude` for a gone install. On a Linux or macOS run:
- launch and every answer run execvp, which reads PATH again. The edge says "never re-read from PATH".
- if claude is uninstalled after the launch, `answer` does not refuse. segment catches the OSError, writes raw-1.jsonl with code 127 and rewrites run.json. That breaks "refusal (exit 2) ... before any run file".
- the launch_exe docstring ("never looked up again") is wrong for that branch.
Fix: `found = shutil.which(name)` on every OS. On POSIX which follows the same lookup as execvp, so the started file does not change. Only the record becomes absolute. Rerun the three files after the change, especially the test that sets PATH to `/parent` in test_arm_prepare.py.

F2 (blocks) forge/tests/test_score.py::world. The stub is `bin/claude.cmd`, which only Windows' which finds. On Linux the world fixture's non-dry prepare (every world test outside armrun) runs `claude --version` through PATH. execvp skips `claude.cmd`, so the machine's claude starts. CI has no claude (`grep claude .github/workflows/ci.yml`: no hit), but a Linux cloud session with claude installed starts it. This is new at this branch: at base prepare started nothing. F1's fix does not cure it, because which also skips a file that is not executable. Fix: world also writes an executable POSIX `bin/claude` stub that prints `fake 1`. armrun already overwrites that same path. The builder's claim "started 0 times" holds only on Windows.

F3 (blocks: forge/TESTING.md item 5, "never squeezed in"; D-108CWD "a row cut whole ... never a squeezed one") forge/tests/test_arm_prepare.py::install and ::test_one_install_is_launched_and_recorded, forge/tests/test_free_road.py::test_a_road_launch_starts_the_recorded_harness, forge/tests/test_score.py::world. Tests and code both sit at exactly 74 added lines. The diff adds 6 tuple or conditional expressions used as statements, which pack 15 statements into 6 lines. The worst is `(later.mkdir(), shutil.copy(...)) if os.name == "nt" else install(...)`. By AST count the base has 25 such statements across all of forge/tests; this branch has 31. Written one statement per line, they come to about 9 more lines (about 12 with F2), so the tests exceed the count. Fix: unsqueeze and cut a whole row. Or the Lead writes the D-108CWD undo line ("accept the excess on a named card") in the accept note. The choice is the Lead's.

F4 (fix before merge) measure/free-path/road/stages.py::main and lens.py::main carry the same 5-line try/print/return-2 block. Both call `arm.recorded_argv(prep, prep["harness"])` only to trigger its raise and throw the result away. arm.py::launch_prepared does the same with `launch_exe(rec)`. The argv filter `[x for x in prep["harness"] if x != "--settings" and not str(x).endswith(".json")]` already existed three times at base; the diff now wraps all three copies in recorded_argv. Fix: one arm.py helper, for example `road_argv(prep)` (filter plus recorded exe), used at the three launch sites. The start check calls that helper or a named `check_harness(rec)` whose purpose is the raise.

F5 (does not block; a spec point for the Lead) arm.py::compare_cli. A row with a version compared against a row without one passes silently and prints `comparable`. Its neighbour tools_verdict prints `comparable; tool list unknown: <row>` in the same situation. The six LOCAL-1 rows have no version, so every new run compared against them is a silent pass. The spec says "compares as today", so the exit code is right. A `harness version unknown: <row>` suffix would match the neighbour. The decision is the Lead's.

F6 (does not block) measure/runs/20261223-local-1/README.md, the "Harness:" line. The numbers 2.1.322 and 2.1.357 name "their transcripts" and "the owner's own terminal" but no file or command. The run folder in the repository holds only README.md. Fix: name the transcript paths, or the command that read them.

## Seam and class notes

- The cut compare rows: I traced them with a scratch test (11 cases green: differ -> 1 naming the field; `--allow harness_exe_version` -> 0; one value empty or absent -> 0; equal -> 0; two `free` arms and `free` against `free+factory` with and without the allow; a fingerprint difference is reported first). The code is right today. The risk is real but bounded. This refusal is the only guard against a mixed-version comparison, which is the card's whole purpose (the README's 2.1.322 against 2.1.357), and no row reaches the `elif`. A later edit of the ARMS branch could drop it without any test turning red. No written row is weaker by line cost, so this is not a finding against the builder. Under D-108CWD, this scratch run is "where it ran green once".
- The cut road refusal rows: scratch test, lens and stages main with a gone non-ASCII harness_exe give 2 passed. Each exits 2, prints "recorded by prepare and gone" and leaves the folder unchanged. The launch_prepared check before HDIR has no row; the answer row covers launch_exe itself.
- The seeded exam path is unchanged. harness_version now calls version_line with the same expression. run_cmd, seeded.py, codex_arm.py and arms.yaml are not in the diff.
- Other `claude` launchers, none of them recorded-run launchers: measure/runs/20261222-memory-recall/run_arm.py, 20261223-memory-recall-hard/run_arm.py, 20261223-memory-rule/run.py (finished one-off measurements); 20261218-scope-probe/probe.py; measure/tools/codex_arm.py `version_of` and measure/seeded/arms.yaml (the exam, a non-goal).
- No PR exists and the branch is not pushed (`gh pr list --head w/t-11047JHC`: []). No CI run to read. The builder's "8 fail also at base" is unverified here.

## Spot-checks

- Volume 74/74 reproduces: numstat gives tests 34+35+5 and code 50+12+12; the README is not counted.
- The red-before of the defect reproduces as probe 1. A version read by bare name hits CreateProcess's `.exe` (the COMSPEC copy) and records "The system cannot find message text ..." instead of "1.0 première".
- Non-ASCII battery row present (`é →`, `1.0 première`).
- Scanner: `universality.py --root . --base origin/main` exit 0. It scans factory/ only, so the measure/ branch on WINDOWS is outside its forms.

## Trail

- Read: `git diff origin/main...e8cb753b` (whole), arm.py run_cmd/version_line, prepare, prepared_record..harness_argv, segment..compare_cli, main; stages.py `__main__`; road.py::independent_check; D-108CWD; TESTING.md item 5; L-653CWD; the dispatch header (main checkout).
- `git status --porcelain` in the tree: empty, before and after the probes.
- Control: `pytest forge/tests/test_free_road.py -q -p no:cacheprovider` -> `6 passed in 3.60s`; `pytest forge/tests/test_arm_prepare.py::test_one_install_is_launched_and_recorded` -> `2 passed in 7.33s`.
- Probe 1 `mutate_once.py --root C:/QAFactory/forge2-wt/t-11047JHC --target measure/tools/arm.py --old '"harness_exe_version": version_line([exe, "--version"], base)' --new '... version_line([card["harness"][0], "--version"], base)' --test ...::test_one_install_is_launched_and_recorded` -> control `2 passed`, mutant `2 failed` (AssertionError at :471), `outcome: killed`.
- Probe 2 `--old 'if os.path.isabs(exe) and not os.path.isfile(exe):' --new '... and False:'` (same test) -> `2 passed` / `assert (0 == 2)` x2, `outcome: killed`.
- Probe 3 `--old 'return [launch_exe(rec)] + argv[1:] if "harness_exe" in rec else argv' --new 'return argv' --test forge/tests/test_free_road.py::test_a_road_launch_starts_the_recorded_harness` -> `6 passed` / `3 failed, 3 passed` (the recorded=True rows), `outcome: killed`.
- Scratch (scratchpad/t-11049JHC-1): test_compare_scratch.py `11 passed in 0.83s`; test_road_gone_scratch.py `2 passed in 0.11s`; posix_trace.py `version argv: [['claude', '--version']] recorded harness_exe: claude` / `launch_exe on a gone install: claude`; tuples.py `origin/main 25`, `e8cb753b 31`.
- Sibling grep: `git grep -n -E '\["harness"\]|...' e8cb753b -- measure forge/tools factory` (positive control: the 5 diff sites hit), and `git grep -i '"claude"'` over measure and forge/tools (8 hits, named above).
