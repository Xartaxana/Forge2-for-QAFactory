# Draft t-9982JGZ: one work tracker, phases 1-3 (store fields and migration, board on the store, agents' queue)

Brief: forge/specs/20261209-one-work-tracker-plan.md (v6, W-475HOU); digest forge/specs/reviews/20261209-t-9980JGZ-work-carriers.md; owner words W-467JGZ..W-474HOU as quoted in the brief; reviews forge/specs/reviews/20261209-one-tracker-p1-3-plan-review.md (t-9983JGZ), ...-plan-rereview.md (t-9985JGZ); rulings W-476JGZ..W-478JGZ.
designer: this file once accepted (resubmission t-9986JGZ). manifest-skip: none.
Base: main at 26a5e76 or later (Lead: PR 73 merged). Each node is its own PR; the import's data commit is a separate PR (N4).

## Revision r2 (t-9986JGZ, re-review t-9985JGZ; full rewrite: five cards, K-g; wording trimmed)

- A -> renumbered records keep their road (owner_source: the mover's; agent_source: as was) -> N2, test_owner_set_moves
- B -> add's number and the duplicate-number info move to N2 -> N1, N2
- C -> doc relative to forge/ (sources starting `forge/`: 0 of 386) -> s2, N4
- D -> m1 1024, m2 1025, m3 2048 -> N2
- E -> the walk's wider reach named -> K-g, N3
- F -> `<f>_by` over OWNER_FIELDS -> N6, s5
- G -> F3 one line; duplicate number within a group -> s6, s2
- F4 -> RULED (a) W-478JGZ: global rank -> N5, s6
- F8 -> RULED (b) W-477JGZ: a cross-group drop is one owner-set with --milestones and --before/--after; refusal deleted -> N2, N5, s6, s7

## Revision r1 (t-9984JGZ): full rewrite for review t-9983JGZ findings 1-13; its lines at e844911.

## 0. Contradictions in the brief and dispatch

- C1. Dispatch `epic`: the board keys the FEATURE (the epic derives via `epics[].features[]`). Field `feature`.
- C2. Dispatch `milestone`: cards carry lists, placed by the earliest (plan). Field `milestones`.
- C3. Phase 1 promises "coverage green", but 13 of 20 missing keys (C4-1, C4-3, C4-6, C4-7, A1, A3, A12, C3-1, C3-2, C3-3, C3-5, C3-8, A36) are spec cards absent from the board: phase 1a. F5.
- C4. In one store "every record has a card" is a tautology; a line of open records without a feature replaces it (N4).
- C5. The marks "in work in a branch", "not sent", "waits for merge" have no phase. F7.
- C6. Plan: 214 records; dispatch: 219 (L-213HOU..L-219HOU). 219 used.
- C7. Plan: 7 questions; 10 task lines hold one (L-141, L-46, L-57, L-58, L-59, L-79, L-99, L-109, L-110, L-111), L-58, L-59, L-79 `resolved` only (Lead). All migrate verbatim.

## 1. Section 1: variety, invariants, checks

variety: none -- a forge tool; no factory/ path and no customer project reads the work list or the board (plan, What is touched). project differs / free agent: not asked (not a factory node). factory/ invariants touched: none.

Invariants (each node's DoD re-checks those it touches):
- I1 one writer: forge/worklist.yaml is written only by worklist.py (the board by subprocess); the migration is its subcommand.
- I2 one reader, one order: board, `list`, `line`, `view`, check_coverage, session start read through read_store and order by queue_key; `ordered` DELETED in N2 (siblings axis 1).
- I3 her word over code: priority, release, milestones, number carry `owner_source` (W-<n> or `pane <ts>`) or `agent_source`; an agent never writes a field she set.
- I4 schema `worklist/1` and `seal_of(records)` stay: new fields are optional (test_start_tools.py keeps `worklist/2` as unknown).
- I5 every record field has a MERGE_RULES row (test_merge_rules_cover_fields), else every merge refuses.
- I6 session_start.py not edited: work_text clips `line` to 200 characters; the cut order keeps 9500 bytes.
- I7 the board shows no less (success check 4): each item of "What the board shows today" stays on its card.
- I8 an answered question stays answered: its key `version(json.dumps([id, text, context]))` (serve.py::snapshot) is unchanged; id, text, context migrate byte-identical.
- I9 a record's texts are judged wherever they nest: judged_texts is the one walk (N3).

Checks added or altered (owner; class):
- K-a record_problems shapes (number, stage, question, refs, owner_ids, key, carried): data; shape.
- K-b milestones live, feature in rows epics, question.related a record, key unique and no record id: data; xref.
- K-c `add` requires --title-ru: data; presence ("the one who opens the task writes them").
- K-d agents refused on her milestones/number: intent (the person); xref.
- K-e check_coverage.py: spec keys once, sources exist, open decisions linked: data; xref; by hand.
- K-f import-board refusals (N3): data; shape, xref.
- K-g words.py judges nested str (refs[].title, question.*, also owner_source, agent_source, repeats[].source, probe.action): data; xref (CI `words`, `refs`).

Direction of error (owner-set grows from a priority mark to the queue order; check is CI job `worklist`: new reds gate pushes): check errs RED on a malformed new field (door: `set`, or a hand fix plus `reseal --reason`), GREEN on two info lines (no title_ru, duplicate number); owner-set errs REFUSED, never guessing a place; K-g errs RED (N3's DoD compares the real repo before and after).
- Adversarial inputs: section 2's out-of-range column, `--milestones` `,` only and 21 keys, place_number's refusals and gap 0, change()'s POST checks: node table rows.

## 2. The record after phase 1 (all fields optional; schema worklist/1)

| field | legal | written by | absent | empty | duplicate | out of range |
|---|---|---|---|---|---|---|
| title_ru | text_check, at most 500 | add (required), set, import | board shows `text`; info `open records without title_ru: <n>` | refused | allowed | 501, newline, control char, line ref: refused / red |
| note_ru | text_check, NOTE_MAX 1500 | add, set, import | no "Что нужно сделать" section | refused | n/a | 1501: refused / red |
| feature | id in rows `epics[].features[]` | add, set, import | pseudo-epic "Без эпика", both areas | refused | n/a | unknown: refused / red |
| milestones | milestone keys | add/set (agent), owner-set, import | "без вехи", after every milestone | `none` drops it; stored `[]` red | deduped; stored duplicate red | unknown or dropped key: refused / red; on a milestone record: red |
| number | int 1 .. 2**31-1 | add (group end), --before/--after, import | after its group's numbered, by idnum | n/a | idnum tie; info within a group | 0, negative, float, bool, str, 2**31: red |
| stage | idea, specified, in_work | add, set, import | column from the state | refused | n/a | other: refused / red |
| key | no whitespace, comma or control char, at most 60 | add --key, import | native L records have none | refused | refused / red (unique, never a record id) | 61: refused |
| doc | path relative to forge/, at most 200 | import | the feature's source links (as today) | refused | n/a | shape only; existence: check_coverage |
| refs | list of {id, source, title} str, at most 60 | import | none shown | stored `[]` red (import drops it) | allowed | non-str member, 61: red |
| owner_ids | list of W-/D- ids (journal.id_form) | import | none shown | stored `[]` red (import drops it; 13 cards) | red | malformed: red (liveness: words.py) |
| question | {text (text_check; required unless `resolved`), context (NOTE_MAX), when (now/later/decision, default now), related (record id), options (at most 10 of {id req unique, label req, pro, con, recommendation, commentPrompt: str; defer: bool}), resolved (text_check)} | add --kind question / set --question - (stdin), set --resolve, import | an owner's kind-question record reads as {text: text} (question_of) | `{}` refused | option id: refused | unknown key, nested, 11 options, 501-char text, broken JSON, non-UTF-8, `when` unknown, `resolved` "": refused / red; `{resolved}` alone legal (L-58, L-59, L-79) |
| carried | `forge/board/plan.json@<sha 7-40>` | import only | -- | red | -- | other form, or a state not done/held: red; stands for done's commit and held's probe/redecide; one of STATE_FIELDS |

Rows file (no order meaning): kinds `build` ("Карточка строительства", "#8a8f98") and `milestone` ("Веха", "#c9a227", `"queue": false`); topics `build` ("Карточки строительства"), `milestones` ("Вехи"); `epics` = plan.json's 17 verbatim. `queue`, `epics` optional (true, []): test_carry.py's rows have neither (AR-1).

Milestones are records (F1): kind milestone, topic milestones, `key` = today's id (precode, compare, release, phase-0 .. phase-15, phase-7а), text `milestone <key>`, title_ru, note_ru, doc when the plan names a source, number = the timeline; REQUIRED: source `session:S`, created, state open, for lead. `milestone_order(records)` = keys of non-closed milestone records by (number, idnum).
Number groups: a `queue: false` kind numbers among its kind; any other record among its earliest live milestone's, or "без вехи". No writer compares numbers across groups.

## 3. Nodes

Order: N1 -> N2 -> N3 -> N4 (phase 1, sequential: shared worklist.py), each a PR; then N5 (phase 2) and N6 (phase 3) in parallel (disjoint owns). N5 consumes N2's queue_rank, column_of, question_of, milestone_order; N6 keeps their signatures. Every node: one narrow pytest run after the last edit.

### N1 (phase 1): record fields, writers, check, merge

owns: forge/tools/worklist.py, forge/worklist-rows.yaml, forge/tests/test_worklist.py
- worklist-rows.yaml: section 2's rows. load_rows: `epics` optional; an epic needs str id, area, label, title, goal and `features` of {id, title} str; feature ids unique; kind `queue` optional bool; refusals name the key.
- Constants: `OWNER_FIELDS = ("priority", "release", "milestones", "number")`, `STATE_FIELDS = ("probe", "redecide", "commit", "answer", "reason", "by", "since", "carried")`, `STAGES`, `NOTE_MAX = 1500`, `KEY_RE`, `NUMBER_MAX`, `GAP = 1024`.
- One state-field list: GROUPS["state"] = ("state",) + STATE_FIELDS; state_fields and cmd_repeat (on reopen; its note keeps what it popped) pop STATE_FIELDS. No other copy.
- `text_check(text, what, limit=TEXT_MAX)`; `question_problems(q, ids)` (pure, section 2): add/set refuse on it, record_problems reds on it.
- add: --title-ru (required: "title_ru is required: the plain Russian title the board shows"), --note-ru, --feature, --milestones K[,K], --stage, --key, --question - (stdin JSON, --kind question only); milestones agent_source; no number (N2 adds it).
- set: the same but --key, plus `--milestones none` and --resolve TEXT (refused with no question); `nothing to set` counts them.
- owner-set: --milestones K[,K]|none, same two roads; refusal "owner-set needs one of --priority, --release, --milestones" (N2 adds --before, --after); foreign_write.py's gate covers it.
- agent_fields, field_problems: loop over OWNER_FIELDS. record_problems: section 2's rows; the title_ru info line (N2 adds the number one).
- Merge: MERGE_RULES scalar rows for title_ru, note_ru, feature, stage, key, doc, refs, owner_ids, question; GROUPS gains `milestones`, `number` (value, owner_source.X, agent_source.X); merge_sources, merge3's both-sources check, cmd_reseal read OWNER_FIELDS.
- Callers of add: docstring usage lines name the new flags; the `box` cli injects `--title-ru` like `--session` (`cli.notitle` for the refusal row); rec_add passes it.
test (strongest first):
- test_merge_rules_cover_fields, extended: a record through add with every new flag, set --question/--resolve, owner-set --milestones holds only MERGE_RULES keys (I5).
- test_new_field_battery (one table: each section 2 cell for the new fields; at and beyond 500, 1500, 60, 10 options; `when` unknown, `resolved` "", `{resolved}` legal, carried malformed or on an open record, a repeat of a done record drops carried): exit code and text. expected from: section 2.
- test_owner_set_roads, extended: `--milestones phase-1 --by pane` writes owner_source `pane <ts>`; an agent `set --milestones` then refused "set by the owner"; no field -> the widened refusal.
- test_merge3_both_sides_and_rules, extended: milestones changed on both sides to one value -> the owner's side wins; to two -> "changed on both sides".
DoD: `python -B -m pytest forge/tests/test_worklist.py -q`; `python -B forge/tools/worklist.py check` green on the real store.

### N2 (phase 1): one queue order replaces `ordered`; board-facing pure readers

owns: forge/tools/worklist.py, forge/tests/test_worklist.py
- `milestone_order`; `queue_key(rec, order)` = (index of the earliest live milestone, else len(order); number if legal else +inf; idnum; id); `queue_rank(records, rows)` = {id: 1-based rank} over non-closed `queue`-kind records. Priority, repeats, dates, activity are NOT in it (W-469HOU, W-470HOU).
- `group_of(rec, order, rows)`: ("kind", K) for a `queue: false` kind, else the earliest live milestone or None; place_number uses it; add writes number = top of the group + GAP, agent_source session; record_problems gains info `duplicate number in <group>: <ids>`.
- DELETE `ordered`; build_view, cmd_list sort by queue_key (release "passed first" stays; topic_candidates keeps newest activity). visible_records, view_counts, cmd_list skip `queue: false` kinds.
- `column_of(rec)`: the one Python copy of board.js::install's column (done/dropped/held -> state; in_work, stage not idea -> in_work; stage -> stage; raw `specified` -> specified; else idea), plan.json's raw states too.
- `question_of(rec)`: rec["question"], or {"text": text} for an open owner's kind-question record, else None.
- owner-set and set gain `--before ID | --after ID` (one), alone or with --milestones: then the group is the new milestones', both fields in one save, one source (W-477JGZ). `place_number(group, moved, neighbour, side)` (pure) -> (number, {id: number}): the midpoint in the group; no integer gap -> the group renumbered by GAP, history `number renumber by <src>`; a renumbered record keeps its road: owner_source.number takes the mover's source (only her move reaches one), agent_source stays (base_problems reads owner_source only; W-476JGZ). Refused: unknown, self, closed ("a closed record has no place in the queue"), other group ("L-x is in milestone A, L-y in B: pass --milestones B too"), other kind ("L-x is a milestone, L-y is not: a milestone moves among milestones"); an agent move on her number or renumbering one (door: owner-set).
test:
- test_queue_milestone_then_number (replaces test_order_her_priority_over_repeats_and_dates): W-469HOU's example: three P1 records, 1 and 2 in precode, 3 in phase-1 -> 1, 2, 3; 2 below 1 -> 2, 1, 3; P3 on 2 and nine repeats on 3 move nothing (W-470HOU); no milestones -> last; a milestone record never appears. expected from: W-469HOU, W-470HOU.
- test_owner_set_moves (through `box`): midpoint, gap 0, before first, after last, the five refusals, an agent move on her number; her gap-0 move among agent-sourced records: `pane <ts>` on the mover only, the rest keep agent_source, `check --base` green, an agent `set --after` on one allowed; `owner-set x --milestones B --after y --by pane` (y in B): one save, both hers; `--milestones none --before z --by pane`: x in "без вехи"; milestones m1 1024, m2 1025, m3 2048, a task at 1024 (put): `owner-set m3 --after m1 --by pane` renumbers milestones only; `add --kind milestone` takes the top milestone number + GAP. expected from: section 2, W-476JGZ, W-477JGZ.
- column_of: N3's parity rows (each raw state x stage idea/specified/absent; store done/held/dropped/in_work), expected from board.js::install as read 09.12.
DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "queue or owner_set or merge"`; Grep `def ordered|ordered\(` over forge/ *.py: zero hits, control `def queue_key` one.

### N3 (phase 1): `worklist.py import-board`, one shot; nested texts judged

owns: forge/tools/worklist.py, forge/tests/test_worklist.py, forge/tools/words.py, forge/tests/test_words.py
`worklist.py --session S import-board [--plan forge/board/plan.json] [--dry-run]` (under the lock, one save):
- Refuses, naming ALL causes, writing nothing: plan.json unreadable, not JSON, `tasks`/`milestones` not lists or empty ("nothing to import"); plan.json dirty in git ("commit plan.json first": `carried` names the bytes read); a duplicate id; an L-grammar id with no record; a task milestone not in the plan; a feature not in rows epics; text_check on a title or note (per card); already imported (a `key` or a milestone record: "import-board runs once").
- Writes: (1) 20 milestone records in plan order (section 2), number (i+1)*GAP in their group, agent_source S, doc only with a plan source (3 of 20 lack one). (2) Task i: number (i+1)*GAP. An L id updates its record (title_ru, note_ru, feature, milestones, number, stage, doc, refs, owner_ids, question verbatim; state, priority, text stay). Another id creates `journal.next_id("L", ids, S)`, kind and topic build, key = old id, text = the title, source `session:S`, for lead, the same fields, state by the map. Empty lists (ownerIds, refs, milestones) are dropped. (3) L-213HOU..L-219HOU: numbered after the last card by idnum.
- Tasks' milestones and number: agent_source S (W-476JGZ): one road, change_field's owner flag; one history entry per field, note `imported from forge/board/plan.json@<sha>`.
- State map (stage keeps the column): done -> done + carried; held -> held + carried; dropped -> dropped + reason `carried from forge/board/plan.json@<sha>`; in_work -> open + stage in_work (idea if the plan stage is idea); planned, specified, absent -> open + the plan stage, else specified for raw specified, else idea. No card carries a priority.
- --dry-run writes nothing; per card `<old id> -> <id> column <before>/<after> rank <r> milestones <keys>`, then `cards 367: updated <n>, created <n>; records without card <n>; milestones <n>; column parity <k>/367`.
- words.py::judged_texts: yields (top-level field, text) for every str reached through dict and list values, skipping top-level `history` (worklist_record_findings judges it for existence); owner_source, agent_source, repeats[].source, probe.action too, intended (critic t-9985JGZ: 0 reds after the import). Callers not edited.
test:
- test_import_board_world (fixture: an L card with a question; an L card with `question: {"resolved": "r"}` and `ownerIds: []`; non-L cards per raw state x stage; two milestones on a card; a milestone with no source; a record with no card): records, keys, numbers, states, stages per the map; no stored empty list; column_of and question key equal before and after (I8); agent_source S on tasks' milestones and number, an agent `set --milestones` on one then allowed; `check` green. expected from: this node, snapshot's key.
- test_import_board_refusals (one table): each cause, two at once both named; store bytes unchanged (hash).
- test_import_board_once_and_dry_run: a second run refused; --dry-run leaves bytes equal, prints the parity line.
- test_words.py: a store record citing a missing W-id in `refs[0].title` and in `question.context` -> two reds; in a history note -> existence road only. expected from: I9.
DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k import_board`; `python -B -m pytest forge/tests/test_words.py -q -k judged`; `python -B forge/tools/words.py check` and `python -B forge/tools/refs.py check` on the real repo: no red absent before the edit (else stop and report).

### N4 (phase 1): coverage on the store, the plan.json write guard, the run

owns: forge/board/check_coverage.py, forge/board/serve.py (the guard only), forge/tests/test_serve.py
- check_coverage.py::verify(root): no `from serve import`; reads by worklist.read_store/load_rows. lookup = ids + keys + ref ids of queue records; expected = spec ids, В-rows, `Фаза n` (regexes unchanged); each expected key found (id, key or ref id); duplicates counted among ids and keys only, a ref is coverage (t-10002JGZ f4); features in rows epics, milestones and `phase-<n>` among milestone keys, docs and ref sources files relative to forge/, open decisions linked via owner_ids; a line of open records without feature (C4).
- serve.py::change: right before `save(plan)`, with a milestone record in the store, raise "Доска переезжает в список работ: эта правка откроется с новой доской" (F6 narrowed). Only position, milestones and non-L priority reach it; `answer` and L `priority` keep working. N5 removes it.
- The run (E15), in the session merging N4: the Lead, on `w/<task>` cut from main, runs `import-board --dry-run` (parity 367/367), the real run, `worklist.py check` green, check_coverage; the data lands as its own PR. Open branches: E9.
test:
- test_coverage_on_store (tmp root: one epic, a build record keyed `A1`, an L record, a spec with `### A1 ` and `### C4-1 `, an archive plan with a phase row): red names C4-1 only; a second A1 -> "duplicated"; C4-1 as a ref -> green. expected from: check_coverage's regexes.
- test_change_refused_after_import (one table): with a milestone record, position, milestones, non-L priority raise it, plan.json bytes unchanged; answer, L priority pass. expected from: change()'s branches.
DoD: `python -B -m pytest forge/tests/test_serve.py -q`; after the run: check_coverage: no missing or duplicated key (f4 voids F5's 13; the older open-decision red is 1a's), `worklist.py check` green.

### N5 (phase 2): the board reads and writes the store only

owns: forge/board/serve.py, forge/board/board.js, forge/board/index.html, README.md, forge/tests/test_serve.py
- serve.py::snapshot(): `import worklist`; load_rows, read_store. Payload keys kept: epics = rows epics + pseudo-epic {id unsorted, area null, "Без эпика", feature unsorted}; milestones = [{id: key, title: title_ru, note: note_ru, source: doc}] in milestone_order, no `kind` (W-474HOU); tasks = queue records as {id, key, feature or unsorted, title (title_ru or text), note, original (text), state, stage, column, milestones, refs, ownerIds, source (doc), priority, number, rank, question, responses, decisions}; backlog = ids by rank; questions via question_of, today's closure rule and key; revision = sha256 of store, rows, words bytes.
- serve.py::change(): each write a subprocess `worklist.py owner-set <id> ... --by pane`: `priority`; `milestones` (`k1,k2` or `none`); `position` with one of `before`/`after`, plus `group` for a cross-group drop (moved_keys), one argv (W-477JGZ). Checked first: a queue record id; at most len(order) known str keys (known = keys of milestone records not dropped, s2); before XOR after. The tool's refusal passes through. `answer` keeps its road, `executed_in` = `forge/worklist.yaml · <id>`. DELETE `save`, `PLAN`, N4's guard.
- `/source` allowlist: rows epic and feature sources, record docs and ref sources, milestone docs, `worklist.yaml`. answers.py not edited.
- board.js: install() takes `column` and `rank` from the payload; its own derivation DELETED. `e.area===scope` becomes "area null or scope" at all six sites: sidebar() epics, backlog()'s drop handler, render()'s questions, map epics and items, show()'s place section. One milestone select (`Все вехи`, timeline order, `Без вехи`), render()'s phase context (note, source link; `selectedPhase`) following it; one checkbox group `Вехи` in the card. Backlog under milestone headers, `Без вехи` last, rows with the global rank (W-478JGZ); a drop or typed rank sends `{action: "position", id, before|after}` (the card at that place), into another or empty group plus `group` (key or `none`; serve composes by pure `worklist.moved_keys`, s7; Lead, t-10011JGZ 7a); the detail shows the key; the rest of show() stays (I7).
- index.html: one `<label>Веха <select id="milestone"></select></label>` replaces the two selects.
- README.md board lines: order, milestones, hierarchy in the store (epics in rows); one milestone filter; check_coverage reads the store; the do-koda pointer waits for phase 4.
test:
- test_snapshot_from_store (replaces test_snapshot_keeps_a_tagged_l_task): L and build records, an unsorted record under the pseudo-epic, milestones by number without kind, backlog in queue order, column, questions from an object and from a kind-question record, a `{resolved}` one not listed, key = version([id, text, context]). expected from: I7, I8.
- test_change_goes_through_owner_set (replaces test_change_priority_of_a_tagged_l_task_goes_through_owner_set; one table): priority, milestones, before, after -> argv; position plus milestones `B` / `none` -> one argv `owner-set x --milestones B --after y --by pane` (W-477JGZ); unknown milestone, before and after, non-str id, 30 milestones -> refused, no subprocess; store bytes unchanged by serve.
- test_source_allowlist_from_store: a doc and a ref source served; outside the list 404.
DoD: `python -B -m pytest forge/tests/test_serve.py -q`; the Lead walks success check 4 (each item on the same card, a pseudo-epic card in both areas) and check 1 (move a number and milestone on the board, one drop across groups; a one-milestone card dropped into an EARLIER group leaves the later group's filter (H); `worklist.py list` shows the same rank and milestone).

### N6 (phase 3): agents see the queue and the milestone

owns: forge/tools/worklist.py, forge/tests/test_worklist.py
- cmd_list: queue order; groups headed `== <key> <title_ru>`, `== no milestone` last; item `<rank|-> <id> <state> <kind> <topic> <earliest milestone|-> <priority|->: <text>` (closed under --all: `-`). Filters unchanged (`list --for architect`).
- line_of: `...; top: <id> <earliest milestone|no milestone> #<rank> <priority|-> <text>`, the top = the first visible record, its own queue_rank; the 200-character room kept (I6).
- card_of gains milestones, milestone (earliest), number, rank, title_ru, feature, stage, key (inert in the pane: named fields only); `<f>_by` over OWNER_FIELDS replaces the hard-coded `priority_by`/`release_by` (same values). session_start.py not edited.
test:
- test_list_queue_with_milestone_headers: headers in timeline order, ranks = queue_rank, `no milestone` last, a closed record under --all with `-`. expected from: W-469HOU, the plan's "Agents" line.
- test_line_top_is_queue_head: the top is the first visible record with its own rank (a held, not-due rank 1 -> #2) and milestone; a 60-character key and 500-character text keep 200. expected from: I6, visible_records.
- test_list_card_owner_flags: `view --json`: `milestones_by` owner after owner-set, agent after set. expected from: OWNER_FIELDS.
DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "list or line"`; `python -B -m pytest forge/tests/test_hooks.py -q -k work_list` green.

## 4. Edges and invariants

- E1 an L-grammar plan id the store lacks: import refuses naming it; none today (snapshot would KeyError). I1.
- E2 L record with no card (L-213HOU..L-219HOU): kept, numbered after the last card, pseudo-epic, "без вехи"; title_ru by the Lead. I7 (invisible today, visible after).
- E3 two cards on one source: one id twice -> import refuses; one spec key in two cards' refs -> carried, check_coverage names it; a shared `source` document is legal.
- E4 a milestone not one of the 20: import refuses naming card and key; later an unknown or dropped key is refused, check red; queue_key reads it as absent, so no record leaves the queue.
- E5 the first world (no store or milestone record): all in "без вехи" by number, idnum; --milestones refused (no live key).
- E6 empty plan.json list or store: import refuses ("nothing to import"); an empty board shows "Подходящих задач нет." as today.
- E7 between the import PR and N5: plan.json writes refused (N4), no edit lost; answers and L priority work.
- E8 open build records (about 100, estimate) enter `list`, `line` counts, the pane: intended (W-467JGZ); the line keeps 200.
- E9 a branch cut before N1 lacks the new MERGE_RULES rows and git runs the driver from its tree (words.DRIVER: worklist.py at the work-tree top), so merging a main holding the data PR refuses ("no merge rule"). Door: merge main as it stood before the data PR, then main. Loud, never a silent loss (I4).
- E10 concurrent adds in one group: equal numbers, idnum tie, info only; a renumber against a concurrent change of a renumbered record: "changed on both sides", loud.
- E11 several milestones: the earliest in timeline order places the card; changing milestones alone keeps the number; a drop across groups places it (F8).
- E12 a question answered before the import keeps its key (I8), stays closed; a `{resolved}` one stays shown resolved.
- E13 session start: `line` clipped to 200 characters (a build record's Russian text about 400 bytes there, estimate); the cut order keeps 9500 bytes (I6).
- E14 the Lead's ordering question for the 20 milestones (plan, Milestones): `add --kind question --question -` after the run, answered on the board after N5 or in chat, applied by `owner-set <milestone> --after <milestone> --word W-<n>` (milestones renumber only). Until then plan.json's order stands, said so.
- E15 after N2 merges, before the import: no record has a number or milestone, so the queue is idnum order, `line`'s top the oldest open record, her P1 marks not leading (W-469HOU, W-470HOU drop priority from the order). Kept short: N2-N4 merge back to back, the import in the session merging N4.
- E16 a repeat of an imported done card pops STATE_FIELDS, `carried` included; an open record holding `carried` is red.

## 5. Readers of every touched file

Readers list by the Lead (/tmp/claude-0/s/162320899550/scratchpad/tq1-1/readers-219.txt, `python -B forge/tools/dispatch.py context --all --owns <the nine files>`), answered line by line; words.py (added in r1) by Grep:

| file (non-archive readers outside owns) | reader | answer |
|---|---|---|
| forge/tools/worklist.py (20) | .claude/skills/boot-diet/SKILL.md, CLAUDE.md, forge/COORDINATOR.md, forge/carriers.json | unchanged prose (`list --for architect` kept); no prose names `add` with flags (Grep in section 8) |
| | forge/ci-jobs.json (`worklist check --base`) | unchanged row; gains N1's reds |
| | forge/hooks/foreign_write.py | unchanged; its `owner-set ... --by pane` gate covers the new flags |
| | forge/mechanisms.json | unchanged (Grep `ordered|priority first|plan\.json|board`: 0; control `worklist`: 5) |
| | forge/mods/.claude-plugin/marketplace.json, forge/mods/worklist/.claude-plugin/plugin.json, forge/mods/worklist/hooks/register.tsx | unchanged; the pane shows the tool's order and named fields (E8); `priority_by` (also types/index.d.ts) kept, new `*_by` inert |
| | forge/tests/test_hooks.py | unchanged (stubs; owner-set gate row) |
| | forge/tests/test_refs.py, forge/tools/refs.py | unchanged (`ids`: 155 more, same grammar); refs.py::words_findings: see judged_texts |
| | forge/tests/test_serve.py | N4, N5 |
| | forge/tests/test_start_tools.py | unchanged (`worklist/2` stays unknown, I4; its `worklist.py add` strings are fake retro transcripts) |
| | forge/tests/test_words.py, forge/tools/words.py | N3 (finding 4: 37 W/D citations in refs, 3 in questions, critic's count, else unjudged) |
| | forge/tests/test_worklist.py | N1, N2, N3, N6 |
| | forge/tools/carry.py | unchanged (topic ids; two added) |
| | forge/tools/retro.py | unchanged (refusals by tool name) |
| forge/worklist-rows.yaml (4) | forge/mechanisms.json, forge/tools/carry.py | unchanged |
| | forge/tests/test_carry.py | unchanged: no `epics`/`queue`, both optional |
| | forge/tests/test_worklist.py | N1 (the box copies the real rows file) |
| forge/board/serve.py (1) | forge/tests/test_serve.py | N4, N5; check_coverage stops importing serve (N4) |
| forge/board/board.js (0), index.html (0) | serve.py::ASSETS | N5 |
| forge/board/plan.json (2) | forge/tests/test_serve.py | N5 (fixtures without plan.json) |
| | forge/tools/words.py (scope literal, rule-file walk) | unchanged until phase 4 |
| forge/board/check_coverage.py (0) | README.md (by hand) | N5 |
| forge/board/answers.py (0) | serve.py, worklist.py | not edited (BOARD_ANSWER kept) |
| forge/hooks/session_start.py (8) | .claude/settings.json, .claude/skills/session-handoff/SKILL.md, forge/COORDINATOR.md, forge/hooks/budget.py, forge/mechanisms.json, forge/tests/test_hooks.py, forge/tests/test_start_tools.py, forge/tools/snapshot.py | not edited (I6): all unchanged |
| README.md (by hand) | the owner | N5 |
| forge/worklist.yaml (store; the run writes it through the tool) | read_store readers above; session_start takes(); words.py citation check; journal.clone_ids (t-ids: plan.json max t-9777 < store max t-9982, critic) | unchanged code; data grows (E8, E13); clone_ids: no effect |
| words.py::judged_texts (N3) | words.py::worklist_record_findings, ::registry_findings, ::line_refs (-> ::line_ref_problems, refs.py::words_findings); test_worklist.py's registry_findings row | not edited; they judge nested str too (registry effect: estimate, N3's DoD). The other 6 importers of words never reach it |

Blind spots of the critic's readers-search line:
- transitive readers: the pane (register.tsx via `view --json`), session_start (via `line`), refs.py (via `ids` and words.line_refs), carry.py (via load_rows), foreign_write.py (via owner-set argv), check_coverage (via serve today, worklist after N4): answered above.
- a built path or name: serve.py `PLAN` (deleted in N5), answers.py `BOARD_ANSWER = "forge/board/plan.json#question?"` (kept as a parse key), words.py's literal (kept). Grep `(?i)plan\.json` over READER_ROOTS: 356 hits in 161 files; outside forge/archive and RECORDS 7 in 5 files (answers.py 1, plan.json 1, serve.py 2, test_serve.py 2, words.py 1), plus README.md 1.
- a pinned value: the order rule in test_order_her_priority_over_repeats_and_dates (replaced, N2); milestone `kind` in board.js and check_coverage (both changed); Grep `\bordered\(|wl\.ordered|worklist\.ordered` over forge/ *.py: 4 hits, all worklist.py (control: the definition); `judged_texts`: 4, all words.py; `line_refs\(`: 3 (words.py 2, refs.py 1).
- a short stem: `board` ("dashboard", "onboarding"; the scout's controlled search) owes nothing more.
- prose out of scope: do-koda-fabriki.md, the spec-walk plan's section, FACTORY.md section 13, the BOOT state line, README's do-koda pointer: phase 4.
- stale base: 791 commits over origin/main at review (critic); main holds the tree since PR 73 (26a5e76, Lead).

## 6. Forks (nodes follow the recommendation or ruling)

- F1 where the 20 milestones live. (a) RECOMMENDED, Lead took it: milestone records ordered by `number` in their own group (schema, seal unchanged; an old tool refuses loudly); cost: a `queue: false` kind. (b) a top-level list: worklist/2, a wider seal; an old renderer or driver DROPS it silently. (c) rows-file entries: hand-edited, the order in a second file (breaks success check 2).
- F2 ids of the 155 build cards. (a) RECOMMENDED, Lead took it: new tagged L ids, old id in `key` (refs.py, next_id, the grammar, the merge clash guarantee assume L-<n>). (b) old ids: breaks ID_RE, refs.py, next_id.
- F3 the import's source. RULED (b), W-476JGZ: agent_source = the import session, agents reorder until she moves a card. (a) `--word W-469HOU` and (c) `pane <ts>` not taken.
- F4 the rank shown. RULED (a), W-478JGZ: one global rank on the board and in `list`. (b) a per-area rank not taken.
- F5 the 13 missing spec keys. (a) RECOMMENDED, Lead took it: phase 1's DoD "coverage red only on these 13"; phase 1a adds them (`add --kind build --key <K>`) or says why not; the Lead tells the owner "coverage green" moved. (b) 13 placeholders by N3 (content decided by code, P27).
- F6 the window between import and N5. (a) RECOMMENDED, Lead took it narrowed: N4 refuses only plan.json writes. (b) import and N5 in one PR (large, against W-471HOU). (c) no code (an edit silently lost).
- F7 marks "work in a branch", "not sent", "waits for merge". (a) RECOMMENDED, Lead took it: phase 5 (its branch and main reading). (b) phase 2, before the push path exists.
- F8 a drop into another milestone group. RULED (b), W-477JGZ: milestones and number in one owner write, placed where dropped. (a) a refusal text not taken.

Offered, not a fork: a TESTING.md layer-3 line for place_number, queue_key, column_of (pure; rows go through `box` until then).

## 7. Small choices closed by the designer

- import-board: one-shot; plan.json stays until phase 4; new questions by `add --kind question --question -`, migrated ones stay on their records (I8).
- The board reads in-process, writes by subprocess (one door for the hook gate and the lock).
- Sparse numbers, GAP 1024, renumber only when a gap closes, inside one group; changing milestones alone keeps the number.
- F8's milestones (critic t-9987JGZ H): the card's keys, less its earliest live key and less every key earlier than the target, plus the target; keys of milestones not in milestone_order stay. `[phase-3]` dropped into phase-1 -> `[phase-1]`.
- Build records' `text` = the Russian title (no English text exists). Feature-less records: a pseudo-epic in both areas.
- title_ru presence and duplicate numbers are info lines (a red would block N1 before any record has them).
- NOTE_MAX 1500: notes reach 548 characters, milestone notes 841 (critic).
- Kind colors, the guard's place, judged_texts as one walk.

## 8. Reading trail and measurements

Read (r0): CLAUDE.md; designer.md; the brief; the digest; worklist.py, serve.py, board.js, index.html, check_coverage.py, answers.py (whole); plan.json (parts); worklist-rows.yaml; worklist.yaml (head); session_start.py (docstring, work_text, WHERE, cuts); words.py (citation functions, DRIVER); test_serve.py (whole), test_worklist.py (fixtures, order and merge-rules tests, names); TESTING.md; siblings.md; COORDINATOR.md (Parallel writers, Dispatch form); the readers list; README.md (Grep).
Read (r1): review t-9983JGZ; hdr4.txt; worklist.py (docstring, load_rows, writable, text_check, the functions N1, N2, N6 name, change_field, cmd_check, GROUPS, MERGE_RULES); words.py (CLOSED, the three judges, judged_texts); refs.py::words_findings; serve.py::change; board.js (Grep `area|selectedPhase|resolved`); test_worklist.py (box, put, rec_add); ci-jobs.json; dispatch.py::READER_ROOTS.
Read (r2): re-review t-9985JGZ; owner-words.yaml W-476JGZ..W-478JGZ (whole records, open none); worklist.py::base_problems (loops owner_source only), ::card_of, build_view; serve.py::change (Grep `action`); register.tsx, types/index.d.ts (Grep `_by`).
Measured with Grep (no shell; each negative with a same-shape control):
- r2: plan.json `"source": "forge/` (case-insensitive) 0; control `"source": "` 386.
- plan.json `"priority"` (case-insensitive) 0; control `"state"` 146. Notes of at least 1500 characters 0 (control: 500, 7 lines). Lines `^    \{"id": "` 387 (= 367 + 20); ids with a space 0. Task lines with a question object 10 (C7).
- worklist.yaml L-213HOU..L-219HOU: 7 records.
- r1: board.js `area===`: 7 lines = N5's six sites + sidebar()'s route link (kept); `resolved`: 1 (show()). test_worklist.py `box\("add"`: 7 (all via the cli). serve.py::change: one `save(plan)`, reached by position, milestones, non-L priority (read).
- r1: files importing words over READER_ROOTS less RECORDS: 9; `add --kind` over CLAUDE.md, forge/*.md, .claude/**/*.md, forge/hooks/*.py, forge/tools/*.py: worklist.py only (the positive control).
- forge/budgets.json `forge_code` ceiling null: worklist.py growth is measured, not gated.
Lead's measurements (cited): L-58, L-59, L-79 `{resolved}`-only and 13 `ownerIds: []` cards (python over forge/board/plan.json); main at 26a5e76 holds the tree.
Estimates (the Lead runs): open build records after import, about 100 (`python -B forge/tools/worklist.py list --kind build | wc -l` after the dry-run); session-start bytes after the run (`python -B forge/hooks/session_start.py < /dev/null | wc -c`, at most 9500); registry nested values under judged fields (N3's DoD); this file's bytes (`wc -c`; Grep length buckets: about 39,400, estimate).
