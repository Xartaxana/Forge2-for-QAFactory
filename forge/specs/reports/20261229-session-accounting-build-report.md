# Build report t-11481ZSB: session accounting and one-call reads

Branch `w/t-11481ZSB`, not pushed. One item is open: `ci.py --local --head HEAD` exits 1 on `refs` alone.

## Needed from integration

`forge/project/refs.json` (outside owns), two rows at the head of `allow`:

```
{"file": "measure/runs/20261228-token-usage/drill.py", "token": "card line", "reason": "a byte copy of the measuring script as it was run; a card line would break the copy"},
{"file": "measure/runs/20261228-token-usage/window.py", "token": "card line", "reason": "a byte copy of the measuring script as it was run; a card line would break the copy"},
```

With them `refs.py check` was green in a scratch clone. Without them the push is refused.

## dispatch check

1. One false claim, in the spec (F4): only `suppress` reads `measure/runs`. `refs` reads it too and asks a card line, so N1's byte copy and its green CI conflict. The work was done as written.
2. fit otherwise. Silent edges settled by "doubt prints nothing": an empty Architect binding or an absent Lead binding gives no cloud line.
3. Outside owns: the two rows above.
4. `mechanism:` not printed. Touched: forge/CLOUD.md, forge/caps.json, forge/hooks/budget.py, forge/hooks/session_start.py, forge/tools/band.py, dispatch.py, journal.py, retro.py (forge/TESTING.md is the Lead's commit).

## Items

- N1 DONE, `eb6e17720` (cmp equal). N2 DONE, `9720d92e4`. N3 DONE, `7eaa5d146`. N4 DONE, `74c3aabb0`. N5 DONE, `30a5fed93`. N6 DONE, `18174f69c`. N7 DONE, `b23c1f023`.
- Extra commit `7c075d3e5`: removed my four lint marks, which turned `suppress` red.
- Mechanism paths by commit: band, retro `9720d92e4`; journal, retro, session_start `7eaa5d146`; budget, caps, CLOUD `74c3aabb0`; budget, caps `30a5fed93`; dispatch `18174f69c`; budget `7c075d3e5`.

## Verification

- `ci.py --local --head HEAD` at the last commit: exit 1, `failed: refs`.
- test_token_tools, dispatch_checks, dispatch_paths, band, calibration, start_tools: 712 passed. test_hooks: 448 passed, 1 failed: `test_handoff_drive_case_and_relative[rep.md-REP.md-False-False]`. That row takes the host's `os.name`, so it expects posix on Windows; neither the test nor `norm` changed here. These ran before `7c075d3e5` (comments only).
- Red-before (new tests on the base files): 16 failed. `cut_stands_without_the_shell_reader` passes on both, as a guard.
- Test lines stay under code lines, on my part and on the whole branch from main. Tests not written: none.
- Complexity, none above 20: evaluate 20, prepared 19, write 19, reads 14, session_counts_tx 13, missing_list 11, line_use 9, shaped 9, asides 8, scan 7, rows 6, reads_too, model-side helpers and the rest 8 or less. CRAP itself not judged: `coverage` is not installed.

`retro.py check`, 12 stored files, before and after: equal. Exit 1 for 0e4776ae, 81c55668, a273aa52, a9e39d3d; exit 0 for 02d564ff, 2cf7c849, 5666bce8, ca8be048, d1467a3b, de7766db, e2b4c431, fb76fde5 (both lists).

## Time of the hook (ms, median of 20, a 241.7 MB transcript)

| run | a before/after | b | c | d after |
|---|---|---|---|---|
| N4, one tree after the other | 149/198 | 158/270 | 1494/1873 | 3336 |
| N4, interleaved | 381/343 | 351/357 | 1872/1763 | 1943 |
| N5, interleaved | 120/118 | 125/155 | 1530/2624 | 3921 |

The first run showed b +112. N4 adds no work per line, so I read it as machine drift, measured again interleaved, and committed N5 on that (b +30). The machine is noisy: the Lead may re-measure. (c), once per state, grows about 1.1 s with N5 (each old shell call is read).

## Decided differently

`take` and `close_reply` hold what the spec put in `scan`. `astray` reads the brief through `read_dispatch`. The old-shape reset follows the shape check, so a damaged old state still cuts.

New keys in the `main` row of `forge/caps.json`: `spend_step` 10000000 (tokens between two marks); `read_chain` 3 (one-call replies before the line). Absent or not a positive integer: off.

Not proven: the cloud half (section 5), and acceptance 1 against `window.py`.

similar: `grep -rn "message_use(|GIT_READ|def git_reads|cloud_text(|read_dispatch(" forge/tools forge/hooks` -> hits in band, budget, dispatch, foreign_write, session_start; `rows`: reads through message_use (reused); `cloud`, `astray`: reused cloud_text, read_dispatch; `reads_too`: differs from `git_reads`, the decision's list is four subcommands; `no_work`: extends git_refusal; `take`, `session_tokens`, `asked`: no other hit, reuse band.rows and role_messages.

friction: not measured: the new lines are advice; no refusal added.

Given beyond the basket: usage_line.py, CLOUD.md, the docs, project.json, refs.py and refs.json.

snag: a spec that places scripts "as they are" was not run through `refs` -> push refused -> the two allow rows.
