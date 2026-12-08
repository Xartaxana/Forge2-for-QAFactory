# Plan re-review 3: spec walk L-14 draft r4 (D-39, round 4 of 4) -- critic t-9690, 08.12.2026

Reviewed: the fix diff `git diff fada9b66 77a5a4bc -- forge/specs/20261208-spec-walk-l14-draft.md` (r4 at HEAD 77a5a4b) against verdict t-9684 (`forge/specs/reviews/20261208-spec-walk-l14-rereview2.md`, findings 16-20), D-39 (`forge/owner-words.yaml`; architect queue section L-151), the frame's `at_stop` row (section 2a), part3 C3-5 and C3-6, part3b C4-1 and C4-6. I did not review passages r4 left alone. Under D-39 a blocker after this round goes to the Architect, not to a fifth round.

## Verdict lines

- r4 as a whole: blocker -- 2 blocking findings (21, 22), both in r4 text (F1-d's new source, the section 6 row, choice 13); 1 non-blocking (23, r4 text).
- finding 16 (t-9684): fixed in substance -- F1-d now takes "each stop this story skipped by a waiver, from its skip journal line (`run_stage.py`, C4-1), a revocation after the skip included", and the test row adds "revoked after the skip -> still listed". A revocation leaves the journal line in place, so the case is covered. The new source opens 21 and 22.
- finding 17: fixed -- section 1 adds "`project differs:` C3-5 (F1-d): n/a -- the factory's own stops and waivers" and "`free agent:` C3-5 not worse: a free agent keeps no list of what it skipped".
- finding 18: fixed -- the duplicate row is deleted. The checks table has 10 data rows (count below), and "fewer than two role-written options -> refused with a door (F3)" is the only row left for that check.
- finding 19: fixed -- the Continuity line reads "`executor`, `change`, `undo`: the asker (D-39); `class`: the asker or the row".
- finding 20: fixed -- row 17 reads "C2-2 page; C4-3 | L14-1 (7), applied 3188d47; L14-4, L14-5, L14-6", and row 38 reads "C2-2 page | L14-1 (7), applied 3188d47".
- F1-d buildable from what C4-1 states: no -> finding 21.
- F1-d Olds at HEAD 77a5a4b: found once each. Part3 gives `1 1`; the other 17 spec parts and the frame give `0 0`. Spec parts are unchanged since 00dcf4c: `git diff --stat 00dcf4c 77a5a4b -- forge/specs ':!reviews' ':!recon'` lists the two drafts only.
- one road: blocker -- 21, 22 (a second reader of the story journal beside `dashboard.py`, with no contract for the line and no rule for unreadable input).
- factory node (`project differs:` / `free agent:`): fit -- C3-5 is now answered (17); r4 touches no other card.
- VARIETY: blocker -- 22 (an absent journal or an unparsable skip line leaves the list empty, which reads as "none skipped", and the label becomes "approve").
- DUPLICATION AND CONSISTENCY: blocker -- 21 (the producer, C4-1, and the reader, C3-5, have no shared kind name; the section 6 answer "read only" is wrong); 22 (a second journal parser beside `dashboard.py`, which A27 makes "the one counter"). Nothing else found: `grep -c -i -F stops_waived` over the draft gives 0 (the old source is gone; control: part3 gives 10).
- CODE QUALITY: n/a -- plan gate, no code.
- tests: fit_with_fixes -- the F1-d row needs a fixture journal line whose shape no card states (21), and it has no row for an absent or broken journal (22).
- class completeness: I walked every r4 sentence that leans on the skip line (F1-d New, the test row, the section 6 row, choice 13, the revision line) -> 21. I walked every state of the source (written, revoked, stop re-asked after a reopen, journal absent, line broken) -> 22, 23. I walked every card on the producer-reader road (C4-1 writer, C4-6 kinds list and edges, C3-5 deps, the frame `at_stop` row, the phase order in frame section 4) -> 21.
- probe: none -- plan gate, no new code behaviour.
- failure_class (21, 22): recon. The designer saw that C4-1 gives the line no event name or fields (the dispatch says so), but carried that gap into neither the spec nor section 6. Section 6 answers "read only" instead.

## Findings

21. BLOCKING (r4 text: F1-d New, the section 6 row, choice 13). F1-d reads "its skip journal line (`run_stage.py`, C4-1)", and that line has no contract anywhere in the spec:
- C4-1 says only that `run_stage.py` "writes a journal line and the report line "stop waived by your word <answer id>"". Part3 C3-2 and C3-6 S1 say "skipped with a journal line". The frame says "journals it". None of them gives a kind or fields.
- C4-6 is the card that names journal kinds: `launch`, `observe`, `refusal`, `docs_given`, `label`, `stop_wait`, `no_move` (with fields `stage`, `group`, `error`; writer `run_stage.py`). Its amenders add their own kinds by name (A29: `claim`, ..., `stand_reset`; A27: `spend_warning`; part4-3: `cap_warning`, `cut`, ...). No card names a skip kind. Count over all spec parts: `stop_waived` 0, `stop_skip` 0, `waived_stop` 0 (control: `no_move` 26, `stop_wait` 8).
- So `docs_build.py facts` has no kind to filter on and no field that names the skipped stop. The report line carries the answer id, not the stop id. "The items of each stop" cannot be computed.
- Phase order makes this concrete. C3-5 builds in phase 3 and C4-1/C4-6 in phase 4 (frame section 4: "4 after 2 and 3"). The C3-5 builder writes the F1-d test row against a fixture line whose kind they invent, say `waiver_skip` with `stop`. The phase-4 builder of `run_stage.py` writes a line of their own invention, say `stop_waived` with `id`.
- Concrete failure: both suites pass. In a real story G3.P is waived by q1 and skipped. At G6.P the facts list finds no line it recognises, so "awaiting your word" is empty. Verdict `yes`, the other lists empty, so L14-6 labels "approve". This is the output findings 14 and 16 blocked.
- Section 6 row "`run_stage.py` skip journal line (C4-1) | `docs_build.py facts` (new) | changes in F1-d: read only" is wrong: the producer's contract has to change, or the reader cannot read it. C3-5's deps line ("C3-1 ..., C3-2 ..., C3-6 (... `stops_waived` ...), C3-7") gains a C4-1/C4-6 input that F1-d does not add.
- Fix (for the Architect; one of these):
  (a) One clause in C4-6 Delivers, which the draft already edits (F1-c): kinds add `stop_waived` (fields `stop`, `answer`; writer `run_stage.py`, C4-1; reader `docs_build.py facts`, C3-5). C4-1's "writes a journal line" becomes "writes the journal line `stop_waived` (C4-6)". C3-5 deps add "C4-6 (journal `stop_waived`)". Section 6 row: "changes: kind and fields named in C4-6".
  (b) Or take the list from `dashboard.py --story <s> --out`, the counter A27 already gives C3-5, with the same kind named in C4-6. This also settles 22.

22. BLOCKING (r4 text, F1-d New). F1-d says nothing about unreadable input. C4-6 defines the journal's unknown states as "no journal -> "no journal for story X"" (K4) and "unparsable journal line -> named with its number, figures over it `unmeasured`, never skipped" (edges). F1-d's "empty when none was skipped" gives the reader one exit for three states: none skipped, no journal, and a broken line. Input: `run_stage.py` is killed while appending the skip line for G3.P, so the line is truncated JSON. `docs_build.py facts`, with no rule of its own, skips the line, and the list is empty. L14-6 then labels "approve", the same output as in 21. This is a silent default on an unknown value (frame VARIETY). It is also a second journal parser beside `dashboard.py`, the reader that already names broken lines. Fix: either fix (b) of 21, or one clause: "journal absent or a line unparsable -> the list reads `unmeasured: <why>`, never empty", plus a test row: "broken skip line -> unmeasured, not empty".

23. Non-blocking, fix in round (r4 text, F1-d New). The journal source keeps a stop listed after the person has confirmed it by an asked approval. The frame `at_stop` row says: "intent changed -> ... stage 1 or 3 reopened, next approval sets it", and "A new answer revokes the waiver from the next stop on". Input: G3.P is waived by q1 and skipped (journal line). At G4 her intent changes, and she revokes the waiver. G3.P is reached again, asked, and approved, so `approved_plan_seq` is set. F1-d still lists the old plan items under "awaiting your word" from the first skip line. The error points toward asking, so this does not block. Fix: "unconfirmed until G6.P or a later asked approval of the same stop", and a test row "re-asked and approved after a reopen -> not listed".

## Seam and class notes

- The draft's own C4-6 clause (F1-c, `docs_given` fields) shows the draft already edits C4-6 Delivers. Fix 21 (a) stays inside cards the draft touches: C4-1 by F1-a, C4-6 by F1-c, C3-5 by F1-d.
- Choice 13's premise ("the C3-6 key history (project-wide)") is the designer's. The journal being per story is true: C4-6 says "append to `<story>/runs/journal.jsonl`". I did not judge the alternative further.
- D-39 rules that the list "gets its producer in C3-5 (clause F1-d)". r4 keeps the producer in C3-5 and changes only its source, so there is no conflict with the ruling.
- Sibling five-projects draft: the P14/P56/P57 seam at G6.P versus L14-6 is named by the dispatch and not reviewed here.

## Spot-checks

- C4-1 skip passage read: "it writes a journal line and the report line "stop waived by your word <answer id>", that stop's own answer"; K9: "no wait, journal and report lines". No kind, no fields.
- C4-6 Delivers and edges read: the kinds list as quoted in 21. The only refusal on an unknown is "label event naming no refusal -> refused by `journal.py`".
- Frame `at_stop` row read whole (the quotes in 23).
- C3-5 deps read: no C4-x input.
- The draft has no note recording the missing kind: `grep -n -i -E "event name|no event|kind|fields"` over the draft hits only rows 6 and 18, L14-4, F1-b, the `docs_given` row and choice 1 (control: those hits).
- Size: 39,934 bytes (`wc -c`), as stated.

## Trail

Read: the r4 diff whole; verdict t-9684 whole; D-39 row; architect queue L-151; frame row `at_stop`; part3 C3-5 (deps, the facts sentence), the C3-2 and C3-6 skip sentences; part3b C4-1 waiver passage and K9, C4-6 Delivers, keys, edges; draft sections 1 (checks table, answers), 2 rows 17/38, 5 F1-a..F1-d, 6, 7 choice 13; the frame section 4 order line.
Commands:
- `git diff --stat fada9b66 77a5a4bc`: the draft 24 lines.
- `git diff --stat 00dcf4c 77a5a4bc -- forge/specs ':!reviews' ':!recon'`: two drafts only.
- Per-file `grep -c -F` of both F1-d Olds over 18 spec parts plus the frame: part3 `1 1`, others none printed.
- `grep -c -i -F` over all spec parts: `stop_waived` 0, `stop_skip` 0, `waived_stop` 0, `stop_waive` 0, `no_move` 26, `stop_wait` 8 (control).
- `grep -c -i -F stops_waived`: draft 0, part3 10 (control).
- The checks table: `grep -c '^| '` gives 11 = header + 10 rows.
- `wc -c` draft: 39934.
- `python -B forge/tools/refs.py check`: in the hand-back.
