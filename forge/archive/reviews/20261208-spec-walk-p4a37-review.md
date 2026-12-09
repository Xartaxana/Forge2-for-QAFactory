# Review t-9625: spec walk phase 4 (A31-A35) and A37 r2 (critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p4-draft.md` (r0, t-9617) and `forge/specs/20261203-requirements-completeness-draft.md` (r2, t-9618), both committed at 0a0e410. Old quotes were checked against the base worktree `/home/user/wt/merge-20261208` at cd2b6e0. Brief `forge/specs/20261208-spec-walk-p2-4-brief.md`. The earlier verdict on A37 is t-9270.

## Verdict lines

- A37 r2: blocker -- 1 blocking finding (A1); failure_class: capability. A2-A7 are fix before apply; A8 does not block.
- p4 r0: fit_with_fixes -- B1, B2 and B4 are fix before apply; B3 does not block.
- t-9270 findings: 11 checked. 10 fixed. F2 is partly fixed (its residue is A1). F9's node was rightly dropped, because frame 2g and X7 now carry it, but R15's move is left with no executor (A5).
- seam Q8 (A37 text A on A31, p4's card): fit_with_fixes -- the two texts agree, and their anchors are disjoint from p4's P10-P12. But p4 r0 does not take text A (S1), and text A's intro contradicts A37 L2 (A2).
- seams T1-T7: T1 conflicts (B2). T3 agrees in both drafts, except that A37's C3-5 cell holds an item of another row (A3). T5 conflicts (B1). T2, T6 and T7 agree. T4 is n/a.
- Old quotes: fit -- 52 of 52 for p4 and 22 of 22 for A37 occur exactly once at cd2b6e0 (control: the same command counts «Код сверяет» as 2).
- light-factory questions (plan 1е): A37 fit_with_fixes -- every form is a default and the project's route and instructions come first. The added code is minimal: one `enum_from` reading, one path literal, two facts lists. The third question is answered. The free-agent answer is short of an argument (A6). p4: fit -- each of its 5 cards answers `project differs:` and `free agent:`, and section 4 asks the third question per tool.
- gate rows: fit -- neither draft adds a row. I measured 40 frame rows plus 5 distinct part-4 ids = 45 = the `gate_rules` ceiling in `forge/budgets.json`.
- one road: fit_with_fixes -- every source kind is one `sources` row in one vocabulary. Needs per value now have a third rows-file (`source-outcomes.yaml`) and a C3-8 reader that "may" converge (A8). p4's severity leaves its enum without a second form.
- VARIETY: fit -- an unknown `source_outcome` is refused at `add` and the door is named. This is a record state, not project vocabulary, so it matches p4 P15 ("only an enum of states or modes ... is refused"). p4 accepts any severity or level word.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- B1 and B2 are second texts of a seam. A3 and A4 are text placed wider than the card means. Grepped: `obtained_by|re-runs or probes`, `left_incomplete`, `Factory defects`, `G1 door|tracker only|sentence accounting|basis is adequate`, `knowledge.py`.
- CODE QUALITY: none found -- spec text only.
- tests: fit -- A37's rows sit at doors (exit_check G1.1, record add, docs_build facts K7), one table per file. In p4, P38 and P42 replace the severity refusal row with acceptance, and the spec removes that behaviour.
- edges: sizes fit (p4 38341, A37 39293 bytes). No heading starts with a card id in p4. A37's `### A37` is the card's only home (A7). Line references: A37 has 0; p4 has 3 (B4). Every card answers the three questions.
- owner forks A37 Q1 and Q2: untouched. Q2's premise (X7 is the 45th row) reproduced.
- class completeness: walked every stage holding the new `sources` leave against its C3-2 craft column, and AR-10 (A1); every read-scope sentence in A37 and A31 (L2, L11, A31 L8; A2); every amendment text against the row or cell it lands in (A3, A4); every p4 restatement of a seam text owned by another designer (P32, P33, the checks line and section 6 for T5; P48 and Q2 for T1; Q3 for p2c PL9); needs-per-value readers (X6, X7, C3-8 G3.1).
- probe: none -- spec-draft gate, no code, no runner with `--root`.

## Findings

A1 (blocks; A37 L1, card `amends:` C3-2, Delivers). Text C3-2 adds a `sources` leave to `product`, `tests`, `reds` and `report`, and its exit column makes G1.1 run at every exit (N1). But `requirements`, which holds L1's "found later -> a row of that stage" and G1.1's How checked, is read only by `sources` and `plan` (C3-2 craft column; A37 Delivers says "unchanged"). Frame AR-10 says "every check is in the stage's page before work (F12) -> a debt the page never named". Scenario: at `product` the performer finds a linked design page that states a limit. No page it reads tells it to write a `sources` row, so the source goes unrecorded or is written without its needs. In the second case the `product` exit owes a G1.1 debt that its pages never named. Either way the `test_plan` Found late list is empty and I5 is lost for four of five later stages. Smallest fix: give the late-source sentence (L1's last clause, and L7's needs by pointer) a told-at-entry home on every stage that holds the leave. One way is an `amend:A37` sentence in the per-stage context text of C3-2. Another is `requirements` added to those craft cells. Otherwise, narrow the leaves and Delivers to `sources` and `plan`.

A2 (fix before apply; L2 against L11 / text A intro). L2 says to read "the original of every attachment and linked media ... significance decides ... never what is read". L11 says to "read whole each one judged relevant" for "every link, key, file". Linked media gets both rules, and so does any attachment read as a "file". A31 L8 separates these cases at the base: attachments of a kept source are read; key, link and file names get a first look. Fix: L11 reads "every link, key and file name the sources name ... (comments and attachments of a read source whole, L2)", and L2's "never what is read" is limited to the comments, attachments and linked media of a read source.

A3 (fix before apply; text C, C3-5). The New text puts "Found late in test_plan and test_report" into the understanding row's default-form cell. The test_plan and test_report rows, and the facts-list bullet, do not gain the item. Fix: keep that cell to the Sources wording. Carry Found late by the `amended by:` pointer, or add it to the two rows' cells.

A4 (fix before apply; text C, C3-1 check). The literal `none -- <why>` is accepted on every path field. L7 and the readers line ("`world.py` ... literal skipped") scope it to `saved_copy`. A `delivery` or evidence path holding the literal would now pass `check` with no reader told to skip it. Fix: "..., or for `saved_copy` the literal `none -- <why>` (A37)".

A5 (fix before apply; R15, t-9270 F9 residue). The clause "until C3-6 and the page form exist, in `task.md` ...; the move a new task" leaves the move with no executor. A37's deps already put C3-6 and C2-6 before the set. Fix: drop the clause and write R15's input in `input/knowledge.yaml`.

A6 (fix before apply; section 1, free agent). The answer gives the cost of a row per item and a copy per read source, but not what the factory adds over a careful free agent. factory/RULES.md asks whether the factory is worse. Fix: one clause naming the gain, for example: "a free agent trusts a lossy route; `partial` and the person's G1.P list catch it (S0 routes, TP2-2553)".

A7 (fix before apply; card heading). No file is named as A37's home after apply. If the card lands in a part file while the draft keeps its `### A37` heading, refs.py `card_headings` sees two homes. Fix: name the target part in the card's first line, and have the apply move the heading.

A8 (not blocking; Q7, C3-8). "`fields_present` ... may serve C3-8's G3.1" names no convergence. G3.1 reads `expectation-sources.yaml` needs on its own (C3-8 readers line). Fix: widen Q7 to "X7 and G3.1 read needs through `fields_present`", so the Lead routes one node.

B1 (fix before apply; T5, p4 P32, P33, the checks line, section 6). p4 says the critic "re-runs or probes at least one test". C4-4, which is the one text under T5, says (p2b): "A probe does not replace the re-run". C4-4 also covers `command_from: agent`, which p4 leaves out. Fix: P32 reads "a run on the agent's word (C4-4: `obtained_by` not `run_tests.py`, or `command_from: agent`) -> the critic re-runs at least one test (C4-4's one text, T5)". The other three places cite it the same way.

B2 (fix before apply; T1, p4 P48 and Q2 against p2c F2). p4 recommends the `report` performer as the writer of `left_incomplete` and says "p2c names the same writer in C4-9". p2c F2 (a) recommends `run_stage.py`, as A35's mover that finds no round left. So p4's claim does not reproduce. Counter-proposal: one Lead decision across both forks. Code that knows the rounds are spent writes the row, and the report performer words the gap under Not proven. Both drafts then cite one writer.

B3 (not blocking; p4 Q3). p2c PL9 b and c already drop "Factory defects" from the test_report cell and from the facts list. Fix: close Q3 by citing them.

B4 (fix before apply; p4 section 9). The trail has "(lines 41-302, by window)", "`factory/RULES.md` lines 1-84" and "(lines 82, 118, 154, 188, 214)". These break the "no line-number reference" edge. Fix: name sections or cards instead.

## Seam and class notes

- S1 (fix before apply; Q8). p4 r0 never mentions A37. Text A's four anchors are not touched by any p4 Old (grep of each anchor on the p4 draft: 0 hits), so both texts apply in either order. On meaning, they agree: p4 P10 reads standing instructions first, and A37 L9 makes each one a step. P11's "further source the project keeps" fits L1's "normative sources". p4 r1 takes text A (Q8 (a), agreed) with A2's intro wording, or the Lead routes it.
- T6: A37's paste edge is a `sources` row; p2a's О1 supplied rows are stage inputs. No overlap.
- p4 forks: Q1 (a) agreed (no data file that no code acts on). Q2: see B2. Q3: see B3. Q4 (a) agreed. Q5 (a) agreed; premise reproduced (RULES "has no cap" against "capped per file"; part 10 E2 "a page over its size limit"). A37 forks: Q3 (c), Q5 (a), Q6 (a) agreed. Q7 (a) agreed with A8's scope. Q8 (a) agreed.

## t-9270 findings

F1 fixed (L6 reads `read`/`partial` rows, E В3 matches). F2 partly fixed (leaves added, home in test_plan and test_report facts; A1). F3 fixed. F4 fixed (E 1а verbatim). F5 fixed: `reason` is a G1.1 presence need, and X6 closes it over "rows with `reason`", so there is no double check. F6 fixed (see A4 for scope). F7 fixed (runs line; `saved_copy` out). F8 fixed. F9: node dropped with reason; residue A5. F10 fixed (`said_in`). F11 fixed.

## Spot-checks

- A37 F3: `grep -c -E '^\| (X|G|D|W)[0-9][0-9.CP]* \|'` on the frame gives 40; the distinct part-4 `new row` ids give 5 (D4 appears twice). Holds.
- A37 F5/F8: frame 2g property (3) lists the four outcomes with `asked`; the C3-5 understanding cell reads "Sources (read, unavailable + tried, gave no requirements)". Holds.
- p4 has 36 ruling rows; t-9214 has 36 `A3[1-5]` rows. Holds.
- The p4 positive control on Old quotes holds. A drift check, cd2b6e0..HEAD on the target files, shows only 06e2c60 (frame F9 text). A37's two frame quotes still count 1 at HEAD.

## Trail

Read: both drafts, t-9270 and the brief whole; plan 1е; at base: part 10 A31, part 3 C3-1/C3-2/C3-3/C3-5/C3-6/C3-8 lines, frame 2g, X6, X7, G1.1, G3.1, AR-10; RULES cap lines; p2b T5, p2c kinds/F2/PL9, p2a О1 lines; t-9214 counts.
Commands (output trimmed):
- `python3 scratchpad/t-9625-1/p4old.py <p4> <base part10>` -> `checked 51`, no count other than 1; P51 by `grep -F -c` -> 1
- 22 x `grep -F -c '<A37 Old>' <base file>` -> 1 each; control «Код сверяет» -> 2
- `git log --oneline cd2b6e0..0a0e410 -- <target spec files>` -> `06e2c60 Phase-1 apply accepted ...`
- `grep -n -o -E '[a-z0-9_.]+\.(md|py|yaml|jsonl):[0-9]+|lines? [0-9]+'` on both drafts -> p4 lines 298, 299; A37 none
- `wc -c` -> 38341, 39293; `refs.py check` -> red, 6 findings, all in `forge/specs/20261208-spec-walk-p2e-draft.md` (line references), none in these drafts
