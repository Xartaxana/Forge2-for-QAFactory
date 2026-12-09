# Re-walk 2 fixes: author claims, a direct entry's base proposal, receipts on every road, passage ids, gate counts -- designer t-9856JGZ, r1 t-9867JGZ (09.12.2026)

## Revision r1 (critic t-9861JGZ; section 1 touched: rewritten whole)

- F1 -> cut or broken `cases` launches count; a relaunch takes every open return of each case it names (D-51HOU (1)); a spent chain is not relaunched ((3)) -> RW2-6, -7, -8, -12, -13, -17, -20; section 1; Q2; J2
- F2 -> a cut ends the claim and counts -> RW2-12, -13, -17
- F3 -> RW2-62; the break question, `released`, one count -> RW2-6, small choice 7
- F4 -> no or unknown `kind` = a performer's -> RW2-4, -7, -8
- F5 -> RW2-63, RW2-64 -> f4, t2
- F6 -> J12-J15; "of the story's state" -> contradiction 1, Q1; J2 cites D-51HOU
- F7 -> no stage list -> RW2-11, -16, -18, small choice 8
- Lead note -> RW2-19 names part3b (its Old also once in part3)

## Head

- designer: this file. manifest-skip: builder `test:` table -- spec passages only; one `Test:` per passage, naming its card's test row. manifest-skip: readers list -- the Lead's readers answered in section 6, with my Grep over READER_ROOTS less RECORDS.
- owns: this file only. The Lead applies to: part8 (A29: RW2-1..RW2-9), part3b (C4-1: RW2-10..RW2-20, RW2-62; C4-9: RW2-64; C4-12..C4-15: RW2-28..RW2-53), part3 (C3-1: RW2-63), part2b (C2-3, C2-5: RW2-21..RW2-24), part4 (A2: RW2-25), part4-2 (A19: RW2-26, RW2-27), part6 (RW2-54..RW2-56), part5 (RW2-57..RW2-59), part7 (RW2-60), part10 (RW2-61). Factory streams: none new; every producer named is in a card's existing owns (section 1).
- Base and order: r0 at `2ec31be`; r1 re-read the working tree on 09.12.2026, after LI-1..LI-30 (`6cab096`; no shell). Every Old once in its named part (trail t1); every passage edits inside one line, Olds sharing a line are disjoint: any order.
- Passages follow rulings Q1-Q7 and D-51HOU (1), (3), not amending it.
- Fix the class: F1's carriers RW2-1, RW2-2; F28's count in RW2-9, RW2-55, RW2-56, RW2-60, RW2-61; F6's class: four `Passages: section 3.`, `(DN3)`, `(DN4)`, `(small choice 10)`, RF1r, PN1r. By exit: Q6, Q7.
- Size: r0 36997 B (Lead, wc -c); r1 under 40,000 B, `estimate, not verified` (the Lead runs `wc -c`). Rulings (Lead, 09.12.2026): Q1-Q5 (a); Q6 (a), done (LI); Q7 (a), S14 in L-192JGZ's fix round.

### facts (claim | where read)

| # | claim | where read |
|---|---|---|
| f1 | frame section 3 holds 42 gate rows: X 7, G 30 (G1.5 included), OB 1, D 3, W 1 | Grep `^\| (X\|G\|D\|W\|OB)[0-9.A-Z]* ` over the frame: 42 hits, lines of one table (control: the table header read) |
| f2 | part 4-3's five rows (G3.5, G4.6, G5.4, G6.4, D4) are amendment rows, not frame rows: 47 in all | Grep for `^\| G3\.5 ` over every part: 0; part4-3 index names them (Read) |
| f3 | `forge/budgets.json` `gate_rules` ceiling 50 | Grep, Read |
| f4 | draft passage ids in part3b card bodies: 27 occurrences on 15 lines (OB-P*, HP-P*, PN2r, INS-P*, PR-P*); `RD33` once in part6; r1: `PN1r` once more in part3b, `RF1r` once in part3 | Grep `-o` over all parts (t2) |
| f5 | A29 (a) writes the journal event `claim` {stage, group, kind, pid, ts}; "A live claim makes that (stage, group) running"; "`parallel_max` counts live claims"; "The claim ends at the launch's return or cut" | part8 A29 (Read, Grep) |
| f6 | C4-1 Delivers: `next` "computes each stage/group state from record + journal" | part3b C4-1 (Read) |
| f7 | D-41 (decision, factory, architect): the waiver list is read from the record; "The journal line of the skip stays a measurement with no reader at a gate" | owner-words D-41 (Read) |
| f8 | t-9855JGZ's S7 classes C4-1 `next`, A29 claim events, A1 cut counts not applicable: "D-41 governs a gate's reading" | `forge/specs/20261209-x5-record-reader-draft.md` (Grep) |
| f9 | L-192JGZ (D-41 class beyond X5) state `open` | `forge/worklist.yaml`, its state field (Read) |
| f10 | A1 `cut`: 1st cut -> resume check and relaunch; 2nd on the same set -> conductor seam; 3rd -> `critical` | part4 A1 (Read) |
| f11 | `exit_check.py --story --stage [--group] --when exit\|after_critic` | part3 C3-3 (Grep) |
| f12 | `ask.py ask --batch` is C4-3's batch form | part3b C4-12 step 2 (Read) |
| f13 | `whole-stand`: 1 hit (A29 amends); "a stand lease per stand name": 1 hit (part8 section 1) | Grep -i over all parts |
| f14 | C3-7 Receipts: re-check before any retry; "check impossible -> stays `unknown`, no retry, named in the report" | part3 C3-7 edges (Read) |
| f15 | D-51HOU (decision, factory, architect) (1): `case_returns_max` counts author launches whose block names the chain; "A launch takes every open return of each case it names"; (3): a spent case goes to G4.C as it stands | owner-words D-51HOU (Read) |

### Contradictions noticed in the brief

1. Item (1) "through the record's claims ... (D-41: a mover reads the record)": a claim is a journal event (f5), no record claim exists, and D-41 governs gates and facts of the story's state, not moves (f7, f8): Q1.
2. Item (1) "not counted toward `case_returns_max`": D-51HOU (1) counts every launch naming the chain (f15); r1 follows it (F1); A1's ladder bounds other repeated breaks (Q2).
3. Item (7) asks for 27 ids; F29 also names F-OB1, F-OB2, F-OB8, which F6 keeps: kept (Q5).
4. Item (8): false at HEAD is "the frame holds 40" (f1); corrected there and in four sibling parts.

## 1. Section 1

Variety (frame section 1 axes):
- axis 3: touched -- a direct `tests` entry gets the base proposal on the root question (RW2-21, RW2-25); no runner row (AR-2).
- axis 6: touched -- receipts, re-check and told states on the agent-led road as on the delivery launch (RW2-10, RW2-11, RW2-14).
- axis 7: touched in wording -- lease per unit (RW2-2, RW2-3); a `cases` claim beside its performer's (RW2-4, RW2-5).
- axis 8: touched -- route `none` keeps the delivery contract (RW2-11); A19 no longer narrows the agent-led path (RW2-26).
- axis 9: touched -- the proposal rides the root question; route `none` tells states by `notice` / `delivery_blocked`; a break's question is A1's `critical`: no new form.
- axis 11: touched -- a claim keyed (stage, group, kind); no or unknown `kind` = a performer's (RW2-4).
- axis 13: touched -- NO TEST BASE needs no OB-1 entry, on both entries; X5 runs with no stage list (RW2-11).
- variety: none on axes 1, 2, 4, 5, 10, 12 -- no language, surface, code readiness, source path, document language or risk rule is read.

Invariants touched: A29 INVARIANT (no launch twice): kept; the key gains `kind`, only the `before: performer` pair runs together. D-51HOU (1), (3): kept, on the break road too. AR-27 (nothing shown delivered unless `confirmed`/`written`), AR-28 (an unreadable re-check stays `unknown`): extended to route `none`. P31: route `none` takes the delivery launch's receipt step (AR-2). AR-21: the row list printed from `record.py` rows. `factory/RULES.md`: no line changed; read: Delivery and reporting, Universality across projects. DoD change check: the Lead re-greps each Old at apply; `python -B forge/tools/refs.py check` green.

Checks added or altered (owner, class):
- C4-1 `open` "author launch live" = a live `cases` claim (data, `run_stage.py`; xref claim <-> return, cut, `claim_broken`).
- A29 claim key, `parallel_max` count (data; safety); a cut or broken `cases` launch counted toward its chain (data, D-51HOU (1)); repeated breaks on A1's ladder (data; its 3rd rung intent: the person).
- Relaunch block and route-`none` `start` print live `unknown` `delivery` rows (data, `run_stage.py`; presence).
- Route-`none` receipts and told states (judgment: the session by the plain line, AR-2; X5 data, unchanged).
- C2-3 proposal on a direct entry (judgment: the `tests` performer; intent: her answer writes the root).
- C2-5 "same bug" content (judgment: G6.C critic, AR-29).

Direction of error (an existing function in a wider role):
- A29 claim keyed by kind: toward fewer launches -- only the `before: performer` pair runs together. Adversarial: no or unknown `kind` -> a performer's (counted, blocks); a second `cases` claim of the group -> `claimed:`, nothing launched; a conductor beside a performer -> blocked.
- Breaks counted toward `case_returns_max` (D-51HOU (1)): toward bounded. Adversarial: a host killing every author launch -> the chain spent, the case to G4.C as it stands; a performer killed thrice -> conductor, then `critical`; `released` -> relaunched, no rung.
- Route-`none` re-check: toward never twice -- no re-send while a row is `unknown` and unreadable.

project differs / free agent:
- C4-1: unchanged (route `none`: the same delivery contract, P8/C3-7); free agent re-posts after a crash; the factory names each `unknown` row to re-check first.
- A29: unchanged (`parallel_max`, `sharing` per unit by her word or practice); free agent: no lease; the `cases` pair costs no slot.
- C2-3 / A2: the project's base, else a proposed one, her word on both entries; free agent proposes a framework too, the factory asks once with the root.
- C2-5: the project's tracker and bug form; free agent says "still broken"; the page asks steps, ids and a proposal.
- A19: unchanged.

Producers, each in an owning card: `run_stage.py` (relaunch block, `start` row list, claims: C4-1, A29 inside it); `record.py` rows (C3-1); `exit_check.py` (C3-3); `bug.md` (C2-5); `automate.md` (C2-3); `stand.md` (C2-4, A29 amend); `START.md` (C4-1 + A19).

## 2. Passages

**RW2-1** part8, section 1 invariants table, A29 claim row. Old: «| one claim per (story, stage, group), written under the record lock before the launch |» New: «| one claim per (story, stage, group, kind), written under the record lock before the launch; a `before: performer` kind's claim runs beside its group's performer claim, never counted by `parallel_max` |» Test: A29 test claim row (K17, RW2-8).

**RW2-2** part8, section 1 invariants table, A29 lease row. Old: «| a stand lease per stand name;» New: «| a stand lease per lease unit `<name>/<variant>` (A29 (b));» Test: A29 test lease row {per unit} (K16), unchanged.

**RW2-3** part8, A29 amends (C2-4 `stand.md` rule). Old: «key `stand` `sharing` stays whole-stand;» New: «key `stand` `sharing` stays per lease unit (LEASE UNIT, (b)), never per resource;» Test: A29 test lease row {per unit} (K16), unchanged; the rule now agrees with it.

**RW2-4** part8, A29 Delivers (a) CLAIM. Old: «A live claim makes that (stage, group) running for every later compute:» New: «A claim is keyed (stage, group, kind), one with no or an unknown `kind` read as a performer's; a live claim makes that (stage, group) running for every later compute, except that a `before: performer` kind (A1 `cases`) and its group's performer each run beside the other's claim (C4-1 `open`, W-417JGZ):» Test: A29 test claim row (K17).

**RW2-5** part8, A29 Delivers (a) CLAIM. Old: «(`parallel_max` counts live claims;» New: «(`parallel_max` counts live claims of groups, a `before: performer` kind's claim never (C4-1 `waiting`);» Test: A29 test claim row (K17).

**RW2-6** part8, A29 Delivers (a) LIVENESS. Old: «first takes C4-1's saved-story resume check (`stopped`), as A1's first cut does;» New: «first takes C4-1's saved-story resume check (`stopped`), as A1's first cut does; a break ends its own (stage, group, kind) claim only, the group's other live claim going on; a broken or cut `cases` launch of cause `cases returned` (or its relaunch) counts toward its chain (C4-1 `open`), a spent chain not relaunched (D-51HOU (1), (3)); else a second break of the same work with no return between is A1's 2nd cut (conductor seam), a third the 3rd: `critical` naming what broke (stage, group, kind, each `claim_broken` cause and ts) and how often, options "relaunch once more" / "narrow to <ids>" / "skip with a named reason"; cuts and breaks of one work share A1's count; a `released` break (her door) never climbs;» Test: A29 test claim row (K17).

**RW2-7** part8, A29 keys. Old: «`release --variant mock` keeps `stage`'s holders.» New: «`release --variant mock` keeps `stage`'s holders. K17 (W-417JGZ) group A's automator claimed and running, `parallel_max` 1: A's `cases` claim written and its author launched beside it on a return (cause `cases returned`), no `claimed:` line, group B still waiting; the author's `next` and child killed -> `claim_broken: process gone` for the `cases` claim only, the automator's live, the author relaunched with the resume check, both launches counted (D-51HOU (1)); killed again -> the chain spent at `case_returns_max` 2, no relaunch; a performer killed three times on one work -> the conductor seam, then `critical`; a claim with no `kind` -> a performer's.» Test: A29 test claim row (K17, RW2-8).

**RW2-8** part8, A29 test. Old: «claim {two `next` behind a barrier, two groups,» New: «claim {two `next` behind a barrier, two groups, a `cases` claim beside its performer's (K17: outside `parallel_max`, broken alone, counted toward its chain, a performer's repeat up A1's ladder, no `kind` -> a performer's),» Test: this row (`f/tests/test_run_stage.py`).

**RW2-9** part8, section 1 (Gate rows). Old: «Gate rows: the frame holds 40 (X 7, G 29, D 3, W 1; X7 by the spec walk, phase 1), with part 4-3's five 45, under F9's budget (`forge/budgets.json` row `gate_rules`, ceiling 50 since W-409JGZ, raised from 45; OB.1 and G1.5 take 47 once applied);» New: «Gate rows: the frame holds 42 (X 7, G 30, OB 1, D 3, W 1; X7 by the spec walk, phase 1; G1.5 and OB.1 applied 09.12.2026), with part 4-3's five 47, under F9's budget (`forge/budgets.json` row `gate_rules`, ceiling 50 since W-409JGZ, raised from 45);» Test: none -- a count; witness the frame-row Grep (f1).

**RW2-10** part3b, C4-1 Delivers (route `none`, `follows`). Old: «a later `start` reads `follows` from the header, a different» New: «a later `start` reads `follows` from the header and prints after the brief every live `unknown` `delivery` row of the story (C3-1), each with the line `re-check at its destination before any re-send (C3-7 Receipts)`, as the Relaunch block does; a different» Test: C4-1 test row agent-led entry (K3, K6; RW2-18).

**RW2-11** part3b, C4-1 Delivers (the route-`none` plain line). Old: «put each stop to the person through `ask.py`, at the report stop each outward destination with `opens: story`, as no delivery launch runs here (C4-3);» New: «put each stop to the person through `ask.py`, at the report stop each outward destination with `opens: story`, as no delivery launch runs here (C4-3); write each outward item's `delivery` row through `record.py` as C3-7 Receipts say (`unknown` with the attempt before the send, then the state its answer settles); before any re-send of an `unknown` row re-check it at its destination and revise it with `recheck`, and where the re-check cannot read the destination do not re-send: the row stays `unknown`, named in the report; after your last outward write run `exit_check.py --story <id> --stage report --when exit` again (with no `--follows` and no stage list all the same), so X5 reads the new rows, and tell the states in one message as the delivery launch does (`ask.py ask --form notice`, each `refused` item a `delivery_blocked` entry, C4-3);» Test: C4-1 test row agent-led entry (K6; RW2-18).

**RW2-12** part3b, C4-1 `open`. Old: «one author launch per group at a time (journal: a `cases` launch with no return);» New: «one author launch per group at a time (a live `cases` claim of the group, A29 (a): its return, cut or `claim_broken` ends it; a cut or broken author launch of cause `cases returned` is relaunched as A29 (a) says, resume check first, its block naming every case of the group with an open return and a chain not spent and taking every open return of each, one written during the broken launch included (D-51HOU (1)); each such launch counts below, a spent chain not relaunched (D-51HOU (3)));» Test: C4-1 test row stage-4 order and case returns (K15; RW2-20).

**RW2-13** part3b, C4-1 `open` (chain). Old: «journaled author launches of cause `cases returned` naming it, one that answered nothing counted;» New: «journaled `cases` launches whose block names it (D-51HOU (1)), of cause `cases returned` or the relaunch of one, one that answered nothing, was cut or whose claim broke counted too;» Test: C4-1 test row stage-4 order (K15; RW2-20).

**RW2-14** part3b, C4-1 Relaunch block. Old: «of any knowledge it brings, C3-2's common line); never a previous transcript or summary (AR-21, P4).» New: «of any knowledge it brings, C3-2's common line); every live `unknown` `delivery` row of the story (C3-1: a pre-send row, or one a re-check left unsettled), whichever launch wrote it (the delivery launch, or an `opens: story` write of another launch, C4-5), each with the line `re-check at its destination before any re-send (C3-7 Receipts)`; never a previous transcript or summary (AR-21, P4).» Test: C4-1 test row relaunch block (K3; RW2-19).

**RW2-15** part3b, C4-1 keys K3. Old: «an answer's relaunch its question id;» New: «an answer's relaunch its question id; a relaunch after a cut that left a pre-send `unknown` `delivery` row (a delivery launch; a `tests` launch's `opens: story` write) names that row with the re-check line, and so does a second `start` of a route `none` story;» Test: C4-1 test rows relaunch block and agent-led entry (RW2-18, RW2-19).

**RW2-16** part3b, C4-1 keys K6. Old: «and the plain line (W-403JGZ), its critic sentence naming both roads» New: «and the plain line (W-403JGZ), its receipt sentence (each outward item's `delivery` row as C3-7 Receipts say, the re-check before any re-send, no re-send where it cannot read, then X5 by `exit_check.py --stage report`, no stage list too, and one message of the states), its critic sentence naming both roads» Test: C4-1 test row agent-led entry (RW2-18).

**RW2-17** part3b, C4-1 keys K15. Old: «an author launch answering nothing -> counted,» New: «the author's process killed mid-launch -> `claim_broken: process gone` for its `cases` claim only, the automator running on, the author relaunched with the resume check taking every open return, one written during the killed launch included, both launches counted (D-51HOU (1)); killed again at `case_returns_max` 2 -> spent, no relaunch, the case to G4.C as it stands; the author cut -> claim ended, counted; an author launch answering nothing -> counted,» Test: C4-1 test row stage-4 order (RW2-20).

**RW2-18** part3b, C4-1 test. Old: «agent-led entry and kept output, the brief holding» New: «agent-led entry and kept output {the plain line's receipt sentence, X5 with no stage list too (K6); a second `start` after a cut naming a pre-send `unknown` row with the re-check line (K3)}, the brief holding» Test: this row (`factory/tests/test_run_stage.py`).

**RW2-19** part3b (not part3, whose C3-2 test row holds the same Old once), C4-1 test. Old: «relaunch block | plan 1б needed 3;» New: «relaunch block {a live `unknown` `delivery` row named with the re-check line after a delivery cut and after a `tests` launch's `opens: story` write (K3)} | plan 1б needed 3;» Test: this row.

**RW2-20** part3b, C4-1 test (K15 cell). Old: «{revised, kept, concurrent, multi-defect launch, answered nothing,» New: «{revised, kept, concurrent, multi-defect launch, author killed or cut {counted, relaunched taking every open return; twice -> spent, to G4.C}, a fix-round author launch cut -> not counted (D-51HOU (4)), answered nothing,» Test: this row.

**RW2-21** part2b, C2-3 Delivers (NO TEST BASE). Old: «The G3.P approval is the one ask and writes the root (A10);» New: «The G3.P approval is the one ask and writes the root (A10); with no `plan` stage entered (a direct `tests` entry, C4-1) the `tests` performer makes the same proposal in the same plain words, and it rides the one root question at its first test write (frame 2e; A2 edges), nothing written outside `work_root` meanwhile and her answer writing the root (A10); a `tests` root she already granted asks nothing: the base goes inside it and the proposal is named in the report;» Test: C2-3 K6 seeded set (RW2-22); C2-3 test: none -- as C2-2 (judgment text).

**RW2-22** part2b, C2-3 keys K6. Old: «in the G3.P message, the reason given, asked once;» New: «in the G3.P message, the reason given, asked once; the first fixture on a direct `tests` entry -> the proposal (framework, version, reason, root) in the one root question at the first test write, nothing written outside `work_root` before her answer, her answer writing the root;» Test: this key's seeded set (C2-6 form, key written before the run).

**RW2-23** part2b, C2-3 project differs. Old: «none -> a proposed base in its own root, her approval at G3.P;» New: «none -> a proposed base in its own root, her approval at G3.P, or on a direct `tests` entry with the one root question;» Test: none -- the line restates RW2-21; witness C2-3 K6.

**RW2-24** part2b, C2-5 Delivers (verifying a filed bug's fix). Old: «outcomes confirmed / same bug / another defect / not yet possible -- a green» New: «outcomes confirmed / same bug / another defect / not yet possible -- same bug: the red cites the ticket (`known_bug`, A26) and no draft is written; the report gives the steps that reproduced it (its check's case) and its run and evidence ids, and proposes keeping the ticket open or reopening it, the change itself an outward write only under her permission (the G6.P batch; on the agent-led path an `opens: story` row, C4-3); a green» Test: none -- judgment text (C2-5 test: none, as C2-2); witness: G6.C on a verify-a-fix story (AR-29).

**RW2-25** part4, A2 Delivers (a product file the project's way needs). Old: «due at the plan stop, so it rides G3.P's one message, C4-3 K17;» New: «due at the plan stop, so it rides G3.P's one message, C4-3 K17; with no `plan` stage entered (a direct `tests` entry) it rides the one root question at the first test write, one `ask.py ask --batch` message (frame 2e; C2-3 NO TEST BASE), or, with the root already granted, is asked at the first need of that product file;» Test: no code row (the due point is the performer's ask, AR-2); witness C2-3 K6's direct-entry task (RW2-22).

**RW2-26** part4-2, A19 Delivers (install step). Old: «the agent-led path is for no runner only;» New: «an install refusal never takes the agent-led path (that path: no runner, below; or no route, host profile, proven launch or capability, C4-1 Delivers);» Test: A19 test row, START.md K1 key run (RW2-27).

**RW2-27** part4-2, A19 keys K1. Old: «the question with costs, the agent-led fallback, the AR-16 exceptions,» New: «the question with costs, the agent-led fallback with both its roads (no runner; no route, host profile, proven launch or capability, C4-1) and no sentence narrowing it to one, the AR-16 exceptions,» Test: A19 test row (START.md: the K1 and K3 key run).

**RW2-28** part3b, C4-12 amends. Old: «A19 (OB-P10); C4-1; C4-3; C4-11. Passages: section 3.» New: «A19 (Delivers); C4-1; C4-3; C4-11. Passages: section 3 of `forge/specs/20261208-onboarding-card-draft.md`.» Test: none -- a citation.

**RW2-29** part3b, C4-12 Delivers (`stages.yaml` row). Old: «row `onboard` as OB-P8a:» New: «row `onboard` as C3-2's stages table holds it:» Test: none -- a citation.

**RW2-30** part3b, C4-12 gate row OB.1. Old: «predicate `knowledge_outcome` (OB-P16)» New: «predicate `knowledge_outcome` (C3-3 predicate list)» Test: none -- a citation.

**RW2-31** part3b, C4-12 Start. Old: «--route onboarding --mode <m>` (OB-P11), from START.md after the version line and profile step (OB-P10).» New: «--route onboarding --mode <m>` (C4-1 Delivers), from START.md after the version line and profile step (A19 Delivers).» Test: none -- a citation.

**RW2-32** part3b, C4-12 Start. Old: «NOT ONBOARDED (OB-P17)» New: «NOT ONBOARDED (C4-3 Modes)» Test: none -- a citation.

**RW2-33** part3b, C4-13 amends. Old: «C4-1 and `journal.py` `no_move` fields (HP-P24); C4-3, C3-6, A10: HP-1b; C0-4: HP-1c. Passages: section 3.» New: «the `no_move` fields of C4-1 and of `journal.py` (C4-6); C4-3, C3-6, A10: HP-1b; C0-4: HP-1c. Passages: section 3 of `forge/specs/20261208-unknown-harness-profile-draft.md`.» Test: none -- a citation.

**RW2-34** part3b, C4-13 Delivers (`run_stage.py` clause). Old: «written once in C4-1 edges (HP-P9):» New: «written once in C4-1 edges:» Test: none -- a citation.

**RW2-35** part3b, C4-13 Delivers (`run_stage.py` clause). Old: «C4-9's floor rows through `probe_state` (HP-P10).» New: «C4-9's floor rows through `probe_state` (C4-9 amends line).» Test: none -- a citation.

**RW2-36** part3b, C4-13 owns. Old: «factory/START.md (HP-P11);» New: «factory/START.md (A19 Delivers);» Test: none -- a citation.

**RW2-37** part3b, C4-13 deps. Old: «OB-1 (DN3); PN-2 (DN4).» New: «OB-1; PN-2.» Test: none -- a citation.

**RW2-38** part3b, C4-13 edges. Old: «(a second `start` of the same story: PN-2's PN2r)» New: «(a second `start` of the same story: C4-1 K6)» Test: none -- a citation.

**RW2-39** part3b, C4-14 amends. Old: «forge/COORDINATOR.md Release. Passages: section 3.» New: «forge/COORDINATOR.md Release. Passages: section 3 of `forge/specs/20261208-ins1-install-entry-draft.md`.» Test: none -- a citation.

**RW2-40** part3b, C4-14 Delivers. Old: «START.md step and head lines: INS-P5. Fence: INS-P7, INS-P8.» New: «START.md step and head lines: A19 Delivers (THE INSTALL STEP, the two head lines). Fence: A12 `write_work`; C4-5 edges (a write under the installed package).» Test: none -- a citation.

**RW2-41** part3b, C4-14 owns. Old: «factory/START.md (INS-P5), factory/hooks/outward_write.py (INS-P8);» New: «factory/START.md (A19 Delivers), factory/hooks/outward_write.py (C4-5 edges);» Test: none -- a citation.

**RW2-42** part3b, C4-14 owns. Old: «INS-P13: folded into HP-1c (L-178JGZ), its owns there.» New: «C0-4 `prepare`: folded into HP-1c (L-178JGZ), its owns there.» Test: none -- a citation.

**RW2-43** part3b, C4-14 test. Old: «`test_hooks.py` K11 | INS-P8.» New: «`test_hooks.py` K11 | C4-5 edges.» Test: this row (its carrier cell only).

**RW2-44** part3b, C4-14 edges. Old: «a wish to change the factory takes INS-P8's door» New: «a wish to change the factory takes the door C4-5 edges give a write under the installed package» Test: none -- a citation.

**RW2-45** part3b, C4-14 edges. Old: «installs into the clone first (INS-P13, P8)» New: «installs into the clone first (C0-4 `prepare`, P8)» Test: none -- a citation.

**RW2-46** part3b, C4-15 amends. Old: «Unchanged, named: C4-6, C4-8. Passages: section 3.» New: «Unchanged, named: C4-6, C4-8. Passages: section 3 of `forge/specs/20261209-pathres1-path-resolver-draft.md`.» Test: none -- a citation.

**RW2-47** part3b, C4-15 Delivers 2. Old: «`knowledge.py`'s root call (PR-P11):» New: «`knowledge.py`'s root call (C3-6 edges):» Test: none -- a citation.

**RW2-48** part3b, C4-15 owns. Old: «factory/RULES.md Delivery (PR-P23, PR-P38, with the code).» New: «factory/RULES.md Delivery (its tool line and its stored-path sentence, with the code).» Test: none -- a citation.

**RW2-49** part3b, C4-15 edges. Old: «(a `permissions` entry, PR-P32)» New: «(a `permissions` entry, C4-3 PERMISSIONS)» Test: none -- a citation.

**RW2-50** part3b, C4-15 edges. Old: «`observe` journals it marked `outside`, PR-P16)» New: «`observe` journals it marked `outside`, C4-5 Delivers `event`)» Test: none -- a citation.

**RW2-51** part3b, C4-15 edges. Old: «key order (small choice 10).» New: «key order.» Test: none -- a citation.

**RW2-52** part3b, C4-15 edges. Old: «rewritten by the clone's install (INS-P13)» New: «rewritten by the clone's install (C0-4 `prepare`)» Test: none -- a citation.

**RW2-53** part3b, C4-15 edges. Old: «An outside `work_root` -> granted (PR-P11),» New: «An outside `work_root` -> granted (C3-6 edges),» Test: none -- a citation.

**RW2-54** part6, A26 (fixtures sentence). Old: «(K8 also `around_none` written at `reds`, RD33)» New: «(K8 also `around_none` written at `reds`, A28 K8)» Test: none -- a citation.

**RW2-55** part6, section 1 (Gate rows). Old: «Gate rows: the frame holds 40 (X 7, G 29, D 3, W 1; X7 added by the spec walk, 08.12.2026) and with part 4-3's five rows 45, under the `gate_rules` ceiling of `forge/budgets.json` (50 rows since W-409JGZ, raised from 45; OB.1 and G1.5 take 47 once applied);» New: «Gate rows: the frame holds 42 (X 7, G 30, OB 1, D 3, W 1; X7 added by the spec walk, 08.12.2026; G1.5 and OB.1 applied 09.12.2026) and with part 4-3's five rows 47, under the `gate_rules` ceiling of `forge/budgets.json` (50 rows since W-409JGZ, raised from 45);» Test: none -- a count (f1).

**RW2-56** part6, section 3 F113. Old: «after X7, 08.12.2026: 40 + 5 = 45, so a G5.5 would be the 46th row, the 48th once OB.1 and G1.5 land,» New: «after X7, G1.5 and OB.1 (counted 09.12.2026): 42 + 5 = 47, so a G5.5 would be the 48th row,» Test: none -- a count (f1).

**RW2-57** part5, section 1 (Gate rows). Old: «Gate rows: the frame holds 40 (section 3: X 7, G 29, D 3, W 1; X7 added by the spec walk phase 1, 08.12.2026), with part 4-3's five rows (G3.5, G4.6, G5.4, G6.4, D4) 45 (apply review t-9607 S-a), under F9's ceiling: `forge/budgets.json` `gate_rules` 50, raised from 45 by W-409JGZ, 47 with the accepted drafts' OB.1 (OB-1) and G1.5 (SF-1) once applied;» New: «Gate rows: the frame holds 42 (section 3, counted 09.12.2026: X 7, G 30, OB 1, D 3, W 1; X7 added by the spec walk phase 1, 08.12.2026; G1.5 and OB.1 applied 09.12.2026), with part 4-3's five rows (G3.5, G4.6, G5.4, G6.4, D4) 47, under F9's ceiling: `forge/budgets.json` `gate_rules` 50, raised from 45 by W-409JGZ, three slots free;» Test: none -- a count (f1).

**RW2-58** part5, section 3 F108 (c). Old: «it would be the 46th row, the 48th once OB.1 and G1.5 land (the frame 40 after X7 + part 4-3's 5 = 45; apply review t-9607 S-a, 08.12.2026; before X7 it was the 45th» New: «it would be the 48th row (the frame 42 with X7, G1.5 and OB.1 + part 4-3's 5 = 47, counted 09.12.2026; before X7 it was the 45th» Test: none -- a count (f1).

**RW2-59** part5, section 4 (A24 bullet). Old: «after X7 the frame holds 40 gate rows, with part 4-3's five 45 (apply review t-9607 S-a, 08.12.2026), under F9's ceiling of 50 (`forge/budgets.json` `gate_rules`, raised from 45 by W-409JGZ; OB.1 and G1.5 take 47 once applied);» New: «the frame holds 42 gate rows (X7, G1.5 and OB.1 included, counted 09.12.2026), with part 4-3's five 47, under F9's ceiling of 50 (`forge/budgets.json` `gate_rules`, raised from 45 by W-409JGZ);» Test: none -- a count (f1).

**RW2-60** part7, section 1 (Gate rows). Old: «Gate rows: the frame's 40 (X 7, G 29, D 3, W 1; X7 added by the spec walk, decision 7) and part 4's five make 45,» New: «Gate rows: the frame's 42 (X 7, G 30, OB 1, D 3, W 1; X7 added by the spec walk, decision 7; G1.5 and OB.1 applied 09.12.2026) and part 4's five make 47,» Test: none -- a count (f1).

**RW2-61** part10, section 1 (Adds). Old: «frame section 3 holds 40 rows since X7, with part 4-3's five 45; the `gate_rules` ceiling of `forge/budgets.json` is 50 since W-409JGZ, raised from 45, and OB.1 and G1.5 take 47 --» New: «frame section 3 holds 42 rows since G1.5 and OB.1 (09.12.2026), with part 4-3's five 47; the `gate_rules` ceiling of `forge/budgets.json` is 50 since W-409JGZ, raised from 45 --» Test: none -- a count (f1).

**RW2-62** part3b, C4-1 edges (a launch ended with no `cut` and no return). Old: «is resumed as after a cut: its relaunch first takes the resume check of `stopped`;» New: «is resumed as after a cut: its relaunch first takes the resume check of `stopped`, and a repeat on the same work with no return between climbs A1's ladder, one `released` by her never, a `cases` chain's bound first (A29 (a), C4-1 `open`);» Test: C4-1 test row stage-4 order (K15; RW2-20); A29 claim row (K17).

**RW2-63** part3, C3-1 keys K14. Old: «the write keeps its permission (RF1r)» New: «the write keeps its permission (C4-3 revocation)» Test: none -- a citation.

**RW2-64** part3b, C4-9 test row. Old: «| PN1r, P15;» New: «| C4-9 edges, P15;» Test: none -- a citation.

## 3. Forks (questions to the Lead, each with a recommendation)

- Q1 (brief contradiction 1) Where an author launch's liveness lives. (a) A29's claim as A29 carries it (journal `claim`/`claim_broken`); C4-1 cites A29 (a), not the journal; D-41 governs gates and facts of the story's state, and the launcher's moves read record + journal (C4-1 Delivers; t-9855JGZ S7). The chain count stays on journaled launches (D-51HOU (1)): a launch that answered nothing leaves no record row to count. (b) Claims and launch returns move into the record (a `claims` section written by `next` under L1; A29, C3-1, C4-6, frame 2a/2f, A1 cut counts): its own node. Rec (a); ruled (a).
- Q2 (brief contradiction 2) The bound on repeated breaks. (a) A1's ladder for any launch kind (A29 (a), one road) -- drafted; a `cases` launch also counts toward its chain, broken or cut (D-51HOU (1)), so a spent chain stops first (r1, F1); (b) the ladder for `cases` only (a second rule for one kind); (c) only breaks after the first counted (against D-51HOU (1)). Rec (a); ruled (a).
- Q3 A direct `tests` entry whose tests root she already granted. (a) No question: the base goes in that root, the proposal named in the report -- drafted; (b) ask her anyway (one more question; the root is already her word). Rec (a).
- Q4 Review 4 N2's optional A26 join (run and evidence ids in the facts' Product bugs listing). (a) No join: the page asks the report for them, G6.C judges -- drafted; (b) A26 K19 listing gains them (a `docs_build.py facts` change, C3-5 owns). Rec (a): no code reads them.
- Q5 (brief contradiction 3) Fork ids in placed cards (F-OB1, F-OB2, F-OB8, F-HP1, F-HP4, F-INS2, F-INS3, F-PR1..F-PR3). (a) Kept, as F6 rules and the brief's list holds; (b) replaced by the amended sections, as F29 asked for the F-OB ids. Rec (a).
- Q6 (fix the class, exit) C4-15 carries the PATHRES-1 draft's local finding ids F1, F2, F5, F6, F7, F8, F10, N3, N5 (and Q11, R16 of the collector draft) in about 30 places; F8 and F12 collide with frame forks (F8 = the round count C4-1 uses). (a) A node: each replaced by its meaning, executor the Lead's designer; (b) one line in C4-15 naming the draft as their home (collision kept). Rec (a).
- Q7 (fix the class, exit) A gate path reads the journal outside L-192JGZ's list: C4-1 `refused`, a pass matches only when its (variant, build) pairs "are those journaled with the refusal it references". (a) Add it to L-192JGZ (open, f9); (b) leave it (a launcher's move). Rec (a): a pass lifts a gate debt.

## 4. Small choices closed

1. `Passages: section 3.` points to its draft by path, not dropped: the trail stays resolvable.
2. C4-1 `waiting` unchanged: it already agrees with A29 after RW2-5.
3. The Relaunch block and route-`none` `start` list every live `unknown` row (also one a re-check left unsettled): re-checked again, the safe side.
4. Dated history left: part5 Revision r1 and its trail, part4 "39 -> 44", C4-12 ratchet steps: records of their rounds.
5. Counts dated "counted 09.12.2026" (no hash in spec text).
6. `(DN3)`, `(DN4)`, `(small choice 10)` fixed with the 27 ids: the same class.
7. F3 (iii), (iv): `released` never climbs (her door; the critic's rec.); cuts and breaks of one work share A1's count (A29 resumes a break as after a cut).
8. F7: with no stage list `--stage report` runs all the same (no new door, AR-2).
9. K17 shows the ladder on a performer: at the default `case_returns_max` 2 a `cases` chain spends first.

## 5. Siblings: journal readers on a move or gate path (D-41 class)

| # | site | reads | here |
|---|---|---|---|
| J1 | C4-1 `open`: author launch live | journal `cases` launch, no return | applied: RW2-12 (A29 claim) |
| J2 | C4-1 `open`: chain count | journaled `cases` launches naming the chain (D-51HOU (1)) | applied: RW2-13 (cut or broken counts); carrier D-51HOU, stays (Q1) |
| J3 | C4-1 Delivers: `next` "from record + journal" | journal | n/a: a launcher's move (f7, f8); Q1 (b) |
| J4 | A29 (a) liveness, `claim_stale_s` | `claim`, `launch`, `test_run_*` events | n/a; Q1 (b) |
| J5 | A29 (b) `stand_wait_s` | `stand_wait` events | n/a; Q1 (b) |
| J6 | A1 cut ladder; C4-1 edges "no `cut` event and no return" | `cut` events | n/a; Q1 (b) |
| J7 | C4-1 `refused` pass match (variant, build) "journaled with the refusal"; `refusal_relaunch_max` over the refusal trail (A28) | refusal trail | gate path: not applied, Q7 |
| J8 | C4-1 `no_move` dedupe | last journal line | n/a: a write dedupe; the state never from it |
| J9 | C3-1 / C3-3 X5 `at` | hook's journaled `seq` | L-161JGZ (t-9855JGZ), a non-goal |
| J10 | `result_per_obligation`, `rerun_per_agent_run`, `probe_per_autotest`, X7 `docs_given`, `world.py diff` | `launch`, `docs_given`, `observe` | L-192JGZ (open), not here |
| J11 | C4-3 share of breaking questions | journal count | n/a: a dashboard figure |
| J12 | A25 replay `wall_s` "read from the journal" (part5) | `launch` | n/a: a measurement, not the story's state (D-41) |
| J13 | A30 facts `cost` by `dashboard.py` (part8) | token, wall fields | n/a: a measurement |
| J14 | A27 finding text (part7; the critic's, not re-read) | journal figures | n/a: a measurement |
| J15 | frame 2f `FACTORY_ATTEMPT` (part4-2) | earlier `launch` events | n/a: a launcher's move |

## 6. Readers

Lead's list (`dispatch.py context --all`), answered:
- `forge/board/plan.json` (all parts): unchanged -- no card id, heading or key is added or removed.
- `forge/refs.json` (part2b, part4-2, part8, part6): unchanged -- no line added or removed in any part (its line-based legacy tokens keep their targets); no allowed token removed; r1's part3 edit is inside one line.
Blind spots (critic.md readers-search line), Grep `light-factory-spec` over READER_ROOTS less RECORDS: 3 files, 118 hits -- `forge/board/plan.json` 103, `forge/refs.json` 14, `forge/board/check_coverage.py` 1. The last is not on the Lead's list: it reads every part's `### <id> ` headings (B11 coverage) -- unchanged, no heading touched. Positive control: the same Grep hits the spec parts under `forge/specs/` (RECORDS).

## 7. Trail

- t1 Olds: each Grep `-o` (fixed text, regex-escaped) over its part: r0 61 Olds, each one hit (part8 9, part3b 37, part2b 4, part4 1, part4-2 2, part6 3, part5 3, part7 1, part10 1). r1 (working tree 09.12.2026, after LI): part8 9, part3b 39, part3 1 re-grepped `-o`, one hit each, the other parts' 16 by line count; RW2-19's Old also once in part3 (C3-2 test); RW2-59's head twice in part5 (Revision line), the whole Old once.
- t1b r1 disjoint: RW2-62..RW2-64's Olds and neighbours grepped over the 20261209 drafts (SL, XR, GJR, LI, three more): no hit; SL cuts 1, 7 share no span with RW2-12, -13, -15, -17, -20, -62.
- t2 ids: Grep `-o` `\b(HP-P\d+|INS-P\d+|OB-P\d+a?|PN2[a-z]+|PR-P\d+|GK-P\d+|TA\d+|TR\d+|RD\d+|SF\d+[a-z]?|AC\d+|J\d+)\b` over part3b: 27; `\b[A-Z]{2,4}\d?-P\d+[a-z]?\b|\bPN2[a-z]{1,2}\b|\bRD\d+\b` over all parts: part3b 15 lines, part6 1 (control: the drafts hold the same ids); r1 `\b[A-Z]{2}\d[a-z]\b`: RF1r (part3), PN1r and PN2r (part3b; PN2r the control).
- t3 gate rows: f1, f2, f3.
- Read whole: the four re-walk reviews, the apply-coherence review, OB-1 re-review 2 (F28, F29) and 3 (head); at HEAD C4-1 whole, C4-12..C4-15 whole, A29 whole with part8 section 1, C2-3, C2-5, A2, A19, C3-7 (Delivers, edges), A1 `cut`, part5 section 1, F108, A24 bullet; D-41 (owner-words); L-192JGZ (worklist); `forge/board/check_coverage.py`; `dispatch.py` READER_ROOTS, RECORDS; `refs.py` check scope. r1: review t-9861JGZ; D-51HOU, D-52HOU; the slimming draft's cuts and C4-1 passages, A1's 3rd rung, C4-1 edges, A25, A30, part4-2 journal reads (Grep).
- Not run: `python -B forge/tools/refs.py check` (no shell; the Lead runs the DoD).
