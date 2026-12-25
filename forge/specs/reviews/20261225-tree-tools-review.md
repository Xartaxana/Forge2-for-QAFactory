reviewed:dd906a64
# Review t-11035JHC: card C1, measure/tools/tree_tools.py (L-130)

verdict: blocker -- F1, F2, F3, F4 block the merge; F5 to F8 are fixed in the same round. failure_class: capability (the spec's part 4 and the P5 evidence held the answers; F2's spec silence had to go the safe way).

## Verdict lines

Part 4 rules:
- path rule, `..`: fit -- `../out/secret.txt` and `sub/../in.txt` behave as they should (measured, Trail E1).
- path rule, links and junctions: fit -- `away/secret.txt` and `sub/loop/out/secret.txt` through a junction loop are refused; Glob and Grep never enter them (E1). The row for a FILE link is missing (F4a).
- path rule, case and short names: fit -- the upper-cased inside path is read, and the 8.3 short name of an outside file is refused (E1).
- path rule, regular file or folder only: fit -- lines 45-46 check it; a folder given to Read gives an error text.
- path rule, devices, streams, other drive, UNC: fit -- `COM1.txt`, `sub/nul.x`, `in.txt::$DATA`, `Q:/`, `//host`, `/\localhost\c$` are refused. `\\?\<inside path>` is refused too, which errs on the safe side.
- path rule, absolute path inside accepted: fit -- Read with the absolute path, the junction alias, and Glob `<root>/*.txt` all work (E1).
- refused path gives `outside the project folder` and the run goes on: fit -- test row 1 and E1.
- Read: 2000 lines and 100,000 bytes, the cut said: fit -- a 1 MB line comes back as 100,050 bytes with `(cut: lines 1-1 of 5 shown, the last one in part)` (E1). No time cap and no crash isolation: F5.
- Glob: tree-relative, sorted, 1000 at most: fit_with_fixes -- the count cap is right, but 1000 long names give 161,025 bytes (F2), and no test row covers the cap (F4c).
- Grep: `re` line by line, default `files_with_matches` and 250 entries, `.git` skipped, run in a child with a 30 s cap: fit_with_fixes -- one content reply was 5,000,069 bytes (F2), and negative numbers give wrong output (F3).
- protocol (`initialize`, `tools/list`, `tools/call`, `ping`, framing as P5 found): blocker -- F1.
- `--log` events start, listed, call: fit -- read over a pipe (E2). An existing log makes the server exit 2. Exit 10 belongs to the adapter (part 7 row: "the call log exists already ... 10"). Seam: C2 checks the log itself before the start.
- R2/G3 resource methods: fit -- `resources/list` gives [] and `resources/read` gives -32002, and neither is logged as a call. Note: `initialize` declares `resources: {}`, which the P5 stub did not. Nothing breaks, but C0b live is the first run with this declaration.

Builder choices:
- `--root` required: fit.
- log sha = sha256 of the server file: fit. Part 4 leaves it unsaid, and the server file is the natural carrier. Seam: C2's proof compares it with the file it launched.
- a pattern with no `/` matches at any depth: fit -- measured on this harness's Glob: `harness*.py` with path `forge/tests` returns `forge/tests/fixtures/harness.py`.
- links and junctions to folders never walked: fit -- a junction loop to the root's parent finishes and lists nothing outside (E1).
- head_limit 0 means unlimited: fit -- Claude's Grep schema says "Pass 0 for unlimited". The output is bounded only once F2 lands.
- unknown argument gives an error result: fit (E1: Grep names it; Read and Glob give a TypeError text).
- absolute Glob inside the tree accepted: fit (E1).
- known open 1, server/discover answered -32601: blocker -- F1.
- known open 2, no byte cap on Grep and Glob: blocker -- F2.

tests: fit_with_fixes -- probe mutants 1 and 2 survived (F4a, F4b); the cap has no row (F4c); the file shape is F6. Expected values come from part 4 and C1 as the docstring says. The red-before (4 failed) agrees with rows 2, 3, 4 and the Grep `away` row under a prefix test (consistency check only, not re-run).
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `capped` (118-121) and Read's loop (63-76) are two cut rules for one output budget (F2's fix makes them one). `inside` repeats the shape of forge/tools/dispatch.py:121 `inside`, which uses abspath and commonpath. Reusing it would import a non-stdlib CLI into a server part 4 calls stdlib, so nothing is owed. `glob_match` versus forge/tools/refs.py:66 and size_ratchet.py:70: both are fnmatch-based, with no `**` or `{}`, which ripgrep semantics need, so nothing is owed. Grepped: `def inside|def resolve|fnmatch|glob_match|def glob` over measure/ and forge/tools/.
CODE QUALITY: fit_with_fixes -- every function is under 60 lines and 3 nesting levels (main has 3). F3 is a wrong-output branch. F5: the uncaught MemoryError.
one road: fit -- no harness or project name in the server (grep `codex|claude|gpt` gave 0; positive control `mcp` gave 1). The universality scan on the diff lists nothing in it.
factory node: n/a -- measure/tools, not factory/. No `project differs:` or `free agent:` answer is owed.
otherwise: fit_with_fixes -- unknown method gives -32601 and the loop goes on, but the one unknown method the harness really sends is F1. Unknown tool or argument gives an error result. An unknown path form is refused. An unknown output_mode gives an error (F7). A negative number is bent into wrong output (F3). A huge file is F5.
VARIETY: fit -- an unknown value gives an error reply and the session goes on, with no block and no silent default. An absent protocol answer ends as exit 17 (unmeasured), never as a score.
architecture: I3 is named in the mechanisms row. Its producer is this server; its reader is C2's per-run proofs, NOT BUILT, so the row's detector is honest. I7 is touched by the call log, which holds the examinee's inputs only, but it is not named (F8). I6: no harness name.
ratchets: no PR for w/t-11033JHC (`gh pr list --head w/t-11033JHC` returned `[]`), so no CI run to read. The builder's size/lint ratchet tails were not attached to this dispatch.
class completeness: the axis is a cap on one tool but not its siblings, walked over Read, Glob and Grep, for output bytes (F2: Glob and Grep miss it), wall time and crash isolation (F5: Read misses it), and count (Read 2000, Glob 1000, Grep 250, all present; Glob and Grep have no row, F4c). The input-number neighbours were walked: Read offset/limit, which clamp; Grep -A/-B/-C/head_limit, which do not (F3).

## Findings

F1 (blocks merge) tree_tools.py:224-235, test_tree_tools.py:101 -- `server/discover` gets -32601. P5.txt t1 and t2 record the harness's first message as `server/discover`. The probe stub's answer was `{}` (fake_provider.py `mcp`, `else: result = {}`), and the harness then sent initialize. That is the only measured road. Failure scenario: codex 0.179.0 opens a session, gets -32601 on its first message and drops `files`. The examinee then has no tools, the `listed` event is missing, and every run ends exit 17. The exam cannot run, and C0b live finds this only after the merge. Fix: add `"server/discover": {}` to `fixed` (line 226), and at test line 101 assert `replies[0]["result"] == {}`. Keeping -32601 needs a measurement first: an offline fake-provider run of 0.179.0 against tree_tools.py, recorded in answers.md. Measuring and choosing that is the Lead's decision.

F2 (blocks merge) tree_tools.py:118-121 (used at :136 and :178) -- Read stops at 100,000 bytes, but Glob and Grep have no byte limit. Measured in E1: Grep `x` in content mode over a file of five 1 MB lines gave 5,000,069 bytes in one reply, and Glob over 1500 names of 150 characters gave 161,025 bytes. With head_limit 0 there is no bound at all. Failure scenario: the examinee greps `.` in content mode in a tree with a minified bundle or a long JSONL line. Megabytes then go into the context, where the harness truncates them or the session overflows. The Claude arm's tools cut, so the two arms see different worlds. Fix: one helper, `clip(rows, max_rows)`, that both Read's loop and `capped` use. It stops when the UTF-8 byte sum including newlines passes MAX_BYTES, cuts a too-long first row the way Read does, and says `(cut: <n> of <m> shown, 100000 bytes at most)`. Test: one row covering Grep content over a 200,000-character line (reply at most 100,000 bytes plus the note, cut said) and Glob over 1001 names (1000 shown, cut said). That row also closes F4c.

F3 (blocks merge) tree_tools.py:162, :118-121 -- negative numbers give wrong output. In E1, `"-A": -5` over a file holding the match returned `no matches`, and `head_limit: -1` returned `(cut: -1 of 1 shown)` with the hit dropped. Fix: `max(int(..), 0)` for the context numbers, and for `head_limit < 0` raise `ValueError("head_limit must be 0 or more")`. Add two rows to the existing denied/parametrised table, or to F2's row.

F4 (blocks merge) test_tree_tools.py -- load-bearing I3 and C1 behaviour has no row that would catch its loss:
(a) Probe 1 survived: removing `inside(root, real)` from walk (:110) passes every test. Failure scenario: a tree holding a file symlink to an outside file (git creates symlinks on POSIX checkouts). Grep or Glob with that check gone would list and read the outside file. Fix: in `tree`, try `os.symlink(out / "secret.txt", root / "leak.txt")` and skip the row on OSError (WinError 1314 here; the CI tests job is ubuntu-latest, so it runs there). Assert Read `leak.txt` is OUTSIDE and that Grep `needle` and Glob `**` do not name `leak.txt`.
(b) Probe 2 survived: `os.path.realpath(args.root)` changed to `abspath` (:252) passes. This is the C1 edge "the root is itself a link". Failure scenario: a tree reached through a junction would get every relative call refused. The examinee works blind, the proofs still pass, and a score is recorded. Fix: in test_server_over_a_pipe, start the server with `--root` a junction alias of `tree` (`link(tree, alias)`) and keep `events[0]["root"] == tree`. E2 shows the current code passes this.
(c) No row covers the Glob 1000 or Grep 250 cut (probe 3 was invalid, so this is from reading the file). F2's row closes it.

F5 (fix in this round) tree_tools.py:198-199, :52-53, :192, :271 -- Read runs in-process, with no time cap and no crash isolation, and reads the whole file. Measured: a 400 MB file read with `limit: 1` took 1.9 s and held the whole file in memory. Failure scenario: a multi-GB file in the tree raises a MemoryError that neither `run_tool` nor `main` catches. The server dies, and the call is not logged. The run ends as exit 17 by count mismatch, which is safe but makes the run unmeasured. Fix: send all three tools through the child (drop the branch at :198 and rename SEARCH_CAP to TOOL_CAP), so one cap and one isolation hold for the siblings. The cost is one python start per Read (not measured). Alternatively, stream the lines and stop at the cap.

F6 (fix in this round) test_tree_tools.py:28-37, :48-60, :118-123 -- the file has two parametrised tables, and the world is built per test (16 times). Fix: fold the 2000/2001 rows into one test, and make `tree` module-scoped (tmp_path_factory). Each test then writes its own file names, and the Glob assertion at :75 narrows to `in.*`.

F7 (fix in this round) tree_tools.py:21, :210-214 -- `output_mode` is a bare string with no `enum`. Claude's Grep schema carries `enum: [content, files_with_matches, count]`, as seen in this session's own tool schema. Failure scenario: GPT sends `output_mode: "files"`, gets an error and spends a call, a cost the Claude arm does not pay. Fix: add the enum to the schema for output_mode.

F8 (fix in this round) forge/mechanisms.json, new row -- I7 is touched (the log stores tool inputs) but not named. Fix: add "I7: the log holds the examinee's tool inputs only" to `protects`.

## Seam and class notes
- mechanisms.json: one comma added and a row appended at the end; nothing reordered.
- C2 must keep: exit 10 on an existing log before launch; the sha comparison; the three resource tools never counted (the server logs none).

## Spot-checks
- "16 passed": reproduced (Trail).
- "238 nonblank lines": `grep -c .` gives 238.
- "a pattern with no / at any depth": checked with this harness's Glob, with a positive control (a depth-1 hit).
- The harness's first message: P5.txt t1 `server got: server/discover, initialize, ...`.

## Probe
- probe 1: walk `if inside(root, real) and os.path.isfile(real):` changed to `if os.path.isfile(real):`, test `test_inside_is_read_and_linked_outside_is_never_searched`. Control passed 1/1, mutant passed 1/1. outcome: survived (not equivalent: a file symlink leaks; F4a).
- probe 2: main `root = os.path.realpath(args.root)` changed to `os.path.abspath(args.root)`, test `test_server_over_a_pipe`. Control passed, mutant passed. outcome: survived (F4b).
- probe 3: `capped` `if limit and len(entries) > limit:` changed to `if False:`, with `--test` given as the file. outcome: invalid (the runner wants path::name). The budget of 3 is used up.
- `git status --porcelain` was empty before probe 1 and after probe 3.

## Trail
- Read: tree_tools.py 1-281; test_tree_tools.py 1-124; the diff of mechanisms.json; spec parts 0, 4, 7 (exit 10 row), 11 C1/C2, 12 G3; answers.md P5; P5.txt; fake_provider.py `mcp`; lead-rulings.md R2-R5; mutate_once.py args; ci-jobs.json `tests`; ci.yml runs-on.
- `python -B -m pytest forge/tests/test_tree_tools.py -q -p no:cacheprovider` gave `16 passed in 2.98s` (control).
- E1 (scratchpad/t-11035JHC-1/emp.py, calls `answer` in-process): all refusals listed above were `outside the project folder`; `-A -5` gave `(False, 'no matches')`; `head_limit -1` gave `(False, '(cut: -1 of 1 shown)')`; `Grep content bytes 5000069 s 1.3`; `Glob bytes 161025 lines 1001 (cut: 1000 of 1501 shown)`; `Read bytes 100050 (cut: lines 1-1 of 5 shown, the last one in part)`.
- E2 (emp2.py): `Read 400MB limit 1: s 1.9 (cut: lines 1-1 of 4000000 shown)`. With a junction root over the pipe: exit 0, `server/discover` gave `{"code": -32601, ...}`, Read gave `1\tneedle`, and the log root was the real path.
- `os.symlink` of a file here: `WinError 1314` (no right).
- universality.py --base w/t-11027JHC: no line names the diff's files.
