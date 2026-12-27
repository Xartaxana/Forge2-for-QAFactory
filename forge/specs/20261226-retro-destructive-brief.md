# Brief to the designer: retro.py names the destructive commands a session ran

Record L-677NCK (this session's; it names in words the Architect's record and the owner's word of 26.12.2026 that are
not on origin/main yet). Recon: `forge/specs/recon/20261226-retro-destructive-recon.md` (scout t-11116NCK, accepted).
The draft goes to `forge/specs/20261226-retro-destructive.md`.

## Goal

`forge/tools/retro.py` (`write`, `check`, `sum`) gains ONE counter of the counts block: the destructive commands the
session ran, read from the session's transcripts by the road the store-tool refusals use (`band.transcripts`,
`retro.py::transcript_rows`, the line's own time inside the window). Detail lines name each command and where it ran;
they are cut first by the existing marker (`CUT_FMT`), the total never. A non-zero total owes the Lead a reason, as
every counter of `NAMES` does. The idea is taken as an idea only from the claims audit of an outside kit (section
Deleted Work): git shows what was committed and later removed, never a file that was never committed, a dropped stash
or a worktree removed with work in it; those are visible only as the commands in the session's log. No code of that
kit is copied or installed.

Already held, not rebuilt: the main checkout's hook refuses letter (a) commands (`foreign_write.py::LETTERS`,
`main_refusal`) and `retro.py::own_event` counts those refusals (`refuse: foreign_write=n`). What is left is the same
commands, and their siblings, run where no hook stands: a linked worktree, a clone, a plain folder.

## Scope (the builder's owns, one builder)

1. `forge/tools/retro.py`: the reader, the counter, its lines in `write`, `check`, `sum`; the module docstring.
2. `forge/tests/test_retro_destructive.py` (new): the tests of this card, at most 10 s, no more test lines than the
   branch's code lines (`forge/TESTING.md` rules 3 and 5).
3. `forge/mechanisms.json`: the cells of the existing row `forge/tools/retro.py` (protects, cost, detector); no new row
   (`size_ratchet.py::owed` counts items by path, the path has its row).
4. `forge/calibration.md`: row B9 gains the reading of the new line (what a reading does with a non-zero total and with
   its reason).
5. `.claude/skills/session-retro/SKILL.md`: one line saying what the reason of this counter must hold.

Non-goals: no change to `forge/hooks/*` (the guard is a core; the reader imports it through
`dispatch.foreign_write()`, as `retro.py::store_tools` does); no new hook, journal event or CI row; no refusal of any
command; `measure/tools/calibration.py` is left; no reading of what a script, an alias or another language does.

## Ruled before drafting (decided by the Lead, until the owner's word; the draft follows them or returns a fork with its reason)

- R1 one road for reading shell: the reader is `foreign_write`'s walker (`tracks` or `walk`, `parse`, `events`,
  `positional`), loaded by `dispatch.foreign_write()`. No second tokenizer, no `shlex`, no regex over the raw command.
- R2 the statement is a model, the command list is test rows. Model: a command line is foreign_write's sequence of
  segments (words with quotes removed; heredoc bodies and comments skipped; split at `;`, `&&`, `||`, `|`, `&`, a new
  line and parentheses). A segment RUNS a program when the program's name stands at command position: the segment's
  head after `VAR=` prefixes, or the first destructive head after a wrapper head (a word that runs its arguments as a
  command: shell words such as `then`, `do`, `else`, `!`, `{`, `time`, and programs such as `sudo`, `env`, `timeout`,
  `nohup`, `nice`, `command`, `exec`, `xargs`, `find` with `-exec`; the draft fixes the table). Any other position is
  data: an argument of `echo`, `printf`, `grep`, a quoted string, a heredoc body, a comment.
- R3 an interpreter string is a script: the string after `-c` of `bash`, `sh`, `zsh`, `dash`, after `eval`, after
  `-Command`/`-c` of `powershell`/`pwsh`, after `/c` of `cmd` is read by the same model, to a fixed depth (3). A
  heredoc body fed to a shell, a script file, an alias, backticks and what a program of another language does are not
  read: named residuals that err green (foreign_write's tokenizer does not return a heredoc body, and the hook is not
  changed).
- R4 direction of error: the counter is advice with a reason owed, never a gate. A false finding costs the Lead one
  reason line; a miss is silent and is the loss this counter exists to show. Text the model cannot decide is counted:
  a variable or a substitution in a path, a command behind `&&` that may not have run, a result that is missing. Where
  the comment reading matters (`foreign_write.readings`), the reading with more findings is the count.
- R5 what destroys (the table; the draft completes it by this statement, the list below is its start): a command that
  discards what git cannot bring back: uncommitted changes, untracked files, a stash, commits no other ref holds, or
  published history.
  - the hook's own family, by the hook's own classifier: `LETTERS[sub](rest, tree) == "a"` for `reset`, `clean`,
    `checkout`, `restore` (after `git_chain` skipped the leading options); `stash` only for `drop` and `clear` (the
    hook refuses every stash in main because the stash is shared; outside main a push loses nothing);
  - `git worktree remove` with `--force`/`-f`; `git push` with force in any spelling (`--force`, `-f` or a short
    cluster holding `f`, `--force-with-lease[=...]`, `--force-if-includes`, a refspec that begins with `+`);
    `git branch -D` in any spelling (`-D`, a cluster holding `D`, `--delete` with `--force`, `-d` with `-f`);
  - `rm` with a recursive flag (`-r`, `-R`, `--recursive`, any short cluster holding `r` or `R`); in PowerShell
    `Remove-Item` and its aliases (`rm`, `ri`, `rmdir`, `rd`, `del`, `erase`) with `-Recurse` or an unambiguous
    prefix of it; `rmdir`/`rd` with `/s` (cmd).
- R6 a call that did not run is not counted: a tool result that is a PreToolUse refusal (measured text and key below),
  so a command the hook refused is never counted twice (the journal already holds `refuse: foreign_write`). A tool
  call with no result in the transcript is counted (R4).
- R7 the scratch exemption covers path removals only (the `rm` and `Remove-Item` rows): not counted when EVERY operand
  is a literal path that resolves, from the segment's tracked directory, under a temp root (`tempfile.gettempdir()`,
  `/tmp`, a path holding a `scratchpad` component). A git row is counted wherever it runs: a clone and a linked
  worktree are exactly where no hook stands. Conflict of this edge with the goal, ruled: a removal under a temp root IS
  counted when an operand is, or holds, or lies inside a checkout the same session's transcripts made (the target of a
  `git clone`, `git worktree add` or `git init` read by foreign_write's `git_writes`/`clone_targets`); case: the
  worker rule of `CLAUDE.md` on scratch folders (critics deleted folders holding a sibling's clones). If that set
  cannot be taken from foreign_write without changing it, return it as a fork with the cost.
- R8 the counter follows the evidence counter's pattern (`evidence`, `ev_counted`, `EVIDENCE_SINCE`,
  `stored_tx`, `tx_from_file`, `sum_tail`), the latest analog: label `destructive commands`, key `destructive`; the
  line is printed when the session was counted, zero included; absent when this host holds no transcript or the window
  starts before `DESTRUCTIVE_SINCE = "2026-12-28"` (absent, never zero); `sum` takes the count from the retro file when
  the transcript is on another host and prints `destructive commands: not counted for k of n sessions`; `check` on a
  host with no transcript does not go red for the line or its details (`HOST_LOCAL`, `judged_here`). If the store
  keys' pattern fits better, say why as a fork.
- R9 a detail line: `DETAIL + "destructive: <main|sub>: <directory>: <command>"`; the directory is the walker's base
  for the segment (the transcript line's `cwd`, then the `cd`s and a git `-C`); the command is the segment's words
  joined, one line, at most 100 characters, with the user-info part of any URL (`scheme://<this>@host`) replaced by
  `<cut>`: a retro file is committed, a token never reaches it.
- R10 tests (TESTING.md layer 2, a data joint: the rows are the data, bash is the tool that owns the language): ONE
  parameterised table of command lines; each row carries the expected count from this spec's edge (`expected from:`),
  and every row bash can run is also run in real bash with shims first on `PATH` (fake `git`, `rm` that only log
  their arguments, a temp directory as cwd) and the logged destructive invocations must equal the reader's count: the
  differential run COORDINATOR's Dispatch form asks from the first round. PowerShell and cmd rows carry `bash: no`
  (no PowerShell on this host or on the CI runner image by measurement of this host only: estimate, not verified for
  the runner) and stand on the spec alone: a named residual. Beside the table: story tests on a fake transcript
  (`forge/tests/test_start_tools.py::retro_store_fixture` is the model) for `write`, `check`, `sum`.

## Edges the spec must decide and a deterministic test must exercise, each

E1 a command the hook refused (not counted; the journal's refusal stays the one count). E2 the command's text inside a
heredoc, a quoted string, a `grep` pattern, an `echo` (not a run). E3 a removal inside the session's own scratch or
temp folder (not a finding), and its ruled exception R7. E4 a chain with `&&` and with `;` (each segment judged; two
findings in one line are two). E5 a subagent's transcript (counted, the detail says `sub`). E6 no transcript on this
host (the line is absent, never zero). E7 an older retro file (`sum` must not read absence as zero:
`DESTRUCTIVE_SINCE`). E8 a cloud session whose transcript never reaches the owner's computer (`sum` and `check` read
the file's line). E9 the detail cut: more details than room keep the total and end with the marker. E10 a credential
in a URL of a command. E11 a wrapper head and an interpreter string (R2, R3). E12 a transcript line outside the
window (not counted). E13 PowerShell tool calls (`name == "PowerShell"`; `bash_results` pairs Bash only today).

## Facts (measured by the Lead on 26.12.2026, cloud host, session b5dfe9e5)

- a hook refusal in a transcript | `git restore -- forge/specs/recon/` in the main checkout, then a read of the session transcript | the paired `tool_result` has `"is_error": true` and content `PreToolUse:Bash hook error: [command hook 1]: foreign_write: refused \`git restore -- forge/specs/recon/\` in the main checkout, rule (a): ...`; the transcript line also carries `"permissionDecision": {"decision": "reject", "source": "hook", ...}` and `"toolDenialKind": "permission-rule"`
- a command that ran and failed | `git restore -- forge/nonexistent_dir_probe_xyz/` | content `Exit code 1\nerror: pathspec ...`, `is_error: true`, `permissionDecision.decision == "accept"`
- where a command ran | the same read | the `assistant` line that holds the `tool_use` block carries top-level `cwd`, `timestamp`, `isSidechain`; the block is `{"type": "tool_use", "name": "Bash", "id": ..., "input": {"command": ...}}`
- subagent transcripts | `ls ~/.claude/projects/<project>/<session>/subagents` | `agent-<id>.jsonl` and `agent-<id>.meta.json`
- the hook's classifier | read of `forge/hooks/foreign_write.py::LETTERS` | `reset` -> "a" if `--hard` in rest; `clean` -> "a" unless a dry run; `checkout`/`restore` -> "a" for a broad pathspec (`broad`: `.`, `:/`, a glob, an existing directory: it calls `os.path.isdir`); `stash` -> "a" unless `list`/`show`
- CI hosts | `grep -n runs-on .github/workflows/ci.yml` | `ubuntu-latest` (bash present)
- the retro row | read of `forge/mechanisms.json` id `forge/tools/retro.py` | detector: calibration check B9 (the weekly `retro.py sum` with the reasons read and `retro.py missing` counted)
- sibling axes | `forge/siblings.md` (scout q9e) | one axis: 1 one road for one action
- PowerShell on this host | `which pwsh powershell` | no output: neither is installed
- Память: not searched: cloud host (`forge/CLOUD.md`, What the host lacks)

## Unknowns (the draft names how each is measured, or labels it `estimate`)

- whether `foreign_write.tracks` gives the base directory for a segment purely enough for the table (it calls
  `os.path.isdir` for its fail track; rows use paths that do not exist);
- whether `git_writes`/`clone_targets` return the targets R7 needs;
- the text of a permission denial that is not a hook's (no sample on this host): R6 names the measured signals only.

## Readers (command: `python -B forge/tools/dispatch.py context --all --owns forge/tools/retro.py forge/mechanisms.json forge/calibration.md .claude/skills/session-retro/SKILL.md`)

- `forge/tools/retro.py`: 58 files outside the owns name it; code readers (command: `grep -rIl "retro\.py\|import retro\|retro\." --include=*.py forge measure .claude`, 9 hits): `measure/tools/calibration.py` (`retro.session_counts_tx`, `retro.stored_counts`), `forge/tests/test_start_tools.py`, `forge/tests/test_token_tools.py`, `forge/tests/test_calibration.py`, `forge/tests/test_journal_dispatch.py`, `forge/tools/dispatch.py`, `forge/tools/journal.py`, `measure/runs/20261223-trail-check/probe.py`; rule readers: `forge/COORDINATOR.md` (Journal, sessions and retro), `.claude/skills/session-handoff/SKILL.md`.
- `forge/mechanisms.json`: 54 outside the owns; code reader `forge/tools/size_ratchet.py`.
- `forge/calibration.md`: 61 outside the owns; rule readers `forge/COORDINATOR.md`, `.claude/skills/session-handoff/SKILL.md`.
- `.claude/skills/session-retro/SKILL.md`: 3 outside the owns, all under `forge/archive/`.
- changed names: `NAMES`, `TX_KEYS`, `HOST_LOCAL`, `stored_tx`, `tx_from_file`, `sum_tail`, `render`, `counts_block`, `transcript_rows` (if it gains the line's `cwd`): the draft answers for each who else reads it (a Grep over `forge/`, `measure/tools/`, `.claude/`).

## What the draft returns

The spec with one builder card (owns above, at most 18 edges), its DoD command, the `test:` rows strongest first, an
estimate of code lines, the mechanism answers (protects, origin, cost, pays, detector, skip) for the row's cells, the
forks it could not close under R1..R10, the small choices it closed, and its reading trail.

## Amendment to R10, measured after the dispatch and sent to the designer (26.12.2026)

A trial of the differential run (bash with logging shims `git` and `rm` first on `PATH`, a temp directory as cwd;
scratch folder `L-677NCK-1`): bash ran the shim for `git reset --hard`, `bash -c "git clean -fd"`,
`timeout 60 git push --force origin x`, `if true; then git stash drop; fi`, `x=$(git branch -D old)`,
`find . -maxdepth 0 -exec rm -r {} \;`, `echo x | xargs rm -r` and a command in backticks; it did not run it for
`echo "git reset --hard"`, `echo git reset --hard`, a heredoc body fed to `cat`, `cd /nonexistent && git reset --hard`,
and in `false && rm -r a; rm -rf b` it ran only the second. So a row carries the relation of the reader's count to
bash's: `=` (the rule), `>` where the reader counts by R4 what bash did not run, `<` only for a named residual of R3.
