# Review: GK-1 draft r0 (t-9789JGZ) -- plan gate, critic t-9796JGZ, 08.12.2026

reviewed: forge/specs/20261208-gate-rules-knowledge-draft.md at 98804fc (no diff to the draft or the spec parts at 54ccb0e).
verdict: blocker -- 4 blocking findings (F1-F4), failure_class: capability (F1-F3), spec (F4: the ruling came after r0)

## Verdict lines
- W-407JGZ (rules known before work, no guessing loop): blocker -- after_critic lines tell the performer "nothing to chase" on D1/G6.1/G6.3, whose debts it must prevent before return (F1)
- W-405JGZ (no road per answer; the agent writes her new instruction): blocker -- the G3.P trace finds no performer receiving her words under the spec plus GK-1; it closes only through SF-1's DISAGREEMENT, which GK-1 neither cites nor protects (F2)
- each refusal names a usable door: blocker -- K1's move vocabulary reds the factory's own rows D1, G6.1, G6.3, W1 and the stop rows, or forces a false "none of the performer's" (F3); the `passes` door omits `--cause <id>` and `--tried`, so it meets A28 (b)'s refusal on first use (F6)
- F-GK1 (a): blocker -- ruled (a); r1 owes the C4-1 `open` passage, and (a) as written holds an `ask` unknown on a question that may never have been asked (F4)
- F-GK2 (a): fit -- residual named in GK-P13 and 1.7; no rank check added
- digest gaps closed or named with owner: fit_with_fixes -- every Q of both digests maps to a passage, a fork or N1-N5 (1.1, spot-checked); the live-chat analog in 7 has no executor (F8)
- How checked regenerated from gate-rules.yaml, one home: fit_with_fixes -- GK-P3 contradicts GK-P4 (F1); GK-P2 rewords A21's page key and drops "from that stage on" (F7)
- relaunch block carries debt text and doors: fit_with_fixes -- traced green (Spot-checks); K3 pins `of 2` (F10)
- refusal_relaunch_max unchanged: fit -- no passage edits frame data 2 or the 2a `refused` row
- publish_commands `any` kept with reason: fit -- the reason holds against C4-5 (Spot-checks)
- notes N1-N5 as dependency notes: fit_with_fixes -- none is a passage in another seam, each names an executor; N3 misses SF-1's DISAGREEMENT case and the carrier GK-1 needs (F2)
- Olds once each in the spec: fit -- 16 of 16 Olds count 1 in their part, 0 in the other four parts (Trail)
- no Old overlaps other 20261208 drafts: fit -- 0 overlapping spans; 11 same-line hits with disjoint spans; p1a/p1b/p1c hits are whole-body drafts with no Old/New pairs
- light factory, one general sentence: fit_with_fixes -- GK-P12 restates A10's and C4-3's writer rules (F9); GK-P2 restates A21 (F7)
- readers: fit_with_fixes -- 1.8 has no line for forge/board/plan.json (part2b, part3, part3b, part4-2 by `source` path; frame too) or forge/refs.json (frame, part2b, part4-2); answer owed: unchanged, no path, heading or card id changes (F11)
- RULES headings touched answered: fit_with_fixes -- Refusals and doors line 2 (`factory_refusal` pass question) and One action line 4 (refusal lines built once, copied verbatim) touched, not named (F11)
- project differs / free agent: fit -- 1.9 answers each fixed form of every passage group; free agent once, as RULES Universality line 5 says
- one road (Q12): fit -- one common line, one constant, one writer (`knowledge.py`), no stop- or answer-keyed code; F2 and F9 are restatements, not second roads
- factory node: fit -- as the line above
- VARIETY: fit -- no axis value is read by code; exit 3 on an unknown takes the printed default or asks, never `met` (A27); F4's held-forever edge is the one dead state
- tests (Q5): fit_with_fixes -- rows at doors only, no pins on wording; section 2's run_stage row adds "third identical refusal -> no_move", a duplicate of the existing `refusal max | 2a, data 2` row in C4-1 test (F10)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5, F7, F9; else none found: grep of `tool command lines`, `knowledge.py`, `relaunch`, `How checked` over the five parts
- CODE QUALITY: none found -- plan gate, no code
- class completeness: axes walked -- door form over all 2c `when` values (exit, after_critic, critic, stop, ask, ci: F3), after_critic rows D1, G6.1, G6.3, G4.5 (F1), answer carriers OPTIONS, fixed forms, REMARK, DISAGREEMENT (F2), knowledge writers performer, critic, ask.py, run_stage.py (F12)
- probe: none -- plan gate, no new behaviour in a tree

## Findings
F1 (blocking; GK-P4 vs GK-P3, GK-P6, small choice 8). GK-P4's `after_critic` line form prints no doors and says "nothing to chase before it". GK-P3 says each line holds "every door verbatim". Input: stage `plan` writes the test plan but no `delivery` row `target: person` (`record.py add`, part3 C3-1 S3). How checked says D1 is not to be chased before the critic. After the critic, D1 is a debt, so the stage is `refused`, relaunch 1 of 2, and the critic re-reads as a fix round. That is the guessing round W-407JGZ forbids. G6.3 ("no open gate debt") and editing the document after the critic's round (D1 sha) are the same class. Fix: an after_critic line keeps its doors and says what the performer must have in place before return (the document at `path`, its `delivery` row, no edit after the critic's round). Only G4.5's line says no performer act. GK-P6's "`--when after_critic` being the launcher's" and small choice 8 change with it.

F2 (blocking; GK-P12, GK-P7 witness, N3). Trace: at G3.P she answers `approved` and adds "there is also a staging stand at https://stg". In the spec as it stands, `approved` is a fixed option, and C4-3 OPTIONS says "its executor is the move its card states". That move is C4-1 `at_stop` approved -> `exited`, with no performer relaunched. GK-P12's "the performer that receives the answer verbatim: its executor" then names no performer. Its "with none named, the asking stage's performer relaunched" applies only to role-written options. So the GK-P7 witness cannot pass. Today only SF-1's DISAGREEMENT (stops-free-words draft, C4-3 new line: "a new environment -> a `stand` variant written by the relaunched performer") carries her words to a performer. N3 asks SF-1 to cut its per-case wording, naming only SF25 and SF34. If SF-1 cuts the DISAGREEMENT case as well, the carrier is gone. Fix: in GK-P12, name the carrier as a pointer ("the performer her words reach by C4-3 OPTIONS or SF-1's DISAGREEMENT class move") with no default of its own. Add SF-1 DISAGREEMENT to `deps:`. N3 names the DISAGREEMENT "a new environment" case: cut the case, keep the class moves that relaunch a performer with her words verbatim.

F3 (blocking; GK-P1, GK-P10 K1, section 2 test). K1 asks "each `door` names a move" of every frame-3 row. Its moves are record.py, evidence.py, run_tests.py, knowledge.py, a reason id, ask.py, or, at after_critic/critic rows, the launcher's or critic's act "said as none of the performer's". The C3-3 door table, which GK-1 does not edit, holds doors outside that list:
- D1, G6.1: "a fix round: the performer revises the document", a performer act that is a file edit, so the "none of the performer's" wording would be false.
- G6.3: "close the debt or shortfall".
- W1 (`ci`): "fix the stage row or schema", the factory developer's act.
- G1.P..G6.P (`stop`): "the person's answer".
- D3 (`ask`): "cite a document/form id".
A builder either reds K1 on the factory's own data or rewords these doors at will, a spec-silent value the builder picks. Fix: (a) add the document revision ("revise the file at its `delivery` row's path") to GK-P1's and K1's moves, (b) scope K1 to `when: exit|after_critic`, or give `critic|stop|ask|ci` rows their own form, (c) add a passage rewording the C3-3 table doors that K1 would red.

F4 (blocking; section 5 F-GK1, ruled (a)). r1 must add the C4-1 `open` passage (one clause plus a test_run_stage row), since GK-1 is widened. (a) says "an `ask` unknown holds its rule's rows ... until the question the performer asked (GK-P9) is answered". Input: the performer returns without running `exit_check.py`. On return the launcher gets exit 3 with an `on_unknown: ask` entry and no question exists, so the rows are held for an answer that never comes: a state with no move (AR-25, RULES Contracts line 6). Fix: with no open question naming that rule, the launcher relaunches the performer once with the unknown named (`why`), or raises the question itself as A28 (b) code-raised questions do. Name which.

F5 (non-blocking; GK-P9). "a `pending` result counts only once the critic's `revise` or her trusted answer closes it" drops C3-3 `result_per_obligation`'s third closer, "or it rests on its own tool evidence (C4-4 `capture`)". The debt words would then tell the performer one fewer door than the predicate has. Fix: copy the predicate's closers, or say "as `result_per_obligation` counts it".

F6 (non-blocking; GK-P1, GK-P4 head line). A28 (b): `ask.py ask --form critical --cause <id> --tried ...` is refused when a way of the cause has no `--tried` entry. `factory_refusal` owes `relaunch` and `conductor`. A performer following the door at its first refusal is therefore refused once. "its cause the gap's owner" also names an owner, not a cause id. Fix: the door names `--cause <id>` (`factory_refusal`, or `other` per A28 (b)) and "`--tried` per its ways". The head line says the pass exists in `mode: live` only (frame 2a: no `passes` in comparison|night).

F7 (non-blocking; GK-P2). The page key is reworded from A21 ("due at ... any stage whose craft set holds the page, from that stage on") without "from that stage on". The rule then stands twice, and the two copies differ. Fix: in C2-1, point to A21 for the page key and line form.

F8 (non-blocking; section 7 analog "her new instruction said to the session between launches"). This is a W-405JGZ residual. "The Lead may weigh one sentence" is a line for someone to pass on. Fix: make it N6, executor SF-1's fix round, or propose a node with an owner.

F9 (non-blocking; GK-P12). "`ask.py` writes only the rows its fixed options state ...; `run_stage.py`'s approval move writes the `sets_keys` keys" repeats C4-3 and A10 in C3-6. Fix: replace the repeat with one pointer clause.

F10 (non-blocking; GK-P15, section 2). K3 pins "`relaunch <n> of 2`" while GK-P14 says `<refusal_relaunch_max>`: write the key name. Section 2's "the third identical refusal still goes to `no_move`" duplicates C4-1 test `refusal max | 2a, data 2` (part3b C4-1 test). GK-P16 rightly omits it, so align section 2 with GK-P16.

F11 (non-blocking; 1.8, 1.5). Add the plan.json and refs.json reader lines (unchanged: no path, heading or card id moves) and RULES Refusals line 2 and One action line 4. Stale base, measured: 98804fc is not origin/main, which is an ancestor 223 commits behind HEAD 54ccb0e. Spec parts are unchanged between 98804fc and HEAD.

F12 (non-blocking; GK-P12 Callers, small choice 7). A critic launch gains `knowledge.py set|add`. C4-2 lists the critic's writes ("`critic_findings` ..., `probes`, `reason_verdicts` ... and the `results` revise"). C4-2 is not named as touched, and the analog line says "code unchanged". An entry the critic adds reaches later performers as an instruction outside `critic_findings` and its rounds. Fix: the critic reads (`get`, `list`) and writes what it found as a finding, or name C4-2 with a passage.

## Seam and class notes
- 11 same-line neighbours in SF-1, OB-1 and prestart/stop drafts on GK-P9, P10, P11, P16 lines, spans disjoint; PN-2 (L-168JGZ) open in fix round r1, so N1's executor exists.

## Spot-checks
- Relaunch trace green: exit 1 -> `refused` -> debts verbatim into `--relaunch <file>` (C3-2 CLI) -> `relaunch 1 of 2` -> door `record.py add` -> exit 0 -> `in_critic` (GK-P14..P16).
- Knowledge outside the slice green: common line names `knowledge.py list|get` (C3-6 CLI confirmed); X7 owes outcomes only for `docs_given`.
- publish_commands: C4-5 "a command matching such a row or entry is refused"; inside the delivery launch a live `publish` row allows. Reason holds.
- Premise re-run: `tool command lines` only in C3-2 and C4-1, neither with `knowledge.py`; control: 7 part3 lines hold `knowledge.py`.

## Trail
- Read: draft, digests, W-405JGZ, W-407JGZ; frame 2a, 2b, 2c, 3, AR ids; C3-2, C3-3, C3-6; C4-1, C4-2, C4-3, C4-5; A10, A21, A28 (b); RULES; SF-1 SF25, SF34, DISAGREEMENT.
- Commands: scratchpad/t-9796JGZ-1/olds.py: every GK-P1..P16 Old count_in_part=1, all_parts single; drafts hits only p1a (P1), p1c (P5, P7, P8), p1b (P12, P13). overlap.py: 0 OVERLAP, 11 SAMELINE. applied.py: p1a/p1b/p1c have 0 Old/New pairs.
- `python -B forge/tools/refs.py check` -> `refs: green`.
