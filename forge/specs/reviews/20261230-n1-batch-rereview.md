# Re-review t-11719QAK: the fixes of t-11718QAK on node N1

Reviewed: `git show 872cb4cec` and `git show 1eae7817a` on w/t-11696QAK. Not reviewed: 9d5c36940 between them.

## Verdict

- whole fix diff: blocker -- finding 2 opened a new defect in the direction the dispatch forbids; everything else is fixed or needs a few words
- failure_class: spec -- the pattern was taken as the first critic wrote it; its 11 test commands held no peek, count or copy of the page

| finding of the first verdict | state |
|---|---|
| 1, worklist.py `LEFT_DOOR` | fixed -- the word's tag decides; the row's `fix` cell and the test say the same |
| 2, budget.py `PAGE_READ` | not fixed: both hosts now reach the mark, but so do commands that do not read the page -- new defect A |
| 3, evidence skill | fixed -- the paragraph and its quote in the table are the same text |
| 4, dispatch.py `CRAP_CLAUSE` | fixed; the Lead's claim against the verdict is right; one word too wide -- B |
| 5, words.py busy registry | fixed -- the old surviving mutant is killed; the comment is true (`locked` returns 1 only when busy) |
| 6, dispatch_go.py `GO_CLAUSE` | fixed; `c` is not named -- C |
| 7, the numbers of F7 | fixed; the wording beside them contradicts the new clause -- D |
| 8, CLOUD.md | fixed -- line and quote agree |

## Findings

**A. A peek, a count, a copy or a mention of the page silences the reminder until the next compaction. Blocks the merge.**
forge/hooks/budget.py:119 `PAGE_READ`, used in `coordinator_line` (:411). Surface: the pattern looks at the start of the command and at the page's name, not at what is printed or where it goes.

Run through `coordinator_line` at 1eae7817a, each of these set `coord_read`:
- a write: `cat forge/COORDINATOR.md > x`, `>> x`
- a mention: `git commit -m 'a; type of forge/COORDINATOR.md'`, and a heredoc body with the line `cat forge/COORDINATOR.md`
- nothing shown: `cat forge/COORDINATOR.md | wc -c`; another file: `cat forge/COORDINATOR.md.bak`
- one line: `sed -n 58p forge/COORDINATOR.md`

This is not rare. I replayed the reviewed hook over the main-session transcripts on this machine (marks cleared at each compaction). A shell command set the mark first in 14 windows. In 9 of them it was a peek of one line or one section, or a count. In 5 of those 9 the page was not read by the Read tool before the next compaction, and 5, 51, 10, 34 and 46 acts (dispatch, journal, commit, Agent) followed in silence. That is the case F4 was written from. It is no worse than main, which prints once and is silent after.

Fix, forge/hooks/budget.py. The pattern:

```python
PAGE_READ = re.compile(r"(?:^|[\n;&|]\s*)(?:cat|type|gc|get-content|head\s+-(?:n\s*)?\d{2,}|sed\s+-n\s+[\"']?1,\d{2,}p)\b[^\n;&|<>]*"
                       r"\bforge[\\/]+COORDINATOR\.md\b(?!\.\w)(?![^\n;&]*(?:\|\s*(?:wc|grep|select-string|measure-object)\b|(?<!2)>))", re.I)
```

In `coordinator_line`, from `cmd = ti.get("command")` up to the `coord_told` test:

```python
    cmd = ti.get("command")
    shell = cmd if tool in SHELLS and isinstance(cmd, str) else ""
    act = tool in DISPATCHERS or ACT.search(shell)
    if (tool == "Read" and COORD.search(str(ti.get("file_path", "")).strip())
            or not act and "<<" not in shell and PAGE_READ.search(shell)):
        st["said"].append("coord_read")
        return []
    if act:
        return [REMIND]
```

Test, forge/tests/test_hooks.py, after line 1725 (the `ask("grep -n x ...` row):

```python
    for c in ("cat forge/COORDINATOR.md | wc -c", "cat forge/COORDINATOR.md > x", "sed -n 27p forge/COORDINATOR.md",
              "git commit -m 'a; type of forge/COORDINATOR.md'", "cat > f <<E\ncat forge/COORDINATOR.md\nE"):
        ask(c)
        assert ask(jr), c
```

Run in a scratch clone: the row is red on the reviewed hook (`cat ... | wc -c`, assertion) and green with the fix; complexity 13. Over the same transcripts the fix keeps the 5 whole prints (`head -149`, `sed -n 1,149p`, `sed -n 1,158p` twice, `cat | head -c 60000`) and drops the 9 others. Six read forms, `Get-Content -Raw` among them, still set the mark through `codex_hook.py::calls`.
Cost, in the allowed direction: a read in one command with an act (`cat <page>; journal.py open`) gets a reminder too many. Left open: `cat <page> | head -5`, and a quoted line that begins with `type <page>` in a command that is no act (`gh pr create --body`).
The fix is a critic's patch: another critic reads it (D-177EIN).

**B. The Python clause counts every child; two kinds count for nothing. Fix before merge, does not block alone.**
forge/tools/dispatch.py:86. Measured with `write_rc` and `run_coverage` of this commit, coverage 7.18.1, on a small tree (this Windows machine):

| how the test ran the function | coverage |
|---|---|
| in pytest | 100% |
| a child, cwd at the root or in another folder | 100%, 100% |
| a scratch copy | 0% |
| a child stopped by `kill()` | 0% |
| a child given only PATH and SYSTEMROOT | 0% |

So the first verdict's "only inside the pytest process" was wrong and the Lead's correction is right. The recorded red agrees: run 52240277159 has `dispatch_go.py::duty` and `::facts` at 0.0%, and commit 84fb2a911 cured it by loading this tree's file in place of a copy. A builder who tests a server by a child and kills it reads "a child it starts" and gets the red. No recorded red of that kind was found in the runs I opened.
Fix: `in pytest or in a child it starts, never a scratch copy` -> `in pytest or in a child that keeps its environment and ends by itself, never a scratch copy`.

**C. The Go clause does not say what `c` is. Fix before merge, does not block alone.**
forge/tools/dispatch_go.py:12. A builder who owns only Go files does not get the Python clause that explains it. Fix: `above 20 is red)` -> `above 20 is red, c the complexity)`. The formula itself is that of go_metrics/main.go `score`.

**D. The measurement still says "in-process". Fix before merge, does not block alone.**
forge/specs/20261230-retro-sweep-decisions.md, "F7, measured", the `crap` line: `a function that no in-process test runs or that one half runs`. A child counts too (B). Fix: `a function that no test runs from this checkout's own file, or that one half runs`.

## The critic's questions

- Q1 fit to the spec: blocker -- the edge "a mention, a write or a read of another page must not stop the reminder" fails (A)
- Q2 silent points: fit_with_fixes -- "a shell command that prints it" was left open to one line (A)
- Q3 seams: fit -- local edits
- Q4 class: fit_with_fixes -- D is the sibling of finding 4; no other page or printed line carries the old or the new clause text
- Q5 tests: fit_with_fixes -- the rows kill their mutants; the shell row holds one mention and one write, neither of which begins with a print of the page (A)
- Q6 duplication and consistency: none found: `COORD` and `PAGE_READ` read a path and a command; grep of `COORDINATOR\.md` in forge/hooks shows no third reader
- Q7 code quality: fit -- no function over the limit
- Q8 hygiene: fit -- LF kept, `git diff --check` prints nothing
- Q9 ratchets: fit -- no row touched
- Q10 frame: n/a -- forge tools only; VARIETY: nothing blocks on an unknown value
- Q11 judgment in code: fit -- a print, no refusal
- Q12 one road: fit -- one mark for both hosts
- factory node: n/a -- no factory file in the diff
- otherwise: fit_with_fixes -- the choice "is this command a read" was tried with a peek, a count, a copy, a mention and a heredoc (A); a form it does not know (`cd forge && cat COORDINATOR.md`, `for ...; do cat`) gives a reminder too many, as allowed
- docs: fit -- `docs: none` holds: session.md says "until it is read", true again with A
- reworded sentences against their bodies: fit_with_fixes -- A, B

class completeness: hosts (Claude Code Read and shell, Codex shell); shape of the command (whole print, part, count, redirect, pipe, heredoc, quoted text, other file); road of a covered line (in process, child, killed child, cut environment, copy); languages (Python, Go).

replacement texts: A, B, C, D re-read; not re-read: none. A was run on the inputs above; B and C were put in place in the scratch clone: test_dispatch_go.py and the two clause tables, 29 passed.

## Probe

Scratch clone at 1eae7817a, clean before the first; control: `test_hooks.py -k coordinator_reminder` 1 passed; the changed rows of test_words.py, test_worklist.py and test_dispatch_paths.py 15 passed.
- budget.py, the shell half of the read test -> `or False`: `outcome: killed` (assertion, test_hooks.py:1726)
- budget.py, `<>` taken out of the pattern's class: `outcome: killed` (assertion, test_hooks.py:1725)
- words.py, `if code == 2` -> `if code`: `outcome: killed` (assertion in test_add_refusals)

## Trail

- Read: the first verdict, both commits whole, budget.py `coordinator_line` and its patterns, codex_hook.py `calls`, crap_ratchet.py from `needs_coverage` to `scan`, words.py `append`, `locked`, `main`, worklist.py `named_and_left`, go_metrics/main.go `score`, forge/docs/session.md on the reminder.
- Transcripts: `*forge2-repo*/*.jsonl` under the Claude Code projects folder, sidechains left out, replayed through `budget.coordinator_line`. "Not read" there means no call of the Read tool on the page; later shell prints were not looked for.
- Codex: three calls in 40 local session files name the page; two of them are `Get-Content -Raw -Encoding utf8 forge/COORDINATOR.md`, inside the host's `exec` tool. That such a call reaches the hook as a shell call is taken from codex_hook.py: estimate, not verified live.
- `gh run view <id> --log-failed`: 52370767404, 52367750689, 52041413298, 52240277159, 52205407356, 52435205897 opened for their `crap` rows; the figures of finding 4 and the range of finding 7 hold. The count of 9 `tests` runs was not made again.
- Not checked: CI of this branch: `gh run list --branch w/t-11696QAK` prints no run, so the ratchets and the full files are unproven here. Killed and cut-environment children were measured on Windows only.
