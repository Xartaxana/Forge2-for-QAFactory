# t-10923EVD: closing look at the fix rounds of Node A, Node D and Node B's rewrite

Reviewed: tree /home/user/wt/int at 48b40b4a (clean before and after). Diffs: `baa0deea..bd7881f7 -- forge`, `20a310c3`, `48b40b4a`, first line of `forge/COORDINATOR.md` (d5bf704f). Against "Node A, fix round 1", "Node D" and F1-F3 of the rewrite's verdict.

## Verdict lines

- **whole round: blocker** -- one finding, N1: `dispatch.py new` called through a shell variable gets no section. The Lead's first three dispatching calls after the 00:44 compaction had that form.
- pilot F1 (the redirect loses the section): blocker -- the redirect case is fixed, but the consequence stays for the variable form (N1)
- pilot F2 (line number in the start line): fit -- `lines 1-155`; the heading is line 156
- pilot F3 (local `section` in `spec_line`): fit -- renamed `place`
- pilot F4 (why two old rows strip the temp path): fit -- the commit message of 46c42fd0 says it
- rewrite F1 (`index.lock` left by a killed status): fit -- flag in `foreign_write.py`; siblings `snapshot.py` and `session_start.py` replayed, no lock left
- rewrite F2 (a person's git settings): fit -- `color.status=false`, `--no-branch`; the test repository sets both settings
- rewrite F3 (which tree is listed): fit -- row `git -C d add -A` added
- Node D item 1 (one text in header, check and prepare): fit
- Node D item 2 (read by `ci_args`, no substring): fit -- probe 2 killed
- Node D item 3 (`ci jobs:` silent after the addition, kept with a ci.py run): fit
- Node D edges: fit -- all six have a row
- COORDINATOR.md first line: fit once N1 is fixed; until then it claims more than the hook does
- 48b40b4a: fit -- the flag changes no result; the two suppress marks are gone, and the lambda became a function with the same behaviour
- tests: fit_with_fixes -- the row for N1 is missing; no duplicate row found; both probes killed
- one road: fit -- no language, project or host name in the added code; `script_args` now serves `ci.py` and `dispatch.py`
- factory node: n/a -- nothing under `factory/`
- VARIETY: fit_with_fixes -- N3: two unknown states drop the section silently
- architecture: no AR-n is named in 46c42fd0 or bd7881f7; the rule touched is AR-27 (an unknown is said, never silent), see N3. Name it in the fix commit
- DUPLICATION AND CONSISTENCY: none found: grepped `form_told|FORM_SEEN|move_rule|prints at the move` over forge, .claude, .codex, factory, measure; one delivery is left, no dead name
- CODE QUALITY: fit -- `form_line`, `with_ci_run`, `script_args`, `runs_new` are short, no dead branch
- size: Node D 11 added nonblank lines (limit 12). Node A 63 against 808af92f with docstrings and comments counted (limit 60 is for code lines)
- class completeness: axis 1 walked for the delivery (39 command forms, below) and for `git status` under a timeout (no further one in forge/hooks or forge/tools)
- failure_class: capability

## Findings

**N1. Blocks. `forge/tools/dispatch.py::runs_new`: a call through a shell variable is not seen as a run.**
Surface: recognising the move in the command text.

Input: `D="python -B forge/tools/dispatch.py new --role builder ..."`, next line `$D --task ... > f 2>&1`. Output: `runs_new` is False, so there is no section and no mark. The spec says "the first shell call of a session that runs `dispatch.py ... new`".

This is a form in real use. I ran `runs_new` over main's Bash calls in the transcript of session 1bb43bad. After the compaction at 00:44 the dispatching calls were:

| time | dispatch | form | `runs_new` |
|---|---|---|---|
| 00:48:21 | designer | `$D --role designer` | False |
| 00:49:33 | three builders | `$D` | False |
| 00:49:55 | the same three, repeated | `$D` | False |
| 00:57:41 | critic | direct | True |

Only a `dispatch.py new --help` at 00:47 would have brought the section earlier, by luck. The start line has told the Lead to stop at line 155 because the rest "comes by itself", so those dispatches go out without the rule. Unlike the first round, no mark is set, so a later direct call still delivers.

Fix, tried in a scratch copy: before `script_args`, replace `$NAME` and `${NAME}` by the value of a `NAME=...` in the same command whose value holds `dispatch.py`:

    for name, _, value in re.findall(r"""(?m)(?:^|[\s;&])(\w+)=(["']?)([^"'\n;]*dispatch\.py[^"'\n;]*)\2""", text):
        text = re.sub(r"\$(?:%s\b|\{%s\})" % (name, name), lambda m: value, text)

Over the 112 Bash calls on this host that name dispatch.py it changes exactly the three above; of my 39 forms it changes only the variable one. Add one row to `test_form_comes_with_dispatch_new`.

Other forms not seen: `py -3 forge/tools/dispatch.py new`, backticks, `bash -c '...'`, the script run without python. None is in the transcripts. `py -3` is a normal Windows form and the owner has a Windows machine: cover it in the same fix or say why not.

**N2. Does not block. `forge/hooks/budget.py::form_line`: `except Exception` does not catch `SystemExit`.**
With a `dispatch.py` that calls `sys.exit(2)` while loading, the hook exits 2 and the Lead's `new` call is refused. No module on this path does that today (`sys.exit` in dispatch, journal and ratchets stands only inside functions or under `__main__`). Fix: `except (Exception, SystemExit)`; `_io.py` already catches it in two places.

**N3. Does not block. `forge/hooks/budget.py::evaluate`: two early returns skip the section.**
With `forge/caps.json` absent, `new` gives only `caps missing: ...` (replayed). With an unreadable state file the return comes before `form_line` too (by reading). Both print their own line on every call, but neither says that the promised section is not coming. Fix: add `form_line` to both returns; without a saved mark it repeats, which is the safe direction. If the Lead reads "any error: no line" as covering this, say so in the statement.

## Answers

**1. The sinking case, through the real script with a state file.** Command: `new ... > crit.txt 2>&1; echo $?; grep "^task\|^missing\|^ok" crit.txt`.

| step | exit | section in the hook's JSON | context bytes |
|---|---|---|---|
| first `new` | 0 | 1 | 4,905 |
| second `new` | 0 | 0 | 0 |
| after `resume` | 0 | 0 | 0 |
| after `compact` | 0 | 1 | 4,991 |
| the next one | 0 | 0 | 0 |

The delivered lines equal the page's section, 12 of 12. It also works live: the transcript holds a `hook_additional_context` record with the section at 01:23:57, for a redirected `new`.

**2. Cost and risk on other calls.** Medians of 15 runs, whole process:

| call | old | new |
|---|---|---|
| `ls` | 60, 60 ms | 59, 56 ms |
| `cat forge/tools/dispatch.py` | 57, 56 ms | 58, 62 ms |
| text that only mentions `dispatch.py new`, before the mark | 64, 54 ms | 81, 83 ms |
| first real `new` | 46 ms | 78 ms |

After the mark there is no extra cost. The cheap pattern is slow only on odd input: 100 KB with 200 mentions and no word "new" takes 0.14 s, with 1,000 mentions 0.85 s. I ask for no fix there.
Errors: syntax error, recursion, missing function and missing file in `dispatch.py` all give exit 0, no section and no mark, and the next ordinary call is normal. The one exception is N2.

**3. `lines 1-<n>`.** Right: 155, and line 156 is `## Dispatch form`. The start print is 9,424 bytes after a compaction on my clone, 76 below its cap of 9,500.

**4. Node D.** Five real `new` calls on a clone: the printed `DoD:` line equals the stored `dod` in all five. `check` receives the same variable (by reading). `journal.dod_command` returns the dispatcher's own first span every time, also when prose stands before it. `cat forge/tools/ci.py` in the DoD does not count as a run; `cd x && python -B forge/tools/ci.py --only lint` does.

**5. `--no-optional-locks`.** No result changes. In a repository with a touched, a changed, a moved and an untracked file, `status --short` is identical with and without it; the only difference is that the index is not refreshed on disk. Commands that need a lock still work: `worktree remove` refuses a dirty tree (128) and removes a clean one (0), `branch -d` and `config` write. With a scan held open: the old `git_run` and `snapshot.git` leave `index.lock`, the new ones do not.

## Trail

- `python -B -m pytest forge/tests/test_dispatch_paths.py -q -p no:cacheprovider` in /home/user/wt/int -> `154 passed in 8.16s`
- `test_hooks.py -k "form_ or coordinator or names_the_changes"` -> `19 passed, 350 deselected in 4.15s`
- Probes, `mutate_once.py --root /home/user/wt/int`, unmutated control run by the runner:
  1. `budget.py`, `st["said"].append("form_told")` -> `pass`: `test_form_once_a_session_beside_a_cap_warning` failed at its assertion, `outcome: killed`
  2. `dispatch.py::with_ci_run`, the `ci_args` test -> `"ci.py" in dod`: 1 failed, 8 passed, `outcome: killed`. The dispatch asked for one probe; this one answers Node D item 2
- `git status --porcelain` in the tree prints nothing after them.
- CI: run 51481997396 on the pull request was `in_progress` when I looked; ratchets are not judged here.
- Read: the diffs; the statements file; both earlier verdicts; `budget.py` constants, `state_of`, `call_of`, `coordinator_line`, `form_line`, `evaluate` to the end; `dispatch.py` readers, `script_args` to `with_ci_run`, `prepared`, `new`; `session_start.py` `git_run`, `rules_text`, `reset_coordinator_mark`; `snapshot.py`; `_io.py` `tool_module`, `guard`, `run_root`; `journal.py::dod_command`.
- Scripts and clones of 48b40b4a and baa0deea: /tmp/claude-0/s/687701159048/scratchpad/t-10923EVD-1 (`replay.py`, `seq.py`, `forms.py`, `cost.py`, `err.py`, `noded.py`, `lock.py`, `proto.py`).
- Two of my own commands were refused by the forge hooks: one named the hook's state folder, one was `git add -A` in a folder not yet made. I reran them without those parts.
- Not checked: Codex, Windows, and compaction with the new code in a live session (replayed only).
