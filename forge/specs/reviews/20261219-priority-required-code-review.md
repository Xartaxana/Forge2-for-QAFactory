# Code review: priority required on every live queue card (critic t-10356MQX, node L-465MQX)

Spec: forge/specs/20261219-priority-required.md r1. Node B: c274fba0 on w/t-10355MQX (diff against 9d092f0e). Node L: 08f9f6a3 on claude/relaxed-hamilton-ie86t7.

## Verdict lines

- node B (c274fba0): blocker -- the code holds E1-E20 (traced, and probed on a copy); three test rows the spec ranks at or above written rows are missing, one of them the plan review's own F3 row, and a probe mutant survives the file (fixes 1-3 block). failure_class: capability.
- node L (08f9f6a3): fit -- L1-L4 are the spec's text verbatim; nothing else in the rule files changed.
- DoD (1) edges E1-E20: fit -- every edge holds (Spot-checks).
- DoD (2) tests (Q5): blocker -- 2 of 3 mutants survived (M1, M2). T10b, T3 and T11 leave an edge with no test (fixes 1-3, block); T17 is fix 4 (does not block). The other rows are accepted as absent, with reasons below.
- DoD (3) the builder's snag: fit -- as built is right. The rule names an unknown or None kind, as section 1 decides ("named by the rule too"); no fix.
- DoD (4) node L texts: fit.
- DoD (5) mechanisms.json B3: fit_with_fixes -- three rows, the keys as B3 asks, the leading `none` kept; the join leaves `.;` in 9 values (fix 5, does not block).
- one road: fit -- add_checks, set_checks (through set_gap), owner_checks, cmd_repeat and cmd_check all call priority_gap. The kind is read only through is_queued (key `queue`), with no kind name in code, and record_problems and reseal are untouched (I5).
- factory node: n/a -- nothing under `factory/`; `project differs:` / `free agent:` do not apply.
- VARIETY: fit -- an unknown kind is in the rule (strict, probed: `add --kind zzz` names both problems), an unreadable rows file still exits 2 in load_rows, no silent default, and no hand-off to a person (the tail says "give your best and tell the Lead").
- Architecture: fit -- a forge tool, so no frame invariant of `factory/` is touched; the spec's I1-I6 are walked below, and producers and readers are unchanged (serve.py, board.js, session_start.py read the same fields).
- DUPLICATION AND CONSISTENCY: fit -- the predicate `is_queued and state not in CLOSED` repeats worklist.py::queue_rank's filter (`live = [...]`); spec F9 left a shared helper optional, so this is not a finding. The diff adds the idiom `[g for g in [priority_gap(...)] if g]` 4 times (add_checks, set_gap, owner_checks, cmd_repeat). It is style and masks no bug, so it is not a finding. Grepped: `is_queued\(` (7 hits in worklist.py, board/serve.py, board/check_coverage.py), and the idiom's shape `for [a-z] in \[[a-z_]*(.*)\] if [a-z]\]` over forge/tools (5 hits, all in this diff). The diff adds no second tokenizer, refusal-text builder or path resolver (refuse_all and words.refusal_text are reused).
- CODE QUALITY: none found -- set_gap is 10 lines with nesting 1, priority_gap 6 lines, cmd_repeat about 20; no dead branch or unread result; cmd_check is at its crap limit (builder's 20 of 20, not re-run: the ratchet is CI's).
- class completeness: siblings.md axis 1 walked: add, set, owner-set (`--word` and `--by pane`), repeat, check, merge driver (no rule of its own, E18), reseal (none, I5), and the pane (register.tsx's `none` button gone; board.js unchanged per Q6). Neighbours in the same artifact: the broken-input surface of check, probed. A string `owner_source` and a list `kind` crash check (AttributeError, TypeError) at head AND at base 9d092f0e, so they predate this diff and are not this node's. Analog named with its file: forge/tools/worklist.py::cmd_check, which does not survive a hand-broken record type (the Lead's call whether to open a node).
- probe: 3 mutants run on a scratch copy, per the dispatch. M1 survived, M2 survived, M3 killed; control 259 passed in the same copy (Trail).

## Findings

1. forge/tests/test_worklist.py::test_priority_required -- blocks. Row T10b (held-dead, `check`, exit 1, the T2 line) is not written. It is the only row that guards the live-state limit beyond `open`. By reading, the mutant `rec["state"] != "open"` in priority_gap (the plan review's F3 mutant) still survives every written row: T2, T4 and T5 are open cards, and T7 and T9 judge `dict(rec, state="open")`. Under that mutant a priority-less card in in_work or held passes check, set and owner-set silently. That is the one leniency with no backstop, because check is the backstop. The spec added T10b by review fix F3, and it outranks written rows T4, T5, T7 and T9, which all have check behind them. My probe on a copy: held-dead `check` gives exit 1 with the line, so the code is right and the guard is missing.
2. forge/tests/test_worklist.py::test_priority_required -- blocks. Row T3 (done-bare plus a milestone with no priority, `check`, exit 0, no `red:`) is not written. Probe M1 (drop `or rec["state"] in words.CLOSED` from priority_gap) SURVIVED all 259 rows. The closed limit (I6) is new, load-bearing behaviour: the live store holds 177 closed queue records with no priority (count below), and nothing in the file guards that limit. The spec orders T3 above T4, yet the builder wrote T4-T9 below it, which breaks the top-down rule (B2) with a dropped row ranked above written ones.
3. forge/tests/test_worklist.py::test_priority_required -- blocks. Row T11 (`add --kind task --priority none`, exit 2, R with PRIORITY_FLAG, no record) is not written. The line `prio = None if a.priority in (None, "none") else a.priority` in worklist.py::add_checks is load-bearing, because a mutant `prio = a.priority` lets `add --priority none` create a live queue card with no priority. That is E2, the goal sentence's own creation road. By reading (not run: cap of 3 used), that mutant survives, since T1 passes no `--priority`. One line in the table.
4. forge/tests/test_worklist.py::test_priority_required -- does not block. Row T17 (bare, `set {id} --note x`, exit 0, None) is not written. Probe M2 (set_gap's I4 guard replaced by `if True:`) SURVIVED. The failure is loud (a refusal) and arises only while check is already red, hence non-blocking. Write it if the volume allows after fixes 1-3. If fixes 1-3 push test lines past code lines (TESTING.md rule 5; numstat now code +41/-7, test +46/-13), report the rows dropped as `not written -- over budget`, weakest first. My ranking: T9, then T7 (reopen roads whose refusals are loud and sit behind check), never T10b or T3. The cut itself is the Lead's call.
5. forge/mechanisms.json rows `forge/tools/worklist.py` (protects, origin, cost, pays, detector, skip), `ci:worklist` (protects, detector) and `forge/worklist.yaml` (detector) -- does not block. The append leaves `.;` where the kept text ended with a full stop (e.g. `(W-573WAS).; every live ...`). Drop the full stop before `;`. The ci:worklist and worklist.yaml detectors also carry `, the owner's moves of agents' priorities` beyond B3's clause, which is true and accepted.

Unwritten rows accepted as absent, each with its reason:
- T6 and T21 (owner-set / set `none` on a closed card): the closed clause is shared in priority_gap and guarded by T3 (fix 2). A road-only mutant would have to force `state="open"` on a closed record, which is artificial.
- T8 (reopen plus `--priority P2` in one call): if it regressed, the refusal is loud and the door still works in two calls (`set --priority`, then `set --state`). Probed: exit 0, P2, open.
- T10 (E11, her door): only the door text changes; agent_fields' "set by the owner" refusal still names owner-set; 0 such records today (spec Q7). Probed: repeat and set give `her value stands (pane ...)`.
- T12 and T14 (queue:false kind): the fixture's default reads the rows file and gives milestones no priority, and existing rows add milestones through box.add, which asserts exit 0 (test_list_queue_with_milestone_headers and the line/queue rows). A milestone pulled into the rule fails those adds. Probed with a new `note` kind (`queue: false`): exit 0.
- T13 (a new kind with no `queue` key): is_queued is unchanged and is the one reader. Probed `chore`: exit 2 with the rule line.
- T15 (discovered-from): it runs the same add_checks line as T1; E5 is held by the updated discovery row.
- T18 (check `--base`): the gap is computed in the records loop before the `a.base` branch and independent of it. Probed `check --base HEAD`: exit 1 with the line. A row needs repo() (a git subprocess) for no new branch.
- T19 and T20 (hold): hold_refused and take_over are unchanged with their own rows. Probed: refused `held in_work by dead-1`, and with take-over exit 0, P2.
- E12 (repeat on a live card with no priority): probed exit 0. Repeat on a closed card with a priority is held by the existing row in test_worklist.py (the `carried` row: done, P2 default, repeat exit 0).

## Seam and class notes

- Node L's texts name node B's behaviour (spec: "lands after or with node B"). The Lead keeps them in one landing, or lands B first.
- Rows updated by the box default (owner value, list headers, discovery, due date, owner-set moves rewind, merge-landing notes, rec_add) change only by the default; test_bare_add_refuses_never_crashes (5 -> 6) changes by the rule (DoD 3).
- Snag (DoD 3): a bare `add` names "a live None card needs a priority". Section 1 decides that an unknown kind is in the rule (strict, is_queued's default) and is named with the other problems (L-458WAS). Skipping an unknown or None kind would add a second judgment of kind validity inside priority_gap, which breaks the one-judge rule. Being strict costs at most one unneeded `--priority` once the kind is fixed to a `queue: false` kind, where a priority is legal. Being lenient hides nothing either. Keep it.

## Spot-checks (claims verified, each with its carrier)

Edges, probed on copy t-10356MQX-1 (head) through the box fixture, with codes as printed:
- E1/E2: `add --kind task` with no priority -> 2; `--priority none` -> 2.
- E3/E4: a `note` kind with `queue: false` -> 0; a `chore` kind with no key -> 2.
- E6: closed `set --priority none` -> 0. E7: live `owner-set none --word W-1` -> 2, P1 kept; closed `--by pane` -> 0.
- E9: done-bare `--state open --priority P2` -> 0. E10/E11: done-hers repeat and `set --state open|held` -> 2, her door.
- E12: live-bare repeat -> 0. E13: bare `--note` -> 0, `--state done --commit` -> 0.
- E14: held-dead check -> 1; done-bare check -> 0, with only the pre-existing info line. E15: `--base HEAD` -> 1.
- E16: held-dead set -> 2 (hold), with take-over -> 0. Live `set --priority none --state done` -> 0 (closing takes the card out of the rule).
- E17: register.tsx drops only the `-none` button, and PRIO_LABEL holds P1-P3 (Grep `none|PRIO_LABEL`: 2 hits, no `none`).
- E18/E19: driver, merge3, record_problems and cmd_reseal are not in the diff (`git diff` hunks).
- E20: the list/view rows change only `-` -> `P2`.
- I2 (repeat): refuse_all runs before `repeats` is appended and before save (worklist.py::cmd_repeat).

Live store: 177 closed queue records with no priority, 0 live ones, 20 live non-queue, 0 with her `none` (a script over the worktree store through wl.read_store and is_queued).

Node L: the PR1 line equals the spec's backticked line (a Python comparison: True), the L1 sentence is present verbatim, L2 and L3 match the word diff, and the calibration note reads "K15, K16, K17 and PR1 ... W-573WAS; W-578MQX". The only other file in the commit is a journal file (the Lead's prepare and dispatch events of t-10355MQX, written by the tool), which is not rule text. Neither commit message contains Cyrillic (regex `[\u0400-\u04ff]`). Cyrillic among B's added lines appears only in existing test fixture strings (forge, allowed). Line endings are LF, as on the base.

Mechanical layer: the builder's 259 passed and `check --base origin/main` exit 0 came from the dispatch (re-run by the Lead), not as verbatim tails. The ratchets are CI's and were not re-run.

## Trail

- Read: spec r1; plan review verdict lines and F1-F7; both diffs whole; worklist.py add, set, owner-set, repeat and check paths with their helpers; test fixture and new table; TESTING.md rules 4-6; siblings.md; both commit messages.
- Copy: `tar --exclude=./.git` of /home/user/wt/t-10355MQX into scratchpad/t-10356MQX-1 (tree status clean before and after); base copy `git archive 9d092f0e` into scratchpad/t-10356MQX-2.
- Control (copy): `python -m pytest forge/tests/test_worklist.py -q` -> `259 passed in 13.95s`.
- Probes: script scratchpad/t-10356MQX-tools/mut.py (one replace, run the file, byte restore, sha256 compare).
  - M1, priority_gap without the CLOSED clause: `259 passed` -> `outcome: survived`, `restore: ok`.
  - M2, set_gap `if True:`: `259 passed` -> `outcome: survived`, `restore: ok`.
  - M3, set_gap `prio = rec.get("priority")`: `FAILED ...test_priority_required[live-set {id} --priority none-2-...-P1]` (AssertionError, not collection), `1 failed, 255 passed` -> `outcome: killed`, `restore: ok`.
  - The reviewed worktree's worklist.py sha256 92af80dd... equals the copy's after the probes.
- Edge probes: scratchpad/t-10356MQX-tools/test_probe_t10356.py and test_probe2_t10356.py, run only in the two copies; outputs in head.out, base.out, head2.out, base2.out in the same folder.
- No write outside the scratchpad and this file; no git state changed in either tree.
