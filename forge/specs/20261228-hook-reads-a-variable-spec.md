# `foreign_write.py` reads a variable set in the same command (L-642XKW)

Node N2 of `forge/specs/20261228-retro-sweep-decisions.md`. One builder, `forge/hooks/foreign_write.py` and `forge/tests/test_hooks.py`.

## 1. Why, measured

The main-checkout rule of the hook refused 97 commands from 23.12 to 28.12.2026; 78 of them name their folder through a variable whose value stands earlier in the same command (`S=/c/.../scratchpad/t-1; cd $S/clone; git checkout <sha>`). The hook does not read it, judges the command where the call started, the main checkout, and refuses. In every one of the 45 such rows since 25.12 that were read by eye the folder is a scratch folder or a linked worktree. Replayed with the variable read, 21 of the 97 stay refused: 15 are writes in the main checkout, 6 aim at a folder the command itself makes, a folder gone since, or one named by a loop variable (`measure/runs/20261228-foreign-write-refusals/README.md`). Counting a folder that the command itself makes as there gives nothing more and is not built.

## 2. Who and what

The hook (code) reads more of a command it already reads. No judgment moves; the rule's letters, its doors and the list of protected roots stay.

## 3. The model of the shell

The command is Bash text as `tokens` and `events` already give it: segments of words with quotes removed, parentheses, operators. Over them the walker `tracks` keeps the names set so far.

1. **Set.** A segment whose words are all `NAME=value` sets each name, left to right, each value read with the names set before it, in the same segment too. The `NAME=value` arguments of `export` set their names as well, every value read with the names as they stood before the segment. A name set so serves the reading of `$NAME` only: `GIT_DIR=x` on its own is not exported and names no repository.
2. **Read.** In a word of a later segment `$NAME` and `${NAME}` become the value when the name is set. Nothing else of the `$` family is read: `${NAME:-x}`, `${NAME%x}`, `$1`, `$(...)`, `$((...))` stay in the word as they are. `$NAMEX` is another name. A leading `NAME=value` before a command is read left to right as well: a name that an earlier prefix of the same command sets is unread in the later ones, and the command's own words see the names as they stood.
3. **Unread.** This is the otherwise of the model. Any segment that point 1 does not name and that holds a word `NAME`, or a word that starts with `NAME=`, `NAME+=` or `NAME[`, makes that name unread: an older value is forgotten. So `for NAME in`, `while read -r NAME`, `unset NAME`, `declare NAME=x`, `printf -v NAME`, `NAME+=x`, `then NAME=x`, `{ NAME=x`, `NAME=x command` and a backtick value that `tokens` cut at a blank need no list. An option of one dash and letters that ends in the name (`printf -vNAME`, `read -raNAME`) names it too, so `-am` makes `m` unread; an option that only uses the name (`--root=$NAME`) does not. `export NAME` without a value makes the name unread as well. A segment that ends in `NAME=` before an opening parenthesis (an array) makes its names unread too. So does a value that after reading holds a `$`, a backtick, whitespace or one of `*?[`, starts with `~` or ends in a backslash. A word with an unread name is unusable, as today, and gets today's verdict and today's hint line.
4. **Scope.** An opening parenthesis copies the names, its end drops what was set inside, as `cwd` and `env` do. A segment in a pipe or ended by `&` runs in another shell: a name it sets or changes is unread after it. A segment of its own inside a brace group, `if`, loop or function body sets names for what follows, whether it ran or not.
5. **Order.** The last value set before the use holds, by the text's order.

Every consumer gets the read word from the one walker: the base of `cd`, `-C`, `--git-dir`, `--work-tree`, `GIT_DIR=` and `GIT_WORK_TREE=` prefixes, redirect targets and the write positions of other commands. So the protected-roots rule reads the variable as well: `R=<protected root>; rm $R/x`, green until now, is refused.

## 4. Error direction

- A name that cannot be read errs as today (red from main for the main-checkout rule, green for the protected roots).
- A read value may be wrong in the ways below, and each is named in the module's text as a residual:
  - either way: a variable in single quotes (`'$S'`), which the shell leaves as text, and a name glued to a quoted piece (`"$S"x`, read as `$Sx`), since `tokens` drops the quotes;
  - either way: a value set in a branch that did not run (`false && S=/x`), or changed by a function, `eval` or `source`;
  - green: a folder in the variable that does not exist when `cd` runs, joined by `;`: this is the present rule of the two tracks, which stays: the track where such a `cd` fails still refuses with the door that says to join by `&&`;
  - either way: a name set in a list that a later `&` sends off (`S=/x && true & cd $S`), or on its own line in a group or loop that is piped on;
  - red, as with the literal path today: under a protected root a git command outside the read list (`git -C $R branch --show-current`, `fetch`), and a write after `cd $R; ...; cd -`, `cd $OLDPWD` or `popd`, which the base does not follow (the main-checkout rule the same, from a worktree through `cd $M; ...; cd -`);
  - red: `S=/x # note`, then `cd $S`: the reading that takes a comment for text sees a command after `S=/x`.
  - either way, found by the build review (t-11292CWD): a quoted word that looks like an assignment (`"S=/x"`), a backslash outside quotes (`S=C:\dir`, as in a literal path), a function body and a loop body (read once, where they stand), a name reference, a name the shell sets itself (`PWD`), an `IFS` that splits the value, a name set between backticks or in a loop on either side of a pipe.
  - either way, found by the re-review (t-11300CWD): an empty value outside quotes, which is no word for the shell and an empty word for the hook (`E=; git $E commit`), `${S:=/x}`, `((S=1))`, a name that stands in a variable (`read $N`), a `readonly` name.
- The builder rewrites every sentence that says a variable is not read: in the module's text the header lines on the unread value and on LITERAL paths, "Residuals, named", the green and red residuals of the main-checkout rule (`cd $R`, `git -C $R`, `cd $T && git commit`), and the docstrings of `main_refusal`, `cd_to` and `usable`. Each says: a variable the hook cannot read.
- The hook guards against an agent's accident, not against an adversary; a command written to hide a path is out of its reach, as before.

## 5. What stays

PowerShell (`$S = "..."`) is not read: no refusal of the measured 97 came from it. The environment of the process is not read. The pane rule (`owner-set --by pane`) keeps reading literal words only. `tokens` stands at complexity 19 of 20 and is not touched; the new reading is a function of its own.

## 6. Tests, strongest first

Rows in the present tables of `forge/tests/test_hooks.py` (`test_main_checkout_rule_scratch_clone`, `test_foreign_write_shell`, `test_foreign_write_unread_value`), expected from sections 3 and 4:

1. red before the change: from main, `S=<scratch clone>; cd $S; git checkout -q <sha>` passes;
2. `S=<main>; cd $S && git checkout -b x` from the scratch clone is refused;
3. `S=<scratch>; D=${S}/c; git -C $D commit -qam x` passes; with `D=$(mktemp -d)` it is refused with the hint that names `$D`;
4. `S=<scratch>; S=$(pwd); cd $S; git switch x` is refused (the older value is forgotten);
5. `for S in a b; do`, a new line, `git -C $S commit -qam x`, a new line, `done`, after `S=<scratch>`, is refused;
6. `(S=<scratch>); cd $S; git switch x` is refused; `S=<scratch> git -C $S commit -qam x` is refused;
7. `R=<protected root>; rm $R/x` is refused; `echo x > $R/y` is refused;
8. `S=<scratch>; git -C $SX commit -qam x` is refused; `git -C ${S:-y} commit -qam x` is refused;
9. refused, each a way the older value could stay: `S=<scratch>; if true; then S=<main>; fi; cd $S; git commit -qam x`; the same with `S=<scratch>; S=<main> D=$S; cd $D`, with `S=<main>; S=<scratch> | cat; cd $S`, with ``S=<scratch>; S=`git rev-parse --show-toplevel`; cd $S`` and with `S='<scratch>/a b'; cd $S` (the folder exists);
10. `O='-C <scratch clone>'; git $O commit -qam x` passes, as now.

And the replay, both on one list within the hour: `replay.py vars <files.txt>` in the main checkout before the merge, and `replay.py today <files.txt>` in the builder's worktree. The two print the same rows; a row in one list only is named in the report with its reason. (28.12.2026: 22 of 98.)

## 7. Beside it: pre-push names a missing `docs:` line (F19 of the decision table)

A commit on product code owes a `docs:` line or a page (`product_docs.py changes` judges it). Nothing reads it before the push, and after the push the message can no longer be changed: 3 misses of 16 on pull request 344. So `forge/hooks/git/pre-push`, after `ci.py` passed, runs `product_docs.py changes --since <the base ci.py was given> --ref <the pushed commit>` for each pushed branch head and prints its lines that begin with `miss:`, with the two-blank lines under each, and after them one line: `docs: a warning, nothing is refused; change the message before the push reaches a pull request`. It never refuses: a failure of the command, no base, or an exit other than 0 prints `docs: not judged: <the first line of the reason>`, and the push goes on. No miss: it prints nothing. It has a time limit of 30 s; the command takes about a second (measured on 28.12.2026: 0.7 s).

Tests in the present pre-push tables: a pushed commit on product code without the line: the miss is printed and the exit stays 0; with the line: nothing; a command that fails: `not judged`, exit 0; a push that `ci.py` refused: the command is not run.
