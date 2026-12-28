# `foreign_write.py` reads a variable set in the same command (L-642XKW)

Node N2 of `forge/specs/20261228-retro-sweep-decisions.md`. One builder, `forge/hooks/foreign_write.py` and `forge/tests/test_hooks.py`.

## 1. Why, measured

The main-checkout rule of the hook refused 97 commands from 23.12 to 28.12.2026; 78 of them name their folder through a variable whose value stands earlier in the same command (`S=/c/.../scratchpad/t-1; cd $S/clone; git checkout <sha>`). The hook does not read it, judges the command where the call started, the main checkout, and refuses. In every one of the 45 such rows since 25.12 that were read by eye the folder is a scratch folder or a linked worktree. Replayed with the variable read, 21 of the 97 stay refused, and they are the kind the rule is for (`measure/runs/20261228-foreign-write-refusals/README.md`). Counting a folder that the command itself makes as there gives nothing more and is not built.

## 2. Who and what

The hook (code) reads more of a command it already reads. No judgment moves; the rule's letters, its doors and the list of protected roots stay.

## 3. The model of the shell

The command is Bash text as `tokens` and `events` already give it: segments of words with quotes removed, parentheses, operators. Over them the walker `tracks` keeps the names set so far.

1. **Set.** A segment that holds only `NAME=value` words sets each name; so do the `NAME=value` arguments of `export`. A `NAME=value` in front of a command holds for that command's environment only, as today: the shell expands `$NAME` of the same command from the older value, so it sets nothing here.
2. **Read.** In a word of a later segment `$NAME` and `${NAME}` become the value when the name is set. A value is itself read before it is stored (`S=/c/x; D=$S/y`). Nothing else of the `$` family is read: `${NAME:-x}`, `${NAME%x}`, `$1`, `$(...)`, `$((...))` stay in the word as they are. `$NAMEX` is another name.
3. **Unread.** A stored value that still holds a `$` or a backtick after reading, or starts with `~`, makes the name unread: an older value of it is forgotten. `for NAME in ...`, `read ... NAME ...` and `unset NAME` make their names unread too. A word with an unread name is what it is today, unusable, and gets today's verdict and today's hint line.
4. **Scope.** An opening parenthesis copies the names, its end drops what was set inside, as `cwd` and `env` do. A brace group, `if`, `while`, a function body and a loop body set names for what follows, whether they ran or not.
5. **Order.** The last value set before the use holds, by the text's order.

Every consumer gets the read word from the one walker: the base of `cd`, `-C`, `--git-dir`, `--work-tree`, `GIT_DIR=` and `GIT_WORK_TREE=` prefixes, redirect targets and the write positions of other commands. So the protected-roots rule reads the variable as well: `R=<protected root>; rm $R/x`, green until now, is refused.

## 4. Error direction

- A name that cannot be read errs as today (red from main for the main-checkout rule, green for the protected roots).
- A read value may be wrong in three ways, and each is named in the module's text as a residual:
  - red: a variable in single quotes (`'$S'`), which the shell leaves as text, since `tokens` drops the quotes;
  - either way: a value set in a branch that did not run (`false && S=/x`), or changed by a function, `eval` or `source`;
  - green: a folder in the variable that does not exist when `cd` runs, joined by `;`: this is the present rule of the two tracks, which stays: the track where such a `cd` fails still refuses with the door that says to join by `&&`.
- The hook guards against an agent's accident, not against an adversary; a command written to hide a path is out of its reach, as before.

## 5. What stays

PowerShell (`$S = "..."`) is not read: no refusal of the measured 97 came from it. The environment of the process is not read. `tokens` stands at complexity 19 of 20 and is not touched; the new reading is a function of its own.

## 6. Tests, strongest first

Rows in the present tables of `forge/tests/test_hooks.py` (`test_main_checkout_rule_scratch_clone`, `test_foreign_write_shell`, `test_foreign_write_unread_value`), expected from sections 3 and 4:

1. red before the change: from main, `S=<scratch clone>; cd $S; git checkout -q <sha>` passes;
2. `S=<main>; cd $S && git checkout -b x` from the scratch clone is refused;
3. `S=<scratch>; D=${S}/c; git -C $D commit -qam x` passes; with `D=$(mktemp -d)` it is refused with the hint that names `$D`;
4. `S=<scratch>; S=$(pwd); cd $S; git switch x` is refused (the older value is forgotten);
5. `for S in a b; do git -C $S commit -qam x; done` after `S=<scratch>` is refused;
6. `(S=<scratch>); cd $S; git switch x` is refused; `S=<scratch> git -C $S commit -qam x` is refused;
7. `R=<protected root>; rm $R/x` is refused; `echo x > $R/y` is refused;
8. `S=<scratch>; git -C $SX commit -qam x` is refused; `git -C ${S:-y} commit -qam x` is refused.

And the replay of the 97 commands on the built hook: `python -B measure/runs/20261228-foreign-write-refusals/replay.py today <files.txt>` prints at most 21 of 97.
