# Code gate: `forge/hooks/foreign_write.py`, commit 4cb64c75 (t-11087RIL)

Reviewed: branch `w/t-11087RIL`, base 2cb78365 (= origin/main), against `forge/specs/20261225-forge-fixes-hook-plan.md` with its amendments F1-F7.

## Verdict

fit_with_fixes, 0 blocking. No refusal of today passes on the new head, in any shape I ran. The fixes (G1-G4) are about the extra text line, its tests and the commit message.

failure_class: spec (the sentence and the choice of values follow the plan as written; no guard defect).

- owner's condition (nothing else may pass): fit -- 79,088 generated payloads and 50 end-to-end cases, old against new: the only exit code changes are two crashes (exit 1, call let through) that now refuse (exit 2).
- (a) can the new code raise before the refusal: fit -- no such input found; see Answers.
- (b) the second walk: fit -- it cannot change a verdict; its text can name a cause that did not matter (G2).
- (c) the backtick wording: fit_with_fixes -- untrue, not unsafe; replacement in G1.
- (d) tests: fit_with_fixes -- red for the right reason; three parts of F2 have no row, and one mutant survives (G3).
- `_io.journal` catching ValueError: fit -- also closes a lone surrogate in `session_id`, the same crash as the NUL.
- spec fit (Q1), silent points (Q2): fit_with_fixes -- F1, F3, F5, F7 as written; F2 and F4 carry G1, G2.
- seams (Q3): fit -- `git_chain` gains a key, not a field; `git_target`, `git_writes`, `Target` and the tuple order are untouched; `codex_hook.py` calls the same `body`.
- class completeness (Q4): fit_with_fixes -- the environment form of `--git-dir` is left out (G2).
- DUPLICATION AND CONSISTENCY (Q6): fit -- none found: the walk is `readings` + `tracks`, the option chain is `git_chain`; `refuse` replaces three copies of print + journal.
- CODE QUALITY (Q7): fit -- longest new function 18 lines. `unread` nests five levels at lines 791-802; the G2 block removes it.
- hygiene (Q8): fit -- no CR in the diff. Ratchet rows (Q9): none in the diff.
- architecture (Q10): fit_with_fixes -- AR-9 and AR-27 are touched and the commit message does not name them (G4). No producer removed.
- VARIETY: fit -- an unusable `agent_id` reads `?`; nothing new blocks, defaults silently or goes to a person.
- judgment moved to code (Q11): fit -- none.
- one road (Q12): fit -- one body for both hosts; the PowerShell test in `unread_value` is the escape-character difference that the tokenizer already knows. No exclusion row added.
- factory node: n/a -- a forge hook, nothing under `factory/`.
- otherwise: fit -- cases tried at each choice: id of another type, empty, 200 characters, NUL, surrogate; value kind `$'..'`, `$(..)`, single-quoted `'$WT'`; option forms `-C=`, `-C` without a value, two `-C`; no session. None is refused, dropped or lost anew.

class completeness: walked unread target inputs (`-C`, `--git-dir`, `--work-tree`, `cd`, `GIT_DIR=`, `GIT_WORK_TREE=`, `export`), outside fields (`agent_id`, `session_id`), and the three refusal sites. Open: the environment forms (G2). Other hooks' notes without a caller (`budget.py`, `_io.py::refuse_git`) were named by the plan critic; unchanged.

## Findings

None blocks the merge; all belong to this round.

**G1. `forge/hooks/foreign_write.py:816` -- "and skipped it" is false for a backtick.** `usable()` refuses only `$` and a leading `~`, so a backtick value is joined into the tree. From the worktree, `` git -C "<main>/`x`" commit -m x `` is judged in `<main>` because of the literal part, while the line says the value was skipped. "The command was judged in <tree>" stays true. The same happens for `cd` and `--git-dir`. Drop the three words; the sentence is then true for every kind:

```python
        return "the hook does not read %s; the command was judged in %s: write the path itself" % (what, tree)
```

**G2. `forge/hooks/foreign_write.py:792-803` -- the line is missing for one form and blames a value that did not matter in others.**
- From main, `GIT_DIR=$G git commit -m x` and `export GIT_DIR=$G; git commit -m x`: refused, no extra line, though the hook reads both variables as `--git-dir`. This is F4's defect in its last sibling.
- From the worktree, `cd "$D"; cd <main>; git commit -m x`: the line blames `$D`. Writing `$D` out is refused again: noise, which the plan ranks worse than silence.

Replace the body of the `for plain` loop:

```python
        cd = None
        for c, *_ in tracks(cmd, "", ps, plain):
            a = positional(c.args) if c and c.head in SHELL_CD else []
            if a:  # a later literal cd names the place: silence, not a wrong cause
                cd = ("cd", a[-1]) if unread_value(a[-1], ps) else None
            if c and c.head == "git" and "git " + " ".join(c.args) == refused:
                raw = git_chain(c.args, "", c.env)[1]
                named = [x for x in raw["lead"] if x[0] == "-C"] + [("--git-dir (GIT_DIR)", raw["--git-dir"]),
                                                                    ("--work-tree (GIT_WORK_TREE)", raw["--work-tree"])]
                return next((x for x in named if x[1] and unread_value(x[1], ps)), cd)
```

Accepted silence: `cd "$D" && cd sub && git commit` prints no line. Still printed, literally true, of no help: `(cd "$D"); git commit`.

**G3. `forge/tests/test_hooks.py:2050-2051` -- F2 is only partly held.** The mutant `return "$" in v` (no `~`, no backtick) survives. The one-line rule for `<word>` has no row either. Extend the same table; no new test:

```python
                      ('cd "$D" && git commit -m x', "$D of cd"), ("git commit -C HEAD", None),
                      ("git -C `x` commit -m x", "-C value `x` ("), ('git -C "~/a\n$B" commit -m x', "-C value ~/a $B ("),
                      ('GIT_DIR="$G" git commit -m x', "$G of --git-dir"), ('cd "$D"; cd .; git commit -m x', None)]:
```

These rows are red on 4cb64c75 and green with G1 and G2. In the test file `\n` is the two characters backslash and n: write it with Edit, not a heredoc.

**G4. Commit message -- the invariants are not named.** Add to the fix commit: `AR-9, AR-27: a refusal names its caller and the value it did not read; an unusable caller id reads ?`

replacement texts: G1-G4 re-read; not re-read: none. G1-G3 were applied to a scratch clone: 59 passed on the same `-k` filter; the 79,088 payloads give the same exit codes as origin/main. Input kinds covered: `-C`, `--git-dir`, `--work-tree`, `cd`, both environment forms, Bash and PowerShell. The ratchets were not run on the patch.

## Answers

**(a)** No raising input found. In order after the verdict:
- `caller` touches only `payload.get`, `isinstance` and `re.sub` on a string.
- `unread_line` is wholly inside `except Exception`.
- `changed_line` was there before and catches its own errors. It now runs before the first print instead of after it; the exit code does not depend on that.
- `print` meets a surrogate safely, since the guard sets `errors="replace"`.
- `HIO.journal` now catches the ValueError family.

Time is the other way to lose a refusal, since a killed hook does not exit 2. The second walk adds at most about one more walk: a 360 KB message full of `#` took 3.7 s before and 4.9 s after; 20,000 chained commands took 0.9 and 1.2 s. `.claude/settings.json` sets no timeout for this hook. I consider it no practical risk; the harness's default limit was not measured.

**(b)** It is the same reader (`readings`, `tracks`) called with an empty cwd. The cwd changes only the bases, which `unread` ignores, so the order and words of the commands are the same. It finds the refused command by its text, so the first of two identical commands wins. `cd <worktree>; git commit -m x; cd "$D"; cd <main>; git commit -m x` is refused with no `cd` line: silence, the error direction the plan chose. The builder's doubt is confirmed and harmless.

**(c)** Not towards an unsafe move: the only advice is to write the path, and the rewritten command is judged afresh. It is still a false statement about the hook; see G1.

**(d)** On the old hook the three new tests fail by assertion (the note has no `; caller: main`; the extra line is absent) and by `ValueError: embedded null byte` inside `body`, which is the defect itself. By amendment:

| amendment | row |
|---|---|
| F1 (returns "" on any exception) | none; no input reaches it, so none owed |
| F2 | `$` only; `~`, backtick and one line missing (G3) |
| F3 | all five kinds |
| F4 | `--git-dir`, `cd`; `--work-tree` shares the branch |
| F5 | NUL |
| F6 | as asked |
| F7 | docstring only |

Volume: 28 test lines against 71 added in the hook; G3 adds 2 net. No duplicate row found.

## Probes

| probe | origin/main | 4cb64c75 |
|---|---|---|
| fw_probe2 | `pppppppppppppppRRpppRpppp` | same |
| fw_probe3 | 24 `p` | same |
| fw_probe4 | `RRRppRpppppRppR` | same |
| 78,188 generated payloads | 17,930 refused, 60,258 passed, 0 raised | same, payload by payload |
| 900 protected-root git payloads | 780 refused, 120 passed | same |
| 50 end-to-end cases, exit and stdout | -- | 48 same; `session_id` with NUL or lone surrogate 1 -> 2 |

The dispatch's fw_probe2 column has 24 characters; the script has 25 shapes and both heads print 25. A copying slip, not a difference.

The generated set is 47 option forms x 27 subcommands x 30 prefixes (failing `cd`, `cd "$D"`, `pushd`, the same command twice, `export`), with random suffixes, cwd, tool and 22 kinds of `agent_id`, plus 40,000 random token strings; the main checkout was dirty. Apart from the caller tail and the new line, stderr is identical to the old text in every payload. Every note is one line; the longest is 298.

Mutants (`mutate_once.py`, unmutated control 59 passed, tree clean before and after, sha256 4974070a unchanged):
- `caller`: non-string id reads `main` instead of `?`: killed.
- `refuse`: `return 0` instead of 2: killed.
- `unread_value`: only `$` counts: **survived** (G3).

## Trail

Read: the diff whole; the plan and its amendments; the plan review; D2; `foreign_write.py` 1-75, 300-900; `_io.py` 285-325, 375-431; `journal.py::note_problems`; callers in `codex_hook.py`.

Ran:
- `pytest -k "foreign or caller or main_checkout"` in the builder's tree: `59 passed, 337 deselected`.
- The three new tests on the old hook: `3 failed`.
- The probe scripts from a copy with their folder rewritten, so `lead-probes/` was not touched.
- Own scripts in `/tmp/claude-0/s/850366463201/scratchpad/t-11087RIL-1/critic/bin/`: `gen.py`, `gen2.py`, `drv.py`, `cmp.py`, `e2e.py`, `patch.py` (G1-G3 applied to `critic/fix/fw`). `drv.py` calls `body` in process with the journal stubbed and git answers cached; `e2e.py` runs the real hook and journal.

Not verified: CI. `git ls-remote origin w/t-11087RIL` is empty, so the branch is not pushed and no ratchet run exists; the builder's `ci.py --local` exit 0 was not re-run. The builder's `similar:` and `friction:` lines were not in the dispatch.
