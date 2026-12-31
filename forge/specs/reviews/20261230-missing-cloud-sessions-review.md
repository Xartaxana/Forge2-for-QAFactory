# Review: `talk_share.py missing` names the cloud sessions started from here (t-11739QAK)

Under review: commit 79d7ddc33 on `w/t-11737QAK` over eb1a91ee7, against row F30 and the builder's dispatch (t-11737QAK).

commit 79d7ddc33: blocker -- the app's note has a second form the code does not know; one real session of this project is named by nothing today (F1)
failure_class: spec -- the dispatch measured one form of the note and gave it as the note; the builder built that form rightly

## Findings

**F1 (blocks). A session whose only note says "ended a turn after your message" is never named.**
`forge/tools/talk_share.py`, `NOTE` (lines 75-76) and the byte filter in `started` (line 544) both ask for `ended its first turn`.
When a cloud session is written to before its first turn ends, the app writes only the other form:
`The cloud session for task task_... ("...") ended a turn after your message. ... list_events takes session_id session_...`.
- Measured on this computer's real transcripts (401 Claude sources, 9 of them archived; host blocks in a user's message, this project's by `memory.why_out`): 41 ids stand in the notes, 31 in the first form, 10 only in the second. The code takes 31.
- Of those 10, seven are named through a commit message, two have their text in the branch, and one (its id ends in `bNFCTA`) stands in no commit message, has no text here, none in the branch, and is not in the builder's list of 50. That is the very case of row F30: input is that transcript, output lacks the id, and nothing says so.
- Surface: the wording of the app's note. Neighbours walked: every host block of a user's message that holds the words "cloud session". There are four kinds: the two above; "The user started your suggested background task ..." (42, no id in any); one note on a local session. No third form with an id exists today. The replacement asks for the block's opening and the `list_events` clause and not for the words of the ending, so a third ending loses nothing.

Replacement, `forge/tools/talk_share.py`, the comment and `NOTE` (lines 73-76):

```python
# the app's note on a session started from this one: "ended its first turn", or only "ended a turn after your message" when it was
# written to before that (measured 30.12.2026: 31 and 10 of 41 ids), so the ending's words are not asked. It is a host block that
# leads a user's message; the same words further on are quoted.
NOTED = "The cloud session for task task_"
NOTE = re.compile(r"<system-reminder>\n" + NOTED + r"(?:(?!</system-reminder>).)*?"
                  r"list_events takes session_id (session_[A-Za-z0-9]+)", re.S)
```

and in `started`:

```python
         lambda blob: NOTED.encode() in blob, take)
```

Replacement, `forge/tests/test_talk_share.py`, in `test_missing_names_what_the_app_said_this_project_started`: the `note` lambda,

```python
    note = lambda sid, turn="its first turn": (
        '<system-reminder>\nThe cloud session for task task_1 ("a (b)") ended %s. That does not mean '
        "the task is done. list_events takes session_id session_%s; if not.\n</system-reminder>" % (turn, sid))
```

after the `s-else` line (a transcript of its own, so the byte filter is held too),

```python
    session(a, "s-b", *talk(root, note("01Wrote", "a turn after your message"), timestamp="2026-12-01T11:11:00Z"))  # its only note
```

and the expected output

```python
    assert run(capsys, root, a, "missing") == (0, "session_01Both\nsession_01Queued\nsession_01Wrote\nsession_01Old\nsession_01Archived\n",
```

**F2 (does not block; fix in this round). The head does not say that a named session may still run, nor which one stays unnamed.**
`forge/tools/talk_share.py` lines 12-13. The new source names a session as soon as one turn ended, and the note itself says "That does not mean the task is done". `take` then writes its text once and for good, and `missing` stops naming it: a cut text would stand for the whole talk. The head says "Take a session that has ended" but not that the list holds others. The other limit: 42 start notes stand against 41 ended ones; one session (`task_b41ff4fb`, started 17.11.2026) never got a note with an id, so no code here can name it by its note. Row F30's words "the app's start note carries the id" are untrue; the end note carries it.

Replacement for the two lines "Take a session that has ended ... or its `take`.":

```
Take a session that has ended: a taken text is written once, no reading, no computer and no text of the session's own replaces
or removes it. `missing` may name one that still runs: the app's note tells only that a turn ended. It does not name a session that
went on after its `send` or its `take`, nor one with neither such a commit message nor an ended turn.
```

Both fixes as one patch, `git apply --check` clean on the worktree: `C:/Users/i_mas/AppData/Local/Temp/claude/s/067827330554/scratchpad/t-11739QAK-1/fix.patch`.

replacement texts: F1, F2 re-read; not re-read: none. F1 was run on a scratch clone: the narrow file 95 passed; the new row is red on the reviewed code (`session_01Wrote` absent) and green on the fix; `started` over the real transcripts gives 41 ids, `bNFCTA` among them. Inputs traced: first form, second form, a string and a list of parts, a queued message, quoted after her words, meta, summary, tool result, assistant text, another project, archived, cut archive. After the last rewording of F2 (docstring only) the two `missing` tests passed. The CI jobs were not run on the patch.

## Verdict lines by question

- Q1 fit to the spec: blocker -- DoD "also names the cloud sessions that this project's transcripts show as started" is missed for the second form (F1). The other edges hold: ids from commit messages first, then newest note first; one print per id; origin/main unreadable is still exit 3; a cut transcript hides no other.
- Q2 silent points: fit -- main transcripts only (every real note stands there); a note counts only in the leading host blocks of a text part, and all 77 real note blocks lead theirs, so this guard loses none.
- Q3 seams: fit -- `memory.py` untouched; `take`, `send`, `find` unchanged.
- Q4 class: fit_with_fixes -- the sibling form of the note, F1.
- Q5 tests: fit_with_fixes -- three mutants killed; the expected values come from the dispatch's edges; one row, no duplicate; the second form has no row (F1). 28 test lines against 53 code lines added, within TESTING item 5. Red before: reproduced by me, since the dispatch carried no such line.
- Q6 DUPLICATION AND CONSISTENCY: fit -- none to fix. `each` now serves `pages_of` and `started`, so there is one walk, as asked. `noted` repeats the meta/summary/sidechain line of `memory.message` (memory.py:236) and the text parts of `memory.spoken` (memory.py:204); reuse is not possible, `spoken` drops exactly the host blocks sought here. `cloud_texts` (talk_share.py:304) has its own older loop with the same skip; it reads no bytes first, so it gains nothing from `each`. Grepped: `BAD_FILE`, `live_sources`, `lzma.open`, `why_out` over `forge/tools`. CI row `clone` ok in the builder's local run.
- Q7 CODE QUALITY: fit -- none found: every new function under 15 lines, complexity at most 10 (`noted`); no dead branch or unread result.
- Q8 line endings: fit -- LF in the files as before; `git diff --check` prints nothing.
- Q9 ratchets: fit -- no row raised in the diff; `size` ok locally. `crap` was not judged locally (coverage not importable); the branch has no pull request yet, so CI has not judged it.
- Q10 architecture: fit -- a forge tool, no AR-n of the factory touched. VARIETY: an unknown wording of the note is dropped silently today; F1 closes it for the ending's words.
- Q11 code or judgment: fit -- code reads the shape of data only.
- Q12 one road: fit -- no language, project or product name enters a shared mechanism; `universality` ok. Factory node: n/a, nothing under `factory/`.
- otherwise: the ending of a turn -> tried "ended a turn after your message" -> dropped (F1). Host of a transcript -> tried Codex -> skipped, rightly: the note is the Claude app's. Whose transcript -> tried another folder -> no id, as asked.
- size against the need: fit -- 53 added, 10 removed; about 20 are the shared walk and comments, the rest is the note's reader and the project filter. Nothing to cut that keeps the edges.
- docs: fit -- `docs: none` is true: `talk_share` has no hit in `forge/docs`; control, `memory.py` hits two pages there. PAGES.md's sentence is true after F1.

class completeness: axes walked -- wording of the note (four kinds of block, one missed), carrier (string, list, queued message, queue-operation copy, summary, tool result, assistant), source (live, archived, cut, other project, other host), order and repeats, session state (running, never ended a turn: F2). Siblings: archive.py, band.py, memory.py and spend.py read no note, so nothing there shares the defect.

## Spot-checks

- "95 passed": reproduced, 95 passed in 50 s.
- "50 ids, 12 in no commit message": the saved list has 50 lines; 12 of the 31 noted ids are named and stand in no commit message of origin/main. Reproduced from the notes and `git log`; I did not run `missing` itself on the main checkout.
- "one that cannot be read hides no other": the test's cut archive prints the skip line and the later ids stay.
- `pages_of` through `each`: same byte condition, same skip line, same paths.

## Probe

Runner `forge/tools/mutate_once.py --root` on a scratch clone (`scratchpad/t-11739QAK-1/tree`), status empty before and after, control green (95 passed), test `test_missing_names_what_the_app_said_this_project_started`:

1. `why_out(...) is None` -> `if True`: outcome: killed (`session_01Else` appears)
2. `LEAD` guard dropped, `NOTE.findall(str(text))`: outcome: killed (`session_01Quoted` appears)
3. `reverse=True` dropped: outcome: killed (order)

## Trail

- Read: dispatches f30c.txt and f30b.txt, row F30 of table-main.md, the whole diff, talk_share.py 1-125, 296-325 and 430-660, memory.py 60-275, 436-484 and 753-800, test_talk_share.py 1-75, 120-160 and 380-537, the builder's local CI log.
- Ran, read-only on real data: scratch scripts survey.py, s2.py to s5.py (counts of note forms, ids by form, commit, text and branch; start notes against end notes). `s4`: `46 ... ended a turn after your message`, `42 ... The user started your suggested background task`, `31 ... ended its first turn`, `1 ... The session "..." you started`; `all ids 41 old 31`. `s5`: `fixed code ids 41 True`; `started 42 ended 41`.
- Red before, eb1a91ee7 with the new test file: `At index 1 diff: 'session_01Both\n' != 'session_01Both\nsession_01Queued\nsession_01Old\nsession_01Archived\n'`, 1 failed.
- The reviewed worktree: `git status --porcelain` empty at the end.
