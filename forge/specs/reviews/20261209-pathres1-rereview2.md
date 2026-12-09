# PATHRES-1 re-review 2 (t-9848JGZ, critic, 09.12.2026)

Reviewed: the fix diff c297612c8e4b..b3555e38b6ee of forge/specs/20261209-pathres1-path-resolver-draft.md (r2, card C4-15, node L-186JGZ). Measured against re-review t-9846JGZ (N1-N9) and the Architect's answer L-189JGZ (forge/worklist.yaml, state done; queue section L-189JGZ). HEAD 54991e7 changes no spec since b3555e3.

## Verdict lines
- draft PATHRES-1 r2: fit_with_fixes -- N1-N9 fixed. 0 blocking. M1-M3 fix before merge, not blocking; the Lead's text fixes inside L-189JGZ's ruling. Net about +80 B, under the 262 B left.
- N1: fit -- PR-P32's Old is the prefix, 1 in part 3b. PN2k then PR-P32 gives 1, 1, and the result reads "`paths` (each entry ... C4-15) or `target`, and `opens`, from `permits`". The reverse order gives 1, 0. Section 4 names the order.
- N2: fit -- section 4 lists every order. All re-measured at HEAD: PN2dd->PR-P26 1,1 (reverse 1,0); HP-P4->PR-P39 1,1 (1,0); TR15->PR-P31 1,1 (1,0), on TR15 as it stands after its own r2; TR11/PR-P7 1,1 both ways; SF19/PR-P33 1,1 both ways (Old shortened).
- N3: fit -- `work_root` is in PR-P11's Grant list, in small choice 10's order, and in an edge; the K10 row reads `Expand("<story>/", "/data/qa", "S-1")` -> `/data/qa/stories/S-1/`, root `/data/qa`. It agrees with Delivers 5 and with frame 2g (PR-P passage: the marker holds `knowledge.yaml`).
- N4: fit_with_fixes -- PR-P16, an edge, the C4-6 unchanged line and a test_hooks row. The mark's form is left open (M3).
- N5: fit_with_fixes -- Delivers 7 names the closed list once. PR-P12 and the edge point to it, the token stays outside the check, and K8 has a row per character. The door loops (M1).
- N6: fit -- the edge says "appended cleaned", the same as the Delivers head.
- N7: fit -- the K11 duplicate is cut; test_run_tests has the print-block row.
- N8: fit -- carried as the Architect ruled (L-189JGZ: told to the owner, no question, no node). The project differs line names the carrier. The ruling is the tier above's; I do not re-open it.
- N9: fit -- PR-P36/P37 name "as the collector card lands it", with that card's applier as executor. Section 4 agrees. Both Olds are 1 in the collector card.
- new rows (K10 `work_root`, test_hooks outside, K8 per character, print block): fit_with_fixes -- each row ties to its rule. The test_hooks expected value: M3.
- rebased Olds (PR-P32, PR-P33, PR-P36/P37): fit -- 1 each in the named base. PR-P32 and PR-P33 hold their Old inside their New. That pattern occurs 139 times in the other drafts, so it is not a new defect.
- prose cut: fit -- no rule or edge is lost. The r1 table was a log. Choices 3, 4, 8 and 12 keep their rules, and their reasons are recoverable: 4's table view is in the test line, 8's `cd` is in the facts line's estimate. INS-1 Delivers 1 keeps its key, and this draft's Delivers 1 defines `Package()`. HP-1a's K10 is defined in HP-1a. One cut is not on the dispatch's list: facts "`session_start.py` reads it too". It is a fact, not a rule.
- class question (A25 `{file}`, C4-1 launch line): A25 must be covered this round (M2). C4-1 needs no passage here, but it gets an executor line (M2).
- class completeness: I walked the surface "a resolver path placed into a command text a shell parses". There are three sites: `Command` (fixed), PR-P20 (M2) and the C4-1 prompt path (M2). Neighbours walked: the space (the author's own quoting covers it), `\` and control bytes (`unstorable`), and `!` (cmd delayed expansion, off by default, so no row). The door neighbour is M1.
- one road: fit -- one list, named once, referenced by PR-P12 and the edges. M2 keeps it one list.
- factory node (project differs / free agent): fit -- both answers present; the marker's carrier is named.
- duplication and consistency: fit_with_fixes -- M3's mark would be a second form beside `Rel`'s `outside: <resolved>`. Grep -o over the draft: "marked `outside`" 3 (PR-P16, edges, C4-6 line), "outside: <resolved" 1 (Delivers 3); control `outside` -i: 56.
- code quality: n/a -- plan gate.
- VARIETY: holds. A known bad character refuses with a door (after M1). An unknown shell is the C4-13 probe's (estimate, named).
- probe: none -- plan gate, no new behaviour in code.

## Findings
**M1 (fix before merge, not blocking) -- Delivers 7, N5's door loops.** This touches frame 2c Refusal (each refusal with a door that leads out), P8 and F-PR3. Section 4's HP-1a line says `register --print|--write` builds commands by `Command`.
- Input: `work_root: qa/$x`.
- `register --write` gets `unquotable: $` with the door `register --print`.
- `register --print` calls `Command` and gets `unquotable: $` again.

Nothing says what `--print` shows when `Command` refuses. Fix: in Delivers 7, replace «door `register --print`, lines placed by hand» with «door `register --print` (printing the token and `Rel(exe)` apart), the line placed by hand». In K8, «and the door» becomes «and `--print`'s parts».

**M2 (fix before merge, not blocking) -- class: PR-P20 puts `Abs`'s output into her command; the closed list must cover it.** This touches P8 and A25. Input: root `/home/a$b/p` and `--command "node \"{file}\""`. The `{file}` becomes `/home/a$b/p/.light-factory/stories/S-1/evidence/E-1/s.js`. `$b` expands even inside her own quotes, the replay goes red for a wrong cause, and there is no door. C4-4's shell is as unknown as the hook's. The author's quoting does protect a space, so the closed list (not quoting) is the rule. Smallest text: in PR-P20's New, replace «made this machine's by the resolver's `Abs` (C4-15;» with «by the resolver's `Abs`, a Delivers 7 closed-list character refused (C4-15;».

C4-1's launch line is not a passage of this draft. PR-P15 sets only its working folder, and the factory starts the launch itself (`launch_line`, C4-5), so whether a shell parses it is C4-5/HP-1a's question. A broken line already fails closed with a door (HP-1a K5). The prompt path does carry `work_root`, though. Add to section 4's HP-1a line: «a shell-parsed launch template takes Delivers 7's list for its prompt path; executor HP-1a's applier.»

**M3 (fix before merge, not blocking) -- PR-P16 and the test_hooks row leave the mark's form open.** This touches 2e, X5 and C4-6. "Its resolved absolute path marked `outside`" names no carrier, so the builder picks: a field, a prefix, or a parallel list. X5 and C4-6 read whichever it picks. Fix (shorter): «(under no granted root: `Rel`'s `outside: <resolved>`, never dropped)». In the test_hooks row, «journaled `/tmp/x`, `outside`» becomes «journaled `outside: <resolved>`». A literal `/tmp/x` is `/private/tmp/x` on darwin by the draft's own K3 rule.

## Seam and class notes
- PN-2, SF-1, HP-1a and the tests-row orders hold at HEAD (Verdict lines N2).
- M2's C4-1 line belongs to HP-1a's applier. Neither A25 nor C4-1 is touched outside this draft.

## Spot-checks
- Olds: PR-P32/P33/P16 1 each in part 3b; PR-P12 1 in part 2 (control: 0 in part 3b); PR-P11 1 in part 3; PR-P36/P37 1 each in the collector card.
- The HP-1a `--print` door was read in forge/specs/20261208-unknown-harness-profile-draft.md (refusals line).
- A25: Delivers `--command "<cmd with {file}>"`; deferred whole (part 5 status line).

## Trail
- Read: the diff (word mode), N1-N9, L-189JGZ (worklist and queue), PN2k, PN2dd, SF19, HP-P4, TR11/TR15, Delivers 1-9, edges, part 5 A25, part 3b C4-1/C4-5 launch text.
- Script: /tmp/claude-0/s/162320899550/scratchpad/t-9848JGZ-1/m.py (Old counts, order simulation, Old-in-New count).
- Output: `PN2k->P32 1 1`, `P32->PN2k 1 0`, `SF19->P33 1 1`, `P33->SF19 1 1`, `TR15->P31 1 1`, `PN2dd->P26 1 1`, `HP-P4->P39 1 1`, `other drafts Old-in-New 139`.
- `git status --porcelain`: clean before the write (a journal line by another session earlier).
