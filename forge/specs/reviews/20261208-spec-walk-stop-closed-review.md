# Plan review: short draft stop_closed (D-41, L-152) -- critic t-9704, 08.12.2026

Reviewed: `forge/specs/20261208-spec-walk-stop-closed-draft.md` r1 (task t-9703), at HEAD 6dad3ca. The draft, the L-14 draft, the frame, part3 and part3b are byte-equal between 6013319 and 6dad3ca (`git diff --stat` is empty). I checked it against D-41 (`forge/owner-words.yaml`: kind `decision`, scope `factory`, decided by the Architect), the architect queue section L-152 (and L-149), frame 2a (header, Absent and Unreadable, the state table, the `at_stop` row), part3 C3-1, C3-2 Stops, C3-5, the C3-6 `stops_waived` note, part3b C4-1, `factory/RULES.md` Universality, and the L-14 draft r5 (revision r5, L14-6, the section 6 facts row). Anchors are passage keys (SC1..SC9) and card ids, not line numbers.

## Verdict lines

- draft r1 as a whole: blocker -- 1 blocking finding (1), 6 non-blocking fixes (2-7), 1 note (8).
- Olds at HEAD: fit -- all 9 found once. `grep -cF` gives 1 in each target file, and `grep -oF ... | wc -l` over all frame/part files gives 1 for each. 05681c7 changes only the frame's 2e heading and touches no Old. But the draft's base line is wrong (6).
- New vs D-41: fit_with_fixes -- the two fields, the one writer in the same write as `exited`, the reader through `record.py`, overwrite on a re-asked approval, a revocation that changes nothing, and the journal line kept as a measurement are all as D-41 rules. The one addition, "never by `add`", agrees with C3-1 (`add` writes section rows, never the header). One place is narrower than D-41: D-41 says "every stage", SC7 names two (1).
- edges: no stop fit; answered fit; waived fit; re-asked and approved fit; revoked after the skip fit; absent or unreadable record fit (frame 2a, AR-28); G6.P fit (D-38). Waived G5.P: blocker (1). A re-exit that skips `at_stop`, and G5.P closed by `empty: no_bugs`: fix (3).
- no reader of the journal for the list: fit -- SC7 reads "through `record.py`". The readers row keeps the skip line for the dashboard only. The L-14 r5 grep finds no journal or `stops_waived` source left, only revision history.
- the four D-41 test rows (SC8) and the C4-1 row (SC6): fit -- {waived -> listed; re-asked and approved -> not listed; revoked after the skip -> still listed; unreadable -> the record's error} are word for word the set in L-152. The writer is tested at C4-1's door and the reader at C3-5's door, so they are not duplicates. Fix 1 adds a G5.P row.
- readers: fit_with_fixes -- plan.json and refs.json are answered correctly. A third reader is unnamed: it reads by a built path (7).
- factory node (`project differs:` / `free agent:`): fit -- `n/a -- package-internal` holds (record header, facts working file). The free-agent answer is a real "not worse".
- one road: fit_with_fixes -- one writer, one reader, and no branch by project or language. But the writer's road through `record.py` names no function that C3-1 delivers (2).
- VARIETY: blocker -- 1 (a waived G5.P falls to an empty list, read as "nothing awaits", and the label becomes "approve"). Also 5 (a value outside the enum has no direction).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- SC7 re-enumerates the frame's `at_stop` list instead of citing it, and the copy already differs from it (1). SC3 against SC2 (4). Two restatements of the mover's skip writes (8).
- CODE QUALITY: n/a -- plan gate, no code.
- seam with L-14 r5: fit -- L14-6 reads "awaiting your word" from `docs_build.py facts` and labels "approve" only when it is empty. Its section 6 row points the list to this draft. The Olds do not overlap: none of the 9 Olds occurs in the L-14 draft or any other open 20261208 draft except the applied p1a/p1c/p2a1/p2d.
- class completeness: I walked every stop id that `stops_waived` may waive (G1.P, G3.P, G5.P; G6.P never; G2.P is `critical` only) -> 1. I walked every move into `exited` (approved, waived, the late-REQ re-exit with NO stop, stale and shortfall relaunch, `empty: no_bugs`) -> 3. I walked every text that states the mover's skip writes (frame `at_stop`, C3-2 Stops, C3-6 note, C4-1) -> 8. I walked the writer road (C3-1 Delivers, library, commands) -> 2.
- probe: none -- plan gate, no new code behaviour.
- failure_class (1): spec -- the dispatch (L-152's enumeration, copied from the frame row) leaves G5.P out.

## Findings

1. BLOCKING (SC7, SC3; frame 2a `at_stop`). A waived G5.P has no items, so the list errs to empty.
- C3-2 Stops says `stops_waived` may waive "G1.P, G3.P, G5.P, G6.P", and L-149 says "G1.P, G3.P and G5.P stay waivable". After SC5, `run_stage.py` writes `stop_closed: waived` for stage 5 like any other.
- SC7 then lists "the items of every stage whose `stages` entry reads `stop_closed: waived` -- sources, understanding and assumptions at G1.P; the test plan, its late REQs and proposed tests at G3.P". It names nothing for G5.P. The frame row names nothing for it either: `grep -n waiv` over every spec part finds no G5.P effect. The positive control: the same grep finds the G1.P and G3.P effects in part4.
- Concrete failure: `stops_waived.G5.P: waived`. `reds` writes two bug drafts, and stage 5 exits with `waived`. At G6.P, facts "awaiting your word" holds no draft. L14-6 reads "approve" (all four lists empty, verdict `yes`). The person approves without ever judging those drafts bug or not. This is the same class D-41 closed: an empty list read as nothing awaiting.
- The copy is also a duplicate. The frame row's list also names "a root: 2e; a mock base: A7". Both are inside the test plan's "Where tests go" (F71 (a)), so nothing is lost today, but two texts of one list already differ.
- Fix, this round, blocks the apply: SC7 cites "the items the frame 2a `at_stop` row names for that stop" and enumerates nothing. SC3 (or a new SC on the same row) adds the G5.P item, "every bug draft awaiting G5.P" (the set the `bug_or_not` body already names), and SC8 gains "a waived G5.P -> its drafts listed". The alternative: if the Lead holds that what a waived G5.P leaves unconfirmed is a frame decision, it becomes a node to the Architect (a follow-up of L-152, executor the Architect) and this apply waits for it. The choice is the Lead's.

2. FIX, non-blocking, before the apply (SC4; section 1 "Who writes"). "set by `run_stage.py` through the library" names no road that C3-1 delivers.
- C3-1's library is "`load(path)`: the one reader every tool imports". Its commands (`init`, `add`, `revise`, `stale`, `empty`, `check`, `bind`) write the header only at `init`. A search for `Library \``, `record.py (stage|move|header|set)`, `set_stage` and `write_header` over every spec part finds only the `load` line, which is the positive control.
- Failure: the C4-1 builder has no function for the move, so it writes `record.yaml` directly, bypassing the lock and the atomic replace. That is a second record writer against P31. Or it adds a function to `record.py`, outside its owns. The `stages` state move has the same gap today, so it is a class sibling.
- Fix: SC4 names the library writer in C3-1 Delivers: one call under the lock and one atomic replace, carrying `state`, `since` and the two fields. SC9 or a C4-1 deps note names it. The draft's claim then has its premise.

3. FIX, non-blocking (SC1, SC5). Which moves write the fields is not decided.
- SC1 says "written ... with the move to `exited`; a stage with no stop has neither; a stop re-asked after a reopen overwrites both". Some moves enter `exited` from a stage that has a stop but without passing `at_stop`: the late-REQ re-exit ("`exited` with NO stop", part4, while `approved_plan_seq` is set) and stale or shortfall relaunches. G5.P can also close with nothing asked ("`empty: no_bugs` closes G5.P", part3 small choices).
- Failure: a builder reading "with the move to `exited`" together with "no stop -> neither" clears the entry on such a re-exit. Or it writes `answered` with no answer id for `empty: no_bugs`, and `check` refuses it.
- Fix: "only a close out of `at_stop` (approved, or waived) writes the two fields; any other move to `exited` leaves them as they are; G5.P closed by `empty: no_bugs` -> neither".

4. FIX, non-blocking (SC3 against SC2). After the apply the `at_stop` row reads "moves the state as on approved, journals it and writes `stop_closed: waived`". SC2 makes "approved" itself write `stop_closed: answered`, and it also sets `approved_plan_seq` at stage 3, which C4-1 says a waived G3.P leaves `null`. Read literally, "as on approved" now means two writes of opposite values. Fix: "moves the state to `exited` with no approval move (`approved_plan_seq` untouched), journals it and writes ...".

5. FIX, non-blocking (SC4 or SC7, VARIETY). A `stop_closed` value outside `answered|waived`, for example in a hand-edited record, has no direction. C3-1 `check` verifies "header complete; every section/field known" but not header values. `docs_build.py` would read the value as "not waived" and drop the items, which is the pass direction. Fix: a value outside the enum -> the record's check error with its door (C3-1), never read as not waived.

6. FIX, non-blocking (draft opening paragraph). "the spec parts at HEAD (unchanged since 00dcf4c)" is false: `git log 00dcf4c..HEAD` over the frame and parts lists 05681c7 (frame 2e pointer). The Olds still hold. Fix: name the base sha and 05681c7.

7. FIX, non-blocking (sections 1 and 3). There are three omissions:
- (a) A third reader of the spec files: `forge/board/check_coverage.py` globs `*light-factory-spec*.md` and reads `### <card id>` headings. A grep for the full file name misses it (a built path). It is unchanged, since no heading changes. Name it in the readers row.
- (b) Section 1 has no variety line. The frame axis 9 (stops, held by key) is unchanged: the key still decides which stop is waived, and the fields record one story's closes. Unknown value -> 5.
- (c) No AR-n is named. Frame 2a Absent/Unreadable is AR-28, the one reader is AR-13, and the one record writer is P31.

8. NOTE (fix optional, part3 C3-2 Stops and the C3-6 `stops_waived` note). Both restate the mover's skip outputs ("skipped with a journal line and the report line"). After the apply they omit the record write. They do not contradict it, since neither says "only". Section 4 names C3-6 as unchanged for another reason (what is waited on). Either add "and the record's `stop_closed`" to both, or give section 4 the line "unchanged: restatements; the writer text is C4-1".

## Seam and class notes

- Comparison/night: the launching model answers stops ("stops only", part3) -> `answered` with that answer id. This agrees with `at_stop`, so no text is owed.
- No story is in flight and `factory/tools/record.py` does not exist (`ls factory/` gives `RULES.md data`), so no old record lacks the field (RULES: a story in flight is never refused for a new field). No migration is owed.
- Field names are new: `stop_closed` and `stop_answer` occur only in D-41, L-152, the two drafts and the worklist. The positive control `stops_waived` hits 40 spec files.

## Spot-checks

- D-41 text read whole. Its four test rows and its "every stage" are quoted from `forge/owner-words.yaml`. The four rows are also in the queue section L-152.
- Frame Absent: "stage 1 not started; other readers refuse, door `record.py init`". Unreadable: "error with door `record.py check`; never empty (AR-28)". SC7 agrees.
- "a performer batch cannot reach the header": reproduced. C3-1 `add --stage --by --batch` writes "rows as YAML list" to sections.
- Readers of the spec files by name: `grep -rlF 20261125-forge2-light-factory-spec` over json/py/yaml gives refs.json, plan.json and owner-words.yaml. `grep -rlF light-factory-spec forge/board` adds check_coverage.py.

## Trail

- `git log --oneline -5`; `git show --stat 05681c7` (frame: 1 line, the 2e heading); `git log --oneline 00dcf4c..HEAD -- <frame, part3, part3b>` -> 05681c7; `git diff --stat 6013319 HEAD -- <draft, l14 draft>` -> empty; `git diff --stat d88e49c HEAD -- <5 files>` -> empty.
- Olds: `git show HEAD:<file> | grep -cF -- <Old>` -> `1` x9; `cat 20261125-forge2-light-factory-spec*.md | grep -oF -- <Old> | wc -l` -> `1` x9.
- Other drafts: `grep -lF <Old stem> 2026120*draft*.md` -> p1a, p1c, p2a1, p2d only (all applied; their heads and DoD lines read).
- Read: the draft whole; D-41; queue L-152, L-149; frame header, Absent/Unreadable, the state table, `at_stop`, axis 9, P13 line; part3 C3-1 (Delivers, commands, check, keys), C3-2 Stops, C3-5 (facts line, deps, keys, edges, test), the C3-6 note, small choice "`empty: no_bugs`"; part3b C4-1 (Delivers, `at_stop`, test); part4 late-REQ passage and F71 (a); L-14 r5 (revision r5, L14-6 New, section 6 facts row); RULES Universality; `forge/board/check_coverage.py` `verify()`.
- Searches: `grep -n waiv` over all spec parts (no G5.P effect; G1.P and G3.P effects found); `grep -n G5\.P`; `grep -n "\`stages\`"` (frame only); the library-writer grep (only `load`); `grep -rlF stop_closed|stop_answer`.
- Line endings: frame, part3, part3b and the draft have 0 CRLF lines (LF kept).
