verdict: blocker

# t-11118NCK re-review: fix diff 23de89ee...82e9cc1e

failure_class: spec. The builder applied F1-F6 exactly as prescribed. What remains is not the builder's: G1 and G2 are gaps in the first verdict's replacement texts and in the spec's `shown`. One blocks: G1, because it breaks invariant I3; its inputs are rare. Every correction below was run as a whole: DoD `159 passed`.

## Per fix

All seven prescribed code pieces stand in the head byte for byte (`verb.py`).

- F1 fixed: `retro.py::pathspecs`. A NUL and a lone surrogate no longer crash; the counts are the same with `GIT_DIR` set.
- F2 fixed: `::wrapped`, `::shown`, `::RUN_INSIDE`. Every input F2 names is clean; other roads for the same secret stay open (G1).
- F3 fixed: `::statements`, `::command_of`, `::programs`. The four forms F3 names are counted; the text has a side effect (G2).
- F4 fixed: `::transcript_lines`. One of its two keys has no row (G3).
- F5 fixed: `test_destructive_table`, `test_destructive_story_of_write`. The rows kill a revert of each of F1-F4 and both old survivors.
- F6 fixed: `::USERINFO`. A 20,000-character word takes 0.02 s, one of 300,000 takes 1.24 s.
- F7: dropped by the Lead, not raised.
- Logic beyond the prescribed changes: none. No function, branch, state or write path other than `statements` and `RUN_INSIDE`.

## Verdict lines (fix diff only)

- Q1 fit to the spec: blocker -- I3 (G1). I1, I2, I4, I5 hold.
- Q2 silent points: fit_with_fixes -- G2 turns a counted command into a silent miss, against R4.
- Q3 seams: fit -- `transcript_rows` still gives three values to `trail.py`; the older readers lose only blocks whose id is a list or object, which crashed `bash_results`.
- Q4 class completeness: blocker -- brace class: G2. Broken-call class: closed for both keys, G3 is only its row. Secret class: G1.
- Q5 tests: fit_with_fixes -- G3. The new rows are data at the door, none duplicate, +6 -3 lines, no row to cut. Red before: `2 failed, 32 passed`, on assertions, not at import.
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: the diff adds one helper, `statements`, and it reuses `closed` and `fw.parse`.
- Q7 CODE QUALITY: fit -- `statements` is 16 lines, two loops deep; the lines dropped from `command_of` leave no dead code.
- Q8 hygiene: n/a -- no package file.
- Q9 ratchets: fit -- no baseline row in the diff.
- Q10 architecture and VARIETY: fit -- no second reader or writer; nothing is stopped on an unknown value.
- Q11 role judgment in code: fit -- none added.
- Q12 one road: fit -- PowerShell is told by the tool, no project name, no exclusion that stays.
- Factory node: n/a -- nothing under `factory/`.
- otherwise: fit_with_fixes -- tried: a `}` that ends no block (dropped, G2), nested backticks (G1), an unclosed `$(`, `elseif`, `-End {`, nested `if/else`, an empty block (all fine).
- class completeness: walked nesting, quoting, braces, broken input, magnitude, environment, directory against command text.
- CI: owed -- `git ls-remote origin` shows no branch for this task, so no run covers 82e9cc1e.

## Findings

**G1 (blocks). A `VAR=` or `-c` value still reaches the committed line by three roads (I3).** `retro.py:94` `RUN_INSIDE`, `retro.py:546` `shown`.
- What a find runs: `find b -delete -exec env T=tok1 x {} +` and `find b -exec git -c a=tok1 x ';' -delete` print the value. Older than the fix diff; the first review missed it.
- The directory: ``cd "`T=tok1 a`"; rm -rf b`` prints ``/work/repo/`T=tok1 a`: rm -rf b``. Also older.
- Nested backticks: ``rm -rf "`a \`T=tok2 b\``"`` prints `T=tok2 b` between two cuts. In the fix diff's pattern.

Change: the pattern; in `shown`, three lines before `command = RUN_INSIDE...`, and the `return`:
```python
RUN_INSIDE = re.compile(r"\$\((?:.*\)|.*)|`(?:.*`|.*)")  # a substitution inside a word: its text may hold VAR= or a -c value

    runs = [i for i, w in enumerate(words) if w in FIND_RUNS] if c.head == "find" else []
    if runs:  # what a find runs may hold VAR= or a -c value
        words = words[:runs[0] + 1] + ["<cut>"]

    return "%s: %s" % (fw.HIO.clip(RUN_INSIDE.sub("$(<cut>)", where or "?"), 200), fw.HIO.clip(command, 100))
```
Rows, in T2: the `env` call becomes the text below and the total becomes `9`.
```python
            use("env", "env -i T=tok4 find b -delete -exec env T=tok6 x {} +; rm -rf \"$(T=tok5 ./where)\"; "
                "cd \"`a \\`T=tok7 b\\``\"; git stash drop", 9)]
```

**G2 (fix before merge, not blocking). `statements` cuts a PowerShell command at a `}` that belongs to an operand.** `retro.py:414`. Counted 1 on 23de89ee, 0 now: `Remove-Item $f.Where{ $_.x } -Recurse`, `ri 'a}' -r`, `ri -Path b -Filter '*}' -r`. The `-r` lands in the next part.
Change: a `}` ends a command only when a shell word or a block follows. The docstring, `parts = [[]]` and the inner loop become:
```python
    """c, or in PowerShell the commands it holds: a `}` in excess of `{` ends one with no `;` when a shell word or a block
    follows ({ls} else {git stash drop}), and a block may be glued to its word (%{ri $_ -r})."""

    parts, ended = [[]], False

        for x in ([before, brace + rest] if glued else [w]):
            if ended and (x.startswith("{") or x.lower() in SHELL_WORDS + ("elseif",)):  # else an operand's `}`
                parts.append([])
            parts[-1] += [closed(x)] if closed(x) else []
            ended = closed(x) != x or ended and not closed(x)
```
Row, in T1: the first `PS:` row ends with `; ri $f.Where{ $_.x } -r"` and its count becomes `3`.

**G3 (fix, not blocking). The `tool_use_id` half of F4 has no killing row.** With the key removed the story test stays green (probe 6).
Change: in T2, after `use([1], "rm -r q"),` add `result({}, "x"),`.

replacement texts: G1, G2, G3 re-read and run together; not re-read: none. In T1 and T2 they are red on 82e9cc1e (`2 failed, 32 passed`) and green with the changes. Without the find cut, the new pattern, the directory cut, the G2 condition or the `tool_use_id` key, one test fails each time. Inputs traced: 26 secret forms, 0 leaks; 38 PowerShell and 33 bash commands, where the only count below 82e9cc1e is `Write-Output "}" git reset --hard`, 1 to 0, which is right.

## Seam and class notes

- Same class as the first verdict's `NAME=value` operand, not named by I3, so no finding: `git push --exec 'T=tok1 y'`.
- PowerShell forms uncounted before and after the diff, so out of scope: `Remove-Item (...) -Recurse` (the parenthesis splits it), `function f { ... }`, `Invoke-Command { ... }`.

## Probes

`mutate_once.py --root <clone of 82e9cc1e>`, control green each time, tree clean after. Eight runs, over the usual three, because the dispatch asks for a revert of each fix. S is `test_destructive_story_of_write`, B is `test_destructive_table`.

1. F1 reverted (S): `outcome: killed`
2. F2 `wrapped` reverted (S): `outcome: killed`
3. F2 `shown` reverted (S): `outcome: killed`
4. F3, the old one-command reading (B): `outcome: killed`, row `command21-4-no`
5. F4 reverted (S): `outcome: killed`
6. F4 without `tool_use_id` (S): `outcome: survived` (G3)
7. window start always true (S): `outcome: killed`
8. cut before hiding (S): `outcome: killed`

## Trail

Read: the first verdict, the fix diff, the test file, `retro.py` 205-300 and 405-603, `mutate_once.py`, `CLAUDE.md`, the critic's rules; the spec by grep only (I1-I5, residuals, edges).

Runs, in `/tmp/claude-0/s/250294773223/scratchpad/t-11118NCK-critic-2` (`r` the clone, `fix` the clone with G1-G3):
- DoD on 82e9cc1e: `159 passed, 293 deselected in 29.84s`. With G1-G3: `159 passed, 293 deselected in 30.01s`.
- `verb.py`, `adv.py`, `cmp.py` (23de89ee, 82e9cc1e, corrected), `i3.py`, `probes.py`: results quoted above.
- The mutants of the corrected clone were made by script and rolled back by byte copy (`cmp` equal); the builder's worktree was only read.
- A first `git checkout --detach` in the clone was refused by `foreign_write`; the clone was made with `--branch` instead, no checkout.

questions: none
