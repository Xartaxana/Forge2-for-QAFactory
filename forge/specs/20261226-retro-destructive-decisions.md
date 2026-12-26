# retro.py names the destructive commands a session ran: decisions taken without the owner

Session b5dfe9e5-10f5-5228-afae-1c6ef24140ab (cloud), branch `claude/exciting-lovelace-8ovdf0`, record L-677NCK.
The task came from the Architect session of 26.12.2026 on the owner's word to build now (her word number 846, suffix
YTF, on the Architect's record number 682, suffix YTF; neither is on origin/main yet, so they are named in words).
Every item below is "decided by the Lead, until the owner's word": reversible, with its undo. By the owner's word of
25.12.2026 such lists are checked by the Architect, so nothing here waits for her. Nothing was merged or pushed to
`main` by this session.

Spec: `forge/specs/20261226-retro-destructive.md`. Brief: `forge/specs/20261226-retro-destructive-brief.md`.
Recon: `forge/specs/recon/20261226-retro-destructive-recon.md`.

## Decisions

- **D1. Role.** The session's actual model is the Architect's (the host's session data, read at start), so by
  COORDINATOR (Tiers and roles) it is an Architect session doing a Lead's track; its journal lines are written
  `--by architect`. It ran the track as given (dispatches, acceptance, fix rounds) and did not merge: the mechanism
  commit is reviewed and merged by the Architect session on the owner's computer, as the task says.
  Undo: none needed.
- **D2. One road for reading shell (R1).** The reader is the hook's own walker (`foreign_write.walk`, `parse`,
  `events`, `positional`, `LETTERS`, `git_target`, `git_writes`), loaded by `dispatch.foreign_write()` as
  `retro.py::store_tools` loads it. Rejected: `shlex` or a regex over the raw command (a second reader of shell beside
  the hook's, the class of t-10994AQF). `forge/hooks/` is not edited. Undo: none needed; a later change of the hook's
  walker changes the counter with it, which is the point.
- **D3. The statement is a model, the command list is test rows (R2, R3).** A segment runs the program at its command
  position: the head, the word after a shell word, the first acting command after a wrapper, the words after find's
  `-exec`; an interpreter string (`bash -c`, `eval`, `powershell -Command`, `cmd /c`) is read as a text of the same
  model to depth 3. Not read, named residuals that err green: a heredoc body fed to a shell, a script file, an alias,
  backticks, another language. Undo: a row or a word in the tables of the spec's section 1.
- **D4. Direction of error (R4).** The counter is advice with a reason owed, never a gate; text the model cannot
  decide is counted (a variable in a path, a command behind `&&`, a call with no result). A false finding costs one
  reason line; a miss is silent. Undo: flip a row's relation in the table and its test.
- **D5. What destroys (R5 and F3).** The table of the spec's section 1. The hook's own family goes through the hook's
  own classifier (`LETTERS == "a"`); `stash` only for `drop` and `clear` (a push loses nothing outside main).
  Added by the statement beyond the task's start list: `checkout -f`, `switch --discard-changes`, `git rm -f`,
  `reflog expire`, `prune`, `gc --prune`, `find -delete`, cmd's `/s`, and the removal of a published ref
  (`push --delete`, `push o :ref`, `--mirror`, `--prune`). The last is also the routine cleanup after a merge: it
  will make the counter non-zero in landing sessions, and one reason line covers the group. Undo for it alone: one
  line of the table and two test counts (fork F3, option b).
- **D6. The classifier never asks the disk (F1).** The hook's `LETTERS` are called with a tree that cannot exist and
  with every word that may be a directory replaced by `.`, so the block is a function of the transcript and not of the
  worktree's state at count time: `check` stays green after the worktree is gone. Cost: `git restore -- Makefile`
  (a file with no extension) is a false finding. Undo: call `LETTERS` with the real tree (fork F1, option b).
- **D7. A refused call is not counted (R6).** Signals, both measured on this host: the paired result is an error whose
  text starts `PreToolUse:`, or its transcript line carries `permissionDecision` with decision `reject` and source
  `hook`. A person's own denial has no measured sample and is counted. Undo: one predicate, `refused`.
- **D8. The scratch exemption (R7).** Only path removals are exempt, when every operand is a literal path strictly
  inside a temp root or a `scratchpad` folder (the roots are text: `/tmp`, a path holding `/appdata/local/temp/`, a
  `scratchpad` component; never this host's `TMPDIR`, so the count does not change with the environment; another temp
  root is counted); a git row is counted wherever it runs. A removal under a temp root is
  still counted when the path is, holds or lies inside a checkout the same session's transcripts made earlier
  (`git clone`, `git worktree add`, `git init`): the recorded case is the worker rule of `CLAUDE.md` on scratch
  folders. Not covered, a named residual: a checkout made by another session. Undo: drop the `made` set.
- **D9. The counter follows the evidence counter (R8).** The line is printed when the session was counted, zero
  included; absent with no transcript on the host or for a window before `DESTRUCTIVE_SINCE`; `sum` reads the file's
  line for a session whose transcript is on another host and says `not counted for k of n sessions`.
- **D10. `DESTRUCTIVE_SINCE = "2026-12-28"`.** The landing day is the Architect's; the constant is the first day a
  window is counted. A session whose window starts on or after it and that wrote its retro before the code reached its
  branch holds no line and reads as not counted, never as zero; `check` of such a file on a host with its transcript
  would be red until it is written again. The constant must be later than the UTC day of the merge: whoever merges on
  or after 2026-12-28 sets the next day in `retro.py` and in row B9; the tests take their days from the constant.
  Undo: one constant.
- **D11. The detail line (R9).** `destructive: <main|sub>: <directory>: <command>`, at most 100 characters of
  command; the user-info of a URL and the value of a git `-c` are replaced by `<cut>` before the cut, and `VAR=`
  prefixes are not printed: a retro file is committed.
- **D12. Tests (R10, amended by measurement).** One table of command lines as a data joint (TESTING.md layer 2): each
  row carries the expected count from the spec and its relation to what real bash ran with logging shims (`=`, `>`
  by D4, `<` only for the backticks residual). PowerShell and cmd rows stand on the spec alone: neither runs on this
  host (measured: `which pwsh powershell` prints nothing; the CI runner: estimate, not verified). Undo: none needed.
- **D13. The owns gain `forge/tests/test_start_tools.py` for one assertion (F2).** `"not counted" not in out`
  becomes `"evidence page read: not counted" not in out`: the new `not counted` line of an older window would turn
  it red. Undo: print the line only when some session was counted (fork F2, option b).
- **D14. No new row of `forge/mechanisms.json`.** The path `forge/tools/retro.py` has its row; three of its cells
  change (protects, cost, detector). The detector stays calibration check B9, whose text gains the reading of the new
  total and of its reasons.
- **D15. The detector reads a silent miss (plan critic F4).** Calibration check B9 gains, beside the reading of the
  total and of its reasons, a search of one counted session's transcript for the plain forms (`reset --hard`,
  `clean -f`, `stash drop`, `push --force`, `rm -r`, `Remove-Item`): a destroying command that stands in no detail
  line is a finding. Cost: one search per weekly reading, paid by the Architect. Without it the row would read only
  what the counter already saw, and by COORDINATOR (Cost of a mechanism) would be no detector of this counter's own
  failure. Undo: one clause of row B9 and of the `detector` cell.
- **D16. The plan critic's blocker was fixed by the Lead, with no second critic pass.** Verdict
  `forge/specs/reviews/t-11117NCK-retro-destructive-plan.md` (blocker, cause spec, 4 blocking and 7 other findings),
  every one a local text change with its replacement, traced by the critic in a scratch build; none changes the
  architecture or a ruled fork, so by COORDINATOR (Critic gate) the Lead applied and checked them (the spec's
  Revision r1 block lists finding, change, section). The journal holds the reject of the designer's task before its
  accept. Undo: none needed; the code critic reads the spec whole again with the diff.
