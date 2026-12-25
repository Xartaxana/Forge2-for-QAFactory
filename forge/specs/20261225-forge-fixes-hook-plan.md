# Class C: `forge/hooks/foreign_write.py`, the plan (by the coordinator, read by a plan critic before code)

Session 835fb781-a918-5e89-b2b0-bea3507683cd. The hook guards the owner's checkout: nothing that is refused today may
start to pass. The plan changes TEXT only: what a refusal prints and what its journal line carries. No rule, letter,
parser or resolver changes.

## What the retros report, and what `main` b5327136 does (measured, 25.12.2026)

Probes: a scratch clone of this repository as the "main checkout" with one linked worktree; each shape is a PreToolUse
payload (`tool_name: Bash`, `cwd`, `session_id`) fed to `python forge/hooks/foreign_write.py` of that clone; exit 2 is
a refusal. Scripts (scratch, not committed): `fw_probe.sh`, `fw_probe2.py`, `fw_probe3.py`, `fw_probe4.py` in
`/tmp/claude-0/s/850366463201/scratchpad/lead-probes/`.

| retro | claim | on `main` |
|---|---|---|
| 01ef0c08, fc15f60e | a merge with a conflict started in the main checkout cannot be finished: a merge commit takes no paths | NOT there: `git merge --continue` passes (with and without `MERGE_HEAD`), the door of rule (c) names it since c05c46a9 (tools round 4); `git commit --no-edit` and `git commit -m x` stay refused; a real conflict was concluded by `git merge --continue` in a scratch repository (with `GIT_EDITOR=true`, which the harness sets here: `echo $GIT_EDITOR` prints `true`) |
| 342d3ce6 | `git -C <own linked worktree> commit ...` called from the main checkout's directory is read as a commit in the main checkout | NOT there for a literal path: 27 shapes pass (absolute, relative, quoted, heredoc message, a hash, a newline, `;` or `&&` inside the message, chains with add, status, push, an env prefix, `export ...;`, `-c x -C`, two `-C`). THERE for a `-C` whose value the hook cannot read: `WT=<path>; git -C "$WT" commit ...`, `${WT}`, `~/<dir>`: 4 shapes refused with the general door of rule (c), which says nothing about `-C`, so the caller concludes that the hook read its cwd |
| fc15f60e | the journal line of a refusal does not name the caller (three refusals fell into the minutes of a critic and a builder; whose calls they were is not known) | THERE: the note is `foreign_write: main checkout (<letter>): <door>`; the payload's `agent_id` (the worker's id, read the same way by `forge/hooks/budget.py` and `forge/hooks/dispatch_line.py`) is not written |

Controls of the same shape that DO refuse today (they must after the change too): `git commit --allow-empty -m mark`
in the main checkout; `git -C <main checkout> commit ...` from the worktree; `git commit --no-edit` in the main
checkout during a merge; `git -C <main>/nowhere commit ...` (an absent directory under main); `git commit -C <dir>`
(the reuse-message option, not the tree option).

## The change (three items, one file and its test file)

1. A refusal of the main-checkout rule whose git command carries a `-C` value that is not a literal path (the value
   holds `$` or a backtick, or starts with `~`) prints one more stderr line after the refusal line:
   `the -C target <word> is not a literal path, so the command was judged in <the place it was judged in>: write the path itself`.
   The value is read from the same leading-option chain `git_chain` walks (the first such `-C` value); nothing is
   resolved, expanded or guessed, and the verdict is computed exactly as today, before the line is built.
   Error direction: the line may be absent where it would help (noise is worse than silence here); it never changes
   exit 2 into 0. The line is stderr only, not journaled (like `changed_line`).
2. The stderr refusal line and the journal note of EVERY refusal of this hook (the main-checkout rule, the protected
   root, the pane road) end with `; caller: <agent_id>` when the payload carries a non-empty string `agent_id`, else
   `; caller: main`. The note stays within journal.py's 300 characters: the longest today is 252 (rule (c)); the id is
   cut to 24 characters and keeps only `[A-Za-z0-9_-]`, anything else in it reads `?` (the id is outside input).
   `retro.py::hook_id` reads the note up to its first colon: unchanged (`foreign_write`).
3. No door text changes. The merge door stays as tools round 4 wrote it.

## Edges, each with what it protects

- `agent_id` absent, empty, not a string, longer than 24, holding a newline or a quote: the note is still one line
  within 300 characters and is written (a refusal that journals nothing is a lost fact).
- a refusal with no session id: as today (no line; stderr still names the caller).
- `-C` with a literal path, with a variable, with `~`, two `-C` where the second is a variable, `-C` given after the
  subcommand (`git commit -C <rev>` is another option: no extra line), PowerShell reading (`$env:X`): the extra line
  appears only for a leading `-C`.
- every row of today's test table of the hook stays green unchanged (no expected exit code is edited).

## Tests (strongest first), in `forge/tests/test_hooks.py`

- T1 a table of the refusing controls above and three passing `-C <literal worktree>` shapes: exit codes as today.
- T2 a refusal with `agent_id` in the payload: the journal note ends `; caller: <id>`; without: `; caller: main`;
  each of the letters a, b, c, the cd door, the protected root and the pane road gives a note of at most 300 characters
  with a 64-character id.
- T3 `WT=<dir>; git -C "$WT" commit --allow-empty -m x` from the main checkout: exit 2 and the extra line names `$WT`;
  the literal form prints no such line.
- T4 an id holding a newline and a quote: one journal line, readable by `journal.load`.

## Not done, and why

- Resolving `WT=<literal>; git -C "$WT"` in the hook (a model of shell variables): it would make something pass
  that is refused today, in a hook that guards the owner's checkout, on the evidence of one session; the refusal
  already costs one retry once its text says what to write.
- A door naming an editor for `git merge --continue`: the harness sets `GIT_EDITOR=true` (measured in this container;
  on the owner's computer: estimate, not verified); no leak seen.

## Readers of the touched file (the coordinator's list)

`python -B forge/tools/dispatch.py context --all --owns forge/hooks/foreign_write.py` is run by the builder's header;
known by search: `forge/tools/retro.py` (counts `refuse` notes by the text before the first colon),
`forge/tools/dispatch.py` (loads the shell reader), `forge/tests/test_hooks.py`, `.claude/settings.json` (the wiring).

## Amendments after the plan critic (t-11083RIL, `forge/specs/reviews/20261225-forge-fixes-hook-plan-review.md`)

The verdict is `fit_with_fixes`, 0 blocking. Its replacement texts F1, F2, F3, F4 (as item 1b), F5 (as item 4), F6 and
F7 are taken AS WRITTEN in that file and override the sections above where they differ; the builder reads them there.
In short:
- F1: both texts are built in `body`, after `main_rule` has returned its refusal, by a function that returns "" on any
  exception (an exception before `return 2` would let the refused call through); no field is added to `git_chain` or
  `Target` without changing every unpacking in the same edit.
- F2: the sentence is `the hook does not read the -C value <word> (a variable, a backtick or ~) and skipped it; the
  command was judged in <tree>: write the path itself`; `<word>` is one line, cut to 120 characters.
- F3: `; caller: main` when `agent_id` is absent, null or empty; `; caller: ?` when present and not a string; else the
  id filtered to `[A-Za-z0-9_-]` (others read `?`) and cut to 36 (the longest note is then 298 of 300).
- Item 1b (F4, taken: the same defect in the sibling inputs): the same line for an unread leading `--git-dir` or
  `--work-tree`, else for the last unread `cd` before the refused command. stderr only, exit code unchanged.
- Item 4 (F5, taken: a refusal lost today): `forge/hooks/_io.py::journal` catches `ValueError` with the two it has; a
  NUL in `session_id` keeps exit 2 and stderr says `journal not written`. `forge/hooks/_io.py` joins the owns.
- F6: the tests are the verdict's table (T2 one table over `body`, T3, one row for the NUL), T1 and T4 not written.
- F7: the readers list gains `forge/hooks/codex_hook.py`, `forge/tests/test_irreversible.py`, `forge/tests/test_worklist.py`,
  `measure/tools/calibration.py`; the module docstring's residual `git -C $R` moves to the list that errs red.
No fix changes the architecture of the plan (text after the verdict), so no second plan pass (COORDINATOR, Critic gate).

## Amendment after the code re-review (t-11087RIL, G5 and G6)

Item 1b did not say what a `cd` means once the refused command carries its own place. Ruled by the Architect: the hint names an unread `cd` only when that `cd` could have changed where the command ran; an absolute `-C` on the refused command makes the earlier `cd` irrelevant, and the hint is silent about it (G5). A later literal `cd` already silenced an earlier unread one (G2). The hint is advice on stderr, built after the verdict: it may be absent, so the module docstring says `may name` (G6). Left as they are, both literally true: `git -C "$X" -C <main>` (the first such `-C` is named) and `cd "$D"; git --git-dir=<main>/.git --work-tree=<main>`. Error direction: a missing hint is allowed, a hint that names a value which did not matter is the defect; no refusal depends on either.

G7 (second re-review, 884aa551): the ruling above says absolute. A relative `-C` after an unread `cd` is resolved against that `cd`, so the `cd` mattered and its hint stays; only a `-C` whose resolved place is absolute silences it (f62dc365, the critic's text, confirmed by the same critic on the applied head: 109,088 payloads, no exit code or stdout differs from origin/main).
