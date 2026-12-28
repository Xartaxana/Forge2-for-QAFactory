# Review: the four fixes of node N15 (diff gate, t-11296ZSB)

Reviewed: `39d9ba34f`, read at the branch head `7f8aa3c01` (the merge changes none of the three files).

**node N15 fix commit: fit_with_fixes -- the four fixes stand as the verdict wrote them; the text I gave for `load` misses two cases with an open card**
blocking: 0

## Findings

1. **`forge/board/board.js:535-537`, `load`. Does not block.** `message` writes into an open card, not into the notice, so the notice and `loadFault` can part. Seen in Edge:
   - Fault A stands in the notice. A click on a card brings the window forward and opens the card while the read runs; that read fails with another text, B. Card closed, file repaired: A stays through every later good read.
   - Fault A stands, the file is repaired, a save in an open card succeeds: A stays beside fresh cards until the next focus.
   - Replace lines 535 to 537 with one line:
     ```js
       }catch(err){loadFault=err.message;message(loadFault,true);$("#notice").textContent=loadFault;$("#notice").className="error";}
     ```
   - In `install`, after line 72 (`data.epics.sort(...)`), before its closing brace, add:
     ```js
       if($("#notice").textContent===loadFault) {$("#notice").textContent="";$("#notice").className="";}
       loadFault=null;
     ```
   - Run in Edge on a patched clone: both cases clean; the other cases below unchanged; `20 passed`.

## Verdict lines

- four fixes as written: fit -- each hunk equals its text; one `import pytest` is left, line 9
- slow honest save: fit -- a save working 13 s: 200 after 14.0 s; a body in three parts 7 s apart: 200 after 14.7 s. The limit counts each silence, not the whole body, so the commit message's "at most ten seconds for its body" is loose
- body that never comes: fit -- own and foreign origin: closed at 10.0 s with no answer, no thread left
- length guard: fit -- 19 digits with no body: closed at 10.0 s; 19 digits with 65,537 bytes, 20 digits, 5000 digits: 400 at once
- `load`: fit_with_fixes -- the text goes after a repair; A then B, then a good read: gone; a save's error between two reads stays through a good one, and a bad read writes over it; finding 1
- hash with no data: fit -- nothing thrown; after the repair the page opens the new hash; with data the route changes
- added row red without its fix: fit -- see the probe; the 5000 digits carry it
- class completeness: (Q4) fit_with_fixes -- axis 1: one POST handler; readers that install a reply walked, `load` and `change`: finding 1
- Q5 tests: fit -- probe killed; the time limit has no row, as the first verdict ruled
- Q6 duplication: none found -- grep `loadFault`: one place
- Q7 code quality: fit
- Q9 raises: fit -- none
- Q10, Q11, Q12: fit -- none touched. VARIETY: an odd length is refused, nothing stops
- otherwise: fit_with_fixes -- tried: a slow body, a length of 19 digits, a fault while a card opens (finding 1)

replacement texts: 1 re-read and run; not re-read: none. Inputs: the `load` cases above and a broken first load

## Spot-checks

- probe, runner in a scratch clone: ` and len(size) < 20` taken out: `outcome: killed`, `test_do_post_gates_and_change` red with `ValueError: Exceeds the limit (4300 digits)`. Control: `20 passed`.

## Trail

- Read: the fix diff, the first review, the draft, the three files, Python's `handle_one_request`.
- DoD run in the worktree: `20 passed in 3.68s`; its status is empty before and after.
- Not run: CI and the ratchets.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11296ZSB-1` (`slow.py`, `see.mjs`, `patch.py`). My servers and browsers are stopped.
