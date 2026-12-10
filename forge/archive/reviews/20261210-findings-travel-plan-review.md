Plan review t-10040XPQ, node L-400XPQ: critic findings travel (W-482XPQ). Plan: forge/specs/drafts/20261210-findings-travel-draft.md (designer t-10039XPQ), applied at 63f4cbce (`git diff 2b3af32e..63f4cbce -- forge/specs/`). Critic: t-10040XPQ.

## Verdict lines

- plan L-400XPQ at 63f4cbce: blocker -- 5 blocking findings (F1-F5), 2 fixes before merge (F6, F7); failure_class: capability
- who closes a travelling finding (Q-b (a), the Lead's): fit -- only a critic, in a launch the route already makes; AR-29/P27 kept; the agent-led clause breaks it (F3)
- join of findings to groups: blocker -- zero-group and two-group edges unanswered at a grouped critic gate (F4); REQ-level findings skip `tests` with no reason (F7)
- G6.C findings: blocker -- the `outside_control` row written `to_report` at write is a note by part10 A34 and Left unfixed by C3-5 K14 (F5)
- comparison and night: fit -- the travel asks nothing; A3's question is answered as A3 says (part4 A3: "comparison -> the launching model answers ... night -> ... never a pass")
- critic_findings writer gate against a self-close: blocker -- `stale` is not refused (F1)
- approved documents under Q-a (b): blocker -- "written or revised" reopens `plan` (F2); (a) and (c) as written are not implementable without contradiction (F2, last part)
- cards naming `to_report` / reading `critic_findings` (frame, part3, part3b, part4-2, part7, part10): fit_with_fixes -- part10 A34 (F5), C4-1 Delivers (F3), C4-4 (F6); the rest walked, consistent
- critic cost (W-461HOU): fit_with_fixes -- no launch added, except the plan relaunch F2 causes
- her report shows every unfixed finding, nothing silently dropped: blocker -- F1 drops a finding, F4 (ii) can close one by a race
- her word answered or narrowed: fit_with_fixes -- answered for G4 findings and through tests/cases; narrowed by F7 and by the Q-a fork (hers)
- one road (Q12): fit -- one join, one `context.py` constant, the agent-led brief prints the same constant; grouped/ungrouped is the data column, no stage-name branch
- factory node (`project differs:` / `free agent:`): fit -- both answered in the draft, section 1
- VARIETY: fit -- `variety: none`: the travel reads the record and the stage rows, no project axis
- DUPLICATION AND CONSISTENCY: none found beyond F6: grepped `to_report|critic_findings|not critiqued|critic findings` over forge/specs, forge/*.md, factory, .claude
- CODE QUALITY: none found: spec only, no code in the diff
- tests (Q5): fit_with_fixes -- rows for F1, F2, F4 missing (below)
- class completeness: surfaces walked -- the liveness of a `critic_findings` chain (verbs add, revise, stale, empty; the `from` cascade), join cardinality (0, 1, 2 groups; G4 as last gate), note vs marked row (at write, at re-check)
- probe: none -- plan gate, no code behaviour

## Findings

F1 (blocking; frame 2a ONE writer; part3 C3-1 N6, K6, third question). SURFACE: the record verbs a performer applies to a `critic_findings` row. The applied text refuses "a performer's `add` or `revise` there"; the same bullet names "an `add`, `revise` or `stale`" for `outward_writes` and `launches`. `stale` is a performer verb (2a: "`stale` (over `from`)"; C3-1 K2 "`stale` of the old id"; 1a rule 7, state row "later stage stales its rows"). Input: a `tests` performer runs `record.py stale CF-1` (CF-1: G3, `to_report`, `taken_failed`). Output: CF-1's chain has no live row, so it is not travelling (2c TRAVEL "latest live row"), not under Left unfixed (C3-5 facts "whose chain's latest live row is `to_report`"), not a note: in no list -- dropped from her report, the exact self-close the P13 row says is refused. Fix: frame 2a ONE writer and C3-1 N6 read "`add`, `revise` or `stale`"; K6 gains the `stale` row. Neighbour on the same surface: 2a Derived "superseded ... its `from` dependents stale" -- every row carries `from` (2a Row); if a finding's `from` names the row it is about, revising that row stales the finding: a close made by code (the Q-b (b) the plan rejected). Fix: frame 2c TRAVEL says a `critic_findings` row is staled only under a `critic.py` launch, never by the cascade.

F2 (blocking; frame 2c TRAVEL, APPROVED DOCUMENTS; part3 C3-2 constant). Applied: "a requirement written or revised for a fix is a late requirement asked at the fixing stage's exit"; constant: "a requirement you write or revise for it is asked at your exit". Trace: 2a Derived "superseded ... its `from` dependents stale"; 2a "expectation (stage 3, `from` its requirement"; 2a states "`exited` | ... later stage stales its rows -> `stale`", "`stale` | ... | relaunch with stale rows only". Input: group B revises REQ-2 to fix CF-1. Output: REQ-2's expectation is stale, `plan` goes `stale`, its performer and the G3 critic relaunch -- against TRAVEL's own "reopens no stage" and "Cost: no launch is added". Fix: both passages "a requirement written new for a fix"; a finding needing an approved requirement revised stays travelling (or name the rule-7 reopen and drop both claims).
Q-a, judged, not picked: (b) is implementable after this fix. (a)'s replacement "a row under it may be revised for a fix" meets the same cascade for an expectation, and part3 C3-2's stage table gives `tests` no `expectations` or `checks` leaves ("While `plan` has no `exits` row ... `tests`, `reds` and `report` also hold `expectations` and `checks` as optional leaves"; W1 row of the same card): (a) needs a C3-2 stage-row change and a stale rule, neither in its text. (c) needs the same leaves change plus the C4-3 entry the draft names; and in comparison or night the question is answered by the launching model (A3; D-58HOU), so (c)'s control does not hold there -- its text should say so.

F3 (blocking; part3b C4-1 Delivers). Applied: "(frame 2c TRAVEL: on this path the agent's own critic passes close a travelling finding as a critic gate does)". C3-1 N6: `critic_findings` "only under a `critic.py` launch (`by` from the launch env set by the launcher)"; the agent-led brief: "where it cannot, make a separate pass by that page and say plainly ... the critic was not independent". Either N6 refuses the close (the clause is false) or a builder honours the clause and the performer closes its own finding. A `--follows` start mid-story carries earlier gates' travellers, so the case is live. Fix: "on this path no `critic.py` launch runs, so no travelling finding is closed; each stays for the report with the claims beside it".

F4 (blocking; frame 2c TRAVEL WHO CLOSES; part3b C4-2 Delivers, K12; part3 C3-2 K14). "(at G4 by group; the route's last critic gate every one left)". (i) With the `report` critic `none` (her word; W-461HOU puts G6.C under measurement) G4 is the last critic gate: a REQ-2 finding goes to no group by the join, to every group by "every one left". (ii) A finding whose `about` names checks of groups A and B (C3-2 `parallel_max` 2) goes to both critics; two `revise` rows of one chain race, and A's `fixed` landing after B's `to_report` closes it silently. Fix: at a grouped gate the join wins; a finding given to more than one group stays `to_report` unless every such group's critic marks it `fixed`; one given to no group with no later ungrouped critic gate stays unclosed with its claim (as TRAVEL already says for no critic gate). K12 and C3-2 K14 gain these rows.

F5 (blocking: two keys contradict; part10 A34 amends, K5, checks row). C4-2 edges and C4-1 REPORT REOPEN now write the G6 exited-row finding "`to_report` with mark `outside_control`" at write. part10 A34 amends: a row "in state `to_report` at write time -- a NOTE ... the report prints it under Not critiqued"; A34 K5: "a `critic_findings` row written `to_report` -> ... listed in the facts' Not critiqued list"; checks row "a critic note (`to_report` at write)". part3 C3-5 K14: "CF-3 written `to_report` at G6 with `outside_control` -> listed" under Left unfixed. Fix: in all three part10 passages a note is "written `to_report` at write with no A13 mark". (Q-c judged as decided: A13's enum stands; its "on re-check the critic marks" does not cover a mark at write, the Lead's call.)

F6 (fix before merge; part3b C4-4 (a), (b), edges). The draft keeps "rounds spent -> the report" / "rounds spent -> 'not proven'" as "where the road ends"; after TRAVEL it does not end there. Input: a G4 finding on a dead proof link, `reds` re-records, G6 marks it `fixed`. Output: C4-4 still says "not proven", and C3-5 lists no reason ("a finding a later critic marked `fixed` is not listed"). Errs toward her report; the readers still disagree. Fix: a pointer in the three places, "rounds spent and no later critic `fixed` (frame 2c TRAVEL) -> ...".

F7 (fix before merge, a narrowing of her word; frame 2c TRAVEL THE JOIN, C3-2 K14). "and no other" plus K14 "one about REQ-2 -> ... in no `tests` context": a G3 finding about a requirement, understanding row or `plan:<s>` skips `tests`, the one later stage that writes requirements and tests; only `reds` and `report` get it. The draft gives no reason. Fix: join a REQ finding to the groups whose checks trace to it (expectation `requirement`, `check_group`, the one `record.group_checks` read), or state the narrowing and its why in TRAVEL for the Lead to accept. Related, unstated: by the C3-2 leaves a G3 check-level finding is fixable only through tests and cases under every Q-a option, not only (b).

## Seam and class notes

- part10 is in this change's files; F5 stays inside it. part4-2 A13: unchanged (Q-c).
- part6 (`reds` reworked case "not critiqued"): consistent -- the G6 critic judges only the travelling finding. part7 thin pass (no critic, no travellers) and `tokens_to_report`: consistent. part8 `returns_per_story` counts fix rounds; no round is added: consistent.
- FACTORY.md flow (Q-d) states the old road; the Lead's after acceptance.
- New keys C3-2 K14, C3-5 K14, C4-1 K22, C4-2 K12: each id appears once on its card's key line (count 1 each).
- Test rows: the draft's rows cover the travel, the join and absence; missing rows: `stale` refused (C3-1 K6, F1), the two-group race and G4-as-last (C4-2 K12, F4), the requirement written new (C4-1 K22 or C3-2 K14, F2). No duplicate row found.

## Spot-checks

- Premise "a note carries none": part4-2 A13 edges, "no finding written `open` leaves without a mark (a note carries none: A34)" -- reproduced.
- Premise "test_plan changed after G3 gives D1": part3 C3-3 K12 "a document changed after the critic's last read -> D1 debt"; frame 3 D1 compares the file sha256 to `doc_sha256` -- reproduced; a late row leaves the file alone.
- Premise critic column: part3 C3-2 table, plan/tests/report `craft`, sources/product/reds `none` -- reproduced.
- Negative "no code or rule file reads these names": git grep at 63f4cbce over factory, .claude, forge/*.md -> 0 hits; control `designer` over .claude -> 13 (designer.md) and 7 (idea-goal SKILL.md).
- Base: `base 398fbf94 is origin/main: no` -- origin/main 298514a7 is its ancestor, 0 commits past it (`git log 398fbf94..origin/main` -> 0).
- Writer gate on the agent-led path: grep for agent-led / route none near critic_findings -> 0; control: the same pattern finds the new TRAVEL text.

## Trail

- Read: dispatch ftrc.txt; the draft; word diff of the four spec files (script /tmp/claude-0/s/741014938686/scratchpad/t-10040XPQ-1/wd.py); frame 2a, 2c, 3 D1; part3 C3-1, C3-2, C3-3, C3-5; part3b C4-1, C4-2, C4-4; part4 A3; part4-2 A13; part10 A34; part6/7/8 hits; owner-words W-461HOU, W-465JGZ, W-482XPQ.
- DoD, run once at 63f4cbce: `python -B forge/tools/refs.py check && python -B forge/tools/words.py check` -> "refs: green", "1092 citations", "14 principle citations", listed scope lines only, exit 0.
- Git state: unchanged (the one write is this file).
