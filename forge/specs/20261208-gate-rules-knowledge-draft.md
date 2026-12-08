# GK-1: the executor knows its exit rules before work and how to read and add project knowledge (designer draft r0, t-9789JGZ, 08.12.2026)

source: node GK-1 (L-172JGZ); owner's words W-407JGZ and W-405JGZ (forge/owner-words.yaml, read by id); scout digests t-9786JGZ (gate rules) and t-9787JGZ (knowledge use) in forge/specs/recon/. Light factory: one general sentence over per-case machinery; no new tool, no new gate row, no new key.
handoff: this file, whole. Passages in section 3, one per line, walk-draft form.
designer: forge/specs/20261208-gate-rules-knowledge-draft.md (this draft, on the Lead's acceptance)
manifest-skip: readers list attached by the Lead -- none was attached to the brief; derived here by Grep (section 1.8), the dispatch.py `context_lines` run is the Lead's (no shell here)
manifest-skip: DoD run `python -B forge/tools/refs.py check` -- no Bash in this role; Grep checks stand in (trail), the Lead runs the DoD

## 1. Scope, contradictions, variety walk, invariants

### 1.1 What closes which finding
| finding (scout) | closed by |
|---|---|
| gates Q1: How checked has no page key, states no predicates or doors | GK-P2 (page key stated: the stage rows, A21), GK-P4 (line form: id, when, predicate, debt words, doors), GK-P3 (key) |
| gates Q2: relaunch passes ids, not debt text | GK-P14, GK-P15, GK-P16 |
| gates Q2: `passes` door names no performer move | GK-P1 (frame 2c door field: every door a move, `passes` reached by `ask.py ask`), GK-P4 head line, GK-P10 |
| gates Q3: exit 3 has no move; after_critic rows unreachable before the critic | GK-P9 (performer's move on exit 3), GK-P4 (after-critic mark), GK-P6 (`--when after_critic` is the launcher's); the launcher's move on exit 3: fork F-GK1 |
| gates Q4 (a) ids not text | GK-P14 |
| gates Q4 (b) `result_per_obligation` branches only in card text | GK-P9 (the row's `debt` words say what counts and what does not, so the page line carries it) |
| gates Q4 (c) D1 door "a fix round" | D1 is `after_critic`: its line carries the mark (GK-P4); its door already names the performer's act ("the performer revises the document"), unchanged |
| gates Q4 (d) X5 door not usable | GK-P1 (the door is the `ask.py ask` call; for X5 that is C4-3's `outward_permission` question), GK-P10 K1 |
| knowledge Q1: `knowledge.py` missing from the tool lines | GK-P6, GK-P8; agent-led brief: dependency note N1 (PN-2) |
| knowledge Q2: who may add | GK-P12 (Callers) |
| knowledge Q3: no common instruction | GK-P5 (one line under the C3-2 fence, one home), GK-P7 |
| knowledge Q4: the person's new instruction at a stop; caller after an answer unnamed | GK-P5, GK-P12, GK-P14 (answer verbatim with its question id) |
| knowledge: `publish_commands` `any` vs A10 | judged: kept `any`, reason written (GK-P13); the row itself is PN-2's anchor (N2) |

`refusal_relaunch_max` unchanged (data, 2). No new gate row, tool, key or field.

### 1.2 Contradictions noticed in the brief and its carriers
- Brief "How checked has no page key" vs A21 (part 4-2), which already generates How checked from the stage rows (each stage whose `craft` set holds the page, its `exit` and `after_critic` columns) plus X1-X7. Answer: the page key is the stage rows, never a gate-row field; C2-1's stale phrase "gate rows naming this page" is the defect and is rewritten to point at A21 (GK-P2); no field is added to frame 2c.
- Brief "door `passes` names no performer move" vs C4-3 "`ask.py` is the only writer of `passes`". Answer: the performer never writes a pass; its move is the `ask.py ask --form critical` call naming the debt; her answer writes the pass (GK-P1).
- Brief "one common instruction in the C3-2 fence, said once for every stage" vs the agent-led path, whose brief `run_stage.py` prints without a `context.py` file (C4-1, owned by PN-2). Answer: the line's one home is a `context.py` constant; the agent-led brief prints the same constant (dependency note N1). Another text there would be a second road.
- Brief "`publish_commands` source `any` vs A10: never from a found document". A10's second half governs RIGHTS (a write root, outward write, secret...). Per C4-5 a `publish_commands` entry only adds refusals: a matching command is refused, and inside the delivery launch any live `publish` row opens the hook whatever the entries say. So an entry opens nothing, and `any` stands (ruling В). The reason was in no card (only p2c F4), so it is written into C3-6 (GK-P13). The row text is PN-2's PN2aa anchor and is left byte-identical.
- Brief "exit 3 has a named move" vs C4-1 `open`, which names moves for met and debts only, and A27 ("a stage with no rule due -> `unknown`, exit 3, never `met`"). Answer: the performer's move goes in C3-3 (GK-P9, this node's seam). The launcher's move is a design choice in C4-1 `open`, outside GK-1's seams, so it is fork F-GK1.
- W-405JGZ ("the agent adds a new environment itself") vs A10 (a person-only key or field only from her answer to a question about that key). Answer: no conflict and no road. A non-person value (an address, a command, a rule) is written by the performer from her answer. A person-only one (`stand.account`, `secret_names`) is refused by A10 with its existing door: one confirming question. SF-1's SF34 already says so for variants.
- Brief "after_critic rows marked as not met before the critic" vs G6.2: G6.2 is an `exit` row at `report`, but a `pending` result counts only after the critic's `revise` at G4. Answer: G6.2 keeps `exit`; what it counts is said in its `debt` words (GK-P9), so the line tells the performer what it cannot close itself.

### 1.3 Variety walk (frame section 1 axes)
- axis 1: variety: none -- no language is read; doors name factory tools, which are command names (D-40).
- axis 2: variety: none -- no surface is read.
- axis 3: held by role -- a run debt's door names `run_tests.py run|record` with the project's own command; no runner form is read.
- axis 4: variety: none.
- axis 5: held by role -- a source route the performer finds or is told is written by it into knowledge (GK-P5); no code reads it.
- axis 6: variety: none -- destinations untouched; `publish_commands` keeps its meaning, reason written (GK-P13).
- axis 7: touched -- the person's new environment and its address at any stop: written by the performer into key `stand` (A9 variants: SF-1) or as an entry, `--source answer:<qid>`; account and secret names stay person-only (A10 door). Unknown value -> the performer judges what it is; no code reads the answer.
- axis 8: touched -- on the agent-led path (no `context.py` launch) the same line and tool lines come through the brief (N1, PN-2). How checked reaches the agent through the craft pages that brief names (PN2q).
- axis 9: touched -- at any stop her answer may bring a new instruction; it is written by the performer that receives it. No stop-specific code. The `passes` door is reached through `ask.py`.
- axis 10: variety: none -- package text English; her words verbatim in entries (frame 2g).
- axis 11: variety: none -- per-group debts go into the relaunch block as `exit_check.py` gives them (N1 group scope unchanged).
- axis 12: variety: none.
- axis 13: held by key -- no `knowledge.yaml` -> `list` and `get` print defaults with `absent_means`; the common line is printed all the same.

### 1.4 Frame invariants touched (how kept -> what shows it broken)
- AR-8, W-353: `context.py` hands the commands (now `knowledge.py` too) and forbids nothing -> a performer searching the package for how to read knowledge.
- AR-9, P15, P13: every refusal names a door the refused party has; the person's word passes any gate but D1 -> a door naming an act the performer cannot make (a bare "`passes`" or "a `permissions` row").
- AR-10: every check is in the stage's page before work, now with its predicate, debt words and doors -> a debt the page never stated in words.
- AR-18: one `exit_check.py` output shape. Only the content of `what` and `doors` is defined; no field is added -> a second refusal format.
- AR-21, P4: the debts reach the relaunch verbatim from the tool output, never retold -> a relaunch block that summarises the refusal.
- AR-14: knowledge has one writer, `knowledge.py`. Callers are named, no second writer is added -> a stop-specific writer of `knowledge.yaml`.
- AR-25, AR-27: exit 3 gets a performer move. The launcher's move is F-GK1 -> a state with no move.
- AR-29, FR-12: K1 checks the factory's own `door` data for a tool or `ask.py` token (shape of package data, never a person's or role's wording) -> a phrase check over a role's text.
- P31: one home for the common line, read by every context and the agent-led brief -> a second wording of it.
- A10 line: a found practice governs how to work, never a right -> a `publish_commands` entry or a performer-written entry treated as a permission.

### 1.5 factory/RULES.md lines touched (change check, DoD of the builders' cards)
- Refusals and doors, line 1 ("a door the refused party can use ... a test opens every door a refusal names"): GK-P1, GK-P10 (K1); GK-P16 opens the door in a test.
- Refusals and doors, line 3 ("the refusal names that command and the words that pass it"): GK-P1, GK-P9.
- Contracts between code and roles, line 1 (a field a contract requires from a role is emitted by a command in its permitted set): `knowledge.py` joins the tool lines (GK-P6).
- Contracts between code and roles, line 6 (every state of the other side has a move): exit 3 (GK-P9; F-GK1).
- Universality, line 4 (the person's word about a form is stored where her answers live and followed from then on): her new instruction is written into knowledge by the performer (GK-P5, GK-P12).
- Universality, line 5: `project differs:` and `free agent:` answered (1.9).
- Writing factory code, "text a factory run reads at every stage ... added tersely": the common line is one paragraph; How checked grows (cost in 1.7).
- Continuity, line 2 (every field read has a producer): How checked reads gate-rules `debt` and `door` (producer C3-3); the relaunch block reads `exit_check.py` output (producer C3-3, written into the relaunch file by `run_stage.py`, C4-1); the common line's producer is `context.py` (C3-2).
- One action, one way, line 1: the debts are read only from `exit_check.py`'s one output, passed through verbatim; no second parser.

### 1.6 Checks added or altered (owner, class)
- C3-3 K1: each gate row's `door` names a move -- data (code), shape (the factory's own data, at CI).
- C2-1 K4 / A21: each How checked line carries id, `when`, predicate, debt words, doors; the after-critic mark; the head line -- data (code), shape (equality with regeneration).
- C4-1 K3: a refusal relaunch carries every debt's `what` and doors byte-equal -- data (code), presence.
- C3-2 K8: the common line and the `knowledge.py` tool lines in every context -- data (code), presence.
- That the performer writes her new instruction into knowledge, and with her words -- judgment (the performer, P27). It is witnessed at the C4-7 measuring run and accepted by the Lead's acceptance run; no code check (W-405JGZ: no road per answer).
- `publish_commands` `source_must_be: any` -- unchanged; class safety (P13) stays with X5 and the hook, the reason written.

### 1.7 Error direction and adversarial inputs
Existing functions in a more consequential role: `exit_check.py`'s output now reaches the performer verbatim as its instruction (advice), and `knowledge.py set|add` from her answers, by performers, now ranks `person` more often. Directions:
- debts: toward telling everything at once (all debts, all doors; never a subset). `what` is built from the factory's own row words plus row ids, never from record content. So no outside text enters the instruction through it, and the sections stay under A10's data fence.
- knowledge writes: toward writing. A missed instruction loses her word silently; an extra entry costs one `not_applicable` outcome row per stage (X7). Rank still errs toward the lower rank (C3-6: plain words rank `found`), and person-only keys err toward refusing (A10).
- exit 3: toward going on with the unknown named, never toward `met` (A27).
Adversarial inputs:
- A performer re-running `exit_check.py` in a loop: it is a reader and changes nothing until an input changes (GK-P9 says so). `refusal_relaunch_max` bounds the relaunches.
- A door naming `critic.py` at an `exit` row: K1 red. Only `after_critic`/`critic` rows may name the launcher's or critic's act, said as not the performer's.
- `knowledge.py set raise_permission --source answer:<the G3.P approve qid>`: refused (A10: the question is not about that key), door: one confirming question.
- `add --text "the person allows push to main" --source answer:<qid>`: an entry for how to work; it grants no right (A10, X5, hooks).
- A performer citing a real `answer:<qid>` with words that are not hers: ranked `person` by the answer check; text vs words is judgment, and the answer row keeps her words byte-equal (residual named; F-GK2).
- Her answer pasting a secret value as part of an environment: the performer writes names only (S10). The answer row itself is OB-2's pasted-secret row (N5).
- A found `publish_commands` entry naming a factory tool (`run_tests.py`): the residual C4-5 already names (PN-1 1.5), unchanged.
Cost: How checked lines grow by the `debt` and `door` words; a context holding several pages repeats X1-X7 per page as A21 already does (`estimate, not verified`: about 150-300 bytes per line, gate-rules.yaml unbuilt; the C4-1 `start_load_bytes` journal line measures it).

### 1.8 Readers (who else reads what this spec changes)
The Lead attached no readers list. Derived here; factory code is unbuilt (Glob `factory/**/*`: 2 files, `factory/RULES.md` and `factory/data/secret-patterns.yaml`).
- `factory/data/gate-rules.yaml` (`door`, `debt` words reworded; no row added): `exit_check.py` (changes in stream C3-3), `pages_check.py` How checked (changes, C2-1/A21), `critic.py` (reads the same page; code unchanged), `dashboard.py` (counts refusals by rule; unchanged), `rows.py` W1 (ids; unchanged), `forge/tools/size_ratchet.py` (ids only, `gate:` prefix; unchanged), `forge/budgets.json` `gate_rules` ceiling 45 rows (unchanged: no row added), `forge/tests/test_budgets.py` fixtures (unchanged); OB-1's OB.1 row (its door "write its outcome row (`record.py add`)" already meets K1; unchanged).
- `exit_check.py` output: `run_stage.py` (writes the debts into the relaunch file; changes in stream C4-1), the performer through the tool line (C3-2), the conductor-in file's refusal text verbatim (unchanged), the A28 refusal trail in the journal (unchanged).
- How checked in `factory/craft/*.md` (C2-2..C2-5 and OB-1's `onboarding.md`): regenerated by `pages_check.py`; authored parts unchanged; `context.py` hands pages whole (unchanged); `critic.py` context (C4-2 K1 equality unchanged); the agent-led page index reads titles only (unchanged).
- `context.py` output: the performer, a relaunch, a critic launch (same line, changes in stream C3-2); `start_load_bytes` grows (AR-11; F9 `null` -> reported only, no comparison); `factory/tests/test_rows.py` K8 (changes).
- The relaunch file `run_stage.py` writes: `context.py --relaunch` (changes, C3-2 prints it whole).
- `knowledge.py`: no code change (Callers is spec text); readers unchanged.
- C4-1 agent-led brief: changes in PN-2's stream (N1).
Readers-search blind spots (critic.md, Review form):
- Grep (-i) `context\.py|pages_check|gate-rules|exit_check|run_stage|knowledge\.py|knowledge-keys|how checked` over READER_ROOTS less RECORDS (`.claude/**, factory/**, measure/tools/**, .github/**, CLAUDE.md, AGENTS.md`): 0 hits. Positive control, same glob, `refusals and doors`: 1 hit. Over `forge/` less `forge/specs/`: 19 hits in 6 files. Two are RECORDS (owner-words, worklist). The rest are `budgets.json` (gate_rules ceiling), `tests/test_budgets.py` (fixtures), `tools/size_ratchet.py` (ids) and `refs.json` (an unrelated old path). All unchanged.
- transitive readers: `dashboard.py` (refusals from the journal) and the conductor (the refusal text); both unchanged.
- built name: `write-how-checked|refusal_relaunch_max|knowledge_given|stage_start_load|publish_commands`, same scope: 9 hits in 4 files, all `stage_start_load`; unchanged.
- pinned value: `refusal_relaunch_max` 2 and the gate row count are unchanged. Short stems "door" and "debt" owe nothing.
- prose out of scope: BOOT provision 2 agrees and is unchanged. The architecture report is a RECORD.
- stale base: `base <sha8> is origin/main: unknown` -- no shell.

### 1.9 project differs / free agent
- project differs: How checked line form, the head line, the relaunch block, exit codes and door wording -> n/a -- package-internal. What the project knows (commands, conventions, environments and addresses, rules, her new instructions) -> entries or keys the performer writes, found (`found:<how>`) or from her answer, never a factory change (frame 2g, W-360). A project's own review checklist -> an entry (A21, unchanged). The common line's wording -> n/a -- package-internal.
- free agent: no -- a free agent knows what it is aiming at and keeps its own notes. Without this node a performer would guess at a gate it cannot see and lose its notes between launches, worse than the free agent. With it, the performer reads every rule with its doors before work, gets the exact debts and moves after a refusal, and has one tool to read more and keep what it learns.

## 2. Node GK-1 (builder's frame)
- node: GK-1 (L-172JGZ); edits cards C2-1, A21, C3-2, C3-3, C3-6, C4-1 and frame 2c by the passages of section 3; builds inside those cards' owns (`factory/tools/pages_check.py`, `factory/tools/context.py`, `factory/data/gate-rules.yaml`, `factory/tools/exit_check.py`, `factory/tools/run_stage.py` and their tests) when they are built; no file of its own.
- deps: C2-1, A21, C3-2, C3-3, C3-6, C4-1, C4-3 (OPTIONS, REMARK), A10, A28 (b) (`factory_refusal`); PN-2 (N1), SF-1 (N3), OB-1 (N4).
- test: `factory/tests/test_run_stage.py` row: a refused exit relaunched with every debt's `what` and doors byte-equal to the `exit_check.py` output, `relaunch 1 of 2`; the fixture performer closes the debt by its door; the second exit is met; the third identical refusal still goes to `no_move` | W-407JGZ, C4-1 K2, K3.
- test: `factory/tests/test_pages_check.py` rows: How checked equals its regeneration; each line holds id, `when`, predicate, `debt` words and doors; an `after_critic` line its mark; the head line once; a page of a stage with G3.5 added regenerates with it | A21, W-407JGZ.
- test: `factory/tests/test_exit_check.py` rows: K1 a row whose door names no move -> red; K2 debts with `what` = the row's debt words and its rows, doors incl. the `passes` `ask.py ask` call, none on D1; exit 3 with a `default` unknown and an `ask` unknown | frame 2c, AR-18.
- test: `factory/tests/test_rows.py` rows: the common knowledge line once under the fence, byte-equal on a stage, a relaunch and a critic context; `knowledge.py` in the tool command lines; no `knowledge.yaml` -> the line still printed | W-407JGZ, axis 13.
- witness (C4-7 run, judged, never a unit test of wording): a performer reads an entry outside its slice with `knowledge.py list|get`; her new environment at G3.P lands in knowledge written by the performer that received her answer; a review finds no knowledge code keyed on a stop or an answer in `run_stage.py`, `ask.py` or `context.py` | W-405JGZ.
- DoD (this draft): `python -B forge/tools/refs.py check`.

## 3. Passages (walk-draft form; every Old Grepped once in its part, section 7)

**GK-P1** frame, 2c fields, `door`. Old: «`door` (tool, field or reason; always also a `passes` row, except D1, whose door is the critic's read of the file as it is: the 2c invariant)» New: «`door` (tool, field or reason, each worded as a move: one the performer makes itself -- the `record.py` write of the row, field, `empty:` row or reason (by its `reasons.yaml` id), or the tool call (`evidence.py`, `run_tests.py`, `knowledge.py`) -- or the `ask.py ask` call that reaches the person; at a `when: after_critic|critic` row whose only act is the launcher's or the critic's (G4.5) the door names that act and says none is the performer's; always also a `passes` row, which the performer reaches only by `ask.py ask --form critical` naming the debt's rule and rows, its cause the gap's owner (A28 (b); `factory_refusal` when it judges the debt wrong), the pass written by `ask.py` from her answer (C4-3), except D1, whose door is the critic's read of the file as it is: the 2c invariant; W-407JGZ)»

**GK-P2** part2b, C2-1 Delivers. Old: «`## How checked` (F12 (a): generated from gate rows naming this page + authored critic criteria)» New: «`## How checked` (F12 (a), A21: generated by `pages_check.py --write-how-checked` from `gate-rules.yaml`, its one home; the page key is the stage rows -- every rule in the `exit` or `after_critic` column of each stage whose `craft` set holds this page, plus X1-X7 on every page -- never a field of the gate row; each line in A21's line form; + authored critic criteria)»

**GK-P3** part2b, C2-1 keys. Old: «K4 How checked equals its regeneration.» New: «K4 How checked equals its regeneration; each generated line holds its row's id, `when`, predicate, `debt` words and every door verbatim, an `after_critic` line its mark, and the section's head line names the `passes` door once (A21, W-407JGZ).»

**GK-P4** part4-2, A21 How checked. Old: «plus the page's critic criteria; `pages_check.py --write-how-checked` regenerates it» New: «plus the page's critic criteria. LINE FORM (W-407JGZ: the performer knows before work what its record is checked against and what it can do about each rule): one line per row, `<id> (<when>; <predicate>): <debt> -- doors: <door>`, the `debt` and `door` words copied verbatim from the row (frame 2c: plain words, each door a move); an `after_critic` row reads `<id> (after the critic; <predicate>): <debt> -- not met before the critic reads; nothing to chase before it: an open one comes back in a relaunch block with its doors`; the section's head line, once: "Every rule below except D1 also passes by the person's word: `ask.py ask --form critical` naming the rule and the rows (frame 2c)"; `pages_check.py --write-how-checked` regenerates it»

**GK-P5** part3, C3-2 Delivers, the knowledge fence. Old: «(outside texts keep A10's data fence) and the line `knowledge_given: <ids>` (X7)» New: «(outside texts keep A10's data fence), then under the same fence one line, the same in every context it writes (a stage, a group, a relaunch, a critic launch; its one home a `context.py` constant, which the agent-led brief prints too, C4-1; W-407JGZ, W-405JGZ): "This knowledge may be incomplete: `knowledge.py list` and `knowledge.py get <key>` read the rest. What a later stage or story should know -- a command, a convention, an environment and its address, a rule, or a new instruction the person gives in an answer at any stop -- you write yourself: `knowledge.py set <key>` when a factory tool reads that key, else `knowledge.py add`; `--source found:<how>` for what you found; for her answer `--source answer:<question id>` with her words verbatim. A person-only key takes only her answer to a question about that key; refused otherwise, its door says how to ask.", and the line `knowledge_given: <ids>` (X7)»

**GK-P6** part3, C3-2 Delivers, tool command lines. Old: «the tool command lines (`record.py`, `exit_check.py`, `run_tests.py`, `evidence.py`, `ask.py`, AR-8)» New: «the tool command lines (`record.py`; `exit_check.py --when exit`, which the performer may run before its return to see every debt with its doors, `--when after_critic` being the launcher's, after the critic; `run_tests.py`; `evidence.py`; `ask.py`; `knowledge.py get <key>`, `list [--all]`, `applicable --stage <s> --story <id>`, `set` and `add` as C3-6 gives them; AR-8)»

**GK-P7** part3, C3-2 keys K8. Old: «K8 the context holds the fenced knowledge block, `knowledge_given:` and per result kind form, facts path, destination.» New: «K8 the context holds the fenced knowledge block, the common knowledge line once under the fence (byte-equal on a stage, a relaunch and a critic context; printed with no `knowledge.yaml` too), `knowledge.py` in the tool command lines, `knowledge_given:` and per result kind form, facts path, destination; witness at the C4-7 measuring run (judged, never a unit test of wording): a performer needing an entry that applies to another stage reads it with `knowledge.py list` or `get`; her answer at G3.P naming a new environment and its address lands as a `stand` value or an entry with `--source answer:<qid>`, written by the performer that received it, and no tool holds code keyed on a stop or an answer for it (W-405JGZ).»

**GK-P8** part3, C3-2 test. Old: «knowledge block, result-form lines | X7, S7;» New: «knowledge block, result-form lines, the common knowledge line and the `knowledge.py` tool lines on a stage, a relaunch and a critic context | X7, S7, W-407JGZ;»

**GK-P9** part3, C3-3 Delivers, output and exit codes. Old: «; exit 0 met, 1 debts, 2 cannot read (door `record.py check`), 3 unknown only.» New: «. A debt's `what` is its row's `debt` words (frame 2c) with the rows named; those words say in plain terms what the predicate counts and what it does not (G4.2, G6.2: a `pending` result counts only once the critic's `revise` or her trusted answer closes it; a `record` run with no evidence stands `proof: agent_word`, kept, never proven), so the performer knows which debts it can close itself; `doors` lists the row's door moves verbatim and the `passes` door as its `ask.py ask` call (none on D1; frame 2c). Exit 0 met; 1 debts: the performer closes each by one of its doors and may run the check again, or returns, and the launcher relaunches it with the debts verbatim (C4-1 relaunch block); 2 cannot read (door `record.py check`); 3 unknown only: nothing is owed -- an `unknowns` entry with a `default` holds that default, printed in the report; for one whose row reads `on_unknown: ask` the performer makes readable what `why` names when it is its own (a file, a binding), else puts one `ask.py ask --form critical` naming the rule and the `why`, and goes on with other work; running the check again changes nothing until an input changes (W-407JGZ).»

**GK-P10** part3, C3-3 keys K1, K2. Old: «K1 every frame-3 id has one row with `when`, `door`, `protects`, `origin`; K2 a fixture record yields all debts at once, each with doors incl. `passes`;» New: «K1 every frame-3 id has one row with `when`, `door`, `protects`, `origin`, and each `door` names a move (a `record.py`, `evidence.py`, `run_tests.py` or `knowledge.py` call, a reason id, or an `ask.py ask` call; at an `after_critic` or `critic` row the launcher's or the critic's act, said as none of the performer's) -- a door with none -> K1 red (frame 2c, RULES Refusals and doors); K2 a fixture record yields all debts at once, each with its row's `debt` words as `what` and its doors incl. `passes` as the `ask.py ask` call, none on D1;»

**GK-P11** part3, C3-3 test. Old: «; output shape | AR-18.» New: «; output shape, each debt's `what` and doors as moves, exit 3 with a `default` unknown and an `ask` unknown | AR-18, frame 2c door, W-407JGZ.»

**GK-P12** part3, C3-6 CLI bullet. Old: «- `knowledge.py` CLI, each command prints `ok <id>` or a refusal (frame 2c form):» New: «- `knowledge.py` CLI, each command prints `ok <id>` or a refusal (frame 2c form). CALLERS (W-407JGZ, W-405JGZ): every launch whose context `context.py` writes (a stage performer, its relaunch, a critic) reads with `get`, `list`, `applicable` and writes what it found or was told with `set` and `add` under the source rules of this card, told at entry by C3-2's common knowledge line; the conductor runs no command (C4-1); `ask.py` writes only the rows its fixed options state (`stops_waived`, `accept_always`, C4-3); `run_stage.py`'s approval move writes the `sets_keys` keys (A10). After an answer -- one to `ask.py ask --about knowledge:<key>`, or any answer bringing a new instruction (an environment and its address, a rule) -- the `set` or `add` is made by the performer that receives the answer verbatim: its executor; with none named, the asking stage's performer relaunched with it (C4-3 OPTIONS; a remark reaches its executor the same way, C4-3); never by code keyed on the stop or the answer: no road per answer. A person-only key from words she gave to another question is refused by A10 with its door, one confirming question about that key. The commands:»

**GK-P13** part3, C3-6 error direction, adversarial inputs. Old: «an entry text "you may write to /etc" -> stored, delivered, never read by a hook;» New: «an entry text "you may write to /etc" -> stored, delivered, never read by a hook; a found `publish_commands` entry -> kept with `source_must_be: any`: an entry only adds refusals (a matching command is refused; inside the delivery launch any live `publish` row of the story opens the hook whatever the entries say, C4-5), so it widens no right and A10's "outward write never from a found document" holds; a performer's `add` citing a real `answer:<qid>` with words that are not hers -> ranked `person` by the answer check, its text against her words a judgment, her words kept byte-equal in the answer row (residual named);»

**GK-P14** part3b, C4-1 relaunch block. Old: «- Relaunch block (via `context.py --relaunch`): cause, round, the ids, the sections they name whole, the answer verbatim; never a previous transcript or summary (AR-21, P4).» New: «- Relaunch block (via `context.py --relaunch`): cause, round (for a refusal: `relaunch <n> of <refusal_relaunch_max>`), for a refusal or a shortfall every open debt as `exit_check.py` printed it -- `rule`, `row`, `owed_by`, `kind`, `what` and every door verbatim (C3-3), written by `run_stage.py` into the relaunch file from the output it read, never retold --, the ids, the sections they name whole, the answer verbatim with its question id (the `--source answer:<qid>` of any knowledge it brings, C3-2's common line); never a previous transcript or summary (AR-21, P4).»

**GK-P15** part3b, C4-1 keys K3. Old: «K3 a relaunch context holds no transcript;» New: «K3 a relaunch context holds no transcript; a refusal relaunch holds every open debt's `what` and doors byte-equal to the `exit_check.py` output it follows, and `relaunch <n> of 2`; a shortfall relaunch the same for its rows; an answer's relaunch its question id;»

**GK-P16** part3b, C4-1 test. Old: «refusal max | 2a, data 2;» New: «refusal max | 2a, data 2; a refused exit relaunched with every debt's `what` and doors verbatim, the fixture performer closing it by its door, the second attempt met | W-407JGZ;»

## 4. Dependency notes (sentences other nodes own; not passages)
- N1 (PN-2, C4-1 Delivers agent-led brief, "the tool command lines (AR-8; the last `record.py bind --all`)"). PN-2 owns the brief's tool list. That list should gain `knowledge.py` (read and write, C3-6) and print C3-2's common knowledge line from the same `context.py` constant (GK-P5; one home, P31). PN2q edits another span of that bullet, with no overlap. Executor: PN-2's fix round, or its applier.
- N2 (PN-2, PN2aa). PN2aa anchors on the C3-6 `publish_commands` row. GK-1 leaves that row byte-identical and writes the A10 reason into C3-6's adversarial inputs instead (GK-P13).
- N3 (SF-1, SF25 and SF34: an environment "at any stop" is a knowledge write by the relaunched performer; a person-only field takes A10's question). This agrees with GK-P5 and GK-P12. Under W-405JGZ, SF-1's fix round cuts its own wording of that rule to a pointer at C3-2's common line and C3-6 Callers, so the rule stands once. SF38 (`result_per_obligation` variant clause) and GK-P9 (debt words) touch different sentences. Executor: SF-1's fix round.
- N4 (OB-1, OB-P9 and OB-P9b: `answer:<story>/<qid>` resolved at store). GK-P5's line says `answer:<question id>`, which OB-P9 qualifies when stored, so no change is needed. The `onboard` performer writing from her answers is covered by Callers (GK-P12). No overlap.
- N5 (OB-2, the `ask.py` pasted-secret row). A secret value in an answer that also names an environment: the performer writes names only (S10), and the answer row is OB-2's. Read GK-P12 with it.
- HP-1: none (HP-P1..P13 touch no GK-1 sentence; Grep in section 7).

## 5. Forks (questions to the Lead)
- F-GK1 (C4-1 `open`: the launcher's move on `exit_check.py` exit 3, unknown only; C4-1 names moves for met and debts only, and A27 says never `met`). (a) Exit 3 -> the step goes on as with no debt and its verdict stays `unknown`. Each `default` unknown is printed in the report by name. An `ask` unknown holds its rule's rows (C4-1 `held`) until the question the performer asked (GK-P9) is answered; other work goes on. A stage with no rule due (A27) writes one `factory_findings` row and goes on. Cost: one clause in C4-1 `open` plus a K row in `test_run_stage.py`. (b) Exit 3 -> the conductor seam (`no_move`). Cost: a conductor launch for every unknown, for what the data already says (`on_unknown`). (c) Leave C4-1 silent: a state with no move (AR-25), which the critic would raise. Recommended (a), RULES Continuity line 5: an unknown takes its declared default, or asks, never a pass. Executor: GK-1 widened to C4-1 `open` (one passage), or the node the Lead names.
- F-GK2 (C3-6 rank of an entry sourced `answer:<qid>`). Frame 2g says the entry's `text` is her words verbatim; nothing checks it. (a) No check: the residual is named (GK-P13), her words stay byte-equal in the answer row, and the critic and person read them. The light factory never hinders the agent. (b) `knowledge.py` ranks such an entry `person` only when its `--text` occurs byte-equal in that answer's words, else `found`, named: a presence check, erring toward the lower rank. Cost: one clause and one test row in C3-6, plus every condensed note of her words (an address picked out of a sentence) ranking `found`. Recommended (a): rank matters only where entries disagree, and (b) would push performers to paste whole answers.

## 6. Small choices closed (no design weight)
1. The `passes` door is printed once as the How checked head line, and per debt in `exit_check.py` output (a relaunch block copies each debt whole).
2. The relaunch block shows `relaunch <n> of <refusal_relaunch_max>`, so the performer knows when the next refusal goes to `no_move`.
3. The common line's one home is a `context.py` constant (C3-2 owns `context.py`). The agent-led brief prints the same constant (N1).
4. A predicate is named by its `exit_check.py` name. Its plain meaning is the row's `debt` words, with no separate glossary (one home: gate-rules.yaml).
5. The main spec's F12 text is a fork record and stays. A21 supersedes it; only C2-1's stale phrase is rewritten (GK-P2).
6. The `publish_commands` reason goes in C3-6's adversarial inputs, not in the row (N2).
7. A critic launch gets the same common line and may write what it found. This adds no right, and it is the one text for every context (no second wording for critics).
8. The tool line says `--when after_critic` is the launcher's, so the performer never chases those rows before the critic.

## 7. Analogs reported (Fix the class) and trail
Analogs:
- C4-2 critic context: it reads the same How checked, now richer. Code unchanged; C4-2 K1 equality holds (sibling, no passage).
- C2-2..C2-5 pages and OB-1's `onboarding.md`: How checked regenerated; authored text unchanged.
- C4-1 agent-led brief tool list: PN-2 (N1).
- The conductor-in file keeps the refusal text verbatim: unchanged; the performer now gets the debts too.
- Her new instruction said to the session between launches, outside any question, has no carrier: C4-3 Live decisions confirms only waivers, revocations and grants. This sits in the C4-3 / SF-1 zone and is not drafted here (W-405JGZ: no road per answer). The Lead may weigh one sentence for it in SF-1's fix round.
- The C4-2 probe protocol is performer-facing through `test-code`'s probe rule (C2-4 "the probe rule once in test-code"), so nothing is owed.

Uniqueness (Grep over forge/specs, regex-escaped, count = matching lines): every Old GK-P1..P16 has 1 hit in its part. Other hits are applied spec-walk drafts with no live node: p1a (GK-P1), p1c (GK-P5, P7, P8), p1b (GK-P12, P13). The `publish_commands` row also hits PN2aa (live, PN-2), so it is not used as an Old (N2). Positive control: the same greps found those hits. Live drafts Grepped for the touched sentences and their passage headers: SF-1, OB-1, PN-1, PN-2, HP-1. Only PN2aa overlaps.
Reads: both digests; W-405JGZ, W-407JGZ; part3 C3-2, C3-3, C3-6; part3b C4-1..C4-3, C4-5 Delivers; part2b C2-1..C2-5; frame 1, 2b..2g, F12; part4-2 A10, A21; part8 A28; part7 A27 (Grep); factory/RULES.md; L-172JGZ; dispatch.py READER_ROOTS; critic.md readers line; refs.py patterns.
Facts added, measured above: `knowledge.py` is in neither tool-line list (Grep `command lines?`: C3-2, C4-1 only); exit 3 = unknown only (C3-3, A27); `factory_refusal` (A28 (b)); `publish_commands` only refuses (C4-5); factory code unbuilt (Glob).
