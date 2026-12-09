# Critic t-9236: re-review of the dispatch context draft r1 (t-9233, 0972d12 against 3a5ea7a)

Plan gate. `base 1b783ac3 is origin/main: yes` (the main checkout's `main` d5dda47 is an ancestor, 56 commits behind). Worktree clean at review. Section 6 decisions are listed, not re-decided.

## Verdict lines

- draft r1 (whole): blocker -- 2 blocking (N1: a false key premise brought back by the rewrite, so finding 10 is not fully fixed; N2: refs red from the draft's own L id), 8 not blocking (N3-N10; fix in the same round). failure_class: recon (the T9 context block was not produced before the key text was written).
- finding 1: fixed -- N1 DoD has `--base origin/main` on size_ratchet and rule_cuts; 4.3 names the commit lines.
- finding 2: fixed -- budgets.json in owns, `ratchet-raise: budgets.json forge_code -- W-350`, ceiling = measured, cap 8326 (2.3, 4.3); COORDINATOR paid by -23 (checked below).
- finding 3: fixed -- FO-2046's prefix kept through "each changed name over"; FO-1078's new proof is a substring of the new builder.md sentence, its ledger in owns. A ledger grep for every edited fragment hits only FO-1078 (control: that hit).
- finding 4: fixed -- Cost line -> `MECHANISM` (today's list plus AGENTS.md); printed fact = union less RECORDS, labelled (3.1, 3.2.2, 1.3, 1.5); builder.md 37 points to the printed line. Residual: N3.
- finding 5: fixed -- AGENTS.md in `MECHANISM`; R3 expects `AGENTS.md (MECHANISM)`.
- finding 6: fixed -- R4 AT/BEYOND for 10, 8, 20, 60, 200; READ_MAX AT/+1 in R7. The 60-line arithmetic reproduces (1 + 29 readers + 28 + 2 invariants = 60; BEYOND 61).
- finding 7: fixed -- (a) `absent, not read`; (b) one resolver: `rel_owns` returns None for `../x.py` and `<root>/../x.py` (dispatch.py::rel_owns, inside); (c) counted not read; (d) R5; (e) gate before form.
- finding 8: fixed -- 3.2.9, 3.3, R8 agree: context after the header whenever the header prints, then the CAP refusal.
- finding 9: fixed -- designer.md in owns, mark dropped, one scope (4.2). Control: no other readers/mechanism line in the rule files keeps a `tool: none yet` (Grep; the Cost line's mark is B16's).
- finding 10: not fixed -- T9-1 rewritten, but its new first clause is false in version 2 (N1). T5-3: fixed.
- finding 11: fixed -- `-k "data_rows or regular_and_positive"` collects 2 of 251, including `test_data_rows_of_the_new_sets`.
- finding 12: fixed -- order stated (0, 5.3, 6), the Lead's decision.
- finding 13: fixed -- the count line over `carry.DIR` by `carry.is_ledger` (3.2.5, R7); both names exist.
- finding 14: fixed -- 2.2 states 60 as a choice with its sum.
- finding 15: fixed -- two module worlds, in-process; R10 asserts the `not listed (` prefix.
- finding 16: fixed -- `HEAD_FORMS`, `IMPORT_FORMS` rows with defaults.
- finding 17: fixed -- CRLF in 5.1 and the N2 DoD.
- finding 18: fixed -- builder.md 37 has one parenthesis.
- one road (Q12): fit_with_fixes -- one function per fact, imports not copies; N3, N4 are two-form residues in the mechanism fact.
- factory node: n/a -- forge only.
- VARIETY (Q10): fit_with_fixes -- unknown head form, unreadable tree, context failure print a line and block nothing; N5 (no owns) and N6 (tree unnamed) are silent edges.
- duplication and consistency: none found: `^[A-Z_]*ROOTS *=` over forge/tools, forge/hooks gives ratchets.ROOTS (C1-3 code roots) and universality.NAME_ROOTS, neither a reader scope; MECH imported.
- class completeness: walked every key item of T2, T4, T5, T9 for task.md premises (regex over all catches: T9-1, T4-3), the head and exit lines 3.2 prints for all four tasks at ab6dc5f, every ledger proof quoting an edited fragment, not-built marks on readers/mechanism lines, the three size rows; leftovers: N1-N10, all inside the draft.
- probe: none -- plan gate, no new behaviour in a tree.
- headroom (`size_ratchet.py --base origin/main`, exit 0): rules_coordinator 57341 of 57344 (3 left); forge_code 8198 of 8266 (68 left); rules_worker 44579 of 45056.
- COORDINATOR hand count -23: holds by bytes (UTF-8, newline=""): readers tail 86 -> 166 (+80, the CR stays), Cost parenthesis 154 -> 51 (-103); 57318 of 57344 after N1.
- size: 39061 bytes (`wc -c`), under 40,000.

## Findings

1. blocks -- section 5.2, T9-1 catch. The replacement opens "Version 2 (t-9233 N2): task.md never says hook outside its paths". The block 5.1 inserts into T9/task.md says hook three times. The 3.2 rules over the ab6dc5f blobs print `invariants: forge/hooks/pre_compact.py: PreCompact hook (cards C1-5, F18, B7): writes a snapshot before the compaction. It writes only and NEVER refuses.`, `exits: forge/hooks/session_start.py: SessionStart hook (card B2): ...` and `exits: forge/hooks/foreign_write.py: ... every case the hook cannot judge`. That is a false premise in the key, finding 10's class. An N2 builder who produces the block first meets the contradiction and must ask. Fix: drop the clause, or "its context block names it a hook (the `invariants:` line of pre_compact.py) and carries `mechanism: ...` in every arm: the fact is given to all".
2. blocks the merge (order, no design change) -- Revision r1 block (item 12) and 5.3 cite a work-list L id that is not on origin/main. `refs.py check` here prints `cannot resolve L-128: not in the list` twice, both in the draft, then `refs: red, 2 findings`, exit 1; forge/ci-jobs.json row `refs` runs it. The id exists only in the main checkout's uncommitted forge/worklist.yaml (0 hits in `git show origin/main:forge/worklist.yaml`). N1's refs run and N2's "refs.py check green" fail until it lands. Fix: a precondition beside W-350 in 1.6 (the Lead commits the work list first), or cite t-9228 K1 without the id.
3. not blocking -- 4.2 builder.md (4), "plus any path of its lists you touch beyond it". MECH holds `forge/*.yaml`, so a builder who touches forge/worklist.yaml through worklist.py lists it as a mechanism path, and builder.md 37 routes it to the critic merge. The printed fact and journal accept leave it out (R9). Two answers for one path. Fix: the title reads `lists: MECHANISM, size_ratchet.MECH, less RECORDS`, or (4) says "less `RECORDS`".
4. not blocking -- 3.2.2 directory rule: only `/`-ending MECHANISM entries get the contained match. Input: owns `factory` -> `factory (MECH)`, though factory/RULES.md inside it is the axis-block (`MECHANISM`) path; owns `.` -> `mechanism: none`. Fix: one rule for both lists (an entry's literal head, to its first `*` or whole, starts with `<path>/`; `.` matches all), a row in R7.
5. not blocking -- 3.2.9/3.3: `new` with no owns is a silent edge (this dispatch has none, like most critic, scout and designer dispatches). As written, it prints the title and `mechanism: none` and reads the tree for nothing. Fix: no owns -> no context lines, a row in R8 or test_dispatch_new "none".
6. not blocking -- 3.2.7 does not name the tree it reads: names from the root's HEAD, bytes from its working tree, and `new` runs on the main checkout. Measured: its HEAD d5dda47 is 56 commits behind origin/main 1b783ac (a builder's base), and the printed readers and invariants do not say so. Fix: the title carries `at <HEAD sha8>`; the overflow command carries `--root` when it is not the default.
7. not blocking -- 3.2.7 vs R3: rels get ` (new)` re-added, but R3 expects `invariants: forge/tools/n.py: new, no file yet` (no mark), while the mechanism line keeps it; the readers line form is unstated. Name the printed form once.
8. not blocking -- 4.1 world A cross-talk. R1 expects exactly `2 outside owns` for forge/tools/d.py, so if R6's `D.PY` reader targets d.py in the same world, R1 gets 3. R2's exit lines also depend on the other forge/tools siblings of world A. Fix: R6 uses its own stem; R2 uses its own folder, or asserts by containment and says so.
9. not blocking -- 2.3 forge_code: the estimate is 121 of a 128-line budget (7 lines of slack). reader_lines (22) and context_lines (16) read low against their 3.2.5/3.2.7 duties (estimate, not verified). By 2.3's own rule, an overrun past 8326 ends N1 in a question. Fix: name now, as a Lead fork, which part leaves first (e.g. IMPORT_FORMS or the ledger count).
10. not blocking -- 4.2 builder.md (2)-(4) read "the dispatch's" context lines, but COORDINATOR Dispatch form names header lines only, and a dispatch can carry `context not printed: ...` or no context at all. The builder's answer for that case is unstated, so a weak builder returns a question (VARIETY: a hand-off on an unknown). Fix: (4) "... pasted, or `not printed`" (about 20 bytes; about 168 left, spot-check).

## Seam and class notes
- `prepared` gains `bases, ctx`; `new` is its only caller (Grep). `worktrees not read` now prints before the lock; no test pins the order.
- test_dispatch_new's heads assertion holds over context lines (keys outside NAMES; no repo there -> `readers not listed`).
- 4.3's second expected gist quotes text the head keeps (FO-2046): likely `unused:`, not a cut; the builder writes lines from rule_cuts' output.

## Spot-checks
- rules_worker after N1, by bytes: builder.md (2)-(4) +113, 37 +52, 42 +164, designer.md -20, net +309 (draft: about +270) -> 44888 of 45056. Fits.
- T2-1: the 3.2 rules print `invariants: forge/tools/snapshot.py: It never refuses: git failing or carriers.json absent / malformed ...` and 13 exit lines of forge/tools. Holds.
- T4-2/T4-I1: `git grep -l -i -E` with the draft's boundary and import terms over READER_ROOTS at ab6dc5f, records out: COORDINATOR.md, budget.py, test_token_tools.py, dispatch.py. Less owns, COORDINATOR.md and budget.py remain. test_token_tools.py: 0 by the same shape (control: the first search). Holds.
- T5: MECH has `forge/tools/*.py`, so `(MECHANISM, MECH)` holds.
- W-350: in the main checkout's owner-words.yaml (kind word, scope forge, "Поднимай", about 60 lines); 0 hits on origin/main, as 1.6 says.
- No test pins 8266 or 57344 (Grep over forge/tests, factory; control: budgets.json).
- Baselines here: `carry.py check` red, 15 findings, none in the draft (the DoD says "no new finding"); `crap_ratchet.py --list` exit 0.

## Trail
- Read: verdict t-9235; draft r1 (whole); dispatch.py rel_owns through main; journal.py changed, beyond; size_ratchet.py MECH, items; ratchets.py tree_names, judge_raises, drive; rule_cuts.py docstring; carry.py DIR, is_ledger; budgets.json; refs.json; COORDINATOR readers, Cost, Dispatch form lines; builder.md (2)-(4), 37, 42; designer.md Readers; the six ledger rows; T2/T4/T5/T9 task.md; T5-3, T9-1 keys; test_dispatch_new, owns_repo, test_owns_line; W-350.
- Ran: `size_ratchet.py --base origin/main` exit 0; `rule_cuts.py --base origin/main` -> `cuts: 0 fragments, 0 ids gone, 0 covered`; `carry.py check` -> `carry: red, 15 findings`; `refs.py check` -> `refs: red, 2 findings` (both in the draft); `crap_ratchet.py --list` exit 0; two `--collect-only` runs -> `2/251`, `23/259`; byte counts and the 3.2 head/exit simulation over ab6dc5f blobs (scratchpad t-9236-count*.py, t-9236-1/sim.py); `git grep` of T4 readers at ab6dc5f; `wc -c` -> 39061.
