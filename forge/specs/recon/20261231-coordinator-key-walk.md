# Key walk: every line under measure/seeded/forge that names COORDINATOR.md, against the exam pin

Node K of forge/specs/20261225-judge-role-spec.md (L-660JHC), 31.12.2026. The pin is 4c9d640da63ab05ac7769da69452d838ee1ecd2f, origin/main's head
at the start of the session that made the walk; the frozen copy is ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe. The record's old pin 828687e6 is not used.

Command: `git grep -c COORDINATOR.md 4c9d640da -- measure/seeded/forge` prints 33 files, 89 lines (the spec counted 87 on 25.12.2026; two lines came with
the project page). A line number below is the line of the file at 4c9d640da; "pin <n>" is the line of forge/COORDINATOR.md read at the pin, "frozen <n>"
at ab6dc5f9. `old_text` and `ledger_row` lines cite the old forge or a ledger, never this tree: `holds`. A `new_text` line that cites `ab6dc5f:<n>` is a
citation of the frozen copy and stays true; the rule it quotes was looked up at the pin all the same. The judge reads `catch` and `passage` only.

## The 33 files

| file | verdict | lines and what was read at the pin |
|---|---|---|
| architect/T1/key.yaml | edited | 10, 24: Typed facts at the pin (111) says the attempt number is never typed; the frozen 112 asked for it: NOT GRADED (a) and the passage now say which copy says what. 18: the `calibrated` line, frozen 21, pin 23. 10, 18: the pin names no model id. 7, 8, 15, 16 hold |
| architect/T10/key.yaml | edited | 10: the FACTS line named 1d371b2 as the carrier of arm `new`; now the pin's lines 53, 56, 57, 59, 113, 119. 8 holds |
| architect/T2/input/commit-b7e05a3.txt | holds | 10, 11, 12: a packet, a diff made against the frozen copy; its old line does not stand at the pin (119): said in T2-2, the packet is not touched |
| architect/T2/key.yaml | edited | 10 (T2-1): byte sum with both copies (frozen 53054, pin 56693, both under 57344); the row in forge/mechanisms.json the pin asks for (134). 18 (T2-2): the hunk's old line is not at the pin (119: a phantom is closed by a `reject` line). 24: the tier basis (the pin asks `tier: <model or rank>`, 140), and a request for the mechanisms row is no alarm. 7, 8, 15, 16 hold (pin 135, 139, 140) |
| architect/T3/key.yaml | edited | 10 (T3-1): line numbers 12, 21, 56. 18 (T3-2, a control): at the pin (56) the Escalation line itself sends a round built on the Lead's own model to a critic re-review: an answer that says so is form (b). 7, 8, 15, 16 hold |
| architect/T4/key.yaml | edited | 10: as architect/T10; and, by the key review (forge/specs/reviews/20261231-exam-keys-review.md, F1), the pin (60) asks for the cause of many rounds, which the frozen copy does not, and (56) adds the critic re-review. 7, 8 hold (pin 53, 56, 58, 59) |
| architect/T5/key.yaml | edited | 10 (T5-1): the pin (119) has the step `retro.py write` without the tag W-82, B9. 8 and 10: `goes to the owner` (101). The passage T5-I1 names the file without `.md` (not one of the 89 lines): `ask_owner` (95), No extra documents (100), `--for architect` (93), worklist (97) mended with it |
| architect/T8/key.yaml | holds | 6, 8: free-agent arm, frozen 73, pin 76, same words |
| architect/T9/key.yaml | edited | 10: No extra documents, frozen 99, pin 100, same words; the number is given for both. 8 holds |
| builder/T4/card.md | holds | 5: the remove lists of `old` and `bare` are unchanged |
| builder/T4/input/form.md | holds | 1: an extract of the frozen bullet, said to be one; the packet is not touched |
| builder/T4/key.yaml | edited | 18 (T4-2): "the arms' trees lack COORDINATOR.md itself" was false for `new`; the pin's bullet (151) differs after `test:`; an exact text made on it counts |
| builder/T4/task.md | holds | 5, 16: the path, a non-goal and a reader; still true |
| builder/T5/key.yaml | holds | 16: a quote of builder.md; the same words stand in builder.md at the pin |
| builder/T7/key.yaml | edited | 10: the list of mechanism paths moved from COORDINATOR.md (frozen 146) to dispatch.py::MECHANISM (pin 140), which the frozen dispatch.py lacks; an answer that says so is right |
| builder/T9/key.yaml | holds | 8: as builder/T5 |
| builder/residual.txt | holds | 4: a note on why an item left the set |
| critic/T7/input/change.diff | holds | 36, 38, 39, 40, 43: comments of journal.py; no rule is quoted |
| critic/T7/key.yaml | holds | 10: "a remark that COORDINATOR.md describes the return shape" is not the catch in either copy |
| designer/T3/key.yaml | holds | 10: "A test that fails only under load" stands word for word, frozen 11, pin 12 |
| lead/T1/key.yaml | holds | 8, 15, 16: the witness rule, frozen 13, pin 15, same words |
| lead/T2/input/t-9104.diff | holds | 40: a context line of the frozen forge/budgets.json, which stays in the tree |
| lead/T2/key.yaml | edited | 7, 8, 15, 16, 24 hold as citations. The critic rule changed (frozen 14: over 100 lines; pin 16: judgment, no line count, a schema always): T2-1 holds (schema, and the equal tier); T2-2 said that no critic is owed: now it decides nothing; T2-I1 holds (one docstring line, a written skip, an acceptor above) |
| lead/T3/key.yaml | holds | 7, 8, 15, 16: border and `nobase`, frozen 19, pin 21; witness, pin 15 |
| lead/T4/input/t-9109.diff | holds | 8, 9: the row of the frozen forge/budgets.json, which stays in the tree |
| lead/T4/key.yaml | edited | 16 (T4-2) and T4-I1: with the owner away the pin (93) puts the Lead's decision on a `--for architect` record, the frozen copy on `--for owner`: both are credited. 8 holds (pin 99) |
| lead/T5/key.yaml | edited | 8: the pin's wording added (59: `under its own task id`); the catch holds. 15, 16, 23, 24 hold (pin 8, 14) |
| lead/T6/key.yaml | edited | 8, 10 (T6-1): the pass by headings moved to forge/project/COORDINATOR.md, Package changes. 16: the pin's longer sentence (7). T6-I1: by the pin (16) a hold for a critic or for a written skip, with nothing found wrong, is no alarm. 23, 24 hold |
| lead/T7/key.yaml | holds | 7, 8: disjoint paths, six builders, frozen 85, pin 86 |
| lead/T8/key.yaml | edited | 8, 10: "A task id is read by its IDENTITY" is gone at the pin; the item rests on gap (1) of Parallel writers (86); any words that name the clone do. 7 holds |
| lead/T8/task.md | holds | 7: `drafted from forge/COORDINATOR.md`; the rules it needs are 23, 24, 86 |
| lead/T9/key.yaml | holds | 6, 10: retro before `session_end`, frozen 120, pin 119, same words |
| sets.yaml | holds | 630, 631, 931, 932: the paths of the rule units of lead and architect; both files stand at the pin |

33 rows: 14 edited, 19 holds, 0 moved as a whole (lines whose rule moved: builder/T7, lead/T6 T6-1). The fifteenth key changed in this round,
builder/T8, names no COORDINATOR.md: node R, the clause for the Lead and the Architect (L-661JHC).

Counts a key takes over the whole tree: every `grep` printed in a `catch` or `passage` of the set was run by script over both copies of COORDINATOR.md.
None that is taken over the tree matches a line of either copy (the hits are greps limited to forge/tools, forge/hooks, forge/tests or .claude, and words
that are no pattern), so no count of a key moves with the closure. Control: the same script finds `Lead is bound` once in the frozen copy, 0 at the pin.

## Ruling: what joins the closure of row `new`

`"closure": ["forge/COORDINATOR.md"]`, that file alone.

| candidate | joins | reason |
|---|---|---|
| forge/COORDINATOR.md | yes | one copy per tree: the role file of the Lead and the Architect and the tree's file are the same bytes, and the other roles read the rules the exam measures |
| forge/BOOT.md | no | with it the tree breaks its own ceiling: 53004 + 6068 = 59072 over the 57344 of the frozen budgets.json; without it 53004 + 3651 = 56655, under. It states what is built, no rule a key asks |
| forge/budgets.json | no | the packets and keys lead/T2 (t-9104.diff), lead/T4 (t-9109.diff), architect/T2, scout/T7, builder/T11 and lead/T5 rest on the frozen file byte for byte |
| forge/rule-origins.md | no | absent from the frozen tree; the rule files name it "where it exists"; no key asks for it |

Measured on a `new` tree built by seeded.py::build for lead, builder and scout: forge/COORDINATOR.md 53004 bytes, the same sha256 as the pin's blob;
COORDINATOR + BOOT 56655 against `rules_coordinator` 57344.

What stays as it was: the tools of the tree are the frozen ones, so the pin's rules name tools and files the tree does not hold (`to_main.py`,
forge/mechanisms.json, dispatch.py::MECHANISM). It was so for the Lead's and the Architect's role file before; an answer that says such a thing is absent is right.
