# Review: slimming pass 2 passages for part 8 and part 5 (P2D-1..98) -- t-9879JGZ, critic, 09.12.2026

reviewed: `forge/specs/20261209-slim2-part8-5-draft.md` at bab6e1f72ac3, against `forge/specs/20261209-slimming-pass-2-rulings.md` (D-54HOU, D-55HOU, W-419HOU, W-420HOU) and the target files at HEAD (part8 = `forge/specs/20261126-forge2-light-factory-spec-part8.md`, part5 = `forge/specs/20261125-forge2-light-factory-spec-part5.md`).

## Verdict lines

- draft P2D-1..98: blocker -- one passage (P2D-44) corrupts the bullet structure of A29 LOCKS AND ORDER when applied as its own form rule says; every other passage executes its ruling. failure_class: capability (one-token fix, finding 1).
- P2D-1..3, 8, 10, 15, 16, 18, 22, 24..28, 30, 31, 71 (P2-1, A28 ways-out check): executes its ruling.
- P2D-4, 9, 11..13, 17, 19..21, 23, 29, 72, 80 (rulings 1 (a), 1 (b)): executes its ruling.
- P2D-14 (FOLLOW-UP LIMIT): executes its ruling, wording slightly beyond it (finding 4, not blocking).
- P2D-36, 53 (A29 (a) LIVENESS, K17; fork Q1): executes its ruling -- see Q1 below.
- P2D-37 (kind `conductor` leaves the lease text): executes its ruling.
- P2D-5, 7, 32..35, 38..43, 45..52, 54..58, 75, 77, 83 (P2-6, D-55HOU): executes its ruling.
- P2D-44: misses its form -- the ruling's content (S7 goes) is right, the Old is not the whole line (finding 1).
- P2D-59: executes its ruling, leaves a stale clause beside its New (finding 3).
- P2D-6, 60..70, 73, 74, 76, 78, 79, 81, 82 (P2-2, A30 warnings): executes its ruling.
- P2D-84..95, 97, 98 (P2-5, A25 replay by reference): executes its ruling.
- P2D-96 (part5 implicit `no_move` on a second replay timeout): executes its ruling (rulings section 1 holders list names it; 1 (b) "a second test timeout on the same obligations").
- Q1 (draft section 5): answered -- the rulings fix (a), the 2nd break; not a real conflict for the Architect (opinion below; the decision stays the Lead's).
- class completeness: the draft's own targets walked (conductor 13 -> 0 in part8, 0 in part5; every removed key, state, event and heading grepped over `forge/`); two holders of a removed key outside both targets are carried by no slim2 draft although the draft's section 8 says they are (finding 2).
- tests (Q5, plan reading): the A28, A29, A30, A25 `test:` and `keys:` rows lose exactly the rows of the removed mechanisms and gain one row per new behaviour (sole holder's block, `stand.py reset` exit 0 / non-zero, holder dies in its reset, 1 MiB copy); no duplicate row found; no expected value invented (1 MiB is a size with no threshold to straddle, AT/BEYOND no longer owed since the limit left).
- one road: fit -- no language, project or case is put outside a shared mechanism; a long reset now rides A1's caps for every project alike (D-55HOU), a huge script is copied whole for every project.
- factory node (`project differs:` / `free agent:`): fit -- both answered in the draft head and in each card's own rows (A29 project differs gains the long-reset line, A25 keeps its line).
- VARIETY: fit -- axis 7 loses `stand.reset_timeout_s`, no unknown value gains a block, silent default or hand-off; the unreadable-timeout default (600) leaves with its key.
- duplication and consistency: none found: grepped `stand.py reset`, `dead_end`, `tried: none in the journal`, `sole holder` over both applied texts; each road is told once and cited elsewhere.
- code quality: n/a -- passage draft, no code.
- probe: none -- plan gate on a passage draft; no new behaviour in code, no runner with `--root` (tool: none yet).

## Findings

1. BLOCKING (fix before apply). P2D-44, part8 A29 LOCKS AND ORDER, the bullet `    - S7. Take L1 (waited, C3-1; ...`. The draft's form says "(line)" means "the Old is a whole line, deleted with its newline", but the Old starts at `- S7.` while the line at HEAD starts with four spaces (Read: the bullet is indented under LOCKS AND ORDER). Applying Old+newline -> "" leaves those four spaces in front of the next line, so `    - Other takes, each L2 alone ...` becomes `        - Other takes ...`, nested under P2D-43's new RESET BY THE HOLDER bullet. I applied all 98 passages in order to a copy (script and output in the trail): P2D-44 is the only passage my whole-line check flagged. Fix: make the Old include the four leading spaces (`    - S7. Take L1 ...`). No other "(line)" passage (P2D-3, 6, both table rows at column 0) has the defect.

2. Not blocking for this draft; class residual. The draft's section 8 says `reset_timeout_s` in part 3 C3-6 is carried by P2A and in part 4-2 A9 by P2C. At HEAD, `reset_timeout_s` appears in part3 (C3-6 key `stand` row: "`sharing`, `reset`, `reset_timeout_s`, absent as A9 and A29 say") and in part4-2 (A9: "A29's `sharing`, `reset`, `reset_timeout_s` (A29 LEASE UNIT)"), and `grep -c -i reset_timeout_s` over the three other slim2 drafts prints 0, 0, 0 (positive control, same call: this draft 10). P2C's part4-2 passages touch A11-A14 and A22 only. After all four drafts apply, both cards will still name a key field that D-55HOU removed and that A29 no longer defines. This is a stale reader of a removed field. Proposed node, owner the Lead: two passages, one in the P2A fix round (part3 C3-6 row) and one in the P2C fix round (part4-2 A9 key list), each deleting the field name `reset_timeout_s` and its comma; and correct this draft's section 8 so it no longer names P2A and P2C for that field. While checking I also found two smaller misstatements in section 8. Frame 8 holds no `replay_max_bytes` row at HEAD (grep over the frame file: 0; control `replay_rewrites_max` in part5: found). That row lives only in the unapplied spec-walk p3a draft, and its applier rebases it. Part3b C4-1 holds no `S1-S7` (0; control part8: 5).

3. Not blocking (fix before apply). P2D-59 keeps "an isolated stand -> `sharing: free` (no lease; an unknown state is still reset first)", but P2D-47's New, which follows the ruling's sole-holder road, says that under `free` "an `unknown` unit is still taken by one stand launch as its SOLE holder, every other stand launch busy". So the "no lease" clause is now wrong for an unknown unit, and "reset first" no longer happens before the launch: the holder resets it after it starts. Fix: replace that parenthesis in P2D-59's Old/New with "(no lease on a `known` unit; an `unknown` one is taken by one launch as SOLE holder, which resets it)".

4. Not blocking. P2D-14 turns "the conductor's word never reopens it" into "no role's `decisions` row reopens it". The ruling only swaps the conductor for the performer that got her words. "No role's" also covers writers the old text did not name. The direction is safe (her `resume` still reopens), but it goes past a substitution. Suggested New: "the `decisions` row of the performer that received her words never reopens it".

5. Not blocking; a silent point stated. P2D-43 has `stand.py reset` take L2 alone and never L1, so it writes no `runs` row. D-55HOU removes "the runs row written by the launcher" and says nothing on whether the holder's reset writes one ("like any run"). The draft's choice is safe because `tried` reads the journal's `stand_reset` event. Write it in the New ("no `runs` row; the journal's `stand_reset` is its record") so the builder does not have to guess. The same New also leaves out a non-holder calling `stand.py reset`. "Like any run" points to K16's "a run on an unheld unit takes it or is busy". Adding that clause would close the gap without new design.

6. Not blocking. Section 4 lists the trails that stay. It should also name the r1 trail "t-1965 F32 ... at A30 (a) WARN VALUES PER PROJECT", whose heading P2D-62 removes, and A29's "Noticed" item (7) "S1-S7 are its object" (listed). The rulings keep trails as history, so this only completes the list.

## Q1 (A29 (a), K17): which count do the rulings fix

They fix (a): a repeated break reaches the `dead_end` question at the 2nd break with no return between.
- Rulings 1 (c), A1's ladder: "rung 1 (relaunch with the debts by name), then the `dead_end` question; the rung 'conductor' between them goes". Part4 A1 at HEAD: 1st cut relaunch, 2nd cut conductor seam, 3rd `critical`. Taking the middle rung out and putting `dead_end` at its end puts it at the 2nd cut. P2C-6 drafts exactly that for part4, so the drafts agree.
- A29 (a) at HEAD, which no ruling cuts and P2D-36 keeps: "a second break ... is A1's 2nd cut ... cuts and breaks of one work share A1's count". With one shared count, a break cannot stay at rung 1 when a cut on the same count has already reached `dead_end`.
- The words "a third break" (1 (b)) and "killed three times" (1 (c), K17) come from K17's own text at HEAD. Even at HEAD, K17 described the whole climb: the conductor seam at the 2nd kill, then `critical` at the 3rd. The ruling replaces that whole climb ("the conductor seam, then `critical`") with one end. Both literal sentences stay true under (a): a 3rd break, after her `retry` at the 2nd, is "still refused" again and gets the `dead_end` question again. Reading (b) would break the shared-count sentence and the 1 (c) ladder.
- So this is not a conflict that needs the Architect. P2D-36 and P2D-53 as drafted are right. The designer's rec (a) is the rulings' own reading; the decision stays the Lead's.

## Opinions on the draft's small choices (section 6)

All of them follow the rulings. Two notes: the option-already-in-effect -> `dead_end` choice rests on 1 (b) "any other `no_move`", which is sound. The `free` + `unknown` choice is right, but it leaves P2D-59 stale (finding 3).

## Seam and class notes

- After apply: `conductor` (grep -i) 13 -> 0 in part8, 0 -> 0 in part5. The only conductor-era texts left are the trails section 4 lists.
- Edges: no gate, security rule or owner's word is changed beyond the rulings. A28's refusal and invariant leave by P2-1. W-236/W-241 are cited for the figures that stay. Ruling К's reset timeout leaves by D-55HOU, which names it. A29's "no green on an unknown stand", the lease by unit (W-402JGZ), unknown-first and the busy road are kept word for word.
- Siblings (counted, not fixed): (i) the P2D-44 class (a "(line)" or whole-line Old whose line is indented) in the other three drafts: 0. Their marked whole-line or RANGE passages, P2B-6 and P2C-33, both start at column 0. (ii) Stale holders of a key this draft removes, carried by no draft: 2 lines (part3 C3-6, part4-2 A9; finding 2). (iii) Russian 'дирижёр'/'дирижер' lines under `forge/` outside `forge/specs/reviews/`: 97 lines in 20 files. The largest holders are the plan copy (53), host-profile hooks plan (8), recon nodes g9 (6), overview html (5), board/plan.json (5), owner-words.yaml (4, owner's words, stay verbatim), reports (10 over 5 files). Control: `Убирай` found in owner-words.yaml by the same grep form.

## Spot-checks

- Every Old once in its named part, read as one progressive apply (each Old still once after the earlier passages): 98/98, by my script. P2D-20 counted in part8 only, per the Lead's note.
- D-54HOU items (1), (2) and (5) mean what the draft cites them for (owner-words.yaml D-54HOU text read whole); D-55HOU (P2-6) read whole.
- The punctuation scan (`;;`, ` ;`, double spaces, `( `, `;)`) shows the same counts before and after apply in both files: no deletion leaves a stray separator.
- DoD baseline before writing: `refs: green`.

## Trail

- Read: the rulings whole; the draft whole; owner-words.yaml D-54HOU, D-55HOU, W-419HOU, W-420HOU; part4 A1 `cut` row; part8 A29 (a) LIVENESS sentence, S7 bullet and the next bullet (Read tool), A28 (a) FOLLOW-UP LIMIT, A30 card whole after apply, A29 (c) and keys after apply; P2C passage list (grep).
- Commands: `scratchpad/t-9879JGZ-1/olds.py` (applies P2D-1..98 to copies; output: `crlf {'8': 0, '5': 0}`, `passages 98`, `P2D-44 not whole line`, and remaining-hit lines: A28 heading, F141, the RESET bullet, r1 readers, Noticed (7), t-1965 F24); `grep -c -i conductor` HEAD part8 13, part5 0, applied 0, 0; `grep -c -i reset_timeout_s` slim2 drafts 0/0/0/10; `grep -c S1-S7` part8 5, part3b 0; `python -B forge/tools/refs.py check` -> `refs: green`.
