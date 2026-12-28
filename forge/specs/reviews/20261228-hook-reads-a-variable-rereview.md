# Re-review: the hook reads a variable, the fix round (t-11300CWD)

Reviewed: commit a59a5c570 on w/t-11286CWD, the fix round of `20261228-hook-reads-a-variable-build-review.md` (t-11292CWD). The merge under it is not judged.

F1, a prefix sees the earlier one: closed -- `cmp3.py`: before the fix passed, now (c), as Bash runs it in main; probe 1 killed
F2, a name glued to an option: closed, and too wide -- `printf -vS`, `read -raS`, `-vS[0]` refused; N1 is its cost; probe 3 killed
F3, the residuals in the module's text: closed as its text says -- all nine rows of its table stand in the paragraph; N2 adds four of the same kind
F4, a value with one `~`: closed -- the row `S=~/a` of `test_foreign_write_unread_value` passes
F5, a row for `&`: closed -- probe 2, the one that survived last time, is killed
F6, an empty value is no path: closed -- add, commit, restore, both checkout forms: no new refusal; `commit -- $E` alone refused, rightly
F7, the sentence of retro.py: closed -- word for word in the docstring
F8, one pattern: closed -- no `SHELL_USE` in forge (control: `SHELL_VAR`, 2 hits); `runs_new` answers the same on 1807 real commands
fit to the edges (Q1): fit_with_fixes -- N1 is the edge "newly refused more than named"
silent points (Q2): fit -- a name an earlier prefix sets is unread, not guessed: the safe side
seams (Q3): fit -- additive; no reader of `USE`, `learn` or `read_word` outside foreign_write.py but dispatch.py
class completeness (Q4): fit_with_fixes -- ways to set, options, prefixes, empty values, both rules walked; N1, N2
tests (Q5): fit_with_fixes -- three probes killed, each at its own row; N1 lacks a row
DUPLICATION AND CONSISTENCY (Q6): fit -- none found: grepped `SHELL_USE`, `fw.USE`, `read_word`, `learn(` over forge
CODE QUALITY (Q7): fit -- `read_words` 9 lines, one loop; no dead branch
hygiene (Q8): fit -- LF kept; nine JSON reads in test_hooks.py name UTF-8, none left without
ratchets (Q9): fit -- the diff touches no baseline
architecture (Q10): fit -- one walker still feeds both rules; no AR-n named, none touched
role judgment in code (Q11): fit -- none moved
one road, factory node (Q12): fit -- no project, language or case name; no factory file
VARIETY, otherwise: fit_with_fixes -- cases tried: `--root=$S`, `read $N`, `readonly S`, `git $E commit`; N1, N2
module and spec say the same: fit_with_fixes -- N3
replacement texts: N1, N2 applied in a scratch clone, run and re-read; N3 re-read; not re-read: none

## Findings

N1 and N2 are one patch; `git apply --check` passes on the worktree:
`C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11300CWD-1/fix.patch` (sha256 6cf8cbf7...9908e).

**N1. Fix before merge, does not block. `foreign_write.py`, `learn`: every option that ends in the name forgets it, a plain use too.**
The rule compares the end of the raw word, so `--root=$S` ends in `S`. From main, with S a scratch clone:

| Command | before the fix round | now |
|---|---|---|
| `git --git-dir=$S/.git --work-tree=$S status; cd $S; git commit -qam x` | passes | refused (c) |
| `x --basetemp=$WT; cd $WT && git checkout -b x` | passes | refused (b) |
| `git -C $n status --porcelain; cd $n; git commit ...` | passes | refused (c) |
| `R=<protected root>; x --root=$R; rm $R/x` | refused | passes |

Main refuses the first three today, so nothing gets worse than main; the text promises more ("an option with the name glued to it"). The fault came with the last review's own patch. On real calls it is rare: of 7894 distinct Bash commands with a `$` in the transcripts of the replay's list, 11 are read otherwise than before the round, and none of the 11 changes its main-checkout verdict when judged from main.

Fix: only one dash and letters may carry a glued name.

```python
GLUED = re.compile(r"-([A-Za-z]\w*)(?:\[|\Z)", re.A)  # one dash, letters, perhaps a name at the end: `-vS`, `-raS[0]`
...
        m, g = NAMED.match(w), GLUED.match(w)  # g: `printf -vS`, the name glued to its option
        for k in [k for k in new if m and k == m.group(1) or g and k != g.group(1) and g.group(1).endswith(k)]:
```

Row for `test_main_checkout_rule_scratch_clone`, red on a59a5c570 (`assert 'c' == 0`), green with the fix: `(r, "S=%s; git --git-dir=$S/.git --work-tree=$S status; cd $S; %s" % (c, x), 0)`.
What stays, by design: `-am` forgets a name `m`, `-la` a name `a`, `-lR` a name `R`. A list of commands would cure it, and the spec wants none; the patch names it in the text. A bare `-C`, `-m`, `-t` forgets nothing.

**N2. Fix before merge, does not block. The "Variables" paragraph: four ways a value is wrong that it does not name.** Bash was run beside each, with `git` as a printing stub:

| Command | Hook | Bash |
|---|---|---|
| `S=T; N=S; printf -v $N %s M; cd $S; git commit ...` (`export $N=M` the same) | passes; main refuses | in main |
| `S=M`, `readonly S`, `S=T`, `cd $S`, each on its own line, then the commit | passes; main refuses | in main |
| `S=; : ${S:=M}; cd $S; git commit ...`, from T | passes, as main does | in main |
| `E=; git $E commit -qam x`, `$E git commit`, `git checkout $E <branch>`, from main | passes, as main does | in main |

Not a blocker: they are of a cause the paragraph already has ("a change the walker does not see", "quotes"), and none is a form an agent writes by accident often (estimate, not verified). The last one is the rest of F6: an empty value outside quotes is no word for Bash and an empty word for the hook. Dropping the word is no cure: `tokens` has lost the quotes, and `git -C "$E" commit`, refused rightly today, would then lose its subcommand. The patch adds the four to the text.

**N3. Fix before merge, does not block. The spec, `forge/specs/20261228-hook-reads-a-variable-spec.md` in main, sections 3 and 4.** The worktree still holds the text before the amendment; the merge brings the new one. That one agrees with the module on F1, F2 and F3, except: a bare `export NAME` and `((S=1))` stand only in the module, and N1, N2 are new. Exact text:
- section 3 point 3, in place of "An option with the name glued to it (`printf -vNAME`, `read -raNAME`) names it too.":
> An option of one dash and letters that ends in the name (`printf -vNAME`, `read -raNAME`) names it too, so `-am` makes `m` unread; an option that only uses the name (`--root=$NAME`) does not. `export NAME` without a value makes the name unread as well.
- section 4, a new line after "either way, found by the build review":
> either way, found by the re-review (t-11300CWD): an empty value outside quotes, which is no word for the shell and an empty word for the hook (`E=; git $E commit`), `${S:=/x}`, `((S=1))`, a name that stands in a variable (`read $N`), a `readonly` name.

## Seam and class notes

- **Prefixes against Bash.** `A=old; A=new B=$A cmd` gives B=new; the command's own words and its redirect target get `old`. The hook does the same, or leaves the name unread. A prefix that reads an earlier name: right. One that reads itself: right. A prefix after one that set the same name: unread, so refused from main, named in the text. A segment of prefixes only goes through `learn` and gets the new value: right.
- **From a scratch clone** `S=T; S=M GIT_DIR=$S/.git GIT_WORK_TREE=$S git commit` passes, as in main: an unread value errs green there, a named residual.
- **`S+=x git commit`** passes, as in main: the hook takes `S+=x` for the command. Older than this branch, not judged.
- **Empty value elsewhere:** `cd $E` goes home in Bash and stays in the hook, no hole from main; `--work-tree=$E`, `stash $E`, `reset $E --hard` refused as in main; `cp a <root>/b $E` passes, as in main.
- **`fw.USE` in `runs_new`:** the text has no backslash left, so the lookbehind is idle. `re.A` differs only for a name followed by a letter outside ASCII, where Bash ends the name too.

## Spot-checks

- The applied code and rows equal the last review's patch: 69 changed lines in each, the same, with the `json.load` lines left out.
- Replay, one list, minutes apart: `vars 22 of 98` in main, `today 22 of 98` in the worktree, `diff` of the rows empty.
- With the N1, N2 patch: 60 passed for `-k "main_checkout or foreign_write or unread_value or doors_fit"` (before two line breaks in the text), then 3 passed for the scratch, hint and doors rows on the final text.
- Inputs traced through the N1 block: `-vS`, `-raS`, `-vS[0]`, `-am`, `-la`, `-C`, `-I$S`, `--root=$S`, `--root=${S}`, `--porcelain`, `--dir`; all as wanted.
- Not checked: the whole of test_hooks.py; retro and dispatch rows (the Lead's 38 passed); CI. `git ls-remote origin w/t-11286CWD` is empty. **Request:** a draft pull request after this round, so that the ratchets run.

## Trail

Read: the last review, the spec in both trees and their diff, the commit whole, foreign_write.py whole, `runs_new` and `script_args`, `form_line` of budget.py, `programs` and the docstring of retro.py, replay.py.

Run, one process at a time, scripts in the scratch folder `t-11300CWD-1`:
- `cmp3.py` (main, before the round, a59a5c570, the fix, and Bash; 48 commands and 7 for a protected root), `ro.py`, `scan.py`, `d.py`.
- control in the clean worktree: `pytest forge/tests/test_hooks.py -k "scratch_clone or foreign_write_shell or unread_value or form or docs_warning"`: 30 passed; it holds the `runs_new` rows the Lead had not run.
- probe 1, `own.pop(...)` made `pass`: `outcome: killed`, by the prefix row.
- probe 2, `op == "&"` dropped: `outcome: killed`, by the `&` row.
- probe 3, the glued-name half dropped: `outcome: killed`, by the `printf -vS` row.

The worktree is clean after the probes, head a59a5c570. No git write in the main checkout.

fit_with_fixes
