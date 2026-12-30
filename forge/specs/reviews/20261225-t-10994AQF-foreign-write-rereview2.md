# Second re-review t-10994AQF: foreign_write.py, main-checkout rule (L-642XKW), fix diff 4c3c72f1..e0613acd

verdict: blocker -- findings 1-6 are fixed as worded, but the comment reader takes a `#` inside nested quotes or `${...}` for a comment and hides the rest of the line, commit included. 4c3c72f1 refused these. failure_class: spec (the second review's comment rule did not mention nested quotes). One small code fix, tested below.

1: fit -- fixed: `cd -`, popd and chdir are followed in both shells; S1 and S2 present
2: fit -- fixed: `&` returns both shells to the head of the list; also after a pipe, `||`, `2>&1 &`, `&>f &`, `(a; b) &`
3: blocker -- 3 is fixed (S11, S12 pass, S13, S14 refuse). 3b as worded is fixed (S5-S8), but it opened finding A
4: fit -- fixed: a pattern is judged as itself for every form finding 4 lists. Not covered, and not before either: `cd ../m* && git checkout side` (finding C)
5: fit -- fixed: bare pushd, `-n`, bare Push-Location
6: fit_with_fixes -- every form finding 6 lists is named; more forms are owed (finding C)
inv: blocker -- (i) broken by finding A; (ii) table below: six forms not named
dev: fit_with_fixes -- all six right in real bash; none has a row; rows T2-T7, T9, T10 owed (finding B)
roots: blocker -- the two asked behaviours are right, but finding A also opens the protected roots; rows U1-U3 owed
resid: fit_with_fixes -- green and red forms missing from the docstrings (finding C)
safety: blocker -- finding A only; nothing else new reaches main

Notation as in the second review: M main, X its parent, P a plain directory, W a linked worktree, CI = `git commit --allow-empty -m x`. "Real" = run by bash in a throwaway world, M compared before and after.

## Findings

**A. A `#` that is text is read as a comment. Blocks. Surface: comment_end (foreign_write.py:137-149), called from tokens:180.** The tokenizer does not nest quotes: in `"$(echo "a # b")"` the second `"` closes the first, so `# b")"; CI` looks like a comment. All of these, from M, really commit, were refused at d1848f6e and at 4c3c72f1, and pass at e0613acd:

   - `X="$(echo "a # b")"; CI`, `X="$(printf "fix # 12")"; CI`, and the same with backticks inside double quotes
   - `X="$(cat <<'EOF'` newline `say "a # b"` newline `EOF` newline `)"` newline `CI`: the usual way a message or PR body is built, so likely in practice
   - `echo ${V:-"a" #}; CI`, `echo ${V:-${W} #}; CI`, `echo "${V:-"a #b"}"; CI`, `${V:-\} #}`, a line break inside `${...}`. The docstring names the first two, but line (i) has no exception for named forms
   - a lone CR: `echo a<CR>#b; CI`

   Protected roots, same cause: `X="$(echo "a # b")"; rm -rf <root>/d` is refused at d1848f6e and passes now. So does a PowerShell here-string with two apostrophes and a `#` between them, followed by `Remove-Item <root>/x` (by the hook only, PowerShell not run). pane_road reads the same tokens.

   Fix: where a `#` may be text, judge both readings, and either one refuses. `readings(cmd)` returns "comments skipped", plus "comments read, as at 4c3c72f1" when the command holds `#` and one of: `${`, a `$(` or backtick after a double quote, `@"`/`@'`, a lone CR. targets, main_rule and pane_road loop over it; `plain` is passed down through tracks, walk, events and tokens to comment_end. dispatch.py and retro.py keep the default reading. For these commands nothing refused at 4c3c72f1 because of the text after a `#` can pass.
   Cost: in such a command a real comment after a cd errs red, `X="$(date)"; cd W # note` newline `CI`, as at 4c3c72f1; `rm x # <root>` too. Both are named in the new docstring.

**B. Rows owed. Fix before merge.** Both mutants survived: `-n` ignored in pop, and the escape and brace guards removed from comment_end. Rows below.

**C. Docstrings. Fix before merge.** Green forms not named: the six marked "no" in the table, plus, green at d1848f6e as well, checkout of a commit in a pattern and `((1<<2))`. Red forms not named: from W, `cd M && git status; cd -; CI` (also pushd/popd), because the base does not follow the return; from M, `cd $T && CI` and `do cd P/d; ...`. Exact text is in the diff.

## inv, part (ii)

Changes M, passes at e0613acd, refused at d1848f6e; from the 182 commands, my 139 and the fuzz run. Finding A is left out.

| form | named |
|---|---|
| `R=M; cd $R`, `git -C $R`; `cd M && pushd $D && cd P && popd` | yes, a variable |
| `false && cd P`, `test -d P \|\| cd P`, `cd M \|\| cd P`, `rm -rf P/d; cd P/d`, `cd P P/d` | yes, skipped or fails |
| symlink made by the call | yes |
| `command`, `time`, `builtin`, `eval` before cd | yes, a wrapper head |
| `{ cd M; CI; }`, `if cd M; then`, `f() { cd M; }; f` | yes, shell word |
| `cd P && { ...; } &`, `cd P && if ... fi &` | yes, compound before `&` |
| a cd in backticks; `pushd +1` | yes |
| from P: `cd M; mkdir P/k; cd P/k; cd /nonexistent; cd -; CI`, also with the two cds swapped, or `&&` and a final `\|\| cd -` | **no**: one absent cd works and one fails, and neither shell models the mix |
| from P: `(cd M; case a in a) CI;; esac)`, also `$(...)` | **no**: the `)` of the pattern closes the subshell |
| from P: `(cd M; case a in a) true;; esac; CI)` | **no**, same cause |
| from M: `cd P && echo $(case a in a) echo;; esac) & CI` | **no**, same cause |
| from M: a function body on its own lines with `cd P`, never called | **no** |
| from M: ``echo '`' # `; cd P`` newline `CI` | **no**: a backtick in a comment after a quoted one |

By your rule an unnamed form blocks. I propose naming all six, not coding them: each is contrived, and the first would need one shell per combination. The "yes" rows that are not shell words (variable, skipped cd, symlink, `pushd +1`) I did not count as blocking, since your dispatch lists them among the residuals. **The decision is yours.**

## The fix

`/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c3/rows-and-code.diff` (sha256 7ea540d3...) applies to e0613acd: code, docstrings, rows. Hook +38 -20, tests +11 -2.

Rows for test_main_checkout_rule_tree_not_there, all with cwd M:

| row | command | want | at e0613acd | guards |
|---|---|---|---|---|
| T1 | `X="$(echo "a # b")"; CI` | c | 0, red | finding A |
| T8 | `echo ${V:-"a" #}; CI` | c | 0, red | finding A, `${` |
| T3 | `echo a\ #b; CI` | c | green | dev: hash after backslash-space |
| T4 | `` echo `true # x`; CI `` | c | green | dev: hash in backticks |
| T6 | `pushd P; pushd W; popd -n; popd; CI` | c | green | dev: popd -n drops its entry |
| T9 | `pushd P; popd -n; CI` | 0 | green | dev: popd -n does not move; kills probe 1 |
| T5 | `pushd -n M; cd P; popd; CI` | c | green | dev: pushd -n stacks |
| T10 | `pushd -n P; CI` | c | green | finding 5: pushd -n does not move |
| T7 | `pushd P; pushd -; popd; CI` | 0 | green | dev: pushd - stacks |
| T2 | `echo ${V:- #}; CI` | c | green | dev: hash in a brace expansion |

T2 is the weakest: with the fix, T8 covers the same guard. Cut T2 first. The builder's own form for `pushd -`, `pushd M; pushd -; popd; CI`, proves nothing as a row: the base alone refuses it. T7 replaces it.

Rows for SHELL (test_foreign_write_shell):

| row | command | want | at e0613acd |
|---|---|---|---|
| U1 | `# don't` newline `rm -rf <P>/d` | 1 | green (d1848f6e: passes) |
| U2 | `rm C:/work/a # <P>/d` | 0 | green (d1848f6e: refuses) |
| U3 | `X="$(echo "a # b")"; rm -rf <P>/d` | 1 | red |

**The code, docstrings and rows were read against the same question, by running them.**

- Header DoD selection with the fix and all rows, in a clone: `463 passed in 48.78s`.
- 182-command matrix: 24 change M but pass, 12 refused for nothing, the same as e0613acd.
- My 139 commands: the fix changes the verdict only on 11 real commits (now refused) and one safe command (now red, the cost above). None that changes M and was refused at 4c3c72f1 passes.
- Fuzz, 4993 random commands from 28 fragments. Refused at 4c3c72f1 but passing at e0613acd: 303, of which I ran the 120 shortest and 82 really change M. With the fix: 19, all run, none changes M. Refused at d1848f6e but passing with the fix: 220 sampled, 4 change M, each through a skipped cd or popd (named).

The fuzz run and the row-against-mutant table came before the last edit, which changed docstrings only; the test run and both matrices came after it.

## Seam and class notes

class completeness: `#` after a space, tab, CR, vertical tab, line continuation, `;`, `&`, `&&`, `(`, `)`, an escaped character, a closing quote; inside `${...}`, `$((...))`, `$(...)`, backticks, an array, `[[ ]]`, nested quotes, a here-document and its first line, a here-string, `$'...'`. Only finding A errs green against 4c3c72f1. `$'a\'b # c'` is the old named ANSI-C residual.
one road: fit -- no language, project or case name in the mechanism
factory node: none -- a forge hook
otherwise: fit_with_fixes -- an operator the walker does not list ends the hold; an unread word leaves the shells in place; an unsure `#` was guessed, and with the fix both readings are judged
VARIETY: fit -- a refusal costs one call and names a door
architecture: AR-27 touched and named in e0613acd's message
tests: fit_with_fixes -- S1-S14 present with cwd, command and want as given; no duplicate row; one world
DUPLICATION AND CONSISTENCY: none found in the fix diff -- one tokenizer, one walker, `walk` a view of `tracks`; read in the file, no wider grep
CODE QUALITY: fit -- no function over 60 lines or 3 nesting levels
ratchet raises: none in the diff (two files); the ratchet output on CI was not read
builder's `similar:` and `friction:`: not in the dispatch, not checked

Work-list record, as you ruled: add the `)` of a `case` pattern and the mixed absent cds to the older parser gaps.

## Spot-checks and trail

- Header DoD selection rerun at e0613acd: `463 passed in 50.26s`. Matrix rerun: 24 and 12, and 46 and 19 for 4c3c72f1; both match the builder.
- `ci.py --local` was not run on the fix.

probe 1: `if "-n" in c.args or real and` -> `if real and` in pop: outcome: survived (row T9 kills it)
probe 2: `or have or after_escaped or IN_BRACES.search(cmd, 0, i)` -> `or have` in comment_end: outcome: survived (T3 kills the first guard, T2 the second at e0613acd)

Both by `forge/tools/mutate_once.py --root /home/user/wt/t-10994AQF`, test_main_checkout_rule_tree_not_there; `git status --porcelain` empty before and after.

Read: the fix diff, the second review, foreign_write.py whole, test_hooks.py 470-520 and 1880-1961, dispatch.py 669-715. In `/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c3`: `m3.py` with `q3.py` (output `o3b.txt`: real, d1848f6e, 4c3c72f1, e0613acd, fix), `fuzz.py`, `mrows.py` (rows against mutants), `rt.py` (roots), `cl` (the clone with the fix).
