# Code review t-10005JGZ: N6 (w/t-10003JGZ at a72cf44)

Spec: node N6 of forge/specs/drafts/20261209-one-tracker-p1-3-draft.md (N6 block, I2, I6, E8, E13); builder dispatch hdr25. Diff 2d1b75a..a72cf44, forge/tools/worklist.py and forge/tests/test_worklist.py, +68/-11.

## Verdict lines

- worklist.py N6 (cmd_list, line_of, card_of, queue_fields, list_header, list_item): fit_with_fixes -- every N6 line holds (empirical run on a scratch import below); F3 is a small display defect at the 200 edge.
- tests: fit_with_fixes -- the three rows the spec names exist and pass; the spec's "agent after set" row is missing (F1), so a field-presence mutant of `<f>_by` survives; global rank under a filter is not checked in `list` (F2).
- pane reader forge/mods/worklist (register.tsx, types/index.d.ts): fit -- every field it reads is still in `view --json` (Spot-check 3); the new card fields are inert there (React `key={r.id}` reads no card field `key`).
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `card_of(|queue_rank(|milestone_order(|earliest(` over worklist.py and forge/board/*.py (positive control: the definitions and the old callers at 365, 985, 1350 hit); list, line and view reach queue_key and queue_rank, with no second order and no second rank. The final `[:197] + "..."` in line_of comes before work_text's `first[:200]`. It is a contract of the tool's own output, not a second clipping helper.
- CODE QUALITY: fit_with_fixes -- F3, F4, F5; no new function is over 60 lines or nested more than 3 levels deep (the largest, line_of, is 15 lines).
- one road: fit -- no branch on a language, project or case; a forge tool.
- factory node: fit -- not a factory node (draft section 1: `variety: none -- a forge tool`, no factory/ path).
- VARIETY: fit -- unknown or dropped milestone key -> `earliest` gives None -> `no milestone` / `-` (E4); non-list milestones -> `[]`; a closed record -> rank `-`. No block, no silent loss. A visible card always has a rank because `visible ⊂ non-closed queued = queue_rank's set` (held is not in words.CLOSED = ('done', 'dropped')), so `#None` cannot print.
- architecture: fit -- commit names I6 and I2 (and W-478JGZ). read_store, the one reader (AR-13 in session_start's docstring), is not touched. N5's signatures (queue_rank, column_of, question_of, milestone_order) are unchanged.
- seams: fit -- additive. card_of gains two trailing parameters; its only caller is build_view (worklist.py:1099). session_start.py is not edited.
- ratchets: no shrink-only row added or raised (the diff holds two files, no ratchet data).
- class completeness: axis 1 (one road for one action) walked: list, line and view each sort by queue_key and rank by queue_rank (worklist.py:1094-1099, 1157-1170); line goes through build_view. Neighbour in the artifact: `view` text (forge/board/answers.py::print_view) shows no rank or milestone. N6 does not ask for that, and it keeps queue order (I2): not a finding. Stale prose analog outside the owns: the B11 card in forge/specs/20261125-forge2-light-factory-spec-part4b-3.md still gives the line form `<priority|x repeats|re-decide>` and the old priority ORDER. Proposed node: "B11 card prose follows N2/N6 (ORDER, line form)", owner Lead (the plan's README/prose node, or a new one).
- probe: none -- no mutation runner with `--root` exists in forge 2 (tool: none yet; `ls forge/tools | grep -i "mutat|probe"` returned nothing). Killing power was judged by tracing instead (F1, F2).
- similar/friction: the builder's report lines are not in my header, so I could not check them.
- CRLF: both files are LF, 0 CR at a72cf44 (`grep -c $'\r'`).

## Findings

F1. forge/tests/test_worklist.py:177-183 (test_list_card_owner_flags) -- fix in this round, does not block on its own. The spec row says "`milestones_by` owner after owner-set, agent after set". The test checks `agent` only on a record with no milestones (`a = box.add("a")`, line 179). A mutant `"owner" if r.get(f) is not None else "agent"` would therefore pass every row: no milestones -> agent, and after owner-set milestones are present -> owner. test_for_groups_and_view_keys:416 does not catch it either, because its record has no priority. Fix: add `box.add("m", "--key", "m2", kind="milestone", topic="milestones")` and `a = box.add("a", "--milestones", "m1")` (an agent-set field); assert `("agent", "m1")` for `(milestones_by, milestone)`; then `owner-set a --milestones m2 --by pane` and assert `("owner", "m2", 1, "agent")`.

F2. forge/tests/test_worklist.py:156-165 -- fix in this round, does not block on its own. W-478JGZ says the rank is global, not counted among the shown records. Default `list` shows every non-closed record, which is exactly queue_rank's set, so a mutant that numbers the printed lines (1, 2, 3) passes both asserts. Fix: one line after 164, `assert box("list", "--grep", "loose")[1].splitlines() == want[4:]` (the rank must be 3, not 1). It reuses the same world and needs no new one.

F3. forge/tools/worklist.py:1119 -- fix before merge, low. SURFACE: line_of's room arithmetic at the 200 edge. When `200 - len(head) - len(lead)` is 1, 2 or 3, the text becomes `"..."` (3 characters), which overflows. The final cut then eats the lead. Witness (pure function, Trail 3): room 1 -> `...kkkk #2 P...`, room 2 -> `...kkk #2 P1...`; the priority `P1` shows as `P...`. Neighbours walked: room <= 0 (lead kept and rstripped, correct), a long release error in the head (head is at most about 160 because the error is clipped at 60, so the id always survives; correct), text shorter than room (correct). Fix: `if room > 3` in place of `room > 0`, so a room too small for any text keeps the lead whole.

F4. forge/tools/worklist.py:1143-1144, 1159 -- fix before merge, low (lying names). `list_header(key, rows_by_key)`: in this file `rows` means load_rows' result, but this parameter holds milestone records. Likewise `titles` (1159) holds records, not titles. Fix: rename both to `milestones_by_key`.

F5. forge/tools/worklist.py:1051 -- fix before merge, low (dead defaults). `card_of(..., rank=None, order=())`: the one caller (1099) always passes both. A future caller that forgets them would silently get `milestone: None` and `rank: None` (`#None` in line). Fix: make `rank` and `order` required positionals.

## Builder deviations

- D1 line_of drops the `re-decide` / `Nx repeats` label: fit. It is N6's own form (`<priority|->`). W-470HOU took repeats and dates out of the order. The head keeps `N to re-decide`, and the per-record ` re-decide` mark stays in `view` text (answers.py:48). Grep `x repeats|re-decide|; top:` outside archive and specs found no live reader of the old marker. Positive control: the same grep hits answers.py:48 and the archived t-2103 review. The stale B11 card prose is in class completeness above.
- D2 hard 200-character cut on the whole line: fit. The old code could pass 200 (a negative room still appended `...`). The new cut keeps I6 for every `line` reader, and the id always survives (head at most about 160). It differs from work_text's `[:200]` only by the visible `...` marker, so dropping the cut would be an equivalent mutant for session start. A row for it is optional, not owed. F3 fixes its one bad edge.
- D3 listed_ids skips `==` header lines: fit. It is a test helper following the new item form (`split()[1]` is the id). A header starts with `==`, and an item starts with a rank or `-`, so the two cannot collide. All the old callers still pass (187 passed).

## Seam and class notes

N5 (serve.py, board.js) reads queue_rank, column_of, question_of and milestone_order, which are unchanged. The pane types (index.d.ts) list none of the new fields. That is correct for "inert in the pane" and outside these owns.

## Spot-checks

1. List order and global rank on a real store, read-only, in the worktree: `list` -> `== no milestone`, then `1 L-1 ...`, `3 L-5 held ...`. `list --for architect` -> `60 L-148`, `66 L-171JGZ`, so the global rank holds under a filter. `list --all` closed lines start with `- `.
2. Scratch import (git archive a72cf44 into scratchpad/t-10005JGZ-1, its own git init; never the real store): import-board -> `cards 367 ... milestones 20`. Headers come in timeline order, precode ... phase-15, then `== no milestone` last (20 headers + 1). Line is 191 characters: `...; top: L-240YFO precode #1 - Пройти ручные...`. This matches the builder's `L-240SKI precode #1`, 192 characters; the session tag differs. I did not re-measure the session start bytes. Consistency check: work_text clips at 200 both before and after, so a 1-byte change (8075 -> 8076) is consistent; `estimate, not verified`.
3. Pane fields: on the scratch import, `view --json` had none of id, kind_label, state, by, due, release_passed, text, priority, priority_by, owner_source missing from any card (`missing []`). Counts, groups key/label/records, release_error and empty are unchanged in build_view. Card keys now include milestone, milestones, milestones_by, number, number_by, rank, title_ru, feature, stage, key, and priority_by/release_by keep their old values.
4. CI: `gh run list --branch w/t-10003JGZ` printed nothing (the branch is not pushed), so I have no CI result to read; the ratchets stay with the batch.

## Trail

- Read: hdr27.txt, hdr25.txt, n6.diff (whole); draft sections 0-1, N6, section 4 (E1-E16); worklist.py 330-375, 1020-1172; session_start.py 584-600, 625-640; answers.py 1-53; register.tsx 130-185 and greps; index.d.ts (whole); test_worklist.py 150-183, 405-418; siblings.md axis 1; part4b-3 B11 (grep hit).
- `git status --porcelain` (wt): empty before and after the runs.
- `python -B -m pytest forge/tests/test_worklist.py -q` -> `187 passed in 12.45s`; `python -B -m pytest forge/tests/test_hooks.py -q -k work_list` -> `5 passed, 329 deselected in 1.33s`.
- line_of pure checks (inline python): `200 '...kk #2 P1 ttt...'`; long release error `200 '...eee; top: L-240SKI kkk...'`; no milestone `115 '...; top: L-240SKI no milestone #2 - short'`; room 1..5 -> `'kkkk #2 P...'`, `'kkk #2 P1...'`, `'kk #2 P1 ...'`, `'k #2 P1 t...'`, `' #2 P1 tt...'` (all 200).
- Scratch: `import-board` -> `cards 367: updated 212, created 155; records without card 7 (...); milestones 20; column parity 367/367`; `line` -> `191: work list: 203 open (P1 9, P2 5, P3 2), ...; top: L-240YFO precode #1 - ...`; list.txt 230 lines, `== no milestone` at line 173. A BrokenPipeError came from my `| head`, not from the tool.
