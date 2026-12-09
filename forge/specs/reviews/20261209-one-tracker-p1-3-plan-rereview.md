# Plan re-review t-9985JGZ: draft r1 (t-9984JGZ plus the Lead's F3 ruling W-476JGZ), one work tracker phases 1-3

Fix diff: git diff e63c738..e844911 of forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (scratchpad tq1-1/fix-r1.diff). Verdict answered: forge/specs/reviews/20261209-one-tracker-p1-3-plan-review.md (t-9983JGZ, findings 1-13). Draft at e844911: 39142 bytes (`wc -c`), under 40,000.

## Verdict lines

- plan r1 (whole): blocker -- failure_class: capability. All 13 findings are fixed or moot. One new defect blocks: the F3 (b) ruling was not carried into place_number's renumber, so one move by her stamps her source on cards she never touched (new finding A). The other new findings are text fixes for the same round.
- finding 1 (`{resolved}` questions, empty lists): fixed -- s2 question cell "text required unless `resolved`" and `{resolved}` alone legal; refs/owner_ids `[]` dropped by import; N3 Writes 2 "Empty lists ... are dropped". Row: test_import_board_world (fixture `question: {"resolved": "r"}`, `ownerIds: []`, "no stored empty list") plus test_new_field_battery. Real data re-measured: L-58, L-59, L-79 hold `resolved` only; 13 cards hold `ownerIds: []`; 0 hold `refs: []` or `milestones: []`.
- finding 2 (milestone group): fixed -- s2 "a `queue: false` kind numbers among its kind"; N2 group_of returns ("kind", K); the cross-kind refusal is added. Row: test_owner_set_moves. The row's expected value is underspecified (new finding D).
- finding 3 (`add --title-ru` callers): fixed -- N1 names the box cli injection (`cli.notitle`), rec_add, the docstring usage lines and the widened owner-set refusal. Re-checked: every test `add` call goes through cli (test_worklist.py::box, line 74) or rec_add/put. No add call exists outside test_worklist.py (grep with a positive control).
- finding 4 (nested texts judged): fixed -- N3 owns words.py::judged_texts recursion (history skipped), with a test_words.py row under `-k judged`, and the readers rows are corrected. The K-g sentence claims less than the walk does (new finding E, non-blocking).
- finding 5 (guard too broad): fixed -- N4 guard placed "right before `save(plan)`". Re-read serve.py::change: answer returns at the answer branch and L priority returns after its subprocess, so only position, milestones and non-L priority reach save. Row: test_change_refused_after_import.
- finding 6 (cmd_repeat state list): fixed -- one STATE_FIELDS for GROUPS["state"], state_fields and cmd_repeat; `carried` red outside done/held (s2, E16). Row: test_new_field_battery ("a repeat of a done record drops carried").
- finding 7 (required fields): fixed -- kind colors given; milestone records get source `session:S`, created, state open, for lead; doc only with a plan source. Re-measured: precode, compare, release have no source (3 of 20). Row: test_import_board_world (`check` green).
- finding 8 (W-469HOU literal): moot -- F3 is ruled (b) by W-476JGZ (forge/owner-words.yaml: kind word, scope forge, words "Нет, пусть двигают"). import-board has no --word anywhere in the nodes; owner-set keeps `--word` (N2 row, E14). Row: test_import_board_world ("an agent `set --milestones` on one then allowed").
- finding 9 (stale base): fixed -- Base line and E9 rewritten; each node is its own PR and the data goes in a separate PR. Re-measured: origin/main 26a5e76 is an ancestor of HEAD, and `git diff --stat origin/main HEAD` over the owned files prints nothing.
- finding 10 (window after N2): fixed -- E15 named and kept short. Process, no row owed.
- finding 11 (I7 sites in board.js): fixed -- six sites named. Re-grepped `area===`: 7 lines = sidebar route link (71, kept) + 80, 134, 259, 301, 319, 409. selectedPhase context and install()'s derivation are deleted. Lead walk in the DoD, no JS row (as before).
- finding 12 (line top rank): fixed -- test_line_top_is_queue_head expects the top's own rank ("a held, not-due rank 1 -> #2").
- finding 13 (battery gaps): fixed -- `when` unknown, `resolved` "", carried malformed or on an open record are in test_new_field_battery.
- F3 ruling applied consistently: blocker -- import, milestone records and the test rows carry agent_source. place_number's renumber still gives every renumbered record the mover's source (finding A).
- one road (Q12) / siblings axis 1: fit_with_fixes -- STATE_FIELDS replaces the three state lists (worklist.py lines 427, 482, 870 are the only literal copies; grep below). card_of's `priority_by`/`release_by` are an OWNER_FIELDS sibling that N6 leaves out (finding F).
- VARIETY: fit -- no factory/ path. An unknown milestone sorts last and check reds it, so nothing defaults silently. The diff does not change this.
- tests (Q5, plan reading): fit_with_fixes -- each fixed finding names its row; finding D.
- class completeness: walked the state-field lists (cmd_repeat, state_fields, GROUPS, record_problems' `need`), the owner-field lists (agent_fields, field_problems, merge_sources, cmd_reseal, merge3, card_of), place_number's sources against W-476JGZ, judged_texts' callers (9 importers of words; only refs.py::words_findings and test_worklist.py's registry row reach it), the doc row against the real sources. Gaps: A, E, F.
- probe: none -- plan gate, no code.

## Findings (new in r1)

A. **The renumber writes her source on cards she never touched (blocks N2).** N2: "no integer gap -> the group renumbered by GAP, each changed record taking the mover's source". Under F3 (b) the imported numbers are agent_source S. Scenario: in "без вехи" (184 cards, import numbers 1024 apart within a group) she drags cards into one slot about ten times, so the gap closes. Her next drop (`owner-set --after --by pane`) renumbers the group, and every changed record gets owner_source.number `pane <ts>`. From then on an agent `set --before/--after` on any of them is refused "set by the owner". That contradicts W-476JGZ ("agents may reorder them until she touches each card": "Нет, пусть двигают"). It is the very thing F3 (c) was rejected for: "a press that never happened". The stated reason, "so check --base stays green", needs this only for records whose number is already hers: worklist.py::base_problems loops `b.get("owner_source")` only, so an agent-sourced record whose number changes stays green. Fix (draft N2, the place_number bullet, blocks): a renumbered record keeps its source road. One holding owner_source.number takes the mover's source (only her move reaches it, since an agent renumber over her number is refused). One holding agent_source keeps agent_source, with history `number renumber by <src>`. Add a row to test_owner_set_moves: her gap-0 move in a group of agent-sourced records gives owner_source to the mover only, and an agent move on a neighbour is then allowed.

B. **N1's add uses N2's group (non-blocking, fix before N1's dispatch).** N1 add: "number = highest in its group + GAP". But groups need milestone_order and group_of, which N2 defines ("add and place_number use it"). An N1 builder has to invent a group rule. Fix: move number-at-add into N2 (N1's add writes no number), or state N1's interim rule.

C. **The doc row regressed to "path under forge/" (non-blocking).** r0 said "relative to forge/". Real plan.json sources: 0 of 349 start with `forge/` (top parts: worklist.yaml 184, specs 127, archive 35, owner-words.yaml 2, board 1). If "under forge/" is read as a prefix check, import refuses or reds every carded record that has a doc. Fix in s2's doc row: "path relative to forge/".

D. **test_owner_set_moves' finding-2 row cannot show "renumbers milestones only" as written (non-blocking).** With m1..m3 placed by add or import (1024 apart), `owner-set m3 --after m1` takes the midpoint 1536 and nothing renumbers. The row kills the old defect (the task stays untouched), but its stated expectation is wrong unless m2 = m1 + 1. Fix: give the numbers (m2 = m1 + 1, so milestones renumber and the task is untouched), or expect the midpoint.

E. **K-g claims less than the walk does (non-blocking).** The walk as specified ("every str reached through dict and list values, skipping top-level history") also reaches owner_source, agent_source, repeats[].source and probe.action. So an `owner-set --word W-n` source on an open record becomes a judged citation. Today this has no effect: 0 nested W/D ids outside history in the store, and 0 nested values in owner-words.yaml (measured). Simulated after the import with the recursive walk in memory: 395 citations, 0 reds, 0 line-ref tokens. Fix: name the extra fields in K-g/I9, or limit the walk to refs and question.

F. **card_of's owner-field flags (non-blocking, N6).** card_of hard-codes `priority_by`/`release_by` (worklist.py::card_of). N6 adds milestones and number to it without `*_by`, so the pane cannot tell her value from an agent's for the two new owner fields. Fix in N6: derive `<f>_by` over OWNER_FIELDS, or say why not.

G. **Small text residues (non-blocking).** F3 still says "Asked with E14's question; one flag serves (a) and (b)". It was asked on its own (W-476JGZ) and ruled with no flag. s2's number row "duplicate: info" does not say "within a group". After the import, the 20 milestone numbers equal the numbers of tasks 0-19, so a global count shows 20 false duplicates.

## Seam and class notes

N2 still owns place_number and add's group, and N5 consumes queue_rank/column_of/question_of/milestone_order unchanged. Fixing A touches only N2's text and one test_owner_set_moves row. E9's door is unchanged in substance.

## Spot-checks

- plan.json: 367 tasks, 20 milestones. Question objects: L-58/L-59/L-79 `['resolved']` only; 7 full (python over forge/board/plan.json). `ownerIds == []`: 13; `refs == []`: 0 (control: refs present on 142).
- Base: `git merge-base --is-ancestor origin/main HEAD` -> 0; `git diff --stat origin/main HEAD -- worklist.py words.py forge/board/ test_worklist.py test_serve.py test_words.py worklist-rows.yaml` -> empty.
- W-476JGZ read through its whole record: kind word, scope forge, open none.
- add callers: grep `"add", *"--kind"` in forge/tests -> 11, all in test_worklist.py; tools: worklist.py's parser only.
- State-field lists: grep of the `reason/commit` and `probe/redecide` pairs -> worklist.py 427, 482, 736-737 (`need`), 870; `"by", *"since"` -> 482, 870 (positive control for the same pattern).
- Importers of words: 9; callers of judged_texts paths outside words.py: refs.py:437, test_worklist.py:646.

## Trail

Read: CLAUDE.md, .claude/agents/critic.md, review t-9983JGZ (whole), draft at e844911 (whole), fix-r1.diff (removed lines), owner-words.yaml W-476JGZ; worklist.py (change_field, agent_fields, cmd_repeat, state_fields, cmd_set, cmd_owner_set, new_record, load_rows, record_problems, base_problems, card_of, GROUPS/MERGE_RULES); words.py (judged_texts, worklist_record_findings, worklist_findings, line_findings, line_refs, registry_findings, check); refs.py::words_findings; serve.py (snapshot, change, save); board.js (grep of area/selectedPhase/resolved); test_worklist.py (box, rec_add, put, add calls).
Scenarios traced: renumber under F3 (b) through base_problems (A); m3 --after m1 with GAP-spaced milestones (D); change() branches against the guard; cmd_repeat with STATE_FIELDS on an imported done card.
Commands (scratchpad t-9985JGZ-1): nested.py, which swaps judged_texts in memory and runs words.check: orig `1011 citations` 0 red, nested `1011 citations` 0 red. sim.py, imported refs/question/owner_ids as open records: `citations 395 reds(open) 0 line-ref tokens 0`. Python shape counts over plan.json, worklist.yaml and owner-words.yaml as quoted. git and grep as listed.
