# Build report: spend page, node N2 (t-11574ZSB, L-739ZSB)

Branch `w/t-11574ZSB`, commits `9b6fa0e32` and `97aab669a` (the second is one docs sentence). Nothing pushed.

## dispatch check: clean
1. Claims: holds. `t.devices.by` is in no file under `forge/` but the plan review that cuts it (control: `t.devices.own` is found in the spec). `DOM` and the key test stand in `test_spend.py`.
2. Fit. One difference, settled by the dispatch: spec section 4 gives the docs "all that can ever be sent", the dispatch gives sending to N3. The docs do not speak of sending.
   Silent edges, simplest taken (no caller or store differs): bars stand in the order of `devices` (this computer first), the cloud bar last and only when the period holds cloud rows;
   the foot's `{n}` counts every listed device, one with only unread files too.
3. Outside owns: none.
4. Mechanism paths: the dispatch line is `not printed`. `mechanism_paths` gives `forge/tools/spend.html` and `forge/tools/spend-texts.json` (MECHANISM), both in `9b6fa0e32`.

## Plan
| Item of section 4 | State |
|---|---|
| 1 card "Devices", 2 date text and unread lines, 3 absent `devices` / `rows[i][11]` | DONE, `spend.html` |
| 4 session of another computer, 6 end of "all", 5 foot and `esc()` | DONE, `spend.html` |
| Keys, en and ru, `t.cloud.by` changed | DONE, `spend-texts.json` |
| `spend.md` | DONE |
| Tests | DONE, `forge/tests/test_spend_page.py` |
| Look in a browser at 1100 and 400 px | NOT DONE, the Lead's |

## Witness
- Red before the code (same assertions, before the file was shortened): `3 failed, 25 passed`. The red ones: the device bars, the foreign session, "all" with a row dated tomorrow. The month row was green before and after: it guards what must not change.
- After the last commit: `python -B -m pytest forge/tests/test_spend.py forge/tests/test_spend_page.py -q -p no:cacheprovider` -> `28 passed in 8.44s` (node v26.13.0).
- `python -B forge/tools/ci.py --local --head HEAD` -> exit 0. Full output: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11574ZSB-1/ci.txt`. It says `not judged` for coverage (not installed) and crap. It also ran once on `9b6fa0e32`, against the dispatch's "once": the docs sentence came after.
- Count against `origin/main`: tests 51 added lines; code 51 (`spend.html` 35, `spend-texts.json` 16). If the label file is counted as data, code is 35 and the tests are over by 16. Tests not written: none.

Edges: 1 hidden with one device; 2 `<b>` as a device name stays text; 3 a device with only unread files is listed with its line; 4 no `NaN` with no rows; 5 no new test, `test_markup_of_a_transcript...` holds the English fallback; 6 a device with no price has no money.

## Effect, least check, unproven
Effect: with two or more computers, or an unread file, the page shows one bar per computer. Least check that could refute it: open the sample page.
Unproven: the look at both widths, the Russian page on screen, and agreement with N1's real data (built from the contract only).

Sample (invented: `laptop`, `tower` with one unread file, cloud): `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11574ZSB-1/sample.html`

## Deviations
- Docs: "which stays on this computer" for the state file; "all that can ever be sent" is left to N3.
- Docs, beyond the spec's list: the journal sentence now says "and no saved count"; "Replies, Sessions" no longer says "on this computer".

snag: `t.agents.replies` ("{n} replies here", ru "локально") and `t.tile.split` ("local ..., cloud ...") now include other computers -> "here" is not true on a joint page -> reword both in the spec's key table (not changed: nobody else writes these words).

## Other
- similar: `grep -rni "bars(" forge/tools forge/board` -> 7 hits, all `spend.html`; reused. `grep -rni untitled` -> one code site, changed. `D.last` -> `range()` only, changed.
- friction: n/a -- no tool a role calls. New config keys: none. docs: `forge/docs/spend.md`.
- axis 1: covered. carry: L-739ZSB -- none. No process left running.
- Read beyond given: `spend.py` (`shape`, `page`, `labels`, `build`), `dispatch.py::mechanism_paths`, `forge/project/ROLES.md`.
