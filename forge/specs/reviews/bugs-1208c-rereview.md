# Critic t-9578: re-review of merge-1208c fix diff 8502b3d..31dc634 (t-9572 cdad63d, t-9573 eac4a83, t-9574 546b630) against verdict t-9576

t-9572 words.py, worklist.py: fit_with_fixes -- F1, F2 and the CLOSED seam note are fixed; one non-blocking test fix (R5)
t-9573 dispatch.py: fit -- F3 and F4 are fixed, and their F9 rows are red at 8502b3d and green at 31dc634
t-9574 retro.py, band.py: blocker -- failure_class: capability; F6, F7 and F8 are fixed. F5 is not fully fixed: OWN_TEXT gives journal the texts it shares with worklist and dispatch, so real worklist refusals are booked to journal (R1). foreign_write is exec-loaded once per Bash result (R2).
F1 (registry self/supersedes citation): fixed -- `words.py check` exit 0 now prints no `W-247` line (scratch output, grep W-247: 0 hits); row test_words.py::test_record_citing_itself_or_its_supersedes_not_listed was red at old code and is green now
F2 (factory design absent): fixed -- words.py::factory_design_findings returns `factory design absent: not judged`; row test_factory_design_absent_is_listed red old / green new
F3 (crap scope): fixed -- code_owns reads ratchets.ROOTS and ratchets.is_test; measured `factory/x.py` True, `measure/tools/x.py` True, `factory/tests/test_a.py` False, `factory/x.py (new)` True
F4 (env prefix): fixed -- journal.dod_command plus foreign_write.events; measured `python -B -c "import sys; x=1 if sys else 0"` False, `pytest a.py -k "a; b=1 c"` False, `cd x && A=1 python y.py` True, `(A=1 python y.py)` True, a second span not judged (it matches accept --run)
F5 (compound booking): not fixed in full -- the review's real case now books right (session 339087cb recount gives `{'worklist': 2, 'words': 1}`, which is the true count). But OWN_TEXT misbooks other real refusal texts (R1).
F6 (host without transcript): fixed -- (a) render prints NO_TX; (b) judged_here drops only the host-local groups and prints `not judged here:`, exit 0; (c) the message now says `a recount`. Residual: sum with a mix of sessions (R4, non-blocking)
F6 (b) edge, hidden difference: holds -- the store group is dropped only when the recount carries NO_TX, which is set exactly when band.transcripts(session) is empty, so this host cannot recount those lines. The `refuse` total line is never in a dropped group: total(c,"refuse") counts only `refuse`/`refuse:*` keys, and labels match by exact label. The git group is dropped only on git_word's own `none journaled` (no git-hooks line up to the window end on this host). That word means the same "cannot count" as before this diff (pre-existing semantics, not widened here).
F7 (second transcript reader): fixed -- band.transcripts/config_base is the one road; retro, band.report and band.main use it; grep of CLAUDE_CONFIG_DIR / "projects" over forge/tools and forge/hooks finds only band.py (and retro's docstring); AR-13 is named in 546b630
F8 (nesting): fixed -- store_refusals has complexity 9 and depth 3. transcript_rows, bash_results and judged_here are at depth 3 or less (elif counted as one level, as in t-9576). cmd_sum is 18 (limit 20).
F9 (rows): fixed -- all 9 new rows fail at 8502b3d with assertion or attribute errors at call time (no import or collection error), and pass at 31dc634. One test fix is owed, R5.
CLOSED seam note: fixed -- worklist.py reads words.CLOSED at all 5 sites (grep count 5); a grep of the literal `("done", "dropped")` (either order) over forge/tools and forge/hooks finds only words.py:53, which serves as the positive control
band.py report/main unchanged: holds -- main's base is the same expression via config_base; report validates SID before transcripts(sid, root); the subagents list is the same glob, with sid escaped as well; test_band passes
OWN_TEXT heuristic (dispatch edge): fails -- real refusal texts are booked to the wrong owner (R1); most worklist and words refusals in a compound fall to `compound` (e.g. `no such record L-9`, `--state takes ...`, words' linked-worktree door). That is the honest residual F5 allowed.
tests (Q5): fit_with_fixes -- R5 (a duplicate row); the compound branch has no killing row (folded into R1's row); test_start_tools' `"a recount" not in out` cannot fail on the exit-0 path (non-blocking)
duplication and consistency: blocker -- R2 (dispatch.py::foreign_write and retro.py::foreign_write are byte-identical loaders); R3 (store_tools re-implements foreign_write.parse's head and ::positional)
code quality: blocker -- R2 (module exec per Bash result, 2.61 s for 550 results); no function over 60 lines; depth <= 3; complexity of touched functions <= 18
one road: fit -- F3 closed: a builder owning factory/*.py or measure/tools/*.py now gets the complexity clause; no language, project or case branch was added (universality.py scans factory/ only; the diff touches none of it)
variety: fit_with_fixes -- R4 (sum reads absent transcripts as zero when only some sessions lack one); F2 and F6 absent states are now named
factory node: n/a -- forge tools
architecture: fit -- AR-13 is named in 546b630, and producer and reader now share band.transcripts. eac4a83 and cdad63d name no AR-n, and no frame invariant was found that they touch.
class completeness: walked shell readers (foreign_write.events/parse/positional, journal.dod_command), transcript readers (CLAUDE_CONFIG_DIR, "projects"), crap scope (ratchets.ROOTS/scope/is_test, READER_ROOTS is a different list), closed literals, refusal texts of all four store tools; new siblings: the second loader (R2) and the second python-segment reader (R3)
probe: none -- no mutation runner that takes --root exists in forge 2 (tool: none yet); killing power read by hand below

## Findings

R1 (t-9574, blocking) forge/tools/retro.py OWN_TEXT / refusal_owner. The journal entry `session id|linked worktree` uses texts that other store tools print too. Journal's own Refused messages print bare (journal.py::write `print(exc)`), and only `the run exited` starts with `refus`. So these patterns mostly match OTHER tools' `refused:` lines. Measured with tools `['journal','worklist']`:
- `refused: the session id must match [A-Za-z0-9_-]{1,128}` (worklist.py's session check) -> `journal`
- `refused: no session id: pass --session <id> (B2 prints it at start)` (worklist.py, SESSION_DOOR) -> `journal`

Journal's own bare texts that name dispatch.py (journal.py:write `prepare is written by dispatch.py new ...` and judge's `prepare it first (python -B forge/tools/dispatch.py new ...)`) -> `dispatch.py` with tools `['journal','dispatch.py']`.

This is F5's defect (a refusal booked on a tool that did not refuse), now via shared text instead of the first tool named. Fix: OWN_TEXT keeps only text that belongs to one tool: journal `the run exited|journal\.py`; worklist `source kind|worklist\.py`. A text shared by several tools (session id, linked worktree, a door naming another tool) goes to `compound`. Owed row (test_start_tools): a journal+worklist compound whose output is `refused: no session id: ...` is not booked `journal`. This row also kills the surviving mutant `own[0] if own else tools[0]`: today's only compound row has lines that match worklist alone.

R2 (t-9574, blocking; duplication and code quality) retro.py::store_tools calls retro.py::foreign_write(), which runs spec_from_file_location + exec_module on EVERY Bash result. It runs before the window test in store_refusals. Measured: 200 calls take 0.91 s, and store_refusals over session 339087cb (26 files, 550 Bash results) takes 2.61 s. The old regex took milliseconds. sum runs the recount once per session. counts_block also globs band.transcripts twice (has_tx, then inside store_refusals). retro.py::foreign_write is a byte-identical copy of dispatch.py::foreign_write, written in the same batch. Fix: one loader, loaded once per process (a module-level cache, in one place that both import, e.g. journal.py, or retro reuses dispatch's). Test the window before store_tools. Pass the transcripts found once.

R3 (t-9574, non-blocking; duplication) retro.py::store_tools re-implements foreign_write.parse's head (env strip, `.exe`, lowercase, backslash) and foreign_write.positional's option skipping, in a weaker form. `python -W ignore forge/tools/journal.py x` -> `[]`, and `Python.exe` is missed. The old STORE_RUN regex had the same `-W` miss, so this is not a regression. Fix in R2's round: parse(words) for the head and positional(args, takes=("-W","-X","-m","-c")) for the script.

R4 (t-9574, non-blocking; variety) retro.py::cmd_sum prints NO_TX only when `total_c["no_tx"] == len(used)`. Trace: two sessions, one with a transcript (worklist=1), one without (no_tx=1) -> 1 != 2 -> `refuse (worklist.py): 1` is printed as the sum of both, so the absent session reads as zero. Fix: when 0 < no_tx < len(used), print `refuse (store tools): no transcript for <n> of <m> sessions`. Also, has_tx is False when win[0] is empty, so NO_TX is printed beside `no window:` although a transcript may exist. Name the reason, or skip NO_TX there.

R5 (t-9572, non-blocking; Q5 duplicate row) forge/tests/test_words.py REC_ROWS: the row `F1: another record citing a superseded id is still listed` is identical in records, code and frags to the row `L-119: a superseded id in a record's text is listed` just above it. Drop it; F1 is covered by test_record_citing_itself_or_its_supersedes_not_listed.

## Seam and class notes
- dispatch.py::code_owns also matches a `/factory/` segment anywhere: `forge/specs/factory/x.py` -> True, though ratchets.scope (leading `factory/**`) does not judge it. This errs the safe way (an extra request to report complexity) and serves absolute owns. Not a finding.
- `env A=1 python ...` does not warn. cmd.exe fails on `env` itself, which is a different door and outside L-101.
- OWN_TEXT copies fragments of four tools' refusal texts. If a tool rewords a refusal, its lines fall to `compound` (the safe direction) once R1 removes the shared texts.

## Spot-checks
- Real data: session 339087cb now recounts to worklist=2 words=1 (t-9576 gave the true value as journal=0 worklist=2 words=1); 26 transcript files from band.transcripts.
- store_tools: an unbalanced quote, an open `$(` and a trailing backslash each return the tool without raising; a backticked mention inside echo -> [] (not a run).
- F9 red-before: the scratch copy of 8502b3d with the 31dc634 test files gives 9 failed, 222 passed; failure lines are AssertionError or `module 'band' has no attribute 'transcripts'`.
- Negative searches and their controls: python-segment readers (grep `fullmatch(r"python`) hit only retro.py:144, which is itself the control; `interpreter|def events` over forge/hooks hits events (the control) and no interpreter helper.
- Commit messages: 0 Cyrillic characters in 1263.

## Trail
- `git diff 8502b3d..31dc634` (9 files, +208 -60); read retro.py (OWN_TEXT..store_refusals, render, counts_block, judged_here, cmd_check, cmd_sum), band.py::find/config_base/transcripts/report/main, dispatch.py::code_owns/foreign_write/env_prefix/envs/caps_line, words.py::exist_findings/factory_design_findings/registry_findings, worklist.py (5 CLOSED sites, Refuse texts), journal.py::Refused/write/dod_command, foreign_write.py::events/positional/parse, ratchets.py ROOTS/is_test/globs/scope.
- `python -B -c "import retro; retro.refusal_owner(...)"` on real texts: `journal <- refused: the session id must match`, `journal <- refused: no session id`, `compound <- refused: no such record L-9`, `journal <- refused: the run exited 1`, `dispatch.py` for journal's two prepare texts.
- `retro.store_refusals('339087cb-...', ('0000','9999'))` -> `{'worklist': 2, 'words': 1} store_refusals s 2.61`; `200 calls s 0.91`.
- Complexity via crap_ratchet.own: store_tools 11, store_refusals 9, bash_results 8, judged_here 8, render 13, cmd_check 11, cmd_sum 18, code_owns 5, envs 6, band.report 13.
- `python -B forge/tools/words.py check` -> exit 0, 39 lines, no W-247.
- Old-code run: scratchpad/t-9578-1 (git archive 8502b3d + 31dc634 tests) -> `9 failed, 222 passed in 6.00s`.
- DoD control (before the verdict): `395 passed in 8.96s`.
