verdict: fit_with_fixes

# Critic t-9282: N3 fix round 2, EXAMS.md 10.3, Part A step 8 and section 7 (`git diff 93ce5eb..19f77ff` on w/t-9273, commits ae15e9f and 19f77ff)

This round answers verdict t-9273-gateway-n3-r2.md (critic t-9279) and the Lead's rulings in the dispatch. The diff touches only measure/seeded/EXAMS.md (stat: 1 file, +7 -7).

Verdict lines:
- N1 ((e) passes on zero files): fit -- the one-liner exits 3 when there is no argument or when any argument matches no file. It prints `<file count> <key count>`, and the pass line requires exit 0, key count 0 and file count >= 3 + bare runs. Measured byte-exact (cases 2, 2b, 2c: exit 3; case 3: `5 1`).
- N2 (Part A step 8 relative): fit -- the step takes `<task worktree>` as argv[1]. Measured from the scratch cwd and from C:/QAFactory/forge2-repo: both print `47 15 62`, exit 0.
- N3 (`<report>` relative): fit -- L1 step 1 now defines it as `<task worktree>/measure/runs/forge-roles/all-<yyyymmdd>`.
- N4 (case-sensitive lookup): fit -- the name is checked with `.upper()` against the listed names and read with QueryValueEx. Measured: the lower-case `temp` finds `TEMP` (case 4: `5 1`, exit 0).
- N5 (restart and (e) hook): fit -- (i) L3 reruns (e) after `stop` over gateway.jsonl, `gateway*.out`, `gateway*.err` and one raw.txt pattern per arm each folder launched; result.md records both counts and the minimum. (ii) The restart files are `gateway-<n>.*`, with n = 2, 3, and so on. (iii) A restart happens only when `ready` says not ready, in the L2 paragraph and for the driver alike.
- Lead's rulings: all eight are met. The key paragraph names the L2 restart call. The section 7 outage Grep is now preceded by a Glob count compared with runs.jsonl rows ("zero files is a wrong `<copies_root>` or `<stamp>`").
- New defects: N6 and N7, neither blocks. Under the no-leftovers rule both are fixed in this round.
- Key printed or leaked: fit -- no line prints the value. The one-liner prints two integers or nothing. A traceback on an unreadable argument ends with the OSError path only (probe_tb).
- Reads nothing and passes: fit for (e) and L3 (exit 3, file-count floor). Section 7: the Glob count guards the Grep. The Grep with the path as written fails loudly, not silently (N7).
- Wrong from another shell location: fit -- Part A step 8 measured from two outside cwds. Every path in (e), L3 and the restart is under `<task worktree>` or `<report>`, now both absolute.
- Minimum file count computable: L1 yes (3 + `--repeat`). L3 yes from what the text names: gateway starts = 1 + the highest `<n>`, and the launched runs come from Part B step 4's one-liner. But that sum can be larger than the files that can exist (N6).
- Tests: n/a -- docs-only diff. probe: none -- docs-only gate with no code behaviour; the dispatch's empirics ran instead (Trail).
- one road: fit -- one document, with paths and checks only, and no branch per model or project.
- factory node: n/a -- measure/, not factory/.
- DUPLICATION AND CONSISTENCY: L3 reuses (e)'s one-liner "unchanged" rather than adding a second form, which is good. The restart call stays a full copy of L1's call by the Lead's earlier ruling. The only difference is the `gateway-<n>` redirects. none found otherwise: grepped `glob|Glob|Grep|\*/out|\*-bare` over EXAMS.md (5 hits: lines of sections 6/7, L1 (b), (e) and L3, all read).
- CODE QUALITY: n/a -- no code. The one-liner is 631 characters and stays one expression; its branches are walked in the probe cases.
- VARIETY: fit_with_fixes -- an unknown no longer passes (exit 3, file floor). In L3, a known state (a launched run with no harness session) stops the stage without a leak (N6).
- Architecture: no AR-n code touched.
- Hygiene: LF kept (base 0 CRLF / 257 LF, new 0 / 257). Cyrillic: 0 in EXAMS.md and in both commit messages (control 1).
- class completeness: I walked the surface "(e) inputs" over a missing name, the name's case, no argument, a missing literal, a pattern matching nothing, real files, a judge folder (excluded), the L3 argument shape, an arm pattern no folder launched, a launched run with out/ but no raw.txt, and an unreadable argument (a directory). I walked the surface "path resolved against the calling shell" over Part A step 8, `<report>`, the restart redirects and the L3 globs. I walked the surface "key carrier" over the key paragraph, the restart, the one-liner's stdout and its traceback. I walked the sibling "EXAMS one-liners that glob" over (e), L3 and the section 7 Grep/Glob; the step 4 and step 9 one-liners do not glob.

## Findings

N6 (10.3 L3 pass line; blocks: no). The L3 minimum is "1 (gateway.jsonl) + 2 per gateway start + the non-judge runs those folders launched (Part B step 4's by-hand count)". Step 4's count is run_exam.py `launched()`: every runs.jsonl row whose `run` starts with the stamp and whose arm is not judge (measure/runs/forge-roles/all-20261202/run_exam.py, `launched`). A launched run can have a row and no raw.txt:
- seeded.py `call_arm` makes `out/`, writes launch.json, and returns `unmeasured(spec, "arm.py refused (...)")` when arm.py refuses before a session;
- arm.py writes raw.txt only in `session()` (arm.py `session`, `write(out_dir, "raw.txt", out)`);
- `collect_row` names the state "no harness session";
- `run_once` keeps the failed row and launches one more.

Section 7 itself now says so: "fewer files than rows: name each run without raw.txt (a row of a run with no harness session)".

Input (probe case 6): one start (jsonl 1 + out 2 + err 2), launched bare-1, bare-2 and new-4 with raw.txt, plus a bare-5 with out/ and no raw.txt. Output: `8 1`, exit 0. The text's minimum is 1 + 4 + 4 = 9, so "a smaller count read fewer files than named, which is no pass" stops L3 although every file that exists was read. It fails closed, and it is rare: 0 of 3631 non-judge rows in the merged base are non-measured (Trail). It is still the same arithmetic the Lead must apply, and it contradicts section 7. Two more cases end the same way: a folder whose only launch of an arm had no session gets exit 3 from that arm's pattern, and so does a rerun of step 4 that launched only such runs.

Fix: in L3, "+ the non-judge runs those folders launched, less the runs named without raw.txt under section 7 (An outage is not a miss)", and give an arm whose every launch has no raw.txt no pattern. The same clause goes in L1 (e) only if wanted: there, (a) already fails a non-measured canary run.

N7 (section 7, An outage is not a miss; blocks: no). "Grep pattern `"permission_denials":\[\{` over `<copies_root>/.../*/out/raw.txt` ...; first Glob the same pattern". The nearest "pattern" is the Grep regex, so "the same pattern" names the wrong string. And the Grep as written, with the wildcard in its path, is refused by the Grep tool. Measured on a probe tree: `Path does not exist: .../20261203T000000000000/*/out/raw.txt`. With path `<copies_root>/forge-roles/<set>/<stamp>` and glob `*/out/raw.txt`, it found the planted file (1 file). The Glob of `*/out/raw.txt` under that path listed 4 files. This is loud, not silent, so nothing passes on reading nothing. But the text sends the Lead through one refused call and leaves the Glob's argument ambiguous. Fix: "first Glob `*/out/raw.txt` under `<copies_root>/forge-roles/<set>/<stamp>`, ...; then Grep the pattern with that folder as path and `*/out/raw.txt` as glob".

## Seam and class notes

- Nothing is reordered. Part A step 8 now has step 9's form (argv[1] = `<task worktree>`). The L2 restart paragraph keeps its call and adds only the `<n>` redirects and the "only when not ready" clause.
- The arm globs in L3 rely on no task id holding `-bare-`, `-new-` or `-old-`. Measured: `seeded.task_ids('.','all')` gives 62 ids, none with a hyphen.

## Spot-checks

- The one-liner's lookup: `winreg.QueryValueEx(h, n)[0] if n.upper() in {EnumValue names upper} else ''`. A missing name gives `''`, and then exit 2 (case 1). QueryValueEx returns REG_EXPAND_SZ unexpanded (the TEMP control reads 32 characters, the `%USERPROFILE%` form). A key set by `SetEnvironmentVariable` is REG_SZ, so this does not matter for the key (estimate, not verified, for a hand-made REG_EXPAND_SZ key holding `%`).
- `fs` is a set, so a file matched by two arguments counts once, as the text says ("each file once").
- run ids: seeded.py `new_id` gives `<stamp>-<task with . for />-<who>-<seq>`, so `*-bare-*`, `*-new-*` and `*-old-*` select the arm, and the judge folders (`judge`) are left out. Case 3 shows the judge raw.txt holding the control value is not counted (key count 1, from bare-1 only).
- Part B step 4's one-liner is the counting carrier the L3 minimum names. It exists and is absolute (`<task worktree>/measure/runs/forge-roles/<set>-<yyyymmdd>` and `.../<set>/<folder>`).

## Trail

Read: the dispatch; verdict t-9273-gateway-n3-r2.md whole; the word diff 93ce5eb..19f77ff; EXAMS.md Part B steps 1-12 (Read); run_exam.py `launched`; seeded.py `new_id`, `unmeasured`, `row_of`, `call_arm`, `attempt`, `run_once`; arm.py `write`, `session`, the `collect_row` head; the builder's probe_e.py (read whole before reuse: it swaps only the quoted name, strips SAVANT_API_KEY from the child env, runs through PowerShell stdin, and builds its tree in its own folder).

Commands (verbatim output). Probes live in scratchpad/t-9282-1. probe_e.py is the builder's file with cases 6 and 7 appended. The real name was never queried.
- `git status --porcelain` in the worktree before probing: empty (exit 0).
- `python -B probe_e.py <wt>/measure/seeded/EXAMS.md`:
  `one-liner found: True | real name occurrences: 1 | len 631`
  `control: T9273_NO_SUCH_VAR listed (any case): False`
  `control: TEMP listed exact case: True | value length 32`
  `1 missing name T9273_NO_SUCH_VAR, real paths: exit 2 | stdout '' | stderr last ''`
  `2 name TEMP, stamp matching nothing: exit 3 | stdout '' | stderr last ''`
  `2b name TEMP, literal gateway-9.out missing: exit 3 | stdout '' | stderr last ''`
  `2c name TEMP, no argument: exit 3 | stdout '' | stderr last ''`
  `3 name TEMP, real files (one bare raw.txt holds the value, the judge one too): exit 0 | stdout '5 1\n' | stderr last ''`
  `4 name 'temp' lower case, real files: exit 0 | stdout '5 1\n' | stderr last ''`
  `5 name TEMP, L3 shape: jsonl 1 + out 2 + err 2 + bare 2 + new 1 (judge left out), expect 8: exit 0 | stdout '8 1\n' | stderr last ''`
  `5b name TEMP, L3 shape with an -old- pattern no folder launched: expect exit 3: exit 3 | stdout '' | stderr last ''`
  `6 name TEMP, L3 shape, plus a launched bare-5 with out/ and no raw.txt: rows 4 non-judge, files expect 8 (min by text 9): exit 0 | stdout '8 1\n' | stderr last ''`
  `7 name TEMP, the canary (e) args ... (same as 3 after bare-5 exists): exit 0 | stdout '5 1\n' | stderr last ''`
- `python -B probe_a8.py` (Part A step 8 extracted byte-exact, through PowerShell): `step 8 cwd .../scratchpad/t-9282-1: exit 0 | stdout '47 15 62\n'`; `step 8 cwd C:/QAFactory/forge2-repo: exit 0 | stdout '47 15 62\n'`.
- `python -B probe_tb.py` ((e) with TEMP over gateway.jsonl and a directory): `tb: exit 1 | stdout '' | stderr last "...scratchpad/t-9282-1/copies'" | TEMP value in stdout+stderr: False | python 3.12.10`.
- Grep tool, path `.../20261203T000000000000/*/out/raw.txt`: `Path does not exist`. Path `.../20261203T000000000000` with glob `*/out/raw.txt`: `Found 1 file` (the planted new-4). Glob `*/out/raw.txt` there: 4 files.
- Status census over `measure/runs/forge-roles/*/*/runs.jsonl` (27 files): `3631 (False, 'measured')`, `1994 (True, 'measured')`. These are the non-judge and judge rows; there are no other statuses.
- Task ids: `62 []` (no id with a hyphen).
