# Slimming pass 2, part 3b and part 10: Old/New passages (t-9873JGZ, designer, 09.12.2026; fix round r1 t-9881JGZ)

source: `forge/specs/20261209-slimming-pass-2-rulings.md` sections 1 and 3 (D-54HOU, D-55HOU; W-419HOU; W-401JGZ keeps its rule with a new executor); the seams file `forge/specs/20261209-slim2-seams.md` (rows S1, S3, S7, S8, S11; S1 as D-56HOU rules it). No New here is design of this draft: each comes from a rulings line or a seams row named in the table of section 2; what neither settled is in section 3 as a question, the draft carrying the option named there.
targets: `forge/specs/20261125-forge2-light-factory-spec-part3b.md` (C4-1, C4-3, C4-9, C4-13 conductor lines; C4-9 K6; C4-14 swap, P2-7) and `forge/specs/20261126-forge2-light-factory-spec-part10.md` (A34 incl. L7, L9; A35). No Old stands in a file of P2A, P2C or P2D.
form: one passage per site, `**P2B-n** <file>, <card/section>. Old: «...» New: «...»`; every Old was read at HEAD with the Read tool and its uniqueness grepped (section 6). `part3b` = the first target file, `part10` = the second. Passages on one line have disjoint Olds and apply in any order. No passage adds or removes a line (the line-number allow rows of `forge/refs.json` stay true).
project differs: n/a -- package-internal (rulings head: who classes her words and who asks at a dead end); C4-14's swap likewise (rulings P2-7).
free agent: no -- the rulings' answer: a free agent reads her words itself and asks when stuck; after this pass the factory does the same with one launch less.
variety: none -- a passage draft of accepted rulings; no new axis, value or road.

## 1. Passages

### part3b, C4-1

**P2B-1** part3b, C4-1 heading. Old: «### C4-1 Launcher, states, conductor seam» New: «### C4-1 Launcher, states»

**P2B-2** part3b, C4-1 Delivers (launch steps). Old: «; the same call before every launch it starts, the conductor's with no `knowledge_given`)» New: «; the same call before every launch it starts)»

**P2B-3** part3b, C4-1 Move per state, `at_stop`. Old: «free words and new instructions -> the move the conductor's `decisions` row names (C4-3 DISAGREEMENT, W-401JGZ).» New: «free words and new instructions -> the asking stage's performer, relaunched once with them verbatim, classes them and writes one `decisions` row, and `run_stage.py` moves by it (HER FREE WORDS below; C4-3 DISAGREEMENT, W-401JGZ).»

**P2B-4** part3b, C4-1 Move per state, `no_move`. Old: «`no_move`: conductor seam. A matching pass» New: «`no_move`: the dead end (`stopped` and one `dead_end` question; in `mode: comparison|night` `stopped`, the debts named in the report, no question; THE DEAD END below). A matching pass»

**P2B-5** part3b, C4-1 Relaunch block. Old: «- Relaunch block (via `context.py --relaunch`): cause, round (for a refusal: `relaunch <n> of <refusal_relaunch_max>`),» New: «- Relaunch block (via `context.py --relaunch`): cause, round (for a refusal: `relaunch <n> of <refusal_relaunch_max>`; the `refusal_relaunch_max`-th relaunch for the same debts carries one more line: "this is the last relaunch for these debts: meet them, name a reason, or ask the person what blocks (`ask.py ask --form critical`)"),»

**P2B-6** part3b, C4-1 the seam paragraph (whole line). Old: «- Conductor seam: in `<story>/runs/conductor-<n>-in.yaml` (state, stage, group, row ids, refusal text verbatim, journal event ids, the options of `conductor.md`); fresh launch with `conductor.md` + that file; out: rows `by: conductor` (F43), each naming the target state run_stage moves to (N5) and its `target_stage` when it relaunches another stage (a DISAGREEMENT REOPEN, C4-3), or a question via `ask.py` form `conductor`. `conductor.md` outline: when called; the options (split a group, sections by pointer, ask, relaunch with a note, judge an `other` reason or a free-words answer's class at any question (C4-3 DISAGREEMENT: option, fixes, reopen with its `target_stage`, stop; a doubt -> one follow-up), or a remark: words with no class that change neither scope, oracle nor stand, written as one `decisions` row `option: remark` naming the answer, C4-3); what it never does (run commands, cut a context, pass a gate, offer the person an edit of the factory, write the person's answer (C4-3)); its rows: `decisions` (F43); a seam fallback (a question without a class refused twice, K5) -> one `factory_findings` row `kind: conductor_fallback` with the refused question id, through `record.py`; a person's request to change the factory -> one `factory_findings` row `kind: person_words`, her words verbatim, never an offer to edit the factory; with no story open (no record) -> her words verbatim through `collect.py words` (C4-9), never dropped. Kinds as C3-1's kinds file lists them. Option `agent_path` when the route, profile or capability is missing.» New: «- Her free words and the dead end (W-419HOU, D-54HOU; W-401JGZ keeps its rule): HER FREE WORDS. An answer that is not a tool-written option is given verbatim to the performer of the stage that produced the question (the stop's stage performer; `reds` for a G5.P draft; `report` at G6.P; for a question `run_stage.py` raised, the performer of the stage it stopped), relaunched once with it (the relaunch block carries the answer with its question id). That performer classes her words by the `questions` page (OPTION, FIXES, REOPEN, STOP, REMARK; a doubt between classes -> one follow-up naming both) and writes one `decisions` row `by: <its stage>` (F43: `decision: disagreement`, `option` the class, `reason`, `from` the question, `target_stage` when it is REOPEN). Then: FIXES -> it revises in the same launch (one launch where there were two), and a document stop is asked again after frame 2c ORDER; REOPEN -> it writes the row and ends, and `run_stage.py` relaunches `target_stage` with her words verbatim; STOP -> `run_stage.py` moves to `stopped`; OPTION -> `run_stage.py` runs the option as if chosen, her words riding it; REMARK -> the row, the words reach the executor verbatim, G6.P prints every remark (C4-3). No `decisions` row at that launch's return -> read as FIXES done by that performer: the stage's exit gate judges the result as at any exit; no state of its own, no second classing launch. Code checks the row at the return, nothing else (the class is judgment, P22, P27): `from` names a live question whose answer holds free words; `target_stage` is a stage of the route at or before the asking one; a row failing either -> `no_move`. Free words never become `allow`, `accept`, `factory_does`, a pass or a waiver, and the performer never writes her answer (C4-3). Her request to change the factory -> the performer that received her words writes one `factory_findings` row `kind: person_words`, her words verbatim, through `record.py`, never an offer to edit the factory; with no story open (no record) the session writes them verbatim through `collect.py words` (C4-9), never dropped. THE DEAD END. At `no_move` (still refused after the last allowed relaunch, a state the data lacks, a launch error, a second cut on the same set, a second test timeout on the same obligations, a second break of one work (cuts and breaks share A1's count), a model that is not available, explore's X3 or X5 debt left open) `run_stage.py` moves to `stopped` and puts one question through `ask.py`, form `dead_end` (C4-3), its text filled by code: the stage and group in the route's words, each open debt by its rule's plain name with the refusal text verbatim, what was tried from the journal (relaunches, cuts, their results); options `retry` (her words ride it to the stage's performer, one relaunch past the threshold), `go_on_without` where the debt's rule allows a pass, `stop`. At a dead end reached by cuts the question's `about` also names `knowledge:caps`, and its retry option reads: retry, with her words, and with her number if she gives one; a number in her answer sets that cap by A10's existing road (project knowledge, remembered) and the retry runs under it (D-56HOU). At the story cap (A1) the options are only: raise it by her number, and `stop` (W-420HOU, D-54HOU). Her free words there take the road above. `mode: comparison|night`: no question, `stopped` with the debts named in the report. A launch error stays `no_move` with its error text, never followed by another launch. Kinds as C3-1's kinds file lists them.»

**P2B-7** part3b, C4-1 owns. Old: «factory/tools/run_stage.py, C:/QAFactory/forge2-repo/factory/craft/conductor.md, C:/QAFactory/forge2-repo/factory/tests/test_run_stage.py» New: «factory/tools/run_stage.py, C:/QAFactory/forge2-repo/factory/tests/test_run_stage.py»

**P2B-8** part3b, C4-1 keys, K2. Old: «K2 the third identical refusal goes to `no_move`;» New: «K2 the second relaunch for the same debts carries the last-relaunch line; the third identical refusal goes to `no_move`;»

**P2B-9** part3b, C4-1 keys, K5. Old: «; K5 conductor returning nothing twice -> `ask.py` form `conductor` to the person (never a dead end).» New: «; K5 the third identical refusal (K2) -> `stopped` and one `dead_end` question whose text code fills (the stage and group, each debt's plain name with its refusal text verbatim, the relaunches tried), options `retry`, `go_on_without` only where the rule allows a pass, and `stop`; `retry` -> one relaunch past the threshold with her words; free words on it -> the stopped stage's performer relaunched once with them; `mode: comparison|night` -> `stopped`, the debts named in the report, nothing asked.»

**P2B-10** part3b, C4-1 edges (host launch error). Old: «never a conductor launch, the conductor being a launch too (C4-13)» New: «never another launch (C4-13)»

**P2B-61** part3b, C4-1 edges (night rows). Old: «night rows wait for the night-mode card;» New: «night rows wait for the night-mode card, a dead end's excepted (`stopped`, named: THE DEAD END, K5);»

**P2B-11** part3b, C4-1 keys, K11. Old: «unreadable -> nothing launched, door `record.py check`; a conductor launch -> a row `kind: conductor` with no `knowledge_given`; a second launch» New: «unreadable -> nothing launched, door `record.py check`; a second launch»

**P2B-12** part3b, C4-1 test, the seam row. Old: «conductor in/out, fallback and `person_words` rows | 2a seam, C4-9;» New: «the dead end {the third refusal -> `stopped` and one `dead_end` question filled by code, `retry` -> one relaunch past the threshold with her words, `go_on_without` only where the rule allows a pass, `stop` -> `stopped`; a dead end by cuts -> its `about` names `knowledge:caps`, her `retry` with a number -> the relaunch under the cap A10's road set; `mode: comparison|night` -> `stopped`, named, nothing asked; the last relaunch's line}, free words {one relaunch of the asking stage's performer, its `decisions` row `by: <its stage>`; a row whose `from` names no live question with free words -> `no_move`}, `person_words` rows | W-419HOU, D-54HOU, D-56HOU, C4-9;»

**P2B-13** part3b, C4-1 test, the DISAGREEMENT row. Old: «`reopen` not before the asking stage -> `no_move`; no row -> no move} | W-401JGZ;» New: «`reopen` past the asking stage -> `no_move`; no row -> read as `fixes` done, the exit gate judging the result; one performer launch per free-words answer, no classing launch} | W-401JGZ, W-419HOU;»

**P2B-14** part3b, C4-1 test, the launch-rows row. Old: «unreadable -> nothing launched, the conductor's row, attempt n from rows with no journal}» New: «unreadable -> nothing launched, attempt n from rows with no journal}»

**P2B-15** part3b, C4-1 project differs. Old: «state names, conductor files, journal lines» New: «state names, the `dead_end` form, journal lines»

### part3b, C4-3

**P2B-16** part3b, C4-3 Delivers (classes). Old: «a fixed form carries its class in its row (`approve`: `stop_word`; `bug_or_not`: `requirement_intent`), a `critical` or `conductor` question names one,» New: «a fixed form carries its class in its row (`approve`: `stop_word`; `bug_or_not`: `requirement_intent`; `dead_end`: `stop_word`), a `critical` question names one,»

**P2B-17** part3b, C4-3 Delivers (no class). Old: «a `critical` with no class -> asked as `other`; a `conductor` question with no class -> C4-1's seam refusal and fallback; per form:» New: «a `critical` with no class -> asked as `other`; per form:»

**P2B-18** part3b, C4-3 Delivers (per form). Old: «`conductor` (state in plain words, what was tried);» New: «`dead_end` (raised by `run_stage.py` alone at `no_move`; its text filled by code, its `about` and its options are C4-1 THE DEAD END's, written there alone; in `mode: comparison|night` never asked: `stopped`, named);»

**P2B-19** part3b, C4-3 OPTIONS (executor). Old: «`run_stage.py` (a move such as `stopped`), `ask.py`, `conductor` or `person`;» New: «`run_stage.py` (a move such as `stopped`), `ask.py` or `person`;»

**P2B-20** part3b, C4-3 ENVIRONMENT GAP (`factory_does`). Old: «or a reply that is its label alone: the conductor never classes free words into it, and the label inside a longer sentence is free words;» New: «or a reply that is its label alone: free words are never classed into it, and the label inside a longer sentence is free words;»

**P2B-21** part3b, C4-3 `ask.py answer` (project scope). Old: «(no story, no conductor)» New: «(no story, no performer to class them)»

**P2B-22** part3b, C4-3 `ask.py answer` (in a story). Old: «in a story a free-words answer with no option -> classed by the conductor (C4-1) as DISAGREEMENT (the bullet after Delivers) says, never guessed by code.» New: «in a story a free-words answer with no option -> given verbatim to the performer of the asking stage, relaunched once, which classes it (C4-1 HER FREE WORDS) as DISAGREEMENT (the bullet after Delivers) says, never guessed by code.»

**P2B-23** part3b, C4-3 REMARK. Old: «any other such words are a REMARK: the conductor writes a `decisions` row `option: remark` naming the answer (C4-1),» New: «any other such words are a REMARK: the performer that received them writes a `decisions` row `option: remark` naming the answer (C4-1),»

**P2B-24** part3b, C4-3 PERMISSIONS (`allow`). Old: «(`--option allow`, or a reply that is its label alone; the conductor never classes free words into it)» New: «(`--option allow`, or a reply that is its label alone; free words are never classed into it)»

**P2B-25** part3b, C4-3 WRITTEN WITHOUT PERMISSION (`accept`). Old: «`accept` counts only from `--option accept` or a reply that is its label alone; the conductor never classes free words into it.» New: «`accept` counts only from `--option accept` or a reply that is its label alone; free words are never classed into it.»

**P2B-26** part3b, C4-3 DISAGREEMENT (forms). Old: «G1.P both steps, G3.P, G5.P, G6.P, `critical`, `conductor`, A3's `new_requirements`» New: «G1.P both steps, G3.P, G5.P, G6.P, `critical`, `dead_end`, A3's `new_requirements`»

**P2B-27** part3b, C4-3 DISAGREEMENT (who classes). Old: «The conductor classes them (P27) into one `decisions` row (F43: `decision: disagreement`, `option` the class, `reason` its grounds, `from` the question, `target_stage`, target state); `run_stage.py` moves by it (C4-1).» New: «They go verbatim to the performer of the stage that produced the question (the stop's stage performer; `reds` for a G5.P draft; `report` at G6.P), relaunched once with them; it classes them by the `questions` page (P27) into one `decisions` row `by: <its stage>` (F43: `decision: disagreement`, `option` the class, `reason` its grounds, `from` the question, `target_stage`, target state); `run_stage.py` moves by it (C4-1 HER FREE WORDS); no row at that launch's return -> read as (2) done, the stage's exit gate judging the result.»

**P2B-28** part3b, C4-3 DISAGREEMENT (2) FIXES. Old: «(2) FIXES: they change only what this question showed; its producer (the stop's stage performer; `reds` for a G5.P draft; `report` at G6.P) is relaunched with them verbatim and revises, and a document stop is asked again after frame 2c ORDER; a `critical` or `conductor` question is closed by her words (A28 (a)): the asking stage is relaunched with them, the question not asked again (edges: already answered).» New: «(2) FIXES: they change only what this question showed; the performer that received them revises in the same launch, and a document stop is asked again after frame 2c ORDER; a `critical` or `dead_end` question is closed by her words (A28 (a)): the asking stage's performer, relaunched with them, acts on them in that launch, the question not asked again (edges: already answered).»

**P2B-29** part3b, C4-3 DISAGREEMENT (3) REOPEN. Old: «(3) REOPEN: they change rows of an earlier stage; `target_stage`, the earliest, is relaunched with them;» New: «(3) REOPEN: they change rows of an earlier stage; the performer writes the row and ends, and `run_stage.py` relaunches `target_stage`, the earliest, with them verbatim;»

**P2B-30** part3b, C4-3 Live decisions (first). Old: «(the asker of the three free-words roads), the conductor only classes a free-words reply (C4-1);» New: «(the asker of the three free-words roads), the asking stage's performer only classes a free-words reply (C4-1);»

**P2B-31** part3b, C4-3 Live decisions (launch env). Old: «(performer, critic or conductor: the `FACTORY_*` env of a C4-1 launch, C4-5)» New: «(performer or critic: the `FACTORY_*` env of a C4-1 launch, C4-5)»

**P2B-32** part3b, C4-3 Live decisions (second). Old: «writes the person's reply, the conductor only classes a free-words reply (C4-1).» New: «writes the person's reply, the asking stage's performer only classes a free-words reply (C4-1).»

**P2B-33** part3b, C4-3 keys, K7. Old: «K7 `ask.py answer` under a performer, critic or conductor launch env refused» New: «K7 `ask.py answer` under a performer or critic launch env refused»

**P2B-34** part3b, C4-3 project differs. Old: «the person's free words are always accepted and classed by the conductor» New: «the person's free words are always accepted and classed by the performer of the asking stage»

**P2B-35** part3b, C4-3 error direction (adversarial inputs). Old: «`--speaker person` from a performer; an answer from a conductor launch;» New: «`--speaker person` from a performer, the one relaunched with her free words included;»

### part3b, C4-9

**P2B-36** part3b, C4-9 amends. Old: «C4-1 (conductor rows E5, E10, the `no_move` line N2, N12)» New: «C4-1 (the `person_words` row E10, written by the performer that received her words, W-419HOU; the `no_move` line N2, N12)»

**P2B-37** part3b, C4-9 Delivers (5). Old: «the conductor's road with no story open (N6), exit 0, 1, 2.» New: «the road of her words with no story open, called by the session (N6; C4-1 HER FREE WORDS), exit 0, 1, 2.»

**P2B-38** part3b, C4-9 Readers (`run_stage.py`). Old: «`run_stage.py` -- `test_run_stage.py`, the conductor seam: changes in C4-9» New: «`run_stage.py` -- `test_run_stage.py`: changes in C4-9»

**P2B-39** part3b, C4-9 Readers (unchanged list). Old: «`dashboard.*`, `conductor.md`, `questions.yaml`» New: «`dashboard.*`, `questions.yaml`»

**P2B-60** part3b, C4-9 keys, K6. Old: «K6 a story with a `cut` at the 3rd rung -> its transcripts» New: «K6 a story whose `cut` reached A1's `dead_end` question -> its transcripts»

### part3b, C4-13

**P2B-40** part3b, C4-13 Delivers (`run_stage.py` clause). Old: «comparison|night -> `no_move` `cause: host_launch`; never a conductor launch.» New: «comparison|night -> `no_move` `cause: host_launch`; never another launch.»

**P2B-41** part3b, C4-13 keys, K5. Old: «the story `stopped` with its door, no conductor launch,» New: «the story `stopped` with its door, no other launch,»

### part3b, C4-14 (P2-7, D-55HOU)

**P2B-42** part3b, C4-14 Delivers (names). Old: «I = `factory.incoming/`, T = `factory.retired/`, all beside P;» New: «I = `factory.incoming/`, all beside P;»

**P2B-43** part3b, C4-14 Delivers 2 TARGET. Old: «P, V, I, T resolved: one inside the source root -> R4a; the source root inside I or T, or strictly inside P -> R4b.» New: «P, V, I resolved: one inside the source root -> R4a; the source root inside I or V (a rollback is an install from the older release copy; V stays on disk as the copy she can name), or strictly inside P -> R4b.»

**P2B-44** part3b, C4-14 Delivers 3 STATE. Old: «Source in V -> `rolled-back`; no P -> `new`; else `replaced`.» New: «No P -> `new`; else `replaced`.»

**P2B-45** part3b, C4-14 Delivers 4 IN FLIGHT. Old: «Before `replaced` or `rolled-back`, install reads» New: «Before `replaced`, install reads»

**P2B-46** part3b, C4-14 Delivers 5 COPY. Old: «under it P, V, T are read again.» New: «under it P and V are read again.»

**P2B-47** part3b, C4-14 Delivers 6 SWAP (whole item). Old: «  6. SWAP, renames only; removed only out of use (I, T); V never removed, never moved while no P exists. A leftover T -> removed first when P or V is a package, else R9. `replaced`: (a) V present -> V to T; (b) P to V; (c) I to P; (d) remove T. No P (`new`, or after a cut, the source in V too): I to P; V untouched. `rolled-back` (V's executable runs, locked, so V never moves): (b') P to T; (c); (d). Undo: (a) or (b') fails -> I removed, R7a; (b) fails -> T to V, I removed, R7a; (c) fails -> V to P and T to V (rollback: T to P), I removed, R7a; an undo rename fails -> R7b, folders left as they stand, none removed; (d) fails -> `retired: left`, T removed next time. Cut points -> next install: during 5 -> I, P: R6b, `--after-cut` removes I, goes on; after (a) -> P, T, I: `--after-cut`, T removed, `replaced`; after (b) or (b') -> V, T, I, no P: `--after-cut`, T removed, one rename; after (c) -> P, V, T: T removed; during (d) -> part of T: removed; during 7 -> `install.json.tmp` overwritten. At every point P or V is a package; no copy in use is half-removed.» New: «  6. SWAP, three moves; removed only out of use (I, an older V); V never moved or removed while no P exists. `replaced`: (a) V present -> V removed; (b) P to V; (c) I to P. No P (`new`: a first install, or after a cut after (b), V untouched): I to P. One undo: (a) or (b) fails -> nothing in use moved: I removed, R7a; (c) fails -> V back to P, I removed, R7a; that undo fails -> R7b, the folders printed as they stand, none removed. A leftover I (a cut install) -> R6b, `--after-cut` removes it and goes on. A fault or cut during (a) leaves V as STATE reads it at the next install: still a package -> removed by (a) again; part of V, not a package -> R9 with its door. At every point P or V is a package; no copy in use is half-removed.»

**P2B-48** part3b, C4-14 Delivers 7 RECEIPT. Old: «`previous`, `previous_tree` (V's: the old receipt's `source` or `previous` whose tree equals V's, else `unknown`; no V: `none`), `answers`.» New: «`previous`, `answers`.»

**P2B-49** part3b, C4-14 Delivers 9 OUTPUT (line 1). Old: «`install: <new|replaced|rolled-back|unchanged|installed-here>» New: «`install: <new|replaced|unchanged|installed-here>»

**P2B-50** part3b, C4-14 Delivers 9 OUTPUT (state lines). Old: «`rolled-back`: the same line plus `; replaced <source|unknown> removed`; `retired:`/`receipt:` when so;» New: «`receipt:` when so;»

**P2B-51** part3b, C4-14 Refusals and doors, R9. Old: «R9 (T: neither P nor V a package) ->» New: «R9 ->»

**P2B-52** part3b, C4-14 keys, K2. Old: «an older V gone via T;» New: «an older V removed;»

**P2B-53** part3b, C4-14 keys, K3. Old: «rename fault at (a), (b), (c), (b'); undo fault (R7b); T removal; receipt; every cut point replayed.» New: «fault at (a), (b), (c); undo fault (R7b); receipt; a cut during 5 -> R6b, `--after-cut` goes on; a cut after (b) -> `new`, V untouched; a fault or cut during (a) -> at the next install a V still a package removed by (a) again, part of V -> R9.»

**P2B-54** part3b, C4-14 keys, K6. Old: «K6 rolled-back: P = V's bytes, V unchanged, its line.» New: «K6 V's executable run -> R4b with its door, nothing written; the older release copy's install -> `replaced`, its version line, the copy replaced kept as V.»

**P2B-55** part3b, C4-14 edges (hooks while no P exists). Old: «(between (b) and (c), after such a cut, a rollback's renames)» New: «(between (b) and (c), after such a cut)»

### part10, A34 and A35

**P2B-62** part10, A34 ledger row L7. Old: «(A22's shared-run rule, here for a single run)» New: «(A22: one probe, one run)»

**P2B-63** part10, A34 ledger row L9. Old: «the probe = A22 (method, shared runs, an unattributable failure rerun alone, `impossible` -> not proven), its single-run reading L7» New: «the probe = A22 (method, one probe, one run, `impossible` -> not proven), its reading of a failed probe L7»

**P2B-56** part10, A34 ledger row L11. Old: «stops are C4-3 (`critical`, `conductor`) and A5» New: «stops are C4-3 (`critical`, `dead_end`) and A5»

**P2B-57** part10, A35 amends. Old: «preserve one authority for factory stage, critic and conductor transitions (L6)» New: «preserve one authority for factory stage and critic transitions (L6)»

**P2B-58** part10, A35 keys, K5. Old: «complete a factory stage, critic or conductor transition» New: «complete a factory stage or critic transition»

**P2B-59** part10, A35 ledger row L6. Old: «factory stage, conductor and critic transitions are `run_stage.py`'s» New: «factory stage and critic transitions are `run_stage.py`'s»

## 2. Rulings item -> passage ids

| rulings item | ids |
|---|---|
| 1 (a) free words to the asking stage's performer, relaunched once; class by the `questions` page; one `decisions` row `by: <its stage>`; FIXES in the same launch, REOPEN by `run_stage.py`, STOP, OPTION, REMARK | P2B-3, P2B-6, P2B-22, P2B-23, P2B-27, P2B-28, P2B-29, P2B-30, P2B-32, P2B-34 |
| 1 (a) no row -> FIXES done, judged by the exit gate | P2B-6, P2B-13, P2B-27 |
| 1 (a) code checks of the row (`from`, `target_stage`), the class judgment | P2B-6, P2B-12, P2B-13 |
| 1 (a) free words never `allow`, `accept`, `factory_does`, a pass or a waiver; no story -> refused with the door | P2B-6, P2B-20, P2B-21, P2B-24, P2B-25 |
| 1 (a) her request to change the factory -> `person_words` by the performer; no story -> the session calls `collect.py words` | P2B-6, P2B-36, P2B-37 |
| 1 (b) the last relaunch's line | P2B-5, P2B-8, P2B-12 |
| 1 (b) `no_move` -> `stopped` and one `dead_end` question filled by code, options `retry`, `go_on_without`, `stop`; her free words by road (a) | P2B-4, P2B-6, P2B-9, P2B-12, P2B-16, P2B-17, P2B-18, P2B-26, P2B-28, P2B-56 |
| 1 (b) `mode: comparison|night` -> `stopped`, named; seams S3 (every dead end, no night-mode wait there) | P2B-4, P2B-6, P2B-9, P2B-12, P2B-18, P2B-61 |
| 1 (b) a launch error: `no_move` with its text, never another launch | P2B-6, P2B-10, P2B-40, P2B-41 |
| 1 (c) the story cap's `dead_end` options (A1's own text is P2C's); seams S2 (no `retry` there) | P2B-6 (P2B-18 points to it) |
| seams S1 as D-56HOU rules it: three options everywhere; a dead end by cuts: `about` names `knowledge:caps`, `retry` with her number, that cap set by A10's road | P2B-6 (its one home), P2B-12; P2B-18 points |
| seams S7: the full `dead_end` text in one home | P2B-6 (home), P2B-18 (pointer) |
| 1 (c) A1's ladder (the 3rd rung goes; seams S8) | P2B-60 |
| 1 (c) the launch kind `conductor` leaves (launch rows, launch env) | P2B-2, P2B-11, P2B-14, P2B-31, P2B-33, P2B-35 |
| 1 (c) gone whole: `conductor.md`, `conductor-<n>-in.yaml`, `conductor_fallback`, C4-1 K5, the seam's option `agent_path` (the `start --route none` road stays) | P2B-6, P2B-7, P2B-9, P2B-36, P2B-39 |
| 1 (c) writers: `decisions` by a stage performer | P2B-6, P2B-23, P2B-27 |
| heading loses "conductor seam" (Lead's note: id `### C4-1` kept) | P2B-1 |
| project differs, readers, launch transitions (holders map: part3b C4-1 project differs, C4-9 Readers; part10 A35 3, A34 1) | P2B-15, P2B-38, P2B-39, P2B-57, P2B-58, P2B-59 |
| 3 P2-4 one probe, one run: part10 A34 rows on A22's shared runs (seams S8) | P2B-62, P2B-63 |
| 3 P2-7 the swap's second road goes: T, `rolled-back` and (b'), the undo chains, the cut-point table, `previous_tree` | P2B-42 .. P2B-55 |
| 3 P2-7 stands: three moves, one undo, R7b, leftover I by R6b and `--after-cut`, no P and a V -> `new`, rollback by the older release copy (R4b), SOURCE, TARGET, IN FLIGHT, COPY, receipt, R1-R9, the fence | P2B-43, P2B-47, P2B-51, P2B-53, P2B-54; untouched: Delivers 1, 4 (but its state word), 5 (but the folder list), 8, R1-R8 door texts, K1, K4, K5, K7-K14, fence |

## 3. Questions (each with its options; the draft carries the first)

- **P2B-Q1 (for P2A)**: the frame 4 index row (C4-1 title, `f/craft/conductor.md`). Settled by the verdict (Questions Q1): P2A-16 takes option (a). Nothing left here.
- **P2B-Q2 (for the Lead)**: the anchor `#c4-1-launcher-states-conductor-seam` in `forge/specs/reports/factory-design.md`. Settled by the verdict (Questions Q2): P2A-40, option (a), applied together with P2B-1; that file's Russian sentence about the conductor is P2A's (seams S8, P2A-41).
- **P2B-Q3 (for P2A)**: the class table cited by P2B-6 and P2B-27. Settled by seams S9: one passage in part2b C2-2's `questions` rules, writer P2A; F43's writer P2A-28 and C3-1's `person_words` writer P2A-22 (verdict Questions Q3).
- **P2B-Q4 (for the Architect)**: the class of a `dead_end` question. The verdict (Questions Q4) reads (a) inside the rulings: a code-fixed form carries its class in its row, `stop_word` matches "go on or stop"; (b) breaks C4-3's pairing; (c) needs a mapping that does not exist. The draft carries (a) (P2B-16); the Architect may overrule.
- **P2B-Q5 (for the Lead; the Architect only for (b))**: a cut or fault during "remove an older V". (a) as drafted, its road now stated in Delivers 6 and K3 (verdict F5; P2B-47, P2B-53): a V still a package is removed by (a) again, part of V -> R9 with its door, her hand needed once, "P or V is a package" holding throughout; (b) one clause in STATE removing a non-package V beside a package P by (a) again, no hand needed (a change of the kept STATE: design, the Architect's).

## 4. Small choices closed (no design weight)

- A `decisions` row failing a code check -> `no_move` (P2B-6, P2B-12, P2B-13): the move C4-1's test row already gives a REOPEN not before the asking stage; the rulings name the checks, not their failure move.
- "at or before the asking one" replaces "not before" in the test row (P2B-13), as the rulings word it.
- The two part10 ledger rows (A34 L11, A35 L6) are seamed, not left: they name a live home (the form list, the transitions' owner); the verdict (seam notes) and the Lead keep P2B-56 and P2B-59.
- C4-1's seam paragraph stays one bullet line (P2B-6), so no line shifts under the line-number allow rows of `forge/refs.json`.
- A failure of move (a) or (b) needs no undo (nothing in use moved): I removed, R7a, as the old (a) failure read (P2B-47).
- R4b gains V in place of T (P2B-43): the ruling's "a rollback is an install from the older release copy (door of R4b)" needs V's own executable refused; R4b's door text unchanged.
- `previous` stays in the receipt; "the next install names copies by tree" (Delivers 7) stays: it now reads the old receipt's `tree`.
- Adversarial input added in C4-3 (P2B-35): the performer that now holds her words, in place of the gone launch kind; already refused by K7 under a launch env.
- D-56HOU's clause is the seams row S1 verbatim, in P2B-6 alone; P2B-18 only points.
- "a second break" in P2B-6 for the rulings' "a third break": seams S4 (D-56HOU upheld it).
- P2B-60 names the state A1 now produces; P2B-62/63 keep L7's own reading rule and drop only the shared-run attribution.
- No New carries the word "conductor".

## 5. Siblings: every 'conductor' hit in the target files after the draft

- part3b: 22 lines at HEAD (Grep -i -o, 47 occurrences on lines of C4-1 (11 lines), C4-3 (6), C4-9 (3), C4-13 (2)); each is in an Old above: P2B-1..P2B-41. Left after apply: none.
- part10: 4 lines (A34 L11; A35 amends, K5, L6): P2B-56..P2B-59. Left after apply: none.
- Listed trails in the target files: none. The brief's test (a Grep after apply finding no conductor launch, page, seam or kind in the target files) expects 0 hits in both.
- P2-7 words in part3b (`rolled-back`, `factory.retired`, `previous_tree`, `(b')`, T): lines of C4-14 Delivers names, 2, 3, 4, 5, 6, 7, 9, R9, K2, K3, K6, edges -> P2B-42..P2B-55; left after apply: none.
- F1/F2's class (a reader of a thing another ruling removes), Grep -i -o `rung|third cut|3 cuts|3rd cut|drift|spend_warn|wall_full_warn|replay_max_bytes|stored: reference|resetting|reset_timeout|shared.run|ways-out|a way of the cause|night-mode card` per file: part3b `3rd rung` -> P2B-60, `night-mode card` -> P2B-61, `drift` (a baseline, other meaning); part10 `shared-run` -> P2B-62, `shared run` -> P2B-63, `rung` x3 (level rungs, other meaning).
- Russian (seams S11), Grep -i over each target file: `дирижёр|дирижер|Дирижёр|Дирижер|ДИРИЖ` -> 0 in part3b and 0 in part10; positive control, same Grep with `ruling Ж` added -> 4 in part3b, with `ruling К` added -> 1 in part10.

## 6. Readers of the changed files

Files changed: part3b and part10 (spec texts; no code, no constant). Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, pattern `part3b|part10\b` (-i), whole repo with glob `!forge/specs/**`: 62 hits in 9 files; outside RECORDS: `forge/board/plan.json` 18, `forge/refs.json` 9 (the rest are `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/journal/`: RECORDS).
- `forge/tools/refs.py` (reads card headings `### <id> ` and ids): unchanged -- P2B-1 keeps `### C4-1 `; no id added or removed.
- `forge/board/plan.json` (names the part files): unchanged -- Grep -i `conductor|Launcher, states` in it: 0 (positive control: `part3b` found 18 there).
- `forge/refs.json` (allow rows `part3b:<n>` line tokens, a part10 allow row of an old plan key): unchanged -- no passage adds or removes a line or touches that key.
- frame 4 index row (C4-1 title, `f/craft/conductor.md`): changes in P2A's stream (P2A-16).
- `forge/specs/reports/factory-design.md` (anchor to the C4-1 heading; its Russian conductor sentence): changes in P2A's stream (P2A-40, P2A-41; seams S8).
- `forge/specs/20261126-forge2-amended-by-map.md` (A27 entry "rung 2 -> conductor seam"): a dated map record, unchanged.
- part4-2 A19 Delivers (`rolled-back` in the install step's continuation, a reader of P2B-44/P2B-49): changes in P2C's stream (seams S8 names P2C its writer; verdict F1).
- part4-2 A22 (the "one probe, one run" P2B-62/P2B-63 point to): changes in P2C's stream (P2C-33..P2C-38).
- part4 A1 (the `dead_end` at the 2nd cut that P2B-60 names; the cut clause of D-56HOU in A1): changes in P2C's stream (seams S1, S8).
Blind spots (critic readers-search line): transitive none (factory unbuilt: Glob `factory/*` -> `factory/RULES.md` only, so no code reads these texts); pinned: the `forge/refs.json` line tokens, answered above; prose: unapplied drafts (139 lines, rebased by their appliers, rulings holders map).

## 7. Trail

- Read whole: the rulings; part3b C4-1 (head to project differs), C4-3 (whole), C4-9 (whole), C4-13 (whole), C4-14 (whole); part10 A34, A35 (whole); `forge/owner-words.yaml` W-419HOU, D-54HOU, D-55HOU (by Read); the C4-9 sources E5, E10 of `forge/specs/20261130-factory-problems-apart-draft.md` (Grep).
- Grep -i `conductor` in part3b: 22 lines; -o with context: 47 occurrences, each mapped above. Grep -i `conductor` in part10: 4 lines.
- Grep `rolled-back|factory\.retired|previous_tree|\(b'\)|\bT\b` in part3b: C4-14 only. Repo-wide `rolled-back|factory\.retired|previous_tree`: part3b 7, part4-2 1 (A19), owner-words 1 (D-55HOU), ins1 draft and its rereview (records), rulings 1.
- Uniqueness grep of the repeated phrases (`the conductor never classes free words into it` x3, `the conductor only classes a free-words reply` x2, `never a conductor launch` x2): each Old above carries a context that occurs once.
- `forge/tools/refs.py` read for its patterns (file:line refs, `plan <key>`, `L-` tokens, card headings): this draft cites no line reference, no plan key and only `L-199HOU`.
- r1 (t-9881JGZ): read the verdict, the seams file, D-56HOU, part3b C4-1 and C4-9 K6, part10 A34 with L1-L13 (Read); P2C-1..P2C-10 and its A22 passages; part4-2 A10's `knowledge:<key>` answer road (Grep).
- New Olds, Grep -o -i per file, 1 each: part3b `3rd rung`, `night-mode card`; part10 `shared-run`, `shared run`; each full Old read on its line (Read), each starting mid-line.
- Not measured: `python -B forge/tools/refs.py check` (the DoD) -- this role has no shell; `estimate, not verified`; the Lead runs it.

## 8. Fix log (revision r1: finding or seam -> passage ids)

- F1 (A19 `rolled-back`) -> none here: S8 makes P2C its writer; section 6 says so.
- F2 (C4-9 K6 "3rd rung") -> P2B-60. F3 (trail clause) -> P2B-36. F4 (two homes) -> P2B-18 points, P2B-6 home.
- F5 (road after (a)) -> P2B-47, P2B-53; Q5. Verdict Q1-Q4 -> section 3.
- S1 / D-56HOU -> P2B-6, P2B-12; P2B-18 points. S2 (story cap: raise or `stop`) -> P2B-6.
- S3 -> P2B-4, P2B-9, P2B-12, P2B-18, P2B-61. S4 (followed for consistency) -> P2B-6.
- S7 -> P2B-6, P2B-18. S8 -> P2B-60, P2B-62, P2B-63. S11 -> section 5 (0 hits).
- Lead's notes -> P2B-56, P2B-59 kept; section 6's A19 line true by S8.
