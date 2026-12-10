# Re-review t-9991JGZ: N1 fix round w/t-9990JGZ de46f0c..b4beec8 against t-9989JGZ findings 1-8

## Verdict lines

- fix diff (worklist.py, test_worklist.py): fit_with_fixes -- findings 1-7 fixed as prescribed, finding 8 half fixed (invariants named, crap list still not attached; not blocking); no new defect found; 0 blocking findings
- finding 1 (question + resolve): fit -- fixed; worklist.py:513-514 refuses the pair before `read_question`, so stdin is not read; the refusal is raised inside `plain_values`, before `set_state`, `agent_fields` and `save` in `cmd_set`, so the store stays unchanged (edge met); battery row `S("--question", "-", "--resolve", "r")`, `Q()` -> 2, "not both"
- finding 2 (OWNER_FIELDS read): fit -- fixed at all four sites (worklist.py:569, :684, :694, :708); equivalent today: no parser defines `--number` (worklist.py:1343-1348 flag lists), so `getattr(a, "number", None)` is None
- finding 3 (carried is no answer): fit -- fixed; worklist.py:968 `answer if question else (commit or carried)`; row `probs(kind="question", state="done", carried=sha) == ["state done lacks its required field"]` (edge: a done question needs answer)
- finding 4 (stored-shape rows can fail): fit -- fixed; `good` carries sources and history for number and milestones, `[]` and `["a","a"]` asserted by exact text `milestones value %r unknown`, `["a"]` asserted `== []`; deleting field_legal's empty or duplicate clause now turns the exact-equality red (traced)
- finding 5 (check side of K-b and doc): fit -- fixed; rows through `record_problems(..., recs)` for a dropped key, an unknown key, a non-unique key, a key equal to a record id, milestones on a milestone record, doc `/x`, `forge/x`, 201 characters; expected texts are the code's strings (worklist.py:897-899, :925-929, :948-949)
- finding 6 (duplication): fit -- fixed; `feature_ids` (worklist.py:362) read at :156, :536, :935; `KEY_TEXT` (worklist.py:56) at :505, :940; the milestone-kind writer test moved into `field_value` (worklist.py:374-375), both writers reach it; the check-side text at :949 stays as the accepted writer/check pair
- finding 7 (stale texts, double judged): fit -- fixed; worklist.py:1092 and :1154 reworded, the test at test_worklist.py:434 follows the new print; :465 binds `judged` once by walrus (CI runs 3.12, ci.yml python-version)
- finding 8 (invariant keys, crap list): fit_with_fixes -- invariants fixed: the commit body names I1, I3, I4, I5; the crap list is still missing: the attached layer is tests + check only (fix 1)
- builder deviation `field_value(f, raw, rec, data)`: fit -- the signature change is how the writer test moved inside, as finding 6 asked; callers: two (worklist.py:397, :727), both updated; the milestone refusal still comes before the owner-source refusal in `agent_fields` and before `change_field` in owner-set, the same order as before; `known_milestones` is now computed for milestones only, no behaviour change
- tests: fit -- 164 passed (my control run); the new rows assert exact texts or membership of the code's own strings; no duplicate row (the old `probs(milestones=["a","a"]) != []` was replaced, not kept beside the new one); probe as below
- DUPLICATION AND CONSISTENCY: fit -- none found in the fix: grep `for f in e\["features"\]` over worklist.py -> only `feature_ids` itself (positive control: the same grep finds 4 hits in forge/board); grep `1-60 characters` -> KEY_TEXT plus the distinct `--milestones` usage text at :381
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels; `feature_ids({"epics": epics})` in `epics_check` wraps a list in a dict to reuse the helper: legible, not a finding
- one road: fit -- no language, project or case branch added
- factory node: fit -- not a factory node (unchanged from t-9989JGZ)
- VARIETY: fit -- the one silent default of t-9989JGZ (finding 1) is now a loud refusal; no new default
- architecture: fit -- I1, I3, I4, I5 named in the commit; no hunk touches SCHEMA, seal or render; MERGE_RULES and GROUPS untouched
- class completeness: siblings.md axis 1 (OWNER_FIELDS and feature_ids as the one list) walked: hand-written owner-flag tests in worklist.py: none left (grep `a\.priority|a\.release|a\.milestones` -> 1 hit, :827 `build_view(..., a.release)`, the view filter, not a flag test; positive control: the same grep on de46f0c hits the four sites of finding 2 plus that line); feature-id comprehensions in worklist.py: only `feature_ids`; neighbours: stale "priority and/or release" texts -> 0 in worklist.py and test_worklist.py (positive control: the same grep on de46f0c gives :1086, :1148 and test :434)
- probe: none -- no runner with `--root` exists in forge 2 (tool: none yet); the killing power of findings 4 and 5 rows is traced against the exact-text asserts instead
- ratchets/CI: not read -- no CI run of the branch was named

## Findings

1. Not blocking (finding 8 remainder). Carrier forge/tools/crap_ratchet.py: the builder dispatch's duty "report the complexity of every function you touched from crap_ratchet.py --list" is still unanswered; the fix round touched `field_value`, `agent_fields`, `question_value`, `question_problems`, `plain_values`, `cmd_add`, `cmd_set`, `cmd_owner_set`, `scalar_field_problems`, `record_problems`, `epics_check`. Request: the builder attaches those rows verbatim; whether the merge waits for it is the Lead's decision.

No new defect found.

## Seam and class notes

- Seam note of t-9989JGZ updated: N2 keeps `field_value(f, raw, rec, data)` (not `(f, raw, known)`) as the one flag parser; the milestone-kind refusal now lives there.
- N2's `--number` flag must also change two hand lists that the four-site fix does not reach: the owner-set refusal text (worklist.py:709 "needs one of --priority, --release, --milestones") and the parser flag lists (worklist.py:1343-1348). Both are correct today; noted for N2, not a finding here.
- Analogs outside N1's owns (they read plan.json epics, not the worklist rows): forge/board/check_coverage.py:36, forge/board/serve.py:120, :173 build feature-id sets inline. Named with their files for the Lead; the convergence is not this node's.

## Spot-checks

- The diff file is the commit range: `git diff de46f0c..b4beec8 | cmp - n1-fix1.diff` -> SAMEDIFF; HEAD = b4beec8; one commit in range.
- Finding 1 order: `cmd_set` (worklist.py:677-700) calls `plain_values` -> `question_value` before any state write; Refuse there ends `run()` before `save`. `add` has no `--resolve` (worklist.py:1343), so `getattr(a, "resolve", None)` is None there.
- Finding 5 rows: `recs` holds L-1 (dropped, key old), L-2 and L-3 (key k); `xref_problems` (worklist.py:921-928) gives "not a live milestone key" for old and zz, "is not unique" (count 2 > 1), "is a record id" for L-1.
- Hygiene: 0 CR in both files at b4beec8 (`git show ... | grep -c $'\r'`), LF kept as on the base.

## Trail

- Read: CLAUDE.md; .claude/agents/critic.md; hdr13.txt (whole); the t-9989JGZ verdict (whole); n1-fix1.diff (whole); worklist.py 362-405, 495-560, 670-735, 880-990 at b4beec8; test_worklist.py 805-822.
- `git status --porcelain` (wt): empty before and after.
- `git log de46f0c..b4beec8`: one commit; body has `skip: none (invariants I1, I3, I4, I5 of section 1 touched and hold; schema and seal unchanged)`.
- Grep over worklist.py at b4beec8: `field_value(` 3 hits (def, :397, :727); `feature_ids(` 4 (def, :156, :536, :935); `a\.priority|a\.release|a\.milestones` 1 (:827 build_view, not a flag test); on de46f0c 5 (:561, :676, :686, :700, :821); `-i 'priority.{0,6}(or|and) release'` 0; at de46f0c the same grep gives :1086, :1148 and test :434.
- `ls forge/tools | grep -i crap` -> crap_ratchet.py (exists; not run: ratchets are not the critic's layer).
- Control run (wt): `python -B -m pytest forge/tests/test_worklist.py -q` -> `164 passed in 9.96s`.
