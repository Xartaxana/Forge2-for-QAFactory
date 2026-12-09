# Gate journal readers draft: launch facts and touched paths reach a gate through one reader, never the journal (L-192JGZ; D-41) -- designer t-9858JGZ (09.12.2026), r0

## Head

- designer: this file. manifest-skip: builder `test:` table -- spec passages; one test line per passage in section 3, each naming its card's test row. manifest-skip: readers list -- none attached to the brief; own Grep in section 5.
- owns: this file. Apply: the Lead edits frame (GJR-1..GJR-5), part3 (C3-1: GJR-6..GJR-9; C3-3: GJR-10..GJR-16; C3-4: GJR-17..GJR-21; C3-6: GJR-22), part3b (C4-1: GJR-23..GJR-26; C4-2: GJR-27..GJR-29; C4-4: GJR-30; C4-5: GJR-31..GJR-33), part4-2 (A16: GJR-34, GJR-35), part6 (A26: GJR-36). Factory streams, owns as each card lists them (no widen): C3-1 (`record-schema.yaml`, `record.py`, `test_record.py`), C3-3 (`exit_check.py`, `test_exit_check.py`), C3-4 with A16 (`world.py`, `test_world.py`), C4-1 (`run_stage.py`, `test_run_stage.py`), C4-2 (`critic.py`, `test_critic.py`), C4-5 (`factory/hooks/`, `test_hooks.py`). C3-6, C4-4 and A26 change text only: their tools do what they do today, the reading moves into `exit_check.py`.
- Base and order: the parts as read in the working tree on 09.12 (no shell, no git). Each Old was found exactly once in its part by Grep (f1). Each New keeps its Old's words, so the passages apply in any order among themselves.
- Seam with the X5 draft (`forge/specs/20261209-x5-record-reader-draft.md`, XR1-XR20): the same carrier form -- a section with one tool writer through a `record.py` library function, never revised or staled, not required. Every Old here is disjoint from every XR Old, so both drafts apply in either order. GJR-1 sits before `exits`, XR1 after `delivery`. GJR-2 sits after the reason verdict, XR2 after permission. GJR-3 sits before the mode sentence, XR3 after the critic sentence. GJR-6 sits before `group_checks`, XR6 before it. GJR-14's Old is the tail of XR13's Old and both keep it, so the C3-3 keys read K17, K18, K19 or K17, K19, K18 by apply order (cosmetic). No passage touches X5's path-write moment, C4-1 open/waiting, the route-none brief line or the Relaunch block.
- Passages are written for the recommended option of each fork (Q1 (a), Q2 (a)). Another ruling of Q1 rewrites GJR-4, GJR-17..GJR-21, GJR-31..GJR-35; of Q2, GJR-2, GJR-6, GJR-23, GJR-27..GJR-29.
- Fix the class: the brief's five sites (S1-S4, S10), plus two more of the same class that I found: A16's `test-diff` reads observe events (G5.4), and A26's X7 scope edge reads `docs_given`. Both are fixed here (GJR-34..GJR-36). Launcher moves are in section 4.
- Lead rulings (09.12.2026, the owner may cancel): Q1 (a), Q2 (a); Q3: S14 joins this node (re-walk 2 Q7 the same), drafted in the fix round.

### facts (claim | where read)

| # | claim | where read |
|---|---|---|
| f1 | each of the 36 Olds: one hit in its part (frame 5, part3 17, part3b 11, part4-2 2, part6 1) | Grep with the Old escaped, `-o`; each returned its line |
| f2 | critic launches are started by `critic.py` itself ("fresh launch via `host_adapter` with the launch env marking a critic launch") | part3b C4-2 Delivers (Read) |
| f3 | launch kinds: `performer`, `critic`, `fix_round`, `conductor`, `explore`, `delivery`, `cases` | part4 A1 Delivers (Grep) |
| f4 | launch env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT`; journal event after `launch_line` | part3b C4-1 Delivers (Read) |
| f5 | `knowledge.py applicable` prints `knowledge_given: <ids>` "(journalled by C4-1 ...)"; `context.py` carries it (C3-2 K8) | part3 C3-6, C3-2 (Read) |
| f6 | `world.py` already reads its own measurement files under `<story>/runs/` (snapshot); A16 tests cite "plan v1.7 (world measurements)" | part3 C3-4, part4-2 A16 (Read) |
| f7 | the `launch` journal events have a measurement reader outside the factory: `measure/tools/price.py` ("Launch events of the factory story journal") | Grep, READER_ROOTS |
| f8 | frame 3: X5's `over` is `delivery` only, though X5 joins `permissions` | frame section 3 (Read) |
| f9 | `factory/` holds only `RULES.md`: no code reads any of this yet | X5 draft f15; Grep `journal` over factory/** 1 hit (RULES.md) |

### Contradictions noticed in the brief

1. "the producer (run_stage.py for launch facts ...)": a critic launch is started by `critic.py`, not `run_stage.py` (f2). The producer of a critic's row is therefore `critic.py`. Fork Q2; drafted (a).
2. "writes the fact into the record" for observe, against the fork "observe stays an input". Drafted Q1 (a): the paths go to world's own log, not the record.
3. Scope S1-S4, S10 misses two sites of the same class: A16 G5.4 (observe events) and A26 (X7 over `docs_given`). Both are fixed here.
4. Edge "a launch with no record row (crashed before the write)": the row is written before the launch line, so a launch that crashed before the write never ran. The live cases are a row whose `by` names no launch: the agent-led path, a forged env, a session run. Each is named and not counted.
5. "each Old once at HEAD": no shell, so the working tree was read. The Lead re-greps at apply.

## 1. The subject, the walk

- THE SUBJECT: five gate reads take a fact from the run journal, against D-41 (a gate reads the story record through `record.py`; the journal is run measurements, frame 2f). They are: `result_per_obligation`'s `pending` closer, `probe_per_autotest` and `rerun_per_agent_run` ("`by` matches a `critic.py` launch event"); X7 `knowledge_outcome`'s default ids ("the launch's `docs_given`"); C3-4 `diff`'s touched set, with A16 `test-diff` (observe events).
- END STATE: every launch writes one `launches` row through `record.note_launch` before its launch line. The four predicates read it through one reader, `record.launched`. The observe hook writes touched paths into world's own log through `world.py note`, and `diff` and `test-diff` read only that log. The journal events stay measurements (dashboard, A1, `price.py`, f7), and no gate reads them.
- PRODUCERS (each with its owning stream): `launches` rows <- `record.note_launch` (C3-1, GJR-6), called by `run_stage.py` (C4-1, GJR-23) and `critic.py` (C4-2, GJR-27). The reader `record.launched` <- C3-1 (GJR-6), called by `exit_check.py` (C3-3, GJR-10..GJR-13). The observe log <- `world.py note` (C3-4, GJR-18), called by `observe.py` (C4-5, GJR-31); read by `diff` (GJR-17) and `test-diff` (A16 in the C3-4 stream, GJR-34). No producer lacks an owning node.
- Invariants touched (frame section 1; `factory/RULES.md`), each with its DoD check:
  - AR-13, AR-14, P31: one writer of `launches` (`note_launch`, no CLI command). A performer `add`, `revise` or `stale` is refused. Check: C3-1 K17.
  - AR-27, AR-28: a closer with no earlier critic row is not counted. X7 with no row or no field takes its declared default. An unreadable record gives exit 2, never met. A missing, unreadable or gap-marked observe log falls to snapshot vs now, never an empty set. Check: C3-3 K19, C3-4 K5.
  - AR-29: joins are by `by`, `kind`, `stage`, `group` and `seq`, byte for byte; no wording is read. Check: C3-1 K17.
  - AR-22, AR-23: `kind`, `agent`, `role` have the readers `record.py` (`launched`) and `exit_check.py`; `knowledge_given` has the reader `exit_check.py`. The section is not required. Check: W1 (C3-2 `test_rows.py`).
  - RULES One action ("a fact with a reader function is read only through it"; "One artifact, one writer"): one reader `launched`, one writer `note_launch`, and one writer `world.py note` for the observe log. Check: C3-3 K19 (the journal-only case), C3-4 K5.
  - RULES Continuity (producer and reader in one commit): `note_launch` and `run_stage.py` and `critic.py` change together; so do `note` and `observe.py`. Check: the streams land as one apply.
  - RULES Refusals and doors: the refused `add` names the move the performer has, to start the work through `run_stage.py`. Check: C3-1 K17.
  - RULES Writing factory code (subcommand table): `world.py note` is a new verb of an existing tool. It stands on `world.py`'s row until the table exists.
- Variety walk (frame section 1): axis 8 -- `launch` unproven means the agent-led path. No launch is started there, so there are no rows: critic closers are not counted and X7 takes its default. That is the same as today, when no journal `launch` event is written on that path. `observe` unproven means no log, so snapshot vs now, as today. Axis 11 -- parallel groups: rows and logs are per stage and group, K1 kept. Axes 1-7, 9, 10, 12, 13: none -- nothing there writes or reads a launch or a touched path. narrows: none.
- Checks altered or added (owner; class): `result_per_obligation` `pending` closer (altered; data; xref); `probe_per_autotest` (altered; data; xref); `rerun_per_agent_run` (altered; data; xref); `knowledge_outcome` default ids (altered; data; presence); C3-4 touched set and A16 `test-diff` (altered; data; xref); the `record.py` writer refusal on `launches` (added; data; shape); no launch without its row (added; data; presence).
- Direction of error: each of these reads moves from advice-grade to a gate input, so each errs toward a debt. A closer counts only when a `critic` row with its `by` was written before it. X7 with no row takes the applicable set at exit. A broken observe log lists the whole stage's changes. Adversarial inputs: a performer `record.py add` of a `launches` row is refused. A forged `journal.py write --event launch` is not read; today it would count. A forged env naming a real critic's agent, written after that launch, is counted: a residual equal to today's journal match, named. A run written outside any launch (the session) is off the re-run list, as today; residual named. A hand-edited observe log line adds paths (toward a debt). A removed line is a residual equal to today's journal, named.
- project differs: section `launches`, its fields, the observe log path and `note` -> n/a -- package-internal (ruling И). Launch kinds -> A1's table, unchanged. The host -> its profile (axis 8); an unproven `launch` or `observe` keeps today's road.
- free agent: no -- a free agent records no launches. This node moves facts the factory already writes from the journal into the record and into world's own log. The only new refusals are a performer's `add` of a launch row (with a door) and a launch deferred while the record is busy past its lock wait, which the next `next` takes.
- RULES headings walked: Refusals and doors, One action, Continuity, Writing factory code (subcommand table), Measurement (the journal keeps its measurement readers), Universality (both node questions), Changing the factory (this list). Text shown to a person, Identity, Delivery: none touched.

## 2. Passages

**GJR-1** frame, 2a Sections. Old: «`unknowns`, `knowledge_writes`, `exits`» New: «`unknowns`, `knowledge_writes`, `launches`, `exits`»

**GJR-2** frame, 2a row types, after reason verdict. Old: «latest live decides; `returned` -> shortfall on its stage.» New: «latest live decides; `returned` -> shortfall on its stage. launch (section `launches`, prefix `LCH`; writer `record.note_launch` alone, called by the code that starts the launch: `run_stage.py`, and `critic.py` for a critic launch, C3-1, C4-1, C4-2): `kind` (A1's launch kind), `agent` and `role` (as the launch's env and line give them, so `<agent>:<role>` is the `by` of rows written under it), `knowledge_given` (the ids `context.py` printed, `[]` when none; absent only on a launch with no `context.py` context, the conductor's); `stage` and `group` the launch's. One row per launch, written before its launch line starts, in every mode; never revised or staled; not required, so no `empty:` row is owed. A gate reads a launch only here, through `record.launched` (C3-1), never the journal (2f, D-41).»

**GJR-3** frame, 2a ONE writer. Old: «In `mode: comparison|night` it refuses `passes` and `permissions` rows, door "stop named in the report; the gate stays". (Ruling Ж.)» New: «`launches` only through `note_launch`; an `add`, `revise` or `stale` of it is refused, door "a launch is recorded by the code that starts it: start the work through `run_stage.py`". In `mode: comparison|night` it refuses `passes` and `permissions` rows, door "stop named in the report; the gate stays". (Ruling Ж.)»

**GJR-4** frame, 2f. Old: «- ONE writer `factory/tools/journal.py`. Reader `dashboard.py`:» New: «- No reader at a gate (D-41): a gate reads a launch from its `launches` row (2a) and the paths an agent touched from world's own observe log (C3-4); the `launch`, `docs_given` and `observe` events stay measurements. ONE writer `factory/tools/journal.py`. Reader `dashboard.py`:»

**GJR-5** frame, section 3, X7 row. Old: «(the launch's docs_given list) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no list in the journal:» New: «(the `knowledge_given` list of the stage and group's latest `launches` row, 2a) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no `launches` row, or one with no `knowledge_given` field (an empty list owes nothing):»

**GJR-6** part3, C3-1 Delivers, Library. Old: «Library `group_checks(story, group)`: the one join of a check to its stage-4 group» New: «Library `note_launch(story, stage, group, kind, agent, role, knowledge_given=None)`: the one writer of section `launches` (frame 2a); callers `run_stage.py` for every launch it starts (C4-1) and `critic.py` for its own (C4-2), before the launch line; adds one row (`by` its caller; `stage` and `group` as passed, never from the caller's env) and returns its id; in every mode; busy past `record_lock_wait_s` -> busy, nothing written; absent or unreadable -> this card's exit and door, nothing written; it reads no journal. A performer `add`, `revise` or `stale` of a `launches` row -> refused, door frame 2a's. Library `launched(story, by, kind, stage=None, group=None, before=None)`: the one reader of `launches`: the id of the latest live row whose `<agent>:<role>` equals `by` byte for byte (`by` `None`: any), whose `kind` is `kind` (`performer`: any kind but `critic` and `conductor`), of that `stage` and `group` when given, written before `seq` `before` when given; else `none`; caller `exit_check.py` (C3-3). Library `group_checks(story, group)`: the one join of a check to its stage-4 group»

**GJR-7** part3, C3-1 error direction. Old: «and a probe only when its `by` matches a `critic.py` launch event in the journal (C4-6).» New: «and a probe only when `record.launched(story, by, "critic", before=<its seq>)` returns a row (a launch's own record row, which no performer can add; the journal is never read, D-41).»

**GJR-8** part3, C3-1 keys, after K15. Old: «its `revise` of a `tests` case with the file at a new `path` accepted, the superseded row's `path`, `sha256` and file unchanged (W-416JGZ).» New: «its `revise` of a `tests` case with the file at a new `path` accepted, the superseded row's `path`, `sha256` and file unchanged (W-416JGZ). K17 `note_launch` (L-192JGZ): a critic launch of `tests` group A -> one `launches` row `kind: critic` with its agent, role and `knowledge_given`; a second launch -> a second row; `knowledge_given: []` kept, distinct from a conductor row with none; `launched(story, "<agent>:<role>", "critic")` returns it; with `before` at or below its `seq`, another `by`, or kind `performer` -> `none`; `performer` never returns a `critic` or `conductor` row; a performer `add`, `revise` or `stale` of a `launches` row -> refused with its door; written in `mode: comparison`; busy past `record_lock_wait_s` -> busy, nothing written; unreadable -> exit 2, nothing written.»

**GJR-9** part3, C3-1 test. Old: «`group_checks` and `stage_groups` (K16) | frame 2a F42, L-182JGZ, L-190JGZ;» New: «`group_checks` and `stage_groups` (K16) | frame 2a F42, L-182JGZ, L-190JGZ; `note_launch` and `launched` {a row per launch, two launches two rows, `[]` against absent, `before` and `kind` narrowing, performer writes refused, busy, unreadable} (K17) | L-192JGZ, D-41;»

**GJR-10** part3, C3-3 Delivers, `result_per_obligation`. Old: «a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`)» New: «a `results` row superseding it counts only when `record.launched(story, <its by>, "critic", before=<its seq>)` returns a row (N6; C4-2's `record.py revise`; never the journal, D-41)»

**GJR-11** part3, C3-3 Delivers, `rerun_per_agent_run`. Old: «written under a performer launch needs a run whose `rerun_of` names it and whose `by` matches a `critic.py` launch event; probes and re-runs off; C4-4)» New: «written under a performer launch (`record.launched(story, <its by>, "performer", <the gate's stage>, <group>)` returns a row; none -> off the list, as a run outside any launch) needs a run whose `rerun_of` names it and for whose `by` `record.launched(..., "critic", before=<that run's seq>)` returns a row; probes and re-runs off; C4-4)»

**GJR-12** part3, C3-3 Delivers, `knowledge_outcome`. Old: «`ids` -- default the launch's `knowledge_given` list,» New: «`ids` -- default the `knowledge_given` list of the row `record.launched(story, None, "performer", <stage>, <group>)` returns (C3-1; `[]` owes nothing; no row, or the field absent -> unknown, X7's frame-3 default; never the journal, D-41),»

**GJR-13** part3, C3-3 edges. Old: «a probe with no matching `critic.py` launch event -> not counted (N6);» New: «a probe, a re-run or a `pending` closer for whose `by` `record.launched` finds no `critic` row written before it (a launch outside `run_stage.py` and `critic.py`, a forged env, the agent-led path) -> not counted, the row named as not counted (N6); the journal is never read (D-41);»

**GJR-14** part3, C3-3 keys, after K17. Old: «every obligation with tool evidence -> stage 4 met, G4.4 `n/a`, G4.5 met (S6).» New: «every obligation with tool evidence -> stage 4 met, G4.4 `n/a`, G4.5 met (S6). K19 launch facts from the record (L-192JGZ, D-41): a `pending` result revised by a row whose `by` matches LCH-3 (`kind: critic`, seq 30; the revise seq 34) -> counts; the same revise with no row for its `by`, or a row written after it -> not counted, named; a journal `launch` event of `critic.py` for that `by` and no row -> not counted (the journal is not read); two critic launches -> two rows, a probe under either counts; an agent-command run under LCH-2 (`kind: performer`, the gate's stage and group) with a re-run under LCH-3 -> G4.5 met, none -> unmet; a run whose `by` names no row -> off the re-run list; X7 with LCH-2 `knowledge_given: [KN-1]` and no outcome row -> debt; `[]` -> met; no row or the field absent -> unknown with the applicable set at exit as its default; record unreadable -> exit 2, never met.»

**GJR-15** part3, C3-3 test, `pending` set. Old: «closed by a critic-launch revise, a performer row not counted,» New: «closed by a critic-launch revise (its `launches` row before it), the same revise with no such row or a row after it not counted, a performer row not counted,»

**GJR-16** part3, C3-3 test, new row. Old: «X6 provisional | 2c, fix 1;» New: «X6 provisional | 2c, fix 1; launch facts from the record {a probe and a re-run under a `critic` row -> counted; no row, a row after it, a journal `launch` event alone -> not counted; a run under no row -> off the re-run list; X7 ids from the latest row: `[KN-1]` unanswered -> debt, `[]` -> met, no row or no field -> the default} (K19) | D-41, L-192JGZ;»

**GJR-17** part3, C3-4 Delivers, touched set. Old: «touched set = paths of the group's agent's `observe` events (journal, C4-6) when the host proves `observe` (C4-5), else snapshot vs now for the whole stage;» New: «touched set = the paths of the group's agent's lines in world's own observe log `<story>/runs/observe-<stage>-<group>.jsonl` (written only by `world.py note`, below, which the `observe` hook calls, C4-5; never the journal, D-41) when the host proves `observe` (C4-5), else snapshot vs now for the whole stage; the log absent after a launch of the group, unreadable, or beside its gap mark `observe-<stage>-<group>.gap` -> snapshot vs now for the whole stage, `why` naming it, never an empty set (AR-28);»

**GJR-18** part3, C3-4 Delivers, `note`. Old: «a root with no VCS -> compared over the paths `write` reaches when the snapshot has their copies, else `unknown: no VCS`.» New: «a root with no VCS -> compared over the paths `write` reaches when the snapshot has their copies, else `unknown: no VCS`. `world.py note --story --stage --group --agent --tool-kind --paths <json>` (caller the `observe` hook alone, C4-5): appends one line (the event's `agent`, `tool_kind`, `paths` as `host_adapter` gave them) under the lock form of C3-1 (`record_lock_wait_s`); not written (busy, unwritable) -> creates the gap mark by exclusive create, no lock, and exits 3 naming it; the log's one writer, read by `diff` and `test-diff` (A16).»

**GJR-19** part3, C3-4 deps. Old: «C4-5/C4-6 (`observe` events; fixture events until built)» New: «C4-5 (the `observe` hook calls `world.py note`; fixture log lines until built)»

**GJR-20** part3, C3-4 keys. Old: «K4 no `observe` -> one diff at stage exit after all groups.» New: «K4 no `observe` -> one diff at stage exit after all groups. K5 (L-192JGZ, D-41) the observe log names `src/a.py` for group A -> A's diff lists it; the journal holding an observe event for `src/b.py` and no log line -> not listed (the journal is not read); the log absent after a launch of A, unreadable, or its gap mark -> snapshot vs now for the stage, `why` named, never `compared` over an empty set; `note` busy past `record_lock_wait_s` -> the gap mark, exit 3.»

**GJR-21** part3, C3-4 test. Old: «battery on observe JSON (empty, broken, huge path list, non-UTF-8 path) | rule 11;» New: «battery on observe log lines (empty, broken, huge path list, non-UTF-8 path) | rule 11; observe log {lines for A only, journal events alone not read, absent after a launch, gap mark, unreadable, `note` busy} (K5) | D-41, L-192JGZ;»

**GJR-22** part3, C3-6 `applicable`. Old: «one line `knowledge_given: <ids>` (journalled by C4-1; the X7 row reading it is p1c's, S6).» New: «one line `knowledge_given: <ids>` (recorded by C4-1 on the launch's `launches` row through `record.note_launch`, C3-1, and journalled as a measurement; X7 reads the row, C3-3; S6).»

**GJR-23** part3b, C4-1 Delivers, Launch. Old: «(a delivery launch's relaunch keeps its first snapshot, `at_stop`) -> `host_adapter.launch_line(» New: «(a delivery launch's relaunch keeps its first snapshot, `at_stop`) -> `record.note_launch` (C3-1: the launch's `launches` row -- kind, agent, role, stage, group and `context.py`'s `knowledge_given:` ids, `[]` when it printed none -- so no launch runs without its row; busy past `record_lock_wait_s` -> nothing launched, printed `launch deferred: record busy`, taken again at the next `next`, and `critic.py`'s own `launch deferred` exit the same; unreadable -> nothing launched, door `record.py check`; the same call before every launch it starts, the conductor's with no `knowledge_given`) -> `host_adapter.launch_line(»

**GJR-24** part3b, C4-1 Delivers, journal event. Old: «-> journal event (C4-6; the launch's `docs_given` event carries `context.py`'s `knowledge_given:` ids, X7)» New: «-> journal event (C4-6; the launch's `docs_given` event carries the same `knowledge_given:` ids, a measurement no gate reads: X7 reads the `launches` row, C3-3, D-41)»

**GJR-25** part3b, C4-1 keys, K11. Old: «K11 `docs_given` holds the `knowledge_given:` ids.» New: «K11 the launch's `launches` row holds the `knowledge_given:` ids `context.py` printed (`[]` when none), written before its launch line runs, and the `docs_given` event the same ids; the record busy past the lock wait -> nothing launched, `launch deferred: record busy`, launched with its row at the next `next`; unreadable -> nothing launched, door `record.py check`; a conductor launch -> a row `kind: conductor` with no `knowledge_given`.»

**GJR-26** part3b, C4-1 test. Old: «`no_move` line dedupe | C4-9;» New: «`no_move` line dedupe | C4-9; launch rows (K11) {one `launches` row before each launch line, `[]` when no entry applies, busy -> deferred then launched, unreadable -> nothing launched, the conductor's row} | D-41, L-192JGZ;»

**GJR-27** part3b, C4-2 Delivers. Old: «fresh launch via `host_adapter` with the launch env marking a critic launch (N6);» New: «fresh launch via `host_adapter` with the launch env marking a critic launch (N6), its `launches` row written first by `record.note_launch` (C3-1; `kind: critic`, its agent, role, stage, group and the context's `knowledge_given:` ids; busy -> nothing launched, exit 3 `launch deferred: record busy`, taken again by `run_stage.py` at the next `next`, C4-1; unreadable -> nothing launched, door `record.py check`); that row is the one record of a critic launch a gate reads (C3-3, D-41);»

**GJR-28** part3b, C4-2 deps. Old: «C3-1 (`delivery` row, `doc_sha256`)» New: «C3-1 (`delivery` row, `doc_sha256`, `note_launch`)»

**GJR-29** part3b, C4-2 test. Old: «round count, context equality,» New: «round count, a critic launch's `launches` row written before its launch line (`kind: critic`; busy -> nothing launched, `launch deferred`), context equality,»

**GJR-30** part3b, C4-4 two roads (a). Old: «counted only when the row's `by` matches a `critic.py` launch event (C3-1 N6). On the list only runs under a performer launch of the gate's own stage and group; a `--key test` run and a run whose `by` is a `critic.py` launch (probes, re-runs) are off.» New: «counted only when `record.launched` returns a `critic` `launches` row for the row's `by` written before it (C3-1 N6; never the journal, D-41). On the list only runs under a performer launch of the gate's own stage and group (a `performer`-kind `launches` row for their `by`, C3-1); a `--key test` run and a run whose `by` is a critic launch's (probes, re-runs) are off.»

**GJR-31** part3b, C4-5 Delivers, `factory/hooks/`. Old: «`observe.py` (journal event via `journal.py`, C4-6)» New: «`observe.py` (journal event via `journal.py`, C4-6, a measurement; and the event's `agent`, `tool_kind` and `paths` as one line of world's observe log through `world.py note` (C3-4), the one carrier C3-4 and A16 read; `note` not written -> its gap mark, verdict `note`, never a block)»

**GJR-32** part3b, C4-5 deps. Old: «C3-6 (`repositories`, `secret_patterns`, `publish_commands`), C4-6;» New: «C3-6 (`repositories`, `secret_patterns`, `publish_commands`), C4-6, C3-4 (`world.py note`);»

**GJR-33** part3b, C4-5 test. Old: «probe receipt parse | frame 2e, section 8 of the host-profile plan;» New: «probe receipt parse | frame 2e, section 8 of the host-profile plan; `observe` {an after-tool event -> one observe-log line through `world.py note` and the journal event; `note` busy -> the gap mark, verdict `note`, the tool call not blocked} | D-41, L-192JGZ;»

**GJR-34** part4-2, A16 Delivers. Old: «(observe events of the reds launches; no `observe`: a snapshot at each reds launch start vs its end, C3-4)» New: «(the observe-log lines of the reds launches, C3-4, never the journal, D-41; no `observe`, or that log absent, unreadable or beside its gap mark: a snapshot at each reds launch start vs its end, C3-4)»

**GJR-35** part4-2, A16 test. Old: «`f/tests/test_world.py` row test-diff against a run snapshot» New: «`f/tests/test_world.py` row test-diff against a run snapshot {reds-launch changes from the observe log; the journal's observe events alone not read; the gap mark -> the snapshot road}»

**GJR-36** part6, A26 edges. Old: «the explore exit owes X7 over its own `docs_given`, scoped and ended like X1 (A36's text), and the `reds` exit owes X7 for its own launch's `docs_given` only» New: «the explore exit owes X7 over its own launch's `knowledge_given` (its `launches` row, C3-1, D-41), scoped and ended like X1 (A36's text), and the `reds` exit owes X7 for its own launch's `knowledge_given` only»

## 3. Tests (one line per passage, strongest first within each test file)

- GJR-10, GJR-13, GJR-14, GJR-15 -> `factory/tests/test_exit_check.py` `pending` set and row "launch facts from the record" (K19): a revise with no row, or a row after it -> not counted; journal event alone -> not counted.
- GJR-11, GJR-30, GJR-16 -> `test_exit_check.py` row "launch facts" (K19): an agent-command run under a performer row with or without a critic re-run -> G4.5 met or unmet; a run under no row -> off the list.
- GJR-7 -> `test_exit_check.py` row "launch facts" (K19): a probe under a `critic` row counted; with none, not.
- GJR-12, GJR-5, GJR-36 -> `test_exit_check.py` row "launch facts" (K19): X7 ids `[KN-1]` -> debt; `[]` -> met; no row or no field -> the default; explore and `reds` read their own launch's row.
- GJR-6, GJR-8, GJR-9 -> `factory/tests/test_record.py` row "`note_launch` and `launched`" (K17).
- GJR-3 -> `test_record.py` same row: a performer `add`, `revise`, `stale` of a `launches` row refused with its door.
- GJR-1, GJR-2 -> C3-2 `factory/tests/test_rows.py` W1 row: `launches` fields with their readers green; a reader removed -> W1 names the field.
- GJR-23, GJR-24, GJR-25, GJR-26 -> `factory/tests/test_run_stage.py` row "launch rows" (K11): a row before each launch line; busy -> deferred; unreadable -> nothing launched.
- GJR-27, GJR-28, GJR-29 -> `factory/tests/test_critic.py` row "a critic launch's `launches` row": written before the launch line; busy -> nothing launched.
- GJR-22 -> covered by the `test_run_stage.py` K11 row (the printed ids land on the row).
- GJR-17, GJR-18, GJR-19, GJR-20, GJR-21 -> `factory/tests/test_world.py` row "observe log" (K5): A's lines only; journal events alone not read; absent, gap mark, unreadable -> the snapshot road; `note` busy -> gap mark.
- GJR-34, GJR-35 -> `test_world.py` row test-diff: reds-launch changes from the log; gap mark -> the snapshot road.
- GJR-31, GJR-32, GJR-33 -> `factory/tests/test_hooks.py` row `observe`: one log line and the journal event; `note` busy -> gap mark, not blocked.
- GJR-4 -> no test of its own (a frame statement); held by the journal-only cases of K19 and K5.

## 4. Siblings: other journal reads (Grep over the parts and drafts: "launch event", "docs_given", "knowledge_given", "observe", "journal"; READER_ROOTS for the same)

| # | site | read | applied / not applicable |
|---|---|---|---|
| S1 | C3-3 `result_per_obligation` `pending` closer | journal `launch` | applied (GJR-10, GJR-15) |
| S2 | C3-3 `rerun_per_agent_run`; C4-4 two roads; G4.5 | journal `launch` | applied (GJR-11, GJR-30) |
| S3 | C3-1 error direction, C3-3 edges, `probe_per_autotest` | journal `launch` | applied (GJR-7, GJR-13) |
| S4 | X7 `knowledge_outcome` ids; frame 3 X7; C3-6 note | journal `docs_given` | applied (GJR-5, GJR-12, GJR-22) |
| S10 | C3-4 `diff` touched set (X3; X5 via A2 reads its output, unchanged) | journal `observe` | applied (GJR-17..GJR-21), Q1 |
| S11 | A16 `test-diff` (G5.4) | journal `observe` | applied (GJR-34, GJR-35): same class, found here |
| S12 | A26 edges: explore and `reds` exits owe X7 over their own `docs_given` | journal `docs_given` | applied (GJR-36): same class, found here |
| S13 | A36 X7 "the launch's own `knowledge_given:`"; part7 X7 row | names the list, not the journal | unchanged: now reads the launch's row |
| S7 | C4-1 `next` "from record + journal"; `open` "(journal: a `cases` launch with no return)" and `case_returns_max` "journaled author launches"; frame 2f attempt n "1 + the earlier `launch` events"; A29 claims; A1 cut counts | launcher moves | not applicable: D-41 governs a gate's read. They could count `launches` rows instead; that is a launcher choice, not done here |
| S14 | C4-1 `refused`: a pass matches when "its (variant, build) pairs are those journaled with the refusal it references" (frame 2a `refused` row) | journal refusal trail | a launcher move with a gate's effect (it lifts a debt): Q3 |
| S5, S6, S8 | publish and `secret_write` allows journaled; A25 `wall_s` | no gate read | not applicable (as the X5 draft's section 4) |

## 5. Readers (no list attached to the brief; own Grep; blind spots of the critic's readers-search line)

- Files changed: the frame, part3, part3b, part4-2, part6 -- all under `forge/specs/` (RECORDS). Their readers outside RECORDS:
  - `forge/board/plan.json` (part paths; the L-192JGZ title): unchanged, since no part is created or renamed.
  - `forge/refs.json` (legacy rows pinning tokens of part4-2, part6 and the frame): unchanged. No New adds a line-reference token, a plan key or a new card id. The cards cited (C3-1..C3-6, C4-1, C4-2, C4-4, C4-5, A1, A16, A26, A36) each have one heading under forge/specs, by Grep.
- Own Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`. Pattern `note_launch|launched\(|LCH-|knowledge_given|launch event|docs_given|touched set|observe-|world\.py`, case-insensitive. Hits:
  - forge/ outside RECORDS: `forge/board/plan.json` 1, `forge/tests/test_score.py` 1 (the forge's own scorer over frame 2f fields: unchanged).
  - factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md: `measure/tools/price.py` 2 (reads factory journal `launch` events for tokens: unchanged, since the events stay).
  - Positive control, same globs, `journal`: 32 hits in 9 files.
- Factory files the streams change:
  - `record-schema.yaml` (readers `record.py`, `rows.py walk` W1): changes in the C3-1 stream.
  - `record.py`: `load` and `permitted` unchanged; `note_launch` and `launched` new. Callers: `run_stage.py` and `critic.py` (C4-1 and C4-2 streams), `exit_check.py` (C3-3 stream).
  - `exit_check.py`: output shape unchanged, so `run_stage.py`, performers and `critic.py` are unchanged.
  - `world.py`: output shapes of `diff`, `touched` and `test-diff` unchanged; `note` new, caller `observe.py` (C4-5 stream).
  - `gate-rules.yaml`: unchanged (small choice 7).
  - No factory code exists yet (f9).
- Blind spots:
  - Transitive readers: the builders of C3-1, C3-3, C3-4, C4-1, C4-2, C4-5, each in its stream.
  - A built path or name: `launches`, `LCH`, `note_launch`, `launched`, `observe-<stage>-<group>`, 0 hits outside this draft (Grep above).
  - A pinned value: "matches a `critic.py` launch event", 3 hits in part3 and 1 in part3b, all replaced; "`docs_given`" in X7 sites, 3, all replaced.
  - Prose out of scope: `forge/specs/reports/20261208-factory-architecture.md` and `forge/worklist.yaml` L-192JGZ are unchanged, closed by the Lead on landing.

## 6. Forks (questions for the Lead; none decided here)

- **Q1** Where do the paths an agent touched live for X3 and G5.4?
  - (a) World's own log `<story>/runs/observe-<stage>-<group>.jsonl`, one writer `world.py note` called by the hook. `diff` and `test-diff` read only it, and fall to snapshot vs now when it is missing, unreadable or gap-marked. Cost: one more append per observe event, and a hook that writes two stores (journal measurement, world log).
  - (b) A record carrier: section `touched` rows through `record.note_touch` per event. Cost: a record lock on every tool call; the open hook point fails open on busy, so X3 errs green unless it takes the same gap road; hundreds of rows per launch that every `record.load` reader parses.
  - (c) Observe stays in the journal, with an Architect ruling that D-41 does not reach `world.py`'s inputs, and a fail-closed rule (journal absent or unreadable -> snapshot) added. Cost: the journal keeps a reader feeding a gate, against frame 2f as D-41 reads it. Cheapest in code.
  - Recommendation: (a). A touched path is a measurement of the world, not story state; `world.py` already reads its own snapshot file (f6); and D-41 holds with no ruling needed.
- **Q2** Who writes a critic launch's row (contradiction 1)?
  - (a) `critic.py`, which starts that launch (f2), calls `note_launch` before its launch line (GJR-27). One writer function with two callers, each of which starts launches today.
  - (b) `run_stage.py` writes it before calling `critic.py`. Cost: a row with no launch when `critic.py` fails before launching, so a forged env could match it (toward counting); and `run_stage.py` does not hold the critic context's `knowledge_given`.
  - Recommendation: (a). Merging the two launchers into one (P31 "one launcher") is outside this node.
- **Q3** S14: a pass match reads (variant, build) pairs "journaled with the refusal". That is a launcher move, but it decides whether a debt lifts.
  - (a) A work-list record with its own node: the refusal's input revisions get a record carrier (a refusal row or the pass question's `holds`).
  - (b) Not applicable as a launcher move (S7 reading).
  - Recommendation: (a). An absent journal there makes the match undefined, and C4-1 `refused` is crowded by the re-walk fix (t-9856JGZ) and XR20, so it is not drafted here.

## 7. Small choices closed (no design weight)

1. Section `launches`, prefix `LCH`.
2. No `attempt` field on the row: no gate reads it, and a field nobody reads fails W1 (D-42 (2), the same reasoning). Attempt stays on `runs` and `evidence` rows and on the journal event.
3. A closer counts only when its critic row was written before it (`before`). A real critic row always follows its launch, so this only shuts out a forged earlier row (toward a debt).
4. `performer` in `launched` means any kind but `critic` and `conductor`. Today's "performer launch" is undefined; only critic runs are off the re-run list, and the conductor runs no command.
5. X7's default is the latest performer-kind row of the gate's stage and group. Each context prints the full applicable list (C3-2 K8), and A26 and A36 scope X7 to the launch's own list.
6. The critic match takes no stage narrowing, as today (any critic launch). The re-run list keeps its stage and group.
7. `over` columns are unchanged: launch rows are join inputs, as `permissions` is not in X5's `over` (f8).
8. A busy record at launch defers the launch rather than launching with no row. A rowless critic launch would leave its work uncounted and relaunch the critic.
9. The journal's `launch`, `docs_given` and `observe` events are unchanged (dashboard, A1 drift, `price.py`, f7).
10. The observe log is per stage and group, beside the snapshot, under C3-1's lock form. The gap mark is an exclusive create needing no lock.
11. `note_launch` takes `stage` and `group` from its caller, never from the caller's env (the launcher's own env names no launch).

## 8. Similar (analogs reported, scope not widened)

- Frame 2a "Readers:" names no hook and no `critic.py` write road, and now names no `note_launch` caller list either; the row type in GJR-2 names its callers.
- Two launchers exist, `run_stage.py` and `critic.py` (P31 "one launcher"). Q2 keeps them as they are.
- C4-1's journal counts (attempt n, author launches, `cases` launch with no return) could read `launches` rows (S7); not done.

## 9. Reading trail and verification

- Read: part3 C3-1 (Delivers, keys, error direction, test), C3-3 (whole), C3-4 (whole), C3-6 `applicable`, part3 section 4 gaps; part3b C4-1 (Delivers, moves, keys, test), C4-2 (whole), C4-4 (whole), C4-5 (whole), C4-6 (whole); part4 A1 kinds; part4-2 A16 (whole); part6 A26 edges; frame sections 1, 2a, 2e, 2f, 3 (X3, X5, X7, G4.2, G4.5, G6.2). D-41, D-45HOU, D-47HOU, D-49HOU (`forge/owner-words.yaml`, read directly). Worklist L-192JGZ (state open). The X5 draft whole. `factory/RULES.md` whole. `forge/tools/refs.py` token forms; `forge/refs.json` legacy rows; `dispatch.py` READER_ROOTS and RECORDS; critic.md readers lines.
- Grep checks run: the 36 Olds, one hit each (f1). The card headings cited, one each. The Old disjointness against XR1-XR20, by reading each XR Old.
- DoD `python -B forge/tools/refs.py check`: run by the Lead, green.
