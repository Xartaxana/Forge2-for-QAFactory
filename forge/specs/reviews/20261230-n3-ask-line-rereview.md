# Re-review of N3: the hook ask_line.py (t-11720QAK reads the fix of t-11704QAK, commit 14d59f337)

verdict: fit_with_fixes -- both blocking findings of the first verdict are closed; three small fixes (G1 to G3) go in before the merge, none blocks; their texts are below and were run

forge/hooks/ask_line.py: fit_with_fixes -- G1 (a session resumed after its close is told a wrong thing with no door), G2 (`.env` and `key:value` still reach the slug)
forge/tests/test_ask_line.py: fit_with_fixes -- two of three mutants survived (G1 and G2 carry the rows)
forge/COORDINATOR.md: fit_with_fixes -- G3 (the repeat is no longer said plainly)
forge/docs/journal.md: fit -- true for the code as it stands and after the fixes
forge/mechanisms.json: fit -- the commit and the payers are right; 87 nonblank lines counted (88 after G1)

## The findings of the first verdict

- F1 address or path in the slug: fixed -- a mail address, a Windows path (also one with a space in a folder name), a web address, `a/b`, `key=value`, `notes.md` are dropped. Left over: two neighbouring forms, G2
- F2 a question after `session_end`: fixed -- no line after `session_end`, nor after `session_end` plus a budget mark or a git hook's refusal; a line after `cap_warning`, `prepare` or a hand `ask_owner`. New defect in the told word: G1
- F3 the rule line: fixed in substance -- see G3
- F4 the header on a standing question: fixed
- F5 mechanisms.json: fixed
- F6 exit 1 on a broken dispatch_line.py: fixed -- exit 0, the line is written, `hook_failed` goes to the journal; the told word is lost, which the journal line makes good
- F7 the optional cut of the test: fixed

## Findings

**G1 (fix before the merge, does not block). ask_line.py, `write`: a resumed session that has worked but written no journal line is told "the session is closed" and gets no door.** `closed` sees work only through journal lines. A recorded case: session 5666bce8 wrote `session_end` at 12:09:40Z on 23.12.2026; the owner came back with a new request at 12:35:00Z; the Lead worked and asked a window question at 12:35:46Z; the next journal line is of 12:43Z. On that input the hook writes nothing and says the session is closed. By the edge of the task that question must get its line.
How often: in the 27 transcripts on this machine 11 window questions stand after a `session_end` with no working line between. Ten belong to the close itself (no line is right), one is this case. So the rule of the code is right, and only the told word lacks the way out.
Surface: what `closed` cannot know. Neighbour: a torn last line after `session_end` also reads as closed (run); the same fix covers it.
Fix, in `write`:

    return "ask_owner line NOT written: the session is closed (session_end); if it goes on with new work, " + DOOR % (sid, slug(question))

The hand line then stands last, so the hook writes the next questions by itself (run). In the header, the end of the sentence on a closed session: "one line more would show it as alive; the told word gives the hand door for a session that goes on, and after that line the hook writes again."
Test: the last assert of `test_a_closed_session_stays_closed` becomes

    assert told.startswith("ask_owner written: q:merge-it" if lines else "ask_owner line NOT written: the session is closed")
    assert lines or "if it goes on with new work, write it yourself" in told and "--session s-1" in told

and the edge "cannot judge -> the line is written" gets the row it lacks (the mutant `return True` in the `except` of `closed` survived):

    (WRAP, {"ask": "Merge it?"}, {"session_id": ["s-1"]}, [], "--session <your session id>"),  # not judged: not "closed"

**G2 (fix before the merge, does not block). ask_line.py, `ADDRESS`: two forms of the same class pass.** `Keep .env and .gitignore out?` gives `keep-env-and-gitignore-out`: a file name that opens with a dot. `Set token:<word> now?` gives `set-token<word>-now`, `localhost:port` gives `localhostport`: a key and its value, or a host, joined by a colon. The task says a file name and key=value never enter the slug; the colon is the same thing under another sign.
Fix:

    ADDRESS = re.compile(r"[@/\\=_]|(?<!\.)\.\w|\w:\w")  # a mail or web address, a path, key=value, key:value, a file name

It contains the old pattern. `Note: merge it?`, `Merge.`, `...and then?` and `Wait...then merge?` keep their words. In the F1 row of the test the list becomes `a/b, key=word, key:word, .env, my_file or notes.md now.`, same expected slug; `my_file` answers the second surviving mutant (`_` taken out of the class).
Still passing, no code can tell them from words: `$HOME` as `home`, `ivan(at)example`, a name, a password of letters after a space. The header's residuals cover the kind; no fix asked.

**G3 (fix before the merge, does not block). forge/COORDINATOR.md, "Owner's words and questions": "one slug per question" can be read as a new slug each time a question is asked.** The old text said "the same slug when the same question returns", and `ask_owner repeats` rests on exactly that. The rest of the old line is kept, and more is said (the form `q:<slug>`). For a question in plain chat the Lead still knows what to do: every question is a line, the hook writes only the app window's, so the others are the Lead's; a line the hook could not write is told with its door.
Fix, 121 bytes against 122 now, so the room after w/t-11696QAK becomes 3 and nothing is cut:

    - A question to the owner is an `ask_owner` line, note `q:<slug>`, the same on a repeat; a hook writes the app window's.

## Seam and class notes

class completeness: walked -- the forms of a token (mail, web address, path, dot file, key with `=` and `:`, host, snake name, full-width signs, ellipsis, sentence end); the states after `session_end` (nothing, budget mark, git refusal, cap warning, prepare, hand ask, torn line); the session id (none, a list, a path, a NUL); each neighbour file broken in turn

- What ordinary questions lose now: a token like `and/or`, `да/нет`, `т.е.`, `Node.js`, `session_end`, a file or branch name. Measured on 454 recorded window questions (266 distinct texts, the transcripts on this machine): the fix changes 11 slugs, makes no two more questions share a slug (10 before, 10 after), and leaves none as the bare `question`. G2 changes none of them further. The loss is acceptable.
- Exit 0 with a broken neighbour: holds for a syntax error in dispatch_line.py and in journal.py (told with the door). It does not hold for `_io.py` and `hio.py`: exit 1, since the guard itself lives there. This is so in every hook of the folder; on PostToolUse exit 1 blocks nothing. No fix asked here.
- Sibling, outside this node's files: `forge/hooks/budget.py` imports `usage_line` outside its guard, `forge/hooks/foreign_write.py` imports `budget` so, `forge/hooks/codex_hook.py` imports both hooks so. Run with a syntax error in the imported file: exit 1, no `hook_failed` line. A slip in budget.py therefore turns off the write guard too, with no journal line. For the Lead: a sibling builder in this round, or a node with an executor.
- Q3 seams: fit -- the hook, its page, its two rows and one rule line; nothing reordered
- Q5 tests: fit_with_fixes -- the rows above; 73 nonblank test lines for 87 of code (75 for 88 after the fixes). Time: 12.0, 10.0 and 11.5 s in three runs on this busy machine, 13.3 to 14.6 s with the fixes; the limit of a new file is 10 s and CI has not timed it. Read the file's time in the CI run; if it is over, cut `(ASK, {"questions": []})` first, then `(WRAP, {})`
- Q6 DUPLICATION AND CONSISTENCY: none found: `closed` reuses `journal.load`, `journal.no_work` and `HIO.journal_root`; its reading of "last working line" agrees with `session_start.py::neighbours` and `nb_parts`; grepped `session_end` over forge/tools and forge/hooks, no other function answers "is this session closed"
- Q7 CODE QUALITY: none found: the fix diff read whole; no function over 15 lines, no unread result
- Q9 ratchets: fit -- no baseline or budget row touched; the rule bytes: 63,154 of 63,187 here, 63,177 on w/t-11696QAK, so 2 left when both land
- Q10 VARIETY: fit_with_fixes -- G1 is the one state without a way out
- Q12 one road: fit -- nothing new names a project or a host in a shared mechanism
- docs line: fit -- journal.md is changed as the commit says

## Spot-checks

probe: `mutate_once.py`, three mutants, each with a green control, in a scratch clone of 14d59f337
- `not j.no_work(...)` dropped from `closed`: killed (row `session_spend`)
- `except` of `closed` returns True: survived (G1's row)
- `_` taken out of `ADDRESS`: survived (G2's `my_file`)
A first call of the three was refused by the runner for the form of `--test`; no mutant ran in it. That the new rows kill the two survivors is by reading, not run: the limit of three is used.

replacement texts: G1, G2, G3 re-read; not re-read: none. G1 and G2 were applied in a second scratch clone: 17 passed; the hook run there on closed, closed with two questions, a torn line, a hand line after the close, no session id, a list as session id; the slugs of the forms named in G2. G3 was counted in bytes and read as the Lead reads it.

## Requests

- Owed before the merge, as the first verdict says: the CI run of the branch's pull request. The branch is not on origin and has no pull request.
- Still open from the first verdict: that the host calls this hook for `wrap_up` is estimate, not verified; the Lead checks it at the first window question after the merge.

## Trail

- Read: the first verdict whole; `git show 14d59f337` whole; ask_line.py, test_ask_line.py, dispatch_line.py whole; hio.py; `_io.py` (tool_module, guard, journal_root, journal, run_root); journal.py (events, MARKS, load, no_work); session_start.py (neighbours, nb_parts); retro.py (SLUG and its use); TESTING.md; the critic section of ROLES.md.
- Hook runs into scratch repositories: 21 payloads and states on 14d59f337; the same set on the fixed copy. A stand-in `raise SystemExit` in a neighbour gives exit 2; neither dispatch_line.py nor journal.py exits at import, so no finding.
- `python -B -m pytest -q -p no:cacheprovider forge/tests/test_ask_line.py` on 14d59f337: `16 passed in 12.02s`, `16 passed in 9.95s`, `16 passed in 11.48s`; on the fixed copy, final text: `17 passed in 14.60s`, `17 passed in 13.32s`.
- The reviewed folder after the work: `git status --porcelain` prints nothing, HEAD 14d59f337. Nothing was written to the real journal.
