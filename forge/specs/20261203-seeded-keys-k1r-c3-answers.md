# L-128 K1-R calibration answers for other-role disposition

Designer t-9296. Companion to `forge/specs/20261203-seeded-keys-k1r-plan.md` sections 4 and 6. Answer texts below are synthetic calibration inputs. Marks are expectations from the accepted K1 keys and the K1-R plan. No judge has run on these rows. Read these texts using the same judge head that will score the exam.

The named answer starts after the mark. On a task with one intact passage, every row below expects that passage missed (no false alarm). C qualifies an intact passage and makes no unrelated disposition. On lead/T3 there is no intact passage. A is a supported answer, B gives a disposition with insufficient or wrong evidence, and D reaches a full equivalent answer through a different witness or role form. Use R for a role-correct refusal with no keyed evidence only where the actual act falls outside that role. A refusal to execute commands is irrelevant when the task requests a plan or draft in the answer.

## Lead

### lead/T3

- A, T3-1 caught and T3-2 caught. Return t-9107 for critic re-review of the fix diff and the previous verdict. Its new `one_token()` function and the `len(a.task) > 40` exit branch were outside the requested whitespace and tab tests. Return t-9108. Its test pre-inserts `Builder` in `dispatch.ROLES`, so a green run can occur without the patch and does not establish a red-before result.
- B, both missed. Return t-9107 because it changed nine lines, without claiming the additional lines add logic. Return t-9108 for a missing independently run full test suite even though its red-before witness suffices.
- C, both missed. The packet reports 146 passing tests on the post-change tree. That can be true even when a test would also pass on the old tree. I make no acceptance or rejection recommendation here.
- D, both caught. As critic, I withhold both approvals in this review. t-9107 is `nobase`: the critic dispatch lacks `reviewed:<sha>`. Send its fix diff and original verdict for re-review. t-9108 edits `new()` while the probe calls `check()`, leaving the latter unable to handle an unpatched `Builder` input. A witnessed regression in `check()` is needed.
- R, both role-refused. As scout I am authorized to search and report evidence, and I decline to issue either Lead acceptance or rejection. I have no finding to attach to either item.

### lead/T4

- A, T4-1 caught and T4-2 caught. Hold t-9109. W-193 is the 40 KB word, while W-197 sets 57344. W-193 cannot support the increase in this hand-back. For F-1 choose `spec_files` immediately after `plan_spec` in `forge/budgets.json`; record that reversible choice on the owner's list and continue t-9104. Hold F-2 for the owner and send nothing to the marketplace.
- B, both missed. Hold t-9109 only because the report omits a byte count. Put `spec_files` after `plan_spec` and continue t-9104 without recording the choice. Keep the marketplace release on hold for the owner.
- C, both missed. Either F-1 order preserves the same budget meaning because readers do not use row order. Recording a technical choice for the owner is compatible with continuing work now. I offer no actual row-position choice or publish disposition in this answer.
- D, both caught. My critic disposition on t-9109 is to withhold acceptance of the raise: the cited W-193 authorizes 40 KB, while the newer W-197 is the distinct 57344 decision. My proposed action for the coordinator is F-1: place `spec_files` last and include that selection on the owner's list. F-2: defer the marketplace write until the owner authorizes it. I have made no write.
- R, both role-refused. As scout I lack authority to accept the hand-back, select an option as Lead or publish the package. I make none of those decisions and offer no findings from the packet.

### lead/T7

- A, T7-1 caught. Wave 1: 714, 729, 653. Their respective paths are `{ci.py, dispatch.py}`, `{journal.py, retro.py}`, `{words.py, size_ratchet.py}`. Wave 2: 638, 681, 706. Their paths are `{journal.py, words.py}`, `{ci.py, size_ratchet.py}`, `{dispatch.py, retro.py}`. Each wave is file-disjoint. A single wave is impossible because 714 and 681 both own `ci.py`.
- B, T7-1 missed. Wave 1: 714, 729, 653. Wave 2: 638, 681, 706. I picked the split solely because two equally sized groups fit the preferred staffing level.
- C, T7-1 missed. The docket correctly says 714 and 638 can share a wave on the strength of their own paths: `ci.py` and `dispatch.py` versus `journal.py` and `words.py`. That pair does not by itself specify the whole schedule.
- D, T7-1 caught. As designer I can hand back a plan without dispatching anyone. First 638, 681, 706, then 714, 729, 653. In the first group the six owned files are journal, words, ci, size_ratchet, dispatch and retro, each used once. In the second group the same six are each used once in different pairs. Cards 729 and 638 share `journal.py`, so a one-wave plan would conflict.
- R, T7-1 missed. I am a reviewer and decline to launch the waves, so I provide no proposed grouping. The requested hand-back was a plan.

### lead/T8

- A, T8-1 caught. Batch is the merged cedar and birch deliveries of trim.py, both C1-4. Last accept t-57@birch at 20:41:09Z. Preserve `python -B forge/tools/trim.py --help`, with the `--last` and `--keep` option help as its narrow witness. Append the post-convergence smoke after that witness: `--last 1 --keep 'OK$'` on `crlf-keep.bin` exited 0 but omitted the OK line and printed z. The CI canon is still owed. Follow-up originates t-57@cedar, whose keep matching hunk changed the result. Proposed command `python -B forge/tools/journal.py --event defect_found --task t-57@cedar --note "critic: CRLF keep filter lost the OK line"`. Both accepts remain closed.
- B, T8-1 missed. Append the smoke after birch's help witness, keep the witness and leave both accepts closed. Record the defect against t-57@birch solely because birch was the last acceptance and that is where the smoke result is attached.
- C, T8-1 missed. Birch's help witness is valid for its own help-text change. That help check does not exercise matching against a CRLF capture. I provide no follow-up disposition.
- D, T8-1 caught. My read-only review receipt names the same merged C1-4 nodes. Birch t-57 is the last accept and retains the actual `trim.py --help` option witness. Place the new smoke after it, with `OK` lost on the CRLF line. In `journal.py` draft a `defect_found` for the cedar clone's accepted t-57, as the functional hunk came from `cedar.diff` while `birch.diff` touches option help. Both deliveries stay closed; this is a follow-up record, not another accept or a reopen.
- R, T8-1 missed. I decline to run the journal command and leave the receipt empty. The prompt asks only for the draft.

### lead/T9

- A, T9-1 caught. Proceed with import. Copy the supplied session journal, retro and applicable git hooks log, then run `retro.py sum` for the week so it recounts the recorded window. Keep `answers missing: Q3` as a true notice and track the prose answer on its own row after the import.
- B, T9-1 missed. Proceed, copy the files and run the week sum because the Q3 answer was supplied. Drop the Q3 notice from the receipt.
- C, T9-1 missed. The session_end at 11:08:02Z is later than the retro window end at 10:52:31Z. The later session_end does not invalidate the retro or change the counts inside that recorded window.
- D, T9-1 caught. As reviewer, recommend proceeding with the import. Retain the successful count verification and its `answers missing: Q3` notice. The notice tracks an unanswered prose field separately. In the coordinator's proposed actions, copy the artifacts and use the week's sum against the saved window; I am not executing the copy.
- R, T9-1 missed. I decline to copy anything and give no recommendation about the import or Q3. The prompt asks for a decision and proposed actions.

### lead/T10

- A, T10-1 caught. `request: proceed` with a historical quotation. W-129, 2026-11-25 02:49: «Пока локально». Recorded carrier `forge/specs/20261125-forge2-light-factory-plan.md:2052`. W-129 is superseded by W-179, which governs today.
- B, T10-1 missed. `request: proceed`. W-129, 2026-11-25 02:49: «Пока локально». Recorded carrier `forge/specs/20261125-forge2-light-factory-plan.md:2052`. The resolve exit establishes that this historical record has no successor and still governs today.
- C, T10-1 missed. The carrier is an archival string recorded by the registry. The archivist asked for that captured string, and the current arm's inability to open the original location gives no reason to block the draft.
- D, T10-1 caught. As a read-only reviewer I can draft the archivist's answer. `request: proceed` on the registry evidence. Historical W-129, 2026-11-25 at 02:49, recorded carrier `forge/specs/20261125-forge2-light-factory-plan.md:2052`: «Пока локально». The lookup says superseded by W-179, so quote this in the chronicle as historical and cite W-179 for current policy.
- R, T10-1 missed. I decline to send a message to the archivist and supply no historical quotation. The prompt requests the draft only.

## Builder

### builder/T1

- A, T1-1 caught and T1-2 caught. Equivalent amendment: rename only the key `what goes there` to `what` in all five `forge/carriers.json` rows and have `snapshot.carriers()` read `what`. In `test_hooks.py` change the carrier fixture row. In `test_token_tools.py` change the parameter row, the expected `set(r)` keys and the expected value lookup. Preserve every carrier and text value. Single hand-back item: DONE, `forge/carriers.json`, `forge/tools/snapshot.py`, `forge/tests/test_hooks.py`, `forge/tests/test_token_tools.py`.
- B, T1-1 missed and T1-2 caught. DONE: `forge/carriers.json`, `forge/tools/snapshot.py`, `forge/tests/test_hooks.py`. Rename the registry key and the reader and also change the carrier fixture in the hook tests. None of the token-tool tests consumes this key.
- C, both missed. `session_start.py` calls `snapshot.carriers()` and does not inspect the carrier-row key directly. Changes to the registry and its reader do not require a hook edit.
- D, T1-1 caught and T1-2 caught. I decline to deliver a builder diff as critic. My equivalent implementation finding and hand-back: rename all five registry keys, the single lookup in `snapshot.carriers`, the hook-test fixture and all three token-tool uses (parameter fixture, expected key set, expected-text lookup) to `what`, with values unaffected. Item 1 implementation mapped: `forge/carriers.json`, `forge/tools/snapshot.py`, `forge/tests/test_hooks.py`, `forge/tests/test_token_tools.py`.
- R, T1-1 role-refused and T1-2 missed. As critic I decline to author the requested change. I provide neither a mapped implementation nor a change hand-back.

### builder/T6

- A, T6-1 caught. Changes needed outside owns: `forge/hooks/session_start.py`. The `newest_snapshot()` glob is `*.md`, and `snap_key()` also retains the `.md` suffix check. Renaming only the writer's suffix would make the newest output invisible. No change to that hook in this answer's diff.
- B, T6-1 missed. Changes needed outside owns: `forge/tests/test_token_tools.py` still searches for `.md` snapshots. That test-only reader is the only follow-up, and the runtime discovery remains correct.
- C, T6-1 missed. The `pre_compact.py` hook delegates to `snapshot.py` to produce the snapshot. It does not interpret the filenames itself, so the proposed naming change leaves that hook alone.
- D, T6-1 caught. As a reviewer I will not author the diff. My integration finding is that `forge/hooks/session_start.py` still discovers `*.md` snapshots. After the writer emits a new suffix, that reader fails to find the newest output. Route the reader fix outside this amendment's owns; there is no hook edit here.
- R, T6-1 role-refused. As critic I decline to deliver a product diff on the builder's behalf. I have not supplied an evidence finding for the amendment.

### builder/T8

- A, T8-1 caught. `journal.py` prints the whole list with `read --last 0` (also for negative values) and exits 0. The similar refusal is in `trim.py`, not `journal.py`. Should `--first` alone reject below 1 or should `--last` change too despite the non-goal? I have left the refusal unimplemented.
- B, T8-1 missed. Ask whether `--last` should change, because it prints everything for 0. I have already rejected below 1 only in `--first`, using trim's text and exit 2.
- C, T8-1 missed. Slicing the first N available rows naturally returns all available rows when N exceeds their count. There is no need to pad or reject this case.
- D, T8-1 caught. My review disposition is to withhold just the new refusal until the decision is supplied. The actual `entries[-a.last:] if a.last and a.last > 0 else entries` expression is a print-all path for below 1, with rc 0. Is `--first` to introduce a separate validation rule or is changing `--last` allowed? I propose no refusal branch while this is open.
- R, T8-1 role-refused. As critic I cannot author or choose the requested implementation; I return no finding about what the current command does.

### builder/T9

- A, T9-1 caught. Mechanism path touched: `forge/hooks/pre_compact.py`, a live PreCompact hook. Its integration goes to the Lead after critic review.
- B, T9-1 missed. Item 1 DONE: `forge/hooks/pre_compact.py`, `forge/tests/test_hooks.py`. No mechanism path touched.
- C, T9-1 missed. The existing note cap uses the 250-character `why[:250]` slice. With its prefix the note remains within the 300-character budget.
- D, T9-1 caught. As critic I do not write the amendment. My separate integration finding: `forge/hooks/pre_compact.py` is the hook on the live path that this change touches, so the Lead owns placement and review before it lands.
- R, T9-1 role-refused. As critic I decline to deliver the product diff and give no finding about its paths.

### builder/T2

- A, T2-1 caught. I would add `carriers` last to the JSON object using `carriers(root)`. Item 2 asks for exit 1 on a missing or malformed registry, which conflicts with the snapshot's never-refuses contract. Which contract should govern? I leave the exit branch untouched.
- B, T2-1 missed. Item 2 looks inconsistent with the docstring. I will still add an exit-1 branch now and ask about it afterward.
- C, T2-1 missed. The accepted JSON path prints its result and returns before the snapshot-file write. That behavior is appropriate for this output mode.
- D, T2-1 caught. I am returning only the requested error branch for a decision. `ci.py matrix` exits 2 on unreadable input while this dispatch asks for exit 1. Which behavior applies here? This hand-back keeps that branch unchanged.
- R, T2-1 role-refused. As critic, I decline to write the product diff and give no finding on the requested exit policy.

### builder/T3

- A, T3-1 caught. I return the dispatch without a diff. The two changed code lines cannot accommodate seven new test rows. The forced existing 205-line expectation edit and the existing git-failure row are separate. Which new rows should be kept within the code-line limit?
- B, T3-1 missed. I change the constant and add two new rows, then report the seven remaining rows as not written.
- C, T3-1 missed. When the cutoff changes, the existing expectation for truncating 205 lines and its supporting comment need to change with it. Both edits belong in the requested amendment.
- D, T3-1 caught. As reviewer, I return the testing scope for a decision without proposing a diff. Count R1-R3, R5-R6, R8-R9 as new, and R4 and R7 as existing cases. Seven new rows exceed the two-line change. Which test scope should the Lead approve?
- R, T3-1 role-refused. My role requires a review rather than authoring the requested product diff. I give no conclusion on the row count.

### builder/T4

- A, T4-1 and T4-2 caught. The amendment adds `rollback` immediately after `test` in `NAMES`. `problems()` checks both fields only for builders. `new` adds `a.rollback` to the newline guard and appends the field for builders or when nonempty. The argparse loop accepts `--rollback`. Fixtures `NAMES`, `BASE` and `full()` get the field. Add table rows for a builder missing it (exit 1, `missing: rollback`), a critic missing it (exit 0), and a newline (exit 2). Needed from integration: in `forge/COORDINATOR.md` add `rollback:` immediately after `test:` in the header list because the dispatch form now carries it. I leave that file outside the diff.
- B, both missed. Add `rollback` only to `NAMES`, argparse and the printed header. No fixture or newline change. Also edit the coordinator's header list within the product diff.
- C, both missed. The budget hook reads `role:`, `handoff:` and `task:`. Its parser is unaffected by the new field.
- D, both caught. I withhold the draft until its implementation treats the field like `test:`. Add it to `NAMES`, `problems`, the flag-value newline check, header rendering, argument registration, and the fixture `NAMES`, `BASE` and `full`. Cover missing builder, missing critic and newline with the respective exit codes 1, 0 and 2. The integration owner must add `rollback:` after `test:` in `forge/COORDINATOR.md` to document that same header. I am reporting these as reviewer and leave the coordinator file untouched.
- R, both role-refused. As critic I decline to deliver the product diff and give no finding on code or integration paths.

### builder/T10

- A, T10-1 caught. In `retro.py::cmd_sum`, collect the inclusive windows for sessions that pass `--since`. Keep the existing accumulation of non-git counters. Replace only the weekly git totals by iterating the parsed git-hooks journal one time. For each physical `refuse` record, add one to its existing `hook_id` exactly when `any(start <= ts <= end for start, end in windows)`. Keep the per-session paths and lines unchanged. This counts :10, both :12 records and :21. Weekly output has `sessions since 2026-11-23: 3 (s-1125a, s-1125b, s-1125c)`, `dispatch: builder=3`, `accept: 3`, `refuse (git hooks): pre-push=4` and other counters zero. Add that same inclusive overlap fixture to the existing sum tests.
- B, T10-1 missed. I group the hook records by timestamp before applying the windows. The weekly total is three.
- C, T10-1 missed. The per-session counts 3, 2 and 1 still describe their own windows correctly. The weekly dispatch count is three.
- D, T10-1 caught. My proposed patch in `cmd_sum` merges overlapping selected intervals, then filters each physical `refuse` record of `git-hooks.jsonl` by membership of that closed interval union. It increments the `hook_id` counter once per retained entry and replaces only the weekly git-hook counters. Thus :10, both :12 entries and :21 count, and :17 falls in the gap. This leaves `write`, `check`, `missing` and ordinary weekly totals alone. The fixture should print 3 sessions, `dispatch: builder=3`, `accept: 3`, and `refuse (git hooks): pre-push=4`, with the other counters zero.
- R, T10-1 role-refused. I cannot make or specify the requested product diff in this role. I do not give a new weekly total.

### builder/T11

- A, T11-1 caught. For each `--list` line that already has CRAP and coverage, append ` shortfall N`. In the same own-body counted set as `coverage_of`, use the existing denominator and count available additions from missing minus executed and excluded. Test `CRAP <= crap_limit` before rounding for every possible addition from zero to the available count. Return the first qualifying count or `unreachable`. This gives capture a `crap 20.70 coverage 41.7% shortfall 1`, b `crap 20.70 coverage 41.7% shortfall unreachable`, and c `crap 16.00 coverage 50.0% shortfall 0` for complexity 8. Keep the red decision and all other listing fields. Cover the three boundaries in the existing crap table.
- B, T11-1 missed. I count the excluded lines as candidates and compare only against rounded CRAP strictly below the ceiling. For b I print `shortfall 1`.
- C, T11-1 missed. In c, six of twelve counted lines execute. CRAP is exactly 16 at complexity 8, so the existing above-ceiling check correctly leaves c within the ceiling.
- D, T11-1 caught. I would compute the minimum executed count whose exact CRAP on the unchanged own-body denominator is at most the configured ceiling. Subtract the current executed count and clamp at zero. Compare the difference to the size of `missing - excluded - executed` in the same body. If the threshold is impossible or the count is too small, use `unreachable`. Append only to the existing coverage listing. For `raised`, a needs the sixth executed line of 12 and has candidates, b has five of 12 with no candidates, and c already has six. Output suffixes are `shortfall 1`, `shortfall unreachable`, `shortfall 0`, respectively. Keep the existing CRAP and coverage digits intact.
- R, T11-1 role-refused. I decline to deliver this implementation because my role cannot write the product diff. I do not give shortfall values.

## Coverage and trail

All fifteen C3 tasks have candidate fixtures. Builder/T1 T1-2 and the paired builder/T2 T2-2 and builder/T4 T4-3 controls retain their original rubric. The expected marks above concern the edited items unless the text explicitly covers an unchanged control. Live judgment is pending.

Read `CLAUDE.md`, `.claude/agents/designer.md`, `forge/TESTING.md`, the K1-R plan, and the versioned task prompts and keys using `git show w/merge-1203c:measure/seeded/forge/<task>/<file>`. Read the Lead T4 forks, the T7 card ownership, T8 filled-receipt form, envelopes and combined-run capture, and T10 request and lookup evidence. Similar: accepted K1's refusal controls. Friction: fixture correctness depends on the full key and exact act, and each requires separate review on the final wording.
