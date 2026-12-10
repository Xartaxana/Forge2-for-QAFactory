# Code review t-9993JGZ: N2 of the one-tracker draft (w/t-9992JGZ at ddde455, b4beec8..ddde455)

Spec: forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (N2 block, s1 invariants, s2, s4 edges, s6 F4/F8, s7 H); builder dispatch hdr14.txt; owner words W-469HOU, W-470HOU, W-476JGZ, W-477JGZ, W-478JGZ (forge/owner-words.yaml, kind word, scope forge).

## Verdict lines

- N2 diff (worklist.py): fit_with_fixes -- one order, the moves and the five refusals match the N2 block; question_of filters a narrower state than today's board (F1); the in-group order key is spelled four times (F2).
- tests: fit_with_fixes -- every N2 row present with its `expected from`; the renumber of HER record (owner_source takes the mover's source, check --base green) has no row and the written `check --base` cannot fail on it (F3).
- one road: fit -- no language, project or case branch; the only kind branch reads the rows' `queue: false` flag (a data row with a default, F4 on the default).
- factory node: fit -- not a factory node (spec s1: no factory/ path reads the work list); `project differs`/`free agent` not owed.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2 (sort key and "earliest live milestone" twice each); no second reader of the store, no second refusal builder (Refuse), no tokenizer (field_value's split reused).
- CODE QUALITY: fit -- longest new function place() 24 lines, nesting 2; no dead branch, no unread result.
- architecture: fit_with_fixes -- touches I2 (one order) and I3 (her word); producer queue_key, readers build_view, cmd_list, queue_rank walked; the commit names neither I2 nor I3 (F7).
- VARIETY: fit -- an unknown/illegal number sorts +inf after its group (no block, no default value written); a move against an unnumbered predecessor refuses with a door (s1 direction: owner-set errs REFUSED).
- ratchets: no shrink-only row added or raised (diff touches two files only).
- hygiene: line endings kept (LF at base and head, `file` on both).
- class completeness: axis 1 walked -- `ordered` deleted, 0 hits, control `def queue_key` 1; build_view and cmd_list sort by queue_key; topic_candidates keeps newest activity as the N2 block says; same-artifact neighbours: in-group key copies (F2), is_queued default (F4), base_problems' same-word red over every OWNER_FIELD (F5).
- probe: none -- no mutation runner with `--root` exists in forge 2 (forge/tools has none; critic.md: tool none yet); killing power judged by trace in F3.

## Findings

F1. question_of narrows today's state rule. worklist.py:384 returns {text} only when `rec["state"] == "open"`. Today serve.py:81-83 lists a kind-question record for the owner in any state not done/dropped, and serve.py:76-78 applies the closure rule after picking the question. Input: record kind question, for owner, state held (redecide set) -> today on the board; after N5 calls question_of (N5: "questions via question_of, today's closure rule") -> None, gone: an I7 regression, and the object branch (line 382-383) carries no state clause, so the two branches disagree. Surface: state filter of a pure reader; neighbours walked: in_work (same loss), done/dropped (excluded either way, serve keeps its rule). Fix: drop `rec["state"] == "open" and` at worklist.py:384 (N5's closure rule decides), and say so in the docstring at 381. Blocks merge: no -- fix in the fix round before merge.

F2. One in-group order spelled four times, earliest milestone twice (axis 1). `(num_of(r), idnum(r), str(r["id"]))` at worklist.py:334, 342 (tail of queue_key), 390, 425; "earliest live milestone" at 340-341 (index) and 362-363 (key). place_number's neighbour slot is right only while 390 equals the shown order (342): a tie-break changed in one copy lands a move one slot off with no red. Fix: one `in_group_key(r)` used at 334, 342, 390, 425, and one `earliest(rec, order)` (key or None) used by queue_key (`order.index(k)` or len(order)) and group_of. Blocks merge: no -- fix before merge.

F3. Test cannot fail on the owner-renumber branch. worklist.py:415-416 hands the mover's source to a renumbered record already holding owner_source.number; without it base_problems (worklist.py:1125: `mine == was and value changed`) goes red. test_owner_set_moves:178 pops owner_source from a, b, c before `repo(box)`, so the base holds no owner source and `check --base HEAD` (line 184) is green with 415-416 deleted; test_milestone_move_renumbers_no_task renumbers agent-sourced m2 only. The agent-renumber refusal (408-410) has no row either. Fix (one edit, no new world): at test_worklist.py:178 leave c with `owner_source={"number": "pane 2026-12-09T00:00:00Z"}` and no agent_source.number; after the gap-0 move assert `recs[c]["owner_source"]["number"] == recs[b]["owner_source"]["number"]` and keep the `check --base HEAD` assert (now load-bearing); then one agent `set` that needs a renumber touching c (e.g. a hand gap-0 between a and c, `--session s set x --after a`) -> code 2, "a renumber would move it", file bytes unchanged. Blocks merge: no -- fix before merge.

F4. A hard-coded second copy of the rows' queue flag. worklist.py:347 `if rows else {"milestone"}` (deviation 1). All in-tree callers pass rows; N5 is specced to call `queue_rank(records)` and loads rows anyway. Scenario: rows gain a second `queue: false` kind -> serve's rank (no rows) counts it, `list` (rows) does not -> two ranks, against W-478JGZ and N5's DoD "list shows the same rank". Fix proposed: rows required in is_queued, group_of, queue_rank (worklist.py:345, 351, 358), tests pass `load_rows`; the N5 line then reads `queue_rank(records, rows)`. Signature is the Lead's call (N2 block fixes `queue_rank(records)`). Blocks merge: no.

F5. `--word` road: a repeated word turns `check --base` red. set_number writes src = W-n into a renumbered her-record (416) and change_field into the mover; if the base already held owner_source.number == W-n (an earlier commit under the same word, the E14 road "`owner-set <m> --after <m> --word W-<n>`" split over two commits), then mine == was and the number changed -> worklist.py:1125 red "the owner's value changed without her". The pane road is immune (`pane <ts>` is unique). Same class, pre-existing, same function: priority/release/milestones under one word twice. Error direction is RED (loud), so not blocking. Proposal: base_problems accepts the change when the head history holds an entry absent from the base with `field == f` and a note ending `by <mine>`; or a node with an executor. The Lead's call.

F6. (spec, for the Lead) E15 holds only until the first add. give_number (worklist.py:420-427) numbers every new record (GAP, 2048, ...) while the old records stay unnumbered and sort +inf, so after N2 merges each new add jumps ahead of every old record and `line`'s top is the newest add, not "the oldest open record" as E15 says. Consistent with s2 ("absent: after its group's numbered"); the window is N2..N3. Fix: one E15 sentence in the draft. failure_class spec; blocks: no.

F7. The commit body names effects, not invariant ids. ddde455's body names no I2/I3 though the diff touches both. Fix: the fix-round commit names `invariants: I2, I3`. Blocks: no.

## Deviations (opinions; acceptance is the Lead's)

1. queue_rank(records, rows=None): compatible with the specced call, but the None default is F4's second copy; prefer rows required.
2. F8 composition left to N5, writer takes --milestones literally: agree. N5 already says board.js sends "milestones (s7)" in one argv, and a writer composing keys would second-guess her literal word. Caveat: the refusal hint "pass --milestones <their earliest> too" (worklist.py:446, the spec's own template) drops later keys of a multi-key card, against s7 H ([m1, m3] into m2 -> s7 gives [m2, m3], the hint gives [m2]). Optional fix: one pure s7 composer in worklist.py feeding the hint, which serve.py could call instead of a JS copy (N5's scope, the Lead's call).
3. Move after an unnumbered record refused: agree, the safe direction (s1: never guessing a place). Traced: `--before` the first unnumbered record still lands right after the numbered ones (lo + GAP), so a door exists; reachable mostly in the E15 window.
4. Mirror text for a milestone neighbour: agree. The loop at 443-445 checks both directions; the text claims no more than the body checks.
5. question_of requires for == owner: agree (serve.py:76, 81 today). The state clause beside it is F1.
6. Hint prints `--milestones none`: agree. field_value takes `none`, and N5 maps `Без вехи` to none.

## Rulings traced

- W-476JGZ ("Нет, пусть двигают"): gap-0 trace a=10, c=11, b=20, `owner-set b --after a`: mid 10 is not inside (10, 11), so renumber gives a 1024, b 2048, c 3072. b gets `pane <ts>` through change_field; a and c get a history entry only and keep agent_source (no source written, 412-414). Her source is handed only to cards that already held one (416). An agent move on her number is refused (447-448), and so is an agent renumber touching one (408-410, checked before any write). Agents still move agent-numbered cards (test line 185). Gaps: F3 and F5.
- W-477JGZ ("Менять и фазу"): cmd_owner_set applies OWNER_FIELDS first (milestones), then place() reads the NEW group (441), then one save(). Both sources are src (test asserts owner_source milestones == number). A refused group mismatch leaves the bytes unchanged (test loop). An earlier-group drop leaves the old group because the group is recomputed from the new keys. Composition belongs to N5 (deviation 2).
- W-478JGZ ("Одна общая"): queue_rank (351-355) ranks every non-closed queue-kind record by queue_key in one sequence, with no area cut. The test asserts the rank order equals `list` order.
- W-469HOU/W-470HOU: queue_key = (earliest live milestone, number, idnum, id), with no priority, repeat, date or activity. The test's P3 and nine repeats move nothing, and a loose card sorts last despite the lowest number.

## Seam and class notes

- N5 consumes queue_rank, column_of, question_of and milestone_order. Keep their names; F1 and F4 change a clause and possibly a parameter, so the Lead mirrors F4 in the N5 line.
- N3 writes numbers by (i+1)*GAP. place_number already accepts any legal ints, and duplicate numbers are info only (duplicate_numbers, 1161-1167).
- known_milestones (not dropped) and milestone_order (not closed) differ on purpose (s2 and N5 both say so). A task on a done milestone sorts in "no milestone" (E4). This is not a finding.

## Spot-checks

- Mechanical layer (Lead's run): 180 passed. My control re-run in the same tree gave 180 passed in 11.66s, and the tree was clean before and after.
- `ordered` gone: grep -rniE "def ordered|ordered\(" --include=*.py forge gave 0 lines; the same-shape control `def queue_key` gave 1 (worklist.py:337).
- column_of equals board.js:53-55 (read with Read/sed). I walked the 13 parametrized rows by hand: all match.
- Kind flag: forge/worklist-rows.yaml:9 `"queue": false` on milestone only (grep "queue" gave 1 kind row), so F4 has no failure today.
- No other caller of the changed functions outside worklist.py: grep `worklist\.\w*(` found ids_of and load_rows only.
- Builder `similar:`/`friction:` lines: not in my dispatch, so not checked.

## Trail

- Read: hdr15.txt, hdr14.txt, n2.diff whole; the draft at lines 21-60, 100-118, 147-192, 234-256 (sed); owner-words.yaml rows W-469HOU, W-470HOU, W-476JGZ to W-478JGZ.
- Read in worklist.py at ddde455: constants 40-70, find/idnum 300-325, 454-535 (hist, change_field, field_value, agent_fields), 680-862 (cmd_add, cmd_set, cmd_owner_set), 907-935, 1001-1010, 1087-1130 (record_problems, base_problems).
- Read elsewhere: serve.py:72-86, board.js install (grep), words.py CLOSED (73), forge/siblings.md axis 1, and test_worklist.py rows 129-230 and 987.
- Ran: `git status --porcelain` (empty), `git log -1 --format=%B ddde455`, `git diff --stat b4beec8 ddde455` (2 files, +243/-34), and `python -B -m pytest forge/tests/test_worklist.py -q` -> `180 passed in 11.66s`.
- Scenarios traced: gap-0, midpoint, before first, after last, milestone renumber with a task at 1024, cross-group with --milestones, the five refusals plus the mirror, an unnumbered predecessor, the same-word base check (F5), add in the E15 window (F6), and a held kind-question (F1).
