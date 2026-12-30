# Second re-review t-11724QAK: findings A to D of node N1

Reviewed: `git show 29c6a15d2` on w/t-11696QAK, against findings A to D of 20261230-n1-batch-rereview.md. Nothing else of the node.

## Verdict

- whole fix diff: blocker -- one finding, E: on Claude Code every shell print the new pattern accepts showed the model 2 KB of the page, and when it is the window's first call the state is worse than main
- failure_class: spec -- the pattern was applied word for word; the critic before me counted five "whole prints" from the commands and did not look at their results

| finding | state |
|---|---|
| A, budget.py `PAGE_READ` | fixed for all eight command forms it lists; the premise under the forms it keeps is false on Claude Code -- E |
| B, dispatch.py `CRAP_CLAUSE` | fixed -- the text is the one asked for and agrees with the measured table |
| C, dispatch_go.py `GO_CLAUSE` | fixed -- `c` is named |
| D, retro-sweep-decisions.md, the `crap` line | fixed -- agrees with B; no other copy of the old wording outside the review files |

## Findings

**E. A shell print of the page silences the reminder although the model got 2 KB of it. Blocks the merge.**
forge/hooks/budget.py, `coordinator_line` and the comment over `PAGE_READ` ("5 whole prints"). Surface: the hook runs before the tool and judges the command; what reaches the model is decided by the host afterwards.

The page is 52,971 characters. Claude Code saves a longer shell output to a file and shows a preview. In this machine's main-session transcripts (22,943 results of Bash and PowerShell) the longest result shown whole is 29,803 characters and the smallest saved one 29.3 KB.

I replayed the reviewed hook over the same transcripts (27 files, 319 windows, marks cleared at each compaction). A shell command set the mark 5 times, the same five prints. All 5 results are `Output too large (45.7KB to 55.8KB)`, 2,138 or 2,212 characters long. What followed:
- in 3 the Read tool read the page later;
- in 1 the saved file was read whole;
- in 1 (session 67016991, `cat forge/COORDINATOR.md | head -c 60000`, the first call) only lines 1 to 90, cut again, were read by the end of the file.

Against main, both hooks run through `coordinator_line`:

| calls of one window | main | reviewed | with the fix |
|---|---|---|---|
| whole print first, then two acts | 1, 0, 0 | 0, 0, 0 | cut line, 0, 0 |
| `cat <page> 2>&1 \| wc -c` first, then two acts | 1, 0, 0 | 0, 0, 0 | cut line, 0, 0 |
| `ls`, whole print, act | 1, 0, 0 | 1, 0, 0 | 1, cut line, 0 |
| Read tool, two acts | 0, 0, 0 | 0, 0, 0 | 0, 0, 0 |
| `cat <page> > x`, two acts | 1, 0, 0 | 1, 1, 1 | 1, 1, 1 |

So the loss against main is one line, and only when the print is the first shell or worker call. Everywhere else the commit equals main or is better.

Not proposed: to stop counting a shell print at all. The window that read the saved file whole would then be reminded at each of its acts after a real whole read, which the dispatch forbids. The fix keeps the mark and says once what may be missing. It is one text for both hosts: the one Codex print of the page I found was cut too (13,899 tokens against a limit of 11,500).

Fix, forge/hooks/budget.py. The comment over `PAGE_READ` ends `(this machine's transcripts replayed: 5 such prints)`; after the pattern:

```python
# all 5 prints reached the model as their first 2 KB: Claude Code saves a longer output to a file (30.12.2026)
PRINT_CUT = ("reminder: a shell print of forge/COORDINATOR.md can be cut by the host (Claude Code shows about 2 KB of an output over "
             "30,000 characters); if it was cut, read the page whole with the Read tool before a dispatch, accept or reject")
```

In `coordinator_line`, in place of the `if (tool == "Read" ...` block up to its `return []`:

```python
    printed = not act and "<<" not in shell and PAGE_READ.search(shell)
    if printed or tool == "Read" and COORD.search(str(ti.get("file_path", "")).strip()):
        st["said"].append("coord_read")
        return [PRINT_CUT] if printed else []
```

Test, forge/tests/test_hooks.py, in place of the last line of `test_coordinator_reminder_once_and_reset`:

```python
    # expected from: verdict 20261230-n1-batch-rereview-2.md finding E: the host may cut the print, so it is said once
    out = call(root, tp, "Bash", agent=None, command="cd x && sed -n 1,149p forge/COORDINATOR.md")[1]
    assert "can be cut by the host" in out and not seen(out) and not ask(jr)
```

Page, forge/docs/session.md, after the sentence that ends `or a git commit.`: `A shell command that prints the page counts as reading it, and one line then says that the host may have cut the print.` The commit's `docs:` line names the page.

Run in a scratch clone: the changed test is red on the reviewed hook (assertion) and green with the fix; complexity 14.

## Notes, no fix asked

- Forms that still set the mark without a whole print: `| head -5`, `| tail -5`, `| sed -n 27p`, `| rg x`, `2>&1 | wc -c`, `&> x`, `| Out-File x`, `-TotalCount 5`, `| Select-Object -Skip 26 -First 1`, `head -20`, and a quoted `; cat <page>` in a command that is no act. None occurs as a mark in the replay. With E each prints the cut line, so none is worse than main.
- Reads that get a reminder too many, as allowed: `head -c 60000 <page>`, `nl -ba <page>`, `sed -n '1,$p' <page>`, `$t = Get-Content -Raw <page>`, a print in one command with an act. A plain `cat` or the Read tool ends it.
- `PAGE_READ` took 10 s on a made-up command of 20,000 empty lines in a row. No real command of that shape was looked for.

## The critic's questions

- Q1 fit to the spec: blocker -- E
- Q2 silent points: fit_with_fixes -- "read" was taken as "the command prints it" (E)
- Q3 seams: fit -- local edits
- Q4 class: fit -- B, C, D have no sibling left (`git grep` of the three old wordings finds the review files only)
- Q5 tests: fit_with_fixes -- the five new rows kill their mutants; the last row fixes the silence E is about
- Q6 duplication and consistency: none found: `coordinator_line` and `PAGE_READ` have one definition and one caller in forge's code
- Q7 code quality: fit -- complexity 13
- Q8 hygiene: fit -- `git diff --check` prints nothing
- Q9 ratchets: fit -- no row touched
- Q10 frame: n/a -- forge tools only; VARIETY: nothing blocks on an unknown value
- Q11 judgment in code: fit -- a print, no refusal
- Q12 one road: fit -- one text and one test for both hosts, kept by the fix
- factory node: n/a -- no factory file in the diff
- otherwise: fit_with_fixes -- the case tried was a command that prints the page while the host does not show it (E)
- docs: fit for this commit; the fix of E changes what a person sees and brings its sentence
- reworded sentences against their bodies: fit_with_fixes -- "5 whole prints" (E); B and C hold

class completeness: hosts (Claude Code Read, Bash, PowerShell; Codex `exec_command`, `shell_command`); command shape (whole, part, count, copy, pipe, redirect, heredoc, quoted mention, other file); place in the window (first call, later); what the host shows (whole, saved to a file, cut).

replacement texts: E (code, comment, test, page sentence) re-read; not re-read: none. The code was run on the five sequences of the table, a PowerShell print, and 55 commands: the forms of the trail and of the first two notes.

## Probe

Scratch clone at 29c6a15d2, clean before the first and after the last; control `test_hooks.py -k coordinator_reminder`: 1 passed. Target budget.py, all three red by assertion in the new rows:
- `not act and` dropped: `outcome: killed` (the commit-message row)
- the `"<<"` test dropped: red on the heredoc row; my trim of the output cut the outcome line itself
- `wc` taken out of the pattern: `outcome: killed` (the `| wc -c` row)

## Trail

- Read: the commit without its review files, the re-review, `coordinator_line` here and at origin/main e465e9067, `codex_hook.py::calls`, session.md on the reminder, ROLES.md critic section.
- Narrow run in the reviewed tree: `python -B -m pytest -q forge/tests/test_hooks.py -k coordinator_reminder` -> `1 passed, 454 deselected`. `git status --porcelain` there prints nothing, before and after.
- Finding A's eight forms (`>`, `>>`, the commit message, the heredoc, `| wc -c`, `.bak`, `sed -n 58p`, `sed -n 27p`): no mark, one reminder each. Sixteen whole or long prints, among them `cat`, `head -149`, `sed -n 1,149p`, quoted, after `cd x &&`, with `2>/dev/null`: the mark, no reminder. Fifteen Codex commands through `codex_hook.calls`, each as `exec_command` and as `shell_command`: the same answer for both; `Get-Content -Raw` with a relative, a quoted and a full Windows path sets the mark. The Read tool with a Windows and a slash path sets it; the project's own COORDINATOR.md does not.
- Transcripts: `*forge2-repo*/*.jsonl` under the Claude Code projects folder, sidechains left out. The re-review counted 14 windows with the old pattern; I replayed the new one only.
- Not checked: CI of this branch; other tests; a live Codex hook call (that its shell call reaches the hook under these tool names is read from codex_hook.py: estimate, not verified).
