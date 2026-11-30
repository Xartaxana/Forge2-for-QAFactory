verdict: fit_with_fixes -- 0 blocking findings, 2 fixes that do not block (F1 a missing cut-order row, F2 one stale reader phrase in spec part 9). Reviewed: bd59bb1 (acceptance) and cb1e4ec (complexity split); tip ed59e00.

A (bd59bb1): fit_with_fixes.
- The hooks were moved byte for byte. The blob of cd906e0:forge/hooks/session_start.py.next is e482fbc8, and so are bd59bb1:forge/hooks/session_start.py and ed59e00's copy. For foreign_write, the .next, the placed hook and ed59e00's copy are all 644f651b.
- No K14 or door assert was lost. test_hooks.py::test_foreign_write_pane_road keeps the three tails with their codes (`--by pane` 2, `--by=pane` 2, `--word W-1` 0). test_worklist.py::test_pane_door_text_is_one keeps `fw.PANE_DOOR == wl.BY_DOOR`, now loaded from the live foreign_write.py.
- The new test_session_start_work_list_line holds four things from block (5): one line on three sources (startup, resume, compact); a failing tool gives a line; foreign words give `unknown`; no tool gives no line. It also checks the start-budget line. It does not hold the cut order (F1).
- Card B14 now agrees with D-1. Rule 2 says "the record is the take-over's one store and no journal line is written (D-1)". The amends line, the C1-4 line and both readers rows say no `takeover` event. Rules 6 and the edges name the record's history entry. A search for take-over plus journal over forge/specs/*.md, forge/*.md, forge/hooks and forge/tools found one phrase left, outside B14 (F2). For the positive control, the same search hit part5's D-1 phrases before they were filtered out.
- CI row `worklist` is built. The carriers.json row, the CLAUDE.md and COORDINATOR.md tool tags, and the three refs.json allow rows were read; each now names a built tool.

B (cb1e4ec): fit.
(a) tests: fit -- `git diff --stat bd59bb1 cb1e4ec -- forge/tests` prints nothing.
(b) order: fit. I read the old and new bodies side by side.
- cmd_add.run keeps its refusal order: kind and topic, then text, source, goal, for, then candidates (exit 4), then the record and agent_fields.
- state_fields still checks STATES first and pops the old fields, then calls one rule per state from STATE_RULES. `open` still has no field.
- The old code computed `today()` before the STATES check; now it is computed only in held_date. today() and parse_date have no side effects (worklist.py today, parse_date), so this cannot change an outcome.
- cmd_set.run keeps the order: hold refusal, session, take-over, state, for, priority/release, note, save. No save moved before a later refusal: `save` still comes after every Refuse in run().
- build_view computes the same values in the same order; `group_key` replaces the lambda.
(c) black box: fit. Byte copies of worklist.py from both commits (git archive into a scratch folder) ran 76 commands each, on fixture roots built the same way, with WORKLIST_TODAY=2026-11-27. Paths, timestamps and 40-64-character hex strings were normalised. The commands: add refused on each argument, with candidates, with --new, question, idea with goal and for, priority with and without a session; repeat; set to every state with and without its field; in_work, the hold refusal, take-over refused and accepted (a newline, a leading space, combined with a bad state); owner-set by word and by pane; agent priority against an owner field; view, view --json, view --for, view --release, line, list (all forms), ids; check before and after git, with a tag, after a hand edit, then reseal. Result: `commands: 76, differing: 0, exit codes (old): [(0, 37), (1, 1), (2, 37), (4, 1)], store equal: True`. Positive control: the same harness, with round four's 5228f3e as "new", reports `differing: 1` at the leading-space take-over (the old journal-line print).
(d) crap: fit -- `python -B forge/tools/ci.py --only crap --base origin/main --head HEAD`, exit 0, printed no `new:` and no FAIL. Its verdict lines were `not judged: coverage not importable`, `born: 9ef12f4c10f6 holds no forge/baselines/crap.json, raises not judged` and `not judged here: crap`. So this machine checks no raises against a baseline; CI judges them. Complexity per function: cmd_add.run 5, state_fields 4, cmd_set.run 16, build_view 8, view_counts 15. The highest in worklist.py is 18 (cmd_check, cmd_reseal.run, field_problems), all at or below 20. Every new helper is reached by in-process rows (wl.main in the box): candidates (exit 4), --redecide (5 rows), --probe-who, --answer, dropped, --commit, --take-over (3), view/--json and line.
(e) note, not a finding: check_kind_topic, new_record, show_candidates, held_date, card_of, group_key, visible_records and view_counts each have one caller and add only a name. No branch was hidden; (b) and (c) cover them. The STATE_RULES functions share one signature, so dropped_fields and in_work_fields take arguments they do not read; the table needs that.

tests (Q5): fit_with_fixes -- F1.
duplication and consistency: none found. The split moves code without copying it: a grep of the old inline bodies in worklist.py gives `unknown %s %r` 1, `take-over is for` 1, and `candidates shown` 2 (the refusal in show_candidates, plus the docstring's exit-code line).
code quality: fit -- the largest new function is view_counts (complexity 15, 13 lines), with no nesting over 3.
one road / VARIETY: fit -- no branch on a name was added.
class completeness: walked the other cut pieces of render (open list, checklist, rows: test_session_start_crash_and_cap holds open and checklist; the rows marker is held at test_hooks.py `[cut: rows]`), the B14 sibling texts (part5 rules 2, 6, edges, amends, readers; part9 readers), and all four split functions.
probe: 1 mutant on a byte copy (scratch mut2103c, git archive ed59e00): in render, the work list and the checklist swap cut thresholds (work list at cut >= 3, checklist at cut >= 2). Result: survived, `53 passed` on `-k session_start`, the same as the control's `53 passed`. Restore checked by sha256 (a253f6b7... on both sides).

## Findings
F1. forge/tests/test_hooks.py -- fix before merge, does not block. Card B11 block (5) sets the cut order as open list, work list line, checklist, rows. No row pins where the work list sits in that order: the swap mutant above survived. Smallest form, one row: build `p` with non-empty `check` and `work` (copy the parts from an existing start row, or set the keys by hand). Assert that `sst.render(p, 2)` contains `[cut: work list]` and `p["check"]`, and that `sst.render(p, 3)` contains `[cut: checklist]`.
F2. forge/specs/20261126-forge2-light-factory-spec-part9.md, section 6 (Readers of every touched file), journal.py row -- does not block. It still says "`worklist.py` (take-over line -- unchanged)". After D-1, worklist.py writes no take-over line. Smallest fix: replace it with "`worklist.py` (the session id and the lock; no take-over line, D-1)", the words part5 already uses. This is the Lead's edit, in the next acceptance commit or as a list record.

## Spot-checks
- Builder claim "no row edited or added": (a) above. Claim "test_worklist.py 52 passed": my run of `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_hooks.py -q` gave `291 passed in 105.29s`. The moved and new rows alone (`-k "work_list_line or pane_road or crash_and_cap"`) gave `6 passed`.
- Builder claim "after 5, 4, 16, 8": reproduced from the crap output above.

## Trail
- `git log --oneline --graph -6 ed59e00`; `git show bd59bb1 --stat`; `git show cb1e4ec --stat`; `git rev-parse <c>:<hook>` for the byte-moves.
- `git diff cd906e0 bd59bb1 -- forge/tests forge/ci-jobs.json forge/carriers.json CLAUDE.md forge/COORDINATOR.md forge/refs.json`; `git show bd59bb1 -- <part5>`.
- B14 searches: grep of `takeover|take-over|journal l` over part5 with context; grep of take-over near journal over specs, forge/*.md, hooks and tools.
- `git diff bd59bb1 cb1e4ec -- forge/tools/worklist.py` read whole; `git show bd59bb1:forge/tools/worklist.py` for the old build_view.
- scratch cmp2103/compare.py (76 commands), its control ctl.py (5228f3e); the crap command once; mut2103c mutant; the test runs above. The worktree's only untracked file, logs/journal/git-hooks.jsonl, is not mine and was left untouched.
