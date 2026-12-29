# t-11576ZSB, builder: N4, the button on the board (L-738ZSB)

Branch w/t-11576ZSB, worktree C:/QAFactory/forge2-wt/t-11576ZSB, commits 4b04f264e (the node) and 3d925455b (tests trimmed to the budget). Not pushed.

## dispatch check
1. Claims, each holds. `spend_share.py` is absent; `child.run_child` has no `err`; `page_file` is found nowhere in forge/tools or forge/board (control: the same search shape finds `memory_dir`).
2. conflict, one, fixed in code: item 1 gives the child `PYTHONIOENCODING` alone, item 2 takes the last line. With stderr joined to stdout a buffered stdout line lands after the refusal: a probe printed `b'2\r\n1\r\n'` for "stdout 1, then stderr 2". I added `PYTHONUNBUFFERED=1`.
   Silent edges, settled as follows:
   - `why` for exit 3 is the whole line, prefix included ("as written");
   - `code` is null at the time-out and when the child cannot start;
   - a child that cannot start prints nothing, so `why` is `cannot start <python path>`;
   - an exception in the board's own thread gives `why` = `<Type>: <message>`, and the run ends;
   - with a spend tool that does not import, `GET /api/spend` answers 200 with `page` null (the button stays, the press reports the fault). The other reading of "costs the button" is a hidden box: the Lead's call if that was meant.
3. Outside owns: none.
4. mechanism: not printed in the dispatch; `dispatch.mechanism_paths` over the seven files: none.

## Items
- DONE 1, `POST /api/spend`: forge/board/serve.py (`spend_press`, `spend_run`).
- DONE 2, `GET /api/spend`: serve.py (`spend_state`, `told`).
- DONE 3, `GET /spend`: serve.py (`spend_page`, `send_spend_page`).
- DONE 4, the header box: index.html, board.js (`displaySpend`, `loadSpend`), texts.json.
- DONE 5, the narrow screen: board.css.
- DONE docs: forge/docs/board.md, section "Token spend"; "does not fetch the project".
- DONE tests: the three new rows in forge/tests/test_serve.py; the fourth (texts) is the existing test.
- NOT DONE: the press in a browser, which is the Lead's. `spend.stopped` stays cut.

## Effect claimed, least refuting check, what stays unproven
A press starts one `spend_share.py --page` run and the header shows its end.
Check: `python -B -m pytest forge/tests/test_serve.py -q -k spend`.
Unproven: a real run (needs N3's `spend_share.py` and `err=`, and `page_file`). In this tree a real press would show `Not refreshed: TypeError: ... 'err'`, as expected. The layout was not seen in a browser. No test holds the 2 s poll, the focus read or the CSS rules.

## Verification
- After the last edit: `python -B -m pytest forge/tests/test_serve.py -q` -> `66 passed in 14.91s` (node present).
- Red before: the new tests against HEAD's board in a temp copy -> `3 failed, 63 deselected`.
- `python -B forge/tools/ci.py --local --head HEAD` after the commit -> exit 0, `not built: 0`; the rows with `local: false` were not run here.
- Sample run over HTTP with exit 3: POST answered `running: true`; 6 s later `code: 3`, `why: "spend: not shared: ..."`, a page time; `GET /spend` gave the stub page. The process was stopped by its pid.
- Size, `git diff --numstat origin/main...HEAD`: tests 101; code 103 (serve 71, board.js 28, css 3, html 1), texts.json's 10 not counted. All spec test rows stand; none left out.
- Complexity (crap_ratchet --local --list): do_GET 17, do_POST 13, told 7, spend_state 5, spend_page 3, spend_run 3, spend_press 2, send_spend_page 2; limit 20. The JS functions are not listed by it.

## For the Lead's look
`python -B C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11576ZSB-1/look.py 3` (argument 0, 3 or 1; 4 s run, stub page, free port; prints the address; Ctrl+C ends it). It serves the worktree's board, so answer no question there. No process is left running.

## Deviations
- `PYTHONUNBUFFERED=1` (above).
- board.css: the header's `height:61px` became `min-height:61px`, so a long reason wraps inside the header instead of spilling out.

## Other hand-back lines
- similar: `grep -rnE 'threading\.Thread\(|run_child\(' --include=*.py .` in forge -> codex_arm, diagrams (run_child: reused), archive, chat_gateway, _io (threads: differs, no single-run state).
  `grep -rnE 'splitlines\(\)\[-1\]|lines\[-1\]|lines or \[""\]\)\[-1\]'` -> mutate_once, replay, hooks/_io: differs (none picks a marked line first).
  `grep -nE 'setInterval|setTimeout' board/board.js` -> loadCalibration's timer: differs (fixed minute, no POST). Times reuse `local_time`.
- friction: n/a -- no tool a role calls.
- config keys: none new. The constant `SPEND_CAP_S` = 1800 s is the spec's cap.
- carry: none.
- Needed from integration: nothing beyond the other nodes' `err=` in child.py, `spend_share.py` and `spend.page_file`; this node lands after N3.
- Read beyond given: forge/project/ROLES.md, forge/project/project.json (code rows), forge/tools/memory.py (`Refuse`).
- docs: forge/docs/board.md -- a section Token spend.
