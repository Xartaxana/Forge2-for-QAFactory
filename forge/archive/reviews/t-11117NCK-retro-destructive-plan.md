verdict: blocker

# t-11117NCK plan review: forge/specs/20261226-retro-destructive.md at 427ded91

failure_class: spec. Four findings block (F1-F4). All are local text changes with the replacement given; the design, R1..R10 and the ruled forks stand, except that F1 challenges one phrase of R7 with a case that breaks I1.

## Verdict lines

- Q1 fit to the brief: blocker -- I1/E15 and E13 do not hold as written (F1, F2); the other edges are decided correctly except E3 (F5) and E17 (F6).
- Q2 silent points: fit_with_fixes -- the green residual list calls itself whole and is not (F3).
- Q3 seams: fit -- the 3-tuple of `transcript_rows` is kept for `trail.py`; the hook is untouched.
- Q4 class completeness: fit_with_fixes -- walked: every function of the evidence counter, below; disk and environment reads (two found, F1); quoting, nesting, glued braces, empty cwd. The evidence siblings need no change.
- Q5 tests: fit_with_fixes -- T1 runs as stated; T3 is a second table (F8); no row sees F1 (its fix adds one).
- Volume: fit -- the branch adds 0 code and 0 test lines over main. Plan share, estimated: 230 code against at most 170 test lines. My trial of 3.1-3.3 added 220 lines almost without docstrings, so 230 is low, the safe side. No row to cut.
- Q6 duplication and consistency: fit -- one tokenizer, one transcript reader. none found: grepped `transcript_rows|stored_tx|tx_from_file|sum_tail|judged_here|recut|HOST_LOCAL|counts_block` over `*.py` of forge, measure, .claude.
- Q7 quality: fit -- complexity is bound in the card; no function of the trial passes 60 lines.
- Q8, Q9: n/a -- no package file, no ratchet row raised.
- Q10 architecture and VARIETY: fit -- an unknown value is counted or named absent; nothing is stopped or handed to a person. Section 1 holds the variety walk.
- Q11 role judgment in code: fit -- the code counts, the Lead judges.
- Q12 one road: fit -- shells are told apart by the tool name through `foreign_write.SHELLS`; no project or language reaches the mechanism.
- Factory node: n/a -- nothing under `factory/`.
- otherwise: fit_with_fixes -- cases tried: unknown wrapper (`coproc`), unknown interpreter (`trap`, `powershell` with no `-Command`), unknown tool, call with no result, input not a dict. None crashes or stops a stage; the misses are unnamed (F3).
- Mechanism answers: blocker -- protects, origin, cost, pays, skip fit; the detector does not read this counter's own main failure (F4).
- Exact texts of 3.4: fit_with_fixes -- F4, F9. The anchor `reasons read; ` exists in B9; 684 nonblank lines reproduces.
- Readers answers: fit -- all answered, `trail.py` found beyond the brief. `base 427ded91 contains origin/main: yes`.
- Forks F1..F3: consistent with the evidence. F2 reproduces: with the change in place exactly that assertion goes red (2 parameter cases), 123 pass.

## Findings

**F1 (blocks). I1 and E15 are false: the disk and the environment still reach the count.** Section 3.2 items 2 and 9.
(a) `broad` joins the pathspec to `NOWHERE`, but an absolute word wins the join, so `os.path.isdir` asks the real disk. Ran: `git restore -- <abs>/v1.2` with the directory present wrote `destructive commands: 1`; after the directory was renamed, `check` on the same host was red. `git checkout <abs dir>` does the same.
(b) `tempfile.gettempdir()` reads `TMPDIR` at count time. Ran: `rm -rf /var/tmp/z/a`, `write` with `TMPDIR=/var/tmp`, `check` without it: red.
Change:
- 3.2 item 2, a fourth bullet: "Any other word that holds none of `*?[` becomes its last component (`posixpath.basename`, backslashes read as slashes): an absolute word would send `broad` to the real disk."
- 3.2 item 9, third bullet, the roots: "`p` lies strictly under `/tmp`, or holds `/appdata/local/temp/`, or `scratchpad` is a component of `p` other than the last; the roots are text, never this host's `TMPDIR` (I1); another temp root is counted (R4)". Drop `import tempfile` from 3.1.
- T2: add to the main transcript `git restore -- <tmp>/v1.2`; the directory exists at `write` and is removed before `check`; the total stays 5 and `check` exits 0.

**F2 (blocks). E13: the common PowerShell form with a glued closing brace is missed, silently.** The tokenizer leaves `}` on the last word. `if (Test-Path b) {Remove-Item b -Recurse}` and `gci b | % {ri $_ -r}` count 0, because `-Recurse}` is no prefix of `recurse`; `{git stash drop}` has the same cause. The T1 row passes only because its flags are not last. The draft strips only the opening brace.
Change:
- 3.2, in `expand`, right after `if not c: return`: "for `c.ps`, a word with more `}` than `{` loses its trailing `}`; a word left empty is dropped."
- T1, the first PS row becomes `if (Test-Path b) {Remove-Item b -Force -Recurse}; gci b | % {ri $_ -r}`, count 2, `no`.

**F3 (blocks). "Residuals that err green (the whole list)" is not whole, and one missing form is this forge's daily commit.** With `git commit -m "$(cat <<'EOF' ... EOF)" && git push --force o x` and a message holding `"it's"` in double quotes, the reader gives 0 and bash ran the push. The draft lists broken quoting under "err red" only. Also green and unnamed, each run: `trap 'rm -rf b' EXIT`, `bash <<< "rm -rf b"`, `coproc rm -r b`, `powershell "Remove-Item -Recurse b"`, `cd /tmp/t9; eval "cd /work/repo"; rm -rf y`. By R5's own ruling so are `git restore -- a.py`, `git checkout -- a.py` and `rm -f b.txt`, which do lose uncommitted work.
Change, section 1, add to the green list:
- "a message or string whose own double quotes break its quoting: what follows may be swallowed (`git commit -m "$(cat <<'EOF' ...)" && git push --force`);"
- "a named file given to `restore`, `checkout --` or a plain `rm` (R5 counts broad and recursive forms only);"
- "a here-string fed to a shell; a program outside the tables that runs its argument (`trap`, `coproc`, `ssh`, `su -c`); `powershell` with a string and no `-Command`; a `cd` inside `eval`; a tool other than Bash and PowerShell that runs a command."
And in section 8, row "the tool name", replace "another tool runs no shell" by "what another tool runs is not read, errs green": the old clause has no premise.

**F4 (blocks). The detector does not read the counter's own failure.** R4 names the silent miss as the loss. The B9 text reads non-zero totals and their reasons, so a counter that stopped seeing commands (a changed transcript key, a form outside the table) reads as a clean week. COORDINATOR, Cost of a mechanism: a row is a detector only when it reads that mechanism's own failure.
Change, 3.4, the whole B9 insert:

> its `destructive commands` total (counted for windows from 2026-12-28) is read with the line `destructive commands: not counted for <k> of <n> sessions`, an uncounted session never as zero; for a non-zero total the reading opens each file's reason: work that was lost, or a reason that does not say where the discarded thing still exists or why it was throwaway, is an entry of its class, and a total with no reason is a finding; false findings of one form are one class, its fix a node on forge/tools/retro.py; a silent miss is looked for: in one counted session whose block has no cut marker and whose transcript the reading host holds, the shell commands are searched for `reset --hard`, `clean -f`, `stash drop`, `push --force`, `rm -r` and `Remove-Item`; a command that ran inside the window, destroys by the table of forge/specs/20261226-retro-destructive.md section 1, is not in a temp or scratchpad folder and stands in no detail line is a finding (no such session: `miss not checked: <why>`); 

The mechanisms `detector` append becomes: `; the destructive-commands total, its reasons and one session's search for a missed command are read by calibration check B9`.

**F5 (fix before dispatch, not blocking). E3/R7: `git init <dir>` marks the parent as a checkout.** `git_writes` also returns the tree the command ran in. Ran: `cd /tmp/t9 && git init -q r`, then `rm -rf /tmp/t9/zzz`: counted. One `git init` run in the scratchpad ends the exemption for that session. R7 says the target.
Change, 3.2 item 8: "`clone`: `set(fw.git_writes(...))`. `init` and `worktree add`: the paths of `fw.more_named(sub, rest)` that are `usable`, through `fw.norm(p, tree)`; an `init` that names no path: `fw.norm(tree)`. `tree` is `git_target(...).tree`." In section 9, drop "the extra tree errs red".

**F6 (fix, not blocking). E17 contradicts item 9.** With no `cwd`, `rm -rf scratchpad/a` is exempt (ran: 0), while E17 says a relative path is then never scratch. Change, item 9 second bullet: "is absolute (...), or the directory is known (`cwd` not empty) and `lost` is False".

**F7 (fix, not blocking). `ps_paths` takes an option's value for the operand.** `Remove-Item -Recurse -ErrorAction SilentlyContinue /work/repo/x` from a scratch cwd: operand `SilentlyContinue`, exempt, a silent miss; the same with a temp path from the repository is a false finding.
Change, 3.2 item 4, PS row, operands: "every arg that does not start with `-` and does not follow (lower-cased) one of `-erroraction -ea -warningaction -wa -filter -include -exclude -stream -credential`, split at commas, empties dropped", instead of `fw.ps_paths`.

**F8 (fix, not blocking). T3 is a second table over one function** (TESTING.md rules 2 and 3: one table per behaviour, a new case is a row). Change, 3.5: T3's groups become rows of T1 with relation `no`; a row's command may be a list of calls in order. Add: `cd /tmp/t9 && git init r` then `rm -rf /tmp/t9/z` -> 0 (F5), and the message of F3 -> 0 with relation `<`. In the backtick row's sentence, "the one `<` row" becomes "a `<` row" (section 1), and in section 7 "it adds no `<` row" stays true.

**F9 (fix, not blocking). `DESTRUCTIVE_SINCE` is a guess about the merge day.** A file written by today's `retro.py` for a window of 2026-12-29 is red under the new `check` (ran). If the merge lands on or after 2026-12-28, every file written between them turns red. Change, 3.1, after the constant: "It must be later than the UTC day of the merge: whoever merges on or after 2026-12-28 sets the next day here and in row B9; the tests take their days from `retro.DESTRUCTIVE_SINCE`."

**F10 (fix, not blocking). Section 1 "err red" misses the `plain` reading.** `ls # note; rm -rf x` counts 1, bash ran nothing. Add: "a comment that holds `;` and a destructive command".

**F11 (fix, not blocking). The SKILL line asks a reason per detail line, but cut lines are not visible.** Add at its end: "; lines past the `[cut` marker are named by their number and what the session knows of them".

replacement texts: F1, F2, F5, F6, F7 traced in code (inputs below); F3, F4, F8-F11 re-read; not re-read: none

## Seam and class notes

Section 3.3 against the real file, implemented whole in a scratch clone: every named function exists in the assumed shape; `tx_from_file` has one caller (`session_counts`); `TX_LINE` and `TX_KEY` follow; `DETAIL + "destructive"` matches in `judged_here`. E14 holds for (removals, twice-rejected tasks) = (40,3), (5,40), (1,60), (3,2), (0,3), (30,20): `check` 0 on both hosts; an edited marker or a deleted task line gives 1. I4 holds: a 2026-12-27 file gains no line. The proposed `extra` arithmetic is right.

## Spot-checks

- T1, 21 rows: the sketch gives every expected count; all 18 `=`, `>`, `<` rows agree with real bash (the backtick row run by hand: reader 0, bash 1). The 3 `no` rows: by the sketch only. Rows are safe: relative operands, shims first on PATH.
- T2 members run singly, not as one story: reset 1, push 1 with `git -c <cut> push -f https://<cut>@h/r`, no-cwd `rm` 1 with `?`, PS 1. T3: 0, 0 then 3, 1, 6 as stated.
- Refusal signal on this session's real transcripts (4 files, 49 shell calls): one refused call, both signals present, not counted; one finding in all, 0.03 s.
- F1, F2, F5, F6, F7 fixes applied to a copy: T1 and T3 counts unchanged, except the F2, F5 cases, now right. Traced: absolute and relative directory, glob (`src/*.py`, `a.d/*`), `HEAD .`, `:/`; glued, spaced and `${env:TEMP}` braces, `HEAD@{u}`; `init` named, unnamed and `"$D"`, `worktree add ../w`; `-Path a,b`, `-ErrorAction` from both cwds, `AppData\Local\Temp`; no-cwd relative and absolute.

## Trail

Read whole: the spec, the brief, `retro.py`, `foreign_write.py`, `TESTING.md`, `session-retro/SKILL.md`. In part: `COORDINATOR.md` (Cost of a mechanism), `calibration.md` row B9, the retro row of `mechanisms.json`, `_io.py::path_form`, `clip`, `genv`, `secret_scan.py::git`, `band.py::transcripts`, `test_start_tools.py` retro tests. The recon was read after the findings, cut to 420 characters a line; it changed none. `forge/specs/20261226-retro-destructive-decisions.md`, cited in section 6, is not in 427ded91; it appeared untracked during this review and was seen only in its first lines.

Runs, in scratch `t-11117NCK-1` (repository files untouched):
- `python -B t1.py`: 20 of 21 `OK`; the backtick row was mangled by my Markdown reader and re-run by hand: `[['rm', '-r', 'x']] []`.
- `python -B t3.py`, `t4.py`, `t6.py`, `real.py`, `fix/t1.py`, `fix/t5.py`: results quoted above.
- `python -B -m pytest <the four existing files of the DoD> -q -p no:cacheprovider -k "destructive or retro or calibration or trail"` in the clone: `2 failed, 123 passed, 293 deselected in 31.37s`, both `test_retro_new_file_stores_evidence_zero_included`, F2 of the draft not yet applied.

probe: none -- a plan gate, no code of the change exists.
