# Plan review: `foreign_write.py` reads a variable (t-11279CWD)

section 3, the model: blocker -- R1, R2, R3: read word for word it lets commits into main pass that are refused today
section 4, error direction: fit_with_fixes -- R6, R7: one residual has the wrong direction, four are not named
section 5, what stays: fit_with_fixes -- R7, R8
section 6, tests and acceptance: blocker -- R4, R5: row 5 cannot come out as written; the replay already prints 22
section 1, the premise: fit_with_fixes -- R9; 78, 91 and 21 of 97 reproduce
failure_class: spec
architecture, seams, one road: fit -- one walker feeds both rules; `tokens` and `events` untouched; no project name enters
VARIETY, otherwise: blocker -- R2: a way of setting that the text does not list keeps the older value
class completeness: ways to set, shapes of a value, scope, both rules, the hint, the pane rule walked
duplication: none found: no reader of shell variables in `forge/hooks` but `parse` and `tracks` (read whole)
code quality: fit -- `tokens` 19 and `tracks` 12 of 20 confirmed; the reading needs two or three small functions
test volume: fit -- estimate 16 test lines against 40 code lines; the branch is not cut and adds none
readers: fit_with_fixes -- R7; base 40af44cc1 is not origin/main (d4c4a335f), the hook and its tests are equal in both
probe: none -- plan gate; a prototype in memory instead (Trail)
replacement texts: R1-R9 re-read; not re-read: none

The direction is right: with the fixes below the same rows stay refused as in the measurement. "Main" is C:/QAFactory/forge2-repo, W a linked worktree, T a scratch folder; each command starts in main, `ci` is `git commit -qam x`. "Today c" means refused by letter c.

## Findings

**R1. Blocks. Section 3, points 1 and 4 contradict each other.** Point 4: a brace group, `if`, a loop body set names. Point 1: only a segment of nothing but `NAME=value` sets. In `then S=x`, `{ S=x`, `do S=x`, `else S=x` the first word is a shell word, so point 1 sets nothing and the older value stays.
`S=T; if true; then S=<main>; fi; cd $S; ci`: today c, by the text passes, Bash commits into main. The same with `{ S=<main>; }`. Fix: the text under R3.

**R2. Blocks. Section 3, point 3: the list of what forgets a name is open, and what it lacks passes.** Each of these is refused today and passes by the text, while Bash has S = main:

- `S=C:/QAFactory; S+=/forge2-repo; cd $S; ci` (3 of the 98 refused commands hold a `+=`)
- ``S=T; S=`git rev-parse --show-toplevel`; cd $S; ci``: `tokens` cuts at the blank, so it looks like a prefix and a command
- `S=T; declare S=<main>; cd $S; ci`; the same with `readonly`, `printf -v S`
- `S=T; while read -r S; do`, new line, `git -C $S commit`: the head is `while`, not `read`

Fix: one rule instead of a list, under R3.

**R3. Blocks. Section 3, points 1, 2, 4: order, another shell, shape of a value.**

- Order in one segment. `S=T; S=<main> D=$S; cd $D; ci`: Bash reads left to right (`A=1 B=$A` gives B=1), "a word of a later segment" gives D=T: passes. In `export A=1 B=$A` Bash does use the older A.
- Another shell. `S=<main>; S=T | cat; cd $S; ci`, and with `&`: Bash keeps main, the text takes T: passes. `step` knows this for `cd`.
- Shape. `S='T/a b'; cd $S; ci`: Bash splits, `cd` fails, main is committed; the text passes it. The other way, `O='-C W'; git $O commit -qam x` is safe and passes today; by the text it is newly refused.

Fix, replacing points 1 to 4 of section 3:

> 1. **Set.** A segment whose words are all `NAME=value` sets each name, left to right, each value read with the names set before it, in the same segment too. The `NAME=value` arguments of `export` set their names as well, every value read with the names as they stood before the segment. A name set so serves the reading of `$NAME` only: `GIT_DIR=x` on its own is not exported and names no repository.
> 2. **Read.** In a word of a later segment `$NAME` and `${NAME}` become the value when the name is set. Nothing else of the `$` family is read: `${NAME:-x}`, `${NAME%x}`, `$1`, `$(...)`, `$((...))` stay in the word as they are. `$NAMEX` is another name.
> 3. **Unread.** This is the otherwise of the model. Any segment that point 1 does not name and that holds a word `NAME`, or a word that starts with `NAME=`, `NAME+=` or `NAME[`, makes that name unread: an older value is forgotten. So `for NAME in`, `while read -r NAME`, `unset NAME`, `declare NAME=x`, `printf -v NAME`, `NAME+=x`, `then NAME=x`, `{ NAME=x`, `NAME=x command` and a backtick value that `tokens` cut at a blank need no list. A segment that ends in `NAME=` before an opening parenthesis (an array) makes its names unread too. So does a value that after reading holds a `$`, a backtick, whitespace or one of `*?[`, starts with `~` or ends in a backslash. A word with an unread name is unusable, as today, and gets today's verdict and today's hint line.
> 4. **Scope.** An opening parenthesis copies the names, its end drops what was set inside, as `cwd` and `env` do. A segment in a pipe or ended by `&` runs in another shell: a name it sets or changes is unread after it. A segment of its own inside a brace group, `if`, loop or function body sets names for what follows, whether it ran or not.

Point 5 stays. In the prototype this text refuses every command of R1 to R3 that is refused today, passes `git $O`, and leaves the same 22 rows of the replay.

**R4. Blocks. Section 6, row 5.** `for S in a b; do git -C $S commit -qam x; done` passes today and by the text: the head of its segment is `do`, a residual the module names ("a shell word before the command"). The row can go green only by a change outside this spec. Fix:

> 5. `for S in a b; do`, a new line, `git -C $S commit -qam x`, a new line, `done`, after `S=<scratch>`, is refused;

And add after row 8, all from main:

> 9. refused, each a way the older value could stay: `S=<scratch>; if true; then S=<main>; fi; cd $S; git commit -qam x`; the same with `S=<scratch>; S=<main> D=$S; cd $D`, with `S=<main>; S=<scratch> | cat; cd $S`, with ``S=<scratch>; S=`git rev-parse --show-toplevel`; cd $S`` and with `S='<scratch>/a b'; cd $S` (the folder exists);
> 10. `O='-C <scratch clone>'; git $O commit -qam x` passes, as now.

If the volume rule bites, cut row 10 first, then the second half of row 8.

**R5. Blocks. Section 6, the replay.** The transcripts are live: the same list now gives `today 92 of 98`, `vars 22 of 98`. The new row is 28.12 01:28, a `git add` of a folder in main, refused rightly. "At most 21 of 97" is missed by a correct hook, and a hook that refuses nothing meets it. Fix:

> And the replay, both on one list within the hour: `replay.py vars <files.txt>` in the main checkout before the merge, and `replay.py today <files.txt>` in the builder's worktree. The two print the same rows; a row in one list only is named in the report with its reason. (28.12.2026: 22 of 98.)

**R6. Does not block. Section 4, single quotes.** Not only red: `S=T; cd '$S'; ci` is refused today and will pass, though Bash fails the `cd` ("$S: No such file or directory") and commits into main. Fix for that line:

> - either way: a variable in single quotes (`'$S'`), which the shell leaves as text, and a name glued to a quoted piece (`"$S"x`, read as `$Sx`), since `tokens` drops the quotes;

**R7. Does not block. Section 4: residuals not named, sentences that become false.** Add:

> - either way: a name set in a list that a later `&` sends off (`S=/x && true & cd $S`), or on its own line in a group or loop that is piped on;
> - red, as with the literal path today: under a protected root a git command outside the read list (`git -C $R branch --show-current`, `fetch`), and a write after `cd $R; ...; cd -`, `cd $OLDPWD` or `popd`, which the base does not follow (the main-checkout rule the same, from a worktree through `cd $M; ...; cd -`);
> - red: `S=/x # note`, then `cd $S`: the reading that takes a comment for text sees a command after `S=/x`.
>
> The builder rewrites every sentence that says a variable is not read: in the module's text the header lines on the unread value and on LITERAL paths, "Residuals, named", the green and red residuals of the main-checkout rule (`cd $R`, `git -C $R`, `cd $T && git commit`), and the docstrings of `main_refusal`, `cd_to` and `usable`. Each says: a variable the hook cannot read.

**R8. Does not block. Section 5.** `pane_road` walks `events` itself, not `tracks`. Add: "The pane rule (`owner-set --by pane`) keeps reading literal words only."

**R9. Does not block. Section 1, "they are the kind the rule is for".** Six of the 21 aim at a scratch folder or a worktree: 23.12 10:17 and 10:33, 25.12 01:52 and 02:08, 26.12 16:32 and 22:45. Causes: a folder the command makes, one gone by now, a loop variable. Fix:

> 21 of the 97 stay refused: 15 are writes in the main checkout, 6 aim at a folder the command itself makes, a folder gone since, or one named by a loop variable.

## The four edges

1. **Is section 3 true for Bash?** Point 1: the prefix yes (`S=old; S=new printf '%s' "$S"` prints old), order within a segment no (R3). Point 2 yes. Point 3 incomplete (R2). Point 4: parentheses yes; pipe and `&` missing (R3); shell words against point 1 (R1). Point 5 yes outside pipes, `&` and branches not run.
2. **What would pass though it writes to main?** The commands of R1 to R3 and R6. In the recorded commands none was found: over the 98 the literal and the fixed text leave the same rows.
3. **What safe command would the protected roots newly refuse?** The forms in R7, each refused today with a literal path. In about 8,740 recorded Bash commands that set and use a variable: none newly refused.
4. **Is a word of the measured commands undecided?** By kind yes: `+=` (3 rows), a set after a shell word (1), two sets in one segment (30). None changes a verdict.

## Spot-checks

- 97: the 98 rows less the one of 01:28, which both variants refuse: 91 and 21. By class 34 + 37 + 7 = 78.
- "No refusal came from PowerShell": all 98 belong to the Bash tool.
- Main-checkout rule over the same recorded commands: 123 newly pass; 58 newly refused only because the scan counts removed folders as there. With the real folders 2 remain, both in a scratch worktree whose repository is gone. An earlier pass on a loaded machine gave 200 and 38; I did not find why, two later passes agree.
- Not checked: the 45 rows "read by eye"; the replay variants with `mkdir` and `clone`.

## Trail

Read whole: the spec, README.md, replay.py, refusals.py, foreign_write.py; in part test_hooks.py (425-512, 1800-2035), TESTING.md, the sweep decisions. Run: `replay.py today` and `vars` with fw_files.txt; Bash probes by `echo` and `printf`; `pytest forge/tests/test_hooks.py -k "main_checkout_rule_scratch_clone or foreign_write_shell or unread_value"`: 4 passed. The prototype (proto.py: `lit` the spec's text, `gen` the text of R3) replaces `tracks` in memory; its scripts and outputs (cases.py, more.py, rep.py, scan2.py, tail.py) are in C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11279CWD-1. No git write was run in the main checkout.

blocker
