# Re-review: RD-1 fix round r1 (stage 5 red analysis) -- critic t-9810JGZ (08.12.2026)

Reviewed: `forge/specs/20261208-red-analysis-draft.md` at ba3d6a3 (39,582 bytes, `wc -c`), fix diff `git diff 960aa5b ba3d6a3 -- <draft>`, against review t-9797JGZ findings 1-12 and the Lead's rulings in the dispatch edges. The working copy equals ba3d6a3 (`cmp`); the six target parts are unchanged from cdf8bb9 (the draft's base) to ba3d6a3 (`git diff --stat` empty). Plan gate; no code.

## Verdict lines per finding of t-9797JGZ

- 1 stale `gate_rules` 45: fixed -- RD11 New carries no number; section 2 item 2 and the section 3 invariant say ceiling 50 (`forge/budgets.json` reads `"ceiling": 50`); F-RD1 closed (a) W-410JGZ in section 7, RD3, RD16, section 1. Outside siblings stay listed in section 9 (see class notes: proposed node).
- 2 `known_bug` escapes the person: fixed by the Lead's ruling -- section 1 step 9, RD3, RD16, RD12, RD18 K19, RD19 say: no draft -> no stop, the filed-bug reds listed in the facts and `test_report.md`'s Product bugs item (C3-5 table holds that item) read at G6.P before anything goes outward and by the G6 critic; with drafts -> the `bug_or_not` body lists "Reds explained by bugs already filed". Matches the architecture report section 3 step 6 at ba3d6a3 (87719fc).
- 3 predicate premise: fixed -- RD11 maps every clause to `fields_present`, `live_ref`, `xref_both_ways` with a reading; the count and the hop are replaced by fields (red `bug`, bug `around`, F-RD5 (a)); BUG-2 naming RED-1 whose `bug` is BUG-1 fails the pairing on BUG-2 (K17), so a red sits in one bug with no count; leaving ruling К unscoped is then right.
- 4 A35 L8 ids: fixed -- RD31 swaps 73 -> 467; ledger package-agents.1 rows PA-73 (`dropped`, duplicate of PA-467) and PA-467 (`carried`, A35) read.
- 5 two spellings: fixed -- RD32; `duplicates not searched` now occurs only in RD32's Old (grep over parts and drafts).
- 6 K18: fixed -- "two reds whose shared cause is suspected, not confirmed".
- 7 empty root cause: fixed -- `root_cause: not established: <why>`, provisional by X6, `tells_apart` beside it the readings tried or `none: <why>` (RD10, RD13, K21, section 1 step 3); RD10 lists one empty home per new required field.
- 8 RULES headings: fixed -- section 3 answers all eleven headings of `factory/RULES.md` (11 `##` headings counted).
- 9 rulings labelled: fixed for F-RD1..F-RD4 and finding 2 (section 7, RD29 header); the same class recurs for F-RD5 (new finding 4).
- 10 PA-675 reason to differ: fixed -- `distinct_from <ref>` takes a story `bugs` id (RD10), RD13 regroups "unless each says why it differs", RD28.
- 11 default forms: fixed -- RD12 story words, no record id, drafts by title or tracker key; RD30 amends C2-5 Delivers; RD17 names the three templates and `measure/seeded/red-grouping/` in the owns path form A26 owns already uses. Neighbour of the same class left: new finding 2.
- 12 base line: fixed -- section 6 `base is origin/main: no` (origin/main d19be45 confirmed by `git rev-parse`), architecture report named as prose out of scope.

## Other verdict lines

- Lead's rulings in the edges: fit -- ceiling 50; no critic (W-410JGZ); known_bug as ruled; F-RD5 (a) drafted (label: finding 4); RD30-RD32 present.
- size: fit -- 39,582 <= 40,000.
- Olds once each: fit -- 32/32 found exactly once in their target part, in no other part, no two Old spans overlap (script; control `| G5.1 |` in the frame = 1).
- no overlap with GK-1, SF-1, OB-1, OB-2, PN-2, HP-1 drafts: fit -- every quoted string of 25+ characters in those drafts located in the parts (15, 38, 16, 2, 12, 4) and intersected with RD Old spans: 0 hits. GK-1 N7 (doors keep `revise` and the field): RD11 doors keep `record.py revise`. SF-1 SF9a anchors only on the first two columns of the C3-5 `bug_or_not` row.
- test traces (dispatch `test:`): fit -- see Spot-checks; all three meet.
- one road (Q12): fit -- one pairing (`bug` <-> `manifestations[].from`) for reds and `findings` rows, one search record; `known_bug` (a red, no draft) and `extends <ref>` (a draft) carry different facts.
- factory node (`project differs:` / `free agent:`): fit -- RD6, RD7, RD20, RD21, section 5.
- VARIETY: fit -- unchanged from r0: unknown tracker -> `duplicates: not searched: <why>`, no block, no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- new findings 1, 2, 5 (one reading stated in two places that now disagree); none found otherwise: grepped `duplicate_of|known_bug|duplicates.?not searched|xref_both_ways` over parts and drafts.
- CODE QUALITY: n/a -- spec text, no code.
- class completeness: walked RD23's exception against every part8 statement of G5.3's own-rows reading (head, invariant table, (d) READING, K7-K9, fix log), C3-5 table and C4-3 body line against RD12, frame G5.3 row against RD11 and K20, section 9 against the architecture report; leftovers: findings 1-3, proposed node below.
- probe: none -- plan gate, no new behaviour in code.

Overall: blocker, 1 blocking finding (new finding 1, failure_class capability). Findings 1-12 of t-9797JGZ are closed.

## New findings

1. BLOCKING. RD23 adds the exception "G5.3's look-around clause, read at `reds` over every live draft awaiting G5.P whoever wrote it", and K20 makes "a draft awaiting G5.P (a `product` one too) with neither `around` nor `around_none` -> G5.3 debt on `reds`". Part8 A28 keys still say "K9 ... `reds`' G5.3 reads no `product` row" (part8 keys line, Read tool); RD19 only adds `manifestations` and `duplicates` to the K9 fixture. Input: K9's fixture, a `product` draft with no `around`, at the `reds` exit -> the look-around clause owes a debt on `reds`, so K9's row fails; a builder who keeps K9 must skip `product` rows and then breaks K20. Same class: A28 K8 ("`reds` with no red and one product-stage draft -> `bug_or_not` asked") now owes `around` or `around_none` written at `reds` before the exit lets the stop be asked, and RD19 does not list K8; the part8 head invariant table row "G5.3 due at `product`, `tests`, `reds` over the exiting stage's own rows" states the old reading. Fix (RD-1, part8): a passage on K9 ("`reds`' G5.3 reads no `product` row but for the look-around clause, RD23"), K8's fixture gains `around_none` written at `reds`, RD19 names K8, and the invariant table row adds the exception. The part8 head line that also carries the stale 45 goes with the proposed sweep below.

2. Not blocking (fix before apply). RD12 adds the root cause, manifestations, links, search, look around and the filed-bug list to `q-bug-or-not.md`, but leaves the C3-5 table row "| `bug_or_not` body (`q-bug-or-not.md`) | bug-draft rows | per draft: what broke, ... |" and C4-3's "`bug_or_not` (body written by the `reds` performer from the bug-draft rows, ...)" (part3b) as they are. The stated reason (SF9a anchors on the row) covers only its first two columns, so the third can change. A builder of C3-5 or C4-3 reading those cards alone builds a body that holds no filed-bug reds. Fix: append "(and as amended by A26)" to the row's third column and to the C4-3 body clause, as RD30 did for C2-5. Neither text is in an in-flight draft's Old (grep: only p2a2 and p1a, both applied).

3. Not blocking. Section 9 says "The architecture report section 3 step 6 repeats finding 2's G5.P claim: the Lead's file". At ba3d6a3 that step carries the ruling ("Нет черновиков — нет и остановки: ... человек читает в отчёте на G6.P", 87719fc). The line is now false. Fix: drop it or say "carries the ruling (87719fc)".

4. Not blocking. Section 7 still has "**F-RD5** (new). (a) ... (rec., drafted) ... (b) ...", phrased as an open fork. The Lead took (a) (commit ba3d6a3, dispatch edges). This is finding 9's class. Fix: "F-RD5 (a), Lead".

5. Not blocking. The frame G5.3 row (RD2) states one direction of the pairing ("each `from` a red or `findings` row whose `bug` names this row back"). K20 ("unnamed in `manifestations` -> G5.3 debt") and RD11's door also owe the inbound one: a `findings` row whose `bug` names the bug but which no `from` names. Reds have the inbound direction in G5.1; `findings` rows have it only in K20, the door and RD11's `xref_both_ways` reading. GK-1 generates How checked from the frame rows. Fix: RD2 adds "and each `findings` row whose `bug` names this row is named in a `from`".

## Seam and class notes

- Proposed node: the W-409JGZ stale-45 sweep (part5 F9 ceiling lines, part6 A26 head and F113 (c), part8 A28 head, part10 head). Owner Lead, carrier W-409JGZ (`executed_in: []`). No worklist or plan row holds it: grep `sweep|gate_rules|ceiling 45` over `forge/worklist.yaml`, `forge/board/plan.json` found nothing but L-3; the control `W-410JGZ` was found in plan.json, 1 hit. It sits outside RD-1's Olds, and the Lead opens it.
- SF-1 (accepted, not applied: `sources_check` 0 hits in part3) owns stop texts. Finding 2 touches only the third column of the C3-5 row and the C4-3 body clause, which no SF-1 Old covers.
- `live_ref` (A23: "each row of `over` names a live row of the target section") is read in RD11 with a target filter (`findings` `kind: beyond` written at `reds`). That is still a link fact, not wording.

## Spot-checks

- Trace 1: RED-1 `product_bug`, `root_cause`, `tells_apart`, `known_bug: PROJ-12`, no other red. G5.1 `fields_present` is met ("`bug` or `known_bug`"). There is no `bugs` row, so G5.3 owes nothing. C4-3 "`bug_or_not` with no bug drafts -> not asked, G5.P closed by `empty: no_bugs`" (part3b, unchanged). `docs_build.py facts` and the Product bugs item list PROJ-12 with its root cause, read at G6.P (RD12, K19). Meets.
- Trace 2: RED-1 and RED-2 with one confirmed cause, both `bug: BUG-1`, BUG-1 `manifestations[0].from RED-1`, `[1].from RED-2`. `xref_both_ways` holds from each red and from each `from`, and G5.3 owes `manifestations`, `duplicates`, `around|around_none` (K17). Meets.
- Trace 3: RED-1 drafted as BUG-1 and RED-2 with `known_bug`. A draft exists, so `bug_or_not` is asked, and the body lists BUG-1 and, under "Reds explained by bugs already filed", RED-2 (RD12, K19 second half). Meets.
- Ledger PA-73/PA-467 read (package-agents.1.md). RULES headings: 11. budgets.json `gate_rules` ceiling 50. origin/main d19be45; `git rev-list --count origin/main..cdf8bb9` = 231 (the draft writes `estimate, not verified`, citing 225 at 960aa5b).
- Negative "no in-flight draft holds the C4-3 body clause or the C3-5 row text": grep found p2a2 and p1a only (positive control of the same shape).

## Trail

- Read: review t-9797JGZ whole; draft r1 whole; fix diff (persisted); architecture report section 3 step 6 at ba3d6a3; owner-words W-409JGZ, W-410JGZ; factory/RULES.md headings, Text shown, Contracts, Identity and evidence, Delivery and reporting; part3 C3-3 predicate list (`xref_both_ways` 1 hit), C3-5 table (test_report Product bugs, `bug_or_not` row), Who writes; part3b C4-3 `bug_or_not` lines; part4-2 A23 `live_ref`; part6 A26 owns, C3-1 `bug`; part8 head line 11, invariant table line 22, (d) READING, keys K7-K10 (Read tool); part10 A35 edges; GK-1 N7, K1; SF-1 SF9a/SF9b; ledger package-agents.1 PA-73/PA-467; worklist, plan.json.
- Commands: `git rev-parse HEAD` -> 760ceea; `cmp` head vs working copy -> same; `wc -c` -> 39582; olds.py (scratchpad t-9810JGZ-1) -> 32 x target 1, others none, no span overlap, control 1; overlap.py -> 0 overlaps; `git diff --stat cdf8bb9 ba3d6a3 -- parts` -> empty; `git rev-parse --short origin/main` -> d19be45; greps as cited.
