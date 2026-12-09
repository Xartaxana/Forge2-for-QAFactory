# Review: slim2 part3b draft (P2B-1..59), plan gate -- critic t-9877JGZ, 09.12.2026

subject: forge/specs/20261209-slim2-part3b-draft.md against forge/specs/20261209-slimming-pass-2-rulings.md (L-200HOU; W-419HOU, W-420HOU, D-54HOU, D-55HOU); targets part3b (C4-1, C4-3, C4-9, C4-13, C4-14) and part10 (A34, A35) at HEAD.
base: reviewed at 90966148; HEAD moved to 7d23bb53 during the review, and `git diff --stat 90966148099b HEAD` touches neither target file (it adds the P2D draft, plan.json, the worklist and a journal).

## Verdict lines

- P2B passages: blocker -- two stale readers of things this draft (or its sibling) removes are left with no executor (F1, F2). The 59 passages each carry out their ruling.
- class completeness: axes walked are the conductor word, implicit holders (seam, fallback, agent_path, rung, ladder, E5, split), the P2-7 words (`rolled-back`, `factory.retired`, `previous_tree`, `(b')`, T), heading anchors and K-ids. Neighbours checked: the C4-1..C4-15 cards in part3b, part10 A34/A35, part4-2 A19, the frame index, factory-design.md, and the other three drafts after a simulated apply. Two misses (F1, F2).
- fit to the rulings: fit_with_fixes -- every New traces to a rulings line. The two choices the draft closed itself (section 4) go the safe way (F5 names what is still unstated).
- one road: fit -- no language, project or case branch is added. `project differs:` and `free agent:` are copied from the rulings head.
- factory node: fit -- `project differs: n/a -- package-internal` and `free agent: no` carry the rulings' answers.
- VARIETY: fit -- an unknown answer class leads to no row, which is read as FIXES and judged by the exit gate. A row that fails a code check goes to `no_move` and then to her `dead_end` question: no silent default and no pass.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the `dead_end` text contract is written in full twice (F4).
- CODE QUALITY: n/a -- spec passages, no code. none found: Grep of the News for line refs, plan keys and `conductor` (0).
- tests: fit -- K2, K5 (new meaning), K3/K6 of C4-14 and the two C4-1 test rows give one row per new behaviour. No duplicate row: K5 chains from K2 and does not restate it.
- probe: none -- plan gate (a passage draft, no code, no tree to mutate).
- failure_class: recon (the readers search missed two holders; the dispatch was right).

## Findings

1. **Blocking. A stale reader of `rolled-back`: part4-2 A19 Delivers (THE INSTALL STEP).** The carrier is `forge/specs/20261125-forge2-light-factory-spec-part4-2.md`, the A19 line holding «after `new`, `replaced` or `rolled-back` first running that copy's `factory version` once». P2B-44/49 remove the state `rolled-back`. Draft section 6 answers this reader with "changes in P2C's stream". That is false: I simulated P2C's 51 passages and the line still holds `rolled-back`, and `rolled-back` does not occur in the P2C draft at all. Failure scenario: the A19 builder writes a continuation branch for an install state that `install` can no longer print. Fix: one passage Old «after `new`, `replaced` or `rolled-back` first» New «after `new` or `replaced` first». The executor is for the Lead to name: P2B can take it, since P2-7 is its ruling and it would mean one more target, or P2C can. The draft's readers line must be corrected either way.

2. **Blocking. A stale reader of A1's 3rd rung: part3b C4-9 keys K6.** «K6 a story with a `cut` at the 3rd rung -> its transcripts in `-transcripts.zip`». P2C-6 makes the 2nd cut the `dead_end` question, and P2C-10 sets "at most 2 cuts per debt set before her `dead_end` answer" (ruling 1 (c): "rung 1 ..., then the `dead_end` question"). So no 3rd rung exists after the pass. This line is in a card this draft targets: it is a neighbour in the same artifact (class completeness). Scenario: test_collect builds a fixture that reaches a third cut, a state A1 no longer produces, so the row tests nothing real. Fix: a P2B passage in C4-9 K6, e.g. New «a story with a `cut` that reached A1's `dead_end` question». The exact words are the designer's.

3. **Non-blocking. A trail clause in a live line (P2B-36).** «E5's fallback row gone with its writer» in the C4-9 amends line records history. The amends line should only name what C4-9 amends, and section 5 says "Listed trails: none". Fix (part3b C4-9 amends, via P2B-36): drop the clause, or list it as a trail.

4. **Non-blocking. Two homes for one contract (P2B-6 and P2B-18).** C4-1 THE DEAD END and the C4-3 per-form entry both spell out the full code-filled text: stage and group, debts by plain name with the refusal verbatim, what was tried from the journal, and the three options with the cap variant. If one is edited later, the two drift apart. Fix (P2B-18): keep the C4-3 row to what is form-level (class, fixed options, never in comparison|night) and point to "C4-1 THE DEAD END" for the text, or the other way round.

5. **Non-blocking. The next road after a fault or cut during move (a) is not stated (P2B-47, P2B-53; ties to Q5).** K3 says "the next road per Delivers 6", but the new Delivers 6 has no road for a partly removed V. Traced: on Windows, a lock in V can make the remove fail part-way, START.md may already be gone, and STATE then reads "P or V present, not a package -> R9". If START.md and `bin/` survive, V still counts as a package and (a) removes it again. Fix: one clause in Delivers 6 and in K3 stating that road. It follows from STATE and the R9 kept whole, so it adds no design.

## Seam and class notes

- K5 (Lead's question): P2B **keeps** the id C4-1 K5 and gives it the dead-end key. What the rulings remove whole is the behaviour "returned nothing twice"; P2B-9 removes that behaviour. Every live reader of the old meaning is inside a P2D Old: part8 A28 (b) and the A28 test row (I checked that both offsets fall inside P2D Olds). The new K5 tests exactly "comparison -> `stopped`, debts named, nothing asked", which is the C4-1 behaviour that part7 A27's row cites. So P2C-49 should keep K5 in «K1, K4, K5», as P2C's own readers line foresees ("the Lead restores it in P2C-49").
- Heading: P2B-1 New reads exactly «### C4-1 Launcher, states», matching P2A-16 (index row) and P2A-40 (anchor `#c4-1-launcher-states`). The only other reader is the unapplied draft `20261208-spec-walk-p2a1-draft.md`, which its applier rebases.
- part10 ledger rows (P2B-56, P2B-59): keep both, not trails. Each ledger row maps PA rows to a live home ("stops are C4-3 (...) and A5"; "transitions are `run_stage.py`'s"). The rulings' holders map lists "part10 4 (A34 1 a ledger row, A35 3)" as holders to change, and it marks a trail explicitly where it means one ("part2 C1-1 1 (a trail, stays)"). Dropping them would also break the edge "no conductor text left except listed trails": the draft lists none.
- P2B-43 (R4b gains V) is not beyond the ruling. P2-7 sends a rollback to "the door of R4b". Without the refusal, running V's executable would reach (a) "V removed": on POSIX it removes its own folder, and on Windows the locked exe fails after other files are gone. The refusal is the safe direction.

## Questions

- Q1 (frame index row): settled by P2A-16, option (a). The New drops `f/craft/conductor.md` and the heading words. Nothing for the Lead.
- Q2 (factory-design anchor): settled by P2A-40, option (a). It must apply together with P2B-1. A sibling P2A does not hold: factory-design.md line 39, the Russian «Дирижёр помогает только с препятствием», is live conductor text in a file P2A edits. Named for the Lead with its file.
- Q3 (producers): F43's live writer is P2A-28, and C3-1's `person_words` writer is P2A-22. The class table, however, has no carrier: it is not on the `questions` page of C2-2 (part2b Delivers, `questions` rules). Grep of part2b for `fixes|reopen|disagreement|remark` matches only one unrelated line (control: the same Grep finds `questions.md` in C2-2). No draft has a C2-2 passage: P2A touches only part2b C2-8. This is option (b), a producer with no node. Proposed node for the Lead to open, P2A stream (part2b C2-2): one clause adding the class table (OPTION, FIXES, REOPEN, STOP, REMARK, the doubt follow-up) to the `questions` rules, as rulings 1 (a) says ("takes the class table from `conductor.md`").
- Q4 (class of `dead_end`): inside the rulings; no Architect needed. C4-3's kept rule says "a fixed form carries its class in its row", and `dead_end` has code-fixed options, so it needs a class in its row. Option (b) breaks C4-3's pairing, where only `notice` and `collect` go without a class and a class-less form carries no options. Option (c) needs a debt-to-class mapping that does not exist, which would be new design. `stop_word` is the PERSON CLASS that matches "go on or stop". `stop_word` has no other reader (Grep over the parts and RULES: only C4-3's table). The Architect may still overrule.
- Q5 (cut during "remove an older V"): inside the rulings, as drafted. P2-7 keeps R1-R9 whole and states "P or V is a package at every point", and option (a) satisfies both. Option (b) changes STATE, a kept item, so it is design and only the Architect can buy it. It truly needs the Architect only if the Lead wants to avoid her hand once after such a cut. Either way F5's clause should state the road.

## Per passage

- executes its ruling: P2B-1..5, 7, 8, 10, 11, 13..17, 19..35, 37..59.
- executes, with a closure that follows from the rulings: P2B-6 (the performer of a `run_stage.py`-raised question = that of the stage it stopped, from 1 (b) "her free words take road (a)"; a row failing a check -> `no_move`, the move HEAD's test row already gives); P2B-9 (K5 reused, see above; `mode: comparison` alone, as C4-1's convention "night rows wait for the night-mode card").
- executes, with a fix: P2B-18 (F4), P2B-36 (F3), P2B-47 and 53 (F5).
- beyond it: none. misses it: none within the passages. The misses are two absent passages (F1, F2).

## Siblings (counted, not fixed)

- After a simulated apply of each other draft: P2A leaves `conductor` on 1 frame line and 5 part 3 lines (P2A names them as trails: revisions, STATUS, N5, fork records); P2C leaves part4-3 1 line (Fix round r3 M3, named) and part4-2 A19 1 `rolled-back` line (F1); P2D leaves 0 in part8 and part5. Every Old of the three drafts matched once.
- The 3rd-rung class: 1 line in the four drafts' targets after apply (part3b C4-9 K6, F2).
- Russian 'дирижёр|дирижер' (Python re.I) under forge/: 98 lines in 18 files. The largest are the plan 53, the host-profile hooks plan 8, a recon file 6, plan.json 5, the overview html 5, owner-words 4. Control: `conductor` under forge/ is 853 lines in the same walk.

## Spot-checks

- Every Old occurs once in its named part: a script counted 59/59 = 1 (P2B-7's Old checked against part3b only).
- Simulated apply: `conductor` left 0 in part3b and 0 in part10; `rolled-back`, `factory.retired`, `previous_tree`, `(b')` left 0. Line counts are unchanged (part3b 300, part10 431); no Old or New holds a newline.
- Implicit holders after apply (Grep -i seam, fallback, agent_path, rung, ladder, split, E5): only the kept `start --route none` road and C4-13's `fallback: agent_path` remain, plus F2 and F3.
- Readers of the old heading (Grep -i `launcher-states-conductor|Launcher, states, conductor`): frame index, factory-design, one unapplied draft (control: the heading itself found).
- Readers of `C4-1 K5`: part8 two hits, both inside P2D Olds (control: `C4-3 K7` found 3).

## Trail

- Read: the rulings whole; the draft whole; part3b lines 5-33 (C4-1), 51 (C4-3 Delivers), 128-142 (C4-9 via grep), 255-279 (C4-14 applied copy); part10 L11, L6, A35 amends; P2A-13, 16, 22, 28, 29, 40, and its sections 7-8; P2C-6, 10, 49 and its readers line; P2D's part8 offsets.
- Scripts: scratchpad/t-9877JGZ-1/olds.py (Old counts, apply, leftovers) and sib.py (the other three drafts).
- `python -B forge/tools/refs.py check` -> tail «legacy rows not judged against a base / refs: green».
