# Build report: talk texts, node N2 (t-11676ZSB)

Branch w/t-11676ZSB, commit da7dbd895, not pushed. Worktree C:/QAFactory/forge2-wt/t-11676ZSB.

## Items

- DONE `missing`: forge/tools/talk_share.py.
- DONE `take` (chain, row kinds, refusals, memory's own form): forge/tools/talk_share.py.
- DONE `send` removes a taken text from the branch, step 7 from the memory folder: forge/tools/talk_share.py.
- DONE head text (two commands, procedure) and the PAGES line: forge/tools/talk_share.py, forge/project/PAGES.md.
- DONE tests: forge/tests/test_talk_share.py. Every edge 1-13 has a row; tests not written: none.

## dispatch check

1. Claims: hold. Shapes checked on the answers on this computer: the listed head forms, no other line at the margin. One addition: `[no messages on this page]` is followed by an empty line and then the footer with the ids (42 of 144 pages recognised); my first parser read those as doubtful.
2. Fit, with silent edges decided by the simplest reading (name them if wrong):
   - a whole chain with no kept message writes no file (as `cloud_texts` and memory do for "no message"), so `missing` goes on naming the session;
   - a head of an unlisted kind (for one, `Claude, start only`, never seen) puts the page in doubt: nothing written, exit 3;
   - taken again: `beats` decides (number of messages); the same or fewer leaves the text there;
   - several ids: each on its own, exit is the worst (1 missing link, 3 refusal);
   - `take --dry` is not refused, the flag is ignored as `find` ignores it.
3. Outside owns: none required. See Finding 1.
4. Mechanism paths: forge/tools/talk_share.py (MECHANISM, MECH), forge/project/PAGES.md (MECHANISM), both in da7dbd895. No other.

## Witness

- Whole file after the commit: `92 passed in 79.81s`. The dispatch's `-k 'take or missing'` does not select `test_which_rows_are_kept` or `test_send_removes_a_taken_text`; use `-k 'take or missing or rows or removes'`.
- `ci.py --local --head HEAD`: exit not captured (piped through tail); its output ends at `not built: 0` with no `failed:` line, which ci.py prints on red.
- Able to fail: mutants on a scratch copy, each red: latest page replaced by the first found; page order not reversed; the skip of a gone own text; removal from the branch; removal from the memory folder; the cloud/ filter of `missing`; the take-again guard. The skip mutant survived at first; the `sent` column was added for it.
- Real answers (read only, counts only): 41 session ids, 144 pages, 0 doubtful; 1 whole chain, 40 with a gap (most sessions were only paged in part). `pages_of` for all 41 ids 29-30 s, for one id 12-14 s. The first version took 68 s; a file with no `list_events` is now not parsed.
- Claimed effect: `take` writes a text only from a whole chain of pages. Least check that could refute it: page one real past session to `no more pages`, run `take`, compare the number of messages with the pages. Unproven: that, and any run against the real private repository.

## Complexity (limit 20)

Talks.send 18, Talks.superseded 3, Talks.remove 2, Talks.files 3, Talks.named 2, Talks.texts 2, drop_taken 3, send 11, fetched 3, fetch 4, archive_of 1, missing 5, page_of 7, pages_in 12, pages_of 8, chain 6, rows_of 9, text_of 12, take_one 9, take 8, main 10.

Volume: 143 test lines, 244 added code lines (`git diff --numstat origin/main...HEAD`).

## similar

`grep -rnE "ai.{0,2}code/session|%B|tool_result|memory\.rows|rows\(source\)" forge/tools measure/tools`:
- session links in commit messages: only talk_share.py (new). `%B` readers (calibration, cardfacts, ci, landing, product_docs, ratchets, rule_cuts, universality) look for other things: differs.
- transcript readers of tool results (retro, spend, trail, chat_gateway): differs, each reads its own tool's results; `memory.rows` reused for reading lines, `memory.HOST_TEXT`, `memory.BLOCK`, `memory.FORM_LINE`, `talk_share.beats` reused.
- page parsing (`list_events`): no other reader (positive control: the same grep hits `memory.rows` and `%B`).

## Findings (not fixed: memory.py is out of scope)

1. Read from the code, not run: a removed text leaves its `text:session_...` entry in `text/state.json`, since `memory.update` never drops one. `contents` goes on listing it and `refresh` counts it; `find` gets no hit from it. Fix in memory.py: drop a `text:` entry whose file is gone.
2. Siblings (readers of `text/<sid>.txt` that take the sid for a uuid):
   - memory.py `short`: cuts a name to 8 characters, so a single taken session is shown as `session_`.
   - memory.py `file_of`: matches hex tokens only, so no carrier finds a `session_` text.
   - talk_share.py: none needs a uuid in `computer_texts` or `take_back`; `cloud_mark` reads only container transcripts.

## Other

Config keys: none. friction: not measured: new commands, no earlier road. docs: none -- an own tool, no product page. carry: skipped (dispatch). Deviations from the plan: none beyond the decisions under dispatch check 2. Read beyond `given`: spend_share.py, journal.git_rc, helpers of test_spend*, TESTING.md, ROLES.md, PAGES.md. Nothing left running. Scratch: talk-n2 in the session scratchpad.
