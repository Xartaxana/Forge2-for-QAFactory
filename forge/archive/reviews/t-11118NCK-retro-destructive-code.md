verdict: blocker

# t-11118NCK code review: retro.py destructive-commands counter, head 23de89ee over a49b42a1

failure_class: spec. F1-F4 block. F1 and F3 come from the spec's sketch and one false premise in it, F2 and F4 from the sketch meeting I3 and E17. All are local; the design stands. Applied together in a scratch clone, F1-F6 are 27 added and 7 removed lines in `retro.py`, 6 and 3 in the test file, and the DoD is green (159 passed).

## Verdict lines

- Q1 fit to the spec: blocker -- I1 (F1), I3 (F2), E17 (F1, F4), and a silent miss outside the named residuals (F3). The other edges hold.
- Q2 silent points: fit -- the named deviations go the safe way; the `bash_results` guard is needed by E17 (the base crashes on a string `input`).
- Q3 seams: fit -- `transcript_rows` still gives three values to `trail.py`; the hook is untouched.
- Q4 class completeness: blocker -- the brace class was closed for the last word only (F3), the broken-call class for `input` only (F4).
- Q5 tests: fit_with_fixes -- two of three mutants survive (F5). Volume 144 test lines to 313 code lines. T1 is a data joint (transcript and real bash), no layer-3 row owed. `test_destructive_window_start` has two junction rows, accepted. No row to cut. Red before: the builder's six mutations; no defect item.
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: grepped `def (flag|dry|literal|scratch|recurses|closed|shown|refused|positional|under|long_opt|usable)`, short-cluster regexes and URL-credential regexes over `forge/tools`, `forge/hooks`, `measure/tools` (control: `foreign_write.positional`, `under` found); the `shown` of other modules prints other things. The reader, `positional`, `under`, `norm`, `clip` are reused; `ps_tree` leaves `ps_paths` for the reason the spec gives.
- Q7 CODE QUALITY: fit_with_fixes -- F6. No new function is over 25 lines. The overrun: of 313 added nonblank lines 34 are docstring lines of the new functions, the rest is the spec's table split into helpers for the crap limit. I found no unneeded helper.
- Q8 hygiene: n/a -- no package file.
- Q9 ratchets: fit -- no baseline row added or raised in the diff.
- Q10 architecture and VARIETY: fit -- one transcript road and one shell reader, producers and readers walked (`render`, `stored_tx`, `tx_from_file`, `sum_tail`, `judged_here`, `recut`). Unknown text is counted, nothing is stopped. The commit names `axis 1: covered` and no AR-n; I found none it changes.
- Q11 role judgment in code: fit -- the code counts, the Lead judges.
- Q12 one road: fit -- shells are told apart by tool name; no project name, no exclusion that stays.
- Factory node: n/a -- nothing under `factory/`.
- otherwise: blocker -- cases tried: an id that is no text (crash, F4), a NUL in a command (crash, F1), a glued block word (dropped, F3), an unterminated quote, an empty command, a cut line, `cwd` a number, a verdict that is a string (all fine).
- Mechanism texts: fit_with_fixes -- the B9 insert is byte for byte and in place; `protects`, `cost`, `detector` as prescribed, 970 nonblank lines reproduced; origin, pays, skip unchanged. SKILL: F7.
- class completeness: walked magnitude, nesting, quoting, braces, encoding, empty and broken input, environment, host change.
- CI: owed -- 23de89ee is not in the pushed branch as I fetched it, so no CI run covers it; `crap` is unjudged.

## Findings

**F1 (blocks). The count still asks git, so the environment changes it and a NUL crashes `write`.** `retro.py:284` `pathspecs` with `foreign_write.checkout_letter`. For a `checkout` with no `--` the hook calls `commit_word`, a real `git rev-parse`; `secret_scan.git` keeps `GIT_DIR`. The spec's premise "with NOWHERE `commit_word` is False" is false then.
- `git checkout HEAD .`: `write` counts it; `check` with `GIT_DIR` set (as in any git hook) counts 0 and exits 1. I1.
- `git checkout a<NUL>b`: `ValueError: embedded null byte`; a lone surrogate: `UnicodeEncodeError`. `write` exits 1; on the base it exits 0. E17.

Change, `pathspecs`, before `return out`:
```python
    if sub == "checkout" and "--" not in rest:  # with a `--` the classifier never asks git whether a word is a commit
        out = [w for w in out if w.startswith("-")] + ["--"] + [w for w in out if not w.startswith("-")]
```

**F2 (blocks). Two roads for a `VAR=` or `-c` secret into the committed line (I3).** `retro.py:445` `wrapped`, `retro.py:533` `shown`.
- `env -i TOKEN=tok1 find b -delete` prints `find -i TOKEN=tok1 find b -delete` (also `sudo -E TOKEN=...`): a wrapper's tail that starts with an option is read as the rest of a split find. The same cause counts `timeout -k 5 60 find /tmp/t9/x -delete`, which is scratch.
- `rm -rf "$(TOKEN=tok1 ./where.sh)"`, the same in backticks, and `rm -rf "$(git -c http.extraheader=tok1 ...)"` print the token: a substitution inside a word is shown raw.

Change: in `wrapped`, `if t and not t.head.startswith("-") and t.head not in SHELL_WORDS + WRAPPERS:`; beside `USERINFO`, the line below; in `shown`, the two `command` lines:
```python
RUN_INSIDE = re.compile(r"\$\((?:.*\)|.*)|`[^`]*`?")  # a substitution inside a word: its text may hold VAR= or a -c value

    command = RUN_INSIDE.sub("$(<cut>)", " ".join(" ".join([c.head] + words).split()))
    command = USERINFO.sub(r"\1<cut>@", command)
```
Cost: `rm -rf "$(mktemp -d)"` shows `$(<cut>)`.

**F3 (blocks). Common PowerShell blocks are missed in silence, in no residual row.** `retro.py:410` `command_of`, `:436` `programs`. Count 0 for `1..3 | %{ git branch -D x$_ }`, `gci b | %{ri $_ -r}`, `if ($x) { ls } else { git reset --hard }`, `try { npm ci } catch { git clean -fd }`. A block glued to its word is no wrapper, and a `}` does not end a command. This is the plan review's F2 class.
Change: add `statements` before `command_of`; drop the two lines `if c and c.ps:` / `c = fw.parse([w for w in map(closed, ...` from `command_of`; in `programs`, replace `yield from expand(fw, c, plain, lost, depth)` by `for s in statements(fw, c):` / `yield from expand(fw, s, plain, lost, depth)`.
```python
def statements(fw, c):
    """c, or in PowerShell the commands it holds: a `}` in excess of `{` ends one with no `;` ({ls} else {git stash drop}),
    and a block may be glued to its word (%{ri $_ -r})."""
    if not c.ps:
        return [c]
    parts = [[]]
    for w in [x for w in [c.head] + c.args for x in re.split(r"(?<=\})(?=[A-Za-z]+\{)", w)]:  # drop}catch{git
        before, brace, rest = w.partition("{")
        glued = brace and before.lower() in SHELL_WORDS + WRAPPERS
        for x in ([before, brace + rest] if glued else [w]):
            parts[-1] += [closed(x)] if closed(x) else []
            if closed(x) != x:
                parts.append([])
    return [t for t in (fw.parse(words, c.cwd, c.ps, c.env) for words in parts) if t]
```

**F4 (blocks). The unhashable id is in this diff's reach (E17).** `retro.py:224` `transcript_lines`. A PowerShell call whose `id` is a list: base exit 0, head exit 1, `TypeError: unhashable type` in `shell_calls`. For a Bash call, or a result whose `tool_use_id` is an object, the base crashes too: same class, same line.
Change, the `yield` of `transcript_lines` (serves the old readers too):
```python
            yield stamp, [b for b in blocks if isinstance(b, dict) and not any(
                isinstance(b.get(k), (list, dict)) for k in ("id", "tool_use_id"))] if isinstance(blocks, list) else [], message, o
```

**F5 (fix before merge, not blocking alone). Two load-bearing behaviours have no killing row.** `test_retro_destructive.py:87`, `:116-118`: the window start (E12), and "hide, then cut" (E10, I3); probes 1 and 2 survive. F1-F4 need rows too.
Change: in T1, after the first `PS:` row, add
```python
    ("PS:1..3 | %{git branch -D x$_}; if ($x) { ls } else { git reset --hard }; try{git stash drop}catch{git clean -fd}", 4, "no"),
```
In T2, the `p` call's URL becomes `https://u:tok3%s@h/r" % ("x" * 99)`; the total becomes `8`; `main` ends with
```python
            use("d", "git restore -- %s/v1.2" % tmp_path, 6), use([1], "rm -r q"), use("nul", "git checkout a\0b"),
            use("old", "git clone u /tmp/t9/c; git stash drop", day=OLD), use("gone", "rm -rf /tmp/t9/c", 8),
            use("env", "env -i T=tok4 find b -delete; rm -rf \"$(T=tok5 ./where)\"", 9)]
```
On the reviewed code these rows are red (2 failed, 32 passed).

**F6 (fix, not blocking). `USERINFO` is quadratic in a long word.** `retro.py:93`. A counted command with one 20,000-character word takes 0.92 s; `git restore` with one of 300,000 did not finish inside a 120 s limit.
Change: `USERINFO = re.compile(r"([A-Za-z][\w+.-]{0,30}://)\S*@")`.

**F7 (fix, not blocking). The SKILL bullet is not the spec's text byte for byte.** `.claude/skills/session-retro/SKILL.md:20`, the `destructive commands` bullet: same words, wrapped into three lines. I found no line-length rule (grepped `forge/tools`, `budgets.json`, `ci-jobs.json`), and nine lines of the file exceed 200.
Change: join the three lines into one.

replacement texts: F1-F6 applied and run together in a scratch clone; F7 re-read; not re-read: none. Inputs traced for F1: `HEAD .`, `.`, `main`, `-b n`, `-f main`, NUL, surrogate, `GIT_DIR`. F2: every secret form below, options before and after a wrapper. F3: 14 PowerShell forms, glued, spaced, chained, `HEAD@{1}`, `${env:X}`, `? { $_.x }`. F4: list and object ids on both tools. The 77 bash rows count the same before and after.

## Seam and class notes

- The Lead's (4), I3 by form. Covered: URL user-info (also ssh, upper case, `--repo=`, past the cut), leading `-c` values, a `VAR=` prefix, `export` and `env VAR=` before git, an `Authorization` header in a curl (a curl is never a finding, also inside `bash -c`). Not covered and named by I3: F2. Not covered and not named by I3, so no finding: a query string (`$URL?token=x`), a `NAME=value` operand of `rm`, user-info holding a raw space or `%40` in place of `@` (not a valid URL).
- I1 otherwise holds: `TMPDIR` changed and a directory created between `write` and `check`, exit 0.
- I4 holds: the older-window test and the existing pinned tests are green.
- A cut or binary transcript line is skipped; `write` exits 0.

## Spot-checks

- Reader against real bash with shims, 77 rows of mine: no crash. More than bash: a comment after `#` (named), a failed `&&` or `if` branch, an unterminated quote, CRLF. Fewer than bash: a heredoc fed to `bash` (named), and a loop body counted once per text.
- Time: 10,000 words after `rm -rf` 0.05 s, after `xargs echo` 1.95 s; 10,000 lines 0.41 s; a 1 MB heredoc 0.08 s.
- Scratch exemption, 28 rows: `..`, clone by URL, `init`, `worktree add`, no `cwd`, subshell, `popd`, all right.

## Trail

Read whole: the spec, the plan verdict, the diff, the new test file, `CLAUDE.md`, the critic's rules. In part: `foreign_write.py` 88-760, `_io.py` (`genv`, `path_form`, `clip`), `secret_scan.py::git`, `band.py::transcripts`, `TESTING.md` 1-45, the decisions file D1-D15. `COORDINATOR.md` was not opened.

Runs, in scratch `/tmp/claude-0/s/250294773223/scratchpad/t-11118NCK-critic-1`:
- DoD in a clone of 23de89ee: `158 passed, 293 deselected in 25.90s`. With F1-F6: `159 passed, 293 deselected in 27.35s`.
- `adv.py`, `adv2.py`, `adv3.py`, `basecrash.py`, `t.py`: results quoted above.
- Probes, `mutate_once.py --root <clone>`, test `test_destructive_story_of_write`, clean tree before and after; the control is the green DoD run of the same tree:
  1. `if stamp >= win[0]:` to `if True:` -- `outcome: survived`
  2. `shown`: the command cut to 100 before `USERINFO` -- `outcome: survived`
  3. `not scratch(` to `scratch(` in `found` -- `outcome: killed`

questions: none
