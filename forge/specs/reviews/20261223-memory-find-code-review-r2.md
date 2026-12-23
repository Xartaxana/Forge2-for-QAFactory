verdict: fit_with_fixes

# Re-review t-10863VHO: `forge/tools/memory.py` (L-97), `06c3b4bf..9bb38cf7`

Nine of F1-F11 are fixed; F2 and F4 are fixed in part. The fix brought in three new defects (N1-N3). All open items are "fix before merge".
On today's real data no session has two live sources, so F2 and N1 have no live case now.

## F1-F11

- F1: fixed `memory.py:333-335, 47` -- P2 rerun: the old host block is gone; probe 2 kills the form check.
- F2: not fixed in two cases, main case fixed (`remake`, `memory.py:338-358`) -- P1 rerun: the larger text stays, also when the larger source vanishes with a sound state. Still lost for good:
  (a) the state is broken, the larger source has vanished, the smaller is live: `gone` is read from the state, so it is empty, and the smaller overwrites a longer text of the current form (X1). E7 promises the opposite.
  (b) the larger cannot be read for a moment, the smaller changed: the smaller overwrites (X2). It heals when the larger is readable again, but not if the larger vanishes first (X2b).
  The old code lost the text in both cases too. Fix: `keeps_old` also holds when the state was broken (whether a source has gone is unknown) and when a larger source failed in `largest_readable`. Add one row for (a).
- F3: fixed `memory.py:416-430` -- the forced race: the second run says "another run is refreshing", and the last message is in the text after a later refresh. 48 parallel runs, 0 bad. A killed holder frees the lock at once (X6, 0.1 s).
- F4: not fixed in one case, `memory.py:168-169` -- folder gone: the session stays (X8). `.git` gone but the folder still there (P6 exactly as the first review ran it; a rename or a half-finished delete):
  the session leaves the contents and the search, its text file stays, no message. The ruling names only a vanished folder; the loss is the same. Fix: `or had`, without the `not os.path.exists(top)` condition.
- F5: fixed -- the duplicate rule is removed; P3 rerun: both kept.
- F6: fixed `memory.py:54, 562-567` -- history notes searched, one-word fields not; rows `quince` and `open`.
- F7: fixed `memory.py:467-489` -- guillemets, curly quotes, comma, brackets; `C++` and `foo()` stay literal.
- F8: fixed for the state and for writing a text `memory.py:257-275` -- P7 rerun: exit 0, no temp file left; a text that could not be written is made on the next run (X5). Reading a text: see N2.
- F9: fixed `dispatch.py:746-747`, `calibration.md` K20 -- who runs it and who carries the line are both said. Form of the K20 row: see N3.
- F10: fixed `test_memory.py` -- rows for F1, F2, F4, F5, the lock and the held state; one world for `test_matching`; the repeated line is cut.
- F11: fixed `memory.py:101, 553` -- `band.config_base` and `words.superseded` are called. No row for `CLAUDE_CONFIG_DIR`: accepted, the helper is an existing one.

## New defects of the fix

**N1. A larger source with no messages hides the conversation of the smaller one.** `memory.py:322-330, 354-357`. Fix before merge.
Scenario: a session stands in two folders; the larger file holds only service rows, the smaller holds her messages. `largest_readable` returns the larger with an empty body, and `remake` marks every source `empty`.
X3: in the contents before, `0 conversations; left out: empty 2` after. On a first run no text is written at all (X3b). The old code kept the conversation in both.
It comes back only when the smaller file changes. Fix: go on to the next source when the body is empty; `empty` only when all are. Add a row.

**N2. A text or a lock file that cannot be opened ends every command with a traceback.** `memory.py:347` (`kept` in `remake`), `memory.py:420` (`take_lock`). Fix before merge.
X4: one text held by another program, its source changed: `find` raises PermissionError; the old code named the file and exited 0. `remake` stands outside the `try` of `update`. The state is not written either, so the next run repeats it.
X7: the same when `refresh.lock` cannot be opened (`os.open` in `take_lock` is outside its own `try`). Fix: in `remake` treat an unreadable text as "not written" (one line on stderr, drop the states of `mine`);
in `refresh` treat an OSError of the lock as "searched what is there". Both are siblings of F8.

**N3. The K20 row has one cell too many.** `forge/calibration.md` K20. Fix before merge.
`<found | ничего>` holds a bare `|` inside a table row: K20 has 6 bars, every other row has 5, so the last cell (the weekly reading) falls out of the rendered table. Fix: `\|`, or `<found or ничего>`.

## Verdict lines

Tests: fit_with_fixes -- the rows of F2 (a) and N1 are missing; by reading, no row has one of two sources vanish.
DUPLICATION AND CONSISTENCY: none found in the fix: the lock, the config folder and the superseded map now use the existing helpers.
CODE QUALITY: fit -- no function over 60 lines; `remake` is the densest (21 lines).
One road: fit -- hosts are told apart by file format only.
Factory node: n/a -- nothing under `factory/`.
VARIETY: N2 -- a file that cannot be opened stops the command.
Architecture: AR-13 (`band.config_base`) is named in the code; its reader follows it now.
class completeness: walked every place that writes a text or a state (`remake`, `update`, `write_atomic`, `contents.md`) against source gone, unreadable, empty, archived; state sound, broken, old form, held; lock held, killed, not openable.
Ratchets: no raised row in the diff.

## Spot-checks

- Codex host block: 92 message parts begin with the `# AGENTS.md instructions` header; in all 92 nothing stands after the closing tag, so dropping the whole part loses no words of hers (counts only, real data).
- Archive only, archive shorter, state broken: the longer text stays (X9). Form raised, source gone: the conversation stays (X10).
- A run killed between writing and replacing leaves its `*.tmp` in `text/` for good (X6b). The old code did the same, so it is not counted against the fix.

## Probe

Runner `mutate_once.py --root C:/QAFactory/forge2-wt/t-10860VHO`, target `forge/tools/memory.py`; control `pytest forge/tests/test_memory.py`: `36 passed in 46.02s` (loaded machine). Tree clean before and after.
- 1: `or bool(gone)` removed, `--test` without a row name: outcome: invalid (my call).
- 2: the form check of `keeps_old` removed, `test_old_form_of_an_archived_source`: outcome: killed (AssertionError).
- 3: smallest source first, `test_two_folders_of_one_session`: outcome: killed (AssertionError).

## Requests

- The branch still has no pull request (`gh pr list --head w/t-10860VHO` is empty): no CI run or ratchet result was read.

## Trail

Read: the first review, the spec, `memory.py` whole, the diff, `journal.take_lock`, `band.config_base`, `words.superseded`, `words.judged_texts`; the old `one` and `refresh` at 06c3b4bf.
Scripts, in the session scratchpad: `t-10863VHO-1/p.py` (P1, P2, P3, P6, P7), `t-10863VHO-2/c.py` (parallel), `t-10863VHO-3/r.py` (race; the lock wait set to 0 and the missing late write allowed), `t-10863VHO-4/x.py` (X1-X10),
`t-10863VHO-5/` (the same X run on the old code).
Output, verbatim: `P1 after True` / `P3 kept 2` / `P2 old block still there False` / `P7 0` / `P7 tmp left []` / `P6 after False True` / `runs 48 bad 0` / `race: last message in the text after a later refresh: True` /
`X1 broken=False big kept True` / `X1 broken=True big kept False` / `X2 while held: big kept False` / `X2 readable again True` / `X2b held then gone: big kept False` / `X3 before True` /
`X3 after bigger empty source False 0 conversations; sources read now: 1; left out: empty 2` / `X4 text unreadable: RAISED PermissionError` / `X6 after kill 0 '' 0.1` / `X7 lock not openable RAISED PermissionError` /
`X8 git gone: in contents False` / `X8 folder gone: in contents True` / `X9 archive shorter, broken state: big kept True` / `X10 gone, old form: in True True`.
Old code: `X3 after bigger empty source True 1 conversations` / `X4 text unreadable: 0` / `X1 broken=True big kept False` / `X2b held then gone: big kept False`.
