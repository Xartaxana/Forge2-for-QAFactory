# Review of N3: the hook ask_line.py (t-11717QAK reviews t-11704QAK, commit d4e2c5738)

verdict: blocker -- F1 and F2 block; both are small and both come from the statement as much as from the code
failure_class: spec

forge/hooks/ask_line.py: blocker -- F1 (an address or a path reaches the public journal as readable letters), F2 (a question after the closing line reopens the session)
.claude/settings.json: fit -- the matcher names the two tools exactly, a new entry beside the Agent one
forge/mechanisms.json: fit_with_fixes -- F5
forge/docs/journal.md: fit -- read whole against the diff; true for the code as it stands
forge/tests/test_ask_line.py: fit -- 3 of 3 mutants killed; F7 is an optional cut

## Findings

**F1 (blocks). ask_line.py:32, `slug`: an address or a path goes into the public journal.** Surface: what a token may be. A token with a digit is dropped; one with `@`, `/`, `\`, `=`, `_` or an inner dot is only stripped of its signs. Run on the hook: `Write ivan.petrov@example.com about C:\Users\ivan\plan now?` wrote `q:write-ivanpetrovexamplecom-about-cusersivanplan-now`. The secret check of journal.py cannot catch such a value: the signs its patterns need are already gone. A line pushed to a public repository does not come back.
Fix: drop such a token as one with a digit is dropped. A module constant `ADDRESS = re.compile(r"[@/\\=_]|\w\.\w")` with `import re`, and line 32 becomes `if any(c.isdigit() for c in token) or ADDRESS.search(token):`. One table row: a mail address and a path in the first six words. Cost: `a/b` is dropped too.
Neighbours walked: a sum in digits, dropped; a sum in words, a person's name, a password made of letters only: all pass (`ask-ivan-petrov-first`). No code tells them from words. This is a residual of the slug, and the header (line 8) should name it beside the one it names.

**F2 (blocks). ask_line.py:55, `write`: a question asked after `session_end` undoes the close.** The hook appends `ask_owner` after the closing line. Two results:
- `session_start.py::neighbours` takes a session as closed only when its last working line is `session_end`. Shown in a scratch repository: before the hook `neighbours: 0 live in the last 24 h`; after it `neighbours: 1 live`, the closed session listed.
- The session's last act is the commit of its journal (session-handoff, step 7). The new line stays uncommitted.

This is a recorded case, not a guess: session fd592104 wrote `session_end` at 23:24:43Z on 28.12.2026 and called wrap_up with an `ask` at 23:27:41Z. The next such close would hit it.
Fix, recommended: when the last line of the session's own journal that is not `journal.no_work` is `session_end`, write nothing and tell `ask_owner line NOT written: the session is closed (session_end)`, without the hand door. If that cannot be judged, write the line. The session's own count loses nothing: its retro window is fixed before `session_end` and is not recomputed. One table row with a journal that ends in `session_end`.
Alternative for the Lead: `ask_owner` after `session_end` counts as no sign of work in `journal.no_work`. That is another node's file and leaves the uncommitted line. Either way the invariant "each question leaves one line" needs this exception in the statement.

**F3 (not the builder's; the Lead, in this round). The told word comes too late to stop a second line.** forge/COORDINATOR.md, "Every question to the owner is journaled", makes the Lead type the line before the call. Two recorded cases: hand line 16:45:57Z, call 16:46:04Z (fd592104); hand line 15:23:20Z, call 15:23:26Z (f8fc2e00). With the hook each question gives two lines under different slugs, so the `ask_owner` count is doubled. The statement accepts a line too many, but the count is what F9 is for.
Also, 192 of the 194 `ask_owner` lines in the main checkout's logs/journal do not start with `q:`, so `retro.py::SLUG` cannot read them and their repeats were never counted.
Fix, a text for that line of COORDINATOR.md: "Every question to the owner is journaled `ask_owner` with the note `q:<slug>`, the same slug when the same question returns; in Claude Code a hook writes the line of a question asked through the app's question window, so type it only for a question in plain chat or when no `ask_owner written` came back."
retro.py's header says "The slug of ask_owner is the Lead's"; that becomes half true and belongs to the node that holds retro.py.

**F4 (fix in the round, does not block). ask_line.py header: what a repeat now means.** wrap_up is called at the end of each turn and shows a standing question again. Of the 15 calls with an `ask` in fd592104, 5 carry a slug already seen there, because the question still stood after the owner spoke of something else. `ask_owner repeats` will count these. By the letter that is right (asked again), but its reader must know it.
Fix: one sentence in the header: "A question still standing is shown again at the end of a later turn; each showing is a line and counts as a repeat."

**F5 (fix before merge, does not block). mechanisms.json, row `settings:ask_line.py`.** `protects` cites commit 51ff163, which wired dispatch_line.py; ask_line.py is not in it. `pays` says "the Lead", but a worker's call of these tools starts the process too, as the sibling row says.
Fix: cite 4ce144c25; `pays`: "every session, the Lead and workers, at each matching event".

**F6 (fix before merge, does not block). ask_line.py:15: exit 1 when dispatch_line.py does not load.** The import stands outside the guard. With a syntax error put into a scratch copy of dispatch_line.py, a silent wrap_up ended with a traceback and exit 1. The statement says never an exit code but 0, and one broken hook should not take the other down. dispatch_line.py keeps its own imports of journal.py and dispatch.py inside the guard for this reason (its G1 notes).
Fix: import `show` inside a small local function, so that the guard catches the failure.

**F7 (optional). test_ask_line.py:40.** Only the three rows that expect a slug need a real journal.py. With `if slugs:` in place of `if extra.get("journal", True):`, and `{}` in place of `{"journal": False}`, 12 passed in 7.1 s against 8.2 s for the file as it is. It also removes a key that travels into the payload.

## Questions of the review form

- Q1 fit to the statement: fit_with_fixes -- every edge of the dispatch run and as written, but for exit 0 (F6)
- Q2 points left silent: fit_with_fixes -- a truthy `agent_id` of any type counts as a worker, and a list with one bad question writes none and tells it: both safe. The close (F2) was not seen
- Q3 seams: fit -- additive and local; main moved 81 commits since the base and touched none of settings.json, mechanisms.json, journal.md or forge/hooks
- Q4 class completeness: axis 1 (one road for one action) walked: the line has two writers, the Lead by hand and the hook (F3). dispatch_line.py's cases compared: busy journal (there "run it again", here the same command through the hand door), refusal, no session id, unreadable input, worker: all present; stderr is absent for an unreadable input, harmless, since the told word is there. ExitPlanMode and start_session cards stay out by the statement
- Q5 tests: fit -- probes below; expected values come from the dispatch edges; 47 nonblank test lines for 69 of code; no duplicate row. Time 8.2 s on a quiet machine, 30 s under load; the CI time is unknown (no run)
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `additionalContext`, `dispatch_line`, `ask_owner` over forge/hooks and forge/tools; `show`, `guard`, `run_root`, `journal` are reused; no other slug builder for a question met
- Q7 CODE QUALITY: none found: read whole; the longest function is 14 lines, no dead branch, no unread result
- Q8 hygiene: fit -- not a product file; the hook is plain ASCII
- Q9 ratchets: fit -- no baseline or budget row in the diff
- Q10 architecture, VARIETY: fit -- an unknown form is told with its door; nothing blocks, nothing is guessed. An `ask` that is a list or an object is silent, by the statement
- Q11 judgment in code: fit -- the hook records, it judges no wording
- Q12 one road: fit -- a Claude Code hook in the host's own settings file; no shared mechanism branches on it. Codex is out by the statement (neither tool there)
- Factory node (forge/project/ROLES.md): not a factory node
- docs line: fit -- journal.md is the only page under forge/docs that names `ask_owner`; `docs: none` of d4e2c5738 is right (a registry row)

## Spot-checks

- The payload: 27 wrap_up calls, distinct by tool use id, 16 of them with an `ask`, read in fd592104 (22), f8fc2e00 (3) and ff016710 (2). Key sets met: `recap`; `actions, ask, recap`; `ask, recap, steps`. `ask` is a string or absent, all in the main thread. This matches the hook. No AskUserQuestion call stands in these three files, so its form is not confirmed by a record.
- Slugs of the 16 distinct recorded questions: all read whole by `retro.py::SLUG`; the F1 fix changes none of them.
- Host event: these transcripts hold records of `PostToolUse:Edit` and `PostToolUse:Agent`, none for an MCP tool. That the hook fires for wrap_up is estimate, not verified. The check belongs to the Lead, at the first window question of a session started after the merge: `git grep --no-index "written by the hook, tool" -- logs/journal`.
- Cost of a silent wrap_up: 0.20 to 0.29 s over 5 runs on a quiet machine (bare Python 0.07 to 0.09 s, dispatch_line.py 0.19 to 0.24 s); 0.8 s under load. With a question 2.5 to 4.5 s under load, about 3 s more per further question. No hang met: the input has a 10 s deadline, the journal call 30 s.
- Double line: not met for one question in one call. By reading only: a journal.py stopped at 30 s after its write would be told as not written, and the hand door would then add a second line; the statement accepts that.

probe: `mutate_once.py`, three mutants, each with a green control (11 passed), in a scratch clone of d4e2c5738, because the task forbids writing in the reviewed tree
- `or payload.get("agent_id")` dropped: killed (the worker row)
- the digit rule narrowed to `token.isdigit()`: killed (the Cyrillic sum row)
- `> SLUG_MAX` to `>=`: killed (the row of exactly 80 characters)

replacement texts: F1, F3, F4, F5, F7 re-read; not re-read: none. F1 was run on ten questions (mail, path, `key=value`, quoted word with a dot, sentence end, hyphens, digits only, `a/b`, a name, a letters-only password) and on the 16 recorded ones; F7 was run whole. F2 and F6 are described, not written as code.

## Requests

- The third DoD command, `ci.py --local --head HEAD`, is not in the mechanical layer I was given, and the branch has no pull request and is not on origin: its tail, or the CI run, is owed before the merge.
- The builder's `similar:` and `friction:` lines were not in my task, so they are not checked.

## Trail

- Read: the headers of t-11717QAK and t-11704QAK; row F9 and the nodes of the decisions file; the diff whole; dispatch_line.py; _io.py (`write_output` to `run_root`); retro.py (`window`, `place`, `tally`); journal.py (events, `no_work`, secret check); session_start.py (`neighbours`, `nb_parts`); TESTING.md; siblings.md; the critic section of ROLES.md; close.md; session-handoff step 7.
- Hook runs into a scratch repository, 18 payloads, exit 0 in each: recap only (twice), Cyrillic with a sum, mail and path, two questions, worker, `ask` a list, `tool_input` a string, session id a list, session id with a path, a lone surrogate with a NUL, a word of 81 letters, `tool_name` a list, one question twice in a call (two lines), empty input, absent root, a JSON array, a question after `session_end`. The nineteenth run, with dispatch_line.py broken, gave exit 1 (F6).
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ask_line.py` in the clone: `12 passed in 30.41s`, later `12 passed in 8.21s`.
- The reviewed folder after the work: `git status --porcelain` prints nothing, HEAD d4e2c5738. Nothing was written to the real journal.
