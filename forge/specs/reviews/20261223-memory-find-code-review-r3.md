verdict: blocker
failure_class: capability

# Re-review t-10864VHO: `forge/tools/memory.py` (L-97), `08a69d13`

All five items of r2 are fixed. The fix of N2 brought in one new defect that ends `find` with a traceback (M1, blocks the merge). M2 and M3 are small, fix before merge.
The main choice (a longer text of the current form is always kept) is right.

## Items of r2

- F2: fixed -- X1 (broken state), X2, X2b: the larger text stays. The title can be wrong: M2.
- F4: fixed -- P6 and X8: `.git` gone or the folder gone, the session stays.
- N1: fixed -- X3, X3b: the conversation of the smaller source stays, also on a first run.
- N2: fixed for the refresh -- X4, X5, X7: exit 0, one line on stderr. The search that follows is broken: M1.
- N3: fixed -- the K20 row has 5 bars.

## New defects of this diff

**M1. `find` ends with a traceback when one text cannot be read.** `memory.py:631`, from `kept` at `memory.py:313-315`. Blocks the merge.
`kept` now returns None instead of raising. `talk_hits` still calls `blocks_in(kept(...))` and catches only OSError and ValueError, so None gives `AttributeError` in `blocks_in`.
Scenario Y1: nothing changed since the last run, one text is held by another program: `find` raises and prints no conversation. The code before this diff named the file, found the other session and exited 0.
Y2, the same end: the larger source is gone, the smaller changed, the text is held (the gone source's entry stays in the state). There the old code raised too, in `remake`.
Fix: `kept(...) or ""` at 631, as `orphans` has it. Add a row: a text that does not open while its source is unchanged. `test_unopenable_files` misses it, because its `stuck` session never has a state entry when the search starts.

**M2. A kept text gets the title of the lesser source.** `memory.py:357`. Fix before merge, does not block.
When the old text is kept, its facts are counted from it, but `facts.get("title")` comes from the source that lost. The line is older than this diff; the diff sends more cases through it.
Run: a session named `Real name` with 20 messages, state broken, larger source gone: the contents show `small one`, 20 messages. X9 shows the same with an archive copy.
Fix: use the title of the session's sound state entry when there is one; otherwise the first message of the kept text; a title from the source only when it is a custom one.

**M3. The spec does not say the new rule.** `forge/specs/20261223-memory-find-spec.md`, R3 and E7 (changed). Fix before merge, does not block.
E7 protects only a text whose source has gone, against a shorter archive copy. The code now keeps any longer text of the current form. One sentence in E7 is enough, with the known cost below.

## The main choice

Is there a real case where it keeps a wrong text? None found in the data; two are possible by construction:
- Y3: one live transcript is cut back and then gets a new message. The new message is not in the text or the contents until the transcript outgrows the old text; then it heals. Nothing is printed. The old code followed the source.
  This also means that words removed from a transcript on purpose stay in the text: delete the text file by hand to have it made anew.
- Y4: of two live sources the one larger in bytes has the shorter text. Its messages stay out until it outgrows the other. The old code lost the other one's messages instead, so this is no worse.
Real data, counts only: 52 sessions with a text, 50 texts equal to their source converted anew, 2 a beginning of it, 0 longer than it; 0 sessions with two sources.
The archive's manifest: 343 main transcripts, 183 recorded at two or more sizes, 0 ever smaller than before. So "a transcript only grows" holds on this machine so far.
Losing a whole conversation is worse than a late message, so the choice stands; no code change asked.

## Verdict lines

Tests: fit_with_fixes -- the row for M1 is missing; the changed rows kill all three probes.
DUPLICATION AND CONSISTENCY: none found: the diff adds no helper; readers of `kept` grepped (`remake`, `orphans`, `talk_hits`), the third was not changed with the other two (M1).
CODE QUALITY: fit -- no new function, none over 60 lines.
One road: fit -- no host or project name in the diff.
Factory node: n/a -- nothing under `factory/`.
VARIETY: M1 -- one file that cannot be read stops the search.
Architecture: no AR-n touched by this diff.
class completeness: walked every reader of a text (`remake`, `orphans`, `talk_hits`) and every writer of a text or a state (`remake`, `update`, `write_atomic`) against source gone, unreadable, empty, cut back; state sound or broken; text held on read or on write; lock not openable.
Ratchets: no raised row in the diff.

## Probe

Runner `mutate_once.py --root C:/QAFactory/forge2-wt/t-10860VHO`, target `forge/tools/memory.py`; control `pytest forge/tests/test_memory.py`: `37 passed in 7.95s`. Tree clean before and after.
- 1: an empty larger source is returned (`if True:`), `test_two_folders_of_one_session`: outcome: killed (AssertionError).
- 2: `had or` removed, `test_repository_gone`: outcome: killed (AssertionError).
- 3: `keeps_old` always False, `test_two_folders_of_one_session`: outcome: killed (AssertionError).

## Requests

- `gh pr list --head w/t-10860VHO` is still empty: no CI run or ratchet result was read.

## Trail

Read: the r2 review, the commit, `memory.py` whole, the spec's R3 and E7.
Scripts, in the session scratchpad under `t-10864VHO-1/`: `p/p.py`, `new/x.py` (the r2 scripts, unchanged), `new/y.py` (Y1-Y4), `new/t.py` (M2), `old/y.py` (Y1-Y4 on `9bb38cf7`), `real.py` (counts).
Output, verbatim: `X1 broken=True big kept True` / `X2 while held: big kept True` / `X2b held then gone: big kept True` / `X3 after bigger empty source True 1 conversations` / `X4 text unreadable: 0` / `X5 0 True` / `X7 lock not openable 0` /
`X8 git gone: in contents True` / `P6 after True True` / `Y1 unchanged source, text held, find: RAISED AttributeError blocks_in` / `Y2 larger gone, smaller changed, text held, find: RAISED AttributeError blocks_in` /
`Y3 cut back + new message: newest in text False` / `Y3 outgrown: newest in text True` / `Y4 text of b kept True a in text False` / `title after: ... | small one | 20 |`.
Code before this diff: `Y1 ...: 0 second found True` / `Y2 ...: RAISED PermissionError` / `Y3 cut back + new message: newest in text True` / `Y4 text of b kept False a in text True`.
