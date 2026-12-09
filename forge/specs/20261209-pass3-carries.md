# Pass 3 carries for the 2 (c) fold and the section 3 round (Lead, 09.12.2026, L-203HOU)

Collected from the R2 (a)/(d) designers t-9907JGZ..t-9912JGZ and critics t-9913JGZ..t-9915JGZ; the drafts are in forge/archive/pass3-drafts.

1. F60 (a)'s spent -> `no_move` branch is in no card; fold it into C4-1. Then move frame section 7 (Forks) to the history and drop part3's "Rests on: frame ... 7" pointer (critic t-9913JGZ F5, F6).
2. F117's W-210 B14/B18 paragraph has no card in parts 6-7: fold it into B18 (part9).
3. A27's two `origin` data values (a plan record, t-1965 F12) stay until the C3-3 fold.
4. part3 C3-4 "(small choice, section 4)" points at nothing; part3b header lines on readers.
5. part10's header says five cards but the file also holds A37.
6. part8 section 6 gate counts read 40/45 against 42/47.
7. part4b-3's header says B11-B13 but the file holds only B11.
8. part4b: B9 "waits" and B1 eval lines in sections 5 and 6 are stale.
9. Draft-local ids left in part3, part4-2 and part8 (LQ3-2 (a)): the fold designers replace them, each resolving the carrier before counting.
10. Two owner words without a registry id: part8 A30 amends "the owner's word 26.11"; part10 A33 L19 "owner 25.11 ~21:01".
11. L-205JGZ: one example sentence in the free request (W-213): regression on request, P24.
12. R3 5's `--tried` refusal stands in A26 itself (part6), outside the p3b-5 scope: remove it at A26's fold (t-9920JGZ Q5).
13. Before 2 (b) moves the built cards, one scout lists duties held only by them (F88 stands only in B8; its ask-again rule is live only in W-196's `open`; the pre-push door passes measure/ since `measure_cleared` is set and cannot tell forge-written from third-party files) (t-9916JGZ).
14. Section 5 item 5 (success wording of 7.2: no false bug, one delivery verdict) does not fit BOOT (rules_coordinator 60382 of 60416 B): it goes to the owner's description (L-204HOU), as the ruling's else branch says.
15. P3B1-3 reaches the `plan` performer only; the case author's self-check (part10 A32 L23, "each step with its expected result") gets a pointer to `check-selection` at that page's 2 (c) fold, one home kept (critic t-9924JGZ F5; decided by the Lead).
16. Rulings section 4, R4 C3-4 `--copies` cut, is wrong as written: C4-8 `case_ids.py check` and its `restore` door read the copies (critic t-9925JGZ F1). The Architect (09.12) keeps copies for dirty or untracked files in a VCS root, none in a root with no VCS; C4-1 keeps `--copies`. Name this in the apply trail.
17. B17 (f), the hung-call check (W-211; forge/specs/20261201-w211-hung-process-draft.md; built in forge/hooks/budget.py, keys `hung_after_s`, `hung_check_period_s`), has no text in part9 B17: fold it in at B17's 2 (c) fold (t-9920JGZ Q6 (i), decided by the Lead).
18. Two owner words about A25 are cited without a W-id: part6 (A25 "deferred to the last phase by the owner's word") and part7 ("no portion, key or edge here leans on it (the owner's word)"). A registry search on A25, replay and last phase found no record (positive control: W-53 hits). At A25's fold, register the word from its carrier or cite the W-id (t-9920JGZ Q6 (ii)). Q5 of that draft is carry 12.
19. Carrier of the Architect's narrowing of D-58HOU (cross-session message to the Lead, 09.12.2026; no new registry record by his word; critic t-9931JGZ F6), verbatim: "Q1: (a). Night reads `doc_language`; no new key, no second road. [...] Q2: (b). `stopped at <cap>` is the cut's word, one for every launch (story stage and explore alike, one reasons.yaml row); it stays. My sentence "stopped is kept for a stop of the story only" was too broad: read it as "the debt exit of the explore launch is `ended: debts <list>`, not `stopped: debts`". No rename of the cap word, no data-row change. Q3: stands, same rule." and "A28 `stopped: unsettled`: keep "stopped". A group's dead end is a stop of that group's line; D-58HOU (2) as narrowed covers only the explore launch's debt exit." p3b-6 and p3b-8 cite this item.
20. Rulings section 5, items 1-9, as the Lead found them on 09.12 (L-203HOU step 2): item 1 (bug origin) -> added to C2-5 `bug` card (part2b); it already stood in C4-3 `bug_or_not` (part3). Items 2, 3, 4 already stand: frame 2c Reasons ("Did not have time", "not my part", "it is obvious"), part10 A32 L4 (an observation is what is seen, not the action), part4 A5 (revised from the live rows, no "you corrected", G1.P asked again); nothing added. Item 5 rides the BOOT rewrite of the plan move (BOOT has 66 B headroom). Item 6 (W-30, two runs before a release) -> for the Architect's section 7 description, no card. Item 7 (F88) stands in W-196's `open` field, executor lead, as D-59HOU ruled for D67; no COORDINATOR line added (that file has 20 B headroom). Item 8 -> L-207JGZ, L-208JGZ (stood already; the Lead's L-210JGZ, L-211JGZ dropped as their duplicates). Item 9 -> D-60JGZ (the carry ledgers stay live where they are; carry.py reads them).
21. Owner quotes of the plan entered as word records (rulings section 5, scout t-9939JGZ, forge/specs/reviews/20261209-t-9939JGZ-owner-quotes.md): W-434JGZ..W-441JGZ. W-438JGZ is the A25 word of item 18's part6 line ("deferred to the last phase"): cite it at A25's fold. A floor: 39 rows of the scout's Table E were not checked against the live set, and the coverage review cut 92 NOT FOUND rows at its cap (t-9898HOU, t-9899HOU, t-9900HOU); named to the Architect.
22. The id-range edits of A25 (part5), A26 (part6), A28 (part8) and A31 (part10 amends) still target A21's range edge, which fold F1 removed (F1-13); the latest reading "A1-A35 and A37" stands once, in C2-1's edge (F1-6). Each card's edit is rewritten to point at C2-1, or leaves, at that card's own fold round (F1 draft 4a; critic t-9944JGZ re-review r3; decided by the Lead).

## Closed (09.12.2026)
- 1: F60 (a) folded into C4-1 (fold round 3 G1, P3G1-5); frame section 7 moved to forge/archive/spec-history/20261125-forge2-light-factory-spec.md; part3's "Rests on ... 7" dropped; refs.json's frame row loses the token that moved.
- 12: the `--tried` refusal left everywhere (fold round 2 M Q2 (a), reader pass R7-28..R7-30, R7-44, R7-45, R7-47).
- 22: A26's range edit left with M; A25's and A28's left at fold round 3 apply (the latest reading stands once in C2-1's edge); A31 is a carry table and stays.
- 4, 5, 6: found closed on 09.12 after fold round 3 (Lead, measured): no "small choice" in any live part; part10's header says six cards with A37; part8's gate count reads the `gate_rules` budget row, no 40/45 pair.
- 7: part4b-3's header names B11 here, B12 in file 4, B13 built and archived (2 (b)). Its section-1 tables still name B13 as the owner of the `refs` job checks: a citation of built code, kept.
- 11: found done (L-205JGZ closed): the frame spec's No-reads bullet names the free request (W-213) with the example "do regression testing of this change", outside an approved route, as an agent with the factory's knowledge (P24; W-431HOU (2)); P24 in forge/PRINCIPLES.md says the same.
- 14: BOOT's yardstick section carries "success: no false bug and one delivery verdict" (grep -c 1 in forge/BOOT.md).
- 16: part3b C4-1 keeps `--copies` (grep -c 1); the Architect's ruling stands in this file's item 16 as the apply trail.
- 19, 20: carriers, not work: 19 holds the Architect's narrowing of D-58HOU verbatim; 20 records where rulings section 5 items 1-9 went. Kept as the record.
- 2, 3, 8, 9, 10, 15, 17, 18, 21: designer t-9967JGZ measures each and drafts Old/New or closes it (09.12).
- 13: L-209JGZ (scout t-9928JGZ done); the Lead rules each duty before 2 (b).

## L-209JGZ rulings (the Lead, 09.12.2026; the duties of C0-1, C1-1..C1-6, B3, B4, B8, B13, which 2 (b) archived in 4d271ce; scout t-9928JGZ)
- D3 (edited copy is the home, nothing mirrored): dropped -- the old repository is frozen and not pushed (COORDINATOR Release, first line), so there is nothing to mirror into; refs.py's legacy rows cover the scan.
- D5 (no money figure in files): carried -- P18 in forge/PRINCIPLES.md (owner's text, unchanged by clash K1 Q3 (a)), with W-432JGZ and D-59HOU for the factory side.
- D9 (role files are pointers only): dropped -- superseded: CLAUDE.md's header says each role's rules are in its own `.claude/agents/<role>.md`; the files follow it.
- D11 (a rule with no case is dropped, with a commit line): dropped -- every rule line carries `(case: ...)` by form, and a new mechanism names the run where its absence hurt at the gate (COORDINATOR, Cost of a mechanism, first line; size_ratchet.py); a second home for the same demand is not added.
- D12 (an owner's word cited as a W-id, never paraphrased): carried -- CLAUDE.md, the Cyrillic line ("the owner's words stay verbatim"), BOOT provision 7 (P27), COORDINATOR Owner's words ("the owner's words, when new, as a word record first").
- D41 (hook edits come as `<name>.next`, placed by the Lead): dropped -- superseded by linked worktrees: a builder edits a hook in its own worktree on `w/<task>` (COORDINATOR Parallel writers (3)), so the live hooks of the main checkout change only at the Lead's merge after the critic.
- D67 (third-party material in measure/: the Lead re-asks with the file list): carried -- W-196's `open` field, executor lead, as D-59HOU ruled for D67 (item 20 item 7 above).
- D69 (no merge on the local step alone when Actions is down): dropped -- covered: main moves only on the owner's word, and the CI canon on the converged batch is part of the last accept's witness (COORDINATOR Acceptance, the CI-canon line); with Actions down that witness cannot exist, so the batch does not close.

## Signal of done, interim (rulings section 2, the same measure)
The 18 files `forge/specs/2026112[56]-forge2-light-factory-spec*.md`, summed `git cat-file -s` per commit: 293d26c 1,514,300 B; 10d2df3+ (09.12, after folds 1-3 and clashes K1, K2, K1-Q6) 1,296,368 B, -217,932 B (-14.4 %).
- Q5 of the r4 draft (dated owner citations): scout t-9971JGZ, records W-451JGZ..W-458JGZ entered (forge/specs/reviews/20261209-t-9971JGZ-dated-owner-citations.md). The citations are rewritten to W-ids by one Lead passage set AFTER fold round 4 applies (the rows sit in part4, part4-2, part4-3, part4b, part4b-2, part6 that H2-H5 quote now; one writer per passage).
- 2, 8, 18, 21 closed by forge/specs/drafts/20261209-carries-r4-draft.md (t-9967JGZ, critic blocker F1 and F2-F5 taken by the Lead), applied 09.12: 2 -> B18 (g) with D-4 named over the lines it overrides; 8 -> B9 waits and B1 eval words out (W-82, W-245), B21's three eval lines with them; 18, 21 -> W-438JGZ cited. 9, 10, 15 closed by measure (draft section 3). 3 -> fold round 4 group H4 (A27's own round). 17 dropped: B17 is `in_work` and leaves by 2 (b) when built; (f)'s truth is budget.py and its tests.
