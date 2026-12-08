# GK-1: the executor knows its exit rules before work and how to read and add project knowledge (draft r3 by the Lead, t-9789JGZ, 08.12.2026)

## Revision r4 by the Lead (re-review t-9812JGZ, fit_with_fixes, checked by the Lead)
- A -> GK-P21 (one option `noted`, not a waiver); B -> 1.8, GK-P16; C -> GK-P20 (`run_stage.py` prints the line), GK-P23 (START.md keeps Live decisions); D -> GK-P14, P15, P16; E -> 1.2, 1.3, 1.6, 1.8, section 2, GK-P12; F -> GK-P8, GK-P24

## Revisions r1-r3 (reviews t-9796JGZ, t-9804JGZ, t-9809JGZ): mapped line by line in commits cdf8bb94dafc, 19102e2a1464, 0eaa13981ef5 (kept in git)

source: node GK-1 (L-172JGZ); owner's words W-407JGZ, W-405JGZ (forge/owner-words.yaml, read by id); scout digests t-9786JGZ (gate rules), t-9787JGZ (knowledge use); review t-9796JGZ. Light factory: one general sentence over per-case machinery; no new tool, gate row, key or field.
handoff: this file, whole. Passages in section 3, one per line, walk-draft form.
designer: forge/specs/20261208-gate-rules-knowledge-draft.md (this draft, on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none attached; derived by Grep (1.8), the dispatch.py `context_lines` run is the Lead's (no shell)
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no Bash in this role; Grep checks stand in (trail), the Lead runs the DoD

## 1. Scope, contradictions, variety walk, invariants

### 1.1 What closes which finding
gates Q1 -> GK-P2, P3, P4; Q2 -> GK-P1, P4, P10, P14-P16; Q3 -> GK-P9, P17, P4, P18; Q4 (a) -> P14, (b) -> P9, (c) -> P18, (d) -> P1, P10. knowledge Q1 -> GK-P6, P8, N1; Q2 -> P12; Q3 -> P5, P7; Q4 -> P5, P12, P14. `publish_commands` -> GK-P13, N2. `refusal_relaunch_max` unchanged (data, 2).

### 1.2 Contradictions noticed in the brief and its carriers
- "How checked has no page key" vs A21, which already generates it from the stage rows plus X1-X7. Answer: C2-1's stale phrase points at A21 (GK-P2); no 2c field.
- "door `passes` names no performer move" vs C4-3 "`ask.py` is the only writer of `passes`". Answer: the performer's move is the `ask.py ask --form critical` call with A28 (b)'s `--cause` and `--tried`; her answer writes the pass (GK-P1).
- "one common instruction in the C3-2 fence" vs the agent-led brief printed without `context.py` (C4-1, PN-2). Answer: one `context.py` constant, printed by both (N1).
- "`publish_commands` source `any`" vs A10. Answer: an entry only adds refusals (C4-5), so `any` stands; reason written in C3-6 (GK-P13); the row is PN2aa's anchor, left byte-identical.
- "exit 3 has a named move" vs C4-1 `open` (moves for met and debts only) and A27 (never `met`). Answer: performer's move GK-P9; launcher's move GK-P17 (F-GK1 ruled (a); its "which" is F-GK3).
- W-405JGZ (the agent adds a new environment itself) vs A10 (a person-only key only from her answer about that key). Answer: no road; a non-person value is written by the performer from her answer; a person-only one takes A10's door, one confirming question.
- Edge F2 (the write after her words is the performer's) vs C4-3 OPTIONS: a fixed option carries no executor, "its executor is the move its card states" (Grep), and `approved` -> `exited` relaunches no performer. Answer: no default here; carrier C4-3 OPTIONS or SF-1 DISAGREEMENT (GK-P12); words riding `approved` reach the next performer launch, with none left the session writes them (GK-P20).
- Edge F3 (K1 covers stop, ci doors) vs RULES Contracts line 2 (no phrase lists). Answer: K1 reads the factory's own `gate-rules.yaml`, never a role's words (AR-29).
- r0's "after_critic rows not met before the critic" vs W-407JGZ: an unmet one costs a relaunch. Answer: the line keeps its doors and says what is in place at the return (GK-P4, GK-P18).

### 1.3 Variety walk (frame section 1 axes)
- axes 1, 2, 4: variety: none -- no language or surface read; doors name factory tools (D-40).
- axis 3: held by role -- a run door names `run_tests.py` with the project's command.
- axis 5: held by role -- a found source route written into knowledge (GK-P5).
- axis 6: variety: none -- `publish_commands` keeps its meaning (GK-P13).
- axis 7: touched -- her new environment at any stop: written by the performer her words reach (none left: the session, GK-P20) into key `stand` (A9 variants: SF-1) or as an entry, `--source answer:<qid>`; account and secret names person-only (A10).
- axis 8: touched -- agent-led path: the same line and tool lines through the brief (GK-P22).
- axis 9: touched -- at any question her answer may bring a new instruction; carried by C4-3 OPTIONS or DISAGREEMENT (SF-1), written by the performer it reaches or, none left, the session; no stop-specific code; an `ask` unknown with no question gets one relaunch, then the conductor (GK-P17).
- axis 10: variety: none -- package text English; her words verbatim in entries.
- axis 11: variety: none -- per-group debts as `exit_check.py` gives them.
- axis 12: variety: none.
- axis 13: held by key -- no `knowledge.yaml` -> `list`/`get` print defaults; the common line printed all the same; `mode: comparison|night` -> no `passes` door printed, an `ask` unknown printed as a default (GK-P17).

### 1.4 Frame invariants touched (how kept -> what shows it broken)
- AR-8, W-353: `context.py` hands the commands (now `knowledge.py`) and forbids nothing -> a performer searching the package for how to read knowledge.
- AR-9, P15, P13: every door is a move of the party its `when` refuses; the person's word passes any gate but D1 -> a door naming an act the refused party cannot make (a bare "`passes`", "close the debt").
- AR-10: every check stands in the page before work with predicate, debt words and doors, `after_critic` rows included -> a relaunch spent on a rule the page never said was due at the return.
- AR-18: one `exit_check.py` output shape; only `what` and `doors` content defined -> a second refusal format.
- AR-21, P4: debts reach the relaunch verbatim -> a relaunch block that summarises.
- AR-14: one knowledge writer, `knowledge.py`; a critic reads only -> a stop-specific writer, or a critic entry outside `critic_findings`.
- AR-25, AR-27: exit 3 has a move on both sides (GK-P9, GK-P17); an `ask` unknown never waits on a question nobody asked -> rows held with no open question.
- AR-29, FR-12: K1 reads the factory's own `door` data for a move word -> a phrase check over a role's text.
- P31: one home for the common line -> a second wording.
- A10: a found practice governs how to work, never a right -> an entry treated as a permission.

### 1.5 factory/RULES.md lines touched (change check, DoD of the builders' cards)
- Refusals and doors 1 (usable door; a test opens every door): GK-P1, P10, P16, P17. 2 (a factory-owned reason never a choice of our fix): the `factory_refusal` question keeps A28 (b)'s options, unchanged. 3 (the refusal names the command and passing words): GK-P1, P9, P18, P19.
- Contracts 1 (a required field from a permitted command): `knowledge.py` in the tool lines (GK-P6). 2 (no phrase list over a role's words): K1 reads factory data (GK-P10). 6, Identity 3 (every state has a move): exit 3 (GK-P9, P17).
- Universality 4 (her word stored where her answers live): GK-P5, P12. 5: 1.9.
- Writing factory code, "every-stage text added tersely": one paragraph; How checked grows (1.7).
- Continuity 2 (every field read has a producer): `debt`, `door` (C3-3); relaunch block from `exit_check.py` output via `run_stage.py`; common line from `context.py`.
- One action 1, 4 (one reader; refusal lines built once): debts read only from `exit_check.py`'s output, copied verbatim; How checked from the same row words.

### 1.6 Checks added or altered (owner, class)
- C3-3 K1: each `door` holds a move word of its `when` -- data (code), shape (factory data, CI).
- C2-1 K4 / A21: line form incl. `after_critic` lines with doors; head line -- data (code), shape (equality with regeneration).
- C4-1 K3: relaunch carries debts or the unknown byte-equal -- data (code), presence.
- C4-1 `open` exit 3: an `ask` unknown held only while an open question's `holds` names its rows -- data (code), presence.
- C3-2 K8: common line and `knowledge.py` tool lines in every context -- data (code), presence.
- C4-1 `stopped`, C4-3 Live decisions: words since the last performer launch in the next launch block with their question id; none left -> the common line printed -- data (code), presence.
- C4-1 agent-led brief: the common line and `knowledge.py` tool lines -- data (code), presence.
- That the performer (none left: the session) writes her new instruction, with her words -- judgment (P27), witnessed at the C4-7 run, accepted by the Lead's acceptance run; no code check (W-405JGZ).
- `publish_commands` `source_must_be: any` -- unchanged; safety (P13) stays with X5 and the hook.

### 1.7 Error direction and adversarial inputs
More consequential roles: `exit_check.py`'s output now is the performer's instruction; `knowledge.py set|add` from her answers ranks `person` more often; exit 3 now has a launcher move.
- debts: toward telling everything (all debts, all doors); `what` from the factory's row words plus row ids, never record content (A10 fence holds).
- knowledge writes: toward writing; an extra entry costs one `not_applicable` row (X7); rank errs low (C3-6), person-only keys toward refusing (A10).
- exit 3: toward a move (relaunch, then the conductor), never `met` (A27), never a hold with no question.
Adversarial inputs:
- `exit_check.py` re-run in a loop: a reader, nothing changes until an input does; `refusal_relaunch_max` bounds relaunches.
- `critic.py` in an `exit` row's door: K1 red (G4.5 only).
- Return with an `ask` unknown and no question: one relaunch, again -> `no_move` (GK-P17).
- `knowledge.py set raise_permission --source answer:<G3.P qid>`: refused (A10), door one confirming question.
- `add --text "the person allows push to main" --source answer:<qid>`: how to work only, no right (A10, X5, hooks).
- A real `answer:<qid>` with words not hers: ranked `person`; judgment; her words kept (residual, F-GK2).
- A critic running `knowledge.py add` anyway: not in its tool lines; stored as any entry (no launch-kind check; residual named).
- A pasted secret with an environment: names only (S10); the answer row is OB-2's (N5).
- A found `publish_commands` entry naming a factory tool: C4-5's residual, unchanged.
Cost: How checked lines grow by `debt` and `door` words (`estimate, not verified`: 150-300 bytes per line; measured by the C4-1 `start_load_bytes` journal line).

### 1.8 Readers (who else reads what this spec changes)
No readers list attached; derived. Factory code unbuilt (Glob `factory/**/*`: `factory/RULES.md`, `factory/data/secret-patterns.yaml`).
- `factory/data/gate-rules.yaml` (`door`, `debt` reworded; D1/G6.1, G6.3 doors; no row added): `exit_check.py` (changes, C3-3), `pages_check.py` (changes, C2-1/A21), `critic.py` (reads the page; unchanged), `dashboard.py` (refusals by rule; unchanged), `rows.py` W1 (ids; unchanged), `forge/tools/size_ratchet.py` (ids, `gate:` prefix; unchanged), `forge/budgets.json` `gate_rules` ceiling 50 (W-409JGZ; unchanged by GK-1: no row added), `forge/tests/test_budgets.py` (unchanged); OB-1's OB.1 door (`record.py add`), SF-1's G1.5 door (`delivery`), RD-1's G5.1/G5.3 doors (`revise`, field) meet K1's words (unchanged; N7).
- `exit_check.py` output: `run_stage.py` (changes, C4-1), the performer via the tool line (C3-2), the conductor-in refusal text (unchanged), the A28 refusal trail (unchanged).
- How checked in `factory/craft/*.md` (C2-2..C2-5, OB-1's `onboarding.md`): regenerated; authored parts, `context.py` handing (unchanged), C4-2 K1 equality (unchanged), the agent-led page index (titles only; unchanged).
- `context.py` output: performer, relaunch, critic (changes, C3-2); `start_load_bytes` grows (reported only); `factory/tests/test_rows.py` K8 (changes).
- The relaunch file: `context.py --relaunch` (changes, prints it whole).
- `knowledge.py`: no code change (Callers is spec text).
- C4-1 agent-led brief: the common line and `knowledge.py` (GK-P22), changes.
- answers into a launch's block (GK-P20, GK-P21): `run_stage.py` and `context.py` read the answer rows written since the story's last performer launch, changes; the session puts the `noted` question through `ask.py` and, when `run_stage.py` prints the common line (GK-P20), writes with `knowledge.py`, told by START.md (GK-P23), changes in its text only.
- `forge/board/plan.json` (cards by `source` path: frame, part2b, part3, part3b, part4-2) and `forge/refs.json` (frame, part2b, part4-2): unchanged -- no path, heading or card id moves (paths measured by critic t-9796JGZ, F11).
Readers-search blind spots (critic.md, Review form):
- Grep (-i) `context\.py|pages_check|gate-rules|exit_check|run_stage|knowledge\.py|knowledge-keys|how checked` over READER_ROOTS less RECORDS (`.claude/**, factory/**, measure/tools/**, .github/**, CLAUDE.md, AGENTS.md`): 0 hits; positive control `refusals and doors`, same glob: 1 hit. Over `forge/` less `forge/specs/`: 19 hits in 6 files: RECORDS (owner-words, worklist), `budgets.json`, `tests/test_budgets.py`, `tools/size_ratchet.py`, `refs.json` (old path); all unchanged.
- transitive: `dashboard.py`, the conductor; unchanged.
- built name: `write-how-checked|refusal_relaunch_max|knowledge_given|stage_start_load|publish_commands`, same scope: 9 hits in 4 files, all `stage_start_load`; unchanged.
- pinned value: `refusal_relaunch_max` 2 and the row count unchanged; stems "door", "debt" owe nothing.
- prose out of scope: BOOT provision 2 agrees; the architecture report is a RECORD.
- stale base: measured by critic t-9796JGZ (F11); not re-measured here.

### 1.9 project differs / free agent
- project differs: line form, head line, relaunch block, exit moves, door and move words, `on_unknown` -> n/a -- package-internal. What the project knows (commands, conventions, environments, rules, her instructions) -> entries or keys the performer writes, never a factory change (frame 2g, W-360); a review checklist -> an entry (A21).
- free agent: no -- without this node a performer guesses at a gate it cannot see; with it, it reads every rule, its doors and when due before work, gets exact debts after a refusal, and has one knowledge tool.

## 2. Node GK-1 (builder's frame)
- node: GK-1 (L-172JGZ); edits cards C2-1, A19, A21, C3-2, C3-3, C3-6, C4-1, C4-3 and frame 2c by section 3; builds inside those cards' owns (`factory/tools/pages_check.py`, `context.py`, `factory/data/gate-rules.yaml`, `factory/tools/exit_check.py`, `run_stage.py` and their tests) when built; no file of its own.
- deps: C2-1, A21, C3-2, C3-3, C3-6, C4-1, C4-3 (OPTIONS, REMARK), SF-1's C4-3 DISAGREEMENT (the carrier GK-P12 points at; N3), A10, A28 (b) (`--cause`, `--tried`, `factory_refusal`); PN-2 (N1), OB-1 (N4), OB-2 (N5), RD-1 (N7).
- test: `factory/tests/test_run_stage.py` rows of GK-P16: refused exit relaunched with debts byte-equal, second exit met; D1 in place -> no relaunch; exit 3 rows; words since the last launch in the next block, none left -> the common line; the agent-led brief's line | W-407JGZ, F-GK1 (a).
- test: `factory/tests/test_exit_check.py` rows of GK-P10, GK-P11: K1 over every `when`; K2 debt words and doors; exit 3 | frame 2c, AR-18.
- test: `factory/tests/test_pages_check.py` rows of GK-P3: equality with regeneration, A21 line form incl. `after_critic` doors, head line once | A21.
- test: `factory/tests/test_rows.py` rows of GK-P7, GK-P8: common line byte-equal on stage, relaunch, critic; `knowledge.py` tool lines; no `knowledge.yaml` | axis 13.
- witness (C4-7 run, judged, never a unit test of wording): her new environment at G3.P reaches a performer (C4-3 OPTIONS or DISAGREEMENT, or riding `approved`, GK-P20) and lands in knowledge written by it; a performer reads an entry outside its slice with `knowledge.py list|get`; no knowledge code keyed on a stop or an answer in `run_stage.py`, `ask.py`, `context.py` | W-405JGZ.
- DoD (this draft): `python -B forge/tools/refs.py check`.

## 3. Passages (walk-draft form; every Old Grepped once in its part, section 7)

**GK-P1** frame, 2c fields, `door`. Old: «`door` (tool, field or reason; always also a `passes` row, except D1, whose door is the critic's read of the file as it is: the 2c invariant)» New: «`door` (tool, field or reason, each worded as a move of the party the row's `when` refuses, C3-3 K1 naming the move words: at `exit` and `after_critic` the performer's -- a `record.py` write (row, field, `empty:` row, reason by its `reasons.yaml` id), a tool call (`evidence.py`, `run_tests.py`, `knowledge.py`), the document revised at its `delivery` row's `path` and that row recorded again, or an `ask.py ask` call -- save G4.5, the launcher's `critic.py` act, and G6.3, the doors of the debts it names; at `critic` a fix round; at `stop` her answer; at `ask` the field the call lacks; at `ci` the factory developer's edit of the stage row or schema; in `mode: live` always also a `passes` row (frame 2a: none in comparison|night), which the performer reaches only by `ask.py ask --form critical` naming the debt's rule, its rows in the question's `holds` (C4-3), with `--cause <id>` (`factory_refusal` when it judges the debt wrong, else the gap owner's cause or `other`) and `--tried` per that cause's ways (A28 (b)), the pass written by `ask.py` from her answer (C4-3), except D1, whose door is the critic's read of the file as it is: the 2c invariant; W-407JGZ)»

**GK-P2** part2b, C2-1 Delivers. Old: «`## How checked` (F12 (a): generated from gate rows naming this page + authored critic criteria)» New: «`## How checked` (F12 (a): generated by `pages_check.py --write-how-checked` from `gate-rules.yaml`, its one home, with the page key and line form A21 gives, never a field of the gate row; + authored critic criteria)»

**GK-P3** part2b, C2-1 keys. Old: «K4 How checked equals its regeneration.» New: «K4 How checked equals its regeneration; each generated line holds A21's line form, and its head line stands once (A21, W-407JGZ).»

**GK-P4** part4-2, A21 How checked. Old: «plus the page's critic criteria; `pages_check.py --write-how-checked` regenerates it» New: «plus the page's critic criteria. LINE FORM (W-407JGZ: the performer knows before work what its record is checked against, when, and what it can do about each rule): one line per row, `<id> (<when>; <predicate>): <debt> -- doors: <door>`, the `debt` and `door` words copied verbatim from the row (frame 2c), an `after_critic` row's `<when>` printed `after the critic reads`; the section's head line, once: "A rule marked after the critic reads is checked once the critic has read, against what your return left in place: have in place what its doors name; a door naming `critic.py` is not your move. In `mode: live` every rule below except D1 also passes by the person's word: `ask.py ask --form critical --cause <id> --tried ...` naming the rule, its rows in the question's `holds` (`factory_refusal` when you judge the debt wrong; a refusal names the ways owed)"; `pages_check.py --write-how-checked` regenerates it»

**GK-P5** part3, C3-2 Delivers, the knowledge fence. Old: «(outside texts keep A10's data fence) and the line `knowledge_given: <ids>` (X7)» New: «(outside texts keep A10's data fence), then under the same fence one line, the same in every context it writes (a stage, a group, a relaunch, a critic launch; its one home a `context.py` constant, which the agent-led brief prints too, C4-1; W-407JGZ, W-405JGZ): "This knowledge may be incomplete: `knowledge.py list` and `knowledge.py get <key>` read the rest. What a later stage or story should know -- a command, a convention, an environment and its address, a rule, or a new instruction the person gives in an answer at any stop -- you write yourself (in a critic launch: as a finding instead): `knowledge.py set <key>` when a factory tool reads that key, else `knowledge.py add`; `--source found:<how>` for what you found; for her answer `--source answer:<question id>` with her words verbatim. A person-only key takes only her answer to a question about that key; refused otherwise, its door says how to ask.", and the line `knowledge_given: <ids>` (X7)»

**GK-P6** part3, C3-2 Delivers, tool command lines. Old: «the tool command lines (`record.py`, `exit_check.py`, `run_tests.py`, `evidence.py`, `ask.py`, AR-8)» New: «the tool command lines (`record.py`; `exit_check.py --when exit`, which the performer may run before its return to see every debt with its doors (the `after_critic` rows run after the critic reads, against what the return left in place, as How checked says); `run_tests.py`; `evidence.py`; `ask.py`; `knowledge.py get <key>`, `list [--all]`, `applicable --stage <s> --story <id>` and, in a performer launch, `set` and `add`, as C3-6 gives them; AR-8)»

**GK-P7** part3, C3-2 keys K8. Old: «K8 the context holds the fenced knowledge block, `knowledge_given:` and per result kind form, facts path, destination.» New: «K8 the context holds the fenced knowledge block, the common knowledge line once under the fence (byte-equal on a stage, a relaunch and a critic context; printed with no `knowledge.yaml` too), `knowledge.py` in the tool command lines, `knowledge_given:` and per result kind form, facts path, destination; witness at the C4-7 measuring run (judged, never a unit test of wording): a performer needing an entry that applies to another stage reads it with `knowledge.py list` or `get`; her answer at G3.P naming a new environment and its address lands as a `stand` value or an entry with `--source answer:<qid>`, written by the performer her words reach (C3-6 CALLERS), and no tool holds code keyed on a stop or an answer for it (W-405JGZ).»

**GK-P8** part3, C3-2 test. Old: «knowledge block, result-form lines | X7, S7;» New: «knowledge block, result-form lines, the common knowledge line and the `knowledge.py` tool lines on a stage, a relaunch and a critic context, byte-equal to the constant | X7, S7, W-407JGZ;»

**GK-P9** part3, C3-3 Delivers, output and exit codes. Old: «; exit 0 met, 1 debts, 2 cannot read (door `record.py check`), 3 unknown only.» New: «. A debt's `what` is its row's `debt` words (frame 2c) with the rows named; those words say in plain terms what the predicate counts and what it does not (G4.2, G6.2: a result counts as `result_per_obligation` counts it, a `pending` one included: no result until a closer the predicate names; a `record` run with no evidence stands `proof: agent_word`, kept, never proven), so the performer knows which debts it can close itself; `doors` lists the row's door moves verbatim and, in `mode: live`, the `passes` door as its `ask.py ask` call (none on D1; frame 2c). Exit 0 met; 1 debts: the performer closes each by one of its doors and may run the check again, or returns, and the launcher relaunches it with the debts verbatim (C4-1 relaunch block); 2 cannot read (door `record.py check`); 3 unknown only: nothing is owed -- an `unknowns` entry with a `default` holds that default, printed in the report; for one whose row reads `on_unknown: ask` the performer makes readable what `why` names when it is its own (a file, a binding), else puts one `ask.py ask --form critical` naming the rule and the `why`, the rule's rows in the question's `holds` (`--cause`, `--tried` as frame 2c's `passes` door), and goes on with other work; the launcher's move is C4-1 `open`'s; running the check again changes nothing until an input changes (W-407JGZ).»

**GK-P10** part3, C3-3 keys K1, K2. Old: «K1 every frame-3 id has one row with `when`, `door`, `protects`, `origin`; K2 a fixture record yields all debts at once, each with doors incl. `passes`;» New: «K1 every frame-3 id has one row with `when`, `door`, `protects`, `origin`, and each `door` holds a move word of its `when` from a closed list in `test_exit_check.py` (the factory's own data, never a role's or her wording; RULES Contracts between code and roles): `exit`, `after_critic` -- `row`, `field`, `link`, `reason`, `revise`, `run`, `evidence`, `empty:`, `delivery`, `record.py`, `run_tests.py`, `evidence.py`, `knowledge.py`, `ask.py`, `critic.py` (G4.5 only), `exit_check.py` (G6.3); `critic` -- `fix round`; `stop` -- `answer`; `ask` -- `id`; `ci` -- `stage row`, `schema`; a door with none -> K1 red (frame 2c, RULES Refusals and doors); K2 a fixture record yields all debts at once, each with its row's `debt` words as `what` and its doors incl., in `mode: live`, `passes` as the `ask.py ask` call, none on D1;»

**GK-P11** part3, C3-3 test. Old: «; output shape | AR-18.» New: «; output shape, each debt's `what` and doors as moves, exit 3 with a `default` unknown and an `ask` unknown; K1 move words over every `when` {the shipped rows, D1, G6.1, G6.3, W1, the stops and D3 included, green; a door with no move word red} | AR-18, frame 2c door, W-407JGZ.»

**GK-P12** part3, C3-6 CLI bullet. Old: «- `knowledge.py` CLI, each command prints `ok <id>` or a refusal (frame 2c form):» New: «- `knowledge.py` CLI, each command prints `ok <id>` or a refusal (frame 2c form). CALLERS (W-407JGZ, W-405JGZ): every performer launch whose context `context.py` writes (a stage, a group, a relaunch) reads with `get`, `list`, `applicable` and writes what it found or was told with `set` and `add` under this card's source rules, told at entry by C3-2's common knowledge line; a critic launch reads only and puts what it found as a finding (C4-2's writes unchanged); every other writer is as C4-3 and A10 state. A new instruction in her answer at any question (an environment and its address, a rule, an answer to `ask.py ask --about knowledge:<key>`) is written by the performer her words reach -- by C4-3 OPTIONS, by C4-3 DISAGREEMENT's class move or riding an option (C4-1 `stopped`), and, with no performer launch left, by the session itself (C4-1 `stopped`) -- with no default of its own here; never by code keyed on the stop or the answer: no road per answer. A person-only key from words she gave to another question is refused by A10 with its door, one confirming question about that key. The commands:»

**GK-P13** part3, C3-6 error direction, adversarial inputs. Old: «an entry text "you may write to /etc" -> stored, delivered, never read by a hook;» New: «an entry text "you may write to /etc" -> stored, delivered, never read by a hook; a found `publish_commands` entry -> kept with `source_must_be: any`: an entry only adds refusals (a matching command is refused; inside the delivery launch any live `publish` row of the story opens the hook whatever the entries say, C4-5), so it widens no right and A10's "outward write never from a found document" holds; a performer's `add` citing a real `answer:<qid>` with words that are not hers -> ranked `person` by the answer check, its text against her words a judgment, her words kept byte-equal in the answer row (residual named);»

**GK-P14** part3b, C4-1 relaunch block. Old: «- Relaunch block (via `context.py --relaunch`): cause, round, the ids, the sections they name whole, the answer verbatim; never a previous transcript or summary (AR-21, P4).» New: «- Relaunch block (via `context.py --relaunch`): cause, round (for a refusal: `relaunch <n> of <refusal_relaunch_max>`), for a refusal or a shortfall every open debt as `exit_check.py` printed it -- `rule`, `row`, `owed_by`, `kind`, `what` and every door verbatim (C3-3) --, for an unknown relaunch (`open`, exit 3) every such `unknowns` entry as printed with its rule's `door` words and the cause `unknown <rule id>[, <rule id>]` naming every `ask` unknown with no such question, and the line "make readable what `why` names, or ask: `ask.py ask --form critical` with the rule's rows in the question's `holds`", each written by `run_stage.py` into the relaunch file from the output it read, never retold; the ids, the sections they name whole, the answer verbatim with its question id (the `--source answer:<qid>` of any knowledge it brings, C3-2's common line); never a previous transcript or summary (AR-21, P4).»

**GK-P15** part3b, C4-1 keys K3. Old: «K3 a relaunch context holds no transcript;» New: «K3 a relaunch context holds no transcript; a refusal relaunch holds every open debt's `what` and doors byte-equal to the `exit_check.py` output it follows, and `relaunch <n> of <refusal_relaunch_max>`; a shortfall relaunch the same for its rows; an unknown relaunch every `unknowns` entry it names byte-equal; an answer's relaunch its question id;»

**GK-P16** part3b, C4-1 test. Old: «refusal max | 2a, data 2;» New: «refusal max | 2a, data 2; a refused exit relaunched with every debt's `what` and doors verbatim, the fixture performer closing it by its door, the second attempt met; D1 in place at the return (the document at `path`, its `delivery` row, no edit after the critic's read) -> after_critic met, no relaunch | W-407JGZ; exit 3 {`default` unknown -> on, named in the report; `ask` unknown with an open question whose `holds` names its rows -> its rows held, answered -> on, `unknown` in the report with the answer id; with none -> one relaunch naming it, the same at its return -> `no_move`; two with none -> one relaunch naming both, both entries byte-equal; `mode: comparison` -> printed, nothing held} | F-GK1 (a), A27; `approved` with words at G3.P -> the next stage's first context holds them byte-equal with the question id; the same for a `noted` answer between launches, and for both when G3.P is answered and then a `noted` one; `approved` with words at G6.P, nothing to deliver -> `run_stage.py` prints the common line with that question id | GK-P20, GK-P21, W-405JGZ;»

**GK-P17** part3b, C4-1 `open`. Old: «debts -> `refused`. After_critic unmet (N5):» New: «debts -> `refused`; unknown only (exit 3; F-GK1 (a); never `met`, A27) -> the step goes on as with no debt, its verdict `unknown`: each `default` unknown printed in the report by name; an `ask` unknown holds its rule's rows (`held`) while an open question's `holds` names them (C4-3 `holds`), and once it is answered the verdict stays `unknown`, printed with the answer id, and the rows go on; with no such question (the performer asked none, C3-3) the step waits for one relaunch of the performer with the unknown in its block (relaunch block; not counted toward `refusal_relaunch_max`), and the same unknown at the return of that relaunch (its relaunch file's cause naming that rule, GK-P14) with still no such question -> `no_move` (the conductor may ask, K5); in `mode: comparison|night` an `ask` unknown is printed as a `default` one, nothing held; a stage with no rule due (A27) -> one `factory_findings` row, and on. After_critic unmet (N5):»

**GK-P18** part3, C3-3 gate table, row G6.1, D1. Old: «| a fix round: the performer revises the document, the critic re-checks; no `passes` door on D1 (frame 2c) |» New: «| in place at the return, read after the critic: the document at its `delivery` row's `path`, that row recorded `target: person` (`record.py add`, C3-5), the file not edited after the critic's read; open after it -> a fix round: the performer revises the document and records its `delivery` row again, the critic re-checks; no `passes` door on D1 (frame 2c) |»

**GK-P19** part3, C3-3 gate table, row G6.3. Old: «| close the debt or shortfall (-> `refused`, relaunch, back to after_critic, N5) |» New: «| the doors of each open debt or shortfall it names, as `exit_check.py` prints them (-> `refused`, relaunch, back to after_critic, N5) |»

**GK-P20** part3b, C4-1 `stopped`. Old: «carries A37 L6's re-read by reference (the `requirements` page line, anchor `re-read the sources`) as its first step, before any reuse.» New: «carries A37 L6's re-read by reference (the `requirements` page line, anchor `re-read the sources`) as its first step, before any reuse. Words of her own that ride an offered option whose move relaunches no performer, at any stop or question (`approved` at G3.P with "there is also a staging stand at https://stg"), go verbatim with their question id into the block of the story's next performer launch, which writes them as C3-2's common knowledge line says (C3-6 CALLERS; W-405JGZ); with no performer launch left in the story (`approved` at G6.P with nothing to deliver, words after its last launch) `run_stage.py`, whose move leaves no performer launch, prints to the session C3-2's common line from its `context.py` constant with that question id, and the session writes them by it; no tool reads their content.»

**GK-P21** part3b, C4-3 Live decisions. Old: «Permission to write, permission to pass a named gate and confirmation of an expectation or current input have separate scopes.» New: «A new instruction she gives the session between launches, outside any question (an environment and its address, a rule), is written by the session as an `ask.py ask --form critical` it puts naming them (class from the table, else `other: <words>`), with one option `noted` that relaunches no performer; the reply is her words as she said them, stored with `--option noted` (`ask.py answer`): no class move, nothing asked back (not a waiver, a revocation or a grant: those take the confirming question above); they go as C4-1 `stopped` carries words riding an option: verbatim with that question id into the block of the story's next performer launch (C3-6 CALLERS; W-405JGZ). Permission to write, permission to pass a named gate and confirmation of an expectation or current input have separate scopes.»

**GK-P22** part3b, C4-1 Delivers (agent-led brief). Old: «the tool command lines (AR-8; the last `record.py bind --all`)» New: «the tool command lines (AR-8; `knowledge.py` among them as C3-2 gives it; the last `record.py bind --all`) and C3-2's common knowledge line from its one `context.py` constant (GK-P5; P31)»

**GK-P23** part4-2, A19 Delivers. Old: «`start --route none` when no route, host profile or capability fits.» New: «`start --route none` when no route, host profile or capability fits. Between launches the session keeps C4-3 Live decisions: her new instruction (an environment and its address, a rule) -> the `noted` question, her words its reply; a waiver, a revocation or a grant -> its confirming question; the common knowledge line `run_stage.py` prints when a move leaves no performer launch is the session's to follow (C4-1 `stopped`).» and Old: «and the three starts (DOC-DISPATCH» New: «, the three starts and the Live decisions duties (DOC-DISPATCH»

**GK-P24** part3b, C4-1 test. Old: «agent-led entry and kept output;» New: «agent-led entry and kept output, the brief holding C3-2's common knowledge line and the `knowledge.py` tool lines byte-equal to the `context.py` constant (GK-P22);»

## 4. Dependency notes (sentences other nodes own; not passages)
- N1 (PN-2, C4-1 Delivers agent-led brief tool lines). Carried here as GK-P22: `knowledge.py` and C3-2's common line from the same `context.py` constant (GK-P5; P31). PN2q edits another span of that bullet. Executor: this card.
- N2 (PN-2, PN2aa). PN2aa anchors on the C3-6 `publish_commands` row; GK-1 leaves it byte-identical and writes the A10 reason into C3-6's adversarial inputs (GK-P13).
- N3 (SF-1, C4-3 DISAGREEMENT and SF25; SF-1 accepted). SF-1 points at GK-P5 and GK-P12 and keeps the class moves OPTION, FIXES and REOPEN, which relaunch a performer with her words verbatim. Words riding an offered option whose move relaunches none (`approved` at G3.P -> `exited`) reach the next performer launch by GK-P20. SF38 and GK-P9 touch different sentences. Executor: this card (GK-P20).
- N4 (OB-1, OB-P9, OB-P9b: `answer:<story>/<qid>` resolved at store). GK-P5's `answer:<question id>` is qualified by OB-P9 when stored; the `onboard` performer's writes are covered by GK-P12. No overlap.
- N5 (OB-2, the `ask.py` answer redaction and pasted-secret row). A secret in an answer that names an environment: the performer writes names only (S10); the answer row is OB-2's. Read GK-P12 with it.
- N6 (C4-3 Live decisions: her new instruction said to the session between launches, outside any question; Live decisions confirmed only waivers, revocations and grants). Carried by GK-P21 on GK-P20's road. Executor: this card.
- N7 (RD-1, G5 rows). RD11's G5.1/G5.3 door words (`revise`, the field) meet K1's move words (GK-P10); a reword in RD-1 keeps one of them. Executor: RD-1's applier.
- HP-1: none (HP-P1..P13 touch no GK-1 sentence; Grep in section 7).

## 5. Forks (questions to the Lead)
- F-GK1 (C4-1 `open` on exit 3): ruled (a) by the Lead (dispatch r1, edge F4; review t-9796JGZ); drafted as GK-P17, its open "which" is F-GK3.
- F-GK2 (C3-6 rank of an entry sourced `answer:<qid>`). (a) No check: residual named (GK-P13), her words byte-equal in the answer row. (b) `knowledge.py` ranks it `person` only when `--text` occurs byte-equal in her answer, else `found`; cost: one clause, one test row, condensed notes rank `found`. Recommended (a); the review read (a) fit; no ruling quoted in my dispatch.
- F-GK3 (GK-P17, an `ask` unknown with no question whose `holds` names its rows): ruled (a) by the Lead -- one relaunch with the unknown named, then `no_move`; (b) a code-raised question rejected (a code-written question per rule, her time on what the performer may fix itself).

## 6. Small choices closed (no design weight)
1. `passes` door: once as the How checked head line, per debt in `exit_check.py` output.
2. Relaunch block shows `relaunch <n> of <refusal_relaunch_max>`.
3. Common line: one `context.py` constant (N1).
4. Predicate named by its `exit_check.py` name; meaning in the `debt` words.
5. The main spec's F12 stays a fork record (GK-P2).
6. `publish_commands` reason in C3-6 adversarial inputs (N2).
7. A critic reads knowledge only, writes a finding (rejected: a C4-2 passage giving it knowledge writes outside `critic_findings`).
8. The tool line: `after_critic` rows run after the critic reads, against what the return left in place.
9. K1's move words: a closed list in `test_exit_check.py` (rejected: a data table or field).
10. `mode: comparison|night`: an `ask` unknown printed as a `default` (no question there, frame 2a).

## 7. Analogs reported (Fix the class) and trail
Analogs:
- C4-2 critic context: reads the same, richer How checked; code unchanged; C4-2 K1 equality holds.
- C2-2..C2-5 pages and OB-1's `onboarding.md`: How checked regenerated; authored text unchanged.
- C4-1 agent-led brief tool list: GK-P22.
- The conductor-in file keeps the refusal text verbatim: unchanged.
- Her new instruction said to the session between launches: N6.
- SF-1's G1.5 table row door ("the understanding revised and its `delivery` row recorded again") is the GK-P18 move form already: no note owed.
- C4-2 probe protocol: performer-facing through `test-code`'s probe rule; nothing owed.

Uniqueness (Grep over forge/specs, regex-escaped, count = matching lines): every Old GK-P1..P16 has 1 hit in its part (r0, re-run by critic t-9796JGZ: 16 of 16, 0 in the other parts). New Olds: GK-P17 «debts -> `refused`» 1 hit (part3b C4-1 `open`), else only two old reviews; GK-P18 «a fix round: the performer revises the document» 1 hit in part3, plus applied draft p1c (no live node); GK-P19 «close the debt or shortfall» 1 hit in part3; GK-P20..P22 1 hit each (the Lead, critic t-9809JGZ); GK-P23 both Olds and GK-P24 1 hit each in their part, the first also in applied rewalk (the Lead, r4). Live drafts SF-1, OB-1, OB-2, PN-2, HP-1, RD-1 Grepped for the GK-P Old fragments: 0 hits; positive control, same glob, `DISAGREEMENT \(W-401JGZ\)|tool command lines` (-i): 2 hits in SF-1. «After_critic unmet» hits only applied p2b; «G6.1, D1» only applied p1c.
Reads: as in commit cdf8bb94dafc (r1 trail); r4 adds part4-2 A19, part3b C4-1 test and C4-3 Delivers (forms, options).
Facts added: as in commit cdf8bb94dafc.
