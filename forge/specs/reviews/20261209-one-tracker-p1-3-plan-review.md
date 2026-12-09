# Plan review t-9983JGZ: draft t-9982JGZ, one work tracker phases 1-3 (reviewed at e63c738)

Draft: forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (unchanged between e63c738 and HEAD 8d32611b: `git diff --stat` printed nothing).
Brief: forge/specs/20261209-one-work-tracker-plan.md v6 (W-475HOU). Dispatch: scratchpad tq1-1/hdr4.txt.

## Verdict lines

- plan (whole): blocker -- failure_class: recon. Two field shapes in section 2 contradict the real plan.json data, so N1 builds rules that turn the real store red once N3 runs (findings 1, 2). All other defects are text fixes for the same designer round.
- N1 (fields, writers, check, merge): blocker -- findings 1, 3, 6, 7.
- N2 (queue order, moves): blocker -- finding 2 (milestone records have no group, so a milestone move renumbers tasks).
- N3 (import-board): fit_with_fixes -- findings 1, 7, 8. It inherits N1's shapes.
- N4 (coverage, guard, run): fit_with_fixes -- findings 5, 9, 10.
- N5 (board on the store): fit_with_fixes -- finding 11.
- N6 (agents' queue): fit_with_fixes -- finding 12.
- weaker-model form (file, function, behaviour, test per item): fit -- each node names its owns, functions, refusal texts, test rows with `expected from:` and a narrow DoD. The gaps are the silent points in findings 2, 3, 7, 11.
- dispatch edges: fit_with_fixes -- the 367/212/155 split, L-213HOU..L-219HOU, the 20 milestones, two cards on one source and a milestone outside the 20 are each decided correctly (E1-E4, N3). The new-field battery misses `question.when` with an unknown value, a malformed `carried`, and the real `{resolved}` and `[]` shapes (findings 1, 13).
- one writer per store: fit -- the board writes through an `owner-set` subprocess and the import is a worklist.py subcommand (I1).
- session_start under 9500 bytes: fit -- work_text clips to 200 characters (session_start.py::work_text) and the cut order puts the work-list line second. The file is 47,387 bytes, but the cap is on emitted bytes (CAP).
- board shows no less (I7): fit_with_fixes -- finding 11.
- E9 merge driver: fit -- traced below. The door is right, but it assumes main is at the branch, which is false (finding 9).
- readers table vs readers-219.txt: fit_with_fixes -- all 20+4+1+2+8 reader lines are answered. The words.py answer is factually wrong (finding 4), and the worklist.yaml row misses journal.clone_ids (spot-check).
- one road (Q12) / siblings axis 1: fit_with_fixes -- `ordered` is deleted, not doubled, and `queue` is a capability key with a default. Residuals: findings 6 and 8.
- VARIETY: fit -- no factory/ path. An unknown milestone or number sorts last and check reds it, so nothing is silently defaulted.
- tests (Q5, plan reading): fit_with_fixes -- the rows stay at doors and are replaced, not duplicated. N6's `rank 1` expectation is wrong (finding 12).
- small PRs (W-471HOU): fit_with_fixes -- N1..N6 can each land as their own PR, with the data commit as a separate one. This holds only after main catches up with the branch (finding 9).
- class completeness: walked: the state-field lists (GROUPS["state"], state_fields, cmd_repeat), the owner-field lists (agent_fields, field_problems, merge_sources, cmd_reseal, merge3), the readers of worklist.yaml (read_store, words citation walk, journal.clone_ids, refs ids), board.js's `e.area===scope` filter sites. Gaps: findings 4, 6, 11.
- probe: none -- plan gate, no code.

## Findings

1. **Section 2 shapes vs the real data (blocks N1, N3).** Three L cards carry `question: {"resolved": ...}` with no `text`: L-58, L-59, L-79. Thirteen cards carry `ownerIds: []`, e.g. L-171JGZ and L-191JGZ. Section 2 makes `text` required and a stored `owner_ids []` red. N3 migrates "verbatim", so after the N4 run `worklist.py check` is red on 16 records. That turns CI job `worklist` red and blocks every push. The N3 fixture card has a full question, so no row catches this. Fix in draft section 2 and N3 Writes 2: `text` is required unless `resolved` is present (board.js::show shows `question.resolved` today, so I7 keeps it); import drops empty lists. Add both shapes to test_import_board_world.
2. **Milestone records have no group in place_number or add (blocks N2).** queue_key puts a record with no milestones in group len(order), so all 20 milestone records share the group "без вехи" with the 184 unsorted tasks. Milestones get numbers (i+1)*GAP over 20, and tasks get (i+1)*GAP over 367, so the ranges overlap. Trace of the E14 move `owner-set <m3> --after <m1> --word W-n`: if card index 0 has no milestone, its number is 1024 = m1's number. The midpoint has no gap, so the whole group renumbers: about 200 task records get her source and a history entry for a milestone move. `add --kind milestone` likewise takes "highest in its group". Fix in N2: a `queue: false` kind forms its own group, ordered by number among its kind; refuse a neighbour of the other side. Add rows to test_owner_set_moves.
3. **`add --title-ru` required breaks callers the draft does not name.** The box fixture's `add` (test_worklist.py::box) and seven raw `box("add", ...)` calls would all refuse. The worklist.py docstring usage line goes stale. The readers row "commands and flags kept" is false for `add`. owner-set's refusal "needs --priority or --release" must widen to --milestones/--before/--after. Fix: name these in N1.
4. **The citation check loses nested texts (readers answer wrong).** words.py::judged_texts walks only top-level str and list-of-str values, and worklist_record_findings uses it. `refs[].title` and `question.*` are nested. Measured: 37 W/D citations in plan.json refs and 3 in question objects. Today they are judged as plan.json lines; in the store nothing judges them, and a question added by `add --question` after N1 is never judged. Proposed fix: N3 owns words.py::judged_texts recursion into dicts and lists, with one row in forge/tests/test_words.py. The alternative is a node with an executor before phase 4. Non-blocking for N1, needed before the data commit.
5. **N4's guard is too broad.** Between the import and N5, only `position`, `milestones` and non-L `priority` write plan.json (serve.py::change -> save). `answer` goes to owner-words and L `priority` goes to the store via owner-set, so neither is lost. Refusing them removes the board's answer path for that window. Fix: refuse only the branches that end in `save(plan)`. Non-blocking.
6. **A sibling state-field list is missed.** cmd_repeat reopens a closed record with its own list `("reason", "commit", "answer")`. A repeat on an imported done build card keeps `carried` on an open record. Fix: N1 names cmd_repeat, and record_problems reds `carried` outside done/held. Non-blocking.
7. **Required fields are unstated.** load_rows requires `color` on every kind (worklist.py::load_rows), but the `build` and `milestone` kind rows give none. Milestone records (N3 Writes 1) have no `source`, `created`, `state` or `for`. 3 of the 20 milestones have no plan source, and "doc = source" invites a bare path in REQUIRED `source`, which source_problem refuses. Fix: `source session:S`, state open, for lead, color named. Non-blocking.
8. **W-469HOU would be a literal in code.** F3(a) would pin an owner word in worklist.py. The fixture registry (test_worklist.py WORDS: W-1..W-3, D-1) cannot resolve it, so field_problems reds the import test. Fix: `import-board --word W-<n>`, resolved by owner-set's own road (resolve_refusal). Non-blocking.
9. **Stale base.** The base is not origin/main: d19be45e is an ancestor of HEAD 8d32611b, 791 commits behind. worklist.py differs from main by 348 changed lines. "After N1-N4 land on main as a code commit" (N4, E9) and small PRs both need the branch landed first (brief phase 0). Fix: N4/E9 name that dependency and the branch the run commits on; each node is its own PR, not "a code commit". Non-blocking.
10. **Unnamed window after N2.** Once N2 merges, `ordered` is gone and no record has a number or milestone, so the agents' queue is idnum order. `line`'s top becomes the oldest open record and her P1 marks no longer lead. Fix: name it as an edge, or run the import right after N4. Non-blocking.
11. **I7 sites in board.js.** "`e.area` null shows in both areas" is one sentence, but the filter sits at six places: sidebar, questions, map, items, place section, drop handler. render()'s selected-phase context (milestone note and source link, `selectedPhase`) must carry over to the one select. Fix: name them in N5. Non-blocking.
12. **The line's top rank.** queue_rank ranks held records, but visible_records excludes a held record that is not due. If one holds rank 1, the line's top shows #2, and test_line_top_is_queue_head ("the top is rank 1") fails or forces a lie. Fix: the row expects the top's own rank. Non-blocking.
13. **Battery gaps.** Section 2 has no row for `question.when` with an unknown value, a malformed `carried`, or `resolved: ""`. Non-blocking.

## Seam and class notes

N1-N3 share worklist.py sequentially, and N5/N6 own disjoint files. N5 consumes N2's queue_rank, column_of, question_of and milestone_order, so N6 must keep those signatures. board.js::install's column derivation must be deleted in N5, not kept beside column_of. TESTING.md rule 1 does not list forge/board/, but test_serve.py is the dispatch's named file and existing practice.

## Forks

- F1 (technical): agree with (a). The brief says the list of milestones lives in the same store, and (b)'s silent key drop is real. Cost: finding 2.
- F2 (technical): agree with (a). ID_RE, next_id and refs grammar assume L-<n>.
- F3 (OWNER): agree with (a), with finding 8. Whether today's backlog order counts as her word decides whether agents (and phase 1a) may ever reorder the 367 cards without her W-id. Put it to her with E14's question.
- F4 (OWNER): she reads the backlog per area. (a) makes check 1 one number, but shows her gaps 1, 4, 5. I lean to (a); it is her call.
- F5 (Lead): agree with (a). Placeholders would be content decided by code (P27 class). It changes the approved phase-1 line "coverage green", so tell her.
- F6 (technical): agree with (a), narrowed by finding 5.
- F7 (Lead): agree with (a). The brief's phase table assigns no phase, and phase 5 waits for the main-protection measurement.
- F8 (OWNER, a gesture): agree with (a). One gesture writes one of her fields.

## Spot-checks

- 367 tasks / 212 L / 155 non-L / 20 milestones, no duplicate id, every task milestone among the 20, every feature in the epics: python over plan.json. Same-shape control: L-213HOU..L-219HOU absent from plan.json, all 212 L ids present in the store (219 records).
- Premise reproduced: `ordered(` has 4 hits, all in worklist.py, one a comment that the N2 DoD grep forces to change. mechanisms.json `ordered|priority first|plan.json|board` gives 0 hits; control `worklist` gives 5.
- No card carries `priority`; all priorities are None. Notes reach at most 548 characters and milestone notes at most 841, all under NOTE_MAX. Line-reference tokens in plan.json titles and notes: 0 via refs.line_ref_tokens (the draft said unknown).
- E9 traced: merge_record on an unruled key needs base == ours == theirs, and [MISSING, MISSING, value] is "no merge rule". words.DRIVER runs worklist.py from the work-tree top, so the refusal is loud.
- W-469HOU and W-474HOU are kind word, scope forge (owner-words.yaml), and W-474HOU holds the filter quote.
- journal.clone_ids scans worklist.yaml text for t-ids: plan.json max t-9777 < store max t-9982, so there is no effect. The draft omits this reader.

## Trail

Read: CLAUDE.md, .claude/agents/critic.md, the draft (whole), the brief (whole), hdr4.txt, readers-219.txt, the digest t-9980JGZ. worklist.py (36-1043), serve.py (whole), check_coverage.py, answers.py, board.js (install, show, grep of sites), session_start.py (work_text, takes, CAP), words.py (cite_findings, rule_files, worklist_findings, judged_texts, DRIVER), journal.py (clone_ids), worklist-rows.yaml, TESTING.md, test_worklist.py (box, the order, merge and rules tests), test names of test_serve.py and test_start_tools.py, test_hooks.py work_list rows, foreign_write.py pane_road.
Commands: python field and shape counts over plan.json, worklist.yaml and owner-words.yaml (outputs quoted above); `git merge-base --is-ancestor origin/main HEAD` -> rc 0; `git rev-list --count origin/main..HEAD` -> 791; `git diff --stat origin/main HEAD -- <owned files>` -> 8 files, +1159/-267; greps as listed.
