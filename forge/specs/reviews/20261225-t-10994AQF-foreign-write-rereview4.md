VERDICT: fit_with_fixes. Blocking findings: 0.

mono: fit -- true by construction for the text after a `#`: the plain reading gives 4c3c72f1's events in all 36,180 comparisons, and every caller takes a real union
rows: fit_with_fixes -- all rows stand and the probes are killed, but T3, T4 and T8 no longer guard comment_end (finding 2)
names: fit_with_fixes -- both costs and the empty `<()` are named, NESTED is gone; one old form lost its name and one cost is missing (finding 1)
inv: fit -- 0 commands that change main were refused at 4c3c72f1 and pass now; those refused only at d1848f6e are in named forms, three of them only through the general sentence (finding 1)
roots: fit -- no target of d1848f6e or 4c3c72f1 is missing at the new head in 24,000 comparisons; 6,069 are missing at 7a5c23e4
safety: fit -- errs red; the cost is back near the level before the card for commands with a real comment, and well below it overall

Notation: M = main checkout (a throwaway clone), W = a linked worktree, D = another existing directory, CI = `git commit --allow-empty -m x`. Heads are always in the order d1848f6e, 4c3c72f1, 7a5c23e4, 69bf582f; `c` = refused, `0` = passes. "Real" = run by bash, M compared before and after.

## Is the mono claim true by construction?

Yes, for the text after a `#`.

- **The plain reading is the 4c3c72f1 reading.** With plain=True, comment_end returns None on its first line, so the one branch added to tokens() since 4c3c72f1 never fires. The rest of tokens() and events() is unchanged since then.
- **The callers take a real union.** targets() collects both passes in one list and judge() checks all of it. main_rule() and pane_road() return early only on a refusal, never on a pass. tracks() builds its stack, env and shells anew on each call, so the passes share no state.
- **Where it could fail:**
  - The walker (tracks, step, join, pop) and the path-pattern rule also changed since 4c3c72f1. A command can pass now for that reason, with or without a `#`. The fuzz found 25 such commands; all were run and none changes M.
  - An exception in the first pass would skip the second, because the hook passes on its own error. I found no input that raises only there: about 30,000 commands ran without one.

## Findings

**1. Docstring: one form that errs green lost its name, and one cost is not named. foreign_write.py, module docstring. Fix before merge; does not block.**

(a) Round 5 removed "a comment with a backtick after a quoted one". That form still passes. Here the comment's own `cd` is taken for a command by both readings:

| command, from M | real | d1848f6e | 4c3c72f1 | 7a5c23e4 | 69bf582f |
|---|---|---|---|---|---|
| ``echo '`' # `; cd D`` newline `CI` | commits | c | 0 | 0 | 0 |
| ``# don`t`` newline ``true # `; cd D`` newline `CI` | commits | c | 0 | 0 | 0 |
| `echo \${ # ; cd D` newline `CI` | commits | c | 0 | 0 | 0 |

Why this is not a blocker: the docstring says "a command that both readings get wrong ... still passes", and these are such commands. But its example shows hidden text, not a comment read as a command. If you hold that a general sentence does not name a form, the first row meets your blocker definition. **That reading is yours to decide**; the text below settles it either way. d1848f6e refused them only because it refused any commit from M after a cd to a plain directory (`cd D; CI`, which is safe, is `c` there too).

(b) The cost sentence names only a comment after a cd. From M, a comment's words are also read as arguments or commands: `git add a.py # not . or sub` and `git status # note; git commit -m x` are safe and refused (c, c, 0, c).

Fix, in the docstring source (the double backslash is needed, the docstring is not raw). After "`[[ a =~ (a| #b) ]]; git commit`) still passes." add:

```
So does a commit from main after a comment whose own cd both readings take for a command: a backtick in the comment after
an odd one (``echo '`' # `; cd P``), or `\\${` before it (`echo \\${ # ; cd P`).
```

After "is refused, as before the card." of the `cd <worktree> # note` sentence add:

```
So is a git command in main whose comment holds a broad path or a `;` and a commit (`git add a.py # not .`).
```

**2. Tests: T3, T4 and T8 no longer guard what they were written for. test_hooks.py, test_main_checkout_rule_tree_not_there. Fix before merge; does not block.** Both readings are now judged for every `#`, and the plain one alone refuses these rows. No change inside comment_end can turn them red. The commit message says "T2 is cut (T8 holds its guard)"; that is no longer so. Measured with each reading forced alone:

| row | skip only | plain only |
|---|---|---|
| T3 `echo a\ #b; CI` | c | c |
| T4 ``echo `true # x`; CI`` | c | c |
| T8 `echo ${V:-"a" #}; CI` | 0 | c |
| `# don't` newline, then T3 | c | 0 |
| `# don't` newline, then T4 | c | 0 |
| `# don't` newline `echo ${V:- #}; CI` (the old T2) | c | 0 |

The last three really commit, and are refused at the new head by the skipping reading alone, so they do guard after_escaped, ticked and IN_BRACES. Fix: replace the commands of the three rows, want `c` unchanged, no new row:

```
(r, "# don't\necho a\\ #b; " + ci, "c"), (r, "# don't\necho `true # x`; " + ci, "c"),  # T3, T4
(r, "# don't\necho ${V:- #}; " + ci, "c")  # T8
```

T1 and T11-T14 still guard the plain reading.

## The builder's named residual

`# don't` newline `[[ a =~ (a| #b) ]]; CI` commits and passes at all four heads, d1848f6e and 4c3c72f1 included. The same line before `rm -rf <root>/d` deletes and also passes at all four. It is an older gap, not a regression, and is named. A more everyday member: `# don't` newline `X="$(echo "a # b")"; CI`, same answers. For the work-list record of the older parser gaps, not for this card.

## What a refusal for nothing costs now

| sample | d1848f6e | 4c3c72f1 | 7a5c23e4 | 69bf582f |
|---|---|---|---|---|
| matrix.py, 182 commands | 62 | 19 | 12 | 13 |
| earlier critics' samples, 197 commands | 25 | 19 | 6 | 18 |
| both, safe commands with a `#` (21) | 17 | 15 | 2 | 15 |
| my everyday comment forms, safe (21) | 5 | 4 | 0 | 4 |

The everyday case is `cd W # note` newline `CI`. These stay free: `cd W && CI # note`, a comment on its own line, `git -C W commit ... # note`, and `-m "fix #12"`. Each refusal names its door.

Time: main_rule plus targets on 100 KB of comment lines takes 0.88 s (0.87 s at 7a5c23e4, 0.08 s at 4c3c72f1); 20 broad commits from a worktree with comments take 0.36 s against 0.18 s.

## Seam and class notes

class completeness: walked both directions of a wrong comment boundary (text hidden, comment read as a command) over quotes, backticks, `${`, `[[ ]]`, `(( ))`, subscripts, extglob, heredocs, `<()`; left over: finding 1 (a)
similar: confirmed -- targets, main_rule and pane_road all loop over readings()
one road: fit -- no language, project or case name
factory node: none -- a forge hook
otherwise: fit -- no list of marks is left; any `#` gets both readings
VARIETY: fit -- a refusal costs one call and names a door
architecture: AR-27 is touched and named in the commit
DUPLICATION AND CONSISTENCY: none found -- grep for NESTED at the new head gives 0 hits (4 at 7a5c23e4, the control); dispatch.py and retro.py call events() with the default reading, as before
CODE QUALITY: fit -- the diff removes a regex and adds no function
tests: fit_with_fixes -- finding 2
ratchet raises: none in the diff (two files); no CI run was read, `gh run list` for the branch printed nothing

## Trail

- Head 69bf582f, `git status --porcelain` empty before and after.
- Builder's DoD selection: `463 passed in 37.58s`. Control run of the two narrow tests: `3 passed in 1.03s`.
- probe 1: readings always `(False,)`, test_main_checkout_rule_tree_not_there: outcome: killed
- probe 2: the same, test_foreign_write_shell: outcome: killed
- probe 3: readings always `(True,)`, test_main_checkout_rule_tree_not_there: outcome: killed
- All by `forge/tools/mutate_once.py --root /home/user/wt/t-10994AQF`; the hook's sha256 starts 10e1fe72c601 before and after. Finding 2 used no file change: hookp.py replaces readings() in memory.
- matrix.py, "changes M but passes": 16, 46, 24, 24. Of the 24, 13 were refused at d1848f6e, all in named forms; none was refused at 4c3c72f1.
- Samples (q5.py, q3.py): 24, 52, 44, 28. Of the 28, 18 were refused at d1848f6e, none at 4c3c72f1. One of them is the first row of finding 1. `cd "$(dirname "<M>/a # b")"; CI` does the same without a `#`; I read it as the named "variable" form.
- Fuzz. "Plain differs" compares the events of the plain reading with 4c3c72f1's, for Bash and PowerShell:

| corpus | commands | plain differs | refused at 4c3c72f1, passes now: all run | of these change M | refused at d1848f6e, passes now: run / all | change M |
|---|---|---|---|---|---|---|
| characters | 6003 | 0 of 12006 | 0 | 0 | 0 / 0 | 0 |
| constructs | 2095 | 0 of 4190 | 0 | 0 | 174 / 174 | 3 |
| cd forms | 4993 | 0 of 9986 | 18 | 0 | 200 / 1781 | 2 |
| both mixed (new) | 4999 | 0 of 9998 | 7 | 0 | 200 / 2754 | 9 |

- The 14 that change M: 13 through a skipped or failed cd to an existing directory (`true || cd D && CI`), 1 through `$'...'`; both are named.
- Positive control, the same runs against 7a5c23e4: of the commands refused at 4c3c72f1 that pass there, 181 of 300 run (constructs) and 66 of 200 (mixed) change M.
- Protected roots: 11 earlier commands, all refused now, 8 of them passing at 7a5c23e4 (one of the 8, a real comment, deletes nothing); 7 new ones; rootsfuzz.py, 12,000 commands in both shells, gives the counts of the `roots` line.
- Not done: PowerShell is not installed, so its commands were only parsed, not run. The d1848f6e differences of the last two corpora were sampled, not all run.
- Read: the header, the third re-review, the fix diff, foreign_write.py whole, its diff from 4c3c72f1, the changed rows, the round-5 builder dispatch, the earlier critics' scripts.
- Scripts and outputs: `/tmp/claude-0/s/045743435767/scratchpad/t-10994AQF-c5` (run.py, o_*.txt, m.txt, m7.txt, resid.py, roots5.py, rootsfuzz.py, guards.py, cost.py).
