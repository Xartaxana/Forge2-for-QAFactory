# Code review t-9997JGZ: N3 `worklist.py import-board` + nested judged_texts (w/t-9996JGZ at 9ceb2e8)

Spec: node N3 of forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (N3 block, section 2, I1/I3/I8/I9, K-f, K-g, E1-E4, E9, E15); builder dispatch hdr18; ruling F3 (b) W-476JGZ.

## Verdict lines

- import-board (worklist.py): blocker -- two blocking findings: milestone records skip record_problems (F1), and the import overwrites a field the owner set (F2). failure_class: capability.
- judged_texts nested walk (words.py): fit -- one walk, top-level history skipped, all three callers use it; 0 new reds on the imported scratch store.
- tests: fit_with_fixes -- the rows named in the N3 block exist and are green; F1 and F2 have no row; the dirty-plan row skips exit code and bytes (F7).
- DUPLICATION AND CONSISTENCY: fit -- none found. Grepped `def (walk|strings|iter_str|texts_of|all_str)` and `yield from walk` over forge/tools, hooks and board (one hit, the new walk); `def git(` and `status --porcelain` (plan_sha reuses worklist.py::git); plan readers in serve.py and check_coverage.py (none reusable). Fixes F1 and F2 should REUSE cmd_check's per-record loop and base_problems, not add a judge.
- CODE QUALITY: fit -- longest new function cmd_import_board is 24 lines; nesting at most 3; no copy-paste. The `sha or "0000000"` placeholder is live (it lets causes be collected when git fails), not dead.
- ONE ROAD: fit -- no language, project or case branch. The command is a worklist.py subcommand with one save under `locked`; owner fields go through change_field.
- factory node: n/a -- not a factory node (draft section 1: no factory/ path).
- VARIETY: fit_with_fixes -- an unknown raw plan state silently becomes `open` (F3, non-blocking: none in today's data).
- class completeness: axis 1 (one writer, one walk) walked: import-board in worklist.py, one save; judged_texts the one walk for worklist_record_findings, registry_findings, line_refs (-> refs.py::words_findings). F1 surface (records the import writes without the record judge): walked task records (judged), milestone records (NOT judged), records with no card (number only, not judged). F2 surface (owner fields the import writes): milestones and number on task records (overwrite), number on records with no card (same overwrite, worklist.py:975), number on new milestone records (fresh, safe); priority and release are never written.
- ratchet rows: none added or raised (the diff touches 4 files, no ratchet data).
- probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet; `ls forge/tools | grep -iE 'mutat|probe'` empty).

## Findings

1. BLOCKING (F1) -- milestone records are never judged. worklist.py:1005 runs record_problems only over `done` (task records); the 20 milestone records built at worklist.py:965-970 and the records with no card renumbered at :975 are not judged. So the builder's deviation line "record_problems run on every touched record" is false. Probe on the scratch copy (plan patched in memory, dry run): a milestone title of 501 characters -> exit 0, then `L-220TTW: title_ru is 501 characters`; milestone `source: forge/x.md` -> exit 0, then `doc 'forge/x.md' is not relative to forge/`; a milestone note with a newline -> exit 0, then `note_ru holds a newline`. Control: a task title of 501 is refused. The command runs once, so this writes a store that check reds, and a re-run is refused. A milestone id with a space is caught only when some task cites it. Today's plan passes (0 problems over all records after the dry run), so nothing breaks now; the code path is still wrong.
   Fix (worklist.py:1005): judge every record of `data`, as cmd_check does (worklist.py:1340) and cmd_reseal does (:1368): `causes += ["%s: %s" % (r.get("key", r["id"]), p) for r in data["records"] for p in record_problems(r, rows, root, data["records"])]`. Name by key so a milestone or old card id appears in the cause. Add a refusal-table row: milestone title 501 -> `title_ru is 501`. Blocks merge.

2. BLOCKING (F2) -- her word is overwritten (I3). import_card calls `change_field(..., False, ...)` for milestones and number (worklist.py:958-959), and so does the loop over records with no card (:975). change_field pops `owner_source[f]` and writes agent_source S, with no refusal. Probe (in memory, scratch store): L-19 given `owner_source.number = "pane 2026-12-09T10:00:00Z"`, number 5 (what `owner-set L-19 --before X --by pane` writes after N2 merges, inside E15's window). Import: exit 0, number 24576, owner_source gone, agent_source.number `t-9997JGZ`. CI's `worklist check --base` would red the data PR only after the one-shot write. The spec is silent on a field she already set, so the builder's choice must go the safe way, as agent_fields does (worklist.py:534-536, "set by the owner ... her word, then owner-set").
   Fix (cmd_import_board, after import_plan): keep `base = copy.deepcopy(data)` before import_plan and add `causes += base_problems(data, base)`. This reuses the existing judge (worklist.py:1266), which names "<id>: the owner's value changed without her (number 5 -> 24576)". Add a row: a record with an owner-set number -> refused, bytes unchanged. Whether the door is "refuse" or "keep hers and skip" is the Lead's call; refusing is the spec's direction. Blocks merge.

3. Non-blocking (F3, VARIETY) -- worklist.py:932 `.get(raw, {"state": "open"})`: a card state of `"blocked"` or `"Done"` becomes open + idea, and the parity line still counts it equal, because column_of reads it as idea too. shape_causes (:906) checks only that state is a str. Fix: one tuple of the map's raw states (done, held, dropped, in_work, planned, specified, None), read by import_state and refused in shape_causes as `task #i: state 'x' is none of ...`. Today's data has only known states (measured below).

4. Non-blocking (F4, deviation "carried literal whatever --plan") -- with `--plan other.json`, `carried` and the history note say `forge/board/plan.json@<sha of other.json>`, which names bytes that were never read. Fix (cmd_import_board): on a real run with `rel != PLAN_REL`, add the cause `carried names forge/board/plan.json only: --plan is for --dry-run`. The `nope.json` row keeps passing.

5. Non-blocking (F5) -- "naming ALL causes": once any shape cause appears (:1000-1001), the per-card causes (feature, milestone, text) are not collected. Either judge the cards that pass shape (skip the bad ones in import_plan), or state in the refusal head that card checks wait for shape. Lead's choice.

6. Non-blocking (F6) -- the once refusal (:995) does not name the record it found. Append the first ids or keys (e.g. `L-220TTW (precode)`), so a stray `add --key` before the run is found without a grep.

7. Non-blocking (F7, tests) -- test_worklist.py:1072-1075: the dirty-plan check asserts only the message, not exit 2 and unchanged store bytes, which every other row checks. The 501/1501 row asserts the title cause only, not the note cause. Move the dirty case into the table, or assert `(code, bytes)` there.

8. Non-blocking (F8) -- the commit names I1, I3, I8, I9 but no frame row. I1 restates AR-14 (one writer per store, as forge drafts apply it: forge/specs/20261201-w211-hung-process-draft.md). Name `AR-14 (as I1)` in the fix-round commit.

## Deviation opinions

- carried sha = the last commit writing plan.json, 12 hex: agree. With the dirty refusal, that commit's plan.json equals the bytes read; 12 hex fits CARRIED_RE's 7-40.
- carried literal whatever --plan: disagree as it stands; F4.
- --dry-run takes no lock: agree. It writes nothing; save is os.replace, so the read is whole. Note: a dry run also skips locked's linked-worktree and merge-block refusals, so its green does not promise the real run passes in that checkout (N4's run happens in the main checkout).
- record_problems on every touched record: false as written (F1). The fix makes it true.
- L record keeps its state, and stage comes from the map applied to that state: agree. All 146 plan states sit on non-L cards; L cards carry none, and serve.py::snapshot shows the store state for L cards, so this is the only column-keeping reading. Parity 367/367 confirms it.
- already-imported fires on any milestone record or any key: agree. It is the spec's text ("a key or a milestone record"); F6 only names the hit.
- change_field gained `note`: agree. The new argument defaults, so the 5 existing callers are unchanged and there is still one road; the note is the spec's `imported from forge/board/plan.json@<sha>`.

## Seam and class notes

- N4/N5 seams: PLAN_REL and CARRIED_PREFIX are new constants beside CARRIED_RE (:60). N4's guard and N5 should read them rather than spell the path again.
- I8 holds for L cards only (the question object is deep-copied; the id is unchanged). A question on a non-L card would change its key. Measured: all 10 questions sit on L cards (L-141, L-46, L-57, L-58, L-59, L-79, L-99, L-109, L-110, L-111), so no node is needed for this one-shot.
- Created records store `repeats: []`. That is new_record's own form (worklist.py:689), the same as every `add`; check is green, so this is not the spec's empty-list case.

## Spot-checks

- Builder parity reproduced on a scratch clone at 9ceb2e8 with main's store and plan.json committed: `cards 367: updated 212, created 155; records without card 7 (L-213HOU, L-214JGZ, ... L-219HOU); milestones 20; column parity 367/367`, exit 0, store sha256 unchanged.
- Traces (in memory, after the dry run, nothing saved):
  - L-141 (L card, question; store state done): question verbatim, milestones [precode], number 15360, history note `imported from forge/board/plan.json@df687204d291`.
  - L-58 (`{resolved}` only): imports; record_problems green.
  - L-19 (two milestones): [precode, phase-1]; agent_source keeps priority and adds milestones and number = S.
  - C0-2 (non-L) -> L-248TTW: kind/topic build, key C0-2, text = title, source session:S, for lead, stage idea, owner_ids [W-107], three milestones.
  - Milestones: number 1024.., doc only where a source exists, agent_source.number S.
  - The 7 records with no card are numbered 376832.. (368*1024 on).
  - record_problems over all 394 records (219 + 155 created + 20 milestones): 0. duplicate_numbers: none. Stored empty lists: only `repeats`.
- Words: worklist_record_findings reds after the import = 3 = before (W-476..478JGZ, land with PR 74). Registry nested values: 0 records of 504 hold a dict or list (registry effect nil).
- Plan data: raw states = {specified, planned, in_work, done, dropped, held, None}, all on non-L cards; 13 `ownerIds: []`, dropped. Store fields import overwrites on L records (title_ru, note_ru, feature, question, doc, refs, owner_ids): 0 present on main's store. Positive control: priority on 73 records.
- Negative "no runner": `ls forge/tools | grep -iE 'mutat|probe'` empty. Control: `ls forge/tools | grep -i worklist` printed worklist.py.

## Trail

- Read: hdr19, hdr18, .claude/agents/critic.md, the diff (355 lines), draft sections 0-4 and 6-7. worklist.py functions at lines 186-253, 315-400, 466-545, 684-690, 878-1012, 1153-1360. words.py functions at 285-350, 423-440, 480-520. serve.py snapshot (60-90), board.js install, refs.py::words_findings, ci-jobs.json worklist row.
- `python -B -m pytest forge/tests/test_worklist.py -q -k import_board` -> `3 passed, 180 deselected in 1.82s`. `... test_words.py -q -k judged` -> `7 passed, 87 deselected in 0.43s`. `git status --porcelain` in the worktree: empty, before and after.
- Scratch: /tmp/claude-0/s/162320899550/scratchpad/t-9997JGZ-1/repo (clone at 9ceb2e8 + main store commit c9a72ae). Dry run output: ../dry.txt (368 lines). Scripts: py/trace.py (traces, all-record judge, words), py/ms.py (F1 probes: exit 0 x3, control refused), py/own.py (F2: `exit 0 after: 24576 None {... 'number': 't-9997JGZ'}`). No import-board run without --dry-run anywhere.
- CI: branch has no upstream (`git rev-parse @{u}`: no upstream configured), so there is no CI run to read.
- CRLF: 0 CR in all 4 files before and after.
