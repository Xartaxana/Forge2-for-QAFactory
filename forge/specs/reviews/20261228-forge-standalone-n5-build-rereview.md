# Re-review: node N5, the fix of findings 1 to 4 (t-11343ZSB)

Reviewed: `f5cb52d9a..33030b7bb`, branch `w/t-11334ZSB`; the diff equals the first review's `fix.patch` byte for byte.

**N5 fix: fit_with_fixes -- all four findings are closed and no compared call of this project changes; one guard has no row and three sentences say more than the code does.**
failure_class: none (no blocker)
blocking: 0; fix before merge: 1, 2

## The four findings

- Finding 1: fixed: `dispatch.py`, `one_line` and `project_words`.
- Finding 2: fixed: `dispatch.py::new`. While a first module hangs, a second session is served in 0.5 s (old tool: `journal busy` after 10.3 s).
- Finding 3: fixed: `ci_only_lines`. With `go-crap` set to `local: true` and `go-dead` without `local`, only those two lines leave.
- Finding 4: fixed: `test_memory.py::test_no_archive`, both rows; by reading, no mutant run.

## Findings

1. **`forge/tests/test_dispatch_checks.py:363`, fix before merge.** No row holds the fix of finding 2: probe 1 survives.
2. **`forge/tools/dispatch.py`, three sentences, fix before merge.**
   - `:633` "the journal line keeps the owns as given": `prepared` makes its own list, so the copies only keep `duty` from changing what `facts` gets (probe 3).
   - `:626` "What it prints goes to stderr": a child process the module starts with its output uncaptured still prints above `task:` (tried: `subprocess.run`, `os.system`). A sentence is enough: the shipped module starts none, and the stored header stays right.
   - `:1017` "a local one stands in the `ci jobs:` line": not when the DoD names no `ci.py`; `with_ci_run` then adds the local run and no such line is printed.

### Replacement for 1 and 2

`git apply` takes it on 33030b7bb: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11343ZSB-1/fix.patch`. A new row after the one that prints; the docstring's end; the two comments:

```
    (module("import journal; journal.release_lock(journal.take_lock(journal.jdir(a[1]) + '/.lock', 0)); return ''", "return []"), ""),  # a fault when the module runs under the journal lock

What it prints goes to stderr, no launch text;
    the output of a child process it starts is its own to capture: uncaptured, it stands above the header."""
# copies: facts() gets the owns as given, whatever duty() does to its list
# a local one: `ci.py --local` runs it, or the `ci jobs:` line names it
```

Tried: 118 passed; `lint`, `suppress`, `universality` ok; the new row is red with the old `dispatch.py`.

## Edges

- **Same calls, both commits:** 23 `new` calls on two clones of one commit, times and root paths masked: 0 differing lines in stdout, stderr, the `prepare` line and the stored header. Paths: plain, absolute, dotted, spaced, `(new)`, worktree base, outside the root. DoD: with and without backticks, empty, blank, absent. Four roles, a cloud host, ten refusals.
- **Empty task word:** the first list of `owns_forms` never uses the task; `prepared` still makes the printed one with the issued id.
- **`a.dod`:** its one later reader is `prepared`; `form_problems` reads it before.
- **Line order:** unchanged.
- **Refused dispatch:** the module now also runs when the id is refused or the journal is busy. The refusal stands whole on stdout, the module's print and warnings on stderr; its fault is then not told.
- **`sys.exit`,** at load or in a call: one named fault, exit 0.
- **Changed for other projects:** `facts` returning a tuple or a generator worked and is now a named `TypeError`. Safe, no change asked.
- **No change asked:** a one-line fact `role: critic` passes `new`; only a hand-run `check` of the whole launch text says `repeated: role`. A module that changes the working folder under a relative `--root` ends in a refusal at both commits.

## Verdict lines

- Q1, Q2, Q3, Q8: fit. Q9, Q11: none. Q12 one road: fit.
- Q4 class completeness: axis 1 walked: `owns_forms` has three calls, `with_ci_run` one, all in `dispatch.py`; surface "what a module prints": finding 2; other axes: none -- one function and its call.
- Q5 tests: finding 1.
- Q6 DUPLICATION AND CONSISTENCY: none found: searched `owns_forms`, `with_ci_run`, `runs_locally`, `project_words`.
- Q7 CODE QUALITY: finding 2; complexity `new` 15, `prepared` 18.
- Q10, VARIETY: fit, an odd answer is one line.
- factory node: n/a, no file under `factory/`.
- otherwise: a module answer of another type -> a named fault; an `in_dod` row with no `local` -> no line.
- kept exclusions: none.
- replacement texts: 1, 2 re-read; not re-read: none.

## Probes (`mutate_once.py`, own clone, control 13 passed, tree clean after)

1. The call moved under the lock: **survived**.
2. No `redirect_stdout`: killed.
3. No copies of the owns: survived, equal for the journal.

## Trail

- Head: `test_dispatch_checks`, `test_dispatch_go`, `test_memory`: 179 passed. With the old `dispatch.py`, the first and the last: 4 failed, 159 passed; red are the four changed dispatch rows. The two memory rows are green there: `memory.py` did not change.
- CI: no pull request and no run of this branch found.
- Scratch: `scratchpad/t-11343ZSB-1/scr`. The reviewed worktree is clean.
- My working-folder test made `C:/M/logs/journal/.lock` (empty) by mistake; the safety check refused its removal, so a person has to delete `C:/M`.
