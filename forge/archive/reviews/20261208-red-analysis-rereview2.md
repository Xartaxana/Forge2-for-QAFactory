# Re-review 2: RD-1 fix round r2 by the Lead (stage 5 red analysis) -- critic t-9813JGZ (08.12.2026)

Reviewed: `forge/specs/20261208-red-analysis-draft.md` at 0eaa139 (37,014 bytes, `wc -c`; working copy = head, `cmp`), fix diff `git diff ba3d6a3ad670 0eaa13981ef5 -- <draft>` (byte-equal to the given `rd1-r2.diff`), against findings 1-5 of review t-9810JGZ and the dispatch edges. Tier check of the Lead's own fix. Plan gate; no code.

## Verdict lines per finding of t-9810JGZ

- 1 K9 / K8 / head invariant row vs RD23's look-around exception: fixed -- RD33 carries three Old/New pairs into part8: K8's fixture gains `around_none` written at `reds`; K9 reads "`reds`' G5.3 reads no `product` row but for its look-around clause"; the head invariant row adds "at `reds` its look-around clause over every live draft awaiting G5.P". RD19 names K8. Each Old is found once in part8 and in no other part. A residual sibling in the same key line (K7) is new finding 1.
- 2 C3-5 row / C4-3 body clause: fixed -- RD34 appends "; and as amended by A26" to the third column of the C3-5 `bug_or_not` row, and RD35 appends ", as amended by A26" to C4-3's body clause. A26 is where RD12 amends the forms, so the pointer is accurate. SF-1 SF9a's After-anchor (first two columns of that row) does not overlap RD34's span (script below). A neighbour sentence the fix made stale is new finding 4.
- 3 section 9 line: fixed -- the line is dropped.
- 4 F-RD5 label: fixed -- "F-RD5 ruled (a) by the Lead ... (rejected (b) ...)".
- 5 RD2 inbound pairing: fixed -- the frame G5.3 New adds "and each `findings` row whose `bug` names this row named in a `from`". This matches K20 ("unnamed in `manifestations` -> G5.3 debt") and RD11's door ("name each red or `findings` row whose `bug` names this bug in `manifestations`").

## Other verdict lines

- dispatch traces (`test:`): fit -- all three meet (Spot-checks).
- size: fit -- 37,014 <= 40,000.
- Olds once each, no overlap: fit -- every `Old:`/`After:` string of the draft is found exactly once across the spec parts, and no two RD spans overlap. RD33-RD35's spans intersect no `Old`/`After` span (over 4 characters) of any other `2026120*-*draft*.md`. Positive control: the first, unfiltered run flagged SF-1's one-character «x» example as an overlap, so the detector fires. Control `| G5.1 |` in the parts = 1.
- one road (Q12): fit -- one pairing (`bug` <-> `manifestations[].from`) now has both directions written for reds (G5.1) and for `findings` rows (G5.3). There is still one search record and one look record.
- factory node (`project differs:` / `free agent:`): fit -- section 5 adds "RD33-RD35: n/a -- package-internal keys and table text". That is true: they carry spec keys and pointers, not project data.
- VARIETY: fit -- unchanged by r2: unknown tracker -> `duplicates: not searched: <why>`, no block, no silent default.
- architecture: fit -- the frame G5.3 row (RD2) and part8's G5.3 READING are a producer/reader pair. Both now state the look-around exception (RD2, RD23, RD33). The judgment placement (AR-29) is named in RD3 and unchanged.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- new findings 1, 3, 4 (one reading stated in two places that disagree). Otherwise none found: grepped the RD33-RD35 Olds and `q-bug-or-not|bug_or_not|around_none|reads no .product. row` over parts and drafts.
- CODE QUALITY: n/a -- spec text, no code.
- tests (Q5): n/a as code. Each new key clause has its fixture named (K8, K9, K20). No duplicate key was found.
- class completeness: walked every A28 key that names a debtor or a stage for G5.3 (K7, K8, K9, K10), the (d) G5.3 READING including its last sentence ("A `bugs` row of `product` revised by `reds` is `reds`' row"), and the head row. Also walked: the C3-5 row and C4-3 clause against RD12/RD30; the draft's own neighbours of each changed statement (Dependency notes, section 5, section 6 blind spots, section 9); the section 1 pointer target (architecture report section 3 step 6) against RD2/RD18/RD23. Leftovers: new findings 1-4. All are fixes of this round, in RD-1's file.
- probe: none -- plan gate, no new behaviour in code.

Overall: fit_with_fixes, 0 blocking findings. Findings 1-5 of t-9810JGZ are closed. Four new findings, none blocking, all fix before apply.

## New findings

1. Not blocking (fix before apply; draft RD33 / part8 A28 K7). The look-around clause can only be met by `record.py revise <bug id>` adding `around` or `around_none` (RD11's G5.3 door). Part8 (d) G5.3 READING ends: "A `bugs` row of `product` revised by `reds` is `reds`' row (the revision), judged at `reds`." So at `reds` every product draft awaiting G5.P is either revised, and then judged WHOLE at `reds`, or left unrevised and owing the look-around debt. The draft never says this. K7 still reads "with only an agent-attached file -> debt at `product`'s exit, debtor `product`, never at `reds`". Input: K7's draft (no_test, agent-attached file only). Her pass on the product debt lets the run reach `reds`, and the performer writes `around_none` as K8 now does. The row becomes `reds`' row, and the evidence clause owes a debt at `reds`, debtor `reds`. K7's "never at `reds`" then fails. A builder keeping K7 has to leave the look-around unmet, which K20 makes a debt. Fix: RD33 adds to K7 "never at `reds` unless `reds` revises it (its look-around, A28 (d): then `reds`' row, judged whole)". The K9 passage or RD23 also states that consequence. Alternative (the Lead's fork): keep `around`/`around_none` out of the bug row's revision ownership. This fix is cheaper.

2. Not blocking (fix before apply; draft head). r2 dropped the manifest lines that sat under the title, and the edges announce only the section 1 and revision r1 changes. Gone: "Base: parts at HEAD cdf8bb9 ...; Node RD-1 (L-173JGZ). Rulings: W-406JGZ ...", the `designer:` and `manifest-skip:` lines, and "owns: this file. Apply: the Lead edits frame, part2b, part3, part6, part8, part10; factory files via the owning cards' builders." Grep over the head draft: `L-173JGZ` 0, `designer:` 0, `manifest-skip` 0, `Apply` 0, `owns:` 0. The control `W-409JGZ` gives 4. The designer rules (Draft form) require those lines, and r2 now also targets part3b (RD35), so the old Apply list would have been short anyway. Fix: restore the lines, with part3b added to Apply (about 600 bytes; the size stays under 40,000).

3. Not blocking (fix before apply; draft section 1). Section 1 now points to the architecture report, section 3 step 6, as stage 5 "as it will stand" for the owner. W-411JGZ makes that report her reading. Step 6 diverges from the spec on these points:
   - (a) Step 4 gives the look around "у каждого продуктового красного". RD2/RD23/K20 and now K8 require it over every live draft awaiting G5.P, a `product` draft with no red included.
   - (b) Step 3 has no `not established: <why>`, provisional (r1 finding 7).
   - (c) Step 5 has no regrouping before G5.P and no `distinct_from` reason to differ (r1 finding 10).
   - (d) Step 6 has no `not searched: <why>`.

   She would approve a stage 5 narrower than the one RD-1 builds. The pointer also calls W-410JGZ one of "the Lead's rulings". W-410JGZ is `kind: word` (owner-words.yaml); only the `known_bug` item is the Lead's. Fix: the pointer names (a)-(d) as "the spec goes further than step 6 in: ..." and labels W-410JGZ as her word. Or the Lead amends step 6; that file is the Lead's, so that is the Lead's choice.

4. Not blocking (draft section 4 Dependency notes, section 6 Blind spots). These are neighbour statements made stale by the r2 fix:
   - "SF-1 owns stop texts; RD12 leaves the C3-5 table row (SF9a's anchor) and C4-3 as they are" now sits directly under RD34/RD35, which change that row and that clause. Fix: "RD34, RD35 change only the row's third column and C4-3's body clause; SF9a anchors on the first two columns".
   - Section 6 Blind spots still says "the fixtures of C3-3 K10, A28 K7, K9 gain fields (RD19)". RD19 now names K8. Fix: add K8.

## Seam and class notes

- SF-1 SF9a: its After-anchor and RD34 touch the same C3-5 line at disjoint spans (offsets: RD34 at the row's end), so either order applies. GK-1 r3 (same commit): no Old/After span intersects RD33-RD35.
- The W-409JGZ stale-45 sweep (part8 A28 head included) stays the node proposed in t-9810JGZ, with the Lead as owner. RD33 does not touch the 45.
- RD33's K9 New cites "RD23", a draft passage id, inside part8 text. Parts carry such provenance tags already (part3 `RF1r`, part3b `PN1r`), so this is not a finding. "A28 (d) G5.3 READING", as RD2 writes it, would point inside the spec.

## Spot-checks

- Trace 1 (K9 + product draft): BUG-P written at `product`, live, awaiting G5.P. At `reds`, `around_none: stand gone` is written by `revise`. The look-around clause is met; the row is now `reds`' row (d), and RD19's fixture gains `manifestations` and `duplicates`, so the rest of G5.3 is met. Met. Without `around`/`around_none`, the K9 New gives "owes it at `reds`" -> G5.3 debt, debtor `reds` (RD2 "debtor `reds`", RD23). Meets.
- Trace 2 (K8): no red, one product draft with `around_none` written at `reds`, `manifestations` and `duplicates` (RD19). G5.3 at `reds` is met. C4-3: bug drafts exist -> `bug_or_not` asked. Meets.
- Trace 3: a `findings` row `outcome: bug`, `bug: BUG-1`, with no `from` of BUG-1 naming it. RD2's new clause is unmet -> G5.3 debt on BUG-1's stage (K20 second clause), door "name each ... `findings` row whose `bug` names this bug in `manifestations`" (RD11). If BUG-1 is an unrevised product draft, `reds` owes the look-around debt anyway, and revising it brings the clause in (d). Meets.
- Architecture report step 6 read at head (87719fc, last change): it carries the `known_bug` ruling ("Нет черновиков — нет и остановки"), so t-9810JGZ finding 3's fix (drop) is right.
- W-410JGZ: `kind: word`, `scope: factory`, open line "F-RD1 closed (a)". W-411JGZ: her request for the other stages at stage 5's detail; open line names section 3 step 6.
- Parts unchanged ba3d6a3 -> 0eaa139 (`git diff --stat` over spec parts empty).

## Trail

- Read: review t-9810JGZ whole; fix diff whole; draft sections 3 (head), 4 (RD2, RD11, RD12, RD18, RD19, RD23, RD33-RD35, Dependency notes), 5, 6, 7, 9, 10; part8 head row, (d) G5.3 READING, keys K7-K10; part3 C3-5 `bug_or_not` row; part3b C4-3 forms clause; SF-1 SF9a; architecture report section 3 step 6; owner-words W-410JGZ, W-411JGZ; `.claude/agents/designer.md` Draft form, Size and fix rounds.
- Commands: `git diff ba3d6a3ad670 0eaa13981ef5 -- <draft>` -> 22195 bytes, `cmp` with given diff -> same; `git show 0eaa139:<draft> | cmp - <draft>` -> same; `wc -c` -> 37014; `git diff --stat` over parts -> empty; `grep -oF` of RD33-RD35 Olds over parts and drafts -> part8 1 each, part3 1, part3b 1, plus applied p1a/p2a2 (as their New) and the draft itself; `scratchpad/t-9813JGZ-1/ov.py` -> all RD Olds once in the parts, no RD overlap, no overlap with other drafts, control 1; greps of the manifest keys as in finding 2.
- DoD `python -B forge/tools/refs.py check`: run after writing, output in the hand-back.
