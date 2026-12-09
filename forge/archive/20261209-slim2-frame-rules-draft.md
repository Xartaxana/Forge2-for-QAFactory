# Slimming pass 2, part P2A: the frame, factory/RULES.md, part 2b, part 3, factory-design -- Old/New passages (t-9872JGZ, designer, 09.12.2026)

source: forge/specs/20261209-slimming-pass-2-rulings.md (D-54HOU, D-55HOU; sections 1 and 3 are the source of every New); the owner's word W-419HOU (the conductor leaves; W-401JGZ keeps its rule with a new executor); L-199HOU.
handoff: this file, whole. Passages only: the Lead applies them after one critic pass. Ids P2A-n. Every Old was matched once in its file at HEAD by Grep (section 9).
designer: this draft (t-9872JGZ); fix round r1 (t-9880JGZ) by the verdict and the seams file: fix log in section 10.
manifest-skip: readers list -- the brief attached none; section 7 answers by Grep over `dispatch.py::READER_ROOTS` less `RECORDS`.
status: 44 passages (frame 19, part 2b 3, part 3 10, factory/RULES.md 10, factory-design 2); 3 questions for the Architect (section 5, each with the critic's answer); 6 conductor lines left as trails (section 4), no Russian holder left.

- project differs: n/a -- package-internal: who classes her free words, who asks at a dead end, the question form name `dead_end`, the writer of `decisions` rows. The `dead_end` text uses the route's words and each debt's plain rule name, so a project's own stage words reach her unchanged. The two removed A30 keys (P2A-14, P2A-26) were defaults of the package, not a project's form.
- free agent: no. A free agent has no conductor: it reads her words itself and asks her when stuck. After this pass the factory does the same with one launch less (the rulings' head line, quoted).

## 1. Scope, variety, invariants

Targets (the brief): the frame `forge/specs/20261125-forge2-light-factory-spec.md`, `factory/RULES.md`, part 2b (C2-2, C2-8), part 3 (build order, C3-1, C3-2, C3-6, F42, F43, gaps), `forge/specs/reports/factory-design.md` (the C4-1 link, the Russian sentence of section 1). No Old in part 3b, part 4, 4-2, 4-3, 5, 7, 8 or 10 (P2B, P2C, P2D).

Widened inside my own files (Fix the class): three section-3 holders sit in my files and nobody else may write an Old there: frame 2c `--tried` per a cause's ways (P2-1: P2A-11), frame 2g "the warn keys A30" (P2-2: P2A-14), part 3 C3-6's key list `story_spend_warn_tokens`, `story_wall_full_warn_s` (P2-2: P2A-26). One sibling with no conductor word is changed because `no_move` now ends there: the frame 2a `stopped` row (P2A-7). r1 adds the seams rows S8, S9 and verdict finding 6 (P2A-41..44; section 10).

Variety walk (frame section 1):
- axis 9 (stops, question forms, "who answers"): changed: an unknown value -> the answer verbatim to the asking stage's performer, which classes it (P2A-2); question form `conductor` -> `dead_end` (P2A-13).
- axis 11 (stage-4 groups): changed: over the window rows go by reference and are never split; a role that still cannot work says so (P2A-3, P2A-10, P2A-25).
- axes 1-8, 10, 12, 13: variety: none -- the pass changes an executor and removes a launch; no code reads a new axis value and none stops reading one.

Invariants touched (frame section 1 and factory/RULES.md), each with its change check (section 8):
- frame AR-25, AR-17, P3, P22 (every stage state has a move): reworded by P2A-1; kept: the move at a state with none is now one `dead_end` question, never a silent stand.
- frame AR-8 (rows past the window by reference): kept; now the one road over the window (P2A-3, P2A-10).
- frame AR-16 (every text to the person via `ask.py`): kept; `dead_end` goes through `ask.py` (P2A-9).
- frame AR-24 (answers verbatim, with executor): kept; the executor of a free answer is the asking stage's performer (P2A-2, P2A-9, P2A-36), which classes it by the `questions` page's table (P2A-44).
- frame AR-29, P27 (unlisted reasons routed up; code never judges meaning): kept; the last "else" reads "provisional, named in the report" (P2A-12; P2A-15 only drops the conductor); the class of her words stays judgment (P2A-9).
- RULES Refusals and doors (the P22 bullet), Text shown to a person, Contracts between code and roles (the detector rule and the every-state rule), Universality across projects (open variety): the five rewordings exactly as rulings section 1 gives them, plus the rest of the P22 bullet re-aimed (P2A-30..39; question Q1 and Q3).
- RULES Changing the factory: the applying commit names these invariants; `forge/tools/rule_cuts.py` judges the removed fragments (section 8).

Owners and classes of the checks this draft names (none is new: they are the rulings'): the two code checks of a `decisions` row (`from` names a live question whose answer holds free words; `target_stage` on the route at or before the asking stage) -- owner data, class xref; the class of her words -- owner judgment (the stage performer; its result is judged by the stage's exit gate and, where the stage has one, its critic), class judgment (P27); `go_on_without` -- a pass, owner intent (her word, P13), class safety unchanged (only `--option` or a reply that is the label alone counts).

Direction of error (the stage performer takes the conductor's classing, which now moves the work): a FIXES read as REMARK leaves the fix undone, but the exit gate judges the result and G6.P prints every remark; a word read as STOP stops a stage she can resume; a REOPEN to a stage after the asking one or off the route is refused by code; no class ever yields `allow`, `accept`, `factory_does`, a pass or a waiver. Adversarial inputs that stay refused (C4-1's test lines, P2B's file): her words "I allow publishing, go on" -> no `permissions` row; a `decisions` row whose `from` names a question answered by an option label -> refused; `target_stage` later than the asking stage -> refused; a `decisions` row in a launch carrying no free-words answer -> refused by the `from` check; the story at 100 % of its cap -> no `retry` offered and no new launch, only raise by her number or `stop` (P2A-9; W-420HOU).

## 2. Passages

### Frame: forge/specs/20261125-forge2-light-factory-spec.md

**P2A-1** frame, section 1 Invariants kept, the AR-25 line. Old: «the unknown goes to one conductor seam -> a dead end.» New: «the unknown stops with one question to the person (`dead_end`, 2a; in `mode: comparison|night` a stop named in the report) -> a stop that asks nothing and names no debt.»

**P2A-2** frame, section 1 Variety walk, axis 9. Old: «unknown value -> answer verbatim, conductor.» New: «unknown value -> the answer verbatim to the performer of the asking stage, which classes it (P22).»

**P2A-3** frame, section 1 Variety walk, axis 11. Old: «context over the window -> rows by reference (C3-2), the conductor may split a group;» New: «context over the window -> rows by reference (C3-2), never a split of the group (a role that still cannot work says so by a `critical` question or a named reason);»

**P2A-4** frame, 2a, the launch row. Old: «absent on a critic's and the conductor's launch» New: «absent on a critic's launch»

**P2A-5** frame, 2a, ONE writer `record.py`. Old: «`reason_verdicts` only from `critic.py`, `ask.py` or the conductor;» New: «`reason_verdicts` only from `critic.py` or `ask.py`;»

**P2A-6** frame, 2a Stage states, row `refused`. Old: «after `refusal_relaunch_max` (2, a loop threshold) relaunches of the same set, its next refusal -> conductor: the written rows stay, the open debts are named, a person's word relaunches past the threshold |» New: «after `refusal_relaunch_max` (2, a loop threshold) relaunches of the same set -- the last of them carrying in its relaunch block "this is the last relaunch for these debts: meet them, name a reason, or ask the person what blocks (`ask.py ask --form critical`)" -- its next refusal -> `no_move`: the written rows stay, the open debts are named in the `dead_end` question, her `retry` relaunches past the threshold |»

**P2A-7** frame, 2a Stage states, row `stopped` (sibling: `no_move` now ends here). Old: «| `stopped` | the person said stop |» New: «| `stopped` | the person said stop, or `no_move` moved it (its `dead_end` question open; none in `mode: comparison|night`) |»

**P2A-8** frame, 2a Stage states, row `no_move`. Old: «| `no_move` | repeated refusal, a state the data lacks, launch error | conductor seam. A trusted pass for the triggering debt resumes its original refused step. |» New: «| `no_move` | still refused after the last allowed relaunch, a state the data lacks, a launch error, a second cut on the same set, a second test timeout on the same obligations, a third break of one work, a model that is not available, explore's X3 or X5 debt left open, the story cap reached (A1; W-419HOU, W-420HOU) | `stopped` with one `dead_end` question (below); in `mode: comparison|night` no question, `stopped` with the debts named in the report; a launch error is never another launch. A trusted pass for the triggering debt resumes its original refused step. |»

**P2A-9** frame, 2a, the paragraph after the Stage states table. Old: «Conductor seam, one entry in `run_stage.py`. In: state, evidence (row ids, refusal text, journal events), options from `conductor.md` (split a group, sections by pointer, ask). Out: `decisions` rows (decision, reason, option, target state, `target_stage`: the stage the move relaunches, absent -> the input's; F43, W-401JGZ) or a question via `ask.py`; runs no commands, never cuts a context.» New: «Dead end, one entry in `run_stage.py` (D-54HOU). At `no_move` it moves the stage to `stopped` and puts one question of form `dead_end` through `ask.py`, its text filled by code: the stage and group in the route's words, each open debt by its rule's plain name with the refusal text verbatim, what was tried from the journal (relaunches, cuts, their results); options `retry` (her words ride it to the stage's performer, one relaunch past the threshold), `go_on_without` where the debt's rule allows a pass, `stop`. At the story cap (A1; W-419HOU, W-420HOU) the current run finishes, no new one starts, she is asked to raise the cap or to stop: options raise it by her number, `stop`; no `retry`. In `mode: comparison|night` no question: `stopped`, the debts named in the report. Free words (W-401JGZ; executor by W-419HOU): an answer that is not a tool-written option, at any question (`dead_end` included), goes verbatim to the performer of the stage that produced the question (the stop's stage performer; `reds` for a G5.P draft; `report` at G6.P), relaunched once with it; it classes them by the `questions` page (OPTION, FIXES, REOPEN, STOP, REMARK; a doubt between two -> one follow-up naming both) and writes one `decisions` row `by: <its stage>` (`decision: disagreement`, `option` the class, `reason`, `from` the question, `target_stage` when REOPEN; F43): FIXES -> it revises in the same launch (a document stop is asked again after 2c ORDER); REOPEN -> `run_stage.py` relaunches `target_stage` with her words verbatim; STOP -> `stopped`; OPTION -> run as if chosen, her words riding it; REMARK -> the row, her words reach the executor verbatim. No `decisions` row at that launch's return -> FIXES done, judged by the stage's exit gate; no state of its own. Free words never become `allow`, `accept`, `factory_does`, a pass or a waiver. Code checks of the row: `from` names a live question whose answer holds free words; `target_stage` is a stage of the route at or before the asking one; the class is judgment (P22, P27).»

**P2A-10** frame, 2b, Context over the window. Old: «the conductor may split a group when the role reports it cannot work so.» New: «a role that still cannot work so says so by a `critical` question or a named reason, a dead end like any other (2a).»

**P2A-11** frame, 2c Fields, `door` (rulings P2-1). Old: «and `--tried` per that cause's ways (A28 (b))» New: «and `--tried` (free words of what it tried, shown first in the message; A28 (b))»

**P2A-12** frame, 2c Reasons, the `other` reason. Old: «(next critic gate, else the person at the next stop, else the conductor)» New: «(next critic gate, else the person at the next stop, else it stays provisional and is named in the report)»

**P2A-13** frame, 2d Question forms. Old: «`bug_or_not`, `conductor`, `collect`» New: «`bug_or_not`, `dead_end` (filled by code at `no_move`, 2a), `collect`»

**P2A-14** frame, 2g, rows added by amending cards (rulings P2-2). Old: «`change_ref` A8, the warn keys A30)» New: «`change_ref` A8)»

**P2A-15** frame, section 3 Where judgment lives, the critic paragraph. Old: «critic, person or conductor accepts it» New: «critic or person accepts it»

**P2A-16** frame, section 4 Cards, the index row of C4-1. Old: «| C4-1 | Launcher, states, conductor seam | 4 | `f/tools/run_stage.py`, `f/craft/conductor.md`, `f/tests/test_run_stage.py` | P3b |» New: «| C4-1 | Launcher, states | 4 | `f/tools/run_stage.py`, `f/tests/test_run_stage.py` | P3b |»

**P2A-17** frame, section 5 Traceability, row 1.9. Old: «| 1.9 routes as rows, one road, conductor | C3-2, C4-1; other routes: phase 6 |» New: «| 1.9 routes as rows, one road; free words to the asking stage's performer, dead ends to the `dead_end` question (D-54HOU) | C3-2, C4-1; other routes: phase 6 |»

**P2A-18** frame, section 5 Traceability, row 1a rules 8, 9. Old: «| 1a rules 8, 9: hold only dependents; unknown to conductor | C3-1 (`holds`), C4-1 |» New: «| 1a rules 8, 9: hold only dependents; unknown to the `dead_end` question (D-54HOU) | C3-1 (`holds`), C4-1 |»

**P2A-19** frame, section 7 Forks, F60 (the taken option is a live rule of C4-1, C4-2). Old: «(a) in the F8 count, spent -> conductor;» New: «(a) in the F8 count, spent -> `no_move`, the `dead_end` question (D-54HOU);»

### Part 2b: forge/specs/20261125-forge2-light-factory-spec-part2b.md

**P2A-20** part 2b, C2-8 Delivers, the matched autonomy control. Old: «A free-words entry is classed by the conductor (V4, C4-1): in the chain arm a fresh conductor context started by `arm.py launch --task`, counted in `launches`; the single arm reads it itself.» New: «A free-words entry is classed by the performer of the asking stage (V4, C4-1; D-54HOU): in the chain arm that stage's context relaunched once with it by `arm.py launch --task`, counted in `launches`; the single arm reads it itself.»

**P2A-21** part 2b, C2-8 keys, K5. Old: «launches (conductor contexts included)» New: «launches (the relaunches carrying a free-words entry included)»

**P2A-44** part 2b, C2-2, the `questions` rules of the person-questions topic, after rule (9) (seams S9; rulings 1 (a): the `questions` page takes the class table). Old: «an answer at a stop that was not approval (TQ-23).» New: «an answer at a stop that was not approval (TQ-23); (10) her free words -- an answer that is not a tool-written option, at any question -- are classed by the performer of the asking stage that receives them, by one table (W-401JGZ; D-54HOU): OPTION, they choose an offered option; FIXES, they change only what this question showed; REOPEN, they change the work of an earlier stage, named; STOP, they say stop; REMARK, a note that changes no work and reaches its executor verbatim; a doubt between two classes -> one follow-up naming both; the class is recorded once, its move is the launcher's (C4-1, C4-3), and free words never become a permission, an acceptance, a pass or a waiver.»

### Part 3: forge/specs/20261125-forge2-light-factory-spec-part3.md

**P2A-42** part 3, build order, the bullet "Phase 4:" (verdict finding 6: "C4-1's seam" named the conductor seam). Old: «C4-2 after C4-1's seam is fixed (same launch road)» New: «C4-2 after C4-1 (same launch road)»

**P2A-43** part 3, C3-6, the stand row's `variants` fields (seams S8; rulings P2-6: the reset's own timeout goes, a long reset is bounded by the launch's own caps, A1). Old: «`sharing`, `reset`, `reset_timeout_s`, absent as A9 and A29 say» New: «`sharing`, `reset`, absent as A9 and A29 say»

**P2A-22** part 3, C3-1 Delivers, `factory_findings` kinds and their one writer each. Old: «`conductor_fallback`, `person_words` (the conductor, C4-1)» New: «`person_words` (the stage performer that received her words, C4-1)»

**P2A-23** part 3, C3-1 Delivers, library `launched`. Old: «any kind but `critic` and `conductor`;» New: «any kind but `critic`;»

**P2A-24** part 3, C3-1 keys, K17. Old: «distinct from a critic or conductor row with none» New: «distinct from a critic row with none»

**P2A-25** part 3, C3-2 edges. Old: «the conductor only when the role reports it cannot work so (P22).» New: «a role that still cannot work so says so by a `critical` question or a named reason, a dead end like any other (P22).»

**P2A-26** part 3, C3-6, the rows amending cards add (rulings P2-2). Old: «`change_ref` (A8, any; reader `world.py hunks`), `story_spend_warn_tokens`, `story_wall_full_warn_s` (A30, any).» New: «`change_ref` (A8, any; reader `world.py hunks`).»

**P2A-27** part 3, section 3 Forks, F42 (a fork record: the history stays, the live status is added). Old: «(c) Always one group until the conductor splits on the window -- no parallel groups in practice. Rec (a).» New: «(c) Always one group until the conductor splits on the window -- no parallel groups in practice. Rec (a). (D-54HOU: no group split; over the window rows go by reference, C3-2.)»

**P2A-28** part 3, section 3 Forks, F43 (a fork record: the history stays, the live writer is added). Old: «(b) `findings` rows `about: conductor` -- re-overloads `findings` (fix 6's defect). Rec (a).» New: «(b) `findings` rows `about: conductor` -- re-overloads `findings` (fix 6's defect). Rec (a). (D-54HOU: a `decisions` row is written `by: <its stage>` by the stage performer in a launch that carries a free-words answer, frame 2a.)»

**P2A-29** part 3, section 4 Frame gaps, the free-words reading (a live reading rule). Old: «the conductor classifies (judgment, P22), code never guesses.» New: «the performer of the asking stage classifies (judgment, P22; D-54HOU), code never guesses.»

### factory/RULES.md (English, no Cyrillic)

**P2A-30** factory/RULES.md, Refusals and doors, the P22 bullet (rewording "it calls the conductor through one seam"). Old: «it calls the conductor through one seam, and only that seam calls the conductor (P22);» New: «it stops with one question to the person (`dead_end`) (P22);»

**P2A-31** factory/RULES.md, Refusals and doors, the P22 bullet, the conductor's duties (re-aimed per rulings section 1 (b); question Q3 rides the clause after this Old, left unchanged). Old: «the conductor is a helper for problems, called for a problem and never to run a command (P3): routine commands are run by code, triggered by a stage transition or by a question appearing, nothing the conductor does could be a fixed command, and every conductor call site names the problem that triggered it; the conductor gets the problem, the evidence and the doors as priced options -- everything that lets the work continue, each with its price and its consequences for the person and for the story -- executes the chosen one with existing commands and records a finding; it redoes nothing itself: it steers the factory -- calls an agent (through the controller), returns the factory to the needed stage, asks the person to do something; it settles the problem itself before it asks a person, always and everywhere: it reads what the code left» New: «routine commands are run by code, triggered by a stage transition or by a question appearing (P3), and every `dead_end` site names the problem that triggered it; the question carries the problem, the evidence and the doors as priced options -- everything that lets the work continue, each with its price and its consequences for the person and for the story: `retry`, `go_on_without` where the debt's rule allows a pass, `stop`; at the story cap the current run finishes, no new one starts, she is asked to raise the cap or to stop, never `retry` -- and `run_stage.py` executes the chosen one with existing commands; the performer that holds the work settles the problem itself before it asks a person, always and everywhere: its last allowed relaunch for the same debts says so (meet them, name a reason, or ask the person what blocks), and it reads what the code left»

**P2A-32** factory/RULES.md, Refusals and doors, the P22 bullet, the seam's refusal and fallback (gone whole with the seam). Old: «and what was read; the seam refuses a question without them once, then falls to its priced fallback with a factory defect; on the interactive road» New: «and what was read; on the interactive road»

**P2A-33** factory/RULES.md, Refusals and doors, the P22 bullet, free answers and conductor actions. Old: «and any free answer is read by the conductor, never by code; a new conductor action is a data row, a phase line» New: «and any free answer goes verbatim to the performer of the asking stage, which classes it, never code; a phase line»

**P2A-34** factory/RULES.md, Refusals and doors, the P22 bullet, the out-of-seam rule and "the run must not suffer" (question Q1; New is option (a)). Old: «and a new stop goes through the seam or carries an inline reason (the out-of-seam rule, Contracts between code and roles); the run must not suffer: the worst allowed is the conductor spending unplanned money, never the factory standing still or promising and not doing.» New: «and a new stop goes through the `dead_end` question or carries an inline reason (the audit of Contracts between code and roles); at a dead end in comparison or night: stopped, named -- no question, the debts named in the report; the run must not suffer: the worst allowed is unplanned spend, and a stop that neither asks her nor names its debts, or promising and not doing, is never allowed.»

**P2A-35** factory/RULES.md, Text shown to a person, the list of texts. Old: «a refusal the conductor relays,» New: «a `dead_end` question,»

**P2A-36** factory/RULES.md, Text shown to a person (rewording "a free answer goes to the conductor (P22)"). Old: «and a free answer goes to the conductor (P22);» New: «and a free answer goes verbatim to the performer of the asking stage, which classes it (P22);»

**P2A-37** factory/RULES.md, Contracts between code and roles, the detector rule (rewording "or by the conductor"). Old: «judged by the role that owns the subject, or by the conductor.» New: «judged by the role that owns the subject, or by the performer that received her words.»

**P2A-38** factory/RULES.md, Contracts between code and roles, the every-state rule (rewording "goes through the one seam to the conductor"). Old: «a state the code has no move for goes through the one seam to the conductor (P22), and a site outside the seam is found by an audit -- a site is outside the seam when» New: «at a state the code has no move for it stops with one question to the person (`dead_end`) (P22), and a site outside that road is found by an audit -- a site is outside it when»

**P2A-39** factory/RULES.md, Universality across projects, open variety (rewording "the conductor's seam when no role owns the state"). Old: «or to the conductor's seam when no role owns the state (P22)» New: «or to the `dead_end` question when no role owns the state (P22)»

### forge/specs/reports/factory-design.md

**P2A-40** forge/specs/reports/factory-design.md, section 1, the link "return after an answer" (the anchor follows the C4-1 heading, which P2B makes "C4-1 Launcher, states"). Old: «(../20261125-forge2-light-factory-spec-part3b.md#c4-1-launcher-states-conductor-seam)» New: «(../20261125-forge2-light-factory-spec-part3b.md#c4-1-launcher-states)»

**P2A-41** forge/specs/reports/factory-design.md, section 1, the paragraph opening «Этапы и маршруты ускоряют обычный проход» (verdict finding 1, seams S8; rulings 1 (b); the Russian stays Russian). Old: «Дирижёр помогает только с препятствием.» New: «С препятствием справляется исполнитель этапа; тупик останавливает этап с одним вопросом человеку (`dead_end`), а в режиме comparison или night -- без вопроса, с долгами, названными в отчёте.»

## 3. Rulings item -> passage ids

| rulings item | ids |
|---|---|
| 1 (a) free words verbatim to the asking stage's performer, relaunched once; classes by the `questions` page; one `decisions` row `by: <its stage>`; moves; two row checks | P2A-2, P2A-9, P2A-20, P2A-21, P2A-29, P2A-33, P2A-36, P2A-37, P2A-44 (the class table on the `questions` page, seams S9) |
| 1 (a) her request to change the factory: `person_words` by the performer that received her words | P2A-22 |
| 1 (b) last allowed relaunch says so; `no_move` -> `stopped` + `dead_end` (`retry`, `go_on_without`, `stop`); comparison and night: stopped, named; launch error never another launch | P2A-1, P2A-6, P2A-7, P2A-8, P2A-9, P2A-13, P2A-18, P2A-19, P2A-30, P2A-31, P2A-34, P2A-35, P2A-38, P2A-39, P2A-41, P2A-42 |
| 1 (c) group split goes; rows by reference stay | P2A-3, P2A-10, P2A-25, P2A-27 |
| 1 (c) `other` reason: last "else" -> provisional, named in the report | P2A-12 (P2A-15: the conductor struck, nothing added; verdict 4) |
| 1 (c) story cap: W-419HOU replaces W-380 (W-420HOU her yes); options raise by her number or stop, no `retry` (seams S2) | P2A-8, P2A-9, P2A-31 (no W-380 citation stands in my files: section 9) |
| 1 (c) A1 ladder, A28 ways, A29 kill seam, A27 scaffolding, A12 tools row, the lease text | none in my files (P2C, P2D) |
| 1 (c) launch kind `conductor` leaves; C2-8's count of contexts | P2A-4, P2A-21, P2A-23, P2A-24 |
| 1 (c) writers: `decisions` by the stage performer; `reason_verdicts` from `critic.py` or `ask.py` | P2A-5, P2A-9, P2A-28 |
| 1 (c) gone whole: `conductor.md`; `conductor_fallback`; the seam's fallback | P2A-16, P2A-22, P2A-32 (`conductor-<n>-in.yaml`, C4-1 K5, `agent_path`: part 3b, P2B) |
| 1 holders: frame 16 (17 lines measured), part 2b 2, part 3 8, RULES 5, factory-design 1 (and 1 Russian line, measured) | sections 2 and 4 |
| 1 RULES rewordings: free answer; "calls the conductor through one seam"; "goes through the one seam"; "conductor's seam when no role owns"; "or by the conductor" | P2A-36; P2A-30; P2A-38; P2A-39; P2A-37 |
| 3 P2-1 (A28 ways-out check) | P2A-11 |
| 3 P2-2 (A30 warn keys) | P2A-14, P2A-26 |
| 3 P2-6 (the reset's own timeout) | P2A-43 (seams S8) |
| 3 P2-3, P2-4, P2-5, P2-7 | none in my files (measured: section 9) |
| Lead note: C4-1 heading words "Launcher, states" | P2A-16, P2A-40 |

## 4. Siblings: every conductor line left in my target files after apply

Measured at HEAD (Grep -i `conductor`): frame 17 lines (19 hits), part 3 10 lines (11 hits), part 2b 2, factory/RULES.md 5, factory-design 1 -- 35 lines. After apply, these 6 lines keep the word; every other line is seamed above:
- frame, Revisions, "r2 fix 4 -> moves: ... conductor target ..." -- left: a dated revision log (rulings: revision logs stay as history).
- part 3, STATUS line ("the conductor's section of F43 is `decisions`") -- left: a dated status record of r0.
- part 3, F42 option (c) -- left in place as the fork's history; P2A-27 adds the live status.
- part 3, F43 problem line and option (b) (one line) -- left as the fork's history; P2A-28 adds the live writer.
- part 3, section 4 Frame gaps, "N5 (moves for unmet after_critic, G4.5 critic relaunch, conductor target state, ...)" -- left: the record of the Lead's r2 contract N5.
- part 3, section 4 Frame gaps, "2a conductor out with no section -> F43" -- left: a gap of r1, closed by F43.
factory/RULES.md, part 2b and factory-design keep no conductor word. Russian (S11, r1): Grep `[Дд][Ии][Рр][Ии][Жж]` (both spellings) over the five files -> 1 line, factory-design section 1, taken by P2A-41; control `[А-Яа-яЁё]` -> frame 10, part 2b 9, part 3 27, factory-design 70 lines, RULES 0. `seam` left after apply: part 3 "Seams" (test design) and frame "seams, phases 6-10", neither the conductor seam (P2A-42 takes "C4-1's seam"). Implicit routes with no such word in my files: none found (`no_move` lines of part 3 C3-2 and C3-5 name no conductor and stay; section 9).

## 5. Questions for the Architect (forks; the passage drafts the recommended option)

- Q1 (P2A-34; owner principle P22): RULES carries P22's "the run must not suffer: the worst allowed is the conductor spending unplanned money, never the factory standing still or promising and not doing"; a `dead_end` stop is the factory standing still until she answers. The rulings did not name this clause. Options: (a) "the worst allowed is unplanned spend, and a stop that asks nothing, or promising and not doing, is never allowed" (drafted; recommended: the stop always carries her question and the named debts); (b) keep "never the factory standing still" with only the conductor struck -- contradicts rulings 1 (b); (c) leave the clause and tell the owner a change of P22 beside W-380's. r1: verdict answers (a) as worded by its finding 3 (P2A-34); the owner is told with Q2's notice (L-201JGZ).
- Q2 (forge/PRINCIPLES.md P3, P18, P22, P25 name the conductor; the RULES lines cite P3 and P22): no draft of the four owns PRINCIPLES.md, and its lines are the owner's text. Options: (a) the Architect tells the owner the change of P3 and P22 with W-380's and a node rewords those lines by her word (recommended: one road, the principle and the rule agree); (b) PRINCIPLES stays, read through D-54HOU (a note line naming the new executors) -- the principle then names a launch that does not exist; (c) nothing -- a stale principle cited by live rules. r1: closed by seams S10 (L-201JGZ); no passage touches forge/PRINCIPLES.md.
- Q3 (RULES Refusals and doors, the clause after P2A-31's Old, left unchanged; owner principle P22): RULES and P22 say what code recorded (a cause, a verdict, a refusal) "is evidence for the investigation, never the text of the question"; rulings 1 (b) has code fill the `dead_end` text with each refusal verbatim. Options: (a) the clause stands: the performer's last allowed relaunch is the investigation, and the `dead_end` quotes the refusal as evidence under a fixed ask, not as the question (drafted: no edit; recommended); (b) the performer writes the `dead_end` text at its last relaunch (changes rulings 1 (b): code fills it); (c) the owner's word on P22. r1: verdict answers (a); its residual (code-only `no_move` causes: no investigating step) is proposed for L-201JGZ -- the Lead's call, no passage.

## 6. Small choices closed (no design weight)

- RULES rewordings are inserted with the least grammar around them: ", and only that seam calls the conductor" goes with the seam (P2A-30); "at ... it" frames the exact reworded phrase in the every-state rule (P2A-38); "the seam" of the audit reads "that road" (P2A-38) and the rule's name "the out-of-seam rule" reads "the audit of Contracts between code and roles" (P2A-34).
- A RULES line with several conductor clauses gets one passage per clause (P2A-30..34; P2A-35, P2A-36), each Old short and once, not one Old of the whole bullet.
- Fork records F42, F43 keep their history; a dated sentence adds the live state (P2A-27, P2A-28). F60's taken option is a live rule, so its words change (P2A-19).
- The frame 2a paragraph keeps the contract level only; the relaunch block text, the classing page and the tests stay in C4-1 and C4-3 (P2B).
- The story cap appears in the frame only as a `no_move` cause naming A1 and W-419HOU (P2A-8); its options live in A1 (P2C).
- "Runs no commands, never cuts a context" left with the seam paragraph: it described the conductor.
- r1: P2A-44 names each class by what her words do (page rules are outcomes); the moves stay in C4-1 and C4-3 (one home).
- r1: the story cap clause stands where the `dead_end` options are listed (P2A-9, P2A-31); RULES carries the seams words "comparison or night: stopped, named" (P2A-34), the frame its `mode: comparison|night` form.

## 7. Readers (Grep over `dispatch.py::READER_ROOTS` = forge/, factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md, less `RECORDS` = forge/specs/, forge/owner-words.yaml, forge/worklist.yaml, logs/journal/)

- `factory/RULES.md`, pattern `RULES\.md`: 10 files in scope (.claude/agents/builder.md, critic.md, designer.md; .claude/skills/idea-goal/SKILL.md; factory/RULES.md; forge/COORDINATOR.md; forge/PRINCIPLES.md; forge/rule-cuts.json; forge/tests/test_dispatch_paths.py; forge/tools/dispatch.py). All read it by path or heading; no heading changes -> unchanged. forge/rule-cuts.json -> `forge/tools/rule_cuts.py` judges the apply: changes in the apply stream (commit lines, section 8).
- the frame, part 2b, part 3, pattern `light-factory-spec|factory-design\.md`: in scope forge/BOOT.md, forge/board/check_coverage.py, forge/board/plan.json, forge/hooks/session_start.py, forge/refs.json, forge/tests/test_words.py, forge/tools/words.py -- by file name; no file is renamed -> unchanged.
- the C4-1 anchor, pattern `c4-1-launcher` (-i, repo-wide): 1 hit, factory-design.md -> changes in this draft (P2A-40), with P2B's heading.
- r1: part 2b C2-2 (P2A-44) -> read by the builder of `factory/craft/questions.md` (not built: Glob `factory/*` -> RULES.md only): changes here; C4-3 DISAGREEMENT keeps the moves (P2B): unchanged here. C3-6 `reset_timeout_s` (P2A-43) -> 1 line in my files; part4-2 A9's is P2C's (S8). factory-design section 1 (P2A-41) -> every factory worker before a card (BOOT): changes here.
- Blind spots: transitive readers -- the builders of C4-1, C4-3, C3-1, C3-2, C2-8 read these parts: they change in this draft and in P2B; a built name -- the anchor slug is built from the heading: P2A-40 must land with P2B's heading "C4-1 Launcher, states" or the link breaks; a pinned value -- the heading words "conductor seam": Grep -i `conductor seam` outside forge/specs finds none (the conductor search over the same scope, a positive control, found 21 hits in 7 files); a short stem -- `conductor` is the stem; prose out of scope -- .claude/skills/idea-goal/SKILL.md names "the conductor" among the actors (another pile's zone: similar line); a stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## 8. DoD and test

DoD: `python -B forge/tools/refs.py check` exit 0 with this draft in forge/specs (`estimate, not verified`: no shell in this role; the Lead runs it). At apply: the five target files take the 44 passages, P2A-40 in one commit with P2B-1's heading; the commit touching `factory/RULES.md` names the invariants of section 1 (AR-24 included) and carries `rule-cut: "seam refuses a question" -- W-419HOU` (the verdict's run on the r0 texts: one cut, that fragment; the other four r0 gists were `paired:`) and, for the record, `rule-reworded: "never the factory standing still" -- "a stop that neither asks her nor names its debts"`; `rule_cuts.py` then exit 0 (`estimate, not verified` for the r1 texts of P2A-31, P2A-34: the Lead reruns it and adds a line per new cut); no Cyrillic in factory/RULES.md (C1-2).
test (strongest first):
- test: Grep -i `conductor` over the five target files after apply -> exactly the 6 lines of section 4, none naming a conductor launch, page, seam or kind outside a dated trail.
- test: Grep `[Дд][Ии][Рр][Ии][Жж]` over the five target files after apply -> 0 (control `[А-Яа-яЁё]` -> hits in the four spec files).
- test: Grep `c4-1-launcher-states-conductor-seam` repo-wide -> 0 hits; `#c4-1-launcher-states` matches part 3b's heading slug after P2B.
- test: `python -B forge/tools/refs.py check` and `python -B forge/tools/rule_cuts.py` exit 0.

## 9. Reading trail (measured by the designer with Grep and Read at HEAD)

- Read whole: the rulings; factory/RULES.md; owner-words W-419HOU, D-54HOU, D-55HOU, D-53HOU (W-380 and W-401JGZ cited by them); forge/PRINCIPLES.md; frame sections Revisions, 1, 2a-2d (part), 4 index, 5, 7 F60; part 2b C2-8; part 3 C3-1 (Delivers, keys), C3-2 edges, C3-6 keys, sections 3 and 4; factory-design section 1 link line; refs.py head and refs.json scan, path_scan; rule_cuts.py head; critic.md readers lines.
- Holders, Grep -i `conductor`: frame 19 hits on 17 lines (rulings said 16); part 3 11 hits on 10 lines (rulings 8; the extra two are the STATUS line and N5, both trails); part 2b 2; RULES 5; factory-design 1.
- Every Old: an escaped Grep of the full Old text -> 1 match in its file (frame 19 Olds incl. the 2a paragraph matched whole by `^...$`; part 3 8; part 2b 2; RULES 10; factory-design 1).
- W-380: Grep `W-380|dead end|dead_end|no_move|free word|free answer` over frame, part 3, RULES -> no W-380 (the other alternatives hit: positive control of the same call).
- Section 3 holders in my files: Grep `resetting|retired|rolled-back|replay_max_bytes|stored: reference|spend_warn|wall_full_warn|spend_warning|drift|shared run|previous_tree|...` -> part 3 C3-6 (A30 keys); `--tried|cause's ways|...` -> frame 2c; `A22|A30|A25` -> frame 2g warn keys; the rest are amended-by lists and pointers that stay.
- Anchor: Grep -i `c4-1-launcher` repo-wide -> 1 (factory-design); part 3b heading `### C4-1 Launcher, states, conductor seam` (read).
- Outside my files (similar, not edited): forge/PRINCIPLES.md 4 lines (P3, P18, P22, P25); .claude/skills/idea-goal/SKILL.md 2 lines; forge/refs.json 2 allow rows (paths of old pile files: stay).
- r1 (base 5b0dc8d69fb7 by the dispatch; HEAD not measured, no shell): read the verdict, seams file, rulings whole; part 2b C2-2; part 3 build order, C3-6 stand row; part3b C4-3 DISAGREEMENT (P2A-44 follows its class words); W-419HOU, W-420HOU (kind word, scope factory; asked "raise the cap or stop", answer «Да согласна»); rule_cuts.py gist rule; rule-cuts.json (`gist_min` 3, `not_confirming` W-188).
- r1 new Olds P2A-41..44, each regex-escaped whole -> count 1 in its named file; the Olds of P2A-8, 9, 15, 31, 34 are unchanged (verdict: 40 of 40 once); the line-start Olds (P2A-7, 8, 9, 16, 17, 18), `^`-anchored -> 6: no leading whitespace.
- r1 class Greps over the five files: `reset.{0,20}timeout|resetting|resetter|previous_tree|rolled-back|replay_max_bytes|stored: reference|drift_|spend_warn|wall_full_warn` -> C3-6 `reset_timeout_s` (P2A-43), the A30 keys (P2A-26); `story cap|100 ?%` -> 0 (control `dead end`, same call -> 3); `night.mode card` -> 1, frame OUTWARD (outward rows, no dead end: left); `(?i)\bseam` lines -> RULES 3 (all inside P2A-30, 32, 34, 38, 39 Olds), frame 5 (P2A-1, 8, 9, 16; "seams, phases 6-10"), part 3 2, factory-design 1.

## 10. Fix log, revision r1 (t-9880JGZ): finding or seam -> passage ids

- verdict 1 -> new P2A-41; sections 4, 8 (test).
- verdict 2 -> P2A-9 (raise by her number, `stop`, no `retry`), P2A-8 (W-420HOU); sections 1, 3.
- verdict 3 -> P2A-34. verdict 4 -> P2A-15. verdict 5 -> P2A-31 (price kept). verdict 6 -> new P2A-42.
- verdict 7 -> section 1 (AR-24), section 8. verdict 8 and its `rule-cut` line -> section 8.
- verdict Q1, Q2, Q3 -> section 5 r1 notes; no passage.
- seams S2 -> P2A-8, P2A-9, P2A-31. S3 -> P2A-34 (P2A-1, 7, 8, 9, 41 carry it; frame OUTWARD's night line is no dead end, section 9).
- seams S8 -> P2A-43, P2A-41. S9 -> new P2A-44. S10 -> no PRINCIPLES edit. S11 -> section 4 (1 Russian holder: P2A-41).
- seams S1, S4..S7 -> no P2A writer; none of their sites is in my files.
