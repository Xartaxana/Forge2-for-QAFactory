# Plan review: L-458WAS draft (part B, calibration-2 bugs) -- critic t-10336WAS

Reviewed: forge/specs/20261215-cal2-L-458WAS-draft.md at head e50ec7b2 (base origin/main d7ed7de; forge/tools and forge/tests trees equal at both, `git diff --stat d7ed7de e50ec7b2 -- forge/tools forge/tests` empty). Plan gate: no code judged, the draft's code was applied on a scratch copy to measure it.

verdict: overall: blocker -- one accepted ruling (S2) is not what the drafted code does (finding 1); one-line fix in the draft, everything else fits with non-blocking fixes. failure_class: spec
verdict: B1 words.py add (refusal_text, judged_record, append, add): fit_with_fixes -- W1-W6 pass on the draft, 4 of 6 red on today's code; lock order note (finding 4)
verdict: B2 worklist.py add (attempt, refuse_all, text_problems, plain_values, add_checks): blocker -- S2 contradicted: `add ... --priority ""` exits 0 on the draft (finding 1)
verdict: B3 set and owner-set (set_checks, owner_road, owner_checks, place_target): fit_with_fixes -- take-over order regression (finding 2), `--for` text copied (finding 3)
verdict: B4 DONE_DOOR and section 2 ruling: fit -- both premises reproduce (spot-checks 3, 4)
verdict: F1 (a) one header line, problems indented: fit -- retro.refusal_count gives 1 for a 5-problem text; a compound command books `compound`, as the draft states (measured)
verdict: F2 (a) set and owner-set in this round: fit -- same file, same class; set_checks and owner_checks measured green
verdict: F3 (a) candidates after a clean form, exit 4: fit -- T5 green: stage problem exit 2, clean form exit 4
verdict: F4 (a) keep `--commit <7-40 hex>`: fit -- `check` only informs on a missing commit, so HEAD would stay green with a wrong pointer
verdict: tests (Q5): fit_with_fixes -- 26 rows, 18 red-before; T12 has no killing power on new behaviour and duplicates a row (finding 5); S2 has no row (finding 1)
verdict: readers (section 5): fit_with_fixes -- 4 reader lines of the context command unanswered, all `unchanged` by my grep (finding 6)
verdict: duplication and consistency: fit_with_fixes -- refusal_text is the first multi-problem joiner (no existing one to reuse); `--for takes` stays copied in add_checks and set_checks (finding 3)
verdict: code quality: fit -- largest new complexity 13 (set_checks), common_problems 13->15, cmd_set.run 19->9; every changed function under 30 lines, nesting <= 3
verdict: one road: fit -- no language, project or case branch; one refusal text for both store writers; the sibling residual goes to a proposed node (seam note)
verdict: factory node: none -- forge only, no factory/ path, no `project differs:` / `free agent:` answer owed
verdict: VARIETY: fit -- unknown values refuse by name, never a default: bare `add` 5 problems exit 2 (T6), list kind (W5), unknown kind judges the common fields (W1)
verdict: architecture: fit -- frame AR-n are factory scope; the forge analogs AR-9 (a door per refusal: DONE_DOOR, SESSION_DOOR), AR-14 (one writer per store) and AR-18 (one refusal form: refusal_text) are kept; the draft names its own I1-I6, not AR-n (non-blocking)
class completeness: walked add/set/owner-set/repeat of worklist.py (repeat has one form problem, source: nothing to collect), words.py add, the `check` readers of problems()/text_problems (registry_findings, merge3, scalar_field_problems), empty and absent flags at add vs set (finding 1), form-before-state order (finding 2); siblings journal.py and dispatch.py new noted, not judged (seam note)
probe: none -- plan gate, and no runner with `--root` exists (tool: none yet); killing power read from the red-before run and by trace instead

## Findings

1. BLOCKING (spec), draft section 3 B2 (9) `add_checks`, the line `if any(getattr(a, f, None) for f in OWNER_FIELDS):`, against section 7 S2 ("an empty owner flag at add (`--priority ""`) is refused as set refuses it"; ruled "accepted as written" in section 9). `any()` tests truthiness, so a lone `--priority ""` never reaches owner_field_problems; cmd_add's write path has the same guard, so agent_fields is skipped too. Measured on the draft copy: `box(*A, "--priority", "")` -> `0 'L-1KTC\n'` (record written, no priority), byte-equal to today's copy. `set --priority ""` refuses (agent_fields has no truthiness guard). Fix: delete that `if any(...)` line in add_checks (owner_field_problems already skips None) and add one row `box(*A, "--priority", "")` -> 2, "--priority takes" in out; or strike S2. Same surface walked: `--milestones ""` and `--release ""` take the same guard (one fix covers them).

2. Non-blocking, B3 (2) `set_checks`: `attempt(bad, text_check, a.reason or "", "reason")` runs in the form pass, while take_over's own state test ("--take-over is for a record another session holds in_work") stays on the write path. Measured: `set <open record> --take-over` with no reason -> draft `refused: reason is empty`, today `refused: --take-over is for a record another session holds in_work`. The agent now fixes the reason, then meets the real refusal: one wasted call, the opposite of L-458WAS. Fix: in set_checks judge the reason only when `rec["state"] == "in_work" and rec.get("by") != session`, or list the order change as an edge of B3.

3. Non-blocking, B2 (9) and B3 (2): `bad.append("--for takes %s" % "|".join(FOR))` is written twice (add_checks, set_checks), against I3 ("no refusal text is copied"). Today's code already holds two copies (add_checks, cmd_set); the draft moves both and keeps both. Fix: one `for_value(for_)` judge raising Refuse, called through `attempt` in both; or narrow I3's sentence.

4. Non-blocking, B1 (6) `add`: the session refusal no longer returns before the lock, so a call with no session now takes `logs/journal/.lock`; with the lock busy it prints `registry busy` exit 1 where today it printed `refused: no session id` exit 2. I4 says exit codes are unchanged. Fix: one edge line in "Edges B1" (no session + lock busy: exit 1), or judge the record without the lock when `pre` is non-empty (append reads only).

5. Non-blocking, Q5: T12 `test_done_sha_limits` was green on today's code in all 4 rows; the draft does not touch SHA_RE (B4 changes the text only), so no mutant of this diff can turn it red, and its "abc1234" -> 0 row duplicates forge/tests/test_worklist.py::test_state_required_fields row `(["--state", "done", "--commit", "abc1234"], None)`, whose `(["--state", "done"], "--commit")` row already holds the no-sha refusal. Cut T12 first (weakest); if the 6/40/41-hex edges are wanted, they are rows of test_state_required_fields, not a new test. T4[title] overlaps test_title_required_and_carried_and_stored_shapes (`in out`) but pins bytes for I5: keep.

6. Non-blocking, section 5: `python -B forge/tools/dispatch.py context --all --owns forge/tools/worklist.py forge/tools/words.py` lists four readers outside archive with no answer line in the draft: forge/board/board.js, forge/mods/worklist/.claude-plugin/plugin.json, forge/mods/.claude-plugin/marketplace.json, forge/worklist-rows.yaml. My grep (`worklist\.py|refused` in each): board.js names column_of/queue_rank in a comment, the two plugin files name `view --json` in a description, the rows file is data; none reads a refusal text: each answers `unchanged`. Add the four lines. Stale-base line: `base d7ed7de is origin/main: yes` (local origin/main ref, measured), not "estimate".

## Seam and class notes

- Seams: the draft's manifest owns exactly part B's four files (brief's seams table); retro.py is read only and its code stays unchanged (measured: the refusal counter tests of test_start_tools.py pass on the draft copy, 42 passed).
- Siblings (parts C, D, not judged): journal.py and dispatch.py new still refuse one problem per call. refusal_text lives in words.py, and words.py imports journal, so journal.py cannot import it without a cycle; when parts C/D adopt the list form, the one text form has to move down to journal.py. Proposed node for the Lead to open (id by the Lead, owner: the Lead after parts B and D merge): move `refusal_text` and FORM_HEAD into journal.py and import it from words.py, worklist.py, dispatch.py.
- F1 cost restated with a measurement: in a command naming two store tools, the header line holds no tool's own text and books `compound`, where today a `source kind` line booked worklist.

## Spot-checks

1. Draft applied whole (B1-B4, rows T1-T12, W1-W6) on a scratch copy: 370 passed (344 existing + 26 new), existing rows unchanged.
2. Red-before on today's code with the same rows: 18 failed, 352 passed. Green-before: T4[title] and W3 (I5, unchanged text by design), T8 and W5 (direction-(b) guards; by trace T8 errors if `ask` is dropped: read_question hits the AssertionError stdin, W5 errors if a kind is used as a dict key), T12 x4 (finding 5). Pure rows T7, T9, W6 are red by AttributeError at call on today's code (absent function), not at collection.
3. Premise "check only informs on a missing commit": worklist.py::cmd_check appends `%s: commit not found locally` to `info` (Grep hit 1; positive control: the same Grep finds `done needs` in worklist.py).
4. Premise "the list is written in the main checkout only": worklist.py::locked raises Refuse on `journal.linked(root)` (read).
5. Pinned value `done needs`: Grep over the repo less archive and journal: the draft, worklist.py, spec part4b-3, logs/retro/339087cb...md, as the draft says (plus the draft itself); the retro's Q3 quote reproduces.
6. retro: `refusal_count` of a 5-problem text = 1; `refusal_owner(header, [worklist, journal])` = compound.
7. Complexity by crap_ratchet::own on both copies: set_checks 13, add_checks 12, text_problems 10, common_problems 15, all under crap_limit 20.
8. Volume (forge/TESTING.md item 5): code lines added 221 (worklist.py 176, words.py 45, `diff -u` `+` lines); my rendering of the 18 rows is 177 lines: inside the rule, narrow margin; cutting T12 helps.

## Trail

- Read: the draft (whole), the brief (whole); words.py text_problem..problems, parse_record..add; worklist.py Refuse, session_of..text_check, source_problem, find, place, field_value, agent_fields, check_kind_topic..cmd_add, cmd_repeat, held_date..cmd_owner_set, scalar_field_problems, main; retro.py OWN_TEXT, STORE_REFUSAL, refusal_count, store_refusals; serve.py word add and owner_set; register.tsx (Grep); test_words.py helpers, BAD, add rows; test_worklist.py box, A, title rows; crap_ratchet.py::own; TESTING.md item 5.
- `git archive e50ec7b2` into scratchpad/t-10336WAS-1 (control), -2 (draft applied by apply_draft.py + apply_worklist.py, asserted anchors), -3 (today + new rows).
- Control, copy 1: `python -B -m pytest forge/tests/test_worklist.py forge/tests/test_words.py -q -p no:cacheprovider` -> `344 passed in 13.00s`.
- Draft, copy 2: same -> `370 passed in 13.33s`.
- Red-before, copy 3: same -> `18 failed, 352 passed in 13.42s`.
- Probes, both copies (`-k zz -s`): copy 2 `PRIO-EMPTY 0 'L-1KTC\n'`, `TAKEOVER 2 'refused: reason is empty\n'`, `DISC 2 'refused: 2 problems in one call, each named below:\n  - --stage takes idea|specified|in_work\n  - discovered_from: choose one existing, unique L-<n> id from worklist.py list --all\n'`; copy 3 `PRIO-EMPTY 0 'L-1KTC\n'`, `TAKEOVER 2 'refused: --take-over is for a record another session holds in_work\n'`, `DISC 2 'refused: --stage takes idea|specified|in_work\n'`.
- Copy 2: `pytest forge/tests/test_start_tools.py -k "retro or refus"` -> `42 passed, 14 deselected`.
- `python -B forge/tools/dispatch.py context --all --owns forge/tools/worklist.py forge/tools/words.py` -> worklist.py 121 readers, words.py 181 (archive included); compared outside archive.
- `git rev-parse origin/main` -> d7ed7de301daa229a7c687ac5bbfee72f9067275.
