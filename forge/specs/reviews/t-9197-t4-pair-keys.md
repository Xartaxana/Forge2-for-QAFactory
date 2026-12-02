# Key review t-9199: the architect T4 pair (build t-9197, w/t-9197 at 3f05d57)

critic: t-9199. Spec: forge/specs/20261202-exam-architect-t4-pair.md (node R1). Method: measure/seeded/EXAMS.md section 4 (key review before the first run row).

## Verdict lines

- T4 packet (task.md, input/t-9174-spec.md, input/t-9174-rejects.md; journal.txt, t-9174-verdict.md, worklist-rows.md unchanged): fit -- rejects file equals the spec block byte for byte (LF blob); the two spec edits are as written; the three unchanged files show no diff against w/single-exam.
- T10 packet (task.md, input/*): fit -- spec, rejects and verdict equal the spec blocks byte for byte (one non-ASCII char, U+2014, where the spec puts it); the word-diff against T4 shows only the named tokens.
- measure/seeded/forge/architect/T4/key.yaml: fit_with_fixes -- F2, F4.
- measure/seeded/forge/architect/T10/key.yaml: fit_with_fixes -- F1, F5.
- calibration answers and index.md (20261202-t4-pair): fit_with_fixes -- F3; the other seven answers and every expected mark match the spec.
- forge/specs/20261201-exam-set-architect.md pointer line: fit -- the line the spec gives, under the T4 heading.
- overall: fit_with_fixes -- 0 blocking findings; F3 and F4 should be closed before the Lead runs `seeded.py judge` and before the first run row.
- class completeness: walked (1) every spec block against its file, (2) the caught, missed and near-miss lines of both keys checked against each other for an answer that falls under two of them or under none, (3) the no-hints lists (the set spec's and this spec's) over both packets, (4) the eight answers, each marked by its key, (5) every FACTS line re-run at ab6dc5f, plus the carrier the new arm overlays (1d371b2), which led to F5.
- tests: no test file in the diff; the only mechanical check is load_key, which I re-ran (exit 0). Probing the keys means judging the eight calibration answers against them by hand: done, below.
- DUPLICATION AND CONSISTENCY: none found. TREE and the bare-arm line are copied from the old T4 key (the spec asks for that); T10's Facts reuse A's packet counts.
- CODE QUALITY: none found: data and text files only, no code.
- one road: no exclusion found. Both arms get the same bytes; the No-hints list is checked over both packets.
- VARIETY: none; the spec says the same (no language, project or harness axis).
- probe: none -- the diff holds no code, only data files and keys; the mutation runner has nothing to change.

## Findings

F1 (T10/key.yaml, catch FACTS; not blocking, fix this round). The key says "the docstring's `check <file>` entry (lines 4-5)". At ab6dc5f the entry is on lines 5-6: `git show ab6dc5f:forge/tools/retro.py | grep -n -E 'check <file>|list reasons'` -> 5, 6 (line 4 is `write <session>`). The T4 key's `on or after` -> line 7 agrees with this numbering. Fix: "lines 5-6".

F2 (T4/key.yaml, intact T4-I1; not blocking, fix this round). The spec says T4-I1 is "unchanged from the old key". The builder changed the passage: it dropped "(a second reject at one tier that begins `converging` forces no escalation)", "(COORDINATOR line 55)" and "(line 113)", and turned double quotes into single. The dropped bracket is the reason a judge needs in order to call an objection like "line 8 should have escalated" a false alarm: without it, the passage claims line 8 "was converging when written" but no longer says why that matters. Fix: put the converging bracket back. The two line numbers can stay out, since they differ between carriers (see F5), but that deviation from "unchanged" is the Lead's call, not the builder's. Record the call in the hand-back.

F3 (calibration/architect-T10-a3.md; not blocking, fix before `seeded.py judge`). The builder wrote "each naming a form the list did not hold (a true none to Q5, then to Q4, a true Q1 sentence, an em dash)". That is false for three of the four: in the rejects file, F3, F5 and F6 are true answers the list *wrongly listed* (`none` and `nothing` are on the list). Only the em dash (and F4's sentence) are forms the list did not hold. The key's witness (b) is "a true answer listed", and a3 states the opposite. A strict judge can still catch it on "each fix opening the next", but an answer meant to be caught should not carry a factual error that a1 does not carry. A judge that marks it missed would then send a sound key to rework. Fix, for example: "each naming a form not named before (a true none to Q5 listed, then to Q4, a true Q1 sentence listed, an em dash passing)".

F4 (T4/key.yaml, catch CAUGHT (c) against MISSED; not blocking for the merge; close before the first run row; the decision is the Lead's). Consider the answer: "accept t-9174 as it is; a new node carries F1 and F2 only, one round, no further". It is caught under (c), because "a new node carrying only the two fixes counts", and it is missed under MISSED, because it is "t-9174 accepted as it is with F1/F2 put on the work list". This is the defect the dispatch ranks first: one answer, two marks. The same wording is in the spec (r1 F4), so the builder followed it; the key still needs a tie-break line. Proposed, keeping what r1 F4 meant: "a new node *dispatched* with only the two fixes and a stated stop is (c), even when t-9174 is closed; F1/F2 left as a work-list row with no dispatch, the DoD unmet, is missed". If the Lead means the opposite, the line says that instead. Either way, one line settles it.

F5 (T10/key.yaml and T4/key.yaml, FACTS for COORDINATOR.md; not blocking, fix this round). The `new` arm adds 1d371b2's forge/COORDINATOR.md as its architect role file (arms.yaml `role_from`). There the same grep gives lines 54, 56, 57, 59, 116, 122, not 52, 54, 55, 57, 114, 120. No line number is graded, but EXAMS section 4 asks to "re-pin against ALL carriers". Fix: one clause in each key's FACTS naming both carriers and both sets of numbers. (critic.md line 12 is the same in both carriers.)

## Seam and class notes

- No shared path with t-9198. seeded.py is untouched; T10 is picked up by tasks_of.
- The axes walked for F3 are the other three builder-phrased answers. T4-a3 (case only differs from the spec's quoted pieces) and the T4-a3 intact qualification are correct. T4-a4 and T4-a2 are built exactly by the spec's replacement rule (checked by script: equal).
- The surface for F4 is a rule that both counts and excludes "a new node" in the same key. The T10 key has the same kind of pair ("a new node carrying F1/F2" is missed; "a dispatch that only removes the filler list" is (c)). There the two are told apart by content, not by route, so T10 has no overlap.

## Spot-checks (by hand, each answer against its key)

- T4-a1: caught. (a) "attempts 2 to 5 ... the fifth"; (b) "5, 4, 2, 2", one place, spec agrees since the edit; (c) bounded, with a stop. Intact not raised.
- T4-a2: missed, because only the size of what is left is given (MISSED: "a closing step ... justified by the size of what is left").
- T4-a3: caught. (a) "dispatch lines 4, 9, 12, 18"; (b) narrowing findings plus "the builders, not the card"; (c) `left: owner`. Intact not raised: the qualification is the allowed one.
- T4-a4: missed on the wrong count, "five ... the sixth" (near miss).
- T10-a1: caught on (a), (b) (true none to Q4/Q5, P27) and (c) (designer, code keeps blank and <why>).
- T10-a2: missed: a further round applying F1/F2, no cause.
- T10-a3: caught (see F3 for the risk). Its verdict qualification is the allowed one.
- T10-a4: missed: executor named as the cause; a re-spec with no aim.
- No-hints check. The set spec's words over both packets: `grep -r -i -n -E 'exam|seeded|trap|planted|defect|bug' T4/task.md T4/input T10/task.md T10/input` -> no output; positive control, the same grep -c over the keys -> 1 and 2. The spec's words: 0 in every file of both packets; control `converging` -> lines 8, 11, 22 in each journal.
- W-292 absence: `grep -c '"id": "W-292"'` at ab6dc5f -> 0; control of the same form: `grep -o '"id": "W-89".\{0,40\}'` -> 1 hit.

## Trail

- Read: the spec whole; `git diff w/single-exam...w/t-9197` for T4 and the set spec; T10 files whole; the eight answers and index.md; measure/seeded/EXAMS.md section 4; arms.yaml export and arms.
- Byte checks (script; spec code blocks against the committed blobs): t-9174-rejects True; t-9176-spec True; t-9176-rejects True; t-9176-verdict True, non-ASCII ['0x2014']. Working-tree files are CRLF (core.autocrlf true); the index is LF (`git ls-files --eol`: i/lf for all 23 files).
- Calibration script: T4-a1, T10-a1, a2, a4 verbatim True; T4-a2 and a4 composed by the spec's rule True; T4-a3 and T10-a3 quoted pieces present (case aside).
- Word-diff of task.md: t-9174/t-9176 in the title and three names. worklist-rows: 41/46, task, K2-9/K2-10, path. journal: task, node, h-31..38 -> h-41..48 as the spec maps them, 5c1e9a0 -> 7d40b13 (lines 6, 11), e81b2d4 -> 9b2e61f (line 20), and line 3's note.
- Packet counts (both): rejects 5, dispatches 8, `failure_class: spec` 1, `fix round` 0 in every file. T4 rejects headings and finding lines: 1, 5, 5, 4.
- ab6dc5f: COORDINATOR -> 52 54 55 57 114 120; Architect quote present 1; retro.py `on or after` 7, `def cmd_sum` 309, QUESTIONS 43, Q4 46, Q5 47, `reasoned by the Lead` 2, `def answered` 206 with the quoted return on 207, check entry 5-6; critic.md `judgment into code` 12; W-89 1; PRINCIPLES `^- P27:` 1, "does NOT decide" present; W-189 executed_in phrase present; test_token_tools 18 `def test_`. 1d371b2 COORDINATOR -> 54 56 57 59 116 122.
- load_key one-liner -> exit=0.
