# Re-walk 2 of the 27-28.11 scenarios, share 2 (table rows 8-14) -- critic t-9851JGZ

Reviewed the spec at a5ab29f (HEAD; b7e6165 applied the 17 drafts, a5ab29f added HP-1c in part 2). Changed text from `git diff c3c2eaa a5ab29f -- forge/specs factory/RULES.md`, with each touched card read at HEAD. Previous verdict: `forge/specs/reviews/20261208-rewalk-scenarios-2.md` (t-9725, findings F1-F3). Rows 8-14 are report lines 16-22, the same items 8-14 that verdict walked.

## Verdict lines

1. row 8 (cases in Zephyr, code in the framework, bugs in Jira; Zephyr read-only or a torn create): fit -- path changed by the apply, result still right. Held by C3-1 `delivery` (`state: written|confirmed|unknown|refused|not_sent`), C3-7 edges "Receipts" (re-check before any retry; never attempted -> `not_sent`), and C4-8 K1, K2, K5. Today TC-1a/TC-1a2 changed how cases get delivered. C4-8 now uploads the case author's files as written. C4-1 `at_stop` refuses a case file whose bytes changed after its row, and its door relaunches the author (C4-8 K3). C4-8 CASE IDS IN TESTS (`case_id_form`, `case_ids.py`, K6) links the framework code to the Zephyr receipts. The previous F3 is closed by `not_sent` (C3-1, C3-7, C4-3 `go_on_without`). C4-8 `free agent:` still answers.
2. row 9 (explicit regression of an area; a third test lacks data): fit -- path changed, result still right. Held by frame section 1 "P24 and W-224 in the default story pass" (unchanged), C2-3 Delivers (explicit run request), C4-1 direct entry, A33 L14/L21 (unchanged; `stand unavailable` with its attempt). What changed: C2-3 now names a check's `variant`, and C3-3 `result_per_obligation` counts only results from that variant ("green on another environment" goes to Not proven). Both make the area's result stricter, never looser.
3. row 10 (supplied cases: one partly automated, one ambiguous, stand down): fit -- path changed, result still right. Held by C3-2 "Two performers per `tests` group" (the case author lands each supplied case first, with `obtained_by` and its words verbatim), C3-2 "Supplied `tests` inputs" (now with `cases`), and C4-1 direct entry plus K7. The ambiguous supplied case gets one question to its supplier (A32 L6 "a supplied case's defect -> one question to its supplier"; C4-1 `open` "a supplied case goes to its supplier"), and the two cards agree. The named cost holds: the first test write waits for the one root question (A2 edges, K7; frame 2e).
4. row 11 (same cases, no framework or a broken command): fit_with_fixes -- path changed, result still right. The broken-command half is unchanged (C4-4, C3-3 `red-causes.yaml`). The no-framework half changed: C2-3 NO TEST BASE (OB-2) proposes a new tests root with its own manifest. A2 now names product manifests and lock files and gives them one `outward_permission` question. Both texts tie that question to the plan stop, but this row is a direct `tests` entry where no plan stop runs: F2 (does not block, because A2 edges still guard every write with the one root question).
5. row 12 (pause by a limit; a new agent resumes; five variants): fit -- path changed, result still right. The previous blockers stay fixed. F1 is fixed in A29 (a) LIVENESS ("that relaunch, and the one after `claim_broken: stale` or `claim_broken: released`, first takes C4-1's saved-story resume check"), K3, and C4-1 edges ("a launch that ended with no `cut` event and no return ... is resumed as after a cut"). F2 is fixed in C4-1 `stopped` (A37 L6 re-read, anchor `re-read the sources`, present in the A37 L6 row) and C4-1 K12. Today HP-1a/b changed the host-launch-error road from `no_move` to `stopped` with door `resume --story`, so the resume check still applies. The build measure per variant is unchanged (C4-1 `stopped`, A9). Named cost: a launch never proven ends in a new route-`none` story, which reuses nothing, so the error goes the safe way.
6. row 13 (two parallel groups; a process loses contact; shared file or stand data): blocker -- path changed by the apply, result open. The parts that hold: A29 (a) LIVENESS, (c) TORN RUN (now per LEASE UNIT `<name>/<variant>`), the C3-1 artifact no-op, C4-4 "Artifact saved, row refused", and A35 L5 for the shared file. TC-1a added a second launch per group: the case author runs while the automator runs (C4-1 `open`, `waiting`). Its claim and liveness contradict A29 (a), and an author process that dies leaves the group waiting forever: F1.
7. row 14 (stand partly up or a stub; unknown format, timeout, repeatable red, flaky): fit -- path changed, result still right. Held by C4-4 K1 and edges, A14, A33 L10/L20, A26 `flaky` (12 hits before and after), and A7 "checked only on a mock". What changed: a named variant that is unreachable at run time -> the `env_missing` question (C4-4 run, C4-3 ENVIRONMENT GAP), and stand state per variant unit (A29 (c)), so a torn run on `mock` marks only `mock`. Both narrow "partly up" correctly.

one road: F2 is a plan-stop-only road on an ordinary condition (a direct entry), fixed this round in the two cards it names. No other exclusion was found in the changed text of these rows.
VARIETY: F1 stops a stage on an ordinary event with no door and no question, so it blocks. F2 is guarded by the root question, so it does not.
class completeness: Concurrent-launch axis: every C4-1 predicate that reads "a launch with no return" (`open` twice; `at_stop`'s delivery retry reads `delivery_blocked`, not a launch), checked against A29's claim key, `parallel_max` count and break. Only the `cases` kind runs beside a performer of the same (stage, group), so F1 covers the class. Plan-stop-bound axis over OB-1/OB-2's texts: C2-3 NO TEST BASE, A2's product-file question, C2-3 `project differs` ("her approval at G3.P"), and A2 K7 (waived G3.P, which already falls back to the root question). F2 names the first three. Previous fixes re-read: F1 (A29, C4-1 edges), F2 (C4-1 `stopped`, A37 L6), F3 (C3-1, C3-7, C4-8 K5).
probe: none -- a spec re-walk gate: no code, no tree to mutate.
verdict: blocker -- 1 blocking finding (F1, row 13), 1 non-blocking (F2, row 11); failure_class: spec. The other five rows hold.

## Findings

F1 (blocks row 13). SURFACE: claim and liveness of the `before: performer` launch kind (A1 `cases`) running beside its group's performer. Today's TC-1a text and A29 (a) disagree in three places:
- (a) A29 (a) says "A live claim makes that (stage, group) running for every later compute". C4-1 `open` launches "the case author ... at the next `next`, while the performer runs", on the same (stage, group).
- (b) A29 (a) says "`parallel_max` counts live claims", and every launch has a claim (A29 INVARIANT). C4-1 `waiting` says "that kind's launches never count against `parallel_max`, which counts groups".
- (c) C4-1 `open` decides "one author launch per group at a time (journal: a `cases` launch with no return)" and "an author launch live, or a return open -> the group waits for the author's return". A29 breaks a dead launch's claim and makes "the work ready again as a relaunch", but the journal predicate never sees a return.

Input -> output for (c): the automator of group A returns a case on CASE-1, and the author is launched. The host then kills the author's process (a quota). At the next compute A29 writes `claim_broken: process gone`, but C4-1 still sees a `cases` launch with no return, so no author is launched. The automator returns, sees an open return, and the group waits. Nothing answers CASE-1 and nothing reaches `no_move` or a question, so group A stalls with no door. The TC-1a draft (`20261208-tc1a-stage4-flow-draft.md`) never mentions A29 (grep for claim/A29/liveness: hits only on `parallel_max`).

Smallest fix, one clause in each card:
- A29 (a): "a claim is keyed (stage, group, kind); a `before: performer` kind's claim (A1 `cases`) runs beside its group's performer claim and is not counted by `parallel_max` (C4-1 `waiting`)".
- C4-1 `open`: "(journal: a `cases` launch with no return and no `claim_broken` after it, A29 (a)); a broken author launch is relaunched as A29 (a) says, its resume check first, and is not counted toward `case_returns_max`".

The last clause is needed because "one that answered nothing counted" would otherwise spend a chain on host crashes.

F2 (row 11; does not block, fix before close). SURFACE: OB-1/OB-2 texts that reach the person only at the plan stop. C2-3 NO TEST BASE has "the `plan` performer's own look", "'Where tests go' proposes a minimal base", and "The G3.P approval is the one ask". A2 has "one `outward_permission` question ... due at the plan stop, so it rides G3.P's one message". C2-3 `project differs` has "her approval at G3.P". Row 11 takes row 10's supplied cases on a direct `tests` entry, where `plan` is unentered (C4-1 direct entry: "Skipped stages stay unentered").

Input -> output: the supplied cases arrive and the project has no test base. No one proposes the framework, its version and its reason, and her only question is the frame 2e root question. That question names a root, not the base, the cost or the product-manifest choice, so the A2 question has no due point. C4-3 "Outside those stops ... where ... permission remains open" lets a performer ask, so no write happens without her word. But the plain-words proposal that NO TEST BASE promises is lost on this road, and a free agent would say it.

Smallest fix (C2-3 NO TEST BASE, one clause): "with no plan stage entered (a direct `tests` entry), the `tests` performer makes the same proposal and it rides the one root question (A2 edges, frame 2e), her answer writing the root". A2 product-file passage: "due at the plan stop, else with that root question".

## Seam and class notes

- F1 touches C4-1 (TC-1a's `open`, `waiting`) and A29 (a). The apply-coherence sibling may find the same pair. If so, fix it once and drop the duplicate.
- The A37 L6 anchor `re-read the sources` appears only in C4-1 and in the A37 L6 row (part10). That is one carrier and one reader, consistent.

## Spot-checks

- Report rows 8-14 = report lines 16-22 (`grep -n "^|"`); their first words match items 8-14 of the previous verdict.
- "while the performer runs": 0 hits at c3c2eaa and 1 at HEAD in part3b, so TC-1a brought it in today. Positive control: the same grep found the phrase in the TC-1a draft.
- `flaky` in part6: 12 hits at c3c2eaa and 12 at HEAD.
- "resume check": 2 hits in part8 (A29 (a), K3) and 3 in part3b. The previous verdict measured 0 in part8.

## Trail

- Read: the previous verdict whole; the report's first table (lines 7-22); the changed passages of C2-2, C2-3, C3-1, C3-2, C3-3, C3-7, C4-1 (`waiting`, `open`, `at_stop`, `stopped`, `no_move`, relaunch block, keys, edges), C4-3 (Delivers, one message per stop, K17-K20), C4-4, C4-8, A1, A2 (Delivers, edges, K7), A7, A9, A12, A29 (a)-(c), keys, A32 L6, A33 rows, A35 L5/L8/L10, A37 L6/L7, frame section 1, 2a, 2e, `factory/RULES.md` Delivery and reporting; TC-1a draft grep.
- `git diff --stat c3c2eaa b7e6165 -- forge/specs factory/RULES.md` -> 13 files, 246+/240-; `b7e6165..a5ab29f` -> part2 only.
- A word-diff per changed line, mapped to its card heading by a scratch script (`/tmp/claude-0/s/162320899550/scratchpad/t-9851JGZ-1/cards.py`, `frag.py`).
- `grep -c -i "resume check"` over the spec parts -> part3b 3, part4 1, part8 2.
- `grep -o "not_sent..."` -> C3-1, C3-3 `outward_permitted`, C3-7 edges, C4-1 `at_stop`, C4-3, K20.
- `python -B forge/tools/refs.py check` after writing -> in the hand-back.
