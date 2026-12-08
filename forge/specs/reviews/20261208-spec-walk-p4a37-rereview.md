# Re-review t-9643: fix round of verdict t-9625 (p4 r1 t-9634, A37 r3 t-9636) (critic, 08.12.2026)

Object: `git diff 0a0e410 d727e90 -- forge/specs/20261208-spec-walk-p4-draft.md forge/specs/20261203-requirements-completeness-draft.md`. Verdict under re-review: `forge/specs/reviews/20261208-spec-walk-p4a37-review.md` (t-9625). Rulings: `forge/specs/20261208-spec-walk-p2-4-seams.md` U1-U19, with U1 as corrected by W-383. Old quotes were checked at cd2b6e0 (worktree `/home/user/wt/merge-20261208`).

## Verdict lines

- A37 r3: fit_with_fixes -- 0 blocking. N1 and N2 should be fixed before apply; N4 does not block. As far as this re-review goes, W-382 can apply once the Lead takes N1 and N2. They are two text edits to text C's context line and one choice line, and the Lead can make them at apply.
- p4 r1: fit_with_fixes -- 0 blocking. N3 should be fixed before apply.
- t-9625 findings: all 13 are fixed (A1-A8, B1-B4, S1); none is fixed wrong. The two A1 residues are wording defects in the new line (N1, N2).
- U rulings that name these drafts: U1 (p4, with W-383), U3, U9, U12 and U19 are applied as written. U4 is applied with one clause short (N2).
- Old quotes: fit. The diff adds one new Old, C3-2 "the relaunch block (C4-1). Prints", which counts 1. All 23 A37 Olds count 1. The 5 p4 Olds on touched P-items count 1, and the trail says no p4 Old changed (the diff confirms). The control «Код сверяет» counts 2. No sibling draft edits the same bullet.
- edges: p4 is 39547 bytes and A37 is 39331 bytes. There are 0 `<file>:<n>` or "line(s) <n>" references in either draft (control: the t-9625 verdict gives 2). `refs.py check` is green. p4 has 0 card-id headings. A37 keeps `### A37` (see "Lead's questions").
- one road: fit. The context line is keyed on a data property (the row's leaves), with no stage name. p4 cites C4-4's one text and keeps no second rule.
- VARIETY: fit. The diff adds no refusal and no default on an unknown value.
- factory node (project differs / free agent): fit. A37's free-agent answer now names the gain (A6). p4 is unchanged.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N1 is a told text that contradicts L12 at one stage. p4's four C4-4 restatements match p2b C4-4's wording ("C4-4 two roads", "by the agent's word, no proof"). Grepped: `re-runs? or probes?|re-run or probe|names the same writer` on p4, which hits only the fix log; `by the agent's word, no proof` on p2b (3); `relaunch block`, `start_load_bytes` over `forge/specs/2026120*.md`.
- CODE QUALITY: none found -- spec text only.
- tests: fit. K9 sits at a door (`test_rows.py`, C3-2's one file) with its negative fixture row.
- class completeness: I walked every place U1's text lands in p4 (P32, P33, the section 1 checks, section 6, section 5) against p2b C4-4. I walked every C3-2 stage row whose leaves hold `sources` against the line's text (N1), and the line against U4's named clauses (N2). I walked every seams pointer in New text that lands in part 10 (P34, P48, P51: N3). I checked the new Old against sibling drafts for an overlapping anchor (none), and the line against A10 Delivers (2).
- probe: none -- plan re-review, spec text only, no runner with `--root`.

## Findings

| id | t-9625 finding | state | where |
|---|---|---|---|
| A1 | late source not told at entry | fixed (U4); wording N1, N2 | text C C3-2 `context.py`; card amends, Delivers, owns (`context.py`, `test_rows.py`), K9, test; section 1 Adds and AR-10; readers; choice 12 |
| A2 | L2 against L11 | fixed | L2 is scoped to "every source read"; L11 says "a first look ... read whole each one judged relevant (comments and attachments of a read source whole, A37 L2)" |
| A3 | Found late in the understanding cell | fixed | text C C3-5 cell holds Sources only; Found late goes by the `amended by:` pointer (L12) |
| A4 | literal on every path | fixed | text C C3-1 check reads "or for `saved_copy` the literal"; checks table; amends |
| A5 | R15 move with no executor | fixed | R15 is an entry in `input/knowledge.yaml` (C3-6, C2-6 deps) |
| A6 | free agent gives no gain | fixed | section 1: `partial`, L4's control and G1.P catch a lossy route |
| A7 | no home named | fixed | card line "home after apply: part10 section 2, after A35; the apply moves this heading" |
| A8 | Q7 convergence unnamed | fixed | Q7: X7 and G3.1 read through `fields_present`, one node the Lead routes; amends |
| B1 | T5 second text | fixed (U1 + W-383) | P32, P33, section 1 checks, section 6, section 5; "re-runs or probes" is gone |
| B2 | writer claim | fixed (U3) | P48, Q2, sections 0 and 5; "p2c names the same writer" is gone |
| B3 | Q3 open | fixed | Q3 is closed by p2c PL9 (b), (c); section 0 |
| B4 | trail line references | fixed (U9) | section 9 names sections, headings and cards |
| S1 | text A not taken | fixed (U12) | P53 takes text A by pointer, with no copy; section 5 |

N1 (fix before apply, not blocking; A37 text C C3-2 line, choice 12, Delivers, K9). The line prints "when the stage row's leaves hold `sources`". Choice 12 says this covers required leaves too, and the C3-2 table at cd2b6e0 gives the `sources` row `sources` as a required leave. So the line prints at the `sources` stage itself. There it tells the performer that its rows are "listed in Found late of the next document". L12 says the next document, `understanding`, lists them under Sources, and that Found late holds only "rows left by a later stage" in `test_plan` and `test_report`.

Scenario: at `sources` the performer writes `understanding` (any form, from the facts). The context line tells it that every row it writes goes to Found late, so it may make a Found late item out of the whole source list or doubt the facts. The data and G1.1 are unaffected.

Smallest fix: key the line on optional `sources` leaves. This is still a data property with no stage name; the `sources` row's leave is required and the later stages' leaves are optional. Choice 12 and K9 then say "optional". Alternatively, reword the last clause to fit both cases: "it is listed in the next document's facts (Found late after `understanding`)".

N2 (fix before apply, not blocking; text C line against U4). U4 names "A37 L1's last clause" as the sentence. That clause reads "found later -> a row of that stage, no second stop". The line drops "no second stop", and the card's edge keeps it ("no second stop [one stop ...]").

Scenario: at `product`, whose stop is "`critical` only", a late linked key answers 404. The performer reads only the line and the data file's needs (`asked` -> why, question). Nothing it reads at entry says the question waits for the existing stops, so it may raise the 404 as a `critical` question. That is a second stop for a late source.

Fix: end the line's first sentence with "; no second stop: a question goes to the next stop (A37 L1)".

N3 (fix before apply, not blocking; p4 P34, P48, P51 New text). Three pointers moved into text that lands in part 10:
- P34: "no `severities.yaml` (seams U12)"
- P51: "... A35; seams U12)"
- P48: "(PL15 as ruled by seams U3)"

These pointers name a file that part 10 never names. In P51 the fix made it worse: it replaced "fork Q1 of t-9617", which carried a task id. A reader of part 10 cannot resolve "seams U12". In P34 and P51, "ruling Д" already carries the reason.

Fix: drop the two "seams U12" parentheticals. P48 reads "(PL15; writer ruled in `forge/specs/20261208-spec-walk-p2-4-seams.md` U3)", or just "(PL15)".

N4 (not blocking; A37 section 7, the U4 vs A10 line). The line ends "whether (2) names it is p2e's (its A10 amend), the Lead's at apply". That passes a question on without a node. On my reading below there is no conflict, so the line can close as "no conflict".

## Lead's questions

U4's line against A10 Delivers (2): no conflict. (2) separates who may instruct (the stage page, the relaunch block, the person's answer rows, plus knowledge entries in p2e's #3 New) from outside text, which (1) fences as data. The A37 line is package text: its bytes sit in `context.py` (choice 12), and it is printed at entry. It is in the same class as the tool command lines and the "form taken" lines that `context.py` already prints (C3-2 bullet at cd2b6e0). (2) does not list those either, and nobody reads them as an outside instruction. No node is owed. If the Lead wants (2) literal-complete, that is one phrase in p2e's own #3 New, judged on p2e's side.

Edge "no card-id heading", knowingly not met: right call. Brief rule 5 bans the heading because it "gives the card a second home". `grep -E '^### A37 '` over `forge/specs/*.md` gives 1 hit, this draft, so the heading is the card's only home. Without it, every bare `A37` in the spec files would be an unresolved id, and `refs.py check` is green with it. The home line names the move, so the edge's purpose (one home) is met. The remaining risk is an apply that copies the card without deleting it here. The apply's own DoD (`refs.py check` green) would turn red and catch it.

## Spot-checks

- W-382 status: the `open` field reads "A37 is applied with the phase 2-4 drafts once its fix round (blocker A1, U4) passes the critic's re-review; executor: lead". The words «Вносить (Recommended)» match A37's quote.
- C3-2 K8 exists at base ("the context holds the fenced knowledge block ..."), so K9's "(C3-2 K8's run)" resolves.
- At base, the C3-2 `context.py` bullet reads "...; the relaunch block (C4-1). Prints `start_load_bytes: <n>`". The New fits as one more list item.
- A37's owns line keeps every r2 path (repo-relative now) and adds `context.py` and `test_rows.py`.
- p2e and p1b mention "relaunch block" only inside A10 (2), never at the C3-2 anchor. The overlap grep `.{100}Prints \`start_load_bytes.{60}` gives 0 on the drafts and 1 on base part3 (positive control).

## Trail

Read: verdict t-9625 whole; seams U1-U19 whole; W-382 and W-383 rows; both diffs; A37 r3 whole; old A37 amendment texts and card lines (0a0e410); base part3 C3-2 table and `context.py` bullet; base part4-2 A10 head; p2b C4-4 lines; p2e #3 lines; brief rule 5 and DoD line; `forge/tools/refs.py` `card_headings`, `judged_reds`.

Commands (output trimmed):
- 24 x `git show cd2b6e0:<file> | grep -c -F -- '<Old>'` (scratchpad/t-9643-1/olds.tsv) -> 23 x 1; control «Код сверяет» -> 2
- 5 x the same on p4's touched Olds (P32, P33 anchor, P34, P48, P51) -> 1 each
- `grep -n -o -E '[A-Za-z0-9_.-]+\.(md|py|yaml|jsonl|json):[0-9]+|\blines? [0-9]+'` on both drafts -> none; on t-9625 -> 2
- `grep -n -E '^### A37 ' forge/specs/*.md` -> the A37 draft only; `grep -c -E '^### A3[0-9] '` p4 -> 0
- `grep -n -i -E 're-runs? or probes?|re-run or probe|names the same writer'` p4 -> fix log only (2)
- `grep -c -F 'relaunch block'` drafts -> A37 4, p1b 1, p2e 2 (A10 (2) only)
- `wc -c` -> 39547 p4, 39331 A37; `python -B forge/tools/refs.py check` -> `refs: green`
