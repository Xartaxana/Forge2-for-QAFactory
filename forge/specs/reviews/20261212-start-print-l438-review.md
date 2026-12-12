# Code review: L-438PKP start print (builder t-10241PKP, commit 7429d769)

critic t-10243PKP, 12.12.2026. Contract: the DoD of b-l438.prompt. Parent 33336f9d. Witness from the scratch clone /tmp/claude-0/s/677096537136/scratchpad/t-10243PKP-1/r on w/t-10241PKP.

## Verdict lines

- commit 7429d769: blocker -- F1, F3 and F4 block the merge. The fix round is small (about 10 lines and no new test file). failure_class: recon (F1), capability (F3, F4).
- worklist.unclosed_cards: blocker -- F1 (a second `node:` grammar that drifts from its writer), F2 (one malformed line turns the whole line into an unreadable unknown).
- session_start new lines: blocker -- F3 (the cut forms drop the counts, and the cards door does not show the selection), F4 (a literal 5 where every neighbour uses ROWS_MAX, and a docstring that says it uses ROWS_MAX).
- one road: blocker -- F1. forge/hooks/dispatch_line.py:33 `NODE` writes the field and the builder added a second parser of it with another grammar.
- DUPLICATION AND CONSISTENCY: blocker -- F1. Also F4: listing() is the fifth "first N and k more" in session_start.py (the others are at lines 112, 332, 489, 604), and it is the only one that is not on ROWS_MAX.
- CODE QUALITY: fit_with_fixes -- F4's docstring says something the code does not do. Complexity is in bounds: unclosed_cards 16, merged_text 7, render 8, limit 20. No function is over 60 lines or 3 nesting levels.
- tests: fit_with_fixes -- F6 (two traced mutants survive), F7 (rule 2 needs a Layer-3 line, spec), F8 (the weakest world to cut). Every expected value has an `expected from:` naming the card DoD. Rule 5 volume holds: 68 test lines against 73 code lines (numstat). New rows took 0.31 s and 0.09 s.
- cap and start budget: fit_with_fixes (spec) -- F9. Measured on the real main checkout: the start text goes from 8982 to 9421 of 9500 bytes. Budget cost is 0.012 s plus 0.038 s against 30 s.
- VARIETY: fit_with_fixes -- an unknown from git or from the list is said as `unknown -- <why>`, never as 0 and never a crash. F2 is a bad why on a malformed line.
- architecture: n/a -- the AR-n invariants are the factory frame spec's, and this diff touches forge only. The commit carries `axis 1: covered` and `tier: builder`. The selection is a join over records and journal entries, so code judges data (AR-29 sense).
- factory node: n/a -- no factory/ path in the diff.
- ratchets: no CI run -- the branch is local and not pushed, so the PR's all-green is the judge. No budgets.json row is added or raised (`forge_code` ceiling null).
- class completeness: walked the twin parser (dispatch_line NODE), the sibling readers journal.states/open_tasks, the neighbouring cut forms in the same file (cut_open, cut_work, nb_parts, worktrees_text), the ROWS_MAX listings (lines 112, 332, 489, 604), the docstring siblings (module "Cut order" paragraph, render docstring) and the mechanisms.json row the diff edits (cost field). The leftovers are named in F1, F3, F4 and F5.
- probe: none -- forge 2 has no mutation runner with `--root` (`ls forge/tools | grep -iE "mut|probe"` printed nothing; the same command for trim found trim.py). F6's mutants are traced, not run.

## Findings

F1 (blocks merge; recon). forge/tools/worklist.py:331 `NODE_RE = re.compile(r"node:\s*([^\s;,]+)")` re-implements forge/hooks/dispatch_line.py:33 `NODE = re.compile(r"\bnode:\s*([A-Za-z0-9_-]+)")`. dispatch_line writes the `node:` field with that grammar (dispatch_line.py:99, `" node: %s"`). The two grammars differ:
- On the input note `node: L-1.` or `(node: L-1)`, unclosed_cards returns [], so the card is silently missed. Direct call: "trailing dot []", "paren []".
- On the input `subnode: L-1`, it lists L-1, because there is no `\b`.

On today's journals the two agree: 1073 dispatch notes carry node: and none differ. So this is drift waiting to happen, not a live miss. The builder's claim "no other node: parser exists" did not search forge/hooks. My grep finds dispatch_line.py:33, and the same grep finds worklist.py:331 as the positive control.

Fix in this round: copy NODE's pattern text byte for byte and add a comment naming its writer and twin, the same way dispatch_line.py carries journal's TASK text. Proposed node (the Lead opens it and issues the id; this card's non-goals forbid editing dispatch_line.py): give the grammar one home in journal.py, the journal's tool, and have dispatch_line.py and worklist.py read it.

F2 (fix in this round, not blocking: 0 of 1430 real dispatch lines are malformed). Surface: the journal object shape that journal.load lets through. load checks only that `task` and `event` are strings *when present* (journal.py `load`), so a dispatch object with no `task` passes. unclosed_cards then fails:
- Missing task: `o["task"]` (worklist.py, first loop) raises KeyError. The hook prints `cards to close or note: unknown -- 'task'`.
- A `note` that is null: the regex search raises TypeError.

Either way, one bad line hides every card, and the why does not name the line. The sibling reader journal.states skips such entries (`o.get("task", "")`, `if not t: continue`). Fix: read `o.get("task")` and `o.get("note")` only when they are str, and skip otherwise, as states does. I walked the neighbours: an unreadable line (obj None) is handled (row 6), and history entries with no date are handled (`""`).

F3 (blocks merge; capability). session_start.py mb_parts (new, at about lines 462-465): both cut forms throw away the count. The cards cut points at `python -B forge/tools/worklist.py list`, which does not print this selection; the builder said so in its own snag. In the same file, every other cut form keeps its number: cut_open (t-9651, "owner 08.12: was information lost"), cut_work, nb_parts `[cut: %d live neighbours ...]`, worktrees `[cut: %d rows; git worktree list]`.

Scenario: a start that reaches cut 4 shows `[cut: cards to close or note; python -B forge/tools/worklist.py list]`. The Lead runs that command and cannot tell which cards, or how many, are owed.

The spec only said "with a cut form", so the builder's choice was not the safe one. Fix: keep the counts, for example `merged branches on origin: 19 [cut: names; git branch -r --merged refs/remotes/origin/main]` and `cards to close or note: 4 [cut: names]`. Name no door for the cards line, or name one that exists.

F4 (blocks merge; capability). session_start.py `listing` (new, at about lines 439-443) hard-codes `items[:5]` and `> 5`, but its docstring says "the first ROWS_MAX-bounded 5 items". ROWS_MAX comes from limits.json (session_start.py:53, `HIO.DEFAULTS["rows_max"]`, applied in apply_limits). The four neighbouring listings read it.

Scenario: limits.json sets `rows_max: 3`. Neighbours and worktrees then show 3 rows while the two new lines still show 5.

Fix: use ROWS_MAX (the default 5 still meets the DoD's "first 5"). Same artifact, same class, three docs that no longer match the code:
- the module "Cut order" paragraph (session_start.py docstring), which lists the group-4 pieces without the two new lines;
- the render() docstring, which has the same gap;
- forge/mechanisms.json, the session_start row this diff edits, whose `cost` still says "698 nonblank lines". The file now has 735 (`grep -c .`).

## Tests (Q5)

F6 (fix in this round, not blocking). Traced mutants, not run (no runner):
- (a) In unclosed_cards `live = {... if s and t in node}`, change `s` to `s == "open"`. A pending task (returned, not yet accepted) with the card's node no longer keeps the card off the list. No row has a pending task, so the mutant survives. My direct call on the real code gives the right answer (`pending other []`), so this is a gap in killing power, not a bug. Fix: change row 5's rejected task into one more row with a `return`, or put the return in row 2.
- (b) In render, change `[cut >= 4]` to `[cut >= 3]` for mb/cc. The cap row only checks the final fit, so the mutant survives. That is acceptable: placement in group 4 is an internal ordering that no door shows.

Killed by tracing: dropping the origin/HEAD or origin/main exclusion (7 becomes 8 or 9), flipping the history `>` (rows 3 and 5), dropping the state filter (row 4), never cutting (`MMMM` present).

F7 (spec, the Lead's call). TESTING.md rule 2: a layer-3 table is for a listed pure function, and the list reads "none yet". The dispatch's `test:` line asked for this table without the Lead's line. The Lead adds `unclosed_cards` with its combinatorics (joins of node, accept, open task and history), or rules otherwise.

F8 (not blocking). test_merged_branches_line builds three git worlds. The one-branch world (`origin/w/x`) only re-checks listing's "≤5, no 'and k more'" branch, which test_cards_line_and_cap's one-card line already checks. It is the weakest row to cut. There are no duplicate rows in the unclosed table: six rows, six input classes.

## Seam and class notes

- COORDINATOR.md: one line, the marker appended, nothing reordered. mechanisms.json: `protects` extended in place (see F4 for cost).
- compose: mb_parts is evaluated before the dict, so worktrees_text stays LAST (the sweep). merged_text reads remote refs, which the sweep never removes. render order is `lw, mb, cc, nb`, as the DoD asks.
- `git branch -r` lists every remote. This host has only `origin` (`git remote`), so the line is true today. A second remote's merged branches would be counted "on origin". Scoping with `--list 'origin/*'` is the spec's choice; I note it and do not count it as a finding.
- F9 (spec, the Lead's call). Measured on the real main checkout with source resume, sweep and driver stubbed (size_probe.py in the trail): parent 8982 bytes, branch 9421 bytes, cut 0 in both. That leaves 79 bytes of headroom. Because the DoD put the two lines in group 4 (cut last), the next 80 bytes of growth cut the open list (cut 1) and the work-list line (cut 2) before these informational lines. Options for the Lead: drop the `origin/` prefix from the shown names (35 bytes), or move the lines to an earlier cut group.

## Spot-checks

- Builder's claim "no other node: parser": not reproduced. The grep over forge/tools and forge/hooks finds dispatch_line.py:33 and worklist.py:331.
- History date form: 1221 of 1221 work-list history dates are `YYYY-MM-DDTHH:MM:SSZ`, the same form as journal ts, so the string comparison `>` is sound (script over forge/worklist.yaml).
- Merged and cards output on the real repo (read-only calls): `merged branches on origin: 19 (last fetch): origin/claude/land-0809-1796848820, ... and 14 more` and `cards to close or note: 4: L-10 (...), L-219HOU (...), L-415PKP (...), L-424PKP (...)`. This matches the builder's report.
- Complexity: reproduced. unclosed_cards 16, limit 20 (budgets.json crap_limit).
- Red-before: the builder reports reds from functions that were absent at call time. These are new behaviours, not a defect item, so there is no red-before finding.

## Trail

Read: critic.md, CLAUDE.md, c-l438.prompt, b-l438.prompt, l438-report.md, l438.diff (whole), TESTING.md (whole); journal.py `load`, `open_tasks`, `states`; dispatch_line.py lines 20-40 and 90-110; session_start.py lines 1-36, 45-56, 120-135, 495-505, 578-590, 668-800.

```
$ python -B -m pytest -q forge/tests/test_start_tools.py forge/tests/test_worklist.py   (clone r, w/t-10241PKP)
254 passed in 11.59s
$ echo '{"source":"resume"}' | python -B forge/hooks/session_start.py | grep -E 'merged branches|cards to close'   (clone r)
merged branches on origin: 0 (last fetch)
cards to close or note: 4: L-10 (last accept t-10132PKP 2026-12-11), L-219HOU (last accept t-10022JGZ 2026-12-10), L-415PKP (last accept t-10222PKP 2026-12-12), L-424PKP (last accept t-10201PKP 2026-12-12)
$ (clone) hook output bytes: parent 8767, branch 9014; diff = the two new lines only (and the merge-driver set->ok state)
$ grep NODE regexes forge/hooks forge/tools
forge/hooks/dispatch_line.py:33:NODE = re.compile(r"\bnode:\s*([A-Za-z0-9_-]+)")
forge/tools/worklist.py:331:NODE_RE = re.compile(r"node:\s*([^\s;,]+)")
$ real journals: dispatch notes with node: 1073, grammars differ: 0; dispatch lines 1430, no task or non-str note: 0
$ unclosed_cards direct calls: dispatch w/o task RAISES KeyError 'task'; note None RAISES TypeError; "node: L-1." -> []; "(node: L-1)" -> []; "subnode: L-1" -> listed; pending other -> []
$ size_probe.py <tree> /home/user/Forge2-for-QAFactory   (can_sweep and driver_text stubbed, source resume)
parent: cut 0 8982 | cut 4 8470 ; branch: cut 0 9421 | cut 4 8622 ; emitted parent 8982, branch 9421, no markers
$ timings on the real repo: merged_text 0.012 s, cards_text 0.038 s (START_BUDGET_S 30)
$ FORGE_CI_LOCAL=1 python -B forge/tools/crap_ratchet.py --list | grep ...
unclosed_cards 16; merged_text 7; cards_text 5; listing 4; mb_parts 1; render 8; compose 7
$ git diff --numstat 33336f9d 7429d769
1 1 COORDINATOR.md; 48 3 session_start.py; 1 1 mechanisms.json; 43 0 test_start_tools.py; 25 0 test_worklist.py; 25 0 worklist.py
$ pytest -k "merged_branches or cards_line or unclosed" --durations=3
8 passed; 0.31s test_merged_branches_line, 0.09s test_cards_line_and_cap
$ git -C /home/user/Forge2-for-QAFactory status --porcelain   (after the probes)
(empty)
```

Nothing written outside this file and the scratch folder t-10243PKP-1.
