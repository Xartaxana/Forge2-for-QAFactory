# t-10924EVD: re-review of be4ca53f against N1, N2, N3

Reviewed: `git show be4ca53f` in /home/user/wt/int (clean before and after). Base verdict: 20261224-rules-round-closing.md. Nothing else was reviewed.

## Verdict lines

- **whole fix: fit_with_fixes** -- no finding blocks; three small fixes for this round (F1-F3)
- N1 (call through a shell variable): fit_with_fixes -- the three real calls get the section, `py -3` too; the loop can grow the text without limit on odd input, and a variable built from another variable is still missed (F1)
- N2 (exit while loading): fit_with_fixes -- replayed: exit 0, no section, the next call is normal; no test row holds it (F2)
- N3 (no caps row, lost state): fit -- main gets the section in both; a worker gets nothing in both
- tests: fit_with_fixes -- probe killed; row for N2 missing (F2); no duplicate row
- one road: fit -- `python_run` stays the one reader for `runs_new`, `ci_args` and `store_tools`; no project or host name added
- factory node: n/a -- nothing under `factory/`
- VARIETY: fit -- an unknown state now delivers the section instead of dropping it; nothing is refused to main
- architecture: fit -- the commit names AR-27
- DUPLICATION AND CONSISTENCY: none found: grepped `python_run|store_tools|ci_args|script_args|runs_new` over forge/*.py; one definition each
- CODE QUALITY: fit_with_fixes -- a dead branch in a pattern and one sentence that says too much (F3)
- class completeness: axis 1 walked for the delivery: the 39 earlier forms, 40 new ones, 448 real shell commands

## Findings

**F1. Does not block; fix before merge. `forge/tools/dispatch.py::runs_new`, the `for name, *values` loop.**
Surface: replacing variables one after another in the already replaced text.

(a) Growth. A value that names its own variable twice doubles the text at each assignment. Input: k lines of `D="$D$D dispatch.py new"`, then `$D`.

| k | bytes | result |
|---|---|---|
| 10 | 252 | 0.35 s |
| 12 | 302 | 3.7 s |
| 14 | 352 | over 25 s of CPU, stopped by my limit |
| 20 | 502 | MemoryError at my 2 GB limit, after 7.8 s |
| 24, code before the fix | 602 | 0.02 s |

`form_line` catches a MemoryError, but not a long run or a kill by the system, and this runs before main's shell call. Nobody writes such a command on purpose, and one self-reference (`D="$D --x"`, 18 to 30 times) is harmless, so it does not block.

(b) Still missed, because values are read once from the original text:
- `T=forge/tools/dispatch.py; D="python -B $T new"; $D --role x` -> False
- `D="python -B forge/tools/dispatch.py"; D="$D new"; $D` -> False
- `D="... check"; $D f; D="... new"; $D` -> False (the first value wins)

None of the three is in the transcripts. No mark is set, so a later direct call still delivers.

One fix for both, tried in a scratch copy: resolve each value from the values already known, then replace once.

    USE = re.compile(r"\$(?:([A-Za-z_]\w*)|\{([A-Za-z_]\w*)\})")
    known = {}
    put = lambda m: known.get(m[1] or m[2], m[0])
    for name, *values in SHELL_VAR.findall(text):
        value = USE.sub(put, "".join(values).replace("\n", " "))
        if "dispatch.py" in value:
            known[name] = value[:500]
    text = USE.sub(put, text)

Result: all three forms in (b) become True; k = 24 takes 0.00 s and k = 2000 takes 0.34 s; no verdict changes on the 117 real commands that name dispatch.py. The `[:500]` is needed: without it k = 2000 took 167 s. The price: with `D="... new"; $D; D="... check"; $D f` the last value wins and the section is not told. Add the first form of (b) as a row.

**F2. Does not block; fix before merge. `forge/tests/test_hooks.py`: no row for the exit while loading.**
The dispatch names this edge, and going back to `except Exception` would leave every row green: no row loads a `dispatch.py` that exits (by reading, not probed). Add one: a `dispatch.py` in the test root holding `import sys; sys.exit(2)`, the `new` call returns 0 with no section.

**F3. Does not block; fix before merge. Two leftovers.**
- `dispatch.py::python_run`: `|\.exe` in `py(?:thon\S*|\.exe)?` never matters. `foreign_write.py::parse` has already cut `.exe` from the head; `py.exe -3.12 ... new` is seen because of that. Write `py(?:thon\S*)?`.
- `budget.py::form_line` docstring: "A lost state or no caps row: it repeats, nothing is saved there". With no caps row the state is saved when the hung check is due in that call, and the mark with it: replayed, the section came on the first `new` and not on the second or third. The behaviour is right; correct the sentence to "a lost state: it repeats; no caps row: it may repeat".

## Answers

**1. Replay.** The three real calls (00:48:21, 00:49:33, 00:49:55), sent through the real hook script on a clone, each give exit 0 and one section. Of the 39 forms two change, both rightly: `py -3` and `$D new`. Still not seen, as before: backticks, `bash -c`, the script without python; also a shell function and `D=(...)`.

Over 448 real shell commands exactly those three change. No new false positive there. For the other commands that pass the cheap test I looked at up to three lines each that name dispatch.py, cut at 150 characters, and saw no missed run by main.

Heredoc body: no false positive. An assignment and `$D` both inside a body, an assignment inside and `echo "$D"` outside, and `$D` inside a body before or after the assignment all stay False. A value whose own newline and `EOF` would close the body also stays False, because newlines become spaces.

New false positives on made-up input:
- `D="... new"; echo $D` without quotes. The direct text `echo python ... new` was already read as a run.
- A value with a closing quote and `;` inside, printed by `echo "$D"`.
- `ls py forge/tools/dispatch.py new` and `rg -t py dispatch.py new`, from the wider head.

The cost of each is one early delivery of the section, which then stands in the context. No fix asked.

**2. `py` in the head pattern.** On 448 shell commands and 62,089 backtick spans from forge and logs, `ci_args` changes nowhere. `store_tools` changes in one span: `py -3 forge/tools/dispatch.py new`, the finding's own example, and rightly. Controls: `store_tools` is nonempty on 73 commands and 94 spans, `ci_args` on 15 and 160.

**3. The loop.** It raised nothing on: a backslash or `(` in the value, NUL, a lone surrogate, CRLF, a unicode name, an unclosed quote, an empty value. A 100 KB value takes 0.32 s, 4,000 assignments 0.30 s. The slowest real call takes 0.001 s. Growth: F1 (a). Many unclosed quotes are slow (20 KB: 3 to 4 s), the same before the fix; not this diff.

**4. Worker.** Lost state: exit 2 with the usual cut text, no section. No caps row: only the `caps missing` line, no section. Ordinary worker call: no section. Main with a lost state: the section on each `new`, nothing on `ls`.

## Trail

- `python -B -m pytest forge/tests/test_hooks.py -q -p no:cacheprovider -k form_` in /home/user/wt/int -> `15 passed, 359 deselected in 2.45s`
- Probe: `mutate_once.py --root /home/user/wt/int --target forge/hooks/budget.py`, `if worker or tool not in SHELLS` -> `if tool not in SHELLS`, test `test_form_comes_without_caps_or_state`: failed at its last assertion (the worker got the section), `outcome: killed`. `git status --porcelain` prints nothing after it.
- The lost state was replayed by making `budget.state_of` return None inside one process. The hook guard had refused my command that wrote a broken file into the state folder of a clone, and I did not repeat it; the broken file itself is covered by the new test.
- Read: the diff; `dispatch.py` `python_run` to `with_ci_run`; `budget.py` `form_line`, `hung_tail`, `evaluate`, `body`; `foreign_write.py` `positional`, `parse`; `retro.py::store_tools`.
- Scripts and clones of 48b40b4a and be4ca53f: /tmp/claude-0/s/687701159048/scratchpad/t-10924EVD-1 (`cmp.py`, `d.py`, `one.py`, `n3.py`, `r3.py`, `err.py`, `fix2.py`).
- Not checked: Windows, Codex, the CI run of be4ca53f (`gh run list --commit` printed nothing).
