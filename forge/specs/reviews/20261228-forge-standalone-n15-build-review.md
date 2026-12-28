# Review: build of node N15, the board's areas from the project's data (diff gate, t-11290ZSB)

Reviewed: `a0af454b7..f9f3a779954d`, the node's files, branch `w/t-11288ZSB`.

**node N15 build: fit_with_fixes -- built as drafted; reading the body first opened two gaps in `do_POST`, and a repaired data file leaves its error text on the page**
blocking: 0; apply all four this round

## Findings

1. **`forge/board/serve.py:312-314`, `do_POST`. Does not block. A body that never comes now holds a thread for ever, before the Host and Origin checks.**
   - Input: a foreign `Origin`, `Content-Length: 100`, one byte sent. Before the third commit: 403 at once. Now: no answer in 4 s; the read has no time limit. With a good origin it hung before too.
   - Text: under fix 2, one block.

2. **Same lines. Does not block. A `Content-Length` of more than 4300 digits ends in a traceback and no answer.** `int()` raises outside the `try`; before, the answer was 409.
   - Replace `        size = int(size) if size.isdecimal() else 0` with:
     ```python
             size = int(size) if size.isdecimal() and len(size) < 20 else 0  # int() raises on a number of thousands of digits
             self.connection.settimeout(10)  # a body that never comes must not hold the thread; http.server then closes the connection
     ```
   - Test row, in `test_do_post_gates_and_change` after the line ending `== [400, 400, 400]`:
     ```python
             assert [post(b"", **{"Content-Length": n})[0] for n in ("junk", "9" * 5000)] == [400, 400]
     ```
   - Run: the row is red on f9f3a7799 (the connection closes with no answer), green with the fix. A short body closes within 14 s, for a good and a foreign origin. The time limit gets no row (10 s).

3. **`forge/board/board.js:529-535`, `load`. Does not block. After the key is repaired the cards come back, and the red text "key board_areas: missing" stays beside them.** Seen in Edge, with the key broken on an open page and on the first load. `load` never cleared the notice; the node adds a second way into it.
   - Replace the function with:
     ```js
     let loadFault=null; // the text of a failed read; the next good read takes it off the page, and no other message
     async function load() {
       try{
         const res=await fetch("/api/board"), payload=await res.json();
         if(!res.ok) throw Error(payload.error||"Не удалось прочитать реестр.");
         install(payload);render();
         if($("#notice").textContent===loadFault) {$("#notice").textContent="";$("#notice").className="";}
         loadFault=null;
       }catch(err){loadFault=err.message;message(loadFault,true);}
     }
     ```
   - Run in Edge: the text goes in both cases; the error of a refused save stays through a reload.

4. **Leftovers of the node's own lines. Does not block.**
   - `board.js:565`: after `if(!data) return;` the second test is dead. `if(data)render();});` becomes `render();});` on that line only.
   - `test_serve.py:9` now imports `pytest` for the file. Delete the five lines `    import pytest` inside functions (46, 57, 122, 204, 310).
   - Run: hash change works in Edge; `20 passed`.

## Verdict lines

- Q1 spec fit: fit -- sections 2 to 6 as written
- Q2 silent points: fit_with_fixes -- fixes 1, 2
- Q3 seams: fit -- `worklist-rows.yaml` equals the old file once the five `tone` and `open` fields are taken out
- class completeness: (Q4) fit -- axis 1: `project.read` is the one reader of the data file, `words.read_registry` of the registries. `do_POST` walked: absent, zero, junk, negative, signed, huge length; short, oversized, non-object, broken body
- Q5 tests: fit_with_fixes -- both probes killed; the row of fix 2 is missing. Nonblank added lines: 70 test (moved test not counted) against 83 code; estimate 59 and 69. No row to cut
- Q6 duplication: none found -- grep for `Content-Length`, `rfile`; `chat_gateway.py:534` is another server
- Q7 code quality: fit_with_fixes -- fix 4; `do_POST` complexity 11, 12 with fix 2
- Q8 hygiene: n/a -- no package file
- Q9 raises: fit -- none; seven ties rows leave, none appears
- Q10 architecture: fit -- no AR-n touched; frame I2, I3, I4, I7 hold. VARIETY: an unknown area or scope stops nothing
- Q11 judgment in code: fit -- shape and joins only
- Q12 one road: fit -- no project name in the board, the mods or `test_serve.py`; `check_coverage.py` is the project's file
- factory node: n/a -- nothing under `factory/`
- otherwise: fit_with_fixes -- tried: `#zzz`, an epic in area `nowhere`, a key repaired later (fix 3), a peer that stays silent (fix 1)
- one row, two, three, none: fit -- one: its label, no switch, 21 epics; two: 13 and 9; three: the switch takes two lines; none: the neutral page
- epic and answer of an area in no row: fit -- the epic stands in both maps, the answers in every area
- absent area in a hash, old routes: fit -- 11 routes give the same state before and after; only `#gone/backlog` differs, as the draft says
- rows changing while the page is open: fit -- same rows keep the focus; a vanished area falls to the first and clears the filters
- key absent, null, broken; not JSON: fit_with_fixes -- the text names file and key (null and `{}` by T2); fix 3
- older server: fit -- its text shows
- answer's scope, T3: fit -- five rows, probed
- both registries and the revision; bytes before records: fit -- T1 holds both, the race included
- page of this repository: fit -- twelve pairs of page texts differ only in the two marks, epic class names and white space; switch on one line at 1440, 1000 and 700 px
- refused body before the answer: fit_with_fixes -- four threads of 300 each: 65,537 bytes lost 12 of 1200 before, 0 after; 200,000 bytes 22 and 0; 1,000,000 bytes 74 and 4. The bound leaves that rest; no fix asked
- moved coverage test: fit -- 49 lines in both files, one differs (`encoding="utf-8"`)
- deviations the builder names: not answered -- his hand-back did not reach me, his commits name none. I found one, the third commit

replacement texts: 1 to 4 re-read; not re-read: none. Run together in the scratch clone; inputs: the lengths and bodies above, a repaired key, a refused save, a hash change

## Spot-checks

- Views: my own run in headless Edge, both trees; of the builder's pictures, `v5-oven-map` and `v6-absent`, and his twelve pairs of `.html`.
- Open branches and epic colours are the same before and after; a folded branch stays folded after a reload.
- Grep `[Ff]actory|[Фф]абри` over the four files: nothing; control on a0af454b7: eleven lines.
- probe 1: `sorted(...)` of the answers made `list(...)`: `outcome: killed` by `test_snapshot_reads_both_registries`.
- probe 2: `scope_of` returns any area: `outcome: killed`, three rows of `test_answer_scope_by_product` red. Control before both: `20 passed`.

## Trail

- Read whole: the draft, its review, `board.js`, `test_serve.py`, the node's diff. In part: `serve.py` (from line 145), `project.py`, `words.py`, `TESTING.md` item 5, the builder's `views.mjs`.
- Runs: `test_serve.py` 20 passed, before and after the fixes; `test_home.py -k coverage` 8 passed. `lint`, `size`, `clone`, `suppress` ratchets exit 0 on the fixed clone; it has no base, so raises were not judged.
- Not run: CI (no run of the branch exists); so `crap` (stale rows too) and `vulture` are unjudged.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11290ZSB-1` (`fix.py`, `post.py`, `load.py`, `see.mjs`, `see2.mjs`). Servers and browsers stopped; worktree untouched.
