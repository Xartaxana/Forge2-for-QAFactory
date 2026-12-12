# Review: stage-task pointer spec r3 (parent + part3 split) (t-10167PKP, critic)

Reviewed at HEAD 71ef6a95: forge/specs/20261211-stage-task-pointer-spec.md (r3, `wc -c` 37171 B) and forge/specs/20261212-pointer-part3-edits-spec.md (`wc -c` 7941 B); both under 40,000 B. r2 at 02ac1da2 was 42689 B. Against r1's review, rulings R1-R10, audit fixes plan item 1, W-523PKP (given, not reopened).

## Verdict lines

- spec as a whole (both files): blocker -- findings 1, 2; failure_class: tooling (r2 and r3 ran no witness, "no shell")
- r3 split: fit -- p3-1..p3-11 byte-identical to r2's 11 lines; part3 E key equal; parent E equals r2 E less that key (script, Trail)
- d2 assignments / E factory keys: blocker -- finding 1
- B b1 (C4-1 brief): blocker -- finding 2
- E part3 key: fit_with_fixes -- finding 3
- 1 sizes, Gap map: fit_with_fixes -- finding 4
- part3 file header: fit_with_fixes -- finding 5
- R5 (no count or cost key): fit -- neither E has a `json` or `global_counts` key; craft-pages keys pin ids per page only; the `cost` lives in d3 text, not a key
- OLDs: fit -- 39 pieces (25 parent, 14 part3), each `str.count` = 1 at HEAD in order, control `OLD+QQZ` = 0
- witness: parent FAIL (finding 1), part3 PASS
- one road (Q12): fit_with_fixes -- finding 2 is the one-road residual: the flow fallback's row reaches the free request's start by the shared brief
- factory node answers: fit -- `project differs:` and `free agent:` in 1 and c6
- VARIETY: fit -- p3-5 none line kept; axis 8 by table
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 1's stale text is duplicated in forge/specs/20261212-free-path-blocks-spec.md (its E `agent_led` key); none else found: grepped `explore\` row|craft set of the launch|craft_ref|stage's page|page index|pages whole|their pages and exit` over the built part files (positive control: same grep at HEAD, hits in part2b/3/4-3/6/8)
- CODE QUALITY: none found: spec gate, no code
- class completeness: walked the E keys of both files against the built tree (present and gone, HEAD and built), every `agent_led` reader (b1, b4, p3-5, K16, free-path E and readers line), the explore-set readers, the free-path OLDs quoting pointer NEW texts; leftovers are findings 1-3
- probe: none -- spec gate, no code to mutate

## r1 findings at HEAD

1. K15/K16: fixed -- p3-9 and p3-8 NEW as proposed; E keys present.
2. explore/delivery due lines: fixed -- p3-6 "or for `explore` (A36) and `delivery` (C4-8) the launch row's own exit rules"; K16 and p3-8 carry explore; A36's "rules X1, X3, X4, X5 and X7 at its own exit" `grep -c` 1 (control 0).
3. explore set readers: partly -- a36-1, p3-10, part4-3 owned, E keys added; the gone key for p3-10's fourth piece never hits (finding 3).
4. AR-10 sibling: fixed -- p3-11, E gone.
5. C4-1 plain line: fixed -- b4, b5, E.
6. agent-facing "pointer": fixed -- p3-3 NEW as proposed.
7. `cases` null row: fixed -- second option, "to the launch that started yours: your group's automator at the tests stage" (S10).
8. `agent_led` with no route: partly -- R8/W-523PKP make the row the flow fallback's and Edges says a no-route request gets no assignment, but b1 still prints the row in every `--route none` brief (finding 2).
9. rows byte-equal: fixed -- N1 DoD "a script prints each d2 row's `text` byte-equal".
10. W-519PKP: fixed -- p3-6 head and F2.
11. hand-regression: fixed -- "with a change", E key.
12. d3 numbers: partly -- d3 "read on action" and 0.3-0.6 KB written; the r2 `agent_led` row is 611 B (finding 4).
13. no-row VARIETY: fixed -- p3-5 none line.

The recon-class r1 findings (1-5) are backed at HEAD: each OLD r2/r3 added hits once in the part file.

## Findings

1. E `agent_led` key does not match d2 (blocks). Parent E present `"\"agent_led\",\n      \"stage\": null,\n      \"text\": \"You are one agent carrying this story"`; d2 row text: "You are one agent running this story's flow without the factory's standard launch". Input: N1 builds d2 as written -> witness prints `factory/data/assignments.yaml: missing '"agent_led", ... "text": "You are one agent carrying this story'`; N1's DoD (witness PASS) cannot be met, or a builder bends the row to the key. Fix (pointer spec E): ``"\"agent_led\",\n      \"stage\": null,\n      \"text\": \"You are one agent running this story's flow"``. With that one string changed on a copy, the witness prints PASS on the same tree. Sibling, same stale prefix: forge/specs/20261212-free-path-blocks-spec.md, its E assignments key (`"agent_led"` ... `"You are one agent carrying this story"`), owner t-10163PKP's review; it fails the same way on the built tree.

2. b1 gives the no-route request the `agent_led` assignment (blocks; audit fixes plan item 1, the spec's own Edges). C4-1 at HEAD prints the brief on every `start --route none`, and "none fits -> no `--follows`, no stage list, the request alone"; the free-path spec F2 (a) keeps that start as a free request's optional record. b1 NEW ``the `agent_led` assignment row and the pointer (...)`` has no condition, so such a start prints "play each stage of the route below in order" with no route below -- the assignment Edges withholds ("a request with no route -> no assignment from this spec, only the pointer"). Fix b1 NEW: ``the pointer (C3-2 POINTER: the same bytes every context prints), after the `agent_led` assignment row when `--follows` names a route (with none, no assignment: the request alone; W-523PKP)``; E part3b present `after the \`agent_led\` assignment row when \`--follows\` names a route`. Sibling in the same round: p3-5 "and the agent-led path (C4-1)" -> "and the agent-led path with `--follows` (C4-1)" (part3 file; E present unchanged). Seam: the free-path readers line "the agent-led brief (`agent_led` row): unchanged" stays true with this fix (the row is unchanged, only where it is printed). Surface: the brief's two branches; neighbours walked: b4's plain line "follow these stages" also prints on a no-`--follows` start, which the free-path spec's Similar line already names as left (its own owns, not this spec's); K16 (byte-equal pointer in the brief) unaffected.

3. Vacuous gone key (fix before merge). Part3 file E gone `in reds\` and in that row`: `grep -cF` 0 at HEAD and 0 built, so p3-10's fourth piece is unchecked (the OLD is ``\`manual-pass\` in \`reds\` and in that row, where``). Fix: gone `` `reds` and in that row `` (HEAD 1, built 0). Every other gone key of both files hits at HEAD (1 each; `"stages"` 15, `A26's \`explore\` row` 3) and every present key is absent at HEAD (no pre-satisfied key).

4. Row size stale (not blocking). Built d2 rows measure 323-611 B; `agent_led` 611 B (r2 rewrite). Section 1 "a row (0.3-0.6 KB)" -> "0.3-0.7 KB"; Gap map "rows 323-557 B (the reviewer's simulated build)" -> "323-611 B (r3 review build)".

5. Part3 file header claims acceptance (not blocking). "Parent: ... (its r2, accepted form; ...)": the parent is r3, "for Lead acceptance". NEW ``(its r3; goal, invariants, readers, forks and rulings stand there)``.

## Seam and class notes

- Split seam holds: the free-path spec's OLDs p1, p3, p4 (quoting p3-6, p3-7, p3-8 NEW) and c1 (quoting c1 NEW) each count 1 on the built tree, 0 at HEAD. Finding 2 changes b1 only; no free-path OLD quotes b1's NEW.
- R1 order: N2b lands right after N1 and N2 in the same PR, so the page specs' set-cell insertions (R5) meet the line p3-10 left.
- Lead edges: agent_led row says "if the harness can launch an independent critic, run it in a fresh context; otherwise make a separate pass ... say plainly that no independent check ran" (item 1, fit); "this environment cannot launch each stage as its own agent" keeps the path the flow's fallback (W-523PKP, fit); no `json` count key (R5, fit).
- Explore set: no reader left in the built part files (Spot-checks).

## Spot-checks

- OLD uniqueness: apply.py --check-only, 39 pieces, each count=1, ctrl (+`QQZ`)=0; spans resolved inside one line.
- Witness negative control: HEAD tree over the parent E -> 173 failing lines. Positive control: built tree with finding 1's key corrected on a copy -> `PASS`.
- craft-pages.yaml round-trips byte-equal through `json.dumps(indent=2)`; built: 15 pages, 20 actions, 15 read_when lists from E; d2 15 rows.
- Split verbatim: r2 (02ac1da2) p3 lines == part3 file p3 lines (11/11); E equal; parent diff r2->r3 only the r3 note, N2/N2b/N3 lines, the pointer line in B.

## Trail

- Read: both files whole; r1 review; rulings R1-R7 text; audit plan items 1-2; witness.py; C4-1 brief, C4-2 Delivers (part3b, in part); free-path spec at HEAD (grep: agent_led, follows, p1/p3/p4/c1/b1).
- Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10167PKP-1/ -- `tree` from `git archive HEAD` (no git state in the main checkout), apply.py applies 39 pairs, d1 from E, d2 from its lines, d3 row.
- `python3 -I apply.py tree --check-only` -> 39 lines `OLD count=1 ctrl=0`, `OLD not once: 0`.
- `python3 -I apply.py tree` -> `craft-pages round-trip byte-equal: True`, `pages 15 actions 20 rw mapped 15`, `assignment rows 15 bytes min/max 323 611`, `mechanisms ok`.
- witness parent -> `factory/data/assignments.yaml: missing '"agent_led",\n      "stage": null,\n      "text": "You are one agent carrying this story'`; witness part3 file -> `PASS`.
- vacuous scan -> `VACUOUS gone 20261125-forge2-light-factory-spec-part3.md 'in reds\` and in that row'`; no `PRESENT AT HEAD already` line.
- free-path quotes -> `p1 built: 1 HEAD: 0`, `p3 built: 1 HEAD: 0`, `p4 built: 1 HEAD: 0`, `c1 built: 1 HEAD: 0`.
- Not done: C4-8 delivery exit rows read by grep only (`estimate, not verified` that they are a launch row's own exit set).
