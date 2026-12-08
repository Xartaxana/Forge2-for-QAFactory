# Review t-9607: apply of spec-walk phase 1 drafts (critic, 08.12.2026)

Object: `git -C /home/user/wt/merge-20261208 diff f046b00..0adfb56` (4 files, +175 -101), HEAD 0adfb56 on `w/merge-20261208`. Read against the current text of p1a (t-9592), p1b (t-9593) and p1c (t-9594), including fix round 6 (D-38), and against the seams and re-review t-9603. Worktree status before the read: clean.

## Verdict lines

- t-9604 (frame): fit_with_fixes -- 0 blocking findings. Every frame passage of p1a (3.1, 3.2, 3.5, 3.5b), p1b (2.1, 2.2) and p1c (F1-F27) is present once, verbatim, at its anchor. The diff changes nothing that no passage asks for. The only fix is N1, which does not block. failure_class: n/a (not a blocker).
- t-9605 (part 3): fit_with_fixes -- 0 blocking findings. The C3-5, C3-6 and C3-7 bodies are byte-equal to the draft blocks (p1a 3.3, p1b 2.3, p1a 3.4). C1-C21 and C32-C38 are present once each, as are the two C3-3 door texts of fix round 5/6. The only fix is N1, which does not block. failure_class: n/a.
- t-9606 (part 2b, factory/RULES.md): fit_with_fixes -- 0 blocking findings. C22-C31, C37 and F23 are present once each and verbatim. RULES.md has 0 Cyrillic. The only fix is N1, which does not block. failure_class: n/a.
- superseded text: fit. The round-5 G6.P text ("comes back at the first outward write") has 0 hits in all four files (control: "never waived" has frame 1 and part3 3 hits). F3 carries the R11 word order. C10 carries the t-9603 P2 clause "(run at C4-1, `test_run_stage.py`)".
- frame G6.P row against D-38: fit. The row "| G6.P | before MR and any outward write | - | intent | - | waits |" is unchanged, and no draft asks to change it (p1c section 3: "G6.P -> kept, never waived, D-38"). It matches D-38's own words ("G6.P (before MR and any outward write)"). "Never waived" is carried by F3, F7 (axis 9) and F15 (`at_stop`).
- builders' placement choices: fit, each judged against the draft's words:
  - F10 sits after the axis 13 line, before AR-1 (the draft says "after the axis lines").
  - F13 follows "door "stop named in the report; the gate stays".", after the p1a 3.5b `critic_findings` clause.
  - F21 follows "Permission: a person's row, never in `mode: comparison|night`.".
  - F27 follows "Invariant: ...". X7 follows X6.
  - C8: the whole old span "exit 3 ... (never cut, frame 2b)." was replaced.
  - C34: the old quote ends at "-> stop" before ")", so the new text sits inside the parenthesis ("ORDER: frame 2c (one text; S5)).").
  - C28: the old line "`stand` points ... unresolved." is the full line and the new text starts with it.
  - The C2-1..C2-5 bullets sit after each card's `edges` line. C3-1's sit after `error direction`, as C7 says.
- class completeness: I walked the inserted-text side of the diff both ways. Every draft new text was found in the files (draft -> file, 104+ checks). Every inserted word run was found in a draft (file -> draft). Neighbours walked in the same artifacts: card headings and `amended by:` lines (0 changed lines in the diff), section 8 of the frame, the C3-3 table, and the frame F9 line (seam note S-a).
- tests: none -- spec text only. No factory code exists and no builder test table applies (manifest-skip in every draft).
- one road: fit. The apply copies the accepted texts and adds no branch of its own. The one outward test stays in the C3-7 `outward` field, and the C3-7 readers have no `run_stage.py`.
- factory node: fit. `project differs:` and `free agent:` occur once in each of C3-1..C3-8 and C2-1..C2-5. C2-6..C2-8 have none and the drafts ask for none. Each line's wording is the drafts', and the accepted drafts were not re-judged.
- VARIETY: fit. The applied texts are the drafts' variety walk with nothing added.
- DUPLICATION AND CONSISTENCY: none found in the apply. Checked: draft new text vs file (once each), file inserted runs vs drafts, old quotes left over (`docs_build.py` preview 0; "door always also a `passes` row, frame 2c" 0; "| door (besides `passes`) |" 0). One stale pinned value lies outside the diff: S-a.
- CODE QUALITY: none found -- spec text, no code.
- CRLF: kept. Base and head of all four files have 0 CR bytes.
- AR-n naming: N1.
- probe: none -- this is a spec-text gate, with no code, no new behaviour and no runner with `--root`.

## Findings

N1 (all three nodes; not blocking; fix at the merge commit to main). The three apply commits (d711426 frame, 8025dda part 3, 73f5a70 part 2b/RULES) say "axes: not a mechanism (spec text apply)" and name no AR-n invariant. The diff touches AR-1 (rewritten), AR-8 (rewritten with W-353), AR-3 and AR-14 (frame 2g), AR-29/P27 (2d, D1), P13 and the 2c invariant. These are named only in the drafts' section 1. 8025dda also names no task id (t-9605). Failure scenario: someone reading `git log` cannot tell from the history that frame invariants changed. Smallest fix: the merge commit's message names "AR-1, AR-3, AR-8, AR-14, AR-29, P13, 2c invariant -- per p1a 1.2, p1b 1, p1c 1" and the three task ids. The fix belongs to the Lead's merge, not to a new builder round.

## Seam and class notes

S-a (not the apply's defect; proposed node with an owner). X7 makes frame section 3 hold 40 gate rows: X 7, G 29, D 3, W 1, counted by the command in the trail. Part 4-3 adds five rows (G3.5, G4.6, G5.4, G6.4, D4; part 4-3 trail "D4 is a new row ... brings the count to F9's 45"). The total is 45, against `forge/budgets.json` row `gate_rules` (unit rows, paths `factory/data/gate-rules.yaml`, ceiling 45). That is exactly at the ceiling: no slot is left, and the budget is not exceeded. Two consequences:
- Six texts still pin the old count:
  - frame F9 "gate rules 45 (section 3: 39)";
  - part 5 head ("the frame holds 39 gate rows, 44 with part 4's five, one under F9's 45"), part 5 "Frame invariants touched" and A24, and F108 (c) ("G4.7 ... would be the 45th row");
  - part 6 and part 8 "Frame invariants touched";
  - part 10 A3n "Adds" ("frame 39, with part 4 44, budget 45").
  Each now reads one row low. F108 (c)'s G4.7 would now be the 46th row.
- The plan's pending owner word "A37 ... budget 45->46" now rests on a full budget.
No draft walked this pinned value (p1c F26 adds the row; p1c section 6 greps other pins). The apply could not fix it: the edge "a change no draft asks for -> blocking" forbids that. Proposed node t-9607-n1, "gate-row count after X7": the frame F9 line goes to the Lead (frame owner at this tier), and the part 5/6/8/10 lines go as amend lines to the phase 2-4 brief (`forge/specs/20261208-spec-walk-p2-4-brief.md`, which holds no gate count: 0 hits for "gate row|gate_rules|45"). Owner: the Lead opens it. Whether the ceiling is raised is the owner's word (F9), not this verdict's.

S-b. The frame C4-8 index row still owns `export_md.py`. This is expected: p1a section 5 gives the C4-8 body and row to phase 2. It is not a finding.

## Spot-checks

- Draft -> file. A script compared each quoted `New:` text of p1c (F1-F27, C1-C38, the C3-3 door texts), the multi-line `New:` blocks of p1a and p1b, and p1a 3.5/3.5b and p1b 2.2 with the four files using `str.count`. Every one has exactly 1 hit, in its target file and in no other. The only exceptions are table separators and the generic `- project differs:` prefix, which are expected to repeat.
- File -> draft. difflib word opcodes over base and head of the four files: every inserted run, split at bullet and row joins, is a substring of the three drafts' text. The 11 pieces that were not are join artefacts: a trailing "-" of the next bullet, "`stopped`." before F15's ". A stop", "row," before "except D1", and C34's "))".
- Card bodies. C3-5 has 25/25 lines equal to p1a 3.3, C3-7 has 7/7 equal to p1a 3.4, and C3-6 has 47/47 equal to p1b 2.3. Their heading and `amended by:` lines are unchanged.
- p1c DoD. `^### C[23]-[0-9] ` gives part3 8 -> 8 and part2b 8 -> 8. `^| X7 ` gives 1 (control `^| X6 ` 1). In RULES.md the Cyrillic count is 0 (control: the frame has 13, so the same regex finds Cyrillic). `file` reports RULES.md as ASCII.
- p1a DoD (4). The budget grep's hits left are the frame C4-8 row (phase 2), C17's own "`within_budget` ... leave" and the part 3 section 5 trail. None sits inside a 3.x passage.

## Trail

- Read: p1a sections 0-1, 3, 5 and fix rounds 2-6; p1b sections 1 (RULES lines), 2, 5 and fix rounds 2-6; p1c sections 0-9 and fix rounds 2-6 with the C3-3 door text; seams S1-S12; re-review t-9603; `words.py show D-38`; frame section 1 lines, 2a, 2d, 2g, section 3 rows, section 8; part 3 C3-1, C3-3 table, C3-5..C3-7; part 2b diff; part 4-3 trail lines on new rows; part 5 F108; `forge/budgets.json`.
- Commands:
  - `git diff --stat f046b00..0adfb56` gives 4 files, +175 -101.
  - `git diff --word-diff=plain` on the frame.
  - Scripts in `/tmp/claude-0/s/162320899550/scratchpad/t-9607-1/`: check.py and check2.py (draft -> file, all OK), check3.py (p1a ORDER OK, old preview 0), rev.py and rev2.py (file -> draft), cards.py (card bodies equal), pd.py (bullet order per card).
  - Gate rows: `awk '/^## 3\. /{f=1;next} /^## 4\. /{f=0} f' <frame> | grep -cE '^\| [A-Z][0-9A-Z.]* \|'` gives f046b00 39 and 0adfb56 40. Id list: X1-X7, G1.1..G6.P (29), D1-D3, W1.
  - `git diff | grep -E '^[-+](#|- amended by)'` gives no hits (control: `^[-+]- (Delivers|owns)` gives 16).
  - `python -B forge/tools/refs.py check` in the worktree and in the main checkout: `refs: green`.
