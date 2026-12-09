# Code re-review t-9999JGZ: N3 fix round (w/t-9998JGZ, 9ceb2e8..fa632b7)

Answers: forge/specs/reviews/20261209-t-9996JGZ-n3-code-review.md (t-9997JGZ). Dispatch: hdr21. Scope: the fix diff only (2 files, +32/-6).

## Verdict lines

- import-board fix round (worklist.py): fit_with_fixes -- F1 and F2 fixed, F3, F4, F5, F6 and F8 fixed, F7 partly fixed; no blocking finding, 2 non-blocking test fixes (R1, R2).
- F1 (milestone records not judged): fit -- fixed. worklist.py cmd_import_board now runs record_problems over every record in `data` (milestones, created, updated, records with no card, untouched), named by key. That is cmd_check's per-record road. Rows: milestone title 501 -> `m1: title_ru is 501`, milestone note newline -> `m1: note_ru holds a newline`, both checked for exit 2 and unchanged bytes.
- F2 (her word overwritten): fit -- fixed. `base = copy.deepcopy(data)` is taken before import_plan, then `causes += base_problems(data, base)`. That is the judge CI's `check --base` runs (base_check). It covers both write paths: change_field popping owner_source (number, milestones, records with no card), and a plain `rec.update` of a field she set (her owner_source stays, the value changes, so the `mine == was` arm fires). Row test_import_board_refuses_her_number: `owner-set b --before a --by pane` -> exit 2, `the owner's value changed without her (number`, bytes unchanged. Refusing rather than keeping hers is still the Lead's choice (as the first verdict said).
- F3 (VARIETY, unknown raw state): fit -- fixed. RAW_STATES is one tuple next to import_state. shape_causes refuses `task #i: state 'x' is none of ...` and the import builder does not run. The row uses `blocked`.
- F4 (carried literal with --plan): fit -- fixed. A real run with `rel != PLAN_REL` is refused. The row uses `--plan forge/board/plan.json.copy`. The comparison is exact: a real run with `./forge/board/plan.json` is refused, which is the safe direction. The `nope.json` row still passes.
- F5 (all causes): fit -- fixed by the second option the first verdict offered. The refusal head now says `(card checks wait until the plan's shape is right)`.
- F6 (once refusal names the hit): fit -- fixed. It lists up to 5 `id (key|milestone)`. The row asserts `(m1)`.
- F7 (tests): fit_with_fixes -- the dirty-plan row now asserts `(2, message, bytes)`. The 501/1501 row still asserts only the title cause (R1).
- F8 (frame row): fit -- the commit says `invariants: AR-14 (as I1), I3, I8, I9`.
- tests: fit_with_fixes -- R1, R2. Expected values come from the draft's N3/I3 and the first verdict, and each row is tagged with its source. No duplicate row. Each new row would have failed on 9ceb2e8: the first review measured exit 0 for these exact probes (py/ms.py and py/own.py, t-9997JGZ trail).
- DUPLICATION AND CONSISTENCY: fit -- none found. The fix reuses record_problems and base_problems and adds no new judge. Grepped `def (base_problems|record_problems)` in worklist.py: one each. RAW_STATES sits beside import_state's map. Its keys match the map plus the three states that map to open.
- CODE QUALITY: fit -- cmd_import_board grew to about 30 lines, nesting is unchanged at 2 levels, no dead branch, every new result is read.
- ONE ROAD: fit -- no language, project or case branch. The import still saves once, under `locked`.
- factory node: n/a -- no factory/ path.
- VARIETY: fit -- an unknown raw state is refused by name, with no silent default. Today's plan has none: the dry run on main's data is green (spot-checks).
- class completeness: axis 1 (the import judges by cmd_check's road). Walked every record kind the import writes: task records updated, build records created, milestone records, records with no card renumbered, untouched records. All now go through record_problems. Walked every field write of her word: change_field (number, milestones) and plain update (title_ru, note_ru, feature, doc, refs, owner_ids, question, stage). base_problems covers both. Neighbour of F3: milestone states are not read by the import (new_record's default), so no map is needed there.
- ratchet rows: none added or raised.
- new defect: none blocking. R2 is a test-cost finding.
- probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet). The red-before evidence for the rows is the first review's measured probes on 9ceb2e8.

## Findings

1. Non-blocking (R1, the rest of F7) -- forge/tests/test_worklist.py:1064: the row `title="я"*501, note="n"*1501` still asserts only `title_ru is 501 characters`. If the note cause were lost, the row would stay green. Fix: assert the note cause too (`over 1500`, the add table's text at :928), or split the row in two.
2. Non-blocking (R2, test cost) -- forge/tests/test_worklist.py:1072-1074: every one of the 13 refusal rows copies plan.json and runs `git add -A` and `git commit`, only so that the one `--plan plan.json.copy` row finds a committed file. That is 26 extra git subprocesses. test_import_board_refusals now takes 2.53 s (the slowest row in the file; see the trail). Fix: do the copy and commit once, inside that one row or just before the loop. publish's own `add -A` then commits the copy, which is what the line's comment already says.

## Seam and class notes

- N4/N5 seam: unchanged. RAW_STATES is a new constant beside PLAN_REL and CARRIED_PREFIX. Readers outside worklist.py: none yet.
- With the F2 refusal, any number she sets with `owner-set` before N3's one-shot run blocks the import until the Lead decides. The refusal names the record and both values, so the case is visible, not silent.

## Spot-checks

- Builder's parity, reproduced on my own scratch clone at fa632b7 with origin/main's forge/worklist.yaml committed (plan.json at df68720): `--dry-run` exit 0, `cards 367: updated 212, created 155; records without card 7 (L-213HOU, ... L-219HOU); milestones 20; column parity 367/367`; store sha256 `OK` after. So record_problems over all 394 records and base_problems give 0 causes on real data, and the new judges add no false refusal.
- Traced base_problems (worklist.py base_problems) over the F2 row: owner-set writes owner_source.number, import_card's change_field(..., False, ...) pops it, so `mine is None` and the cause is named. Positive control: the row is green with exit 2.
- CRLF: 0 CR in both files and in the diff. Commit message: 0 Cyrillic characters (python count).

## Trail

- Read: hdr21, the first verdict, the fix diff (97 lines), worklist.py shape_causes through cmd_import_board, record_problems, base_problems, base_check, cmd_check; test_worklist.py publish, import_world, the import rows.
- `python -B -m pytest forge/tests/test_worklist.py -q --durations=5` in /home/user/wt/t-9998JGZ -> `184 passed in 13.43s`; slowest `2.53s call test_import_board_refusals`. `git status --porcelain` was empty before and after.
- Scratch: /tmp/claude-0/s/162320899550/scratchpad/t-9999JGZ-1/repo (my clone). Dry-run output is in ../dry.txt. No import-board run without `--dry-run` anywhere.
- CI: the branch was not pushed by the builder, so there was no CI run to read.
