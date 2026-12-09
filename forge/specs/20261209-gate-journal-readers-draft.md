# Gate journal readers draft: launch facts and touched paths reach a gate through one reader, never the journal (L-192JGZ; D-41) -- designer t-9858JGZ (09.12.2026), r1 by t-9866JGZ

## Revision r1

Full rewrite (section 1 touched); GJR-1..GJR-36 keep their numbers, GJR-37..GJR-44 new. Fix list: `forge/specs/reviews/20261209-gate-journal-readers-review.md`.

- F1 -> X7 reads the latest worker-kind row; no critic `knowledge_given` -> GJR-2, GJR-5, GJR-8, GJR-27, GJR-29
- F2 -> missing log -> snapshot vs now, no condition -> GJR-17, GJR-20, GJR-21
- F3 -> attempt n counts rows -> GJR-37, GJR-25, GJR-26
- F4 -> library call is N6's residual -> GJR-6, GJR-7, section 1
- F5 -> Head
- F6 -> `observe` kind dropped -> GJR-4, GJR-31, GJR-33, GJR-35, GJR-38..GJR-42, GJR-44, Q4
- F7 -> `worker`, `ANY` -> GJR-6, GJR-8, GJR-9, GJR-11, GJR-12, GJR-30
- F8 -> sections 4, 5
- F9 -> GJR-18, GJR-20, section 1
- S14 -> GJR-43, Q3

## Head

- designer: this file. manifest-skip: builder `test:` table -- spec passages; section 3 names each card's test row. manifest-skip: readers list -- none attached; own Grep in section 5.
- owns: this file. Apply: the Lead edits frame (GJR-1..GJR-5, GJR-37), part3 (C3-1: GJR-6..GJR-9; C3-3: GJR-10..GJR-16; C3-4: GJR-17..GJR-21; C3-6: GJR-22; section 4: GJR-41), part3b (C4-1: GJR-23..GJR-26, GJR-43; C4-2: GJR-27..GJR-29; C4-4: GJR-30; C4-5: GJR-31..GJR-33, GJR-38, GJR-39; C4-6: GJR-40; C4-15: GJR-42), part4-2 (A16: GJR-34, GJR-35), part6 (A26: GJR-36), part10 (A35: GJR-44). Factory streams, owns as each card lists them: C3-1 (`record-schema.yaml`, `record.py`, `test_record.py`), C3-3 (`exit_check.py`, its test), C3-4 with A16 (`world.py`, its test), C4-1 (`run_stage.py`, its test), C4-2 (`critic.py`, its test), C4-5 with C4-15's row (`factory/hooks/`, `test_hooks.py`), C4-6 (`journal.py`). C3-6, C4-4, A26, A35: text only.
- Base and order: the working tree on 09.12 (no shell). GJR-1..GJR-36: one hit each at HEAD 0f5557a (critic t1); GJR-37..GJR-44: one each by my Grep (f1). The Olds are pairwise disjoint (critic t-9862JGZ script; GJR-37..GJR-44 in spans no other GJR Old touches, read), so any order.
- Seams: X5 draft, the same carrier form. GJR-1 and XR1 share `` `exits` ``; GJR-14's Old lies inside XR13's; both keep the shared words, so either order applies once each (critic t2; C3-3 keys K18/K19 order cosmetic). XR12's byte join: GJR-18 stores `paths` as `host_adapter` gives them, `outside:` kept. GJR-40 and XR22: one C4-6 list, disjoint spans. RW2, SL: no shared span (Olds read; SL-5, SL-6 elsewhere in C4-1 `refused`), but RW2-50 keeps "`observe` journals it": Q4.
- Passages follow Q1 (a), Q2 (a). Another Q1 rewrites GJR-4, GJR-17..GJR-21, GJR-31..GJR-35, GJR-38..GJR-42, GJR-44; another Q2, GJR-2, GJR-6, GJR-23, GJR-27..GJR-29.
- Fix the class: S1-S4, S10; found here A16 G5.4, A26 X7 scope (GJR-34..GJR-36), attempt n (GJR-37), the `observe` kind's writers and texts (GJR-38..GJR-42, GJR-44), S14 (GJR-43).
- Lead rulings (09.12.2026, the owner may cancel): Q1 (a), Q2 (a); Q3: S14 joins this node (GJR-43); Q4 (a): the Lead, applying RW2-50, writes "writes it to world's observe log" for "observe journals it" in C4-15 edges. Re-review t-9870JGZ ruled by the Architect (L-198JGZ): F6 as GJR-45..47, F3 first form (`ANY`, `count=True`), Q4 as GJR-48; `factory_tool_calls` has no carrier named, C4-6 prints `unmeasured` (frame 2f rule).

### facts (claim | where read)

| # | claim | where |
|---|---|---|
| f1 | each Old one hit in its part; GJR-37..GJR-44: frame 1, part3 1, part3b 5, part10 1 | Grep, Old escaped, `-o` |
| f2 | critic launches start in `critic.py` ("fresh launch via `host_adapter`") | C4-2 (Read) |
| f3 | launch kinds `performer`, `critic`, `fix_round`, `conductor`, `explore`, `delivery`, `cases` | A1 (Grep) |
| f4 | env `FACTORY_*`; `FACTORY_ATTEMPT` "counted by this code"; journal event after `launch_line` | C4-1 (Read) |
| f5 | `knowledge.py applicable` prints `knowledge_given:`; `context.py` carries it | C3-6, C3-2 K8 |
| f6 | `world.py` reads its own files under `<story>/runs/` | C3-4 (Read) |
| f7 | `price.py` reads journal `launch` events only | Grep |
| f8 | X5's `over` is `delivery` only, though it joins `permissions` | frame 3 |
| f9 | `factory/` holds `RULES.md`, `data/secret-patterns.yaml`: no code | Glob `factory/**`, 2 |
| f10 | 2f: n = "1 + the earlier `launch` events"; `attempt` read by C4-4 rows, A9, C3-3 `pending` | Grep `FACTORY_ATTEMPT`, 5 lines |
| f11 | `refused` journals "rows and input revisions in the existing refusal trail (A28)"; pass pairs "are those journaled with the refusal it references" | C4-1 (Read) |
| f12 | `passes` door: `ask.py ask` "naming the debt's rule, its rows in the question's `holds`"; a `passes` row's `stop` names it | frame 2c, 2a |
| f13 | no reader of the journal `observe` kind: C4-6 figures, `price.py`, A1 drift (no carrier); `observe` -i over measure/tools, factory, .claude, .github, forge/tools, forge/tests, CLAUDE.md, AGENTS.md: 0 (control `journal`: 521 in 29 files) | Read; Grep |
| f14 | A35: "the journal's `observe` and X3/X5 stay the second net" | part10, Grep 1 |

### Contradictions noticed in the brief

1. "run_stage.py for launch facts": `critic.py` starts critic launches (f2). Q2 (a).
2. "writes the fact into the record" for observe vs "observe stays an input": Q1 (a), world's own log.
3. S1-S4, S10 miss A16, A26, attempt n (F3), the `observe` writers (F6), S14: all fixed here.
4. "a launch with no record row (crashed before the write)": the row precedes the launch line. Live cases: a `by` with no row (agent-led path, forged env, session), named, not counted.
5. "each Old once at HEAD": no shell; the Lead re-greps GJR-37..GJR-44 at apply.

## 1. The subject, the walk

- THE SUBJECT: five gate reads take a fact from the run journal, against D-41 (a gate reads the record through `record.py`; the journal is measurements, frame 2f): the `pending` closer, `probe_per_autotest`, `rerun_per_agent_run` ("matches a `critic.py` launch event"); X7's default ids (`docs_given`); C3-4's touched set with A16 `test-diff`. Two facts of the class also feed gates: attempt n (G6.2 reads `attempt`) and the `refused` pass pairs (S14).
- END STATE: every launch writes one `launches` row through `record.note_launch` before its launch line; the predicates read it through `record.launched`; attempt n counts the rows. The observe hook writes touched paths only into world's log through `world.py note`, which `diff` and `test-diff` alone read. A pass takes its pairs from the record at its question's `seq`. The journal keeps `launch`, `docs_given` and refusal events as measurements; its `observe` kind goes (no reader, f13).
- PRODUCERS: `launches` rows <- `note_launch` (C3-1, GJR-6), called by `run_stage.py` (C4-1, GJR-23) and `critic.py` (C4-2, GJR-27); `launched` <- C3-1, called by `exit_check.py` (C3-3) and the attempt count (C4-1, GJR-37); the observe log <- `world.py note` (C3-4, GJR-18), called by `observe.py` (C4-5, GJR-31), read by `diff`, `test-diff` (GJR-17, GJR-34); pass pairs: no new producer (questions are `ask.py`'s). None lacks an owning node.
- Invariants touched, each with its DoD check:
  - AR-13, AR-14, P31: one writer of `launches`, no CLI write; a performer `add`, `revise`, `stale` refused. C3-1 K17.
  - AR-27, AR-28: a closer with no earlier critic row not counted; X7 with no row or field takes its default; unreadable record -> exit 2 and no pass match; the log missing, unreadable or gap-marked -> snapshot vs now. C3-3 K19, C3-4 K5, C4-1 "pass pairs".
  - AR-29: joins by `by`, `kind`, `stage`, `group`, `seq`, paths, byte for byte. C3-1 K17, C3-4 K5.
  - AR-22, AR-23: `kind`, `agent`, `role` read by `launched` and `exit_check.py`; `knowledge_given` by X7 alone, so a critic row has none; not required. W1 (`test_rows.py`).
  - RULES One action, One artifact one writer: one reader, one writer; one store of touched paths. C3-3 K19, C3-4 K5, C4-5 `observe` row.
  - RULES Continuity: `note_launch` lands with `run_stage.py` and `critic.py`; `note` with `observe.py` and `journal.py`'s kinds. One apply.
  - RULES Refusals and doors: the refused `add` names the move (`run_stage.py`). C3-1 K17.
  - RULES Writing factory code: `world.py note`, a new verb on `world.py`'s row.
- Variety walk (frame section 1): axis 8 -- `launch` unproven: no launch, no rows, critic closers not counted, X7 its default, as today; `observe` unproven: snapshot vs now, as today. Axis 11 -- rows and logs per stage and group, K1 kept. Axes 1-7, 9, 10, 12, 13: none -- nothing there writes or reads a launch, touched path or pass pair. narrows: none.
- Checks altered or added (owner; class): `pending` closer, `probe_per_autotest`, `rerun_per_agent_run`, touched set, `test-diff`, attempt n, `refused` pass pairs (altered; data; xref); X7 ids (altered; data; presence); the `launches` writer refusal (added; data; shape); no launch without its row (added; data; presence).
- Direction of error: advice-grade reads become gate inputs, so each errs toward a debt: a closer needs a `critic` row before it; X7 with no row takes the applicable set; a missing, unreadable or gap-marked log lists the whole stage (no tool call errs toward a debt); a pass matches only on the record's pairs, unreadable -> no match; an unreadable record launches nothing, so no silent n = 1. Adversarial: a performer `add` of a launch row -> refused; a forged journal `launch` event -> not read. Residuals, named: a forged env naming a real critic, written after that launch, counts (as today); a direct `note_launch` call from a shell import writes a row (N6, as a forged env); a run outside any launch is off the re-run list (as today); a hand-added log line adds paths (toward a debt), a removed one equals today's journal; the log folder unwritable, neither line nor gap mark lands, X3 errs green there, the hook's `note` naming both; a run added between the refusal and the pass question is inside the pairs her answer covers.
- project differs: section `launches`, its fields, the log path and `note` -> n/a -- package-internal (ruling И); launch kinds -> A1, unchanged; the host -> its profile (axis 8).
- free agent: no -- it records no launches. New refusals: a performer's `add` of a launch row (with a door); a launch deferred on a busy record, taken by the next `next`.
- RULES headings walked: Refusals and doors, One action, Continuity, Writing factory code, Measurement, Universality, Changing the factory. Text shown to a person, Identity, Delivery: none touched.

## 2. Passages

**GJR-1** frame, 2a Sections. Old: «`unknowns`, `knowledge_writes`, `exits`» New: «`unknowns`, `knowledge_writes`, `launches`, `exits`»

**GJR-2** frame, 2a row types, after reason verdict. Old: «latest live decides; `returned` -> shortfall on its stage.» New: «latest live decides; `returned` -> shortfall on its stage. launch (section `launches`, prefix `LCH`; writer `record.note_launch` alone, called by the code that starts the launch: `run_stage.py`, and `critic.py` for a critic launch, C3-1, C4-1, C4-2): `kind` (A1's launch kind), `agent` and `role` (as the launch's env and line give them, so `<agent>:<role>` is the `by` of rows written under it), `knowledge_given` (the ids `context.py` printed, `[]` when none; absent on a critic's and the conductor's launch); `stage` and `group` the launch's. One row per launch, written before its launch line starts, in every mode; never revised or staled; not required, so no `empty:` row is owed. A gate reads a launch only here, through `record.launched` (C3-1), never the journal (2f, D-41).»

**GJR-3** frame, 2a ONE writer. Old: «In `mode: comparison|night` it refuses `passes` and `permissions` rows, door "stop named in the report; the gate stays". (Ruling Ж.)» New: «`launches` only through `note_launch`; an `add`, `revise` or `stale` of it is refused, door "a launch is recorded by the code that starts it: start the work through `run_stage.py`". In `mode: comparison|night` it refuses `passes` and `permissions` rows, door "stop named in the report; the gate stays". (Ruling Ж.)»

**GJR-4** frame, 2f. Old: «- ONE writer `factory/tools/journal.py`. Reader `dashboard.py`:» New: «- No reader at a gate (D-41): a gate reads a launch from its `launches` row (2a) and the paths an agent touched from world's own observe log (C3-4); the `launch` and `docs_given` events stay measurements, and no `observe` event is written. ONE writer `factory/tools/journal.py`. Reader `dashboard.py`:»

**GJR-5** frame, section 3, X7 row. Old: «(the launch's docs_given list) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no list in the journal:» New: «(the `knowledge_given` list of the stage and group's latest worker-kind `launches` row, read by `record.launched`, C3-1) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no such row, or one with no `knowledge_given` field (an empty list owes nothing):»

**GJR-6** part3, C3-1 Delivers, Library. Old: «Library `group_checks(story, group)`: the one join of a check to its stage-4 group» New: «Library `note_launch(story, stage, group, kind, agent, role, knowledge_given=None)`: the one writer of section `launches` (frame 2a); callers `run_stage.py` for every launch it starts (C4-1) and `critic.py` for its own (C4-2), before the launch line; adds one row (`by` its caller; `stage` and `group` as passed, never from the caller's env) and returns its id; in every mode; busy past `record_lock_wait_s` -> busy, nothing written; absent or unreadable -> this card's exit and door, nothing written; it reads no journal. A performer `add`, `revise` or `stale` of a `launches` row -> refused, door frame 2a's; a performer's direct library call is N6's residual, as a forged env. Library `launched(story, by, kind, stage=ANY, group=ANY, before=None)`: the one reader of `launches`: the id of the latest live row whose `<agent>:<role>` equals `by` byte for byte (`by` `None`: any), whose `kind` is `kind` (`ANY`, an A1 kind, or `worker`: any kind but `critic` and `conductor`; `worker` is no A1 kind), whose `stage` and `group` equal the given ones byte for byte (`ANY`, the default: any; `None` is the stage's one unlabelled group, as `group_checks`), written before `seq` `before` when given; else `none`; with `count=True` the number of such rows; callers `exit_check.py` (C3-3) and the attempt count (C4-1). Library `group_checks(story, group)`: the one join of a check to its stage-4 group»

**GJR-7** part3, C3-1 error direction. Old: «and a probe only when its `by` matches a `critic.py` launch event in the journal (C4-6).» New: «and a probe only when `record.launched(story, by, "critic", before=<its seq>)` returns a row (a launch's own record row: a performer's `add` of it refused, a direct library call N6's residual as a forged env; the journal is never read, D-41).»

**GJR-8** part3, C3-1 keys, after K15. Old: «its `revise` of a `tests` case with the file at a new `path` accepted, the superseded row's `path`, `sha256` and file unchanged (W-416JGZ).» New: «its `revise` of a `tests` case with the file at a new `path` accepted, the superseded row's `path`, `sha256` and file unchanged (W-416JGZ). K17 `note_launch` (L-192JGZ): a performer launch of `tests` group A -> one `launches` row `kind: performer` with its agent, role and `knowledge_given`; a second launch -> a second row; `knowledge_given: []` kept, distinct from a critic or conductor row with none; `launched(story, "<agent>:<role>", "worker", "tests", "A")` returns it; a critic launch -> `kind: critic`, no `knowledge_given`, returned for `critic`, never for `worker`; `before` at or below its `seq`, or another `by` -> `none`; a row of group `None` not returned for group `A`, both returned for `ANY`; `count=True` over a performer and a critic row of tests/A -> 2; a performer `add`, `revise` or `stale` of a `launches` row -> refused with its door; written in `mode: comparison`; busy past `record_lock_wait_s` -> busy, nothing written; unreadable -> exit 2, nothing written.»

**GJR-9** part3, C3-1 test. Old: «`group_checks` and `stage_groups` (K16) | frame 2a F42, L-182JGZ, L-190JGZ;» New: «`group_checks` and `stage_groups` (K16) | frame 2a F42, L-182JGZ, L-190JGZ; `note_launch` and `launched` {a row per launch, two launches two rows, `[]` against absent, `before`, `kind` (`worker`) and `group` (`ANY`, `None`) narrowing, performer writes refused, busy, unreadable} (K17) | L-192JGZ, D-41;»

**GJR-10** part3, C3-3 Delivers, `result_per_obligation`. Old: «a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`)» New: «a `results` row superseding it counts only when `record.launched(story, <its by>, "critic", before=<its seq>)` returns a row (N6; C4-2's `record.py revise`; never the journal, D-41)»

**GJR-11** part3, C3-3 Delivers, `rerun_per_agent_run`. Old: «written under a performer launch needs a run whose `rerun_of` names it and whose `by` matches a `critic.py` launch event; probes and re-runs off; C4-4)» New: «written under a performer launch (`record.launched(story, <its by>, "worker", <the gate's stage>, <group>)` returns a row; none -> off the list, as a run outside any launch) needs a run whose `rerun_of` names it and for whose `by` `record.launched(..., "critic", before=<that run's seq>)` returns a row; probes and re-runs off; C4-4)»

**GJR-12** part3, C3-3 Delivers, `knowledge_outcome`. Old: «`ids` -- default the launch's `knowledge_given` list,» New: «`ids` -- default the `knowledge_given` list of the row `record.launched(story, None, "worker", <stage>, <group>)` returns (C3-1; `[]` owes nothing; no row, or the field absent -> unknown, X7's frame-3 default; never the journal, D-41),»

**GJR-13** part3, C3-3 edges. Old: «a probe with no matching `critic.py` launch event -> not counted (N6);» New: «a probe, a re-run or a `pending` closer for whose `by` `record.launched` finds no `critic` row written before it (a launch outside `run_stage.py` and `critic.py`, a forged env, the agent-led path) -> not counted, the row named as not counted (N6); the journal is never read (D-41);»

**GJR-14** part3, C3-3 keys, after K17. Old: «every obligation with tool evidence -> stage 4 met, G4.4 `n/a`, G4.5 met (S6).» New: «every obligation with tool evidence -> stage 4 met, G4.4 `n/a`, G4.5 met (S6). K19 launch facts from the record (L-192JGZ, D-41): a `pending` result revised by a row whose `by` matches LCH-3 (`kind: critic`, seq 30; the revise seq 34) -> counts; the same revise with no row for its `by`, or a row written after it -> not counted, named; a journal `launch` event of `critic.py` for that `by` and no row -> not counted (the journal is not read); two critic launches -> two rows, a probe under either counts; an agent-command run under LCH-2 (`kind: performer`, the gate's stage and group) with a re-run under LCH-3 -> G4.5 met, none -> unmet; a run whose `by` names no row -> off the re-run list; X7 with LCH-2 `knowledge_given: [KN-1]` and no outcome row -> debt; `[]` -> met; no row or the field absent -> unknown with the applicable set at exit as its default; record unreadable -> exit 2, never met.»

**GJR-15** part3, C3-3 test, `pending` set. Old: «closed by a critic-launch revise, a performer row not counted,» New: «closed by a critic-launch revise (its `launches` row before it), the same revise with no such row or a row after it not counted, a performer row not counted,»

**GJR-16** part3, C3-3 test, new row. Old: «X6 provisional | 2c, fix 1;» New: «X6 provisional | 2c, fix 1; launch facts from the record {a probe and a re-run under a `critic` row -> counted; no row, a row after it, a journal `launch` event alone -> not counted; a run under no row -> off the re-run list; X7 ids from the latest row: `[KN-1]` unanswered -> debt, `[]` -> met, no row or no field -> the default} (K19) | D-41, L-192JGZ;»

**GJR-17** part3, C3-4 Delivers, touched set. Old: «touched set = paths of the group's agent's `observe` events (journal, C4-6) when the host proves `observe` (C4-5), else snapshot vs now for the whole stage;» New: «touched set = the paths of the group's agent's lines in world's own observe log `<story>/runs/observe-<stage>-<group>.jsonl` (written only by `world.py note`, below, which the `observe` hook calls, C4-5; never the journal, D-41) when the host proves `observe` (C4-5), else snapshot vs now for the whole stage; the log absent, unreadable, or beside its gap mark `observe-<stage>-<group>.gap` -> snapshot vs now for the whole stage, `why` naming it, never an empty set (AR-28; a missing snapshot keeps `unknown: no snapshot`);»

**GJR-18** part3, C3-4 Delivers, `note`. Old: «a root with no VCS -> compared over the paths `write` reaches when the snapshot has their copies, else `unknown: no VCS`.» New: «a root with no VCS -> compared over the paths `write` reaches when the snapshot has their copies, else `unknown: no VCS`. `world.py note --story --stage --group --agent --tool-kind --paths <json>` (caller the `observe` hook alone, C4-5): appends one line (the event's `agent`, `tool_kind` and `paths` byte for byte as `host_adapter` gave them, C4-15 `Rel`'s form, an `outside:` entry kept, so a join with a record path holds) under the lock form of C3-1 (`record_lock_wait_s`); not written (busy, unwritable) -> creates the gap mark by exclusive create, no lock, and exits 3 naming it; the mark not made either (the folder unwritable) -> exit 3 naming both, a residual: X3 errs green there; the log's one writer, read by `diff` and `test-diff` (A16).»

**GJR-19** part3, C3-4 deps. Old: «C4-5/C4-6 (`observe` events; fixture events until built)» New: «C4-5 (the `observe` hook calls `world.py note`; fixture log lines until built)»

**GJR-20** part3, C3-4 keys. Old: «K4 no `observe` -> one diff at stage exit after all groups.» New: «K4 no `observe` -> one diff at stage exit after all groups. K5 (L-192JGZ, D-41) the observe log names `src/a.py` for group A -> A's diff lists it, B's does not; the log absent (no tool call), unreadable, or its gap mark -> snapshot vs now for the stage, `why` named, never `compared` over an empty set; `note` busy past `record_lock_wait_s` -> the gap mark, exit 3; the folder unwritable -> exit 3 naming both.»

**GJR-21** part3, C3-4 test. Old: «battery on observe JSON (empty, broken, huge path list, non-UTF-8 path) | rule 11;» New: «battery on observe log lines (empty, broken, huge path list, non-UTF-8 path) | rule 11; observe log {lines for A only, absent, gap mark, unreadable, `note` busy, mark not made} (K5) | D-41, L-192JGZ;»

**GJR-22** part3, C3-6 `applicable`. Old: «one line `knowledge_given: <ids>` (journalled by C4-1; the X7 row reading it is p1c's, S6).» New: «one line `knowledge_given: <ids>` (recorded by C4-1 on the launch's `launches` row through `record.note_launch`, C3-1, and journalled as a measurement; X7 reads the row, C3-3; S6).»

**GJR-23** part3b, C4-1 Delivers, Launch. Old: «(a delivery launch's relaunch keeps its first snapshot, `at_stop`) -> `host_adapter.launch_line(» New: «(a delivery launch's relaunch keeps its first snapshot, `at_stop`) -> `record.note_launch` (C3-1: the launch's `launches` row -- kind, agent, role, stage, group and `context.py`'s `knowledge_given:` ids, `[]` when it printed none -- so no launch runs without its row; busy past `record_lock_wait_s` -> nothing launched, printed `launch deferred: record busy`, taken again at the next `next`, and `critic.py`'s own `launch deferred` exit the same; unreadable -> nothing launched, door `record.py check`; the same call before every launch it starts, the conductor's with no `knowledge_given`) -> `host_adapter.launch_line(»

**GJR-24** part3b, C4-1 Delivers, journal event. Old: «-> journal event (C4-6; the launch's `docs_given` event carries `context.py`'s `knowledge_given:` ids, X7)» New: «-> journal event (C4-6; the launch's `docs_given` event carries the same `knowledge_given:` ids, a measurement no gate reads: X7 reads the `launches` row, C3-3, D-41)»

**GJR-25** part3b, C4-1 keys, K11. Old: «K11 `docs_given` holds the `knowledge_given:` ids.» New: «K11 the launch's `launches` row holds the `knowledge_given:` ids `context.py` printed (`[]` when none), written before its launch line runs, and the `docs_given` event the same ids; the record busy past the lock wait -> nothing launched, `launch deferred: record busy`, launched with its row at the next `next`; unreadable -> nothing launched, door `record.py check`; a conductor launch -> a row `kind: conductor` with no `knowledge_given`; a second launch of the same stage and group with the journal absent -> `FACTORY_ATTEMPT` `<stage>/<group>/2` (frame 2f counts rows).»

**GJR-26** part3b, C4-1 test. Old: «`no_move` line dedupe | C4-9;» New: «`no_move` line dedupe | C4-9; launch rows (K11) {one `launches` row before each launch line, `[]` when no entry applies, busy -> deferred then launched, unreadable -> nothing launched, the conductor's row, attempt n from rows with no journal} | D-41, L-192JGZ; pass pairs from the record {the held rows' (variant, build) pairs at the question's `seq` -> a match with the journal absent; a new build after the question -> no match; the record unreadable -> no match} | D-41, A9;»

**GJR-27** part3b, C4-2 Delivers. Old: «fresh launch via `host_adapter` with the launch env marking a critic launch (N6);» New: «fresh launch via `host_adapter` with the launch env marking a critic launch (N6), its `launches` row written first by `record.note_launch` (C3-1; `kind: critic`, its agent, role, stage and group; busy -> nothing launched, exit 3 `launch deferred: record busy`, taken again by `run_stage.py` at the next `next`, C4-1; unreadable -> nothing launched, door `record.py check`); that row is the one record of a critic launch a gate reads (C3-3, D-41);»

**GJR-28** part3b, C4-2 deps. Old: «C3-1 (`delivery` row, `doc_sha256`)» New: «C3-1 (`delivery` row, `doc_sha256`, `note_launch`)»

**GJR-29** part3b, C4-2 test. Old: «round count, context equality,» New: «round count, a critic launch's `launches` row written before its launch line (`kind: critic`, no `knowledge_given`; busy -> nothing launched, `launch deferred`), context equality,»

**GJR-30** part3b, C4-4 two roads (a). Old: «counted only when the row's `by` matches a `critic.py` launch event (C3-1 N6). On the list only runs under a performer launch of the gate's own stage and group; a `--key test` run and a run whose `by` is a `critic.py` launch (probes, re-runs) are off.» New: «counted only when `record.launched` returns a `critic` `launches` row for the row's `by` written before it (C3-1 N6; never the journal, D-41). On the list only runs under a performer launch of the gate's own stage and group (a worker-kind `launches` row for their `by`, C3-1); a `--key test` run and a run whose `by` is a critic launch's (probes, re-runs) are off.»

**GJR-31** part3b, C4-5 Delivers, `factory/hooks/`. Old: «`observe.py` (journal event via `journal.py`, C4-6)» New: «`observe.py` (no journal event: the event's `agent`, `tool_kind` and `paths` as one line of world's observe log through `world.py note` (C3-4), the one carrier of touched paths, read by C3-4 and A16; `note` not written -> its gap mark, verdict `note`, never a block; neither written -> verdict `note` naming both)»

**GJR-32** part3b, C4-5 deps. Old: «C3-6 (`repositories`, `secret_patterns`, `publish_commands`), C4-6;» New: «C3-6 (`repositories`, `secret_patterns`, `publish_commands`), C4-6, C3-4 (`world.py note`);»

**GJR-33** part3b, C4-5 test. Old: «probe receipt parse | frame 2e, section 8 of the host-profile plan;» New: «probe receipt parse | frame 2e, section 8 of the host-profile plan; `observe` {an after-tool event -> one observe-log line through `world.py note`, no journal event; `note` busy -> the gap mark, verdict `note`, the tool call not blocked} | D-41, L-192JGZ;»

**GJR-34** part4-2, A16 Delivers. Old: «(observe events of the reds launches; no `observe`: a snapshot at each reds launch start vs its end, C3-4)» New: «(the observe-log lines of the reds launches, C3-4, never the journal, D-41; no `observe`, or that log absent, unreadable or beside its gap mark: a snapshot at each reds launch start vs its end, C3-4)»

**GJR-35** part4-2, A16 test. Old: «`f/tests/test_world.py` row test-diff against a run snapshot» New: «`f/tests/test_world.py` row test-diff against a run snapshot {reds-launch changes from the observe log; the gap mark -> the snapshot road}»

**GJR-36** part6, A26 edges. Old: «the explore exit owes X7 over its own `docs_given`, scoped and ended like X1 (A36's text), and the `reds` exit owes X7 for its own launch's `docs_given` only» New: «the explore exit owes X7 over its own launch's `knowledge_given` (its `launches` row, C3-1, D-41), scoped and ended like X1 (A36's text), and the `reds` exit owes X7 for its own launch's `knowledge_given` only»

**GJR-37** frame, 2f Event, attempt (F3). Old: «n = 1 + the earlier `launch` events of the same story, stage and group» New: «n = 1 + the earlier `launches` rows of the same story, stage and group (2a, counted before this launch's own row, through `record.launched(story, None, ANY, stage, group, count=True)`, C3-1; never the journal, D-41)»

**GJR-38** part3b, C4-5 Delivers, `event` (F6). Old: «journaled so by `observe.py`» New: «written so by `observe.py` to world's observe log (C3-4; no journal event)»

**GJR-39** part3b, C4-5 third question (F6). Old: «`observe.py` -- helper of the run record (journal events), never blocks; stays.» New: «`observe.py` -- helper of world's observe log (`world.py note`, C3-4), never blocks; stays.»

**GJR-40** part3b, C4-6 Delivers, journal kinds (F6). Old: «`launch` (frame 2f event fields), `observe`, `refusal`» New: «`launch` (frame 2f event fields), `refusal`»

**GJR-41** part3, section 4, the 2f note (F6). Old: «- 2f ONE writer vs `observe` events from a hook: reading in C4-5 -- the hook calls `journal.py`.» New: «- 2f ONE writer vs `observe` events from a hook: moot (L-192JGZ) -- the hook writes world's observe log through `world.py note` (C3-4), no journal event.»

**GJR-42** part3b, C4-15 test, site rows (F6). Old: «`observe` of `/tmp/x` (no granted root) journaled `outside: <resolved>`» New: «`observe` of `/tmp/x` (no granted root) written to world's observe log `outside: <resolved>`»

**GJR-43** part3b, C4-1 `refused`, the pass match (S14). Old: «its (variant, build) pairs are those journaled with the refusal it references» New: «its (variant, build) pairs are those of the runs and evidence of the rows its question's `holds` names, as the record held them at that question's `seq` (A9's build rule; read through `record.load`, never the journal, D-41; the record unreadable -> no match)»

**GJR-44** part10, A35 edges (F6). Old: «the journal's `observe` and X3/X5 stay the second net» New: «world's observe log (C3-4) and X3/X5 stay the second net»

**GJR-45** frame, 2a `outward_writes` row `path` (re-review F6, Architect L-198JGZ). Old: «the one `observe.py` journals» New: «the one `observe.py` writes to world's observe log (C3-4)» Test: C3-1 K14 (XR9).

**GJR-46** part3, C3-1 `note_write` (re-review F6). Old: «the string `observe.py` journals» New: «the string `observe.py` writes to world's observe log» Test: C3-1 K14.

**GJR-47** part3b, C4-5 test (re-review F6). Old: «the string `observe` journals for that call» New: «the string `observe` writes to world's observe log for that call» Test: `factory/tests/test_hooks.py`, this row.

**GJR-48** part3b, C4-15 edges (Q4; RW2-50 landed as written). Old: «`observe` journals it» New: «`observe` writes it to world's observe log» Test: C4-15 test, unchanged.

## 3. Tests (one line per passage group, strongest first per file)

- GJR-10, GJR-13..GJR-16, GJR-11, GJR-30, GJR-7, GJR-12, GJR-5, GJR-36 -> `factory/tests/test_exit_check.py` `pending` set and row "launch facts" (K19): no row or a row after -> not counted; journal event alone -> not counted; G4.5 met or unmet by worker and critic rows; X7 `[KN-1]` debt, `[]` met, no row the default; explore and `reds` read their own row.
- GJR-6, GJR-8, GJR-9, GJR-3 -> `factory/tests/test_record.py` row "`note_launch` and `launched`" (K17).
- GJR-1, GJR-2 -> C3-2 `test_rows.py` W1: `launches` fields with readers green; a reader removed -> W1 names it.
- GJR-43, GJR-26 -> `factory/tests/test_run_stage.py` row "pass pairs from the record".
- GJR-23..GJR-25, GJR-37, GJR-22 -> `test_run_stage.py` row "launch rows" (K11): busy -> deferred; attempt 2 with no journal.
- GJR-27..GJR-29 -> `factory/tests/test_critic.py`: the critic row before its launch line, no `knowledge_given`.
- GJR-17..GJR-21, GJR-34, GJR-35 -> `factory/tests/test_world.py` rows "observe log" (K5) and test-diff.
- GJR-31..GJR-33, GJR-38, GJR-42 -> `factory/tests/test_hooks.py` row `observe`: a log line, no journal event.
- GJR-4, GJR-39..GJR-41, GJR-44 -> statements; held by K19, K5 and the `observe` row.

## 4. Siblings (Grep over parts and drafts: "launch event", "docs_given", "knowledge_given", "observe", "journal", "FACTORY_ATTEMPT"; re-walk 2 J1-J11)

| # | site | applied / not applicable |
|---|---|---|
| S1-S3 | C3-3 `pending` closer, `rerun_per_agent_run`, `probe_per_autotest`; C3-1 error direction; C4-4 | GJR-7, GJR-10, GJR-11, GJR-13, GJR-15, GJR-30 |
| S4, S12 | X7 ids (frame 3, C3-3, C3-6); A26 explore and `reds` | GJR-5, GJR-12, GJR-22, GJR-36 |
| S10, S11 | C3-4 touched set (X3; X5 via A2); A16 `test-diff` | GJR-17..GJR-21, GJR-34, GJR-35 |
| S13 | A36, part7 X7: name the list | unchanged: now the row |
| S15 | 2f attempt n, read by G6.2 (F3) | GJR-37 |
| S16 | the `observe` kind's writer and texts (F6) | GJR-38..GJR-42, GJR-44; C4-15 edges Q4 |
| S14 | C4-1 `refused` pass pairs | GJR-43 |
| S7 | C4-1 `next` "record + journal", `open` and `case_returns_max` author launches (RW2-12, RW2-13); A29 claims and J5 `stand_wait_s`; J7's second half, A28 `refusal_relaunch_max` over the trail (it still reads the trail); A1 cut counts | launcher moves, no gate reads them: not applicable |
| J9 | C3-1 `permitted` "the `seq` the hook journaled" | L-161JGZ (X5 draft XR6) |
| S5, S6, S8 | publish, `secret_write` allows; A25 `wall_s` | no gate read |

## 5. Readers (none attached; own Grep; the critic's blind spots)

- Spec parts changed (RECORDS): frame, part3, part3b, part4-2, part6, part10. Readers outside: `forge/board/plan.json` (paths): unchanged, no part created or renamed; `forge/refs.json` (pins): unchanged, no New adds a line reference, plan key or card id.
- Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, `note_launch|launched\(|LCH-|knowledge_given|launch event|docs_given|touched set|observe|world\.py|FACTORY_ATTEMPT`, -i: `forge/board/plan.json` 1 line, `forge/tests/test_score.py` 1 (2f fields: unchanged), `measure/tools/price.py` 2 (`launch` events: unchanged). Control `journal`: 521 hits, 29 files.
- Factory files: `record-schema.yaml`, `record.py` (C3-1 stream; callers in their streams); `exit_check.py`, `world.py` (outputs unchanged; `note` new, caller `observe.py`); `journal.py` kinds (C4-6 stream; `dashboard.py`, `price.py` read no `observe`, f13); `gate-rules.yaml` unchanged. No code yet (f9).
- Blind spots: transitive readers -- each stream's builder. `LCH`, `note_launch`, `launched`, `observe-<stage>-<group>`: 0 hits outside this draft. `launches` names a measurement figure (journal `launch` events) in part7 and part2b: unchanged, another carrier. A1 `drift_read_factor` names no carrier: unchanged. "matches a `critic.py` launch event" (4) and X7's `docs_given` (3): all replaced. `forge/specs/reports/20261208-factory-architecture.md`, `forge/worklist.yaml` L-192JGZ: the Lead's on landing.

## 6. Forks

- **Q1** (ruled (a)) Touched paths for X3, G5.4: (a) world's log, one writer `world.py note`, snapshot on any gap; (b) record section `touched` (a lock per tool call, fails open on busy, rows for every `record.load`); (c) the journal kept by an Architect ruling plus a fail-closed rule (a journal reader feeds a gate). Rec (a).
- **Q2** (ruled (a)) A critic launch's row: (a) `critic.py`, which starts it; (b) `run_stage.py` before calling it (a row with no launch when `critic.py` fails first). Rec (a).
- **Q3** (ruled: S14 joins this node) GJR-43; carrier: small choice 12.
- **Q4** RW2-50 keeps "`observe` journals it marked `outside`" (C4-15 edges), stale once no `observe` event is written; a GJR Old over those words fails when RW2-50 lands first. (a) The Lead's apply of RW2-50 takes New «`observe` writes it to world's observe log marked `outside`, C4-5 Delivers `event`)» when both land. (b) A GJR passage after RW2-50 (order-bound, against the edge). (c) Leave the stale word. Rec (a).

## 7. Small choices closed

1. Section `launches`, prefix `LCH`.
2. No `attempt` field: no gate reads it (W1, D-42 (2)); n counts rows.
3. A closer needs its critic row before it (`before`): shuts out a forged earlier row.
4. Kind `worker` = any but `critic`, `conductor` (no A1 kind); `stage`/`group` default `ANY`, `None` the one group.
5. X7 reads the latest worker-kind row; critic rows carry no `knowledge_given`.
6. The critic match takes no stage, as today; the re-run list keeps stage and group.
7. `over` columns unchanged: launch rows are join inputs (f8).
8. A busy record defers the launch.
9. Journal `launch`, `docs_given` stay; `observe` goes (f13).
10. The observe log per stage and group, C3-1's lock; gap mark by exclusive create.
11. `note_launch` takes `stage`, `group` from its caller, never the env.
12. S14's carrier: the pass question's `holds` and `seq` (existing): no field, row or writer, against a refusal row.

## 8. Similar (scope not widened)

- Frame 2a "Readers:" names no hook and no `critic.py` road. Two launchers (P31), kept by Q2. C4-1's author-launch counts could read rows (S7).

## 9. Reading trail and verification

- Read: frame 1, 2a, 2c, 2e, 2f, 3; part3 C3-1, C3-3, C3-4, C3-6, section 4; part3b C4-1, C4-2, C4-4, C4-5, C4-6, C4-15 rows; part4 A1; part4-2 A16; part6 A26; part10 A35; D-41; X5 draft XR1-XR22; RW2 Olds; slimming draft; the review; `factory/RULES.md`; `dispatch.py` READER_ROOTS.
- Grep: GJR-37..GJR-44 Olds one each (f1), none in an XR, RW2 or SL Old but RW2-50's words (Q4); f10, f13, f14; `launches` (part7 5, part2b 1).
- DoD `python -B forge/tools/refs.py check`: environment check is outside this role's tools -- a tier with Bash is needed; the Lead runs it. Size: line-length estimate under 40,000 B; the Lead measures bytes.
