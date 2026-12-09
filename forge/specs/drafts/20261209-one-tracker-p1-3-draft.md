# Draft t-9982JGZ: one work tracker, phases 1-3 (store fields and migration, board on the store, agents' queue)

Brief: forge/specs/20261209-one-work-tracker-plan.md (v6, W-475HOU); digest forge/specs/reviews/20261209-t-9980JGZ-work-carriers.md; owner words W-467JGZ..W-474HOU as quoted in the brief.
designer: this file, once accepted. manifest-skip: none.

## 0. Contradictions in the brief and dispatch

- C1. The dispatch names a field `epic`; the board's key is the FEATURE (plan.json `tasks[].feature`, the epic derived through `epics[].features[]`; feature ids are unique across epics). Field `feature`; the epic is derived.
- C2. The dispatch says `milestone` (one); plan.json cards carry lists and the plan (Decided myself) places a card by its earliest. Field `milestones` (list).
- C3. Phase 1 promises "coverage green", but 13 of the 20 missing keys (C4-1, C4-3, C4-6, C4-7, A1, A3, A12, C3-1, C3-2, C3-3, C3-5, C3-8, A36) are spec cards absent from the board: content, phase 1a (a non-goal). Fork F5.
- C4. In one store check_coverage's "every record has a card" half is a tautology; replaced by a line listing open records without an epic (N4).
- C5. The marks "in work in a branch", "not sent", "waits for merge" belong to no phase of the phase table. Fork F7.
- C6. The plan's fact table says 214 records; the dispatch's later fact says 219 (L-213HOU..L-219HOU). 219 is used.
- C7. The plan says 7 questions in plan.json; Grep finds 10 task lines with a `"question": {` object (L-141, L-46, L-57, L-58, L-59, L-79, L-99, L-109, L-110, L-111), presumably 3 resolved. All 10 migrate verbatim.

## 1. Section 1: variety, invariants, checks

variety: none -- a forge tool; no factory/ path and no customer project reads the work list or the board (plan, What is touched), so every factory variety axis is "not touched". project differs / free agent: not asked (not a factory node).
factory/ invariants touched: none (no factory/ path in any owns).

Invariants this draft keeps (each node's DoD re-checks the ones it touches):
- I1 one writer per store: forge/worklist.yaml is written only by forge/tools/worklist.py (the board calls it as a subprocess, as `priority` does today); the migration is a worklist.py subcommand, not a second script.
- I2 one reader and one order: every reader (board, `list`, `line`, `view`, check_coverage, session start) reads through worklist.py::read_store and orders through worklist.py::queue_key; worklist.py::ordered is DELETED in N2, never kept beside it (forge/siblings.md axis 1).
- I3 her word over code: priority, release, milestones and number carry `owner_source` (W-<n> or `pane <ts>`) or `agent_source`; an agent never writes a field she set (the existing agent_fields rule, widened to the two new fields).
- I4 schema stays `worklist/1`, the seal stays `seal_of(records)`: every new field is an optional record field, so an old reader still parses the store (forge/tests/test_start_tools.py uses `worklist/2` as the unknown-schema case).
- I5 every record field has a MERGE_RULES row (test_merge_rules_cover_fields), else every merge refuses.
- I6 session_start.py is not edited: work_text clips the `line` output to 200 characters and render's cut order keeps the 9500-byte cap.
- I7 the board shows no less than today (plan success check 4): every item of the plan's list "What the board shows today" stays visible on the same card.
- I8 an answered question stays answered: a migrated question's key `version(json.dumps([id, text, context]))` (serve.py::snapshot) is unchanged, so its id, text and context migrate byte-identical.

Checks added or altered (owner served; class):
- K-a new field shapes in worklist.py::record_problems (number int, stage legal, question shape, refs/owner_ids shape, key form): data (code); shape.
- K-b xrefs: milestones name live milestone records, feature names a row epic feature, question.related names a record, key unique and no record id: data; xref.
- K-c `add` requires --title-ru: data; presence (the plan: "the one who opens the task writes them").
- K-d agents refused on her milestones/number: intent (the person); xref (owner_source names her W-id or her pane press).
- K-e check_coverage.py: spec keys once each, sources exist, open decisions linked: data; xref; run by hand (not a CI job).
- K-f import-board refusals (unknown milestone, card with no record, duplicate id, already imported): data; shape and xref.

Direction of error (owner-set takes a more consequential role: from a priority mark to the agents' queue order; `worklist.py check` is the CI job `worklist`, so new red rules gate pushes):
- check errs RED on a malformed new field (push blocked; door: `set`, or a hand fix plus `reseal --reason`); it errs GREEN by design on two info lines: an open record without title_ru, a duplicate number (concurrent adds make them).
- owner-set errs REFUSED on anything it cannot place; it never guesses a place.
- Adversarial inputs (rows of the nodes' tables): `--before` itself, a closed, unknown or other-group neighbour; `--milestones` `,` only, duplicate, unknown, 21 keys; gap 0; `--question -` nested, unknown key, 11 options, duplicate option id, broken JSON, non-UTF-8, 501 characters; a POST with `before` and `after`, a non-str id, 30 milestones.

## 2. The record after phase 1 (all fields optional; schema worklist/1)

| field | legal value | written by | absent | empty | duplicate | out of range |
|---|---|---|---|---|---|---|
| title_ru | str, text_check, at most TEXT_MAX 500 chars | add (required), set --title-ru, import-board | board shows `text`; check info line `open records without title_ru: <n>` | refused | allowed (two records may share a title) | 501 chars, newline, control char, line reference: refused at write, red at check |
| note_ru | str, text_check with NOTE_MAX 1500 | add/set --note-ru, import-board | board shows no "Что нужно сделать" section (as today) | refused | n/a | 1501 chars: refused / red |
| feature | a feature id of worklist-rows.yaml `epics[].features[]` | add/set --feature, import-board | board puts it under the pseudo-epic "Без эпика" in both areas | refused | n/a | unknown id: refused / red |
| milestones | list of milestone keys | add/set (agent), owner-set (her), import-board | queue group "без вехи", after every milestone (plan, Decided myself) | `none` drops the field; a stored `[]` is red | writer dedups keeping order; a stored duplicate is red | unknown or dropped milestone key: refused / red; on a milestone record: red; more items than milestones cannot occur after dedup |
| number | int, 1 .. 2**31-1 | add (end of its group), owner-set/set --before/--after, import-board | ordered after the numbered records of its group, by idnum | n/a | tie broken by idnum; check info line | 0, negative, float, bool, str, 2**31: red |
| stage | idea, specified, in_work | add/set --stage, import-board | column from the state alone | refused | n/a | other value: refused / red |
| key | str, no whitespace, no comma, no control char, at most 60 chars | add --key, import-board | (native L records have none) | refused | refused / red (unique across records, and never equal to a record id) | 61 chars: refused |
| doc | str path relative to forge/, at most 200 chars | import-board | board links the feature's source (as today) | refused | n/a | shape only here; existence judged by check_coverage |
| refs | list of {id, source, title}, all str, at most 60 items | import-board | none shown | stored `[]` red | allowed (refs repeat today) | non-str member or 61 items: red |
| owner_ids | list of W-/D- ids (journal.id_form) | import-board | none shown | stored `[]` red | red | malformed id: red (liveness stays words.py's citation check) |
| question | {text (req, text_check), context (opt, NOTE_MAX), when (now/later/decision, default now), related (opt, a record id), options (opt, at most 10 of {id req unique, label req, pro, con, recommendation, commentPrompt: str; defer: bool}), resolved (opt str)} | add --kind question --question -, set --question -, set --resolve, import-board | a kind-question record for the owner reads as {text: text} (question_of) | `{}` refused | duplicate option id refused | unknown key, nested object, 11 options, 501-char text, broken JSON, non-UTF-8: refused / red |
| carried | `forge/board/plan.json@<sha 7-40>` | import-board only | -- | -- | -- | accepted in place of the state's required field for done (commit) and held (probe/redecide); dropped with the state group |

Rows file (forge/worklist-rows.yaml, the Lead's vocabulary, no order meaning): kinds `build` (label "Карточка строительства") and `milestone` (label "Веха", `"queue": false`); topics `build` ("Карточки строительства") and `milestones` ("Вехи"); key `epics` = plan.json's 17 epics copied verbatim. `queue` and `epics` are optional with defaults (`queue: true`, `epics: []`): forge/tests/test_carry.py builds a rows file with neither (AR-1: a capability key with a default, never a kind name in code).

Milestones are records (fork F1): kind `milestone`, `key` = today's id (precode, compare, release, phase-0 .. phase-15, phase-7а), title_ru, note_ru, doc, number = the timeline. `milestone_order(records)` = keys of non-closed milestone records sorted by (number, idnum).

## 3. Nodes

Order: N1 -> N2 -> N3 -> N4 (phase 1, sequential: N1-N3 share worklist.py); then N5 (phase 2) and N6 (phase 3) in parallel (disjoint owns). Every node: one narrow pytest run after the last edit; no full set locally.

### N1 (phase 1): record fields, writers, check, merge

owns: forge/tools/worklist.py, forge/worklist-rows.yaml, forge/tests/test_worklist.py
- worklist-rows.yaml: the rows of section 2 (kinds, topics, epics copied from forge/board/plan.json `epics`).
- worklist.py::load_rows: `epics` optional (default []); when present each epic needs str id, area, label, title, goal and a `features` list of {id, title} str; feature ids unique over all epics; kind `queue` optional bool. Refusal text names the key, as today.
- Constants: `OWNER_FIELDS = ("priority", "release", "milestones", "number")`, `STAGES`, `NOTE_MAX = 1500`, `KEY_RE`, `NUMBER_MAX = 2**31 - 1`, `GAP = 1024`.
- `text_check(text, what, limit=TEXT_MAX)`: the limit becomes a parameter (note_ru, question.context pass NOTE_MAX).
- `question_problems(q, ids)` (pure): section 2's shape; add/set refuse on it, record_problems reds on it.
- add: --title-ru (required: "title_ru is required: the plain Russian title the board shows"), --note-ru, --feature, --milestones K[,K], --stage, --key, --question - (stdin JSON; only with --kind question). number = the highest in its group + GAP (GAP in an empty group). Milestones at add are agent_source.
- set: --title-ru, --note-ru, --feature, --stage, --milestones K[,K]|none, --question -, --resolve TEXT (question.resolved; refused with no question); `nothing to set` counts them.
- owner-set: --milestones K[,K]|none beside --priority/--release, same two roads; foreign_write.py's `--by pane` gate covers it unchanged.
- agent_fields, field_problems: loop over OWNER_FIELDS with per-field legality.
- record_problems: section 2's shape and xref rows; `carried` accepted for done and held; the two info lines.
- Merge: MERGE_RULES scalar rows for title_ru, note_ru, feature, stage, key, doc, refs, owner_ids, question; GROUPS gains `milestones` and `number` (value, owner_source.X, agent_source.X); `carried` joins the `state` group (state_fields pops it); merge_sources, merge3's both-sources check and cmd_reseal's keys use OWNER_FIELDS.
test (strongest first):
- test_merge_rules_cover_fields: extended: a record through add with every new flag, set --question/--resolve, owner-set --milestones carries only MERGE_RULES keys (I5).
- test_new_field_battery (one table, a row per input class of section 2: absent, empty, duplicate, out of range, for title_ru, note_ru, feature, milestones, number, stage, key, question; AT and BEYOND each limit: 500/501, 1500/1501, 60/61, 10/11 options): exit code and the refusal or red text. expected from: this draft section 2.
- test_owner_set_roads: extended row: `--milestones phase-1 --by pane` writes owner_source.milestones `pane <ts>`; an agent `set --milestones` afterwards is refused "set by the owner" (K-d).
- test_merge3_both_sides_and_rules: extended rows: milestones changed on both sides to one value -> the owner's side wins (merge_group); to two values -> "changed on both sides".
DoD: `python -B -m pytest forge/tests/test_worklist.py -q`; the real store still checks: `python -B forge/tools/worklist.py check` green (no record has a new field yet).

### N2 (phase 1): one queue order replaces `ordered`; board-facing pure readers

owns: forge/tools/worklist.py, forge/tests/test_worklist.py
- `milestone_order(records)`; `queue_key(rec, order)` = (index of rec's earliest live milestone, else len(order); number if legal else +inf; idnum; id); `queue_rank(records)` = {id: 1-based rank} over non-closed records of `queue` kinds by queue_key. Priority, repeats, dates, activity are NOT in the key (W-469HOU, W-470HOU).
- DELETE `ordered`; build_view and cmd_list sort by queue_key (the release view's "passed first" filter stays; topic_candidates keeps add's newest-activity display).
- visible_records, view_counts, cmd_list skip `queue: false` kinds (milestones are never items).
- `column_of(rec)`: the one Python copy of board.js::install's column (done/dropped/held -> state; in_work with stage not idea -> in_work; stage -> stage; raw `specified` -> specified; else idea); accepts plan.json's raw states for N3's comparison.
- `question_of(rec)`: rec["question"], or {"text": text} for an open kind-question record for the owner, else None.
- owner-set and set gain `--before ID | --after ID` (exactly one). `place_number(group, moved, neighbour, side)` (pure) -> (number, renumbered {id: number}): the midpoint with the neighbour's next/previous; no integer gap -> the group renumbered with step GAP in its order, each changed record taking the mover's source with history `number renumber by <src>` (check --base's "owner's value changed without her" stays green only so). Refused: unknown, self, closed ("a closed record has no place in the queue") or other-group neighbour ("L-x is in milestone A, L-y in B: change the milestones first"); agent `set --before/--after` on a record whose owner_source holds number, or whose renumber would touch one (door: owner-set) (I3).
test:
- test_queue_milestone_then_number (replaces test_order_her_priority_over_repeats_and_dates): the owner's example of W-469HOU: three P1 records, 1 and 2 in precode, 3 in phase-1 -> view top 1, 2, 3; number of 2 below 1 -> 2, 1, 3; P3 on 2 and nine repeats on 3 move nothing (W-470HOU); a record without milestones comes after all; a milestone record never appears. expected from: W-469HOU, W-470HOU quoted in the plan.
- test_owner_set_moves (rows through the `box` CLI, a data joint: TESTING.md lists no layer-3 function): midpoint, gap 0 -> renumber with history and the mover's source, before the first, after the last, the four refusals, an agent move refused on her number. expected from: this node.
- column_of is tested by N3's parity rows (each raw plan state x stage idea/specified/absent; store states done/held/dropped/in_work), expected from board.js::install as read 09.12.
DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "queue or owner_set or merge"`; Grep `def ordered|ordered\(` over forge/ *.py: zero hits, with the positive control `def queue_key` one hit.

### N3 (phase 1): `worklist.py import-board`, one shot

owns: forge/tools/worklist.py, forge/tests/test_worklist.py
`worklist.py --session S import-board [--plan forge/board/plan.json] [--dry-run]` (main checkout only, under the lock, one save):
- Refuses, naming ALL causes and writing nothing: plan.json unreadable, not JSON, `tasks`/`milestones` not lists or empty; plan.json dirty in git ("commit plan.json first": `carried` names the bytes read); a duplicate task or milestone id; an L-grammar task id with no record; a task milestone not among plan milestones; a feature not in rows epics; a title or note text_check refuses (per card); already imported (a record with `key` or of kind milestone: "import-board runs once").
- Writes:
  1. 20 milestone records in plan order: kind and topic milestone(s), text `milestone <key>`, key, title_ru, note_ru, doc = source, number = (i+1)*GAP, agent_source S (the Lead's ordering question moves them later by `owner-set --word`).
  2. Each task, index i, number = (i+1)*GAP. An L id updates its record (title_ru, note_ru, feature, milestones, number, stage, doc, refs, owner_ids, question verbatim; state, priority, text stay the store's). Any other id creates a record: `journal.next_id("L", ids, S)`, kind and topic build, key = old id, text = the title, source `session:S`, for lead, the same fields, state by the map below.
  3. The 7 records with no card (L-213HOU..L-219HOU): numbered after the last card by idnum, nothing else (the Lead writes title_ru for the open ones).
  Migrated milestones and number carry owner_source per F3 (recommended W-469HOU) and one history entry per field (`field` set, as field_problems demands), note `imported from forge/board/plan.json@<sha>`.
- State map (stage keeps the column): done -> done + carried; held -> held + carried; dropped -> dropped + reason `carried from forge/board/plan.json@<sha>`; in_work -> open + stage in_work (idea when the plan stage is idea); planned, specified, absent -> open + the plan stage, else specified for raw specified, else idea. No card carries a priority (section 8).
- --dry-run writes nothing; prints per card `<old id> -> <id> column <before>/<after> rank <r> milestones <keys>`, then `cards 367: updated <n>, created <n>; records without card <n>; milestones <n>; column parity <k>/367`.
test:
- test_import_board_world (fixture plan: an L card with a question object, non-L cards in each raw state planned/specified/in_work/done/dropped/held/absent with stage idea/specified/absent, a card with two milestones, plus a store record with no card): records, keys, numbers, states and stages as the map says; column_of before equals after on every card; the question key `version(json.dumps([id, text, context]))` equal before and after (I8); `check` green after. expected from: this node and serve.py::snapshot's key rule.
- test_import_board_refusals (one table): each refusal cause, and two at once both named; the store bytes unchanged (hash before and after).
- test_import_board_once_and_dry_run: a second run refused; --dry-run leaves the store bytes equal and prints the parity line.
DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k import_board`.

### N4 (phase 1): coverage on the store, the board frozen for writes, the run

owns: forge/board/check_coverage.py, forge/board/serve.py (the guard only), forge/tests/test_serve.py
- check_coverage.py::verify(root): no `from serve import`; reads by worklist.read_store/load_rows. lookup = ids + keys + ref ids of queue records; expected = spec ids, В-rows, `Фаза n` (regexes unchanged); asserts each expected key once, no duplicate key, features in rows epics, milestones and `phase-<n>` among milestone keys, every doc and ref source a file under forge/, open decisions linked through owner_ids; prints open records without feature as a line (C4).
- serve.py::change: with a milestone record in the store (imported) and the board still on plan.json, every write is refused "Доска переезжает в список работ: правки откроются с новой доской" (F6; N5 removes it).
- The Lead's run in the main checkout, after N1-N4 land on main as a code commit: `worklist.py --session <S> import-board --dry-run` (parity 367/367), the real run, `worklist.py check` green, check_coverage, the data commit. Open branches merge the code commit first (E9).
test:
- test_coverage_on_store (tmp root: rows with one epic, a store with a build record keyed `A1` and an L record, a spec file with `### A1 ` and `### C4-1 `, an archive plan with a phase row): red names C4-1 only; a second record keyed A1 -> "duplicated"; adding C4-1 as a ref -> green. expected from: this node and check_coverage's regexes.
- test_change_refused_after_import: a store with a milestone record -> change() raises the moving text; plan.json bytes unchanged.
DoD: `python -B -m pytest forge/tests/test_serve.py -q`; after the run: check_coverage red on the 13 spec keys only (F5), `worklist.py check` green.

### N5 (phase 2): the board reads and writes the store only

owns: forge/board/serve.py, forge/board/board.js, forge/board/index.html, README.md, forge/tests/test_serve.py
- serve.py::snapshot(): `import worklist`; load_rows and read_store (the one reader). Payload keys kept: epics = rows epics + pseudo-epic {id unsorted, area null, "Без эпика", one feature unsorted}; milestones = [{id: key, title: title_ru, note: note_ru, source: doc}] in milestone_order, no `kind` (W-474HOU); tasks = queue records as {id, key, feature or unsorted, title (title_ru or text), note, original (text), state, stage, column, milestones, refs, ownerIds, source (doc), priority, number, rank, question, responses, decisions}; backlog = ids by rank; questions from question_of, today's closure rule and key; revision = sha256 of store + rows + words bytes.
- serve.py::change(): every write is a subprocess `worklist.py owner-set <id> ... --by pane`: `priority`; `milestones` (`--milestones k1,k2` or `none`); `position` with exactly one of `before`/`after`. Checked first: the id is a queue record; at most len(order) known str keys; before XOR after. The tool's refusal text passes through. `answer` unchanged but `executed_in` = `forge/worklist.yaml · <id>`. DELETE `save`, `PLAN`, N4's guard.
- `/source` allowlist: rows epic and feature sources, record docs and ref sources, milestone docs, `worklist.yaml`. answers.py not edited (BOARD_ANSWER parses the registry's existing answers).
- board.js: install() takes `column` and `rank` from the payload; one milestone select (`Все вехи`, timeline order, `Без вехи`) and one checkbox group `Вехи` in the card; backlog under milestone headers in timeline order, `Без вехи` last, rows showing rank; a drop or typed rank inside a group sends `{action: "position", id, before|after}` by direction; a drop into another group shows "Другая веха: смените веху в карточке" (F8); `e.area` null shows in both areas; the detail shows the key. The rest of show() stays (I7).
- index.html: one `<label>Веха <select id="milestone"></select></label>` replaces the two selects.
- README.md board lines: order, milestones, hierarchy in forge/worklist.yaml (epics in worklist-rows.yaml); one milestone filter; check_coverage reads the store; the do-koda pointer waits for phase 4.
test:
- test_snapshot_from_store (replaces test_snapshot_keeps_a_tagged_l_task): tasks from L and build records, an unsorted record under the pseudo-epic, milestones in number order without kind, backlog in queue order, column, a question from a record's object and one from a kind-question record, the question key equal to version([id, text, context]). expected from: this node, I7, I8.
- test_change_goes_through_owner_set (replaces test_change_priority_of_a_tagged_l_task_goes_through_owner_set; one table): priority, milestones, position before, position after -> the argv; unknown milestone, both before and after, a non-str id, 30 milestones -> refused with no subprocess; the store bytes unchanged by serve itself.
- test_source_allowlist_from_store: a record doc and a ref source served; a path outside the list 404.
DoD: `python -B -m pytest forge/tests/test_serve.py -q`; the Lead's walk of plan success check 4 (each item of "What the board shows today" seen on the same card of the running board), and of success check 1 (move a card's number and milestone on the board, then `worklist.py list` shows the same rank and milestone).

### N6 (phase 3): agents see the queue and the milestone

owns: forge/tools/worklist.py, forge/tests/test_worklist.py
- cmd_list: queue order; each milestone group headed `== <key> <title_ru>`, `== no milestone` last; an item line `<rank|-> <id> <state> <kind> <topic> <earliest milestone|-> <priority|->: <text>` (closed records shown with --all carry `-`). Filters unchanged (COORDINATOR names `list --for architect`).
- line_of: `...; top: <id> <earliest milestone|no milestone> #<rank> <priority|-> <text>`, the 200-character room computation kept (I6).
- card_of gains milestones, milestone (earliest), number, rank, title_ru, feature, stage, key (the pane forge/mods/worklist renders named fields only, so the additions are inert there).
- session_start.py: not edited (I6); its WHERE line already points at `worklist.py list`.
test:
- test_list_queue_with_milestone_headers: headers in timeline order, ranks equal queue_rank, `no milestone` last, a closed record under --all with `-`. expected from: W-469HOU and the plan's "Agents" line.
- test_line_top_is_queue_head: the top is rank 1 with its milestone; with a 60-character key and a 500-character text the line stays at most 200 characters. expected from: I6.
DoD: `python -B -m pytest forge/tests/test_worklist.py -q -k "list or line"` and `python -B -m pytest forge/tests/test_hooks.py -q -k work_list` (unchanged rows stay green).

## 4. Edges and invariants

- E1 card with no L record (an L-grammar plan id the store lacks): import refuses naming it; none exists today (serve.py::snapshot would KeyError on it). Protects I1 (no record invented).
- E2 L record with no card (L-213HOU..L-219HOU): kept, numbered after the last card, no feature (pseudo-epic), no milestones (group "без вехи"); title_ru written by the Lead for the open ones. Protects I7 (today they are invisible on the board; after, visible).
- E3 two cards on one source: two plan cards with the same id -> import refuses; two cards citing one spec key in refs -> carried as is, check_coverage names the duplicate (judged, not hidden). Two cards sharing a `source` document is legal (most do).
- E4 a milestone not one of the 20: import refuses naming card and key; after import, a write naming an unknown or dropped key is refused, check red; queue_key treats an unknown key as absent, so the record is never lost from the queue.
- E5 the first world (no store, or no milestone record yet): milestone_order empty -> every record in "без вехи", ordered by number then idnum; any --milestones write refused (no live key).
- E6 empty plan.json list or empty store: import refuses an empty `tasks`/`milestones` ("nothing to import"); the board of an empty store shows "Подходящих задач нет." as today.
- E7 the window between the import commit and N5: board writes refused (N4 guard) so no edit lands in plan.json and is lost.
- E8 the agents' queue grows: build records (open ones, an estimate of about 100) enter `list`, `line` counts and the pane. Intended (one place, W-467JGZ); the line keeps 200 characters.
- E9 branches cut before N1: their worklist.py has no MERGE_RULES rows for the new fields, and git runs the merge driver from the branch's own tree (words.DRIVER resolves `forge/tools/worklist.py` at the work-tree top), so merging the data commit refuses ("no merge rule"). Door: the Lead lands N1-N4 as a code commit first; an open branch merges that commit, then main. Loud refusal, never a silent loss (I4: no top-level key an old renderer would drop).
- E10 concurrent adds in one group: equal numbers -> tie by idnum, check info only; a renumber against a concurrent change of one renumbered record -> "changed on both sides" (merge_group), loud.
- E11 two cards with several milestones: stands by the earliest in timeline order (plan, Decided myself); changing milestones keeps the number.
- E12 a question answered on the board before the import: its key is unchanged (I8), so it stays closed.
- E13 session start: the line is clipped to 200 characters; a build record's Russian text can reach about 400 bytes in that line (estimate); render's cut order still keeps 9500 bytes (I6).
- E14 the Lead's ordering question for the 20 milestones (plan, Milestones): asked after the run with `worklist.py add --kind question --question -`, answered on the board after N5 or in chat; applied with `owner-set <milestone> --after <milestone> --word W-<n>`. Until then the timeline is plan.json's order (checkpoints first), stated as such.

## 5. Readers of every touched file

Readers list attached by the Lead (/tmp/claude-0/s/162320899550/scratchpad/tq1-1/readers-219.txt, command `python -B forge/tools/dispatch.py context --all --owns <the nine files>`), answered line by line:

| file (non-archive readers outside owns) | reader | answer |
|---|---|---|
| forge/tools/worklist.py (20) | .claude/skills/boot-diet/SKILL.md, CLAUDE.md, forge/COORDINATOR.md, forge/carriers.json | prose naming the tool and `list --for architect`: unchanged (commands and flags kept) |
| | forge/ci-jobs.json (`worklist check --base`) | unchanged row; the job gains N1's red rules (direction of error, section 1) |
| | forge/hooks/foreign_write.py | unchanged; its `owner-set ... --by pane` gate covers the new owner-set flags |
| | forge/mechanisms.json | unchanged (no B11 order text there: Grep `ordered|priority first|plan\.json|board`, 0 hits) |
| | forge/mods/.claude-plugin/marketplace.json, forge/mods/worklist/.claude-plugin/plugin.json, forge/mods/worklist/hooks/register.tsx | unchanged code; the pane shows the tool's order and named fields, so it shows the new order and the build records (E8) |
| | forge/tests/test_hooks.py | unchanged (work_text rows use stubs; owner-set gate row unchanged) |
| | forge/tests/test_refs.py, forge/tools/refs.py | unchanged (`ids` prints all ids; 155 more ids, same grammar) |
| | forge/tests/test_serve.py | changes in N4, N5 |
| | forge/tests/test_start_tools.py | unchanged (`worklist/2` stays the unknown schema: I4) |
| | forge/tests/test_words.py, forge/tools/words.py | unchanged: the citation check walks str and list-of-str values of records (judged_texts), so owner_ids and title_ru/note_ru W-ids are judged as plan.json's lines are judged today; plan.json stays a rule file until phase 4 |
| | forge/tests/test_worklist.py | changes in N1, N2, N3, N6 |
| | forge/tools/carry.py | unchanged (reads topic ids; two topics added) |
| | forge/tools/retro.py | unchanged (counts refusals by tool name) |
| forge/worklist-rows.yaml (4) | forge/mechanisms.json, forge/tools/carry.py | unchanged |
| | forge/tests/test_carry.py | unchanged: its rows fixture has no `epics`/`queue`, both optional (section 2) |
| | forge/tests/test_worklist.py | changes in N1 |
| forge/board/serve.py (1) | forge/tests/test_serve.py | changes in N4, N5; check_coverage stops importing serve (N4) |
| forge/board/board.js (0), forge/board/index.html (0) | served by serve.py::ASSETS | change in N5 |
| forge/board/plan.json (2) | forge/tests/test_serve.py | changes in N5 (fixtures without plan.json) |
| | forge/tools/words.py (scope exemption literal, rule-file walk) | unchanged until phase 4 removes the file |
| forge/board/check_coverage.py (0) | README.md (by hand) | changes in N5 (README) |
| forge/board/answers.py (0) | serve.py, worklist.py | not edited (BOARD_ANSWER kept) |
| forge/hooks/session_start.py (8) | .claude/settings.json, .claude/skills/session-handoff/SKILL.md, forge/COORDINATOR.md, forge/hooks/budget.py, forge/mechanisms.json, forge/tests/test_hooks.py, forge/tests/test_start_tools.py, forge/tools/snapshot.py | session_start.py is not edited (I6): all unchanged |
| README.md (by hand) | the owner | changes in N5 |
| forge/worklist.yaml (a store; written by the N4 run through the tool) | every reader above through read_store; session_start takes(); words.py citation check | unchanged code; data grows (E8, E13) |

Blind spots of the critic's readers-search line:
- transitive readers: the pane (register.tsx via `view --json`), session_start (via `line`), refs.py (via `ids`), carry.py (via load_rows), foreign_write.py (via owner-set argv), check_coverage (via serve today, via worklist after N4): each answered above.
- a built path or name: serve.py `PLAN = BOARD / "plan.json"` (deleted in N5), answers.py `BOARD_ANSWER = "forge/board/plan.json#question?"` (kept as a parse key), words.py's literal (kept). Grep `(?i)plan\.json` over READER_ROOTS: 356 hits in 161 files, of which outside forge/archive and RECORDS 7 hits in 5 files (answers.py 1, plan.json 1, serve.py 2, test_serve.py 2, words.py 1), plus README.md 1 by hand.
- a pinned value the plan changes: the order rule pinned in test_order_her_priority_over_repeats_and_dates (replaced in N2); milestone `kind` checkpoint/phase pinned in board.js and check_coverage (both changed); Grep `\bordered\(|wl\.ordered|worklist\.ordered` over forge/ *.py: 4 hits, all in worklist.py (control: the definition line itself).
- a short stem: `board` (hits in "dashboard", "onboarding"; the scout's controlled search) owes nothing more.
- prose out of scope: do-koda-fabriki.md, the spec-walk plan's section, FACTORY.md section 13, the BOOT state line, README's do-koda pointer: phase 4 (non-goal).
- stale base: not measured (no shell); the Lead runs `git merge-base --is-ancestor origin/main HEAD`.

## 6. Forks (questions with a recommendation; the nodes are written on the recommendation)

- F1 where the 20 milestones live. (a) RECOMMENDED: records of kind milestone in forge/worklist.yaml, ordered by `number` (one order field for tasks and milestones; schema and seal unchanged; an old tool refuses loudly). (b) a top-level `milestones` list in forge/worklist.yaml: needs schema worklist/2 and a wider seal; an old renderer or merge driver DROPS the key silently; test_start_tools' unknown-schema row changes meaning. (c) rows in forge/worklist-rows.yaml: hand-edited, and the milestone order then lives in a second file (breaks success check 2). Cost of (a): a `queue: false` kind row and milestone records skipped by the item views.
- F2 ids of the 155 build cards. (a) RECOMMENDED: new tagged L ids, the old id kept in `key` (refs.py, journal.next_id, the id grammar and the merge clash guarantee all assume L-<n>). (b) keep the old ids as record ids: breaks ID_RE, refs.py's grammar and `next_id`.
- F3 the source of migrated milestones and number. (a) RECOMMENDED: owner_source W-469HOU (her word: the board backlog order is the order, and the milestone places the task on the timeline). (b) agent_source = the import session: agents may reorder until she moves each card. (c) `pane <ts>`: claims a press that never happened.
- F4 the rank shown. (a) RECOMMENDED: one global queue rank on the board and in `list` (an area's backlog shows gaps: 1, 4, 5), so check 1 compares one number. (b) a per-area rank on the board as today, `list` printing area and rank.
- F5 the 13 spec keys missing from the board. (a) RECOMMENDED: phase 1's DoD is "coverage red only on these 13"; phase 1a (the Lead's walk) adds them with `worklist.py add --kind build --key <K>` or records why not. (b) N3 creates 13 placeholder records (content decided by code).
- F6 the window between the import and N5. (a) RECOMMENDED: N4's guard refuses board writes. (b) import and N5 in one PR (a large merge, against W-471HOU). (c) tell the owner, no code (an edit is silently lost).
- F7 the marks "work in a branch", "not sent", "waits for merge". (a) RECOMMENDED: phase 5 (they need the branch and main reading of phase 5). (b) phase 2 (reading branches before the push path exists).
- F8 a drop into another milestone group on the backlog. (a) RECOMMENDED: refused with a text; the milestone changes in the card. (b) the drop changes the milestones too (one gesture writes two of her fields).

Offered, not a fork of this draft: TESTING.md lists no layer-3 function; place_number, queue_key and column_of are pure with real combinatorics, so the Lead may add their line (until then their rows go through the CLI as data joints).

## 7. Small choices closed by the designer

- import-board: a worklist.py subcommand (I1), one shot; plan.json stays until phase 4.
- Questions open by `add --kind question --question -` (one creating command, no `ask`); migrated questions stay on their task records (I8).
- The board reads in-process (`import worklist`); it writes by subprocess (one door for the hook gate and the lock).
- Sparse numbers, GAP 1024, renumber only when a gap closes; changing milestones keeps the number; add places at the end of its group.
- Build records' `text` = the Russian title (no English text exists; data stays data).
- title_ru presence and duplicate numbers are info lines (a red would block the N1 merge before any record has them).
- NOTE_MAX 1500: no plan.json note reaches 1500 characters (section 8).
- Feature-less records: a pseudo-epic in both areas (no area can be guessed).

## 8. Reading trail and measurements

Read: CLAUDE.md; .claude/agents/designer.md; the brief; the digest; forge/tools/worklist.py (whole); forge/board/serve.py, board.js, index.html, check_coverage.py, answers.py (whole); forge/board/plan.json (lines 1-45, 178-183, 380-412); forge/worklist-rows.yaml; forge/worklist.yaml (lines 1-4); forge/hooks/session_start.py (docstring, work_text, WHERE, cut functions); forge/tools/words.py (citation functions, DRIVER); forge/tests/test_serve.py (whole), test_worklist.py (fixtures, the order and merge-rules tests, test names); forge/TESTING.md; forge/siblings.md; forge/COORDINATOR.md (Parallel writers, Dispatch form); the readers list; README.md (Grep).
Measured with Grep (no shell; each negative with a same-shape positive control):
- plan.json `"priority"` (case-insensitive) 0 hits; control `"state"` 146 hits.
- plan.json notes of at least 500 characters: 7 lines (SEC-1, SEC-2 and 5 milestone notes); at least 1500: 0 (control: the 500 query).
- plan.json escaped newlines `\\n`: 0; control escaped quote: 1.
- plan.json task and milestone lines `^    \{"id": "` 387 (= 367 + 20, the Lead's fact); ids holding a space: 0.
- plan.json task lines with a question object: 10 (C7).
- worklist.yaml L-213HOU..L-219HOU: 7 records (lines 214-220).
- forge/budgets.json `forge_code` ceiling null: worklist.py growth is measured, not gated.
Estimates (the Lead runs): open build records after import, about 100 (`python -B forge/tools/worklist.py list --kind build | wc -l` after the dry-run); line references inside plan.json texts that text_check would refuse: unknown (`import-board --dry-run` names them); the session-start bytes after the run (`python -B forge/hooks/session_start.py < /dev/null | wc -c`, at most 9500).
