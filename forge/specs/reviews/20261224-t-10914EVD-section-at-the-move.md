# Verdict: t-10914EVD, the section "Dispatch form" at the move (critic, t-10921EVD, 24.12.2026)

Reviewed: 808af92f..818a5f48 (4 files), against `20261224-rules-round-statements.md`, Node A, and the Lead's four rulings in the dispatch.

t-10914EVD: blocker -- the code does what the statement says, but in the form the Lead really uses `new`, the section goes into a file, the mark is set, and the Lead never sees the rule the start line told it to skip (F1)
failure_class: spec -- the statement ties the mark to the print, not to the text reaching the agent, and names no edge for redirected output

## Verdict lines

- fit to the statement: fit -- every named edge holds in the code and has a row, except the silent one (F1)
- tests: fit -- three mutants killed; no duplicate row found; one unnamed edit of two old rows (F4)
- one road: fit -- no language, project or host name in the diff; both pages go through `section(root, rel, head)`
- factory node: n/a -- nothing under `factory/`
- VARIETY: fit -- an unknown session, state or page never refuses; it prints the whole section or one line with the reason
- DUPLICATION AND CONSISTENCY: none new -- grep for `## ` readers over forge/tools, forge/hooks, measure/tools gives `dispatch.py::section` and an older one, `measure/tools/seeded.py:1614`, which this diff did not create
- CODE QUALITY: fit_with_fixes -- F3
- size: fit -- 52 added nonblank lines in tools and hooks, limit 60
- class completeness: axis 1 walked (one road for one action: `retry_rule`, `form_text`, `rules_text` share the reader); neighbours of F1 walked: file redirect, `| tail`, `| head`, `cut`, after compaction. `retry_rule` has the same delivery gap (F1, last paragraph)

## Findings

**F1, blocks. `forge/tools/dispatch.py::move_rule` with `forge/hooks/session_start.py::rules_text`: the mark is set although nobody saw the text.**
Surface: delivery of a printed rule through the caller's shell.

Input: the Lead's own command form, first `new` after a compaction: `python -B forge/tools/dispatch.py new ... > crit.txt 2>&1; echo $?; grep "^task\|^missing\|^ok" crit.txt`.
Replayed on a clone of 818a5f48 with a hook state file:
- the agent sees `0`, `task: t-10917KZK`, `ok`, and nothing else;
- the file holds the whole section; `said` is `['form_told']`;
- the next, unredirected `new` prints `rule of this move: ... (printed earlier in this session; ...)`, which is untrue for the agent.

How common, by the transcript of session 1bb43bad: five critic dispatches went to a file and only a `grep` of it was shown. Of two batches of three builder dispatches, also to files, the one that was issued was shown by `tail -n 6 ... | cut -c1-200`, which gives part of the section with its lines cut. Another builder dispatch was shown by `cut -c1-700 | head -60`. Only the designer dispatch (`| tail -40`) would have shown the section whole. This is one session; no other transcript is on this host.

Consequence: the start line withdraws the section and its replacement does not arrive. That is worse than before the diff for every such session.

Options, the decision is the Lead's:
- (a) recommended: deliver it from `budget.py` as `additionalContext`, as `coordinator_line` does, when main's shell call holds `dispatch.py ... new`. That channel does not pass through the caller's redirect. `dispatch.py new` keeps its print for a session with no state file. Costs: it reopens "budget.py itself is not changed", and the text would also come at a `new` that is then refused.
- (b) smaller, weaker: the start line names the command, `python -B forge/tools/dispatch.py form`, to run before the first `new`. It relies on voluntary reading, which the plan rejects (W-578PGG).
- (c) keep today's start line until (a) stands; the print then only adds.
- Not an option: detecting a redirect in `dispatch.py`. I measured stdout of a plain Bash call here: it is already a regular file.

A row for whichever is chosen: output redirected, first `new` of a session, the rule still reaches the agent or the next `new` prints it whole.
The older `retry_rule` print is lost by the same redirect; option (a) could carry it too. The fix round should say whether it does.

**F2, does not block. `forge/hooks/session_start.py:878`: the boundary cannot be followed with the Read tool as written.**
Read takes line numbers, the line gives a heading. In session 1bb43bad both reads of the page were whole-file (57,741 characters each). Without a Grep first, the 5,212 bytes are not saved. Fix: compute the line number when printing and add it, e.g. `(lines 1-175)`; computed at each start, it cannot go stale the way a written number does.

**F3, does not block. `forge/tools/dispatch.py::spec_line`** has a local variable `section` that now hides the new module function `section`. Harmless today. Fix: rename the local, e.g. `place`.

**F4, does not block. `forge/tests/test_dispatch_paths.py:332` and `:344`**: two existing rows gained `.replace(str(tmp_path), "")`; the commit message does not say so or why. The change does not weaken them for owns lines, which print under `/wt`. My guess at the reason: a temporary path holding a task id. Fix: one clause in the hand-back or the next commit.

## Question 1: the edges

| Edge | Code | Row | Result |
| --- | --- | --- | --- |
| no state file, unreadable, unsafe id, budget.py not loadable | `move_rule`, the `try` block | `test_move_rule_edges`, rows 1-4 | whole section, no mark, no file made |
| heading absent, twice, blank; page absent, not UTF-8 | `section`, `form_text` | `test_move_rule_edges`, rows 5-9 | one line with the reason, no mark; exit 0 of `new` is shown with the page absent (`test_rule_once_a_session`) |
| boundary only when the heading stands once and last; an exception gives the old line | `rules_text`, third value of `section` | `test_start_names_the_boundary`, `test_start_mark_reset_and_a_broken_reader` | holds |
| whole, then one line, then whole after `clear_marks`; a refused `new` prints and marks nothing | `new`, `move_rule` | `test_rule_once_a_session` | holds |
| start print inside its cap | `fit`, CAP 9500 | `test_cap_at_the_boot_page_ceiling_on_the_cloud_host`, on the real page | 9,305 bytes on my clone, green |
| `retry_rule` byte-identical | `retry_rule` | old rows | old and new compared on 14 page forms, 0 differ |
| the text does not reach the agent | none | none | F1 |

A fenced heading is out of scope by ruling; from the code, it can only lead to the old start line or a `rule not printed` line.

## Question 2: who is told to stop and does not get it

- Claude Code with hooks, local or cloud: yes, whenever the first `new` is redirected or filtered (F1). Unredirected, or with `| tail -40`: it arrives whole.
- `--session` or FORGE_SESSION with no state file: whole at every `new`. Safe, repetitive.
- Neither: `new` is refused with `no session id`, so nothing is due.
- Codex: `.codex/hooks.json` registers the same SessionStart and PreToolUse hooks, so the logic is the same. Whether Codex fires SessionStart after a compaction is not measurable here; if it does not, the mark survives and one line comes instead of the section.
- Role of the dispatch: no condition in the code, so critic and scout dispatches print it too (my replay used `--role critic`).
- An Architect who writes specs but never runs `new` never gets the section from the tool. The plan accepts this ("a session without dispatches does not pay"). `architect.md` and `architect.toml` still say to read the page, with no boundary.
- A session id that differs from the hook's (an old id reused after /clear) would keep the old mark. From reading only, not replayed.

## Question 3: the reminder of budget.py

A Read up to the boundary satisfies it: `coord_read` is set and a later `journal.py --event accept` prints no reminder. Two older weaknesses stay: a Read of one line satisfies it too, and a read by `sed` or `cat` does not, so it reminds once. The boundary makes the `sed` form more likely; it is a print, not a refusal.

## Question 4: compaction, clear, resume

Replayed: `resume` and `startup` keep `form_told`; `compact` and `clear` remove it. No row pins `resume` for this mark; the source filter is older code. The live hook after a real compaction was not observed with this commit.

## Question 5: does it arrive whole

- The section is 5,212 bytes at 818a5f48 and 4,683 at c28311d4, not about 14,000. The 14,000 may be the full output of `new`: the Lead's builder file `C.txt` is 14,698 bytes.
- Harness: a Bash result of 29,974 characters came through uncut in session 1bb43bad. 14,698 plus about 5,300 stays below that. The exact limit was not measured.
- `trim.py` keeps the last 30 lines by default; the print is 15 lines and stands last, so it passes. No hook applies `trim.py` by itself.
- What does cut it: the redirect (F1), and `cut -c1-400`, since the longest line of the section is 799 characters.

## Trail

- Read: the diff; statements file, Node A; the plan; `budget.py` (state, marks, `coordinator_line`, `evaluate`); `session_start.py` from `archive_note` to the end; `dispatch.py` (`read_text` to `spec_line`, `prepared`, `new`, `main`); `_io.py::tool_module`; `codex_hook.py`; `trim.py` head; `.claude/settings.json`; `.codex/hooks.json`; `test_start_cloud.py` head.
- DoD, in /home/user/wt/t-10914EVD (clean, HEAD 818a5f48): `python -B -m pytest forge/tests/test_start_tools.py -q -p no:cacheprovider` -> `79 passed in 17.20s`.
- In my clone of 818a5f48: `test_start_cloud.py` and `test_dispatch_paths.py` -> `152 passed in 8.07s` (run after the probes, on the restored tree).
- Probes, `mutate_once.py --root <my clone>`; the runner runs the unmutated control first and stops unless it passes. The clone was used instead of the builder's tree because the builder may still be working there.
  1. `if not code:` -> `if True:` in `new`: `test_rule_once_a_session` failed at its assertion, `outcome: killed`
  2. `[-1:] == [head]` -> `[-1:] != []` in `section`: one row of `test_start_names_the_boundary` failed, `outcome: killed`
  3. `"form_told"` removed from `reset_coordinator_mark`: `test_start_mark_reset_and_a_broken_reader` failed, `outcome: killed`
  `git status --porcelain` printed nothing afterwards.
- Replay and comparison scripts: `replay.py`, `rr.py`, `an2.py` in /tmp/claude-0/s/687701159048/scratchpad/t-10921EVD-w.
- Not judged: the complexity ratchet (`not judged here: python 3.13, basis 3.12`) and the clone ratchet (no baseline at the base); CI judges both on the pull request. The builder's final witness is with the Lead.
- Architecture: the commit names no AR-n; I did not walk the frame spec's section 1.
