# Plan review: the board stays true (t-11220CWD, critic, 27.12.2026)

Reviewed: `forge/specs/20261227-board-freshness-spec.md`, before code.

## Verdicts

- Overall: blocker -- failure_class: spec. Five findings block (F1 to F5). All are small text changes; the design stands.
- 1 Premise: fit_with_fixes -- taking (a) and (b) and leaving (c) is right; the counts are slightly high, and the reach (7 of 49) is not stated (F4, F6).
- 2 Gate G1, G2: fit_with_fixes -- no red without a door found; the door text would be wrong (F2).
- 3 Awkward inputs: blocker -- a wait written where R5 sends it is not read (F1); six inputs missing (F7, F8).
- 4 Prints and rule lines: fit_with_fixes -- places are right, no second home found; R4 fits (+26 of 77 bytes); R2, R5 and H3 need a change (F1, F9, F10).
- 5 Cause table: fit_with_fixes -- the largest cause (24 cards) is reached by no code, only by R1 and R2; an existing field reaches 18 of its cards (F6).
- 6 Mechanism row and detector: blocker -- the detector re-runs the gate itself (F3).
- class completeness (Q4): fit_with_fixes -- walked: the card fields that can hold an id, and both stores (F1, F6).
- Q6 duplication: fit_with_fixes -- no range tool holds a like condition (Seams); a whole-id boundary already exists twice (F8).
- Q10 VARIETY: fit_with_fixes -- an unreadable or absent owner-words file has no stated outcome (F7).
- Q12 one road: fit -- ids only, no language, project or case read.
- otherwise: fit_with_fixes -- tried: card held by another session (skipped in silence, F7); trigger with no base words file (F7); a card changed only in its priority (passes, F8).
- Tests (TESTING.md item 5): fit -- plan about 63 code lines; my estimate of its tests is 55 to 70 lines (one table of 12 rows, one two-commit world, three rows). The branch is not cut, so it adds none. If over: cut H3's row, then H2's.
- probe: none -- a plan gate, no code.

## Findings

**F1, blocks. Section 3 (G1, R5), section 4.** R5 tells a session to put a wait in `--redecide` or a probe and to name the awaited record. G1 reads only `text` and `note_ru`. Input: card `held`, `probe.action` = "after L-70", L-70 closed in the range. Output: no line. `title_ru` and `question` are unread too: before the sweep L-110 named the closed L-102 only in its question.
R5 also contradicts the tool's docstring: `--probe-action` with no `--state` is "what an open card waits for", so an open card may carry a wait.
Fix: G1 and H1 read `text`, `title_ru`, `note_ru`, `probe.action` and `question`. Leave out `discovered_from` (it names an origin; 9 open cards at HEAD name a closed record only there) and `history`. R5 becomes: "a wait stands in --probe-action (an open or a held card) and names the record it waits for; with --redecide the note names it". Add the probe input as a row of section 4.

**F2, blocks. Section 3, `base_check`.** "One door line after them all" is ambiguous, and today's door is `BASE_DOOR`: "merge the base in ... then push". For a G1 or G2 line that is the wrong move; merging main changes nothing.
Fix: `BASE_DOOR` stays on the last `base_problems` line only. The G lines end with their own door, once: `door: python -B forge/tools/worklist.py set <card> --note "<what you checked>" (or its new state), commit the store, run again`.

**F3, blocks. Section 6, detector.** `check --base <last calibration>` is the same function over a longer range. If each landing was green, the card changed in some landing, so it also differs over the week and the reading is empty by construction. It shows only landings that went past the gate. It cannot see an untrue card the gate never flags, nor a note written without looking. COORDINATOR, Cost of a mechanism: a row that reads "the run the mechanism is part of" does not count.
Fix, the calibration row: "weekly: the ten open cards with the oldest last change are read against today's records, words and code; each untrue one is named with its cause (the five of section 1); more than two of ten is a finding; baseline 49 of 96 on 27.12.2026".
Also: `board-named-and-left` is no item of the size ratchet, so the row would print `ignored: ... names no item`, as the product-docs row does today. Extend the existing row `forge/tools/worklist.py` instead.

**F4, blocks. Section 8.** "Gives the same 8 and 46" cannot be met by the function section 3 describes. My recount with whole ids over the same 220 ranges gives G1 8, G2 44, of which 3 are `in_work`, so 8 and 41. F1 and F8 move the numbers again.
Fix: "the simulation is run again with the branch's function; its numbers stand in the hand-back, each difference from 8 and 41 explained by a rule of section 3". Sections 2 and 6: 54 becomes 49.

**F5, blocks. Section 7.** `forge/tests/test_session_start.py` does not exist; pytest stops on a missing path. The cards line is tested in `forge/tests/test_start_tools.py`. Fix the name.

**F6, fix before merge. Sections 1, 2, R1, R2: what the build does not reach.** The spec should say it: on the store before the sweep the triggers named 12 cards, 7 of them untrue, so 7 of the 49. By cause:

| cause | reached by |
|---|---|
| replaced design, 24 | no code: W-860CWD names no card, so G2 is silent; R1 and R2 only (discipline) |
| done, not named or closed, 7 | H3 for a milestone; G1 or G2 only if a record names the card; an exam run or another session's review: nothing |
| a wait or a measured fact, 14 | a wait on a record: G1 after F1; a wait on an event, or a changed number: nothing |
| a question to her, 3 | R4 (discipline) |
| wrong from the start, 1 | nothing |

Two small changes reach the largest cause, with no machinery:
- The card's `doc` field already joins it to the design. Before the sweep 18 open cards had a `doc` in `20261224-story-flow*`; the sweep dropped 16 of them. R1 and R2 should say: "`worklist.py list --state open --grep <file name of each replaced spec>`, then by words". Without `--state`, `--grep` also lists closed cards; held and in_work cards need the same call with their state.
- D-157CWD decides "a large piece keeps one record that points to its goal document; its nodes live in the spec and the journal, not as cards". No rule file says the second half (grep of COORDINATOR, BOOT, CLAUDE.md, `.claude`; control: the same grep finds idea-goal's line); COORDINATOR (A new idea) has the first. Idea-goal says "nodes are opened at step 7", which reads as cards. Add there: "a node is a line of the spec and a dispatch, never a work-list record".

One more trigger measured, a commit message naming an untouched open card: 64 flags, 3 of the 34 cards the sweep closed. Not worth building.

**F7, fix before merge. Section 4, missing inputs.**

| input | proposed outcome |
|---|---|
| owner-words unreadable at the base or the head | cannot judge, exit 2 |
| list at the base, no owner-words file there | G1 still judged, G2 not, one info line (the spec now skips both) |
| flagged card `in_work` | an info line, not red: `<card>: named by <id>, held by <session>`. Skipping is right (a write is refused), silence is not: the range passes once and the holder is never told |
| uncommitted stores (the work-list head is the working tree) | the owner-words head is read from the same tree, never the HEAD blob |
| the work list is unreadable when `words.py add` prints H2 | the record is written, exit 0, `open cards it names: unknown -- <why>`; `worklist` is imported late, since it imports `words` |
| a new card names a record main closed meanwhile | no line; a known residual, to be stated |

**F8, fix before merge. Section 3, "equal in base and head".** Any difference counts as a look. In the 220 ranges at least five named cards changed only in `milestones`, `priority` or `feature` (L-314JGZ, L-537LOQ, L-632EVD, L-440AMX, L-541LOQ) and would pass unread, against the stated error direction.
Fix: a card is looked at when `text`, `title_ru`, `note_ru`, `question`, `probe`, `redecide` or `state` differs, or a new history entry has a note and no `field` key. Name the boundary in the spec and reuse the form of `words.CITE_RE` (no word character or hyphen before the id), adding the hyphen after it; "inside a path" needs `/` on both sides as well.

**F9, fix before merge. H3.** The cut form of the start line points to `worklist.py unclosed`, which prints only `unclosed_cards`. The milestones must be printed there too, by one selection function, or the cut line counts what its command does not show.

**F10, R4 wording.** Replace "put on her list as a work-list record `--for owner` naming the option taken; the Lead gives her that list as one list when she is back, so each decision can be undone." (167 bytes) with:
"put on a work-list record `--for architect` naming the option taken; the Architect checks it and gives her, as one list, only what she alone can decide (W-791CWD); her word undoes any decision." (193 bytes)
+26 bytes: 63136 of 63187. The ceiling counts COORDINATOR.md and BOOT.md together.

**F11, minor. Section 1.** The spec says 10 done and 14 put right. The sweep commit cc65b8741 closed 9 as done and its subject says 16 notes. Reconcile the two, or name the commit that holds the tenth.

## Can a session be red with no door

- Card held `in_work` by another session: skipped, so no red (F7 for the silence).
- Main checkout's local main: the range is the merge base with origin/main, so the pusher meets every session's findings, and so does each author who runs `ci.py --local`. Section 5's "holds no session other than the one whose range closes or decides" is false; there is a door (`set --note` works on any card not held). Reword it.
- Pull request after `git merge origin/main`: two green ranges join into a green one, because the touch is inside the joined range. Others' landings add a red only if they passed the gate unjudged.
- Two pull requests, one closing L-70, one adding a card that names it: each is green, and main's push run can be red after the second landing. The door is the next commit; that run stays red. State it in section 5.
- Cloud session, or a `held` card: `set --note` needs no session id and no state; door open.
- Merge driver: history joins from both sides, so a note survives.

## Seams and class notes

- `landing.py` reads lost ids, `rule_cuts.py` cut rule lines, `refs.py --base` legacy rows, `product_docs.py changes` pages against code: none judges a card left as it was. The nearest is `words.py check`: an open card that cites a superseded W- or D-id is red already. The spec should name it as the neighbour.
- R1 and R3 stand where their move is made; no text on closing a milestone was found in COORDINATOR or the skills.

## Spot-checks

- Simulation, 40 ranges: a 1, b 5, c 8, 7 ranges flagged, 16 s. It flags what section 2 says. Differences from section 3: no `in_work` skip, no left boundary on an id. It takes each first-parent commit as a range, while a push may hold several, so it errs high. None changes the choice.
- Premise script on the store of cc65b8741^: 6 and 7 pairs, 12 cards, as the spec says. Open there: 96, as it says.
- The local range origin/main..HEAD, judged by my copy of G1 and G2: no line.
- Not checked: how GitHub refreshes a pull request's base sha when main moves (estimate, not verified: at each push).

replacement texts: F1, F2, F3, F4, F6, F8, F10 re-read; not re-read: none. No code block handed back.

## Trail

- Read whole: the spec, both scripts, the simulation output, both skills. In part: `worklist.py`, `words.py`, `session_start.py`, `ci.py`, `size_ratchet.py`, `pre-push`, `ci.yml`, `ci-jobs.json`, `mechanisms.json`, `calibration.md`, COORDINATOR, TESTING.md, the readers file; records W-791CWD, W-860CWD, D-157CWD, D-158CWD.
- Run: the simulation with 40; `size_ratchet.py` (rules_coordinator 63110 of 63187); the premise script on HEAD and on the pre-sweep store; `worklist.py check --base origin/main` (exit 0); `ls forge/tests`.
- Own read-only probes in the session scratchpad: `t-11220CWD-fields.py`, `t-11220CWD-probe.py 220`, `t-11220CWD-probe2.py 220`. Last output: `{('G2', 'open'): 41, ('G2', 'in_work'): 3, ('G1', 'open'): 8}`.
- No test suite run; no file written but this one and the scratch files.
