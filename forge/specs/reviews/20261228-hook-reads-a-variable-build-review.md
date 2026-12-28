# Build review: the hook reads a variable, pre-push names a missing `docs:` line (t-11292CWD)

Reviewed: branch w/t-11286CWD, head 2308083eb, against main (merge base 5c9a9f1d7).

section 3 point 1, set: fit -- order inside a segment, `export` with a value and `D=$S` agree with Bash
section 3 point 2, read: blocker -- F1: a prefix of the same command gets the older value
section 3 point 3, unread: blocker -- F2: a name glued to an option keeps its older value; F4: a value with one `~`
section 3 point 4, scope: fit_with_fixes -- parenthesis, pipe on both sides, `|&` and `&` right; F5: `&` has no test row
section 3 point 5, order: fit_with_fixes -- the last value by the text holds; F3 names what that costs
section 4, error direction and the module's sentences: blocker -- F3: nine ways into main that no residual names
section 5, what stays: fit -- PowerShell, the environment and `pane_road` are not read; `tokens` untouched
section 6, tests and replay: fit_with_fixes -- all ten rows stand; both replays 22 of 98 with the same rows; F4, F5 add rows
section 7, pre-push: fit -- never refuses; base, twice-pushed head, new branch, delete and tag right
tests: fit_with_fixes -- one probe killed, one survived (F5); 48 nonblank test lines added against 108 of code
failure_class: spec -- F1, F2 and F3 follow the spec's words; only F4 departs from them
architecture: fit -- one walker feeds both rules; no AR-n reader is starved; the commits name no AR-n, none is touched
VARIETY, otherwise: blocker -- a case tried at each choice (table below); F1 and F2 pass an unknown as known
one road, factory node: fit -- no project or case name in the mechanism; no factory file touched
DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- F8: `SHELL_USE` in dispatch.py is the same pattern
CODE QUALITY (Q7): fit -- no new function over 60 lines or 3 levels, no dead branch
ratchets: fit -- no baseline row added or raised in the diff
hygiene: fit -- LF kept, as before
class completeness: ways to set, value shapes, scope, order, quotes, other shells, both rules, the hint, retro.py and dispatch.py walked
replacement texts: F1-F6 applied in a scratch clone, run and re-read; not run: F7, F8

## Findings

Every command starts in main; T is a scratch repository, M the main checkout, `ci` is `git commit -qam x`. "Hole" means: Bash runs the commit in M, the base refuses it (c), the branch passes it. Bash's side was measured with `git` replaced by a printing function.

The exact text of F1 to F6, code, module text and test rows, is one patch; `git apply --check` passes on the branch:
`C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11292CWD-1/fix.patch` (sha256 1ee9e11f...ce97d). With it: 60 passed for `-k "main_checkout or foreign_write or doors_fit"`, and the replay prints the same 22 rows.

**F1. Blocks. `foreign_write.py:588`, `tracks`: a prefix does not see the prefix before it.**
`S=T; S=M GIT_DIR=$S/.git GIT_WORK_TREE=$S ci` is a hole. Bash reads prefixes left to right (`A=old; A=new B=$A cmd` gives B=new); the walker reads all words with the older names. Fix: a new function, used in `tracks` as `parse(read_words(ev[1], names), cwd, ps, env)`:

```python
def read_words(words, names):
    """The words of a segment read. A leading NAME=value sees the ones before it (Bash: `A=1 B=$A cmd`), so a name an
    earlier one sets stays unread there; the command's own words see the names as they stood."""
    lead = next((i for i, w in enumerate(words) if not ASSIGN.match(w)), len(words))
    own, out = dict(names), []
    for w in words[:lead]:
        out.append(read_word(w, own))
        own.pop(w.partition("=")[0], None)
    return out + [read_word(w, names) for w in words[lead:]]
```

**F2. Blocks. `foreign_write.py:454`, `learn`: a name glued to an option is not seen.**
`S=T; printf -vS %s M; cd $S; ci` is a hole, and so is `read -raS <<< M`. With a blank (`printf -v S`) both are refused. Fix, in place of the loop over `NAMED.match`:

```python
    for w in (w for w in args if w not in sets):
        m, opt = NAMED.match(w), w.partition("[")[0] if w.startswith("-") else ""  # `printf -vS`: the name glued to its option
        for k in [k for k in new if m and k == m.group(1) or opt.endswith(k) and len(opt) > len(k) + 1]:
            del new[k]
```

`git -C $C status; git -C $C commit` still reads `C` twice: a bare `-C` is no glued name.

**F3. Blocks. `foreign_write.py:20-35`: holes that no residual names.** The dispatch makes such a hole a blocker. The code cannot follow these cheaply, so the module's text must name them. Each was run:

| Command | Why |
|---|---|
| `S=M; ls \| while read x; do`, `S=T` on its own line, `done; cd $S; ci` | the text says "piped on"; this loop is piped into |
| `` S=M; X=`true; S=T; echo 1`; cd $S; ci `` | backticks are another shell |
| `S=T; f() {`, lines `cd $S`, `ci`, `}`, then `S=M; f` | a function is read where it stands |
| a loop whose last line is `S=M` and whose first is `cd $S` | a loop body is read once |
| `S=M; "S=T"; cd $S; ci` | a quoted word is no assignment |
| `S=C:\dir` without quotes, `cd $S; ci` | Bash drops the backslashes; the literal `cd C:\dir; ci` passes at the base too |
| `IFS=:; S=T; cd $S; ci` | the value splits, `cd` fails |
| `declare -n R=S; R=M`; `PWD=T; cd .; cd $PWD` | a name reference; a name the shell sets |

Fix: the "Variables" paragraph of the patch. It groups the residuals by cause: quotes, order of the text, a change not seen, another shell. It also corrects four sentences: a bare NAME after `export` makes the name unread (the builder's reading, not written there); "today's verdict and today's hint" goes stale once merged; "(the shell leaves it as text)" is untrue for `\\$S`; the new rules of F1 and F2 are stated.
For the backslash there is another way: make any value with a backslash unread. I tried it. The 22 rows stay, but a correct `S="C:\dir"` is then refused as today, and on Windows the test rows need slash paths. I propose the residual; the choice is the Lead's.

**F4. Fix before merge. `foreign_write.py:438`: `\A~~` must be `\A~`.** What follows from it: no verdict changes, because a word that starts with `~` is unusable anyway. The hint changes: for `S=~/a; git -C $S commit` it names `~/a`, which stands in the command only as the value; the base names `$S`. The sentence "starts with `~`" is false. The missing row belongs to `test_foreign_write_unread_value`: `("S=~/a; git -C $S commit -qam x", "-C value $S (")`. It is red on the branch and green with the fix.

**F5. Fix before merge. `test_hooks.py:1878`: no row holds `&`.** With `op == "&"` removed from `learn`, `test_main_checkout_rule_scratch_clone` still passes. Then `S=M; S=T & cd $S; ci` would be a hole. Rows to add in that table, all in the patch: `S=M; S=T & cd $S; ci` refused; `printf -vS` refused (F2); the prefix command refused (F1); `E=; git commit -qm x -- a.py $E` passes (F6).

**F6. Fix before merge. `foreign_write.py:652` and `:691`: an empty value is a broad path.** `E=; git add a.py $E` and `E=; git commit -qm x -- a.py $E` pass at the base and are refused by the branch, because the empty word joins to the tree itself. No residual names it. Fix: `broad` answers `bool(p) and (...)`, and `commit_letter` drops empty words from the list, so `git commit -m x -- $E` with nothing else is still refused, rightly: Bash commits the whole index there.

**F7. Fix before merge, outside the owns. `forge/tools/retro.py:33`: a reader changed and nothing says so.** `retro.py::programs` now sees values. This is better: over the 111 transcripts of the list, from 27.12 on, 48 destructive lines become 37, and the largest file goes from 43 to 31. No filed retro window starts on or after 28.12, so no recount changes. Two effects need a sentence:
- a detail line shows the value where it showed `$NAME`. After `=`, `://` and `$(` it is still cut, and I found no working form of a token that is not. `U=u:tok@h/r; git push -f $U` prints `u:tok@h/r`, but that is no working address;
- `S=/tmp/x; rm -rf $S` is no longer counted, so a wrongly read value is a silent miss.

Fix, after "one detail line each; never a refusal." in the docstring:
> A variable set in the same Bash command is read by that reader (foreign_write.py, Variables): its value stands in the line, and a value read wrongly can hide a removal.

**F8. Fix before merge, outside the owns. `forge/tools/dispatch.py:685`: `SHELL_USE` is the pattern of `USE`.** `runs_new` reads `$NAME` over the whole text, so the walker is not its tool, but the pattern need not stand twice. Fix: delete line 685 and write `fw.USE.sub(` for `SHELL_USE.sub(` at lines 761 and 764. `runs_new` turns every backslash into a slash first, so the lookbehind changes nothing there. If the Lead leaves dispatch.py alone, this is a node, not a remark.

## Seam and class notes

- **Readers of `tracks`, `walk`, `targets`:** `targets`, `main_rule`, `unread` and `retro.py::programs`. `codex_hook.py` calls `body`. `store_tools`, `script_args` and `pane_road` read `events` and stay literal.
- **`run_steps`:** it keeps the text of a green step only when a line starts with WARN. So `WARN: docs:` is needed; the other green steps are unchanged.
- **Protected roots:** ten commands compared. New refusals are only those the spec wants or names (`branch --show-current`, `fetch`). `git -C $R log` and `cat $R/x > /tmp/y` pass.

| Choice | Case it does not name | End |
|---|---|---|
| what sets a name | `mapfile -t S`, `read -r S` from a heredoc, `S=(M)`, `S+=`, `printf -v 'S[0]'`, `eval S=M` | refused, as at the base |
| what sets a name | `printf -vS`, `read -raS` | hole, F2 |
| shape of a value | empty | new red, F6 |
| scope | `cat <(S=T; echo)`, `echo a \|`, new line, `S=T` | refused |
| docs step | tool absent, unknown base, unknown head, no base, time limit | one `not judged` line, the push goes on |

## Spot-checks

- The builder's four readings: `\$NAME` not read: right. `export NAME` unread: safe, red. In a clean tree every head gets HEAD's base: it is the base `ci.py` was given, as section 7 says. `((S=1))` keeps the older value: a named hole, and `cd 1` fails in Bash.
- Section 7 on real data: this branch 1.2 s, no line; 60 landings of main 5.8 s, misses printed.
- Heads given to the docs step: one commit pushed to two branches, one entry; a delete, no act at all; a tag, none; a dirty tree, each head with its own base.
- The changed assertion of `test_pre_push_dirty_main_judges_a_clean_head` (`judged:` to `judged: pushed`) is right: `docs: not judged:` holds the older text.
- Not checked: the whole of `test_hooks.py` (the builder's 108 passed); CI. The branch is not on origin and has no pull request, so the ratchets have no CI run. **Request:** a draft pull request after the fix round. I did not see the builder's `similar:` and `friction:` lines; if `similar:` does not name dispatch.py::SHELL_USE, it is incomplete.

## Trail

Read: the spec, the plan review, the diff whole, foreign_write.py and pre-push whole, `run_steps` and `guard` of _io.py, retro.py 180-235 and 300-620, dispatch.py 672-790, product_docs.py `changes` and what it calls, replay.py, TESTING.md 1-40.

Run, one process at a time:
- `replay.py vars` in main: `vars 22 of 98`; `replay.py today` in the worktree: `today 22 of 98`; `diff` of the rows is empty.
- `cmp.py r1.py`, `cmp.py r2.py` (base, branch and Bash side by side, 74 commands), `hint.py`, `ret.py`, `pp.py`, in the scratch folder.
- control: `pytest forge/tests/test_hooks.py -k "main_checkout_rule_scratch_clone or foreign_write_shell or unread_value or docs_warning or docs_limit or dirty_main_judges"`: 7 passed in 70 s, in a clean tree.
- probe 1, `op == "&"` dropped in `learn`: `outcome: survived` (F5).
- probe 2, `new.pop(m.group(1), None)` made `pass`: `outcome: killed`, by the row `for S in a b; do`.
- probe 3, on pre-push: `outcome: invalid`, the runner takes only .py files; not repeated.
- the patch in a scratch clone: 60 passed; its new rows on the branch's hook: 2 failed, at the `printf -vS` row and at the `~/a` hint row.

The worktree is clean after the probes. No git write was run in the main checkout; one `git checkout -- .` meant for my scratch clone was refused by main's hook, because it stood behind a variable, and I used a byte copy instead.

blocker
