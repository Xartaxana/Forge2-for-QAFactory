verdict: blocks

# Critic t-9279: N3 fix round 1, EXAMS.md 10.3 and Part B (`git diff 7cd21b8..3346e49` on w/t-9273, commits 8707127 and 3346e49)

This round answers verdict t-9273-gateway-n3.md (critic t-9276) under the Lead's rulings in the dispatch. The diff touches only measure/seeded/EXAMS.md (stat: 1 file, +19 -17; no other path).

Verdict lines:
- F1 (relative paths): fit_with_fixes -- 10.3 L1.1, L1.2, L2, L3 and Part B steps 3, 4, 5, 6, 9, section 6 Command, section 7 adjusted tables and Part A step 6 now all name `<task worktree>/...`. The path-form sentence heads Part B. Measured: the restart's serve, ready and stop parse from a cwd outside the worktree. Two leftovers remain (N2, N3).
- F2 ((e) exit code, registry, glob): fit_with_fixes -- exit 2 with nothing printed on a missing variable (measured); the text names the registry read; Python expands the glob. But the glob brings a new blocker (N1), and the lookup is case-sensitive (N4).
- F3 (raw.txt glob, `<stamp>`): fit -- `*-bare-*` leaves out the judge folders (measured, case 2), and `<stamp>` is named; true to seeded.py (spot-checks).
- F4 (idle cap): fit_with_fixes -- `ready` runs before L2 and before steps 3, 5 and a rerun of 4, and the restart is written out in full and parses (measured). The restart's output names and its (e) hook have gaps (N5).
- F5 (key left in the session): fit -- `; Remove-Item Env:SAVANT_API_KEY` ends both calls (L1.1 and the restart).
- F6 ((d) cached tokens): fit -- inputTokens + cacheReadInputTokens against `usage.prompt`, and outputTokens against `usage.completion`, match chat_gateway.py `usage_of`.
- New defects: N1 blocks; N2-N5 do not block. Under the no-leftovers rule they are fixed in this round.
- Key printed or leaked: fit -- no line prints the value (spot-checks).
- Tests: n/a -- docs-only diff. probe: none -- docs-only gate with no code behaviour; the dispatch's empirics ran instead (Trail).
- one road: fit -- the change is paths and checks inside one document, with no branch per model or project.
- factory node: n/a -- measure/, not factory/.
- DUPLICATION AND CONSISTENCY: the restart call duplicates L1.1's call; that is the Lead's ruling ("written out in full"). Measured: the two ArgumentLists are equal and only the redirects differ (`gateway-2.*`). Otherwise none found. Grepped `python -B` without `<task worktree>`: the one hit left is Part A step 8 (N2). Control: 12 hits of `python -B <task worktree>`.
- CODE QUALITY: n/a -- no code; the one-liner is judged under N1 and N4.
- VARIETY: blocks -- in (e), a path that is missing or matches nothing silently counts as 0, and the stage passes on an unknown (N1).
- Architecture: no AR-n code touched.
- Hygiene: LF kept (base 0 CRLF / 255 LF, new 0 / 257). Cyrillic: 0 in EXAMS.md and in the two commit messages (control 1).
- class completeness: I walked the surface "path resolved against the calling shell" over every `python -B` command in EXAMS.md, the Start-Process redirects, `<report>` and `<copies_root>`. I walked the surface "(e) inputs" over a missing variable, the name's case, a value under 16 characters, a missing literal path, a glob that matches nothing, a judge folder and a canary rerun. I walked the surface "key carrier" over the assignment, Remove-Item, Start-Process, refusals, ready, stop, the one-liner's stdout and traceback, and the restart.

failure_class of the blocker: capability. The Lead ruled "exit 2 on a missing variable" and a Python glob. Dropping missing files silently was the builder's own choice.

## Findings

N1 (10.3 L1 step 3 (e); blocks: yes). The new form runs `for a in sys.argv[1:] for p in glob.glob(a)`. `glob.glob` returns `[]` for a literal path that does not exist and for a pattern with no match, and the sum is then over nothing. Input (case 3, byte-exact one-liner, name swapped to TEMP, which exists): every argument missing or matching nothing. Output: `exit 0 | stdout '0\n'`, i.e. "count 0", the pass of (e), with zero files read. The same happens for a mis-copied `<stamp>` or `<copies_root>`, for a gateway.err that was never created, and for a canary rerun whose bare runs are reused from an earlier stamp (estimate, not verified: `prior_rows` reuse under an equal fingerprint). So the text's "another traceback: a bad path" is false: a bad path gives no traceback (the old form's `open()` raised FileNotFoundError). This is the key-leak gate, and an unknown becomes a pass. Fix: refuse an argument that matches nothing and print the file count, e.g. `...; ps = [glob.glob(a) for a in sys.argv[1:]]; sys.exit(2) if len(k) < 16 else sys.exit(3) if not all(ps) else print(sum(open(p, encoding='utf-8', errors='replace').read().count(k) for g in ps for p in g), sum(map(len, ps)))`. Measured with N4's lookup and the name swapped to TEMP: the real paths print `1 2` with exit 0, and a stamp that matches nothing exits 3. The text then states: exit 3 means a path matched no file; pass only when the file count is 3 + the number of bare runs (`--repeat 2`: 2) and the key count is 0.

N2 (Part A step 8, used by Part B step 1 "Check the set loads (Part A step 8)"; blocks: no). `python -B -c "import sys; sys.path.insert(0,'measure/tools'); ... seeded.task_ids('.','main') ..."` is still relative ("from the tree root"). Part B now claims "every command names its program ... under `<task worktree>/`", but its step 1 runs this command. Run from a fresh shell in C:/QAFactory/forge2-repo, it loads the main checkout's sets.yaml and seeded.py, so it checks the wrong tree with no error. From any other cwd it fails with `ModuleNotFoundError: No module named 'seeded'` (measured from the scratch cwd). The builder widened F1 to Part A step 6 and left step 8 behind, though it is the same class. Fix: step 9's form, `sys.path.insert(0, sys.argv[1] + '/measure/tools'); r = sys.argv[1]` ... `<task worktree>`.

N3 (10.3 L1 step 1; blocks: no). "`<report>` is `measure/runs/forge-roles/all-<yyyymmdd>/` (..., absolute path below)" defines a relative value. The next sentence says `<report>` is absolute. A reader who substitutes the definition gets relative `-RedirectStandardOutput` and `--log` paths. Start-Process resolves the redirects against PowerShell's location, not `-WorkingDirectory`, which is the F1 class again. Fix: define `<report>` as `<task worktree>/measure/runs/forge-roles/all-<yyyymmdd>/`.

N4 (10.3 L1 step 3 (e); blocks: no). `dict(winreg.EnumValue(...)).get('SAVANT_API_KEY', '')` is case-sensitive. Registry value names and `[Environment]::GetEnvironmentVariable` are not. Measured: the swapped name `temp`, while the value is stored as `TEMP`, gives `exit 2 | stdout ''` (case 4), although a case-insensitive QueryValueEx finds it. If the user variable was created with other casing, (e) reports "missing" while the gateway runs with the key. The result fails closed but misleads. Fix: `{n.upper(): v for n, v, _ in (winreg.EnumValue(h, i) for i in ...)}.get('SAVANT_API_KEY', '')`.

N5 (10.3 L2 restart and (e); blocks: no). (i) "(add `gateway-2.out` and `gateway-2.err` after an L2 restart)" sits in (e), an L1 step, and no later step reruns (e). The gateway.jsonl appended during L2 and the restart's files are never counted. Fix: L3 reruns (e) over every gateway file before `stop`, and result.md records its count. (ii) A second restart in a multi-hour L2 reuses `gateway-2.*`. That Start-Process truncates is `estimate, not verified` in the text, so the first restart's err can be lost. Fix: `gateway-<n>.out` and `gateway-<n>.err`, n counting restarts. (iii) "restart before launching it" (the driver) reads as an unconditional restart. A restart while the gateway lives ends in `port 8787 in use` in the err file. Fix: "if `ready` says not ready, restart before launching it".

## Seam and class notes

- Nothing is reordered. The section 6 Command line, the section 7 adjusted tables and the step 9 one-liner changed form only. The step 9 one-liner ran from the scratch cwd with `canary <task worktree>` and printed `2 1`.
- Section 7's outage Grep `<stamp>/*/out/raw.txt` still includes judge folders. That is harmless there (every hit is read by hand) and outside F3's scope.

## Spot-checks

- `<stamp>` source (seeded.py `run`): `put_file(ex.out, FINISHED, ex.stamp.encode("utf-8") + b"\n")` writes one line. `print("written: %s" % os.path.relpath(ex.out, a.root)...)` prints `measure/runs/forge-roles/canary/<yyyymmdd>[-n]` (`claim_dir` with `ex.stamp[:8]`). `Exam.copies = <copies_root>/forge-roles/<name>/<stamp>`, with `name` = the set (canary). Arm run id `new_id(ex, task, row["id"])` = `<stamp>-builder.T1-bare-<n>`; judge `new_id(..., "judge")` = `<stamp>-<task>-judge-<n>`; raw.txt sits under `<copies>/<rid>/out` (`attempt`). The claim holds.
- argparse: serve `--port --upstream --key-env --log [--session-header] [--timeout 540] [--idle-exit 3600]`, ready `--port [--wait 30]`, stop `--port`. Both Start-Process ArgumentLists, run with `--key-env` swapped, passed parsing and every check before the key (timeout, idle, https, log openable) and stopped at `key variable T9279_NO_SUCH_VAR is unset or empty`. Neither passes `--timeout`, so the default 540 is the "same timeout". Log opens `"a"` (Log.__init__, serve_refusal), so "the log is appended" holds. `ready` sends hello, which resets the idle clock (`finish_rec`).
- Key: the assignment, Start-Process (no -PassThru) and Remove-Item print nothing. A missing variable makes Remove-Item print only the name. Refusals name the variable. The one-liner prints an int or nothing; a `-c` traceback shows no source or locals. If `$ErrorActionPreference = 'Stop'` stopped the call at Start-Process, Remove-Item would not run; seeded.py's `endpoint_check` then refuses (fail-closed, no leak). This is an estimate, not verified.
- F6: `usage_of` sets `input_tokens = prompt - cached`, `cache_read_input_tokens = cached`, log `usage.prompt` = prompt.

## Trail

Read: the dispatch; critic t-9276 verdict whole; the word diff 7cd21b8..3346e49; EXAMS.md lines 1-24, 92-107, 226-257 (Read); chat_gateway.py 226-240, 508-546, 558-575, 591-603; seeded.py 528-536, 594-600, 1062-1068, 1140-1163, plus grep of new_id/finished/written.

Commands (verbatim output):
- `python -B scratchpad/t-9279-1/probe_e.py <wt>/measure/seeded/EXAMS.md` (the one-liner extracted byte-exact, `'SAVANT_API_KEY'` replaced; SAVANT_API_KEY stripped from the child env; the real name never queried):
  `one-liner found: True | real name occurrences: 1 | len 340`
  `control: T9279_NO_SUCH_VAR in HKCU Environment (case-insensitive query): False`
  `control: TEMP exact-case name listed: True | 'temp' found by case-insensitive query: True`
  `control: TEMP value length 32 (>= 16: True)`
  `1 swapped name absent, real paths: exit 2 | stdout '' | stderr last ''`
  `2 name TEMP (control), real paths, bare glob: exit 0 | stdout '1\n' | stderr last ''` (the judge folder also holds the value; it is not counted)
  `3 name TEMP, every path missing or matching nothing: exit 0 | stdout '0\n' | stderr last ''`
  `4 name 'temp' (lower case, value exists as TEMP): exit 2 | stdout '' | stderr last ''`
- `python -B scratchpad/t-9279-1/probe_flags.py <wt> <wt>/measure/seeded/EXAMS.md` (cwd = scratch, outside the worktree):
  `Start-Process calls found: 2`
  `ArgumentLists equal: True | redirects: [('<report>/gateway.out', '<report>/gateway.err'), ('<report>/gateway-2.out', '<report>/gateway-2.err')]`
  `serve --port --upstream --key-env --session-header --log: exit 2 | stdout '' | stderr 'key variable T9279_NO_SUCH_VAR is unset or empty'` (twice)
  `ready --port 8787 --wait 1: exit 1 | 'not ready after 1 s'`
  `stop --help: exit 0 | 'usage: chat_gateway.py stop [-h] --port PORT'`
  `seeded run --help: exit 0 | 'usage: seeded.py run [-h] [--root ROOT] --set SET [--arm ARM] [--model MODEL]'`
- Step 9 one-liner from the scratch cwd, `canary <wt>`: `2 1`. Part A step 8 from the scratch cwd: `ModuleNotFoundError: No module named 'seeded'`, exit 1.
- `git status --porcelain` in the worktree before writing: empty.
