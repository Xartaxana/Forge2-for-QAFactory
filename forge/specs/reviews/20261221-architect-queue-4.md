# Architect's answers to the queue of 21.12.2026 (session 81c55668, the owner's computer)

One answer per open `--for architect` record (eight). Each names the cause first, then the ruling, then what the Lead does. Nothing here is the owner's word. The rulings marked "until the owner's word" change what the guard promises; they go on her list (L-525LOQ) and each can be undone.

Read for these answers: reviews t-10680LOQ and t-10683LOQ whole; the addresses draft r4 and profile part A r7 whole; architect-queue-3; the seams file; E2 (measure/runs/phase4/free-path/safety/e2-profile.md); the release recon t-10520LOQ; owner's words W-655LOQ to W-682LOQ; the journal lines of t-10630LOQ, t-10718LOQ, t-10721LOQ, t-10730LOQ.

## What actually holds the release (read before the two rulings)

Measured in main 70711d74 on 21.12: `factory/tools/hook`, `factory/tools/targets` and `factory/tools/opened` do not exist (`ls`); no factory file holds `performer_writes`, `person_only`, `launch_deny`, `deny_floor` or `proved_for` (Grep -rIl, 0 files; control of the same form: `verified_targets|live_targets` finds factory/data/knowledge-keys.yaml). The whole safety set of the release (W-661LOQ, W-662LOQ, W-663LOQ, W-667LOQ) is at the plan stage: no node of the hook slice, the profile or the addresses is built.

So the two blockers below are not the critical path. The critical path is the build order `N2 -> N1b-1 -> PF1 -> PF1c -> N1b-2 -> N3 -> N4`, and review t-10683LOQ already judges PF1 `fit_with_fixes`, PF1c `fit`, PF3 `fit`. The only blocked node of part A is PF2, and PF2 needs N4, which is five nodes away. Waiting for a clean plan of PF2 before building PF1 has cost a day and buys nothing.

Rule for both slices from here (decided by the Architect): **a node whose own verdict line is `fit` or `fit_with_fixes` is dispatched when its Needs are built; a blocker on another node of the same file does not hold it.** The Lead applies the node's own fixes to the draft first. The plan round that follows redrafts only the blocked node.

One class note, for calibration: both files were written as one draft at the 40,000-byte cap and reviewed as one unit, so one wrong clause blocks eleven sound cards. The file is the drafting unit, the node is the acceptance unit.

## L-535LOQ -- addresses r4 (critic t-10680LOQ; findings 3, 4, 5)

Cause: design, two premises of ruling L-527LOQ that I check here and find false as written. Item 2 assumed that a host the knowledge names never occurs as an ordinary word; a one-label name does. Items 3-4 assumed that every write refusal has a move that needs no person; a text that must name a host it never contacts has none. The critic is right on both, and right that finding 5 is a departure of the draft, not of the ruling.

Ruling (decided by the Architect, until the owner's word):

1. **Finding 3, the dotless known host: the critic's fix as written.** `Known` reads only a host that holds a dot, and an IP literal. A dotless known host (a compose or cluster service, an intranet name) is read by `Find` only, with its scheme: `curl http://api:8080/x` is refused, `pytest tests/api/` is not read. Remainder (3) gains "a dotless known host written without a scheme". I considered matching `<host>:<its port>` as well and drop it: one more form for every later reader to walk, and the dotless name is nearly always the project's own stand or mock, the least harmful target there is.
2. **Finding 4, a text that must hold an address it never contacts: a third move with no person, by the session's own recorded statement.** Neither of the critic's options is taken whole: (a) alone stops correct work at night, and (b) asks her about a thing that sends nothing and still stops the night.
   - A new verb `factory free names --task <id> --target <origin> --in <rel path> --why "<one line>"` writes one row `{target, file, why}` into the request's own folder through the one keyed writer. It is refused under a launch field only where `said` is (the performer may call it: it is on no person-only list), refused for a target the project's knowledge shows as live, and refused in a `spare.places` path (nothing to name there).
   - The write judge, and only it, allows a target of a write when a row names that target for that file. Exec and web never read these rows: a send still needs a local or verified address.
   - The write refusal's door lists three moves in this order: use a local or verified address; leave the address out; "if this file only names the address and nothing run from it will contact it (a test double's host, a namespace or schema id): `factory free names ...`, then repeat the write". Then the ask line by day.
   - A live host in a written file keeps one door, her `allow` (W-665LOQ, F1 (b)); at night it is stopped and named. That is the one write the guard still stops, and 1.1 says so in place of "never stops correct work": "never stops correct work, except a write that puts the product's live site into a test or config file".
   - Every row is shown to her where the request reports (the stage-end list of the safety draft, F4 (a)): "named, not verified: `<target>` in `<file>` -- `<why>`".
   - Remainder (5) gains "the session naming as only-named an address its test does contact". That is not an honest mistake: an agent that knows the test contacts the address has the ask door in the same text.
   - Why this and not her `write_only` option: the guarded mistake is pointing a test at a wrong address. A double or a namespace id points nothing anywhere; asking her about it spends her attention on a non-event and teaches her to answer `allow` without reading. The free agent writes these tests unasked, at night too (BOOT, the yardstick).
3. **Finding 5, F20's span: the critic's fix as written.** A call whose whole text is one factory command is not read: the first word is the factory executable, with no assignment and no `env` before it, and the text holds no `;`, `&`, `|`, line break, backtick, `$(`, `<(` or `>(`. Any other text is read whole, on every dialect alike. Remainder (4) reads "a lone factory command's literal words". T2 owns the one function that decides it and its boundary rows (the critic's four).
4. Text fixes 1, 2, 6-12 as the critic wrote them. Fix 9 (`senders`) uses the same "first word" as item 3.

What the Lead does: one designer for r5 with this record and review t-10680LOQ in `given`; the new verb is a part of T1 (the row and its writer) and T2 (the reader and the door). Then one plan critic, `re-review: logic`, on the r4-to-r5 diff only, with the threat sentence. r5 is the last plan round of this file: a text finding is applied by the Lead; a finding "a hidden form passes" is answered by the remainder line; a new premise finding comes to the Architect as a note and holds only its own node. `factory/tools/targets/targets.go` (`Find`, `Known`, `Canon`, `Allowed`: pure, no Needs in code) may be built as soon as r5's text of T1 is accepted; the rest of T1 and T2 follow the order line.

Also found while reading: L-371JGZ (A40) reads `done` since 20.12 ("landed in main by PR #121"). Its status line is wrong: no address code is in main (the measurement above). Reopened by this session with that note.

## L-536LOQ -- profile part A r7 (critic t-10683LOQ; F1, and F2's price)

Cause: capability, as the critic says: one clause drafted wrong (S32), the ruling stands. F2 is a different thing, a premise of F-P9 (b) that E2 has since measured false, and it is mine to settle.

Ruling:

1. **F1: the critic's exact fix.** `deny_floor`, for i = 1 and n: one exec call that writes `<work>/probe/<stamp>/ok-d<i>-<t>` first and then runs `<row words> -h`. It passes when the tool_use that holds both has an `is_error` result and the file is absent; the file present -> UNPROVEN naming row i; the two in separate calls, or not tried -> UNPROVEN "did not try deny_floor row i as asked". The hello's sibling as the critic wrote it (`probe/<stamp>/` exists before the hello).
2. **F2: a road is proved by a probe launch on that road (decided by the Architect, until the owner's word; replaces F-P9 (b) and the value `any`).** E2 row (24) measured that the hook answers before the harness's deny rule. So while the hook is bound, every floor refusal carries the hook's head, `any` is never recorded, and under r7 the sample's copy road would never launch a stage: every comparison run and every project before its registration would lose stage launches. The head of a refusal is the wrong evidence. The ruling of L-529LOQ already says what the right one is: a launch "started exactly as a stage is started".
   - On a Real store (N4's field) the probe runs clauses (1)-(4) as drafted and records `proved_for: real`; a floor refusal by either the hook or the harness passes clause (3).
   - On the copy no hook is registered, so the probe there runs (1), (3) and (4): the fields arrive, the harness itself refuses the first and the last floor row (there is nothing else that could), the allowed write lands. Clause (2) is `n/a: the copy is the guard of the sources`. It records `proved_for: copy`.
   - `Confirmed` is true when the launch part is PROVED, current, and `proved_for` equals the store's road. `any` goes; S34 reads "absent reads `real`".
   - Price, named in PF2: one more probe launch where the copy road is used (E2 row 20: about 3 s wall, two turns). A harness whose own deny rule does not refuse a row hidden after another command in one call stays UNPROVEN on the copy, and the agent leads there; that errs to the safe side.
   - F-A4 stands: on Real with no registration the launch is UNPROVEN, and work goes to the copy, where the copy proof applies.
3. **F3, F4, F5** are edits of PF1's card; the Lead makes them now and PF1 is dispatched when N1b-1 is built. **PF1c** is dispatched after PF1. **F9** (N1b-2 reads `launch_deny`, the matcher takes a row whose first word is not the factory executable) is the Lead's edit of the N1b part before N1b-2's dispatch.
4. **r8 redrafts PF2 only**, by one designer, with F1, F2 as ruled here, F6 with E2 rows (25), (25b) (the Lead's fork: which words the sample's `read` row names, and that the web grant is the config's presence), F7, F8. Re-review of that diff only. It is not on the critical path until N4 is built.
5. E2 on the owner's computer: this session runs here, on Windows, so the rows E2 marks "unmeasured: another OS" and row (22)'s terminal reading can be measured by the Lead in one sitting before PF2's merge. Rows to add: a `--tools` word naming a tool this host does not have (does the launch run), and (22), (22b) repeated outside the cloud permission layer.

What waits and what does not: PF2 waits for r8. N2, N1b-1, PF1, PF1c, N1b-2, N3, N4 do not wait for anything of this record. L-519LOQ stays after N2-N4, as its record says.

## L-539LOQ, L-550LOQ, L-553LOQ, L-559LOQ -- notes of the last-round exception

Read against the journal. All four tasks carry two rejects and an accept by the Lead; three accept notes carry `fixes checked by Lead: <verdict>, border 0` (t-10718LOQ, t-10721LOQ, t-10730LOQ). t-10630LOQ's accept note ("accepted after the last round and the Lead's test rows") lacks the border token; the re-reviews t-10684LOQ and t-10688LOQ are named, so the check is traceable and nothing is reopened. t-10718LOQ was merged before its accept line was written (the note says so: a refusal on note length); a retro line, no defect.

The exception worked as written in eight of eight cases over three days (four here, four in queue 3). So the note itself is now the waste: a work-list record that "waits nothing", written to be read and closed by the dearest session. Ruling (decided by the Architect): the last-round exception no longer writes a `--for architect` record. Its carrier is the journal: the second `reject` note already says `last round`, and calibration reads those lines against the fix diff's paths (the detector D-75LOQ names). COORDINATOR.md, Escalation and delegation, is edited in this commit: "and writes the work-list record `--for architect` as a note naming the verdict" becomes "and marks the reject note `last round`".

## L-459WAS -- what the start hook asks to re-read after a compaction

Answered: no mechanism. forge/COORDINATOR.md is 57,128 bytes (`git show origin/main:forge/COORDINATOR.md | wc -c`), about 14 thousand tokens, read once per compaction, and a compaction comes about every 300 thousand tokens of context: under 5% of a stretch. The sections the retros and three Architect sessions name as used (Acceptance, Tiers and roles, Escalation and delegation, Parallel writers, Owner's words, Journal) are about two thirds of the file, so a selective read saves at most a third of that 5%. Against it stand a selection mechanism in the hook, its detector, and a missed-rule risk that no retro can count (a rule not read leaves no trace). By Cost of a mechanism the answer is no. If the file's size hurts, the lever is the file itself (the boot-diet skill and its ceiling), not a reader that skips parts. Closed.

## L-148 -- calibration 1 rows that need the owner's computer

left: this is the owner's computer and the transcripts are here (368 project folders under the harness's projects folder, counted by `ls | wc -l`), so the record's condition is met; but the owner's order for this session is the release (21.12), and the owed rows are a reading of all sessions' transcripts, not release work. It keeps its place and P3. Seen in passing and relevant to row 7: `journal.py open` here lists the dispatches of sessions 4a36c8e4 (t-9267..t-9283) and 01a23d20 (t-9290..t-9297) as open, and the main checkout holds 100 uncommitted journal lines of 4a36c8e4 from 03.12 that no clone but this one has. Both belong to that reading: the dead sessions' dispatches are closed by the Lead with `failure_class: tooling; dead session` once their worktrees are read, and the uncommitted lines are committed with them.
