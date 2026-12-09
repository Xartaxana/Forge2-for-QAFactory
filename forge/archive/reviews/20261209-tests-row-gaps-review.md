# Review: tests-row gaps draft (L-181JGZ, L-182JGZ) -- critic t-9843JGZ, plan gate

Reviewed: forge/specs/20261209-tests-row-gaps-draft.md r0 (34002 B), base HEAD 45395a12. Forks F-1..F-3 ruled (a) by the Lead, not re-opened.

## Verdict lines

- draft (whole): blocker (unfit) -- 5 blocking findings (1, 2, 3, 4, 6); failure_class: recon (1, 2, 3: parallel TC-2 and superseded TQ-1 not reflected), capability (4: the group join; 6: a stream missing from Apply)
- D1 and frame 2c consistent: fit_with_fixes -- the ORDER at G4 now holds a document (TR15, TR1, TR8); the frame 2a cells that gate ORDER stay unedited, redefined from a part (finding 3); the per-group scope of D1 is undefined (finding 4)
- one outward road (Q12): fit_with_fixes -- inside the `report` item is one road; the "its own item" branch has no carrier (finding 5)
- class completeness over all stages: fit_with_fixes -- `sources`, `plan`, `tests`, `reds`, `report` walked; `product` not named (finding 9)
- each Old once in its base: fit -- 19 Olds: 17 once in the parts (TR1, TR2 fallback, TR3-TR17), TR2 once in TC-1a TA7's New, TR18 once in TQ-1 TQ3's New
- overlaps with other drafts (13 Olds): blocker -- TR5 (order stated wrong) and TR12 (key collision) fail; the rest survive (table in Seam notes)
- TR18 after TQ-1's supersession: blocker part of finding 3 -- TR18 targets text no live draft will apply; drop it
- VARIETY (Q10): fit -- axes 6, 9, 10, 11 walked with defaults; axis 11's one-group file name unnamed (finding 8)
- factory node (`project differs:` / `free agent:`): fit -- per card, free agent `no` with its reason
- tests (Q5): fit_with_fixes -- rows per passage named; one row lives in a file no stream owns (finding 6); weakest row named (finding 10)
- DUPLICATION AND CONSISTENCY: blocker via finding 4 -- a second group-to-checks join beside frame 2a `check_group` / TC-1b J3
- CODE QUALITY: none found: plan gate, no code; grepped the passages for a new tool, parser or helper -- none
- class completeness: axes walked -- the `delivery` leave over the six story stages and `onboard`; D1's two halves (presence, sha) at G3, G4, G6 and the critic-less stops; every writer and reader of `person-docs.yaml` `when`/`required`; the seams of each of the 19 Olds against every `forge/specs/2026120*-*draft*.md` both ways (an Old of theirs overlapping a TR span, a TR Old inside theirs)
- probe: none -- plan gate, no new behaviour in code

## Findings

1. **TR12 vs TC-2 AC10: two C3-5 K10** (blocking; C3-5 keys; rule: one key id, one meaning). TR12 inserts "K10 `person-docs.yaml` ..." after «no such question or pass names -> its state alone.»; TC-2 AC10 (forge/specs/20261209-tc2-analyst-cases-draft.md) inserts "K10 CASE-1 ..." after the same sentence. Either order leaves both texts (both Olds still match) and two keys named K10; TR13's and AC11's test rows each cite "(K10)". TC-2 claims "no C3-5 key above K9 in any draft" -- written in parallel. Fix: TR12 takes K11, TR13 cites K11, and TR12 applies after AC10 with Old = AC10's New tail «the `test_report` default form holds the item, no row id (K3) (W-416JGZ).» (else K11 lands before K10). Test row: none (spec text); witness `grep -c "K10 " ` over C3-5 after apply = 1.

2. **TR5 vs TC-2 AC5: application order stated wrong** (blocking; part3 C3-2 `reds` row; rule: each Old once at apply). TR5's seam assumes TC-2 appends after `findings` or inserts after `exits / `. AC5's actual Old is the whole first four cells «| reds | requirements, checks, tests, runs, results, evidence | reds, bugs, exits / runs, findings | red-analysis, bug |», which contains TR5's Old. TR5 first -> the cell reads `exits / delivery, runs, findings`, AC5's Old found 0 times. AC5 first -> the cell reads `exits / runs, findings, cases`, TR5's Old still found once, both edits survive. Fix: state "TR5 applies after TC-2 AC5", and the Lead corrects TC-2's Head line that AC5's Old is held by no unapplied draft (seam named for the TC-2 critic). Test row: none; witness the Old count 1 at apply.

3. **TR18 targets a superseded draft; frame 2a is now held by nobody** (blocking; frame 2a `in_critic`, `at_stop`; part3 C3-5 TR10; rule AR one form per meaning, 2c ORDER). (a) TQ-1 is superseded by TC-1 (L-184JGZ; worklist row text "supersedes TQ-1"); TC-1b J3 replaces TQ3 with Old «the live rows of the stage's `leaves`, late rows by name» and its New carries no "waits for L-182JGZ" parenthetical (read J3 whole). TR18's Old will never exist: drop TR18 and retarget the section 9 seams to J3 (vs TR15) and J5 (vs TR16), both disjoint (checked). (b) Contradiction 4 and section 9 leave frame 2a unedited "since TQ-1's TQ21 holds it"; TQ21 is in no live draft (TC-1b's reuse list maps TQ1-TQ18, TQ23, TQ24; TC-1a calls the `in_critic` move "outside both zones"). TR10 instead redefines the frame cells inside C3-5 ("frame 2a `in_critic` and `at_stop` read 'document written' as ..."), and the D1 sha half "over each due document a critic has read ... critic-less, presence only" -- frame meanings written in a part, a second form. (c) The move is unnamed: group A has live manual check CHK-3, the automator asks exit, G4.1-G4.4 met, no report written -> `in_critic` needs "document written", false; no row of the state table takes this case, so `run_stage.py` falls to `no_move` (conductor) instead of a refusal with a door; TR8's "owed and absent -> D1 debt" is then reached only by a direct `exit_check.py` call. Fix: a frame 2a passage on `in_critic` and `at_stop` ("the stage's due document written (C3-5 `required`; none due -> met); exit met with a due document unwritten -> `refused`, debt D1 presence, door: write it and record its `delivery` row") and the D1 row's sha clause narrowed to documents a critic has read; TR10 then points to them. Test row: `test_run_stage.py` {exit met, owed report unwritten -> `refused` with the D1 presence debt, never `no_move`; no manual check -> `in_critic` with no document}.

4. **"The group's live rows hold a `checks` row `mode: manual`" never holds** (blocking; TR10, TR12 facts `--group`, TR8, section 4; frame 2c SCOPE "stage-4 rules see the exiting group's rows"; RULES Continuity; A22). A `checks` row is written at `plan` (`grouped: no`); its `group` is set by `record.py` from the launch (frame 2a Row), so no group's rows hold a check. The group of a check is a join: its requirement's live expectation `check_group` (frame 2a; written out in TC-1b J3 and TC-1a TA8 "check of the group"). Input: CHK-5 `mode: manual`, written at `plan`, its expectation `check_group: B`; group B walks it, writes results and no `delivery` row. Wrong output: at B's exit TR10's condition is false -> "not owed" -> D1 met, B exits; at G5.P the `bug_or_not` body attaches a report no critic read -- the frame 2c invariant broken, and the error runs toward "not owed", against the draft's own section 5 ("errs toward checking"). Same defect: TR12's "facts `--group` each listing only its group's manual checks", and section 4's edge "at G4, a `test_plan` changed after its G3 round -> D1 debt" (the `test_plan` `delivery` row has no group, so a group-scoped D1 never sees it). Fix: name the join once by reference (frame 2a `check_group` through the requirement's live expectation, none -> the one group), and state D1's scope at a `tests` group exit: the group's `manual_pass_report` row by `group`, ungrouped documents whole. Test row: `test_exit_check.py` K12 {CHK-5 manual, `check_group: B`, no row -> debt at B, none at A}.

5. **TR14 "its own item" has no carrier** (non-blocking within F-2 (a); C3-7 Delivers; P31 one road; Universality "her word"). `accept_target` is "a default per result kind" (C3-7 Delivers) and `context.py` hands "destination per result kind"; TR14 says the report is no result kind, yet "a destination named for it (her word, or the project's way found) takes it as its own item". Where her word is kept and how the performer learns it is not named. Fix: name the carrier as a data row with a default (e.g. `accept_target` takes the doc id `manual_pass_report` beside the result kinds, default "inside the `report` item"), readers `context.py`, `docs_build.py`. Test row: `test_rows.py` context {key set -> destination printed; unset -> inside the report}.

6. **A test row in a file no stream owns** (blocking for the builder manifest; Head Apply; TR12; section 7). TR12 runs part of C3-5 K10 "at C4-1, `test_run_stage.py`", and section 7 says `run_stage.py` "changes in C4-1's stream"; the Apply line names streams C3-2, C3-3, C3-5, C4-2 only. Fix: add C4-1's stream with owns `run_stage.py`, `test_run_stage.py` (it also carries finding 3's row).

7. **Readers list of TR10 drops `knowledge.py`** (non-blocking; part3 C3-5 TR10; AR-22). f15 lists `docs_build.py`, `run_stage.py`, `knowledge.py` (`sets_keys`); TR10's "readers" names `exit_check.py`, `run_stage.py`, `docs_build.py`. Fix: add `knowledge.py` (unchanged).

8. **One-group file name** (non-blocking; TR11; axis 11). "At a grouped stage `<id>-<group>.md`" with no group label (unknown -> one group) builds `manual_pass_report-.md` or an unnamed label. Fix: "no label -> `<id>.md`".

9. **`product` not walked** (non-blocking; class completeness; C3-2). The analog list names `onboard`, case files, exports and `bug_or_not`, not stage 2 `product`, which writes no person document (row leaves: runs, evidence, knowledge_writes). Fix: one analog line "`product`: no person document, no leave".

10. **Weakest test row** (non-blocking; Q5). TR6's K10 checks the shipped `stages.yaml` holds the leaves and D1 -- a receipt of the data restating the spec; W1 (C3-2 K1) already walks every leave, and C3-3 K12's two-group rows show D1 running at `tests`. Cut first if over budget.

## Seam and class notes

Per Old also present in another draft (13 of 19; my script, pattern `Old:?\s*«(.+?)»`):
- TR2 (primary) -- TC-1a TA7's New; order stated (after TA7); survives.
- TR2 (fallback) -- TC-1a TA7's Old; stated (only if TA7 dropped); survives.
- TR5 -- TC-2 AC5 (unapplied): order stated wrong; only AC5-then-TR5 survives (finding 2).
- TR8 -- p2a1 New (applied, text in part3): no order needed; survives.
- TR10, TR11, TR13, TR14, TR17 -- p1a New (applied); TR13 also prestart PG46 (applied, an append): survive.
- TR11 -- also PR-P7 (PATHRES-1, parallel) adjacent: TR11 inserts before «; relative to the project root (AR-4)»; both survive in either order (stated).
- TR12 -- l164 LF4l (applied): survives; TC-2 AC10: text survives, key K10 collides (finding 1).
- TR15, TR16 -- p2a2 New (applied): survive; TC-1b J3, J5 disjoint (seam names TQ3 instead: finding 3).
- TR18 -- TQ-1 TQ3 New, superseded: dead (finding 3).
Unnamed seam: TR3 vs stops-free-words SF5 (unapplied) share the bar after `requirements, questions`; neither changes it, both survive in either order -- add the seam line. TR1/TA7, TR7/GK-P8 adjacent and disjoint, as stated.
Seam with TC-2 for its critic: AC5 before TR5; AC10 before TR12 (K11).

## Spot-checks

- 19 Olds, counts as above: script output in the trail; positive control: TR1 found once in part3 by the same `str.count`.
- Applied status of p2a2, l164: LF4l's New found whole in part3 (True/True); p2a2's New «at G3/G6 the document file ...» stands in part3b C4-2 Delivers.
- `checks` carry no group: frame 2a Row ("`group` (`record.py` sets it from the launch)"), C3-2 `plan` row `grouped: no`; join form read in TC-1b J3.
- `accept_target` per result kind: part3 C3-7 Delivers and C3-6 (Grep `accept_target`, 5 lines).
- Stale base: origin/main d19be45e is an ancestor of HEAD (`merge-base --is-ancestor` exit 0), HEAD 331 commits ahead; the draft's `origin/main: unknown` answered.
- No C3-5 key above K9 at HEAD (awk over C3-5: K1-K9); the two K10 claims are TR12 and AC10 only (Grep `C3-5 K1[0-9]` over the drafts).

## Trail

- Read: the draft whole; factory-design.md head to the success criteria; frame 2a-2d and rows D1, G6.1; part3 C3-2 table and bullets, C3-3 G4.5/G6.1-D1 rows, K12, test; C3-5 table rows, Where; C3-7 Delivers; part3b C4-2 Delivers, keys, test; TC-2 draft head and AC1-AC17; TC-1b head, J2-J7, reuse lines; TC-1a TA7, TA8 and trail; tc1-seams Ownership; TQ-1 TQ21, TQ22; GK-P18; SF5; worklist L-181JGZ, L-182JGZ, L-184JGZ, L-185JGZ.
- Scripts (scratchpad t-9843JGZ-1): `olds.py` (each TR Old over the parts and the drafts), `ctx.py` (contexts), `rev.py` (other drafts' Olds overlapping TR spans: TR7/GK-P8 adjacent, TR13/PG46, TR3/SF5, TR1/TA7, TR2/TA7, TR11/PR-P7 adjacent, TR5/AC5, TR12/AC10), `d1.py` (unapplied edits touching D1, `doc_sha256`, "document written").
- DoD: `python -B forge/tools/refs.py check` run after writing (output in the hand-back).
