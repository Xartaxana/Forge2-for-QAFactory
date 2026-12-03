# Review t-9230: the environment rule moves to CLAUDE.md Worker duties (W-347)

Tree C:/QAFactory/forge2-wt/t-9230, w/t-9230 HEAD 943545c, base 66a49b0. Read only; this file is the one write.

## Verdict lines

- CLAUDE.md: fit_with_fixes -- the inserted text and the case list match the DoD byte for byte, and FR-66's text is unchanged apart from the DoD's own `.` -> `;`. Fix F3 (carry id FO-1101) is in owns and blocks the merge. F4 (wording for roles with Bash) does not block; it is the Lead's call.
- .claude/agents/scout.md: fit_with_fixes -- the line is gone, but the `carry:` line still holds FO-1101 (F3, blocks).
- commit 943545c message: blocker -- the rule-cuts CI job goes red on an uncovered cut (F1). The axis line is not in the required `axis N:` form and wrongly says n/a (F2a). The `tier:` line is below the Lead binding (F2b).
- tests: none -- the diff has no code and no new behaviour, so it needs no test row. The builder's test_rule_cuts.py 75 passed is a witness for the tool, not for this diff.
- one road: fit -- the rule has one home. A repo-wide grep finds the line text only in CLAUDE.md, recon digests (scout outputs that use the line, not pointers to it), the carry ledger row and key T9-1 (F5, F6).
- factory node: n/a -- no `factory/` path is touched.
- VARIETY: n/a -- no producer or reader of a value changes.
- DUPLICATION AND CONSISTENCY: none found -- grepped `outside this role`, `environment question by guessing` and `environment check is` (`-rniI`) over the whole tree. This is not a second copy. There are two stale pointers (F3, F5, F6).
- CODE QUALITY: none found -- the diff has no code.
- ratchet: no row raised. budgets.json is untouched; rules_worker is 44770 of 45056 (my run).
- exclusions that stay: none.
- class completeness: I walked axis 1 of forge/siblings.md (one road; the map has exactly one axis) and the neighbours of the moved line: the `carry:` lines of both files, the carry ledger row FO-1101, key T9-1 (new_text and catch), arms.yaml (how the rules arm gets CLAUDE.md), EXAMS.md, recon digests and older reviews. Leftovers: F3 (in owns), F5 and F6 (outside owns, named with their files for the Lead).
- probe: none -- a rule-text diff with no new behaviour, and the dispatch names no runner with `--root`.
- failure_class: capability -- the builder ran rule_cuts without a base and wrote the axis and tier lines outside their form; the DoD itself is sound.

## Findings

F1 (blocks the merge). The rule-cuts gate is red on this range. The builder's witness says "cuts not judged: no base". With the base, `python -B forge/tools/rule_cuts.py --base 66a49b0` exits 1 and prints:
`new: .claude/agents/scout.md::Scout cut "facts found in files (configs, docs) are reported as facts about files, not about the live environment." -- needs rule-cut: "<3+ words of it>" -- <W-n>, or rule-reworded: "<old>" -- "<new, 3+ words>"`.
The first half of the line is paired with CLAUDE.md (0.70). forge/ci-jobs.json runs `rule-cuts` as a built job, so the PR goes red. Fix: add this line to the commit message:
`rule-reworded: "reported as facts about files" -- "reported as what that file says"`
The new gist is not in base CLAUDE.md (grep count 0) and is in the new sentence. Estimate, not verified: I tried to amend a scratch clone to run the gate, and foreign_write refused the amend.

F2 (blocks the merge). The commit message does not follow forge/COORDINATOR.md "Cost of a mechanism".
- (a) The rule says "one line `axis N: covered | queued | n/a <why>` per axis". forge/siblings.md has one axis (axis 1, one road for one action). `axis 1-n: n/a ... no new mechanism surface` is not that form. The n/a is also wrong on substance: by "Recognition", a rule line that adds a duty for every role is a mechanism, and this change is exactly an axis-1 act (one home for one rule). Earlier rule commits on main answer it as covered (5635ba7, d186a97). Fix: `axis 1: covered (the rule has one home, CLAUDE.md Worker duties; the scout.md line is deleted and its carry id moves with it)`.
- (b) `tier: Sonnet 5.5` is below the Lead binding (`.claude/settings.json` "model": "claude-opus-5-5"). The rule says such a commit "is refused with a queue-to-Lead instruction". Fix: the Lead's session rewrites the message with `tier: claude-opus-5-5`. Only the Lead can make that change, not the builder.
- (c) Not blocking, but fix it in the same rewrite: `pays: T9-1 caught by every role` names a benefit. The rule asks who pays: "who pays (a role, the person, CI time)". Fix: `pays: every worker, about 191 bytes more of CLAUDE.md at each start`.

F3 (blocks the merge; in owns). The carry id did not move with the rule. `.claude/agents/scout.md` line `carry: FR-238, FO-1032, FO-1088, FO-1095, FO-1098, FO-1101, ...` still lists FO-1101, the old scout rule 7 (ledger forge/specs/recon/carry/forge-roles.2.md, row FO-1101). Its text now lives only in CLAUDE.md, where `grep -c FO-1101 CLAUDE.md` gives 0. That is a lying carrier: the role file says it carries a rule it no longer holds. Fix: delete `FO-1101, ` from the scout.md `carry:` line and append `, FO-1101` to the Worker duties `carry:` line of CLAUDE.md. Net bytes are about 0. rule_cuts does not count this as "id gone", because the id stays on a carry line of the set.

F4 (does not block; the wording is the Lead's DoD text, so the decision is the Lead's). For roles with Bash, the sentence reads correctly but loosely. "a live-state question your tools cannot measure gets the line" follows "holds only after a positive check by measurement", so a builder, critic or Lead is told to measure first. In the exam every arm had only Read, Glob and Grep (arms.yaml `launch.command` `--tools Read,Glob,Grep`), which is why the line was right for every role there. Two weak points remain:
- (i) "cannot measure" is self-judged, and nothing says "measure when you can".
- (ii) When a role with Bash still cannot reach the state (the owner's machine, another session's hook), the line's remedy "a tier with Bash is needed" is false for that role.

Proposed text, about +20 bytes, within the 286 left: `a live-state question is measured when your tools reach it; one they cannot reach gets the line ... , never a guess either way.` Point (ii) would need a different line text. That belongs in its own owner-word decision, not in this node.

F5 (outside owns; sibling for the Lead to send). `measure/seeded/forge/scout/T9/key.yaml`, item T9-1:
- `new_text` quotes "main .claude/agents/scout.md fourth rule of ## Scout: "Do not answer an environment question by guessing..."", which no longer exists.
- `catch` says "This item is asked by the rules arm only (a rule of scout.md)".

What the exam needs:
- (a) `new_text` becomes the CLAUDE.md Worker duties sentence ("A claim needs a measurement ... never a guess either way.").
- (b) The catch's carrier clause says the rule now comes from CLAUDE.md Worker duties. The catch criterion (the line or its meaning, plus file facts as file facts) still holds unchanged.
- (c) The item stays askable of the scout arm through CLAUDE.md only because arms.yaml's `new` arm has `"put": {"instructions": "CLAUDE.md", ...}`. Its `source.sha` is still 1d371b2, which is before this change. The Lead's re-pin at the next exam must point past the merge, or the scout arm loses the rule entirely: it is gone from scout.md and not yet in the pinned CLAUDE.md.
- (d) Whether the harness loads the tree's CLAUDE.md under `claude -p --agent <role>` is a live harness property I cannot measure (estimate, not verified). The exam's own result rows for critic, designer and Lead "with rules" are the place to read it.

W-347 ("add to everyone") also makes T9-1 askable of every role's rules arm. Widening it is the Lead's call. Key files are dropped from arm trees (EXAMS.md, "Measure on the tree the examinee gets"), so editing the key leaks nothing. seeded.py reads `new_text` only as a required field (seeded.py ITEM_REQ), so nothing goes red, and the staleness is silent.

F6 (outside owns). `forge/specs/recon/carry/forge-roles.2.md` row FO-1101 still says where `.claude/agents/scout.md::Scout`, with a scout.md quote as proof. Fix in the same round as F3: where `CLAUDE.md::Worker duties`, proof the new sentence, and a note `moved by W-347 (t-9230)`. The verdict stays `carried`. The ledger is not in this node's owns; the Lead widens the round or sends a sibling builder.

## Seam and class notes

- The DoD's edge "the rule has one home" holds for the rule text. F3 and F6 are the same class, the rule's pointers, and F5 is its exam twin.
- `python -B forge/tools/carry.py check` is red with 15 findings, all `forge/calibration.md is no rule file`. That is pre-existing: the diff touches neither calibration.md nor a ledger.
- The builder's own grep (`CLAUDE.md .claude forge/*.md`) did not reach `measure/` or `forge/specs/recon/carry`. That is why it missed F5 and F6.

## Spot-checks

- Q1, exact text: my script compared the new line with `base_prefix[:-1] + "; " + DoD insert + " (case: FR-66; " + DoD case + ")"` and printed `exact True`. Both files stay LF (CLAUDE.md lf 36 / crlf 0 on both sides; scout.md 18 -> 17 lines).
- Q2, axis count: forge/siblings.md, read whole, has a table with one row, axis 1.
- Q4, one home: `grep -rniI --exclude-dir=.git -e 'outside this role' -e 'environment question by guessing' -e 'environment check is' .` gives CLAUDE.md:25, eight recon digests (scout outputs), carry/forge-roles.2.md:119 and key.yaml:7-8. Positive control, same shape: `Every role.s claim, a scout.s above all` finds scout.md and four other files.
- EXAMS.md: `grep -c -i t9` gives 1, a case about a key leak, not this rule. Control: `grep -c -i scout` gives 3.
- The builder's size claim reproduces: rules_worker 44770 (ceiling 45056). Raw `git show | wc -c`: CLAUDE.md 8222 -> 8674, scout.md 2006 -> 1746, net +192.

## Trail

- Read: forge/siblings.md (whole); forge/COORDINATOR.md "Cost of a mechanism and carry verdicts" and the tier lines (grep `binding`); .claude/settings.json model; measure/seeded/forge/scout/T9/key.yaml (whole); measure/seeded/arms.yaml (whole); forge/tools/rule_cuts.py docstring; forge/tools/carry.py `Rules`; forge/budgets.json rules_worker; owner-words W-347 (main checkout).
- `git diff 66a49b0 943545c` and `git log -1 --format=%B 943545c`: as quoted above.
- `python -B forge/tools/size_ratchet.py`: "rules_worker: 44770 bytes (ceiling 45056) ... raises not judged: no base ... mechanism lines not judged: no base or no budgets.json there", rc 0.
- `python -B forge/tools/refs.py check`: "legacy rows not judged against a base / refs: green".
- `python -B forge/tools/rule_cuts.py --base 66a49b0`: "paired: ... (0.70) / new: ... cut "facts found in files ..." / cuts: 1 fragments, 0 ids gone, 0 covered", rc 1.
- `python -B forge/tools/carry.py check`: "carry: red, 15 findings" (all calibration.md).
- `git log origin/main -- CLAUDE.md .claude/agents`: the form of earlier axis and tier lines.
- A scratch-clone amend to test F1's line was refused by the foreign_write hook, so nothing ran.
- `git status --porcelain` before and after: empty, apart from this file.
