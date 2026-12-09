# Re-walk fixes -- designer draft, file 2 of 2 (t-9730, 08.12.2026), r2

Second file of the spec whose head, Revision r2, sections 0-1 and RF1-RF9 are in `forge/specs/20261208-rewalk-fixes-draft.md`. Same passage form; RF10-RF14 moved here whole in r2; RF15-RF36 are new this round. Each Old and anchor below was found once in its part (trail). Apply order: none needed among these; RF1m before RF1i stays (file 1).

## 2 (cont.). Passages

### RF10 -- the stand lease across work roots and hosts (V4 F1; verdict F4, F5)

**RF10** part8, A29 first bullet. Old: «- Before implementation, resolve shared-resource protection across work roots and mixed manual and automatic runs in the [parallel-run acceptance](reports/20261128-factory-manual-review.md#параллельные-прогоны-и-повтор-ручных-проверок).» New: «- ACROSS WORK ROOTS: key `stand` field `lease_place` (default `<work_root>`; a folder inside the granted roots by a found practice or her word, outside them her word only, 2e, 2g) holds `stand-lease.json` and `stand-lease.lock`; work roots whose key `stand` names one `name` and one `lease_place` share one lease, each holder naming its `work_root` and `host`; a value that is not a readable folder -> the BUSY road of (b), never a fallback to `<work_root>`: nothing launched, printed `stand lease_place unreadable: <value>; run next again`, stages without the stand go on, after `stand_wait_s` the `stand_busy` question; a holder or a lock of another `host` cannot be checked (pid and start time are local): the holder is kept until her `stand.py release` (b), the lock is never broken by age: its L2 busy goes the BUSY road (LOCKS AND ORDER: printed `stand lock busy: <host>/<pid>; door: stand.py release --name <n> --reason "<why>"; run next again`, `stand_wait` journaled once, after `stand_wait_s` the `stand_busy` question), and only her word removes it: her `stand_busy` answer "the holder is gone: release" (the answer runs `stand.py release` with the answer id as its reason), or the door the line names; one stand with two places -> two leases (residual named: no work root sees another's place; `stand.py status` prints the place). Mixed manual and automatic runs: `walks:<n>` never both; overlap by `sharing: free` from her word or a found practice; shared resources by `check_group`.»

**RF10b** part8, A29 amends. Old: «the one writer of `<work_root>/stand-lease.json`» New: «the one writer of `<lease_place>/stand-lease.json` (key `stand` `lease_place`, default `<work_root>`)»

**RF10c** part8, A29 amends. Old: «C3-6/A9 key `stand` + fields `name` (default `default`),» New: «C3-6/A9 key `stand` + fields `name` (default `default`), `lease_place` (default `<work_root>`; `source_must_be: person_outside_roots`, as `docs_place`; read through `knowledge.load`),»

**RF10d** part8, A29 LOCKS AND ORDER. Old: «L2 = the stand lock `<work_root>/stand-lease.lock` (C3-1's form, the same 60 s break)» New: «L2 = the stand lock `<lease_place>/stand-lease.lock`, naming its `host` and pid (C3-1's form; the 60 s break only for a lock of this host; a lock of another host, or whose `host` cannot be read, is never broken by age, its busy goes the BUSY road: ACROSS WORK ROOTS)»

**RF10e** part8, A29 edges. Old: «one stand name in two work roots -> two leases (residual named: the lease is per work root)» New: «one stand name in two work roots -> one lease when both name one `lease_place`, else two (the ACROSS WORK ROOTS bullet)»

**RF10f** part8, A29 project differs. Old: «a stand shared by two work roots -> two leases (residual named)» New: «a stand shared by two work roots -> one `lease_place` (her word, or a found practice inside the granted roots), one lease»

**RF10g** part3, C3-6 key table `stand` row (ruling Q2 (a)). Old: «A29 fields: any;» New: «A29 fields: any (`lease_place` outside the granted roots: person, as `docs_place`);»

**RF10h** part8, A29 keys. Insert after: «-> no finding (judgment, P27).» New: « K14 two work roots whose key `stand` names one `name` and `lease_place`, `sharing: one`: story A's walk holds the lease, story B's run prints `stand busy` naming A's work root; `lease_place` unset in one root -> two leases; an unreadable value -> nothing launched, `stand lease_place unreadable` printed, a stage without the stand goes on, after `stand_wait_s` `stand_busy` asked; K15 A on host M1 holds the lease on a shared place, B runs `next` on M2 -> A's holder kept (cannot be checked), B busy; an M1 lock older than 60 s -> not broken, printed naming the door `stand.py release`, `stand_wait` journaled once; after `stand_wait_s` -> `stand_busy` asked; her answer "the holder is gone: release" -> holder and lock removed, the stand marked unknown; her `stand.py release` from the printed door -> the lock removed first, then L2 taken alone.»

**RF10i** part8, A29 LOCKS AND ORDER, the L2 tried rule (verdict t-9739 R2). Insert after: «then `stand lock busy: <holder>; run next again`, nothing claimed» New: «; a holder of another `host` -> the line names the door `stand.py release --name <n> --reason "<why>"`, `stand_wait` is journaled once and the wait counts toward `stand_wait_s`, then `stand_busy` (ACROSS WORK ROOTS)»

**RF10j** part8, A29 LOCKS AND ORDER, Other takes (R2). Old: «`run_tests.py` marking its own timeout; her `stand.py release`.» New: «`run_tests.py` marking its own timeout; her `stand.py release`, the one take that removes another host's L2 lock: it removes that lock first, then takes L2 alone (never tries the lock it removes).»

**RF10k** part8, A29 edges (R2). Old: «the stand lock busy -> S1-S7's tried-not-waited rule, then `stand lock busy`, nothing claimed» New: «the stand lock busy -> S1-S7's tried-not-waited rule, then `stand lock busy`, nothing claimed; another host's lock -> the BUSY road and its door (ACROSS WORK ROOTS)»

test: A29 K14, K15 (RF10h, RF10i-RF10k).

### RF11 -- one delivery launch after G6.P (V4 F2; O2; verdict F1, F3, F12, Q1)

**RF11** frame, 2a `at_stop`. Old: «approved -> `exited` with `stop_closed: answered` and the answer id (stage 3 sets `approved_plan_seq`);» New: «approved -> `exited` with `stop_closed: answered` and the answer id (stage 3 sets `approved_plan_seq`; at G6.P with an outward item, first one delivery launch of the `report` performer, C4-1, under the `publish` rows her G6.P message wrote, C4-3: X5 at its return over the new `delivery` rows, a cut -> a relaunch re-checking `unknown` rows first, C3-7, the item states told through `ask.py` by the delivering performer before its return -- a `notice`, or a `delivery_blocked` entry per `refused` item, which holds the stage `held` until answered, `retry` relaunching the delivery for those items);»

**RF11b** part3b, C4-1 `at_stop`. Old: «answer per plan V4: approved -> `exited` (stage `plan` sets `approved_plan_seq`);» New: «answer per plan V4: approved -> `exited` (stage `plan` sets `approved_plan_seq`; at G6.P, when the approved report names an outward item, first the delivery launch: one launch of the `report` performer, kind `delivery` (A1; env `FACTORY_KIND=delivery`, C4-5), its block line `deliver: approved by <qid>, items <ids>, permissions <PRM ids>`, writing each approved item at its destination under its live `publish` row (asked in the G6.P batch, C4-3; C3-7, C4-8), an item with none `not_sent`; its return runs `exit_check.py --when exit`, so X5 reads the new `delivery` rows (met rows stay met, frame 2c); an X5 debt there -> `refused` as at any exit, the relaunch naming the item, `refusal_relaunch_max` then `no_move`; a cut -> A1's ladder, the relaunch re-checking every `unknown` row before any retry (C3-7 Receipts); the item states told to the person through `ask.py` in one message, put by the delivering performer as its last act before its return (C4-3's cause row; X5 then reads the rows it told; a relaunch tells only the states changed since the last message, an item with an open `delivery_blocked` entry is not asked again): form `notice` when no item is `refused`, else one `delivery_blocked` entry per `refused` item (C4-3), the other states in its text; while such an entry is open the stage is `held` on those rows: `retry` -> one more delivery launch for those items only, `go_on_without` -> left `refused`, `stop` -> `stopped`; none open -> `exited`; no outward item (`md` or a project place only, comparison, night) -> no delivery launch);»

**RF11c** part3b, C4-1 test. Old: «`no_move` line dedupe | C4-9;» New: «`no_move` line dedupe | C4-9; G6.P approved with three outward items -> one delivery launch with its `deliver:` line, X5 at its return, a cut -> the relaunch re-checks the `unknown` row first, the states told by one `notice`, then `exited`; one item `refused` -> `held`, `retry` after her fix -> one delivery launch for that item alone, then `exited`; a relaunch after an X5 debt on one item while another's `delivery_blocked` entry is open -> one message for the first item only, the other not asked again; `md` only -> no launch | frame 2a `at_stop`;»

**RF11d** part3b, C4-8 Delivers. Old: «The delivering performer writes cases and bugs in the form taken» New: «The delivering performer (the `report` performer in the delivery launch after G6.P, C4-1 `at_stop`) writes cases and bugs in the form taken»

**RF11e** part3b, C4-8 keys. Old: «K1 three items to one outward target -> three rows:» New: «K1 three items to one outward target, written by the delivery launch after G6.P -> three rows:»

C3-7 report line: RF5b (file 1). Permission asked: RF25. Pre-send row: RF26.

test: C4-1 test row (RF11c), C4-8 K1 changed (RF11e).

### RF12 -- the manual pass records its steps (V4 F3)

**RF12** part3, C3-5 table `manual_pass_report`. Old: «per case: expectation verbatim, how it was + source or "not recorded in requirements", what the agent saw, outcome,» New: «per case: expectation verbatim, how it was + source or "not recorded in requirements", the steps as performed, in order, from a stated start (build, account, data and screen it began from), each observation tied to its step (a tool's trace or action log linked where one exists), what the agent saw, outcome,»

test: C3-5 test row "default forms hold every table item" (unchanged) covers it; siblings A20 and C2-4: RF33, RF34.

### RF13 -- a person's verdict closes a pending run (V4 F4; verdict F11)

**RF13** part3, C3-3 predicates. Old: «a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`) or it rests on its own tool evidence (C4-4 `capture`);» New: «a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`), or it rests on its own tool evidence (C4-4 `capture`), or its `from` names a trusted live answer (C4-3: tool-written, speaker `person`, not revoked) to a question whose `holds` names that `pending` row (so that run's `attempt` and build, A9), and also the `pending` row's own `from` (a revised test stales it too, frame 2a) -- her verdict on what the run showed, the evidence kept beside it; it is not `person_confirmed`, which confirms a build (A9);»

**RF13b** part5, A25 first bullet. Old: «- Before implementation, settle how execution and a human verdict link to an attempt and build using the [replay acceptance](reports/20261128-factory-manual-review.md#параллельные-прогоны-и-повтор-ручных-проверок). This applies to the late-phase replay described below.» New: «- A human verdict on an executed run links to its attempt and build by C3-3 `result_per_obligation`: a `results` row closing a `pending` counts when its `from` names a trusted live answer (C4-3) to a question whose `holds` names that `pending` row, and that row's own `from`; another attempt or build needs her word again. This applies to the late-phase replay described below.»

**RF13c** part3, C3-3 test. Old: «`pending` {no result, closed by a critic-launch revise, a performer row not counted}» New: «`pending` {no result, closed by a critic-launch revise, a performer row not counted, closed by a row naming her trusted answer to a question holding that `pending` row, that row stale when its test is revised, her answer to a question holding another row, a revoked one or a performer-written one not counted}»

test: C3-3 test row changed (RF13c).

### RF14 -- verifying a filed bug's fix (V4 F5; verdict F13)

**RF14** part2b, C2-5 Delivers. Old: «whatever the form it carries steps, expectation and source, fact, evidence and repro (G5.3).» New: «whatever the form it carries steps, expectation and source, fact, evidence and repro (G5.3). Verifying a filed bug's fix (its ticket supplied on `--route none` or a direct `tests` entry, C3-2): the ticket's text is the state before the fix; the expectation comes from the requirement source (P20); outcomes confirmed / same bug / another defect / not yet possible -- a green on a build not identified (A9), or with the original failure unestablished (no supplied evidence of it, no red on an old-build variant), is "not yet possible"; the build is asked per A9's opening when identity matters; judged at G6.C (AR-29). The page's `craft-pages.yaml` row (C2-1) has the `title` "Bug: write one; verify a filed bug's fix", so the route `none` page index (C4-1) and the `craft_ref` pointer line (A28) lead to it by purpose.»

test: none -- craft text (C2-5 `test: none`); judged at G6.C.

### RF15-RF16 -- `permits` and `closed` are typed question fields (F6, Q1)

**RF15** frame, 2a typed fields. Old: «question: `form`, `text`, `holds` (ids its answer gates; performer judgment), `answer` verbatim, `executor`.» New: «question: `form`, `text`, `holds` (ids its answer gates; performer judgment), `answer` verbatim, `executor`, `permits` (optional: the literal scope a leave question asks, C4-3; readers `ask.py`, the critic), `closed` (`shown` on a `notice` only, written by `ask.py`; reader C3-5 Open questions).»

**RF16** part3, C3-1 `questions`. Old: «per option `executor` (optional, role-written options only; a fixed option has none, D-39), `change`, `undo`.» New: «per option `executor` (optional, role-written options only; a fixed option has none, D-39), `change`, `undo`; `permits` (optional, role-written: `action`, `paths` or `target` as frame 2a's permission row; readers `ask.py`, which copies it into the `permissions` row, and the critic) and `closed` (`shown`, written by `ask.py` on a `notice` only; reader `docs_build.py` Open questions, C3-5).»

test: C4-3 K18 (`permits` copied into the row) and K19 (`closed: shown`) (RF1z, file 1) read them; W1 lists both readers.

### RF17-RF19 -- the hook's road for publications (F2; fork Q3)

**RF17** part3b, C4-5 Delivers. Old: «and publication command rows for `outward_write` (data), and the project's `publish_commands` (C3-6 key; absent -> the factory rows alone).» New: «and publication command rows for `outward_write` (data), and the project's `publish_commands` (C3-6 key; absent -> the factory rows alone); a command matching such a row or entry is refused, door "ask the person (`ask.py ask` with `permits` `action: publish`, C4-3)", except inside the delivery launch (`FACTORY_KIND=delivery`, C4-1 `at_stop`) while `record.permitted` (C3-1) returns a live `publish` row of the story: allowed, journaled through `journal.py` with that row id and the latest `seq`; so any live `publish` row of the story opens the hook for any destination inside the delivery launch: the hook judges the launch and the story, never the destination, and reads no destination from a command (no per-tracker parsing, AR-1, provision 8); the destination is judged at that launch's return by X5, which matches each new `delivery` row's `target` to a live `publish` row of that target (C3-3), and a write to a destination with no such row is an X5 debt named in the report (D-45HOU).»

**RF18** part3b, C4-5 test. Old: «a `publish_commands` entry refused like a factory publication row.» New: «a `publish_commands` entry refused like a factory publication row; inside the delivery launch with a live `publish` row -> allowed and journaled; with none, or in any other launch -> refused with its door.»

**RF19** part3b, C4-5 keys. Insert after: «K5 no harness name in `factory/tools` or `factory/hooks` (C1-2).» New: « K6 an MR create in the delivery launch under a live `publish` row for `gitlab-mr` -> allowed, the row id journaled; the same command in a `tests` launch, or after that row is revoked -> refused, door `ask.py ask` with `permits`; a live `publish` row for `jira-qa` only, an MR create in the delivery launch -> allowed and journaled, and at its return an X5 debt on the `gitlab-mr` `delivery` row, named in the report (D-45HOU).»

test: C4-5 K6 (RF19), test row (RF18).

### RF20-RF24 -- the other doors and lines that name a permission (F7)

**RF20** frame, 2e `.bin` door. Old: «the person's permission naming the file"» New: «a live `permissions` row naming the file (`ask.py ask` with `permits`, C4-3)"»

**RF20b** part3b, C4-5 edges `.bin` door. Old: «the person's permission naming the file"» New: «a live `permissions` row naming the file (`ask.py ask` with `permits`, C4-3)"»

**RF20c** part5, `.bin` door. Old: «the person's permission naming the file"» New: «a live `permissions` row naming the file (`ask.py ask` with `permits`, C4-3)"»

**RF21** part4-2, A12 Delivers. Old: «A write outside the row needs scoped human permission; the supported path applies it to that write.» New: «A write outside the row needs a live `permissions` row for it (frame 2a, asked by `ask.py ask` with `permits`, C4-3); the hook applies it to that write through `record.permitted` (C3-1).»

**RF21b** part4-2, A12 door. Old: «or obtain scoped human permission for the write"» New: «or ask the person for this write (`ask.py ask` with `permits`, C4-3)"»

**RF22** part8, A28 (c) identity. Old: «A question's identity = form + section or cause + the sorted ids of `rows`, `holds`, `doc_ids`; never its text.» New: «A question's identity = form + section or cause + the sorted ids of `rows`, `holds`, `doc_ids`, and its `permits` scope when it has one (C4-3: leave for another file or destination is another identity, never cited from an earlier answer); never its text.»

**RF23** part3b, C4-3 free agent. Old: «and the one road for passes, which no found text or performer can forge.» New: «and the one road for passes and `permissions`, which no found text or performer can forge.»

**RF24** part3b, C4-3 third question. Old: «the only writer of `passes` and of the waiver's source; stays.» New: «the only writer of `passes`, of `permissions` and of the waiver's source; stays.»

test: C4-5 test row `.bin` (unchanged text, the door read from data); A28 K3 covers identity (a `permits` change is a material scope, A28 (c)).

### RF25 -- G6.P asks the publication leave (F1)

**RF25** part3b, C4-3 `approve` at G6.P. Old: «and the branch question (A35); the verdict stays as computed» New: «and the branch question (A35), and per outward destination of the report's items one `outward_permission` entry (`permits` `action: publish`, `target` the `delivery` row's `target`, C3-7) unless a live `publish` row covers it, so her `allow` in that one message writes the row before the delivery launch (C4-1 `at_stop`); the verdict stays as computed»

test: C4-3 K20 (RF1z).

### RF26 -- a send leaves a row first (F12 (c))

**RF26** part3, C3-7 Receipts. Old: «sent with no settled answer (a hung create, a timeout) -> `unknown` with the attempt;» New: «before each send to an outward destination the item's row is written `unknown` with the attempt, then revised to the state the answer settles (a death mid-send leaves that row for the re-check); sent with no settled answer (a hung create, a timeout) -> `unknown` with the attempt;»

test: C4-1 test row (RF11c) -- the cut re-checks that row.

### RF27-RF28, RF36 -- form `notice` (ruling Q1 (a))

**RF27** part3b, C4-3 forms. Insert after: «`conductor` (state in plain words, what was tried);» New: « `notice` (no options, no class, asks nothing: a fact she should read that leaves nothing to decide, such as the delivery states after G6.P, C4-1 `at_stop`; `ask.py ask --form notice` writes the message and its question row with `closed: shown` at once, so no answer is awaited and the facts' Open questions never list it; a `notice` entry carrying an option is refused, door "ask it as `critical`"; never a carrier of a choice, a permission or a pass);»

**RF28** part3b, C4-3 OPTIONS. Old: «options a form or cause row fixes stand as written (A28's comparison rows offer `stop` alone).» New: «options a form or cause row fixes stand as written (A28's comparison rows offer `stop` alone; form `notice` has none and is never refused for it).»

**RF36** part3, C3-5 facts list. Old: «Not critiqued (late rows, frame 2c); Added after approval (late by frame 2a); Open questions;» New: «Not critiqued (late rows, frame 2c); Added after approval (late by frame 2a); Open questions (a `notice` row, `closed: shown`, is never one, C4-3);»

test: C4-3 K19 (RF1z).

### RF30-RF35 -- siblings the Lead named

**RF30** part4-2, A10 (3). Old: «`docs_place` and `evidence_place` carry `person_outside_roots`» New: «`docs_place`, `evidence_place` and `stand.lease_place` (A29) carry `person_outside_roots`»

**RF31** part3b, C4-1 Delivers route `none` brief (F13). Old: «the craft page index,» New: «the craft page index (one line per `craft-pages.yaml` row, C2-1: its `file` and `title`, the title naming the page's purpose; the `bug` row names verifying a filed bug's fix, C2-5),»

**RF32** part8, A28 TOLD AT ENTRY (the C3-2 `craft_ref` road). Old: «`bug page: factory/craft/bug.md -- read it before your first bugs row`» New: «`bug page: factory/craft/bug.md -- read it before your first bugs row or before verifying a filed bug's fix`»

**RF33** part4-2, A20 carried. Old: «the test_report item "Checked by hand (link to manual_pass_report)", written by the performer in the form taken;» New: «the test_report item "Checked by hand (link to manual_pass_report)", written by the performer in the form taken, the report holding the steps as performed from a stated start, each observation tied to its step (C3-5 `manual_pass_report`);»

**RF34** part2b, C2-4 Delivers. Old: «`manual-pass`: proof of a manual pass is recorded by the evidence tool» New: «`manual-pass`: the pass is written as the steps performed, in order, from a stated start, each observation tied to its step (C3-5 `manual_pass_report`); proof of a manual pass is recorded by the evidence tool»

**RF35** part4, A1 Delivers. Old: «per launch kind (`performer`, `critic`, `fix_round`, `conductor`, `explore` (A36))» New: «per launch kind (`performer`, `critic`, `fix_round`, `conductor`, `explore` (A36), `delivery` (stage `report` only, after G6.P, C4-1 `at_stop`; `stand: none`; env `FACTORY_KIND=delivery`, read by the `outward_write` hook, C4-5))»

test: A29 K14 (A10 source), C4-1 test row (RF11c, the kind), A28 K9 (the pointer line, text from data); none for RF33, RF34 -- craft and form text, judged at G4.C.

**RF37** part3b, C4-3 Live decisions (Q4 (a), the Lead). Insert after: «Live decisions: the session (the trusted ingress) writes the person's verbatim reply through this writer,» New: « and when she gives a waiver, a revocation or a grant of a write in free words, in a launch or between launches (the session is the ingress at any time), the session puts its one confirming question itself through `ask.py ask` before anything is written (the asker of the three free-words roads),»

test: C4-3 K21 (RF1z, file 1; verdict t-9739 R5).

## 3. Forks (questions for the Lead)

- Q1 closed by ruling (a): form `notice` (RF27, RF28, RF36, K19).
- Q2 closed by ruling (a): RF10g kept.
- Q3 (F2, the hook's road for publications; the critic left it to the Lead). (a) Data: each publication row and `publish_commands` entry gains a field naming where its command holds the destination, and `delivery-targets.yaml` rows the value it is compared with; a row with none -> refused with the `ask.py ask` door. Cost: a parser field per tracker command (project rows must carry it or stay refused), a mapping from command values to target ids, and a second road to a destination besides the `delivery` row. Errs closed before the write. (b) Drafted (RF17): inside the delivery launch only, a publication command is allowed while a live `publish` row of the story exists; X5 at the return matches each `delivery` row's `target`. Cost: a write to a destination she did not allow inside that launch is caught after it is made (residual named in section 1). Recommended: (b) -- one road (the `delivery` row is the only carrier of a destination), no per-tracker syntax (AR-1, P31).
- Q4 (F14, one asker). Free-words waivers, their revocation (C4-3) and unprompted grants of a write (RF1x) are each "confirmed by one question" with no named asker when she speaks between launches. (a) A node, owner the Lead: the session puts that question through `ask.py ask` (the trusted ingress, as it writes her answer), for all three. Cost: one clause in C4-3 Live decisions plus a K row; a session-side duty with no tool check. (b) Leave each road citing C4-3's waiver road (drafted). Cost: the gap stays shared by three roads. Recommended: (a), as a node of its own (it touches C4-3 text outside this brief).
- Q5 (F5, the other option). (a) Drafted: holder and lock name `host`; another host's holder is kept until her release. (b) `lease_place` limited to a local folder, named so in A29 and C3-6. Cost of (b): two machines on one stand get two leases again (V4 F1 reopens for that case). Recommended: (a).

- Lead rulings (after t-9730 r2): Q3 RF17 as drafted (publication commands only in the delivery launch, X5 matching targets at its return); Q4 (a), written now as RF37 by the Lead, not a separate node (No tails); Q5 (a) as drafted (holder and lock name `host`).
- Last round (the Lead, D-45HOU on L-159JGZ, after critic t-9739): R1 in RF1i, RF1k K14, RF17 with D-45HOU's words (the hook judges the launch and the story, X5 the destination); R2 in RF10, RF10d, RF10h K15 and new RF10i-RF10k (A29 L2 tried rule, Other takes, edges); R3 in RF1i and RF1k K14; R4 the delivering performer asks the states message before its return (RF11, RF11b, the producer table in file 1); R5 RF37 at any time and C4-3 K21 in RF1z; R6 the RF15-RF16 test line.

## 4. Small choices closed

1. Prefix `PRM` for `permissions` rows (no clash in C3-1).
2. `paths` holds literal paths; an entry ending in `/` covers the paths under it (her words naming a folder). No glob, so code never reads a pattern from her words.
3. `from` sits on `results` and `probes`, not on `runs` (contradiction 2).
4. The delivery launch's X5 runs through the ordinary `exit_check.py --when exit`. Met rows stay met (frame 2c), so only the new `delivery` rows can yield a debt. No new CLI flag.
5. The A37 L6 line enters the block by reference (page and anchor), never copied (brief RF4).
6. W-214 lives in A32 L4 only (`check-selection`, read by `plan` and the G3 critic). A33 needs no second mention.
7. The permission question is form `critical` with cause row `outward_permission` (owner `person`, no ways), class `outward_write` (already in `person_classes`), fixed options `allow` and `go_on_without`.
8. `permitted`'s `at` is a record `seq` (no clock read); default the latest.
9. `closed` holds one value, `shown`; `notice` names no class (as `collect`).
10. The delivery launch is marked by launch kind `delivery` and env `FACTORY_KIND=delivery`, the key A12's hook already reads (kind + stage -> row).
11. The `bug` index title reads "Bug: write one; verify a filed bug's fix"; C3-2's craft sets stay, the page reaching `tests` by A28's existing `craft_ref` pointer (one road).

## 5. Trail

- Read whole (r1): the brief; verdicts V1-V4; frame 2a-2g, section 1 axes, X5 row; part3 C3-1, C3-3, C3-5, C3-7, C3-6 `stand` row; part3b C4-1 to C4-5, C4-8; part4 A1, A2; part4-2 A9, A10, A19; part5 A25 (head to keys); part8 A29 and section 6; part10 A32, A33 head, A35, A37 L6 row; part2b C2-4 to C2-6; `factory/RULES.md` sections Refusals to Changing; `forge/owner-words.yaml` W-214, W-221; `.claude/agents/critic.md` readers lines; `forge/tools/dispatch.py` READER_ROOTS, RECORDS.
- Read (r2): the verdict `forge/specs/reviews/20261208-rewalk-fixes-review.md` whole; part3b C4-1 (lines of Delivers to edges), C4-3 whole, C4-5 whole; frame 2a field lines and stage table; part8 A28 (a)-(d) and TOLD AT ENTRY, A29 head to S7; part3 C3-2 stage table, C3-1 `questions` line, C3-5 facts list, C3-7 Receipts; part2b C2-1, C2-4 Delivers; part4-2 A10 (3), A12 lines, A20; part4 A1 Delivers.
- Uniqueness (r2, Grep `-o` with the regex-escaped text, per part; each returned one hit, the hit being its own positive control): part3b RF17, RF18, RF19 anchor, RF20b, RF23, RF24, RF25, RF27 anchor, RF28, RF31; part3 RF16, RF26, RF36 (count 1); frame RF15, RF20 and the r1 frame Olds RF1, RF1b, RF1c, RF1d, RF1e, RF1f, RF11 (re-found after the frame moved two lines); part4-2 RF21, RF21b, RF30, RF33; part2b RF34; part8 RF22, RF32; part4 RF35; part5 RF20c. r1 Olds outside the frame were not re-counted this round (the critic's parser found all 68 once at 5235e3ff).
- Overlap: RF26 and RF5c touch adjacent text in C3-7 Receipts, disjoint; RF15 and RF1b adjacent in frame 2a, disjoint; no New in a part holds another passage's Old in that part except RF1i/RF1m (ordered).
- Size: no shell; each file estimated under 40,000 bytes by its length (estimate, not verified -- the Lead runs the DoD command).
